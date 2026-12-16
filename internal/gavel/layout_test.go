package gavel

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

// Use actual released bytes for both the parent and child.
func legacyProject(t *testing.T, files fs.FS, root, stack string) (string, string) {
	t.Helper()
	parent := repo(t, filepath.Join(root, "parent"))
	lib := repo(t, filepath.Join(root, "child"))
	old := layout(formerFolder)
	for _, name := range append([]string{guide, script}, shared...) {
		data, err := render(files, old.path(source(stack, name)), "v0.15.0")
		must(t, err)
		if name == contract || name == shared[1] || name == shared[2] {
			data += "\nlocal\n## Project Rules\n## Project Practices\nend"
		}
		put(t, parent, old.path(name), data)
	}
	must(t, os.Chmod(filepath.Join(parent, script), 0755))
	put(t, parent, old.path(registry), "govna-children-v1\n../child\n")
	put(t, parent, "govna/ac2-old.md", "tracked plan")
	put(t, parent, "plan.md", "→ govna/ac2-old.md\n")
	put(t, parent, "README.md", "local starter")
	putManifest(t, parent, stack)
	data, err := fs.ReadFile(files, child)
	must(t, err)
	put(t, lib, contract, string(data))
	put(t, lib, script, get(t, parent, script))
	must(t, os.Chmod(filepath.Join(lib, script), 0755))
	baseline(t, parent, lib)
	put(t, parent, "govna/ac3-active.md", "active AC")
	put(t, parent, "govna/notes/.hidden", "\x00local")
	must(t, os.Chmod(filepath.Join(parent, "govna/notes/.hidden"), 0600))
	return parent, lib
}

//gavel:serial it changes the working folder
func TestMoveLayout(t *testing.T) {
	files := tagFiles(t, "v0.15.0")
	for _, stack := range []string{"go", "rust"} {
		root := t.TempDir()
		parent, _ := legacyProject(t, files, root, stack)
		other := fresh(t, filepath.Join(root, "current"), stack)
		clean := snapshot(t, other)
		before := snapshot(t, root)
		if out := invoke(t, 1, "drift", other, parent); !strings.Contains(out, filepath.Join(parent, formerFolder)) {
			t.Fatal(out)
		}
		unchanged(t, root, before)
		invoke(t, 0, "update", other, parent)
		if _, err := os.Lstat(filepath.Join(parent, formerFolder)); !os.IsNotExist(err) {
			t.Fatal("old folder remains")
		}
		after := snapshot(t, root)
		for _, name := range []string{"gavel/ac2-old.md", "gavel/ac3-active.md", "gavel/notes/.hidden", "README.md", "plan.md"} {
			p := filepath.Join(parent, name)
			old := filepath.Join(parent, layout(formerFolder).path(name))
			if after[p] == "" || before[old] != after[p] {
				t.Fatal("lost content or mode", name)
			}
		}
		for _, name := range []string{contract, shared[1], shared[2]} {
			if !strings.HasSuffix(get(t, parent, name), "\nlocal\n## Project Rules\n## Project Practices\nend") {
				t.Fatal("lost local text", name)
			}
		}
		unchanged(t, other, clean)
		invoke(t, 0, "drift", parent, other)
		invoke(t, 0, "update", parent, other)
		unchanged(t, root, after)
	}
}

