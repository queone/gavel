package buildtest

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	bareIDStepHeader    = "==> Check markdown for bare AC, AT, and IE identifiers"
	bareIDCleanLine     = "    No bare AC, AT, or IE identifiers found."
	planCheckPassLine   = "plan.md lines fit and its IE items sit under ### Deferred or ### Open."
	planCheckOneFinding = "plan.md check found 1 issue(s)"
	// The places the scan allows, named on its count line.
	bareIDPlaces      = "; identifiers belong only in CHANGELOG.md and gavel/ac<N>-<slug>.md, AC and AT also in gavel/ac-template.md, IE also in plan.md\n"
	bareIDChildPlaces = "; a child repository allows them nowhere\n"
)

// bareIDFinding formats one scan finding as the build prints it.
func bareIDFinding(path string, line int, id string) string {
	return fmt.Sprintf("    %s:%d: bare identifier %s; use plain words or a placeholder such as AC<N>", path, line, id)
}

// bareIDFindings returns the sorted finding lines in scan output.
func bareIDFindings(output string) []string {
	var findings []string
	for line := range strings.SplitSeq(output, "\n") {
		if strings.HasPrefix(line, "    ") && strings.Contains(line, ": bare identifier ") {
			findings = append(findings, line)
		}
	}
	slices.Sort(findings)
	return findings
}

