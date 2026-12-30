package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// pinRepo makes a Git repository whose launcher pins v1.0.0, tagged at its
// first commit, and returns its folder.
func pinRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		launcherMaster:             "#!/bin/sh\n_build_pin=v1.0.0\n",
		"internal/build/b.go":      "package build\n",
		"internal/build/b_test.go": "package build\n",
		indexPath:                  `{"v1.0.0": {}}` + "\n",
	})
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "first")
	git(t, dir, "tag", "v1.0.0")
	return dir
}

// TestInstallRenameFails keeps the installed utility and removes the staging
// file when the final rename fails, and replaces the utility when it works.
func TestInstallRenameFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"compiled": "new", "bin/tool": "old"})
	b := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{})
	// Cleanup after a signal finds the staging file only while it is registered.
	registered := false
	b.rename = func(from, _ string) error {
		registered = slices.Equal(b.temps, []string{from})
		return os.ErrPermission
	}
	dest := filepath.Join(dir, "bin", "tool")
	if err := b.install(filepath.Join(dir, "compiled"), dest, "tool"); err == nil || !strings.Contains(err.Error(), "utility tool: install failed") || !registered {
		t.Fatalf("got %v, staging registered: %v", err, registered)
	}
	// A failed copy also keeps the installed utility.
	if err := b.install(filepath.Join(dir, "absent"), dest, "tool"); err == nil || !strings.Contains(err.Error(), "utility tool: install failed") {
		t.Fatalf("got %v", err)
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "bin"))
	if data, _ := os.ReadFile(dest); string(data) != "old" || len(entries) != 1 {
		t.Fatalf("installed %q, bin holds %d files", data, len(entries))
	}
	b.rename = os.Rename
	if err := b.install(filepath.Join(dir, "compiled"), dest, "tool"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dest)
	if data, _ := os.ReadFile(dest); err != nil || string(data) != "new" || info.Mode().Perm() != 0o755 {
		t.Fatalf("installed %q, %v, %v", data, info, err)
	}
}

// TestInstallDestination refuses a destination that is a link or a folder,
// and the build's cleanup removes a staging file that an install left.
func TestInstallDestination(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"compiled": "new", "bin/real": "old", "bin/folder/x": "x"})
	if err := os.Symlink("real", filepath.Join(dir, "bin", "link")); err != nil {
		t.Fatal(err)
	}
	b := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{})
	for _, name := range []string{"link", "folder"} {
		dest := filepath.Join(dir, "bin", name)
		want := "utility tool: installed destination must be absent or a regular file: " + dest
		if err := b.install(filepath.Join(dir, "compiled"), dest, "tool"); err == nil || err.Error() != want {
			t.Fatalf("%s: got %v", name, err)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "bin", "real")); string(data) != "old" {
		t.Fatalf("the link's target changed: %q", data)
	}
	// A signal can stop the build between the staging file and the rename.
	staging := filepath.Join(dir, "bin", ".gavel-install-tool.123")
	writeFiles(t, dir, map[string]string{"bin/.gavel-install-tool.123": "partial"})
	b.temps = append(b.temps, staging)
	if err := b.cleanup(); err != nil || exists(staging) || len(b.temps) != 0 {
		t.Fatalf("cleanup: %v, staging left: %v", err, exists(staging))
	}
}

// TestGoBump names the reason a version write fails: a main.go with no
// version literal, or a file it cannot write.
func TestGoBump(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"cmd/none/main.go": "package main\n", "cmd/locked/main.go": goMain("0.1.0")})
	b := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{})
	if got := b.bump(versionTarget{filepath.Join(dir, "cmd/none/main.go"), "programVersion", "none"}, "1.0.0"); got != "cannot locate the version literal" {
		t.Fatalf("no literal: %q", got)
	}
	if os.Geteuid() == 0 {
		t.Skip("root writes a read-only file")
	}
	locked := filepath.Join(dir, "cmd/locked/main.go")
	if err := os.Chmod(locked, 0o444); err != nil {
		t.Fatal(err)
	}
	if got := b.bump(versionTarget{locked, "programVersion", "locked"}, "1.0.0"); got != "write failed: "+locked {
		t.Fatalf("read-only: %q", got)
	}
	if err := os.Chmod(locked, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := b.bump(versionTarget{locked, "programVersion", "locked"}, "1.0.0"); got != "" {
		t.Fatalf("writable: %q", got)
	}
	if data, _ := os.ReadFile(locked); string(data) != goMain("1.0.0") {
		t.Fatalf("written: %q", data)
	}
}

