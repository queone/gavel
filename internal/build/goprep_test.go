package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// goFake is the fake go of the Go prep and release tests. It logs each call
// as GOTOOLCHAIN|arguments, reads go.mod with the real go, and builds a
// utility as a script that sources FAKE_UTILITY and records the build's
// revision and state for go version -m. A build also logs its arguments,
// each in brackets, to GO_LOG.args. GO_BAD_VERSION, GO_DIRTY and
// GO_REVISION inject faults. With GO_BLOCK, a build makes that file, then
// waits for GO_BLOCK.go.
const goFake = `#!/bin/bash
printf '%s|%s\n' "${GOTOOLCHAIN:-}" "$*" >>"$GO_LOG"
case "$1" in
mod) exec "$REAL_GO" "$@" ;;
env)
  case "$2" in
  GOPATH) printf '%s\n' "$FAKE_GOPATH" ;;
  GOEXE) printf '\n' ;;
  *) exit 2 ;;
  esac ;;
build)
  if [ -n "${GO_BLOCK:-}" ]; then
    : >"$GO_BLOCK"
    while [ ! -e "$GO_BLOCK.go" ]; do sleep 0.05; done
  fi
  printf '[%s]' "$@" >>"$GO_LOG.args"
  echo >>"$GO_LOG.args"
  out='' prev='' pkg=''
  for arg in "$@"; do
    [ "$prev" != -o ] || out=$arg
    prev=$arg pkg=$arg
  done
  name=${pkg##*/}
  version=$(sed -n 's/^const programVersion = "\(.*\)"$/\1/p' "cmd/$name/main.go")
  [ -z "${GO_BAD_VERSION:-}" ] || version=9.9.9
  revision=${GO_REVISION:-$(git rev-parse HEAD)}
  modified=false
  [ -z "${GO_DIRTY:-}" ] || modified=true
  # A probe passes the utility no variable of the build, so the fake build
  # writes those that the utility reads into it.
  {
    printf '#!/bin/bash\n# vcs.revision=%s\n# vcs.modified=%s\n' "$revision" "$modified"
    for v in PATH FAKE_UTILITY GO_HANG HELP_README HELP_FAIL; do
      [ -z "${!v+x}" ] || printf 'export %s=%q\n' "$v" "${!v}"
    done
    printf 'name=%s version=%s\n. "$FAKE_UTILITY"\n' "$name" "$version"
  } >"$out"
  chmod +x "$out" ;;
version)
  [ "$2" = -m ] || exit 2
  sed -n 's/^# //p' "$3" ;;
*) exit 9 ;;
esac
`

// goUtility answers a fake utility's --version and help; HELP_FAIL names a
// utility whose help also writes to stderr. Under GO_HANG, --version writes
// its process ID to that file and hangs.
const goUtility = `case "${1:-}" in
--version)
  if [ -n "${GO_HANG:-}" ]; then echo $$ >"$GO_HANG"; exec sleep 30; fi
  printf '%s v%s\n' "$name" "$version" ;;
-h|-\?|--help)
  printf '%s\n' "$name v$version" "A $name tool" example.com/widget '' Usage "  $name [options]" '' Options '  -h, -?, --help  show this help'
  [ -z "${HELP_README:-}" ] || printf '### Usage\n\n\140\140\140text\nother\n\140\140\140\n' >"$HELP_README"
  [ "${HELP_FAIL:-}" != "$name" ] || echo oops >&2 ;;
esac
`

const goModFile = "module example.com/widget\n\ngo 1.22 // note\n"

// goMain is a utility's main.go at version.
func goMain(version string) string {
	return "package main\n\nconst programVersion = \"" + version + "\"\n\nfunc main() {}\n"
}

// goReadme is a utility's README.md whose usage block is its help.
func goReadme(name, version string) string {
	return "# " + name + "\n\n### Usage\n\n```text\n" + name + " v" + version + "\nA " + name + " tool\nexample.com/widget\n\nUsage\n  " +
		name + " [options]\n\nOptions\n  -h, -?, --help  show this help\n```\n"
}

