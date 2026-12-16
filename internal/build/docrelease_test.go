package build

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// relFix is a DOC repository that prep has prepared, with a local origin.
// A Swift or Rust fixture names its stack and the log of its fake tool.
type relFix struct {
	dir, remote, bin, tmp string
	phase                 string // the file that marks approval for the fake git
	env                   []string
	stack, toolLog        string // the stack, and the log of its fake swift or cargo
}

const relChangelog = "# Changelog\n\n| Version | Summary |\n|---------|---------|\n| Unreleased | |\n"

// fakeGit runs the real git, after an injected read failure and before an
// injected mutation. FAKE_PHASE names a file that exists after approval.
const fakeGit = `#!/bin/sh
phase=before
[ -e "$FAKE_PHASE" ] && phase=after
if [ -n "${FAIL_READ:-}" ] && [ "$phase" = "$FAIL_PHASE" ]; then
  case "$FAIL_READ:$*" in
    empty:for-each-ref*' refs/heads/main') echo injected >>"$FAKE_PHASE.failed"; exit 0 ;;
    missing:for-each-ref*' refs/heads/main') echo injected >>"$FAKE_PHASE.failed"; exit 1 ;;
    branch:symbolic-ref*' HEAD'|default:symbolic-ref*' refs/remotes/origin/HEAD'|ref:for-each-ref*' refs/heads/main'|commit:rev-parse*' HEAD^{commit}'|status:status*)
      echo injected >>"$FAKE_PHASE.failed"; exit 128 ;;
  esac
fi
[ -z "${FAKE_BEFORE:-}" ] || . "$FAKE_BEFORE"
"$REAL_GIT" "$@"
rc=$?
[ "$rc" -ne 0 ] || [ -z "${FAKE_AFTER:-}" ] || . "$FAKE_AFTER"
exit "$rc"
`

// newRelFix makes a fixture in state existing (a prior commit), unborn (no
// commit) or retry (the release commit already made).
func newRelFix(t *testing.T, state, version, message string) *relFix {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	f := &relFix{dir: t.TempDir(), remote: filepath.Join(t.TempDir(), "origin.git"), bin: t.TempDir(), tmp: t.TempDir(),
		phase: filepath.Join(t.TempDir(), "approved"), stack: "doc"}
	writeFiles(t, f.bin, map[string]string{"git": fakeGit})
	if err := os.Chmod(filepath.Join(f.bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.env = append(fixtureEnv(), "PATH="+f.bin+":"+os.Getenv("PATH"), "REAL_GIT="+real, "TMPDIR="+f.tmp, "FAKE_PHASE="+f.phase)
	git(t, t.TempDir(), "init", "--bare", "-q", f.remote)
	git(t, f.dir, "init", "-q")
	git(t, f.dir, "remote", "add", "origin", f.remote)
	switch state {
	case "existing":
		git(t, f.dir, "commit", "--allow-empty", "-qm", "base")
	case "retry":
		git(t, f.dir, "commit", "--allow-empty", "-qm", "base")
		writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + fmt.Sprintf("| %s | %s |\n", version[1:], message)})
		git(t, f.dir, "add", "-A")
		git(t, f.dir, "commit", "--cleanup=verbatim", "-qm", message)
		return f
	}
	writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + fmt.Sprintf("| %s | %s |\n", version[1:], message)})
	return f
}

// git runs the real git in the fixture and returns its trimmed output.
func (f *relFix) git(t *testing.T, args ...string) string {
	t.Helper()
	return strings.TrimSpace(f.raw(t, args...))
}

// raw runs the real git in the fixture and returns its output as it is.
func (f *relFix) raw(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = f.dir, fixtureEnv()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}

// tree is the tree prep prints: the work tree as git add -A sees it.
func (f *relFix) tree(t *testing.T) string {
	t.Helper()
	index := filepath.Join(t.TempDir(), "index")
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = f.dir, append(fixtureEnv(), "GIT_INDEX_FILE="+index)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	if exec.Command("git", "-C", f.dir, "rev-parse", "-q", "--verify", "HEAD").Run() == nil {
		run("read-tree", "HEAD")
	}
	run("add", "-A")
	return run("write-tree")
}

