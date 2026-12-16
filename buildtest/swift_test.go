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
// fails the call that FAIL_PHASE names after FAIL_SKIP such calls, lists
// PRODUCTS as the executable products in describe's JSON, and builds each as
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
if [[ $call == "$FAIL_PHASE" ]] && (($(grep -cx -- "$call" "$TRACE") > FAIL_SKIP)); then exit 3; fi
case "$call" in
--version) echo 'Apple Swift version 6.0.3 (swiftlang-6.0.3.1.10 clang-1600.0.30.1)' ;;
dump-package)
  echo '{ "dependencies" : ['
  [[ -z $DEPS ]] || echo '{ "identity" : "dep" }'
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
    cat > "$scratch/release/$name" <<'PRODUCT'
#!/bin/sh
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
if [ -n "${VERSION_FIXTURE:-}" ]; then exec "$VERSION_FIXTURE" "$name"; fi
if [ "$FAIL_PHASE" = probe ] && [ "$(grep -cx "$name --version" "$TRACE")" -gt "$FAIL_SKIP" ]; then exit 3; fi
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

// swiftMaster returns the Swift build.sh master with its launcher pinned to
// the gavel that TestMain builds.
func swiftMaster(t *testing.T) []byte {
	t.Helper()
	return pinForTest(t, mustRead(t, canonPath("stacks/swift/build.sh")))
}

// swiftFixture commits a package with three products across two executable
// targets, a library-only package, or an empty repository.
func swiftFixture(t *testing.T, kind string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "swift project")
	setVar(t, "SWIFT_BIN_HOME", filepath.Join(t.TempDir(), "bin"))
	setVar(t, "GAVEL_SWIFT_PREP", "")
	setVar(t, "GAVEL_SWIFT_INSTALL", "")
	setVar(t, "TRACE", filepath.Join(t.TempDir(), "trace"))
	setVar(t, "FAIL_PHASE", "")
	setVar(t, "FAIL_SKIP", "0")
	setVar(t, "DEPS", "")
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
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), swiftMaster(t), 0o755)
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

func clearSwiftTrace(t *testing.T) {
	t.Helper()
	writeBuildFixture(t, getVar(t, "TRACE"), nil, 0o600)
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
	master := string(swiftMaster(t))
	info, err := os.Stat(canonPath("stacks/swift/build.sh"))
	lower := strings.ToLower(master)
	if err != nil || info.Mode()&0o111 == 0 || strings.Contains(master, "{{") || strings.Contains(master, "\nsource ") ||
		strings.Contains(lower, "govna") || strings.Contains(lower, "governa") {
		t.Fatal("expected standalone executable with gavel names")
	}
	if out, err := run(t, ".", "", "-n", canonPath("stacks/swift/build.sh")); err != nil {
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

func TestSwiftMessages(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	before := pathSnapshot(t, dir)
	checkInvalidMessages(t, dir, "v1.0.0", "-B")
	for _, tag := range []string{"v1.02.3", "v01.0.0", "v1.2.3\n", "1.2.3", "v1.0.0-beta"} {
		for _, flag := range []string{"-n", "-B"} {
			if out := swiftRun(t, dir, false, "prep", flag, tag, "update"); !strings.Contains(out, "strict vMAJOR.MINOR.PATCH") {
				t.Fatal(out)
			}
		}
		out, err := run(t, dir, "", "-c", `source ./build.sh; rel_main "$1" update --tree=wrong -y`, "fixture", tag)
		if err == nil || !strings.Contains(out, "strict vMAJOR.MINOR.PATCH") {
			t.Fatal(out)
		}
	}
	for _, args := range [][]string{{"prep", "-x", "v1.0.0", "update"}, {"prep", "v1.0.0"}, {"prep", "-t", "token", "v1.0.0", "update"}} {
		if _, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...); buildExitCode(t, err) != 2 {
			t.Fatal(args, err)
		}
	}
	msg := strings.Repeat("x", 78) + "é"
	swiftRun(t, dir, true, "prep", "-n", "v1.0.0", msg)
	if before != pathSnapshot(t, dir) || swiftTrace(t) != "" {
		t.Fatal("refusal or dry run changed the repository or ran swift", swiftTrace(t))
	}
}

func TestSwiftPlans(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	for _, file := range []string{"ac3-parse.md", "ac12-mac.md"} {
		writeBuildFixture(t, filepath.Join(dir, "gavel", file), []byte("plan"), 0o644)
	}
	plan := planHead(1) + "- IE1: Keep this.\n  → gavel/ac3-parse.md\n"
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(plan), 0o644)
	before := pathSnapshot(t, dir)
	swiftRun(t, dir, false, "prep", "v1.0.0", "missing AC4")
	msg := "Fix MAC12 parse (AC3)"
	versionFile := filepath.Join(dir, "Sources/sample/ProgramVersion.swift")
	versionBefore := string(mustRead(t, versionFile))
	_, out, listed := strings.Cut(swiftRun(t, dir, true, "prep", "-n", "v1.0.0", msg), "version bumps:\n")
	if !listed || !strings.Contains(out, "CHANGELOG.md: | 1.0.0 | "+msg+" |\n") || !strings.Contains(out, "gavel/ac3-parse.md\n") {
		t.Fatal(out)
	}
	for _, bad := range []string{"ac12", "plan.md", "--tree", "elease"} {
		if strings.Contains(out, bad) {
			t.Fatalf("dry run names %q: %s", bad, out)
		}
	}
	if before != pathSnapshot(t, dir) || swiftTrace(t) != "" {
		t.Fatal("dry run or missing plan wrote files or ran swift", swiftTrace(t))
	}
	swiftRun(t, dir, true, "prep", "v1.0.0", msg)
	if strings.Count(swiftTrace(t), "sample --version\n") != 2 || string(mustRead(t, versionFile)) != versionBefore {
		t.Fatal("prep must verify the declared utility version in both builds", swiftTrace(t))
	}
	if plan != string(mustRead(t, filepath.Join(dir, "plan.md"))) {
		t.Fatal("plan changed")
	}
	if _, err := os.Stat(filepath.Join(dir, "gavel/ac3-parse.md")); !os.IsNotExist(err) {
		t.Fatal("selected plan remains")
	}
	mustRead(t, filepath.Join(dir, "gavel/ac12-mac.md"))
	if !strings.Contains(string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))), "| 1.0.0 | "+msg+" |\n") {
		t.Fatal("CHANGELOG row missing")
	}
}

