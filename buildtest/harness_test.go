// Package buildtest tests gavel's Go build.sh master and gavel offline
// with temporary Git repositories, Bash 5 and fake tools.
// Ported from Govna's internal/buildtest.
package buildtest

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const sandboxMarker = "CODEX_SANDBOX"

// bash5 is the first Bash on PATH; every build script stops on an older one.
var bash5 string

// TestMain isolates every test from the host: a temp HOME, no global or system
// Git config, no Git repository variables, no BASH_ENV, and no outer
// CODEX_SANDBOX, so each fixture builds as an ordinary build unless a case
// sets the marker. New repositories start on main, the release branch.
func TestMain(m *testing.M) {
	for _, name := range []string{sandboxMarker, "BASH_ENV", "ENV", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_COMMON_DIR"} {
		os.Unsetenv(name)
	}
	if path, err := exec.LookPath("bash"); err == nil {
		if out, err := exec.Command(path, "-c", `printf '%s' "${BASH_VERSINFO[0]}"`).Output(); err == nil {
			if major, err := strconv.Atoi(string(out)); err == nil && major >= 5 {
				bash5 = path
			}
		}
	}
	home, err := os.MkdirTemp("", "buildtest-home.")
	if bash5 == "" || err != nil {
		fmt.Fprintln(os.Stderr, "buildtest: needs Bash 5.0 or later first on PATH and a temp folder:", err)
		os.Exit(1)
	}
	// The Go launcher runs the pinned gavel from its cache, so every build runs
	// this working tree's gavel, built once, placed there and first on PATH.
	bin := filepath.Join(home, "gavel-bin")
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "gavel"), "../cmd/gavel").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "buildtest: build gavel: %v\n%s", err, out)
		os.Exit(1)
	}
	out, err := exec.Command(filepath.Join(bin, "gavel"), "--version").Output()
	// A build from a changed checkout prints vX.Y.Z+dirty; the pin is the plain version.
	gavelVersion = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(string(out)), "gavel "), "+dirty")
	if err != nil || !strings.HasPrefix(gavelVersion, "v") {
		fmt.Fprintf(os.Stderr, "buildtest: gavel --version: %v %q\n", err, out)
		os.Exit(1)
	}
	cache := filepath.Join(home, ".cache")
	if err := seedLaunchCache(cache, filepath.Join(bin, "gavel")); err != nil {
		fmt.Fprintln(os.Stderr, "buildtest: seed the launcher cache:", err)
		os.Exit(1)
	}
	path, _ := os.LookupEnv("PATH")
	for name, value := range map[string]string{"HOME": home, "XDG_CONFIG_HOME": filepath.Join(home, ".config"), "XDG_CACHE_HOME": cache, "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "init.defaultBranch", "GIT_CONFIG_VALUE_0": "main", "PATH": bin + ":" + path} {
		os.Setenv(name, value)
	}
	start := time.Now()
	code := m.Run()
	if err := timeLimit(time.Since(start), runCount()); code == 0 && err != nil {
		fmt.Fprintln(os.Stderr, "buildtest:", err)
		code = 1
	}
	os.RemoveAll(home)
	os.Exit(code)
}

// runLimit is the longest one run of the package may take before the
// build fails, so a test that stops running in parallel is noticed.
const runLimit = 90 * time.Second

// timeLimit fails a package run that took longer than runLimit for each of
// its count runs.
func timeLimit(elapsed time.Duration, count int) error {
	if limit := runLimit * time.Duration(max(count, 1)); elapsed > limit {
		return fmt.Errorf("tests took %s, over the %s limit for %d run(s); keep build tests parallel", elapsed.Round(time.Millisecond), limit, max(count, 1))
	}
	return nil
}

// runCount is how many runs this test binary makes: its -count times the
// number of -cpu settings.
func runCount() int {
	value := func(name string) string {
		if f := flag.Lookup(name); f != nil {
			return f.Value.String()
		}
		return ""
	}
	return runs(value("test.count"), value("test.cpu"))
}

