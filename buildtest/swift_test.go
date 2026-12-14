package buildtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const swiftManifest = `// swift-tools-version: 6.0
import PackageDescription

let package = Package(
  name: "sample",
  products: [.executable(name: "sample", targets: ["sample"])],
  targets: [
    .executableTarget(name: "sample"),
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
// PRODUCTS as the executable products, and builds each as a script that
// records its own run.
const fakeSwiftTool = `#!/usr/bin/env bash
set -eu
scratch='' flags='' release=0 show=0 call="$1" previous=''
for arg in "$@"; do
  case "$previous" in
  --scratch-path) scratch="$arg" ;;
  --product) flags+=" --product $arg" ;;
  -c) [[ $arg != release ]] || release=1 ;;
  esac
  case "$arg" in
  --verbose) flags+=" --verbose" ;;
  --show-bin-path) show=1 ;;
  dump-package | describe | resolve) call="$arg" ;;
  esac
  previous="$arg"
done
case "$1" in
*.swift) call=parse ;;
format) [[ "${2:-} ${3:-}" == 'lint --strict' ]] || call=format-loose ;;
build)
  if ((show)); then call=bin-path; elif ((release)); then call=release; fi
  ;;
esac
echo "$call$flags" >> "$TRACE"
if [[ $call == "$FAIL_PHASE" ]] && (($(grep -cx -- "$call" "$TRACE") > FAIL_SKIP)); then exit 3; fi
case "$call" in
--version) echo 'Apple Swift version 6.0.3 (swiftlang-6.0.3.1.10 clang-1600.0.30.1)' ;;
dump-package)
  echo '{ "dependencies" : ['
  [[ -z $DEPS ]] || echo '{ "identity" : "dep" }'
  echo '] }'
  ;;
describe) for name in $PRODUCTS; do echo "$name"; done ;;
parse) while IFS= read -r name; do [[ -z $name ]] || printf '%s\0' "$name"; done ;;
release)
  mkdir -p "$scratch/release"
  for name in $PRODUCTS; do
    printf '#!/bin/sh\necho run-product >> "%s"\n' "$TRACE" > "$scratch/release/$name"
    chmod +x "$scratch/release/$name"
  done
  ;;
