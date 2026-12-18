package gavel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func executable(t *testing.T, dir string) bool {
	t.Helper()
	info, err := os.Stat(filepath.Join(dir, script))
	must(t, err)
	return info.Mode()&0111 != 0
}

//gavel:serial it changes the working folder
func TestSwiftInit(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "Swift project"), "swift")
	names := append([]string{script, ".gitignore"}, shared...)
	for _, name := range append(names, starters...) {
		key := source("swift", name)
		data, err := render(masters, key, current(t))
		must(t, err)
		if name == contract {
			data = strings.Replace(data, "vX.Y.Z", current(t), 1)
		}
		if strings.HasPrefix(name, "starters/") {
			data = filled(data, "Swift project", "Swift")
		}
		if get(t, dir, strings.TrimPrefix(name, "starters/")) != data {
			t.Fatal(key)
		}
	}
	for _, name := range shared[1:3] {
		if source("swift", name) != "stacks/swift/"+name {
			t.Fatal("shared guide for Swift", name)
		}
	}
	if !executable(t, dir) {
		t.Fatal("script is not executable")
	}
	clean := snapshot(t, dir)
	invoke(t, 0, "drift", dir)
	t.Chdir(dir)
	invoke(t, 2, "init", "swift")
	unchanged(t, dir, clean)
}

//gavel:serial it changes the working folder
func TestSwiftUpdate(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "Swift project"), "swift")
	put(t, dir, "Package.swift", "// swift-tools-version: 6.0\n")
	local := map[string]string{}
	for _, name := range shared[1:3] {
		local[name] = get(t, dir, name) + "\n- Keep this local practice.\n"
		put(t, dir, name, local[name])
	}
	baseline(t, dir)
	invoke(t, 0, "drift", dir)

	must(t, os.Chmod(filepath.Join(dir, script), 0644))
	fixtureGit(t, dir, "commit", "-qam", "lost execute bit")
	invoke(t, 1, "drift", dir)
	invoke(t, 0, "update", dir)
	invoke(t, 0, "drift", dir)
	if !executable(t, dir) {
		t.Fatal("execute bit not restored")
	}
	for name, data := range local {
		if get(t, dir, name) != data {
			t.Fatal("local text lost", name)
		}
	}
	fixtureGit(t, dir, "commit", "-qam", "restored")

	for _, name := range shared[1:3] {
		put(t, dir, name, "Unknown shared line.\n"+local[name])
		fixtureGit(t, dir, "commit", "-qam", "unknown shared text")
		before := snapshot(t, dir)
		if out := invoke(t, 2, "update", dir); !strings.Contains(out, name) {
			t.Fatal(out)
		}
		unchanged(t, dir, before)
		put(t, dir, name, local[name])
		fixtureGit(t, dir, "commit", "-qam", "known shared text")
	}

	put(t, dir, script, get(t, dir, script)+"# local edit\n")
	if out := invoke(t, 1, "drift", dir); !strings.Contains(out, filepath.Join(dir, script)) {
		t.Fatal(out)
	}
}

//gavel:serial it changes the working folder
func TestSwiftSelection(t *testing.T) {
	root := t.TempDir()
	lone := repo(t, filepath.Join(root, "lone"))
	put(t, lone, "Package.swift", "")
	r := run{version: current(t), index: releases()}
	if stack, err := r.stack(lone); err != nil || stack != "swift" {
		t.Fatal(stack, err)
	}
	for stack, manifest := range map[string]string{"go": "go.mod", "rust": "Cargo.toml"} {
		dir := fresh(t, filepath.Join(root, stack), stack)
		put(t, dir, manifest, "")
		put(t, dir, "Package.swift", "")
		baseline(t, dir)
		// Two manifests are refused, as gavel build refuses them.
		if got, err := r.stack(dir); err == nil {
			t.Fatal(stack, got)
		}
		if out := invoke(t, 2, "drift", dir); !strings.Contains(out, "keep the manifest of one stack") {
			t.Fatal(out)
		}
	}
}

// TestSwiftFirstRelease compares the first Swift release with the one before it.
func TestSwiftFirstRelease(t *testing.T) {
	t.Parallel()
	const before = "v0.18.1"
	c, first := releases(), firstRelease["swift"]
	if len(c[first]) == 0 || len(c[before]) == 0 {
		t.Fatal("missing index entries", first, before)
	}
	for key, digest := range c[before] {
		if key != contract && key != contract+"#init" && c[first][key] != digest {
			t.Fatal("changed Go or Rust key", key)
		}
	}
	added := 0
	for key := range c[first] {
		if _, ok := c[before][key]; !ok {
			if !strings.HasPrefix(key, "stacks/swift/") {
				t.Fatal("unexpected key", key)
			}
			added++
		}
	}
	if added != 6 || c[first][contract] == c[before][contract] {
		t.Fatal("Swift keys", added)
	}
	for tag, entry := range c {
		for key := range entry {
			if versionBefore(tag, first) && strings.HasPrefix(key, "stacks/swift/") {
				t.Fatal("Swift key in an earlier release", tag, key)
			}
		}
	}
}
