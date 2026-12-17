package gavel

import (
	"bytes"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

//gavel:serial it changes the environment and the working folder
func TestSelection(t *testing.T) {
	root := t.TempDir()
	a := fresh(t, filepath.Join(root, "framework"), "go")
	b := fresh(t, filepath.Join(root, "Rust project"), "rust")
	put(t, a, "go.mod", "module github.com/queone/gavel\n")
	put(t, b, "Cargo.toml", "")
	config := filepath.Join(root, "config")
	t.Setenv("XDG_CONFIG_HOME", config)
	const list = "gavel/adopters.txt"
	v := current(t)
	call := func(want int, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if got := Run(v, args, &out, &stderr); got != want || (got == 2) != (stderr.Len() > 0) {
			t.Fatalf("%v got %d: %s %s", args, got, out.String(), stderr.String())
		}
		return out.String()
	}
	t.Chdir(b)
	call(2, "update", "--all")
	call(2, "update", "--all", a)
	t.Chdir(a)
	must(t, os.Chmod(filepath.Join(b, script), 0644))
	baseline(t, a, b)
	call(0, "drift")
	call(0, "update")
	call(1, "drift", a, b)
	// drift --all is gone. With no list, and with a valid list that names the
	// drifted sibling, its one line is the whole output and nothing reads the list.
	for _, data := range []string{"", "Rust project"} {
		if data != "" {
			put(t, config, list, data)
		}
		before := snapshot(t, root)
		for _, flag := range []string{"--all", "-a"} {
			var out, stderr bytes.Buffer
			if got := Run(v, []string{"drift", flag}, &out, &stderr); got != 2 || out.Len() != 0 ||
				stderr.String() != "gavel drift --all is gone; run gavel drift in each project\n" {
				t.Fatalf("drift %s with list %q: %d %q %q", flag, data, got, out.String(), stderr.String())
			}
			call(2, "update", flag)
			call(2, "update", flag, b)
		}
		unchanged(t, root, before)
	}
	call(0, "update", a, b)
	must(t, os.Remove(filepath.Join(b, shared[3])))
	before := snapshot(t, root)
	if out := call(1, "drift", a, b); !strings.Contains(out, shared[3]) {
		t.Fatal(out)
	}
	unchanged(t, root, before)
}

//gavel:serial it changes the working folder
func TestInitCollisions(t *testing.T) {
	v := current(t)
	for _, name := range append(append([]string{script, ".gitignore"}, shared...), starters...) {
		dir := repo(t, t.TempDir())
		put(t, dir, strings.TrimPrefix(name, "starters/"), "edited\n## Project Rules\nlocal")
		before := snapshot(t, dir)
		t.Chdir(dir)
		if Run(v, []string{"init", "go"}, io.Discard, io.Discard) != 2 {
			t.Fatal(name)
		}
		unchanged(t, dir, before)
	}
}

//gavel:serial it changes the working folder
func TestVersions(t *testing.T) {
	dir := fresh(t, t.TempDir(), "go")
	v := current(t)
	next := "v1.0.0"
	c := releases()
	h, err := fingerprints(masters, next)
	must(t, err)
	c[next] = h
	check := func(tag string, want int, args ...string) {
		t.Helper()
		var stderr bytes.Buffer
		r := run{version: tag, index: c, command: args[0], out: io.Discard, errOut: &stderr, seen: map[string]string{}}
		r.execute(args[1:])
		if r.status != want {
			t.Fatalf("%s %s: %d %s", tag, args, r.status, stderr.String())
		}
	}
	before := snapshot(t, dir)
	check(next, 0, "drift", dir)
	check(next, 0, "update", dir)
	unchanged(t, dir, before)
	put(t, dir, contract, strings.Replace(get(t, dir, contract), v, next, 1))
	baseline(t, dir)
	before = snapshot(t, dir)
	empty := repo(t, t.TempDir())
	t.Chdir(empty)
	delete(c, next)
	check(v, 1, "drift", dir)
	check(v, 2, "update", dir)
	check(v, 2, "update", "--allow-downgrade", dir)
	unchanged(t, dir, before)
	c[next] = maps.Clone(h)
	for _, key := range []string{contract, guide, "stacks/go/build.sh"} {
		delete(c[next], key)
		check(next, 2, "update", dir)
		check(next, 2, "init", "go")
		unchanged(t, dir, before)
		c[next][key] = "bad"
		check(next, 2, "update", dir)
		c[next] = maps.Clone(h)
	}
}

//gavel:serial it changes the working folder
func TestInitScope(t *testing.T) {
	root := t.TempDir()
	v := current(t)
	call := func(dir string, want int) {
		t.Helper()
		t.Chdir(dir)
		if Run(v, []string{"init", "go"}, io.Discard, io.Discard) != want {
			t.Fatal(dir)
		}
	}
	// Each folder has a go.mod, so a refusal here is not the missing manifest's.
	put(t, root, "go.mod", "")
	before := snapshot(t, root)
	call(root, 2)
	unchanged(t, root, before)
	parent := repo(t, filepath.Join(root, "project"))
	sibling := repo(t, filepath.Join(root, "lib"))
	put(t, parent, registry, "gavel-children-v1\n../lib\n")
	put(t, parent, "src/readme", "local")
	put(t, parent, "go.mod", "")
	put(t, parent, "src/go.mod", "")
	before = snapshot(t, root)
	call(filepath.Join(parent, "src"), 2)
	unchanged(t, root, before)
	before = snapshot(t, sibling)
	call(parent, 0)
	unchanged(t, sibling, before)
	if get(t, parent, "src/readme") != "local" || get(t, parent, registry) != "gavel-children-v1\n../lib\n" {
		t.Fatal("changed unrelated file")
	}
}

//gavel:serial it changes the working folder
func TestBadTargets(t *testing.T) {
	dir := fresh(t, t.TempDir(), "go")
	invoke(t, 2, "unknown")
	invoke(t, 2, "init", "swift")
	invoke(t, 2, "drift", filepath.Join(dir, contract))
	// Drift and update refuse two manifests, as gavel build does.
	put(t, dir, "Cargo.toml", "")
	before := snapshot(t, dir)
	for _, command := range []string{"drift", "update"} {
		if out := invoke(t, 2, command, dir); !strings.Contains(out, dir+": found go.mod and Cargo.toml; keep the manifest of one stack\n") {
			t.Fatal(command, out)
		}
	}
	unchanged(t, dir, before)
	must(t, os.Remove(filepath.Join(dir, "Cargo.toml")))
	invoke(t, 0, "drift", dir)
	for _, bad := range []string{"invalid\n", "gavel-children-v1\nentry"} {
		put(t, dir, registry, bad)
		if _, err := (&projectCheck{folder: currentFolder}).children(dir); err == nil {
			t.Fatal(bad)
		}
	}
	put(t, dir, registry, "gavel-children-v1\nlib\n")
	lib := fresh(t, filepath.Join(dir, "lib"), "go")
	if out := invoke(t, 2, "drift", dir, lib); !strings.Contains(out, "conflicting roles") {
		t.Fatal(out)
	}
	invalid := t.TempDir()
	put(t, invalid, "gavel", "unexpected")
	invoke(t, 2, "drift", invalid)
	for _, c := range []change{
		{filepath.Join(invalid, "gavel", "file"), "", 0644, false},
		{filepath.Join(invalid, "gavel", "file"), "", 0644, true},
		{filepath.Join(invalid, "gavel"), "replace", 0644, true},
		{lib, "replace", 0644, false},
	} {
		if err := c.apply(); err == nil {
			t.Fatal(c.path)
		}
	}
	if get(t, invalid, "gavel") != "unexpected" {
		t.Fatal("overwritten")
	}
}

//gavel:serial it changes the working folder
func TestPermissions(t *testing.T) {
	dir := fresh(t, t.TempDir(), "go")
	if os.Geteuid() == 0 {
		return
	}
	for _, path := range []string{filepath.Join(dir, contract), filepath.Join(dir, "gavel")} {
		info, err := os.Stat(path)
		must(t, err)
		must(t, os.Chmod(path, 0))
		defer os.Chmod(path, info.Mode())
		invoke(t, 2, "drift", dir)
		must(t, os.Chmod(path, info.Mode()))
	}
}
