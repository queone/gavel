package buildtest

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSharedNames(t *testing.T) {
	const old = "govna"
	err := filepath.WalkDir("../canon", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(strings.ToLower(path), old) || !d.IsDir() && bytes.Contains(bytes.ToLower(mustRead(t, path)), []byte(old)) {
			t.Error("old name in master", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	previous := gitFixtureOutput(t, "..", "ls-tree", "-r", "--name-only", "v0.15.0", "canon", "govna")
	expected := map[string]bool{}
	for path := range strings.FieldsSeq(string(previous)) {
		if !strings.Contains(path, "govna/") {
			continue
		}
		renamed := strings.Replace(path, "govna/", "gavel/", 1)
		expected[renamed] = true
		if _, err := os.Stat("../" + renamed); err != nil {
			t.Error(err)
		}
	}
	// Only the migration release must have exactly the previous guide inventory.
	if shippingVersion(t) == "v0.16.0" {
		active := regexp.MustCompile(`^gavel/ac[0-9]+-.*[.]md$`)
		names := gitFixtureOutput(t, "..", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "canon", "gavel")
		for path := range strings.SplitSeq(string(names), "\x00") {
			if strings.Contains("/"+path, "/gavel/") && !active.MatchString(path) && !expected[path] {
				t.Error("extra guide", path)
			}
		}
	}
	for _, path := range []string{"gavel/ac-template.md", "gavel/build-release.md", "gavel/development-guidelines.md", "build.sh"} {
		master := path
		if path == "build.sh" {
			master = "stacks/go/build.sh"
		}
		if !bytes.Equal(mustRead(t, "../"+path), mustRead(t, canonPath(master))) {
			t.Error("different root copy", path)
		}
	}
	prefix := func(path string) string {
		before, _, ok := strings.Cut(string(mustRead(t, path)), "\n## Project Rules\n")
		if !ok {
			t.Fatal(path)
		}
		return before
	}
	if prefix("../AGENTS.md") != strings.Replace(prefix(canonPath("AGENTS.md")), "vX.Y.Z", shippingVersion(t), 1) {
		t.Fatal("different root contract")
	}
}

func TestCurrentNames(t *testing.T) {
	paths := gitFixtureOutput(t, "..", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	stale := regexp.MustCompile("(?i)govna/|govna_|govna-children|## govna files|govna child repository")
	for path := range strings.SplitSeq(string(paths), "\x00") {
		if path == "" || strings.HasPrefix(path, "trial/") || strings.HasPrefix(path, "gavel/ac") && path != "gavel/ac-template.md" || strings.HasSuffix(path, "_test.go") {
			continue
		}
		switch path {
		case "history.md", "CHANGELOG.md", "internal/gavel/releases/index.json", "internal/gavel/files.go":
			continue
		}
		b, err := os.ReadFile("../" + path)
		if os.IsNotExist(err) {
			continue
		} // An unstaged move still has its old index entry.
		if err != nil {
			t.Fatal(err)
		}
		if path == "README.md" {
			start := bytes.Index(b, []byte("## Updating an earlier gavel project"))
			end := bytes.Index(b, []byte("## Checking for drift"))
			if start < 0 || end <= start {
				t.Fatal("missing migration guides")
			}
			b = append(b[:start], b[end:]...)
		}
		if stale.MatchString(path) || stale.Match(b) {
			t.Error("stale project reference", path)
		}
	}
}

func TestTrialLinks(t *testing.T) {
	if _, err := os.Lstat("../next-steps.md"); !os.IsNotExist(err) {
		t.Fatal("old trial notes remain")
	}
	original := string(gitFixtureOutput(t, "..", "show", "v0.15.0:next-steps.md"))
	moved := "trial/next-steps.md"
	expected := strings.NewReplacer("](trial/)", "](./)", "](plan.md)", "](../plan.md)", "](history.md)", "](../history.md)").Replace(original)
	if expected != string(mustRead(t, "../"+moved)) {
		t.Fatal("trial notes changed beyond link corrections")
	}
	links := regexp.MustCompile(`\]\(([^)]+)\)`)
	slug := regexp.MustCompile("[^a-z0-9 -]")
	for _, path := range []string{moved, "trial/proof-checks.md", "README.md", "arch.md", "history.md", "plan.md"} {
		count := 0
		for _, m := range links.FindAllSubmatch(mustRead(t, "../"+path), -1) {
			target, anchor, _ := strings.Cut(string(m[1]), "#")
			if strings.Contains(target, "://") {
				continue
			}
			if strings.HasSuffix(target, "next-steps.md") {
				count++
			} else if path != moved && !strings.Contains(target, "gavel/") && anchor != "moving-from-govna" {
				continue
			}
			file := filepath.Join("..", filepath.Dir(path), target)
			if target == "" {
				file = "../" + path
			}
			if _, err := os.Stat(file); err != nil {
				t.Error(err)
				continue
			}
			if anchor == "" {
				continue
			}
			found := false
			for line := range strings.SplitSeq(string(mustRead(t, file)), "\n") {
				if !strings.HasPrefix(line, "#") {
					continue
				}
				heading := strings.ToLower(strings.TrimLeft(line, "# "))
				if strings.ReplaceAll(slug.ReplaceAllString(heading, ""), " ", "-") == anchor {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: unresolved %s", path, m[1])
			}
		}
		if path != moved && count == 0 {
			t.Error("missing trial link", path)
		}
	}
}

func TestActivePlanMove(t *testing.T) {
	f := newGoBuildFixture(t)
	const plan = "ac7-local.md"
	for _, name := range []string{"AGENTS.md", "govna/ac-template.md", "govna/build-release.md", "govna/development-guidelines.md", "build.sh"} {
		src := "canon/" + name
		mode := os.FileMode(0644)
		if name == "build.sh" {
			src = "canon/stacks/go/build.sh"
			mode = 0755
		}
		data := gitFixtureOutput(t, "..", "show", "v0.15.0:"+src)
		if name == "AGENTS.md" {
			data = bytes.Replace(data, []byte("vX.Y.Z"), []byte("v0.15.0"), 1)
		}
		writeBuildFixture(t, filepath.Join(f.dir, name), data, mode)
	}
	old := planHead(1) + "- IE1: → govna/" + plan + "\n"
	writeBuildFixture(t, filepath.Join(f.dir, "plan.md"), []byte(old), 0644)
	gitCommitAll(t, f.dir)
	writeBuildFixture(t, filepath.Join(f.dir, "govna", plan), []byte("# AC7 Local\n"), 0644)
	checkProject(t, f.dir, "update", 0)
	if string(mustRead(t, filepath.Join(f.dir, "plan.md"))) != old {
		t.Fatal("update edited the local plan")
	}
	if _, err := os.Lstat(filepath.Join(f.dir, "govna")); !os.IsNotExist(err) {
		t.Fatal("old plan directory remains")
	}
	fixed := strings.Replace(old, "govna/", "gavel/", 1)
	writeBuildFixture(t, filepath.Join(f.dir, "plan.md"), []byte(fixed), 0644)
	if _, err := os.Stat(filepath.Join(f.dir, "gavel", plan)); err != nil {
		t.Fatal(err)
	}
	if out, err := f.build(t, nil); err != nil {
		t.Fatalf("migrated build: %v %s", err, out)
	}
	f.assertNoArtifacts(t)
	status := string(gitFixtureOutput(t, f.dir, "status", "--porcelain", "--untracked-files=all"))
	if strings.Contains(status, ".gavel-") || strings.Contains(status, "gavel-go-build.") {
		t.Fatal(status)
	}
}
