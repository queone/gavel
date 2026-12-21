package build

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"
)

// newPrepFix is a DOC repository ready for prep: the canonical CHANGELOG and
// plan.md, committed unless commit is false, with the fake git on PATH.
func newPrepFix(t *testing.T, commit bool) *relFix {
	t.Helper()
	f := newRelFix(t, "unborn", "v1.0.0", "unused")
	writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog, "plan.md": planHead})
	if commit {
		f.commitAll(t)
	}
	return f
}

// commitAll commits every file, with no background maintenance.
func (f *relFix) commitAll(t *testing.T) {
	t.Helper()
	git(t, f.dir, "add", "-A")
	git(t, f.dir, "-c", "maintenance.auto=false", "-c", "gc.auto=0", "commit", "-qm", "fixture")
}

// inTime runs fn and fails the test when fn still runs after 10 seconds, as
// a read that waits on a pipe would.
func inTime(t *testing.T, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("still running after 10 seconds")
	}
}

// fifoRegistry replaces the registry in dir with a named pipe that no
// process writes to.
func fifoRegistry(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, registry)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(path, 0o644); err != nil {
		t.Fatal(err)
	}
}

// notRegular is the line a registry that is not a regular file prints.
const notRegular = "build: gavel/children.txt is not a regular file; replace it with a regular file that lists the children\n"

// releasedChild makes dir a Git repository whose one commit holds every file
// in it, with an ignore rule for ignored.txt and the tag v1.0.0, so the child
// state check finds it unchanged.
func releasedChild(t *testing.T, dir string) {
	t.Helper()
	writeFiles(t, dir, map[string]string{".gitignore": "ignored.txt\n"})
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", "child")
	git(t, dir, "tag", "v1.0.0")
}

// prep runs gavel build prep with args and extra environment.
func (f *relFix) prep(t *testing.T, extra []string, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	b := fixtureBuilder(f.dir, append(slices.Clone(f.env), extra...), &stdout, &stderr)
	stdin, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	b.stdin = stdin
	code := b.main("v1.0.0", append([]string{"v1.0.0", "prep"}, args...))
	return stdout.String(), stderr.String(), code
}

// restore runs the restore commands that prep printed on stderr: each
// indented line after the notice, as Rust prep adds one for Cargo.lock.
func (f *relFix) restore(t *testing.T, errOut string) {
	t.Helper()
	_, rest, found := strings.Cut(errOut, "it overwrites them:\n")
	if !found {
		t.Fatalf("no restore command:\n%s", errOut)
	}
	var commands []string
	for line := range strings.SplitSeq(rest, "\n") {
		command, ok := strings.CutPrefix(line, "  ")
		if !ok {
			break
		}
		commands = append(commands, command)
	}
	hint := strings.Join(commands, "\n")
	cmd := exec.Command("sh", "-ec", hint)
	cmd.Dir, cmd.Env = f.dir, fixtureEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v %s", hint, err, out)
	}
}

func (f *relFix) changelog(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestDocPrepClasses prepares a release of each class, before the first
// commit too, and checks that the dry run changes nothing and that prep runs
// no go.
func TestDocPrepClasses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, tag, version, class string }{
		{"first", "", "v1.0.0", "first release"},
		{"unborn", "", "v1.0.0", "first release"},
		{"major", "v1.2.3", "v2.0.0", "MAJOR"},
		{"minor", "v1.2.3", "v1.3.0", "MINOR"},
		{"patch", "v1.2.3", "v1.2.4", "PATCH"},
		{"dated", "v1.2.3", "v26.12.14a", "dated release"},
		{"after dated", "v26.12.14a", "v1.0.0", "first release"},
		{"other tag", "release-1", "v1.0.0", "first release"},
		{"huge major", "v1.2.3", "v18446744073709551617.3.0", "MAJOR"},
		{"leading zero tag", "v1.02.3", "v1.2.4", "first release"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, tc.name != "unborn")
			trace := filepath.Join(t.TempDir(), "go")
			writeFiles(t, f.bin, map[string]string{"go": "#!/bin/sh\necho go >>\"" + trace + "\"\nexit 91\n"})
			if err := os.Chmod(filepath.Join(f.bin, "go"), 0o755); err != nil {
				t.Fatal(err)
			}
			const older = "| 0.0.1 | Start |\n"
			writeFiles(t, f.dir, map[string]string{"gavel/ac3-guide.md": "plan\n", "gavel/ac12-notes.md": "notes\n",
				"gavel/ac4-other.md": "other\n", "CHANGELOG.md": relChangelog + older})
			if tc.tag != "" {
				git(t, f.dir, "tag", tc.tag)
				f.commitAll(t)
			}
			const message = "Add Sam's guide (AC3, AC12)"
			before := f.state(t)
			// The files sort by name, so ac12 comes first.
			acs := []string{filepath.Join(f.dir, "gavel", "ac12-notes.md"), filepath.Join(f.dir, "gavel", "ac3-guide.md")}
			for _, flag := range []string{"-n", "--dry-run"} {
				out, errOut, code := f.prep(t, nil, flag, tc.version, message)
				want := "changelog rows:\n  CHANGELOG.md: | " + tc.version[1:] + " | " + message + " |\n" +
					"delete completed AC: " + acs[0] + "\ndelete completed AC: " + acs[1] + "\n"
				if code != 0 || errOut != "" || !strings.HasSuffix(out, want) || f.state(t) != before {
					t.Fatalf("%s: exit %d, or a change:\n%s%s", flag, code, out, errOut)
				}
			}
			out, errOut, code := f.prep(t, nil, tc.version, message)
			want := "prep: deleted " + acs[0] + "\nprep: deleted " + acs[1] + "\n\nPackage complete: " + tc.version + ", " + tc.class + " because <reason>.\n\n" +
				"Run below to release:\n./build.sh " + tc.version + " 'Add Sam'\\''s guide (AC3, AC12)' --tree=" + f.tree(t) + "\n"
			if code != 0 || errOut != "" || !strings.HasSuffix(out, want) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			if f.changelog(t) != relChangelog+"| "+tc.version[1:]+" | "+message+" |\n"+older {
				t.Fatal(f.changelog(t))
			}
			for _, ac := range acs {
				if _, err := os.Lstat(ac); !os.IsNotExist(err) {
					t.Fatal("an AC file remains", ac)
				}
			}
			if _, err := os.Stat(filepath.Join(f.dir, "gavel", "ac4-other.md")); err != nil {
				t.Fatal("prep deleted an AC file the message does not name")
			}
			if _, err := os.Stat(trace); !os.IsNotExist(err) {
				t.Fatal("prep ran go")
			}
			if left, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-prep.*")); len(left) != 0 {
				t.Fatal("temporary folder left", left)
			}
		})
	}
}