// newGoFix is a committed Go module ready for prep with the utilities names,
// each at 0.1.0 with a README, and the fake go on PATH.
func newGoFix(t *testing.T, gomod string, names ...string) *relFix {
	t.Helper()
	f := newPrepFix(t, false)
	f.stack = "go"
	tool := t.TempDir()
	writeFiles(t, tool, map[string]string{"go": goFake, "utility.sh": goUtility})
	if err := os.Chmod(filepath.Join(tool, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"go.mod": gomod, "lib.go": "package widget\n"}
	for _, name := range names {
		files["cmd/"+name+"/main.go"] = goMain("0.1.0")
		files["cmd/"+name+"/README.md"] = goReadme(name, "0.1.0")
	}
	writeFiles(t, f.dir, files)
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	f.toolLog = filepath.Join(t.TempDir(), "go.log")
	f.env = slices.DeleteFunc(f.env, func(entry string) bool {
		return strings.HasPrefix(entry, "PATH=") || strings.HasPrefix(entry, "GOTOOLCHAIN=") || strings.HasPrefix(entry, "GOWORK=")
	})
	f.env = append(f.env, "PATH="+f.bin+":"+tool+":"+os.Getenv("PATH"), "GO_LOG="+f.toolLog, "REAL_GO="+real,
		"FAKE_GOPATH="+f.gopath(), "FAKE_UTILITY="+filepath.Join(tool, "utility.sh"))
	f.commitAll(t)
	return f
}

// gopath is the fixture's GOPATH for the fake go.
func (f *relFix) gopath() string { return filepath.Join(filepath.Dir(f.remote), "gopath") }

// goPrepared runs prep v1.0.0 "ship" and fails the test unless it passes.
func (f *relFix) goPrepared(t *testing.T) {
	t.Helper()
	if out, errOut, code := f.prep(t, nil, "v1.0.0", "ship"); code != 0 {
		t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
	}
	_ = f.calls(t)
}

// afterChecks is prep's output after its checks, which begin with the
// plan.md check and end with the bare identifier check, as in every stack.
func afterChecks(t *testing.T, out string) string {
	t.Helper()
	if !strings.HasPrefix(out, "\n==> Check plan.md layout\n") {
		t.Fatalf("the plan.md check does not come first:\n%s", out)
	}
	_, rest, ok := strings.Cut(out, markdownPassed)
	if !ok {
		t.Fatalf("no bare identifier check:\n%s", out)
	}
	return rest
}

// TestGoPrepRun prepares a release: the primary programVersion and its README
// usage line, the row, the deletion and the report, with no go command.
func TestGoPrepRun(t *testing.T) {
	t.Parallel()
	f := newGoFix(t, goModFile, "widget")
	writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
	out, errOut, code := f.prep(t, nil, "v1.0.0", "ship (AC1)")
	want := "prep: deleted " + filepath.Join(f.dir, "gavel", "ac1-one.md") + "\nprep: verified README usage line in cmd/widget/README.md\n" +
		"\nPackage complete: v1.0.0, first release because <reason>.\n\nRun below to release:\n./build.sh v1.0.0 'ship (AC1)' --tree=" + f.tree(t) + "\n"
	if code != 0 || errOut != "" || afterChecks(t, out) != want {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	if f.read(t, "cmd/widget/main.go") != goMain("1.0.0") || f.read(t, "cmd/widget/README.md") != goReadme("widget", "1.0.0") ||
		!strings.Contains(f.changelog(t), "| Unreleased | |\n| 1.0.0 | ship (AC1) |\n") || exists(filepath.Join(f.dir, "gavel", "ac1-one.md")) {
		t.Fatalf("files:\n%s", f.files(t))
	}
	if calls := f.calls(t); calls != "" {
		t.Fatalf("prep ran go:\n%s", calls)
	}
}

// TestGoPrepBumps bumps as Bash did: a lone utility, the primary with its
// secondaries skipped, none when several have no primary, and no README that
// already names the new version.
func TestGoPrepBumps(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		utils   []string
		readme  string // the widget README's usage version, when not 0.1.0
		warning string
		bumped  []string
	}{
		{"lone", []string{"tool"}, "", "", []string{"tool"}},
		{"secondary", []string{"extra", "widget"}, "",
			"primary cmd/widget/main.go bumped; 1 secondary programVersion target(s) skipped (independent versioning, each utility owns its own version per its own AC). Skipped: DIR/cmd/extra/main.go\n",
			[]string{"widget"}},
		{"no primary", []string{"one", "two"}, "",
			"multi-utility repo detected (2 programVersion targets, no primary cmd/widget/main.go): per-utility programVersion bumps skipped (each utility owns its own version per its own AC). Skipped: DIR/cmd/one/main.go, DIR/cmd/two/main.go\n",
			nil},
		{"README already new", []string{"widget"}, "1.0.0", "", []string{"widget"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoFix(t, goModFile, tc.utils...)
			if tc.readme != "" {
				writeFiles(t, f.dir, map[string]string{"cmd/widget/README.md": goReadme("widget", tc.readme)})
				f.commitAll(t)
			}
			out, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
			out = afterChecks(t, out)
			if code != 0 || errOut != "" || !strings.HasPrefix(out, strings.ReplaceAll(tc.warning, "DIR", f.dir)) ||
				strings.Contains(out, "verified README") != (tc.readme == "" && len(tc.bumped) == 1) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			for _, name := range tc.utils {
				want, readme := "0.1.0", "0.1.0"
				if slices.Contains(tc.bumped, name) {
					want, readme = "1.0.0", "1.0.0"
				}
				if name == "widget" && tc.readme != "" {
					readme = tc.readme
				}
				if f.read(t, "cmd/"+name+"/main.go") != goMain(want) || f.read(t, "cmd/"+name+"/README.md") != goReadme(name, readme) {
					t.Fatalf("%s:\n%s", name, f.files(t))
				}
			}
		})
	}
}

// TestGoPrepRefusals ends prep before any write with its text and exit
// status, and the first fault in the shared order.
func TestGoPrepRefusals(t *testing.T) {
	t.Parallel()
	// checks marks a refusal that comes after the Markdown checks.
	for _, tc := range []struct {
		name, version, stdout, stderr string
		code                          int
		checks                        bool
	}{
		{"mixed help", "v1.0.0", "", "help flags must be used by themselves\n", 2, false},
		{"invalid version", "v1.0", "", "prep: version must match strict vMAJOR.MINOR.PATCH\n", 1, false},
		{"extra line", "v1.2.3\nextra", "", "prep: version must match strict vMAJOR.MINOR.PATCH\n", 1, false},
		{"leading line", "vextra\n1.2.3", "", "prep: version must match strict vMAJOR.MINOR.PATCH\n", 1, false},
		{"trailing newline", "v1.2.3\n", "", "prep: version must match strict vMAJOR.MINOR.PATCH\n", 1, false},
		{"leading zero", "v01.2.3", "", "prep: version must match strict vMAJOR.MINOR.PATCH\n", 1, false},
		{"prerelease", "v1.2.3-rc1", "", "prep: version must match strict vMAJOR.MINOR.PATCH\n", 1, false},
		{"equal version", "v0.1.0", "", "prep: DIR/cmd/widget/README.md readmeUsage already equals requested version 0.1.0\n", 1, true},
		{"invalid programVersion", "v1.0.0", "",
			"prep: DIR/cmd/widget/main.go: declare one const programVersion as MAJOR.MINOR.PATCH with no leading zeroes, prerelease, or build metadata; found 1 declaration(s), value \"1.0\"\n", 1, true},
		{"README mismatch", "v1.0.0", "",
			"prep: cmd/widget/README.md '### Usage' text block must open with \"widget v0.1.0\" (found \"widget v0.0.9\"); paste the plain help output there and retry\n", 1, true},
		{"v2 without /v2", "v2.0.0", "",
			"prep: tag v2.0.0 requires go.mod module path example.com/widget/v2; go.mod declares example.com/widget\n" +
				"  Go rejects a v2 tag unless the module path ends in /v2\n" +
				"  to release v2.0.0: set the go.mod module line to example.com/widget/v2 and update its imports\n" +
				"  to keep example.com/widget: choose a v0 or v1 tag; go install example.com/widget/...@latest still resolves\n", 1, true},
		{"existing tag", "v1.0.0", "", "prep: tag v1.0.0 already exists\n", 1, false},
		{"tag before module", "v2.0.0", "", "prep: tag v2.0.0 already exists\n", 1, false},
		{"warning first", "v0.1.0", "primary cmd/widget/main.go bumped; 1 secondary programVersion target(s) skipped (independent versioning, each utility owns its own version per its own AC). Skipped: DIR/cmd/extra/main.go\n",
			"prep: DIR/cmd/widget/README.md readmeUsage already equals requested version 0.1.0\n", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			utils := []string{"widget"}
			if tc.name == "warning first" {
				utils = append(utils, "extra")
			}
			f := newGoFix(t, goModFile, utils...)
			args := []string{tc.version, "ship"}
			switch tc.name {
			case "mixed help":
				args = append([]string{"-h"}, args...)
			case "invalid programVersion":
				writeFiles(t, f.dir, map[string]string{"cmd/widget/main.go": goMain("1.0")})
			case "README mismatch":
				writeFiles(t, f.dir, map[string]string{"cmd/widget/README.md": goReadme("widget", "0.0.9")})
			case "existing tag", "tag before module":
				git(t, f.dir, "tag", tc.version)
			}
			before := f.state(t)
			out, errOut, code := f.prep(t, nil, args...)
			if tc.checks {
				out = afterChecks(t, out)
			}
			if code != tc.code || out != strings.ReplaceAll(tc.stdout, "DIR", f.dir) || errOut != strings.ReplaceAll(tc.stderr, "DIR", f.dir) || f.state(t) != before {
				t.Fatalf("exit %d:\n%s%q", code, out, errOut)
			}
			if tc.name == "warning first" {
				// One stream for both shows the order the reader sees.
				var both bytes.Buffer
				b := fixtureBuilder(f.dir, f.env, &both, &both)
				b.main("v1.0.0", append([]string{"v1.0.0", "prep"}, args...))
				warning, refusal := strings.Index(both.String(), "primary cmd/widget"), strings.Index(both.String(), "prep: ")
				if warning < 0 || refusal < warning {
					t.Fatalf("the warning does not come first:\n%s", &both)
				}
			}
		})
	}
}

