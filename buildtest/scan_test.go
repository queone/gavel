package buildtest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	bareIDStepHeader    = "==> Check markdown for bare AC, AT, and IE identifiers"
	bareIDCleanLine     = "    No bare AC, AT, or IE identifiers found."
	planCheckPassLine   = "plan.md lines fit and its IE items sit under ### Deferred or ### Open."
	planCheckOneFinding = "plan.md check found 1 issue(s)"
	// The places the scan allows, named on its count line.
	bareIDPlaces      = "; identifiers belong only in CHANGELOG.md and gavel/ac<N>-<slug>.md, AC and AT also in gavel/ac-template.md, IE also in plan.md\n"
	bareIDChildPlaces = "; a child repository allows them nowhere\n"
)

// bareIDFinding formats one scan finding as the build prints it.
func bareIDFinding(path string, line int, id string) string {
	return fmt.Sprintf("    %s:%d: bare identifier %s; use plain words or a placeholder such as AC<N>", path, line, id)
}

// bareIDFindings returns the sorted finding lines in scan output.
func bareIDFindings(output string) []string {
	var findings []string
	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "    ") && strings.Contains(line, ": bare identifier ") {
			findings = append(findings, line)
		}
	}
	slices.Sort(findings)
	return findings
}

// Fail only the Markdown listing. Other Git calls, including the check for
// Markdown-only changes, must reach the real Git executable.
const markdownListGit = `#!/usr/bin/env bash
if [[ $1 == ls-files && ${!#} == '*.md' ]]; then
  echo listed >>"$LIST_TRACE"
  case "$LIST_MODE" in
    empty) exit 0 ;;
    partial) printf 'README.md\0' ;;
  esac
  exit 73
fi
exec "$REAL_GIT" "$@"
`

const listFailure = "bare identifier scan: listing Markdown files failed"

