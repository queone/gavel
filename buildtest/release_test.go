package buildtest

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// checkVersionRefusal exercises both prep modes and the actual release entry point.
func checkVersionRefusal(t *testing.T, tag, declaration, want string) {
	t.Helper()
	const message = "check versions"
	for _, mode := range []string{"dry", "prep", "release"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			if mode == "release" {
				prepareReleaseFixture(t, dir, "1.2.3", message, "")
			} else {
				dir = writeGoPrepBookkeepingFixture(t)
			}
			if declaration != "" {
				writeBuildFixture(t, filepath.Join(dir, "cmd/widget/main.go"),
					[]byte("package main\n"+declaration+"\nfunc main() {}\n"), 0o644)
			}
			args := []string{"./build.sh", "prep", tag, message}
			switch mode {
			case "dry":
				args = append(args, "--dry-run")
			case "release":
				args = []string{"./build.sh", tag, message, "--tree=" + preparedTree(t, dir)}
			}
			state := func() string {
				return pathSnapshot(t, dir, ".git") + revParse(t, dir, "HEAD") +
					string(gitFixtureOutput(t, dir, "ls-files", "--stage")) +
					string(gitFixtureOutput(t, dir, "tag", "--list"))
			}
			before := state()
			out, err := run(t, dir, "n\n", args...)
			if err == nil || !strings.Contains(out, want) || strings.Contains(out, "Proceed") {
				t.Errorf("expected refusal containing %q before approval, got %v: %s", want, err, out)
			}
			if state() != before {
				t.Fatal("refusal changed project files, HEAD, index or tags")
			}
		})
	}
}

func TestRejectInvalidUtilityVersions(t *testing.T) {
	t.Parallel()
	const valid = `const programVersion = "1.2.3"`
	for name, declaration := range map[string]string{
		"missing":   "// no version",
		"variable":  `var programVersion = "1.2.3"`,
		"computed":  valid + ` + "-dev"`,
		"raw":       "const programVersion = `1.2.3`",
		"duplicate": valid + "\n" + valid,
		"malformed": `const programVersion = "01.2.3"`,
		"lookalike": "const (\n oldprogramVersion = \"1.0.0\"\n)",
		"comment":   "/*\nconst programVersion = \"1.0.0\"\n*/",
	} {
		t.Run(name, func(t *testing.T) {
			checkVersionRefusal(t, "v1.2.3", declaration, "declare one const programVersion")
		})
	}
}

// approvalView returns the release output shown before the approval prompt,
// and fails the test when there is no prompt.
func approvalView(t *testing.T, out string) string {
	t.Helper()
	view, _, found := strings.Cut(out, "Proceed")
	if !found {
		t.Fatalf("release output has no approval prompt:\n%s", out)
	}
	return view
}

// revParse returns the trimmed result of git rev-parse ref in dir.
func revParse(t *testing.T, dir, ref string) string {
	t.Helper()
	return strings.TrimSpace(string(gitFixtureOutput(t, dir, "rev-parse", ref)))
}

// objectMessage returns the stored bytes after the commit or tag headers.
// Preserve the final newline, if any, and all preceding whitespace.
func objectMessage(t *testing.T, dir, kind, ref string) string {
	t.Helper()
	raw := gitFixtureOutput(t, dir, "cat-file", kind, ref)
	_, body, ok := bytes.Cut(raw, []byte("\n\n"))
	if !ok {
		t.Fatalf("missing %s body for %s", kind, ref)
	}
	return string(body)
}

// headMessage returns the trimmed message of HEAD in dir.
func headMessage(t *testing.T, dir string) string {
	t.Helper()
	return strings.TrimSpace(string(gitFixtureOutput(t, dir, "show", "-s", "--format=%B", "HEAD")))
}

// prepareUnbornReleaseFixture writes a prepared one-utility Go repo at version
// with no commits and an origin that no branch tracks, and returns the origin.
func prepareUnbornReleaseFixture(t *testing.T, dir, version, message string) string {
	t.Helper()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, ".gitignore"), mustRead(t, canonPath("stacks/go/.gitignore")), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog+fmt.Sprintf("| %s | %s |\n", version, message)), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/widget/main.go"), utilityMain(version), 0o644)
	gitFixture(t, dir, "init", "-q")
	gitFixture(t, dir, "config", "user.name", "Fixture")
	gitFixture(t, dir, "config", "user.email", "fixture@example.com")
	remote := filepath.Join(t.TempDir(), "origin.git")
	gitFixture(t, t.TempDir(), "init", "--bare", "-q", remote)
	gitFixture(t, dir, "remote", "add", "origin", remote)
	return remote
}

