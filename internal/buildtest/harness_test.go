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
	"sync/atomic"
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
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "gavel"), "../../cmd/gavel").CombinedOutput(); err != nil {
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
	if code == 0 && fullRun() && !scopeRan.Load() {
		fmt.Fprintln(os.Stderr, "buildtest: TestScope did not run; keep scope_test.go in the build")
		code = 1
	}
	os.RemoveAll(home)
	os.Exit(code)
}

// scopeRan records that TestScope ran, so a run that drops scope_test.go
// from the build fails.
var scopeRan atomic.Bool

// fullRun reports whether this run selects every test: no -run, -skip or
// -list flag.
func fullRun() bool {
	for _, name := range []string{"test.run", "test.skip", "test.list"} {
		if f := flag.Lookup(name); f != nil && f.Value.String() != "" {
			return false
		}
	}
	return true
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
	return filepath.Join("..", "..", "canon", filepath.FromSlash(rel))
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
	return pinForTest(t, mustRead(t, canonPath("build.sh")))
}

// pinForTest keeps the supplied launcher and points it at the fixture binary.
func pinForTest(t *testing.T, script []byte) []byte {
	t.Helper()
	if len(launcherPin.FindAll(script, -1)) != 1 {
		t.Fatal("the launcher must have one _build_pin line")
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

const emptyChangelog = "# Changelog\n\n| Version | Summary |\n|---------|---------|\n| Unreleased | |\n"

// fakeBinDir writes the named fake tools into a new folder and returns it.
func fakeBinDir(t *testing.T, tools map[string]string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "fakebin")
	for name, script := range tools {
		writeBuildFixture(t, filepath.Join(bin, name), []byte(script), 0o755)
	}
	return bin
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
// each call's cache and bin variables in $FAKE_TRACE.env. FAKE_TEST_FAIL,
// FAKE_BUILD_FAIL_TARGET, and FAKE_BAD_VERSION_TARGET inject failures.
const fakeGoScript = `#!/bin/bash
set -euo pipefail
` + realModEdit + `printf '%s\n' "$*" >>"$FAKE_TRACE"
printf '%s\n' "${GOTOOLCHAIN:-}" >>"$FAKE_TRACE.toolchain"
printf '%s\t%s\t%s\t%s\n' "$1" "${GOCACHE:-}" "${STATICCHECK_CACHE:-}" "${GOBIN:-}" >>"$FAKE_TRACE.env"
case "$1" in
version)
  exit 2
  ;;
list)
  case "${2:-}" in
  -json=*)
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
  ;;
test)
  cover=''
  for arg in "$@"; do
    case "$arg" in
    -coverprofile=*) cover="${arg#-coverprofile=}" ;;
    esac
  done
  [ -n "$cover" ]
  printf '%s\n' 'mode: set' 'example.com/widget/internal/domain/domain.go:1.1,1.2 1 1' >"$cover"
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
  reported_version="$version"
  if [ "${FAKE_BAD_VERSION_TARGET:-}" = "$utility" ]; then
    reported_version=9.9.9
  fi
  mkdir -p "$(dirname "$output")"
  # A probe passes the utility no variable of the build, so the fake build
  # writes the one that the utility reads into it.
  {
    printf '#!/bin/bash\n'
    [ -z "${FAKE_TRACE+x}" ] || printf 'export FAKE_TRACE=%q\n' "$FAKE_TRACE"
  } >"$output"
  cat >>"$output" <<EOF
if [ "\${1:-}" = --version ]; then
  if [ -n "\${FAKE_TRACE:-}" ]; then printf 'version $utility\n' >>"\${FAKE_TRACE}"; fi
  printf '$utility v$reported_version\n'
  exit 0
fi
case "\${1:-}" in
-h | '-?' | --help)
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

func planHead(highest int) string {
	return fmt.Sprintf("# widget Plan\n\n## Ideas To Explore\n\nIdeas captured for future reference.\n\nHighest IE number used: %d\n\n### Deferred\n\n### Open\n\n", highest)
}