// TestGoPrepLower checks that prep and its dry run refuse a version below the
// programVersion that prep would write, before any write, and name its
// main.go, though the README target comes first. A utility that prep skips
// refuses nothing, at 0.20.0. Each way out in the refusal works: a version
// above, or a lower programVersion with its usage line.
func TestGoPrepLower(t *testing.T) {
	t.Parallel()
	const (
		warning = "primary cmd/widget/main.go bumped; 1 secondary programVersion target(s) skipped (independent versioning, each utility owns its own version per its own AC). Skipped: DIR/cmd/extra/main.go\n"
		refusal = "prep: v0.9.0 is below programVersion 0.10.0 in cmd/widget/main.go; use a version above v0.10.0, or first lower programVersion there, and the usage line in cmd/widget/README.md, below 0.9.0\n"
	)
	set := func(t *testing.T, f *relFix, name, version string) {
		t.Helper()
		writeFiles(t, f.dir, map[string]string{"cmd/" + name + "/main.go": goMain(version), "cmd/" + name + "/README.md": goReadme(name, version)})
	}
	fixture := func(t *testing.T) *relFix {
		f := newGoFix(t, goModFile, "extra", "widget")
		set(t, f, "widget", "0.10.0")
		set(t, f, "extra", "0.20.0")
		f.commitAll(t)
		return f
	}
	passes := func(t *testing.T, f *relFix, version string) {
		t.Helper()
		if out, errOut, code := f.prep(t, nil, "v"+version, "ship"); code != 0 || errOut != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if f.read(t, "cmd/widget/main.go") != goMain(version) || f.read(t, "cmd/widget/README.md") != goReadme("widget", version) ||
			f.read(t, "cmd/extra/main.go") != goMain("0.20.0") {
			t.Fatalf("files:\n%s", f.files(t))
		}
	}
	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		f := fixture(t)
		before := f.state(t)
		for _, args := range [][]string{{"v0.9.0", "ship"}, {"-n", "v0.9.0", "ship"}} {
			out, errOut, code := f.prep(t, nil, args...)
			if code != 1 || afterChecks(t, out) != strings.ReplaceAll(warning, "DIR", f.dir) || errOut != refusal || f.state(t) != before {
				t.Fatalf("%v: exit %d:\n%s%q", args, code, out, errOut)
			}
		}
	})
	// Without a README the refusal names no usage line.
	t.Run("no README", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile, "tool")
		writeFiles(t, f.dir, map[string]string{"cmd/tool/main.go": goMain("0.10.0")})
		if err := os.Remove(filepath.Join(f.dir, "cmd/tool/README.md")); err != nil {
			t.Fatal(err)
		}
		f.commitAll(t)
		before := f.state(t)
		out, errOut, code := f.prep(t, nil, "v0.9.0", "ship")
		want := "prep: v0.9.0 is below programVersion 0.10.0 in cmd/tool/main.go; use a version above v0.10.0, or first lower programVersion there below 0.9.0\n"
		if code != 1 || afterChecks(t, out) != "" || errOut != want || f.state(t) != before {
			t.Fatalf("exit %d:\n%s%q", code, out, errOut)
		}
	})
	t.Run("a version above", func(t *testing.T) {
		t.Parallel()
		passes(t, fixture(t), "0.10.1")
	})
	t.Run("a lower declaration", func(t *testing.T) {
		t.Parallel()
		f := fixture(t)
		set(t, f, "widget", "0.8.0")
		f.commitAll(t)
		passes(t, f, "0.9.0")
	})
}

// TestGoPrepLinkedTarget refuses, before any write, a version target that is
// a symbolic link or sits under one, and leaves the file it points at alone.
func TestGoPrepLinkedTarget(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, link, target string }{
		{"main.go", "cmd/widget/main.go", "cmd/widget/main.go"},
		{"README", "cmd/widget/README.md", "cmd/widget/README.md"},
		{"folder", "cmd/widget", "cmd/widget/README.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoFix(t, goModFile, "widget")
			outside := t.TempDir()
			moved := filepath.Join(outside, filepath.Base(tc.link))
			if err := os.Rename(filepath.Join(f.dir, tc.link), moved); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, filepath.Join(f.dir, tc.link)); err != nil {
				t.Fatal(err)
			}
			f.commitAll(t)
			files := func() string {
				var all strings.Builder
				for _, name := range []string{"main.go", "README.md"} {
					data, _ := os.ReadFile(filepath.Join(f.dir, "cmd/widget", name))
					all.Write(data)
				}
				return all.String()
			}
			before, outsideBefore := f.state(t), files()
			for _, args := range [][]string{{"-n", "v1.0.0", "ship"}, {"v1.0.0", "ship"}} {
				out, errOut, code := f.prep(t, nil, args...)
				want := "prep: " + tc.target + " is a symbolic link or sits under one; use a regular file for " + tc.target + "\n"
				if code != 1 || afterChecks(t, out) != "" || errOut != want || f.state(t) != before || files() != outsideBefore {
					t.Fatalf("%v: exit %d:\n%s%q", args, code, out, errOut)
				}
			}
		})
	}
}

