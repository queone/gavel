package gavel

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The tests of update as the one command: its install in a new repository,
// and the steps it prints.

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

// installSteps are the steps that an install prints, in order.
var installSteps = []string{agreementStep, rulesStep}

// printed is what init and update print for one root: the heading and the
// numbered steps.
func printed(root string, items ...string) string {
	var s strings.Builder
	fmt.Fprintf(&s, "%s: finish by hand:\n", root)
	for i, item := range items {
		fmt.Fprintf(&s, "%d. %s\n", i+1, strings.ReplaceAll(item, "\n", "\n   "))
	}
	return s.String()
}

// printedRequest is the history step as update prints it under root.
func printedRequest(root string, number string) string {
	return root + ": finish by hand:\n" + number + ". " + strings.ReplaceAll(strings.TrimSpace(trimRequest), "\n", "\n   ") + "\n"
}

//gavel:serial it changes the working folder
func TestUpdateInstalls(t *testing.T) {
	for _, stack := range []string{"go", "rust", "swift"} {
		a := fresh(t, t.TempDir(), stack)
		b := repo(t, t.TempDir())
		putManifest(t, b, stack)
		if status, out, stderr := runOut(t, "update", b); status != 0 || stderr != "" ||
			out != printed(b, installSteps...) {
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
	for _, want := range []string{"for a Go project run gavel init go <module-path>;", "cargo init --lib --vcs none", "swift package init --type empty", "gavel init doc"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("missing %q in %q", want, stderr)
		}
	}
	unchanged(t, dir, before)
}

// TestInitSteps checks that init prints, for every stack, the heading and the
// steps that an installing update prints, and that a later update prints
// neither step.
//
//gavel:serial it changes the working folder
func TestInitSteps(t *testing.T) {
	for _, stack := range stacks {
		dir := repo(t, t.TempDir())
		putManifest(t, dir, stack)
		t.Chdir(dir)
		root, err := os.Getwd()
		must(t, err)
		if status, out, stderr := runOut(t, "init", stack); status != 0 || stderr != "" || out != printed(root, installSteps...) {
			t.Fatalf("%s: init: %d %q %q", stack, status, out, stderr)
		}
		if status, out, stderr := runOut(t, "update"); status != 0 || stderr != "" || out != "" {
			t.Fatalf("%s: update after init: %d %q %q", stack, status, out, stderr)
		}
	}
	// Init in a root with an older history.md also prints the request to trim
	// it, as an update that installs there does.
	old := repo(t, t.TempDir())
	put(t, old, "go.mod", "")
	put(t, old, "history.md", "Added:\n- A thing.\n")
	t.Chdir(old)
	root, err := os.Getwd()
	must(t, err)
	if status, out, stderr := runOut(t, "init", "go"); status != 0 || stderr != "" ||
		out != printed(root, append(slices.Clone(installSteps), trimRequest)...) {
		t.Fatalf("init beside an older history.md: %d %q %q", status, out, stderr)
	}
	// An update that installed prints no step in its next run either.
	dir := repo(t, t.TempDir())
	putManifest(t, dir, "go")
	if status, out, stderr := runOut(t, "update", dir); status != 0 || stderr != "" || out != printed(dir, installSteps...) {
		t.Fatalf("install: %d %q %q", status, out, stderr)
	}
	if status, out, stderr := runOut(t, "update", dir); status != 0 || stderr != "" || out != "" {
		t.Fatalf("second update: %d %q %q", status, out, stderr)
	}
}

// TestAgreementStep ties the first step of an install to the agreement that
// it names: the step quotes `AGENTS.md` and one heading, and each root
// agreement master holds that heading, so a renamed heading fails here.
func TestAgreementStep(t *testing.T) {
	t.Parallel()
	// The wording that a Plain check and the Director settled; a rewording
	// needs both again.
	const approved = "Read this root's `AGENTS.md` now, since a session loads it only at startup, and follow it here for " +
		"the rest of this session, including work already done here. Before you show the Director a plan (AC) " +
		"or a change, finish the review that `## Consultation` requires of it."
	if got := strings.ReplaceAll(agreementStep, "\n", " "); got != approved {
		t.Fatalf("the step reads:\n%s", got)
	}
	_, rest, found := strings.Cut(agreementStep, "`## ")
	heading, _, closed := strings.Cut(rest, "`")
	if !found || !closed || heading != "Consultation" || !strings.Contains(agreementStep, "`AGENTS.md`") {
		t.Fatalf("the step names the heading %q", heading)
	}
	for _, master := range []string{"AGENTS.md", "doc/AGENTS.md"} {
		if !strings.Contains(string(mustRead(t, canonPath(master))), "\n## "+heading+"\n") {
			t.Errorf("canon/%s has no heading %q", master, heading)
		}
	}
}

// toolPath sets PATH to a folder that holds git and, when script is not
// empty, a go that runs it. With no script, no go is found.
func toolPath(t *testing.T, git, script string) {
	t.Helper()
	bin := t.TempDir()
	must(t, os.Symlink(git, filepath.Join(bin, "git")))
	if script != "" {
		must(t, os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\n"+script+"\n"), 0755))
	}
	t.Setenv("PATH", bin)
}

// TestInitGoModule checks init go MODULE-PATH: with the real Go it creates
// go.mod and then writes what init go writes beside a go.mod. Each refusal
// gives its own reason and leaves the root as it was, since Go runs only
// after every check has passed.
//
//gavel:serial it changes the working folder and the environment
func TestInitGoModule(t *testing.T) {
	plain := relative(t, fresh(t, t.TempDir(), "go"))
	dir := repo(t, t.TempDir())
	t.Chdir(dir)
	root, err := os.Getwd()
	must(t, err)
	if status, out, stderr := runOut(t, "init", "go", "example.com/widget"); status != 0 || out != printed(root, installSteps...) || stderr != "" {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	got := relative(t, dir)
	if first, _, _ := strings.Cut(get(t, dir, "go.mod"), "\n"); first != "module example.com/widget" {
		t.Fatalf("go.mod opens with %q", first)
	}
	if len(got) != len(plain) {
		t.Fatalf("init wrote %d paths beside a go.mod, %d with a module path", len(plain), len(got))
	}
	for path, state := range plain {
		if path != "go.mod" && got[path] != state {
			t.Errorf("%s differs from init go's", path)
		}
	}

	git, err := exec.LookPath("git")
	must(t, err)
	// Go's own words for a path that it refuses, which init must pass on whole.
	refuse := exec.Command("go", "mod", "init", "a b")
	refuse.Dir = t.TempDir()
	refused, err := refuse.CombinedOutput()
	if err == nil || len(refused) == 0 {
		t.Fatalf("go mod init accepted a path with a space: %q", refused)
	}
	const module, usage = "example.com/widget", "expected init go [MODULE-PATH], init rust, init swift or init doc\n"
	link := func(dir string) { must(t, os.Symlink("missing", filepath.Join(dir, "go.mod"))) }
	for _, tc := range []struct {
		name  string
		setup func(dir string)
		args  []string
		want  string
	}{
		{"go.mod exists", func(dir string) { put(t, dir, "go.mod", "module example.com/mine\n") },
			[]string{"go", module}, "ROOT/go.mod already exists; run gavel init go with no module path\n"},
		{"go.mod is a folder", func(dir string) { must(t, os.Mkdir(filepath.Join(dir, "go.mod"), 0755)) },
			[]string{"go", module}, "ROOT: go.mod is not a regular file; remove it, then in that folder run gavel init go <module-path>\n"},
		{"go.mod is a dangling link", link,
			[]string{"go", module}, "ROOT: go.mod is not a regular file; remove it, then in that folder run gavel init go <module-path>\n"},
		{"another stack", func(dir string) { put(t, dir, "Cargo.toml", "") },
			[]string{"go", module}, "ROOT: found Cargo.toml, which names rust; run gavel init rust\n"},
		{"two other stacks", func(dir string) { put(t, dir, "Cargo.toml", ""); put(t, dir, "Package.swift", "") },
			[]string{"go", module}, "ROOT: found Cargo.toml and Package.swift; keep the manifest of one stack\n"},
		{"a destination exists", func(dir string) { put(t, dir, ".gitignore", "mine\n") },
			[]string{"go", module}, "ROOT/.gitignore already exists\n"},
		{"an agreement exists", func(dir string) { put(t, dir, contract, "mine\n") },
			[]string{"go", module}, "ROOT/AGENTS.md already exists\n"},
		{"an earlier guide folder", func(dir string) { must(t, os.Mkdir(filepath.Join(dir, "govna"), 0755)) },
			[]string{"go", module}, "ROOT/govna: gavel reads no govna folder; "},
		{"no Git root", func(dir string) { must(t, os.RemoveAll(filepath.Join(dir, ".git"))) },
			[]string{"go", module}, "ROOT: expected Git root\n"},
		{"empty path", func(string) {}, []string{"go", ""}, "invalid module path \"\"\n"},
		{"option as path", func(string) {}, []string{"go", "-modfile=x.mod"}, "invalid module path \"-modfile=x.mod\"\n"},
		{"Go refuses the path", func(string) {}, []string{"go", "a b"},
			"ROOT: go mod init a b: exit status 1\n" + strings.TrimRight(string(refused), "\n") + "\n"},
		// Rust, Swift and DOC take no second argument, and init creates no manifest for them.
		{"rust with an argument", func(string) {}, []string{"rust", "widget"}, usage},
		{"swift with an argument", func(string) {}, []string{"swift", "widget"}, usage},
		{"doc with an argument", func(string) {}, []string{"doc", "widget"}, usage},
		{"three arguments", func(string) {}, []string{"go", module, "more"}, usage},
		// The last two change PATH, which stays for the rest of the test.
		{"Go writes no go.mod", func(string) { toolPath(t, git, "exit 0") }, []string{"go", module},
			"ROOT: go mod init example.com/widget left no regular go.mod\n"},
		{"no go on PATH", func(string) { toolPath(t, git, "") }, []string{"go", module},
			"ROOT: gavel cannot create go.mod: exec: \"go\": executable file not found in $PATH\n"},
	} {
		dir := repo(t, t.TempDir())
		put(t, dir, "notes.txt", "keep")
		tc.setup(dir)
		before := snapshot(t, dir)
		t.Chdir(dir)
		wd, err := os.Getwd()
		must(t, err)
		status, out, stderr := runOut(t, append([]string{"init"}, tc.args...)...)
		if stderr = strings.ReplaceAll(stderr, wd, "ROOT"); status != 2 || out != "" || !strings.HasPrefix(stderr, tc.want) {
			t.Errorf("%s: %d %q %q", tc.name, status, out, stderr)
		}
		unchanged(t, dir, before)
	}

	// When Go leaves a second manifest, init names both and writes none of its own files.
	toolPath(t, git, ": > go.mod; : > Cargo.toml")
	dir = repo(t, t.TempDir())
	t.Chdir(dir)
	wd, err := os.Getwd()
	must(t, err)
	if status, out, stderr := runOut(t, "init", "go", module); status != 2 || out != "" ||
		stderr != wd+": found go.mod and Cargo.toml; keep the manifest of one stack\n" {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	if _, err := os.Lstat(filepath.Join(dir, contract)); err == nil {
		t.Fatal("init wrote the agreement after Go left two manifests")
	}
}

// TestRuleNamesHeading ties the agreement's rule on a request to run gavel
// update to the heading that update prints over its steps. Each AGENTS.md
// master quotes that heading in one rule under Approvals And Git, the rule
// that names the command, so a change to either one alone fails here.
func TestRuleNamesHeading(t *testing.T) {
	t.Parallel()
	root := repo(t, t.TempDir())
	putManifest(t, root, "go")
	status, out, stderr := runOut(t, "update", root)
	first, _, _ := strings.Cut(out, "\n")
	heading, prefixed := strings.CutPrefix(first, root+": ")
	heading, ended := strings.CutSuffix(heading, ":")
	if status != 0 || stderr != "" || !prefixed || !ended || heading == "" {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	for _, master := range []string{"AGENTS.md", "doc/AGENTS.md"} {
		_, section, _ := strings.Cut(string(mustRead(t, canonPath(master))), "\n## Approvals And Git\n")
		section, _, _ = strings.Cut(section, "\n## ")
		named := false
		for rule := range strings.SplitSeq(section, "\n- ") {
			named = named || strings.Contains(rule, "`gavel update`") && strings.Contains(rule, "under `"+heading+"`")
		}
		if !named {
			t.Errorf("canon/%s: no rule on gavel update names the heading %q that update prints", master, heading)
		}
	}
}

// A root with another agreement and no earlier folder gets the file's error
// alone, with no line about Govna.
func TestForeignAgreement(t *testing.T) {
	t.Parallel()
	dir := repo(t, t.TempDir())
	put(t, dir, "go.mod", "")
	put(t, dir, contract, "Another framework's rules.\n\n## Project Rules\n")
	before := snapshot(t, dir)
	status, out, stderr := runOut(t, "update", dir)
	if status != 2 || out != "" || strings.Contains(stderr, "Govna") ||
		!strings.Contains(stderr, filepath.Join(dir, contract)+": no matching released gavel file\n") {
		t.Fatalf("%d %q %q", status, out, stderr)
	}
	unchanged(t, dir, before)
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
		out != printed(newRoot, installSteps...) {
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
	first := printed(newRoot, installSteps...)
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
	want := printed(both, append(slices.Clone(installSteps), trimRequest)...)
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
