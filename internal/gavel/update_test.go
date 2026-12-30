package gavel

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fixtureGit operates only in temporary test repositories.
func fixtureGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func baseline(t *testing.T, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		fixtureGit(t, dir, "add", "-f", "--", ".")
		fixtureGit(t, dir, "commit", "-qm", "fixture")
	}
}

const olderTag = "v0.16.99"

// Make a marked release that differs only in the requested files.
func previous(t *testing.T, root, stack string, changes ...string) (string, string, catalog) {
	t.Helper()
	dir := fresh(t, filepath.Join(root, "parent"), stack)
	lib := repo(t, filepath.Join(root, "lib"))
	put(t, dir, registry, "gavel-children-v1\n../lib\n")
	put(t, dir, guide, get(t, "../../canon", guide))
	put(t, lib, contract, get(t, "../../canon", child))
	put(t, lib, script, get(t, dir, script))
	must(t, os.Chmod(filepath.Join(lib, script), 0755))
	data := strings.Replace(get(t, dir, contract), current(t), olderTag, 1)
	put(t, dir, contract, data+"local "+olderTag+"\n")
	c := releases()
	h, err := fingerprints(masters, olderTag)
	must(t, err)
	for _, name := range changes {
		repoDir, dest := dir, name
		if name == child {
			repoDir, dest = lib, contract
		}
		old := "earlier text\n" + get(t, repoDir, dest)
		put(t, repoDir, dest, old)
		if name == script {
			put(t, lib, script, old)
		}
		prefix, _, err := split(name, old)
		must(t, err)
		h[source(stack, name)] = hash(prefix)
	}
	c[olderTag] = h
	return dir, lib, c
}

func (c catalog) invoke(t *testing.T, want int, args ...string) string {
	t.Helper()
	var out, stderr bytes.Buffer
	r := run{version: current(t), index: c, command: args[0], out: &out, errOut: &stderr, seen: map[string]string{}}
	r.execute(args[1:])
	if r.status != want || (want == 2) != (stderr.Len() > 0) {
		t.Fatalf("%v want %d got %d %s %s", args, want, r.status, out.String(), stderr.String())
	}
	if args[0] == "drift" && !strings.Contains(out.String(), r.version) {
		t.Fatal(out.String())
	}
	return out.String() + stderr.String()
}

//gavel:serial it changes the working folder
func TestOlderIdentity(t *testing.T) {
	for _, stack := range []string{"go", "rust"} {
		root := t.TempDir()
		dir, lib, c := previous(t, root, stack)
		baseline(t, dir, lib)
		put(t, dir, contract, get(t, dir, contract)+"dirty local rules")
		before := snapshot(t, root)
		stamp := time.Unix(1000000000, 0)
		for path := range before {
			must(t, os.Chtimes(path, stamp, stamp))
		}
		c.invoke(t, 0, "drift", dir)
		c.invoke(t, 0, "update", dir)
		unchanged(t, root, before)
		for path := range before {
			info, err := os.Stat(path)
			must(t, err)
			if !info.ModTime().Equal(stamp) {
				t.Fatal("rewritten", path)
			}
		}
		must(t, os.Chmod(filepath.Join(lib, script), 0644))
		fixtureGit(t, lib, "commit", "-qam", "lost execute bit")
		c.invoke(t, 1, "drift", dir)
		c.invoke(t, 0, "update", dir)
		c.invoke(t, 0, "drift", dir)
		unchanged(t, root, before)
	}
}

//gavel:serial it changes the working folder
func TestRealChanges(t *testing.T) {
	for _, name := range []string{shared[1], script, child, contract, guide} {
		t.Run(name, func(t *testing.T) {
			dir, lib, c := previous(t, t.TempDir(), "go", name)
			baseline(t, dir, lib)
			other := fresh(t, t.TempDir(), "rust")
			const otherTag = "v0.16.98"
			h, err := fingerprints(masters, otherTag)
			must(t, err)
			c[otherTag] = h
			put(t, other, contract, strings.Replace(get(t, other, contract), current(t), otherTag, 1))
			before := snapshot(t, other)
			out := c.invoke(t, 1, "drift", dir)
			path := filepath.Join(dir, name)
			if name == child {
				path = filepath.Join(lib, contract)
			}
			if !strings.Contains(out, "drift "+path+"\n") {
				t.Fatal(out)
			}
			c.invoke(t, 0, "update", dir, other)
			unchanged(t, other, before)
			data := get(t, dir, contract)
			if !strings.Contains(data, current(t)+" owns") || !strings.HasSuffix(data, "local "+olderTag+"\n") {
				t.Fatal(name)
			}
			c.invoke(t, 0, "drift", dir, other)
		})
	}
}

