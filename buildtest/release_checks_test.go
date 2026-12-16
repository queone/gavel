package buildtest

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func eachMaster(t *testing.T, check func(*testing.T, string, []byte)) {
	t.Helper()
	for name, master := range map[string]func(*testing.T) []byte{
		"go": masterScript, "rust": rustMaster, "swift": swiftMaster, "doc": docMaster,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			check(t, name, master(t))
		})
	}
}

// TestOneLauncher checks that canon holds one build.sh for every stack: it
// names no stack, pins one gavel, parses, and the root keeps a copy of it.
func TestOneLauncher(t *testing.T) {
	t.Parallel()
	master := mustRead(t, canonPath("build.sh"))
	header := "#!/usr/bin/env bash\n# build.sh — gavel launcher.\n# Requires Bash 5.0 or later. gavel build runs the build, prep and the release.\n"
	if !bytes.HasPrefix(master, []byte(header)) || len(launcherPin.FindAll(master, -1)) != 1 || bytes.Contains(master, []byte("_build_stack")) {
		t.Error("canon/build.sh lacks the header or one _build_pin line, or names a stack")
	}
	if info, err := os.Stat(canonPath("build.sh")); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("canon/build.sh mode: %v %v", info, err)
	}
	err := filepath.WalkDir(canonPath("."), func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == "build.sh" && path != canonPath("build.sh") {
			t.Errorf("another build.sh master: %s", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(master, mustRead(t, "../build.sh")) {
		t.Error("root build.sh differs from canon/build.sh")
	}
	if out, err := run(t, t.TempDir(), string(master), "-n"); err != nil {
		t.Fatal(err, out)
	}
}

// The fixture has a prepared row, a local origin, and optionally a prior commit.
func approvalFixture(t *testing.T, stack string, master []byte, state string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	remote := prepareUnbornReleaseFixture(t, dir, "1.2.3", "update")
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), master, 0o755)
	if stack == "go" {
		setVar(t, "PATH", fakeBinDir(t, map[string]string{"go": fakeReleaseGo})+":"+getVar(t, "PATH"))
		setVar(t, "FAKE_GOPATH", t.TempDir())
		setVar(t, "FAKE_VERSION", "1.2.3")
	}
	if stack != "go" {
		// gavel build finds the stack from the manifest: rust has Cargo.toml,
		// swift Package.swift, and doc none.
		if err := os.Remove(filepath.Join(dir, "go.mod")); err != nil {
			t.Fatal(err)
		}
	}
	if stack == "swift" {
		writeBuildFixture(t, filepath.Join(dir, "Package.swift"), []byte("// swift-tools-version: 6.0\n"), 0o644)
	}
	if stack == "rust" {
		writeBuildFixture(t, filepath.Join(dir, "Cargo.toml"), []byte(strings.Replace(crateManifest, "0.1.0", "1.2.3", 1)), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "src/lib.rs"), []byte("pub fn sample() {}\n"), 0o644)
	}
	switch state {
	case "retry":
		gitFixture(t, dir, "add", "-A")
		gitFixture(t, dir, "commit", "-qm", "update")
	case "existing":
		gitFixture(t, dir, "commit", "--allow-empty", "-qm", "base")
	}
	return dir, remote
}

func TestReleaseApproval(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		for _, state := range []string{"existing", "unborn", "retry"} {
			t.Run("success/"+state, func(t *testing.T) {
				t.Parallel()
				dir, remote := approvalFixture(t, stack, master, state)
				branch, prior := "main", ""
				if state == "existing" {
					branch = "stable"
					gitFixture(t, dir, "checkout", "-qb", branch)
					gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/"+branch)
				}
				if state == "retry" {
					prior = revParse(t, dir, "HEAD")
				}
				docRun(t, dir, true, "v1.2.3", "update", "--tree="+preparedTree(t, dir), "--yes")
				head := revParse(t, dir, "HEAD")
				if prior != "" && prior != head || revParse(t, remote, "refs/heads/"+branch) != head || revParse(t, remote, "v1.2.3^{commit}") != head {
					t.Fatal("wrong release commit or push")
				}
			})
		}
	})
}