func TestMovePreflight(t *testing.T) {
	t.Parallel()
	files := tagFiles(t, "v0.15.0")
	for _, kind := range []string{"directory", "file", "link", "source-link", "missing", "header", "child", "guide", "registry", "script", "deleted-destination"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			first, lib := legacyProject(t, files, t.TempDir(), "rust")
			firstBefore := snapshot(t, filepath.Dir(first))
			parent, dep := legacyProject(t, files, root, "rust")
			newPath := filepath.Join(parent, currentFolder)
			oldPath := filepath.Join(parent, formerFolder)
			outside := filepath.Join(root, "outside")
			put(t, outside, "keep", "safe")
			list := "govna/children.txt"
			path := newPath
			switch kind {
			case "directory":
				put(t, newPath, "keep", "safe")
			case "file":
				put(t, parent, currentFolder, "occupied")
			case "link":
				must(t, os.Symlink(outside, path))
			case "source-link":
				path = oldPath
				must(t, os.Rename(path, filepath.Join(outside, "saved")))
				must(t, os.Symlink(outside, path))
			case "missing":
				path = filepath.Join(oldPath, "ac-template.md")
				must(t, os.Remove(path))
			case "header":
				path = filepath.Join(parent, list)
				put(t, parent, list, "bad\n../child\n")
			case "child":
				path = dep
				must(t, os.Rename(dep, dep+"-away"))
				dep += "-away"
			case "guide":
				name := "govna/build-release.md"
				path = filepath.Join(parent, name)
				put(t, parent, name, get(t, parent, name)+"edit")
				fixtureGit(t, parent, "add", name)
			case "registry":
				path = filepath.Join(parent, list)
				put(t, parent, list, "govna-children-v1\n")
			case "script":
				path = filepath.Join(dep, script)
				must(t, os.Chmod(path, 0644))
				fixtureGit(t, dep, "add", script)
			case "deleted-destination":
				put(t, parent, currentFolder, "file")
				fixtureGit(t, parent, "add", currentFolder)
				must(t, os.Remove(path))
			}
			before := snapshot(t, root)
			indexes := map[string]string{}
			for _, dir := range []string{first, lib, parent, dep} {
				indexes[dir] = get(t, dir, ".git/index")
			}
			if out := invoke(t, 2, "update", first, parent); !strings.Contains(out, path) {
				t.Fatal(kind, out)
			}
			unchanged(t, root, before)
			unchanged(t, filepath.Dir(first), firstBefore)
			for dir, data := range indexes {
				if get(t, dir, ".git/index") != data {
					t.Fatal("changed index", dir)
				}
			}
		})
	}
}

// releaseGuide makes the embedded canon carry name as files holds it, with the
// current version's fingerprints to match, until the test ends.
func releaseGuide(t *testing.T, files fs.FS, name string) {
	t.Helper()
	data, err := fs.ReadFile(files, layout(formerFolder).path(name))
	must(t, err)
	canon := fstest.MapFS{}
	must(t, fs.WalkDir(masters, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(masters, p)
		canon[p] = &fstest.MapFile{Data: b}
		return err
	}))
	canon[name] = &fstest.MapFile{Data: data}
	c := releases()
	v := current(t)
	c[v], err = fingerprints(canon, v)
	must(t, err)
	encoded, err := json.Marshal(c)
	must(t, err)
	savedMasters, savedIndex := masters, index
	masters, index = canon, encoded
	t.Cleanup(func() { masters, index = savedMasters, savedIndex })
}

//gavel:serial releaseGuide swaps the package's masters and index
func TestPathOnlyMovePreservesEdits(t *testing.T) {
	release := tagFiles(t, "v0.15.0")
	// The guide's owned text changed after v0.15.0, and a move is path-only only
	// when that text matches the current release, so the canon keeps the old text.
	releaseGuide(t, release, "gavel/development-guidelines.md")
	parent, _ := legacyProject(t, release, t.TempDir(), "go")
	old := "govna/development-guidelines.md"
	data := get(t, parent, old) + "\nlocal edit"
	put(t, parent, old, data)
	invoke(t, 0, "update", parent)
	if get(t, parent, "gavel/development-guidelines.md") != data {
		t.Fatal("lost local edit")
	}
	invoke(t, 0, "drift", parent)
}

func TestChildInsideMove(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	parent, childDir := legacyProject(t, tagFiles(t, "v0.15.0"), root, "go")
	nested := filepath.Join(parent, formerFolder, "lib")
	must(t, os.Rename(childDir, nested))
	put(t, parent, "govna/children.txt", "govna-children-v1\ngovna/lib\n")
	fixtureGit(t, parent, "commit", "-qm", "change child", "--", "govna/children.txt")
	before := snapshot(t, root)
	if out := invoke(t, 2, "update", parent); !strings.Contains(out, nested) {
		t.Fatal(out)
	}
	unchanged(t, root, before)
}

func TestMoveAliases(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	parent, _ := legacyProject(t, tagFiles(t, "v0.15.0"), root, "go")
	alias := filepath.Join(t.TempDir(), "alias")
	must(t, os.Symlink(root, alias))
	before := snapshot(t, root)
	invoke(t, 2, "update", parent, filepath.Join(alias, "parent"))
	unchanged(t, root, before)
}

//gavel:serial it changes the working folder
func TestInitDoesNotSplitLayout(t *testing.T) {
	v := current(t)
	root := repo(t, t.TempDir())
	put(t, root, "govna/ac2-old.md", "keep")
	before := snapshot(t, root)
	t.Chdir(root)
	if Run(v, []string{"init", "go"}, os.Stdout, os.Stderr) != 2 {
		t.Fatal("init accepted old directory")
	}
	unchanged(t, root, before)
}
