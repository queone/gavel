package gavel

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

//gavel:serial it changes the working folder
func TestGuideFolderGuard(t *testing.T) {
	const want = ": expected a directory, not a link or file\n"
	for _, kind := range []string{"link", "file"} {
		for _, installed := range []bool{true, false} {
			root := t.TempDir()
			dir := filepath.Join(root, "project")
			outside := filepath.Join(root, "outside")
			if installed {
				fresh(t, dir, "go")
				must(t, os.Rename(filepath.Join(dir, currentFolder), outside))
			} else {
				put(t, repo(t, dir), "go.mod", "")
				put(t, outside, "keep", "safe")
			}
			if kind == "link" {
				must(t, os.Symlink(outside, filepath.Join(dir, currentFolder)))
			} else {
				put(t, dir, currentFolder, "occupied")
			}
			before := snapshot(t, root)
			for _, args := range [][]string{{"init", "go"}, {"update", dir}, {"drift", dir}} {
				t.Chdir(dir)
				status, _, stderr := runOut(t, args...)
				if status != 2 || stderr != filepath.Join(dir, currentFolder)+want {
					t.Fatalf("%s, installed %v, %v: %d %q", kind, installed, args, status, stderr)
				}
				unchanged(t, root, before)
			}
		}
	}
}

// A child list keeps its one header, and update leaves the file as it is.
//
//gavel:serial it changes the working folder
func TestChildListHeader(t *testing.T) {
	root := t.TempDir()
	parent := fresh(t, filepath.Join(root, "parent"), "go")
	put(t, parent, registry, "govna-children-v1\n../child\n")
	baseline(t, parent)
	before := snapshot(t, root)
	status, out, stderr := runOut(t, "update", parent)
	if status != 2 || out != "" || stderr != filepath.Join(parent, registry)+": invalid header or missing newline\n" {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	unchanged(t, root, before)
}

// The v0.13.0 copies name no release in AGENTS.md. In the gavel/ folder they
// are unknown text, since the index holds no release before firstRead.
func TestUnmarkedRefused(t *testing.T) {
	t.Parallel()
	dir := repo(t, t.TempDir())
	put(t, dir, "go.mod", "module example.org/project\n")
	old := tagFiles(t, "v0.13.0")
	for _, name := range append([]string{script}, shared...) {
		b, err := fs.ReadFile(old, strings.Replace(source("go", name), currentFolder+"/", "govna/", 1))
		must(t, err)
		put(t, dir, name, string(b))
	}
	must(t, os.Chmod(filepath.Join(dir, script), 0755))
	if installedVersion(get(t, dir, contract)) != "" {
		t.Fatal("the fixture names a release")
	}
	baseline(t, dir)
	before := snapshot(t, dir)
	status, out, stderr := runOut(t, "update", dir)
	if status != 2 || out != "" || !strings.Contains(stderr, filepath.Join(dir, contract)+": no matching released gavel file\n") {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	unchanged(t, dir, before)
}