// An older version token alone is clean, even when that release's text
// differed, since only the current render counts. A release before the
// first one gavel reads, and one newer than the binary, are drift and block
// the update.
//
//gavel:serial it changes the working folder
func TestOlderTokenAlone(t *testing.T) {
	root := t.TempDir()
	dir, lib, c := previous(t, root, "go")
	baseline(t, dir, lib)
	c[olderTag][guide] = hash("another release")
	c[olderTag][contract] = hash("another release")
	for _, tc := range []struct {
		tag          string
		drift, write int
	}{{olderTag, 0, 0}, {"v0.0.999", 1, 2}, {"v0.15.9", 1, 2}, {"v9.0.0", 1, 2}} {
		put(t, dir, contract, strings.Replace(get(t, "../../canon", contract), "vX.Y.Z", tc.tag, 1))
		fixtureGit(t, dir, "commit", "-qam", tc.tag)
		before := snapshot(t, root)
		c.invoke(t, tc.drift, "drift", dir)
		c.invoke(t, tc.write, "update", dir)
		unchanged(t, root, before)
	}
}

//gavel:serial it changes the working folder
func TestGitPreflight(t *testing.T) {
	for _, kind := range []string{"staged", "unstaged", "index-only", "guide", "child", "untracked", "ignored", "deleted", "conflict", "git-error"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			first := fresh(t, filepath.Join(root, "first"), "go")
			must(t, os.Chmod(filepath.Join(first, script), 0644))
			dir, lib, c := previous(t, root, "go", script)
			if kind == "guide" {
				data := "older\n" + get(t, dir, shared[1])
				put(t, dir, shared[1], data)
				prefix, _, err := split(shared[1], data)
				must(t, err)
				c[olderTag][shared[1]] = hash(prefix)
			}
			baseline(t, first, dir, lib)
			target, name := dir, contract
			clean := get(t, dir, contract)
			switch kind {
			case "staged", "unstaged", "index-only":
				put(t, dir, name, clean+"edit")
				if kind != "unstaged" {
					fixtureGit(t, dir, "add", name)
				}
				if kind == "index-only" {
					put(t, dir, name, clean)
				}
			case "guide":
				name = shared[1]
				put(t, dir, name, get(t, dir, name)+"local practice")
			case "child":
				target, name = lib, script
				fixtureGit(t, lib, "config", "core.fileMode", "true")
				must(t, os.Chmod(filepath.Join(lib, name), 0644))
			case "untracked", "ignored", "deleted":
				fixtureGit(t, dir, "rm", "--cached", "-q", name)
				if kind != "deleted" {
					fixtureGit(t, dir, "commit", "-qm", "untrack")
				}
				if kind == "ignored" {
					put(t, dir, ".git/info/exclude", name+"\n")
				}
			case "conflict":
				blob := fixtureGit(t, dir, "rev-parse", "HEAD:"+name)
				cmd := exec.Command("git", "-C", dir, "update-index", "--index-info")
				cmd.Stdin = strings.NewReader(fmt.Sprintf("0 %s\t%s\n100644 %s 2\t%s\n100644 %s 3\t%s\n", strings.Repeat("0", len(blob)), name, blob, name, blob, name))
				must(t, cmd.Run())
			case "git-error":
				real, err := exec.LookPath("git")
				must(t, err)
				bin := t.TempDir()
				put(t, bin, "git", "#!/bin/sh\ncase \" $* \" in *' status '*) exit 1;; esac\nexec \""+real+"\" \"$@\"\n")
				must(t, os.Chmod(filepath.Join(bin, "git"), 0755))
				t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
				name = script
				target = first
			}
			before := snapshot(t, root)
			indexes := map[string]string{}
			for _, repo := range []string{first, dir, lib} {
				indexes[repo] = get(t, repo, ".git/index")
			}
			out := c.invoke(t, 2, "update", first, dir)
			if !strings.Contains(out, filepath.Join(target, name)) {
				t.Fatal(out)
			}
			unchanged(t, root, before)
			for repo, old := range indexes {
				if get(t, repo, ".git/index") != old {
					t.Fatal("index changed", repo)
				}
			}
		})
	}
}