// TestDocPrepArguments checks help and argument errors.
func TestDocPrepArguments(t *testing.T) {
	t.Parallel()
	// The Bash prep_usage text, kept apart from prepUsage.
	const usage = "./build.sh prep [options] VERSION \"release message\"\n\n" +
		"Stages a release by inserting a CHANGELOG row and deleting completed AC files,\n" +
		"then prints the release command. It runs the Markdown checks before any write.\n\n" +
		"VERSION is vMAJOR.MINOR.PATCH or dated vYY.MM.DDa (a to z orders one day).\n\n" +
		"  -h, -?, --help   show this help\n" +
		"  --dry-run, -n    print intended writes without modifying the working tree\n\n" +
		"Release message must be 80 bytes or fewer.\n"
	f := newPrepFix(t, true)
	before := f.state(t)
	for _, args := range [][]string{nil, {"-h"}, {"-?"}, {"--help"}} {
		if out, errOut, code := f.prep(t, nil, args...); code != 0 || out != usage || errOut != "" {
			t.Fatalf("%q: exit %d:\n%s%s", args, code, out, errOut)
		}
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-h", "v1.0.0", "update"}, "help flags must be used by themselves\n"},
		{[]string{"-n", "--help"}, "help flags must be used by themselves\n"},
		{[]string{"-x", "v1.0.0", "update"}, "unsupported prep option \"-x\"\n"},
		{[]string{"--tree=a", "v1.0.0", "update"}, "unsupported prep option \"--tree=a\"\n"},
		{[]string{"v1.0.0"}, "usage: prep VERSION \"release message\"\n"},
		{[]string{"-n", "v1.0.0", "update", "more"}, "usage: prep VERSION \"release message\"\n"},
	} {
		if out, errOut, code := f.prep(t, nil, tc.args...); code != 2 || errOut != tc.want || out != "" {
			t.Fatalf("%q: exit %d:\n%s%s", tc.args, code, out, errOut)
		}
	}
	if f.state(t) != before {
		t.Fatal("an argument error changed the repository")
	}
}

// TestDocPrepRefusals stops prep before any write with exit 1, the Bash
// message and no change.
func TestDocPrepRefusals(t *testing.T) {
	t.Parallel()
	const rule = "prep: version must match strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa\n"
	for _, tc := range []struct {
		name, want string
		setup      func(t *testing.T, f *relFix)
		args       []string
	}{
		{"link", "prep: CHANGELOG.md is a symbolic link; use a regular file for CHANGELOG.md\n", func(t *testing.T, f *relFix) {
			target := filepath.Join(t.TempDir(), "changes.md")
			writeFiles(t, filepath.Dir(target), map[string]string{"changes.md": relChangelog})
			if err := os.Remove(filepath.Join(f.dir, "CHANGELOG.md")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(f.dir, "CHANGELOG.md")); err != nil {
				t.Fatal(err)
			}
		}, nil},
		{"version", rule, nil, []string{"v01.2.3", "update"}},
		{"dated version", rule, nil, []string{"v26.13.01a", "update"}},
		{"message", "prep: message must be non-empty\n", nil, []string{"v1.0.0", ""}},
		{"long message", "prep: message must be 80 bytes or fewer (got 81)\n", nil, []string{"v1.0.0", strings.Repeat("x", 79) + "é"}},
		{"work tree", "prep: run from the root of a Git work tree\n", func(t *testing.T, f *relFix) {
			if err := os.Rename(filepath.Join(f.dir, ".git"), filepath.Join(t.TempDir(), "git")); err != nil {
				t.Fatal(err)
			}
		}, nil},
		{"tag", "prep: tag v1.0.0 already exists\n", func(t *testing.T, f *relFix) {
			git(t, f.dir, "tag", "v1.0.0")
			writeFiles(t, f.dir, map[string]string{"notes.md": "pending\n"})
		}, nil},
		{"detached", "prep: HEAD is detached; check out the release branch and rerun the prep command\n", func(t *testing.T, f *relFix) {
			git(t, f.dir, "checkout", "-q", "--detach")
		}, nil},
		{"branch", "prep: branch draft is not the release branch main; check out main and rerun\n", func(t *testing.T, f *relFix) {
			git(t, f.dir, "checkout", "-qb", "draft")
		}, nil},
		{"clean tag", "prep: nothing to release: HEAD is at v0.9.0 and working tree is clean\n", func(t *testing.T, f *relFix) {
			git(t, f.dir, "tag", "-a", "v0.9.0", "-m", "earlier")
		}, nil},
		{"missing changelog", "prep: no canonical CHANGELOG.md target was found\n", func(t *testing.T, f *relFix) {
			if err := os.Remove(filepath.Join(f.dir, "CHANGELOG.md")); err != nil {
				t.Fatal(err)
			}
		}, nil},
		{"changelog shape", "prep: CHANGELOG.md does not use the canonical changelog heading and two-column table shape\n", func(t *testing.T, f *relFix) {
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": "# Changes\n"})
		}, nil},
		{"changelog row", "prep: CHANGELOG.md already has a row for 1.0.0 (prep is not idempotent on CHANGELOG)\n", func(t *testing.T, f *relFix) {
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "|  1.0.0 | earlier |\n"})
		}, nil},
		{"no plan", "prep: AC4 must select exactly one gavel/ac4-*.md file; found 0\n", nil, []string{"v1.0.0", "update AC4"}},
		{"two plans", "prep: AC4 must select exactly one gavel/ac4-*.md file; found 2\n", func(t *testing.T, f *relFix) {
			writeFiles(t, f.dir, map[string]string{"gavel/ac4-a.md": "a", "gavel/ac4-b.md": "b"})
		}, []string{"v1.0.0", "update AC4"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			if tc.setup != nil {
				tc.setup(t, f)
			}
			args := tc.args
			if args == nil {
				args = []string{"v1.0.0", "update"}
			}
			before := f.state(t)
			for _, dry := range []bool{true, false} {
				all := args
				if dry {
					all = append([]string{"-n"}, args...)
				}
				out, errOut, code := f.prep(t, nil, all...)
				if code != 1 || errOut != tc.want || strings.Contains(out, "changelog rows:") || f.state(t) != before {
					t.Fatalf("%q: exit %d, or a change:\n%s%s", all, code, out, errOut)
				}
			}
		})
	}
	t.Run("plan before bare identifier", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		writeFiles(t, f.dir, map[string]string{"plan.md": planHead + "- IE1: See →\n", "README.md": "See AC7.\n"})
		before := f.state(t)
		out, errOut, code := f.prep(t, nil, "v1.0.0", "update")
		if code != 1 || !strings.Contains(out, "\n    plan.md:11: line ends with →") || errOut != "plan.md check found 2 issue(s)\n" || strings.Contains(out, "AC7") || f.state(t) != before {
			t.Fatalf("exit %d:\n%s%q", code, out, errOut)
		}
		writeFiles(t, f.dir, map[string]string{"plan.md": planHead})
		out, errOut, code = f.prep(t, nil, "v1.0.0", "update")
		if code != 1 || !strings.Contains(out, "README.md:1: bare identifier AC7") || !strings.HasPrefix(errOut, "bare identifier scan found 1 issue(s)") || strings.Contains(out, "changelog rows:") {
			t.Fatalf("exit %d:\n%s%q", code, out, errOut)
		}
	})
	// fail prints red; the AC selection, a plain Bash line, prints no color.
	t.Run("color", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		for _, tc := range []struct {
			args []string
			want string
		}{
			{[]string{"v01.0.0", "update"}, "\x1b[38;5;124mprep: version must match strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa\x1b[0m\n"},
			{[]string{"v1.0.0", "update AC4"}, "prep: AC4 must select exactly one gavel/ac4-*.md file; found 0\n"},
		} {
			var stdout, stderr bytes.Buffer
			b := newBuilder(f.dir, &stdout, &stderr)
			b.env = slices.Clone(f.env)
			b.color = true
			if code := b.main("v1.0.0", append([]string{"v1.0.0", "prep"}, tc.args...)); code != 1 || stderr.String() != tc.want {
				t.Fatalf("%q: exit %d: %q", tc.args, code, &stderr)
			}
		}
	})
}