// TestGoPrepRootReadme bumps the usage line of a root README that shows the
// bumped utility's help, and changes no other byte of it. Only the first line
// of the first text block in the "### Usage" section is that line, and a root
// README that is a link to such text stops prep before any write.
func TestGoPrepRootReadme(t *testing.T) {
	t.Parallel()
	// The file has no final newline, a block of another kind first, and the
	// same help again under a later heading.
	const usage = "# widget\n\n### Usage\n\n```sh\n# install\ngo install example.com/widget/cmd/widget@latest\n```\n\n" +
		"```text\nwidget v0.1.0\nA widget tool\n```\n\n## Notes\n\n```text\nwidget v0.1.0\n```"
	const later = "# widget\n\n### Usage\n\nRun it.\n\n### Examples\n\n```text\nwidget v0.1.0\n```\n"
	const verified = "prep: verified README usage line in README.md\n"
	t.Run("bumped", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile, "widget")
		if filepath.Base(f.dir) == "widget" {
			t.Fatal("the folder has the utility's name")
		}
		writeFiles(t, f.dir, map[string]string{"README.md": usage})
		f.commitAll(t)
		out, errOut, code := f.prep(t, nil, "-n", "v1.0.0", "ship")
		bumps := "version bumps:\n  README.md → 1.0.0 (readmeUsage)\n  cmd/widget/README.md → 1.0.0 (readmeUsage)\n  cmd/widget/main.go → 1.0.0 (programVersion)\n"
		if code != 0 || errOut != "" || !strings.HasPrefix(afterChecks(t, out), bumps) || f.read(t, "README.md") != usage {
			t.Fatalf("dry run: exit %d:\n%s%s", code, out, errOut)
		}
		out, errOut, code = f.prep(t, nil, "v1.0.0", "ship")
		want := strings.Replace(usage, "```text\nwidget v0.1.0", "```text\nwidget v1.0.0", 1)
		if code != 0 || errOut != "" || !strings.Contains(out, verified) || f.read(t, "README.md") != want {
			t.Fatalf("exit %d:\n%s%s\nREADME.md:\n%s", code, out, errOut, f.read(t, "README.md"))
		}
	})
	t.Run("later heading", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile, "widget")
		writeFiles(t, f.dir, map[string]string{"README.md": later})
		f.commitAll(t)
		out, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
		if code != 0 || errOut != "" || strings.Contains(out, verified) || f.read(t, "README.md") != later {
			t.Fatalf("exit %d:\n%s%s\nREADME.md:\n%s", code, out, errOut, f.read(t, "README.md"))
		}
	})
	t.Run("link", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile, "widget")
		outside := filepath.Join(t.TempDir(), "README.md")
		if err := os.WriteFile(outside, []byte(usage), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(f.dir, "README.md")); err != nil {
			t.Fatal(err)
		}
		f.commitAll(t)
		before := f.state(t)
		for _, args := range [][]string{{"-n", "v1.0.0", "ship"}, {"v1.0.0", "ship"}} {
			out, errOut, code := f.prep(t, nil, args...)
			want := "prep: README.md is a symbolic link or sits under one; use a regular file for README.md\n"
			if code != 1 || afterChecks(t, out) != "" || errOut != want || f.state(t) != before || readText(outside) != usage {
				t.Fatalf("%v: exit %d:\n%s%q", args, code, out, errOut)
			}
		}
	})
}

// TestRootUsage reads the usage line of a root README: the first line of the
// first block marked text in the "### Usage" section, whatever the fence and
// the line ends, and nothing after the section's end.
func TestRootUsage(t *testing.T) {
	t.Parallel()
	const block = "```text\nwidget v0.1.0\n```\n"
	for _, tc := range []struct {
		name, data string
		found      bool
	}{
		{"plain", "### Usage\n\n" + block, true},
		{"carriage returns", "# w\r\n\r\n### Usage\r\n\r\n```text\r\nwidget v0.1.0\r\nhelp\r\n```\r\n", true},
		{"longer fence first", "### Usage\n\n````text\nwidget v0.1.0\n````\n\n" + block, true},
		{"tilde fence", "### Usage\n\n~~~text\nwidget v0.1.0\n~~~\n", true},
		{"heading in another block", "### Usage\n\n```sh\n# comment\n```\n\n" + block, true},
		{"rule after a blank line", "### Usage\n\nRun it.\n\n---\n\n" + block, true},
		{"label that only ends in text", "### Usage\n\n```~text\nwidget v9.9.9\n```\n\n" + block, true},
		{"indented heading ends it", "### Usage\n\nRun it.\n\n ## Examples\n\n" + block, false},
		{"underlined heading ends it", "### Usage\n\nRun it.\n\nExamples\n--------\n\n" + block, false},
		{"heading with equal signs ends it", "### Usage\n\nRun it.\n\nExamples\n========\n\n" + block, false},
		{"heading in a block opens none", "```md\n### Usage\n```\n\n" + block, false},
		{"another utility", "### Usage\n\n```text\ntool v0.1.0\n```\n", false},
		{"first text block has other text", "### Usage\n\n```text\nUsage: widget\n```\n\n" + block, false},
	} {
		version, offset := rootUsage([]byte(tc.data), "widget")
		if !tc.found && version != "" || tc.found && (version != "0.1.0" || offset != strings.Index(tc.data, "0.1.0")) {
			t.Errorf("%s: version %q at %d", tc.name, version, offset)
		}
	}
}