//gavel:serial it changes the working folder
func TestOutsideWriteSet(t *testing.T) {
	dir, lib, c := previous(t, t.TempDir(), "go", script)
	baseline(t, dir, lib)
	put(t, dir, shared[1], get(t, dir, shared[1])+"edited local practice")
	fixtureGit(t, dir, "add", shared[1])
	put(t, dir, "README.md", "unrelated")
	index := get(t, dir, ".git/index")
	c.invoke(t, 0, "update", dir)
	if get(t, dir, ".git/index") != index || !strings.HasSuffix(get(t, dir, shared[1]), "edited local practice") || get(t, dir, "README.md") != "unrelated" {
		t.Fatal("lost edits")
	}
	c.invoke(t, 0, "drift", dir)
}

//gavel:serial it changes the environment and the working folder
func TestUpdateSelectionWithChildren(t *testing.T) {
	v := current(t)
	t.Setenv("XDG_CONFIG_HOME", "relative")
	first, firstChild, c := previous(t, t.TempDir(), "go", script)
	second, secondChild, _ := previous(t, t.TempDir(), "go", script)
	third, thirdChild, _ := previous(t, t.TempDir(), "go", script)
	other, otherChild, _ := previous(t, t.TempDir(), "go", script)
	baseline(t, first, firstChild, second, secondChild, third, thirdChild, other, otherChild)
	untouched := snapshot(t, filepath.Dir(other))
	secondBefore := snapshot(t, filepath.Dir(second))
	thirdBefore := snapshot(t, filepath.Dir(third))
	expected := get(t, "../../canon", script)
	t.Chdir(first)
	update := func(paths ...string) {
		t.Helper()
		var out bytes.Buffer
		r := run{version: v, index: c, command: "update", out: &out, errOut: &out, seen: map[string]string{}}
		r.execute(paths)
		if r.status != 0 {
			t.Fatal(out.String())
		}
	}
	update()
	unchanged(t, filepath.Dir(second), secondBefore)
	unchanged(t, filepath.Dir(third), thirdBefore)
	firstAfter := snapshot(t, filepath.Dir(first))
	update(second, third)
	unchanged(t, filepath.Dir(first), firstAfter)
	unchanged(t, filepath.Dir(other), untouched)
	for _, dir := range []string{first, firstChild, second, secondChild, third, thirdChild} {
		if get(t, dir, script) != expected {
			t.Fatal("missed", dir)
		}
	}
}

//gavel:serial it changes the working folder
func TestGitFileMode(t *testing.T) {
	dir, lib, c := previous(t, t.TempDir(), "go")
	baseline(t, dir, lib)
	fixtureGit(t, dir, "config", "core.fileMode", "false")
	must(t, os.Chmod(filepath.Join(dir, script), 0644))
	c.invoke(t, 1, "drift", dir)
	c.invoke(t, 0, "update", dir)
	c.invoke(t, 0, "drift", dir)
	if installedVersion(get(t, dir, contract)) != olderTag {
		t.Fatal("mode-only repair changed identity")
	}
}

// gavel owns the text above each boundary, so update replaces an edit there,
// in a parent and its child, even when no release ever held that text, and
// keeps the text below.
//
//gavel:serial it changes the working folder
func TestEditedOwnedText(t *testing.T) {
	root := t.TempDir()
	dir, lib, _ := previous(t, root, "go")
	files := []struct{ dir, name string }{{dir, contract}, {dir, shared[1]}, {dir, script}, {lib, contract}, {lib, script}}
	want := map[string]string{}
	for _, f := range files {
		path := filepath.Join(f.dir, f.name)
		data := get(t, f.dir, f.name)
		want[path] = strings.Replace(data, "`gavel` "+olderTag+" owns ", "`gavel` "+current(t)+" owns ", 1)
		put(t, f.dir, f.name, "Edited line.\n"+data)
	}
	baseline(t, dir, lib)
	invoke(t, 1, "drift", dir)
	invoke(t, 0, "update", dir)
	for path, data := range want {
		if get(t, filepath.Dir(path), filepath.Base(path)) != data {
			t.Fatal("edit not replaced, or local text lost:", path)
		}
	}
	if !strings.HasSuffix(want[filepath.Join(dir, contract)], "local "+olderTag+"\n") {
		t.Fatal("the fixture holds no local text")
	}
	invoke(t, 0, "drift", dir)
}
