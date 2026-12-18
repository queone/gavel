package gavel

import (
	"path/filepath"
	"strings"
	"testing"
)

// An install by init writes each starter as its master, with the root
// folder's name in each name blank and the stack in the stack blank.
//
//gavel:serial it changes the working folder
func TestInitFillsBlanks(t *testing.T) {
	titles := map[string]string{"go": "Go", "rust": "Rust", "swift": "Swift", doc: ""}
	for _, stack := range stacks {
		dir := fresh(t, filepath.Join(t.TempDir(), "sample-app"), stack)
		blanks := 0
		for _, name := range initial(stack) {
			master, err := render(masters, source(stack, name), current(t))
			must(t, err)
			blanks += strings.Count(master, "<repository name>") + strings.Count(master, "<stack or platform>")
			want := strings.ReplaceAll(master, "<repository name>", "sample-app")
			if stack != doc {
				want = strings.ReplaceAll(want, "<stack or platform>", titles[stack])
			}
			if got := get(t, dir, strings.TrimPrefix(name, "starters/")); got != want {
				t.Errorf("%s %s:\n%s", stack, name, got)
			}
		}
		// A master with no blank would let the comparison pass with no fill.
		if want := map[bool]int{true: 2, false: 4}[stack == doc]; blanks != want {
			t.Errorf("%s: masters hold %d blanks, want %d", stack, blanks, want)
		}
		if stack != doc && !strings.Contains(get(t, dir, "arch.md"), "## Current Platform\n\n- "+titles[stack]+"\n") {
			t.Errorf("%s: arch.md does not name the stack under its heading", stack)
		}
	}
}

// An update in a new repository installs, and fills the blanks as init does.
func TestUpdateFillsBlanks(t *testing.T) {
	t.Parallel()
	dir := repo(t, filepath.Join(t.TempDir(), "sample-app"))
	putManifest(t, dir, "go")
	invoke(t, 0, "update", dir)
	if readme := get(t, dir, "README.md"); !strings.HasPrefix(readme, "# sample-app\n") {
		t.Errorf("README.md:\n%s", readme)
	}
	if arch := get(t, dir, "arch.md"); !strings.HasPrefix(arch, "# sample-app Architecture\n") ||
		!strings.Contains(arch, "## Current Platform\n\n- Go\n") {
		t.Errorf("arch.md:\n%s", arch)
	}
}

// A folder name that carries a blank stays out of the starters: the name
// blank is written as the master holds it, and the build then names it.
func TestBlankInFolderName(t *testing.T) {
	t.Parallel()
	dir := repo(t, filepath.Join(t.TempDir(), "pre-<repository name>-post"))
	putManifest(t, dir, "go")
	invoke(t, 0, "update", dir)
	if readme := get(t, dir, "README.md"); !strings.HasPrefix(readme, "# <repository name>\n") {
		t.Errorf("README.md:\n%s", readme)
	}
	if arch := get(t, dir, "arch.md"); !strings.Contains(arch, "\n- Go\n") {
		t.Errorf("arch.md keeps the stack blank:\n%s", arch)
	}
	for dir, want := range map[string]string{
		"/work/sample-app":                 "sample-app",
		"/work/My Project":                 "My Project",
		"/work/pre-<repository name>-post": "",
		"/work/a <stack or platform>":      "",
		"/work/two\nlines":                 "",
		"/work/two\rlines":                 "",
		"/":                                "",
		".":                                "",
		"":                                 "",
	} {
		if got := folderName(dir); got != want {
			t.Errorf("folderName(%q) = %q, want %q", dir, got, want)
		}
	}
}
