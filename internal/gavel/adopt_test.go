package gavel

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tests of update as the one command: its install in a new repository,
// its line for a project that may be on Govna, and the steps it prints.

func runOut(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, stderr bytes.Buffer
	status := Run(current(t), args, &out, &stderr)
	return status, out.String(), stderr.String()
}

// relative is snapshot with each path taken from root, so two roots compare.
func relative(t *testing.T, root string) map[string]string {
	t.Helper()
	result := map[string]string{}
	for path, state := range snapshot(t, root) {
		rel, err := filepath.Rel(root, path)
		must(t, err)
		result[rel] = state
	}
	return result
}

// printedRequest is the history step as update prints it under root.
func printedRequest(root string, number string) string {
	return root + ": finish by hand:\n" + number + ". " + strings.ReplaceAll(strings.TrimSpace(trimRequest), "\n", "\n   ") + "\n"
}

// earlier builds an unmarked gavel project in the earlier govna/ layout, with
// a local rule, from the v0.13.0 masters.
func earlier(t *testing.T, dir string) string {
	t.Helper()
	repo(t, dir)
	put(t, dir, "go.mod", "module example.org/project\n")
	old, prior := tagFiles(t, "v0.13.0"), layout(formerFolder)
	for _, name := range append([]string{script}, shared...) {
		b, err := fs.ReadFile(old, prior.path(source("go", name)))
		must(t, err)
		if name == contract {
			b = append(b, "- A local rule.\n"...)
		}
		put(t, dir, prior.path(name), string(b))
	}
	must(t, os.Chmod(filepath.Join(dir, script), 0755))
	return dir
}

//gavel:serial it changes the working folder
func TestUpdateInstalls(t *testing.T) {
	for _, stack := range []string{"go", "rust", "swift"} {
		a := fresh(t, t.TempDir(), stack)
		b := repo(t, t.TempDir())
		putManifest(t, b, stack)
		if status, out, stderr := runOut(t, "update", b); status != 0 || stderr != "" ||
			out != b+": finish by hand:\n1. "+rulesStep+"\n" {
			t.Fatalf("%s: %d %q %q", stack, status, out, stderr)
		}
		want, got := relative(t, a), relative(t, b)
		if len(want) != len(got) {
			t.Fatalf("%s: init wrote %d paths, update %d", stack, len(want), len(got))
		}
		for path, state := range want {
			if got[path] != state {
				t.Errorf("%s: %s differs from init's", stack, path)
			}
		}
		// A destination that exists refuses the install as it refuses init.
		refusal := func(command string) string {
			dir := repo(t, t.TempDir())
			putManifest(t, dir, stack)
			put(t, dir, "README.md", "mine")
			before := snapshot(t, dir)
			t.Chdir(dir)
			args := []string{"init", stack}
			if command == "update" {
				args = []string{"update"}
			}
			status, out, stderr := runOut(t, args...)
			if status != 2 || out != "" {
				t.Fatalf("%s %s: %d %q", stack, command, status, out)
			}
			unchanged(t, dir, before)
			wd, err := os.Getwd()
			must(t, err)
			return strings.ReplaceAll(stderr, wd, "ROOT")
		}
		if i, u := refusal("init"), refusal("update"); i != u || !strings.Contains(u, "ROOT/README.md already exists") {
			t.Fatalf("%s: init refused with %q, update with %q", stack, i, u)
		}
	}
	// With no manifest, update installs nothing and names each way forward.
	dir := repo(t, t.TempDir())
	put(t, dir, "notes.txt", "keep")
	before := snapshot(t, dir)
	status, out, stderr := runOut(t, "update", dir)
	if status != 2 || out != "" {
		t.Fatal(status, out)
	}
	for _, want := range []string{"go mod init <module-path>", "cargo init --lib --vcs none", "swift package init --type empty", "gavel init doc"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("missing %q in %q", want, stderr)
		}
	}
	unchanged(t, dir, before)
}