func prepProject(t *testing.T, stack string) string {
	t.Helper()
	switch stack {
	case "go":
		return writeGoPrepFixtureWithPlan(t, goPrepPlanHead)
	case "rust":
		return fakeRust(t, "lib")
	case "swift":
		return fakeSwift(t, "lib")
	default:
		return docFixture(t)
	}
}

// checkInvalidMessages requires a message error before any later check, such
// as matching the tree from prep, can reject the command for another reason.
func checkInvalidMessages(t *testing.T, dir, tag string, extraPrepFlags ...string) {
	t.Helper()
	checkMessages(t, dir, tag, true, extraPrepFlags...)
}

// checkInvalidPrepMessages checks prep alone, for a stack whose release runs
// in gavel and has its own unit tests.
func checkInvalidPrepMessages(t *testing.T, dir, tag string) {
	t.Helper()
	checkMessages(t, dir, tag, false)
}

func checkMessages(t *testing.T, dir, tag string, release bool, extraPrepFlags ...string) {
	t.Helper()
	for _, tc := range []struct{ message, reason string }{
		{"", "be non-empty"},
		{"a|b", "fit one Markdown table cell and cannot contain |"},
		{"a\r", "be one line"},
		{"\nb", "be one line"},
		{strings.Repeat("x", 79) + "é", "be 80 bytes or fewer (got 81)"},
	} {
		check := func(stage string, args ...string) {
			t.Helper()
			out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
			if err == nil || !strings.Contains(out, stage+": message must "+tc.reason) {
				t.Fatalf("expected message error for %q: %v\n%s", args, err, out)
			}
		}
		check("prep", "prep", tag, tc.message)
		for _, flag := range append([]string{"-n"}, extraPrepFlags...) {
			check("prep", "prep", flag, tag, tc.message)
		}
		if release {
			check("release", tag, tc.message, "--tree=wrong", "-y")
		}
	}
}

func checkTagPrep(t *testing.T, dir, version, refusal string, flags ...string) {
	t.Helper()
	checkTagAccess(t, dir, version, refusal, "", flags...)
}

// Run the preview before the real prep on the same fixture. Every refusal and
// every preview must leave even the Git index, refs and tool traces untouched.
func checkTagAccess(t *testing.T, dir, version, refusal, blocked string, flags ...string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
		trace := filepath.Join(t.TempDir(), "go-trace")
		writeBuildFixture(t, trace, nil, 0o600)
		setVar(t, "FAKE_TRACE", trace)
		setVar(t, "TRACE", trace)
		setVar(t, "PATH", fakeBinDir(t, map[string]string{"go": fakeReleaseGo})+":"+getVar(t, "PATH"))
	}
	snapshot := func() string {
		state := pathSnapshot(t, dir)
		if info, err := os.Stat(filepath.Join(dir, ".git")); err == nil && !info.IsDir() {
			// The common directory includes the linked worktree's own index and HEAD.
			common := strings.TrimSpace(string(gitFixtureOutput(t, dir, "rev-parse", "--git-common-dir")))
			if !filepath.IsAbs(common) {
				common = filepath.Join(dir, common)
			}
			state += pathSnapshot(t, common)
		}
		return state
	}
	for _, dry := range []bool{true, false} {
		args := []string{"prep"}
		if dry {
			args = append(args, "-n")
		}
		args = append(args, flags...)
		args = append(args, version, "update")
		before := snapshot()
		trace := func() string {
			if path := getVar(t, "TRACE"); path != "" {
				return string(mustRead(t, path))
			}
			return ""
		}
		tools := trace()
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
		out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
		if blocked != "" {
			if e := os.Chmod(blocked, mode); e != nil {
				t.Fatal(e)
			}
			rel, err := filepath.Rel(filepath.Join(dir, ".git"), blocked)
			if err != nil || !strings.Contains(out, rel) || !strings.Contains(out, "check the reference") {
				t.Fatal("missing tag path or remedy", out)
			}
		}
		if refusal != "" || dry {
			if before != snapshot() || tools != trace() || strings.Contains(out, "--tree=") {
				t.Fatalf("%v wrote files, invoked tools or printed a release command: %s", args, out)
			}
		}
		switch {
		case refusal != "":
			if err == nil || !strings.Contains(out, refusal) {
				t.Fatalf("%v expected %q, got %v: %s", args, refusal, err, out)
			}
			if strings.Contains(refusal, "cannot read") && strings.Contains(out, "nothing to release") {
				t.Fatal("read failure reported as clean", out)
			}
			if strings.Contains(refusal, "nothing to release") && !strings.Contains("\n"+out, "\n"+refusal+"\n") {
				t.Fatal("wrong clean-tag diagnostic", out)
			}
			if refusal == "cannot read tag" && blocked == "" &&
				(!strings.Contains(out, "refs/tags/nested/other") || !strings.Contains(out, "check the reference")) {
				t.Fatal("missing broken reference or remedy", out)
			}
		case err != nil:
			t.Fatal(args, err, out)
		case dry:
			if !strings.Contains(out, "CHANGELOG.md") {
				t.Fatal("missing preview", out)
			}
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !strings.Contains(out, "./build.sh prep ") {
				t.Fatal("missing Go prep command", out)
			}
		case !strings.Contains(out, "--tree="+preparedTree(t, dir)):
			t.Fatal("wrong prepared tree", out)
		}
	}
}