func TestMarkdownListing(t *testing.T) {
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		check := []string{"--markdown"}
		if stack == "doc" {
			check = nil
		}
		cases := map[string][]string{
			"build": nil,
			"prep":  {"prep", "v1.2.3", "update AC3"},
			"dry":   {"prep", "-n", "v1.2.3", "update AC3"},
		}
		if stack != "doc" {
			cases["markdown"] = check
		}
		for _, mode := range []string{"failed", "partial", "empty"} {
			for name, args := range cases {
				t.Run(mode+"/"+name, func(t *testing.T) {
					dir := prepProject(t, stack)
					writeBuildFixture(t, filepath.Join(dir, "README.md"), []byte("# Clean\n"), 0o644)
					writeBuildFixture(t, filepath.Join(dir, "gavel/ac3-guide.md"), []byte("plan\n"), 0o644)
					if mode != "empty" {
						appendFixtureLine(t, filepath.Join(dir, "gavel/omitted.md"), "Missed AC7")
					}
					gitPath, err := exec.LookPath("git")
					if err != nil {
						t.Fatal(err)
					}
					trace := filepath.Join(t.TempDir(), "trace")
					t.Setenv("LIST_TRACE", trace)
					t.Setenv("LIST_MODE", mode)
					t.Setenv("REAL_GIT", gitPath)
					tools := map[string]string{"git": markdownListGit}
					if stack == "go" {
						t.Setenv("FAKE_GOPATH", t.TempDir())
						t.Setenv("FAKE_TRACE", filepath.Join(t.TempDir(), "go.trace"))
						tools["go"] = fakeGoScript
						if name == "build" {
							// The build toolchain fixture reports widget v1.2.3.
							main := filepath.Join(dir, "cmd/widget/main.go")
							writeBuildFixture(t, main, []byte(strings.Replace(string(mustRead(t, main)), "1.0.0", "1.2.3", 1)), 0o644)
						}
					}
					t.Setenv("PATH", fakeBinDir(t, tools)+":"+os.Getenv("PATH"))
					before := pathSnapshot(t, dir, ".git")
					out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
					if len(mustRead(t, trace)) == 0 {
						t.Fatal("did not list Markdown", out)
					}
					if mode == "empty" {
						if err != nil || !strings.Contains(out, bareIDCleanLine) {
							t.Fatal(err, out)
						}
						return
					}
					if err == nil || !strings.Contains(out, listFailure) || strings.Contains(out, bareIDCleanLine) ||
						strings.Contains(out, "reading Markdown failed") || strings.Contains(out, "| 1.2.3 | update AC3 |") ||
						strings.Contains(out, "Run below to release") || before != pathSnapshot(t, dir, ".git") {
						t.Fatalf("incomplete listing did not stop %s cleanly: %v\n%s", name, err, out)
					}
				})
			}
		}
		const scan = "source ./build.sh; _color_init; _bare_id_check"
		t.Run("outside Git", func(t *testing.T) {
			dir := t.TempDir()
			writeBuildFixture(t, filepath.Join(dir, "build.sh"), master, 0o755)
			writeBuildFixture(t, filepath.Join(dir, "gavel/a guide.md"), []byte("See AC7\n"), 0o644)
			if out, err := run(t, dir, "", "-c", scan); err == nil || !strings.Contains(out, bareIDFinding("gavel/a guide.md", 1, "AC7")) {
				t.Fatal(err, out)
			}
		})
		t.Run("unreadable directory outside Git", func(t *testing.T) {
			if os.Geteuid() == 0 {
				t.Skip("root can list a locked directory")
			}
			dir := prepProject(t, stack)
			// Hide the fixture repository so the scan uses find.
			t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "absent"))
			locked := filepath.Join(dir, "locked")
			if err := os.Mkdir(locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(locked, 0o700); err != nil {
					t.Error(err)
				}
			})
			args := []string{"./build.sh"}
			if stack == "swift" {
				// Swift requires a worktree for source discovery before the scan.
				args = []string{"-c", scan}
			}
			out, err := run(t, dir, "", args...)
			if err == nil || !strings.Contains(out, "locked") || !strings.Contains(out, listFailure) || strings.Contains(out, bareIDCleanLine) {
				t.Fatal(err, out)
			}
		})
		t.Run("selection", func(t *testing.T) {
			dir := prepProject(t, stack)
			appendFixtureLine(t, filepath.Join(dir, "plan.md"), "See AC7")
			for _, name := range []string{"a guide.md", "ignored.md"} {
				writeBuildFixture(t, filepath.Join(dir, "gavel", name), []byte("See AT2\n"), 0o644)
			}
			appendFixtureLine(t, filepath.Join(dir, ".git/info/exclude"), "gavel/ignored.md")
			out := docRun(t, dir, false, check...)
			if !strings.Contains(out, "plan.md:") || !strings.Contains(out, "bare identifier AC7") ||
				!strings.Contains(out, bareIDFinding("gavel/a guide.md", 1, "AT2")) || strings.Contains(out, "ignored.md") {
				t.Fatal(out)
			}
		})
	})
}