func TestMayBeGovna(t *testing.T) {
	t.Parallel()
	refused := func(dir, want string, hinted bool) string {
		t.Helper()
		before := snapshot(t, dir)
		status, out, stderr := runOut(t, "update", dir)
		hint := dir + ": this project may be on Govna; follow \"Moving from Govna\" in the README.md of gavel\n"
		count := 0
		if hinted {
			count = 1
		}
		if status != 2 || out != "" || !strings.Contains(stderr, want+"\n") || strings.Count(stderr, hint) != count || strings.Count(stderr, "may be on") != count {
			t.Fatalf("%s: %d %q %q", dir, status, out, stderr)
		}
		unchanged(t, dir, before)
		return stderr
	}
	// An agreement with no released text, in a root with a govna/ folder.
	dir := earlier(t, t.TempDir())
	put(t, dir, contract, "Another framework's rules.\n\n## Project Rules\n")
	refused(dir, filepath.Join(dir, contract)+": no matching released gavel file", true)
	put(t, dir, contract, "Another framework's rules.\n")
	refused(dir, filepath.Join(dir, contract)+": missing ## Project Rules", true)
	// No stack: no manifest and a build script that no release holds.
	dir = earlier(t, t.TempDir())
	must(t, os.Remove(filepath.Join(dir, "go.mod")))
	put(t, dir, script, "#!/bin/sh\n")
	refused(dir, "cannot identify Go, Rust, Swift or DOC", true)
	// With that folder and no agreement, init's layout refusal comes first,
	// with or without a manifest, and it gets no Govna line.
	for _, manifest := range []bool{true, false} {
		dir = earlier(t, t.TempDir())
		must(t, os.Remove(filepath.Join(dir, contract)))
		if !manifest {
			must(t, os.Remove(filepath.Join(dir, "go.mod")))
		}
		refused(dir, filepath.Join(dir, formerFolder)+": existing layout, migrate before installing", false)
	}
	// The same agreement without that folder gets today's error alone.
	dir = repo(t, t.TempDir())
	put(t, dir, "go.mod", "")
	put(t, dir, contract, "Another framework's rules.\n\n## Project Rules\n")
	refused(dir, "no matching released gavel file", false)
	// A released agreement with another bad shared file gets today's error
	// alone, and the earlier gavel project itself still updates.
	dir = earlier(t, t.TempDir())
	template := layout(formerFolder).path(shared[3])
	saved := get(t, dir, template)
	put(t, dir, template, saved+"?")
	if want := filepath.Join(dir, template) + ": no matching released gavel file"; refused(dir, want, false) != want+"\n" {
		t.Fatal("another error joined the bad file's")
	}
	put(t, dir, template, saved)
	baseline(t, dir)
	status, out, stderr := runOut(t, "update", dir)
	if status != 0 || out != "" || stderr != "" || !strings.HasSuffix(get(t, dir, contract), "## Project Rules\n- A local rule.\n") {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, formerFolder)); !os.IsNotExist(err) {
		t.Fatal("the earlier folder stayed")
	}
}

