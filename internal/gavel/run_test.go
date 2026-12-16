package gavel

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func put(t *testing.T, dir, name, data string) {
	t.Helper()
	p := filepath.Join(dir, name)
	must(t, os.MkdirAll(filepath.Dir(p), 0755))
	must(t, os.WriteFile(p, []byte(data), 0644))
}
func get(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	must(t, err)
	return string(b)
}
func repo(t *testing.T, dir string) string {
	t.Helper()
	must(t, os.MkdirAll(dir, 0755))
	must(t, exec.Command("git", "-C", dir, "init", "-q").Run())
	return dir
}
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	result := map[string]string{}
	must(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" {
			return filepath.SkipDir
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		result[p] = info.Mode().String()
		if info.Mode().IsRegular() {
			result[p] += get(t, p, "")
		}
		return nil
	}))
	return result
}
func unchanged(t *testing.T, root string, before map[string]string) {
	t.Helper()
	if !maps.Equal(before, snapshot(t, root)) {
		t.Fatal("changed tree", root)
	}
}
func newest(c catalog) string {
	v := ""
	for tag := range c {
		if v == "" || versionBefore(v, tag) {
			v = tag
		}
	}
	return v
}

// current is the version under test: the newest release in the index. The
// root identity can be older, since it moves only with the root's shared text.
func current(t *testing.T) string {
	t.Helper()
	v := newest(releases())
	if v == "" {
		t.Fatal("empty release index")
	}
	return v
}
func invoke(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	v := current(t)
	got := Run(v, args, &out, &stderr)
	if got != want || (got == 2) != (stderr.Len() > 0) || args[0] == "drift" && !strings.Contains(out.String(), v) {
		t.Fatalf("%v: got %d want %d: %s %s", args, got, want, out.String(), stderr.String())
	}
	return out.String() + stderr.String()
}
func fresh(t *testing.T, dir, stack string) string {
	t.Helper()
	cwd, err := os.Getwd()
	must(t, err)
	v := current(t)
	repo(t, dir)
	putManifest(t, dir, stack)
	must(t, os.Chdir(dir))
	defer os.Chdir(cwd)
	if Run(v, []string{"init", stack}, os.Stdout, os.Stderr) != 0 {
		t.Fatal("init failed")
	}
	return dir
}

// putManifest gives a code project its stack's manifest. Every stack has the
// same build.sh, so gavel tells a code project from DOC by its manifest.
func putManifest(t *testing.T, dir, stack string) {
	t.Helper()
	if manifest := map[string]string{"go": "go.mod", "rust": "Cargo.toml", "swift": "Package.swift"}[stack]; manifest != "" {
		put(t, dir, manifest, "")
	}
}

//gavel:serial it changes the working folder
func TestInstallAndUpgrade(t *testing.T) {
	old := tagFiles(t, "v0.12.0")
	for _, stack := range []string{"go", "rust"} {
		dir := fresh(t, t.TempDir(), stack)
		names := append([]string{script, ".gitignore"}, shared...)
		for _, name := range append(names, starters...) {
			key := source(stack, name)
			data, err := render(masters, key, current(t))
			must(t, err)
			if name == contract {
				data = strings.Replace(data, "vX.Y.Z", current(t), 1)
			}
			if get(t, dir, strings.TrimPrefix(name, "starters/")) != data {
				t.Fatal(key)
			}
		}
		clean := snapshot(t, dir)
		invoke(t, 0, "drift", dir)
		unchanged(t, dir, clean)
		put(t, dir, "README.md", "my starter")
		put(t, dir, "obsolete.txt", "keep")
		target := map[string]string{"README.md": "my starter", "obsolete.txt": "keep"}
		for _, name := range append([]string{script}, shared...) {
			data, err := render(old, layout(formerFolder).path(source(stack, name)), "v0.12.0")
			must(t, err)
			extra := ""
			if name == contract || name == shared[1] || name == shared[2] {
				extra = "\n\n## Project Rules\n## Project Practices\nlocal"
			}
			target[name] = get(t, dir, name) + extra
			put(t, dir, name, data+extra)
		}
		must(t, os.Rename(filepath.Join(dir, currentFolder), filepath.Join(dir, formerFolder)))
		must(t, os.Chmod(filepath.Join(dir, script), 0644))
		baseline(t, dir)
		invoke(t, 1, "drift", dir)
		invoke(t, 0, "update", dir)
		for name, want := range target {
			if get(t, dir, name) != want {
				t.Fatal(name)
			}
		}
		before := snapshot(t, dir)
		invoke(t, 0, "update", dir)
		invoke(t, 0, "drift", dir)
		unchanged(t, dir, before)
	}
}