func TestSwiftPlanCheck(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-one.md"), []byte("plan"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(1)+"- IE1: "+strings.Repeat("word ", 20)+"endx\n"), 0o644)
	before := pathSnapshot(t, dir)
	for _, flags := range [][]string{nil, {"-n"}, {"--dry-run"}, {"-B"}, {"--no-build"}} {
		args := append(append([]string{"prep"}, flags...), "v1.0.0", "update AC1")
		if out := swiftRun(t, dir, false, args...); !strings.Contains(out, "111 characters") {
			t.Fatal(args, out)
		}
	}
	if before != pathSnapshot(t, dir) || swiftTrace(t) != "" {
		t.Fatal("refused prep wrote files or ran swift", swiftTrace(t))
	}
}

func TestSwiftNoBuild(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-one.md"), []byte("plan"), 0o644)
	out := swiftRun(t, dir, true, "prep", "-B", "v1.0.0", "update AC1")
	if swiftPhases(t) != "" || installedSwift(t, "sample") || len(releaseCommand(t, out)) != 3 {
		t.Fatal(out, swiftTrace(t))
	}
}

func TestSwiftResolution(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	setVar(t, "DEPS", "1")
	before := pathSnapshot(t, dir, ".git")
	if out := swiftRun(t, dir, false, "prep", "v1.0.0", "update"); !strings.Contains(out, "Package.resolved is required") ||
		before != pathSnapshot(t, dir, ".git") {
		t.Fatal(out)
	}
	swiftRun(t, dir, true, "prep", "-n", "v1.0.0", "update")
	// The manifest check passes, then the dump for the dependency scan fails.
	setVar(t, "FAIL_PHASE", "dump-package")
	setVar(t, "FAIL_SKIP", "1")
	for _, flag := range []string{"-B", "--no-build"} {
		clearSwiftTrace(t)
		out := swiftRun(t, dir, false, "prep", flag, "v1.0.0", "update")
		if !strings.Contains(out, "read the package manifest failed") || strings.Contains(out, "it overwrites them") ||
			before != pathSnapshot(t, dir, ".git") {
			t.Fatal(out)
		}
	}
	setVar(t, "FAIL_SKIP", "0")
	writeBuildFixture(t, filepath.Join(dir, "Package.resolved"), []byte("{}\n"), 0o644)
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "pin")
	before = pathSnapshot(t, dir, ".git")
	setVar(t, "FAIL_PHASE", "resolve")
	out := swiftRun(t, dir, false, "prep", "v1.0.0", "update")
	if !strings.Contains(out, "Package.resolved is stale") || strings.Contains(out, "it overwrites them") || before != pathSnapshot(t, dir, ".git") {
		t.Fatal(out)
	}
	setVar(t, "FAIL_PHASE", "")
	clearSwiftTrace(t)
	out = swiftRun(t, dir, true, "prep", "v1.0.0", "update")
	pass := "format\nbuild\ntest\nrelease\nbin-path\n" + swiftProbes("sample")
	if swiftPhases(t) != "resolve\n"+pass+pass ||
		!strings.Contains(out, "--force-resolved-versions") {
		t.Fatal(out, swiftTrace(t))
	}
}

