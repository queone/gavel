package build

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// goStaticcheckFake is the staticcheck that goBuildFake installs. It traces
// each run, with its GOTOOLCHAIN and its cache and bin variables.
const goStaticcheckFake = `#!/bin/bash
if [ "${1:-}" = -version ]; then
  printf 'staticcheck 2026.2.2 (0.8.2)\n'
  exit 0
fi
printf 'staticcheck %s\n' "$*" >>"$FAKE_TRACE"
printf '%s\n' "${GOTOOLCHAIN:-}" >>"$FAKE_TRACE.toolchain"
printf 'staticcheck\t%s\t%s\t%s\n' "${GOCACHE:-}" "${STATICCHECK_CACHE:-}" "${GOBIN:-}" >>"$FAKE_TRACE.env"
exit 0
`

// goBuildFake is the fake go of the Go build tests. go mod edit runs the real
// go in REAL_GO. Every other call is recorded in FAKE_TRACE, with its
// GOTOOLCHAIN in FAKE_TRACE.toolchain and its cache and bin variables in
// FAKE_TRACE.env. FAKE_FIX_REWRITE names a file that go fix appends to; the
// first go build runs the Bash command FAKE_BUILD_RUN. FAKE_FIX_FAIL injects
// a go fix failure, and go fmt prints FAKE_FMT_FILE as a file it rewrote. go
// test exits 1 when FAKE_TEST_EVENTS or FAKE_TEST_ERROR is set, after it
// prints the first on standard output and the second on standard error. A
// built utility runs VERSION_FIXTURE for --version when
// set, and its help sends TERM to the build when FAKE_HELP_SIGNAL is set and
// names FAKE_URL, when set, as its URL.
const goBuildFake = `#!/bin/bash
set -euo pipefail
if [ "${1:-}" = mod ] && [ "${2:-}" = edit ]; then exec "$REAL_GO" "$@"; fi
printf '%s\n' "$*" >>"$FAKE_TRACE"
printf '%s\n' "${GOTOOLCHAIN:-}" >>"$FAKE_TRACE.toolchain"
printf '%s\t%s\t%s\t%s\n' "$1" "${GOCACHE:-}" "${STATICCHECK_CACHE:-}" "${GOBIN:-}" >>"$FAKE_TRACE.env"
case "$1" in
version)
  [ "${2:-}" = -m ] && [ -n "${FAKE_STATICCHECK_INFO:-}" ] || exit 2
  printf '%s\n' "$FAKE_STATICCHECK_INFO"
  ;;
list) ;;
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
mod) [ "$2" = tidy ] ;;
fmt) [ -z "${FAKE_FMT_FILE:-}" ] || echo "$FAKE_FMT_FILE" ;;
vet) ;;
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
  for arg in "$@"; do
    case "$arg" in -coverprofile=*) printf '%s\n' 'mode: set' >"${arg#-coverprofile=}" ;; esac
  done
  if [ -n "${FAKE_TEST_ERROR:-}" ]; then printf '%s\n' "$FAKE_TEST_ERROR" >&2; fi
  if [ -n "${FAKE_TEST_EVENTS:-}${FAKE_TEST_ERROR:-}" ]; then
    printf '%s' "${FAKE_TEST_EVENTS:-}"
    exit 1
  fi
  ;;
tool)
  [ "$2" = cover ]
  printf '%s\n' 'total: (statements) 87.5%'
  ;;
install)
  [ "$2" = 'honnef.co/go/tools/cmd/staticcheck@v0.8.2' ]
  tools="${GOBIN:-$FAKE_GOPATH/bin}"
  mkdir -p "$tools"
  cat >"$tools/staticcheck" <<'STATICCHECK'
` + goStaticcheckFake + `STATICCHECK
  chmod +x "$tools/staticcheck"
  ;;
build)
  output='' target=''
  shift
  while [ "$#" -gt 0 ]; do
    case "$1" in
    -o) shift; output="$1" ;;
    -ldflags) shift ;;
    *) target="${1#./cmd/}" ;;
    esac
    shift
  done
  version=$(sed -n 's/^const programVersion = "\(.*\)"$/\1/p' "cmd/$target/main.go")
  if [ -n "${FAKE_BUILD_RUN:-}" ] && [ ! -e "$FAKE_TRACE.ran" ]; then
    : >"$FAKE_TRACE.ran"
    bash -c "$FAKE_BUILD_RUN"
  fi
  # A probe passes the utility no variable of the build, so the fake build
  # writes those that the utility reads into it.
  {
    printf '#!/bin/bash\n'
    for v in PATH FAKE_TRACE VERSION_FIXTURE FAKE_HELP_SIGNAL PROBE_PIDS FINISH_PROBE FAKE_URL; do
      [ -z "${!v+x}" ] || printf 'export %s=%q\n' "$v" "${!v}"
    done
  } >"$output"
  cat >>"$output" <<EOF
if [ "\${1:-}" = --version ]; then
  if [ -n "\${VERSION_FIXTURE:-}" ]; then exec "\$VERSION_FIXTURE" '$target'; fi
  printf 'version $target\n' >>"\$FAKE_TRACE"
  printf '$target v$version\n'
  exit 0
fi
if [ -n "\${FAKE_HELP_SIGNAL:-}" ]; then kill -TERM "\$PPID"; sleep 5; fi
printf '%s\n' '$target v$version' 'Fake $target utility' "\${FAKE_URL:-example.com/widget}" '' 'Usage' '  $target [options]' '' 'Options' '  -h, -?, --help  show this help'
EOF
  chmod +x "$output"
  ;;
*)
  printf 'unexpected fake go command: %s\n' "$*" >&2
  exit 2
  ;;
esac
`