bin-path) echo "$scratch/release" ;;
esac
`

func swiftMaster(t *testing.T) []byte {
	t.Helper()
	return mustRead(t, canonPath("stacks/swift/build.sh"))
}

// swiftFixture commits a Swift repository: bin holds one executable product,
// lib a library, and empty no package and no Swift source.
func swiftFixture(t *testing.T, kind string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "swift project")
	t.Setenv("SWIFT_BIN_HOME", filepath.Join(t.TempDir(), "bin"))
	t.Setenv("GAVEL_SWIFT_PREP", "")
	t.Setenv("GAVEL_SWIFT_INSTALL", "")
	t.Setenv("TRACE", filepath.Join(t.TempDir(), "trace"))
	t.Setenv("FAIL_PHASE", "")
	t.Setenv("FAIL_SKIP", "0")
	t.Setenv("DEPS", "")
	t.Setenv("PRODUCTS", "")
	writeBuildFixture(t, os.Getenv("TRACE"), nil, 0o600)
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), swiftMaster(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, ".gitignore"), mustRead(t, canonPath("stacks/swift/.gitignore")), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(1)+"- IE1: Keep this.\n"), 0o644)
	switch kind {
	case "bin":
		t.Setenv("PRODUCTS", "sample")
		writeBuildFixture(t, filepath.Join(dir, "Package.swift"), []byte(swiftManifest), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "Sources/sample/main.swift"), []byte("print(\"sample\")\n"), 0o644)
	case "lib":
		writeBuildFixture(t, filepath.Join(dir, "Package.swift"), []byte(swiftLibraryManifest), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "Sources/sample/Sample.swift"), []byte("/// Names the sample.\npublic let sampleName = \"sample\"\n"), 0o644)
	}
	if kind != "empty" {
		writeBuildFixture(t, filepath.Join(dir, "Tests/sampleTests/SampleTests.swift"), []byte("import Testing\n\n@Test func smoke() {}\n"), 0o644)
	}
	gitCommitAll(t, dir)
	return dir
}

func fakeSwift(t *testing.T, kind string) string {
	t.Helper()
	dir := swiftFixture(t, kind)
	t.Setenv("PATH", fakeBinDir(t, map[string]string{"swift": fakeSwiftTool})+":"+os.Getenv("PATH"))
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
	return string(mustRead(t, os.Getenv("TRACE")))
}

// swiftPhases returns the recorded calls without the package inspection ones.
func swiftPhases(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	for line := range strings.Lines(swiftTrace(t)) {
		switch strings.TrimSpace(line) {
		case "--version", "dump-package", "describe", "parse":
		default:
			b.WriteString(line)
		}
	}
	return b.String()
}

func clearSwiftTrace(t *testing.T) {
	t.Helper()
	writeBuildFixture(t, os.Getenv("TRACE"), nil, 0o600)
}

func installedSwift(t *testing.T, name string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(os.Getenv("SWIFT_BIN_HOME"), name))
	return err == nil
}

func TestSwiftBuild(t *testing.T) {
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
	if !strings.Contains(guide, "\n- `build.sh` does not check a utility's `--version` output.\n") {
		t.Fatal("guide lacks the version line")
	}
	if !strings.Contains(string(mustRead(t, canonPath("stacks/swift/.gitignore"))), "\n.env\n") {
		t.Fatal("ignore list lacks .env")
	}
	for _, kind := range []string{"bin", "lib"} {
		t.Run(kind, func(t *testing.T) {
			dir := fakeSwift(t, kind)
			gitFixture(t, dir, "tag", "v0.1.0")
			want := "format\nbuild\ntest\nrelease\n"
			if kind == "bin" {
				t.Setenv("PRODUCTS", "sample second")
				want += "bin-path\n"
			}
			out := swiftRun(t, dir, true)
			if swiftPhases(t) != want || installedSwift(t, "sample") != (kind == "bin") || installedSwift(t, "second") != (kind == "bin") {
				t.Fatal(out, swiftTrace(t))
			}
			if !strings.HasSuffix(out, "\nNext: ./build.sh prep v0.1.1 \"<release message>\"\n") ||
				strings.Contains(out, "--tree") || strings.Contains(out, "elease, run") || strings.Contains(out, "to release") {
				t.Fatal(out)
			}
		})
	}
}

func TestSwiftVerbose(t *testing.T) {
	for _, flag := range []string{"-v", "--verbose"} {
		t.Run(flag, func(t *testing.T) {
			dir := fakeSwift(t, "bin")
			t.Setenv("PRODUCTS", "sample second")
			swiftRun(t, dir, true, flag)
			want := "format\nbuild --verbose\ntest --verbose\nrelease --verbose\nbin-path --verbose\n"
			if swiftPhases(t) != want || !installedSwift(t, "sample") || !installedSwift(t, "second") {
				t.Fatal(swiftTrace(t))
			}
		})
	}
}

func checkSwiftBuildRefusal(t *testing.T, dir, want string, args ...string) {
	t.Helper()
	bin := filepath.Dir(os.Getenv("SWIFT_BIN_HOME"))
	before, installed := pathSnapshot(t, dir), pathSnapshot(t, bin)
	out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
	if buildExitCode(t, err) != 2 || !strings.Contains(out, want) {
		t.Errorf("%q: want exit 2 and %q, got %v: %s", args, want, err, out)
	}
	_, advice, _ := strings.Cut(out, "; use ")
	for word := range strings.FieldsSeq(advice) {
		if strings.Trim(word, ",.") == "--" {
			t.Errorf("%q: obsolete delimiter in option advice: %s", args, out)
		}
	}
	if strings.Count(out, "\n") != 1 || swiftTrace(t) != "" {
		t.Errorf("%q: expected only a usage error, got %s %s", args, out, swiftTrace(t))
	}
	if before != pathSnapshot(t, dir) || installed != pathSnapshot(t, bin) {
		t.Errorf("%q: changed the repository or installation", args)
	}
}

func TestSwiftRejectProductArguments(t *testing.T) {
	const full = "run ./build.sh without product names"
	const markdown = "run ./build.sh --markdown without product names"
	dir := fakeSwift(t, "bin")
	t.Setenv("PRODUCTS", "fit update")
	writeBuildFixture(t, filepath.Join(dir, "gavel/children.txt"), []byte("gavel-children-v1\n../child\n"), 0o644)
	child := filepath.Join(filepath.Dir(dir), "child")
	writeBuildFixture(t, filepath.Join(child, "build.sh"), swiftMaster(t), 0o755)
	gitCommitAll(t, child)
	bin := os.Getenv("SWIFT_BIN_HOME")
	writeBuildFixture(t, filepath.Join(bin, "fit"), []byte("previous"), 0o755)
	for _, args := range [][]string{
		{"update"}, {"fit"}, {"fit", "update"}, {"fit", "release message"}, {"update", "fit"},
		{"-v", "update"}, {"update", "--verbose"},
		{"unknown"}, {"fit", "unknown"}, {"fit", "fit"}, {""}, {"fit,update"},
	} {
		checkSwiftBuildRefusal(t, dir, full, args...)
	}
	checkSwiftBuildRefusal(t, dir, markdown, "-m", "fit")
	checkSwiftBuildRefusal(t, dir, markdown, "--markdown", "update")
	checkSwiftBuildRefusal(t, dir, markdown, "fit", "-m")
	checkSwiftBuildRefusal(t, dir, "help flags must be used by themselves", "--help", "fit")
	for _, args := range [][]string{{"--"}, {"--", "fit"}, {"--", "-name"}, {"--unknown"}} {
		checkSwiftBuildRefusal(t, dir, "unsupported option", args...)
	}
}

func TestSwiftBuildHelp(t *testing.T) {
	dir := fakeSwift(t, "bin")
	for _, flag := range []string{"-h", "-?", "--help"} {
		out := swiftRun(t, dir, true, flag)
		for _, text := range []string{"-v, --verbose", "-m, --markdown", "-h, -?, --help"} {
			if !strings.Contains(out, text) {
				t.Fatalf("%s missing %q: %s", flag, text, out)
			}
		}
		if strings.Contains(out, "[product") || strings.Contains(out, "\n  -- ") || strings.Contains(out, "With products") {
			t.Error(out)
		}
	}
	guide := string(mustRead(t, canonPath("stacks/swift/gavel/build-release.md")))
	if strings.Contains(guide, "./build.sh <product>") || strings.Contains(guide, "named products") {
		t.Error("Swift guide still offers named builds")
	}
	master := string(swiftMaster(t))
	for _, old := range []string{"_available_products", "_normalize_selection", "_swift_selected", "selected_count",
		"requested_count", "--product", "scoped build", "named products", "selected Swift"} {
		if strings.Contains(master, old) {
			t.Errorf("Swift master retains %q", old)
		}
	}
}

func TestSwiftMarkdown(t *testing.T) {
	for _, flag := range []string{"-m", "--markdown"} {
		t.Run(flag, func(t *testing.T) {
			dir := fakeSwift(t, "bin")
			// A full build would stop at the missing child.
			writeBuildFixture(t, filepath.Join(dir, "gavel/children.txt"), []byte("gavel-children-v1\n../child\n"), 0o644)
			gitCommitAll(t, dir)
			plan := filepath.Join(dir, "plan.md")
			line := "- IE1: " + strings.Repeat("word ", 20) + "end"
			writeBuildFixture(t, plan, []byte(planHead(1)+line+"\n"), 0o644)
			swiftRun(t, dir, true, flag)
			appendFixtureLine(t, plan, line+"x")
			if out := swiftRun(t, dir, false, flag); !strings.Contains(out, "111 characters") {
				t.Fatal(out)
			}
			writeBuildFixture(t, plan, []byte(planHead(1)), 0o644)
			appendFixtureLine(t, filepath.Join(dir, "Sources/sample/main.swift"), "// changed")
			if out := swiftRun(t, dir, false, flag); !strings.Contains(out, "covers Markdown-only changes") {
				t.Fatal(out)
			}
			if swiftTrace(t) != "" {
				t.Fatal("Markdown mode ran swift", swiftTrace(t))
			}
		})
	}
}

func TestSwiftNoPackage(t *testing.T) {
	dir := fakeSwift(t, "empty")
	gitFixture(t, dir, "tag", "v0.1.0")
	out := swiftRun(t, dir, true)
	if !strings.Contains(out, "Skip Swift steps") || !strings.Contains(out, "./build.sh prep v0.1.1") {
		t.Fatal(out)
	}
	checkSwiftBuildRefusal(t, dir, "run ./build.sh without product names", "sample")
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(1)+"- IE1: "+strings.Repeat("word ", 20)+"endx\n"), 0o644)
	swiftRun(t, dir, false)
	if swiftTrace(t) != "" {
		t.Fatal("ran swift without a package", swiftTrace(t))
	}
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(1)), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "Sources/sample/main.swift"), []byte("print(\"sample\")\n"), 0o644)
	if out := swiftRun(t, dir, false); !strings.Contains(out, "Package.swift is missing") {
		t.Fatal(out)
	}
}

func TestSwiftSandbox(t *testing.T) {
	dir := fakeSwift(t, "bin")
	installed := filepath.Join(os.Getenv("SWIFT_BIN_HOME"), "sample")
	writeBuildFixture(t, installed, []byte("installed earlier"), 0o755)
	installed, err := filepath.EvalSymlinks(installed)
	if err != nil {
		t.Fatal(err)
	}
	out, err := run(t, dir, "", "-c", `source ./build.sh
