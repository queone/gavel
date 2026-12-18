package buildtest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const swiftManifest = `// swift-tools-version: 6.0
import PackageDescription

let package = Package(
  name: "sample",
  products: [
    .executable(name: "sample", targets: ["sample"]),
    .executable(name: "second", targets: ["AnotherCLI"]),
    .executable(name: "alias", targets: ["AnotherCLI"]),
  ],
  targets: [
    .executableTarget(name: "sample"),
    .executableTarget(name: "AnotherCLI", path: "Tools/Other CLI"),
    .testTarget(name: "sampleTests", dependencies: ["sample"]),
  ]
)
`

const swiftLibraryManifest = `// swift-tools-version: 6.0
import PackageDescription

let package = Package(
  name: "sample",
  products: [.library(name: "sample", targets: ["sample"])],
  targets: [
    .target(name: "sample"),
    .testTarget(name: "sampleTests", dependencies: ["sample"]),
  ]
)
`

// fakeSwiftTool stands in for swift. It records one word per call in TRACE,
// lists PRODUCTS as the executable products in describe's JSON, and builds each as
// a script that records its own run and answers --version and help.
const fakeSwiftTool = `#!/usr/bin/env bash
set -eu
scratch='' release=0 show=0 call="$1" previous=''
for arg in "$@"; do
  case "$previous" in
  --scratch-path) scratch="$arg" ;;
  -c) [[ $arg != release ]] || release=1 ;;
  esac
  case "$arg" in
  --show-bin-path) show=1 ;;
  dump-package | describe | resolve) call="$arg" ;;
  esac
  previous="$arg"
done
case "$1" in
build)
  if ((show)); then call=bin-path; elif ((release)); then call=release; fi
  ;;
esac
echo "$call" >> "$TRACE"
case "$call" in
--version) echo 'Apple Swift version 6.0.3 (swiftlang-6.0.3.1.10 clang-1600.0.30.1)' ;;
dump-package)
  echo '{ "dependencies" : ['
  echo '] }'
  ;;
describe)
  products='' sep=''
  for name in $PRODUCTS; do
    case "$name" in second | alias) target=AnotherCLI ;; *) target=$name ;; esac
    products+="$sep{\"name\":\"$name\",\"targets\":[\"$target\"],\"type\":{\"executable\":null}}"
    sep=,
  done
  target='{"name":"%s","path":"%s","sources":["ProgramVersion.swift","main.swift"],"type":"executable"}'
  printf '{"products":[%s],"targets":[%s,%s]}\n' "$products" \
    "$(printf "$target" sample Sources/sample)" "$(printf "$target" AnotherCLI 'Tools/Other CLI')"
  ;;
release)
  mkdir -p "$scratch/release"
  for name in $PRODUCTS; do
    # A probe passes the product no variable of the build, so the fake build
    # writes the one that the product reads into it.
    printf '#!/bin/bash\nexport TRACE=%q\n' "$TRACE" > "$scratch/release/$name"
    cat >> "$scratch/release/$name" <<'PRODUCT'
name=${0##*/}
echo "$name $*" >> "$TRACE"
[ "$#" = 1 ] || exit 7
[ ! -f Package.swift ] || exit 8
case "$name" in second | alias) version=2.3.4 ;; *) version=1.2.3 ;; esac
case "$1" in
--version) ;;
-h | -\? | --help)
  printf '%s v%s\nSample utility\nexample.com/sample\n\nUsage\n  %s [options]\n\nOptions\n  -h, -?, --help  show this help\n' \
    "$name" "$version" "$name"
  exit 0 ;;
*) exit 7 ;;
esac
printf '%s v%s\n' "$name" "$version"
PRODUCT
    # The comment names the package that built the product.
    printf '# built in %s\n' "$(pwd -P)" >> "$scratch/release/$name"
    chmod +x "$scratch/release/$name"
  done
  ;;
bin-path) echo "$scratch/release" ;;
esac
`

// swiftFixture commits a package with three products across two executable
// targets, a library-only package, or an empty repository.
func swiftFixture(t *testing.T, kind string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "swift project")
	setVar(t, "SWIFT_BIN_HOME", filepath.Join(t.TempDir(), "bin"))
	setVar(t, "TRACE", filepath.Join(t.TempDir(), "trace"))
	setVar(t, "PRODUCTS", "")
	writeBuildFixture(t, getVar(t, "TRACE"), nil, 0o600)
	if kind == "bin" {
		setVar(t, "PRODUCTS", "sample")
	}
	writeSwiftPackage(t, dir, kind)
	return dir
}

