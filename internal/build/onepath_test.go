package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stacks lists every stack, for the tests of what prep and release share.
var stacks = []string{"doc", "swift", "rust", "go"}

// stackFix is a prep and release fixture for stack. The Go fixture has one
// utility, widget, at version 0.1.0.
func stackFix(t *testing.T, stack string) *relFix {
	t.Helper()
	switch stack {
	case "doc":
		return newPrepFix(t, true)
	case "swift":
		return newSwiftPrepFix(t)
	case "rust":
		return newRustPrepFix(t, "lib")
	}
	return newGoFix(t, goModFile, "widget")
}

const restoreNotice = "prep: failed after it began writing; to restore the planned files as they were before prep, run this\n" +
	"from the repository root before you edit them; it overwrites them:\n  git --literal-pathspecs restore --source="

// TestPrepWriteFails fails one write to standard output in each stack. Prep
// prints the error, exits 1 and takes no later step. Before the first file
// write nothing changes; after it the restore command follows and brings the
// files back.
func TestPrepWriteFails(t *testing.T) {
	t.Parallel()
	type write struct {
		text    string // the write that fails holds this text
		args    []string
		written bool // the failure comes after the first file write
		kept    int  // the AC files, of two, that prep has not deleted by then
	}
	run := []string{"v1.2.3", "ship AC1 AC2"}
	writes := []write{
		{"Stages a release", []string{"--help"}, false, 2},
		{"changelog rows:", append([]string{"-n"}, run...), false, 2},
		{"prep: deleted", run, true, 1},
		{"Package complete", run, true, 0},
		{"Run below", run, true, 0},
	}
	own := map[string][]write{
		"rust": {{"prep: updated Cargo.toml", run, true, 2}, {"prep: refresh Cargo.lock\n", run, true, 2},
			{"refresh Cargo.lock: passed", run, true, 2}},
		"go": {{"prep: verified README usage line", run, true, 0}},
	}
	for _, stack := range stacks {
		for _, w := range append(slices.Clone(writes), own[stack]...) {
			t.Run(stack+"/"+strings.TrimSpace(w.text), func(t *testing.T) {
				t.Parallel()
				f := stackFix(t, stack)
				writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n", "gavel/ac2-two.md": "plan\n"})
				before := f.files(t)
				var stdout, stderr bytes.Buffer
				b := fixtureBuilder(f.dir, slices.Clone(f.env), failOn{w.text, &stdout}, &stderr)
				code := b.main("v1.0.0", append([]string{"v1.0.0", "prep"}, w.args...))
				errOut := stderr.String()
				if code != 1 || !strings.HasPrefix(errOut, "report closed\n") || strings.Contains(stdout.String(), "Run below") {
					t.Fatalf("exit %d:\n%s%s", code, &stdout, errOut)
				}
				// Prep stops at the failed write: it deletes no later AC file.
				if kept, _ := filepath.Glob(filepath.Join(f.dir, "gavel", "ac*.md")); len(kept) != w.kept {
					t.Fatalf("AC files left %v, want %d:\n%s%s", kept, w.kept, &stdout, errOut)
				}
				if !w.written {
					if errOut != "report closed\n" || f.files(t) != before {
						t.Fatalf("a failed write before the file writes changed files or printed more:\n%s", errOut)
					}
					return
				}
				if !strings.HasPrefix(errOut, "report closed\n"+restoreNotice) {
					t.Fatalf("no restore command:\n%s", errOut)
				}
				f.restore(t, errOut)
				if f.files(t) != before {
					t.Fatalf("the restore command did not bring back the planned files:\n%s", f.files(t))
				}
			})
		}
	}
}