func runs(count, cpu string) int {
	n, err := strconv.Atoi(count)
	if err != nil || n < 1 {
		n = 1
	}
	settings := 0
	for value := range strings.SplitSeq(cpu, ",") {
		if strings.TrimSpace(value) != "" {
			settings++
		}
	}
	return n * max(settings, 1)
}

// Each test's variables for the commands it starts, by test name. A subtest
// sees its parents' variables, as with t.Setenv, but parallel tests can set
// their own without touching the process environment.
var (
	varsMu sync.Mutex
	vars   = map[string]map[string]string{}
)

// setVar sets key for the commands t and its subtests start, until t ends.
func setVar(t *testing.T, key, value string) {
	t.Helper()
	name := t.Name()
	varsMu.Lock()
	defer varsMu.Unlock()
	if vars[name] == nil {
		vars[name] = map[string]string{}
		t.Cleanup(func() {
			varsMu.Lock()
			delete(vars, name)
			varsMu.Unlock()
		})
	}
	vars[name][key] = value
}

// testVars returns the variables t and its parents set, the nearest winning.
func testVars(t *testing.T) map[string]string {
	result := map[string]string{}
	parts := strings.Split(t.Name(), "/")
	varsMu.Lock()
	defer varsMu.Unlock()
	for i := range parts {
		maps.Copy(result, vars[strings.Join(parts[:i+1], "/")])
	}
	return result
}

// getVar returns key as the commands t starts see it.
func getVar(t *testing.T, key string) string {
	t.Helper()
	for _, entry := range environWithout(t) {
		if k, v, _ := strings.Cut(entry, "="); k == key {
			return v
		}
	}
	return ""
}

// canonPath returns the path of a canon/ file from its canon-relative path.
// go test runs in the package folder, so canon/ is one level up.
func canonPath(rel string) string {
	return filepath.Join("..", "canon", filepath.FromSlash(rel))
}

// gavelVersion is the version of the gavel that TestMain builds.
var gavelVersion string

// launchKey returns the launcher's cache key below its cache folder:
// pin/OS-architecture, as uname names them.
func launchKey(pin string) (string, error) {
	var parts []string
	for _, flag := range []string{"-s", "-m"} {
		out, err := exec.Command("uname", flag).Output()
		if err != nil {
			return "", err
		}
		parts = append(parts, strings.TrimSpace(string(out)))
	}
	return filepath.Join(pin, parts[0]+"-"+parts[1]), nil
}

// seedLaunchCache links gavel into the launcher's cache under cache, keyed by
// gavelVersion, in a gavel folder that only this user can write.
func seedLaunchCache(cache, gavel string) error {
	key, err := launchKey(gavelVersion)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(cache, "gavel"), 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(cache, "gavel", key), 0o700); err != nil {
		return err
	}
	// The fixture owns this executable. Match the launcher's install mode
	// before linking it into the cache, even under a group-writable umask.
	if err := os.Chmod(gavel, 0o700); err != nil {
		return err
	}
	return os.Link(gavel, filepath.Join(cache, "gavel", key, "gavel"))
}

var launcherPin = regexp.MustCompile(`(?m)^_build_pin=v[0-9]+\.[0-9]+\.[0-9]+$`)

// masterScript returns the Go build.sh master with its launcher pinned to
// the gavel that TestMain builds, so a fixture build runs this working tree.
func masterScript(t *testing.T) []byte {
	t.Helper()
	return pinForTest(t, mustRead(t, canonPath("stacks/go/build.sh")))
}

// pinForTest keeps the supplied launcher and points it at the fixture binary.
func pinForTest(t *testing.T, script []byte) []byte {
	t.Helper()
	if len(launcherPin.FindAll(script, -1)) != 1 {
		t.Fatal("the Go launcher must have one _build_pin line")
	}
	return launcherPin.ReplaceAll(script, []byte("_build_pin="+gavelVersion))
}

