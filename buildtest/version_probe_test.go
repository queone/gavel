package buildtest

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Capture the probe and a TERM-ignoring child. In prep, the first probe
// succeeds so the hang occurs after prep writes the candidate.
const hangingVersion = `#!/bin/sh
case "$1" in -h | -\? | --help)
  printf 'sample v1.2.3\nSample utility\nexample.com/sample\n\nUsage\n  sample [options]\n\nOptions\n  -h, -?, --help  show this help\n'
  exit 0
esac
if [ -n "${FIRST_PASS:-}" ] && [ ! -f "$FIRST_PASS" ]; then
  touch "$FIRST_PASS"
  echo 'sample v1.2.3'
  exit 0
fi
trap '' TERM
sleep 60 &
child=$!
printf '%d %d\n' "$$" "$child" >"$PROBE_PIDS"
if [ -n "${FINISH_PROBE:-}" ]; then
  while [ ! -f "$FINISH_PROBE" ]; do sleep 0.05; done
  echo 'sample v1.2.3'
  exit 0
fi
wait "$child"
`

func TestVersionProbeOutput(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		stack, call, exit, wrong, noisy string
	}{
		{"go", `_validate_utility_version_output "$PWD/sample" sample 1.2.3`, "exit status 124", "expected exactly", "wrote diagnostics to stderr"},
		{"swift", `_swift_bin_path=$PWD; _swift_scratch=$PWD; _swift_product_count=1
_swift_products=(sample); _swift_product_versions=(1.2.3); _validate_product_versions`, "exited 124", "expected exit 0", "stderr (first 80 bytes)"},
	} {
		t.Run(tc.stack, func(t *testing.T) {
			dir := t.TempDir()
			writeBuildFixture(t, filepath.Join(dir, "build.sh"), mustRead(t, canonPath("stacks/"+tc.stack+"/build.sh")), 0755)
			const utility = `#!/bin/sh
if IFS= read -r line; then echo 'unexpected input' >&2; exit 3; fi
case "$BEHAVIOR" in
  exit) exit 124 ;;
  wrong) echo wrong; exit 0 ;;
  dirty) printf 'sample v1.2.3+dirty\n'; exit 0 ;;
  noisy) echo noisy >&2 ;;
esac
printf 'sample v1.2.3\n'
`
			writeBuildFixture(t, filepath.Join(dir, "sample"), []byte(utility), 0755)
			writeBuildFixture(t, filepath.Join(dir, "release/sample"), []byte(utility), 0755)
			for _, result := range []struct{ behavior, want string }{
				// A release builds from a clean checkout, so its check rejects the +dirty label.
				{"valid", ""}, {"exit", tc.exit}, {"wrong", tc.wrong}, {"dirty", tc.wrong}, {"noisy", tc.noisy},
			} {
				t.Run(result.behavior, func(t *testing.T) {
					ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
					defer cancel()
					script := `source ./build.sh
_color_init
trap 'exit 129' HUP
trap '' TERM
before=$(trap -p HUP INT TERM)
status=0
` + tc.call + ` || status=$?
[[ $(trap -p HUP INT TERM) == "$before" ]] || exit 97
exit "$status"`
					cmd := exec.CommandContext(ctx, bash5, "-c", script)
					cmd.Dir = dir
					cmd.Env = append(environWithout(t, sandboxMarker), "BEHAVIOR="+result.behavior, "NO_COLOR=1")
					cmd.Stdin = strings.NewReader("piped input\n")
					cmd.WaitDelay = time.Second
					out, err := cmd.CombinedOutput()
					if (err == nil) != (result.want == "") || !strings.Contains(string(out), result.want) ||
						ctx.Err() != nil || cmd.ProcessState.ExitCode() == 97 || bytes.Contains(out, []byte("timed out")) {
						t.Fatalf("unexpected probe result: %v\n%s", err, out)
					}
				})
			}
		})
	}
}

