package gavel

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// formerLine is the one line that init and update write for a root with an
// entry named after the earlier guide folder.
func formerLine(root string) string {
	return filepath.Join(root, formerFolder) + ": gavel reads no govna folder; for a project on Govna follow \"Moving from Govna\" in the README.md of gavel v0.71.0\n"
}

// putFormer gives root an entry named after the earlier guide folder.
func putFormer(t *testing.T, root, kind string) {
	t.Helper()
	path := filepath.Join(root, formerFolder)
	switch kind {
	case "folder":
		put(t, path, "ac2-old.md", "keep")
	case "file":
		put(t, root, formerFolder, "keep")
	case "link":
		must(t, os.Symlink(t.TempDir(), path))
	case "dangling link":
		must(t, os.Symlink(filepath.Join(t.TempDir(), "missing"), path))
	}
}

var formerKinds = []string{"folder", "file", "link", "dangling link"}

//gavel:serial it changes the working folder
func TestFormerEntryRefused(t *testing.T) {
	roots := map[string]func(string) string{
		"gavel project": func(dir string) string { return fresh(t, dir, "go") },
		"manifest alone": func(dir string) string {
			put(t, repo(t, dir), "go.mod", "")
			return dir
		},
		"empty": func(dir string) string { return repo(t, dir) },
		"another agreement": func(dir string) string {
			put(t, repo(t, dir), "go.mod", "")
			put(t, dir, contract, "Another framework's rules.\n\n## Project Rules\n")
			return dir
		},
	}
	for name, build := range roots {
		for _, kind := range formerKinds {
			dir := build(t.TempDir())
			putFormer(t, dir, kind)
			before := snapshot(t, dir)
			for _, args := range [][]string{{"update", dir}, {"init", "go"}, {"init", doc}} {
				t.Chdir(dir)
				status, out, stderr := runOut(t, args...)
				if status != 2 || out != "" || stderr != formerLine(dir) {
					t.Fatalf("%s, %s, %v: %d %q %q", name, kind, args, status, out, stderr)
				}
				unchanged(t, dir, before)
			}
		}
	}
	// One such root stops a run, wherever it stands, before any write.
	root := t.TempDir()
	behind := fresh(t, filepath.Join(root, "behind"), "rust")
	must(t, os.Chmod(filepath.Join(behind, script), 0644))
	held := fresh(t, filepath.Join(root, "held"), "go")
	baseline(t, behind, held)
	putFormer(t, held, "folder")
	before := snapshot(t, root)
	for _, args := range [][]string{{"update", behind, held}, {"update", held, behind}} {
		if status, out, stderr := runOut(t, args...); status != 2 || out != "" || stderr != formerLine(held) {
			t.Fatalf("%v: %d %q %q", args, status, out, stderr)
		}
		unchanged(t, root, before)
	}
	must(t, os.RemoveAll(filepath.Join(held, formerFolder)))
	// The same run without the entry writes, so the refusal held back a write.
	if status, _, stderr := runOut(t, "update", behind, held); status != 0 || stderr != "" {
		t.Fatalf("the run without the entry: %d %q", status, stderr)
	}
	if info, err := os.Stat(filepath.Join(behind, script)); err != nil || info.Mode()&0111 == 0 {
		t.Fatal("the run without the entry did not restore the script's mode")
	}
}

//gavel:serial it changes the working folder
func TestFormerEntryDrift(t *testing.T) {
	version := "Checking against gavel " + Label(current(t)) + "\n"
	for _, kind := range formerKinds {
		root := t.TempDir()
		held := fresh(t, filepath.Join(root, "held"), "go")
		putFormer(t, held, kind)
		// Other drift in that root prints no line: drift reads nothing else there.
		put(t, held, shared[3], get(t, held, shared[3])+"!")
		must(t, os.Chmod(filepath.Join(held, script), 0644))
		other := fresh(t, filepath.Join(root, "other"), "rust")
		put(t, other, shared[3], get(t, other, shared[3])+"!")
		before := snapshot(t, root)
		line := "drift " + filepath.Join(held, formerFolder) + "\n"
		otherLine := "drift " + filepath.Join(other, shared[3]) + "\n"
		for _, run := range []struct {
			args []string
			want string
		}{
			{[]string{"drift", held}, version + line},
			{[]string{"drift", held, other}, version + line + otherLine},
			{[]string{"drift", other, held}, version + otherLine + line},
		} {
			status, out, stderr := runOut(t, run.args...)
			if status != 1 || stderr != "" || out != run.want {
				t.Fatalf("%s, %v: %d %q %q", kind, run.args, status, out, stderr)
			}
		}
		unchanged(t, root, before)
	}
}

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
		b, err := fs.ReadFile(old, strings.Replace(source("go", name), currentFolder+"/", formerFolder+"/", 1))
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
