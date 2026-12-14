package buildtest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const docVersionRule = "strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa"

func docMaster(t *testing.T) []byte {
	t.Helper()
	return mustRead(t, canonPath("doc/build.sh"))
}

// docFixture commits a documentation repository made from the DOC masters.
func docFixture(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "doc project")
	for name, master := range map[string]string{
		"AGENTS.md":                   "doc/AGENTS.md",
		"README.md":                   "doc/starters/README.md",
		"plan.md":                     "doc/starters/plan.md",
		"CHANGELOG.md":                "doc/starters/CHANGELOG.md",
		".gitignore":                  "doc/starters/.gitignore",
		"gavel/editing-guidelines.md": "doc/gavel/editing-guidelines.md",
		"gavel/ac-template.md":        "gavel/ac-template.md",
	} {
		writeBuildFixture(t, filepath.Join(dir, name), mustRead(t, canonPath(master)), 0o644)
	}
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), docMaster(t), 0o755)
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

// docExit runs build.sh and requires one exit status.
func docExit(t *testing.T, dir string, want int, args ...string) string {
	t.Helper()
	out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
	if buildExitCode(t, err) != want {
		t.Fatalf("build.sh %q: exit %v, want %d\n%s", args, err, want, out)
	}
	return out
}

func docOrigin(t *testing.T, dir string) string {
	t.Helper()
	remote := filepath.Join(t.TempDir(), "origin.git")
	gitFixture(t, dir, "init", "--bare", "-q", remote)
	gitFixture(t, dir, "remote", "add", "origin", remote)
	return remote
}

// TestDocCheck covers build.sh with no arguments: both Markdown checks, no
// write, and a usage error for any other argument.
func TestDocCheck(t *testing.T) {
	dir := docFixture(t)
	before := pathSnapshot(t, dir)
	out := docRun(t, dir, true)
	if !strings.Contains(out, "No bare AC, AT, or IE identifiers found.") || !strings.Contains(out, "plan.md lines fit") {
		t.Fatal(out)
	}
	for _, flag := range []string{"-h", "-?", "--help"} {
		help := docRun(t, dir, true, flag)
		for _, want := range []string{"build prep [--dry-run|-n] VERSION", "build fit ", "--tree=TREE", "dated vYY.MM.DDa"} {
			if !strings.Contains(help, want) {
				t.Fatalf("%s lacks %q: %s", flag, want, help)
			}
		}
		if !strings.Contains(docRun(t, dir, true, "prep", flag), "--dry-run, -n") || docRun(t, dir, true, "prep") != docRun(t, dir, true, "prep", flag) {
			t.Fatal("prep help", flag)
		}
	}
	for _, args := range [][]string{{"--markdown"}, {"pages"}, {"-h", "pages"}, {"1.2.3", "update", "--tree=wrong"}} {
		if out := docExit(t, dir, 2, args...); !strings.Contains(out, "unsupported argument") || strings.Contains(out, "==>") {
			t.Fatal(args, out)
		}
	}
	if before != pathSnapshot(t, dir) {
		t.Fatal("a check or a usage error changed the repository")
	}

	readme := mustRead(t, filepath.Join(dir, "README.md"))
	writeBuildFixture(t, filepath.Join(dir, "README.md"), []byte("# Guide\n\nSee AC7 for the reason.\n"), 0o644)
	if out := docExit(t, dir, 1); !strings.Contains(out, "README.md:3:") || !strings.Contains(out, "bare identifier AC7") {
		t.Fatal(out)
	}
	writeBuildFixture(t, filepath.Join(dir, "README.md"), readme, 0o644)
	plan := mustRead(t, filepath.Join(dir, "plan.md"))
	wide := strings.Repeat("word ", 30) + "endx"
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), bytes.Replace(plan, []byte("Describe the content"), []byte(wide), 1), 0o644)
	if out := docExit(t, dir, 1); !strings.Contains(out, "plan.md:5:") || !strings.Contains(out, "characters") {
		t.Fatal(out)
	}
}