// gitObjects lists the files under .git/objects.
func (f *relFix) gitObjects(t *testing.T) []string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(filepath.Join(f.dir, ".git", "objects"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			paths = append(paths, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// TestGoPrepDryRun prints the shared dry run with Go's version bumps, and
// changes neither the work tree nor the Git objects.
func TestGoPrepDryRun(t *testing.T) {
	t.Parallel()
	f := newGoFix(t, goModFile, "widget")
	writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
	before, objects := f.state(t), f.gitObjects(t)
	out, errOut, code := f.prep(t, nil, "-n", "v1.0.0", "ship (AC1)")
	want := "version bumps:\n  cmd/widget/README.md → 1.0.0 (readmeUsage)\n  cmd/widget/main.go → 1.0.0 (programVersion)\n" +
		"changelog rows:\n  CHANGELOG.md: | 1.0.0 | ship (AC1) |\ndelete completed AC: DIR/gavel/ac1-one.md\n"
	if code != 0 || errOut != "" || afterChecks(t, out) != strings.ReplaceAll(want, "DIR", f.dir) {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	if f.state(t) != before || !slices.Equal(f.gitObjects(t), objects) {
		t.Fatal("the dry run wrote")
	}
}

// TestGoPrepGavelPin is AT3 of AC86: in gavel's own repository, prep and its
// dry run stop on a stale launcher pin with no write, and pass with a pin that
// is the version being prepared.
func TestGoPrepGavelPin(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, pin, code, want string }{
		{"stale code", "v0.1.0", "package build\n\n// more\n",
			"prep: internal/build changed since v0.1.0; move _build_pin in canon/build.sh to the shipping version and write its release index entry\n"},
		{"current pin", "v1.0.0", "package build\n\n// more\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoFix(t, "module "+Module+"\n\ngo 1.22\n", "gavel")
			writeFiles(t, f.dir, map[string]string{launcherMaster: "#!/bin/sh\n_build_pin=v0.1.0\n",
				"internal/build/b.go": "package build\n", indexPath: `{"v0.1.0": {}}` + "\n"})
			f.commitAll(t)
			git(t, f.dir, "tag", "v0.1.0")
			writeFiles(t, f.dir, map[string]string{launcherMaster: "#!/bin/sh\n_build_pin=" + tc.pin + "\n",
				"internal/build/b.go": tc.code, indexPath: `{"v0.1.0": {}, "v1.0.0": {}}` + "\n"})
			for _, args := range [][]string{{"-n", "v1.0.0", "ship"}, {"v1.0.0", "ship"}} {
				before, objects := f.state(t), f.gitObjects(t)
				var stdout, stderr bytes.Buffer
				b := fixtureBuilder(f.dir, f.env, &stdout, &stderr)
				b.stdin = strings.NewReader("")
				code := b.main("v1.0.0", append([]string{worktree, "prep"}, args...))
				if tc.want == "" {
					if code != 0 || stderr.Len() != 0 {
						t.Fatalf("%v: exit %d:\n%s%s", args, code, &stdout, &stderr)
					}
					continue
				}
				if code != 1 || stderr.String() != tc.want || f.state(t) != before || !slices.Equal(f.gitObjects(t), objects) {
					t.Fatalf("%v: exit %d:\n%s%s", args, code, &stdout, &stderr)
				}
			}
		})
	}
}

// TestGoPrepRestore fails prep after its first write. The restore command it
// prints brings back every planned file, an unstaged edit included.
func TestGoPrepRestore(t *testing.T) {
	t.Parallel()
	f := newGoFix(t, goModFile, "widget")
	writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n", "cmd/widget/main.go": goMain("0.1.0") + "// local edit\n"})
	before := f.files(t)
	mark := filepath.Join(t.TempDir(), "made")
	hook := f.hook(t, "case \"$*\" in write-tree) [ -e \""+mark+"\" ] || { : >\""+mark+"\"; : >\""+f.dir+"/stray\"; } ;; esac\n")
	out, errOut, code := f.prep(t, []string{"FAKE_AFTER=" + hook}, "v1.0.0", "ship (AC1)")
	if code != 1 || !strings.Contains(errOut, "prep: resulting paths differ from the planned transformations\n") ||
		!strings.Contains(errOut, " --worktree -- 'CHANGELOG.md' 'cmd/widget/README.md' 'cmd/widget/main.go' 'gavel/ac1-one.md'\n") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	f.restore(t, errOut)
	if err := os.Remove(filepath.Join(f.dir, "stray")); err != nil {
		t.Fatal(err)
	}
	if f.files(t) != before {
		t.Fatalf("the restore command did not bring back the planned files:\n%s", f.files(t))
	}
}

// goPreview is the end of the Go release preview.
func goPreview(push string) string {
	return "\n- validate every utility declaration\n- compile each utility once from clean committed HEAD\n" +
		"- validate version, help and provenance for every compiled utility\n- atomically install every validated utility\n" +
		"- git tag v1.0.0\n- git push origin v1.0.0\n- git " + push + "\nReview"
}

// TestGoRelease releases with a lightweight tag after it compiles each
// utility once with the release flags, under the go.mod pin, and installs it
// into GOPATH/bin. The branch push is git push origin with an upstream and
// git push -u origin HEAD without one, alike in the preview, the run and the
// recovery text.
func TestGoRelease(t *testing.T) {
	t.Parallel()
	for _, upstream := range []bool{true, false} {
		for _, fail := range []string{"", "tag", "branch"} {
			push := "push -u origin HEAD"
			if upstream {
				push = "push origin HEAD"
			}
			t.Run(push+"/"+fail, func(t *testing.T) {
				t.Parallel()
				f := newGoFix(t, goModFile, "extra", "widget")
				if upstream {
					git(t, f.dir, "push", "-qu", "origin", "HEAD")
				}
				f.goPrepared(t)
				var extra []string
				switch fail {
				case "tag":
					extra = []string{"FAKE_BEFORE=" + f.hook(t, "case \"$*\" in \"push origin v1.0.0\") exit 1 ;; esac\n")}
				case "branch":
					extra = []string{"FAKE_BEFORE=" + f.hook(t, "case \"$*\" in \""+push+"\") exit 1 ;; esac\n")}
				}
				out, errOut, code := f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
				if !strings.Contains(out, "and verify the committed tree"+goPreview(push)) {
					t.Fatalf("preview:\n%s", out)
				}
				switch fail {
				case "tag":
					if code != 1 || !strings.Contains(errOut, "\nrecovery: tag v1.0.0 exists locally but was not pushed\n"+
						"  to retry push: git push origin v1.0.0 && git "+push+"\n  to remove tag: git tag -d v1.0.0\n") {
						t.Fatalf("exit %d:\n%s%s", code, out, errOut)
					}
					return
				case "branch":
					if code != 1 || !strings.Contains(out, "running: git "+push+"\n") ||
						!strings.HasSuffix(errOut, "\nrecovery: tag v1.0.0 was pushed but the branch push failed\n  to retry: git "+push+"\n") {
						t.Fatalf("exit %d:\n%s%s", code, out, errOut)
					}
					return
				}
				head := f.git(t, "rev-parse", "HEAD")
				bin := filepath.Join(f.gopath(), "bin")
				if code != 0 || !strings.Contains(out, "    installed: 2 utilities to "+bin+"\n") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
				if kind := f.git(t, "cat-file", "-t", "refs/tags/v1.0.0"); kind != "commit" {
					t.Fatalf("tag is a %s", kind)
				}
				if refs := f.remoteRefs(t); !strings.Contains(refs, head+" commit\trefs/heads/main\n") || !strings.Contains(refs, head+" commit\trefs/tags/v1.0.0\n") {
					t.Fatalf("remote:\n%s", refs)
				}
				calls := f.calls(t)
				for _, name := range []string{"extra", "widget"} {
					args, err := os.ReadFile(f.toolLog + ".args")
					build := regexp.MustCompile(`(?m)^\[build\]\[-mod=readonly\]\[-buildvcs=true\]\[-o\]\[[^]]*/` + name + `\]\[-ldflags\]\[-s -w\]\[\./cmd/` + name + `\]$`)
					if err != nil || len(build.FindAll(args, -1)) != 1 || strings.Count(calls, "go1.22.0|build ") != 2 || strings.Count(calls, "./cmd/"+name+"\n") != 1 {
						t.Fatalf("go calls:\n%s", calls)
					}
					version := map[string]string{"extra": "0.1.0", "widget": "1.0.0"}[name]
					if data, err := os.ReadFile(filepath.Join(bin, name)); err != nil || !strings.Contains(string(data), "name="+name+" version="+version+"\n") {
						t.Fatalf("installed %s: %q %v", name, data, err)
					}
				}
				for line := range strings.SplitSeq(strings.TrimSuffix(calls, "\n"), "\n") {
					if want := "go1.22.0|"; strings.HasPrefix(line, "local|mod edit") == strings.HasPrefix(line, want) {
						t.Fatalf("a go call ran without the go.mod pin:\n%s", calls)
					}
				}
			})
		}
	}
}

// TestGoReleaseUtilities releases a library with no utility, and installs
// nothing when the second utility's help fails.
func TestGoReleaseUtilities(t *testing.T) {
	t.Parallel()
	t.Run("library", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile)
		f.goPrepared(t)
		out, errOut, code := f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 0 || !strings.Contains(out, "\n- release the library from its tag; compile and install no utility\n- git tag v1.0.0\n") ||
			!strings.Contains(out, "\n==> Release a library with no cmd/<target>/main.go from its tag alone\n") || strings.Contains(f.calls(t), "build") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("help fails", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile, "extra", "widget")
		f.goPrepared(t)
		bin := filepath.Join(f.gopath(), "bin")
		writeFiles(t, bin, map[string]string{"extra": "old extra\n", "widget": "old widget\n"})
		out, errOut, code := f.release(t, "", nil, []string{"HELP_FAIL=widget"}, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 1 || !strings.HasPrefix(errOut, "utility widget: -h exited 0 or wrote to stderr") ||
			!strings.HasSuffix(errOut, "release: utility compilation, validation, or installation failed; no tag or push was attempted\n"+
				"recovery: fix the reported problem and rerun the same release command\n") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		for _, name := range []string{"extra", "widget"} {
			if data, err := os.ReadFile(filepath.Join(bin, name)); err != nil || string(data) != "old "+name+"\n" {
				t.Fatalf("%s was installed: %q %v", name, data, err)
			}
		}
	})
	// As Bash's [ -f ], the release compares only a README that is a regular
	// file or a link to one; a dangling link or a folder is skipped.
	for _, tc := range []struct{ name, want string }{
		{"readme dangling link", ""},
		{"readme folder", ""},
		{"readme differs", "utility extra: cmd/extra/README.md '### Usage' text block differs from the help; paste the plain help output there" + emptyNote + "\n"},
		{"readme made by the probe", "utility extra: cmd/extra/README.md '### Usage' text block differs from the help; paste the plain help output there" + emptyNote + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoFix(t, goModFile, "extra", "widget")
			readme, extra := filepath.Join(f.dir, "cmd/extra/README.md"), []string(nil)
			if err := os.Remove(readme); err != nil {
				t.Fatal(err)
			}
			switch tc.name {
			case "readme dangling link":
				if err := os.Symlink("missing.md", readme); err != nil {
					t.Fatal(err)
				}
			case "readme folder":
				writeFiles(t, readme, map[string]string{"note.txt": "x\n"})
			case "readme made by the probe":
				// Bash looks for the README after the help probes.
				extra = []string{"HELP_README=" + readme}
			default:
				writeFiles(t, f.dir, map[string]string{"cmd/extra/README.md": goReadme("other", "0.1.0")})
			}
			f.commitAll(t)
			f.goPrepared(t)
			out, errOut, code := f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
			if tc.want == "" {
				if code != 0 || !strings.Contains(out, "    verified: 2 utilities\n") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
				return
			}
			if code != 1 || !strings.HasPrefix(errOut, tc.want) || strings.Contains(out, "running: git tag") {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			if tags := f.git(t, "tag", "--list"); tags != "" || strings.Contains(f.remoteRefs(t), "refs/tags/") {
				t.Fatalf("a tag was made: %q\n%s", tags, f.remoteRefs(t))
			}
		})
	}
}

// TestGoReleaseRefusals stops the release before staging, with HEAD and the
// index as they were, or after the commit with no tag and no push.
func TestGoReleaseRefusals(t *testing.T) {
	t.Parallel()
	const after = "release: utility compilation, validation, or installation failed; no tag or push was attempted\n" +
		"recovery: fix the reported problem and rerun the same release command\n"
	for _, tc := range []struct{ name, want string }{
		{"stale tree", "release: the files differ from the tree prep prepared; undo the changes made since prep and rerun the release command\n"},
		{"prepared version", "release: prepared programVersion in DIR/cmd/widget/main.go is \"1.0.1\"; require \"1.0.0\"\n"},
		{"declined", "release aborted\n"},
		{"changed after approval", "release: candidate tree changed after approval; nothing was staged\n"},
		{"utility hang", "utility widget: --version timed out after 5 seconds" + emptyNote + "\n" + after},
		{"utility version", "utility widget: --version output \"widget v9.9.9 \"; expected exactly \"widget v1.0.0\" on stdout; print the v form and rebuild" + emptyNote + "\n" + after},
		{"dirty tree", "release: require clean committed HEAD before compilation\n" + after},
		{"dirty record", "release: compiled widget build information is dirty\n" + after},
		{"other commit", "release: compiled widget does not identify committed HEAD\n" + after},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoFix(t, goModFile, "widget")
			f.goPrepared(t)
			tree, input, args := f.tree(t), "", []string{"--yes"}
			var approved func()
			var extra []string
			hung, installed := filepath.Join(t.TempDir(), "hung"), filepath.Join(f.gopath(), "bin", "widget")
			if tc.name == "utility hang" {
				writeFiles(t, filepath.Dir(installed), map[string]string{"widget": "previous install\n"})
			}
			switch tc.name {
			case "stale tree":
				tree = strings.Repeat("0", len(tree))
			case "prepared version":
				writeFiles(t, f.dir, map[string]string{"cmd/widget/main.go": goMain("1.0.1")})
				tree = f.tree(t)
			case "declined":
				input, args = "n\n", nil
			case "changed after approval":
				approved = func() { writeFiles(t, f.dir, map[string]string{"late": "x\n"}) }
			case "utility version":
				extra = []string{"GO_BAD_VERSION=1"}
			case "utility hang":
				extra = []string{"GO_HANG=" + hung}
			case "dirty tree":
				extra = []string{"FAKE_AFTER=" + f.hook(t, "case \"$*\" in \"rev-parse HEAD\") : >\""+f.dir+"/stray\" ;; esac\n")}
			case "dirty record":
				extra = []string{"GO_DIRTY=1"}
			case "other commit":
				extra = []string{"GO_REVISION=0123456789abcdef"}
			}
			head, index := f.git(t, "rev-parse", "HEAD"), f.git(t, "ls-files", "--stage")
			out, errOut, code := f.release(t, input, approved, extra, append([]string{"v1.0.0", "ship", "--tree=" + tree}, args...)...)
			if code != 1 || !strings.HasSuffix(errOut, strings.ReplaceAll(tc.want, "DIR/", f.dir+"/")) {
				t.Fatalf("exit %d:\n%s%q", code, out, errOut)
			}
			committed := strings.HasSuffix(tc.want, after)
			if committed == (f.git(t, "rev-parse", "HEAD") == head) || !committed && f.git(t, "ls-files", "--stage") != index ||
				f.git(t, "tag", "-l") != "" || f.remoteRefs(t) != "" {
				t.Fatalf("HEAD, index or refs moved:\n%s%s", out, errOut)
			}
			if tc.name == "utility hang" {
				pid, err := strconv.Atoi(strings.TrimSpace(readText(hung)))
				if err != nil {
					t.Fatalf("the probe recorded no process: %v", err)
				}
				for deadline := time.Now().Add(3 * time.Second); !probeStopped(pid); time.Sleep(20 * time.Millisecond) {
					if time.Now().After(deadline) {
						_ = syscall.Kill(pid, syscall.SIGKILL)
						t.Fatalf("the hung probe %d still runs after the release stopped", pid)
					}
				}
				if got := readText(installed); got != "previous install\n" {
					t.Fatalf("the failed release replaced the installed utility: %q", got)
				}
			}
			if tc.name == "utility version" || tc.name == "utility hang" {
				// The same command, rerun once the fault is gone, tags the
				// commit the failed run made.
				commit := f.git(t, "rev-parse", "HEAD")
				out, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+tree, "--yes")
				if code != 0 || f.git(t, "rev-parse", "HEAD") != commit || f.git(t, "rev-parse", "refs/tags/v1.0.0^{commit}") != commit {
					t.Fatalf("retry: exit %d:\n%s%s", code, out, errOut)
				}
			}
		})
	}
}

