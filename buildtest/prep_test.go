package buildtest

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Multiline tags reproduce the bug. Keep the existing refusals for leading
// zeroes and prereleases. TestPrepIsBookkeepingOnly covers a valid tag.
func TestRejectInvalidVersionTags(t *testing.T) {
	t.Parallel()
	for _, tag := range []string{"v1.2.3\nextra", "vextra\n1.2.3", "v1.2.3\n", "v01.2.3", "v1.2.3-rc1"} {
		t.Run(fmt.Sprintf("%q", tag), func(t *testing.T) {
			checkVersionRefusal(t, tag, "", "strict vMAJOR.MINOR.PATCH")
		})
	}
}

// TestPrepIsBookkeepingOnly checks that prep runs no Go tool, bumps the
// version, adds the CHANGELOG row, deletes the named AC, makes no commit or
// tag, and prints a release command that the shell reads back unchanged.
func TestPrepIsBookkeepingOnly(t *testing.T) {
	t.Parallel()
	dir := writeGoPrepBookkeepingFixture(t)
	head := gitFixtureOutput(t, dir, "rev-parse", "HEAD")
	const message = "AC29 $HOME `uname` 'quoted'"
	trace := filepath.Join(t.TempDir(), "go.trace")
	cmd := exec.Command(bash5, "./build.sh", "prep", "v1.2.3", message)
	cmd.Dir = dir
	cmd.Env = append(environWithout(t, sandboxMarker), "NO_COLOR=1", "TERM=dumb", "FAKE_TRACE="+trace,
		"PATH="+fakeBinDir(t, map[string]string{"go": "#!/bin/bash\nprintf '%s\\n' \"$*\" >>\"$FAKE_TRACE\"\nexit 97\n"})+":"+getVar(t, "PATH"))
	raw, err := cmd.CombinedOutput()
	out := string(raw)
	if err != nil {
		t.Fatalf("prep: %v:\n%s", err, out)
	}
	if _, err := os.Stat(trace); !os.IsNotExist(err) {
		t.Fatalf("prep ran a Go tool: %s", mustRead(t, trace))
	}
	if strings.Contains(out, "grep:") {
		t.Fatalf("prep leaked a grep diagnostic:\n%s", out)
	}
	if got := string(mustRead(t, filepath.Join(dir, "cmd/widget/main.go"))); !strings.Contains(got, `programVersion = "1.2.3"`) {
		t.Fatalf("prepared version=%s", got)
	}
	if changelog := string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))); !strings.Contains(changelog, "| Unreleased | |\n| 1.2.3 | "+message+" |\n") {
		t.Fatalf("prepared changelog=%s", changelog)
	}
	if _, err := os.Stat(filepath.Join(dir, "gavel/ac29-fixture.md")); !os.IsNotExist(err) {
		t.Fatalf("released AC remains: %v", err)
	}
	if !bytes.Equal(gitFixtureOutput(t, dir, "rev-parse", "HEAD"), head) || len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 {
		t.Fatal("prep made a commit or a tag")
	}
	var command string
	for line := range strings.SplitSeq(out, "\n") {
		if after, ok := strings.CutPrefix(line, "./build.sh "); ok {
			command = after
		}
	}
	probe := exec.Command(bash5, "-c", `eval "set -- $REPRO"; printf '%s\n%s\n%s\n%s\n' "$#" "$1" "$2" "$3"`)
	probe.Env = append(environWithout(t), "REPRO="+command)
	if decoded, err := probe.CombinedOutput(); err != nil || string(decoded) != "3\nv1.2.3\n"+message+"\n--tree="+preparedTree(t, dir)+"\n" {
		t.Fatalf("release command %q decoded=%q err=%v", command, decoded, err)
	}
	if out, err := run(t, dir, "", "./build.sh", "prep", "--no-build", "v1.2.4", "AC29 again"); err == nil || !strings.Contains(out, "unsupported prep option") {
		t.Fatalf("retired prep option accepted: %v: %s", err, out)
	}
	for _, bad := range []struct{ message, want string }{
		{"AC29 bad | cell", "one Markdown table cell"},
		{`AC29 bad \| cell`, "one Markdown table cell"},
		{"AC29 first\nsecond", "one line"},
	} {
		if out, err := run(t, dir, "", "./build.sh", "prep", "v1.2.4", bad.message); err == nil || !strings.Contains(out, bad.want) {
			t.Fatalf("unsafe message %q accepted: %v: %s", bad.message, err, out)
		}
	}
	if out, err := run(t, dir, "", "./build.sh", "prep", "v26.12.08a", "AC29 dated"); err == nil || !strings.Contains(out, `prep: version must match strict vMAJOR.MINOR.PATCH: "v26.12.08a"`) {
		t.Fatalf("dated version accepted: %v: %s", err, out)
	}
}