// TestDocPrepReferences selects AC files by whole-word references.
func TestDocPrepReferences(t *testing.T) {
	t.Parallel()
	for message, want := range map[string][]string{
		"Fix MAC12 pages (AC3)":           {"3"},
		"AC1-AC2,AC1 AC10":                {"1", "2", "10"},
		"AC2AC3 xAC4 AC5_ AC6é":           {"6"},
		"AC007 and AC7":                   {"007"},
		"AC71+AC70+AC71 delivered result": {"70", "71"},
		"Fix the café menu →AC70":         {"70"},
		"update":                          nil,
	} {
		if got := acRefs(message); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", message, got, want)
		}
	}
	f := newPrepFix(t, true)
	writeFiles(t, f.dir, map[string]string{"gavel/ac3-a.md": "a", "gavel/ac12-b.md": "b", "gavel/ac-template.md": "t", "gavel/ac3x-c.md": "c"})
	if got, want := f.dirBuilder().findACFiles([]string{"3"}), []string{filepath.Join(f.dir, "gavel", "ac3-a.md")}; !slices.Equal(got, want) {
		t.Fatalf("%q, want %q", got, want)
	}
	writeFiles(t, f.dir, map[string]string{"gavel/ac70-first.md": "a", "gavel/ac71-second.md": "b", "gavel/ac72-unrelated.md": "c"})
	got, want := f.dirBuilder().findACFiles(acRefs("AC71+AC70+AC71 delivered result")),
		[]string{filepath.Join(f.dir, "gavel", "ac70-first.md"), filepath.Join(f.dir, "gavel", "ac71-second.md")}
	if !slices.Equal(got, want) {
		t.Fatalf("%q, want %q", got, want)
	}
}

func (f *relFix) dirBuilder() *builder {
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.color = false
	return b
}