// TestGoReleaseModuleAndSandbox stops after the commit, with no tag, when
// go.mod has no module line for the help check, and installs into
// GOPATH/bin inside the Codex sandbox, whose marker the release ignores.
func TestGoReleaseModuleAndSandbox(t *testing.T) {
	t.Parallel()
	t.Run("no module line", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, "go 1.22\n", "widget")
		f.goPrepared(t)
		head := f.git(t, "rev-parse", "HEAD")
		out, errOut, code := f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 1 || !strings.HasPrefix(errOut, "utility widget: help probe needs the module line in go.mod\n") ||
			f.git(t, "rev-parse", "HEAD") == head || f.git(t, "tag", "-l") != "" || f.remoteRefs(t) != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("sandbox", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile, "widget")
		f.goPrepared(t)
		bin := filepath.Join(f.gopath(), "bin")
		out, errOut, code := f.release(t, "", nil, []string{"CODEX_SANDBOX=seatbelt"}, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 0 || !strings.Contains(out, "    installed: 1 utility to "+bin+"\n") || !exists(filepath.Join(bin, "widget")) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestGoPrepMessageBytes prepares a release whose message is 80 bytes with a
// two-byte letter, and refuses 81 bytes before it runs Git or writes. The
// help states the limit in bytes.
func TestGoPrepMessageBytes(t *testing.T) {
	t.Parallel()
	for _, n := range []int{78, 79} {
		message := strings.Repeat("x", n) + "\u00e9"
		f := newGoFix(t, goModFile, "widget")
		before := f.state(t)
		trace := filepath.Join(t.TempDir(), "git")
		hook := f.hook(t, "printf '%s\\n' \"$*\" >>\""+trace+"\"\n")
		out, errOut, code := f.prep(t, []string{"FAKE_BEFORE=" + hook}, "v1.0.0", message)
		if n == 78 && (code != 0 || !strings.Contains(f.read(t, "CHANGELOG.md"), "| 1.0.0 | "+message+" |")) {
			t.Fatalf("80 bytes: exit %d:\n%s%s", code, out, errOut)
		}
		if n == 79 && (code != 1 || errOut != "prep: message must be 80 bytes or fewer (got 81)\n" || f.state(t) != before || readText(trace) != "") {
			t.Fatalf("81 bytes: exit %d:\n%s%q", code, out, errOut)
		}
	}
	f := newGoFix(t, goModFile, "widget")
	if out, _, code := f.prep(t, nil, "-h"); code != 0 || !strings.Contains(out, "\nRelease message must be 80 bytes or fewer.\n") {
		t.Fatalf("help: exit %d:\n%s", code, out)
	}
}

// TestGoReleaseSignal ends a release with TERM while it compiles: the build
// finishes, then the release exits 143 with no tag and no install, and the
// folder with the compiled utilities is gone.
func TestGoReleaseSignal(t *testing.T) {
	t.Parallel()
	f := newGoFix(t, goModFile, "widget")
	f.goPrepared(t)
	blocked := filepath.Join(t.TempDir(), "blocked")
	cmd, out := startRelease(t, f, blocked, "GAVEL_RELEASE_CHILD_YES=1", "GAVEL_RELEASE_CHILD_MESSAGE=ship",
		"GO_BLOCK="+blocked)
	owned, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-release.*"))
	if len(owned) != 1 {
		t.Fatalf("temporary folder %v", owned)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	// Give the release time to act on the signal before the build goes on.
	time.Sleep(300 * time.Millisecond)
	writeFiles(t, filepath.Dir(blocked), map[string]string{"blocked.go": ""})
	code := waitExit(t, cmd)
	if left, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-release.*")); code != 143 || len(left) != 0 ||
		f.git(t, "tag", "--list") != "" || exists(filepath.Join(f.gopath(), "bin", "widget")) || strings.Contains(out(), "running: git tag") {
		t.Fatalf("exit %d, left %v:\n%s", code, left, out())
	}
}

// readText returns the file's text, or "" when it cannot be read.
func readText(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

// TestGoReleaseToolchain pins the release's go commands from go.mod with Go's
// own parser: toolchain default keeps the caller's value, and a go.mod that Go
// cannot parse stops the release before its preview.
func TestGoReleaseToolchain(t *testing.T) {
	t.Parallel()
	t.Run("toolchain default", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile+"toolchain default\n", "widget")
		f.goPrepared(t)
		out, errOut, code := f.release(t, "", nil, []string{"GOTOOLCHAIN=go1.20.0"}, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if calls := f.calls(t); code != 0 || !strings.Contains(calls, "go1.20.0|build ") {
			t.Fatalf("exit %d:\n%s%s%s", code, out, errOut, calls)
		}
	})
	t.Run("unparsable", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, "module example.com/widget\n\ngo 1.22 extra\n", "widget")
		f.goPrepared(t)
		out, errOut, code := f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 1 || out != "" || !strings.Contains(errOut, "go directive expects exactly one argument") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestGoChildren stops prep and the release on a go.mod replace or a go.work
// use into a declared child, with the Go recovery text.
func TestGoChildren(t *testing.T) {
	t.Parallel()
	const fix = "remove the override, then move the pin with go mod edit -dropreplace=example.com/kid when a replace exists and go get example.com/kid@<tag>\n"
	for _, kind := range []string{"replace", "use"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newGoFix(t, goModFile, "widget")
			kid := filepath.Join(filepath.Dir(f.dir), "kid")
			writeFiles(t, kid, map[string]string{"go.mod": "module example.com/kid\n"})
			releasedChild(t, kid)
			files := map[string]string{registry: "gavel-children-v1\n../kid\n"}
			found := "go.mod replace ../kid"
			if kind == "replace" {
				files["go.mod"] = goModFile + "\nreplace example.com/kid => ../kid\n"
			} else {
				files["go.work"] = "go 1.22\n\nuse (\n\t.\n\t../kid\n)\n"
				root, err := physical(f.dir)
				if err != nil {
					t.Fatal(err)
				}
				found = "go.work use " + root + "/../kid"
			}
			writeFiles(t, f.dir, files)
			f.commitAll(t)
			for _, label := range []string{"prep", "release"} {
				var out, errOut string
				var code int
				if label == "prep" {
					out, errOut, code = f.prep(t, nil, "v1.0.0", "ship")
				} else {
					out, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
				}
				if code != 1 || !strings.HasSuffix(errOut, label+": "+found+" builds against declared child ../kid; "+fix) {
					t.Fatalf("%s: exit %d:\n%s%s", label, code, out, errOut)
				}
			}
		})
	}
}

// TestGoProgramVersionForms refuses each malformed programVersion
// declaration in prep, its dry run and the release, before any write or
// prompt.
func TestGoProgramVersionForms(t *testing.T) {
	t.Parallel()
	const valid = `const programVersion = "1.0.0"`
	for name, declaration := range map[string]string{
		"missing":   "// no version",
		"variable":  `var programVersion = "1.0.0"`,
		"computed":  valid + ` + "-dev"`,
		"raw":       "const programVersion = `1.0.0`",
		"duplicate": valid + "\n" + valid,
		"malformed": `const programVersion = "01.0.0"`,
		"lookalike": "const (\n oldprogramVersion = \"1.0.0\"\n)",
		"comment":   "/*\nconst programVersion = \"1.0.0\"\n*/",
	} {
		for _, mode := range []string{"dry", "prep", "release"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				t.Parallel()
				f := newGoFix(t, goModFile, "widget")
				if mode == "release" {
					f.goPrepared(t)
				}
				writeFiles(t, f.dir, map[string]string{"cmd/widget/main.go": "package main\n" + declaration + "\nfunc main() {}\n"})
				before := f.state(t)
				var out, errOut string
				var code int
				switch mode {
				case "dry":
					out, errOut, code = f.prep(t, nil, "-n", "v1.0.0", "ship")
				case "prep":
					out, errOut, code = f.prep(t, nil, "v1.0.0", "ship")
				default:
					out, errOut, code = f.release(t, "n\n", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t))
				}
				if code != 1 || !strings.Contains(errOut, "declare one const programVersion") || strings.Contains(out+errOut, "Proceed") || f.state(t) != before {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
			})
		}
	}
}