//gavel:serial it changes the working folder
func TestUpdateBatch(t *testing.T) {
	trio := func() (string, string, string) {
		root := t.TempDir()
		newRoot := repo(t, filepath.Join(root, "new"))
		put(t, newRoot, "go.mod", "")
		behind := fresh(t, filepath.Join(root, "behind"), "rust")
		must(t, os.Chmod(filepath.Join(behind, script), 0644))
		bad := fresh(t, filepath.Join(root, "bad"), "go")
		put(t, bad, shared[3], get(t, bad, shared[3])+"!")
		baseline(t, behind, bad)
		return newRoot, behind, bad
	}
	// An install and an update succeed in one run.
	newRoot, behind, _ := trio()
	if status, out, stderr := runOut(t, "update", newRoot, behind); status != 0 || stderr != "" ||
		out != newRoot+": finish by hand:\n1. "+rulesStep+"\n" {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	if info, err := os.Stat(filepath.Join(behind, script)); err != nil || info.Mode()&0111 == 0 {
		t.Fatal("the update did not restore the script's mode")
	}
	if get(t, newRoot, contract) != get(t, behind, contract) {
		t.Fatal("the install wrote another agreement")
	}
	// A root that fails its check stops both, wherever it stands.
	for position := range 3 {
		newRoot, behind, bad := trio()
		args := []string{"update", newRoot, behind}
		args = append(args[:1+position], append([]string{bad}, args[1+position:]...)...)
		before := snapshot(t, filepath.Dir(bad))
		status, out, stderr := runOut(t, args...)
		if status != 2 || out != "" || !strings.Contains(stderr, bad) {
			t.Fatalf("%v: %d %q %q", args, status, out, stderr)
		}
		unchanged(t, filepath.Dir(bad), before)
	}
}

//gavel:serial it changes the working folder
func TestHistoryStep(t *testing.T) {
	dir := fresh(t, t.TempDir(), "go")
	for _, tc := range []struct {
		history string
		due     bool
	}{
		{"# History\n\n## v0.2.0\n\nChanged:\n- A change.\n", true},
		{"# History\n\n## v0.2.0\n\nDecisions:\n- One.\n\nDeferred:\r\n- Later.\n", true},
		{"# History\n\n## v0.2.0\n\nDecisions:\n- Changed: the name.\n\nRisks:\n- Added:\tnone.\n", false},
	} {
		put(t, dir, "history.md", tc.history)
		want := ""
		if tc.due {
			want = printedRequest(dir, "1")
		}
		// Each run prints the step while the file holds the label.
		for range 2 {
			before := snapshot(t, dir)
			if status, out, stderr := runOut(t, "update", dir); status != 0 || stderr != "" || out != want {
				t.Fatalf("%q: %d %q %q", tc.history, status, out, stderr)
			}
			unchanged(t, dir, before)
		}
		// Drift prints no step.
		if out := invoke(t, 0, "drift", dir); strings.Contains(out, "by hand") {
			t.Fatal(out)
		}
	}
	// The file is the project's own, so one that is no regular file, or that
	// update cannot read, gets no step and no refusal.
	labels := filepath.Join(t.TempDir(), "labels.md")
	put(t, filepath.Dir(labels), "labels.md", "Changed:\n- A change.\n")
	for _, replace := range []func(path string) error{
		func(string) error { return nil },
		func(path string) error { return os.Symlink(labels, path) },
		func(path string) error { return os.Mkdir(path, 0755) },
		func(path string) error { return os.WriteFile(path, []byte("Changed:\n"), 0) },
	} {
		path := filepath.Join(dir, "history.md")
		must(t, os.RemoveAll(path))
		must(t, replace(path))
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && os.Geteuid() == 0 {
			continue
		}
		if status, out, stderr := runOut(t, "update", dir); status != 0 || out != "" || stderr != "" {
			t.Fatal(status, out, stderr)
		}
	}
	must(t, os.RemoveAll(filepath.Join(dir, "history.md")))
	// A DOC project has no history format, so it gets no step.
	docs := fresh(t, t.TempDir(), doc)
	put(t, docs, "history.md", "Changed:\n- A change.\n")
	if status, out, stderr := runOut(t, "update", docs); status != 0 || out != "" || stderr != "" {
		t.Fatal(status, out, stderr)
	}
}

//gavel:serial it changes the working folder
func TestStepsByRoot(t *testing.T) {
	root := t.TempDir()
	newRoot := repo(t, filepath.Join(root, "new"))
	put(t, newRoot, "Cargo.toml", "")
	old := fresh(t, filepath.Join(root, "old"), "go")
	put(t, old, "history.md", "Removed:\n- A thing.\n")
	for _, heading := range []string{"`## Project Rules`", "`## Project Practices`"} {
		if !strings.Contains(rulesStep, heading) {
			t.Fatal(heading)
		}
	}
	first := newRoot + ": finish by hand:\n1. " + rulesStep + "\n"
	if status, out, stderr := runOut(t, "update", newRoot, old); status != 0 || stderr != "" || out != first+printedRequest(old, "1") {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	// The rules step prints only in the run that installs.
	if status, out, stderr := runOut(t, "update", newRoot, old); status != 0 || stderr != "" || out != printedRequest(old, "1") {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	// A new root that holds an older history.md gets both steps, numbered.
	both := repo(t, filepath.Join(root, "both"))
	put(t, both, "go.mod", "")
	put(t, both, "history.md", "Added:\n- A thing.\n")
	want := both + ": finish by hand:\n1. " + rulesStep + "\n2. " + strings.ReplaceAll(strings.TrimSpace(trimRequest), "\n", "\n   ") + "\n"
	if status, out, stderr := runOut(t, "update", both); status != 0 || stderr != "" || out != want {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
}

// Each build since v0.35.0 runs bare gavel drift for its notice, and needs
// exit 1 and a drift line on stdout.
//
//gavel:serial it changes the working folder
func TestDriftProbe(t *testing.T) {
	dir := fresh(t, t.TempDir(), "go")
	must(t, os.Chmod(filepath.Join(dir, script), 0644))
	t.Chdir(dir)
	status, out, stderr := runOut(t, "drift")
	lines := strings.Split(out, "\n")
	if status != 1 || stderr != "" || len(lines) != 3 || lines[0] != "Checking against gavel "+Label(current(t)) ||
		!strings.HasPrefix(lines[1], "drift /") || !strings.HasSuffix(lines[1], "/"+script) || lines[2] != "" {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
}
