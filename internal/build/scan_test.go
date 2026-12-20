package build

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The scan's step header, clean line, and the places its count line names.
const (
	scanHeader      = "==> Check markdown for bare AC, AT, and IE identifiers"
	scanClean       = "    No bare AC, AT, or IE identifiers found."
	scanPlaces      = "; identifiers belong only in CHANGELOG.md and gavel/ac<N>-<slug>.md, AC and AT also in gavel/ac-template.md, IE also in plan.md\n"
	scanChildPlaces = "; a child repository allows them nowhere\n"
	listFailure     = "bare identifier scan: listing Markdown files failed"
	planPass        = "plan.md lines fit and its IE items sit under ### Deferred or ### Open."
)

// scanFinding formats one scan finding as the build prints it.
func scanFinding(path string, line int, id string) string {
	return fmt.Sprintf("    %s:%d: bare identifier %s; use plain words or a placeholder such as AC<N>", path, line, id)
}

// listGit stands in for git. It tells the governed Markdown listing (scan)
// from the change lists (diff, others, initial) and fakes the one LIST_TARGET
// names as LIST_MODE says, tracing it to LIST_TRACE; every other call runs
// REAL_GIT. AUDIT_SCAN, when set, records each call but rev-parse.
const listGit = `#!/usr/bin/env bash
if [[ -n ${AUDIT_SCAN:-} && $1 != rev-parse ]]; then
  echo "$1" >>"$AUDIT_SCAN"
fi
case " $* " in
  *" ls-files -z "*"*.md "*) kind=scan ;;
  *" diff --name-only --no-renames HEAD "*) kind=diff ;;
  *" ls-files -o --exclude-standard "*) kind=others ;;
  *" ls-files -co --exclude-standard "*) kind=initial ;;
  *) exec "$REAL_GIT" "$@" ;;
esac
[[ $kind == ${LIST_TARGET:-scan} ]] || exec "$REAL_GIT" "$@"
echo "$kind" >>"$LIST_TRACE"
case "$LIST_MODE" in
  empty) exit 0 ;;
  failed) exit 73 ;;
  partial) printf 'README.md\0'; exit 73 ;;
  truncated) printf 'README.md\0gavel/missing.md'; exit 0 ;;
  real) exec "$REAL_GIT" "$@" ;;
  warn) "$REAL_GIT" "$@" >/dev/null || exit $?; printf 'README.md\0' ;;
  warning|error|fatal) echo "$LIST_MODE: incomplete listing" >&2; exit 0 ;;
esac
echo "warning: incomplete listing" >&2
`

// withEnv returns base with each KEY=value of extra set, replacing any
// earlier value of the key.
func withEnv(base []string, extra ...string) []string {
	env := slices.DeleteFunc(slices.Clone(base), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.ContainsFunc(extra, func(e string) bool { return strings.HasPrefix(e, key+"=") })
	})
	return append(env, extra...)
}

// scanEnv is the scan fixtures' environment, with no Git location variables
// from the host and the extra variables set.
func scanEnv(extra ...string) []string {
	env := slices.DeleteFunc(fixtureEnv(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains(gitLocation, key) || key == "CODEX_SANDBOX"
	})
	return withEnv(env, extra...)
}

// listStub returns the variables that put listGit first on PATH, faking
// the target listing in mode, and the file that traces each faked listing.
func listStub(t *testing.T, target, mode string) ([]string, string) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin, trace := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	writeFiles(t, bin, map[string]string{"git": listGit, "calls": ""})
	writeFiles(t, filepath.Dir(trace), map[string]string{"calls": ""})
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	return []string{"LIST_TRACE=" + trace, "LIST_MODE=" + mode, "LIST_TARGET=" + target, "REAL_GIT=" + real,
		"PATH=" + bin + ":" + os.Getenv("PATH")}, trace
}

// scanRun runs gavel build in dir with env and args, with no input.
func scanRun(dir string, env []string, args ...string) (string, string, int) {
	var stdout, stderr bytes.Buffer
	b := fixtureBuilder(dir, env, &stdout, &stderr)
	b.stdin = strings.NewReader("")
	code := b.main("v1.0.0", append([]string{"v1.0.0"}, args...))
	return stdout.String(), stderr.String(), code
}

// scanRepo commits files in a new repository and returns its folder.
func scanRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, mergeFiles(map[string]string{"README.md": "# Clean\n"}, files))
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "maintenance.auto=false", "-c", "gc.auto=0", "commit", "-qm", "fixture")
	return dir
}

// lockDir takes every permission from dir until the test ends, and skips the
// test when the user can still list it.
func lockDir(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0o700); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.ReadDir(dir); err == nil {
		t.Skip("the folder stays readable; rerun as an ordinary user")
	} else if !os.IsPermission(err) {
		t.Fatal(err)
	}
}

// scanSwift answers the two package reads a Swift build makes before its
// Markdown checks: a valid manifest and no executable products.
const scanSwift = "#!/bin/sh\ncase \"$*\" in --version) echo 'Swift version 6.0.3' ;; *describe*) echo '{\"products\":[],\"targets\":[]}' ;; esac\nexit 0\n"