// TestPrepDryRunLayout prints one dry-run layout in every stack: the stack's
// version bump lines, the changelog row with its message, and the AC files.
func TestPrepDryRunLayout(t *testing.T) {
	t.Parallel()
	bumps := map[string]string{
		"doc":   "",
		"swift": "version bumps:\n  a lone executable's ProgramVersion.swift and README usage lines, found with swift package describe\n",
		"rust":  "version bumps:\n  Cargo.toml [package].version: 0.1.0 -> 1.2.3\n  Cargo.lock: create or refresh with cargo check\n",
		"go":    "version bumps:\n  cmd/widget/README.md → 1.2.3 (readmeUsage)\n  cmd/widget/main.go → 1.2.3 (programVersion)\n",
	}
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
			before := gitState(t, f.dir)
			out, errOut, code := f.prep(t, nil, "-n", "v1.2.3", "ship (AC1)")
			_, out, _ = strings.Cut(out, markdownPassed)
			want := bumps[stack] + "changelog rows:\n  CHANGELOG.md: | 1.2.3 | ship (AC1) |\n" +
				"delete completed AC: " + filepath.Join(f.dir, "gavel", "ac1-one.md") + "\n"
			if code != 0 || out != want || errOut != "" || gitState(t, f.dir) != before {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestPrepFileWriteFails stops prep when a planned file cannot be written:
// the version file in Rust and Go, and CHANGELOG.md in every stack. The
// restore command follows, and no later step runs.
func TestPrepFileWriteFails(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes a file whatever its mode")
	}
	files := map[string][]string{"doc": {"CHANGELOG.md"}, "swift": {"CHANGELOG.md"},
		"rust": {"CHANGELOG.md", "Cargo.toml"}, "go": {"CHANGELOG.md", "cmd/widget/main.go"}}
	for _, stack := range stacks {
		for _, name := range files[stack] {
			t.Run(stack+"/"+filepath.Base(name), func(t *testing.T) {
				t.Parallel()
				f := stackFix(t, stack)
				if err := os.Chmod(filepath.Join(f.dir, name), 0o444); err != nil {
					t.Fatal(err)
				}
				out, errOut, code := f.prep(t, nil, "v1.2.3", "ship")
				// A failed Cargo.toml write stops prep before Cargo runs.
				if code != 1 || !strings.Contains(errOut, restoreNotice) || strings.Contains(out, "Package complete") ||
					name == "Cargo.toml" && strings.Contains(out, "refresh Cargo.lock") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
			})
		}
	}
}

// prepared runs prep for v1.0.0 with the message ship, and returns the tree
// to release.
func (f *relFix) prepared(t *testing.T) string {
	t.Helper()
	if out, errOut, code := f.prep(t, nil, "v1.0.0", "ship"); code != 0 {
		t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
	}
	return f.tree(t)
}

// TestPrepLocks runs every Git command of prep with GIT_OPTIONAL_LOCKS=0 in
// each stack, whatever the caller set.
func TestPrepLocks(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			seen := filepath.Join(t.TempDir(), "seen")
			hook := f.hook(t, "echo \"$*|${GIT_OPTIONAL_LOCKS-unset}\" >>\""+seen+"\"\n")
			if out, errOut, code := f.prep(t, []string{"GIT_OPTIONAL_LOCKS=1", "FAKE_BEFORE=" + hook}, "v1.2.3", "ship"); code != 0 {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			calls := strings.Split(strings.TrimSpace(readText(seen)), "\n")
			if len(calls) < 5 {
				t.Fatalf("git calls:\n%s", calls)
			}
			for _, call := range calls {
				if !strings.HasSuffix(call, "|0") {
					t.Errorf("git %s: want locks 0", call)
				}
			}
		})
	}
}

// TestWorkTreeCheck stops each stack's prep and release, with one text,
// unless Git prints true for the work tree question.
func TestWorkTreeCheck(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			before := f.state(t)
			// Git must both succeed and print true.
			for _, answer := range []string{"echo false; exit 0", "echo true; exit 1"} {
				extra := []string{"FAKE_BEFORE=" + f.hook(t, "case \"$*\" in \"rev-parse --is-inside-work-tree\") "+answer+" ;; esac\n")}
				out, errOut, code := f.prep(t, extra, "v1.0.0", "ship")
				if code != 1 || out != "" || errOut != "prep: run from the root of a Git work tree\n" {
					t.Fatalf("%s: prep: exit %d:\n%s%s", answer, code, out, errOut)
				}
				out, errOut, code = f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
				if code != 1 || out != "" || errOut != "release: run from the root of a Git work tree\n" || f.state(t) != before {
					t.Fatalf("%s: release: exit %d:\n%s%s", answer, code, out, errOut)
				}
			}
		})
	}
}