// TestDocChildSentence quotes the child pointer sentence below the heading of
// AGENTS.md. The repository is no child, so plan.md may still hold an idea.
func TestDocChildSentence(t *testing.T) {
	dir := docFixture(t)
	const pointer = "This repository is a gavel child repository.\n"
	path := filepath.Join(dir, "AGENTS.md")
	agreement := string(mustRead(t, path))
	lines := strings.SplitN(agreement, "\n", 10)
	lines[9] = pointer + lines[9]
	writeBuildFixture(t, path, []byte(strings.Join(lines, "\n")), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(1)+"- IE1: Keep this.\n"), 0o644)
	docRun(t, dir, true)
	writeBuildFixture(t, path, []byte("# AGENTS.md\n\n"+pointer+agreement), 0o644)
	if out := docExit(t, dir, 1); !strings.Contains(out, "a child repository allows them nowhere") {
		t.Fatal(out)
	}
}

// TestDocPrep prepares one release in each version form.
func TestDocPrep(t *testing.T) {
	const msg = "Add the guide (AC3)"
	for version, class := range map[string]string{"v1.2.3": "first release", "v26.12.14a": "dated release"} {
		t.Run(version, func(t *testing.T) {
			dir := docFixture(t)
			writeBuildFixture(t, filepath.Join(dir, "gavel/ac3-guide.md"), []byte("plan"), 0o644)
			row := "| " + version[1:] + " | " + msg + " |\n"
			before := pathSnapshot(t, dir)
			for _, flag := range []string{"-n", "--dry-run"} {
				out := docRun(t, dir, true, "prep", flag, version, msg)
				if !strings.Contains(out, "CHANGELOG.md: "+row) || !strings.Contains(out, "delete completed AC: ") || !strings.Contains(out, "gavel/ac3-guide.md\n") {
					t.Fatal(out)
				}
				for _, bad := range []string{"Run below to release", "--tree", "Package complete"} {
					if strings.Contains(out, bad) {
						t.Fatalf("dry run prints %q: %s", bad, out)
					}
				}
			}
			if before != pathSnapshot(t, dir) {
				t.Fatal("dry run changed a file or a Git object")
			}
			out := docRun(t, dir, true, "prep", version, msg)
			command := releaseCommand(t, out)
			if !strings.Contains(out, "\nPackage complete: "+version+", "+class+" because <reason>.\n") ||
				len(command) != 3 || command[0] != version || command[1] != msg || command[2] != "--tree="+preparedTree(t, dir) {
				t.Fatal(command, out)
			}
			if got := string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))); got != emptyChangelog+row {
				t.Fatal(got)
			}
			if _, err := os.Stat(filepath.Join(dir, "gavel/ac3-guide.md")); !os.IsNotExist(err) {
				t.Fatal("selected plan remains")
			}
		})
	}
}

// TestDocPlans covers the word-bounded AC parse and the untouched plan.md.
func TestDocPlans(t *testing.T) {
	dir := docFixture(t)
	for _, file := range []string{"ac3-a.md", "ac12-b.md"} {
		writeBuildFixture(t, filepath.Join(dir, "gavel", file), []byte("plan"), 0o644)
	}
	plan := planHead(1) + "- IE1: Keep this.\n  → gavel/ac3-a.md\n"
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(plan), 0o644)
	const msg = "Fix MAC12 pages (AC3)"
	if out := docRun(t, dir, true, "prep", "-n", "v1.0.0", msg); strings.Contains(out, "ac12") || strings.Contains(out, "plan.md:") {
		t.Fatal(out)
	}
	docRun(t, dir, true, "prep", "v1.0.0", msg)
	if plan != string(mustRead(t, filepath.Join(dir, "plan.md"))) {
		t.Fatal("prep changed plan.md")
	}
	if _, err := os.Stat(filepath.Join(dir, "gavel/ac3-a.md")); !os.IsNotExist(err) {
		t.Fatal("selected plan remains")
	}
	mustRead(t, filepath.Join(dir, "gavel/ac12-b.md"))
}