// TestPrepReleasesDirectChanges checks a message with no AC reference: prep
// deletes no AC file and ends with the Package report.
func TestPrepReleasesDirectChanges(t *testing.T) {
	t.Parallel()
	dir := writeGoPrepBookkeepingFixture(t)
	const message = "fix help typo"
	before := gitState(t, dir)
	out, err := run(t, dir, "", "./build.sh", "prep", "v1.2.3", message, "--dry-run")
	if err != nil || !strings.Contains(out, "AC deletions:\n") || !strings.Contains(out, "prep command:") || gitState(t, dir) != before {
		t.Fatalf("dry run without AC references: %v:\n%s", err, out)
	}
	out, err = run(t, dir, "", "./build.sh", "prep", "v1.2.3", message)
	if err != nil || !strings.HasSuffix(out, "\nPackage complete: v1.2.3, first release because <reason>.\n\nRun below to release:\n./build.sh v1.2.3 'fix help typo' --tree="+preparedTree(t, dir)+"\n") {
		t.Fatalf("prep without AC references: %v:\n%s", err, out)
	}
	if changelog := string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))); !strings.Contains(changelog, "| Unreleased | |\n| 1.2.3 | "+message+" |\n") {
		t.Fatalf("prepared changelog=%s", changelog)
	}
	if _, err := os.Stat(filepath.Join(dir, "gavel/ac29-fixture.md")); err != nil {
		t.Fatalf("prep touched an unreferenced AC file: %v", err)
	}
}

func TestPrepSelectsCompositeACReferences(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	for _, name := range []string{"ac70-first.md", "ac71-second.md", "ac72-unrelated.md"} {
		writeBuildFixture(t, filepath.Join(dir, "gavel", name), []byte("fixture\n"), 0o644)
	}
	for _, tc := range []struct{ message, want string }{
		{"AC71+AC70+AC71 delivered result", "refs:\n70\n71\nfiles:\ngavel/ac70-first.md\ngavel/ac71-second.md\n"},
		{"fix help typo", "refs:\n\nfiles:\n"},
		// An AC number glued to a letter, digit, or underscore is part of a word.
		{"Fix MAC12 decoding, AC70", "refs:\n70\nfiles:\ngavel/ac70-first.md\n"},
		{"Rename AC70x and AC71_old", "refs:\n\nfiles:\n"},
		{"Fix the café menu →AC70", "refs:\n70\nfiles:\ngavel/ac70-first.md\n"},
	} {
		// A UTF-8 locale, as in a user's shell, makes byte tools refuse a non-ASCII message.
		out, err := run(t, dir, "", "-c", `export LC_ALL=en_US.UTF-8
source ./build.sh
refs=$(_prep_parse_ac_refs "$1")
printf 'refs:\n%s\nfiles:\n' "$refs"
_prep_find_ac_files "$PWD" "$refs" | sed "s|$PWD/||"
_prep_validate_ac_selection "$PWD" "$refs" "$(_prep_find_ac_files "$PWD" "$refs")"
`, "_", tc.message)
		if err != nil || out != tc.want {
			t.Fatalf("%q: %v\ngot:\n%s\nwant:\n%s", tc.message, err, out, tc.want)
		}
	}
}

