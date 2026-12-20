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

// gitIn runs git in dir with a fixed identity and no hooks or signing.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid",
		"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Env = ownGitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// ownGitEnv is this process's environment without the Git variables that
// name another repository or config file, so fixtures touch only their own.
func ownGitEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return key == "GIT_CONFIG" || slices.Contains(gitLocation, key)
	})
}

// tagged returns a new repository with one commit, an ignore rule for
// ignored.txt, and tags at HEAD.
func tagged(t *testing.T, tags ...string) string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": "package main\n", ".gitignore": "ignored.txt\n"})
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-qm", "fixture")
	for _, tag := range tags {
		gitIn(t, dir, "tag", tag)
	}
	return dir
}

// Only a clean commit with a vX.Y.Z tag at HEAD is a release commit.
func TestReleaseHead(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		tags []string
		edit func(dir string) error
		want bool
	}{
		{"tagged with an ignored file", []string{"v1.2.3", "test"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "ignored.txt"), []byte("x\n"), 0o644)
		}, true},
		{"changed file", []string{"v1.2.3"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n// changed\n"), 0o644)
		}, false},
		{"untracked file", []string{"v1.2.3"}, func(dir string) error {
			return os.WriteFile(filepath.Join(dir, "new.go"), []byte("package main\n"), 0o644)
		}, false},
		{"no tag", nil, nil, false},
		{"short tag", []string{"v1.2"}, nil, false},
		{"other tag", []string{"test"}, nil, false},
		// Splitting at any Unicode space would find v1.2.3 in this one tag.
		{"tag with a no-break space", []string{"draft v1.2.3"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := tagged(t, tc.tags...)
			if tc.edit != nil {
				if err := tc.edit(dir); err != nil {
					t.Fatal(err)
				}
			}
			if got := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{}).releaseHead(dir); (got != "") != tc.want {
				t.Fatalf("releaseHead() = %q", got)
			}
		})
	}
	var stderr bytes.Buffer
	outside := t.TempDir()
	if newBuilder(outside, &bytes.Buffer{}, &stderr).releaseHead(outside) != "" || stderr.Len() != 0 {
		t.Fatalf("a folder outside Git counted as a release commit or printed %q", stderr.String())
	}
	// Git variables that name another repository do not decide for this one.
	clean, dirty := tagged(t, "v1.2.3"), tagged(t, "v1.2.3")
	writeFiles(t, dirty, map[string]string{"new.go": "package main\n"})
	for dir, want := range map[string]bool{dirty: false, clean: true} {
		other := clean
		if dir == clean {
			other = dirty
		}
		b := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{})
		b.setenv("GIT_DIR", filepath.Join(other, ".git"))
		b.setenv("GIT_WORK_TREE", other)
		if got := b.releaseHead(dir); (got != "") != want {
			t.Fatalf("GIT_DIR of another repository decided %s: %q", dir, got)
		}
	}
	// The result is HEAD's commit, so a new commit at install reads as a change.
	head := exec.Command("git", "-C", clean, "rev-parse", "HEAD")
	head.Env = ownGitEnv()
	out, err := head.Output()
	if got := newBuilder(clean, &bytes.Buffer{}, &bytes.Buffer{}).releaseHead(clean); err != nil || got != strings.TrimSpace(string(out)) {
		t.Fatalf("releaseHead() = %q, HEAD %q %v", got, out, err)
	}
	// Tags in columns are still read one per line.
	columns := tagged(t, "test", "v1.2.3")
	gitIn(t, columns, "config", "column.tag", "always")
	if newBuilder(columns, &bytes.Buffer{}, &bytes.Buffer{}).releaseHead(columns) == "" {
		t.Fatal("column.tag=always hid the release tag")
	}
	// A work tree that configuration moves elsewhere is not this folder.
	// The other folder holds the committed files, so Git alone finds it clean.
	moved, elsewhere := tagged(t, "v1.2.3"), t.TempDir()
	writeFiles(t, elsewhere, map[string]string{"main.go": "package main\n", ".gitignore": "ignored.txt\n"})
	gitIn(t, moved, "config", "core.worktree", elsewhere)
	if got := newBuilder(moved, &bytes.Buffer{}, &bytes.Buffer{}).releaseHead(moved); got != "" {
		t.Fatalf("core.worktree naming another folder counted as a release commit: %q", got)
	}
}

// Each repository gets its own private folder, closed to group and others.
func TestPrivateFolder(t *testing.T) {
	t.Parallel()
	cache := t.TempDir()
	folder := func(dir string) (string, error) {
		b := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{})
		b.setenv("XDG_CACHE_HOME", cache)
		return b.privateFolder()
	}
	first, second := filepath.Join(t.TempDir(), "repo"), filepath.Join(t.TempDir(), "repo")
	var got []string
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path, err := folder(dir)
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o700 || filepath.Dir(path) != filepath.Join(cache, "gavel", "dev") ||
			!strings.HasPrefix(filepath.Base(path), "repo-") || len(filepath.Base(path)) != len("repo-")+12 {
			t.Fatalf("private folder %s: %v %v", path, info, err)
		}
		got = append(got, path)
	}
	if got[0] == got[1] {
		t.Fatal("two repositories share a private folder")
	}
	// A reused folder keeps working; one that others can reach stops the build.
	if path, err := folder(first); err != nil || path != got[0] {
		t.Fatal("reuse", path, err)
	}
	if err := os.Chmod(got[0], 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := folder(first); err == nil || !strings.Contains(err.Error(), "open to group or others") {
		t.Fatal("a 0755 private folder was used", err)
	}
	if err := os.Remove(got[1]); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), got[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := folder(second); err == nil || !strings.Contains(err.Error(), "not a link or file") {
		t.Fatal("a linked private folder was used", err)
	}
	// Without XDG_CACHE_HOME the folder is under HOME's .cache.
	home := t.TempDir()
	b := newBuilder(first, &bytes.Buffer{}, &bytes.Buffer{})
	b.setenv("XDG_CACHE_HOME", "")
	b.setenv("HOME", home)
	if path, err := b.privateFolder(); err != nil || !strings.HasPrefix(path, filepath.Join(home, ".cache", "gavel", "dev")+string(filepath.Separator)) {
		t.Fatal("HOME fallback", path, err)
	}
}