// TestVersionProbeDeadline runs before the parallel tests and alone, so its
// timing checks hold; each case has its own fixture and runs in parallel.
//
//gavel:serial its timing checks must not share the package with the parallel tests
func TestVersionProbeDeadline(t *testing.T) {
	for _, stack := range []string{"go", "rust", "swift"} {
		for _, phase := range []string{"build", "shipping"} {
			// The Rust build's own deadline case is a unit test in internal/build.
			if stack == "rust" && phase == "build" {
				continue
			}
			t.Run(stack+"/"+phase, func(t *testing.T) {
				t.Parallel()
				testHangingVersion(t, stack, phase, 0)
			})
		}
		for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
			t.Run(stack+"/interrupt/"+sig.String(), func(t *testing.T) {
				t.Parallel()
				testHangingVersion(t, stack, "interrupt", sig)
			})
		}
		if stack != "go" {
			t.Run(stack+"/prep-interrupt", func(t *testing.T) {
				t.Parallel()
				testHangingVersion(t, stack, "prep-interrupt", syscall.SIGTERM)
			})
		}
	}
	t.Run("build group killed", func(t *testing.T) {
		t.Parallel()
		testHangingVersion(t, "go", "kill", 0)
	})
	t.Run("completed group retired", func(t *testing.T) {
		t.Parallel()
		testHangingVersion(t, "swift", "finish", 0)
	})
}

func TestSignalAfterSuccessfulVersionProbe(t *testing.T) {
	t.Parallel()
	f := newGoBuildFixture(t)
	// The help check starts right after the successful version probe, and the
	// fake utility's help sends TERM to the build.
	out, err := f.build(t, []string{"FAKE_HELP_SIGNAL=1"})
	if buildExitCode(t, err) != 143 || !strings.Contains(f.traceText(t), "version alpha\n") {
		t.Fatalf("build handler did not receive TERM after the version probe: %v\n%s", err, out)
	}
	f.assertNoArtifacts(t)
}

// A killed orphan can remain a zombie under container init on Linux.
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

