package gavel

import (
	"bytes"
	"encoding/json"
	"go/version"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// shippingVersion is the newest release in the index. The root identity can be
// older, since it moves only with the root's shared text.
func shippingVersion(t *testing.T) string {
	t.Helper()
	var releases map[string]json.RawMessage
	if err := json.Unmarshal(mustRead(t, "../../internal/gavel/releases/index.json"), &releases); err != nil {
		t.Fatal(err)
	}
	newest := newestTag(slices.Collect(maps.Keys(releases)))
	if newest == "" {
		t.Fatal("empty release index")
	}
	return newest
}

func newestTag(tags []string) string {
	newest := ""
	for _, tag := range tags {
		if newest == "" || version.Compare("go"+newest[1:], "go"+tag[1:]) < 0 {
			newest = tag
		}
	}
	return newest
}

func TestNewestTag(t *testing.T) {
	t.Parallel()
	if got := newestTag([]string{"v0.2.0", "v0.10.0", "v0.9.0"}); got != "v0.10.0" {
		t.Fatal(got)
	}
}

func checkProject(t *testing.T, dir string, cmd string, want int) {
	t.Helper()
	var output bytes.Buffer
	got := Run(shippingVersion(t), []string{cmd, dir}, &output, &output)
	if got != want {
		t.Fatalf("%s: got %d, want %d: %s", cmd, got, want, output.String())
	}
}

// Follow the file map of the move guide, in README.md at v0.71.0, by hand. Do
// not use init to construct the expected result.
func installGuides(t *testing.T, dir, stack string) {
	t.Helper()
	data := bytes.Replace(mustRead(t, canonPath("AGENTS.md")), []byte("vX.Y.Z"), []byte(shippingVersion(t)), 1)
	writeBuildFixture(t, filepath.Join(dir, "AGENTS.md"), append(data, []byte("\nkeep local\n")...), 0644)
	for _, name := range []string{"ac-template.md", "development-guidelines.md", "build-release.md"} {
		src := "gavel/" + name
		if stack != "go" && name != "ac-template.md" {
			src = "stacks/" + stack + "/" + src
		}
		content := mustRead(t, canonPath(src))
		if name != "ac-template.md" {
			content = append(content, []byte("\nkeep practices\n")...)
		}
		writeBuildFixture(t, filepath.Join(dir, "gavel", name), content, 0644)
	}
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), mustRead(t, canonPath("build.sh")), 0755)
}