// TestDocVersions gives prep and release one version check for both forms.
func TestDocVersions(t *testing.T) {
	dir := docFixture(t)
	writeBuildFixture(t, filepath.Join(dir, "notes.md"), []byte("pending\n"), 0o644)
	before := pathSnapshot(t, dir)
	for _, tag := range []string{"v01.2.3", "v1.02.3", "1.2.3", "v26.13.01a", "v26.00.10a", "v26.12.32a", "v26.12.00a", "v26.12.14A", "v26.12.14ab", "v2026.12.14a", "v1.2.3\n", "v1.0.0-beta", "vv1.2.3"} {
		for _, args := range [][]string{{"prep", "-n", tag, "update"}, {"prep", tag, "update"}} {
			if out := docRun(t, dir, false, args...); !strings.Contains(out, docVersionRule) {
				t.Fatal(tag, out)
			}
		}
		out, err := run(t, dir, "", "-c", `source ./build.sh; rel_main "$1" update --tree=wrong -y`, "fixture", tag)
		if buildExitCode(t, err) != 2 || !strings.Contains(out, docVersionRule) {
			t.Fatal(tag, out)
		}
		docRun(t, dir, false, tag, "update", "--tree=wrong", "-y")
	}
	for _, tag := range []string{"v0.0.1", "v10.20.30", "v26.12.14", "v26.01.31z", "v00.12.01a"} {
		docRun(t, dir, true, "prep", "-n", tag, "update")
		if out := docRun(t, dir, false, tag, "update", "--tree=wrong", "-y"); strings.Contains(out, docVersionRule) || !strings.Contains(out, "prep "+tag) {
			t.Fatal(tag, out)
		}
	}
	if before != pathSnapshot(t, dir) {
		t.Fatal("a refusal or a dry run changed the repository")
	}
}

// TestDocMessages gives fit, prep and release the same message rules.
func TestDocMessages(t *testing.T) {
	dir := docFixture(t)
	writeBuildFixture(t, filepath.Join(dir, "notes.md"), []byte("pending\n"), 0o644)
	before := pathSnapshot(t, dir)
	for _, message := range []string{"", "a|b", "a\r", "\nb", strings.Repeat("x", 79) + "é"} {
		docRun(t, dir, false, "fit", message)
		docRun(t, dir, false, "prep", "-n", "v1.0.0", message)
		docRun(t, dir, false, "prep", "v1.0.0", message)
		docRun(t, dir, false, "prep", "v26.12.14a", message)
		if out := docRun(t, dir, false, "v1.0.0", message, "--tree=wrong", "-y"); !strings.Contains(out, "release: message must") {
			t.Fatal("wrong release refusal", out)
		}
	}
	for _, args := range [][]string{{"prep", "-x", "v1.0.0", "update"}, {"prep", "v1.0.0"}, {"prep", "-B", "v1.0.0", "update"}, {"prep", "-h", "v1.0.0", "update"}, {"fit"}, {"v1.0.0", "update"}, {"v1.0.0", "update", "--tree=a", "--tree=b"}} {
		docExit(t, dir, 2, args...)
	}
	msg := strings.Repeat("x", 78) + "é"
	docRun(t, dir, true, "fit", msg)
	docRun(t, dir, true, "prep", "-n", "v1.0.0", msg)
	if before != pathSnapshot(t, dir) {
		t.Fatal("a refusal or a dry run changed the repository")
	}
}

// TestDocPlanCheck runs the plan.md check before any write, in a dry run too.
func TestDocPlanCheck(t *testing.T) {
	dir := docFixture(t)
	gitFixture(t, dir, "tag", "-a", "v0.9.0", "-m", "earlier release")
	// Make git status refresh a clean file's index entry unless optional locks are off.
	old := time.Unix(1000000000, 0)
	if err := os.Chtimes(filepath.Join(dir, "README.md"), old, old); err != nil {
		t.Fatal(err)
	}
	wide := planHead(1) + "- IE1: " + strings.Repeat("word ", 30) + "endx\n"
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(wide), 0o644)
	before := pathSnapshot(t, dir)
	for _, args := range [][]string{{"prep", "-n", "v1.0.0", "update"}, {"prep", "--dry-run", "v1.0.0", "update"}, {"prep", "v1.0.0", "update"}} {
		if out := docRun(t, dir, false, args...); !strings.Contains(out, "plan.md:") || strings.Contains(out, "changelog rows:") || strings.Contains(out, "Package complete") {
			t.Fatal(args, out)
		}
		if before != pathSnapshot(t, dir) {
			t.Fatalf("%q changed the repository after the plan check failed", args)
		}
	}
	appendFixtureLine(t, filepath.Join(dir, "README.md"), "See AC7 for the reason.")
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(0)), 0o644)
	before = pathSnapshot(t, dir)
	if out := docRun(t, dir, false, "prep", "v1.0.0", "update"); !strings.Contains(out, "bare identifier AC7") || before != pathSnapshot(t, dir) {
		t.Fatal(out)
	}
}