// TestDocPrepCleanTag covers the clean-tag check's reads: every fault stops
// prep with the Bash message, and the reads run with C collation, no lazy
// fetch and no trace.
func TestDocPrepCleanTag(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, hook, want string }{
		{"list failure", `case "$*" in "for-each-ref --sort=refname"*) exit 128 ;; esac`, "prep: cannot read tags; check the references and repository access\n"},
		{"list warning", `case "$*" in "for-each-ref --sort=refname"*) echo "warning: read error" >&2 ;; esac`, "warning: read error\nprep: cannot read tags; check the references and repository access\n"},
		{"list malformed", `case "$*" in "for-each-ref --sort=refname"*) echo invalid; exit 0 ;; esac`, "prep: cannot read tag listing: invalid; check the references\n"},
		{"peel failure", `case "$*" in "cat-file --batch-check"*) exit 128 ;; esac`, "prep: cannot read tag targets; check the references and repository access\n"},
		{"peel broken", `case "$*" in "cat-file --batch-check"*|"cat-file -t"*) exit 128 ;; esac`,
			"prep: cannot read tag targets; check the references and repository access\nprep: cannot read tag target refs/tags/v0.9.0; check the reference and its object\n"},
		{"peel empty", `case "$*" in "cat-file --batch-check"*) exit 0 ;; esac`, "prep: cannot read tag target refs/tags/v0.9.0; check the reference and its object\n"},
		{"peel long", `case "$*" in "cat-file --batch-check"*) "$REAL_GIT" "$@"; echo extra; exit 0 ;; esac`, "prep: cannot read tag targets; check the references and temporary storage\n"},
		{"peel short", `case "$*" in "cat-file --batch-check"*) "$REAL_GIT" "$@" | head -n 1; exit 0 ;; esac`, "prep: cannot read tag targets; check the references and temporary storage\n"},
		{"format", `case "$*" in "rev-parse --show-ref-format") echo invalid; exit 0 ;; esac`, "prep: cannot read reference format: invalid\n"},
		{"status", `case "$*" in "status --porcelain"*) echo invalid; exit 0 ;; esac`, "prep: cannot read working tree status; check Git porcelain output\n"},
		{"reftable notice", `case "$*" in "rev-parse --show-ref-format") echo reftable; exit 0 ;; fsck*) echo "notice: HEAD points to an unborn branch (main)" >&2 ;; esac`,
			"prep: cannot read tag references: notice: HEAD points to an unborn branch (main); check the references and repository access\n"},
		{"reftable sibling", `case "$*" in "rev-parse --show-ref-format") echo reftable; exit 0 ;; fsck*) echo "notice: worktrees/other/HEAD points to an unborn branch (new)" >&2 ;; esac`,
			"prep: nothing to release: HEAD is at v0.9.0 and working tree is clean\n"},
		{"reftable failure", `case "$*" in "rev-parse --show-ref-format") echo reftable; exit 0 ;; fsck*) echo broken; exit 2 ;; esac`,
			"broken\nprep: cannot read tag references; check the references and repository access\n"},
		{"reftable order", `case "$*" in "rev-parse --show-ref-format") echo reftable; exit 0 ;; fsck*) echo "error: first" >&2; echo second; exit 0 ;; esac`,
			"prep: cannot read tag references: error: first; check the references and repository access\n"},
		{"older Git", `case "$*" in "rev-parse --show-ref-format") echo --show-ref-format; exit 0 ;; esac`,
			"prep: nothing to release: HEAD is at v0.9.0 and working tree is clean\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			git(t, f.dir, "tag", "-a", "v0.9.0", "-m", "earlier")
			if tc.name == "peel short" {
				git(t, f.dir, "tag", "v0.8.0")
			}
			if tc.name == "status" {
				writeFiles(t, f.dir, map[string]string{"notes.md": "pending\n"})
			}
			before := f.state(t)
			out, errOut, code := f.prep(t, []string{"FAKE_BEFORE=" + f.hook(t, tc.hook+"\n")}, "v1.0.0", "update")
			if code != 1 || errOut != tc.want || strings.Contains(out, "changelog rows:") || f.state(t) != before {
				t.Fatalf("exit %d, or a change:\n%s%s", code, out, errOut)
			}
		})
	}
	// A git that cannot start reports why in the merged fsck output too.
	t.Run("merged lookup", func(t *testing.T) {
		t.Parallel()
		b := newBuilder(t.TempDir(), &bytes.Buffer{}, &bytes.Buffer{})
		b.env = []string{"PATH=" + t.TempDir()}
		for _, merged := range []bool{false, true} {
			out, errs, code := b.tagGit(nil, merged, "fsck")
			if got := map[bool]string{false: errs, true: out}[merged]; code != 127 || got != "git: command not found\n" {
				t.Fatalf("merged %v: exit %d, out %q, errs %q", merged, code, out, errs)
			}
		}
	})
	t.Run("unborn reftable", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, false)
		hook := f.hook(t, `case "$*" in "rev-parse --show-ref-format") echo reftable; exit 0 ;; fsck*) printf 'notice: HEAD points to an unborn branch (main)\nnotice: No default references\n' >&2; exit 0 ;; esac
`)
		if out, errOut, code := f.prep(t, []string{"FAKE_BEFORE=" + hook}, "-n", "v1.0.0", "update"); code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("environment", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		git(t, f.dir, "tag", "v0.9.0")
		writeFiles(t, f.dir, map[string]string{"notes.md": "pending\n"})
		seen := filepath.Join(t.TempDir(), "seen")
		hook := f.hook(t, `case "$*" in "rev-parse --show-toplevel"|"for-each-ref --sort=refname"*|"cat-file --batch-check"*|"status --porcelain"*|"rev-parse --show-ref-format"|"rev-parse --git-path refs/tags")
  printf '%s %s: %s %s %s %s %s\n' "$1" "$2" "$LC_ALL" "$GIT_NO_LAZY_FETCH" "$GIT_OPTIONAL_LOCKS" "${GIT_TRACE-unset}" "$GIT_TRACE2" >>"`+seen+`" ;;
esac
`)
		extra := []string{"FAKE_BEFORE=" + hook, "GIT_TRACE=1", "GIT_TRACE_PACKET=1", "LC_ALL=en_US.UTF-8", "GIT_OPTIONAL_LOCKS=1"}
		if out, errOut, code := f.prep(t, extra, "-n", "v1.0.0", "update"); code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		data, _ := os.ReadFile(seen)
		const env = ": C 1 0 unset 0\n"
		want := "rev-parse --show-toplevel" + env + "for-each-ref --sort=refname" + env + "cat-file --batch-check=%(objectname) %(objecttype)" + env +
			"rev-parse --show-ref-format" + env + "rev-parse --git-path" + env + "status --porcelain" + env
		if string(data) != want {
			t.Fatalf("tag reads saw:\n%s", data)
		}
	})
	t.Run("tag path", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root reads a file whatever its mode")
		}
		f := newPrepFix(t, true)
		git(t, f.dir, "tag", "nested/other")
		git(t, f.dir, "commit", "--allow-empty", "-qm", "later")
		// Some Git versions skip a folder they cannot search without a
		// warning; the tag path check finds it.
		nested := filepath.Join(f.dir, ".git", "refs", "tags", "nested")
		if err := os.Chmod(nested, 0o600); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(nested, 0o755) })
		hook := f.hook(t, `case "$*" in "for-each-ref --sort=refname"*) "$REAL_GIT" "$@" 2>/dev/null; exit ;; esac
`)
		out, errOut, code := f.prep(t, []string{"FAKE_BEFORE=" + hook}, "-n", "v1.0.0", "update")
		if code != 1 || errOut != "prep: cannot read tag path .git/refs/tags/nested; check the reference and access permissions\n" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("broken tag", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		git(t, f.dir, "tag", "nested/other")
		git(t, f.dir, "commit", "--allow-empty", "-qm", "later")
		writeFiles(t, f.dir, map[string]string{".git/refs/tags/nested/other": "broken\n"})
		out, errOut, code := f.prep(t, nil, "-n", "v1.0.0", "update")
		if code != 1 || !strings.Contains(errOut, "prep: cannot read tag") || !strings.Contains(errOut, "nested/other") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestDocPrepWriteStep covers the trees, the checks after the writes, and the
// restore command after a failure in the write step.
func TestDocPrepWriteStep(t *testing.T) {
	t.Parallel()
	t.Run("one commit", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		head := f.git(t, "rev-parse", "HEAD")
		trace := filepath.Join(t.TempDir(), "trace")
		// A second read of the branch or of HEAD fails.
		hook := f.hook(t, `trace="`+trace+`"
read() { if grep -qx "$1" "$trace" 2>/dev/null; then exit 128; fi; echo "$1" >>"$trace"; }
case "$*" in
  read-tree*) echo "$2" >>"$trace" ;;
  "symbolic-ref -q HEAD") read branch ;;
  *" HEAD^{commit}") read commit ;;
esac
`)
		if out, errOut, code := f.prep(t, []string{"FAKE_BEFORE=" + hook}, "v1.0.0", "update"); code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if data, _ := os.ReadFile(trace); string(data) != "branch\ncommit\n"+head+"\n"+head+"\n" {
			t.Fatalf("trace %q", data)
		}
	})
	t.Run("accented", func(t *testing.T) {
		t.Parallel()
		for _, quote := range []string{"true", "false"} {
			f := newPrepFix(t, true)
			git(t, f.dir, "config", "core.quotePath", quote)
			writeFiles(t, f.dir, map[string]string{"gavel/ac3-café.md": "selected\n", "gavel/ac4-other.md": "other\n"})
			out, errOut, code := f.prep(t, nil, "v1.2.3", "update AC3")
			if code != 0 || !strings.Contains(out, "--tree="+f.tree(t)) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		}
	})
	const restore = "prep: failed after it began writing; to restore the planned files as they were before prep, run this\n" +
		"from the repository root before you edit them; it overwrites them:\n  git --literal-pathspecs restore --source="
	cases := []struct {
		name, before, after, want string
	}{
		{"link", `if [ "$1" = write-tree ] && [ ! -L CHANGELOG.md ]; then ln -sf "$TARGET" CHANGELOG.md; fi`, "",
			"prep: CHANGELOG.md is a symbolic link; use a regular file for CHANGELOG.md\n"},
		{"extra path", `case "$1:$GIT_INDEX_FILE" in add:*/after.index) echo added >extra ;; esac`, "",
			"prep: resulting paths differ from the planned transformations\nplanned:\nCHANGELOG.md\ngavel/ac1-one plan.md\nresult:\nCHANGELOG.md\nextra\ngavel/ac1-one\\ plan.md\n"},
		{"diff", "", `case "$*" in "diff --no-renames --name-only"*) exit 92 ;; esac`, "prep: compare planned and resulting trees failed\n"},
		{"row", "", `case "$1:$GIT_INDEX_FILE" in write-tree:*/after.index) printf '%s' "$CHANGELOG" >CHANGELOG.md ;; esac`,
			"prep: DIR/CHANGELOG.md must contain one exact release row immediately after Unreleased\n"},
		{"remaining", "", `case "$1:$GIT_INDEX_FILE" in write-tree:*/after.index) echo back >"gavel/ac1-one plan.md" ;; esac`,
			"prep: planned AC deletion remains: DIR/gavel/ac1-one plan.md\n"},
	}
	// Swift and Rust prep share the write step.
	for i := range 3 * len(cases) {
		tc, stack := cases[i%len(cases)], []string{"doc", "swift", "rust"}[i/len(cases)]
		name := tc.name
		if stack != "doc" {
			name = stack + "/" + name
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// A local CHANGELOG row and an untracked AC file, so the tree
			// before prep differs from HEAD's.
			f := newPrepFix(t, true)
			switch stack {
			case "swift":
				f = newSwiftPrepFix(t)
			case "rust":
				f = newRustPrepFix(t, "lib")
			}
			writeFiles(t, f.dir, map[string]string{"gavel/ac1-one plan.md": "plan\n", "CHANGELOG.md": relChangelog + "| 0.9.0 | local row |\n"})
			tree := f.tree(t)
			target := filepath.Join(t.TempDir(), "changes.md")
			writeFiles(t, filepath.Dir(target), map[string]string{"changes.md": relChangelog})
			// Rust prep also plans Cargo.toml; its fake cargo writes no lock here.
			extra := []string{"TARGET=" + target, "CHANGELOG=" + relChangelog, "NO_LOCK=1"}
			if tc.before != "" {
				extra = append(extra, "FAKE_BEFORE="+f.hook(t, tc.before+"\n"))
			}
			if tc.after != "" {
				extra = append(extra, "FAKE_AFTER="+f.hook(t, tc.after+"\n"))
			}
			before := f.files(t)
			out, errOut, code := f.prep(t, extra, "v1.0.0", "update AC1")
			want := strings.ReplaceAll(tc.want, "DIR", f.dir) + restore + tree + " --worktree -- 'CHANGELOG.md' 'gavel/ac1-one plan.md'\n"
			if stack == "rust" {
				want = strings.ReplaceAll(want, "\nCHANGELOG.md\n", "\nCHANGELOG.md\nCargo.toml\n")
				want = strings.ReplaceAll(want, "'CHANGELOG.md' 'gavel/", "'CHANGELOG.md' 'Cargo.toml' 'gavel/")
			}
			if code != 1 || errOut != want || strings.Contains(out, "Run below to release") {
				t.Fatalf("exit %d:\n%s%q\nwant %q", code, out, errOut, want)
			}
			_ = os.Remove(filepath.Join(f.dir, "extra"))
			f.restore(t, errOut)
			if f.files(t) != before {
				t.Fatal("the restore command did not bring back the planned files")
			}
			if data, _ := os.ReadFile(target); string(data) != relChangelog {
				t.Fatal("prep wrote through the link")
			}
		})
	}
	t.Run("delete", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root deletes a file whatever its folder's mode")
		}
		f := newPrepFix(t, true)
		writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
		f.commitAll(t)
		before := f.files(t)
		plans := filepath.Join(f.dir, "gavel")
		if err := os.Chmod(plans, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(plans, 0o755) })
		out, errOut, code := f.prep(t, nil, "v1.0.0", "update AC1")
		if code != 1 || !strings.Contains(errOut, "prep: delete "+filepath.Join(plans, "ac1-one.md")+": failed\n"+restore) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if err := os.Chmod(plans, 0o755); err != nil {
			t.Fatal(err)
		}
		f.restore(t, errOut)
		if f.files(t) != before {
			t.Fatal("the restore command did not bring back the planned files")
		}
	})
	// A folder in place of the AC file stays, as rm refuses one.
	t.Run("folder", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		ac := filepath.Join(f.dir, "gavel", "ac1-one.md")
		writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
		hook := f.hook(t, `case "$1:$GIT_INDEX_FILE" in write-tree:*/before.index) rm gavel/ac1-one.md && mkdir gavel/ac1-one.md ;; esac
`)
		out, errOut, code := f.prep(t, []string{"FAKE_BEFORE=" + hook}, "v1.0.0", "update AC1")
		if info, err := os.Lstat(ac); code != 1 || err != nil || !info.IsDir() ||
			!strings.Contains(errOut, "prep: delete "+ac+": failed\n"+restore) {
			t.Fatalf("exit %d, folder %v:\n%s%s", code, err, out, errOut)
		}
	})
	// A failed write of the release command fails prep and prints the restore
	// command.
	t.Run("report", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		before := f.files(t)
		var stderr bytes.Buffer
		b := newBuilder(f.dir, failOn{"Run below", &bytes.Buffer{}}, &stderr)
		b.env = slices.Clone(f.env)
		b.color = false
		code := b.main("v1.0.0", []string{"v1.0.0", "prep", "v1.0.0", "update"})
		if code != 1 || !strings.Contains(stderr.String(), "report closed\n"+restore) {
			t.Fatalf("exit %d:\n%s", code, &stderr)
		}
		f.restore(t, stderr.String())
		if f.files(t) != before {
			t.Fatal("the restore command did not bring back the planned files")
		}
	})
}