// goUtilities are the fixture's utilities and their versions.
var goUtilities = map[string]string{"alpha": "1.0.0", "widget": "1.2.3", "zeta": "2.0.0"}

// goBuildFix is a Go module with three utilities and the traced fake go. Its
// GOPATH, temporary folder, cache and trace sit beside the module folder,
// which is outside Git until release makes it a tagged commit.
type goBuildFix struct {
	dir, gopath, tmp, trace string
	env                     []string
}

func newGoBuildFix(t *testing.T) *goBuildFix {
	t.Helper()
	base := t.TempDir()
	f := &goBuildFix{dir: filepath.Join(base, "repo"), gopath: filepath.Join(base, "gopath"),
		tmp: filepath.Join(base, "tmp"), trace: filepath.Join(base, "go.trace")}
	files := map[string]string{"go.mod": "module example.com/widget\n\ngo 1.27.0\n",
		"internal/domain/domain.go": "package domain\n"}
	for name, version := range goUtilities {
		files["cmd/"+name+"/main.go"] = "package main\n\nconst programVersion = \"" + version + "\"\n\nfunc main() {}\n"
	}
	writeFiles(t, f.dir, files)
	tool := filepath.Join(base, "tool")
	writeFiles(t, tool, map[string]string{"go": goBuildFake})
	if err := os.Chmod(filepath.Join(tool, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(f.gopath, "bin"), f.tmp} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	f.env = slices.DeleteFunc(fixtureEnv(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains([]string{"CODEX_SANDBOX", "GOCACHE", "STATICCHECK_CACHE", "GOBIN", "GOFLAGS", "GOTOOLCHAIN",
			"GOWORK", "TMPDIR", "PATH", "XDG_CACHE_HOME"}, key) || slices.Contains(gitLocation, key)
	})
	// macOS exports TMPDIR with a trailing slash.
	f.env = append(f.env, "FAKE_GOPATH="+f.gopath, "FAKE_TRACE="+f.trace, "TMPDIR="+f.tmp+"/", "REAL_GO="+real,
		"XDG_CACHE_HOME="+filepath.Join(base, "cache"), "PATH="+tool+":"+os.Getenv("PATH"))
	return f
}

// build runs gavel build in the fixture after it removes the traces of an
// earlier run, and returns stdout, stderr and the exit status.
func (f *goBuildFix) build(t *testing.T, extra []string, args ...string) (string, string, int) {
	t.Helper()
	if f.trace != "" {
		for _, path := range []string{f.trace, f.trace + ".env", f.trace + ".toolchain"} {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
		}
	}
	var stdout, stderr bytes.Buffer
	b := newBuilder(f.dir, &stdout, &stderr)
	b.env = append(slices.Clone(f.env), extra...)
	b.color = false
	code := b.main("v1.0.0", append([]string{"v1.0.0"}, args...))
	return stdout.String(), stderr.String(), code
}

func (f *goBuildFix) traced() string { return readText(f.trace) }

// release makes the fixture a clean commit tagged v1.2.3 and test, with an
// ignored file, so its build installs into the bin folder.
func (f *goBuildFix) release(t *testing.T) {
	t.Helper()
	writeFiles(t, f.dir, map[string]string{".gitignore": "ignored.txt\n"})
	git(t, f.dir, "init", "-q")
	git(t, f.dir, "add", "-A")
	git(t, f.dir, "commit", "-qm", "fixture")
	writeFiles(t, f.dir, map[string]string{"ignored.txt": "ignored\n"})
	git(t, f.dir, "tag", "v1.2.3")
	git(t, f.dir, "tag", "test")
}

// private returns the folder where a build that is not from a clean, tagged
// commit installs the utilities.
func (f *goBuildFix) private(t *testing.T) string {
	t.Helper()
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.env = f.env
	path, err := b.privatePath()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// installed returns the content of each utility in dir.
func (f *goBuildFix) installed(dir string) map[string]string {
	contents := map[string]string{}
	for name := range goUtilities {
		contents[name] = readText(filepath.Join(dir, name))
	}
	return contents
}

// noArtifacts fails the test when the build left its own files behind.
func (f *goBuildFix) noArtifacts(t *testing.T) {
	t.Helper()
	var left []string
	_ = filepath.WalkDir(f.tmp, func(path string, d os.DirEntry, err error) error {
		if err == nil && regexp.MustCompile(`^(gavel-go-build|build-cover|gavel-version|gavel-help)\.`).MatchString(d.Name()) {
			left = append(left, path)
		}
		return nil
	})
	for _, dir := range []string{filepath.Join(f.gopath, "bin"), f.private(t)} {
		installs, _ := filepath.Glob(filepath.Join(dir, ".gavel-install-*"))
		left = append(left, installs...)
	}
	if len(left) != 0 {
		t.Fatalf("build artifacts remain: %v", left)
	}
}

// A failed go fix stops the build before vet, the tests and the compile, and
// leaves no build files; a passing one goes on.
func TestGoBuildFixFailure(t *testing.T) {
	t.Parallel()
	for _, fails := range []bool{true, false} {
		t.Run(fmt.Sprint("fails=", fails), func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFix(t)
			var extra []string
			if fails {
				extra = []string{"FAKE_FIX_FAIL=1"}
			}
			out, errOut, code := f.build(t, extra)
			if (code != 0) != fails || fails && !strings.Contains(errOut, "go fix failed\n") {
				t.Fatalf("exit %d, want failure %v:\n%s%s", code, fails, out, errOut)
			}
			for _, later := range []string{"vet ", "test ", "build "} {
				if ran := strings.Contains(f.traced(), "\n"+later); ran == fails {
					t.Errorf("go %sran=%v with go fix failing=%v:\n%s", later, ran, fails, f.traced())
				}
			}
			f.noArtifacts(t)
		})
	}
}

// TestGoBuildStalePin is AT1 and AT2 of AC86: in gavel's own build, a stale
// launcher pin prints its warning, and vet and the tests run; a pin that
// Package cannot fix stops the build before vet.
func TestGoBuildStalePin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, launcher, want string }{
		{"stale", "#!/bin/sh\n_build_pin=v1.0.0\n",
			"    warning: internal/build changed since v1.0.0; move _build_pin in canon/build.sh to the shipping version and write its release index entry; prep stops until then.\n"},
		{"no pin line", "#!/bin/sh\n", "build: canon/build.sh has no _build_pin=vX.Y.Z line; restore it\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFix(t)
			writeFiles(t, f.dir, map[string]string{"go.mod": "module " + Module + "\n\ngo 1.27.0\n",
				"cmd/gavel/main.go": "package main\n\nconst programVersion = \"1.0.0\"\n\nfunc main() {}\n",
				launcherMaster:      "#!/bin/sh\n_build_pin=v1.0.0\n", "internal/build/b.go": "package build\n",
				indexPath: `{"v1.0.0": {}}` + "\n"})
			git(t, f.dir, "init", "-q")
			git(t, f.dir, "add", "-A")
			git(t, f.dir, "commit", "-qm", "fixture")
			git(t, f.dir, "tag", "v1.0.0")
			writeFiles(t, f.dir, map[string]string{launcherMaster: tc.launcher, "internal/build/b.go": "package build\n\n// more\n"})
			var stdout, stderr bytes.Buffer
			b := newBuilder(f.dir, &stdout, &stderr)
			b.env, b.color = append(slices.Clone(f.env), "FAKE_URL="+Module), false
			code := b.main("v1.0.0", []string{worktree})
			ran := strings.Contains(f.traced(), "\nvet ") && strings.Contains(f.traced(), "\ntest ") &&
				strings.Contains(f.traced(), "\nstaticcheck ") && strings.Contains(f.traced(), "\nbuild ")
			if tc.name == "stale" && (code != 0 || !strings.Contains(stdout.String(), tc.want) || !ran) ||
				tc.name != "stale" && (code != 1 || stderr.String() != tc.want || strings.Contains(f.traced(), "\nvet ")) {
				t.Fatalf("exit %d, vet and test ran %v:\n%s%s", code, ran, &stdout, &stderr)
			}
		})
	}
}

