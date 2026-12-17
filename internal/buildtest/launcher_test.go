package buildtest

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// fakeLaunchGo stands in for go in the launcher tests. It traces each call
// with the folder that holds GOBIN and with GOCACHE, answers go env GOCACHE,
// and installs or builds by copying the real gavel in REAL_GAVEL. FAKE_GO_FAIL
// fails every call, as go does offline without its modules.
const fakeLaunchGo = `#!/bin/bash
printf 'go %s GOBIN-in=%s GOCACHE=%s\n' "$*" "${GOBIN%/*}" "${GOCACHE:-}" >>"$FAKE_TRACE"
if [ -n "${FAKE_GO_FAIL:-}" ]; then echo 'go: cannot reach the module proxy' >&2; exit 1; fi
case "$1" in
env) printf '%s\n' "${GOCACHE:-}" ;;
install)
  if [ -n "${FAKE_INSTALL_TERM:-}" ]; then kill -TERM "$PPID"; exit 1; fi
  cp "$REAL_GAVEL" "$GOBIN/gavel" && chmod 775 "$GOBIN/gavel" ;;
build)
  if [ -n "${FAKE_NOEXEC:-}" ]; then : >"$3"; exit 0; fi
  cp "$REAL_GAVEL" "$3" ;;
esac
`

// fakeGavel traces any call, so a test sees that the launcher never runs a
// gavel found on PATH.
const fakeGavel = `#!/bin/bash
printf 'PATH gavel %s\n' "$*" >>"$FAKE_TRACE"
`

// launcher is one fixture repository with its own launcher cache, temporary
// folder and trace.
type launcher struct {
	dir, cache, tmp, trace string
	env                    []string
}