// failOn is a writer that fails a write holding its text and passes every
// other write to out.
type failOn struct {
	text string
	out  *bytes.Buffer
}

func (w failOn) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte(w.text)) {
		return 0, errors.New("report closed")
	}
	return w.out.Write(p)
}

// TestDocPrepPlannedPaths compares Git's changed paths with the planned ones
// as literal names, a newline included.
func TestDocPrepPlannedPaths(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		planned []string
		files   []string
		want    string
	}{
		{"literal", []string{"a space", "b\"quote", `c\slash`}, []string{"a space", "b\"quote", `c\slash`}, ""},
		{"case", []string{"ONE"}, []string{"one"}, "planned:\nONE\nresult:\none\n"},
		{"newline", []string{"one\ntwo"}, []string{"one\ntwo"}, ""},
		{"missing", []string{"one", "two"}, []string{"one"}, "planned:\none\ntwo\nresult:\none\n"},
		{"extra", []string{"one"}, []string{"one", "two"}, "planned:\none\nresult:\none\ntwo\n"},
		{"none", []string{"one"}, nil, "planned:\none\nresult:\n''\n"},
		{"quoted", []string{"one"}, []string{"one", "a b", "x\ty"}, "planned:\none\nresult:\na\\ b\none\n$'x\\ty'\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			var stderr bytes.Buffer
			b := newBuilder(f.dir, &bytes.Buffer{}, &stderr)
			b.env = slices.Clone(f.env)
			p := &prep{b: b, required: tc.planned, before: f.tree(t)}
			for _, name := range tc.files {
				writeFiles(t, f.dir, map[string]string{name: "new\n"})
			}
			p.after = f.tree(t)
			err := p.checkPlannedPaths()
			want := ""
			if tc.want != "" {
				want = "prep: resulting paths differ from the planned transformations\n" + tc.want
			}
			if (err == nil) != (tc.want == "") || stderr.String() != want {
				t.Fatalf("%v:\n%q\nwant %q", err, &stderr, want)
			}
		})
	}
}