const cleanTagVersion = "v1.2.3"

func cleanTagMessage(tag string) string {
	return "prep: nothing to release: HEAD is at " + tag + " and working tree is clean"
}

func TestCleanTagPrep(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, kind := range []string{"lightweight", "annotated", "packed", "multiple", "ignored", "linked", "trace", "global", "non-release"} {
			t.Run(kind, func(t *testing.T) {
				t.Parallel()
				dir := prepProject(t, stack)
				tag := "v1.0.1"
				if kind == "non-release" {
					tag = "snapshot/one"
				}
				if kind == "annotated" || kind == "packed" {
					gitFixture(t, dir, "tag", "-a", tag, "-m", "annotated")
				} else {
					gitFixture(t, dir, "tag", tag)
				}
				switch kind {
				case "packed":
					gitFixture(t, dir, "pack-refs", "--all")
					if err := os.Remove(filepath.Join(dir, ".git/refs/tags")); err != nil && !os.IsNotExist(err) {
						t.Fatal(err)
					}
				case "multiple":
					tag = "checkpoint"
					gitFixture(t, dir, "tag", tag)
					gitFixture(t, dir, "branch", tag)
				case "ignored":
					appendFixtureLine(t, filepath.Join(dir, ".git/info/exclude"), "ignored.txt")
					writeBuildFixture(t, filepath.Join(dir, "ignored.txt"), []byte("ignored"), 0o644)
				case "linked":
					work := filepath.Join(t.TempDir(), "linked worktree")
					gitFixture(t, dir, "checkout", "--detach", "-q")
					gitFixture(t, dir, "worktree", "add", "-q", work, "main")
					dir = work
				case "trace":
					setVar(t, "GIT_TRACE", "1")
				case "global":
					cfg := filepath.Join(t.TempDir(), "global")
					writeBuildFixture(t, cfg, []byte("[trace2]\n normalTarget = 1\n perfTarget = 1\n eventTarget = 1\n"), 0o600)
					setVar(t, "GIT_CONFIG_GLOBAL", cfg)
				}
				checkTagPrep(t, dir, cleanTagVersion, cleanTagMessage(tag))
			})
		}
		for _, kind := range []string{"new", "orphan", "first", "later", "empty", "other", "staged", "unstaged", "untracked", "trace", "unicode"} {
			t.Run("allow/"+kind, func(t *testing.T) {
				t.Parallel()
				dir := prepProject(t, stack)
				path := filepath.Join(dir, "notes.txt")
				if kind != "new" && kind != "first" && kind != "trace" {
					gitFixture(t, dir, "tag", "v1.0.1")
				}
				switch kind {
				case "unicode":
					gitFixture(t, dir, "-c", "core.precomposeUnicode=false", "tag", "cafe\u0301")
					gitFixture(t, dir, "config", "core.precomposeUnicode", "true")
					gitFixture(t, dir, "commit", "--allow-empty", "-qm", "later")
				case "new":
					if err := os.Rename(filepath.Join(dir, ".git"), filepath.Join(t.TempDir(), "old")); err != nil {
						t.Fatal(err)
					}
					gitFixture(t, dir, "init", "-q")
				case "orphan":
					gitFixture(t, dir, "checkout", "--orphan", "first", "-q")
					gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/first")
				case "later", "empty":
					if kind == "later" {
						writeBuildFixture(t, path, []byte("later"), 0o644)
						gitFixture(t, dir, "add", "notes.txt")
					}
					gitFixture(t, dir, "commit", "--allow-empty", "-qm", "later")
				case "other":
					gitFixture(t, dir, "checkout", "--orphan", "other", "-q")
					gitFixture(t, dir, "commit", "-qm", "unrelated")
					gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/other")
				case "staged":
					writeBuildFixture(t, path, []byte("pending"), 0o644)
					gitFixture(t, dir, "add", "notes.txt")
				case "unstaged":
					path = filepath.Join(dir, "build.sh")
					appendFixtureLine(t, path, "# pending")
				case "untracked":
					gitFixture(t, dir, "config", "status.showUntrackedFiles", "no")
					writeBuildFixture(t, path, []byte("pending"), 0o644)
				case "trace":
					setVar(t, "GIT_TRACE", "1")
				}
				if kind == "staged" || kind == "unstaged" || kind == "untracked" {
					before := mustRead(t, path)
					index := gitFixtureOutput(t, dir, "ls-files", "--stage", "--", path)
					checkTagPrep(t, dir, cleanTagVersion, "")
					if !bytes.Equal(before, mustRead(t, path)) || !bytes.Equal(index, gitFixtureOutput(t, dir, "ls-files", "--stage", "--", path)) {
						t.Fatal("prep changed unrelated file or staging")
					}
				} else {
					checkTagPrep(t, dir, cleanTagVersion, "")
				}
			})
		}
		t.Run("duplicate", func(t *testing.T) {
			t.Parallel()
			dir := prepProject(t, stack)
			gitFixture(t, dir, "tag", cleanTagVersion)
			for range 2 {
				checkTagPrep(t, dir, cleanTagVersion, "prep: tag "+cleanTagVersion+" already exists")
				appendFixtureLine(t, filepath.Join(dir, "plan.md"), "pending")
			}
		})
	})
}