func newLauncher(t *testing.T, module string) *launcher {
	t.Helper()
	l := &launcher{dir: t.TempDir(), cache: filepath.Join(t.TempDir(), "cache"), tmp: t.TempDir(), trace: filepath.Join(t.TempDir(), "trace")}
	writeBuildFixture(t, filepath.Join(l.dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(l.dir, "go.mod"), []byte("module "+module+"\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(l.dir, "cmd/gavel/main.go"), []byte("package main\n"), 0o644)
	real, err := exec.LookPath("gavel")
	if err != nil {
		t.Fatal(err)
	}
	bin := fakeBinDir(t, map[string]string{"go": fakeLaunchGo, "gavel": fakeGavel})
	l.env = append(environWithout(t, sandboxMarker, "GOCACHE", "XDG_CACHE_HOME", "TMPDIR"), "NO_COLOR=1", "FAKE_TRACE="+l.trace,
		"REAL_GAVEL="+real, "XDG_CACHE_HOME="+l.cache, "TMPDIR="+l.tmp, "PATH="+bin+":"+getVar(t, "PATH"))
	return l
}

// run runs ./build.sh with args and extra environment, and returns its
// output and exit status.
func (l *launcher) run(t *testing.T, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bash5, append([]string{"./build.sh"}, args...)...)
	cmd.Dir = l.dir
	cmd.Env = append(append([]string{}, l.env...), env...)
	out, err := cmd.CombinedOutput()
	return string(out), buildExitCode(t, err)
}

func (l *launcher) traced() string {
	data, _ := os.ReadFile(l.trace)
	return string(data)
}

// TestLauncher checks how the Go launcher starts gavel: the pinned release
// from a private cache, installed once and then started offline, or in gavel
// itself a binary built for this run. A gavel on PATH is never run, and a
// build's own exit status and message pass through unchanged.
func TestLauncher(t *testing.T) {
	t.Parallel()
	pin := gavelVersion
	key, err := launchKey(pin)
	if err != nil {
		t.Fatal(err)
	}
	install := "go install github.com/queone/gavel/cmd/gavel@" + pin
	t.Run("release", func(t *testing.T) {
		t.Parallel()
		l := newLauncher(t, "example.com/widget")
		out, code := l.run(t, nil, "--help")
		folder := filepath.Join(l.cache, "gavel", key)
		if want := install + " GOBIN-in=" + folder + " GOCACHE=\n"; code != 0 || !strings.Contains(out, "Usage:") || l.traced() != want {
			t.Fatalf("first install: exit %d, trace %q, want %q:\n%s", code, l.traced(), want, out)
		}
		if info, err := os.Stat(filepath.Join(l.cache, "gavel")); err != nil || info.Mode().Perm() != 0o700 {
			t.Fatalf("cache folder %v, %v", info, err)
		}
		if entries, _ := os.ReadDir(folder); len(entries) != 1 || entries[0].Name() != "gavel" {
			t.Fatalf("cache key folder holds %v", entries)
		}
		if info, err := os.Stat(filepath.Join(folder, "gavel")); err != nil || info.Mode().Perm() != 0o700 {
			t.Fatalf("cached executable %v, %v", info, err)
		}
		// Once cached, start-up makes no go call, so it works offline.
		before := l.traced()
		if out, code := l.run(t, []string{"FAKE_GO_FAIL=1"}, "--help"); code != 0 || !strings.Contains(out, "Usage:") || l.traced() != before {
			t.Fatalf("offline start: exit %d, trace %q:\n%s", code, l.traced(), out)
		}
		out, code = l.run(t, []string{"FAKE_GO_FAIL=1"}, "--bogus")
		if code != 2 || !strings.Contains(out, "unsupported option") || strings.Contains(out, "exit status") || l.traced() != before {
			t.Fatalf("failing build: exit %d, trace %q:\n%s", code, l.traced(), out)
		}
	})
	t.Run("first install fails", func(t *testing.T) {
		t.Parallel()
		l := newLauncher(t, "example.com/widget")
		out, code := l.run(t, []string{"FAKE_GO_FAIL=1"}, "-v")
		want := "build.sh: cannot install gavel " + pin + "; a first install needs its Go modules and a usable Go toolchain\n"
		if code != 1 || !strings.Contains(out, "go: cannot reach the module proxy\n"+want) || strings.Contains(l.traced(), "PATH gavel") {
			t.Fatalf("exit %d, trace %q:\n%s", code, l.traced(), out)
		}
		assertEmptyDir(t, filepath.Join(l.cache, "gavel", key))
		// A signal during the install removes the stage.
		if out, code := l.run(t, []string{"FAKE_INSTALL_TERM=1"}, "-v"); code != 143 {
			t.Fatalf("signal during install: exit %d:\n%s", code, out)
		}
		assertEmptyDir(t, filepath.Join(l.cache, "gavel", key))
	})
	t.Run("cache folder with an access list", func(t *testing.T) {
		t.Parallel()
		if runtime.GOOS != "darwin" {
			t.Skip("chmod +a is macOS only")
		}
		l := newLauncher(t, "example.com/widget")
		shared := filepath.Join(l.cache, "gavel")
		if err := os.MkdirAll(shared, 0o700); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("chmod", "+a", "everyone allow add_file", shared).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		out, code := l.run(t, nil, "-v")
		if code != 1 || !strings.Contains(out, "build.sh: "+shared+" must be a folder that only you can write") || l.traced() != "" {
			t.Fatalf("exit %d, trace %q:\n%s", code, l.traced(), out)
		}
	})
	t.Run("shared cache folder", func(t *testing.T) {
		t.Parallel()
		l := newLauncher(t, "example.com/widget")
		shared := filepath.Join(l.cache, "gavel")
		if err := os.MkdirAll(shared, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(shared, 0o775); err != nil {
			t.Fatal(err)
		}
		out, code := l.run(t, nil, "-v")
		if code != 1 || !strings.Contains(out, "build.sh: "+shared+" must be a folder that only you can write") || l.traced() != "" {
			t.Fatalf("exit %d, trace %q:\n%s", code, l.traced(), out)
		}
	})
	t.Run("private cache entries", func(t *testing.T) {
		t.Parallel()
		for _, entry := range []string{pin, key, filepath.Join(key, "gavel")} {
			t.Run(entry, func(t *testing.T) {
				t.Parallel()
				l := newLauncher(t, "example.com/widget")
				folder := filepath.Join(l.cache, "gavel", key)
				if err := os.MkdirAll(folder, 0o700); err != nil {
					t.Fatal(err)
				}
				writeBuildFixture(t, filepath.Join(folder, "gavel"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
				path := filepath.Join(l.cache, "gavel", entry)
				if err := os.Chmod(path, 0o775); err != nil {
					t.Fatal(err)
				}
				out, code := l.run(t, nil, "--help")
				if code != 1 || !strings.Contains(out, path) || l.traced() != "" {
					t.Fatalf("exit %d, trace %q, want refusal naming %s:\n%s", code, l.traced(), path, out)
				}
			})
		}
	})
	t.Run("read-only pin or platform folder", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can write a read-only folder")
		}
		for _, entry := range []string{pin, key} {
			t.Run(entry, func(t *testing.T) {
				t.Parallel()
				l := newLauncher(t, "example.com/widget")
				locked := filepath.Join(l.cache, "gavel", entry)
				if err := os.MkdirAll(locked, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(locked, 0o500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { os.Chmod(locked, 0o700) })
				out, code := l.run(t, nil, "--help")
				private := filepath.Join(l.tmp, "gavel-launch-"+strconv.Itoa(os.Getuid()), key)
				want := install + " GOBIN-in=" + private + " GOCACHE=\n"
				if code != 0 || l.traced() != want {
					t.Fatalf("exit %d, trace %q, want %q:\n%s", code, l.traced(), want, out)
				}
				if out, code := l.run(t, []string{"FAKE_GO_FAIL=1"}, "--help"); code != 0 || l.traced() != want {
					t.Fatalf("warm fallback: exit %d, trace %q:\n%s", code, l.traced(), out)
				}
				if err := os.Chmod(locked, 0o700); err != nil {
					t.Fatal(err)
				}
				if out, code := l.run(t, []string{"FAKE_GO_FAIL=1"}, "--help"); code != 0 || l.traced() != want {
					t.Fatalf("warm fallback after restoring normal cache: exit %d, trace %q:\n%s", code, l.traced(), out)
				}
			})
		}
	})
	t.Run("gavel itself", func(t *testing.T) {
		t.Parallel()
		l := newLauncher(t, "github.com/queone/gavel")
		built := regexp.MustCompile(`^go build -o ` + regexp.QuoteMeta(l.tmp) + `/gavel-self\.[^/ ]+/gavel \./cmd/gavel GOBIN-in= GOCACHE=\n$`)
		out, code := l.run(t, nil, "--help")
		if code != 0 || !strings.Contains(out, "Usage:") || !built.MatchString(l.traced()) {
			t.Fatalf("exit %d, trace %q:\n%s", code, l.traced(), out)
		}
		assertEmptyDir(t, l.tmp)
		out, code = l.run(t, nil, "--bogus")
		if code != 2 || !strings.Contains(out, "unsupported option") || strings.Contains(out, "exit status") {
			t.Fatalf("failing build: exit %d:\n%s", code, out)
		}
		assertEmptyDir(t, l.tmp)
		if out, code := l.run(t, []string{"FAKE_GO_FAIL=1"}, "-v"); code != 1 || strings.Contains(out, "build.sh: cannot install") {
			t.Fatalf("failed compile: exit %d:\n%s", code, out)
		}
		assertEmptyDir(t, l.tmp)
		if out, code := l.run(t, []string{"FAKE_NOEXEC=1"}, "-v"); code != 126 {
			t.Fatalf("binary that cannot start: exit %d:\n%s", code, out)
		}
		assertEmptyDir(t, l.tmp)
	})
	// The launcher passes its arguments, with their bounds, after build and
	// the pin to the cached gavel, and after build worktree in gavel itself.
	t.Run("arguments", func(t *testing.T) {
		t.Parallel()
		args := []string{"a b", "", "-v"}
		recorder := filepath.Join(t.TempDir(), "recorder")
		writeBuildFixture(t, recorder, []byte("#!/bin/bash\nprintf '[%s]' \"$@\" >>\"$FAKE_ARGS\"\necho >>\"$FAKE_ARGS\"\n"), 0o755)
		for module, want := range map[string]string{
			"example.com/widget":      "[build][" + pin + "][a b][][-v]\n",
			"github.com/queone/gavel": "[build][worktree][a b][][-v]\n",
		} {
			l := newLauncher(t, module)
			record := filepath.Join(t.TempDir(), "args")
			env := []string{"REAL_GAVEL=" + recorder, "FAKE_ARGS=" + record}
			for range 2 {
				if out, code := l.run(t, env, args...); code != 0 {
					t.Fatalf("%s: exit %d:\n%s", module, code, out)
				}
			}
			if got := string(mustRead(t, record)); got != want+want {
				t.Errorf("%s: gavel got %q, want %q twice", module, got, want)
			}
		}
	})
	// Under the Codex marker, an unwritable cache moves the launcher's cache
	// and the Go build cache into one private temporary folder.
	t.Run("sandbox", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can write a locked folder")
		}
		l := newLauncher(t, "example.com/widget")
		locked := filepath.Join(t.TempDir(), "locked")
		if err := os.Mkdir(locked, 0o555); err != nil {
			t.Fatal(err)
		}
		private := filepath.Join(l.tmp, "gavel-launch-"+strconv.Itoa(os.Getuid()))
		// The installed gavel records the Go cache it was started with.
		recorder, seen := filepath.Join(t.TempDir(), "recorder"), filepath.Join(t.TempDir(), "gocache")
		writeBuildFixture(t, recorder, []byte("#!/bin/bash\nprintf '%s\\n' \"${GOCACHE:-}\" >>\""+seen+"\"\n"), 0o755)
		out, code := l.run(t, []string{sandboxMarker + "=seatbelt", "XDG_CACHE_HOME=" + filepath.Join(locked, "cache"), "GOCACHE=" + filepath.Join(locked, "go"),
			"REAL_GAVEL=" + recorder}, "--help")
		want := install + " GOBIN-in=" + filepath.Join(private, key) + " GOCACHE=" + filepath.Join(private, "go-cache") + "\n"
		if code != 0 || l.traced() != want {
			t.Fatalf("exit %d, trace %q, want %q:\n%s", code, l.traced(), want, out)
		}
		if info, err := os.Stat(private); err != nil || info.Mode().Perm() != 0o700 {
			t.Fatalf("private folder %v, %v", info, err)
		}
		// The build gets the same persistent cache, which outlives the launch.
		if got := string(mustRead(t, seen)); got != filepath.Join(private, "go-cache")+"\n" {
			t.Fatalf("gavel started with GOCACHE %q", got)
		}
		if info, err := os.Stat(filepath.Join(private, "go-cache")); err != nil || !info.IsDir() {
			t.Fatalf("the launch removed its Go cache: %v", err)
		}
		// With the pin now cached, every full build gets that cache, with a
		// tier too. Help and Markdown keep the caller's.
		env := []string{sandboxMarker + "=seatbelt", "XDG_CACHE_HOME=" + filepath.Join(locked, "cache"), "GOCACHE=" + filepath.Join(locked, "go")}
		for _, tc := range []struct {
			args []string
			own  bool
		}{
			{nil, true}, {[]string{"-v"}, true}, {[]string{"-c", "fast"}, true}, {[]string{"--check=fast"}, true},
			{[]string{"-v", "-c", "fast"}, true}, {[]string{"--markdown"}, false}, {[]string{"--help"}, false},
		} {
			if err := os.Remove(seen); err != nil {
				t.Fatal(err)
			}
			want := filepath.Join(locked, "go")
			if tc.own {
				want = filepath.Join(private, "go-cache")
			}
			if out, code := l.run(t, env, tc.args...); code != 0 || string(mustRead(t, seen)) != want+"\n" {
				t.Fatalf("%v: exit %d, gavel started with GOCACHE %q, want %q:\n%s", tc.args, code, mustRead(t, seen), want, out)
			}
		}
	})
	// gavel pins for the release too, and its prep runs no go, so main hands
	// every command to the launcher with no pin of its own.
	// Each argument prints in brackets, so a split or joined argument shows.
	t.Run("main launches with no pin", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
		writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
		command := "unset GOTOOLCHAIN\nsource ./build.sh\n" +
			"build_launch() { printf '%d:' \"$#\"; [ \"$#\" -eq 0 ] || printf '[%s]' \"$@\"; printf '|%s\\n' \"${GOTOOLCHAIN-unset}\"; }\n" +
			"main\nmain prep -h\nmain prep v1.2.3 'two words'\nmain prep v1.2.3 'two words' -n\nmain v1.2.3 'two words' --tree=abc\nmain --fix\n"
		want := "0:|unset\n2:[prep][-h]|unset\n3:[prep][v1.2.3][two words]|unset\n4:[prep][v1.2.3][two words][-n]|unset\n" +
			"3:[v1.2.3][two words][--tree=abc]|unset\n1:[--fix]|unset\n"
		if out, err := run(t, dir, "", "-c", command); err != nil || out != want {
			t.Fatalf("main err=%v, got:\n%s\nwant:\n%s", err, out, want)
		}
	})
}

func TestSeedLaunchCacheMode(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe, cache := filepath.Join(dir, "fixture-gavel"), filepath.Join(dir, "cache")
	writeBuildFixture(t, exe, []byte("#!/bin/sh\n"), 0o755)
	if err := os.Chmod(exe, 0o775); err != nil {
		t.Fatal(err)
	}
	if err := seedLaunchCache(cache, exe); err != nil {
		t.Fatal(err)
	}
	key, err := launchKey(gavelVersion)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(cache, "gavel", key, "gavel"))
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("cached fixture mode: %v, %v", info, err)
	}
}

