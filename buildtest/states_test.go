package buildtest

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	noPackageNotice    = "==> Skip Go steps: no .go files yet"
	markdownModeNotice = "==> Markdown checks only; run ./build.sh before Package"
	goModOnlyContent   = "module example.com/widget\n\ngo 1.24\n"
)

var goToolchain = []string{"go", "gofmt", "staticcheck"}

// toolchainFreePath returns a PATH of one folder that links every command on
// PATH except the named toolchain commands and any that start with one plus a dash.
func toolchainFreePath(t *testing.T, toolchain []string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	excluded := func(name string) bool {
		for _, tool := range toolchain {
			if name == tool || strings.HasPrefix(name, tool+"-") {
				return true
			}
		}
		return false
	}
	seen := map[string]bool{}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if seen[name] || excluded(name) {
				continue
			}
			info, err := os.Stat(filepath.Join(dir, name))
			if err != nil || info.IsDir() || info.Mode()&0o111 == 0 {
				continue
			}
			seen[name] = true
			if err := os.Symlink(filepath.Join(dir, name), filepath.Join(bin, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	return bin
}

// writeNoPackageFixture commits the master and the Markdown files of a new
// repo, with no go.mod and no Go file. goMod adds a go.mod-only commit.
func writeNoPackageFixture(t *testing.T, goMod bool) string {
	t.Helper()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "README.md"), []byte("# widget\n\nA widget.\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	if goMod {
		writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte(goModOnlyContent), 0o644)
	}
	gitCommitAll(t, dir)
	return dir
}

