package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stateDiff lists the lines that only one of two gitState results holds: "-"
// for a line that left, "+" for one that came.
func stateDiff(before, after string) string {
	old, now := strings.Split(before, "\n"), strings.Split(after, "\n")
	var b strings.Builder
	for _, line := range old {
		if !slices.Contains(now, line) {
			b.WriteString("- " + line + "\n")
		}
	}
	for _, line := range now {
		if !slices.Contains(old, line) {
			b.WriteString("+ " + line + "\n")
		}
	}
	return b.String()
}

// gitCmd is a git command in dir with the fixtures' environment.
func gitCmd(dir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, fixtureEnv()
	return cmd
}

// cleanTag is prep's refusal when HEAD is at tag and nothing changed.
func cleanTag(tag string) string {
	return "prep: nothing to release: HEAD is at " + tag + " and working tree is clean"
}

// gitState reads the fixture's files, .git included, and the common Git
// folder of a linked worktree, which holds its index and HEAD.
func gitState(t *testing.T, dir string) string {
	t.Helper()
	state := treeState(t, dir)
	if info, err := os.Lstat(filepath.Join(dir, ".git")); err == nil && !info.IsDir() {
		cmd := gitCmd(dir, "rev-parse", "--git-common-dir")
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		common := strings.TrimSpace(string(out))
		if !filepath.IsAbs(common) {
			common = filepath.Join(dir, common)
		}
		state += treeState(t, common)
	}
	return state
}

// checkTagPrep runs prep's dry run, then prep, with extra variables. With a
// refusal, each fails with it and changes nothing; otherwise the dry run
// previews and changes nothing, and prep prints the release command for the
// tree it prepared. blocked names a path that loses every permission during
// each run.
func checkTagPrep(t *testing.T, f *relFix, extra []string, version, refusal, blocked string) {
	t.Helper()
	for _, dry := range []bool{true, false} {
		args := []string{version, "update"}
		if dry {
			args = append([]string{"-n"}, args...)
		}
		before := gitState(t, f.dir)
		var mode os.FileMode
		if blocked != "" {
			info, err := os.Stat(blocked)
			if err != nil {
				t.Fatal(err)
			}
			mode = info.Mode().Perm()
			if err := os.Chmod(blocked, 0); err != nil {
				t.Fatal(err)
			}
		}
		tools := readText(f.toolLog)
		out, errOut, code := f.prep(t, extra, args...)
		if (refusal != "" || dry) && f.toolLog != "" && readText(f.toolLog) != tools {
			t.Fatalf("%v ran the stack's tools:\n%s", args, strings.TrimPrefix(readText(f.toolLog), tools))
		}
		if blocked != "" {
			if err := os.Chmod(blocked, mode); err != nil {
				t.Fatal(err)
			}
			rel, _ := filepath.Rel(filepath.Join(f.dir, ".git"), blocked)
			if !strings.Contains(errOut, rel) || !strings.Contains(errOut, "check the reference") {
				t.Fatalf("%v: no tag path or remedy:\n%s", args, errOut)
			}
		}
		all := out + errOut
		if refusal != "" || dry {
			if after := gitState(t, f.dir); after != before || strings.Contains(all, "--tree=") {
				t.Fatalf("%v wrote files or printed a release command:\n%s\nchanged paths:\n%s", args, all, stateDiff(before, after))
			}
		}
		switch {
		case refusal != "":
			if code == 0 || !strings.Contains(errOut, refusal) {
				t.Fatalf("%v: exit %d, want %q:\n%s", args, code, refusal, all)
			}
			if strings.Contains(refusal, "cannot read") && strings.Contains(all, "nothing to release") {
				t.Fatalf("%v: a read failure reported as clean:\n%s", args, all)
			}
			// Each fixture's unreadable tag is refs/tags/nested/other.
			if refusal == "cannot read tag" && blocked == "" &&
				(!strings.Contains(errOut, "refs/tags/nested/other") || !strings.Contains(errOut, "check the reference")) {
				t.Fatalf("%v: no broken reference or remedy:\n%s", args, errOut)
			}
			if strings.Contains(refusal, "nothing to release") && !strings.Contains("\n"+errOut, "\n"+refusal+"\n") {
				t.Fatalf("%v: wrong clean-tag diagnostic:\n%s", args, all)
			}
		case code != 0:
			t.Fatalf("%v: exit %d:\n%s", args, code, all)
		case dry:
			if !strings.Contains(all, "CHANGELOG.md") {
				t.Fatalf("%v: no preview:\n%s", args, all)
			}
		case !strings.Contains(all, "--tree="+f.tree(t)):
			t.Fatalf("%v: wrong prepared tree:\n%s", args, all)
		}
	}
}