// state lists HEAD, the refs, the staged entries and the work tree's files.
func (f *relFix) state(t *testing.T) string {
	t.Helper()
	var s strings.Builder
	for _, args := range [][]string{{"symbolic-ref", "-q", "HEAD"}, {"rev-parse", "-q", "--verify", "HEAD"}, {"for-each-ref"}, {"ls-files", "--stage"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = f.dir, fixtureEnv()
		out, _ := cmd.Output()
		s.Write(out)
		s.WriteString("--\n")
	}
	return s.String() + f.files(t)
}

// files lists each work-tree path outside .git with its mode and contents.
func (f *relFix) files(t *testing.T) string {
	t.Helper()
	var s strings.Builder
	err := filepath.WalkDir(f.dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(&s, "%s %v\n", strings.TrimPrefix(path, f.dir), info.Mode())
		if info.Mode().IsRegular() {
			if data, err := os.ReadFile(path); err == nil {
				fmt.Fprintf(&s, "%q\n", data)
			} else {
				fmt.Fprintf(&s, "unreadable\n")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s.String()
}

func (f *relFix) remoteRefs(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("git", "-C", f.remote, "for-each-ref").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// release runs gavel build with args, the input and extra environment.
func (f *relFix) release(t *testing.T, input string, approved func(), extra []string, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	b := fixtureBuilder(f.dir, append(slices.Clone(f.env), extra...), &stdout, &stderr)
	// A file, as os.Stdin is: Go would copy any other reader into a pipe for
	// each git child, which drains the answer before the prompt reads it.
	path := filepath.Join(t.TempDir(), "stdin")
	writeFiles(t, filepath.Dir(path), map[string]string{"stdin": input})
	stdin, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	b.stdin = stdin
	b.approved = approved
	code := b.main("v1.0.0", append([]string{f.stack, "v1.0.0"}, args...))
	return stdout.String(), stderr.String(), code
}

// fixtureBuilder is newBuilder with env in place of the process environment:
// it keeps the caller's GIT_OPTIONAL_LOCKS and sets the build's own 0.
func fixtureBuilder(dir string, env []string, stdout, stderr io.Writer) *builder {
	b := newBuilder(dir, stdout, stderr)
	b.env, b.callerLocks, b.color = env, "", false
	for _, entry := range env {
		if strings.HasPrefix(entry, "GIT_OPTIONAL_LOCKS=") {
			b.callerLocks = entry
		}
	}
	b.setenv("GIT_OPTIONAL_LOCKS", "0")
	return b
}

// hook writes a fake git script that the fixture sources before or after git.
func (f *relFix) hook(t *testing.T, script string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "hook.sh")
	writeFiles(t, filepath.Dir(path), map[string]string{"hook.sh": script})
	return path
}

// TestDocReleaseSuccess releases each fixture state with --yes: the commit,
// the annotated tag and both pushes, and the Bash preview.
func TestDocReleaseSuccess(t *testing.T) {
	t.Parallel()
	const message = "Publish Sam's guide to $HOME  "
	for _, state := range []string{"existing", "unborn", "retry", "manifest", "upstream"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			kind := state
			if state == "manifest" || state == "upstream" {
				kind = "existing"
			}
			f := newRelFix(t, kind, "v1.2.3", message)
			if state == "manifest" {
				writeFiles(t, f.dir, map[string]string{"go.mod": "module example.com/doc\n"})
			}
			if state == "upstream" {
				git(t, f.dir, "push", "-q", "-u", "origin", "main")
			}
			prior := ""
			if state == "retry" {
				prior = f.git(t, "rev-parse", "HEAD")
			}
			trace := filepath.Join(t.TempDir(), "pushes")
			after := f.hook(t, `if [ "$1" = push ]; then printf '%s\n' "$*" >>"`+trace+`"; fi
`)
			out, errOut, code := f.release(t, "", nil, []string{"FAKE_AFTER=" + after}, "v1.2.3", message, "--tree="+f.tree(t), "--yes")
			if code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			head := f.git(t, "rev-parse", "HEAD")
			if prior != "" && head != prior || strings.TrimRight(f.raw(t, "show", "-s", "--format=%B", "HEAD"), "\n") != message {
				t.Fatal("wrong release commit", out)
			}
			if f.git(t, "cat-file", "-t", "v1.2.3") != "tag" || strings.TrimRight(f.raw(t, "tag", "--list", "--format=%(contents)", "v1.2.3"), "\n") != message {
				t.Fatal("the tag is not annotated with the message", out)
			}
			tagged, err := exec.Command("git", "-C", f.remote, "rev-parse", "v1.2.3^{commit}").Output()
			if err != nil || strings.TrimSpace(string(tagged)) != head || !strings.Contains(f.remoteRefs(t), head+" commit\trefs/heads/main") {
				t.Fatalf("the remote tag or branch does not hold HEAD: %s", f.remoteRefs(t))
			}
			push := "push -u origin HEAD"
			if state == "upstream" {
				push = "push origin HEAD"
			}
			if data, _ := os.ReadFile(trace); string(data) != "push origin v1.2.3\n"+push+"\n" || f.git(t, "rev-parse", "--abbrev-ref", "main@{upstream}") != "origin/main" {
				t.Fatalf("pushes %q, or main does not track origin/main", data)
			}
			want := "release tag: v1.2.3\nrelease message: \"Publish Sam's guide to $HOME  \"\nremote: origin\n"
			sequence := "- git add -A and verify the staged tree\n" +
				"- git commit --cleanup=verbatim -m \"Publish Sam's guide to $HOME  \" and verify the committed tree\n"
			files := "\nCandidate tree files:\n"
			if state == "retry" {
				sequence, files = "- reuse the displayed clean HEAD commit\n", "\nRetry commit files:\n"
			}
			files += "A\tCHANGELOG.md\n"
			if state == "manifest" {
				files += "A\tgo.mod\n"
			}
			files += "\nrelease sequence:\n"
			sequence += "- git tag -a v1.2.3 -m 'Publish Sam'\\''s guide to $HOME  ' --cleanup=verbatim\n" +
				"- git push origin v1.2.3\n- git " + push + "\n" +
				"Review the file list and sequence above. Proceed with release? (y/N): y (--yes)\n"
			if !strings.HasPrefix(out, want+files+sequence) {
				t.Fatalf("wrong preview:\n%s", out)
			}
			if strings.Contains(out, "running: git commit") == (state == "retry") {
				t.Fatalf("retry and commit disagree:\n%s", out)
			}
		})
	}
}

// TestDocReleaseArguments refuses bad arguments, versions and messages with
// exit 2 and no change.
func TestDocReleaseArguments(t *testing.T) {
	t.Parallel()
	f := newRelFix(t, "existing", "v1.0.0", "update")
	before := f.state(t)
	const usage = "usage: rel VERSION \"release message\" --tree=TREE [--yes|-y]\n"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"v1.0.0"}, usage},
		{[]string{"v1.0.0", "update", "--tree=a", "--tree=b"}, usage},
		{[]string{"v1.0.0", "update", "--tree="}, usage},
		{[]string{"v1.0.0", "update", "--tree=a", "-x"}, usage},
		{[]string{"v1.0.0", "update", "-y"}, "release: --tree is missing; run the release command that prep printed\n"},
		{[]string{"v1.0.0", "", "--tree=a"}, "release: message must be non-empty\n"},
		{[]string{"v1.0.0", "a|b", "--tree=a"}, "release: message must fit one Markdown table cell and cannot contain |\n"},
		{[]string{"v1.0.0", "a\r", "--tree=a"}, "release: message must be one line\n"},
		{[]string{"v1.0.0", "\nb", "--tree=a"}, "release: message must be one line\n"},
		{[]string{"v1.0.0", strings.Repeat("x", 79) + "é", "--tree=a"}, "release: message must be 80 bytes or fewer (got 81)\n"},
		{[]string{"v26.12.14a", "a|b", "--tree=a"}, "release: message must fit one Markdown table cell and cannot contain |\n"},
		{[]string{"v26.12.14a", "", "--tree=a"}, "release: message must be non-empty\n"},
	} {
		if out, errOut, code := f.release(t, "", nil, nil, tc.args...); code != 2 || errOut != tc.want || out != "" {
			t.Fatalf("%q: exit %d:\n%s%s", tc.args, code, out, errOut)
		}
	}
	const rule = "release tag must match strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa\n"
	const build = "; run ./build.sh alone, or with prep, a release version, or --help\n"
	// A tag shaped like a version reaches the release, which refuses it; any
	// other first argument reaches the DOC build, as the Bash main routes it.
	for _, tc := range []struct{ tag, want string }{
		{"v01.2.3", `unsupported argument "v01.2.3"; ` + rule},
		{"v1.02.3", `unsupported argument "v1.02.3"; ` + rule},
		{"v26.13.01a", `unsupported argument "v26.13.01a"; ` + rule},
		{"v26.00.10a", `unsupported argument "v26.00.10a"; ` + rule},
		{"v26.12.32a", `unsupported argument "v26.12.32a"; ` + rule},
		{"v26.12.00a", `unsupported argument "v26.12.00a"; ` + rule},
		{"v26.12.14A", `unsupported argument "v26.12.14A"; ` + rule},
		{"v26.12.14ab", `unsupported argument "v26.12.14ab"; ` + rule},
		{"v2026.12.14a", `unsupported argument "v2026.12.14a"; ` + rule},
		{"1.2.3", `build: unsupported argument "1.2.3"` + build},
		{"v1.2.3\n", `build: unsupported argument "v1.2.3\n"` + build},
		{"v1.0.0-beta", `build: unsupported argument "v1.0.0-beta"` + build},
		{"vv1.2.3", `build: unsupported argument "vv1.2.3"` + build},
	} {
		if out, errOut, code := f.release(t, "", nil, nil, tc.tag, "update", "--tree=wrong", "-y"); code != 2 || errOut != tc.want || out != "" {
			t.Fatalf("%q: exit %d:\n%s%s", tc.tag, code, out, errOut)
		}
	}
	// The release quotes a tag as awk does, which drops one final newline.
	var stderr bytes.Buffer
	b := newBuilder(f.dir, &bytes.Buffer{}, &stderr)
	if code := b.releaseMain([]string{"v1.2.3\n", "update", "--tree=wrong", "-y"}); code != 2 || stderr.String() != `unsupported argument "v1.2.3"; `+rule {
		t.Fatalf("exit %d: %s", code, &stderr)
	}
	for _, tag := range []string{"v0.0.1", "v10.20.30", "v26.12.14", "v26.01.31z", "v00.12.01a"} {
		_, errOut, code := f.release(t, "", nil, nil, tag, "update", "--tree=wrong", "-y")
		if code != 1 || strings.Contains(errOut, rule) || !strings.Contains(errOut, "run ./build.sh prep "+tag+" \"update\" in the intended repository") {
			t.Fatalf("%q: exit %d: %s", tag, code, errOut)
		}
	}
	if f.state(t) != before || f.remoteRefs(t) != "" {
		t.Fatal("a refusal changed the repository")
	}
}

