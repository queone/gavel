package build

import (
	"strings"
	"testing"
)

// TestBacklogNames checks the backlog under its new name and its former one:
// the layout step names the file it read, both names fail, and the
// bare-identifier and starter checks cover either name.
func TestBacklogNames(t *testing.T) {
	t.Parallel()
	const both = "    backlog.md and plan.md both exist; merge all of plan.md into backlog.md, keeping every section and the higher Highest IE number used, then remove plan.md\n"
	const child = "# AGENTS.md\n\nThis repository is a gavel child repository.\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		code  int
		want  []string // each must appear in stdout and stderr together
		never []string
	}{
		{"backlog clean", map[string]string{"backlog.md": planHead + "- IE3: One.\n"}, 0,
			[]string{"==> Check backlog.md layout\n    backlog.md IE items sit under ### Deferred or ### Open.\n"}, nil},
		{"backlog finding", map[string]string{"backlog.md": planHead + "- IE1: See →\n"}, 1,
			[]string{"==> Check backlog.md layout\n", "    backlog.md:11: line ends with →", "backlog.md check found"}, []string{"plan.md"}},
		{"plan only", map[string]string{"plan.md": planHead + "- IE1: See →\n"}, 1,
			[]string{"==> Check plan.md layout\n", "    plan.md:11: line ends with →", "plan.md check found"}, nil},
		{"neither", nil, 0, []string{"==> Check backlog.md layout\n    No backlog.md; nothing to check.\n"}, nil},
		{"both", map[string]string{"backlog.md": planHead, "plan.md": planHead}, 1,
			[]string{"==> Check backlog.md layout\n" + both, "backlog.md check found 1 issue(s)"}, nil},
		{"scan backlog", map[string]string{"backlog.md": planHead + "- IE3: See AC3.\n"}, 1,
			[]string{scanFinding("backlog.md", 11, "AC3"), "IE also in backlog.md"}, []string{"identifier IE3"}},
		{"scan plan", map[string]string{"plan.md": planHead + "- IE3: See AC3.\n"}, 1,
			[]string{scanFinding("plan.md", 11, "AC3"), "IE also in plan.md"}, []string{"identifier IE3"}},
		{"child backlog", map[string]string{"AGENTS.md": child, "backlog.md": planHead + "- IE3: One.\n"}, 1,
			[]string{scanFinding("backlog.md", 11, "IE3"), "a child repository allows them nowhere"}, nil},
		{"child plan", map[string]string{"AGENTS.md": child, "plan.md": planHead + "- IE3: One.\n"}, 1,
			[]string{scanFinding("plan.md", 11, "IE3"), "a child repository allows them nowhere"}, nil},
		{"starter blank", map[string]string{"backlog.md": strings.Replace(planHead, "# Plan", "# <repository name> Backlog", 1)}, 1,
			[]string{"    backlog.md:1: starter placeholder <repository name>"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := scanRepo(t, tc.files)
			out, errOut, code := scanRun(dir, fixtureEnv())
			all := out + errOut
			if code != tc.code {
				t.Fatalf("exit %d, want %d:\n%s", code, tc.code, all)
			}
			for _, want := range tc.want {
				if !strings.Contains(all, want) {
					t.Errorf("missing %q:\n%s", want, all)
				}
			}
			for _, never := range tc.never {
				if strings.Contains(all, never) {
					t.Errorf("unexpected %q:\n%s", never, all)
				}
			}
		})
	}
}

// TestBacklogHead checks the guard on the highest IE number across the
// rename: the commit that renames the file still holds plan.md at HEAD, and
// the next one holds backlog.md.
func TestBacklogHead(t *testing.T) {
	t.Parallel()
	const items = "- IE1: One.\n\n- IE2: Two.\n"
	dir := scanRepo(t, map[string]string{"plan.md": numberedPlan(3) + "- IE1: One.\n"})
	git(t, dir, "rm", "-q", "plan.md")
	writeFiles(t, dir, map[string]string{"backlog.md": numberedPlan(2) + items})
	out, errOut, code := scanRun(dir, fixtureEnv())
	for _, want := range []string{"backlog.md:7: Highest IE number used dropped from 3 to 2",
		"backlog.md:15: IE2 is a new item, but the committed Highest IE number used is 3", "backlog.md check found 2 issue(s)"} {
		if code != 1 || !strings.Contains(out+errOut, want) {
			t.Errorf("exit %d, missing %q:\n%s%s", code, want, out, errOut)
		}
	}
	writeFiles(t, dir, map[string]string{"backlog.md": numberedPlan(3) + items})
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "rename")
	writeFiles(t, dir, map[string]string{"backlog.md": numberedPlan(2) + items})
	out, errOut, code = scanRun(dir, fixtureEnv())
	if code != 1 || !strings.Contains(out, "backlog.md:7: Highest IE number used dropped from 3 to 2") {
		t.Errorf("exit %d, want the dropped-number finding:\n%s%s", code, out, errOut)
	}
}
