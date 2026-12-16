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

// TestReleaseCompilesEachUtilityOnce runs the release compile step: one build
// per utility in order with release flags, no build checks, summary lines only,
// and no install unless every utility passes provenance and help checks.
func TestReleaseCompilesEachUtilityOnce(t *testing.T) {
	t.Parallel()
	dir := writeGoModuleFixture(t, "example.com/widget", map[string]string{"alpha": "1.2.3", "widget": "1.2.3"})
	compile := func(t *testing.T, extra ...string) (string, string, string, error) {
		external := t.TempDir()
		gopath, trace, tmpRoot := filepath.Join(external, "gopath"), filepath.Join(external, "go.trace"), filepath.Join(external, "tmp")
		if err := os.MkdirAll(tmpRoot, 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(bash5, "-c", `source ./build.sh
_color_init
_build_install_temps=()
_build_owned_dir=$(mktemp -d "$TMPDIR/release-test.XXXXXX")
rc=0
_release_compile_validate_install v1.2.3 || rc=$?
_cleanup_build_owned
exit "$rc"
`)
		cmd.Dir = dir
		// Release ignores the Codex sandbox marker, so it installs into the bin folder.
		cmd.Env = append(append(environWithout(t, sandboxMarker), "NO_COLOR=1", "TERM=dumb", sandboxMarker+"=seatbelt",
			"FAKE_TRACE="+trace, "FAKE_GOPATH="+gopath, "FAKE_VERSION=1.2.3", "TMPDIR="+tmpRoot,
			"PATH="+fakeBinDir(t, map[string]string{"go": fakeReleaseGo})+":"+getVar(t, "PATH")), extra...)
		out, err := cmd.CombinedOutput()
		assertEmptyDir(t, tmpRoot)
		return string(out), filepath.Join(gopath, "bin"), string(mustRead(t, trace)), err
	}
	out, binDir, trace, err := compile(t)
	if err != nil {
		t.Fatalf("release compile: %v:\n%s", err, out)
	}
	for _, summary := range []string{"verified: 2 utilities\n", "installed: 2 utilities to " + binDir + "\n"} {
		if strings.Count(out, summary) != 1 {
			t.Fatalf("release summary line %q is not there once:\n%s", summary, out)
		}
	}
	if strings.Contains(out, "verified: alpha") || strings.Contains(out, "installed: "+filepath.Join(binDir, "alpha")) {
		t.Fatalf("release printed a per-utility line:\n%s", out)
	}
	var targets []string
	for _, row := range traceFields(trace, "build ") {
		if !strings.HasPrefix(strings.Join(row, " "), "build -mod=readonly -buildvcs=true -o ") {
			t.Fatalf("release build command=%v", row)
		}
		targets = append(targets, row[len(row)-1])
	}
	if strings.Join(targets, ",") != "./cmd/alpha,./cmd/widget" {
		t.Fatalf("release built %v", targets)
	}
	for _, check := range []string{"fmt ", "fix ", "vet ", "test ", "mod tidy", "install "} {
		if strings.Contains(trace, check) {
			t.Fatalf("release ran the build check %q:\n%s", check, trace)
		}
	}
	for _, utility := range []string{"alpha", "widget"} {
		installed := filepath.Join(binDir, utility)
		if out, err := exec.Command(installed, "--version").CombinedOutput(); err != nil || string(out) != utility+" v1.2.3\n" {
			t.Fatalf("installed %s: %v: %s", utility, err, out)
		}
	}
	for _, tc := range []struct{ env, want string }{
		{"FAKE_DIRTY=1", "release: compiled alpha build information is dirty"},
		{"FAKE_BAD_HELP_TARGET=widget", "utility widget: heading Notes: Usage appears once; Overview belongs in the README and Notes in arch.md Behavior"},
	} {
		out, binDir, _, err := compile(t, tc.env)
		if err == nil || !strings.Contains(out, tc.want) {
			t.Fatalf("%s accepted: %v:\n%s", tc.env, err, out)
		}
		if _, err := os.Stat(filepath.Join(binDir, "alpha")); !os.IsNotExist(err) {
			t.Fatalf("%s: a utility was installed before every check passed: %v", tc.env, err)
		}
	}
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
	failAfterCommit := "source ./build.sh\n_release_stack_after_commit() { return 9; }\nmain \"$@\"\n"
	if out, err := run(t, dir, "", append([]string{"-c", failAfterCommit, "_"}, command...)...); err == nil || headMessage(t, dir) != "AC29 Ship it" {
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
func TestReleaseCandidateAndRetry(t *testing.T) {
	t.Parallel()
	for _, unborn := range []bool{false, true} {
		t.Run(fmt.Sprintf("unborn=%v", unborn), func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			remote := prepareUnbornReleaseFixture(t, dir, "1.0.0", "release safety")
			if !unborn {
				gitFixture(t, dir, "add", ".")
				gitFixture(t, dir, "commit", "-qm", "baseline")
			}
			writeBuildFixture(t, filepath.Join(dir, "notes.txt"), []byte("candidate\n"), 0o644)
			before := pathSnapshot(t, filepath.Join(dir, ".git"), "objects", "index")
			index := string(gitFixtureOutput(t, dir, "ls-files", "--stage"))
			out, err := run(t, dir, "", "-c", `source ./build.sh
_color_init
read() {
  if [ "$#" -eq 2 ] && [ "$2" = answer ]; then
    printf 'changed\n' >> notes.txt
    printf -v "$2" '%s' y
    return 0
  fi
  builtin read "$@"
}
rel_run v1.0.0 'release safety'
`)
			if err == nil || !strings.Contains(out, "candidate tree changed after approval; nothing was staged") {
				t.Fatalf("candidate change accepted: %v\n%s", err, out)
			}
			if pathSnapshot(t, filepath.Join(dir, ".git"), "objects", "index") != before || string(gitFixtureOutput(t, dir, "ls-files", "--stage")) != index || remoteRefs(t, remote) != "" {
				t.Fatal("candidate refusal changed HEAD, the index, tags, or the remote")
			}
			out, err = run(t, dir, "", "-c", "source ./build.sh\n_color_init\n_rel_assume_yes=1\n_release_stack_after_commit() { return 9; }\nrel_run v1.0.0 'release safety'\n")
			if err == nil || !strings.Contains(out, "Candidate tree files:") || !strings.Contains(out, "release sequence:") {
				t.Fatalf("post-commit failure: %v\n%s", err, out)
			}
			committed := revParse(t, dir, "HEAD")
			if headMessage(t, dir) != "release safety" || len(gitFixtureOutput(t, dir, "status", "--porcelain")) != 0 || len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 {
				t.Fatal("the release commit has the wrong message, left a dirty tree, or a tag came after the failure")
			}
			out, err = runRelease(t, dir, "1.0.0", "v1.0.0", "release safety", "--yes")
			if err != nil || !strings.Contains(out, "reuse the displayed clean HEAD commit") {
				t.Fatalf("retry failed: %v\n%s", err, out)
			}
			if revParse(t, dir, "HEAD") != committed || revParse(t, dir, "v1.0.0^{commit}") != committed || revParse(t, remote, "v1.0.0^{commit}") != committed {
				t.Fatal("HEAD or a tag differs from the verified commit")
			}
		})
	}
}

// TestReleaseFailureOrdering checks that a compile failure after the commit
// attempts no tag or push, and that the rerun reuses the commit.
func TestReleaseFailureOrdering(t *testing.T) {
	t.Parallel()
	dir, remote := t.TempDir(), filepath.Join(t.TempDir(), "origin.git")
	prepareReleaseFixture(t, dir, "1.2.3", "AC29 release", remote)
	const probe = "source ./build.sh\n_color_init\n_release_compile_validate_install() { return %d; }\nprintf 'y\\n' | rel_run v1.2.3 'AC29 release'\n"
	beforeRemote := remoteRefs(t, remote)
	out, err := run(t, dir, "", "-c", fmt.Sprintf(probe, 9))
	if err == nil || !strings.Contains(out, "no tag or push was attempted") || !strings.Contains(out, "rerun the same release command") {
		t.Fatalf("release compile failure: %v: %s", err, out)
	}
	if len(gitFixtureOutput(t, dir, "tag", "--list")) != 0 || headMessage(t, dir) != "AC29 release" || remoteRefs(t, remote) != beforeRemote {
		t.Fatal("a tag or push came after the compile failure, or the release commit is missing")
	}
	committed := revParse(t, dir, "HEAD")
	out, err = run(t, dir, "", "-c", fmt.Sprintf(probe, 0))
	if err != nil || !strings.Contains(out, "Retry commit files:") || !strings.Contains(out, "reuse the displayed clean HEAD commit") {
		t.Fatalf("release retry: %v: %s", err, out)
	}
	if revParse(t, dir, "HEAD") != committed || revParse(t, dir, "v1.2.3^{commit}") != committed || revParse(t, remote, "refs/tags/v1.2.3^{commit}") != committed {
		t.Fatal("the retry made another commit or tagged another commit")
	}
}

func TestReleaseCommandEmission(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	out, err := run(t, dir, "", "-c", `source ./build.sh
_color_init
msg="$1"
_prep_after_tree=TREE
out=$(_prep_emit_package_report v1.2.3 "$msg") || exit 10
line=$(printf '%s\n' "$out" | grep -F './build.sh ' | head -n 1) || exit 11
case "$line" in "./build.sh v1.2.3 '"*) ;; *) exit 12 ;; esac
eval "set -- ${line#./build.sh }"
[ "$#" -eq 3 ] && [ "$1" = v1.2.3 ] && [ "$2" = "$msg" ] && [ "$3" = --tree=TREE ] || exit 13
`, "_", "AC1 $HOME `uname` 'sq' \"dq\" \\ ; *")
	if err != nil {
		t.Fatalf("release command emission: %v: %s", err, out)
	}
}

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

// TestReleaseRejectsCorruptedResults corrupts each release step's result
// and checks that the release refuses before any push. A failed commit check
// prints a command that undoes the commit and keeps its files.
func TestReleaseRejectsCorruptedResults(t *testing.T) {
	t.Parallel()
	testCorruptedRelease(t, prepareUnbornReleaseFixture)
}

func testCorruptedRelease(t *testing.T, prepare func(*testing.T, string, string, string) string) {
	t.Helper()
	const commitTree = `if [ "$1" = commit ]; then printf 'corrupt\n' >> notes.txt; command git add notes.txt; command git commit --amend --no-verify -qm 'guard safety'; fi`
	for _, tc := range []struct {
		name, mutation, refusal string
		undo, unborn            bool
	}{
		{"staged tree", `if [ "$1" = add ] && [ -z "${GIT_INDEX_FILE:-}" ]; then printf 'corrupt\n' >> notes.txt; command git add notes.txt; fi`, "staged tree differs from the approved candidate", false, false},
		{"committed tree", commitTree, "new commit differs from the approved candidate tree", true, false},
		{"committed tree, first commit", commitTree, "new commit differs from the approved candidate tree", true, true},
		{"commit message", `if [ "$1" = commit ]; then command git commit --amend --no-verify -qm 'wrong message'; fi`, "new commit message differs from the approved release message", true, false},
		{"dirt after commit", `if [ "$1" = commit ]; then printf 'corrupt\n' >> notes.txt; fi`, "working tree is not clean after commit", true, false},
		{"tag target", `if [ "$1" = tag ]; then command git tag -f v1.0.0 HEAD^; fi`, "created tag does not identify verified HEAD", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			remote := prepare(t, dir, "1.0.0", "guard safety")
			baseline := ""
			if !tc.unborn {
				gitFixture(t, dir, "add", ".")
				gitFixture(t, dir, "commit", "-qm", "baseline")
				baseline = revParse(t, dir, "HEAD")
			}
			writeBuildFixture(t, filepath.Join(dir, "notes.txt"), []byte("candidate\n"), 0o644)
			tree := preparedTree(t, dir)
			out, err := run(t, dir, "", "-c", `source ./build.sh
_color_init
_rel_assume_yes=1
_release_stack_after_commit() { :; }
git() {
  if [ "$1" = push ]; then printf 'UNEXPECTED PUSH\n'; return 99; fi
  command git "$@" || return $?
`+tc.mutation+`
  return 0
}
rel_main v1.0.0 'guard safety' "--tree=$1" --yes
`, "fixture", tree)
			if err == nil || !strings.Contains(out, tc.refusal) || strings.Contains(out, "UNEXPECTED PUSH") || remoteRefs(t, remote) != "" {
				t.Fatalf("corrupted %s was not refused before push: %v\n%s", tc.name, err, out)
			}
			const lead = "recovery: no tag or push was attempted; to undo the release commit and keep its files, run:\n  "
			_, rest, found := strings.Cut(out, lead)
			if found != tc.undo {
				t.Fatalf("undo command printed = %v, want %v:\n%s", found, tc.undo, out)
			}
			if !tc.undo {
				return
			}
			undo, _, _ := strings.Cut(rest, "\n")
			if got, err := run(t, dir, "", "-c", undo); err != nil {
				t.Fatalf("undo %q: %v\n%s", undo, err, got)
			}
			head, _ := exec.Command("git", "-C", dir, "rev-parse", "-q", "--verify", "HEAD").Output()
			if strings.TrimSpace(string(head)) != baseline || !strings.Contains(string(gitFixtureOutput(t, dir, "status", "--porcelain")), "notes.txt") {
				t.Fatalf("undo %q left HEAD at %q, want %q, or lost the release files", undo, head, baseline)
			}
		})
	}
}