// A file go fmt rewrites is listed, and the build goes on through go fix
// and every later step.
func TestGoBuildFormatContinues(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	// go fmt prints the full path of each file it rewrites.
	out, errOut, code := f.build(t, []string{"FAKE_FMT_FILE=" + filepath.Join(f.dir, "cmd/alpha/main.go")})
	if code != 0 || !strings.Contains(out, "==> Format Go code according to standard rules\n    Formatted files:\n    cmd/alpha/main.go\n") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	trace := f.traced()
	fmtAt, fixAt := strings.Index(trace, "fmt ./...\n"), strings.Index(trace, "fix ./...\n")
	if fmtAt < 0 || fixAt < fmtAt || !strings.Contains(trace[fixAt:], "\nbuild ") {
		t.Fatalf("the build did not go on after go fmt:\n%s", trace)
	}
}

// A test name that carries an AT or AC number stops the build, in a top-level
// name or a subtest label; a name in a comment does not. The names are built
// from parts so this file passes the check.
func TestGoBuildTestNameLint(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	name, label := "TestWidget_"+"at"+"3", "A"+"C3 works"
	writeFiles(t, f.dir, map[string]string{"internal/domain/domain_test.go": "package domain\n\nimport \"testing\"\n\nfunc " + name +
		"(t *testing.T) {}\n\n// " + name + " in a comment passes.\nfunc TestLabel(t *testing.T) { t.Run(\"" + label + "\", func(t *testing.T) {}) }\n"})
	out, errOut, code := f.build(t, nil)
	all := out + errOut
	if code != 1 || !strings.Contains(all, "domain_test.go:5:") || !strings.Contains(all, "domain_test.go:8:") ||
		strings.Contains(all, "domain_test.go:7:") || strings.Contains(f.traced(), "\nvet ") {
		t.Fatalf("exit %d:\n%s", code, all)
	}
}