func TestMixedReleases(t *testing.T) {
	t.Parallel()
	dir := repo(t, t.TempDir())
	old := layout(formerFolder)
	put(t, dir, "go.mod", "module example.org/project\n")
	early, late := tagFiles(t, "v0.1.0"), tagFiles(t, "v0.13.0")
	for _, name := range append([]string{script}, shared...) {
		from := late
		if name == contract {
			from = early
		}
		b, err := fs.ReadFile(from, old.path(source("go", name)))
		must(t, err)
		put(t, dir, old.path(name), string(b))
	}
	// Confirm the mix cannot pass a single-release lookup.
	for tag, files := range releases() {
		matches := true
		for _, name := range append([]string{script}, shared...) {
			prefix, _, err := split(name, get(t, dir, old.path(name)))
			must(t, err)
			matches = matches && files[old.path(source("go", name))] == hash(prefix)
		}
		if matches {
			t.Fatal("fixture matches", tag)
		}
	}
	saved := get(t, dir, old.path(shared[3]))
	put(t, dir, old.path(shared[3]), saved+"?")
	if out := invoke(t, 1, "drift", dir); !strings.Contains(out, old.path(shared[3])) {
		t.Fatal(out)
	}
	before := snapshot(t, dir)
	invoke(t, 2, "update", dir)
	unchanged(t, dir, before)
	put(t, dir, old.path(shared[3]), saved)
	baseline(t, dir)
	invoke(t, 0, "update", dir)
	invoke(t, 0, "drift", dir)
}

//gavel:serial it changes the working folder
func TestPreflight(t *testing.T) {
	for _, kind := range []string{"unknown", "boundary", "forged", "missing", "symlink", "stack", "govna"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			a := fresh(t, filepath.Join(root, "a"), "go")
			b := fresh(t, filepath.Join(root, "b"), "rust")
			must(t, os.Chmod(filepath.Join(a, script), 0644))
			data := get(t, b, contract)
			put(t, b, "Cargo.toml", "")
			switch kind {
			case "unknown":
				put(t, b, shared[3], get(t, b, shared[3])+"!")
			case "boundary":
				put(t, b, contract, strings.Replace(data, "\n## Project Rules\n", "\n", 1))
			case "forged":
				put(t, b, contract, strings.Replace(data, current(t), "v0.12.0", 1))
			case "missing":
				must(t, os.Remove(filepath.Join(b, contract)))
			case "symlink":
				outside := filepath.Join(root, "outside")
				must(t, os.Rename(filepath.Join(b, contract), outside))
				must(t, os.Symlink(outside, filepath.Join(b, contract)))
			case "stack":
				put(t, b, "go.mod", "")
				put(t, b, script, "?")
			case "govna":
				put(t, b, contract, "Govna\n## Project Rules\n")
			}
			before := snapshot(t, root)
			if out := invoke(t, 2, "update", a, b); !strings.Contains(out, b) {
				t.Fatal(out)
			}
			unchanged(t, root, before)
		})
	}
}

//gavel:serial it changes the working folder
func TestChildren(t *testing.T) {
	root := t.TempDir()
	parent := fresh(t, filepath.Join(root, "parent"), "go")
	prior := layout(formerFolder)
	must(t, os.Rename(filepath.Join(parent, currentFolder), filepath.Join(parent, formerFolder)))
	put(t, parent, prior.path(registry), "govna-children-v1\n../a\n../b\n")
	old := tagFiles(t, "v0.13.0")
	// Recreate the unmarked parent and child copies from the same tag.
	for _, name := range append([]string{guide, script}, shared...) {
		b, err := fs.ReadFile(old, prior.path(source("go", name)))
		must(t, err)
		put(t, parent, prior.path(name), string(b))
	}
	put(t, root, "other/AGENTS.md", "unlisted")
	originalList := get(t, parent, prior.path(registry))
	for _, name := range []string{"a", "b"} {
		before := snapshot(t, root)
		invoke(t, 2, "update", parent)
		unchanged(t, root, before)
		dir := repo(t, filepath.Join(root, name))
		for _, file := range []string{child, script} {
			b, err := fs.ReadFile(old, source("go", file))
			must(t, err)
			put(t, dir, filepath.Base(file), string(b))
		}
	}
	for _, name := range []string{"b/AGENTS.md", "parent/" + prior.path(guide)} {
		data := get(t, root, name)
		put(t, root, name, data+"!")
		before := snapshot(t, root)
		if out := invoke(t, 1, "drift", parent); !strings.Contains(out, filepath.Join(root, name)) {
			t.Fatal(out)
		}
		invoke(t, 2, "update", parent)
		unchanged(t, root, before)
		put(t, root, name, data)
	}
	baseline(t, parent, filepath.Join(root, "a"), filepath.Join(root, "b"))
	invoke(t, 0, "update", parent)
	invoke(t, 0, "drift", parent)
	if get(t, parent, registry) != "gavel"+originalList[len(formerFolder):] || get(t, parent, guide) != get(t, "../../canon", guide) {
		t.Fatal("guide or list changed")
	}
	for _, dir := range []string{"a", "b"} {
		if get(t, root, dir+"/AGENTS.md") != get(t, "../../canon", child) || get(t, root, dir+"/build.sh") != get(t, parent, script) {
			t.Fatal(dir)
		}
	}
	if get(t, root, "other/AGENTS.md") != "unlisted" {
		t.Fatal("changed sibling")
	}
	for _, entry := range []string{"../b\n../a", "../a\n../a", ".", "x/../a", "/tmp", "..", "a//b", "a\\b", "a/"} {
		put(t, parent, registry, fmt.Sprintf("gavel-children-v1\n%s\n", entry))
		if _, err := (&projectCheck{folder: currentFolder}).children(parent); err == nil {
			t.Fatal(entry)
		}
	}
}