// Prep refuses when HEAD is at a tag and the tree is clean, whatever the tag
// is or where it is stored, and goes on when there is something to release.
// A tag that names the version already stops it.
func TestPrepCleanTag(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"lightweight", "annotated", "packed", "multiple", "ignored", "linked", "trace", "global", "non-release"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			tag := "v1.0.1"
			if kind == "non-release" {
				tag = "snapshot/one"
			}
			if kind == "annotated" || kind == "packed" {
				git(t, f.dir, "tag", "-a", tag, "-m", "annotated")
			} else {
				git(t, f.dir, "tag", tag)
			}
			var extra []string
			switch kind {
			case "packed":
				git(t, f.dir, "pack-refs", "--all")
				if err := os.RemoveAll(filepath.Join(f.dir, ".git/refs/tags")); err != nil {
					t.Fatal(err)
				}
			case "multiple":
				tag = "checkpoint"
				git(t, f.dir, "tag", tag)
				git(t, f.dir, "branch", tag)
			case "ignored":
				writeFiles(t, f.dir, map[string]string{".git/info/exclude": "ignored.txt\n", "ignored.txt": "ignored"})
			case "linked":
				work := filepath.Join(t.TempDir(), "linked worktree")
				git(t, f.dir, "checkout", "--detach", "-q")
				git(t, f.dir, "worktree", "add", "-q", work, "main")
				f.dir = work
			case "trace":
				extra = []string{"GIT_TRACE=1"}
			case "global":
				cfg := filepath.Join(t.TempDir(), "global")
				writeFiles(t, filepath.Dir(cfg), map[string]string{"global": "[trace2]\n normalTarget = 1\n perfTarget = 1\n eventTarget = 1\n"})
				extra = []string{"GIT_CONFIG_GLOBAL=" + cfg}
			}
			checkTagPrep(t, f, extra, "v1.2.3", cleanTag(tag), "")
		})
	}
	for _, kind := range []string{"new", "orphan", "first", "later", "empty", "other", "staged", "unstaged", "untracked", "trace", "unicode"} {
		t.Run("allow/"+kind, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			path := filepath.Join(f.dir, "notes.txt")
			if kind == "unstaged" {
				writeFiles(t, f.dir, map[string]string{"notes.txt": "committed\n"})
				f.commitAll(t)
			}
			if kind != "new" && kind != "first" && kind != "trace" {
				git(t, f.dir, "tag", "v1.0.1")
			}
			var extra []string
			switch kind {
			case "unicode":
				git(t, f.dir, "-c", "core.precomposeUnicode=false", "tag", "cafe\u0301")
				git(t, f.dir, "config", "core.precomposeUnicode", "true")
				git(t, f.dir, "commit", "--allow-empty", "-qm", "later")
			case "new":
				if err := os.Rename(filepath.Join(f.dir, ".git"), filepath.Join(t.TempDir(), "old")); err != nil {
					t.Fatal(err)
				}
				git(t, f.dir, "init", "-q")
			case "orphan":
				git(t, f.dir, "checkout", "--orphan", "first", "-q")
				git(t, f.dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/first")
			case "later", "empty":
				if kind == "later" {
					writeFiles(t, f.dir, map[string]string{"notes.txt": "later"})
					git(t, f.dir, "add", "notes.txt")
				}
				git(t, f.dir, "commit", "--allow-empty", "-qm", "later")
			case "other":
				git(t, f.dir, "checkout", "--orphan", "other", "-q")
				git(t, f.dir, "commit", "-qm", "unrelated")
				git(t, f.dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/other")
			case "staged":
				writeFiles(t, f.dir, map[string]string{"notes.txt": "pending"})
				git(t, f.dir, "add", "notes.txt")
			case "unstaged":
				writeFiles(t, f.dir, map[string]string{"notes.txt": "pending"})
			case "untracked":
				git(t, f.dir, "config", "status.showUntrackedFiles", "no")
				writeFiles(t, f.dir, map[string]string{"notes.txt": "pending"})
			case "trace":
				extra = []string{"GIT_TRACE=1"}
			}
			if kind == "staged" || kind == "unstaged" || kind == "untracked" {
				before, index := readText(path), f.raw(t, "ls-files", "--stage", "--", path)
				checkTagPrep(t, f, extra, "v1.2.3", "", "")
				if readText(path) != before || f.raw(t, "ls-files", "--stage", "--", path) != index {
					t.Fatal("prep changed an unrelated file or its staging")
				}
				return
			}
			checkTagPrep(t, f, extra, "v1.2.3", "", "")
		})
	}
	t.Run("duplicate", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		git(t, f.dir, "tag", "v1.2.3")
		for range 2 {
			checkTagPrep(t, f, nil, "v1.2.3", "prep: tag v1.2.3 already exists", "")
			writeFiles(t, f.dir, map[string]string{"notes.txt": "pending\n"})
		}
	})
	// A dated version follows its earlier dated tag.
	t.Run("dated", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		git(t, f.dir, "tag", "-a", "v26.12.14a", "-m", "dated")
		checkTagPrep(t, f, nil, "v26.12.14b", cleanTag("v26.12.14a"), "")
		writeFiles(t, f.dir, map[string]string{"notes.txt": "pending\n"})
		checkTagPrep(t, f, nil, "v26.12.14b", "", "")
	})
}