// TestRefusalQuoting quotes a refused value in one form in each stack, and
// quotes the message of the prep command that a release suggests for the
// shell.
func TestRefusalQuoting(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			out, errOut, code := f.prep(t, nil, "-a\tb\\\"\n", "v1.0.0", "ship")
			if code != 2 || out != "" || errOut != "unsupported prep option \"-a\\tb\\\\\\\"\"\n" {
				t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
			}
			const message = "it's $HOME"
			_, errOut, code = f.release(t, "", nil, nil, "v1.0.0", message, "--tree="+f.tree(t), "--yes")
			if code != 1 || !strings.HasSuffix(errOut, " in "+f.dir+`; run ./build.sh prep v1.0.0 'it'\''s $HOME' in the intended repository`+"\n") {
				t.Fatalf("release: exit %d:\n%s", code, errOut)
			}
		})
	}
}

// TestReleaseTagFirst refuses a bad tag before it asks for --tree, and sends
// vN.N.N with any letters after it to the release in each stack. Any other
// first argument goes to the build.
func TestReleaseTagFirst(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			rule := "release tag must match strict vMAJOR.MINOR.PATCH\n"
			if stack == "doc" {
				rule = "release tag must match strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa\n"
			}
			for _, tag := range []string{"v01.2.3", "v1.2.3a", "v1.2.3Rc"} {
				if out, errOut, code := f.release(t, "", nil, nil, tag, "ship"); code != 2 || out != "" || errOut != `unsupported argument "`+tag+`"; `+rule {
					t.Fatalf("%s: exit %d:\n%s%s", tag, code, out, errOut)
				}
			}
			if _, errOut, code := f.release(t, "", nil, nil, "v1.2.3", "ship"); code != 2 || errOut != "release: --tree is missing; run the release command that prep printed\n" {
				t.Fatalf("no tree: exit %d:\n%s", code, errOut)
			}
			for _, arg := range []string{"vfoo.1.2", "v1.2", "v1.2.3-rc1", "1.2.3"} {
				_, errOut, code := f.release(t, "", nil, nil, arg, "ship")
				if code != 2 || !strings.Contains(errOut, "unsupported argument") || strings.Contains(errOut, "release") && stack != "doc" || strings.Contains(errOut, "release tag") {
					t.Fatalf("%s: exit %d:\n%s", arg, code, errOut)
				}
			}
		})
	}
}

// TestReleasePush pushes HEAD by name in each stack: to the upstream when
// the branch has one, and with -u when it has none.
func TestReleasePush(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		for _, upstream := range []bool{true, false} {
			push := "push -u origin HEAD"
			if upstream {
				push = "push origin HEAD"
			}
			t.Run(stack+"/"+push, func(t *testing.T) {
				t.Parallel()
				f := stackFix(t, stack)
				if upstream {
					git(t, f.dir, "push", "-qu", "origin", "HEAD")
				}
				seen := filepath.Join(t.TempDir(), "seen")
				extra := []string{"FAKE_BEFORE=" + f.hook(t, "case \"$1\" in push) echo \"$*\" >>\""+seen+"\" ;; esac\n")}
				out, errOut, code := f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.prepared(t), "--yes")
				if code != 0 || readText(seen) != "push origin v1.0.0\n"+push+"\n" || !strings.Contains(out, "running: git "+push+"\n") {
					t.Fatalf("exit %d, pushes:\n%s\n%s%s", code, readText(seen), out, errOut)
				}
				head := f.git(t, "rev-parse", "HEAD")
				if refs := f.remoteRefs(t); !strings.Contains(refs, head+" commit\trefs/heads/main\n") {
					t.Fatalf("remote:\n%s", refs)
				}
			})
		}
	}
}