// TestPrepDeletesACAndReportsClass checks that prep deletes the named AC once,
// reports it, and ends with the Package report for the class against the last
// tag, while a dry run ends with the release command and no report.
func TestPrepDeletesACAndReportsClass(t *testing.T) {
	t.Parallel()
	const message = "AC29 Ship it's"
	const command = "./build.sh v1.1.0 'AC29 Ship it'\\''s'"
	dir := writeGoPrepBookkeepingFixture(t)
	gitFixture(t, dir, "tag", "v1.0.0")
	gitFixture(t, dir, "commit", "-q", "--allow-empty", "-m", "after the tag")
	dry, err := run(t, dir, "", "./build.sh", "prep", "--dry-run", "v1.1.0", message)
	if err != nil || !strings.HasSuffix(dry, "\nprep command:\n  "+strings.Replace(command, "./build.sh ", "./build.sh prep ", 1)+"\n") || strings.Contains(dry, "Package complete:") {
		t.Fatalf("dry run: %v:\n%s", err, dry)
	}
	out, err := run(t, dir, "", "./build.sh", "prep", "v1.1.0", message)
	if err != nil || !strings.HasSuffix(out, "\nPackage complete: v1.1.0, MINOR because <reason>.\n\nRun below to release:\n"+command+" --tree="+preparedTree(t, dir)+"\n") {
		t.Fatalf("prep: %v:\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "gavel", "ac29-fixture.md")); !os.IsNotExist(err) || strings.Count(out, "prep: deleted ") != 1 || !regexp.MustCompile(`(?m)^prep: deleted /\S+/gavel/ac29-fixture\.md$`).MatchString(out) {
		t.Fatalf("prep did not delete and report the AC once: %v\n%s", err, out)
	}
	for _, tc := range []struct{ tag, version, class string }{
		{"v1.2.3", "v2.0.0", "MAJOR"},
		{"v1.2.3", "v1.3.0", "MINOR"},
		{"v1.2.3", "v1.2.4", "PATCH"},
		{"", "v1.0.0", "first release"},
		{"release-1", "v1.0.0", "first release"},
		{"v1.2.3", "v26.12.08a", "dated release"},
		{"v1.2.3", "v18446744073709551617.3.0", "MAJOR"},
		{"v1.02.3", "v1.2.4", "first release"},
	} {
		dir := t.TempDir()
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
		gitCommitAll(t, dir)
		if tc.tag != "" {
			gitFixture(t, dir, "tag", tc.tag)
		}
		out, err := run(t, dir, "", "-c", "source ./build.sh\n_prep_after_tree=TREE\n_prep_emit_package_report \"$1\" \"$2\"\n", "_", tc.version, "it's ready")
		if want := "\nPackage complete: " + tc.version + ", " + tc.class + " because <reason>.\n\nRun below to release:\n./build.sh " + tc.version + " 'it'\\''s ready' --tree=TREE\n"; err != nil || out != want {
			t.Errorf("tag %q version %s: %v\ngot  %q\nwant %q", tc.tag, tc.version, err, out, want)
		}
	}
}

func TestPrepGuardsModuleMajorVersion(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, module, version, required string }{
		{"second major without suffix", "example.com/tool", "v2.0.0", "example.com/tool/v2"},
		{"third major with second suffix", "example.com/tool/v2", "v3.0.0", "example.com/tool/v3"},
		{"second major with suffix", "example.com/tool/v2", "v2.0.0", ""},
		{"first major without suffix", "example.com/tool", "v1.4.0", ""},
		{"second major without a go.mod", "", "v2.0.0", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := writeGoModuleFixture(t, tc.module, map[string]string{"tool": "1.0.0"})
			before := gitState(t, dir)
			for _, dry := range []bool{true, false} {
				args := []string{"./build.sh", "prep", tc.version, "guard the module path"}
				if dry {
					args = append(args, "-n")
				}
				out, err := run(t, dir, "", args...)
				if tc.required == "" {
					if err != nil || strings.Contains(out, "requires go.mod module path") {
						t.Fatalf("prep rejected %s for module %q: %v: %s", tc.version, tc.module, err, out)
					}
					continue
				}
				for _, want := range []string{
					"prep: tag " + tc.version + " requires go.mod module path " + tc.required + "; go.mod declares " + tc.module + "\n",
					"set the go.mod module line to " + tc.required,
					"go install " + tc.module + "/...@latest still resolves",
				} {
					if err == nil || !strings.Contains(out, want) {
						t.Fatalf("dry=%v: guard output omits %q: %v:\n%s", dry, want, err, out)
					}
				}
				if gitState(t, dir) != before {
					t.Fatal("rejected prep changed the fixture")
				}
			}
			if want := fmt.Sprintf("programVersion = %q", strings.TrimPrefix(tc.version, "v")); tc.required == "" && !strings.Contains(string(mustRead(t, filepath.Join(dir, "cmd/tool/main.go"))), want) {
				t.Fatalf("prep did not write %s", want)
			}
		})
	}
	t.Run("primary utility", func(t *testing.T) {
		t.Parallel()
		dir := writeGoModuleFixture(t, "example.com/tool/v2", map[string]string{"tool": "1.9.0", "helper": "0.3.0"})
		out, err := run(t, dir, "", "./build.sh", "prep", "v2.0.0", "keep the primary utility")
		if err != nil || !strings.Contains(out, "primary cmd/tool/main.go bumped") {
			t.Fatalf("prep: %v: %s", err, out)
		}
		if !strings.Contains(string(mustRead(t, filepath.Join(dir, "cmd/tool/main.go"))), `programVersion = "2.0.0"`) ||
			!strings.Contains(string(mustRead(t, filepath.Join(dir, "cmd/helper/main.go"))), `programVersion = "0.3.0"`) {
			t.Fatal("prep did not bump only the primary utility")
		}
	})
}