// TestDropLaunchCopy checks that a worktree build removes only the binary
// the launcher named, and never a file beside it.
func TestDropLaunchCopy(t *testing.T) {
	t.Parallel()
	real, err := exec.LookPath("gavel")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module github.com/queone/gavel\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/gavel/main.go"), []byte("package main\n"), 0o644)
	copyDir := filepath.Join(t.TempDir(), "gavel-self.abc123")
	binary, sibling := filepath.Join(copyDir, "gavel"), filepath.Join(copyDir, "keep")
	writeBuildFixture(t, binary, mustRead(t, real), 0o755)
	writeBuildFixture(t, sibling, []byte("keep\n"), 0o644)
	for _, named := range []string{"", copyDir} {
		cmd := exec.Command(binary, "build", "worktree", "--help")
		cmd.Dir = dir
		cmd.Env = append(environWithout(t, "GAVEL_LAUNCH_COPY"), "GAVEL_LAUNCH_COPY="+named)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("named %q: %v:\n%s", named, err, out)
		}
		_, binErr := os.Stat(binary)
		if _, err := os.Stat(sibling); err != nil || (binErr == nil) != (named == "") {
			t.Fatalf("named %q: binary %v, sibling %v", named, binErr, err)
		}
	}
}

// TestGavelBuildRefusals runs gavel build without the launcher's arguments.
func TestGavelBuildRefusals(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n"), 0o644)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "run ./build.sh, which passes the gavel version it pins"},
		{[]string{"go"}, "run ./build.sh, which passes the gavel version it pins"},
		{[]string{"go", "v0.0.1"}, "run ./build.sh, which passes the gavel version it pins"},
		{[]string{"v0.0.1"}, "build.sh pins gavel v0.0.1, but this is gavel " + gavelVersion + "; run ./build.sh"},
		{[]string{"worktree"}, "worktree builds only gavel itself; run ./build.sh"},
	} {
		cmd := command(t, "gavel", append([]string{"build"}, tc.args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if buildExitCode(t, err) != 2 || !strings.Contains(string(out), tc.want) {
			t.Errorf("gavel build %v: %v:\n%s", tc.args, err, out)
		}
	}
}

// TestBuildDetectsStack refuses manifests that name two stacks, naming the
// files, before any check runs.
func TestBuildDetectsStack(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		files []string
		want  string
	}{
		{[]string{"go.mod", "Cargo.toml"}, "build: found go.mod and Cargo.toml; keep the manifest of one stack"},
		{[]string{"Cargo.toml", "Package.swift"}, "build: found Cargo.toml and Package.swift; keep the manifest of one stack"},
	} {
		dir := t.TempDir()
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
		for _, name := range tc.files {
			writeBuildFixture(t, filepath.Join(dir, name), nil, 0o644)
		}
		gitCommitAll(t, dir)
		out, err := run(t, dir, "", "./build.sh")
		if buildExitCode(t, err) != 1 || !strings.Contains(out, tc.want) || strings.Contains(out, "==>") {
			t.Errorf("%v: %v:\n%s", tc.files, err, out)
		}
	}
}