// TestReleaseTagAfterApproval refuses, in each stack, a tag that appears
// after approval, on a first release and on a retry, before any commit, tag
// or push.
func TestReleaseTagAfterApproval(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		for _, kind := range []string{"first", "retry"} {
			t.Run(stack+"/"+kind, func(t *testing.T) {
				t.Parallel()
				f := stackFix(t, stack)
				tree := f.prepared(t)
				if kind == "retry" {
					git(t, f.dir, "add", "-A")
					git(t, f.dir, "commit", "--cleanup=verbatim", "-qm", "ship")
				}
				head := f.git(t, "rev-parse", "HEAD")
				seen := filepath.Join(t.TempDir(), "seen")
				extra := []string{"FAKE_BEFORE=" + f.hook(t, "case \"$1\" in commit|tag|push) echo \"$*\" >>\""+seen+"\" ;; esac\n")}
				approved := func() { git(t, f.dir, "tag", "v1.0.0") }
				out, errOut, code := f.release(t, "", approved, extra, "v1.0.0", "ship", "--tree="+tree, "--yes")
				if code != 1 || !strings.HasSuffix(errOut, "release: tag v1.0.0 already exists\n") || readText(seen) != "" ||
					f.git(t, "rev-parse", "HEAD") != head || f.remoteRefs(t) != "" {
					t.Fatalf("exit %d, git:\n%s\n%s%s", code, readText(seen), out, errOut)
				}
			})
		}
	}
}

// TestOverrideFileUnreadable fails the child override check, in each code
// stack's prep and release, on a file its scan cannot read and on a folder
// that hides one from it.
func TestOverrideFileUnreadable(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads a file whatever its mode")
	}
	type locked struct {
		lock   string // the path that loses its permissions
		file   string // a file the scan reads at or under it, made when absent
		gowork bool   // GOWORK names the file
	}
	cases := map[string][]locked{
		"swift": {{"Package.swift", "Package.swift", false}, {".build/workspace-state.json", ".build/workspace-state.json", false},
			{".build", ".build/workspace-state.json", false}},
		"rust": {{"Cargo.toml", "Cargo.toml", false}, {".cargo/config", ".cargo/config", false},
			{".cargo/config.toml", ".cargo/config.toml", false}, {".cargo", ".cargo/config.toml", false},
			{"locked", "locked/crate/Cargo.toml", false}},
		"go": {{"go.mod", "go.mod", false}, {"go.work", "go.work", false}, {"locked", "locked/go.work", true}},
	}
	for _, stack := range stacks[1:] {
		for _, tc := range cases[stack] {
			t.Run(stack+"/"+tc.lock, func(t *testing.T) {
				t.Parallel()
				f := stackFix(t, stack)
				releasedChild(t, filepath.Join(filepath.Dir(f.dir), "kid"))
				writeFiles(t, f.dir, map[string]string{registry: "gavel-children-v1\n../kid\n", ".gitignore": ".build/\n.cargo/\ngo.work\nlocked/\n"})
				f.commitAll(t)
				if !exists(filepath.Join(f.dir, tc.file)) {
					writeFiles(t, f.dir, map[string]string{tc.file: "\n"})
				}
				path := filepath.Join(f.dir, tc.lock)
				info, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(path, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(path, info.Mode().Perm()) })
				var extra []string
				if tc.gowork {
					extra = []string{"GOWORK=" + filepath.Join(f.dir, tc.file)}
				}
				// The error is the only line, and it names the path in full.
				named := filepath.Join(filepath.Base(f.dir), tc.lock)
				out, errOut, code := f.prep(t, extra, "v1.0.0", "ship")
				if code != 1 || !strings.Contains(errOut, " /") || !strings.Contains(errOut, "/"+named) || !strings.HasSuffix(errOut, ": permission denied\n") ||
					strings.Count(errOut, "\n") != 1 || strings.Contains(out, "Package complete") {
					t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
				}
				// The Go release reads go.mod with go before this check.
				out, errOut, code = f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.git(t, "rev-parse", "HEAD^{tree}"), "--yes")
				if code != 1 || !strings.Contains(errOut, tc.lock) || !strings.HasSuffix(errOut, ": permission denied\n") || f.remoteRefs(t) != "" {
					t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
				}
			})
		}
	}
}