// TestDocPrepQuote matches Bash's printf %q in a UTF-8 locale and in C.
func TestDocPrepQuote(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ word, utf8, c string }{
		{"", "''", "''"},
		{"a,b", `a\,b`, `a\,b`},
		{"a b", `a\ b`, `a\ b`},
		{"~x", `\~x`, `\~x`},
		{"a=~b", `a=\~b`, `a=\~b`},
		{"a:~b", `a:\~b`, `a:\~b`},
		{"#a", `\#a`, `\#a`},
		{"a#b", "a#b", "a#b"},
		{"é.md", "é.md", `$'\303\251.md'`},
		{"é\tx", `$'é\tx'`, `$'\303\251\tx'`},
		{"\xff.md", `$'\377.md'`, `$'\377.md'`},
		{"a\u0085b", `$'a\302\205b'`, `$'a\302\205b'`},
		{"a\tb", `$'a\tb'`, `$'a\tb'`},
		{"a\nb", `$'a\nb'`, `$'a\nb'`},
		{"it's", `it\'s`, `it\'s`},
		{"a=b%+", "a=b%+", "a=b%+"},
		{`x\y`, `x\\y`, `x\\y`},
		{"\x1b", `$'\E'`, `$'\E'`},
		{"\x01", `$'\001'`, `$'\001'`},
	} {
		if got := bashQuote(tc.word, true); got != tc.utf8 {
			t.Errorf("UTF-8 %q: %s, want %s", tc.word, got, tc.utf8)
		}
		if got := bashQuote(tc.word, false); got != tc.c {
			t.Errorf("C %q: %s, want %s", tc.word, got, tc.c)
		}
	}
	for _, tc := range []struct {
		env  []string
		utf8 bool
	}{
		{nil, false},
		{[]string{"LANG=en_US.UTF-8"}, true},
		{[]string{"LANG=en_US.UTF-8", "LC_CTYPE=C"}, false},
		{[]string{"LC_CTYPE=C", "LC_ALL=en_US.utf8"}, true},
	} {
		b := &builder{env: tc.env}
		if b.utf8Locale() != tc.utf8 {
			t.Errorf("%q: UTF-8 %v", tc.env, !tc.utf8)
		}
	}
}

// TestDocPrepChild runs prep as a child process of the signal test, for
// the stack that the fixture's manifest names.
func TestDocPrepChild(t *testing.T) {
	dir := os.Getenv("GAVEL_PREP_CHILD_DIR")
	if dir == "" {
		t.Skip("runs only as the child of TestDocPrepSignal")
	}
	b := newBuilder(dir, os.Stdout, os.Stderr)
	b.color = false
	os.Exit(b.main("v1.0.0", []string{"v1.0.0", "prep", "v1.0.0", "update AC1"}))
}