_emit_prep_hint() { printf 'sandbox holds: %s\n' "$_install_root"/*; }
CODEX_SANDBOX=seatbelt main`)
	for _, want := range []string{"gavel-sandbox-install/sample\n", "not updated: \"" + installed + "\"", "installed commands were not updated", "--disable-sandbox"} {
		if err != nil || !strings.Contains(out, want) {
			t.Fatalf("%v: want %q in %s", err, want, out)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(installed))
	if err != nil || len(entries) != 1 || string(mustRead(t, installed)) != "installed earlier" {
		t.Fatal("sandbox build changed the real install folder", err, entries)
	}
}

func TestSwiftMessages(t *testing.T) {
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
	dir := fakeSwift(t, "bin")
	for _, file := range []string{"ac3-parse.md", "ac12-mac.md"} {
		writeBuildFixture(t, filepath.Join(dir, "gavel", file), []byte("plan"), 0o644)
	}
	plan := planHead(1) + "- IE1: Keep this.\n  → gavel/ac3-parse.md\n"
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(plan), 0o644)
	before := pathSnapshot(t, dir)
	swiftRun(t, dir, false, "prep", "v1.0.0", "missing AC4")
	msg := "Fix MAC12 parse (AC3)"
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
	dir := fakeSwift(t, "bin")
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-one.md"), []byte("plan"), 0o644)
	out := swiftRun(t, dir, true, "prep", "-B", "v1.0.0", "update AC1")
	if swiftPhases(t) != "" || installedSwift(t, "sample") || len(releaseCommand(t, out)) != 3 {
		t.Fatal(out, swiftTrace(t))
	}
}

func TestSwiftResolution(t *testing.T) {
	dir := fakeSwift(t, "bin")
	t.Setenv("DEPS", "1")
	before := pathSnapshot(t, dir, ".git")
	if out := swiftRun(t, dir, false, "prep", "v1.0.0", "update"); !strings.Contains(out, "Package.resolved is required") ||
		before != pathSnapshot(t, dir, ".git") {
		t.Fatal(out)
	}
	swiftRun(t, dir, true, "prep", "-n", "v1.0.0", "update")
	// The manifest check passes, then the dump for the dependency scan fails.
	t.Setenv("FAIL_PHASE", "dump-package")
	t.Setenv("FAIL_SKIP", "1")
	for _, flag := range []string{"-B", "--no-build"} {
		clearSwiftTrace(t)
		out := swiftRun(t, dir, false, "prep", flag, "v1.0.0", "update")
		if !strings.Contains(out, "read the package manifest failed") || strings.Contains(out, "it overwrites them") ||
			before != pathSnapshot(t, dir, ".git") {
			t.Fatal(out)
		}
	}
	t.Setenv("FAIL_SKIP", "0")
	writeBuildFixture(t, filepath.Join(dir, "Package.resolved"), []byte("{}\n"), 0o644)
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "pin")
	before = pathSnapshot(t, dir, ".git")
	t.Setenv("FAIL_PHASE", "resolve")
	out := swiftRun(t, dir, false, "prep", "v1.0.0", "update")
	if !strings.Contains(out, "Package.resolved is stale") || strings.Contains(out, "it overwrites them") || before != pathSnapshot(t, dir, ".git") {
		t.Fatal(out)
	}
	t.Setenv("FAIL_PHASE", "")
	clearSwiftTrace(t)
	out = swiftRun(t, dir, true, "prep", "v1.0.0", "update")
	if swiftPhases(t) != "resolve\nformat\nbuild\ntest\nrelease\nformat\nbuild\ntest\nrelease\nbin-path\n" ||
		!strings.Contains(out, "--force-resolved-versions") {
		t.Fatal(out, swiftTrace(t))
	}
}

func TestSwiftRestore(t *testing.T) {
	dir := fakeSwift(t, "bin")
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-two words.md"), []byte("local plan"), 0o644)
	appendFixtureLine(t, filepath.Join(dir, "CHANGELOG.md"), "| 0.9.0 | local row |")
	writeBuildFixture(t, filepath.Join(dir, "notes"), []byte("unrelated"), 0o644)
	before := pathSnapshot(t, dir, ".git")
	t.Setenv("FAIL_PHASE", "test")
	out := swiftRun(t, dir, false, "prep", "v1.0.0", "update AC1")
	if strings.Contains(out, "it overwrites them") || before != pathSnapshot(t, dir, ".git") {
		t.Fatal("a failure before the writes changed files or printed a restore command", out)
	}
	t.Setenv("FAIL_PHASE", "bin-path")
	out = swiftRun(t, dir, false, "prep", "v1.0.0", "update AC1")
	_, hint, found := strings.Cut(out, "it overwrites them:\n")
	if !found || !strings.Contains(hint, "git --literal-pathspecs restore") || before == pathSnapshot(t, dir, ".git") {
		t.Fatal(out)
	}
	if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
		t.Fatalf("%s: %v %s", out, err, got)
	}
}

// TestSwiftInterruptedPrep interrupts prep during the build after its writes,
// and after that build, with and without the builds.
func TestSwiftInterruptedPrep(t *testing.T) {
	for name, script := range map[string]string{
		"install":  `_install_products() { kill -TERM "$BASHPID"; }; main prep v1.0.0 'update AC1'`,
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
			// Only the finished build installed a product; the report names it.
			_, listed, reported := strings.Cut(rest, "executables installed before interruption or failure:\n")
			if reported != (name == "verify") || reported && !strings.HasSuffix(strings.TrimSpace(listed), "/bin/sample\"") {
				t.Fatal(out)
			}
			if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
				t.Fatalf("%s: %v %s", out, err, got)
			}
		})
	}
}

func TestSwiftDetached(t *testing.T) {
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
	for _, kind := range []string{"lib", "bin"} {
		t.Run(kind, func(t *testing.T) {
			dir := fakeSwift(t, kind)
			if kind == "bin" {
				t.Setenv("PRODUCTS", "sample second")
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
			want := "format\nbuild\ntest\nrelease\nformat\nbuild\ntest\nrelease\n"
			if kind == "bin" {
				want += "bin-path\n"
			}
			if swiftPhases(t) != want || installedSwift(t, "sample") != (kind == "bin") ||
				installedSwift(t, "second") != (kind == "bin") || strings.Contains(trace, "run-product") {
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
	testCorruptedRelease(t, func(t *testing.T, dir, version, message string) string {
		remote := prepareUnbornReleaseFixture(t, dir, version, message)
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), swiftMaster(t), 0o755)
		return remote
	})
}

func TestSwiftChildren(t *testing.T) {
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
	if out := swiftRun(t, dir, false); !strings.Contains(out, "child ../child is missing") || swiftTrace(t) != "" {
		t.Fatal(out, swiftTrace(t))
	}
	writeBuildFixture(t, filepath.Join(child, "build.sh"), []byte("wrong"), 0o755)
	swiftRun(t, dir, false)
	writeBuildFixture(t, filepath.Join(child, "build.sh"), swiftMaster(t), 0o755)
	writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	gitCommitAll(t, child)
	clearSwiftTrace(t)
	if out := swiftRun(t, dir, true); !strings.Contains(out, "Build child repository ../child") ||
		!strings.Contains(out, "Build child repository ../second") || strings.Count(out, "Skip Swift steps") != 2 ||
		strings.LastIndex(out, "Skip Swift steps") > strings.Index(out, "Check Swift formatting") {
		t.Fatal(out)
	}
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

func TestSwiftDocs(t *testing.T) {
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

// TestSwiftOfflineSmoke uses the installed Swift toolchain only on an explicit opt-in.
func TestSwiftOfflineSmoke(t *testing.T) {
	if os.Getenv("GAVEL_SWIFT_SMOKE") != "1" {
		t.Skip("opt in with GAVEL_SWIFT_SMOKE=1 for the real Swift check")
	}
	for _, kind := range []string{"bin", "lib"} {
		t.Run(kind, func(t *testing.T) {
			dir := swiftFixture(t, kind)
			out := swiftRun(t, dir, true)
			if installedSwift(t, "sample") != (kind == "bin") {
				t.Fatal("unexpected installation", out)
			}
		})
	}
}