// TestFirstReleaseInEmptyRepository preps and releases a clone of an empty
// remote: one commit holds every file, and the branch push sets the upstream.
func TestFirstReleaseInEmptyRepository(t *testing.T) {
	t.Parallel()
	external := t.TempDir()
	remote, dir := filepath.Join(external, "origin.git"), filepath.Join(external, "widget")
	gitFixture(t, external, "init", "--bare", "-q", remote)
	gitFixture(t, external, "clone", "-q", remote, dir)
	gitFixture(t, dir, "config", "user.name", "Fixture")
	gitFixture(t, dir, "config", "user.email", "fixture@example.com")
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
	mainPath, changelogPath := filepath.Join(dir, "cmd/widget/main.go"), filepath.Join(dir, "CHANGELOG.md")
	writeBuildFixture(t, mainPath, []byte("package main\nconst programVersion = \"0.9.0\"\nfunc main() {}\n"), 0o644)
	writeBuildFixture(t, changelogPath, []byte(emptyChangelog), 0o644)
	const message = "first release"
	mainBefore, changelogBefore := mustRead(t, mainPath), mustRead(t, changelogPath)
	if dry, err := run(t, dir, "", "./build.sh", "prep", "-n", "v1.0.0", message); err != nil || !strings.Contains(dry, "prep command:") ||
		!bytes.Equal(mustRead(t, mainPath), mainBefore) || !bytes.Equal(mustRead(t, changelogPath), changelogBefore) {
		t.Fatalf("prep dry run without commits: %v:\n%s", err, dry)
	}
	prepOut, err := run(t, dir, "", "./build.sh", "prep", "v1.0.0", message)
	if err != nil || !strings.Contains(prepOut, "\nPackage complete: v1.0.0, first release because <reason>.\n\nRun below to release:\n./build.sh v1.0.0 'first release' --tree=") {
		t.Fatalf("prep without commits: %v:\n%s", err, prepOut)
	}
	if _, err := exec.Command("git", "-C", dir, "rev-parse", "-q", "--verify", "HEAD").CombinedOutput(); err == nil {
		t.Fatal("prep made a commit")
	}
	out, err := runRelease(t, dir, "1.0.0", append(releaseCommand(t, prepOut), "--yes")...)
	if err != nil {
		t.Fatalf("release without commits: %v:\n%s", err, out)
	}
	view := approvalView(t, out)
	for _, want := range []string{"A\tCHANGELOG.md\n", "A\tbuild.sh\n", "A\tcmd/widget/main.go\n", "A\tgo.mod\n", "git push -u origin HEAD"} {
		if !strings.Contains(view, want) {
			t.Errorf("the approval view before the prompt omits %q", want)
		}
	}
	if strings.Contains(out, "Retry commit files:") {
		t.Fatalf("release plan omits the upstream push or took the retry path:\n%s", out)
	}
	head, branch := revParse(t, dir, "HEAD"), strings.TrimSpace(string(gitFixtureOutput(t, dir, "symbolic-ref", "--short", "HEAD")))
	for _, check := range [][2]string{
		{headMessage(t, dir), message},
		{strings.TrimSpace(string(gitFixtureOutput(t, dir, "rev-list", "--count", "HEAD"))), "1"},
		{revParse(t, remote, "refs/tags/v1.0.0^{commit}"), head},
		{revParse(t, remote, "refs/heads/"+branch), head},
		{strings.TrimSpace(string(gitFixtureOutput(t, remote, "rev-list", "--count", "--all"))), "1"},
		{strings.TrimSpace(string(gitFixtureOutput(t, dir, "rev-parse", "--abbrev-ref", "@{u}"))), "origin/" + branch},
	} {
		if check[0] != check[1] {
			t.Fatalf("got %q, want %q", check[0], check[1])
		}
	}
}