// TestDocPrepSignal ends each stack's prep with a signal while a Git, swift
// or cargo command runs: the command finishes, no other starts,
// the exit status is 128 plus the signal, and the temporary folders are
// gone. After the first write the restore command is printed too.
func TestDocPrepSignal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		sig   syscall.Signal
		block string // the blocked call: its first argument, and for write-tree its index
		write bool   // the signal comes after the first write
		stack string
	}{
		{"before writing/HUP", syscall.SIGHUP, "write-tree:before.index", false, "doc"},
		{"before writing/INT", syscall.SIGINT, "write-tree:before.index", false, "doc"},
		{"before writing/TERM", syscall.SIGTERM, "write-tree:before.index", false, "doc"},
		{"after writing/TERM", syscall.SIGTERM, "write-tree:after.index", true, "doc"},
		{"report/TERM", syscall.SIGTERM, "describe:", true, "doc"},
		{"swift report/TERM", syscall.SIGTERM, "describe:", true, "swift"},
		{"swift check/HUP", syscall.SIGHUP, "--version:", false, "swift"},
		{"swift check/INT", syscall.SIGINT, "--version:", false, "swift"},
		{"swift manifest/TERM", syscall.SIGTERM, "package:", false, "swift"},
		{"swift after writing/TERM", syscall.SIGTERM, "write-tree:after.index", true, "swift"},
		{"rust before writing/HUP", syscall.SIGHUP, "write-tree:before.index", false, "rust"},
		{"rust check/TERM", syscall.SIGTERM, "check:", true, "rust"},
		{"rust check/INT", syscall.SIGINT, "check:", true, "rust"},
		{"rust report/TERM", syscall.SIGTERM, "describe:", true, "rust"},
		{"go before writing/HUP", syscall.SIGHUP, "write-tree:before.index", false, "go"},
		{"go after writing/TERM", syscall.SIGTERM, "write-tree:after.index", true, "go"},
		{"go report/INT", syscall.SIGINT, "describe:", true, "go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			switch tc.stack {
			case "swift":
				f = newSwiftPrepFix(t)
			case "rust":
				f = newRustPrepFix(t, "lib")
			case "go":
				f = newGoFix(t, goModFile, "widget")
			}
			writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
			f.commitAll(t)
			git(t, f.dir, "tag", "v0.9.0", "HEAD")
			writeFiles(t, f.dir, map[string]string{"notes.md": "pending\n"})
			before := f.files(t)
			command, index, _ := strings.Cut(tc.block, ":")
			dir := t.TempDir()
			blocked, proceed, trace := filepath.Join(dir, "blocked"), filepath.Join(dir, "proceed"), filepath.Join(dir, "trace")
			// Each Git call is traced as it starts and again when it ends.
			hook := f.hook(t, `echo "$1" >>"`+trace+`"
case "$1:${GIT_INDEX_FILE##*/}" in `+command+`:`+index+`) : >"`+blocked+`"; while [ ! -e "`+proceed+`" ]; do sleep 0.05; done ;; esac
`)
			after := f.hook(t, `echo "end $1" >>"`+trace+`"
`)
			cmd := exec.Command(os.Args[0], "-test.run=^TestDocPrepChild$")
			cmd.Env = append(slices.Clone(f.env), "GAVEL_PREP_CHILD_DIR="+f.dir,
				"FAKE_BEFORE="+hook, "FAKE_AFTER="+after, "SWIFT_BEFORE="+hook, "SWIFT_AFTER="+after, "CARGO_BEFORE="+hook, "CARGO_AFTER="+after)
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			done := make(chan struct{})
			go func() {
				_ = cmd.Wait()
				close(done)
			}()
			for begin := time.Now(); ; time.Sleep(20 * time.Millisecond) {
				if _, err := os.Stat(blocked); err == nil {
					break
				}
				if time.Since(begin) > 30*time.Second {
					_ = cmd.Process.Kill()
					<-done
					t.Fatal("prep did not reach the signal point")
				}
			}
			// The blocked call's start is the trace's last line.
			started, _ := os.ReadFile(trace)
			if err := cmd.Process.Signal(tc.sig); err != nil {
				t.Fatal(err)
			}
			// Prep waits for the running Git command.
			select {
			case <-done:
				t.Fatalf("prep ended while Git ran:\n%s%s", &stdout, &stderr)
			case <-time.After(300 * time.Millisecond):
			}
			writeFiles(t, dir, map[string]string{"proceed": ""})
			select {
			case <-done:
			case <-time.After(30 * time.Second):
				_ = cmd.Process.Kill()
				<-done
				t.Fatal("prep did not end")
			}
			code := cmd.ProcessState.ExitCode()
			left, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-*"))
			data, _ := os.ReadFile(trace)
			if code != 128+int(tc.sig) || len(left) != 0 || !strings.HasSuffix(string(started), "\n"+command+"\n") ||
				string(data) != string(started)+"end "+command+"\n" {
				t.Fatalf("exit %d, left %v, git:\n%s\n%s%s", code, left, data, &stdout, &stderr)
			}
			if strings.Contains(stdout.String(), "it overwrites them") {
				t.Fatalf("the restore command is on standard output:\n%s", &stdout)
			}
			if !tc.write {
				if strings.Contains(stderr.String(), "it overwrites them") || f.files(t) != before {
					t.Fatalf("a signal before the writes printed a restore command or changed files:\n%s", &stderr)
				}
				return
			}
			if f.files(t) == before {
				t.Fatal("prep did not write before the signal")
			}
			f.restore(t, stderr.String())
			if f.files(t) != before {
				t.Fatal("the restore command did not bring back the planned files")
			}
		})
	}
}

// words returns n words, each prefix and its number.
func words(prefix string, n int) string {
	list := make([]string, n)
	for i := range list {
		list[i] = prefix + strconv.Itoa(i+1)
	}
	return strings.Join(list, " ")
}