// TestChildStatesEachStack stops each code stack's prep while two children
// have uncommitted edits, with one line for each and no change to the
// project.
func TestChildStatesEachStack(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks[1:] {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			for _, name := range []string{"a", "b"} {
				kid := filepath.Join(filepath.Dir(f.dir), name)
				writeFiles(t, kid, map[string]string{"child.txt": "one\n"})
				releasedChild(t, kid)
				writeFiles(t, kid, map[string]string{"child.txt": "two\n"})
			}
			writeFiles(t, f.dir, map[string]string{registry: "gavel-children-v1\n../a\n../b\n"})
			f.commitAll(t)
			before := f.state(t)
			out, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
			const line = "prep: child ../%s is not at a clean release tag; release it first, as gavel/children.md says\n"
			if want := fmt.Sprintf(line, "a") + fmt.Sprintf(line, "b"); code != 1 || errOut != want || f.state(t) != before {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestSharedForm checks what the rule gives each stack alike: the order of
// prep's checks, a red refusal, and one temporary folder name, removed at
// the end, whose failed removal is reported and leaves the exit status.
func TestSharedForm(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		// Each run clears one fault, so each shows which check comes first.
		t.Run(stack+"/order", func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			writeFiles(t, f.dir, map[string]string{"plan.md": planHead + "- IE1: " + strings.Repeat("word ", 30) + "endx\n",
				"README.md": "See AC7.\n", "CHANGELOG.md": "# Changes\n"})
			for _, step := range []struct{ want, fix, text string }{
				{"prep: message must be non-empty\n", "", ""},
				{"plan.md check found 2 issue(s)\n", "plan.md", planHead},
				{"bare identifier scan found 1 issue(s)", "README.md", "See the plan.\n"},
				{"prep: CHANGELOG.md does not use the canonical changelog heading and two-column table shape\n", "CHANGELOG.md", relChangelog},
			} {
				message := "ship"
				if step.fix == "" {
					message = ""
				}
				_, errOut, code := f.prep(t, nil, "-n", "v0.1.0", message)
				if code != 1 || !strings.HasPrefix(errOut, step.want) {
					t.Fatalf("want %q: exit %d: %q", step.want, code, errOut)
				}
				if step.fix != "" {
					writeFiles(t, f.dir, map[string]string{step.fix: step.text})
				}
			}
		})
		t.Run(stack+"/red", func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			git(t, f.dir, "tag", "v1.0.0")
			for _, command := range []string{"prep", "release"} {
				var stdout, stderr bytes.Buffer
				b := fixtureBuilder(f.dir, slices.Clone(f.env), &stdout, &stderr)
				b.color = true
				args := []string{"v1.0.0", "prep", "v1.0.0", "ship"}
				if command == "release" {
					args = []string{"v1.0.0", "v1.0.0", "ship", "--tree=" + f.tree(t), "--yes"}
				}
				if code := b.main("v1.0.0", args); code != 1 || stderr.String() != b.red3(command+": tag v1.0.0 already exists")+"\n" {
					t.Fatalf("%s: exit %d: %q", command, code, &stderr)
				}
			}
		})
		t.Run(stack+"/folder", func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			seen := filepath.Join(t.TempDir(), "seen")
			extra := []string{"FAKE_BEFORE=" + f.hook(t, "ls \"$TMPDIR\" >>\""+seen+"\"\n")}
			names := func() string {
				var all []string
				for name := range strings.FieldsSeq(readText(seen)) {
					if name, _, _ = strings.Cut(name, "."); !slices.Contains(all, name) {
						all = append(all, name)
					}
				}
				_ = os.Remove(seen)
				return strings.Join(all, " ")
			}
			out, errOut, code := f.prep(t, extra, "v1.0.0", "ship")
			left, _ := filepath.Glob(filepath.Join(f.tmp, "*"))
			// Rust also owns the folder that Cargo builds in.
			cargo := map[string]string{"rust": " gavel-rust-target"}[stack]
			if got := names(); code != 0 || got != "gavel-prep"+cargo || len(left) != 0 {
				t.Fatalf("prep: exit %d, folders %q, left %v:\n%s%s", code, got, left, out, errOut)
			}
			out, errOut, code = f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
			left, _ = filepath.Glob(filepath.Join(f.tmp, "*"))
			if got := names(); code != 0 || got != "gavel-release" || len(left) != 0 {
				t.Fatalf("release: exit %d, folders %q, left %v:\n%s%s", code, got, left, out, errOut)
			}
		})
		t.Run(stack+"/removal", func(t *testing.T) {
			t.Parallel()
			if os.Geteuid() == 0 {
				t.Skip("root removes a folder whatever its mode")
			}
			f := stackFix(t, stack)
			// The folder cannot go once its parent is read-only.
			extra := []string{"FAKE_BEFORE=" + f.hook(t, "case \"$1\" in describe) chmod 555 \"$TMPDIR\" ;; esac\n")}
			out, errOut, code := f.prep(t, extra, "v1.0.0", "ship")
			left, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-prep.*"))
			if err := os.Chmod(f.tmp, 0o755); err != nil {
				t.Fatal(err)
			}
			if code != 0 || len(left) != 1 || !strings.HasPrefix(errOut, "build: cleanup failed for owned path /") ||
				!strings.HasSuffix(errOut, "/"+filepath.Base(left[0])+"\n") || strings.Count(errOut, "\n") != 1 || !strings.Contains(out, "Run below to release:") {
				t.Fatalf("exit %d, left %v:\n%s%s", code, left, out, errOut)
			}
			if err := os.RemoveAll(left[0]); err != nil {
				t.Fatal(err)
			}
			// The release's last Git command is the branch push.
			extra = []string{"FAKE_BEFORE=" + f.hook(t, "case \"$*\" in \"push -u origin HEAD\") chmod 555 \"$TMPDIR\" ;; esac\n")}
			out, errOut, code = f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
			left, _ = filepath.Glob(filepath.Join(f.tmp, "gavel-release.*"))
			if err := os.Chmod(f.tmp, 0o755); err != nil {
				t.Fatal(err)
			}
			if code != 0 || len(left) != 1 || !strings.Contains(errOut, "build: cleanup failed for owned path /") ||
				!strings.HasSuffix(errOut, "/"+filepath.Base(left[0])+"\n") || !strings.Contains(f.remoteRefs(t), "refs/tags/v1.0.0") {
				t.Fatalf("release: exit %d, left %v:\n%s%s", code, left, out, errOut)
			}
		})
	}
}

