package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// failedEvents is the go test -json stream of one package whose TestClock
// logs marker and fails.
func failedEvents(t *testing.T, marker string) string {
	t.Helper()
	var b strings.Builder
	for _, e := range []testEvent{
		{Action: "run", Package: "p", Test: "TestClock"},
		{Action: "output", Package: "p", Test: "TestClock", Output: "=== RUN   TestClock\n"},
		{Action: "output", Package: "p", Test: "TestClock", Output: "    p_test.go:3: " + marker + "\n"},
		{Action: "output", Package: "p", Test: "TestClock", Output: "--- FAIL: TestClock (0.00s)\n"},
		{Action: "fail", Package: "p", Test: "TestClock"},
		{Action: "output", Package: "p", Output: "FAIL\n"},
		{Action: "output", Package: "p", Output: "FAIL\tp\t0.01s\n"},
		{Action: "fail", Package: "p"},
	} {
		line, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// savedPath is where Git says the fixture's saved test output is, by the
// command that arch.md gives a reader.
func savedPath(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "--git-path", "gavel-test-output.txt")
	cmd.Dir, cmd.Env = dir, fixtureEnv()
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	path := strings.TrimSuffix(string(out), "\n")
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return path
}

// stepText is what the test step printed on standard output: the build's
// output from the line that names the go test command.
func stepText(t *testing.T, out string) string {
	t.Helper()
	i := strings.Index(out, "    go test -json ")
	if i < 0 {
		t.Fatalf("no go test line:\n%s", out)
	}
	return out[i:]
}

// terminalText stands for a terminal, where both streams of a step print.
type terminalText struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (w *terminalText) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Write(p)
}

// Two streams that print at once reach the copy in the order they reach the
// terminal.
func TestCapturedOrder(t *testing.T) {
	t.Parallel()
	file, err := os.CreateTemp(t.TempDir(), "copy.")
	if err != nil {
		t.Fatal(err)
	}
	var terminal terminalText
	kept := &stepCapture{file: file}
	var wg sync.WaitGroup
	for i, w := range []io.Writer{captured{&terminal, kept}, captured{&terminal, kept}} {
		wg.Go(func() {
			for n := range 3000 {
				fmt.Fprintf(w, "stream %d line %d\n", i, n)
			}
		})
	}
	wg.Wait()
	if err := file.Close(); err != nil || kept.err != nil {
		t.Fatal(err, kept.err)
	}
	if readText(file.Name()) != terminal.buf.String() {
		t.Fatal("the copy's order differs from the terminal's")
	}
}

// A go command that cannot start is part of the step: the file holds the
// command's line and the reason.
func TestSaveTestOutputNoGo(t *testing.T) {
	t.Parallel()
	dir, tools := t.TempDir(), t.TempDir()
	git(t, dir, "init", "-q")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(tools, "git")); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	b := newBuilder(dir, &out, &errOut)
	b.env, b.color = append(fixtureEnv(), "PATH="+tools), false
	_, err = b.runTests(false, filepath.Join(t.TempDir(), "cover"))
	path := savedPath(t, dir)
	if err == nil || !strings.HasSuffix(err.Error(), " failed: exit status 127; its output is in "+path) {
		t.Fatalf("%v\n%s", err, errOut.String())
	}
	// The step printed the command's line on standard output, and then each
	// reason on standard error.
	if saved := readText(path); saved != out.String()+errOut.String() || !strings.HasPrefix(saved, "    go test -json ") ||
		!strings.Contains(saved, "go: command not found\n") {
		t.Fatalf("saved text: %q", saved)
	}
}

// The line for a save that cannot happen stays one line when the reason
// holds a line break, as a path in it can.
func TestTestOutputNotSavedOneLine(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root can write files regardless of permissions")
	}
	dir, tools := filepath.Join(t.TempDir(), "two\nlines"), t.TempDir()
	writeFiles(t, dir, map[string]string{"go.mod": "module example.com/p\n"})
	git(t, dir, "init", "-q")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(tools, "git")); err != nil {
		t.Fatal(err)
	}
	const script = "#!/bin/sh\nif [ \"$1\" = test ]; then printf '%s' \"$EVENTS\"; exit 1; fi\n"
	if err := os.WriteFile(filepath.Join(tools, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, ".git")
	if err := os.Chmod(folder, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(folder, 0o755) })
	var out, errOut bytes.Buffer
	b := newBuilder(dir, &out, &errOut)
	b.env, b.color = append(fixtureEnv(), "PATH="+tools, "EVENTS="+failedEvents(t, "marker")), false
	if _, err := b.runTests(false, filepath.Join(t.TempDir(), "cover")); err == nil || strings.Contains(err.Error(), "its output is in") {
		t.Fatalf("the step did not fail unsaved: %v", err)
	}
	if text := errOut.String(); !strings.HasPrefix(text, "test output not saved: ") || !strings.Contains(text, "two lines") ||
		strings.Count(text, "\n") != 1 {
		t.Fatalf("standard error: %q", text)
	}
}

// The saved file has mode 0600 whatever the umask takes away.
//
//gavel:serial it changes the umask of the process
func TestSaveTestOutputUmask(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gavel-test-output.txt")
	b := newBuilder(t.TempDir(), io.Discard, io.Discard)
	old := syscall.Umask(0o477)
	err := b.saveTestOutput(path, strings.NewReader("text\n"))
	syscall.Umask(old)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 || readText(path) != "text\n" {
		t.Fatalf("saved file: %v, %v", info, err)
	}
}