// filled writes text after prefix, filled at 90 characters, with each later
// line at the text.
func filled(prefix, text string) string {
	cont := strings.Repeat(" ", utf8.RuneCountInString(prefix))
	var out strings.Builder
	line := prefix
	for i, word := range strings.Fields(text) {
		switch {
		case i == 0:
			line += word
		case utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > 90:
			out.WriteString(line)
			out.WriteByte('\n')
			line = cont + word
		default:
			line += " " + word
		}
	}
	return out.String() + line + "\n"
}

// TestPrepHistoryLimits is AT1 to AT3 of the word limits, and AT1 and AT3 to
// AT5 of AC85: prep and its dry run refuse a history.md section for the
// shipping version with a bullet over 30 words, or over 150 words in all,
// before any write, and pass the rest, long lines included. A bullet takes
// every later line, indented or not and fenced or not, until the next bullet,
// a label or a "## " heading outside fenced code; a fence's marker lines add
// no words, and no line is refused for its indent.
func TestPrepHistoryLimits(t *testing.T) {
	t.Parallel()
	const head = "# demo History\n\n## v1.0.0\n\nDecisions:\n"
	// list returns count bullets of 25 words, the last of them of last words.
	list := func(count, last int) string {
		var s strings.Builder
		for i := range count {
			n := 25
			if i == count-1 {
				n = last
			}
			s.WriteString(filled("- ", words(string(rune('a'+i)), n)))
		}
		return s.String()
	}
	bullet := func(prefix string, n int) string {
		return "prep: history.md v1.0.0: the bullet \"" + words(prefix, 5) + " ...\" has " + strconv.Itoa(n) +
			" words; keep each bullet to 30 words or fewer\n"
	}
	long := strings.Repeat("longwords ", 20) + "end\n"
	section := "prep: history.md v1.0.0: the section has 151 words; keep it to 150 words or fewer\n"
	// fenced holds 6 words: "##" and y1, y2 and y3, "Risks:" and y4.
	const fenced = "```\n## y1\n- y2 y3\nRisks:\ny4\n```\n"
	for _, tc := range []struct{ name, history, want string }{
		{"wrapped bullet", head + filled("* ", words("w", 30)+" more"), bullet("w", 31)},
		{"nested after blank", head + filled("- ", words("w", 25)) + "\n" + filled("  - ", words("n", 6)) + "\nRisks:\n- short\n", bullet("w", 31)},
		{"ten-digit number", head + filled("- ", "1234567890. "+words("w", 30)),
			"prep: history.md v1.0.0: the bullet \"1234567890. " + words("w", 4) + " ...\" has 31 words; keep each bullet to 30 words or fewer\n"},
		{"section", head + list(6, 26), section},
		{"indented heading", strings.Replace(head, "## v1.0.0", " ## v1.0.0", 1) + list(6, 26), section},
		{"words before the first bullet", "# demo History\n\n## v1.0.0\n\n" + words("p", 26) + "\n\nDecisions:\n" + list(5, 25), section},
		{"bullet after a fenced heading", head + "- short\n\n```\n## Example\n```\n\n" + filled("- ", words("w", 31)), bullet("w", 31)},
		{"unindented later line", head + "- " + words("w", 25) + "\n" + words("x", 6) + "\n", bullet("w", 31)},
		{"later line after a blank line", head + "- " + words("w", 25) + "\n\n" + words("x", 6) + "\n", bullet("w", 31)},
		{"fenced prose", head + "- " + words("w", 25) + "\n\n" + fenced + "\n- short\n", bullet("w", 31)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, false)
			writeFiles(t, f.dir, map[string]string{"history.md": tc.history})
			before := f.state(t)
			for _, args := range [][]string{{"v1.0.0", "ship"}, {"-n", "v1.0.0", "ship"}} {
				out, errOut, code := f.prep(t, nil, args...)
				if _, rest, _ := strings.Cut(out, markdownPassed); code != 1 || rest != "" || errOut != tc.want || f.state(t) != before {
					t.Fatalf("%v: exit %d:\n%s%s", args, code, out, errOut)
				}
			}
		})
	}
	for _, tc := range []struct{ name, history string }{
		{"six short bullets", head + list(6, 25)},
		{"nested list", head + filled("- ", words("w", 20)) + filled("  1. ", words("n", 10)) + "Risks:\n" + filled("", words("prose", 40))},
		{"indented label", head + filled("- ", words("w", 30)) + "  Risks: \n"},
		{"nested markers", head + filled("- - 1. ", words("w", 30))},
		{"older section", head + "- short\n\n## v0.9.0\n\nDecisions:\n- " + words("w", 40) + "\n"},
		{"indented older heading", head + "- short\n\n   ## v0.9.0\n\nDecisions:\n- " + words("w", 40) + "\n"},
		{"later lines with any indent", head + "- one\n two\n\nRisks:\n- three\n\tfour\n- five\n   six\nseven\n| eight\n<span>nine</span>\n2. ten\n"},
		{"unindented later line at 30", head + "- " + words("w", 25) + "\n" + words("x", 5) + "\n"},
		{"later line after a blank line at 30", head + "- " + words("w", 25) + "\n\n" + words("x", 5) + "\n"},
		{"each boundary ends a bullet", head + "- " + words("a", 20) + "\n- " + words("b", 20) + "\nRisks:\n" + words("c", 20) +
			"\n- " + words("d", 20) + "\n## v0.9.0\n\n" + words("e", 20) + "\n"},
		{"30-word bullet around a fence", head + "- " + words("w", 15) + "\n```go\n" + words("x", 10) + "\n```\n" + words("y", 5) + "\n"},
		{"long lines", head + "- " + long + "Risks:\n" + long},
		{"long AC line", head + "- short\n"},
		{"older section alone", "# demo History\n\n## v0.9.0\n\nDecisions:\n- " + words("w", 40) + "\n"},
		{"no section", "# demo History\n"},
		{"no history", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, false)
			if tc.history != "" {
				writeFiles(t, f.dir, map[string]string{"history.md": tc.history})
			}
			if tc.name == "long AC line" {
				writeFiles(t, f.dir, map[string]string{"gavel/ac1-x.md": "# Example\n\n" + long})
			}
			for _, args := range [][]string{{"-n", "v1.0.0", "ship"}, {"v1.0.0", "ship"}} {
				if out, errOut, code := f.prep(t, nil, args...); code != 0 || errOut != "" {
					t.Fatalf("%v: exit %d:\n%s%s", args, code, out, errOut)
				}
			}
		})
	}
}