// Distinguish the governed paths from the whole-tree change lists. Other
// calls, including Go test discovery, must reach the real Git executable.
const markdownListGit = `#!/usr/bin/env bash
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

const listFailure = "bare identifier scan: listing Markdown files failed"

func stubMarkdownList(t *testing.T, target, mode string, tools map[string]string) string {
	t.Helper()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(t.TempDir(), "calls")
	setVar(t, "LIST_TRACE", trace)
	setVar(t, "LIST_MODE", mode)
	setVar(t, "LIST_TARGET", target)
	setVar(t, "REAL_GIT", gitPath)
	tools["git"] = markdownListGit
	setVar(t, "PATH", fakeBinDir(t, tools)+":"+getVar(t, "PATH"))
	return trace
}

func TestMarkdownListing(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		check := []string{"--markdown"}
		if stack == "doc" {
			check = nil
		}
		cases := map[string][]string{
			"build": nil,
			"prep":  {"prep", "v1.2.3", "update AC3"},
			"dry":   {"prep", "-n", "v1.2.3", "update AC3"},
		}
		if stack != "doc" {
			cases["markdown"] = check
		}
		for _, mode := range []string{"failed", "partial", "warn", "empty"} {
			for name, args := range cases {
				t.Run(mode+"/"+name, func(t *testing.T) {
					t.Parallel()
					dir := prepProject(t, stack)
					writeBuildFixture(t, filepath.Join(dir, "README.md"), []byte("# Clean\n"), 0o644)
					writeBuildFixture(t, filepath.Join(dir, "gavel/ac3-guide.md"), []byte("plan\n"), 0o644)
					if mode != "empty" {
						appendFixtureLine(t, filepath.Join(dir, "gavel/omitted.md"), "Missed AC7")
					}
					tools := map[string]string{}
					if stack == "go" {
						setVar(t, "FAKE_GOPATH", t.TempDir())
						setVar(t, "FAKE_TRACE", filepath.Join(t.TempDir(), "go.trace"))
						tools["go"] = fakeGoScript
						if name == "build" {
							// The build toolchain fixture reports widget v1.2.3.
							main := filepath.Join(dir, "cmd/widget/main.go")
							writeBuildFixture(t, main, []byte(strings.Replace(string(mustRead(t, main)), "1.0.0", "1.2.3", 1)), 0o644)
						}
					}
					trace := stubMarkdownList(t, "scan", mode, tools)
					before := pathSnapshot(t, dir, ".git")
					out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
					// Successful prep can run additional scans during its builds.
					if len(mustRead(t, trace)) == 0 {
						t.Fatal("did not list Markdown", out)
					}
					if mode == "empty" {
						if err != nil || !strings.Contains(out, bareIDCleanLine) {
							t.Fatal(err, out)
						}
						return
					}
					if err == nil || !strings.Contains(out, listFailure) || strings.Contains(out, bareIDCleanLine) ||
						strings.Contains(out, "reading Markdown failed") || strings.Contains(out, "| 1.2.3 | update AC3 |") ||
						strings.Contains(out, "Run below to release") || before != pathSnapshot(t, dir, ".git") {
						t.Fatalf("incomplete listing did not stop %s cleanly: %v\n%s", name, err, out)
					}
				})
			}
		}
		const scan = "source ./build.sh; _color_init; _bare_id_check"
		t.Run("outside Git", func(t *testing.T) {
			if prepInGavel(stack) {
				t.Skip(docScanMoved)
			}
			dir := t.TempDir()
			writeBuildFixture(t, filepath.Join(dir, "build.sh"), master, 0o755)
			writeBuildFixture(t, filepath.Join(dir, "gavel/a guide.md"), []byte("See AC7\n"), 0o644)
			if out, err := run(t, dir, "", "-c", scan); err == nil || !strings.Contains(out, bareIDFinding("gavel/a guide.md", 1, "AC7")) {
				t.Fatal(err, out)
			}
		})
		t.Run("unreadable directory outside Git", func(t *testing.T) {
			if os.Geteuid() == 0 {
				t.Skip("root can list a locked directory")
			}
			dir := prepProject(t, stack)
			// Hide the fixture repository so the scan uses find.
			setVar(t, "GIT_DIR", filepath.Join(t.TempDir(), "absent"))
			locked := filepath.Join(dir, "locked")
			if err := os.Mkdir(locked, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(locked, 0o700); err != nil {
					t.Error(err)
				}
			})
			if stack == "swift" {
				// The Swift build requires a worktree for source discovery before
				// the scan, and the master has no Bash scan.
				t.Skip(docScanMoved)
			}
			out, err := run(t, dir, "", "./build.sh")
			if err == nil || !strings.Contains(out, "locked") || !strings.Contains(out, listFailure) || strings.Contains(out, bareIDCleanLine) {
				t.Fatal(err, out)
			}
		})
		t.Run("selection", func(t *testing.T) {
			dir := prepProject(t, stack)
			appendFixtureLine(t, filepath.Join(dir, "plan.md"), "See AC7")
			for _, name := range []string{"a guide.md", "ignored.md"} {
				writeBuildFixture(t, filepath.Join(dir, "gavel", name), []byte("See AT2\n"), 0o644)
			}
			appendFixtureLine(t, filepath.Join(dir, ".git/info/exclude"), "gavel/ignored.md")
			out := docRun(t, dir, false, check...)
			if !strings.Contains(out, "plan.md:") || !strings.Contains(out, "bare identifier AC7") ||
				!strings.Contains(out, bareIDFinding("gavel/a guide.md", 1, "AT2")) || strings.Contains(out, "ignored.md") {
				t.Fatal(out)
			}
		})
	})
}

const scanMarkdown = "source ./build.sh; _color_init; _bare_id_check"

func scanFixture(t *testing.T, master []byte) string {
	t.Helper()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), master, 0o755)
	writeBuildFixture(t, filepath.Join(dir, "README.md"), []byte("# Clean\n"), 0o644)
	gitCommitAll(t, dir)
	return dir
}

// denyListing verifies that the running user cannot bypass the mode bits.
func denyListing(t *testing.T, dir string) {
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
		t.Skip("directory remains readable, rerun unprivileged for the release gate")
	} else if !os.IsPermission(err) {
		t.Fatal(err)
	}
}

// docScanMoved names why a case that calls the Bash scan skips DOC and Swift.
const docScanMoved = "the DOC and Swift masters have no Bash scan; gavel runs it, see internal/build/markdown_test.go"

func TestMarkdownPermissions(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		if prepInGavel(stack) {
			t.Skip(docScanMoved)
		}
		for _, kind := range []string{"untracked", "ignored", "tracked under ignored parent"} {
			t.Run(kind, func(t *testing.T) {
				dir := scanFixture(t, master)
				const path = "gavel/sub/a.md"
				locked := filepath.Join(dir, "gavel/sub")
				writeBuildFixture(t, filepath.Join(dir, path), []byte("See AC7\n"), 0o644)
				tracked := kind == "tracked under ignored parent"
				if tracked {
					gitCommitAll(t, dir)
				}
				if kind != "untracked" {
					appendFixtureLine(t, filepath.Join(dir, ".git/info/exclude"), "/gavel/sub/")
				}
				denyListing(t, locked)
				list := gitFixtureOutput(t, dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.md")
				if strings.Contains(string(list), path+"\x00") != tracked {
					t.Fatalf("unexpected Git listing %q", list)
				}
				out, err := run(t, dir, "", "-c", scanMarkdown)
				if kind == "ignored" {
					if err != nil || !strings.Contains(out, bareIDCleanLine) {
						t.Fatal(err, out)
					}
					return
				}
				if err == nil || !strings.Contains(out, listFailure) || !strings.Contains(out, "gavel/sub") || strings.Contains(out, bareIDCleanLine) {
					t.Fatal(err, out)
				}
				if err := os.Chmod(locked, 0o700); err != nil {
					t.Fatal(err)
				}
				if out, err := run(t, dir, "", "-c", scanMarkdown); err == nil || !strings.Contains(out, bareIDFinding(path, 1, "AC7")) {
					t.Fatal(err, out)
				}
			})
		}
		t.Run("unrelated and excluded", func(t *testing.T) {
			dir := scanFixture(t, master)
			for _, name := range []string{"other", "gavel/testdata", "gavel/sub/testdata"} {
				locked := filepath.Join(dir, name)
				writeBuildFixture(t, filepath.Join(locked, "file.md"), []byte("AC7\n"), 0o644)
				denyListing(t, locked)
			}
			link := filepath.Join(dir, "gavel/link.md")
			if err := os.Symlink("../other/file.md", link); err != nil {
				t.Fatal(err)
			}
			if out, err := run(t, dir, "", "-c", scanMarkdown); err != nil || !strings.Contains(out, bareIDCleanLine) {
				t.Fatal(err, out)
			}
		})
		t.Run("reading", func(t *testing.T) {
			dir := scanFixture(t, master)
			file := filepath.Join(dir, "README.md")
			if err := os.Chmod(file, 0); err != nil {
				t.Fatal(err)
			}
			if _, err := os.ReadFile(file); err == nil {
				t.Skip("file remains readable, rerun unprivileged for the release gate")
			}
			if out, err := run(t, dir, "", "-c", scanMarkdown); err == nil || !strings.Contains(out, "reading Markdown failed") || strings.Contains(out, listFailure) {
				t.Fatal(err, out)
			}
		})
	})
}

func TestMarkdownGitDiagnostics(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		if prepInGavel(stack) {
			t.Skip(docScanMoved)
		}
		dir := scanFixture(t, master)
		const name = "gavel/sub/a guide\nmore.md"
		writeBuildFixture(t, filepath.Join(dir, name), []byte("AC7\n"), 0o644)
		if err := os.Symlink("absent", filepath.Join(dir, "gavel/dangling.md")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("sub/a guide\nmore.md", filepath.Join(dir, "gavel/link.md")); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, "README.md")); err != nil {
			t.Fatal(err)
		}
		before := pathSnapshot(t, dir)
		for _, mode := range []string{"warning", "error", "fatal", "truncated", "real"} {
			t.Run(mode, func(t *testing.T) {
				audit := filepath.Join(t.TempDir(), "commands")
				setVar(t, "AUDIT_SCAN", audit)
				trace := stubMarkdownList(t, "scan", mode, map[string]string{"find": "#!/bin/sh\necho find >>\"$AUDIT_SCAN\"\nexit 1\n"})
				out, err := run(t, dir, "", "-c", scanMarkdown)
				if commands := string(mustRead(t, audit)); commands != "ls-files\n" {
					t.Fatalf("expected only one Git listing, got %q", commands)
				}
				if err == nil || strings.Contains(out, bareIDCleanLine) || string(mustRead(t, trace)) != "scan\n" || before != pathSnapshot(t, dir) {
					t.Fatal(err, out)
				}
				if mode == "real" {
					if !strings.Contains(out, bareIDFinding(strings.ReplaceAll(name, "\n", "\n    "), 1, "AC7")) || !strings.Contains(out, bareIDFinding("gavel/link.md", 1, "AC7")) {
						t.Fatal(out)
					}
				} else if !strings.Contains(out, listFailure) || mode != "truncated" && !strings.Contains(out, mode+": incomplete listing") {
					t.Fatal(out)
				}
			})
		}
		// Only a directory named exactly "testdata" is exempt.
		const mixed = "gavel/Testdata/a.md"
		writeBuildFixture(t, filepath.Join(dir, mixed), []byte("AC7\n"), 0o644)
		for _, key := range []string{"GIT_LITERAL_PATHSPECS", "GIT_ICASE_PATHSPECS"} {
			t.Run(key, func(t *testing.T) {
				setVar(t, key, "1")
				if out, err := run(t, dir, "", "-c", scanMarkdown); err == nil || !strings.Contains(out, bareIDFinding(mixed, 1, "AC7")) {
					t.Fatal(err, out)
				}
			})
		}
	})
}

func TestMarkdownGitTrace(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		if prepInGavel(stack) {
			t.Skip(docScanMoved)
		}
		dir := scanFixture(t, master)
		before := pathSnapshot(t, dir)
		for _, key := range []string{"GIT_TRACE", "GIT_TRACE2"} {
			for _, dest := range []string{"1", "3", "file"} {
				t.Run(key+"/"+dest, func(t *testing.T) {
					path := filepath.Join(t.TempDir(), "git.trace")
					target := dest
					if dest == "file" {
						target = path
					}
					setVar(t, key, target)
					setVar(t, "GIT_TRACE2_BRIEF", "1")
					trace := stubMarkdownList(t, "scan", "real", map[string]string{})
					for _, mode := range []string{"real", "warning", "warn"} {
						setVar(t, "LIST_MODE", mode)
						writeBuildFixture(t, path, nil, 0o600)
						out, err := run(t, dir, "", "-c", `exec 3>>"$1"; `+scanMarkdown, "scan", path)
						pass := mode == "real"
						if (err == nil) != pass || strings.Contains(out, bareIDCleanLine) != pass || before != pathSnapshot(t, dir) {
							t.Fatal(mode, err, out)
						}
						if !pass && (!strings.Contains(out, listFailure) || !strings.Contains(out, "warning: incomplete listing")) {
							t.Fatal(out)
						}
						log := string(mustRead(t, path))
						if mode != "warning" && (strings.Contains(log, "ls-files -z") != (dest != "1") || strings.Contains(out, "ls-files -z") != (dest == "1")) {
							t.Fatal("wrong trace destination", mode, log, out)
						}
					}
					if calls := string(mustRead(t, trace)); calls != "scan\nscan\nscan\n" {
						t.Fatal(calls)
					}
				})
			}
		}
	})
}

func TestMarkdownChangeLists(t *testing.T) {
	t.Parallel()
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		if stack == "doc" {
			return
		}
		for _, target := range []string{"diff", "others", "initial"} {
			t.Run(target, func(t *testing.T) {
				dir := scanFixture(t, master)
				if target == "initial" {
					gitFixture(t, dir, "checkout", "--orphan", "fresh")
					gitFixture(t, dir, "rm", "--cached", "build.sh")
					appendFixtureLine(t, filepath.Join(dir, ".git/info/exclude"), "build.sh")
				}
				appendFixtureLine(t, filepath.Join(dir, "README.md"), "Changed")
				trace := stubMarkdownList(t, target, "warning", map[string]string{})
				before := pathSnapshot(t, dir)
				out, err := run(t, dir, "", "./build.sh", "-m")
				if err == nil || !strings.Contains(out, "warning: incomplete listing") || !strings.Contains(out, "could not list the changed files") ||
					strings.Contains(out, bareIDCleanLine) || string(mustRead(t, trace)) != target+"\n" || before != pathSnapshot(t, dir) {
					t.Fatal(err, out)
				}
			})
		}
		t.Run("unreadable excludes", func(t *testing.T) {
			dir := scanFixture(t, master)
			locked := t.TempDir()
			excludes := filepath.Join(locked, "excludes")
			writeBuildFixture(t, excludes, []byte("*.tmp\n"), 0o644)
			gitFixture(t, dir, "config", "core.excludesFile", excludes)
			denyListing(t, locked)
			out, err := run(t, dir, "", "./build.sh", "--markdown")
			if err == nil || !strings.Contains(out, "excludes") || !strings.Contains(out, "check Git diagnostics") || strings.Contains(out, "run ./build.sh") {
				t.Fatal(err, out)
			}
			if out, err := run(t, dir, "", "./build.sh"); err == nil || !strings.Contains(out, listFailure) {
				t.Fatal(err, out)
			}
		})
		for _, tracked := range []bool{true, false} {
			t.Run(fmt.Sprintf("locked tracked=%v", tracked), func(t *testing.T) {
				dir := scanFixture(t, master)
				locked := filepath.Join(dir, "pkg")
				file := filepath.Join(locked, "source.go")
				writeBuildFixture(t, file, []byte("package pkg\n"), 0o644)
				want := "could not list the changed files"
				if tracked {
					gitCommitAll(t, dir)
					appendFixtureLine(t, filepath.Join(dir, ".git/info/exclude"), "/pkg/")
					if out, err := run(t, dir, "", "./build.sh", "-m"); err != nil {
						t.Fatal(err, out)
					}
					appendFixtureLine(t, file, "// changed")
					want = "pkg/source.go changed"
				}
				denyListing(t, locked)
				out, err := run(t, dir, "", "./build.sh", "--markdown")
				if err == nil || !strings.Contains(out, want) || strings.Contains(out, bareIDCleanLine) {
					t.Fatal(err, out)
				}
				if tracked {
					// Force an incomplete diff so the filename rule cannot mask a dropped warning.
					stubMarkdownList(t, "diff", "warning", map[string]string{})
					if out, err := run(t, dir, "", "./build.sh", "-m"); err == nil || !strings.Contains(out, "could not list the changed files") {
						t.Fatal(err, out)
					}
				}
			})
		}
		for _, eol := range []string{"lf", "crlf"} {
			t.Run(eol, func(t *testing.T) {
				dir := scanFixture(t, master)
				gitFixture(t, dir, "config", "core.safecrlf", "warn")
				appendFixtureLine(t, filepath.Join(dir, ".git/info/attributes"), "*.md text eol="+eol)
				data := "Changed\n"
				if eol == "lf" {
					data = "Changed\r\n"
				}
				writeBuildFixture(t, filepath.Join(dir, "README.md"), []byte(data), 0o644)
				setVar(t, "LC_ALL", "C")
				plain := gitFixtureOutput(t, dir, "diff", "--name-only", "--no-renames", "HEAD", "--")
				if !strings.Contains(string(plain), "warning:") || !strings.Contains(string(plain), "CRLF") {
					t.Fatalf("missing Git line-ending warning: %s", plain)
				}
				before := pathSnapshot(t, dir)
				out, err := run(t, dir, "", "./build.sh", "--markdown")
				if err != nil || strings.Contains(out, "warning:") || !strings.Contains(out, bareIDCleanLine) || before != pathSnapshot(t, dir) {
					t.Fatal(err, out)
				}
				t.Run("other warning", func(t *testing.T) {
					stubMarkdownList(t, "diff", "warning", map[string]string{})
					if out, err := run(t, dir, "", "./build.sh", "-m"); err == nil || !strings.Contains(out, "could not list the changed files") {
						t.Fatal(err, out)
					}
				})
				appendFixtureLine(t, filepath.Join(dir, "build.sh"), "# changed")
				if out, err := run(t, dir, "", "./build.sh", "-m"); err == nil || !strings.Contains(out, "covers Markdown-only changes") {
					t.Fatal(err, out)
				}
			})
		}
	})
}

func TestMarkdownGoDiscovery(t *testing.T) {
	t.Parallel()
	dir := scanFixture(t, masterScript(t))
	badName := []byte("func Test_" + "AC7() {}\n")
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "pkg/first_test.go"), badName, 0o644)
	gitCommitAll(t, dir)
	appendFixtureLine(t, filepath.Join(dir, ".git/info/exclude"), "pkg/ignored_test.go")
	for _, name := range []string{"second", "ignored"} {
		writeBuildFixture(t, filepath.Join(dir, "pkg/"+name+"_test.go"), badName, 0o644)
	}
	setVar(t, "FAKE_GOPATH", t.TempDir())
	setVar(t, "FAKE_TRACE", filepath.Join(t.TempDir(), "go.trace"))
	setVar(t, "PATH", fakeBinDir(t, map[string]string{"go": fakeGoScript})+":"+getVar(t, "PATH"))
	out, err := run(t, dir, "", "./build.sh")
	if err == nil || !strings.Contains(out, "pkg/first_test.go:1:") || !strings.Contains(out, "pkg/second_test.go:1:") ||
		strings.Contains(out, "ignored_test.go") || !strings.Contains(out, "test naming violations found") {
		t.Fatal(err, out)
	}
}

func TestBareIdentifierScanFindsOnlyDisallowedIdentifiers(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"README.md":                "# Widget\n\nUse `Package AC70+AC71` to release.\nUse `Package AC<N>+AC<M>` instead.\nACs, FAT32, " + "_" + "AT1, and AC1x hold none.\nThe player decodes AC3 audio.\n",
		"history.md":               "# History\n\nShipped in AT3.\n<!-- Historical: AC12 shipped this -->\n",
		"gavel/notes.md":           "See AC4.\n",
		"arch.md":                  "See AT6.\n",
		"docs/guide.md":            "# Guide\n\nSupports IE11.\n",
		"index.md":                 "Published under AT7.\n",
		"life/prompt-cards.md":     "Copy video, AC3 audio at 640k.\n",
		"gavel/ac-template.md":     "**AT1** [Automated]\n\nSee IE2.\n",
		"gavel/ac81-example.md":    "# AC81 Example\n",
		"plan.md":                  "# Plan\n\n- IE5: Explore a scan; see AC3 and IE9.\nNext: IE5.\n",
		"CHANGELOG.md":             emptyChangelog + "| 1.0.0 | AC12 shipped |\n",
		"internal/x/testdata/g.md": "AC1 fixture\n",
		"tests/fixtures/f.md":      "AC2 fixture\n",
	}
	shared := []string{
		bareIDFinding("README.md", 3, "AC70"),
		bareIDFinding("README.md", 3, "AC71"),
		bareIDFinding("history.md", 3, "AT3"),
		bareIDFinding("README.md", 6, "AC3"),
		bareIDFinding("gavel/notes.md", 1, "AC4"),
		bareIDFinding("arch.md", 1, "AT6"),
		bareIDFinding("gavel/ac-template.md", 3, "IE2"),
		bareIDFinding("plan.md", 3, "AC3"),
	}
	untracked := bareIDFinding("gavel/draft.md", 1, "AT9")
	child := []string{
		bareIDFinding("CHANGELOG.md", 6, "AC12"),
		bareIDFinding("gavel/ac81-example.md", 1, "AC81"),
		bareIDFinding("gavel/ac-template.md", 1, "AT1"),
		bareIDFinding("plan.md", 3, "IE5"),
		bareIDFinding("plan.md", 3, "IE9"),
		bareIDFinding("plan.md", 4, "IE5"),
		bareIDFinding("history.md", 4, "AC12"),
	}
	scan := func(t *testing.T, label, dir, places string, want ...[]string) {
		t.Helper()
		out, err := sourceMaster(t, dir, "", "", "_bare_id_check")
		all := slices.Concat(want...)
		slices.Sort(all)
		if got := bareIDFindings(out); !slices.Equal(got, all) {
			t.Fatalf("%s findings:\n%s\nwant:\n%s", label, strings.Join(got, "\n"), strings.Join(all, "\n"))
		}
		if err == nil || !strings.Contains(out, fmt.Sprintf("bare identifier scan found %d issue(s)%s", len(all), places)) || !strings.HasPrefix(out, bareIDStepHeader+"\n") {
			t.Fatalf("%s scan did not fail with its header and count line: err=%v\n%s", label, err, out)
		}
	}
	write := func(dir string, extra map[string]string) {
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
		for _, set := range []map[string]string{files, extra} {
			for path, body := range set {
				writeBuildFixture(t, filepath.Join(dir, filepath.FromSlash(path)), []byte(body), 0o644)
			}
		}
	}
	repo := t.TempDir()
	write(repo, map[string]string{".gitignore": "gavel/ignored.md\n", "gavel/ignored.md": "AT8 ignored\n"})
	gitFixture(t, repo, "init", "-q")
	gitFixture(t, repo, "add", "-A")
	writeBuildFixture(t, filepath.Join(repo, "gavel", "draft.md"), []byte("AT9 note\n"), 0o644)
	// A link counts by its own path, so the scan skips it.
	if err := os.Symlink("README.md", filepath.Join(repo, "readme-link.md")); err != nil {
		t.Fatal(err)
	}
	scan(t, "Git repository", repo, bareIDPlaces, shared, []string{untracked})
	writeBuildFixture(t, filepath.Join(repo, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	scan(t, "child repository", repo, bareIDChildPlaces, shared, []string{untracked}, child)
	// Only the pointer's place near the top makes a child, not a quote of it lower down.
	writeBuildFixture(t, filepath.Join(repo, "AGENTS.md"), append([]byte("# AGENTS.md\n\nA parent repository.\n\nEach child's AGENTS.md says:\n\n"), mustRead(t, canonPath("child/AGENTS.md"))[len("# AGENTS.md\n\n"):]...), 0o644)
	scan(t, "parent quoting the child pointer", repo, bareIDPlaces, shared, []string{untracked})
	if err := os.Remove(filepath.Join(repo, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	plain := t.TempDir()
	write(plain, nil)
	scan(t, "folder outside Git", plain, bareIDPlaces, shared)
	for path, body := range map[string]string{
		"README.md":            "# Widget\n\nUse `Package AC<N>+AC<M>` instead.\nACs, FAT32, " + "_" + "AT1, and AC1x hold none.\n",
		"history.md":           "# History\n\n<!-- Historical: AC12 shipped this -->\n",
		"gavel/ac-template.md": "**AT1** [Automated]\n",
		"gavel/notes.md":       "See the note.\n",
		"arch.md":              "# Architecture\n",
		"plan.md":              "# Plan\n\n- IE5: Explore a scan after IE9.\nNext: IE5.\n",
		"gavel/draft.md":       "A note\n",
	} {
		writeBuildFixture(t, filepath.Join(repo, filepath.FromSlash(path)), []byte(body), 0o644)
	}
	if out, err := sourceMaster(t, repo, "", "", "_bare_id_check"); err != nil || !strings.Contains(out, bareIDCleanLine+"\n") || len(bareIDFindings(out)) != 0 {
		t.Fatalf("clean scan: err=%v\n%s", err, out)
	}
}

// TestPrepStopsOnFindingBeforeAnyWrite checks that prep and its dry run stop
// on a scan or plan.md finding, change nothing, and print no release command.
func TestPrepStopsOnFindingBeforeAnyWrite(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, bad, good, want, count, pass string }{
		{"bare identifier", planHead(0) + "Shipped in AC12.\n", planHead(0),
			bareIDFinding("plan.md", 13, "AC12"), "bare identifier scan found 1 issue(s)" + bareIDPlaces, bareIDCleanLine},
		{"plan.md finding", planHead(1) + "- IE2: Two.\n", planHead(2) + "- IE2: Two.\n",
			"    plan.md:13: IE2 is above Highest IE number used: 1; raise that line to the highest IE number", planCheckOneFinding + "\n", planCheckPassLine},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
			writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
			writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(tc.bad), 0o644)
			// A content entry outside governed Markdown is not a finding.
			writeBuildFixture(t, filepath.Join(dir, "life", "prompt-cards.md"), []byte("Copy video, AC3 audio at 640k.\n"), 0o644)
			writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
			gitCommitAll(t, dir)
			before := gitState(t, dir)
			for _, args := range [][]string{{"prep", "-n", "v1.0.0", "Fix docs"}, {"prep", "v1.0.0", "Fix docs"}} {
				out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
				if err == nil || !strings.Contains(out, tc.want+"\n") || !strings.Contains(out, tc.count) || strings.Contains(out, "prep command:") || strings.Contains(out, "Run below to release:") {
					t.Fatalf("%v did not stop on the finding: err=%v\n%s", args, err, out)
				}
				if gitState(t, dir) != before {
					t.Fatalf("%v changed the repository", args)
				}
			}
			writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(tc.good), 0o644)
			if out, err := run(t, dir, "", "./build.sh", "prep", "-n", "v1.0.0", "Fix docs"); err != nil || !strings.Contains(out, tc.pass+"\n") {
				t.Fatalf("prep dry run did not pass on a conforming plan.md: %v:\n%s", err, out)
			}
		})
	}
}

func planHead(highest int) string {
	return fmt.Sprintf("# widget Plan\n\n## Ideas To Explore\n\nIdeas captured for future reference.\n\nHighest IE number used: %d\n\n### Deferred\n\n### Open\n\n", highest)
}

// runPlanCheck runs a full build, or a --markdown build when markdown is set,
// on a no-package repo with plan.md uncommitted over committed, if any.
func runPlanCheck(t *testing.T, markdown bool, plan, committed string) (string, int) {
	t.Helper()
	dir := writeNoPackageFixture(t, false)
	if committed != "" {
		writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(committed), 0o644)
		gitFixture(t, dir, "add", "plan.md")
		gitFixture(t, dir, "commit", "-qm", "commit plan.md")
	}
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(plan), 0o644)
	var args []string
	if markdown {
		args = []string{"--markdown"}
	}
	out, err := runNoPackageBuild(t, dir, toolchainFreePath(t, goToolchain), args...)
	return out, buildExitCode(t, err)
}

func TestPlanCheck(t *testing.T) {
	t.Parallel()
	head := planHead(1)
	line := "## Ideas To Explore\n\nHighest IE number used: 1\n\n"
	const items = "- IE1: One.\n\n- IE2: Two.\n"
	const ideas, tail = "# widget Plan\n\n## Ideas To Explore\n\n", "### Deferred\n\n### Open\n\n"
	one, two := "Highest IE number used: 1\n\n", "Highest IE number used: 2\n\n"
	committed := planHead(3) + items
	// prose puts a line of text above the ideas section, where any line may stand.
	prose := func(text string) string { return strings.Replace(head, "## Ideas", text+"\n\n## Ideas", 1) }
	badStart := func(line int, heading string) string {
		return fmt.Sprintf(`plan.md:%d: line under %s does not start an IE item; start it with "- IE<N>: " or indent it to continue the item above`, line, heading)
	}
	cases := []struct{ name, plan, committed, want string }{
		{"starter", string(mustRead(t, canonPath("starters/plan.md"))), "", ""},
		{"conforming", head + "- IE1: One.\n  Two.\n", "", ""},
		{"single token", head + "- IE1: " + strings.Repeat("t", 130) + "\n", "", ""},
		{"pointer only", head + "- IE1: x\n  → gavel/ac1-" + strings.Repeat("p", 110) + ".md\n", "", ""},
		{"fenced line", head + "```\n" + strings.Repeat("f ", 55) + "f\n```\n", "", ""},
		{"nested fence", head + "````\n```\n" + strings.Repeat("n ", 55) + "n\n````\n", "", ""},
		{"multibyte at 110", prose(strings.Repeat("é", 110)), "", ""},
		{"prose at 110", prose(strings.Repeat("a ", 54) + "ab"), "", ""},
		{"one blank line", planHead(2) + "- IE1: One.\n\n- IE2: Two.\n", "", ""},
		{"line and no item", planHead(0), "", ""},
		{"fenced items", planHead(0) + "```\n- IE1: One.\n- IE1: Two.\nHighest IE number used: 9\n```\n", "", ""},
		{"111 characters", prose(strings.Repeat("a ", 55) + "b"), "", "plan.md:"},
		{"multibyte 111", prose(strings.Repeat("é ", 55) + "é"), "", "plan.md:"},
		{"item without a colon", head + "- IE1 One.\n", "", badStart(13, "### Open")},
		{"item with another marker", planHead(1) + "- IE1: One.\n\n* IE2: Two.\n", "", badStart(15, "### Open")},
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
		{"no blank line", ideas + two + tail + "- IE1: One.\n  More.\n- IE2: Two.\n", "",
			"plan.md:13: IE item follows the item above with 0 blank lines; keep exactly one blank line between adjacent IE items"},
		{"two blank lines", ideas + two + tail + "- IE1: One.\n\n\n- IE2: Two.\n", "",
			"plan.md:14: IE item follows the item above with 2 blank lines; keep exactly one blank line between adjacent IE items"},
		{"new item at the committed line", planHead(3) + items + "\n- IE3: Three.\n", committed,
			"plan.md:17: IE3 is a new item, but the committed Highest IE number used is 3; number it one above the line and raise the line"},
		{"new item above a raised line", planHead(4) + items + "\n- IE4: Four.\n", committed, ""},
		{"lowered line", planHead(2) + items, committed, "plan.md:7: Highest IE number used dropped from 3 to 2; restore 3 or a higher number"},
		{"reworded item", planHead(3) + "- IE1: One, reworded.\n\n- IE2: Two.\n", committed, ""},
		{"removed item", planHead(3) + "- IE1: One.\n", committed, ""},
		{"no line at HEAD", planHead(3) + items + "\n- IE3: Three.\n", ideas + tail + items, ""},
	}
	for _, markdown := range []bool{false, true} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s markdown=%v", tc.name, markdown), func(t *testing.T) {
				t.Parallel()
				out, code := runPlanCheck(t, markdown, tc.plan, tc.committed)
				switch {
				case strings.Contains(out, "fatal:"):
					t.Errorf("output holds a Git error:\n%s", out)
				case tc.want == "" && (code != 0 || !strings.Contains(out, planCheckPassLine)):
					t.Errorf("plan check failed (exit %d):\n%s", code, out)
				case tc.want == "plan.md:" && (code == 0 || !strings.Contains(out, "    plan.md:") || !strings.Contains(out, "plan.md check found")):
					t.Errorf("exit %d, want a plan.md:<line>: finding:\n%s", code, out)
				case tc.want != "" && tc.want != "plan.md:" && (code == 0 || !strings.Contains(out, "    "+tc.want+"\n") || !strings.Contains(out, planCheckOneFinding)):
					t.Errorf("exit %d, want only the finding %q:\n%s", code, tc.want, out)
				}
			})
		}
	}
	t.Run("outside Git", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
		writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(3)+items+"\n- IE3: Three.\n"), 0o644)
		cmd := exec.Command(bash5, "-c", "source ./build.sh\n_color_init\n_plan_check\n")
		cmd.Dir = dir
		// The ceiling keeps Git from finding a repository above the fixture.
		cmd.Env = append(environWithout(t), "NO_COLOR=1", "TERM=dumb", "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), planCheckPassLine) || strings.Contains(string(out), "fatal:") {
			t.Errorf("plan check outside Git: %v, want a pass with no Git error:\n%s", err, out)
		}
	})
}