func TestGovnaMove(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"go", "rust", "swift"} {
		t.Run(stack, func(t *testing.T) {
			// The update needs only the manifest that names the stack.
			dir := filepath.Join(t.TempDir(), "repo")
			manifest := map[string]string{"go": "go.mod", "rust": "Cargo.toml", "swift": "Package.swift"}[stack]
			writeBuildFixture(t, filepath.Join(dir, manifest), []byte(map[string]string{
				"go": "module example.com/widget\n\ngo 1.27.0\n", "rust": "[package]\nname = \"widget\"\nversion = \"0.1.0\"\n",
				"swift": "// swift-tools-version:5.9\n"}[stack]), 0o644)
			gitCommitAll(t, dir)
			child := filepath.Join(filepath.Dir(dir), "child")
			write := func(path, text string) { writeBuildFixture(t, filepath.Join(dir, path), []byte(text), 0644) }
			write("AGENTS.md", "Govna-only agreement\n## Project Rules\nkeep local\n")
			write("govna/development-guidelines.md", "old\n## Project Practices\nkeep practices\n")
			write("govna/"+migrationAC, migrationACText)
			write("govna/canon-baseline.txt", "obsolete")
			write("govna/children.txt", "govna-children-v1\n../child\n")
			write("README.md", "local starter")
			write("plan.md", migrationPlanHeader+oldMigrationIdeas)
			gitCommitAll(t, dir)
			before := gitState(t, dir)
			var out, stderr bytes.Buffer
			if got := Run(shippingVersion(t), []string{"update", dir}, &out, &stderr); got != 2 || out.Len() != 0 || stderr.String() != formerLine(dir) {
				t.Fatalf("update before the hand steps: %d %q %q", got, out.String(), stderr.String())
			}
			if gitState(t, dir) != before {
				t.Fatal("changed Govna project")
			}
			if err := os.Rename(filepath.Join(dir, "govna"), filepath.Join(dir, "gavel")); err != nil {
				t.Fatal(err)
			}
			installGuides(t, dir, stack)
			if err := os.Remove(filepath.Join(dir, "gavel/canon-baseline.txt")); err != nil {
				t.Fatal(err)
			}
			write("gavel/children.txt", "gavel-children-v1\n../child\n")
			applyMigrationExample(t, dir)
			writeBuildFixture(t, filepath.Join(dir, "gavel/children.md"), mustRead(t, canonPath("gavel/children.md")), 0644)
			writeBuildFixture(t, filepath.Join(child, "build.sh"), mustRead(t, filepath.Join(dir, "build.sh")), 0755)
			writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0644)
			gitCommitAll(t, child)
			for _, path := range []string{"govna", "gavel/canon-baseline.txt"} {
				if _, err := os.Lstat(filepath.Join(dir, path)); !os.IsNotExist(err) {
					t.Fatal(path)
				}
			}
			for path, want := range map[string]string{"AGENTS.md": "keep local", "gavel/development-guidelines.md": "keep practices", "README.md": "local starter"} {
				if !bytes.Contains(mustRead(t, filepath.Join(dir, path)), []byte(want)) {
					t.Fatal(path)
				}
			}
			before = gitState(t, dir)
			checkProject(t, dir, "drift", 0)
			checkProject(t, dir, "update", 0)
			if gitState(t, dir) != before {
				t.Fatal("expected no update")
			}
			checkMigratedPlan(t, dir)
			markdownBuild(t, dir)
		})
	}
}

func TestFormerChild(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	parent := filepath.Join(root, "parent")
	dir := filepath.Join(root, "child")
	installGuides(t, parent, "go")
	writeBuildFixture(t, filepath.Join(parent, "go.mod"), []byte("module example.com/parent\n"), 0644)
	list := filepath.Join(parent, "gavel/children.txt")
	guide := filepath.Join(parent, "gavel/children.md")
	writeBuildFixture(t, list, []byte("gavel-children-v1\n../child\n"), 0644)
	writeBuildFixture(t, guide, mustRead(t, canonPath("gavel/children.md")), 0644)
	gitCommitAll(t, parent)
	writeBuildFixture(t, filepath.Join(dir, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0644)
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), mustRead(t, canonPath("build.sh")), 0755)
	writeBuildFixture(t, filepath.Join(dir, "README.md"), []byte("existing starter"), 0644)
	gitCommitAll(t, dir)
	checkProject(t, parent, "drift", 0)
	for _, name := range []string{list, guide} {
		if err := os.Remove(name); err != nil {
			t.Fatal(err)
		}
	}
	notice := mustRead(t, canonPath("orphan/AGENTS.md"))
	if !bytes.Contains(notice, []byte("#former-children")) || !bytes.Contains(mustRead(t, "../../README.md"), []byte("## Former children\n")) {
		t.Fatal("missing adoption instructions")
	}
	writeBuildFixture(t, filepath.Join(dir, "AGENTS.md"), notice, 0644)
	checkProject(t, parent, "drift", 0)
	checkProject(t, parent, "update", 0)
	checkProject(t, dir, "drift", 1)
	checkProject(t, dir, "update", 2)
	if !bytes.Equal(mustRead(t, filepath.Join(dir, "AGENTS.md")), notice) {
		t.Fatal("overwrote former child notice")
	}
	installGuides(t, dir, "go")
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/child\n"), 0644)
	checkProject(t, dir, "drift", 0)
	checkProject(t, dir, "update", 0)
	if string(mustRead(t, filepath.Join(dir, "README.md"))) != "existing starter" {
		t.Fatal("replaced starter")
	}
}