// TestDocRefusals lists what stops prep before any write.
func TestDocRefusals(t *testing.T) {
	refuse := func(t *testing.T, dir, want string, args ...string) {
		t.Helper()
		before := pathSnapshot(t, dir)
		if out := docRun(t, dir, false, args...); !strings.Contains(out, want) || before != pathSnapshot(t, dir) {
			t.Fatalf("%q: want %q, or a write: %s", args, want, out)
		}
	}
	prep := []string{"prep", "v1.0.0", "update"}
	t.Run("detached", func(t *testing.T) {
		dir := docFixture(t)
		gitFixture(t, dir, "checkout", "--detach", "-q")
		refuse(t, dir, "prep: HEAD is detached", prep...)
		refuse(t, dir, "release: HEAD is detached", "v1.0.0", "update", "--tree=wrong", "-y")
	})
	t.Run("branch", func(t *testing.T) {
		dir := docFixture(t)
		gitFixture(t, dir, "checkout", "-qb", "draft")
		refuse(t, dir, "prep: branch draft is not the release branch main", prep...)
		refuse(t, dir, "release: branch draft is not the release branch main", "v1.0.0", "update", "--tree=wrong", "-y")
	})
	t.Run("tags", func(t *testing.T) {
		dir := docFixture(t)
		gitFixture(t, dir, "tag", "-a", "v0.9.0", "-m", "earlier release")
		refuse(t, dir, "prep: nothing to release: HEAD is at v0.9.0", prep...)
		writeBuildFixture(t, filepath.Join(dir, "notes.md"), []byte("pending\n"), 0o644)
		refuse(t, dir, "prep: tag v0.9.0 already exists", "prep", "v0.9.0", "update")
		refuse(t, dir, "release: tag v0.9.0 already exists", "v0.9.0", "update", "--tree=wrong", "-y")
		docRun(t, dir, true, "prep", "-n", "v1.0.0", "update")
	})
	t.Run("changelog and plans", func(t *testing.T) {
		dir := docFixture(t)
		refuse(t, dir, "AC4 must select exactly one gavel/ac4-*.md file; found 0", "prep", "v1.0.0", "update AC4")
		appendFixtureLine(t, filepath.Join(dir, "CHANGELOG.md"), "| 1.0.0 | earlier |")
		refuse(t, dir, "already has a row for 1.0.0", prep...)
		writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte("# Changes\n"), 0o644)
		refuse(t, dir, "canonical changelog heading", prep...)
	})
}

// docFailingRemove puts an rm on PATH that cannot delete an AC file.
func docFailingRemove(t *testing.T) {
	t.Helper()
	real, err := os.Stat("/bin/rm")
	if err != nil || real.IsDir() {
		t.Skip("needs /bin/rm")
	}
	shim := "#!/bin/sh\ncase \"$*\" in *gavel/ac*) exit 1 ;; esac\nexec /bin/rm \"$@\"\n"
	t.Setenv("PATH", fakeBinDir(t, map[string]string{"rm": shim})+":"+os.Getenv("PATH"))
}

