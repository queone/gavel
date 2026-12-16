package buildtest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepDryRunChecksEveryUtility(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget/v3\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/alpha/main.go"), []byte("package main\nconst programVersion = \"1.2.3\"\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/beta/main.go"), []byte("package main\nconst (\n\tprogramVersion string = \"2.3.4\"\n)\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac14-fixture.md"), []byte("fixture\n"), 0o644)
	gitCommitAll(t, dir)
	before := gitState(t, dir)
	out, err := run(t, dir, "", "./build.sh", "prep", "v3.0.0", "AC14 fixture", "--dry-run")
	if err != nil {
		t.Fatalf("prep dry-run: %v: %s", err, out)
	}
	for _, want := range []string{"multi-utility repo detected (2 programVersion targets", "cmd/alpha/main.go", "cmd/beta/main.go", "prep command:"} {
		if !strings.Contains(out, want) {
			t.Errorf("prep output omits %q: %s", want, out)
		}
	}
	if gitState(t, dir) != before {
		t.Fatal("prep dry-run changed the fixture")
	}
	// Prep ignores the Codex sandbox marker.
	marked, err := run(t, dir, "", "-c", "export "+sandboxMarker+"=seatbelt; exec ./build.sh \"$@\"", "fixture", "prep", "v3.0.0", "AC14 fixture", "--dry-run")
	if err != nil || marked != out {
		t.Fatalf("prep dry-run under the sandbox marker differs: %v\nunmarked:\n%s\nmarked:\n%s", err, out, marked)
	}
	// A third utility with a bad declaration stops the dry run.
	writeBuildFixture(t, filepath.Join(dir, "cmd/gamma/main.go"), []byte("package main\nconst programVersion = \"two\"\n"), 0o644)
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "gamma")
	if out, err := run(t, dir, "", "./build.sh", "prep", "v3.0.0", "AC14 fixture", "--dry-run"); err == nil || !strings.Contains(out, `/cmd/gamma/main.go: declare one const programVersion as MAJOR.MINOR.PATCH with no leading zeroes, prerelease, or build metadata; found 1 declaration(s), value "two"`) {
		t.Fatalf("dry run accepted a bad declaration: %v: %s", err, out)
	}
}

const usageHelp = "widget vVERSION\nShape widgets\nexample.com/widget\n\nUsage\n  widget [options]\n\nOptions\n  -v, --version   print executable version\n  -h, -?, --help  show this help\n"

// usageReadme returns a utility README whose first "### Usage" text block
// carries the help at version, then prose that names the old version.
func usageReadme(version string) string {
	return "# widget\n\nIntro.\n\n### Usage\n\n```text\n" + strings.ReplaceAll(usageHelp, "VERSION", version) + "```\n\nMore prose that mentions widget v1.0.0 and stays untouched.\n"
}

// writeUsageFixture commits the bookkeeping fixture plus readme as the utility README.
func writeUsageFixture(t *testing.T, readme string) (string, string) {
	t.Helper()
	dir := writeGoPrepBookkeepingFixture(t)
	path := filepath.Join(dir, "cmd/widget/README.md")
	writeBuildFixture(t, path, []byte(readme), 0o644)
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "readme")
	return dir, path
}

func TestPrepChangesOnlyVersionLiteral(t *testing.T) {
	t.Parallel()
	const examples = "package main\n// café: programVersion = \"1.0.0\"\n" +
		"const sample = `\nconst programVersion = \"1.0.0\"\n`\n" +
		"/*\nconst programVersion = \"1.0.0\"\n*/\n"
	for name, source := range map[string]string{
		"sole":  "package main\nconst oldprogramVersion = \"keep\"\nconst programVersion = \"VERSION\" // programVersion = \"keep\"",
		"local": "package main\nfunc show() {\n const programVersion = \"VERSION\"\n println(programVersion)\n}",
		"group": examples + "const (\n oldprogramVersion = \"keep\"\n size = len(\"x\")\n programVersion string = \"VERSION\"\n)",
	} {
		t.Run(name, func(t *testing.T) {
			dir, readme := writeUsageFixture(t, usageReadme("1.0.0"))
			path := filepath.Join(dir, "cmd/widget/main.go")
			main := func(v string) string {
				return strings.Replace(source, "VERSION", v, 1) + "\nfunc main() {}"
			}
			writeBuildFixture(t, path, []byte(main("1.0.0")), 0o644)
			helper := filepath.Join(dir, "cmd/helper/main.go")
			if name == "group" {
				writeBuildFixture(t, helper, utilityMain("0.5.0"), 0o644)
			}
			if out, err := run(t, dir, "", "./build.sh", "prep", "v1.2.3", "AC29 version"); err != nil {
				t.Fatalf("prep: %v: %s", err, out)
			}
			if got := string(mustRead(t, path)); got != main("1.2.3") {
				t.Errorf("wrong version edit:\n%s", got)
			}
			if got := string(mustRead(t, readme)); got != usageReadme("1.2.3") {
				t.Errorf("wrong usage edit:\n%s", got)
			}
			if name == "group" && string(mustRead(t, helper)) != string(utilityMain("0.5.0")) {
				t.Error("prep changed secondary utility")
			}
		})
	}
}

func TestPrepRewritesReadmeUsageVersion(t *testing.T) {
	t.Parallel()
	dir, readme := writeUsageFixture(t, usageReadme("1.0.0"))
	dry, err := run(t, dir, "", "./build.sh", "prep", "--dry-run", "v1.2.3", "AC29 readme")
	if err != nil || !strings.Contains(dry, "cmd/widget/README.md → 1.2.3 (readmeUsage)") {
		t.Fatalf("dry run omits the README usage rewrite: %v: %s", err, dry)
	}
	if string(mustRead(t, readme)) != usageReadme("1.0.0") {
		t.Fatal("dry run changed the README")
	}
	out, err := run(t, dir, "", "./build.sh", "prep", "v1.2.3", "AC29 readme")
	if err != nil || !strings.Contains(out, "prep: verified README usage line in cmd/widget/README.md") {
		t.Fatalf("prep: %v: %s", err, out)
	}
	if got := string(mustRead(t, readme)); got != usageReadme("1.2.3") {
		t.Fatalf("prepared README=%q", got)
	}
}

func TestPrepRejectsReadmeWithoutMatchingUsageLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, readme, found string }{
		{name: "no usage heading", readme: "# widget\n\nIntro.\n\n```text\nwidget v1.0.0\n```\n"},
		{name: "no text block", readme: "# widget\n\n### Usage\n\nRun widget v1.0.0.\n"},
		{name: "foreign version", readme: "# widget\n\n### Usage\n\n```text\nwidget v9.9.9\n```\n", found: "widget v9.9.9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir, readme := writeUsageFixture(t, tc.readme)
			want := `prep: cmd/widget/README.md '### Usage' text block must open with "widget v1.0.0" (found "` + tc.found + `"); paste the plain help output there and retry`
			for _, args := range [][]string{
				{"./build.sh", "prep", "--dry-run", "v1.2.3", "AC29 readme"},
				{"./build.sh", "prep", "v1.2.3", "AC29 readme"},
			} {
				if out, err := run(t, dir, "", args...); err == nil || !strings.Contains(out, want) {
					t.Fatalf("%v accepted an unmatchable README: %v: %s", args[1:], err, out)
				}
			}
			if string(mustRead(t, readme)) != tc.readme {
				t.Fatal("refused prep changed the README")
			}
		})
	}
}