func TestSwiftRestore(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-two words.md"), []byte("local plan"), 0o644)
	appendFixtureLine(t, filepath.Join(dir, "CHANGELOG.md"), "| 0.9.0 | local row |")
	writeBuildFixture(t, filepath.Join(dir, "notes"), []byte("unrelated"), 0o644)
	before := pathSnapshot(t, dir, ".git")
	setVar(t, "FAIL_PHASE", "test")
	out := swiftRun(t, dir, false, "prep", "v1.0.0", "update AC1")
	if strings.Contains(out, "it overwrites them") || before != pathSnapshot(t, dir, ".git") {
		t.Fatal("a failure before the writes changed files or printed a restore command", out)
	}
	setVar(t, "FAIL_PHASE", "probe")
	setVar(t, "FAIL_SKIP", "1")
	clearSwiftTrace(t)
	out = swiftRun(t, dir, false, "prep", "v1.0.0", "update AC1")
	_, hint, found := strings.Cut(out, "it overwrites them:\n")
	if !found || !strings.Contains(out, "utility sample: --version failed with exit status 3") || !strings.Contains(hint, "git --literal-pathspecs restore") || before == pathSnapshot(t, dir, ".git") {
		t.Fatal(out)
	}
	if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
		t.Fatalf("%s: %v %s", out, err, got)
	}
}

// TestSwiftInterruptedPrep interrupts prep after the build that follows its
// writes, with and without the builds. The interrupt during that build is
// the prep-interrupt case of TestVersionProbeDeadline.
func TestSwiftInterruptedPrep(t *testing.T) {
	t.Parallel()
	for name, script := range map[string]string{
		"verify":   `_prep_plan_verify() { kill -TERM "$BASHPID"; }; main prep v1.0.0 'update AC1'`,
		"no build": `_prep_plan_verify() { kill -TERM "$BASHPID"; }; main prep -B v1.0.0 'update AC1'`,
		"report":   `_prep_emit_package_report() { kill -TERM "$BASHPID"; }; main prep -B v1.0.0 'update AC1'`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := fakeSwift(t, "bin")
			writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-one.md"), []byte("local plan"), 0o644)
			before := pathSnapshot(t, dir, ".git")
			out, err := run(t, dir, "", "-c", "source ./build.sh\n"+script)
			_, hint, found := strings.Cut(out, "it overwrites them:\n")
			hint, rest, _ := strings.Cut(hint, "\n")
			if !found || buildExitCode(t, err) != 143 || before == pathSnapshot(t, dir, ".git") {
				t.Fatal(out, err)
			}
			// Each build reports its own installs, so prep lists none.
			if strings.Contains(rest, "executables installed before interruption or failure") {
				t.Fatal(out)
			}
			if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
				t.Fatalf("%s: %v %s", out, err, got)
			}
		})
	}
}

func TestSwiftDetached(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	gitFixture(t, dir, "checkout", "--detach", "-q")
	before := pathSnapshot(t, dir, ".git")
	for _, action := range []string{"prep", "release"} {
		args := []string{"prep", "v1.0.0", "update"}
		if action == "release" {
			args = []string{"v1.0.0", "update", "--tree=wrong"}
		}
		if out := swiftRun(t, dir, false, args...); !strings.Contains(out, action+": HEAD is detached") ||
			!strings.Contains(out, "rerun the "+action+" command") {
			t.Fatal(out)
		}
	}
	if before != pathSnapshot(t, dir, ".git") || swiftTrace(t) != "" {
		t.Fatal("a refusal wrote files or ran swift")
	}
}