// TestReleaseTakesPreparedTree runs prep and then the release command it
// printed: a file changed after prep makes the release refuse before approval;
// once the change is undone, the command commits, and after a failure past the
// commit, the same command reruns as a retry.
func TestReleaseTakesPreparedTree(t *testing.T) {
	t.Parallel()
	dir := writeGoPrepBookkeepingFixture(t)
	remote := addBareOrigin(t, dir)
	out, err := run(t, dir, "", "./build.sh", "prep", "v1.0.1", "AC29 Ship it")
	if err != nil {
		t.Fatalf("prep: %v:\n%s", err, out)
	}
	command := append(releaseCommand(t, out), "--yes")
	if !slices.Equal(command[:2], []string{"v1.0.1", "AC29 Ship it"}) || command[2] != "--tree="+preparedTree(t, dir) {
		t.Fatalf("prep's release command does not name the prepared tree: %q", command)
	}
	if out, err := run(t, dir, "", "./build.sh", "v1.0.1", "AC29 Ship it", "--yes"); buildExitCode(t, err) != 2 ||
		!strings.Contains(out, "release: --tree is missing; run the release command that prep printed") {
		t.Fatalf("release ran without a tree: %v:\n%s", err, out)
	}
	if out, err := run(t, dir, "", append([]string{"./build.sh"}, append(command, "--tree=other")...)...); buildExitCode(t, err) != 2 ||
		!strings.Contains(out, "--tree=TREE") {
		t.Fatalf("release took a second tree: %v:\n%s", err, out)
	}
	notes := filepath.Join(dir, "notes.txt")
	writeBuildFixture(t, notes, []byte("written after prep\n"), 0o644)
	before := gitState(t, dir)
	if out, err := runRelease(t, dir, "1.0.1", command...); err == nil || strings.Contains(out, "Proceed") ||
		!strings.Contains(out, "release: the files differ from the tree prep prepared") || gitState(t, dir) != before {
		t.Fatalf("release took files changed after prep: %v:\n%s", err, out)
	}
	if err := os.Remove(notes); err != nil {
		t.Fatal(err)
	}
	// A utility that reports another version fails the release after its commit.
	if out, err := runRelease(t, dir, "9.9.9", command...); err == nil || headMessage(t, dir) != "AC29 Ship it" ||
		!strings.Contains(out, "no tag or push was attempted") {
		t.Fatalf("release did not commit before its later step failed: %v:\n%s", err, out)
	}
	if out, err := runRelease(t, dir, "1.0.1", command...); err != nil || !strings.Contains(out, "Retry commit files:") ||
		!strings.Contains(remoteRefs(t, remote), "refs/tags/v1.0.1 ") {
		t.Fatalf("retry with the prepared tree: %v:\n%s", err, out)
	}
}

// TestReleaseBranchPush checks the branch push: plain with an upstream, and,
// when the remote refuses the branch after the tag, a recovery line that names
// the push the release chose.
func TestReleaseBranchPush(t *testing.T) {
	t.Parallel()
	t.Run("with upstream", func(t *testing.T) {
		t.Parallel()
		dir, remote := t.TempDir(), filepath.Join(t.TempDir(), "origin.git")
		prepareReleaseFixture(t, dir, "1.2.3", "AC29 release", remote)
		out, err := runRelease(t, dir, "1.2.3", "v1.2.3", "AC29 release", "--yes")
		if err != nil || !strings.Contains(approvalView(t, out), "- git push origin\n") || strings.Contains(out, "push -u") {
			t.Fatalf("release with upstream: %v:\n%s", err, out)
		}
		branch := strings.TrimSpace(string(gitFixtureOutput(t, dir, "symbolic-ref", "--short", "HEAD")))
		if revParse(t, remote, "refs/heads/"+branch) != revParse(t, dir, "HEAD") {
			t.Fatal("the remote branch is not at the release commit")
		}
	})
	t.Run("refused branch", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		remote := prepareUnbornReleaseFixture(t, dir, "1.0.0", "first release")
		writeBuildFixture(t, filepath.Join(remote, "hooks", "pre-receive"), []byte("#!/bin/sh\nwhile read -r old new ref; do\n  case \"$ref\" in refs/heads/*) echo 'branch pushes refused' >&2; exit 1 ;; esac\ndone\nexit 0\n"), 0o755)
		out, err := runRelease(t, dir, "1.0.0", "v1.0.0", "first release", "--yes")
		if err == nil || !strings.Contains(out, "\n  to retry: git push -u origin HEAD\n") || !strings.Contains(remoteRefs(t, remote), "refs/tags/v1.0.0 ") {
			t.Fatalf("branch-push recovery omits the chosen push or the tag did not land: %v:\n%s", err, out)
		}
	})
}