// TestPrepRefusals checks each refusal: prep fails with its message, leaves no
// temp state, and, where it stops before any write, leaves the version,
// CHANGELOG, and AC file as they were.
func TestPrepRefusals(t *testing.T) {
	t.Parallel()
	asUser := func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignores unreadable and read-only fixtures")
		}
	}
	wrap := func(fn, extra string) string {
		return `eval "$(declare -f ` + fn + ` | sed '1s/` + fn + `/_original/')"
` + fn + `() { _original "$@"; ` + extra + `; }
`
	}
	for _, tc := range []struct {
		name, message string
		setup         func(t *testing.T, dir string)
		probe, want   string
		unchanged     bool
		// restores marks a failure after prep began writing: prep prints a
		// restore command, and running it brings back every planned file.
		restores bool
		acGone   bool // prep deleted the AC file before it failed
	}{
		{name: "named AC without a file", message: "AC31 fix",
			want: "prep: AC31 must select exactly one gavel/ac31-*.md file; found 0", unchanged: true},
		{name: "nothing to release", setup: func(t *testing.T, dir string) {
			gitFixture(t, dir, "tag", "v1.2.2")
		}, want: "prep: nothing to release: HEAD is at v1.2.2 and working tree is clean", unchanged: true},
		{name: "nothing to release, annotated tag", setup: func(t *testing.T, dir string) {
			gitFixture(t, dir, "tag", "-a", "-m", "v1.2.2", "v1.2.2")
		}, want: "prep: nothing to release: HEAD is at v1.2.2 and working tree is clean", unchanged: true},
		{name: "outside Git", setup: func(t *testing.T, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, ".git")); err != nil {
				t.Fatal(err)
			}
		}, want: "prep: not inside a Git work tree; run it from the repository", unchanged: true},
		{name: "branch other than main", setup: func(t *testing.T, dir string) {
			gitFixture(t, dir, "checkout", "-q", "-b", "feature")
		}, want: "prep: branch feature is not the release branch main; check out main and rerun", unchanged: true},
		// origin's default branch, when Git records one, is the release branch.
		{name: "branch other than origin's default", setup: func(t *testing.T, dir string) {
			gitFixture(t, dir, "update-ref", "refs/remotes/origin/trunk", "HEAD")
			gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
		}, want: "prep: branch main is not the release branch trunk; check out trunk and rerun", unchanged: true},
		{name: "capture fails", setup: func(t *testing.T, dir string) {
			asUser(t)
			locked := filepath.Join(dir, "notes/locked.txt")
			writeBuildFixture(t, locked, []byte("unreadable\n"), 0o644)
			if err := os.Chmod(locked, 0); err != nil {
				t.Fatal(err)
			}
		}, want: "prep: capture candidate files in temporary index failed", unchanged: true},
		{name: "AC delete fails", setup: func(t *testing.T, dir string) {
			asUser(t)
			gavel := filepath.Join(dir, "gavel")
			if err := os.Chmod(gavel, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(gavel, 0o755) })
		}, want: "/gavel/ac29-fixture.md: failed", restores: true},
		// The AC file is untracked, with content no commit holds, as when it
		// was written in this batch.
		{name: "unexpected path after writes", setup: func(t *testing.T, dir string) {
			gitFixture(t, dir, "rm", "-q", "--cached", "gavel/ac29-fixture.md")
			gitFixture(t, dir, "commit", "-qm", "untrack the AC file")
			writeBuildFixture(t, filepath.Join(dir, "gavel/ac29-fixture.md"), []byte("written in this batch\n"), 0o644)
		}, probe: wrap("_prep_apply_changelog_insert", `printf 'unexpected\n' >> notes.txt`),
			want: "resulting paths differ from the planned transformations", restores: true, acGone: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := writeGoPrepBookkeepingFixture(t)
			writeBuildFixture(t, filepath.Join(dir, "notes.txt"), []byte("unchanged\n"), 0o644)
			gitFixture(t, dir, "add", "notes.txt")
			gitFixture(t, dir, "commit", "-qm", "notes")
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			message := tc.message
			if message == "" {
				message = "AC29 Ship it"
			}
			main, changelog := mustRead(t, filepath.Join(dir, "cmd/widget/main.go")), mustRead(t, filepath.Join(dir, "CHANGELOG.md"))
			acFile := mustRead(t, filepath.Join(dir, "gavel/ac29-fixture.md"))
			tmpRoot := filepath.Join(t.TempDir(), "tmp")
			if err := os.Mkdir(tmpRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			out, err := run(t, dir, "", "-c", "export TMPDIR="+shellQuote(tmpRoot)+"\nsource ./build.sh\n_color_init\n"+tc.probe+`prep_main v1.2.3 "$1"`+"\n", "_", message)
			if err == nil || !strings.Contains(out, tc.want) || strings.Contains(out, "Run below to release:") || strings.Contains(out, "Package complete:") {
				t.Fatalf("prep did not refuse with %q: %v\n%s", tc.want, err, out)
			}
			assertEmptyDir(t, tmpRoot)
			restore := strings.Index(out, "\n  git --literal-pathspecs restore ")
			if (restore >= 0) != tc.restores {
				t.Fatalf("restore command printed=%v, want %v:\n%s", restore >= 0, tc.restores, out)
			}
			if tc.restores {
				if bytes.Equal(mustRead(t, filepath.Join(dir, "cmd/widget/main.go")), main) {
					t.Fatal("prep failed before it changed the version, so the restore proves nothing")
				}
				if _, err := os.Stat(filepath.Join(dir, "gavel/ac29-fixture.md")); tc.acGone != os.IsNotExist(err) {
					t.Fatalf("AC file gone=%v before the restore, want %v", os.IsNotExist(err), tc.acGone)
				}
				if err := os.Chmod(filepath.Join(dir, "gavel"), 0o755); err != nil {
					t.Fatal(err)
				}
				command, _, _ := strings.Cut(out[restore+3:], "\n")
				if got, err := run(t, dir, "", "-c", command); err != nil {
					t.Fatalf("%s: %v: %s", command, err, got)
				}
				tc.unchanged = true
			}
			if tc.unchanged && (!bytes.Equal(mustRead(t, filepath.Join(dir, "cmd/widget/main.go")), main) ||
				!bytes.Equal(mustRead(t, filepath.Join(dir, "CHANGELOG.md")), changelog)) {
				t.Fatal("refused prep changed the version or CHANGELOG")
			}
			if got, err := os.ReadFile(filepath.Join(dir, "gavel/ac29-fixture.md")); tc.unchanged && (err != nil || !bytes.Equal(got, acFile)) {
				t.Fatalf("refused prep removed or changed the AC file: %v: %q", err, got)
			}
		})
	}
}

// TestPrepDryRunWritesNoGitObjects gives the dry run uncommitted content that a
// tree capture would add to the object store; only .git/index may change.
func TestPrepDryRunWritesNoGitObjects(t *testing.T) {
	t.Parallel()
	dir := writeGoPrepBookkeepingFixture(t)
	writeBuildFixture(t, filepath.Join(dir, "notes/pending.txt"), []byte("uncommitted\n"), 0o644)
	gitDir := filepath.Join(dir, ".git")
	gitBefore, workBefore := pathSnapshot(t, gitDir, "index"), pathSnapshot(t, dir, ".git")
	for _, flag := range []string{"--dry-run", "-n"} {
		out, err := run(t, dir, "", "./build.sh", "prep", flag, "v1.2.3", "AC29 dry run")
		if err != nil || !strings.Contains(out, "prep command:") {
			t.Fatalf("prep %s: %v: %s", flag, err, out)
		}
		if pathSnapshot(t, gitDir, "index") != gitBefore || pathSnapshot(t, dir, ".git") != workBefore {
			t.Fatalf("prep %s changed files or Git objects", flag)
		}
	}
}