// A failed test step saves what it printed in the Git folder, for this user
// only, and the failure names the file. A later passing build leaves the
// file, and a later failing one replaces it.
func TestSaveFailedTestOutput(t *testing.T) {
	t.Parallel()
	for _, verbose := range []bool{false, true} {
		name, args := "quiet", []string(nil)
		if verbose {
			name, args = "verbose", []string{"-v"}
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFix(t)
			f.release(t)
			path := savedPath(t, f.dir)
			fail := func(marker string) string {
				out, errOut, code := f.build(t, []string{"FAKE_TEST_EVENTS=" + failedEvents(t, marker)}, args...)
				if code != 1 || !strings.HasSuffix(errOut, " failed: exit status 1; its output is in "+path+"\n") {
					t.Fatalf("exit %d:\n%s", code, errOut)
				}
				return stepText(t, out)
			}
			printed := fail("marker-one")
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("saved file: %v, %v", info, err)
			}
			saved := readText(path)
			if saved != printed || !strings.Contains(saved, "--- FAIL: TestClock") || !strings.Contains(saved, "marker-one") {
				t.Fatalf("saved text:\n%s\nprinted text:\n%s", saved, printed)
			}

			if out, errOut, code := f.build(t, nil, args...); code != 0 {
				t.Fatalf("passing build: exit %d:\n%s%s", code, out, errOut)
			}
			if after, err := os.Stat(path); err != nil || !after.ModTime().Equal(info.ModTime()) || readText(path) != saved {
				t.Fatalf("a passing build changed the saved file: %v", err)
			}

			printed = fail("marker-two")
			if saved = readText(path); saved != printed || !strings.Contains(saved, "marker-two") || strings.Contains(saved, "marker-one") {
				t.Fatalf("second saved text:\n%s", saved)
			}
			if left, _ := filepath.Glob(path + ".*"); len(left) != 0 {
				t.Fatalf("a save left its own file behind: %v", left)
			}
		})
	}
}

// A save that cannot happen says so in one line, fails the build on the test
// as before, and leaves an earlier file whole.
func TestTestOutputNotSaved(t *testing.T) {
	t.Parallel()
	events := []string{"FAKE_TEST_EVENTS=" + failedEvents(t, "marker-new")}
	check := func(t *testing.T, f *goBuildFix, reason string) {
		t.Helper()
		_, errOut, code := f.build(t, events)
		if code != 1 || strings.Count(errOut, "test output not saved: ") != 1 || !strings.Contains(errOut, reason) ||
			!strings.HasSuffix(errOut, " failed: exit status 1\n") {
			t.Fatalf("exit %d:\n%s", code, errOut)
		}
	}
	t.Run("closed folder", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can write files regardless of permissions")
		}
		f := newGoBuildFix(t)
		f.release(t)
		path := savedPath(t, f.dir)
		if _, _, code := f.build(t, []string{"FAKE_TEST_EVENTS=" + failedEvents(t, "marker-old")}); code != 1 {
			t.Fatalf("first failing build: exit %d", code)
		}
		old := readText(path)
		folder := filepath.Dir(path)
		if err := os.Chmod(folder, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(folder, 0o755) })
		check(t, f, "permission denied")
		if now := readText(path); now != old || !strings.Contains(now, "marker-old") {
			t.Fatalf("a failed save changed the earlier file:\n%s", now)
		}
	})
	t.Run("no Git folder", func(t *testing.T) {
		t.Parallel()
		check(t, newGoBuildFix(t), "no Git folder")
	})
}

// What go test prints on standard error is part of the saved text, and a
// step with no other output still saves it.
func TestSaveTestOutputStandardError(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	f.release(t)
	path := savedPath(t, f.dir)
	out, errOut, code := f.build(t, []string{"FAKE_TEST_ERROR=go: unknown flag"})
	if code != 1 || !strings.Contains(errOut, "go: unknown flag\n") ||
		!strings.HasSuffix(errOut, " failed: exit status 1; its output is in "+path+"\n") {
		t.Fatalf("exit %d:\n%s", code, errOut)
	}
	if saved := readText(path); saved != stepText(t, out)+"go: unknown flag\n" {
		t.Fatalf("saved text: %q", saved)
	}
}

// Two saves at once leave one whole text, and no file of their own.
func TestSaveTestOutputAtOnce(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "gavel-test-output.txt")
	texts := [][]byte{bytes.Repeat([]byte("first text\n"), 20000), bytes.Repeat([]byte("second text, longer\n"), 20000)}
	b := newBuilder(t.TempDir(), io.Discard, io.Discard)
	for round := range 20 {
		var wg sync.WaitGroup
		for _, text := range texts {
			wg.Go(func() {
				if err := b.saveTestOutput(path, bytes.NewReader(text)); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, texts[0]) && !bytes.Equal(got, texts[1]) {
			t.Fatalf("round %d: the file is neither text whole: %v, %d bytes", round, err, len(got))
		}
		if entries, err := os.ReadDir(filepath.Dir(path)); err != nil || len(entries) != 1 {
			t.Fatalf("round %d: files beside the saved one: %v, %v", round, entries, err)
		}
	}
}