func TestNonCommitTags(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, target := range []string{"HEAD^{tree}", "HEAD:plan.md"} {
			t.Run(target, func(t *testing.T) {
				t.Parallel()
				dir := prepProject(t, stack)
				gitFixture(t, dir, "tag", "light", target)
				gitFixture(t, dir, "tag", "-a", "annotation", "-m", "object", target)
				gitFixture(t, dir, "tag", "v1.0.1")
				checkTagPrep(t, dir, cleanTagVersion, cleanTagMessage("v1.0.1"))
				gitFixture(t, dir, "tag", "-d", "v1.0.1")
				checkTagPrep(t, dir, cleanTagVersion, "")
			})
		}
	})
}

func TestCleanTagStorage(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, kind := range []string{"directory", "nested", "file", "missing object", "annotation", "broken"} {
			t.Run(kind, func(t *testing.T) {
				dir := prepProject(t, stack)
				gitFixture(t, dir, "tag", "nested/other")
				gitFixture(t, dir, "commit", "--allow-empty", "-qm", "later")
				root := filepath.Join(dir, ".git/refs/tags")
				ref := filepath.Join(root, "nested/other")
				switch kind {
				case "annotation":
					oid := strings.TrimSpace(string(gitFixtureOutput(t, dir, "hash-object", "-w", "--stdin")))
					gitFixture(t, dir, "tag", "-f", "-a", "nested/other", "-m", "object", oid)
					if err := os.Remove(filepath.Join(dir, ".git/objects", oid[:2], oid[2:])); err != nil {
						t.Fatal(err)
					}
				case "broken":
					writeBuildFixture(t, ref, []byte("broken\n"), 0o644)
				case "missing object":
					oid := strings.TrimSpace(string(mustRead(t, ref)))
					writeBuildFixture(t, ref, []byte(strings.Repeat("a", len(oid))+"\n"), 0o644)
				default:
					if os.Geteuid() == 0 {
						t.Skip("root can read files regardless of permissions")
					}
					blocked := map[string]string{"directory": root, "nested": filepath.Dir(ref), "file": ref}
					checkTagAccess(t, dir, cleanTagVersion, "cannot read tag", blocked[kind])
					return
				}
				checkTagPrep(t, dir, cleanTagVersion, "cannot read tag")
			})
		}
		// The fsck notices and read faults of reftable storage are unit tests
		// in internal/build; these runs use the real Git.
		for _, state := range []string{"tagged", "untagged"} {
			t.Run("reftable/"+state, func(t *testing.T) {
				dir := prepProject(t, stack)
				if strings.TrimSpace(string(gitFixtureOutput(t, dir, "rev-parse", "--show-ref-format"))) == "--show-ref-format" {
					t.Skip("this Git has no reftable storage")
				}
				if err := os.Rename(filepath.Join(dir, ".git"), filepath.Join(t.TempDir(), "old")); err != nil {
					t.Fatal(err)
				}
				gitFixture(t, dir, "init", "-q", "--ref-format=reftable")
				gitFixture(t, dir, "add", ".")
				gitFixture(t, dir, "-c", "user.name=Fixture", "-c", "user.email=fixture@example.com", "commit", "-qm", "baseline")
				want := ""
				if state == "untagged" {
					gitFixture(t, dir, "symbolic-ref", "refs/tags/nested/other", "refs/heads/missing")
					checkTagPrep(t, dir, cleanTagVersion, "cannot read tag")
					gitFixture(t, dir, "symbolic-ref", "--delete", "refs/tags/nested/other")
				} else {
					gitFixture(t, dir, "tag", "release")
					want = cleanTagMessage("release")
				}
				checkTagPrep(t, dir, cleanTagVersion, want)
			})
		}
	})
}