// unsaved is prep's refusal of a planned file that its saved tree lacks.
func unsaved(path string) string {
	return "prep: the saved tree does not hold " + path + ", so prep cannot restore it; check for an ignore rule or a link on its path\n"
}

// TestPrepRefusesUnsavedFile refuses, in each stack, an AC file that Git
// ignores and no commit holds. The saved tree lacks it, so the restore
// command could not bring it back. Prep stops before its first write to the
// work tree and before any SwiftPM command, and prints no restore command.
func TestPrepRefusesUnsavedFile(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			writeFiles(t, f.dir, map[string]string{".git/info/exclude": "gavel/ac1-one.md\n", "gavel/ac1-one.md": "plan\n"})
			before := f.state(t)
			out, errOut, code := f.prep(t, nil, "v1.2.3", "ship (AC1)")
			left, _ := filepath.Glob(filepath.Join(f.tmp, "*"))
			if code != 1 || errOut != unsaved("gavel/ac1-one.md") || strings.Contains(out, "restore") || f.state(t) != before || len(left) != 0 {
				t.Fatalf("exit %d, left %v:\n%s%s", code, left, out, errOut)
			}
			if calls := f.calls(t); stack == "swift" && calls != "" {
				t.Fatalf("prep ran SwiftPM before the refusal:\n%s", calls)
			}
		})
	}
}