// writeSwiftPackage writes and commits a Swift package of kind bin, lib or
// empty in dir.
func writeSwiftPackage(t *testing.T, dir, kind string) {
	t.Helper()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, ".gitignore"), mustRead(t, canonPath("stacks/swift/.gitignore")), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(1)+"- IE1: Keep this.\n"), 0o644)
	switch kind {
	case "bin":
		writeBuildFixture(t, filepath.Join(dir, "Package.swift"), []byte(swiftManifest), 0o644)
		guide := string(mustRead(t, canonPath("stacks/swift/gavel/development-guidelines.md")))
		_, example, found := strings.Cut(guide, "\n```swift\n")
		example, _, closed := strings.Cut(example, "\n```")
		if !found || !closed {
			t.Fatal("missing Swift version example")
		}
		// Every other argument prints a help that meets the help rules.
		example += `
let name = URL(fileURLWithPath: CommandLine.arguments[0]).lastPathComponent
print(
  "\(name) v\(programVersion)\nSample utility\nexample.com/sample\n\nUsage\n  \(name) [options]\n\n"
    + "Options\n  -h, -?, --help  show this help"
)`
		for path, version := range map[string]string{"Sources/sample": "1.2.3", "Tools/Other CLI": "2.3.4"} {
			writeBuildFixture(t, filepath.Join(dir, path, "main.swift"), []byte(example+"\n"), 0o644)
			writeBuildFixture(t, filepath.Join(dir, path, "ProgramVersion.swift"), []byte("let programVersion = \""+version+"\"\n"), 0o644)
		}
	case "lib":
		writeBuildFixture(t, filepath.Join(dir, "Package.swift"), []byte(swiftLibraryManifest), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "Sources/sample/Sample.swift"), []byte("/// Names the sample.\npublic let sampleName = \"sample\"\n"), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "Sources/sample/ProgramVersion.swift"), []byte("let libraryRevision = 7\n"), 0o644)
	}
	if kind != "empty" {
		writeBuildFixture(t, filepath.Join(dir, "Tests/sampleTests/SampleTests.swift"), []byte("import Testing\n\n@Test func smoke() {}\n"), 0o644)
	}
	gitCommitAll(t, dir)
}

func fakeSwift(t *testing.T, kind string) string {
	t.Helper()
	dir := swiftFixture(t, kind)
	setVar(t, "PATH", fakeBinDir(t, map[string]string{"swift": fakeSwiftTool})+":"+getVar(t, "PATH"))
	return dir
}

func swiftRun(t *testing.T, dir string, pass bool, args ...string) string {
	t.Helper()
	out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
	if (err == nil) != pass {
		t.Fatalf("build.sh %q: %v\n%s", args, err, out)
	}
	return out
}

// swiftTrace returns every recorded swift call and product run.
func swiftTrace(t *testing.T) string {
	t.Helper()
	return string(mustRead(t, getVar(t, "TRACE")))
}

// swiftPhases returns the recorded calls without the package inspection ones.
func swiftPhases(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	for line := range strings.Lines(swiftTrace(t)) {
		switch strings.TrimSpace(line) {
		case "--version", "dump-package", "describe":
		default:
			b.WriteString(line)
		}
	}
	return b.String()
}

func installedSwift(t *testing.T, name string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(getVar(t, "SWIFT_BIN_HOME"), name))
	return err == nil
}

// swiftPrivate returns the private install folder of the repository in dir.
func swiftPrivate(t *testing.T, dir string) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(getVar(t, "XDG_CACHE_HOME"), "gavel", "dev", filepath.Base(root)+"-"+hex.EncodeToString(sum[:])[:12])
}

// swiftProbes returns the trace of one product's version and help probes.
func swiftProbes(names ...string) string {
	var b strings.Builder
	for _, name := range names {
		for _, flag := range []string{"--version", "-h", "-?", "--help"} {
			fmt.Fprintf(&b, "%s %s\n", name, flag)
		}
	}
	return b.String()
}

// TestSwiftBuild is the one end-to-end Swift build: the launcher starts
// gavel, which runs SwiftPM, probes each product and installs an untagged
// build into the private folder. The Swift build's own cases are unit tests
// in internal/build.
func TestSwiftBuild(t *testing.T) {
	t.Parallel()
	master := string(masterScript(t))
	info, err := os.Stat(canonPath("build.sh"))
	lower := strings.ToLower(master)
	if err != nil || info.Mode()&0o111 == 0 || strings.Contains(master, "{{") || strings.Contains(master, "\nsource ") ||
		strings.Contains(lower, "govna") || strings.Contains(lower, "governa") {
		t.Fatal("expected standalone executable with gavel names")
	}
	if out, err := run(t, ".", "", "-n", canonPath("build.sh")); err != nil {
		t.Fatalf("bash syntax: %v: %s", err, out)
	}
	guide := string(mustRead(t, canonPath("stacks/swift/gavel/development-guidelines.md")))
	if !strings.Contains(guide, `let programVersion = "1.2.3"`) || strings.Contains(guide, "does not check a utility's") {
		t.Fatal("guide must specify the declaration and remove the version exemption")
	}
	if !strings.Contains(string(mustRead(t, canonPath("stacks/swift/.gitignore"))), "\n.env\n") {
		t.Fatal("ignore list lacks .env")
	}
	release := string(mustRead(t, canonPath("stacks/swift/gavel/build-release.md")))
	if strings.Contains(release, "./build.sh <product>") || strings.Contains(release, "named products") {
		t.Fatal("Swift guide still offers named builds")
	}
	dir := fakeSwift(t, "bin")
	setVar(t, "PRODUCTS", "sample second")
	out := swiftRun(t, dir, true)
	private := swiftPrivate(t, dir)
	want := "format\nbuild\ntest\nrelease\nbin-path\n" + swiftProbes("sample", "second")
	if swiftPhases(t) != want || !strings.Contains(out, "installed: "+filepath.Join(private, "sample")) ||
		!strings.Contains(out, "so the utilities in ") || installedSwift(t, "sample") {
		t.Fatal(out, swiftTrace(t))
	}
	for _, name := range []string{"sample", "second"} {
		if _, err := os.Stat(filepath.Join(private, name)); err != nil {
			t.Fatal(err)
		}
	}
}
