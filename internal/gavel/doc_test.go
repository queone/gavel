package gavel

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/queone/gavel/internal/build"
)

// docFiles maps each file that init installs in a DOC repository to its master.
var docFiles = map[string]string{
	contract:               "doc/AGENTS.md",
	docGuide:               "doc/gavel/editing-guidelines.md",
	"gavel/ac-template.md": "gavel/ac-template.md",
	script:                 script,
	"README.md":            "doc/starters/README.md",
	"plan.md":              "doc/starters/plan.md",
	"CHANGELOG.md":         "doc/starters/CHANGELOG.md",
	".gitignore":           "doc/starters/.gitignore",
}

//gavel:serial it changes the working folder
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
	const wantPlan = `# <repository name> Plan

## Content Direction

Describe the content direction and editorial goals.

## Ideas To Explore

Highest IE number used: 0

### Deferred

### Open
`
	if got := get(t, dir, "plan.md"); got != wantPlan {
		t.Fatalf("unexpected installed plan.md:\n%s", got)
	}
	clean := snapshot(t, dir)
	invoke(t, 0, "drift", dir)
	t.Chdir(dir)
	// The DOC build, which gavel runs, checks identifiers and plan.md.
	checks := func() (string, error) {
		var out bytes.Buffer
		if code := build.Main("v1.0.0", []string{"v1.0.0"}, &out, &out); code != 0 {
			return out.String(), fmt.Errorf("exit %d", code)
		}
		return out.String(), nil
	}
	// The starters hold a blank for the project's name, which the build refuses
	// until the project fills it.
	out, err := checks()
	for _, finding := range []string{"README.md:1: starter placeholder <repository name>", "plan.md:1: starter placeholder <repository name>"} {
		if err == nil || !strings.Contains(out, finding) {
			t.Fatalf("check after init, want %q: %v\n%s", finding, err, out)
		}
	}
	invoke(t, 2, "init", doc)
	if out := invoke(t, 2, "init", "perl"); !strings.Contains(out, "init go [MODULE-PATH], init rust, init swift or init doc") {
		t.Fatal(out)
	}
	unchanged(t, dir, clean)
	for _, name := range []string{"README.md", "plan.md"} {
		put(t, dir, name, strings.Replace(get(t, dir, name), "<repository name>", "Doc project", 1))
	}
	if out, err := checks(); err != nil {
		t.Fatalf("check with the names filled: %v\n%s", err, out)
	}

	put(t, dir, "plan.md", wantPlan+"\n- IE1: Add an index.\n")
	out, err = checks()
	if err == nil || !strings.Contains(out, "IE1 is above Highest IE number used: 0") {
		t.Fatalf("expected above-counter failure: %v\n%s", err, out)
	}
}

//gavel:serial it changes the working folder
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
//
//gavel:serial it changes the working folder
func TestDocUpgrade(t *testing.T) {
	const tag = "v0.29.0"
	oldPlan, err := fs.ReadFile(tagFiles(t, tag), docFiles["plan.md"])
	must(t, err)
	starterHash := releases()[tag][docFiles["plan.md"]]
	if hash(string(oldPlan)) != starterHash || !strings.Contains(string(oldPlan), "never reuse a number.") {
		t.Fatal("expected the tagged starter with its original numbering guidance")
	}
	localPlan := strings.Replace(string(oldPlan), "Describe the content direction and editorial goals.", "Document the public archives.", 1)
	localPlan = strings.Replace(localPlan, "Highest IE number used: 0", "Highest IE number used: 2", 1)
	localPlan += "\n- IE1: Describe the collection.\n\n- IE2: Add an index.\n"
	if !strings.Contains(localPlan, "Document the public archives.") || !strings.Contains(localPlan, "Highest IE number used: 2") {
		t.Fatal("fixture failed to customize the content direction or raise the idea counter")
	}

	for _, tc := range []struct{ name, plan string }{
		{"original", string(oldPlan)},
		{"customized", localPlan},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testDocUpgrade(t, tc.plan, starterHash)
		})
	}
}

func testDocUpgrade(t *testing.T, plan, starterHash string) {
	t.Helper()
	dir := fresh(t, filepath.Join(t.TempDir(), "Doc project"), doc)
	const prior = "v0.29.99" // Model an earlier DOC release that needs both shared sections updated.
	version := current(t)
	index := releases()
	index[prior] = maps.Clone(index[version])
	index[prior][docFiles["plan.md"]] = starterHash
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
	put(t, dir, "plan.md", plan)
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
	if got := get(t, dir, "plan.md"); got != plan {
		t.Fatalf("upgrade changed plan.md:\n%s", got)
	}
	invoke(t, 0, "drift", dir)
}

//gavel:serial it changes the working folder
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
	t.Parallel()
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