func TestBareIdentifierScanFindsOnlyDisallowedIdentifiers(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"README.md":                "# Widget\n\nUse `Package AC70+AC71` to release.\nUse `Package AC<N>+AC<M>` instead.\nACs, FAT32, " + "_" + "AT1, and AC1x hold none.\nThe player decodes AC3 audio.\n",
		"history.md":               "# History\n\nShipped in AT3.\n<!-- Historical: AC12 shipped this -->\n",
		"gavel/notes.md":           "See AC4.\n",
		"arch.md":                  "See AT6.\n",
		"docs/guide.md":            "# Guide\n\nSupports IE11.\n",
		"index.md":                 "Published under AT7.\n",
		"life/prompt-cards.md":     "Copy video, AC3 audio at 640k.\n",
		"gavel/ac-template.md":     "**AT1** [Automated]\n\nSee IE2.\n",
		"gavel/ac81-example.md":    "# AC81 Example\n",
		"plan.md":                  "# Plan\n\n- IE5: Explore a scan; see AC3 and IE9.\nNext: IE5.\n",
		"CHANGELOG.md":             emptyChangelog + "| 1.0.0 | AC12 shipped |\n",
		"internal/x/testdata/g.md": "AC1 fixture\n",
		"tests/fixtures/f.md":      "AC2 fixture\n",
	}
	shared := []string{
		bareIDFinding("README.md", 3, "AC70"),
		bareIDFinding("README.md", 3, "AC71"),
		bareIDFinding("history.md", 3, "AT3"),
		bareIDFinding("README.md", 6, "AC3"),
		bareIDFinding("gavel/notes.md", 1, "AC4"),
		bareIDFinding("arch.md", 1, "AT6"),
		bareIDFinding("gavel/ac-template.md", 3, "IE2"),
		bareIDFinding("plan.md", 3, "AC3"),
	}
	untracked := bareIDFinding("gavel/draft.md", 1, "AT9")
	child := []string{
		bareIDFinding("CHANGELOG.md", 6, "AC12"),
		bareIDFinding("gavel/ac81-example.md", 1, "AC81"),
		bareIDFinding("gavel/ac-template.md", 1, "AT1"),
		bareIDFinding("plan.md", 3, "IE5"),
		bareIDFinding("plan.md", 3, "IE9"),
		bareIDFinding("plan.md", 4, "IE5"),
		bareIDFinding("history.md", 4, "AC12"),
	}
	scan := func(t *testing.T, label, dir, places string, want ...[]string) {
		t.Helper()
		out, err := sourceMaster(t, dir, "", "", "_bare_id_check")
		all := slices.Concat(want...)
		slices.Sort(all)
		if got := bareIDFindings(out); !slices.Equal(got, all) {
			t.Fatalf("%s findings:\n%s\nwant:\n%s", label, strings.Join(got, "\n"), strings.Join(all, "\n"))
		}
		if err == nil || !strings.Contains(out, fmt.Sprintf("bare identifier scan found %d issue(s)%s", len(all), places)) || !strings.HasPrefix(out, bareIDStepHeader+"\n") {
			t.Fatalf("%s scan did not fail with its header and count line: err=%v\n%s", label, err, out)
		}
	}
	write := func(dir string, extra map[string]string) {
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
		for _, set := range []map[string]string{files, extra} {
			for path, body := range set {
				writeBuildFixture(t, filepath.Join(dir, filepath.FromSlash(path)), []byte(body), 0o644)
			}
		}
	}
	repo := t.TempDir()
	write(repo, map[string]string{".gitignore": "gavel/ignored.md\n", "gavel/ignored.md": "AT8 ignored\n"})
	gitFixture(t, repo, "init", "-q")
	gitFixture(t, repo, "add", "-A")
	writeBuildFixture(t, filepath.Join(repo, "gavel", "draft.md"), []byte("AT9 note\n"), 0o644)
	// A link counts by its own path, so the scan skips it.
	if err := os.Symlink("README.md", filepath.Join(repo, "readme-link.md")); err != nil {
		t.Fatal(err)
	}
	scan(t, "Git repository", repo, bareIDPlaces, shared, []string{untracked})
	writeBuildFixture(t, filepath.Join(repo, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	scan(t, "child repository", repo, bareIDChildPlaces, shared, []string{untracked}, child)
	// Only the pointer's place near the top makes a child, not a quote of it lower down.
	writeBuildFixture(t, filepath.Join(repo, "AGENTS.md"), append([]byte("# AGENTS.md\n\nA parent repository.\n\nEach child's AGENTS.md says:\n\n"), mustRead(t, canonPath("child/AGENTS.md"))[len("# AGENTS.md\n\n"):]...), 0o644)
	scan(t, "parent quoting the child pointer", repo, bareIDPlaces, shared, []string{untracked})
	if err := os.Remove(filepath.Join(repo, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	plain := t.TempDir()
	write(plain, nil)
	scan(t, "folder outside Git", plain, bareIDPlaces, shared)
	for path, body := range map[string]string{
		"README.md":            "# Widget\n\nUse `Package AC<N>+AC<M>` instead.\nACs, FAT32, " + "_" + "AT1, and AC1x hold none.\n",
		"history.md":           "# History\n\n<!-- Historical: AC12 shipped this -->\n",
		"gavel/ac-template.md": "**AT1** [Automated]\n",
		"gavel/notes.md":       "See the note.\n",
		"arch.md":              "# Architecture\n",
		"plan.md":              "# Plan\n\n- IE5: Explore a scan after IE9.\nNext: IE5.\n",
		"gavel/draft.md":       "A note\n",
	} {
		writeBuildFixture(t, filepath.Join(repo, filepath.FromSlash(path)), []byte(body), 0o644)
	}
	if out, err := sourceMaster(t, repo, "", "", "_bare_id_check"); err != nil || !strings.Contains(out, bareIDCleanLine+"\n") || len(bareIDFindings(out)) != 0 {
		t.Fatalf("clean scan: err=%v\n%s", err, out)
	}
}

// TestPrepStopsOnFindingBeforeAnyWrite checks that prep and its dry run stop
// on a scan or plan.md finding, change nothing, and print no release command.
func TestPrepStopsOnFindingBeforeAnyWrite(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, bad, good, want, count, pass string }{
		{"bare identifier", planHead(0) + "Shipped in AC12.\n", planHead(0),
			bareIDFinding("plan.md", 13, "AC12"), "bare identifier scan found 1 issue(s)" + bareIDPlaces, bareIDCleanLine},
		{"plan.md finding", planHead(1) + "- IE2: Two.\n", planHead(2) + "- IE2: Two.\n",
			"    plan.md:13: IE2 is above Highest IE number used: 1; raise that line to the highest IE number", planCheckOneFinding + "\n", planCheckPassLine},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
			writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
			writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(tc.bad), 0o644)
			// A content entry outside governed Markdown is not a finding.
			writeBuildFixture(t, filepath.Join(dir, "life", "prompt-cards.md"), []byte("Copy video, AC3 audio at 640k.\n"), 0o644)
			writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
			gitCommitAll(t, dir)
			before := gitState(t, dir)
			for _, args := range [][]string{{"prep", "-n", "v1.0.0", "Fix docs"}, {"prep", "v1.0.0", "Fix docs"}} {
				out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
				if err == nil || !strings.Contains(out, tc.want+"\n") || !strings.Contains(out, tc.count) || strings.Contains(out, "prep command:") || strings.Contains(out, "Run below to release:") {
					t.Fatalf("%v did not stop on the finding: err=%v\n%s", args, err, out)
				}
				if gitState(t, dir) != before {
					t.Fatalf("%v changed the repository", args)
				}
			}
			writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(tc.good), 0o644)
			if out, err := run(t, dir, "", "./build.sh", "prep", "-n", "v1.0.0", "Fix docs"); err != nil || !strings.Contains(out, tc.pass+"\n") {
				t.Fatalf("prep dry run did not pass on a conforming plan.md: %v:\n%s", err, out)
			}
		})
	}
}

