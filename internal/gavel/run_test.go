package gavel

import (
	"bytes"
	"fmt"
	"io"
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

// filled is a starter master as an install writes it in a folder named
// folder: the name in each name blank and, for a code stack, title in the
// stack blank.
func filled(data, folder, title string) string {
	data = strings.ReplaceAll(data, "<repository name>", folder)
	if title != "" {
		data = strings.ReplaceAll(data, "<stack or platform>", title)
	}
	return data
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
	// Init prints its steps on standard output; a failure still shows its reason.
	if Run(v, []string{"init", stack}, io.Discard, os.Stderr) != 0 {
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
	old := tagFiles(t, firstRead)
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
			if strings.HasPrefix(name, "starters/") {
				data = filled(data, filepath.Base(dir), map[string]string{"go": "Go", "rust": "Rust"}[stack])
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
			data, err := render(old, source(stack, name), firstRead)
			must(t, err)
			extra := ""
			if name == contract || name == shared[1] || name == shared[2] {
				extra = "\n\n## Project Rules\n## Project Practices\nlocal"
			}
			target[name] = get(t, dir, name) + extra
			put(t, dir, name, data+extra)
		}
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
	put(t, parent, registry, "gavel-children-v1\n../a\n../b\n")
	old := tagFiles(t, firstRead)
	// Recreate the parent and child copies from the same older tag.
	for _, name := range append([]string{guide, script}, shared...) {
		data, err := render(old, source("go", name), firstRead)
		must(t, err)
		put(t, parent, name, data)
	}
	put(t, root, "other/AGENTS.md", "unlisted")
	originalList := get(t, parent, registry)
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
	for _, name := range []string{"b/AGENTS.md", "parent/" + guide} {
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
	if get(t, parent, registry) != originalList || get(t, parent, guide) != get(t, "../../canon", guide) {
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
		if _, err := children(parent); err == nil {
			t.Fatal(entry)
		}
	}
}