// TestGoPrepEveryUtility checks that the dry run reads each utility's
// declaration, in a grouped and typed form too, skips the secondary bumps,
// ignores the Codex sandbox marker, and stops on any utility's bad one.
func TestGoPrepEveryUtility(t *testing.T) {
	t.Parallel()
	f := newGoFix(t, "module example.com/widget/v3\n\ngo 1.22\n", "alpha", "beta")
	writeFiles(t, f.dir, map[string]string{"cmd/beta/main.go": "package main\n\nconst (\n\tprogramVersion string = \"2.3.4\"\n)\n\nfunc main() {}\n"})
	f.commitAll(t)
	before := f.state(t)
	out, errOut, code := f.prep(t, nil, "-n", "v3.0.0", "ship")
	for _, want := range []string{"multi-utility repo detected (2 programVersion targets", "cmd/alpha/main.go", "cmd/beta/main.go", "version bumps:"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("exit %d, output omits %q:\n%s%s", code, want, out, errOut)
		}
	}
	if f.state(t) != before {
		t.Fatal("the dry run changed the fixture")
	}
	if marked, markedErr, markedCode := f.prep(t, []string{"CODEX_SANDBOX=seatbelt"}, "-n", "v3.0.0", "ship"); marked != out || markedErr != errOut || markedCode != code {
		t.Fatalf("the dry run differs under the sandbox marker: exit %d:\n%s%s", markedCode, marked, markedErr)
	}
	writeFiles(t, f.dir, map[string]string{"cmd/gamma/main.go": "package main\nconst programVersion = \"two\"\n"})
	f.commitAll(t)
	_, errOut, code = f.prep(t, nil, "-n", "v3.0.0", "ship")
	if code == 0 || !strings.Contains(errOut, `/cmd/gamma/main.go: declare one const programVersion as MAJOR.MINOR.PATCH with no leading zeroes, prerelease, or build metadata; found 1 declaration(s), value "two"`) {
		t.Fatalf("exit %d, the dry run accepted a bad declaration:\n%s", code, errOut)
	}
}

// TestReleaseVersionByStack checks that release picks its version rule by
// stack: DOC releases a dated tag, and Go refuses it before approval with
// nothing changed.
func TestReleaseVersionByStack(t *testing.T) {
	t.Parallel()
	const dated = "v26.12.14a"
	t.Run("doc", func(t *testing.T) {
		t.Parallel()
		f := newRelFix(t, "existing", dated, "ship")
		out, errOut, code := f.release(t, "", nil, nil, dated, "ship", "--tree="+f.tree(t), "--yes")
		if code != 0 || f.git(t, "rev-parse", dated+"^{commit}") != f.git(t, "rev-parse", "HEAD") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("go", func(t *testing.T) {
		t.Parallel()
		f := newGoFix(t, goModFile, "widget")
		f.goPrepared(t)
		before := f.state(t)
		out, errOut, code := f.release(t, "y\n", nil, nil, dated, "ship", "--tree="+f.tree(t))
		if code == 0 || !strings.Contains(errOut, "strict vMAJOR.MINOR.PATCH") || strings.Contains(errOut, "dated") ||
			strings.Contains(out, "Proceed") || f.state(t) != before || f.git(t, "tag", "-l") != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}