// A tag of a tree or a blob is not a release of HEAD.
func TestPrepNonCommitTags(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"HEAD^{tree}", "HEAD:plan.md"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			git(t, f.dir, "tag", "light", target)
			git(t, f.dir, "tag", "-a", "annotation", "-m", "object", target)
			git(t, f.dir, "tag", "v1.0.1")
			checkTagPrep(t, f, nil, "v1.2.3", cleanTag("v1.0.1"), "")
			git(t, f.dir, "tag", "-d", "v1.0.1")
			checkTagPrep(t, f, nil, "v1.2.3", "", "")
		})
	}
}

// A tag reference prep cannot read, in files or in reftable storage, stops
// it with the reference and a remedy, never as a clean tree.
func TestPrepTagStorage(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"directory", "nested", "file", "missing object", "annotation", "broken"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			git(t, f.dir, "tag", "nested/other")
			git(t, f.dir, "commit", "--allow-empty", "-qm", "later")
			root := filepath.Join(f.dir, ".git/refs/tags")
			ref := filepath.Join(root, "nested/other")
			switch kind {
			case "annotation":
				cmd := gitCmd(f.dir, "hash-object", "-w", "--stdin")
				cmd.Stdin = strings.NewReader("object\n")
				out, err := cmd.Output()
				if err != nil {
					t.Fatal(err)
				}
				oid := strings.TrimSpace(string(out))
				git(t, f.dir, "tag", "-f", "-a", "nested/other", "-m", "object", oid)
				if err := os.Remove(filepath.Join(f.dir, ".git/objects", oid[:2], oid[2:])); err != nil {
					t.Fatal(err)
				}
			case "broken":
				writeFiles(t, root, map[string]string{"nested/other": "broken\n"})
			case "missing object":
				writeFiles(t, root, map[string]string{"nested/other": strings.Repeat("a", len(strings.TrimSpace(readText(ref)))) + "\n"})
			default:
				if os.Geteuid() == 0 {
					t.Skip("root can read files regardless of permissions")
				}
				blocked := map[string]string{"directory": root, "nested": filepath.Dir(ref), "file": ref}[kind]
				checkTagPrep(t, f, nil, "v1.2.3", "cannot read tag", blocked)
				return
			}
			checkTagPrep(t, f, nil, "v1.2.3", "cannot read tag", "")
			if out, errOut, _ := f.prep(t, nil, "v1.2.3", "update"); !strings.Contains(errOut, "refs/tags/nested/other") || !strings.Contains(errOut, "check the reference") {
				t.Fatalf("no broken reference or remedy:\n%s%s", out, errOut)
			}
		})
	}
	for _, state := range []string{"tagged", "untagged"} {
		t.Run("reftable/"+state, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			if format, _ := gitCmd(f.dir, "rev-parse", "--show-ref-format").Output(); strings.TrimSpace(string(format)) == "--show-ref-format" {
				t.Skip("this Git has no reftable storage")
			}
			remote := f.git(t, "remote", "get-url", "origin")
			if err := os.Rename(filepath.Join(f.dir, ".git"), filepath.Join(t.TempDir(), "old")); err != nil {
				t.Fatal(err)
			}
			git(t, f.dir, "init", "-q", "--ref-format=reftable")
			git(t, f.dir, "remote", "add", "origin", remote)
			f.commitAll(t)
			want := ""
			if state == "untagged" {
				git(t, f.dir, "symbolic-ref", "refs/tags/nested/other", "refs/heads/missing")
				checkTagPrep(t, f, nil, "v1.2.3", "cannot read tag", "")
				git(t, f.dir, "symbolic-ref", "--delete", "refs/tags/nested/other")
			} else {
				git(t, f.dir, "tag", "release")
				want = cleanTag("release")
			}
			checkTagPrep(t, f, nil, "v1.2.3", want, "")
		})
	}
}

