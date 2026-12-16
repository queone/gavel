package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// pinRepo makes a Git repository whose launcher pins v1.0.0, tagged at its
// first commit, and returns its folder.
func pinRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		launcherMaster:             "#!/bin/sh\n_build_pin=v1.0.0\n",
		rustLauncherMaster:         "#!/bin/sh\n_build_pin=v1.0.0\n",
		swiftLauncherMaster:        "#!/bin/sh\n_build_pin=v1.0.0\n",
		docLauncherMaster:          "#!/bin/sh\n_build_pin=v1.0.0\n",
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
	if got := b.bump(versionTarget{filepath.Join(dir, "cmd/none/main.go"), "programVersion"}, "1.0.0"); got != "cannot locate the version literal" {
		t.Fatalf("no literal: %q", got)
	}
	if os.Geteuid() == 0 {
		t.Skip("root writes a read-only file")
	}
	locked := filepath.Join(dir, "cmd/locked/main.go")
	if err := os.Chmod(locked, 0o444); err != nil {
		t.Fatal(err)
	}
	if got := b.bump(versionTarget{locked, "programVersion"}, "1.0.0"); got != "write failed: "+locked {
		t.Fatalf("read-only: %q", got)
	}
	if err := os.Chmod(locked, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := b.bump(versionTarget{locked, "programVersion"}, "1.0.0"); got != "" {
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

// TestCheckPin passes a pin that still describes the build code, and fails
// each way the code can change while the pin stays.
func TestCheckPin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		files map[string]string
		setup func(t *testing.T, dir string)
		want  string // "" passes
	}{
		{name: "unchanged"},
		{name: "test file changed", files: map[string]string{"internal/build/b_test.go": "package build\n\n// more\n"}},
		{name: "code changed", files: map[string]string{"internal/build/b.go": "package build\n\n// more\n"}, want: "internal/build changed since v1.0.0"},
		{name: "untracked code", files: map[string]string{"internal/build/new.go": "package build\n"}, want: "internal/build changed since v1.0.0"},
		{name: "ignored code", files: map[string]string{".gitignore": "new.go\n", "internal/build/new.go": "package build\n"}, want: "internal/build changed since v1.0.0"},
		{name: "next pin is the newest entry", files: map[string]string{
			launcherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", rustLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n",
			swiftLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", docLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n",
			indexPath: `{"v1.0.0": {}, "v1.1.0": {}}` + "\n",
		}},
		{name: "next pin without its entry", files: map[string]string{
			launcherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", rustLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n",
			swiftLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", docLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n"},
			want: "_build_pin=v1.1.0 has no tag, so it must be the newest release index entry, v1.0.0"},
		{name: "released pin without its tag", setup: func(t *testing.T, dir string) { git(t, dir, "tag", "-d", "v1.0.0") },
			want: "_build_pin=v1.0.0 is in the last commit's release index but has no tag here"},
		{name: "skipped edit", files: map[string]string{"internal/build/b.go": "package build\n\n// more\n"},
			setup: func(t *testing.T, dir string) {
				git(t, dir, "update-index", "--assume-unchanged", "internal/build/b.go")
			},
			want: "internal/build changed since v1.0.0"},
		{name: "spaced index without its tag", files: map[string]string{indexPath: `{"v1.0.0" : {}}` + "\n"},
			setup: func(t *testing.T, dir string) {
				git(t, dir, "commit", "-qam", "spaced")
				git(t, dir, "tag", "-d", "v1.0.0")
			},
			want: "_build_pin=v1.0.0 is in the last commit's release index but has no tag here"},
		{name: "unchanged link", setup: func(t *testing.T, dir string) {
			if err := os.Symlink("b.go", filepath.Join(dir, "internal/build/link.go")); err != nil {
				t.Fatal(err)
			}
			git(t, dir, "add", "-A")
			git(t, dir, "commit", "-qm", "link")
			git(t, dir, "tag", "-f", "v1.0.0")
		}},
		{name: "no pin line", files: map[string]string{launcherMaster: "#!/bin/sh\n"}, want: "has no _build_pin=vX.Y.Z line"},
		{name: "no Rust pin line", files: map[string]string{rustLauncherMaster: "#!/bin/sh\n"},
			want: rustLauncherMaster + " has no _build_pin=vX.Y.Z line"},
		{name: "Rust pin differs", files: map[string]string{
			rustLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", indexPath: `{"v1.0.0": {}, "v1.1.0": {}}` + "\n",
		}, want: launcherMaster + " pins v1.0.0 but " + rustLauncherMaster + " pins v1.1.0"},
		{name: "no Swift pin line", files: map[string]string{swiftLauncherMaster: "#!/bin/sh\n"},
			want: swiftLauncherMaster + " has no _build_pin=vX.Y.Z line"},
		{name: "Swift pin differs", files: map[string]string{
			swiftLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", indexPath: `{"v1.0.0": {}, "v1.1.0": {}}` + "\n",
		}, want: launcherMaster + " pins v1.0.0 but " + swiftLauncherMaster + " pins v1.1.0"},
		{name: "no DOC pin line", files: map[string]string{docLauncherMaster: "#!/bin/sh\n"},
			want: docLauncherMaster + " has no _build_pin=vX.Y.Z line"},
		{name: "DOC pin differs", files: map[string]string{
			docLauncherMaster: "#!/bin/sh\n_build_pin=v1.1.0\n", indexPath: `{"v1.0.0": {}, "v1.1.0": {}}` + "\n",
		}, want: launcherMaster + " pins v1.0.0 but " + docLauncherMaster + " pins v1.1.0"},
	} {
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
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("failed: %v\n%s", err, stderr.String())
			case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
				t.Fatalf("got %v, want an error with %q", err, tc.want)
			}
		})
	}
}