// TestOneLauncher checks that canon holds one build.sh for every stack: it
// names no stack, pins one gavel, holds only the launcher and the drift
// notice, parses, and the root keeps a copy of it.
func TestOneLauncher(t *testing.T) {
	t.Parallel()
	master := mustRead(t, canonPath("build.sh"))
	header := "#!/usr/bin/env bash\n# build.sh — gavel launcher.\n# Requires Bash 5.0 or later. gavel build runs the build, prep and the release.\n"
	if !bytes.HasPrefix(master, []byte(header)) || len(launcherPin.FindAll(master, -1)) != 1 || bytes.Contains(master, []byte("_build_stack")) {
		t.Error("canon/build.sh lacks the header or one _build_pin line, or names a stack")
	}
	allowed := []string{"_launch_private", "_launch_writable", "_launch_folder", "_launch_gocache", "_launch_install",
		"build_launch", "_go_module", "_tmp_root", "main"}
	var defined []string
	for line := range strings.SplitSeq(string(master), "\n") {
		if name, _, found := strings.Cut(line, "() {"); found {
			defined = append(defined, name)
		}
	}
	if !slices.Equal(defined, allowed) {
		t.Errorf("canon/build.sh defines %q, want only %q", defined, allowed)
	}
	if !bytes.Contains(master, []byte("\nmain() {\n  build_launch \"$@\"\n}\n")) {
		t.Error("main does not send every command to build_launch")
	}
	lower := strings.ToLower(string(master))
	for _, word := range []string{"govna", "cargo", "swift", "child repositories (identical"} {
		if strings.Contains(lower, word) {
			t.Errorf("canon/build.sh holds %q", word)
		}
	}
	if info, err := os.Stat(canonPath("build.sh")); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("canon/build.sh mode: %v %v", info, err)
	}
	err := filepath.WalkDir(canonPath("."), func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == "build.sh" && path != canonPath("build.sh") {
			t.Errorf("another build.sh master: %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(master, mustRead(t, "../../build.sh")) {
		t.Error("root build.sh differs from canon/build.sh")
	}
	if out, err := run(t, t.TempDir(), string(master), "-n"); err != nil {
		t.Fatal(err, out)
	}
}

// TestBuildStopsOnOldBash checks that the master holds one Bash version check
// before its first command, can be sourced without running main, and, when an
// older Bash exists, stops under it with the install hint and no step run.
func TestBuildStopsOnOldBash(t *testing.T) {
	t.Parallel()
	const gate = `if [ "${BASH_VERSINFO[0]}" -lt 5 ]; then`
	script := string(masterScript(t))
	if strings.Count(script, gate) != 1 || strings.Index(script, gate) > strings.Index(script, "set -euo pipefail") {
		t.Fatal("the master lacks one Bash version check before its first command")
	}
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), []byte(script), 0o755)
	gitCommitAll(t, dir)
	sourced := exec.Command(bash5, "-c", "source ./build.sh && printf sourced")
	sourced.Dir = dir
	if out, err := sourced.CombinedOutput(); err != nil || string(out) != "sourced" {
		t.Fatalf("sourcing ran more than the definitions: %v: %q", err, out)
	}
	const old = "/bin/bash"
	version, err := exec.Command(old, "-c", `printf '%s %s' "${BASH_VERSINFO[0]}" "$BASH_VERSION"`).Output()
	majorText, oldVersion, _ := strings.Cut(string(version), " ")
	if major, convErr := strconv.Atoi(majorText); err != nil || convErr != nil || major >= 5 {
		t.Skipf("%s is Bash 5 or later here, so no older Bash can run the check", old)
	}
	for _, args := range [][]string{{"./build.sh"}, {"./build.sh", "--markdown"}} {
		cmd := exec.Command(old, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if buildExitCode(t, err) != 1 || !strings.Contains(string(out), "build.sh: needs Bash 5.0 or later; this is Bash "+oldVersion+" ("+old+").") ||
			!strings.Contains(string(out), "brew install bash") || strings.Contains(string(out), "==>") {
			t.Errorf("%v under %s: err=%v\n%s", args, old, err, out)
		}
	}
	if out := gitFixtureOutput(t, dir, "status", "--porcelain"); len(out) != 0 {
		t.Fatalf("the stopped build changed files: %q", out)
	}
}
