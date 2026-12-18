package gavel

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestOneBuildScript checks that init writes canon/build.sh unchanged, mode
// 0755, for every stack, and that the index holds its hash for each stack.
//
//gavel:serial it changes the working folder
func TestOneBuildScript(t *testing.T) {
	want := get(t, "../../canon", script)
	c := releases()
	for _, stack := range stacks {
		dir := fresh(t, t.TempDir(), stack)
		info, err := os.Stat(filepath.Join(dir, script))
		must(t, err)
		if get(t, dir, script) != want || info.Mode().Perm() != 0755 {
			t.Fatalf("%s: init wrote another build.sh, mode %v", stack, info.Mode())
		}
		if c[newest(c)][source(stack, script)] != hash(want) {
			t.Fatalf("%s: the index does not hold canon/build.sh", stack)
		}
	}
}

// TestScriptFromV047 checks a v0.47.0 project of each stack. With no
// manifest, its old script names its stack and the new one names DOC, and
// drift names build.sh. Update refuses a code project until its manifest
// exists, then writes canon/build.sh with the execute bits added, after
// which drift finds none.
func TestScriptFromV047(t *testing.T) {
	t.Parallel()
	const tag = "v0.47.0"
	old := tagFiles(t, tag)
	want := get(t, "../../canon", script)
	r := run{version: newest(releases()), index: releases()}
	create := map[string]string{
		"go":    "no go.mod; in that folder, run go mod init <module-path>, then rerun gavel update\n",
		"rust":  "no Cargo.toml; in that folder, run cargo init --lib --vcs none, then rerun gavel update\n",
		"swift": "no Package.swift; in that folder, run swift package init --type empty, then rerun gavel update\n",
	}
	for _, stack := range stacks {
		oldScript, err := render(old, source(stack, script), tag)
		must(t, err)
		// A dangling go.mod link is no manifest, so the script decides.
		bare := repo(t, t.TempDir())
		must(t, os.Symlink("missing", filepath.Join(bare, "go.mod")))
		for body, stackWant := range map[string]string{oldScript: stack, want: doc} {
			put(t, bare, script, body)
			if got, err := r.stack(bare); err != nil || got != stackWant {
				t.Fatalf("%s: identified %q, %v; want %s", stack, got, err, stackWant)
			}
		}
		dir := repo(t, t.TempDir())
		for _, name := range append([]string{script}, owned(stack)...) {
			data, err := render(old, source(stack, name), tag)
			must(t, err)
			put(t, dir, name, data)
		}
		must(t, os.Chmod(filepath.Join(dir, script), 0640))
		baseline(t, dir)
		if out := invoke(t, 1, "drift", dir); !strings.Contains(out, "drift "+filepath.Join(dir, script)+"\n") {
			t.Fatalf("%s: drift does not name build.sh:\n%s", stack, out)
		}
		if stack != doc {
			before := snapshot(t, dir)
			if out := invoke(t, 2, "update", dir); !strings.Contains(out, dir+": "+create[stack]) {
				t.Fatalf("%s: update without a manifest:\n%s", stack, out)
			}
			unchanged(t, dir, before)
			putManifest(t, dir, stack)
		}
		invoke(t, 0, "update", dir)
		info, err := os.Stat(filepath.Join(dir, script))
		must(t, err)
		if get(t, dir, script) != want || info.Mode().Perm() != 0751 {
			t.Fatalf("%s: update wrote another build.sh, mode %v", stack, info.Mode())
		}
		invoke(t, 0, "drift", dir)
	}
}

// TestInitNeedsManifest checks that init refuses a code project until its
// manifest exists, naming the command that creates it, and refuses a
// manifest of another stack, writing nothing either way.
//
//gavel:serial it changes the working folder
func TestInitNeedsManifest(t *testing.T) {
	v := current(t)
	for _, tc := range []struct{ stack, file, want string }{
		{"go", "", "no go.mod; in that folder, run gavel init go <module-path>\n"},
		{"go", "go.mod/", "go.mod is not a regular file; remove it, then in that folder run gavel init go <module-path>\n"},
		{"rust", "", "no Cargo.toml; in that folder, run cargo init --lib --vcs none, then rerun gavel init rust\n"},
		{"swift", "", "no Package.swift; in that folder, run swift package init --type empty, then rerun gavel init swift\n"},
		{"rust", "Cargo.toml/", "Cargo.toml is not a regular file; remove it, then in that folder run cargo init --lib --vcs none and rerun gavel init rust\n"},
		{"go", "Cargo.toml", "found Cargo.toml, which names rust; run gavel init rust\n"},
		{"doc", "go.mod", "found go.mod, which names go; run gavel init go\n"},
	} {
		dir := repo(t, t.TempDir())
		switch {
		case strings.HasSuffix(tc.file, "/"):
			must(t, os.Mkdir(filepath.Join(dir, tc.file), 0755))
		case tc.file != "":
			put(t, dir, tc.file, "")
		}
		before := snapshot(t, dir)
		t.Chdir(dir)
		var out strings.Builder
		if code := Run(v, []string{"init", tc.stack}, io.Discard, &out); code != 2 || !strings.Contains(out.String(), dir+": "+tc.want) {
			t.Fatalf("init %s with %q: exit %d:\n%s", tc.stack, tc.file, code, out.String())
		}
		unchanged(t, dir, before)
	}
}

// TestManifestLinks checks that drift and update, like gavel build, count
// a manifest only as a regular file, links followed: a DOC project with a
// dangling go.mod link or a folder named Cargo.toml stays DOC, and a link to
// a regular file makes it Go.
//
//gavel:serial it changes the working folder
func TestManifestLinks(t *testing.T) {
	dir := fresh(t, t.TempDir(), doc)
	must(t, os.Symlink("missing", filepath.Join(dir, "go.mod")))
	must(t, os.Mkdir(filepath.Join(dir, "Cargo.toml"), 0755))
	invoke(t, 0, "drift", dir)
	invoke(t, 0, "update", dir)
	must(t, os.Remove(filepath.Join(dir, "go.mod")))
	put(t, dir, "real.mod", "")
	must(t, os.Symlink("real.mod", filepath.Join(dir, "go.mod")))
	// A link to a regular file counts, so drift now checks the Go files.
	if out := invoke(t, 1, "drift", dir); !strings.Contains(out, "drift "+filepath.Join(dir, "gavel/development-guidelines.md")+"\n") {
		t.Fatal(out)
	}
}