// TestDocReleaseRefusals stops before any change to files, staged entries,
// refs or remote.
func TestDocReleaseRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, want string
		setup      func(t *testing.T, f *relFix) string // returns the --tree value
	}{
		{"existing tag", "release: tag v1.0.0 already exists", func(t *testing.T, f *relFix) string {
			git(t, f.dir, "tag", "v1.0.0")
			return f.tree(t)
		}},
		{"outside Git", "release: run from the root of a Git work tree", func(t *testing.T, f *relFix) string {
			if err := os.RemoveAll(filepath.Join(f.dir, ".git")); err != nil {
				t.Fatal(err)
			}
			return "x"
		}},
		{"wrong branch", "release: branch draft is not the release branch main; check out main and rerun", func(t *testing.T, f *relFix) string {
			git(t, f.dir, "checkout", "-qb", "draft")
			return f.tree(t)
		}},
		{"detached", "release: HEAD is detached; check out the release branch and rerun the release command", func(t *testing.T, f *relFix) string {
			git(t, f.dir, "checkout", "-q", "--detach")
			return f.tree(t)
		}},
		{"no CHANGELOG", "release: CHANGELOG.md is missing in ", func(t *testing.T, f *relFix) string {
			if err := os.Remove(filepath.Join(f.dir, "CHANGELOG.md")); err != nil {
				t.Fatal(err)
			}
			return f.tree(t)
		}},
		{"CHANGELOG shape", "release: CHANGELOG.md does not use the canonical changelog heading and two-column table shape", func(t *testing.T, f *relFix) string {
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": "# Changes\n"})
			return f.tree(t)
		}},
		{"unreadable CHANGELOG", "permission denied\nrelease: CHANGELOG.md does not use the canonical changelog heading", func(t *testing.T, f *relFix) string {
			path := filepath.Join(f.dir, "CHANGELOG.md")
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := os.ReadFile(path); err == nil {
				t.Skip("this user reads a file whatever its mode")
			}
			return "x"
		}},
		{"CHANGELOG row", "release: CHANGELOG.md must contain the exact row | 1.0.0 | update | immediately after Unreleased", func(t *testing.T, f *relFix) string {
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 0.9.0 | earlier |\n| 1.0.0 | update |\n"})
			return f.tree(t)
		}},
		{"duplicate row", "must contain the exact row", func(t *testing.T, f *relFix) string {
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | update |\n| 1.0.0 | update |\n"})
			return f.tree(t)
		}},
		{"tree differs", "release: the files differ from the tree prep prepared; undo the changes made since prep and rerun the release command", func(t *testing.T, f *relFix) string {
			tree := f.tree(t)
			writeFiles(t, f.dir, map[string]string{"extra": "changed\n"})
			return tree
		}},
		{"nothing to commit", "release: no candidate tree changes are available to commit", func(t *testing.T, f *relFix) string {
			// A staged change that the work tree undoes: Git status shows it,
			// but the work tree matches HEAD.
			git(t, f.dir, "add", "-A")
			git(t, f.dir, "commit", "-qm", "other")
			saved, err := os.ReadFile(filepath.Join(f.dir, "CHANGELOG.md"))
			if err != nil {
				t.Fatal(err)
			}
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": "staged\n"})
			git(t, f.dir, "add", "CHANGELOG.md")
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": string(saved)})
			return f.tree(t)
		}},
		{"other HEAD message", "release: clean tree is not a retry because the full HEAD commit message differs from the release message", func(t *testing.T, f *relFix) string {
			git(t, f.dir, "add", "-A")
			git(t, f.dir, "commit", "-qm", "update  more")
			return f.tree(t)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRelFix(t, "existing", "v1.0.0", "update")
			tree := tc.setup(t, f)
			before := f.state(t)
			out, errOut, code := f.release(t, "y\n", nil, nil, "v1.0.0", "update", "--tree="+tree, "-y")
			if code != 1 || !strings.Contains(errOut, tc.want) || strings.Contains(out, "running:") {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			if f.state(t) != before || f.remoteRefs(t) != "" {
				t.Fatal("a refusal changed the repository")
			}
		})
	}
}