// TestSandboxInstallLandsInOwnedFolder checks where the sandbox's throwaway
// install lands: every move ends inside the build's own folder, and the real
// bin folder stays as it was.
func TestSandboxInstallLandsInOwnedFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	owned, bin := filepath.Join(dir, "owned"), filepath.Join(dir, "bin")
	writeFiles(t, dir, map[string]string{"owned/alpha": "new alpha", "owned/beta": "new beta", "bin/alpha": "old alpha"})
	var out bytes.Buffer
	b := newBuilder(dir, &out, &bytes.Buffer{})
	var moves []string
	b.rename = func(from, to string) error {
		moves = append(moves, to)
		return os.Rename(from, to)
	}
	installDir, err := b.installFolder(owned, bin, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := b.installAll([]string{"alpha", "beta"}, owned, installDir, bin, "", true); err != nil {
		t.Fatal(err)
	}
	if len(moves) != 2 {
		t.Fatalf("moves %v", moves)
	}
	for _, move := range moves {
		if !strings.HasPrefix(move, filepath.Join(owned, "installed")+string(filepath.Separator)) {
			t.Errorf("install move left the owned folder: %s", move)
		}
	}
	entries, _ := os.ReadDir(bin)
	if data, _ := os.ReadFile(filepath.Join(bin, "alpha")); string(data) != "old alpha" || len(entries) != 1 {
		t.Fatalf("bin changed: alpha %q, %d files", data, len(entries))
	}
	if want := "    not updated: " + bin + "/beta\n"; !strings.Contains(out.String(), want) {
		t.Fatalf("output lacks %q:\n%s", want, &out)
	}
}