func TestCleanTagExceptions(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, kind := range []string{"plain", "tagged", "dirty"} {
			t.Run("detached/"+kind, func(t *testing.T) {
				dir := prepProject(t, stack)
				gitFixture(t, dir, "checkout", "-q", "--detach")
				if kind != "plain" {
					gitFixture(t, dir, "tag", "v1.0.1")
				}
				if kind == "dirty" {
					appendFixtureLine(t, filepath.Join(dir, "build.sh"), "# dirty")
				}
				want := "HEAD is detached"
				if stack == "go" {
					switch kind {
					case "tagged":
						want = cleanTagMessage("v1.0.1")
					default:
						want = ""
					}
				}
				checkTagPrep(t, dir, cleanTagVersion, want)
			})
		}
		dir := prepProject(t, stack)
		var flags []string
		switch stack {
		case "swift", "rust":
		case "doc":
			gitFixture(t, dir, "tag", "-a", "v26.12.14a", "-m", "dated")
			checkTagPrep(t, dir, "v26.12.14b", cleanTagMessage("v26.12.14a"))
			appendFixtureLine(t, filepath.Join(dir, "build.sh"), "# pending")
			checkTagPrep(t, dir, "v26.12.14b", "")
			return
		default:
			return
		}
		gitFixture(t, dir, "tag", "v1.0.1")
		checkTagPrep(t, dir, cleanTagVersion, cleanTagMessage("v1.0.1"), flags...)
	})
}