// Every go and staticcheck call of the build runs with go.mod's pin, whatever
// GOTOOLCHAIN the build started with.
func TestGoBuildPinsEveryCall(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	writeFiles(t, f.dir, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.27\ntoolchain go1.27.1\n"})
	out, errOut, code := f.build(t, []string{"GOTOOLCHAIN=local"})
	if code != 0 || !strings.Contains(out, "GOTOOLCHAIN=go1.27.1\n") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	pins := strings.Split(strings.TrimSuffix(readText(f.trace+".toolchain"), "\n"), "\n")
	if len(pins) < 5 || slices.ContainsFunc(pins, func(pin string) bool { return pin != "go1.27.1" }) ||
		!strings.Contains(f.traced(), "staticcheck ./...") {
		t.Fatalf("a go or staticcheck call ran without the go.mod pin: %q", pins)
	}
}

// Only a clean, tagged commit installs into the bin folder. The folder is
// chosen after go fix, so a commit that fix rewrites installs privately, and
// checked again before install, so a tree that changes during the compile
// does too.
func TestGoBuildInstallFolder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, file, run, rewrite string
		release                  bool
	}{
		{name: "clean tagged commit", release: true},
		{name: "go fix rewrites a file", rewrite: "cmd/widget/main.go"},
		{name: "untracked file", file: "notes.txt"},
		{name: "edit undone during the compile", file: "notes.txt", run: "rm notes.txt"},
		{name: "edit made during the compile", run: ": >late.txt"},
		{name: "new tagged commit during the compile", run: "git commit -q --allow-empty -m later && git tag v1.2.4"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFix(t)
			f.release(t)
			bin, private := filepath.Join(f.gopath, "bin"), f.private(t)
			// Released utilities are in the bin folder before the build.
			for name := range goUtilities {
				writeFiles(t, bin, map[string]string{name: "release " + name + "\n"})
			}
			if tc.file != "" {
				writeFiles(t, f.dir, map[string]string{tc.file: "draft\n"})
			}
			var extra []string
			if tc.run != "" {
				extra = append(extra, "FAKE_BUILD_RUN="+tc.run)
			}
			if tc.rewrite != "" {
				extra = append(extra, "FAKE_FIX_REWRITE="+filepath.Join(f.dir, tc.rewrite))
			}
			out, errOut, code := f.build(t, extra)
			if code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			want := private
			if tc.release {
				want = bin
			}
			for name := range goUtilities {
				if !strings.Contains(out, "installed: "+filepath.Join(want, name)+"\n") {
					t.Errorf("%s not installed into %s:\n%s", name, want, out)
				}
				if got := readText(filepath.Join(want, name)); !strings.Contains(got, "printf '"+name+" v") {
					t.Errorf("%s in %s is not the fresh build: %q", name, want, got)
				}
				if got := readText(filepath.Join(bin, name)); !tc.release && got != "release "+name+"\n" {
					t.Errorf("a development build changed %s in the bin folder: %q", name, got)
				}
				if tc.release && exists(filepath.Join(private, name)) {
					t.Errorf("a release build wrote %s into the private folder", name)
				}
			}
			note := "Not built from one clean, tagged commit, so the utilities in " + bin + " stay as they were."
			if strings.Contains(out, note) == tc.release {
				t.Errorf("the note on the bin folder is wrong:\n%s", out)
			}
			if tc.run != "" && !exists(f.trace+".ran") {
				t.Error("the compile hook did not run")
			}
		})
	}
}

// staticcheckInfo is go version -m output for the pinned staticcheck.
const staticcheckInfo = "staticcheck: go1.27.0\n\tpath\thonnef.co/go/tools/cmd/staticcheck\n\tmod\thonnef.co/go/tools\tv0.8.2\th1:fake=\n\tbuild\t-buildmode=exe"

var sandboxCaches = regexp.MustCompile(`(?m)^==> Codex sandbox: command installs use this build's temporary folder\n    Go build cache: (.+)\n    staticcheck cache: (.+)\n`)