// run runs Bash 5 in dir with args, input on stdin, and no color.
func run(t *testing.T, dir string, input string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(bash5, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	cmd.Env = append(environWithout(t, sandboxMarker), "NO_COLOR=1", "TERM=dumb")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// environWithout returns the environment of the commands t starts, the
// variables t and its parents set included, minus the named variables.
func environWithout(t *testing.T, names ...string) []string {
	skip := map[string]bool{}
	for _, name := range names {
		skip[name] = true
	}
	set := testVars(t)
	environ := []string{}
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if _, ok := set[key]; !ok && !skip[key] {
			environ = append(environ, entry)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(set)) {
		if !skip[key] {
			environ = append(environ, key+"="+set[key])
		}
	}
	return environ
}

// command returns a command that runs with the environment of t's commands.
// A bare name is found on their PATH, so a fake tool a test adds is used, as
// it was when tests set the process PATH. Relative entries are skipped, and a
// name that is not found fails to start.
func command(t *testing.T, name string, args ...string) *exec.Cmd {
	t.Helper()
	path, found := name, strings.Contains(name, "/")
	for _, dir := range filepath.SplitList(getVar(t, "PATH")) {
		if found || !filepath.IsAbs(dir) {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0 {
			path, found = filepath.Join(dir, name), true
		}
	}
	cmd := exec.Command(path, args...)
	if !found {
		cmd.Err = fmt.Errorf("%s: not found on the test's PATH", name)
	}
	cmd.Env = environWithout(t)
	return cmd
}

func writeBuildFixture(t *testing.T, path string, content []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, mode); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func appendFixtureLine(t *testing.T, path, line string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(line + "\n"); err != nil {
		t.Fatal(err)
	}
}

func gitFixture(t *testing.T, dir string, args ...string) {
	t.Helper()
	// Keep fixture setup from leaving background writes in object-store snapshots.
	cmd := command(t, "git", append([]string{"-c", "maintenance.auto=false", "-c", "gc.auto=0", "-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func gitFixtureOutput(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	out, err := command(t, "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return out
}

// gitCommitAll makes dir a Git repo with one commit of every file in it.
func gitCommitAll(t *testing.T, dir string) {
	t.Helper()
	gitFixture(t, dir, "init", "-q")
	gitFixture(t, dir, "config", "user.name", "Fixture")
	gitFixture(t, dir, "config", "user.email", "fixture@example.com")
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "baseline")
}

func gitState(t *testing.T, dir string) string {
	t.Helper()
	status := gitFixtureOutput(t, dir, "status", "--porcelain")
	head := gitFixtureOutput(t, dir, "rev-parse", "HEAD")
	tags := gitFixtureOutput(t, dir, "tag", "--list")
	return string(status) + string(head) + string(tags)
}

func buildExitCode(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("run build: %v", err)
	}
	return exitErr.ExitCode()
}

// assertEmptyDir fails the test unless dir exists and is empty.
func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("%s holds %d entries: %v", dir, len(entries), err)
	}
}

// utilityMain returns a utility's main.go that declares version.
func utilityMain(version string) []byte {
	return fmt.Appendf(nil, "package main\nconst programVersion = %q\nfunc main() {}\n", version)
}

const emptyChangelog = "# Changelog\n\n| Version | Summary |\n|---------|---------|\n| Unreleased | |\n"

// writeGoModuleFixture commits the master, a go.mod for module (none when
// empty), one cmd/<name>/main.go per utility, and an empty CHANGELOG.md.
func writeGoModuleFixture(t *testing.T, module string, utilities map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	if module != "" {
		writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module "+module+"\n\ngo 1.27.0\n"), 0o644)
	}
	for name, version := range utilities {
		writeBuildFixture(t, filepath.Join(dir, "cmd", name, "main.go"), utilityMain(version), 0o644)
	}
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	gitCommitAll(t, dir)
	return dir
}

// goPrepPlanHead opens each prep fixture's plan.md, so the plan.md check that
// prep runs before any write passes.
const goPrepPlanHead = "# Plan\n\n## Ideas To Explore\n\nHighest IE number used: 3\n\n### Deferred\n\n### Open\n\n"

// writeGoPrepFixtureWithPlan commits a one-utility Go module at 1.0.0 with
// the given plan.md and one fixture file per named AC file under gavel/.
func writeGoPrepFixtureWithPlan(t *testing.T, plan string, acFiles ...string) string {
	t.Helper()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/widget/main.go"), []byte("package main\nconst programVersion = \"1.0.0\"\nfunc main() {}\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog+"| 1.0.0 | earlier |\n"), 0o644)
	for _, name := range acFiles {
		writeBuildFixture(t, filepath.Join(dir, "gavel", name), []byte("fixture\n"), 0o644)
	}
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(plan), 0o644)
	gitCommitAll(t, dir)
	return dir
}

// writeGoPrepBookkeepingFixture is writeGoPrepFixtureWithPlan with one AC file
// and one idea.
func writeGoPrepBookkeepingFixture(t *testing.T) string {
	t.Helper()
	return writeGoPrepFixtureWithPlan(t, goPrepPlanHead+"- IE3: Keep this idea.\n", "ac29-fixture.md")
}

// shellQuote quotes text for Bash in single quotes.
func shellQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "'\\''") + "'"
}