// runNoPackageBuild runs build.sh in dir with PATH set to path.
func runNoPackageBuild(t *testing.T, dir, path string, args ...string) (string, error) {
	t.Helper()
	tmpRoot := filepath.Join(t.TempDir(), "tmp")
	if err := os.MkdirAll(tmpRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash5, append([]string{"./build.sh"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(environWithout("PATH", sandboxMarker), "NO_COLOR=1", "TERM=dumb", "LC_ALL=C", "TMPDIR="+tmpRoot, "PATH="+path)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestNoPackageBuild(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		goMod  bool
		setup  func(t *testing.T, dir string)
		fails  bool
		output string
	}{
		{"no go.mod", false, nil, false, noPackageNotice},
		{"go.mod and no Go file", true, nil, false, noPackageNotice},
		{"ignored Go file", false, func(t *testing.T, dir string) {
			writeBuildFixture(t, filepath.Join(dir, ".git", "info", "exclude"), []byte("scratch/\n"), 0o644)
			writeBuildFixture(t, filepath.Join(dir, "scratch", "main.go"), []byte("// ignored\n"), 0o644)
		}, false, noPackageNotice},
		{"Go file without go.mod", false, func(t *testing.T, dir string) {
			writeBuildFixture(t, filepath.Join(dir, "main.go"), []byte("// source\n"), 0o644)
		}, true, "build: go.mod is missing; run go mod init <module-path> and retry"},
		{"go.mod and a Go file without the toolchain", true, func(t *testing.T, dir string) {
			writeBuildFixture(t, filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
		}, true, "go: command not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := writeNoPackageFixture(t, tc.goMod)
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			out, err := runNoPackageBuild(t, dir, toolchainFreePath(t, goToolchain))
			if (err != nil) != tc.fails || !strings.Contains(out, tc.output) {
				t.Fatalf("failed=%v, want %v, with %q:\n%s", err != nil, tc.fails, tc.output, out)
			}
			if tc.fails && strings.Contains(out, noPackageNotice) {
				t.Fatalf("build printed the no-package notice with Go source present:\n%s", out)
			}
			if !tc.fails && (strings.Count(out, noPackageNotice) != 1 || !strings.Contains(out, "==> Check markdown for bare AC, AT, and IE identifiers")) {
				t.Fatalf("no-package build did not skip Go steps once and run the scan:\n%s", out)
			}
		})
	}
}

func TestNoPackagePrepAndRelease(t *testing.T) {
	t.Parallel()
	const version, message = "v0.1.0", "AC1 adopt the canon"
	for _, goMod := range []bool{false, true} {
		t.Run(fmt.Sprintf("go.mod=%v", goMod), func(t *testing.T) {
			t.Parallel()
			dir := writeNoPackageFixture(t, goMod)
			acFile := filepath.Join(dir, "govna", "ac1-adopt.md")
			writeBuildFixture(t, acFile, []byte("# AC1 Adopt\n\n## Status\n\n`PENDING` - awaiting Package.\n"), 0o644)
			gitFixture(t, dir, "add", ".")
			gitFixture(t, dir, "commit", "-qm", "draft adoption")
			path := toolchainFreePath(t, goToolchain)
			out, err := runNoPackageBuild(t, dir, path, "prep", version, message)
			if err != nil {
				t.Fatalf("prep: %v\n%s", err, out)
			}
			if changelog := string(mustRead(t, filepath.Join(dir, "CHANGELOG.md"))); !strings.Contains(changelog, "| "+message+" |") {
				t.Fatalf("prep did not insert the CHANGELOG row:\n%s", changelog)
			}
			if _, err := os.Stat(acFile); !os.IsNotExist(err) {
				t.Fatalf("prep kept the released AC file: %v", err)
			}
			if goMod && string(mustRead(t, filepath.Join(dir, "go.mod"))) != goModOnlyContent {
				t.Fatal("prep changed go.mod")
			}
			remote := addBareOrigin(t, dir)
			out, err = runNoPackageBuild(t, dir, path, append(releaseCommand(t, out), "--yes")...)
			if err != nil {
				t.Fatalf("release: %v\n%s", err, out)
			}
			if !strings.Contains(remoteRefs(t, remote), "refs/tags/"+version+" ") {
				t.Fatalf("release did not push tag %s", version)
			}
			if subject := strings.TrimSpace(string(gitFixtureOutput(t, dir, "log", "-1", "--format=%s"))); subject != message {
				t.Fatalf("release commit subject = %q, want %q", subject, message)
			}
			if out, err := runNoPackageBuild(t, dir, path); err != nil || !strings.Contains(out, "\n    ./build.sh prep v0.1.1 \"<release message>\"\n") {
				t.Fatalf("build after the release does not point to prep: %v\n%s", err, out)
			}
		})
	}
}

// addBareOrigin gives dir a bare origin that tracks its branch, and returns it.
func addBareOrigin(t *testing.T, dir string) string {
	t.Helper()
	remote := filepath.Join(t.TempDir(), "origin.git")
	if err := os.MkdirAll(remote, 0o755); err != nil {
		t.Fatal(err)
	}
	gitFixture(t, remote, "init", "--bare", "-q")
	gitFixture(t, dir, "remote", "add", "origin", remote)
	gitFixture(t, dir, "push", "-qu", "origin", "HEAD")
	return remote
}

// remoteRefs lists every ref and object in a bare remote.
func remoteRefs(t *testing.T, remote string) string {
	t.Helper()
	return string(gitFixtureOutput(t, remote, "for-each-ref", "--format=%(refname) %(objectname)"))
}

// writeMarkdownModeFixture commits a no-package repo plus a go.mod and a Go file.
func writeMarkdownModeFixture(t *testing.T) string {
	t.Helper()
	dir := writeNoPackageFixture(t, true)
	writeBuildFixture(t, filepath.Join(dir, "main.go"), []byte("// source\n"), 0o644)
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "add source")
	return dir
}

func TestMarkdownBuild(t *testing.T) {
	t.Parallel()
	path := toolchainFreePath(t, goToolchain)
	for _, flag := range []string{"--markdown", "-m"} {
		t.Run("Markdown change "+flag, func(t *testing.T) {
			dir := writeMarkdownModeFixture(t)
			appendFixtureLine(t, filepath.Join(dir, "README.md"), "One more line.")
			out, err := runNoPackageBuild(t, dir, path, flag)
			if buildExitCode(t, err) != 0 || strings.Count(out, markdownModeNotice) != 1 || !strings.Contains(out, "==> Check markdown for bare AC, AT, and IE identifiers") {
				t.Fatalf("%s did not run only the Markdown checks:\n%s", flag, out)
			}
		})
	}
	t.Run("no-package state", func(t *testing.T) {
		dir := writeNoPackageFixture(t, false)
		appendFixtureLine(t, filepath.Join(dir, "README.md"), "One more line.")
		if out, err := runNoPackageBuild(t, dir, path, "-m"); buildExitCode(t, err) != 0 || !strings.Contains(out, markdownModeNotice) {
			t.Fatalf("no-package Markdown build failed:\n%s", out)
		}
	})
	for _, tc := range []struct {
		name, changed string
		change        func(t *testing.T, dir string)
		code          int
	}{
		{"edited source", "main.go", func(t *testing.T, dir string) { appendFixtureLine(t, filepath.Join(dir, "main.go"), "// edit") }, 1},
		{"untracked file", "notes.txt", func(t *testing.T, dir string) { appendFixtureLine(t, filepath.Join(dir, "notes.txt"), "note") }, 1},
		// Git quotes a name with a control character, so it cannot pass as a .md path.
		{"name ending in a newline", `"notes.md\n"`, func(t *testing.T, dir string) { appendFixtureLine(t, filepath.Join(dir, "notes.md\n"), "note") }, 1},
		{"bare identifier", "", func(t *testing.T, dir string) {
			appendFixtureLine(t, filepath.Join(dir, "README.md"), "- See AC12 for the change.")
		}, 1},
		{"target name", "", nil, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeMarkdownModeFixture(t)
			args := []string{"--markdown"}
			if tc.change == nil {
				args = append(args, "widget")
			} else {
				appendFixtureLine(t, filepath.Join(dir, "README.md"), "One more line.")
				tc.change(t, dir)
			}
			out, err := runNoPackageBuild(t, dir, path, args...)
			if code := buildExitCode(t, err); code != tc.code {
				t.Fatalf("exited %d, want %d:\n%s", code, tc.code, out)
			}
			if tc.changed != "" && !strings.Contains(out, "build: --markdown covers Markdown-only changes; "+tc.changed+" changed; run ./build.sh") {
				t.Fatalf("output does not name %s:\n%s", tc.changed, out)
			}
		})
	}
	t.Run("outside Git", func(t *testing.T) {
		dir := writeMarkdownModeFixture(t)
		if err := os.RemoveAll(filepath.Join(dir, ".git")); err != nil {
			t.Fatal(err)
		}
		out, err := runNoPackageBuild(t, dir, path, "--markdown")
		if buildExitCode(t, err) != 1 || !strings.Contains(out, "build: --markdown needs a Git work tree; run ./build.sh") {
			t.Fatalf("outside Git:\n%s", out)
		}
	})
}

func TestBuildRefusesUnsupportedOption(t *testing.T) {
	t.Parallel()
	dir := writeMarkdownModeFixture(t)
	out, err := runNoPackageBuild(t, dir, toolchainFreePath(t, goToolchain), "--bogus")
	if buildExitCode(t, err) != 2 || !strings.Contains(out, "unsupported option") || !strings.Contains(out, "-m, --markdown") {
		t.Fatalf("unsupported option:\n%s", out)
	}
}

// pathSnapshot reads every path under root, except the root-relative paths in
// skip, with its type, mode, link target, and content hash; no timestamps.
func pathSnapshot(t *testing.T, root string, skip ...string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if slices.Contains(skip, rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s %s", rel, info.Mode())
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, " -> %s", target)
		case info.Mode().IsRegular():
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, " %x", sha256.Sum256(content))
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestOrdinaryBuildsLeaveGitMetadataUnchanged(t *testing.T) {
	t.Parallel()
	dir := writeNoPackageFixture(t, false)
	path := toolchainFreePath(t, goToolchain)
	appendFixtureLine(t, filepath.Join(dir, "README.md"), "One more line.")
	appendFixtureLine(t, filepath.Join(dir, "notes.md"), "Untracked note.")
	for _, r := range []struct {
		name string
		args []string
		code int
	}{
		{"full build", nil, 0},
		{"Markdown pass", []string{"--markdown"}, 0},
		{"refused target", []string{"widget"}, 2},
	} {
		before := pathSnapshot(t, filepath.Join(dir, ".git"))
		out, err := runNoPackageBuild(t, dir, path, r.args...)
		if code := buildExitCode(t, err); code != r.code {
			t.Fatalf("%s: exited %d, want %d:\n%s", r.name, code, r.code, out)
		}
		if pathSnapshot(t, filepath.Join(dir, ".git")) != before {
			t.Fatalf("%s changed Git metadata", r.name)
		}
	}
}

// TestBuildStopsOnOldBash checks that the master holds one Bash version check
// before its first command, can be sourced without running main, and, when an
// older Bash exists, stops under it with the install hint and no step run.
func TestBuildStopsOnOldBash(t *testing.T) {
	t.Parallel()
	const gate = `if [ "${BASH_VERSINFO[0]}" -lt 5 ]; then`
	script := string(masterScript(t))
	if strings.Count(script, gate) != 1 || strings.Index(script, gate) > strings.Index(script, "set -euo pipefail") {
		t.Fatal("the master lacks one Bash version check before its first command")
	}
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), []byte(script), 0o755)
	gitCommitAll(t, dir)
	sourced := exec.Command(bash5, "-c", "source ./build.sh && printf sourced")
	sourced.Dir = dir
	if out, err := sourced.CombinedOutput(); err != nil || string(out) != "sourced" {
		t.Fatalf("sourcing ran more than the definitions: %v: %q", err, out)
	}
	const old = "/bin/bash"
	version, err := exec.Command(old, "-c", `printf '%s %s' "${BASH_VERSINFO[0]}" "$BASH_VERSION"`).Output()
	majorText, oldVersion, _ := strings.Cut(string(version), " ")
	if major, convErr := strconv.Atoi(majorText); err != nil || convErr != nil || major >= 5 {
		t.Skipf("%s is Bash 5 or later here, so no older Bash can run the check", old)
	}
	for _, args := range [][]string{{"./build.sh"}, {"./build.sh", "--markdown"}} {
		cmd := exec.Command(old, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if buildExitCode(t, err) != 1 || !strings.Contains(string(out), "build.sh: needs Bash 5.0 or later; this is Bash "+oldVersion+" ("+old+").") ||
			!strings.Contains(string(out), "brew install bash") || strings.Contains(string(out), "==>") {
			t.Errorf("%v under %s: err=%v\n%s", args, old, err, out)
		}
	}
	if out := gitFixtureOutput(t, dir, "status", "--porcelain"); len(out) != 0 {
		t.Fatalf("the stopped build changed files: %q", out)
	}
}