// TestDocRestore fails prep at the AC deletion, after the CHANGELOG write.
func TestDocRestore(t *testing.T) {
	dir := docFixture(t)
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-two words.md"), []byte("local plan"), 0o644)
	appendFixtureLine(t, filepath.Join(dir, "CHANGELOG.md"), "| 0.9.0 | local row |")
	writeBuildFixture(t, filepath.Join(dir, "notes"), []byte("unrelated"), 0o644)
	before := pathSnapshot(t, dir, ".git")
	out := docRun(t, dir, false, "prep", "v1.0.0", "update AC2")
	if strings.Contains(out, "it overwrites them") || before != pathSnapshot(t, dir, ".git") {
		t.Fatal("a failure before the writes changed files or printed a restore command", out)
	}
	docFailingRemove(t)
	out = docRun(t, dir, false, "prep", "v1.0.0", "update AC1")
	_, hint, found := strings.Cut(out, "it overwrites them:\n")
	if !found || !strings.Contains(out, "prep: delete ") || !strings.Contains(hint, "git --literal-pathspecs restore") || before == pathSnapshot(t, dir, ".git") {
		t.Fatal(out)
	}
	if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
		t.Fatalf("%s: %v %s", out, err, got)
	}
}

func TestDocReportFailure(t *testing.T) {
	dir := docFixture(t)
	before := pathSnapshot(t, dir, ".git")
	out, err := run(t, dir, "", "-c", "source ./build.sh\n_prep_emit_package_report() { return 1; }\nmain prep v1.0.0 update")
	_, hint, found := strings.Cut(out, "it overwrites them:\n")
	if !found || err == nil || before == pathSnapshot(t, dir, ".git") {
		t.Fatal(out, err)
	}
	if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
		t.Fatalf("%s: %v %s", out, err, got)
	}
}

// TestDocInterruptedPrep interrupts prep after its first write, at each later step.
func TestDocInterruptedPrep(t *testing.T) {
	for name, step := range map[string]string{"delete": "_prep_delete_ac_files", "verify": "_prep_plan_verify", "report": "_prep_emit_package_report"} {
		t.Run(name, func(t *testing.T) {
			dir := docFixture(t)
			writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-one.md"), []byte("local plan"), 0o644)
			before := pathSnapshot(t, dir, ".git")
			out, err := run(t, dir, "", "-c", "source ./build.sh\n"+step+`() { kill -TERM "$BASHPID"; }; main prep v1.0.0 'update AC1'`)
			_, hint, found := strings.Cut(out, "it overwrites them:\n")
			hint, _, _ = strings.Cut(hint, "\n")
			if !found || buildExitCode(t, err) != 143 || before == pathSnapshot(t, dir, ".git") {
				t.Fatal(out, err)
			}
			if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
				t.Fatalf("%s: %v %s", out, err, got)
			}
		})
	}
}

// TestDocRelease releases one prepared tree in each version form.
func TestDocRelease(t *testing.T) {
	for _, version := range []string{"v1.2.3", "v26.12.14a"} {
		t.Run(version, func(t *testing.T) {
			dir := docFixture(t)
			remote := docOrigin(t, dir)
			writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-one.md"), []byte("plan"), 0o644)
			msg := "#123 " + strings.Repeat("x", 69) + "é AC1"
			command := releaseCommand(t, docRun(t, dir, true, "prep", version, msg))
			base := revParse(t, dir, "HEAD")
			refuse := func(want string, args ...string) {
				t.Helper()
				out := docRun(t, dir, false, args...)
				if !strings.Contains(out, want) || strings.Contains(out, "Proceed") || revParse(t, dir, "HEAD") != base ||
					len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 || remoteRefs(t, remote) != "" {
					t.Fatalf("%q: want %q with no commit, tag or push: %s", args, want, out)
				}
			}
			refuse("--tree is missing", command[0], msg, "-y")
			refuse("differ", command[0], msg, "--tree="+base, "-y")
			gitFixture(t, dir, "checkout", "-qb", "other")
			refuse("not the release branch", append(command, "-y")...)
			gitFixture(t, dir, "checkout", "-q", "-")
			gitFixture(t, dir, "checkout", "--detach", "-q")
			refuse("release: HEAD is detached", append(command, "-y")...)
			gitFixture(t, dir, "checkout", "-q", "-")
			extra := filepath.Join(dir, "extra")
			writeBuildFixture(t, extra, []byte("changed"), 0o644)
			refuse("differ from the tree", append(command, "-y")...)
			if err := os.Remove(extra); err != nil {
				t.Fatal(err)
			}

			out := docRun(t, dir, true, append(command, "--yes")...)
			if !strings.Contains(out, "remote: origin\n") || strings.Contains(out, "command not found") {
				t.Errorf("release preview lacks the remote: %s", out)
			}
			head := revParse(t, dir, "HEAD")
			if !strings.Contains(out, "- git tag -a "+version+" -m ") || head == base || headMessage(t, dir) != msg ||
				"--tree="+revParse(t, dir, "HEAD^{tree}") != command[2] {
				t.Fatal(out)
			}
			kind := strings.TrimSpace(string(gitFixtureOutput(t, dir, "cat-file", "-t", version)))
			subject := strings.TrimSpace(string(gitFixtureOutput(t, dir, "tag", "--list", "--format=%(contents)", version)))
			if kind != "tag" || subject != msg || revParse(t, dir, version+"^{commit}") != head {
				t.Fatal("tag is not annotated with the message at HEAD", kind, subject)
			}
			refs := remoteRefs(t, remote)
			if revParse(t, remote, version+"^{commit}") != head || !strings.Contains(refs, "refs/tags/"+version+" "+revParse(t, dir, version)) ||
				!strings.Contains(refs, "refs/heads/main "+head) {
				t.Fatal("tag or branch not pushed", refs)
			}
			before := pathSnapshot(t, dir)
			if out := docRun(t, dir, false, append(command, "--yes")...); !strings.Contains(out, "tag "+version+" already exists") || before != pathSnapshot(t, dir) {
				t.Fatal(out)
			}
			if out := docRun(t, dir, false, "prep", "v99.0.0", "update"); !strings.Contains(out, "nothing to release: HEAD is at "+version) {
				t.Fatal(out)
			}
		})
	}
}

