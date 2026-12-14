package gavel

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// docFiles maps each file that init installs in a DOC repository to its master.
var docFiles = map[string]string{
	contract:               "doc/AGENTS.md",
	docGuide:               "doc/gavel/editing-guidelines.md",
	"gavel/ac-template.md": "gavel/ac-template.md",
	script:                 "doc/build.sh",
	"README.md":            "doc/starters/README.md",
	"plan.md":              "doc/starters/plan.md",
	"CHANGELOG.md":         "doc/starters/CHANGELOG.md",
	".gitignore":           "doc/starters/.gitignore",
}

func TestDocInit(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "Doc project"), doc)
	for name, key := range docFiles {
		data := get(t, "../../canon", key)
		if name == contract {
			if !strings.Contains(data, "`gavel` vX.Y.Z owns ") {
				t.Fatal("DOC agreement lacks the ownership line")
			}
			data = strings.Replace(data, "vX.Y.Z", current(t), 1)
		}
		if get(t, dir, name) != data {
			t.Fatal(name)
		}
	}
	files := 0
	for path, entry := range snapshot(t, dir) {
		if !strings.HasPrefix(entry, "d") {
			files++
			if rel, err := filepath.Rel(dir, path); err != nil || docFiles[filepath.ToSlash(rel)] == "" {
				t.Fatal("unexpected file", path)
			}
		}
	}
	if files != len(docFiles) || !executable(t, dir) {
		t.Fatal("file count or execute bit", files)
	}
	if !strings.Contains("\n"+get(t, dir, ".gitignore"), "\n.env\n") {
		t.Fatal(".gitignore lacks .env")
	}
	clean := snapshot(t, dir)
	invoke(t, 0, "drift", dir)
	t.Chdir(dir)
	if out, err := exec.Command("./build.sh").CombinedOutput(); err != nil {
		t.Fatalf("check after init: %v\n%s", err, out)
	}
	invoke(t, 2, "init", doc)
	if out := invoke(t, 2, "init", "perl"); !strings.Contains(out, "init go, init rust, init swift or init doc") {
		t.Fatal(out)
	}
	unchanged(t, dir, clean)
}

func TestDocUpdate(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "Doc project"), doc)
	local := map[string]string{}
	for _, name := range docShared[:2] {
		local[name] = get(t, dir, name) + "\n- Keep this local text.\n"
		put(t, dir, name, local[name])
	}
	// A list of children is not read in a DOC repository.
	put(t, dir, registry, "not a child list\n")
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

	for _, name := range docShared[:2] {
		put(t, dir, name, "Unknown shared line.\n"+local[name])
		fixtureGit(t, dir, "commit", "-qam", "unknown shared text")
		before := snapshot(t, dir)
		if out := invoke(t, 1, "drift", dir); !strings.Contains(out, filepath.Join(dir, name)) {
			t.Fatal(out)
		}
		if out := invoke(t, 2, "update", dir); !strings.Contains(out, name) {
			t.Fatal(out)
		}
		unchanged(t, dir, before)
		put(t, dir, name, local[name])
		fixtureGit(t, dir, "commit", "-qam", "known shared text")
	}

	template := filepath.Join(dir, docShared[2])
	must(t, os.Remove(template))
	if out := invoke(t, 1, "drift", dir); !strings.Contains(out, template) {
		t.Fatal(out)
	}
}

// TestDocUpgrade models an earlier DOC release so both shared sections must change.
func TestDocUpgrade(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "Doc project"), doc)
	const prior = "v0.19.99"
	version := current(t)
	index := releases()
	index[prior] = maps.Clone(index[version])
	want := map[string]string{}
	for _, name := range []string{contract, docGuide} {
		data := get(t, dir, name)
		local := "\n- Local rule for " + name + ".\n"
		want[name] = data + local
		old := "Earlier shared text.\n" + strings.Replace(data, "`gavel` "+version+" owns ", "`gavel` "+prior+" owns ", 1)
		prefix, _, err := split(name, old)
		must(t, err)
		index[prior][source(doc, name)] = hash(prefix)
		put(t, dir, name, old+local)
	}
	baseline(t, dir)
	r := run{version: version, command: "update", index: index, out: os.Stdout, errOut: os.Stderr, seen: map[string]string{}}
	r.execute([]string{dir})
	if r.status != 0 {
		t.Fatal("DOC upgrade failed", r.status)
	}
	for name, data := range want {
		if get(t, dir, name) != data {
			t.Fatal("wrong shared or local text after upgrade", name)
		}
	}
}

func TestDocSelection(t *testing.T) {
	root := t.TempDir()
	dir := fresh(t, filepath.Join(root, "doc"), doc)
	baseline(t, dir)
	r := run{version: current(t), index: releases()}
	if stack, err := r.stack(dir); err != nil || stack != doc {
		t.Fatal(stack, err)
	}
	invoke(t, 0, "drift", dir)
	put(t, dir, script, get(t, dir, script)+"# local edit\n")
	if out := invoke(t, 2, "drift", dir); !strings.Contains(out, "cannot identify Go, Rust, Swift or DOC") {
		t.Fatal(out)
	}
	code := fresh(t, filepath.Join(root, "go"), "go")
	put(t, code, "go.mod", "")
	if stack, err := r.stack(code); err != nil || stack != "go" {
		t.Fatal(stack, err)
	}
}

// TestDocFirstRelease compares the first DOC release with the one before it.
// The version changes the agreement digests. The prep and release fixes
// also change every existing stack's script in the first DOC release.
func TestDocFirstRelease(t *testing.T) {
	const before = "v0.19.0"
	c, first := releases(), firstRelease[doc]
	if len(c[first]) == 0 || len(c[before]) == 0 {
		t.Fatal("missing index entries", first, before)
	}
	files := masters
	if current(t) != first {
		files = tagFiles(t, first)
	}
	want, err := fingerprints(files, first)
	must(t, err)
	if !maps.Equal(c[first], want) {
		t.Fatal("first DOC fingerprints differ from the masters")
	}
	for key, digest := range c[before] {
		next, ok := c[first][key]
		if !ok {
			t.Fatal("missing key", key)
		}
		switch key {
		case contract, contract + "#init", "stacks/go/build.sh", "stacks/rust/build.sh", "stacks/swift/build.sh":
			if next == digest {
				t.Fatal("still has the old digest", key)
			}
		default:
			if next != digest {
				t.Fatal("unexpected change", key)
			}
		}
	}
	added := 0
	for key := range c[first] {
		if _, ok := c[before][key]; !ok {
			if !strings.HasPrefix(key, "doc/") {
				t.Fatal("unexpected key", key)
			}
			added++
		}
	}
	if added != 9 {
		t.Fatal("DOC keys", added)
	}
	for tag, entry := range c {
		for key := range entry {
			if versionBefore(tag, first) && strings.HasPrefix(key, "doc/") {
				t.Fatal("DOC key in an earlier release", tag, key)
			}
		}
	}
}