// Under the Codex sandbox marker, even a clean, tagged commit installs only
// into the build's own folder: the bin folder stays as it was, caches the
// build cannot write move into its own folder, and nothing is left behind.
func TestGoBuildSandbox(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root can write a locked cache folder")
	}
	f := newGoBuildFix(t)
	if out, errOut, code := f.build(t, nil); code != 0 {
		t.Fatalf("ordinary build: exit %d:\n%s%s", code, out, errOut)
	}
	bin := filepath.Join(f.gopath, "bin")
	for name := range goUtilities {
		writeFiles(t, bin, map[string]string{name: "old " + name + "\n"})
	}
	f.release(t)
	before := f.installed(bin)
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := f.build(t, []string{"CODEX_SANDBOX=seatbelt", "FAKE_STATICCHECK_INFO=" + staticcheckInfo,
		"GOCACHE=" + filepath.Join(locked, "go"), "STATICCHECK_CACHE=" + filepath.Join(locked, "staticcheck")})
	if code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	match := sandboxCaches.FindStringSubmatch(out)
	if match == nil || strings.Index(out, match[0]) > strings.Index(out, "==> Check markdown") {
		t.Fatalf("the sandbox heading and cache lines do not open the build:\n%s", out)
	}
	owned := filepath.Dir(match[1])
	if filepath.Base(match[1]) != "go-cache" || filepath.Dir(match[2]) != owned || !strings.HasPrefix(filepath.Base(owned), "gavel-go-build.") {
		t.Fatalf("wrong Go or staticcheck cache: %q %q", match[1], match[2])
	}
	seen := map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimSpace(readText(f.trace+".env")), "\n") {
		row := strings.Split(line, "\t")
		seen[row[0]] = true
		if row[0] != "env" && (row[1] != match[1] || row[2] != match[2]) {
			t.Errorf("%s ran with caches %q %q", row[0], row[1], row[2])
		}
	}
	for _, command := range []string{"vet", "test", "build", "staticcheck"} {
		if !seen[command] {
			t.Errorf("the environment trace omits %s", command)
		}
	}
	if strings.Contains(f.traced(), "install ") {
		t.Fatalf("the build ran go install though staticcheck holds the pin:\n%s", f.traced())
	}
	for name := range goUtilities {
		if want := "    not updated: " + filepath.Join(bin, name) + "\n"; strings.Count(out, want) != 1 {
			t.Errorf("the output does not hold %q once", want)
		}
	}
	if !strings.Contains(out, "    Codex sandbox: installed commands were not updated; run ./build.sh outside the sandbox to install.\n") ||
		strings.Contains(out, "\n    installed: ") {
		t.Fatalf("the build misreported its installs:\n%s", out)
	}
	if after := f.installed(bin); !maps.Equal(after, before) {
		t.Fatalf("the build changed installed utilities: %v", after)
	}
	if entries, err := os.ReadDir(f.tmp); err != nil || len(entries) != 0 {
		t.Fatalf("the build left %v (%v)", entries, err)
	}
	// The launcher hands the build its persistent private Go cache, which
	// the build can write: every command uses it, and it outlives the build.
	persistent := filepath.Join(t.TempDir(), "gavel-launch", "go-cache")
	if err := os.MkdirAll(persistent, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, filepath.Dir(f.trace), map[string]string{filepath.Base(f.trace) + ".env": ""})
	out, errOut, code = f.build(t, []string{"CODEX_SANDBOX=seatbelt", "FAKE_STATICCHECK_INFO=" + staticcheckInfo,
		"GOCACHE=" + persistent, "STATICCHECK_CACHE=" + filepath.Join(locked, "staticcheck")})
	if match = sandboxCaches.FindStringSubmatch(out); code != 0 || match == nil || match[1] != persistent {
		t.Fatalf("the build did not keep the launcher's Go cache: exit %d:\n%s%s", code, out, errOut)
	}
	for line := range strings.SplitSeq(strings.TrimSpace(readText(f.trace+".env")), "\n") {
		if row := strings.Split(line, "\t"); row[0] != "env" && row[1] != persistent {
			t.Errorf("%s ran with Go cache %q, not the launcher's", row[0], row[1])
		}
	}
	if info, err := os.Stat(persistent); err != nil || !info.IsDir() {
		t.Fatalf("the build removed the launcher's Go cache: %v", err)
	}
}

// A declared child builds once, before the parent's own steps; a child
// whose build.sh differs, or whose build fails, stops the parent before any
// parent step.
func TestGoBuildChildren(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"matching", "mismatched", "failing"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFix(t)
			child := filepath.Join(filepath.Dir(f.dir), "child")
			launcher := "#!/bin/sh\necho \"child built in $(pwd)\"\n[ ! -e fail ]\n"
			writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "gavel-children-v1\n../child\n", "build.sh": launcher})
			files := map[string]string{"build.sh": launcher}
			switch mode {
			case "mismatched":
				files["build.sh"] += "# local edit\n"
			case "failing":
				files["fail"] = ""
			}
			writeFiles(t, child, files)
			for _, path := range []string{filepath.Join(f.dir, "build.sh"), filepath.Join(child, "build.sh")} {
				if err := os.Chmod(path, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			out, errOut, code := f.build(t, nil)
			built := strings.Count(out, "child built in ")
			switch mode {
			case "mismatched":
				if code != 1 || built != 0 || !strings.Contains(errOut, "child ../child: build.sh differs from this repository's copy") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
			case "failing":
				if code != 1 || built != 1 || !strings.Contains(errOut, "child ../child: build failed") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
			default:
				header := strings.Index(out, "==> Build child repository ../child\nchild built in ")
				if code != 0 || built != 1 || header < 0 || header > strings.Index(out, "==> Pin the Go toolchain") {
					t.Fatalf("the child did not build once, first: exit %d:\n%s%s", code, out, errOut)
				}
			}
			if mode != "matching" && f.traced() != "" {
				t.Fatalf("the parent ran go after the child stopped it:\n%s", f.traced())
			}
		})
	}
}