// TestCompilesForWindows keeps gavel's other commands on systems where
// gavel build does not run.
func TestCompilesForWindows(t *testing.T) {
	t.Parallel()
	cmd := exec.Command("go", "build", "-o", os.DevNull, "../../cmd/gavel")
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// The stale-pin warnings of the pin repository.
const (
	staleCode  = "internal/build changed since v1.0.0; move _build_pin in canon/build.sh to the shipping version and write its release index entry"
	staleEntry = "_build_pin=v1.1.0 has no tag, so it must be the newest release index entry, v1.0.0; write the shipping version's entry or move the pin"
	// shippedNoTag is the failure for a released pin whose tag is missing.
	shippedNoTag = "_build_pin=v1.0.0 has no tag here, but it is not above v1.0.0, the newest entry in the last commit's release index; " +
		"fetch the tags, or after a failed release move the pin to the roll-forward version"
	// leftNoTag is that failure for a pin that has left the index.
	leftNoTag = "_build_pin=v1.0.0 has no tag here, but it is not above v1.2.0, the newest entry in the last commit's release index; " +
		"fetch the tags, or after a failed release move the pin to the roll-forward version"
)

// pinCases are the pin states of AC86: a stale pin warns, and every other
// fault fails. warn and fail hold the message, or "" when the pin passes.
var pinCases = []struct {
	name       string
	files      map[string]string
	setup      func(t *testing.T, dir string)
	warn, fail string
}{
	{name: "unchanged"},
	{name: "test file changed", files: map[string]string{"internal/build/b_test.go": "package build\n\n// more\n"}},
	{name: "code changed", files: map[string]string{"internal/build/b.go": "package build\n\n// more\n"}, warn: staleCode},
	{name: "untracked code", files: map[string]string{"internal/build/new.go": "package build\n"}, warn: staleCode},
	{name: "manifest package code", files: map[string]string{"internal/build/manifest/new.go": "package manifest\n"}, warn: staleCode},
	{name: "ignored code", files: map[string]string{".gitignore": "new.go\n", "internal/build/new.go": "package build\n"}, warn: staleCode},
	{name: "next pin is the newest entry", files: map[string]string{
		launcherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n",
		indexPath:      `{"v1.0.0": {}, "v1.1.0": {}}` + "\n",
	}},
	{name: "next pin without its entry", files: map[string]string{launcherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n"}, warn: staleEntry},
	{name: "released pin without its tag", setup: func(t *testing.T, dir string) { git(t, dir, "tag", "-d", "v1.0.0") },
		fail: shippedNoTag},
	{name: "skipped edit", files: map[string]string{"internal/build/b.go": "package build\n\n// more\n"},
		setup: func(t *testing.T, dir string) {
			git(t, dir, "update-index", "--assume-unchanged", "internal/build/b.go")
		},
		warn: staleCode},
	{name: "spaced index without its tag", files: map[string]string{indexPath: `{"v1.0.0" : {}}` + "\n"},
		setup: func(t *testing.T, dir string) {
			git(t, dir, "commit", "-qam", "spaced")
			git(t, dir, "tag", "-d", "v1.0.0")
		},
		fail: shippedNoTag},
	{name: "released pin that left the index without its tag", files: map[string]string{indexPath: `{"v1.1.0": {}, "v1.2.0": {}}` + "\n"},
		setup: func(t *testing.T, dir string) {
			git(t, dir, "commit", "-qam", "newer entries")
			git(t, dir, "tag", "-d", "v1.0.0")
		},
		fail: leftNoTag},
	{name: "unchanged link", setup: func(t *testing.T, dir string) {
		if err := os.Symlink("b.go", filepath.Join(dir, "internal/build/link.go")); err != nil {
			t.Fatal(err)
		}
		git(t, dir, "add", "-A")
		git(t, dir, "commit", "-qm", "link")
		git(t, dir, "tag", "-f", "v1.0.0")
	}},
	{name: "link with the file's text as its target", setup: func(t *testing.T, dir string) {
		writeFiles(t, dir, map[string]string{"internal/build/x.go": "x.txt"})
		git(t, dir, "add", "-A")
		git(t, dir, "commit", "-qm", "file")
		git(t, dir, "tag", "-f", "v1.0.0")
		path := filepath.Join(dir, "internal/build/x.go")
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("x.txt", path); err != nil {
			t.Fatal(err)
		}
	}, warn: staleCode},
	{name: "no pin line", files: map[string]string{launcherMaster: "#!/bin/sh\n"}, fail: "canon/build.sh has no _build_pin=vX.Y.Z line; restore it"},
	{name: "unreadable code", setup: func(t *testing.T, dir string) {
		if os.Geteuid() == 0 {
			t.Skip("root reads an unreadable file")
		}
		if err := os.Chmod(filepath.Join(dir, "internal/build/b.go"), 0); err != nil {
			t.Fatal(err)
		}
	}, fail: "compare internal/build with v1.0.0: open " + "DIR/internal/build/b.go: permission denied"},
	{name: "unreadable code after a change", files: map[string]string{"internal/build/a.go": "package build\n"},
		setup: func(t *testing.T, dir string) {
			if os.Geteuid() == 0 {
				t.Skip("root reads an unreadable file")
			}
			if err := os.Chmod(filepath.Join(dir, "internal/build/b.go"), 0); err != nil {
				t.Fatal(err)
			}
		}, fail: "compare internal/build with v1.0.0: open " + "DIR/internal/build/b.go: permission denied"},
	{name: "unreadable committed index", setup: func(t *testing.T, dir string) {
		writeFiles(t, dir, map[string]string{indexPath: "{"})
		git(t, dir, "commit", "-qam", "broken index")
		git(t, dir, "tag", "-d", "v1.0.0")
		writeFiles(t, dir, map[string]string{indexPath: `{"v1.0.0": {}}` + "\n"})
	}, fail: "read the last commit's release index: unexpected end of JSON input"},
	{name: "missing committed index object", setup: func(t *testing.T, dir string) {
		git(t, dir, "tag", "-d", "v1.0.0")
		blob := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD:"+indexPath))
		if err := os.Remove(filepath.Join(dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
			t.Fatal(err)
		}
	}, fail: "read the last commit's release index: git show HEAD:internal/gavel/releases/index.json failed"},
	{name: "pipe after a change", files: map[string]string{"internal/build/a.go": "package build\n"},
		setup: func(t *testing.T, dir string) {
			if err := syscall.Mkfifo(filepath.Join(dir, "internal/build/c.go"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, fail: "compare internal/build with v1.0.0: internal/build/c.go is not a regular file"},
	{name: "unreadable HEAD", setup: func(t *testing.T, dir string) {
		git(t, dir, "tag", "-d", "v1.0.0")
		git(t, dir, "update-ref", "-d", "HEAD")
	}, fail: "read the last commit's release index: git show HEAD:internal/gavel/releases/index.json failed"},
	{name: "missing committed tree", setup: func(t *testing.T, dir string) {
		git(t, dir, "tag", "-d", "v1.0.0")
		tree := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD:internal/gavel"))
		if err := os.Remove(filepath.Join(dir, ".git", "objects", tree[:2], tree[2:])); err != nil {
			t.Fatal(err)
		}
	}, fail: "read the last commit's release index: git show HEAD:internal/gavel/releases/index.json failed"},
}

// gitOutput runs git in dir and returns its standard output.
func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, fixtureEnv()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// TestCheckPin passes a pin that still describes the build code, warns and
// goes on for each way the code or the pin can be stale, and fails on every
// other fault.
func TestCheckPin(t *testing.T) {
	t.Parallel()
	for _, tc := range pinCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := pinRepo(t)
			writeFiles(t, dir, tc.files)
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			var stdout, stderr bytes.Buffer
			b := newBuilder(dir, &stdout, &stderr)
			err := b.checkPin()
			warning := "    warning: " + tc.warn + "; prep stops until then.\n"
			switch {
			case tc.fail != "":
				if want := "build: " + strings.ReplaceAll(tc.fail, "DIR", dir); err == nil || err.Error() != want {
					t.Fatalf("got %v, want %q", err, want)
				}
			case err != nil:
				t.Fatalf("failed: %v\n%s", err, stderr.String())
			case tc.warn != "" && !strings.HasSuffix(stdout.String(), warning):
				t.Fatalf("no warning %q:\n%s", warning, stdout.String())
			case tc.warn == "" && strings.Contains(stdout.String(), "warning"):
				t.Fatalf("a current pin warned:\n%s", stdout.String())
			}
		})
	}
}

// TestPrepPin stops gavel's prep on every pin that the build warns or fails
// on, and on an untagged pin that is not the version being prepared.
func TestPrepPin(t *testing.T) {
	t.Parallel()
	for _, tc := range pinCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := pinRepo(t)
			writeFiles(t, dir, tc.files)
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			var stdout, stderr bytes.Buffer
			b := newBuilder(dir, &stdout, &stderr)
			b.color = false
			version := "v1.0.0"
			if strings.Contains(tc.name, "next pin") {
				version = "v1.1.0"
			}
			want := "prep: " + strings.ReplaceAll(tc.warn+tc.fail, "DIR", dir) + "\n"
			if err := b.prepPin(version); tc.warn+tc.fail == "" && (err != nil || stderr.Len() != 0) ||
				tc.warn+tc.fail != "" && (err == nil || stderr.String() != want) {
				t.Fatalf("got %v:\n%s", err, stderr.String())
			}
		})
	}
	// An untagged pin below or above the prepared version stops prep.
	for _, version := range []string{"v1.2.0", "v1.0.1"} {
		dir := pinRepo(t)
		writeFiles(t, dir, map[string]string{launcherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", indexPath: `{"v1.0.0": {}, "v1.1.0": {}}` + "\n"})
		var stderr bytes.Buffer
		b := newBuilder(dir, &bytes.Buffer{}, &stderr)
		b.color = false
		want := "prep: _build_pin=v1.1.0 is not the version being prepared, " + version + "; move the pin to " + version +
			" and write its release index entry\n"
		if err := b.prepPin(version); err == nil || stderr.String() != want {
			t.Fatalf("%s: got %v:\n%s", version, err, stderr.String())
		}
	}
}
