package buildtest

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// docFixture commits a documentation repository made from the DOC masters.
func docFixture(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "doc project")
	for name, master := range map[string]string{
		"AGENTS.md":                   "doc/AGENTS.md",
		"README.md":                   "doc/starters/README.md",
		"backlog.md":                  "doc/starters/backlog.md",
		"CHANGELOG.md":                "doc/starters/CHANGELOG.md",
		".gitignore":                  "doc/starters/.gitignore",
		"gavel/editing-guidelines.md": "doc/gavel/editing-guidelines.md",
		"gavel/ac-template.md":        "gavel/ac-template.md",
	} {
		// A project fills the name in its starters; the build refuses the blank.
		text := bytes.ReplaceAll(mustRead(t, canonPath(master)), []byte("<repository name>"), []byte("Doc project"))
		writeBuildFixture(t, filepath.Join(dir, name), text, 0o644)
	}
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	gitCommitAll(t, dir)
	return dir
}

func docRun(t *testing.T, dir string, pass bool, args ...string) string {
	t.Helper()
	out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
	if (err == nil) != pass {
		t.Fatalf("build.sh %q: %v\n%s", args, err, out)
	}
	return out
}

// TestDocCheck runs one DOC build and prep help end to end through the
// launcher; their cases are unit tests in internal/build.
func TestDocCheck(t *testing.T) {
	t.Parallel()
	dir := docFixture(t)
	before := pathSnapshot(t, dir)
	out := docRun(t, dir, true)
	if !strings.Contains(out, "No bare AC, AT, or IE identifiers found.") || !strings.Contains(out, "backlog.md IE items sit") {
		t.Fatal(out)
	}
	for _, flag := range []string{"-h", "-?", "--help"} {
		if !strings.Contains(docRun(t, dir, true, "prep", flag), "--dry-run, -n") || docRun(t, dir, true, "prep") != docRun(t, dir, true, "prep", flag) {
			t.Fatal("prep help", flag)
		}
	}
	if before != pathSnapshot(t, dir) {
		t.Fatal("the build or prep help changed the repository")
	}
}

// pathSnapshot reads every path under root, except the root-relative paths in
// skip, with its type, mode, link target, and content hash; no timestamps.
func pathSnapshot(t *testing.T, root string, skip ...string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if slices.Contains(skip, rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s %s", rel, info.Mode())
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, " -> %s", target)
		case info.Mode().IsRegular():
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, " %x", sha256.Sum256(content))
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
