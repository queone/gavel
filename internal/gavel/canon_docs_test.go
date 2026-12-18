package gavel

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
	t.Parallel()
	const old = "govna"
	err := filepath.WalkDir("../../canon", func(path string, d fs.DirEntry, err error) error {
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
	for _, path := range []string{"gavel/ac-template.md", "gavel/build-release.md", "gavel/development-guidelines.md", "build.sh"} {
		master := path
		if path == "build.sh" {
			master = "build.sh"
		}
		if !bytes.Equal(mustRead(t, "../../"+path), mustRead(t, canonPath(master))) {
			t.Error("different root copy", path)
		}
	}
	// The root follows the adopter policy: an older identity is clean until its shared text changes.
	checkProject(t, "../..", "drift", 0)
}

func TestCurrentNames(t *testing.T) {
	t.Parallel()
	paths := gitFixtureOutput(t, "../..", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	stale := regexp.MustCompile("(?i)govna/|govna_|govna-children|## govna files|govna child repository")
	for path := range strings.SplitSeq(string(paths), "\x00") {
		if path == "" || strings.HasPrefix(path, "gavel/ac") && path != "gavel/ac-template.md" || strings.HasSuffix(path, "_test.go") {
			continue
		}
		switch path {
		case "history.md", "CHANGELOG.md", "internal/gavel/releases/index.json", "internal/gavel/files.go":
			continue
		}
		b, err := os.ReadFile("../../" + path)
		if os.IsNotExist(err) {
			continue
		} // An unstaged move still has its old index entry.
		if err != nil {
			t.Fatal(err)
		}
		if path == "README.md" {
			start := bytes.Index(b, []byte("## Moving from Govna"))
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

func TestJobMap(t *testing.T) {
	t.Parallel()
	doc := string(mustRead(t, "../../arch.md"))
	// Pin the two independent groupings. Only the first job in an original
	// group carries the group name. The current rows use inclusive ranges.
	original := `G1 01 03 05 09 10 12
G1b 11 13
G2 02 07 08 30
G3 04
G4 25 27 28 29
G5 26 49
G6a 14 15 16 17 18
G6b 19 20 21 22 23
G7 24 33 40 42
G8 31 32
G9 35
G10a 37 38 39 41
G10b 43 44
G11 45 47
G12 48
G13 50 51 52 57
G14a 34 53 54 58 60
G14b 55 56
G14c 36 59
G15a 06 46 61
G15b 62
G16a 63
G16b 64`
	current := `Who decides, and which rules govern | 01 03 05 09 10 12
Sub-agents and reviews | 11 13
Writing and keeping the rules | 02 07 08 30
Plain reports | 04
Direct change or AC, approval and scope | 14-23
Checks, review and the report | 25-29 49
Tests and docs in the same pass | 24 33 40 42
Ideas and plan numbers | 31 32 35
Data, errors, dependencies and code practice | 37-39 41 43 44
Utility help and versions | 45-47
DOC links and editing | 48
Stack builds and installs | 50-52 57
Release | 34 36 53-56 58-60
Canon copies and their updates | 06 61 62
Parents and children | 63 64`
	table := func(header string) [][3]string {
		t.Helper()
		_, body, ok := strings.Cut(doc, header+"\n|---|---|---|\n")
		if !ok {
			t.Fatalf("arch.md: missing table %q", header)
		}
		body, _, _ = strings.Cut(body, "\n\n")
		var rows [][3]string
		for line := range strings.SplitSeq(body, "\n") {
			fields := strings.Split(line, "|")
			if len(fields) != 5 || fields[0] != "" || fields[4] != "" {
				t.Fatalf("arch.md: malformed row %q", line)
			}
			row := [3]string{strings.TrimSpace(fields[1]), strings.TrimSpace(fields[2]), strings.TrimSpace(fields[3])}
			if row[2] == "" {
				t.Errorf("arch.md: missing definition or owner for %s", row[1])
			}
			rows = append(rows, row)
		}
		return rows
	}

	var groups []string
	for _, row := range table("| Original group | ID | Job |") {
		if row[0] != "" {
			code, name, _ := strings.Cut(row[0], " ")
			if strings.TrimSpace(name) == "" {
				t.Errorf("arch.md: unnamed group %s", code)
			}
			groups = append(groups, code)
		}
		if len(groups) == 0 || len(row[1]) != 2 {
			t.Fatalf("arch.md: missing group or invalid job ID %q", row[1])
		}
		groups[len(groups)-1] += " " + row[1]
	}
	if strings.Join(groups, "\n") != original {
		t.Errorf("arch.md: changed original job groups: %v", groups)
	}

	var mapping []string
	for _, row := range table("| Job group | Jobs | Carried by |") {
		mapping = append(mapping, row[0]+" | "+row[1])
		switch row[1] {
		case "01 03 05 09 10 12", "37-39 41 43 44":
			omission := "omitted 12 because "
			if strings.HasPrefix(row[1], "37-39") {
				omission = "omitted 37 and 39 because "
			}
			if _, reason, _ := strings.Cut(row[2], omission); strings.TrimSpace(reason) == "" {
				t.Errorf("arch.md: missing reason for omission in %s", row[0])
			}
		case "45-47":
			if !strings.Contains(row[2], "every code project (46)") {
				t.Error("arch.md: missing coverage of job 46")
			}
		}
	}
	if strings.Join(mapping, "\n") != current {
		t.Errorf("arch.md: changed current job mapping: %v", mapping)
	}
}

func TestDocumentationLinks(t *testing.T) {
	t.Parallel()
	if _, err := os.Lstat("../../next-steps.md"); !os.IsNotExist(err) {
		t.Fatal("old trial notes remain")
	}
	links := regexp.MustCompile(`\]\(([^)]+)\)`)
	slug := regexp.MustCompile("[^a-z0-9 -]")
	for _, path := range []string{"README.md", "arch.md", "history.md", "plan.md"} {
		for _, m := range links.FindAllSubmatch(mustRead(t, "../../"+path), -1) {
			target, anchor, _ := strings.Cut(string(m[1]), "#")
			if strings.Contains(target, "://") {
				continue
			}
			file := filepath.Join("../..", filepath.Dir(path), target)
			if target == "" {
				file = "../../" + path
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
	}
}

// These are the fixture owner's plan entries and the original active AC.
const migrationPlanHeader = "# widget Plan\n\n## Ideas To Explore\n\nHighest IE number used: 8\n\n"

const migrationAC = "ac7-report.md"

const migrationACText = "# AC7 Import report\n\n## Summary\n\nShow skipped files in the import report.\n"

const oldMigrationIdeas = `### Deferred

- IE3: Export the [list of skipped files][export].

[export]: govna/ac3-export.md

### Open

- IE8: → govna/ac7-report.md
`

const migratedIdeas = `### Deferred

- IE3: Export the list of skipped files.

### Open

- IE8: Show skipped files in the import report.
`

func TestMigrationExamples(t *testing.T) {
	t.Parallel()
	doc := string(mustRead(t, "../../README.md"))
	step := func(heading, start, end string) string {
		_, route, _ := strings.Cut(doc, "\n## "+heading+"\n")
		route, _, _ = strings.Cut(route, "\n## ")
		_, body, _ := strings.Cut(route, "\n"+start+". ")
		body, _, _ = strings.Cut(body, "\n"+end+". ")
		return strings.ReplaceAll(body, "\n   ", "\n")
	}
	update := step("Moving from Govna", "6", "7")
	const handStep = "Remove old AC pointers from `plan.md` by hand"
	if !strings.Contains(update, handStep) || strings.Contains(update, "→ gavel/") || strings.Contains(update, "gavel/ac<N>") {
		t.Fatal("README step 6 must tell the owner to remove old plan pointers by hand")
	}
	prose := strings.Join(strings.Fields(update), " ")
	for _, want := range []string{
		"read the moved AC or its Git history and write the idea in its place",
		"ask the owner before removing the pointer",
		"check other local docs and settings for old paths",
		"Check ignore rules for the new directory and scratch names",
		"Replace `GOVNA_FORCE_TTY` with `GAVEL_FORCE_TTY`",
		"remove `GOVNA_PREP_VALIDATION_TOKEN` and `GOVNA_PREP_CARGO_TARGET_DIR`",
	} {
		if !strings.Contains(prose, want) {
			t.Errorf("README step 6 lost %q", want)
		}
	}
	for _, name := range []string{"README.md", "arch.md"} {
		text := strings.ToLower(string(mustRead(t, "../../"+name)))
		if strings.Contains(text, "updating an earlier gavel project") || strings.Contains(text, "updating-an-earlier-gavel-project") {
			t.Errorf("%s still names the retired section", name)
		}
	}
	numbers := strings.NewReplacer("IE<A>", "IE3", "IE<B>", "IE8")
	remaining := numbers.Replace(update)
	for _, ideas := range []string{oldMigrationIdeas, migratedIdeas} {
		var found bool
		_, remaining, found = strings.Cut(remaining, "```markdown\n"+ideas+"```")
		if !found {
			t.Fatalf("missing or incorrect README example:\n%s", ideas)
		}
	}
}

// Make the two hand edits in the worked example, using the AC that actually moved.
func applyMigrationExample(t *testing.T, dir string) {
	t.Helper()
	ac := string(mustRead(t, filepath.Join(dir, "gavel", migrationAC)))
	_, summary, ok := strings.Cut(ac, "## Summary\n\n")
	if !ok || strings.TrimSpace(summary) == "" {
		t.Fatal("missing description for pointer-only idea")
	}
	path := filepath.Join(dir, "plan.md")
	plan := string(mustRead(t, path))
	plan = strings.Replace(plan, "[list of skipped files][export].\n\n[export]: govna/ac3-export.md", "list of skipped files.", 1)
	plan = strings.Replace(plan, "→ govna/"+migrationAC, strings.TrimSpace(summary), 1)
	writeBuildFixture(t, path, []byte(plan), 0644)
}

func checkMigratedPlan(t *testing.T, dir string) {
	t.Helper()
	if got := string(mustRead(t, filepath.Join(dir, "plan.md"))); got != migrationPlanHeader+migratedIdeas {
		t.Errorf("unexpected migrated plan:\n%s", got)
	}
	if got := string(mustRead(t, filepath.Join(dir, "gavel", migrationAC))); got != migrationACText {
		t.Errorf("changed active AC at its migrated path:\n%s", got)
	}
}

func TestProjectCheckDocs(t *testing.T) {
	t.Parallel()
	// The code stacks borrow the same rule, even when the rest of the guide differs.
	var rule string
	for _, path := range []string{"gavel/build-release.md", "stacks/rust/gavel/build-release.md", "stacks/swift/gavel/build-release.md"} {
		guide := string(mustRead(t, canonPath(path)))
		build, _, _ := strings.Cut(guide, "\n## Pre-Release Checklist")
		_, text, found := strings.Cut(build, "\n- Put the project's own automated checks")
		text, _, whole := strings.Cut(text, "\n  Keep each check in the stack's own tests when those tests can cover it.\n")
		if !found || !whole || strings.Count(guide, "`gavel/check.sh`") != 1 || strings.Count(text, "\n- ") != 2 ||
			strings.Contains(guide, "with `full`") {
			t.Errorf("%s lacks the project check rules", path)
		}
		for _, want := range []string{
			"runs\n  `gavel/check.sh before TIER` ahead of its first step and `gavel/check.sh after TIER` after its last",
			"`./build.sh --markdown` runs only the second",
			"TIER is `default`, `markdown` under `--markdown`, or\n  the word after `-c` or `--check=`",
			"The script chooses what each TIER runs.",
			"\n- Only the `after` call of a full build that built a utility has `$GAVEL_CHECK_BIN`",
			"in that call `PATH` starts with that folder",
			"Run each check of a\n  utility in that call only: in every other, `PATH` is the caller's.",
			"Exit nonzero for a TIER the\n  script does not know, and when a check chosen for the call fails or cannot run.",
			"\n- Keep the script a thin launcher. Put its logic in Go tests in a module under `gavel/check/`",
			"call `t.Parallel()` in each test that shares no state with another.",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("%s lacks %q", path, want)
			}
		}
		if rule != "" && text != rule {
			t.Errorf("%s differs from the shared project check rule", path)
		}
		rule = text
	}
	doc := string(mustRead(t, canonPath("doc/AGENTS.md")))
	_, changes, _ := strings.Cut(doc, "\n## Changes\n")
	changes, _, _ = strings.Cut(changes, "\n## ")
	if strings.Contains(doc, "Run the checks that `## Project Rules` names after each change") ||
		!strings.Contains(changes, "After completing each change, run `./build.sh` if there is any entry at `gavel/check.sh`") ||
		!strings.Contains(changes, "Run each check that `## Project Rules` requires for this change unless the build ran it") ||
		!strings.Contains(changes, "an executable `gavel/check.sh`") || strings.Contains(doc, "with `full`") {
		t.Fatal("DOC must run the build for a project script and keep any other required checks")
	}
	for _, want := range []string{
		"build runs `gavel/check.sh before TIER` ahead of its first step and `gavel/check.sh after TIER`\n  after its last.",
		"TIER is `default`, or the word after `-c` or `--check=`. The script chooses what\n  each TIER runs.",
		"Exit nonzero for a TIER the script does not know, and when a check chosen for the\n  call fails or cannot run.",
	} {
		if !strings.Contains(changes, want) {
			t.Errorf("DOC agreement lacks %q", want)
		}
	}
	// A DOC project's checks need no Go, so its agreement does not say how to write their logic.
	for _, old := range []string{"thin launcher", "gavel/check/", "t.Parallel()"} {
		if strings.Contains(changes, old) {
			t.Errorf("DOC agreement still holds %q", old)
		}
	}
	if strings.Contains(changes, "GAVEL_CHECK_BIN") || strings.Contains(changes, "--markdown") {
		t.Error("DOC agreement names a utility folder or a Markdown-only build, and DOC has neither")
	}
	readme := strings.Join(strings.Fields(string(mustRead(t, "../../README.md"))), " ")
	for _, want := range []string{
		"An optional project script can write files",
		"Drop a local rule only when the script runs the same check at the same time",
		"Keep rules that need a person, judgment or a different time",
		"move only its checks into the script",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README lacks %q", want)
		}
	}
}

func TestDocDocs(t *testing.T) {
	t.Parallel()
	readme := string(mustRead(t, "../../README.md"))
	_, move, found := strings.Cut(readme, "\n## Moving from Govna\n")
	move, _, _ = strings.Cut(move, "\n## ")
	if !found || !strings.Contains(readme, "`gavel init doc`") || strings.Contains(readme, "DOC still needs") {
		t.Fatal("README does not cover DOC adoption")
	}
	for _, want := range []string{"`canon/doc/AGENTS.md`", "`canon/doc/gavel/editing-guidelines.md`", "`canon/gavel/ac-template.md`", "`canon/build.sh`", "`gavel/editing-cycle.md`", "`gavel/release.md`"} {
		if !strings.Contains(move, want) {
			t.Fatalf("Moving from Govna lacks %s", want)
		}
	}
}

func TestSwiftDocs(t *testing.T) {
	t.Parallel()
	readme := string(mustRead(t, "../../README.md"))
	_, move, found := strings.Cut(readme, "\n## Moving from Govna\n")
	move, _, _ = strings.Cut(move, "\n## ")
	if !found || !strings.Contains(readme, "`gavel init swift`") || !strings.Contains(readme, "Swift from a root\n`Package.swift`") {
		t.Fatal("README does not cover Swift adoption or selection")
	}
	for _, want := range []string{
		"These steps cover Go, Rust, Swift and DOC.",
		"`canon/stacks/<stack>/gavel/` for Rust and Swift",
		"`canon/build.sh`",
		"Add `.env` to `.gitignore` if it is missing. If Git already tracks a `.env` file, stop and ask the owner.\n",
	} {
		if !strings.Contains(move, want) {
			t.Fatalf("Moving from Govna lacks %q", want)
		}
	}
	for _, old := range []string{"Swift and DOC still need", "Swift still needs"} {
		if strings.Contains(readme, old) {
			t.Fatalf("README still says %q", old)
		}
	}
}