func TestSwiftRelease(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"lib", "bin"} {
		t.Run(kind, func(t *testing.T) {
			dir := fakeSwift(t, kind)
			if kind == "bin" {
				setVar(t, "PRODUCTS", "sample second")
			}
			remote := filepath.Join(t.TempDir(), "origin.git")
			gitFixture(t, dir, "init", "--bare", "-q", remote)
			gitFixture(t, dir, "remote", "add", "origin", remote)
			if kind == "bin" {
				gitFixture(t, dir, "checkout", "-qb", "stable")
				gitFixture(t, dir, "update-ref", "refs/remotes/origin/stable", "HEAD")
				gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/stable")
			}
			writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-one.md"), []byte("plan"), 0o644)
			msg := strings.Repeat("x", 74) + "é AC1"
			prep := []string{"prep", "v1.0.0", msg}
			gitFixture(t, dir, "checkout", "-qb", "wrong")
			before := pathSnapshot(t, dir, ".git")
			if out := swiftRun(t, dir, false, prep...); !strings.Contains(out, "not the release branch") ||
				before != pathSnapshot(t, dir, ".git") || swiftTrace(t) != "" {
				t.Fatal(out)
			}
			gitFixture(t, dir, "checkout", "-q", "-")
			out := swiftRun(t, dir, true, prep...)
			command := releaseCommand(t, out)
			if len(command) != 3 || command[2] != "--tree="+preparedTree(t, dir) || strings.Count(out, "./build.sh v1.0.0") != 1 {
				t.Fatal(command, out)
			}
			trace := swiftTrace(t)
			pass := "format\nbuild\ntest\nrelease\n"
			if kind == "bin" {
				pass += "bin-path\n" + swiftProbes("sample", "second")
			}
			// The build after prep's writes is no release commit, so it installs
			// into the private folder.
			_, err := os.Stat(filepath.Join(swiftPrivate(t, dir), "second"))
			if swiftPhases(t) != pass+pass || installedSwift(t, "sample") || (err == nil) != (kind == "bin") {
				t.Fatal(trace)
			}
			swiftRun(t, dir, false, command[0], msg, "-y")
			swiftRun(t, dir, false, command[0], msg, "--tree=wrong", "-y")
			gitFixture(t, dir, "checkout", "-qb", "other")
			if out := swiftRun(t, dir, false, command...); !strings.Contains(out, "not the release branch") {
				t.Fatal(out)
			}
			gitFixture(t, dir, "checkout", "-q", "-")
			extra := filepath.Join(dir, "extra")
			writeBuildFixture(t, extra, []byte("changed"), 0o644)
			if out := swiftRun(t, dir, false, command...); !strings.Contains(out, "differ from the tree") || strings.Contains(out, "Proceed") {
				t.Fatal(out)
			}
			if err := os.Remove(extra); err != nil {
				t.Fatal(err)
			}
			// Refuse tagging once after commit. Retry must reuse the verified commit.
			hook := filepath.Join(dir, ".git/hooks/reference-transaction")
			writeBuildFixture(t, hook, []byte("#!/bin/sh\nif [ \"$1\" = prepared ] && grep -q refs/tags; then exit 1; fi\nexit 0\n"), 0o755)
			args := append(command, "--yes")
			swiftRun(t, dir, false, args...)
			head := revParse(t, dir, "HEAD")
			if headMessage(t, dir) != msg || remoteRefs(t, remote) != "" {
				t.Fatal("commit or remote unexpected before retry")
			}
			if err := os.Remove(hook); err != nil {
				t.Fatal(err)
			}
			swiftRun(t, dir, true, args...)
			refs := remoteRefs(t, remote)
			if head != revParse(t, dir, "v1.0.0") || !strings.Contains(refs, "refs/tags/v1.0.0 "+head) ||
				!strings.Contains(refs, "refs/heads/") || swiftTrace(t) != trace {
				t.Fatal("retry changed the commit, ran swift or did not publish", refs)
			}
		})
	}
}