func planHead(highest int) string {
	return fmt.Sprintf("# widget Plan\n\n## Ideas To Explore\n\nIdeas captured for future reference.\n\nHighest IE number used: %d\n\n### Deferred\n\n### Open\n\n", highest)
}

// runPlanCheck runs a full build, or a --markdown build when markdown is set,
// on a no-package repo with plan.md uncommitted over committed, if any.
func runPlanCheck(t *testing.T, markdown bool, plan, committed string) (string, int) {
	t.Helper()
	dir := writeNoPackageFixture(t, false)
	if committed != "" {
		writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(committed), 0o644)
		gitFixture(t, dir, "add", "plan.md")
		gitFixture(t, dir, "commit", "-qm", "commit plan.md")
	}
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(plan), 0o644)
	var args []string
	if markdown {
		args = []string{"--markdown"}
	}
	out, err := runNoPackageBuild(t, dir, toolchainFreePath(t, goToolchain), args...)
	return out, buildExitCode(t, err)
}

func TestPlanCheck(t *testing.T) {
	t.Parallel()
	head := planHead(1)
	line := "## Ideas To Explore\n\nHighest IE number used: 1\n\n"
	const items = "- IE1: One.\n\n- IE2: Two.\n"
	const ideas, tail = "# widget Plan\n\n## Ideas To Explore\n\n", "### Deferred\n\n### Open\n\n"
	one, two := "Highest IE number used: 1\n\n", "Highest IE number used: 2\n\n"
	committed := planHead(3) + items
	// prose puts a line of text above the ideas section, where any line may stand.
	prose := func(text string) string { return strings.Replace(head, "## Ideas", text+"\n\n## Ideas", 1) }
	badStart := func(line int, heading string) string {
		return fmt.Sprintf(`plan.md:%d: line under %s does not start an IE item; start it with "- IE<N>: " or indent it to continue the item above`, line, heading)
	}
	cases := []struct{ name, plan, committed, want string }{
		{"starter", string(mustRead(t, canonPath("starters/plan.md"))), "", ""},
		{"conforming", head + "- IE1: One.\n  Two.\n", "", ""},
		{"single token", head + "- IE1: " + strings.Repeat("t", 130) + "\n", "", ""},
		{"pointer only", head + "- IE1: x\n  → gavel/ac1-" + strings.Repeat("p", 110) + ".md\n", "", ""},
		{"fenced line", head + "```\n" + strings.Repeat("f ", 55) + "f\n```\n", "", ""},
		{"nested fence", head + "````\n```\n" + strings.Repeat("n ", 55) + "n\n````\n", "", ""},
		{"multibyte at 110", prose(strings.Repeat("é", 110)), "", ""},
		{"prose at 110", prose(strings.Repeat("a ", 54) + "ab"), "", ""},
		{"one blank line", planHead(2) + "- IE1: One.\n\n- IE2: Two.\n", "", ""},
		{"line and no item", planHead(0), "", ""},
		{"fenced items", planHead(0) + "```\n- IE1: One.\n- IE1: Two.\nHighest IE number used: 9\n```\n", "", ""},
		{"111 characters", prose(strings.Repeat("a ", 55) + "b"), "", "plan.md:"},
		{"multibyte 111", prose(strings.Repeat("é ", 55) + "é"), "", "plan.md:"},
		{"item without a colon", head + "- IE1 One.\n", "", badStart(13, "### Open")},
		{"item with another marker", planHead(1) + "- IE1: One.\n\n* IE2: Two.\n", "", badStart(15, "### Open")},
		{"unnumbered item", strings.Replace(head, "### Deferred\n\n", "### Deferred\n\n- One idea.\n\n", 1), "", badStart(11, "### Deferred")},
		{"line after a blank line", head + "- IE1: One.\n\nMore.\n", "", badStart(15, "### Open")},
		{"loose item", "# widget Plan\n\n" + line + "- IE1: x\n\n### Deferred\n\n### Open\n", "", "plan.md:"},
		{"missing open", "# widget Plan\n\n" + line + "### Deferred\n", "", "plan.md:"},
		{"open first", "# widget Plan\n\n" + line + "### Open\n\n### Deferred\n", "", "plan.md:"},
		{"split pointer", head + "- IE1: x →\n  gavel/ac1-a.md\n", "", "plan.md:"},
		{"after nested", head + "````\n```\n````\n" + strings.Repeat("a ", 55) + "b\n", "", "plan.md:"},
		{"direction", head + "## Product Direction\n\nx\n", "", "plan.md:"},
		{"no line", ideas + tail + "- IE1: One.\n", "",
			`plan.md:3: ## Ideas To Explore lacks a Highest IE number used line; add "Highest IE number used: <N>" above ### Deferred, with the highest IE number ever used`},
		{"two lines", ideas + one + one + tail + "- IE1: One.\n", "", "plan.md:7: second Highest IE number used line; keep one line above ### Deferred"},
		{"item above the line", ideas + one + tail + "- IE2: Two.\n", "", "plan.md:11: IE2 is above Highest IE number used: 1; raise that line to the highest IE number"},
		{"two items with one number", ideas + two + tail + "- IE2: Two.\n\n- IE2: Again.\n", "",
			"plan.md:13: IE2 repeats the number of an earlier item; number it one above the Highest IE number used line and raise that line"},
		{"no blank line", ideas + two + tail + "- IE1: One.\n  More.\n- IE2: Two.\n", "",
			"plan.md:13: IE item follows the item above with 0 blank lines; keep exactly one blank line between adjacent IE items"},
		{"two blank lines", ideas + two + tail + "- IE1: One.\n\n\n- IE2: Two.\n", "",
			"plan.md:14: IE item follows the item above with 2 blank lines; keep exactly one blank line between adjacent IE items"},
		{"new item at the committed line", planHead(3) + items + "\n- IE3: Three.\n", committed,
			"plan.md:17: IE3 is a new item, but the committed Highest IE number used is 3; number it one above the line and raise the line"},
		{"new item above a raised line", planHead(4) + items + "\n- IE4: Four.\n", committed, ""},
		{"lowered line", planHead(2) + items, committed, "plan.md:7: Highest IE number used dropped from 3 to 2; restore 3 or a higher number"},
		{"reworded item", planHead(3) + "- IE1: One, reworded.\n\n- IE2: Two.\n", committed, ""},
		{"removed item", planHead(3) + "- IE1: One.\n", committed, ""},
		{"no line at HEAD", planHead(3) + items + "\n- IE3: Three.\n", ideas + tail + items, ""},
	}
	for _, markdown := range []bool{false, true} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s markdown=%v", tc.name, markdown), func(t *testing.T) {
				t.Parallel()
				out, code := runPlanCheck(t, markdown, tc.plan, tc.committed)
				switch {
				case strings.Contains(out, "fatal:"):
					t.Errorf("output holds a Git error:\n%s", out)
				case tc.want == "" && (code != 0 || !strings.Contains(out, planCheckPassLine)):
					t.Errorf("plan check failed (exit %d):\n%s", code, out)
				case tc.want == "plan.md:" && (code == 0 || !strings.Contains(out, "    plan.md:") || !strings.Contains(out, "plan.md check found")):
					t.Errorf("exit %d, want a plan.md:<line>: finding:\n%s", code, out)
				case tc.want != "" && tc.want != "plan.md:" && (code == 0 || !strings.Contains(out, "    "+tc.want+"\n") || !strings.Contains(out, planCheckOneFinding)):
					t.Errorf("exit %d, want only the finding %q:\n%s", code, tc.want, out)
				}
			})
		}
	}
	t.Run("outside Git", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
		writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(3)+items+"\n- IE3: Three.\n"), 0o644)
		cmd := exec.Command(bash5, "-c", "source ./build.sh\n_color_init\n_plan_check\n")
		cmd.Dir = dir
		// The ceiling keeps Git from finding a repository above the fixture.
		cmd.Env = append(os.Environ(), "NO_COLOR=1", "TERM=dumb", "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), planCheckPassLine) || strings.Contains(string(out), "fatal:") {
			t.Errorf("plan check outside Git: %v, want a pass with no Git error:\n%s", err, out)
		}
	})
}