func TestGoLibraryReleasesFromItsTagAlone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/engine\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "engine.go"), []byte("package engine\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	gitCommitAll(t, dir)
	remote := addBareOrigin(t, dir)
	trace := filepath.Join(t.TempDir(), "go.trace")
	bin := fakeBinDir(t, map[string]string{"go": "#!/bin/bash\n" + realModEdit + "printf '%s\\n' \"$*\" >>\"$FAKE_TRACE\"\n[ \"$1\" != build ]\n"})
	var prepOut string
	for _, args := range [][]string{{"prep", "v0.2.0", "library release"}, nil} {
		if args == nil {
			args = append(releaseCommand(t, prepOut), "--yes")
		}
		cmd := exec.Command(bash5, append([]string{"./build.sh"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(environWithout(t, sandboxMarker), "NO_COLOR=1", "TERM=dumb", "FAKE_TRACE="+trace, "PATH="+bin+":"+getVar(t, "PATH"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %v:\n%s", args, err, out)
		}
		if args[0] == "prep" {
			prepOut = string(out)
			continue
		}
		for _, want := range []string{"- release the library from its tag; compile and install no utility", "==> Release a library with no cmd/<target>/main.go from its tag alone"} {
			if !strings.Contains(string(out), want) {
				t.Fatalf("library release output lacks %q:\n%s", want, out)
			}
		}
	}
	if revParse(t, remote, "refs/tags/v0.2.0^{commit}") != revParse(t, dir, "HEAD") {
		t.Fatal("the remote tag is not at the release commit")
	}
	if data, err := os.ReadFile(trace); err == nil && strings.Contains(string(data), "build") {
		t.Fatalf("library release ran go build:\n%s", data)
	}
}

// TestReleaseCandidateAndRetry checks that a change after approval stops the
// release with nothing staged, and that a failure after the release commit
// leaves a retry that reuses that commit for the tag.
// TestReleaseRefusals checks each refusal before approval, and the answer n,
// leave local and remote Git state as they were.
func TestReleaseRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, input string
		args        []string
		setup       func(t *testing.T, dir string)
		wants       []string
	}{
		{name: "cancel", input: "n\n", args: []string{"v1.0.0", "AC29 release"}, wants: []string{"release aborted", "Proceed"}},
		{name: "--yes with another version", args: []string{"v2.0.0", "AC106 other", "--yes"}, wants: []string{`is "1.0.0"; require "2.0.0"`}},
		{name: "unknown option", args: []string{"v1.0.0", "AC29 release", "--force"}, wants: []string{`usage: rel vX.Y.Z "release message" --tree=TREE [--yes|-y]`}},
		// A dated tag is not a Go release tag, so the build refuses it as an argument.
		{name: "dated tag", args: []string{"v26.12.08a", "AC29 release"}, wants: []string{`unsupported argument "v26.12.08a"`}},
		{name: "branch other than main", args: []string{"v1.0.0", "AC29 release", "--yes"}, setup: func(t *testing.T, dir string) {
			gitFixture(t, dir, "checkout", "-q", "-b", "feature")
		}, wants: []string{"release: branch feature is not the release branch main; check out main and rerun"}},
		{name: "detached HEAD", args: []string{"v1.0.0", "AC29 release", "--yes"}, setup: func(t *testing.T, dir string) {
			gitFixture(t, dir, "checkout", "-q", "--detach")
		}, wants: []string{"HEAD is detached", "check out the release branch"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir, remote := t.TempDir(), filepath.Join(t.TempDir(), "origin.git")
			prepareReleaseFixture(t, dir, "1.0.0", "AC29 release", remote)
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			before, beforeRemote := gitState(t, dir), remoteRefs(t, remote)
			args := append([]string{"./build.sh"}, tc.args...)
			out, err := run(t, dir, tc.input, append(args, "--tree="+preparedTree(t, dir))...)
			if err == nil || (tc.input == "" && strings.Contains(out, "Proceed")) || strings.Contains(out, "(--yes)") {
				t.Fatalf("release was not refused before approval: %v:\n%s", err, out)
			}
			for _, want := range tc.wants {
				if !strings.Contains(out, want) {
					t.Fatalf("refusal omits %q:\n%s", want, out)
				}
			}
			if gitState(t, dir) != before || remoteRefs(t, remote) != beforeRemote {
				t.Fatal("the refusal changed local or remote Git state")
			}
		})
	}
}