// A failed, partial or warned listing of governed Markdown stops the build,
// --markdown, prep and its dry run of each stack before any write, with no
// clean line; an empty listing passes the shared checks.
func TestMarkdownListing(t *testing.T) {
	t.Parallel()
	runs := map[string][]string{"build": nil, "markdown": {"--markdown"}, "prep": {"prep", "v1.2.3", "update AC3"},
		"dry": {"prep", "-n", "v1.2.3", "update AC3"}}
	// The manifest names the stack; DOC has none and takes no --markdown.
	stacks := map[string]map[string]string{"doc": {}, "go": {"go.mod": "module example.com/widget\n\ngo 1.24\n"},
		"rust":  {"Cargo.toml": "[package]\nname = \"widget\"\nversion = \"1.0.0\"\n\n[lib]\npath = \"src/lib.rs\"\n", "src/lib.rs": ""},
		"swift": {"Package.swift": swiftManifest}}
	files := map[string]string{"CHANGELOG.md": relChangelog, "plan.md": planHead, "gavel/ac3-guide.md": "plan\n"}
	for _, mode := range []string{"failed", "partial", "warn"} {
		for name, args := range runs {
			for stack, manifest := range stacks {
				if stack == "doc" && name == "markdown" {
					continue
				}
				t.Run(mode+"/"+name+"/"+stack, func(t *testing.T) {
					t.Parallel()
					dir := scanRepo(t, mergeFiles(files, manifest))
					writeFiles(t, dir, map[string]string{"gavel/omitted.md": "Missed AC7\n"})
					stub, trace := listStub(t, "scan", mode)
					env := scanEnv(stub...)
					if stack == "swift" {
						// A Swift build reads the package with swift before the scan.
						bin := t.TempDir()
						writeFiles(t, bin, map[string]string{"swift": scanSwift})
						if err := os.Chmod(filepath.Join(bin, "swift"), 0o755); err != nil {
							t.Fatal(err)
						}
						path, _ := strings.CutPrefix(env[slices.IndexFunc(env, func(e string) bool { return strings.HasPrefix(e, "PATH=") })], "PATH=")
						env = withEnv(env, "PATH="+bin+":"+path)
					}
					before := treeState(t, dir)
					out, errOut, code := scanRun(dir, env, args...)
					all := out + errOut
					if readText(trace) == "" {
						t.Fatalf("the build did not list Markdown:\n%s", all)
					}
					if code == 0 || !strings.Contains(errOut, listFailure) || strings.Contains(out, scanClean) ||
						strings.Contains(all, "reading Markdown failed") || strings.Contains(readText(filepath.Join(dir, "CHANGELOG.md")), "| 1.2.3 |") ||
						strings.Contains(all, "Run below to release") || treeState(t, dir) != before {
						t.Fatalf("an incomplete listing did not stop %s cleanly: exit %d:\n%s", name, code, all)
					}
				})
			}
		}
	}
	t.Run("empty/shared checks", func(t *testing.T) {
		t.Parallel()
		dir := scanRepo(t, files)
		stub, trace := listStub(t, "scan", "empty")
		var stdout, stderr bytes.Buffer
		b := fixtureBuilder(dir, scanEnv(stub...), &stdout, &stderr)
		if err := b.markdownChecks(); err != nil || readText(trace) == "" || !strings.Contains(stdout.String(), scanClean) {
			t.Fatalf("%v:\n%s%s", err, &stdout, &stderr)
		}
	})
	t.Run("unreadable folder outside Git", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can list a locked folder")
		}
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"README.md": "# Clean\n", "locked/a.md": "x\n"})
		lockDir(t, filepath.Join(dir, "locked"))
		out, errOut, code := scanRun(dir, scanEnv("GIT_CEILING_DIRECTORIES="+filepath.Dir(dir)))
		if code == 0 || !strings.Contains(errOut, "locked") || !strings.Contains(errOut, listFailure) || strings.Contains(out, scanClean) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("selection", func(t *testing.T) {
		t.Parallel()
		dir := scanRepo(t, map[string]string{"plan.md": planHead + "See AC7\n"})
		writeFiles(t, dir, map[string]string{"gavel/a guide.md": "See AT2\n", "gavel/ignored.md": "See AT2\n", ".git/info/exclude": "gavel/ignored.md\n"})
		out, errOut, _ := scanRun(dir, scanEnv())
		if !strings.Contains(out, "plan.md:") || !strings.Contains(out, "bare identifier AC7") ||
			!strings.Contains(out, scanFinding("gavel/a guide.md", 1, "AT2")) || strings.Contains(out, "ignored.md") {
			t.Fatalf("%s%s", out, errOut)
		}
	})
}