// TestReleaseMessageBytes follows the command printed by prep through the
// actual commit, tag and push. Only the toolchains and remotes are local fakes.
func TestReleaseMessageBytes(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, tc := range []struct{ name, message string }{
			{"spaces", "Publish Sam's guide to $HOME  "},
			{"strip", "#123 Publish the guide\t"},
			{"limit", strings.Repeat("x", 76) + "'é "},
			{"short commit", "Retry the guide  "},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := prepProject(t, stack)
				remote := docOrigin(t, dir)
				msg, tag := tc.message, "v1.2.3"
				if tc.name == "strip" {
					gitFixture(t, dir, "config", "commit.cleanup", "strip")
					if stack == "doc" {
						tag = "v26.12.14a"
					}
				}
				if tc.name == "limit" && len(msg) != 80 {
					t.Fatalf("fixture is %d bytes", len(msg))
				}
				out := docRun(t, dir, true, "prep", tag, msg)
				cmd := releaseCommand(t, out)
				row := "| Unreleased | |\n| " + tag[1:] + " | " + msg + " |\n"
				if len(cmd) != 3 || cmd[0] != tag || cmd[1] != msg || cmd[2] != "--tree="+preparedTree(t, dir) ||
					!strings.Contains(string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))), row) {
					t.Fatalf("prep changed the message: %q\n%s", cmd, out)
				}
				if stack == "go" {
					setVar(t, "PATH", fakeBinDir(t, map[string]string{"go": fakeReleaseGo})+":"+getVar(t, "PATH"))
					setVar(t, "FAKE_GOPATH", t.TempDir())
					setVar(t, "FAKE_VERSION", tag[1:])
				}
				base := revParse(t, dir, "HEAD")
				cmd = append(cmd, "--yes")
				if tc.name == "short commit" {
					// Keep the prepared row intact so the retry reaches the HEAD check.
					gitFixture(t, dir, "add", "-A")
					gitFixture(t, dir, "commit", "--cleanup=verbatim", "-m", strings.TrimSuffix(msg, " "))
					head := revParse(t, dir, "HEAD")
					out := docRun(t, dir, false, cmd...)
					if !strings.Contains(out, "full HEAD commit message differs") || revParse(t, dir, "HEAD") != head ||
						len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 || remoteRefs(t, remote) != "" {
						t.Fatal("did not refuse the short HEAD message cleanly", out)
					}
					return
				}
				out = docRun(t, dir, true, cmd...)
				view := approvalView(t, out)
				commitLine := "- git commit --cleanup=verbatim -m " + strconv.Quote(msg) + " and verify the committed tree\n"
				if !strings.Contains(view, commitLine) {
					t.Fatal("wrong commit preview", out)
				}
				if stack == "go" {
					const steps = "- validate every utility declaration\n" +
						"- compile each utility once from clean committed HEAD\n" +
						"- validate version, help and provenance for every compiled utility\n" +
						"- atomically install every validated utility\n"
					if !strings.Contains(view, commitLine+steps+"- git tag "+tag+"\n") {
						t.Errorf("wrong Go utility sequence before approval:\n%s", view)
					}
				}
				if stack == "doc" {
					_, tail, found := strings.Cut(view, "\n- git tag ")
					if !found {
						t.Fatal("missing tag preview", view)
					}
					args, _, _ := strings.Cut(tail, "\n")
					got, err := run(t, dir, "", "-c", `git() { printf '%s\0' "$@"; }; git tag `+args)
					want := strings.Join([]string{"tag", "-a", tag, "-m", msg, "--cleanup=verbatim", ""}, "\x00")
					if err != nil || got != want {
						t.Fatalf("tag preview arguments %q, want %q (err %v)", got, want, err)
					}
				} else if !strings.Contains(view, "\n- git tag "+tag+"\n") {
					t.Fatal("wrong lightweight tag preview", view)
				}
				head := revParse(t, dir, "HEAD")
				if head == base || revParse(t, remote, "refs/heads/main") != head ||
					revParse(t, remote, tag+"^{commit}") != head || "--tree="+revParse(t, remote, head+"^{tree}") != cmd[2] {
					t.Fatal("wrong commit, tree, tag or branch", out)
				}
				if got := objectMessage(t, remote, "commit", head); got != msg+"\n" {
					t.Fatalf("commit body %q, want %q", got, msg+"\n")
				}
				if stack == "doc" {
					if got := objectMessage(t, remote, "tag", tag); got != msg {
						t.Fatalf("tag body %q, want %q", got, msg)
					}
				}
			})
		}
	})
}

