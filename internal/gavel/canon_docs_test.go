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
	previous := gitFixtureOutput(t, "../..", "ls-tree", "-r", "--name-only", "v0.15.0", "canon", "govna")
	expected := map[string]bool{}
	for path := range strings.FieldsSeq(string(previous)) {
		if !strings.Contains(path, "govna/") {
			continue
		}
		renamed := strings.Replace(path, "govna/", "gavel/", 1)
		expected[renamed] = true
		if _, err := os.Stat("../../" + renamed); err != nil {
			t.Error(err)
		}
	}
	// Only the migration release must have exactly the previous guide inventory.
	if shippingVersion(t) == "v0.16.0" {
		active := regexp.MustCompile(`^gavel/ac[0-9]+-.*[.]md$`)
		names := gitFixtureOutput(t, "../..", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "canon", "gavel")
		for path := range strings.SplitSeq(string(names), "\x00") {
			if strings.Contains("/"+path, "/gavel/") && !active.MatchString(path) && !expected[path] {
				t.Error("extra guide", path)
			}
		}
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
	update := step("Updating an earlier gavel project", "4", "5")
	const handStep = "Remove old AC pointers from `plan.md` by hand"
	if !strings.Contains(update, handStep) || strings.Contains(update, "→ gavel/") || strings.Contains(update, "gavel/ac<N>") {
		t.Fatal("README step 4 must tell the owner to remove old plan pointers by hand")
	}
	prose := strings.Join(strings.Fields(update), " ")
	if !strings.Contains(prose, "read the moved AC or its Git history and write the idea in its place") ||
		!strings.Contains(prose, "ask the owner before removing the pointer") {
		t.Fatal("README step 4 must explain how to recover a pointer-only idea before removing the link")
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
	govna := step("Moving from Govna", "6", "7")
	if !strings.Contains(govna, handStep) || !strings.Contains(govna, "step 4") ||
		!strings.Contains(govna, "](#updating-an-earlier-gavel-project)") {
		t.Fatal("README step 6 must direct Govna projects to the shared hand step")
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

func TestActivePlanMove(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "repo")
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/widget/main.go"), []byte("package main\n\nconst programVersion = \"1.2.3\"\n\nfunc main() {}\n"), 0o644)
	for _, name := range []string{"AGENTS.md", "govna/ac-template.md", "govna/build-release.md", "govna/development-guidelines.md", "build.sh"} {
		src := "canon/" + name
		mode := os.FileMode(0644)
		if name == "build.sh" {
			src = "canon/stacks/go/build.sh"
			mode = 0755
		}
		data := gitFixtureOutput(t, "../..", "show", "v0.15.0:"+src)
		if name == "AGENTS.md" {
			data = bytes.Replace(data, []byte("vX.Y.Z"), []byte("v0.15.0"), 1)
		}
		writeBuildFixture(t, filepath.Join(dir, name), data, mode)
	}
	old := migrationPlanHeader + oldMigrationIdeas
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(old), 0644)
	gitCommitAll(t, dir)
	writeBuildFixture(t, filepath.Join(dir, "govna", migrationAC), []byte(migrationACText), 0644)
	checkProject(t, dir, "update", 0)
	if string(mustRead(t, filepath.Join(dir, "plan.md"))) != old {
		t.Fatal("update edited the local plan")
	}
	if _, err := os.Lstat(filepath.Join(dir, "govna")); !os.IsNotExist(err) {
		t.Fatal("old plan directory remains")
	}
	applyMigrationExample(t, dir)
	checkMigratedPlan(t, dir)
	markdownBuild(t, dir)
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