func testHangingVersion(t *testing.T, stack, phase string, signal syscall.Signal) {
	t.Helper()
	scratch := t.TempDir()
	hook := filepath.Join(scratch, "version")
	writeBuildFixture(t, hook, []byte(hangingVersion), 0755)
	pids := filepath.Join(scratch, "pids")
	args := []string{"./build.sh"}
	var dir, installed, remote, originalRefs string
	var env []string
	name := "sample"
	switch stack {
	case "go":
		if phase == "shipping" {
			dir, remote = t.TempDir(), filepath.Join(scratch, "origin.git")
			prepareReleaseFixture(t, dir, "1.2.3", "probe deadline", remote)
			originalRefs = remoteRefs(t, remote)
			args = append(args, "v1.2.3", "probe deadline", "--tree="+preparedTree(t, dir), "--yes")
			name = "widget"
			installed = filepath.Join(scratch, "bin", name)
			bin := fakeBinDir(t, map[string]string{"go": fakeReleaseGo})
			env = append(environWithout(t, sandboxMarker, "PATH", "GOBIN"), "FAKE_VERSION=1.2.3",
				"FAKE_GOPATH="+scratch, "PATH="+bin+":"+getVar(t, "PATH"))
		} else {
			f := newGoBuildFixture(t)
			dir, env, name = f.dir, f.env, "alpha"
			// The fixture is outside Git, so its build installs into its private folder.
			private := f.private(t)
			if err := os.MkdirAll(private, 0o700); err != nil {
				t.Fatal(err)
			}
			installed = filepath.Join(private, name)
		}
	case "rust":
		dir = fakeRust(t, "bin")
		setVar(t, "CARGO_INSTALL_ROOT", scratch)
		installed = filepath.Join(scratch, "bin", name)
	case "swift":
		dir = fakeSwift(t, "bin")
		installed = filepath.Join(getVar(t, "SWIFT_BIN_HOME"), name)
	}
	if env == nil {
		env = environWithout(t, sandboxMarker)
	}
	prep := stack != "go" && (phase == "shipping" || phase == "prep-interrupt")
	if prep {
		args = append(args, "prep", "v1.0.0", "probe deadline")
		env = append(env, "FIRST_PASS="+filepath.Join(scratch, "passed"))
	}
	finish := filepath.Join(scratch, "finish")
	if phase == "finish" {
		env = append(env, "FINISH_PROBE="+finish)
	}
	writeBuildFixture(t, installed, []byte("previous install\n"), 0755)
	tmpRoot := t.TempDir()
	before := pathSnapshot(t, dir, ".git")
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bash5, args...)
	cmd.Dir = dir
	cmd.Env = append(env, "NO_COLOR=1", "TMPDIR="+tmpRoot, "VERSION_FIXTURE="+hook, "PROBE_PIDS="+pids)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	go func() { finished <- cmd.Wait() }()
	defer func() {
		if t.Failed() && cmd.Process.Signal(syscall.Signal(0)) == nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
	}()
	var ids []string
	for len(ids) != 2 {
		select {
		case err := <-finished:
			t.Fatalf("build ended before probe: %v\n%s%s", err, &stdout, &stderr)
		case <-ctx.Done():
			t.Fatal("probe did not start")
		case <-time.After(10 * time.Millisecond):
			data, _ := os.ReadFile(pids)
			ids = strings.Fields(string(data))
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
		t.Fatalf("probe lacks a private process group: %d, %v", group, err)
	}
	retired := false
	defer func() {
		if !retired && t.Failed() {
			for _, pid := range processes {
				if pgid, err := syscall.Getpgid(pid); err == nil && pgid == group && !probeStopped(pid) {
					_ = syscall.Kill(-group, syscall.SIGKILL)
					break
				}
			}
		}
	}()
	switch phase {
	case "finish":
		writeBuildFixture(t, finish, nil, 0600)
	case "prep-interrupt":
		// Rust's second build is a child of prep. Interrupt the foreground
		// build group as a terminal would, leaving the private probe group alone.
		if err := syscall.Kill(-cmd.Process.Pid, signal); err != nil {
			t.Fatal(err)
		}
	case "interrupt":
		// A bystander in the build's group must survive a signal sent to the build.
		sentinel := exec.Command("sleep", "60")
		sentinel.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: cmd.Process.Pid}
		if err := sentinel.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			var status syscall.WaitStatus
			if pid, err := syscall.Wait4(sentinel.Process.Pid, &status, syscall.WNOHANG, nil); err != nil || pid != 0 {
				t.Errorf("unrelated process exited: pid %d status %v err %v", pid, status, err)
				_ = sentinel.Process.Release()
				return
			}
			_ = sentinel.Process.Kill()
			_ = sentinel.Wait()
		}()
		if err := cmd.Process.Signal(signal); err != nil {
			t.Fatal(err)
		}
	case "kill":
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
	}
	if err := <-finished; (err == nil) != (phase == "finish") || ctx.Err() != nil {
		t.Fatalf("build did not stop on its own: %v, context %v", err, ctx.Err())
	}
	diagnostic := "utility " + name + ": --version timed out after 5 seconds"
	switch phase {
	case "finish":
		if time.Since(start) >= 4*time.Second {
			t.Fatal("completed probe waited for its deadline")
		}
	case "interrupt", "prep-interrupt":
		if cmd.ProcessState.ExitCode() != 128+int(signal) || time.Since(start) >= 4*time.Second || strings.Contains(stderr.String(), diagnostic) {
			t.Fatalf("interrupt failed: %v\n%s", cmd.ProcessState, &stderr)
		}
	case "kill": // The deadline lives with the probe even after the build dies.
	default:
		elapsed := time.Since(start)
		if elapsed < 4500*time.Millisecond || elapsed > 12*time.Second || strings.Count(stderr.String(), diagnostic) != 1 {
			t.Fatalf("wrong timeout after %s:\n%s%s", elapsed, &stdout, &stderr)
		}
	}
	deadline := start.Add(10 * time.Second)
	for _, pid := range append(processes, group) {
		for !probeStopped(pid) {
			if time.Now().After(deadline) {
				t.Fatalf("process %d survived the probe", pid)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	retired = true
	if signal != 0 {
		if matches, err := filepath.Glob(filepath.Join(tmpRoot, "gavel-*")); err != nil || len(matches) != 0 {
			t.Fatalf("caller left build scratch after interrupt: %v, %v", matches, err)
		}
	}
	if phase != "finish" && string(mustRead(t, installed)) != "previous install\n" {
		t.Fatal("probe failure replaced the installed utility")
	}
	if prep {
		_, hint, ok := strings.Cut(stderr.String(), "it overwrites them:\n")
		if !ok || !strings.Contains(hint, "git --literal-pathspecs restore") || !strings.Contains(string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))), "probe deadline") {
			t.Fatalf("missing second-pass changes or recovery command:\n%s", &stderr)
		}
		if out, err := run(t, dir, "", "-ec", hint); err != nil || pathSnapshot(t, dir, ".git") != before {
			t.Fatalf("prep recovery failed: %v\n%s", err, out)
		}
	} else if phase == "shipping" {
		if headMessage(t, dir) != "probe deadline" || len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 ||
			remoteRefs(t, remote) != originalRefs || !strings.Contains(stderr.String(), "rerun the same release command") {
			t.Fatalf("wrong release state or recovery message:\n%s", &stderr)
		}
	}
}