func TestSwiftCorruptRelease(t *testing.T) {
	t.Parallel()
	testCorruptedRelease(t, func(t *testing.T, dir, version, message string) string {
		remote := prepareUnbornReleaseFixture(t, dir, version, message)
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), swiftMaster(t), 0o755)
		return remote
	})
}

func TestSwiftChildren(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	child := filepath.Join(filepath.Dir(dir), "child")
	second := filepath.Join(filepath.Dir(dir), "second")
	manifest := filepath.Join(dir, "Package.swift")
	writeBuildFixture(t, filepath.Join(dir, "gavel/children.txt"), []byte("gavel-children-v1\n../child\n../second\n"), 0o644)
	writeBuildFixture(t, filepath.Join(second, "build.sh"), swiftMaster(t), 0o755)
	writeBuildFixture(t, filepath.Join(second, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	gitCommitAll(t, second)
	check := func(want ...string) {
		t.Helper()
		for _, args := range [][]string{{"prep", "-n", "v1.0.0", "message"}, {"v1.0.0", "message", "--tree=dummy", "-y"}} {
			out := swiftRun(t, dir, false, args...)
			for _, part := range want {
				if !strings.Contains(out, part) {
					t.Fatalf("want %q in %s", part, out)
				}
			}
		}
	}
	check("child ../child is missing")
	writeBuildFixture(t, filepath.Join(child, "build.sh"), swiftMaster(t), 0o755)
	writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	gitCommitAll(t, child)
	override := strings.Replace(swiftManifest, "  targets: [", "  dependencies: [.package(path: \"../child\")],\n  targets: [", 1)
	spread := strings.Replace(override, ".package(path: \"../child\")", ".package(\n      name: \"child\",\n      path: \"../second\"\n    )", 1)
	for _, tc := range []struct{ manifest, entry string }{{override, "../child"}, {spread, "../second"}} {
		writeBuildFixture(t, manifest, []byte(tc.manifest), 0o644)
		check("Package.swift .package(path:) ./"+tc.entry+" builds against declared child "+tc.entry,
			"give the dependency a version in Package.swift, and run swift package resolve")
	}
	// A comment line is no override.
	writeBuildFixture(t, manifest, []byte(swiftManifest+"  // .package(path: \"../child\")\n"), 0o644)
	swiftRun(t, dir, true, "prep", "-n", "v1.0.0", "message")
	writeBuildFixture(t, manifest, []byte(swiftManifest), 0o644)
	// The state file has the shape that Swift 6.4 writes for swift package edit --path.
	state := filepath.Join(dir, ".build/workspace-state.json")
	writeBuildFixture(t, state, []byte(`{
  "object" : {
    "dependencies" : [
      {
        "basedOn" : {
          "packageRef" : {
            "identity" : "kit",
            "name" : "kit"
          },
          "state" : {
            "name" : "sourceControlCheckout"
          }
        },
        "packageRef" : {
          "identity" : "kit",
          "name" : "kit"
        },
        "state" : {
          "name" : "edited",
          "path" : "`+child+`"
        },
        "subpath" : "kit"
      }
    ]
  },
  "version" : 7
}
`), 0o644)
	check("edited package kit (undo: swift package unedit kit) "+child+" builds against declared child ../child", "swift package resolve")
	if err := os.Remove(state); err != nil {
		t.Fatal(err)
	}
	writeBuildFixture(t, manifest, []byte(strings.Replace(override, "../child", "../other", 1)), 0o644)
	swiftRun(t, dir, true, "prep", "-n", "v1.0.0", "message")
	pointer := string(mustRead(t, filepath.Join(child, "AGENTS.md")))
	writeBuildFixture(t, filepath.Join(child, "CHANGELOG.md"), []byte("AC12\n"), 0o644)
	swiftRun(t, child, false, "-m")
	writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), []byte("\n"+pointer), 0o644)
	swiftRun(t, child, true, "-m")
}