// TestDocReleaseApproval refuses an answer other than y and every change or
// failed read around approval, before git add.
func TestDocReleaseApproval(t *testing.T) {
	t.Parallel()
	actions := map[string]string{
		"branch":  "git checkout -qb draft",
		"default": "git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/stable",
		"both":    "git checkout -qb draft && git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/draft",
		"detach":  "git checkout -q --detach",
		"commit":  "git commit --allow-empty -qm concurrent",
		"file":    "printf 'late\\n' > late.txt",
	}
	refuse := func(t *testing.T, state, action, phase, read, reason string, auto bool) {
		t.Helper()
		f := newRelFix(t, state, "v1.0.0", "update")
		tree := f.tree(t)
		marker := f.phase
		saved := f.state(t)
		approved := func() {
			// Nothing changes before approval; then the action changes what it names.
			if f.state(t) != saved {
				t.Error("the release changed the repository before approval")
			}
			if err := os.WriteFile(marker, nil, 0o644); err != nil {
				t.Error(err)
			}
			if action != "" {
				cmd := exec.Command("sh", "-c", actions[action])
				cmd.Dir, cmd.Env = f.dir, fixtureEnv()
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Errorf("%s: %v %s", action, err, out)
				}
			}
			saved = f.state(t)
		}
		args := []string{"v1.0.0", "update", "--tree=" + tree}
		if auto {
			args = append(args, "--yes")
		}
		extra := []string{"FAIL_PHASE=" + phase, "FAIL_READ=" + read}
		out, errOut, code := f.release(t, "y\n", approved, extra, args...)
		if code != 1 || !strings.Contains(errOut, reason) || strings.Contains(out, "running: git add") ||
			f.state(t) != saved || f.remoteRefs(t) != "" {
			t.Fatalf("want %q before any change, got exit %d\n%s%s", reason, code, out, errOut)
		}
		if read != "" {
			if _, err := os.Stat(marker + ".failed"); err != nil || strings.Contains(out, "Proceed with release?") != (phase == "after") {
				t.Fatalf("read failure at the wrong phase:\n%s", out)
			}
		}
	}
	for _, tc := range []struct{ name, state, action, reason string }{
		{"branch", "existing", "branch", "not the release branch"},
		{"automatic", "existing", "branch", "not the release branch"},
		{"default", "existing", "default", "not the release branch"},
		{"both", "existing", "both", "branch changed after approval"},
		{"detach", "existing", "detach", "HEAD is detached"},
		{"commit", "existing", "commit", "HEAD changed after approval"},
		{"first", "unborn", "commit", "HEAD changed after approval"},
		{"retry", "retry", "branch", "not the release branch"},
		{"file", "existing", "file", "candidate tree changed after approval; nothing was staged"},
		{"retry file", "retry", "file", "retry tree changed after approval"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			refuse(t, tc.state, tc.action, "", "", tc.reason, tc.name == "automatic")
		})
	}
	for _, state := range []string{"existing", "unborn"} {
		for _, phase := range []string{"before", "after"} {
			for _, read := range []string{"branch", "default", "ref", "missing", "commit", "empty"} {
				if state == "unborn" && read == "empty" {
					continue
				}
				t.Run(state+"/"+phase+"/"+read, func(t *testing.T) {
					t.Parallel()
					refuse(t, state, "", phase, read, "release: cannot read", false)
				})
			}
		}
	}
	t.Run("retry status", func(t *testing.T) {
		t.Parallel()
		refuse(t, "retry", "", "after", "status", "release: cannot read Git status on retry", false)
	})
	t.Run("answer", func(t *testing.T) {
		t.Parallel()
		for _, answer := range []string{"n\n", "", "yes\n", " y\n"} {
			f := newRelFix(t, "existing", "v1.0.0", "update")
			before := f.state(t)
			out, errOut, code := f.release(t, answer, nil, nil, "v1.0.0", "update", "--tree="+f.tree(t))
			if code != 1 || errOut != "release aborted\n" || !strings.HasSuffix(out, "Proceed with release? (y/N): ") || f.state(t) != before {
				t.Fatalf("%q: exit %d:\n%s%s", answer, code, out, errOut)
			}
		}
		// read accepts a last line without a newline, and drops NUL bytes.
		for _, answer := range []string{"Y", "y\x00\n"} {
			f := newRelFix(t, "existing", "v1.0.0", "update")
			if out, errOut, code := f.release(t, answer, nil, nil, "v1.0.0", "update", "--tree="+f.tree(t)); code != 0 {
				t.Fatalf("%q: exit %d:\n%s%s", answer, code, out, errOut)
			}
		}
	})
	t.Run("git shares stdin", func(t *testing.T) {
		t.Parallel()
		// Bash Git commands inherit stdin: one that reads a line leaves the
		// next line to the prompt.
		f := newRelFix(t, "existing", "v1.0.0", "update")
		seen := filepath.Join(t.TempDir(), "seen")
		before := f.hook(t, `if [ "$*" = "rev-parse --show-toplevel" ]; then IFS= read -r line; printf '%s' "$line" >"`+seen+`"; fi
`)
		out, errOut, code := f.release(t, "marker\ny\n", nil, []string{"FAKE_BEFORE=" + before}, "v1.0.0", "update", "--tree="+f.tree(t))
		if data, _ := os.ReadFile(seen); code != 0 || string(data) != "marker" {
			t.Fatalf("exit %d, git read %q:\n%s%s", code, data, out, errOut)
		}
	})
	t.Run("candidate uses checked commit", func(t *testing.T) {
		t.Parallel()
		f := newRelFix(t, "existing", "v1.0.0", "update")
		trace := filepath.Join(t.TempDir(), "trace")
		before := f.hook(t, `if [ "$1" = read-tree ]; then echo "$2" >>"`+trace+`"; fi
if [ "$*" = "rev-parse -q --verify refs/heads/main" ]; then echo "redundant lookup" >>"`+trace+`"; exit 128; fi
`)
		head := f.git(t, "rev-parse", "HEAD")
		out, errOut, code := f.release(t, "", nil, []string{"FAKE_BEFORE=" + before}, "v1.0.0", "update", "--tree="+f.tree(t), "--yes")
		if data, _ := os.ReadFile(trace); code != 0 || string(data) != head+"\n"+head+"\n" {
			t.Fatalf("exit %d, trace %q:\n%s%s", code, data, out, errOut)
		}
	})
	for _, state := range []string{"existing", "unborn"} {
		t.Run("commit status/"+state, func(t *testing.T) {
			t.Parallel()
			f := newRelFix(t, state, "v1.0.0", "update")
			before := f.hook(t, `if [ "$1" = status ] && [ "$("$REAL_GIT" log -1 --format=%s 2>/dev/null)" = update ]; then exit 128; fi
`)
			undo := "git update-ref -d HEAD"
			if state == "existing" {
				undo = "git reset --soft " + f.git(t, "rev-parse", "HEAD")
			}
			out, errOut, code := f.release(t, "", nil, []string{"FAKE_BEFORE=" + before}, "v1.0.0", "update", "--tree="+f.tree(t), "--yes")
			if code != 1 || !strings.Contains(errOut, "release: cannot read Git status after commit\n") ||
				!strings.HasSuffix(errOut, "recovery: no tag or push was attempted; to undo the release commit and keep its files, run:\n  "+undo+"\n") ||
				f.git(t, "show", "-s", "--format=%s", "HEAD") != "update" || f.git(t, "tag", "--list") != "" || f.remoteRefs(t) != "" {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestDocReleaseCorruption refuses each corrupted step before any push, and
// the printed undo command restores HEAD and keeps the release files.
func TestDocReleaseCorruption(t *testing.T) {
	t.Parallel()
	const commitTree = `if [ "$1" = commit ]; then printf 'corrupt\n' >> notes.txt; "$REAL_GIT" add notes.txt; "$REAL_GIT" commit --amend --no-verify -qm 'guard safety'; fi
`
	for _, tc := range []struct {
		name, mutation, refusal string
		undo, unborn            bool
	}{
		{"staged tree", `if [ "$1" = add ] && [ -z "${GIT_INDEX_FILE:-}" ]; then printf 'corrupt\n' >> notes.txt; "$REAL_GIT" add notes.txt; fi
`, "staged tree differs from the approved candidate", false, false},
		{"committed tree", commitTree, "new commit differs from the approved candidate tree", true, false},
		{"committed tree, first commit", commitTree, "new commit differs from the approved candidate tree", true, true},
		{"commit message", `if [ "$1" = commit ]; then "$REAL_GIT" commit --amend --no-verify -qm 'wrong message'; fi
`, "new commit message differs from the approved release message", true, false},
		{"dirt after commit", `if [ "$1" = commit ]; then printf 'corrupt\n' >> notes.txt; fi
`, "working tree is not clean after commit", true, false},
		{"tag target", `if [ "$1" = tag ]; then "$REAL_GIT" tag -f v1.0.0 HEAD^ >/dev/null; fi
`, "created tag does not identify verified HEAD", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			state := "existing"
			if tc.unborn {
				state = "unborn"
			}
			f := newRelFix(t, state, "v1.0.0", "guard safety")
			baseline := ""
			if !tc.unborn {
				baseline = f.git(t, "rev-parse", "HEAD")
			}
			writeFiles(t, f.dir, map[string]string{"notes.txt": "candidate\n"})
			after := f.hook(t, tc.mutation)
			out, errOut, code := f.release(t, "", nil, []string{"FAKE_AFTER=" + after}, "v1.0.0", "guard safety", "--tree="+f.tree(t), "--yes")
			if code != 1 || !strings.Contains(errOut, tc.refusal) || strings.Contains(out, "running: git push") || f.remoteRefs(t) != "" {
				t.Fatalf("corrupted %s was not refused before push: exit %d\n%s%s", tc.name, code, out, errOut)
			}
			const lead = "recovery: no tag or push was attempted; to undo the release commit and keep its files, run:\n  "
			_, rest, found := strings.Cut(errOut, lead)
			if found != tc.undo {
				t.Fatalf("undo command printed = %v, want %v:\n%s", found, tc.undo, errOut)
			}
			if tc.name == "tag target" && f.git(t, "tag", "--list") != "v1.0.0" {
				t.Fatal("the local tag is gone")
			}
			if !tc.undo {
				return
			}
			undo, _, _ := strings.Cut(rest, "\n")
			committed, files := f.git(t, "rev-parse", "HEAD^{tree}"), f.files(t)
			cmd := exec.Command("sh", "-c", undo)
			cmd.Dir, cmd.Env = f.dir, fixtureEnv()
			if got, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("undo %q: %v\n%s", undo, err, got)
			}
			head, _ := exec.Command("git", "-C", f.dir, "rev-parse", "-q", "--verify", "HEAD").Output()
			if strings.TrimSpace(string(head)) != baseline {
				t.Fatalf("undo %q left HEAD at %q, want %q", undo, head, baseline)
			}
			// The release commit's files stay staged, and the work tree is untouched.
			if f.git(t, "write-tree") != committed || f.files(t) != files {
				t.Fatalf("undo %q changed the staged or work-tree files", undo)
			}
		})
	}
}

// TestDocReleasePushFailure prints the recovery for a failed tag push and a
// failed branch push.
func TestDocReleasePushFailure(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, hook, want string }{
		{"tag", "#!/bin/sh\nexit 1\n", "git push tag failed: git push tag failed: exit status 1\n\n" +
			"completed before failure: git add, git commit, git tag\n\n" +
			"recovery: tag v1.0.0 exists locally but was not pushed\n" +
			"  to retry push: git push origin v1.0.0 && git push -u origin HEAD\n  to remove tag: git tag -d v1.0.0\n"},
		{"branch", "#!/bin/sh\nwhile read old new ref; do case $ref in refs/heads/*) exit 1 ;; esac; done\n",
			"git push branch failed: git push branch failed: exit status 1\n\n" +
				"completed before failure: git add, git commit, git tag, git push tag\n\n" +
				"recovery: tag v1.0.0 was pushed but the branch push failed\n  to retry: git push -u origin HEAD\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRelFix(t, "existing", "v1.0.0", "update")
			writeFiles(t, filepath.Join(f.remote, "hooks"), map[string]string{"pre-receive": tc.hook})
			if err := os.Chmod(filepath.Join(f.remote, "hooks", "pre-receive"), 0o755); err != nil {
				t.Fatal(err)
			}
			out, errOut, code := f.release(t, "", nil, nil, "v1.0.0", "update", "--tree="+f.tree(t), "--yes")
			if code != 1 || !strings.HasSuffix(errOut, tc.want) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
	t.Run("signal", func(t *testing.T) {
		t.Parallel()
		// A push that a signal ends reports the shell's status, 128 plus the signal.
		f := newRelFix(t, "existing", "v1.0.0", "update")
		before := f.hook(t, `if [ "$1" = push ]; then kill -TERM $$; fi
`)
		out, errOut, code := f.release(t, "", nil, []string{"FAKE_BEFORE=" + before}, "v1.0.0", "update", "--tree="+f.tree(t), "--yes")
		if code != 1 || !strings.Contains(errOut, "git push tag failed: git push tag failed: exit status 143\n") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestDocReleaseCleanupFailure keeps a finished release's status when its
// temporary folder cannot be removed, as Bash does.
func TestDocReleaseCleanupFailure(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root removes a folder whatever its parent's mode")
	}
	f := newRelFix(t, "existing", "v1.0.0", "update")
	t.Cleanup(func() { _ = os.Chmod(f.tmp, 0o755) })
	after := f.hook(t, `if [ "$*" = "push -u origin HEAD" ]; then chmod 555 "$TMPDIR"; fi
`)
	out, errOut, code := f.release(t, "", nil, []string{"FAKE_AFTER=" + after}, "v1.0.0", "update", "--tree="+f.tree(t), "--yes")
	if code != 0 || !strings.Contains(errOut, "cleanup failed for owned path") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}

// waitExit waits for cmd, and kills it when it has not ended in 30 seconds.
func waitExit(t *testing.T, cmd *exec.Cmd) int {
	t.Helper()
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatal("the release did not end")
	}
	return cmd.ProcessState.ExitCode()
}

// TestDocReleaseChild runs a release as a child process of the signal and
// environment tests, from the real process environment and stdin. The stack
// and message default to doc and update.
func TestDocReleaseChild(t *testing.T) {
	dir := os.Getenv("GAVEL_RELEASE_CHILD_DIR")
	if dir == "" {
		t.Skip("runs only as the child of TestDocReleaseSignal and TestDocReleaseEnvironment")
	}
	b := newBuilder(dir, os.Stdout, os.Stderr)
	b.color = false
	stack, message := cmp.Or(os.Getenv("GAVEL_RELEASE_CHILD_STACK"), "doc"), cmp.Or(os.Getenv("GAVEL_RELEASE_CHILD_MESSAGE"), "update")
	args := []string{stack, "v1.0.0", "v1.0.0", message, "--tree=" + os.Getenv("GAVEL_RELEASE_CHILD_TREE")}
	if os.Getenv("GAVEL_RELEASE_CHILD_YES") != "" {
		args = append(args, "--yes")
	}
	os.Exit(b.main("v1.0.0", args))
}

// startRelease runs the release in a child test binary with the fixture's
// environment, and waits until ready names a file or, when ready is empty,
// the output holds the prompt. It returns the child and its output.
func startRelease(t *testing.T, f *relFix, ready string, extra ...string) (*exec.Cmd, func() string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestDocReleaseChild$")
	cmd.Env = append(slices.Clone(f.env), append(extra, "GAVEL_RELEASE_CHILD_DIR="+f.dir, "GAVEL_RELEASE_CHILD_TREE="+f.tree(t))...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stdin.Close() })
	// A file, not a buffer, so the test can read it while the child writes.
	log := filepath.Join(t.TempDir(), "out")
	file, err := os.Create(log)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	cmd.Stdout, cmd.Stderr = file, file
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	out := func() string {
		data, _ := os.ReadFile(log)
		return string(data)
	}
	isReady := func() bool {
		if ready == "" {
			return strings.Contains(out(), "Proceed with release?")
		}
		_, err := os.Stat(ready)
		return err == nil
	}
	for begin := time.Now(); !isReady(); time.Sleep(20 * time.Millisecond) {
		if time.Since(begin) > 30*time.Second {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("the release did not reach the signal point:\n%s", out())
		}
	}
	return cmd, out
}

// TestDocReleaseEnvironment runs Git with the caller's GIT_OPTIONAL_LOCKS, as
// the Bash release does; the fake git sees the environment Git gets.
func TestDocReleaseEnvironment(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, entry, want string }{
		{"set", "GIT_OPTIONAL_LOCKS=1", "1"},
		{"unset", "", "unset"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRelFix(t, "existing", "v1.0.0", "update")
			f.env = slices.DeleteFunc(f.env, func(entry string) bool { return strings.HasPrefix(entry, "GIT_OPTIONAL_LOCKS=") })
			if tc.entry != "" {
				f.env = append(f.env, tc.entry)
			}
			seen := filepath.Join(t.TempDir(), "seen")
			before := f.hook(t, `if [ "$1" = commit ]; then printf '%s' "${GIT_OPTIONAL_LOCKS-unset}" >"`+seen+`"; fi
`)
			cmd, out := startRelease(t, f, "", "GAVEL_RELEASE_CHILD_YES=1", "FAKE_BEFORE="+before)
			if code := waitExit(t, cmd); code != 0 {
				t.Fatalf("exit %d:\n%s", code, out())
			}
			if data, _ := os.ReadFile(seen); string(data) != tc.want {
				t.Fatalf("git commit saw GIT_OPTIONAL_LOCKS %q, want %q", data, tc.want)
			}
		})
	}
}

// TestDocReleaseSignal ends a release waiting at its prompt with each signal:
// the exit status is 128 plus the signal, and the temporary folder is gone.
// A signal to the release alone lets a running Git command finish, and no
// later Git command starts, as Bash runs its trap after the foreground command.
func TestDocReleaseSignal(t *testing.T) {
	t.Parallel()
	start := startRelease
	owned := func(f *relFix) []string {
		found, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-release.*"))
		return found
	}
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			t.Parallel()
			f := newRelFix(t, "existing", "v1.0.0", "update")
			cmd, out := start(t, f, "")
			if len(owned(f)) != 1 {
				t.Fatalf("temporary folder %v", owned(f))
			}
			if err := cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			if code := waitExit(t, cmd); code != 128+int(sig) || len(owned(f)) != 0 {
				t.Fatalf("exit %d, left %v:\n%s", code, owned(f), out())
			}
		})
	}
	t.Run("during commit", func(t *testing.T) {
		t.Parallel()
		f := newRelFix(t, "existing", "v1.0.0", "update")
		blocked, proceed := filepath.Join(t.TempDir(), "blocked"), filepath.Join(t.TempDir(), "proceed")
		before := f.hook(t, `if [ "$1" = commit ]; then : >"`+blocked+`"; while [ ! -e "`+proceed+`" ]; do sleep 0.05; done; fi
`)
		cmd, out := start(t, f, blocked, "GAVEL_RELEASE_CHILD_YES=1", "FAKE_BEFORE="+before)
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		// Give the release time to act on the signal before the commit goes on.
		time.Sleep(300 * time.Millisecond)
		writeFiles(t, filepath.Dir(proceed), map[string]string{"proceed": ""})
		code := waitExit(t, cmd)
		if code != 143 || len(owned(f)) != 0 || f.git(t, "show", "-s", "--format=%s", "HEAD") != "update" ||
			f.git(t, "tag", "--list") != "" || strings.Contains(out(), "running: git tag") {
			t.Fatalf("exit %d, left %v; want the commit finished, then exit 143 before the tag:\n%s", code, owned(f), out())
		}
	})
	// A signal from a Git child, as it ends: after the tag push no branch push
	// starts, and after the last push the release still ends with the signal.
	for _, tc := range []struct{ name, step, pushes string }{
		{"during tag push", "push origin v1.0.0", "push origin v1.0.0\n"},
		{"after last push", "push -u origin HEAD", "push origin v1.0.0\npush -u origin HEAD\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRelFix(t, "existing", "v1.0.0", "update")
			// Record each push as it starts, so one that fails still shows.
			trace := filepath.Join(t.TempDir(), "pushes")
			before := f.hook(t, `if [ "$1" = push ]; then printf '%s\n' "$*" >>"`+trace+`"; fi
`)
			after := f.hook(t, `if [ "$*" = "`+tc.step+`" ]; then kill -TERM "$PPID"; fi
`)
			cmd, out := start(t, f, "", "GAVEL_RELEASE_CHILD_YES=1", "FAKE_BEFORE="+before, "FAKE_AFTER="+after)
			code := waitExit(t, cmd)
			if data, _ := os.ReadFile(trace); code != 143 || string(data) != tc.pushes || len(owned(f)) != 0 {
				t.Fatalf("exit %d, pushes %q, left %v:\n%s", code, data, owned(f), out())
			}
		})
	}
}