// prepareReleaseFixture commits a one-utility Go repo at 0.9.0, adds a bare
// origin when remote is set, then leaves the prepared version and CHANGELOG row
// uncommitted, as prep would.
func prepareReleaseFixture(t *testing.T, dir, version, message, remote string) {
	t.Helper()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/widget/main.go"), []byte("package main\nconst programVersion = \"0.9.0\"\nfunc main() {}\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	gitCommitAll(t, dir)
	if remote != "" {
		if err := os.MkdirAll(remote, 0o755); err != nil {
			t.Fatal(err)
		}
		gitFixture(t, remote, "init", "--bare", "-q")
		gitFixture(t, dir, "remote", "add", "origin", remote)
		gitFixture(t, dir, "push", "-qu", "origin", "HEAD")
	}
	writeBuildFixture(t, filepath.Join(dir, "cmd/widget/main.go"), utilityMain(version), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog+fmt.Sprintf("| %s | %s |\n", version, message)), 0o644)
}

// fakeBinDir writes the named fake tools into a new folder and returns it.
func fakeBinDir(t *testing.T, tools map[string]string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakebin")
	for name, script := range tools {
		writeBuildFixture(t, filepath.Join(bin, name), []byte(script), 0o755)
	}
	return bin
}

// preparedTree returns the tree of dir's files, untracked ones included, as
// prep and release capture it.
func preparedTree(t *testing.T, dir string) string {
	t.Helper()
	index := filepath.Join(t.TempDir(), "index")
	git := func(args ...string) (string, error) {
		cmd := command(t, "git", args...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+index)
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	if _, err := git("rev-parse", "-q", "--verify", "HEAD"); err == nil {
		if _, err := git("read-tree", "HEAD"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := git("add", "-A", "--", "."); err != nil {
		t.Fatal(err)
	}
	tree, err := git("write-tree")
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

// releaseCommand returns the arguments of the release command that prep
// printed in out.
func releaseCommand(t *testing.T, out string) []string {
	t.Helper()
	_, line, found := strings.Cut(out, "Run below to release:\n./build.sh ")
	if !found {
		t.Fatalf("prep printed no release command:\n%s", out)
	}
	line, _, _ = strings.Cut(line, "\n")
	split, err := exec.Command(bash5, "-c", `eval "set -- $1"; printf '%s\0' "$@"`, "_", line).Output()
	if err != nil {
		t.Fatalf("split %q: %v", line, err)
	}
	return strings.Split(strings.TrimSuffix(string(split), "\x00"), "\x00")
}

// runRelease runs build.sh in dir with fakeReleaseGo on PATH, so a release
// can compile, validate, and install its utility at version. Unless args name
// a tree, the release takes the tree of dir's files, as if prep had printed it.
func runRelease(t *testing.T, dir, version string, args ...string) (string, error) {
	t.Helper()
	if !slices.ContainsFunc(args[min(2, len(args)):], func(arg string) bool { return strings.HasPrefix(arg, "--tree=") }) {
		args = append(args, "--tree="+preparedTree(t, dir))
	}
	external := t.TempDir()
	tmpRoot := filepath.Join(external, "tmp")
	if err := os.MkdirAll(tmpRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash5, append([]string{"./build.sh"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(environWithout(t, sandboxMarker),
		"NO_COLOR=1",
		"TERM=dumb",
		"FAKE_GOPATH="+filepath.Join(external, "gopath"),
		"FAKE_VERSION="+version,
		"TMPDIR="+tmpRoot,
		"PATH="+fakeBinDir(t, map[string]string{"go": fakeReleaseGo})+":"+getVar(t, "PATH"),
	)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// realModEdit hands go mod edit to the real go later on PATH, untraced, so the
// build and the release read go.mod with Go's own parser.
const realModEdit = `if [ "${1:-}" = mod ] && [ "${2:-}" = edit ]; then
  self=$(cd "${0%/*}" && pwd -P)
  IFS=: read -r -a dirs <<<"$PATH"
  for dir in "${dirs[@]}"; do
    if [ -x "$dir/go" ] && [ "$(cd "$dir" 2>/dev/null && pwd -P)" != "$self" ]; then exec "$dir/go" "$@"; fi
  done
  exit 127
fi
`

// fakeReleaseGo stands in for the Go toolchain during a release: it compiles a
// shell utility that reports FAKE_VERSION and the committed revision. It
// traces each call in FAKE_TRACE when set; FAKE_DIRTY=1 reports a dirty build,
// and FAKE_BAD_HELP_TARGET names a utility whose help breaks the help rules.
const fakeReleaseGo = `#!/bin/bash
set -euo pipefail
` + realModEdit + `[ -z "${FAKE_TRACE:-}" ] || printf '%s\n' "$*" >>"$FAKE_TRACE"
case "$1" in
env)
  case "$2" in
  GOPATH) printf '%s\n' "$FAKE_GOPATH" ;;
  GOEXE) printf '\n' ;;
  *) exit 2 ;;
  esac
  ;;
build)
  shift
  output=''
  target=''
  while [ "$#" -gt 0 ]; do
    case "$1" in
    -o) shift; output="$1" ;;
    -ldflags) shift; [ "$1" = '-s -w' ] ;;
    ./cmd/*) target="${1#./cmd/}" ;;
    esac
    shift
  done
  mkdir -p "$(dirname "$output")"
  help_tail="'Options' '  -v, --version   print executable version' '  -h, -?, --help  show this help'"
  [ "${FAKE_BAD_HELP_TARGET:-}" != "$target" ] || help_tail="'Notes' '  drifted help'"
  cat >"$output" <<EOF
#!/bin/bash
[ -z "\${FAKE_TRACE:-}" ] || printf 'run %s %s\n' "\$0" "\$*" >>"\$FAKE_TRACE"
case "\${1:-}" in
--version)
  if [ -n "\${VERSION_FIXTURE:-}" ]; then exec "\$VERSION_FIXTURE" '$target'; fi
  ;;
-h | '-?' | --help)
  printf '%s\n' '$target v$FAKE_VERSION' 'Fake $target utility' 'example.com/widget' '' 'Usage' '  $target [options]' ''
  printf '%s\n' $help_tail
  exit 0
  ;;
esac
printf '$target v$FAKE_VERSION\n'
EOF
  chmod +x "$output"
  ;;
version)
  modified=false
  [ "${FAKE_DIRTY:-0}" != 1 ] || modified=true
  printf 'path\tfixture\nbuild\tvcs.revision=%s\nbuild\tvcs.modified=%s\n' "$(git rev-parse HEAD)" "$modified"
  ;;
*) exit 4 ;;
esac
`

// fakeStaticcheckScript is the fake staticcheck that the fake go installs and
// that a test can place in the bin folder as an installed command.
const fakeStaticcheckScript = `#!/bin/bash
if [ "${1:-}" = -version ]; then
  printf 'staticcheck 2026.2.2 (0.8.2)\n'
  exit 0
fi
printf 'staticcheck %s\n' "$*" >>"$FAKE_TRACE"
printf '%s\n' "${GOTOOLCHAIN:-}" >>"$FAKE_TRACE.toolchain"
printf 'staticcheck\t%s\t%s\t%s\n' "${GOCACHE:-}" "${STATICCHECK_CACHE:-}" "${GOBIN:-}" >>"$FAKE_TRACE.env"
exit 0
`

// fakeGoScript is the fake go toolchain of the build tests. It records each
// call in $FAKE_TRACE, each call's GOTOOLCHAIN in $FAKE_TRACE.toolchain, and
// each call's cache and bin variables in $FAKE_TRACE.env. FAKE_FIX_REWRITE
// names a file that go fix appends to; the first go build runs the Bash
// command FAKE_BUILD_RUN. FAKE_FIX_FAIL,
// FAKE_TEST_FAIL, FAKE_BUILD_FAIL_TARGET, and FAKE_BAD_VERSION_TARGET inject
// failures. FAKE_TEST_JSON and FAKE_TEST_PACKAGES hold the JSON fixtures for
// go test -json and go list -json.
const fakeGoScript = `#!/bin/bash
set -euo pipefail
` + realModEdit + `printf '%s\n' "$*" >>"$FAKE_TRACE"
printf '%s\n' "${GOTOOLCHAIN:-}" >>"$FAKE_TRACE.toolchain"
printf '%s\t%s\t%s\t%s\n' "$1" "${GOCACHE:-}" "${STATICCHECK_CACHE:-}" "${GOBIN:-}" >>"$FAKE_TRACE.env"
case "$1" in
version)
  [ "${2:-}" = -m ] && [ -n "${FAKE_STATICCHECK_INFO:-}" ] || exit 2
  printf '%s\n' "$FAKE_STATICCHECK_INFO"
  ;;
list)
  case "${2:-}" in
  -json=*)
    if [ -n "${FAKE_TEST_PACKAGES:-}" ]; then cat "$FAKE_TEST_PACKAGES"; fi
    ;;
  *)
    printf '%s\n' 'example.com/widget'
    if [ "${GOWORK:-}" != off ] && [ -f go.work ]; then
      printf '%s\n' 'example.com/child'
    fi
    ;;
  esac
  ;;
env)
  case "$2" in
  GOPATH) printf '%s\n' "$FAKE_GOPATH" ;;
  GOEXE) printf '\n' ;;
  GOCACHE) printf '%s\n' "${GOCACHE:-$FAKE_GOPATH/default-go-cache}" ;;
  GOFLAGS) printf '%s\n' "${GOFLAGS:-}" ;;
  GOVERSION) printf '%s\n' go1.27.0 ;;
  *) exit 2 ;;
  esac
  ;;
mod)
  [ "$2" = tidy ]
  ;;
fmt|vet)
  ;;
fix)
  if [ "$2" != -diff ] && [ "${FAKE_FIX_FAIL:-}" = 1 ]; then
    printf 'fake go: fix failed\n' >&2
    exit 9
  fi
  if [ "$2" != -diff ] && [ -n "${FAKE_FIX_REWRITE:-}" ]; then
    printf '// fixed\n' >>"$FAKE_FIX_REWRITE"
  fi
  ;;
test)
  cover=''
  json=0
  for arg in "$@"; do
    case "$arg" in
    -coverprofile=*) cover="${arg#-coverprofile=}" ;;
    -json) json=1 ;;
    esac
  done
  [ -n "$cover" ]
  printf '%s\n' 'mode: set' 'example.com/widget/internal/domain/domain.go:1.1,1.2 1 1' >"$cover"
  if [ "$json" = 1 ] && [ -n "${FAKE_TEST_JSON:-}" ]; then
    cat "$FAKE_TEST_JSON"
  fi
  if [ "${FAKE_TEST_FAIL:-}" = 1 ]; then
    printf 'injected test failure\n' >&2
    exit 8
  fi
  ;;
tool)
  [ "$2" = cover ]
  printf '%s\n' 'example.com/widget/internal/domain/domain.go:1: f 100.0%' 'total: (statements) 87.5%'
  ;;
install)
  [ "$2" = 'honnef.co/go/tools/cmd/staticcheck@v0.8.2' ]
  tools="${GOBIN:-$FAKE_GOPATH/bin}"
  mkdir -p "$tools"
  cat >"$tools/staticcheck" <<'STATICCHECK'
` + fakeStaticcheckScript + `STATICCHECK
  chmod +x "$tools/staticcheck"
  ;;
build)
  output=''
  target=''
  shift
  while [ "$#" -gt 0 ]; do
    if [ "$1" = -o ]; then
      shift
      output="$1"
    else
      target="$1"
    fi
    shift
  done
  [ -n "$output" ]
  case "$target" in
  ./cmd/alpha) utility=alpha; version=1.0.0 ;;
  ./cmd/widget) utility=widget; version=1.2.3 ;;
  ./cmd/zeta) utility=zeta; version=2.0.0 ;;
  *) printf 'unexpected fake go build target: %s\n' "$target" >&2; exit 2 ;;
  esac
  if [ "${FAKE_BUILD_FAIL_TARGET:-}" = "$utility" ]; then
    printf 'injected build failure for %s\n' "$utility" >&2
    exit 9
  fi
  if [ -n "${FAKE_BUILD_RUN:-}" ] && [ ! -e "$FAKE_TRACE.ran" ]; then
    : >"$FAKE_TRACE.ran"
    bash -c "$FAKE_BUILD_RUN"
  fi
  reported_version="$version"
  if [ "${FAKE_BAD_VERSION_TARGET:-}" = "$utility" ]; then
    reported_version=9.9.9
  fi
  mkdir -p "$(dirname "$output")"
  cat >"$output" <<EOF
#!/bin/bash
if [ "\${1:-}" = --version ]; then
  if [ -n "\${VERSION_FIXTURE:-}" ]; then exec "\$VERSION_FIXTURE" '$utility'; fi
  if [ -n "\${FAKE_TRACE:-}" ]; then printf 'version $utility\n' >>"\${FAKE_TRACE}"; fi
  printf '$utility v$reported_version\n'
  exit 0
fi
case "\${1:-}" in
-h | '-?' | --help)
  if [ -n "\${FAKE_HELP_SIGNAL:-}" ]; then kill -TERM "\$PPID"; sleep 5; fi
  printf '%s\n' '$utility v$reported_version' 'Fake $utility utility' 'example.com/widget' '' 'Usage' '  $utility [options]' '' 'Options' '  -v, --version   print executable version' '  -h, -?, --help  show this help'
  exit 0
  ;;
esac
exit 2
EOF
  chmod +x "$output"
  ;;
*)
  printf 'unexpected fake go command: %s\n' "$*" >&2
  exit 2
  ;;
esac
`
