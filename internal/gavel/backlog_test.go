package gavel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// movedLine is the first line of the step that follows the backlog move.
const movedLine = "gavel moved `plan.md` to `backlog.md`"

func absent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s exists: %v", path, err)
	}
}

// TestBacklogInit installs backlog.md in a new code project, and no plan.md.
//
//gavel:serial it changes the working folder
func TestBacklogInit(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "app"), "go")
	if got := get(t, dir, "backlog.md"); !strings.HasPrefix(got, "# app Backlog\n") {
		t.Fatalf("unexpected backlog.md:\n%s", got)
	}
	absent(t, filepath.Join(dir, "plan.md"))
}

// TestBacklogInstallMoves covers init and an installing update in a root that
// still has plan.md: gavel moves it to backlog.md with the new title, writes no
// backlog starter, and prints the mentions step; both names stop the install.
//
//gavel:serial it changes the working folder
func TestBacklogInstallMoves(t *testing.T) {
	const plan, moved = "# app Plan\n\nLocal text.\n", "# app Backlog\n\nLocal text.\n"
	for _, command := range []string{"init", "update"} {
		t.Run(command, func(t *testing.T) {
			dir := repo(t, filepath.Join(t.TempDir(), "app"))
			putManifest(t, dir, "go")
			put(t, dir, "plan.md", plan)
			t.Chdir(dir)
			args := map[string][]string{"init": {"init", "go"}, "update": {"update", dir}}[command]
			out := invoke(t, 0, args...)
			if get(t, dir, "backlog.md") != moved || strings.Count(out, movedLine) != 1 {
				t.Fatalf("backlog.md is not the moved plan, or the step is missing:\n%s", out)
			}
			absent(t, filepath.Join(dir, "plan.md"))

			both := repo(t, filepath.Join(t.TempDir(), "app"))
			putManifest(t, both, "go")
			put(t, both, "plan.md", plan)
			put(t, both, "backlog.md", moved)
			t.Chdir(both)
			args = map[string][]string{"init": {"init", "go"}, "update": {"update", both}}[command]
			if out := invoke(t, 2, args...); !strings.Contains(out, "backlog.md already exists") {
				t.Fatalf("want the existing-file error:\n%s", out)
			}
		})
	}
}

// TestBacklogUpdateMoves moves an adopter's plan.md once, prints the mentions
// step in that run only, and stops without a change when both files exist.
//
//gavel:serial it changes the working folder
func TestBacklogUpdateMoves(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "app"), "go")
	backlog := get(t, dir, "backlog.md")
	must(t, os.Remove(filepath.Join(dir, "backlog.md")))
	plan := strings.Replace(backlog, "# app Backlog\n", "# app Plan\n", 1) + "\n- IE1: Keep this.\n"
	put(t, dir, "plan.md", plan)
	must(t, os.Chmod(filepath.Join(dir, "plan.md"), 0o600))
	if out := invoke(t, 0, "update", dir); out != printed(dir, backlogStep) {
		t.Fatalf("want the mentions step alone:\n%s", out)
	}
	if got := get(t, dir, "backlog.md"); got != backlog+"\n- IE1: Keep this.\n" {
		t.Fatalf("unexpected backlog.md:\n%s", got)
	}
	absent(t, filepath.Join(dir, "plan.md"))
	info, err := os.Stat(filepath.Join(dir, "backlog.md"))
	must(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("the move did not keep the mode: %v", info.Mode())
	}
	if out := invoke(t, 0, "update", dir); out != "" {
		t.Fatalf("a second update printed:\n%s", out)
	}
	put(t, dir, "plan.md", plan)
	if out := invoke(t, 2, "update", dir); !strings.Contains(out, "backlog.md and plan.md both exist") {
		t.Fatalf("want the both-names error:\n%s", out)
	}
	if get(t, dir, "plan.md") != plan || get(t, dir, "backlog.md") != backlog+"\n- IE1: Keep this.\n" {
		t.Fatal("the stopped update changed a file")
	}
}

// TestBacklogAdopterBuild runs an adopter whose backlog is still a committed
// plan.md through gavel update and then its Markdown build with a gavel built
// from this checkout: the build checks backlog.md.
//
//gavel:serial it changes the working folder
func TestBacklogAdopterBuild(t *testing.T) {
	dir := fresh(t, filepath.Join(t.TempDir(), "app"), "go")
	backlog := strings.Replace(get(t, dir, "backlog.md"), "Highest IE number used: 0", "Highest IE number used: 1", 1) +
		"\n- IE1: Keep this adopter idea.\n"
	must(t, os.Remove(filepath.Join(dir, "backlog.md")))
	put(t, dir, "plan.md", strings.Replace(backlog, "# app Backlog\n", "# app Plan\n", 1))
	gitCommitAll(t, dir)
	invoke(t, 0, "update", dir)
	absent(t, filepath.Join(dir, "plan.md"))
	if get(t, dir, "backlog.md") != backlog {
		t.Fatalf("unexpected backlog.md:\n%s", get(t, dir, "backlog.md"))
	}
	markdownBuild(t, dir)
}