func TestDocCorruptRelease(t *testing.T) {
	testCorruptedRelease(t, func(t *testing.T, dir, version, message string) string {
		remote := prepareUnbornReleaseFixture(t, dir, version, message)
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), docMaster(t), 0o755)
		return remote
	})
}

// TestDocShared compares each shared part of the DOC master with the Rust
// master's, between the same marker lines, and checks the DOC names.
func TestDocShared(t *testing.T) {
	part := func(master []byte, begin, end string) string {
		t.Helper()
		_, rest, found := strings.Cut(string(master), "\n"+begin)
		body, _, closed := strings.Cut(rest, end+"\n")
		if !found || !closed || body == "" {
			t.Fatalf("missing part %q to %q", begin, end)
		}
		return body
	}
	doc, rust := docMaster(t), rustMaster(t)
	for begin, end := range map[string]string{
		"# --- bare identifier scan ---": "# --- end bare identifier scan ---",
		"# --- plan.md check":            "# --- end plan.md check ---",
		"# --- CHANGELOG checks":         "# --- end CHANGELOG checks ---",
		"# --- AC cleanup":               "# --- end AC cleanup ---",
		"# --- release core":             "# --- end release core ---",
		"# --- end release core ---":     "  _validate_release_message fit \"$1\"\n}",
	} {
		if part(doc, begin, end) != part(rust, begin, end) {
			t.Errorf("shared part %q differs from the Rust master", begin)
		}
	}
	lower := strings.ToLower(string(doc))
	for _, word := range []string{"govna", "cargo", "swift", "child repositories (identical"} {
		if strings.Contains(lower, word) {
			t.Errorf("DOC master holds %q", word)
		}
	}
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), doc, 0o755)
	if out, err := run(t, dir, "", "-n", "./build.sh"); err != nil {
		t.Fatal(err, out)
	}
}

func TestDocDocs(t *testing.T) {
	readme := string(mustRead(t, "../README.md"))
	_, move, found := strings.Cut(readme, "\n## Moving from Govna\n")
	move, _, _ = strings.Cut(move, "\n## ")
	if !found || !strings.Contains(readme, "`gavel init doc`") || strings.Contains(readme, "DOC still needs") {
		t.Fatal("README does not cover DOC adoption")
	}
	for _, want := range []string{"`canon/doc/AGENTS.md`", "`canon/doc/gavel/editing-guidelines.md`", "`canon/gavel/ac-template.md`", "`canon/doc/build.sh`", "`gavel/editing-cycle.md`", "`gavel/release.md`"} {
		if !strings.Contains(move, want) {
			t.Fatalf("Moving from Govna lacks %s", want)
		}
	}
}