// TestPrepRefusesLinkedGavel refuses an AC file under a gavel/ that links to
// another folder, inside the repository or outside it: the saved tree holds
// the link, not the file. The file behind the link stays.
func TestPrepRefusesLinkedGavel(t *testing.T) {
	t.Parallel()
	for _, where := range []string{"inside", "outside"} {
		t.Run(where, func(t *testing.T) {
			t.Parallel()
			f := newPrepFix(t, true)
			link := filepath.Join("docs", "gavel")
			target := filepath.Join(f.dir, link)
			if where == "outside" {
				target = filepath.Join(t.TempDir(), "gavel")
				link = target
			}
			writeFiles(t, target, map[string]string{"ac1-one.md": "plan\n"})
			if err := os.Symlink(link, filepath.Join(f.dir, "gavel")); err != nil {
				t.Fatal(err)
			}
			before := f.state(t)
			out, errOut, code := f.prep(t, nil, "v1.0.0", "ship (AC1)")
			if code != 1 || errOut != unsaved("gavel/ac1-one.md") || strings.Contains(out, "restore") ||
				readText(filepath.Join(target, "ac1-one.md")) != "plan\n" || f.state(t) != before {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestPrepRefusesUnsavedChangelog refuses a CHANGELOG.md that Git ignores
// and no commit holds, as it refuses any planned file that the saved tree
// lacks. The file keeps its bytes.
func TestPrepRefusesUnsavedChangelog(t *testing.T) {
	t.Parallel()
	f := newPrepFix(t, false)
	writeFiles(t, f.dir, map[string]string{".git/info/exclude": "CHANGELOG.md\n"})
	f.commitAll(t)
	before := f.state(t)
	out, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
	if code != 1 || errOut != unsaved("CHANGELOG.md") || strings.Contains(out, "restore") || f.changelog(t) != relChangelog || f.state(t) != before {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}

// below moves the fixture's project into the folder name, one level below its
// Git root, commits the move, and returns the fixture of that project.
func (f *relFix) below(t *testing.T, name string) *relFix {
	t.Helper()
	sub := *f
	sub.dir = filepath.Join(f.dir, name)
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(sub.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() == ".git" {
			continue
		}
		if err := os.Rename(filepath.Join(f.dir, entry.Name()), filepath.Join(sub.dir, entry.Name())); err != nil {
			t.Fatal(err)
		}
	}
	f.commitAll(t)
	return &sub
}

// belowRoot is the refusal of operation, prep or release, in a project whose
// quoted path from its Git root is quoted.
func belowRoot(operation, quoted string) string {
	subject := operation
	if operation == "release" {
		subject = "the release"
	}
	return operation + ": the project folder is " + quoted + " below its Git root; " + subject +
		" works only at the Git root, and no command changes that: give the project its own repository\n"
}

// TestBelowGitRoot stops each stack's prep, its dry run and its release in a
// project one folder below its Git root, before any write: the files, the
// index, the refs and Git's objects stay, and no stack tool starts. The
// release stops before it reads go.mod and before its temporary folder.
func TestBelowGitRoot(t *testing.T) {
	t.Parallel()
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			f := stackFix(t, stack)
			sub := f.below(t, "sub")
			writeFiles(t, sub.dir, map[string]string{"notes.md": "pending\n"})
			if stack == "go" {
				writeFiles(t, sub.dir, map[string]string{"go.mod": "broken\n"})
			}
			// Naming the tree writes its objects, so it comes first.
			tree := f.tree(t)
			before, objects := f.state(t), f.gitObjects(t)
			// The index file's bytes show a refresh that keeps its entries, and
			// the temporary folder's time shows a folder made and removed there.
			marks := func() string {
				t.Helper()
				index, err := os.ReadFile(filepath.Join(f.dir, ".git", "index"))
				if err != nil {
					t.Fatal(err)
				}
				info, err := os.Stat(f.tmp)
				if err != nil {
					t.Fatal(err)
				}
				return string(index) + info.ModTime().String()
			}
			marked := marks()
			unchanged := func(step string) {
				t.Helper()
				if marks() != marked || f.state(t) != before || !slices.Equal(f.gitObjects(t), objects) {
					t.Fatalf("%s wrote", step)
				}
				if calls := sub.calls(t); calls != "" {
					t.Fatalf("%s started a stack tool:\n%s", step, calls)
				}
			}
			for _, args := range [][]string{{"v1.0.0", "ship"}, {"-n", "v1.0.0", "ship"}} {
				out, errOut, code := sub.prep(t, nil, args...)
				if code != 1 || out != "" || errOut != belowRoot("prep", `"sub/"`) {
					t.Fatalf("prep %v: exit %d:\n%s%s", args, code, out, errOut)
				}
				unchanged("prep")
			}
			seen := filepath.Join(t.TempDir(), "seen")
			extra := []string{"FAKE_BEFORE=" + f.hook(t, `printf '%s\n' "$*" >>"$SEEN"`+"\n"), "SEEN=" + seen}
			out, errOut, code := sub.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+tree, "--yes")
			if code != 1 || out != "" || errOut != belowRoot("release", `"sub/"`) {
				t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
			}
			unchanged("release")
			if data, _ := os.ReadFile(seen); string(data) != "rev-parse --is-inside-work-tree\nrev-parse --show-prefix\n" {
				t.Fatalf("release ran git:\n%s", data)
			}
			if entries, err := os.ReadDir(f.tmp); err != nil || len(entries) != 0 {
				t.Fatalf("release left or made a temporary folder: %v %v", entries, err)
			}
		})
	}
	t.Run("newline", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		sub := f.below(t, "a\nb")
		out, errOut, code := sub.prep(t, nil, "v1.0.0", "ship")
		if code != 1 || out != "" || errOut != belowRoot("prep", `"a\nb/"`) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	// Git must answer the second question: a failure is not a root.
	t.Run("no answer", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		extra := []string{"FAKE_BEFORE=" + f.hook(t, "case \"$*\" in \"rev-parse --show-prefix\") exit 1 ;; esac\n")}
		if out, errOut, code := f.prep(t, extra, "v1.0.0", "ship"); code != 1 || out != "" || errOut != "prep: run from the root of a Git work tree\n" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestGitRootKept keeps prep working at a Git root that a symbolic link
// reaches and in a linked work tree, and keeps the work tree message in a
// bare repository.
func TestGitRootKept(t *testing.T) {
	t.Parallel()
	t.Run("link", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, false)
		linked := *f
		linked.dir = filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(f.dir, linked.dir); err != nil {
			t.Fatal(err)
		}
		if out, errOut, code := linked.prep(t, nil, "-n", "v1.0.0", "update"); code != 0 || errOut != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("linked work tree", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		tree := *f
		tree.dir = filepath.Join(t.TempDir(), "tree")
		git(t, f.dir, "checkout", "-qb", "other")
		git(t, f.dir, "worktree", "add", "-q", tree.dir, "main")
		writeFiles(t, tree.dir, map[string]string{"notes.md": "pending\n"})
		if out, errOut, code := tree.prep(t, nil, "-n", "v1.0.0", "update"); code != 0 || errOut != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("bare", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		bare := *f
		bare.dir = f.remote
		if out, errOut, code := bare.prep(t, nil, "v1.0.0", "ship"); code != 1 || out != "" || errOut != "prep: run from the root of a Git work tree\n" {
			t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
		}
		out, errOut, code := bare.release(t, "", nil, nil, "v1.0.0", "ship", "--tree=x", "--yes")
		if code != 1 || out != "" || errOut != "release: run from the root of a Git work tree\n" {
			t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestPrepKeepsTrackedIgnoredAC still deletes an AC file that the saved tree
// holds: one committed before an ignore rule matched it. A check that asks
// Git only whether a rule matches would refuse it. A prep whose message names
// no AC, as in a batch of direct changes, still passes too.
func TestPrepKeepsTrackedIgnoredAC(t *testing.T) {
	t.Parallel()
	t.Run("tracked", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, false)
		writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
		f.commitAll(t)
		writeFiles(t, f.dir, map[string]string{".git/info/exclude": "gavel/ac1-one.md\n"})
		path := filepath.Join(f.dir, "gavel", "ac1-one.md")
		out, errOut, code := f.prep(t, nil, "v1.0.0", "ship (AC1)")
		if _, err := os.Lstat(path); code != 0 || errOut != "" || !strings.Contains(out, "prep: deleted "+path+"\n") || !os.IsNotExist(err) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("no AC", func(t *testing.T) {
		t.Parallel()
		f := newPrepFix(t, true)
		out, errOut, code := f.prep(t, nil, "v1.0.0", "ship two direct changes")
		if code != 0 || errOut != "" || strings.Contains(out, "prep: deleted") || !strings.Contains(out, "Run below to release:\n") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestPrepDryRunUnsavedFile leaves the dry run as it is: it saves no tree, so
// it lists an AC file that Git ignores and no commit holds, and it writes no
// file and no Git object.
func TestPrepDryRunUnsavedFile(t *testing.T) {
	t.Parallel()
	f := newPrepFix(t, true)
	writeFiles(t, f.dir, map[string]string{".git/info/exclude": "gavel/ac1-one.md\n", "gavel/ac1-one.md": "plan\n"})
	before, objects := f.state(t), f.gitObjects(t)
	out, errOut, code := f.prep(t, nil, "-n", "v1.0.0", "ship (AC1)")
	if code != 0 || errOut != "" || !strings.HasSuffix(out, "delete completed AC: "+filepath.Join(f.dir, "gavel", "ac1-one.md")+"\n") ||
		f.state(t) != before || !slices.Equal(f.gitObjects(t), objects) {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}