// Git's trace on standard error neither breaks prep's HEAD check nor the
// release, on an existing or an unborn branch, and a first prep on an
// orphan branch prints its tree.
func TestHeadUnderGitTrace(t *testing.T) {
	t.Parallel()
	t.Run("prep", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		checkTagPrep(t, f, []string{"GIT_TRACE=1"}, "v1.2.3", "", "")
	})
	t.Run("first prep", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		git(t, f.dir, "checkout", "--orphan", "first", "-q")
		git(t, f.dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/first")
		checkTagPrep(t, f, nil, "v1.2.3", "", "")
	})
	for _, state := range []string{"existing", "unborn"} {
		t.Run("release/"+state, func(t *testing.T) {
			t.Parallel()
			f := newRelFix(t, state, "v1.2.3", "update")
			tree := f.tree(t)
			out, errOut, code := f.release(t, "", nil, []string{"GIT_TRACE=1"}, "v1.2.3", "update", "--tree="+tree, "--yes")
			tagged, err := exec.Command("git", "-C", f.remote, "rev-parse", "v1.2.3^{tree}").Output()
			if code != 0 || err != nil || strings.TrimSpace(string(tagged)) != tree {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// The version inside an earlier row's summary, or a version cell that
// matches it only as a pattern, is not a row for it.
func TestPrepChangelogLookalike(t *testing.T) {
	t.Parallel()
	f := newPrepFix(t, false)
	writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 0.0.9 | prepares \\| 0.1.0 |\n| 0a1b0 | dotless |\n"})
	f.commitAll(t)
	checkTagPrep(t, f, nil, "v0.1.0", "", "")
}

// A detached HEAD stops every stack's prep and every release, whatever its
// tag and files.
func TestPrepDetached(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"doc", "rust", "swift", "go"} {
		for _, kind := range []string{"plain", "tagged", "dirty"} {
			t.Run(stack+"/"+kind, func(t *testing.T) {
				t.Parallel()
				var f *relFix
				switch stack {
				case "doc":
					f = newPrepFix(t, true)
				case "rust":
					f = newRustPrepFix(t, "lib")
				case "swift":
					f = newSwiftPrepFix(t)
				default:
					f = newGoFix(t, goModFile)
				}
				git(t, f.dir, "checkout", "-q", "--detach")
				if kind != "plain" {
					git(t, f.dir, "tag", "v1.0.1")
				}
				if kind == "dirty" {
					writeFiles(t, f.dir, map[string]string{"notes.txt": "dirty\n"})
				}
				checkTagPrep(t, f, nil, "v1.2.3", "prep: HEAD is detached; check out the release branch and rerun the prep command", "")
				// The Go release only reads go.mod with go before it checks
				// HEAD; the Swift and Rust releases run no tool before the refusal.
				read := map[string]string{"go": "local|mod edit -json go.mod\n"}[stack]
				before, tools := gitState(t, f.dir), readText(f.toolLog)
				out, errOut, code := f.release(t, "", nil, nil, "v1.2.3", "update", "--tree=wrong", "--yes")
				if code != 1 || !strings.Contains(errOut, "release: HEAD is detached; check out the release branch and rerun the release command") ||
					gitState(t, f.dir) != before || readText(f.toolLog) != tools+read {
					t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
				}
			})
		}
	}
}