// A governed folder the scan cannot list fails it, whether Git lists the
// file or not, unless Git ignores the folder; an unrelated or excluded
// folder, or a link, does not; a file it cannot read fails it.
func TestMarkdownPermissions(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root can list a locked folder")
	}
	for _, kind := range []string{"untracked", "ignored", "tracked under ignored parent"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			dir := scanRepo(t, nil)
			const path = "gavel/sub/a.md"
			locked := filepath.Join(dir, "gavel/sub")
			writeFiles(t, dir, map[string]string{path: "See AC7\n"})
			tracked := kind == "tracked under ignored parent"
			if tracked {
				git(t, dir, "add", "-A")
				git(t, dir, "commit", "-qm", "sub")
			}
			if kind != "untracked" {
				writeFiles(t, dir, map[string]string{".git/info/exclude": "/gavel/sub/\n"})
			}
			lockDir(t, locked)
			out, errOut, code := scanRun(dir, scanEnv())
			if kind == "ignored" {
				if code != 0 || !strings.Contains(out, scanClean) {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
				return
			}
			if code == 0 || !strings.Contains(errOut, listFailure) || !strings.Contains(errOut, "gavel/sub") || strings.Contains(out, scanClean) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			if err := os.Chmod(locked, 0o700); err != nil {
				t.Fatal(err)
			}
			if out, errOut, code := scanRun(dir, scanEnv()); code == 0 || !strings.Contains(out, scanFinding(path, 1, "AC7")) {
				t.Fatalf("unlocked: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
	t.Run("unrelated and excluded", func(t *testing.T) {
		t.Parallel()
		dir := scanRepo(t, nil)
		for _, name := range []string{"other", "gavel/testdata", "gavel/sub/testdata"} {
			writeFiles(t, dir, map[string]string{name + "/file.md": "AC7\n"})
			lockDir(t, filepath.Join(dir, name))
		}
		if err := os.Symlink("../other/file.md", filepath.Join(dir, "gavel/link.md")); err != nil {
			t.Fatal(err)
		}
		if out, errOut, code := scanRun(dir, scanEnv()); code != 0 || !strings.Contains(out, scanClean) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("reading", func(t *testing.T) {
		t.Parallel()
		dir := scanRepo(t, nil)
		file := filepath.Join(dir, "README.md")
		if err := os.Chmod(file, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := os.ReadFile(file); err == nil {
			t.Skip("the file stays readable; rerun as an ordinary user")
		}
		if out, errOut, code := scanRun(dir, scanEnv()); code == 0 || !strings.Contains(errOut, "reading Markdown failed") || strings.Contains(errOut, listFailure) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// The scan lists governed Markdown with one Git call. A warning, error or
// fatal line, or an unterminated last path, fails it with Git's line, and
// it changes nothing. Names with spaces and newlines and links to them are
// read; a mixed-case Testdata folder is scanned, whatever the pathspec
// variables say.
func TestMarkdownGitDiagnostics(t *testing.T) {
	t.Parallel()
	dir := scanRepo(t, nil)
	const name = "gavel/sub/a guide\nmore.md"
	writeFiles(t, dir, map[string]string{name: "AC7\n"})
	if err := os.Symlink("absent", filepath.Join(dir, "gavel/dangling.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("sub/a guide\nmore.md", filepath.Join(dir, "gavel/link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "README.md")); err != nil {
		t.Fatal(err)
	}
	before := treeState(t, dir)
	for _, mode := range []string{"warning", "error", "fatal", "truncated", "real"} {
		audit := filepath.Join(t.TempDir(), "commands")
		stub, trace := listStub(t, "scan", mode)
		out, errOut, code := scanRun(dir, scanEnv(append(stub, "AUDIT_SCAN="+audit)...))
		if commands := readText(audit); commands != "ls-files\n" {
			t.Fatalf("%s: want one Git listing, got %q", mode, commands)
		}
		if code == 0 || strings.Contains(out, scanClean) || readText(trace) != "scan\n" || treeState(t, dir) != before {
			t.Fatalf("%s: exit %d:\n%s%s", mode, code, out, errOut)
		}
		if mode == "real" {
			if !strings.Contains(out, scanFinding(strings.ReplaceAll(name, "\n", "\n    "), 1, "AC7")) || !strings.Contains(out, scanFinding("gavel/link.md", 1, "AC7")) {
				t.Fatalf("%s%s", out, errOut)
			}
		} else if !strings.Contains(errOut, listFailure) || mode != "truncated" && !strings.Contains(errOut, mode+": incomplete listing") {
			t.Fatalf("%s: %s%s", mode, out, errOut)
		}
	}
	// Only a folder named exactly "testdata" is exempt.
	const mixed = "gavel/Testdata/a.md"
	writeFiles(t, dir, map[string]string{mixed: "AC7\n"})
	for _, key := range []string{"GIT_LITERAL_PATHSPECS", "GIT_ICASE_PATHSPECS"} {
		if out, errOut, code := scanRun(dir, scanEnv(key+"=1")); code == 0 || !strings.Contains(out, scanFinding(mixed, 1, "AC7")) {
			t.Fatalf("%s: exit %d:\n%s%s", key, code, out, errOut)
		}
	}
}

// Git's trace output, on standard error or in a file, neither fails the scan
// nor hides a real warning, and the scan changes nothing.
func TestMarkdownGitTrace(t *testing.T) {
	t.Parallel()
	dir := scanRepo(t, nil)
	before := treeState(t, dir)
	for _, key := range []string{"GIT_TRACE", "GIT_TRACE2"} {
		for _, dest := range []string{"1", "3", "file"} {
			t.Run(key+"/"+dest, func(t *testing.T) {
				log := filepath.Join(t.TempDir(), "git.trace")
				target := dest
				if dest == "file" {
					target = log
				}
				stub, trace := listStub(t, "scan", "real")
				for _, mode := range []string{"real", "warning", "warn"} {
					writeFiles(t, filepath.Dir(log), map[string]string{"git.trace": ""})
					env := scanEnv(append(stub, key+"="+target, "GIT_TRACE2_BRIEF=1", "LIST_MODE="+mode)...)
					var out, errOut string
					var code int
					if dest == "3" {
						// The build runs in a child test binary that holds the
						// trace file open as descriptor 3, as a shell's exec 3>> does.
						out, errOut, code = childBuild(t, dir, env, log)
					} else {
						out, errOut, code = scanRun(dir, env)
					}
					pass := mode == "real"
					if (code == 0) != pass || strings.Contains(out, scanClean) != pass || treeState(t, dir) != before {
						t.Fatalf("%s: exit %d:\n%s%s", mode, code, out, errOut)
					}
					if !pass && (!strings.Contains(errOut, listFailure) || !strings.Contains(errOut, "warning: incomplete listing")) {
						t.Fatalf("%s: %s%s", mode, out, errOut)
					}
					if mode != "warning" && (strings.Contains(readText(log), "ls-files -z") != (dest != "1") ||
						strings.Contains(errOut, "ls-files -z") != (dest == "1")) {
						t.Fatalf("%s: wrong trace destination:\n%s\n%s", mode, readText(log), errOut)
					}
				}
				// The passing run lists twice: the bare identifier scan and the
				// AC fill check; each failing run stops at its first listing.
				if calls := readText(trace); calls != "scan\nscan\nscan\nscan\n" {
					t.Fatalf("listings %q", calls)
				}
			})
		}
	}
}

// childBuild runs the build of dir in a child test binary with env and, when
// path is set, the file at path open, for appending, as its descriptor 3.
func childBuild(t *testing.T, dir string, env []string, path string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestGoBuildChild$")
	cmd.Env = append(env, "GAVEL_GO_BUILD_CHILD_DIR="+dir)
	if path != "" {
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		cmd.ExtraFiles = []*os.File{file}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if _, exited := err.(*exec.ExitError); err != nil && !exited {
		t.Fatal(err)
	}
	return stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()
}

// A Rust or Swift --markdown build refuses a change to a file that is not
// Markdown, before any check, and runs the Markdown checks on a Markdown-only
// change.
func TestMarkdownStacks(t *testing.T) {
	t.Parallel()
	for stack, manifest := range map[string]map[string]string{
		"rust":  {"Cargo.toml": "[package]\nname = \"widget\"\nversion = \"1.0.0\"\n\n[lib]\npath = \"src/lib.rs\"\n", "src/lib.rs": ""},
		"swift": {"Package.swift": swiftManifest},
	} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			dir := scanRepo(t, mergeFiles(map[string]string{"plan.md": planHead}, manifest))
			writeFiles(t, dir, map[string]string{"notes.md": "# Notes\n"})
			out, errOut, code := scanRun(dir, scanEnv(), "--markdown")
			if code != 0 || !strings.Contains(out, scanClean) || !strings.Contains(out, planPass) {
				t.Fatalf("Markdown-only change: exit %d:\n%s%s", code, out, errOut)
			}
			for name := range manifest {
				writeFiles(t, dir, map[string]string{name: manifest[name] + "\n"})
				out, errOut, code = scanRun(dir, scanEnv(), "--markdown")
				want := "build: --markdown covers Markdown-only changes; " + name + " changed; run ./build.sh"
				if code != 1 || !strings.Contains(errOut, want) || strings.Contains(out, scanHeader) {
					t.Fatalf("%s changed: exit %d:\n%s%s", name, code, out, errOut)
				}
				writeFiles(t, dir, map[string]string{name: manifest[name]})
			}
		})
	}
}

// --markdown stops when a change list is incomplete or cannot be read, with
// Git's diagnostic; a Git line-ending warning is not such a failure.
func TestMarkdownChangeLists(t *testing.T) {
	t.Parallel()
	fixture := func(t *testing.T) string {
		return scanRepo(t, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.24\n"})
	}
	for _, target := range []string{"diff", "others", "initial"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			dir := fixture(t)
			if target == "initial" {
				git(t, dir, "checkout", "-q", "--orphan", "fresh")
			}
			writeFiles(t, dir, map[string]string{"README.md": "# Clean\nChanged\n"})
			stub, trace := listStub(t, target, "warning")
			before := treeState(t, dir)
			out, errOut, code := scanRun(dir, scanEnv(stub...), "-m")
			if code == 0 || !strings.Contains(errOut, "warning: incomplete listing") || !strings.Contains(errOut, "could not list the changed files") ||
				strings.Contains(out, scanClean) || readText(trace) != target+"\n" || treeState(t, dir) != before {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
	t.Run("unreadable excludes", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can read a locked folder")
		}
		dir := fixture(t)
		locked := t.TempDir()
		writeFiles(t, locked, map[string]string{"excludes": "*.tmp\n"})
		git(t, dir, "config", "core.excludesFile", filepath.Join(locked, "excludes"))
		lockDir(t, locked)
		out, errOut, code := scanRun(dir, scanEnv(), "--markdown")
		if code == 0 || !strings.Contains(errOut, "excludes") || !strings.Contains(errOut, "check Git diagnostics") || strings.Contains(errOut, "run ./build.sh") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		// The full build skips the Go steps with no Go file, and the scan fails.
		if out, errOut, code := scanRun(dir, scanEnv("PATH="+toolOnly(t, "git"))); code == 0 || !strings.Contains(errOut, listFailure) {
			t.Fatalf("full build: exit %d:\n%s%s", code, out, errOut)
		}
	})
	for _, tracked := range []bool{true, false} {
		t.Run(fmt.Sprint("locked tracked=", tracked), func(t *testing.T) {
			t.Parallel()
			if os.Geteuid() == 0 {
				t.Skip("root can list a locked folder")
			}
			dir := fixture(t)
			file := filepath.Join(dir, "pkg", "source.go")
			writeFiles(t, dir, map[string]string{"pkg/source.go": "package pkg\n"})
			want := "could not list the changed files"
			if tracked {
				git(t, dir, "add", "-A")
				git(t, dir, "commit", "-qm", "pkg")
				writeFiles(t, dir, map[string]string{".git/info/exclude": "/pkg/\n"})
				if out, errOut, code := scanRun(dir, scanEnv(), "-m"); code != 0 {
					t.Fatalf("clean: exit %d:\n%s%s", code, out, errOut)
				}
				if err := os.WriteFile(file, []byte("package pkg\n// changed\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				want = "pkg/source.go changed"
			}
			lockDir(t, filepath.Dir(file))
			out, errOut, code := scanRun(dir, scanEnv(), "--markdown")
			if code == 0 || !strings.Contains(errOut, want) || strings.Contains(out, scanClean) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			if tracked {
				// An incomplete diff fails even when the file name would.
				stub, _ := listStub(t, "diff", "warning")
				if out, errOut, code := scanRun(dir, scanEnv(stub...), "-m"); code == 0 || !strings.Contains(errOut, "could not list the changed files") {
					t.Fatalf("incomplete diff: exit %d:\n%s%s", code, out, errOut)
				}
			}
		})
	}
	for _, eol := range []string{"lf", "crlf"} {
		t.Run(eol, func(t *testing.T) {
			t.Parallel()
			dir := fixture(t)
			git(t, dir, "config", "core.safecrlf", "warn")
			writeFiles(t, dir, map[string]string{".git/info/attributes": "*.md text eol=" + eol + "\n"})
			data := "Changed\n"
			if eol == "lf" {
				data = "Changed\r\n"
			}
			writeFiles(t, dir, map[string]string{"README.md": data})
			diff := exec.Command("git", "diff", "--name-only", "--no-renames", "HEAD", "--")
			diff.Dir, diff.Env = dir, append(scanEnv(), "LC_ALL=C")
			if plain, _ := diff.CombinedOutput(); !strings.Contains(string(plain), "warning:") || !strings.Contains(string(plain), "CRLF") {
				t.Fatalf("no Git line-ending warning: %s", plain)
			}
			before := treeState(t, dir)
			out, errOut, code := scanRun(dir, scanEnv(), "--markdown")
			if code != 0 || strings.Contains(out+errOut, "warning:") || !strings.Contains(out, scanClean) || treeState(t, dir) != before {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			stub, _ := listStub(t, "diff", "warning")
			if out, errOut, code := scanRun(dir, scanEnv(stub...), "-m"); code == 0 || !strings.Contains(errOut, "could not list the changed files") {
				t.Fatalf("other warning: exit %d:\n%s%s", code, out, errOut)
			}
			writeFiles(t, dir, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.24\n// changed\n"})
			if out, errOut, code := scanRun(dir, scanEnv(), "-m"); code == 0 || !strings.Contains(errOut, "covers Markdown-only changes") {
				t.Fatalf("code change: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// The test naming lint reads tracked and untracked Go test files, and skips
// ignored ones.
func TestMarkdownGoDiscovery(t *testing.T) {
	t.Parallel()
	bad := "func Test_" + "AC7() {}\n"
	dir := scanRepo(t, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.27.0\n", "pkg/first_test.go": bad})
	writeFiles(t, dir, map[string]string{".git/info/exclude": "pkg/ignored_test.go\n", "pkg/second_test.go": bad, "pkg/ignored_test.go": bad})
	var stdout, stderr bytes.Buffer
	b := fixtureBuilder(dir, scanEnv(), &stdout, &stderr)
	b.stack = "go"
	err := b.markdownChecks()
	out := stdout.String()
	if err == nil || err.Error() != "test naming violations found (see above)" || !strings.Contains(out, "pkg/first_test.go:1:") ||
		!strings.Contains(out, "pkg/second_test.go:1:") || strings.Contains(out, "ignored_test.go") {
		t.Fatalf("%v:\n%s%s", err, out, &stderr)
	}
}

// The scan flags bare identifiers only in governed Markdown outside the
// places it allows, in Git and outside it: untracked files count, ignored
// files, links, test data and other Markdown do not. A child pointer at the
// top of AGENTS.md allows them nowhere; a quote of it lower down does not.
func TestBareIDScanPlaces(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"README.md": "# Widget\n\nUse `Package AC70+AC71` to release.\nUse `Package AC<N>+AC<M>` instead.\nACs, FAT32, " + "_" + "AT1, and AC1x hold none.\n" +
			"The player decodes AC3 audio.\n",
		"history.md":               "# History\n\nShipped in AT3.\n<!-- Historical: AC12 shipped this -->\n",
		"gavel/notes.md":           "See AC4.\n",
		"arch.md":                  "See AT6.\n",
		"docs/guide.md":            "# Guide\n\nSupports IE11.\n",
		"index.md":                 "Published under AT7.\n",
		"life/prompt-cards.md":     "Copy video, AC3 audio at 640k.\n",
		"gavel/ac-template.md":     "**AT1** [Automated]\n\nSee IE2.\n",
		"gavel/ac81-example.md":    "# AC81 Example\n",
		"plan.md":                  "# Plan\n\n- IE5: Explore a scan; see AC3 and IE9.\nNext: IE5.\n",
		"CHANGELOG.md":             relChangelog + "| 1.0.0 | AC12 shipped |\n",
		"internal/x/testdata/g.md": "AC1 fixture\n",
		"tests/fixtures/f.md":      "AC2 fixture\n",
	}
	shared := []string{scanFinding("README.md", 3, "AC70"), scanFinding("README.md", 3, "AC71"), scanFinding("history.md", 3, "AT3"),
		scanFinding("README.md", 6, "AC3"), scanFinding("gavel/notes.md", 1, "AC4"), scanFinding("arch.md", 1, "AT6"),
		scanFinding("gavel/ac-template.md", 3, "IE2"), scanFinding("plan.md", 3, "AC3")}
	untracked := []string{scanFinding("gavel/draft.md", 1, "AT9")}
	child := []string{scanFinding("CHANGELOG.md", 6, "AC12"), scanFinding("gavel/ac81-example.md", 1, "AC81"),
		scanFinding("gavel/ac-template.md", 1, "AT1"), scanFinding("plan.md", 3, "IE5"), scanFinding("plan.md", 3, "IE9"),
		scanFinding("plan.md", 4, "IE5"), scanFinding("history.md", 4, "AC12")}
	scan := func(label, dir, places string, want ...[]string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		b := fixtureBuilder(dir, scanEnv("GIT_CEILING_DIRECTORIES="+filepath.Dir(dir)), &stdout, &stderr)
		err := b.bareIDCheck()
		var got []string
		for line := range strings.SplitSeq(stdout.String(), "\n") {
			if strings.Contains(line, ": bare identifier ") {
				got = append(got, line)
			}
		}
		all := slices.Concat(want...)
		slices.Sort(all)
		slices.Sort(got)
		if !slices.Equal(got, all) {
			t.Fatalf("%s findings:\n%s\nwant:\n%s", label, strings.Join(got, "\n"), strings.Join(all, "\n"))
		}
		if err == nil || err.Error()+"\n" != fmt.Sprintf("bare identifier scan found %d issue(s)%s", len(all), places) ||
			!strings.HasPrefix(stdout.String(), scanHeader+"\n") {
			t.Fatalf("%s: the scan did not fail with its header and count line: %v\n%s", label, err, &stdout)
		}
	}
	repo := t.TempDir()
	writeFiles(t, repo, mergeFiles(files, map[string]string{".gitignore": "gavel/ignored.md\n", "gavel/ignored.md": "AT8 ignored\n"}))
	git(t, repo, "init", "-q")
	git(t, repo, "add", "-A")
	writeFiles(t, repo, map[string]string{"gavel/draft.md": "AT9 note\n"})
	// A link counts by its own path, so the scan skips it.
	if err := os.Symlink("README.md", filepath.Join(repo, "readme-link.md")); err != nil {
		t.Fatal(err)
	}
	scan("Git repository", repo, scanPlaces, shared, untracked)
	pointer, err := os.ReadFile("../../canon/child/AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, repo, map[string]string{"AGENTS.md": string(pointer)})
	scan("child repository", repo, scanChildPlaces, shared, untracked, child)
	quote := "# AGENTS.md\n\nA parent repository.\n\nEach child's AGENTS.md says:\n\n" + strings.TrimPrefix(string(pointer), "# AGENTS.md\n\n")
	writeFiles(t, repo, map[string]string{"AGENTS.md": quote})
	scan("parent quoting the child pointer", repo, scanPlaces, shared, untracked)
	plain := t.TempDir()
	writeFiles(t, plain, files)
	scan("folder outside Git", plain, scanPlaces, shared)
	if err := os.Remove(filepath.Join(repo, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, repo, map[string]string{
		"README.md":            "# Widget\n\nUse `Package AC<N>+AC<M>` instead.\nACs, FAT32, " + "_" + "AT1, and AC1x hold none.\n",
		"history.md":           "# History\n\n<!-- Historical: AC12 shipped this -->\n",
		"gavel/ac-template.md": "**AT1** [Automated]\n",
		"gavel/notes.md":       "See the note.\n",
		"arch.md":              "# Architecture\n",
		"plan.md":              "# Plan\n\n- IE5: Explore a scan after IE9.\nNext: IE5.\n",
		"gavel/draft.md":       "A note\n",
	})
	var stdout bytes.Buffer
	b := fixtureBuilder(repo, scanEnv(), &stdout, &bytes.Buffer{})
	if err := b.bareIDCheck(); err != nil || stdout.String() != scanHeader+"\n"+scanClean+"\n" {
		t.Fatalf("clean scan: %v\n%s", err, &stdout)
	}
}

// fillFinding is the fill check's finding for line n of rel.
func fillFinding(rel string, n, column int, first, last string) string {
	return fmt.Sprintf("%s:%d: not filled at 90; this line should start at column %d with %s and end with %s; refill the block from here",
		rel, n, column, first, last)
}

// TestFillScan is AT1 to AT4: the fill scan refills each block at 90
// characters and names the first line that differs, with its column and
// words, and leaves code, headings, tables, quotes and labels alone.
func TestFillScan(t *testing.T) {
	t.Parallel()
	w := func(c string, n int) string { return strings.Repeat(c, n) }
	long := w("word ", 20) + "end"
	url := "https://example.com/" + w("u", 75)
	finding := func(n, column int, first, last string) []string {
		return []string{fillFinding("gavel/ac1-x.md", n, column, first, last)}
	}
	for _, tc := range []struct {
		name, text string
		plan       bool
		want       []string
	}{
		// AT1: two words fill 90 characters; one more breaks the line.
		{"prose at 90", w("a", 45) + " " + w("b", 44), false, nil},
		{"prose at 91", w("a", 45) + " " + w("b", 45), false, finding(1, 1, w("a", 45), w("a", 45))},
		{"multibyte at 90", w("é", 45) + " " + w("é", 44), false, nil},
		{"multibyte at 91", w("é", 45) + " " + w("é", 45), false, finding(1, 1, w("é", 45), w("é", 45))},
		// AT2: a word too long for a fresh line stands alone.
		{"long word", "- " + w("x", 95) + "\n  next", false, nil},
		{"long word with its label", "- IE1: " + w("x", 95) + "\n  next", true, nil},
		{"long pointer", "- IE1: x\n  → gavel/ac1-" + w("p", 100) + ".md", true, nil},
		{"item that is a long pointer", "- IE1: → gavel/ac1-" + w("p", 100) + ".md", true, nil},
		{"label without plan.md", "- IE1: " + w("x", 95), false, finding(1, 3, "IE1:", "IE1:")},
		{"URL then a word", url + " today", false, finding(1, 1, url, url)},
		{"exempt lines", "Short.\n| " + long + " |\nShort.\n> " + long + "\nShort.\n# " + long + "\nShort.\n```\n" + long +
			"\n```\n- Item.\n  | " + long + " |\n- Item.\n  > " + long + "\n- Item.\n  # " + long + "\n- Item.\n  ```\n  " + long +
			"\n  ```\n- Item.\nRisks:\n- Item.\n", false, nil},
		// AT3: the refill moves a word up and the next line's word with it.
		{"one pass", w("p", 85) + "\na " + w("q", 87) + "\nxx", false, finding(1, 1, w("p", 85), "a")},
		{"one pass refilled", w("p", 85) + " a\n" + w("q", 87) + " xx", false, nil},
		{"next word would make 91", w("a", 43) + " " + w("b", 44) + "\ncc", false, nil},
		{"arrow in an AC", w("x", 88) + " →\nnext", false, nil},
		{"arrow in plan.md", w("x", 88) + " →\nnext", true, finding(1, 1, w("x", 88), w("x", 88))},
		// AT4: each later line starts at the item's text or the paragraph's indent.
		{"item indent", "- " + w("p", 85) + "\n more", false, finding(2, 3, "more", "more")},
		{"nested item indent", "- a\n  - " + w("p", 85) + "\n   more", false, finding(3, 5, "more", "more")},
		{"nested markers", "- - 1. " + w("p", 82) + "\n       more", false, nil},
		{"paragraph indent", "  " + w("p", 85) + "\n more", false, finding(2, 3, "more", "more")},
		{"broken code span", "x " + w("p", 84) + " `a\nb`", false, finding(1, 1, "x", w("p", 84))},
		{"whole code span", "x " + w("p", 84) + "\n`a b`", false, nil},
	} {
		if got := fillScan("gavel/ac1-x.md", lines([]byte(tc.text)), 0, tc.plan); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestACFillCheck is AT5: the DOC build, a code build and its --markdown run
// fail on an AC line that passes 90 characters, in a child and in a
// repository that is not one, and leave gavel/ac-template.md alone.
func TestACFillCheck(t *testing.T) {
	t.Parallel()
	child, err := os.ReadFile("../../canon/child/AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	a45 := strings.Repeat("a", 45)
	text := "# Example\n\n" + a45 + " " + strings.Repeat("b", 45) + "\n"
	finding := "\n==> Check AC line fill\n    " + fillFinding("gavel/ac1-x.md", 3, 1, a45, a45) + "\n"
	for _, tc := range []struct {
		name  string
		files map[string]string
		pass  bool
	}{
		{"AC", map[string]string{"gavel/ac1-x.md": text}, false},
		{"child AC", map[string]string{"AGENTS.md": string(child), "gavel/ac1-x.md": text}, false},
		{"template", map[string]string{"gavel/ac-template.md": text}, true},
	} {
		for _, mode := range []string{"doc", "code", "markdown"} {
			t.Run(tc.name+" "+mode, func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				git(t, dir, "init", "-q")
				var args []string
				if mode != "doc" {
					writeFiles(t, dir, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.24\n"})
					git(t, dir, "add", "go.mod")
					git(t, dir, "commit", "-qm", "module")
				}
				if mode == "markdown" {
					args = []string{"--markdown"}
				}
				writeFiles(t, dir, tc.files)
				out, errOut, code := scanRun(dir, scanEnv("GIT_CEILING_DIRECTORIES="+filepath.Dir(dir)), args...)
				all := out + errOut
				switch {
				case tc.pass && (code != 0 || !strings.Contains(out, "\n==> Check AC line fill\n    No AC; nothing to check.\n")):
					t.Errorf("exit %d, want a pass:\n%s", code, all)
				case !tc.pass && (code == 0 || !strings.Contains(out, finding) || !strings.Contains(all, "AC fill check found 1 issue(s)")):
					t.Errorf("exit %d, want the finding:\n%s", code, all)
				}
			})
		}
	}
}

// numberedPlan is a plan.md head whose Highest IE number used is highest.
func numberedPlan(highest int) string {
	return fmt.Sprintf("# widget Plan\n\n## Ideas To Explore\n\nIdeas captured for future reference.\n\nHighest IE number used: %d\n\n### Deferred\n\n### Open\n\n", highest)
}

// Go prep and its dry run stop on a scan or plan.md finding, change nothing
// and print no release command; Markdown outside the governed paths is not
// a finding.
func TestGoPrepStopsOnFinding(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, bad, good, want, count, pass string }{
		{"bare identifier", numberedPlan(1) + "- IE1: Shipped in AC12.\n", numberedPlan(1) + "- IE1: Shipped.\n", scanFinding("plan.md", 13, "AC12"),
			"bare identifier scan found 1 issue(s)" + scanPlaces, scanClean},
		{"plan.md finding", numberedPlan(1) + "- IE2: Two.\n", numberedPlan(2) + "- IE2: Two.\n",
			"    plan.md:13: IE2 is above Highest IE number used: 1; raise that line to the highest IE number", "plan.md check found 1 issue(s)\n", "    " + planPass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoFix(t, goModFile)
			writeFiles(t, f.dir, map[string]string{"plan.md": tc.bad, "life/prompt-cards.md": "Copy video, AC3 audio at 640k.\n"})
			f.commitAll(t)
			before := f.state(t)
			for _, args := range [][]string{{"-n", "v1.0.0", "Fix docs"}, {"v1.0.0", "Fix docs"}} {
				out, errOut, code := f.prep(t, nil, args...)
				if code != 1 || !strings.Contains(out, tc.want+"\n") || !strings.Contains(errOut, tc.count) ||
					strings.Contains(out+errOut, "Run below to release:") || strings.Contains(out+errOut, "./build.sh v1.0.0") {
					t.Fatalf("%v did not stop on the finding: exit %d:\n%s%s", args, code, out, errOut)
				}
				if f.state(t) != before {
					t.Fatalf("%v changed the repository", args)
				}
			}
			writeFiles(t, f.dir, map[string]string{"plan.md": tc.good})
			if out, errOut, code := f.prep(t, nil, "-n", "v1.0.0", "Fix docs"); code != 0 || !strings.Contains(out, tc.pass+"\n") {
				t.Fatalf("the dry run failed on a conforming plan.md: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestStarterCheck refuses a starter's blank left in a root starter file, in
// the DOC build, a code project's --markdown run, prep and its dry run. Each
// names the file, the line and the blank, and prep writes nothing. A blank in
// backticks or in a fenced block is text about the blank, and passes.
func TestStarterCheck(t *testing.T) {
	t.Parallel()
	const finding = "    plan.md:1: starter placeholder <repository name>; replace it with this project's own text\n"
	const failed = "starter placeholder check found 1 issue(s)\n"
	const passed = "    No starter placeholder found.\n"
	for _, tc := range []struct {
		name, title string
		fails       bool
	}{
		{"reworded", "# Roadmap for <repository name>", true},
		{"unclosed backtick", "# Roadmap for `<repository name>", true},
		{"filled", "# Roadmap for widget", false},
		{"backticks", "# Roadmap\n\nFill `<repository name>` and ``<stack or platform>`` first.", false},
		{"fenced", "# Roadmap\n\n```text\n# <repository name> Plan\n```", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			plan := strings.Replace(planHead, "# Plan", tc.title, 1)
			check := func(entry, out, errOut string, code int) {
				t.Helper()
				if tc.fails && (code != 1 || !strings.Contains(out, finding) || !strings.Contains(errOut, failed)) ||
					!tc.fails && (code != 0 || !strings.Contains(out, passed)) {
					t.Errorf("%s: exit %d:\n%s%s", entry, code, out, errOut)
				}
			}
			dir := scanRepo(t, map[string]string{"plan.md": plan})
			out, errOut, code := scanRun(dir, scanEnv("GIT_CEILING_DIRECTORIES="+filepath.Dir(dir)))
			check("DOC build", out, errOut, code)
			dir = scanRepo(t, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.24\n"})
			writeFiles(t, dir, map[string]string{"plan.md": plan})
			out, errOut, code = scanRun(dir, scanEnv("GIT_CEILING_DIRECTORIES="+filepath.Dir(dir)), "--markdown")
			check("--markdown", out, errOut, code)
			f := newPrepFix(t, false)
			writeFiles(t, f.dir, map[string]string{"plan.md": plan})
			f.commitAll(t)
			before := f.state(t)
			for _, args := range [][]string{{"-n", "v1.0.0", "ship"}, {"v1.0.0", "ship"}} {
				out, errOut, code := f.prep(t, nil, args...)
				check("prep "+args[0], out, errOut, code)
				if tc.fails && f.state(t) != before {
					t.Errorf("prep %s wrote", args[0])
				}
			}
		})
	}
}

// TestStarterScan reads code spans as Markdown does: a span may run over the
// lines of a paragraph but not past a heading or a blank line, an escaped
// backtick opens none, and the text on the two sides of a span does not join.
func TestStarterScan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, text, want string }{
		{"span over two lines", "Fill `the\n<repository name> blank` first.\n", ""},
		{"escaped backticks", "Fill \\`<repository name>\\` first.\n", "f.md:1: starter placeholder <repository name>;"},
		{"two backslashes", "Fill \\\\`<repository name>` first.\n", ""},
		{"no span across list items", "- one ` a\n- <repository name> ` b\n", "f.md:2: starter placeholder <repository name>;"},
		{"text beside a span", "# <repository `x`name>\n", ""},
		{"later line", "# Title\n\nText\nmore <stack or platform> here\n", "f.md:4: starter placeholder <stack or platform>;"},
		{"no span past a heading", "# Roadmap `for <repository name>\nnext ` line\n", "f.md:1: starter placeholder <repository name>;"},
		{"no span past a blank line", "a ` b\n\n<repository name> ` c\n", "f.md:3: starter placeholder <repository name>;"},
		{"line after a long span", "x `a\nb` <repository name>\n", "f.md:2: starter placeholder <repository name>;"},
	} {
		findings := starterScan("f.md", []byte(tc.text))
		if tc.want == "" && len(findings) != 0 || tc.want != "" && (len(findings) != 1 || !strings.HasPrefix(findings[0], tc.want)) {
			t.Errorf("%s: findings %q", tc.name, findings)
		}
	}
}

// TestStarterBlanks reads each starter file and checks that the build refuses
// every blank in it, so a new blank in a starter needs its line in the check.
func TestStarterBlanks(t *testing.T) {
	t.Parallel()
	blank := regexp.MustCompile(`<[a-z][a-z ]*>`)
	found := 0
	for _, folder := range []string{"../../canon/starters", "../../canon/doc/starters"} {
		entries, err := os.ReadDir(folder)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			data, err := os.ReadFile(filepath.Join(folder, name))
			if err != nil {
				t.Fatal(err)
			}
			findings := starterScan(name, data)
			for n, line := range lines(data) {
				for _, token := range blank.FindAllString(line, -1) {
					found++
					want := fmt.Sprintf("%s:%d: starter placeholder %s;", name, n+1, token)
					refused := slices.ContainsFunc(findings, func(finding string) bool { return strings.HasPrefix(finding, want) })
					if !slices.Contains(starterFiles, name) || !refused {
						t.Errorf("%s/%s:%d: the check misses %s", folder, name, n+1, token)
					}
				}
			}
		}
	}
	if found == 0 {
		t.Fatal("no blank found in the starters")
	}
}

// The plan.md check: line width, the ideas layout, IE numbering and its
// committed line, in Git and outside it.
func TestPlanCheck(t *testing.T) {
	t.Parallel()
	head := numberedPlan(1)
	line := "## Ideas To Explore\n\nHighest IE number used: 1\n\n"
	const items = "- IE1: One.\n\n- IE2: Two.\n"
	const ideas, tail = "# widget Plan\n\n## Ideas To Explore\n\n", "### Deferred\n\n### Open\n\n"
	one, two := "Highest IE number used: 1\n\n", "Highest IE number used: 2\n\n"
	committed := numberedPlan(3) + items
	// prose puts a line of text above the ideas section, where any line may stand.
	prose := func(text string) string { return strings.Replace(head, "## Ideas", text+"\n\n## Ideas", 1) }
	badStart := func(line int, heading string) string {
		return fmt.Sprintf(`plan.md:%d: line under %s does not start an IE item; start it with "- IE<N>: " or indent it to continue the item above`, line, heading)
	}
	// A line of these with one more word or a space passes 90 characters.
	o80, a45, e45 := strings.Repeat("o", 80), strings.Repeat("a", 45), strings.Repeat("é", 45)
	starter, err := os.ReadFile("../../canon/starters/plan.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, plan, committed, want string }{
		// A project fills the starter's title; the starter placeholder check refuses the blank.
		{"starter", strings.Replace(string(starter), "<repository name>", "widget", 1), "", ""},
		// internal/gavel's TestActivePlanMove migrates a Govna plan to this text.
		{"migrated example", "# widget Plan\n\n## Ideas To Explore\n\nHighest IE number used: 8\n\n### Deferred\n\n- IE3: Export the list of skipped files.\n\n### Open\n\n- IE8: Show skipped files in the import report.\n", "", ""},
		{"conforming", head + "- IE1: " + o80 + "\n  Two.\n", "", ""},
		{"single token", head + "- IE1: " + strings.Repeat("t", 130) + "\n", "", ""},
		{"pointer only", head + "- IE1: x\n  → gavel/ac1-" + strings.Repeat("p", 110) + ".md\n", "", ""},
		{"fenced line", head + "```\n" + strings.Repeat("f ", 55) + "f\n```\n", "", ""},
		{"nested fence", head + "````\n```\n" + strings.Repeat("n ", 55) + "n\n````\n", "", ""},
		{"multibyte at 90", prose(strings.Repeat("é", 45) + " " + strings.Repeat("é", 44)), "", ""},
		{"prose at 90", prose(a45 + " " + strings.Repeat("b", 44)), "", ""},
		{"one blank line", numberedPlan(2) + "- IE1: One.\n\n- IE2: Two.\n", "", ""},
		{"line and no item", numberedPlan(0), "", ""},
		{"fenced items", numberedPlan(0) + "```\n- IE1: One.\n- IE1: Two.\nHighest IE number used: 9\n```\n", "", ""},
		{"91 characters", prose(a45 + " " + strings.Repeat("b", 45)), "", fillFinding("plan.md", 3, 1, a45, a45)},
		{"multibyte 91", prose(e45 + " " + e45), "", fillFinding("plan.md", 3, 1, e45, e45)},
		{"item without a colon", head + "- IE1 One.\n", "", badStart(13, "### Open")},
		{"item with another marker", numberedPlan(1) + "- IE1: One.\n\n* IE2: Two.\n", "", badStart(15, "### Open")},
		{"unnumbered item", strings.Replace(head, "### Deferred\n\n", "### Deferred\n\n- One idea.\n\n", 1), "", badStart(11, "### Deferred")},
		{"line after a blank line", head + "- IE1: One.\n\nMore.\n", "", badStart(15, "### Open")},
		{"loose item", "# widget Plan\n\n" + line + "- IE1: x\n\n### Deferred\n\n### Open\n", "", "plan.md:"},
		{"missing open", "# widget Plan\n\n" + line + "### Deferred\n", "", "plan.md:"},
		{"open first", "# widget Plan\n\n" + line + "### Open\n\n### Deferred\n", "", "plan.md:"},
		{"split pointer", head + "- IE1: x →\n  gavel/ac1-a.md\n", "", "plan.md:"},
		{"after nested", head + "````\n```\n````\n" + strings.Repeat("a ", 55) + "b\n", "", "plan.md:"},
		{"direction", head + "## Product Direction\n\nx\n", "", "plan.md:"},
		{"no line", ideas + tail + "- IE1: One.\n", "",
			`plan.md:3: ## Ideas To Explore lacks a Highest IE number used line; add "Highest IE number used: <N>" above ### Deferred, with the highest IE number ever used`},
		{"two lines", ideas + one + one + tail + "- IE1: One.\n", "", "plan.md:7: second Highest IE number used line; keep one line above ### Deferred"},
		{"item above the line", ideas + one + tail + "- IE2: Two.\n", "", "plan.md:11: IE2 is above Highest IE number used: 1; raise that line to the highest IE number"},
		{"two items with one number", ideas + two + tail + "- IE2: Two.\n\n- IE2: Again.\n", "",
			"plan.md:13: IE2 repeats the number of an earlier item; number it one above the Highest IE number used line and raise that line"},
		{"no blank line", ideas + two + tail + "- IE1: " + o80 + "\n  More.\n- IE2: Two.\n", "",
			"plan.md:13: IE item follows the item above with 0 blank lines; keep exactly one blank line between adjacent IE items"},
		{"two blank lines", ideas + two + tail + "- IE1: One.\n\n\n- IE2: Two.\n", "",
			"plan.md:14: IE item follows the item above with 2 blank lines; keep exactly one blank line between adjacent IE items"},
		{"new item at the committed line", numberedPlan(3) + items + "\n- IE3: Three.\n", committed,
			"plan.md:17: IE3 is a new item, but the committed Highest IE number used is 3; number it one above the line and raise the line"},
		{"new item above a raised line", numberedPlan(4) + items + "\n- IE4: Four.\n", committed, ""},
		{"lowered line", numberedPlan(2) + items, committed, "plan.md:7: Highest IE number used dropped from 3 to 2; restore 3 or a higher number"},
		{"reworded item", numberedPlan(3) + "- IE1: One, reworded.\n\n- IE2: Two.\n", committed, ""},
		{"removed item", numberedPlan(3) + "- IE1: One.\n", committed, ""},
		{"no line at HEAD", numberedPlan(3) + items + "\n- IE3: Three.\n", ideas + tail + items, ""},
		{"outside Git", numberedPlan(3) + items + "\n- IE3: Three.\n", "-", ""},
	} {
		// Each plan runs through the DOC build and a code project's
		// --markdown build, which gavel refuses outside Git.
		for _, markdown := range []bool{false, true} {
			if markdown && tc.committed == "-" {
				continue
			}
			t.Run(fmt.Sprintf("%s markdown=%v", tc.name, markdown), func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				if tc.committed != "-" {
					git(t, dir, "init", "-q")
				}
				var args []string
				if markdown {
					writeFiles(t, dir, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.24\n"})
					git(t, dir, "add", "go.mod")
					args = []string{"--markdown"}
				}
				if tc.committed != "" && tc.committed != "-" {
					writeFiles(t, dir, map[string]string{"plan.md": tc.committed})
					git(t, dir, "add", "plan.md")
				}
				if markdown || tc.committed != "" && tc.committed != "-" {
					git(t, dir, "commit", "-qm", "plan")
				}
				writeFiles(t, dir, map[string]string{"plan.md": tc.plan})
				out, errOut, code := scanRun(dir, scanEnv("GIT_CEILING_DIRECTORIES="+filepath.Dir(dir)), args...)
				all := out + errOut
				switch {
				case strings.Contains(all, "fatal:"):
					t.Errorf("output holds a Git error:\n%s", all)
				case tc.want == "" && (code != 0 || !strings.Contains(out, planPass)):
					t.Errorf("the check failed (exit %d):\n%s", code, all)
				case tc.want == "plan.md:" && (code == 0 || !strings.Contains(out, "    plan.md:") || !strings.Contains(all, "plan.md check found")):
					t.Errorf("exit %d, want a plan.md:<line>: finding:\n%s", code, all)
				case tc.want != "" && tc.want != "plan.md:" && (code == 0 || !strings.Contains(out, "    "+tc.want+"\n") || !strings.Contains(all, "plan.md check found 1 issue(s)")):
					t.Errorf("exit %d, want only the finding %q:\n%s", code, tc.want, all)
				}
			})
		}
	}
}