// A registry that is a pipe with no writer, or a folder, stops the build at
// once, before any child builds.
func TestGoBuildRegistryNotRegular(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"pipe", "folder"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFix(t)
			child := filepath.Join(filepath.Dir(f.dir), "child")
			launcher := "#!/bin/sh\necho \"child built in $(pwd)\"\n"
			writeFiles(t, f.dir, map[string]string{"build.sh": launcher})
			writeFiles(t, child, map[string]string{"build.sh": launcher})
			for _, path := range []string{filepath.Join(f.dir, "build.sh"), filepath.Join(child, "build.sh")} {
				if err := os.Chmod(path, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "pipe" {
				if err := os.MkdirAll(filepath.Join(f.dir, "gavel"), 0o755); err != nil {
					t.Fatal(err)
				}
				fifoRegistry(t, f.dir)
			} else if err := os.MkdirAll(filepath.Join(f.dir, registry), 0o755); err != nil {
				t.Fatal(err)
			}
			var out, errOut string
			var code int
			inTime(t, func() { out, errOut, code = f.build(t, nil) })
			// The line appears whole, once, on stderr alone.
			whole := strings.TrimSuffix(notRegular, "\n")
			lines := 0
			for line := range strings.SplitSeq(errOut, "\n") {
				if line == whole {
					lines++
				}
			}
			if code != 1 || lines != 1 || strings.Contains(out, whole) ||
				strings.Contains(out, "child built in ") || f.traced() != "" {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// toolOnly returns a PATH folder that holds only the named commands.
func toolOnly(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// newMarkdownFix is a committed Go repository, with no Go toolchain on PATH,
// for the builds that run only the Markdown checks. source adds a Go file.
func newMarkdownFix(t *testing.T, source bool) *goBuildFix {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{"go.mod": "module example.com/widget\n\ngo 1.24\n", "README.md": "# widget\n\nA widget.\n"}
	if source {
		files["main.go"] = "// source\n"
	}
	writeFiles(t, dir, files)
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "fixture")
	env := slices.DeleteFunc(fixtureEnv(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return key == "PATH" || key == "TMPDIR" || slices.Contains(gitLocation, key)
	})
	return &goBuildFix{dir: dir, env: append(env, "PATH="+toolOnly(t, "git"), "TMPDIR="+t.TempDir())}
}

//gavel:serial changes the working directory to isolate trace cleanup
func TestGoBuildWithoutTrace(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	files := map[string]string{".env": "keep environment", ".toolchain": "keep toolchain"}
	writeFiles(t, dir, files)
	f := newMarkdownFix(t, false)
	if out, errOut, code := f.build(t, nil); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	for name, want := range files {
		if readText(filepath.Join(dir, name)) != want {
			t.Errorf("a fixture without a trace changed %s", name)
		}
	}
}

// A repository with go.mod and no unignored Go file skips the Go steps once
// and runs the Markdown checks; a Go file with no Go toolchain fails.
func TestGoBuildNoPackage(t *testing.T) {
	t.Parallel()
	const notice = "==> Skip Go steps: no .go files yet"
	for _, tc := range []struct {
		name  string
		files map[string]string
		fails bool
	}{
		{"go.mod and no Go file", nil, false},
		{"ignored Go file", map[string]string{".git/info/exclude": "scratch/\n", "scratch/main.go": "// ignored\n"}, false},
		{"a Go file without the toolchain", map[string]string{"main.go": "package main\n\nfunc main() {}\n"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newMarkdownFix(t, false)
			writeFiles(t, f.dir, tc.files)
			out, errOut, code := f.build(t, nil)
			if tc.fails {
				if code != 1 || strings.Contains(out, notice) || !strings.Contains(errOut, "go: command not found") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
				return
			}
			if code != 0 || strings.Count(out, notice) != 1 || !strings.Contains(out, "==> Check markdown for bare AC, AT, and IE identifiers") {
				t.Fatalf("the build did not skip the Go steps once and run the scan: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// -m and --markdown run only the Markdown checks, for a Markdown-only change
// in Git; any other change runs the full build, and a finding, a target name
// or a folder outside Git stops them. An unsupported option exits 2 and names
// the flags.
func TestGoBuildMarkdownMode(t *testing.T) {
	t.Parallel()
	const notice = "==> Markdown checks only; run ./build.sh before Package"
	for _, flag := range []string{"--markdown", "-m"} {
		f := newMarkdownFix(t, true)
		writeFiles(t, f.dir, map[string]string{"README.md": "# widget\n\nA widget.\nOne more line.\n"})
		if out, errOut, code := f.build(t, nil, flag); code != 0 || strings.Count(out, notice) != 1 ||
			!strings.Contains(out, "==> Check markdown for bare AC, AT, and IE identifiers") {
			t.Fatalf("%s: exit %d:\n%s%s", flag, code, out, errOut)
		}
	}
	f := newMarkdownFix(t, false)
	writeFiles(t, f.dir, map[string]string{"README.md": "# widget\n\nOne more line.\n"})
	if out, errOut, code := f.build(t, nil, "-m"); code != 0 || !strings.Contains(out, notice) {
		t.Fatalf("no-package state: exit %d:\n%s%s", code, out, errOut)
	}
	for _, tc := range []struct {
		name, changed string
		files         map[string]string
		code          int
	}{
		{"edited source", "main.go", map[string]string{"main.go": "// edit\n"}, 1},
		{"untracked file", "notes.txt", map[string]string{"notes.txt": "note\n"}, 1},
		// Git quotes a name with a control character, so it cannot pass as a .md path.
		{"name ending in a newline", `"notes.md\n"`, map[string]string{"notes.md\n": "note\n"}, 1},
		{"bare identifier", "", map[string]string{"README.md": "# widget\n\n- See AC12 for the change.\n"}, 1},
		{"target name", "", nil, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newMarkdownFix(t, true)
			args := []string{"--markdown"}
			if tc.files == nil {
				args = append(args, "widget")
			} else {
				writeFiles(t, f.dir, mergeFiles(map[string]string{"README.md": "# widget\n\nOne more line.\n"}, tc.files))
			}
			out, errOut, code := f.build(t, nil, args...)
			if code != tc.code {
				t.Fatalf("exit %d, want %d:\n%s%s", code, tc.code, out, errOut)
			}
			// The fixture has no Go toolchain, so the full build it falls
			// back to stops after the line that names the changed file.
			if tc.changed != "" && (!strings.HasPrefix(out, "\n==> Full build: "+tc.changed+" changed, and --markdown covers only Markdown\n") ||
				strings.Contains(out, notice)) {
				t.Fatalf("the fallback does not name %s:\n%s%s", tc.changed, out, errOut)
			}
		})
	}
	t.Run("outside Git", func(t *testing.T) {
		t.Parallel()
		f := newMarkdownFix(t, true)
		if err := os.RemoveAll(filepath.Join(f.dir, ".git")); err != nil {
			t.Fatal(err)
		}
		if out, errOut, code := f.build(t, nil, "--markdown"); code != 1 || !strings.Contains(errOut, "build: --markdown needs a Git work tree; run ./build.sh") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("unsupported option", func(t *testing.T) {
		t.Parallel()
		f := newMarkdownFix(t, true)
		if out, errOut, code := f.build(t, nil, "--bogus"); code != 2 || !strings.Contains(errOut, "unsupported option") ||
			!strings.Contains(errOut, "-m, --markdown") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// treeState reads every path under root with its type, mode, link target and
// content hash; no timestamps.
func treeState(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		fmt.Fprintf(&b, "%s %s", rel, info.Mode())
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, _ := os.Readlink(path)
			fmt.Fprintf(&b, " -> %s", target)
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, " %x", sha256.Sum256(data))
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// A full build, a Markdown pass and a refused target leave .git as it was,
// with a changed and an untracked file in the tree.
func TestGoBuildKeepsGitMetadata(t *testing.T) {
	t.Parallel()
	f := newMarkdownFix(t, false)
	writeFiles(t, f.dir, map[string]string{"README.md": "# widget\n\nOne more line.\n", "notes.md": "Untracked note.\n"})
	for _, r := range []struct {
		name string
		args []string
		code int
	}{{"full build", nil, 0}, {"Markdown pass", []string{"--markdown"}, 0}, {"refused target", []string{"widget"}, 2}} {
		before := treeState(t, filepath.Join(f.dir, ".git"))
		if out, errOut, code := f.build(t, nil, r.args...); code != r.code {
			t.Fatalf("%s: exit %d, want %d:\n%s%s", r.name, code, r.code, out, errOut)
		}
		if treeState(t, filepath.Join(f.dir, ".git")) != before {
			t.Fatalf("%s changed Git metadata", r.name)
		}
	}
}

// hangingVersion answers help, then hangs on --version in its own child that
// ignores TERM, and writes its own PID and the child's to PROBE_PIDS. With
// FINISH_PROBE, it answers once that file exists.
const hangingVersion = `#!/bin/sh
case "$1" in -h | -\? | --help)
  printf 'alpha v1.0.0\nFake alpha utility\nexample.com/widget\n\nUsage\n  alpha [options]\n\nOptions\n  -h, -?, --help  show this help\n'
  exit 0
esac
trap '' TERM
sleep 60 &
child=$!
printf '%d %d\n' "$$" "$child" >"$PROBE_PIDS"
if [ -n "${FINISH_PROBE:-}" ]; then
  while [ ! -f "$FINISH_PROBE" ]; do sleep 0.05; done
  case "$1" in alpha) echo 'alpha v1.0.0' ;; widget) echo 'widget v1.2.3' ;; *) echo 'zeta v2.0.0' ;; esac
  exit 0
fi
wait "$child"
`

// TestGoBuildChild runs the Go build in a child test binary, for the tests
// that signal or kill the build.
func TestGoBuildChild(t *testing.T) {
	dir := os.Getenv("GAVEL_GO_BUILD_CHILD_DIR")
	if dir == "" {
		t.Skip("runs only as the child of the Go build signal tests")
	}
	// The child is its own process, so it can change folder as gavel's
	// command does before Main.
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	// GAVEL_GO_BUILD_CHILD_ARGS adds the build's arguments, split at spaces.
	os.Exit(Main("v1.0.0", append([]string{"v1.0.0"}, strings.Fields(os.Getenv("GAVEL_GO_BUILD_CHILD_ARGS"))...), os.Stdout, os.Stderr))
}

// startGoBuild starts the fixture's build in a child test binary in its own
// process group, with extra variables, and returns it with its output.
func startGoBuild(t *testing.T, f *goBuildFix, extra ...string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGoBuildChild$")
	cmd.Env = append(slices.Clone(f.env), append(extra, "GAVEL_GO_BUILD_CHILD_DIR="+f.dir)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if t.Failed() && cmd.ProcessState == nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
	})
	return cmd, &out
}

// probeStopped reports whether pid is gone. A killed orphan can remain a
// zombie under container init on Linux.
func probeStopped(pid int) bool {
	if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		return true
	}
	if runtime.GOOS == "linux" {
		stat, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		i := bytes.LastIndexByte(stat, ')')
		return i >= 0 && bytes.HasPrefix(stat[i+1:], []byte(" Z "))
	}
	return false
}

// The --version probe runs in its own process group with a 5-second
// deadline. A hang fails at the deadline, a signal to the build ends it at
// once with 128 plus the signal and leaves a bystander in the build's group,
// and a probe that answers does not wait. Every probe process stops, and the installed
// utility stays as it was unless the probe answered.
//
//gavel:serial its timing checks must not share the package with the parallel tests
func TestGoBuildVersionProbe(t *testing.T) {
	phases := []string{"deadline", "finish"}
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
		phases = append(phases, "interrupt/"+sig.String())
	}
	for i, phase := range phases {
		t.Run(phase, func(t *testing.T) {
			t.Parallel()
			var signal syscall.Signal
			if i >= 2 {
				signal = []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM}[i-2]
				phase = "interrupt"
			}
			testHangingVersion(t, phase, signal)
		})
	}
}

func testHangingVersion(t *testing.T, phase string, signal syscall.Signal) {
	t.Helper()
	f := newGoBuildFix(t)
	scratch := t.TempDir()
	hook, pids, finish := filepath.Join(scratch, "version"), filepath.Join(scratch, "pids"), filepath.Join(scratch, "finish")
	writeFiles(t, scratch, map[string]string{"version": hangingVersion})
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	// The fixture is outside Git, so its build installs into its private folder.
	installed := filepath.Join(f.private(t), "alpha")
	if err := os.MkdirAll(filepath.Dir(installed), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, filepath.Dir(installed), map[string]string{"alpha": "previous install\n"})
	extra := []string{"VERSION_FIXTURE=" + hook, "PROBE_PIDS=" + pids}
	if phase == "finish" {
		extra = append(extra, "FINISH_PROBE="+finish)
	}
	cmd, out := startGoBuild(t, f, extra...)
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	var ids []string
	for len(ids) != 2 {
		select {
		case err := <-finished:
			t.Fatalf("the build ended before the probe: %v\n%s", err, out)
		case <-time.After(10 * time.Millisecond):
			ids = strings.Fields(readText(pids))
		}
	}
	start := time.Now()
	var processes []int
	for _, id := range ids {
		pid, err := strconv.Atoi(id)
		if err != nil || pid < 2 {
			t.Fatalf("bad fixture PID %q", id)
		}
		processes = append(processes, pid)
	}
	group, err := syscall.Getpgid(processes[0])
	if err != nil || group == cmd.Process.Pid || group < 2 {
		t.Fatalf("the probe lacks a private process group: %d, %v", group, err)
	}
	// On failure, kill the group only while a recorded probe process still
	// belongs to it, so a reused group ID is never signaled.
	t.Cleanup(func() {
		if !t.Failed() {
			return
		}
		for _, pid := range processes {
			if pgid, err := syscall.Getpgid(pid); err == nil && pgid == group && !probeStopped(pid) {
				_ = syscall.Kill(-group, syscall.SIGKILL)
				return
			}
		}
	})
	switch phase {
	case "finish":
		writeFiles(t, scratch, map[string]string{"finish": ""})
	case "interrupt":
		// A bystander in the build's group must survive a signal sent to the build.
		bystander := exec.Command("sleep", "60")
		bystander.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: cmd.Process.Pid}
		if err := bystander.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			var status syscall.WaitStatus
			if pid, err := syscall.Wait4(bystander.Process.Pid, &status, syscall.WNOHANG, nil); err != nil || pid != 0 {
				t.Errorf("the bystander exited: pid %d status %v err %v", pid, status, err)
				return
			}
			_ = bystander.Process.Kill()
			_ = bystander.Wait()
		}()
		if err := cmd.Process.Signal(signal); err != nil {
			t.Fatal(err)
		}
	}
	if err := <-finished; (err == nil) != (phase == "finish") {
		t.Fatalf("the build ended with %v:\n%s", err, out)
	}
	const diagnostic = "utility alpha: --version timed out after 5 seconds"
	elapsed := time.Since(start)
	switch phase {
	case "finish":
		if elapsed >= 4*time.Second {
			t.Fatal("an answered probe waited for its deadline")
		}
	case "interrupt":
		if cmd.ProcessState.ExitCode() != 128+int(signal) || elapsed >= 4*time.Second || strings.Contains(out.String(), diagnostic) {
			t.Fatalf("interrupt: %v after %s:\n%s", cmd.ProcessState, elapsed, out)
		}
		if left, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-*")); len(left) != 0 {
			t.Fatalf("the interrupted build left %v", left)
		}
	case "deadline":
		if elapsed < 4500*time.Millisecond || elapsed > 8*time.Second || strings.Count(out.String(), diagnostic) != 1 {
			t.Fatalf("wrong timeout after %s:\n%s", elapsed, out)
		}
	}
	// A signal stops the probe at once; otherwise its own deadline does.
	deadline := start.Add(10 * time.Second)
	if phase == "interrupt" {
		deadline = start.Add(3 * time.Second)
	}
	for _, pid := range append(processes, group) {
		for !probeStopped(pid) {
			if time.Now().After(deadline) {
				t.Fatalf("process %d outlived the probe", pid)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	if phase != "finish" && readText(installed) != "previous install\n" {
		t.Fatal("a failed probe replaced the installed utility")
	}
}

// A signal that comes after a probe that answered still ends the build with
// 143, and the build leaves nothing behind.
func TestGoBuildSignalAfterProbe(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	cmd, out := startGoBuild(t, f, "FAKE_HELP_SIGNAL=1")
	_ = cmd.Wait()
	if cmd.ProcessState.ExitCode() != 143 || !strings.Contains(f.traced(), "version alpha\n") {
		t.Fatalf("exit %v:\n%s", cmd.ProcessState, out)
	}
	f.noArtifacts(t)
}