// Prep with a clean, tagged child installs the child's product into the
// Swift bin folder and the parent's into the parent's private folder.
func TestSwiftChildInstall(t *testing.T) {
	t.Parallel()
	dir := fakeSwift(t, "bin")
	child := filepath.Join(filepath.Dir(dir), "child")
	writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	writeSwiftPackage(t, child, "bin")
	// A child repository allows no plan identifiers.
	if err := os.Remove(filepath.Join(child, "plan.md")); err != nil {
		t.Fatal(err)
	}
	gitCommitAll(t, child)
	gitFixture(t, child, "tag", "v0.1.0")
	writeBuildFixture(t, filepath.Join(dir, "gavel/children.txt"), []byte("gavel-children-v1\n../child\n"), 0o644)
	gitCommitAll(t, dir)
	out := swiftRun(t, dir, true, "prep", "v1.0.0", "message")
	// Each product names the package that built it.
	_, childErr := os.Stat(filepath.Join(swiftPrivate(t, child), "sample"))
	childRoot, err := filepath.EvalSymlinks(child)
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	shared := string(mustRead(t, filepath.Join(getVar(t, "SWIFT_BIN_HOME"), "sample")))
	private := string(mustRead(t, filepath.Join(swiftPrivate(t, dir), "sample")))
	if !strings.HasSuffix(shared, "# built in "+childRoot+"\n") || !strings.HasSuffix(private, "# built in "+root+"\n") ||
		childErr == nil {
		t.Fatalf("bin %q, parent %q, child private %v:\n%s", shared, private, childErr, out)
	}
}

func TestSwiftDocs(t *testing.T) {
	t.Parallel()
	readme := string(mustRead(t, "../README.md"))
	_, move, found := strings.Cut(readme, "\n## Moving from Govna\n")
	move, _, _ = strings.Cut(move, "\n## ")
	if !found || !strings.Contains(readme, "`gavel init swift`") || !strings.Contains(readme, "Swift from a root\n`Package.swift`") {
		t.Fatal("README does not cover Swift adoption or selection")
	}
	for _, want := range []string{
		"These steps cover Go, Rust, Swift and DOC.",
		"`canon/stacks/<stack>/gavel/` for Rust and Swift",
		"`canon/stacks/swift/build.sh`",
		"Add `.env` to `.gitignore` if it is missing. If Git already tracks a `.env` file, stop and ask the owner.\n",
	} {
		if !strings.Contains(move, want) {
			t.Fatalf("Moving from Govna lacks %q", want)
		}
	}
	for _, old := range []string{"Swift and DOC still need", "Swift still needs"} {
		if strings.Contains(readme, old) {
			t.Fatalf("README still says %q", old)
		}
	}
}

// TestSwiftOfflineSmoke uses the installed Swift toolchain only on an explicit
// opt-in. The real build's refusals are in internal/build's smoke test.
func TestSwiftOfflineSmoke(t *testing.T) {
	t.Parallel()
	if getVar(t, "GAVEL_SWIFT_SMOKE") != "1" {
		t.Skip("opt in with GAVEL_SWIFT_SMOKE=1 for the real Swift check")
	}
	for _, kind := range []string{"bin", "lib"} {
		t.Run(kind, func(t *testing.T) {
			dir := swiftFixture(t, kind)
			var out string
			if kind == "lib" {
				out = swiftRun(t, dir, true)
			} else {
				// The package has no tags. Both passes must validate the source versions.
				out = swiftRun(t, dir, true, "prep", "v3.0.0", "First release")
				if strings.Count(out, "==> Validate Swift executable versions") != 2 ||
					strings.Count(out, "==> Install Swift executables") != 1 {
					t.Fatal(out)
				}
			}
			// The untagged build after prep's writes installs into the private folder.
			private := swiftPrivate(t, dir)
			if _, err := os.Stat(filepath.Join(private, "sample")); (err == nil) != (kind == "bin") || installedSwift(t, "sample") {
				t.Fatal("unexpected installation", out)
			}
			if kind == "lib" {
				if strings.Contains(out, "Validate Swift executable versions") {
					t.Fatal(out)
				}
				return
			}
			for name, version := range map[string]string{"sample": "1.2.3", "second": "2.3.4", "alias": "2.3.4"} {
				for _, arg := range []string{"-v", "--version", "version"} {
					cmd := command(t, filepath.Join(private, name), arg)
					cmd.Dir = t.TempDir()
					if got, err := cmd.CombinedOutput(); err != nil || string(got) != name+" v"+version+"\n" {
						t.Fatalf("%s %s: %q, %v", name, arg, got, err)
					}
				}
			}
		})
	}
}