func TestHeadDetection(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		t.Run("trace", func(t *testing.T) {
			dir := prepProject(t, stack)
			setVar(t, "GIT_TRACE", "1")
			docRun(t, dir, true, "prep", "-n", "v1.2.3", "update")
		})
		t.Run("first prep", func(t *testing.T) {
			dir := prepProject(t, stack)
			gitFixture(t, dir, "checkout", "--orphan", "first", "-q")
			gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/first")
			out := docRun(t, dir, true, "prep", "v1.2.3", "update")
			if !strings.Contains(out, "--tree="+preparedTree(t, dir)) {
				t.Fatal(out)
			}
		})
		for _, state := range []string{"existing", "unborn"} {
			t.Run("release tracing/"+state, func(t *testing.T) {
				dir, remote := approvalFixture(t, stack, master, state)
				tree := preparedTree(t, dir)
				out, err := run(t, dir, "", "-c", `GIT_TRACE=1 ./build.sh v1.2.3 update "--tree=$1" --yes`, "_", tree)
				if err != nil || revParse(t, remote, "v1.2.3^{tree}") != tree {
					t.Fatal(err, out)
				}
			})
		}
	})
}

func TestPrepLinkedChangelog(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, kind := range []string{"tracked", "external", "dangling"} {
			t.Run(kind, func(t *testing.T) {
				dir := prepProject(t, stack)
				target := filepath.Join(t.TempDir(), "changes.md")
				if kind == "tracked" {
					target = filepath.Join(dir, "changes.md")
				}
				log := filepath.Join(dir, "CHANGELOG.md")
				if kind != "dangling" {
					writeBuildFixture(t, target, mustRead(t, log), 0o644)
				}
				if err := os.Remove(log); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, log); err != nil {
					t.Fatal(err)
				}
				gitFixture(t, dir, "add", "-A")
				gitFixture(t, dir, "commit", "-qm", "link")
				trace := filepath.Join(t.TempDir(), "trace")
				setVar(t, "CHECK_TRACE", trace)
				tools := map[string]string{}
				for _, name := range []string{"mktemp", "go", "cargo", "swift"} {
					tools[name] = "#!/bin/sh\necho \"$0\" >>\"$CHECK_TRACE\"\nexit 91\n"
				}
				setVar(t, "PATH", fakeBinDir(t, tools)+":"+getVar(t, "PATH"))
				before := pathSnapshot(t, dir)
				outside := pathSnapshot(t, filepath.Dir(target))
				flags := []string{"", "-n", "--dry-run"}
				if stack == "rust" {
					flags = append(flags, "-v", "--verbose")
				}
				for _, flag := range flags {
					args := []string{"prep"}
					args = append(args, strings.Fields(flag)...)
					out := docRun(t, dir, false, append(args, "v1.2.3", "update")...)
					if _, err := os.Stat(trace); !os.IsNotExist(err) || !strings.Contains(out, "CHANGELOG.md") ||
						!strings.Contains(out, "symbolic link") || before != pathSnapshot(t, dir) || outside != pathSnapshot(t, filepath.Dir(target)) {
						t.Fatalf("prep %s did not refuse the link before writes: %s", flag, out)
					}
				}
			})
		}
	})
}

func TestPrepExactPaths(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, _ []byte) {
		for _, quote := range []string{"true", "false"} {
			t.Run("quote-"+quote, func(t *testing.T) {
				dir := prepProject(t, stack)
				gitFixture(t, dir, "config", "core.quotePath", quote)
				ac := filepath.Join(dir, "gavel/ac3-café.md")
				keep := filepath.Join(dir, "gavel/ac4-other.md")
				writeBuildFixture(t, ac, []byte("selected\n"), 0o644)
				writeBuildFixture(t, keep, []byte("other\n"), 0o644)
				out := docRun(t, dir, true, "prep", "v1.2.3", "update AC3")
				row := "| Unreleased | |\n| 1.2.3 | update AC3 |\n"
				if _, err := os.Stat(ac); !os.IsNotExist(err) || string(mustRead(t, keep)) != "other\n" ||
					!strings.Contains(string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))), row) ||
					!strings.Contains(out, "--tree="+preparedTree(t, dir)) {
					t.Fatal(out)
				}
			})
		}
	})
}
