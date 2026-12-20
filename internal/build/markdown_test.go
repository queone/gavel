package build

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const planHead = "# Plan\n\n## Ideas To Explore\n\nHighest IE number used: 3\n\n### Deferred\n\n### Open\n\n"

// fixtureEnv is the environment of the parity fixtures: no Git config from
// the host and no color. Git starts no background maintenance, which would
// change .git while a test reads it, as a commit's detached
// "git maintenance run --auto" adds and removes objects/maintenance.lock.
func fixtureEnv() []string {
	return append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "NO_COLOR=1", "TERM=dumb",
		"GIT_CONFIG_COUNT=5", "GIT_CONFIG_KEY_0=user.name", "GIT_CONFIG_VALUE_0=Fixture",
		"GIT_CONFIG_KEY_1=user.email", "GIT_CONFIG_VALUE_1=fixture@example.com", "GIT_CONFIG_KEY_2=init.defaultBranch", "GIT_CONFIG_VALUE_2=main",
		"GIT_CONFIG_KEY_3=maintenance.auto", "GIT_CONFIG_VALUE_3=false", "GIT_CONFIG_KEY_4=gc.auto", "GIT_CONFIG_VALUE_4=0")
}

// TestFixtureEnvStopsMaintenance checks that a fixture's Git runs no
// automatic maintenance or garbage collection.
func TestFixtureEnvStopsMaintenance(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	for key, want := range map[string]string{"maintenance.auto": "false", "gc.auto": "0"} {
		cmd := exec.Command("git", "config", "--get", key)
		cmd.Dir, cmd.Env = dir, fixtureEnv()
		if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) != want {
			t.Errorf("%s = %q (%v), want %s", key, out, err, want)
		}
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Env = dir, fixtureEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// bash5 returns the first Bash on PATH when it is Bash 5 or later.
func bash5(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("bash")
	if err == nil {
		out, err := exec.Command(path, "-c", `printf '%s' "${BASH_VERSINFO[0]}"`).Output()
		if major, convErr := strconv.Atoi(string(out)); err == nil && convErr == nil && major >= 5 {
			return path
		}
	}
	t.Fatal("needs Bash 5.0 or later first on PATH")
	return ""
}

// TestMarkdownChecksMatchBash runs the Go Markdown checks on fixtures and
// requires the stdout, stderr and failure that the v0.46.0 Bash checks
// printed on them, captured before the Bash was cut.
func TestMarkdownChecksMatchBash(t *testing.T) {
	t.Parallel()
	type result struct {
		out, err string
		failed   bool
	}
	bash := map[[2]string]result{
		{"clean", "bare"}:             {"==> Check markdown for bare AC, AT, and IE identifiers\n    No bare AC, AT, or IE identifiers found.\n", "", false},
		{"clean", "plan"}:             {"\n==> Check plan.md line width and layout\n    plan.md lines fit and its IE items sit under ### Deferred or ### Open.\n", "", false},
		{"findings", "bare"}:          {"==> Check markdown for bare AC, AT, and IE identifiers\n    README.md:3: bare identifier AC70; use plain words or a placeholder such as AC<N>\n    README.md:3: bare identifier AC71; use plain words or a placeholder such as AC<N>\n    arch.md:1: bare identifier AT6; use plain words or a placeholder such as AC<N>\n    gavel/ac-template.md:3: bare identifier IE2; use plain words or a placeholder such as AC<N>\n    gavel/notes.md:1: bare identifier AC4; use plain words or a placeholder such as AC<N>\n    history.md:3: bare identifier AT3; use plain words or a placeholder such as AC<N>\n    plan.md:11: bare identifier AC3; use plain words or a placeholder such as AC<N>\n", "bare identifier scan found 7 issue(s); identifiers belong only in CHANGELOG.md and gavel/ac<N>-<slug>.md, AC and AT also in gavel/ac-template.md, IE also in plan.md\n", true},
		{"findings", "plan"}:          {"\n==> Check plan.md line width and layout\n    plan.md lines fit and its IE items sit under ### Deferred or ### Open.\n", "", false},
		{"child", "bare"}:             {"==> Check markdown for bare AC, AT, and IE identifiers\n    CHANGELOG.md:1: bare identifier AC12; use plain words or a placeholder such as AC<N>\n    README.md:3: bare identifier AC70; use plain words or a placeholder such as AC<N>\n    README.md:3: bare identifier AC71; use plain words or a placeholder such as AC<N>\n    arch.md:1: bare identifier AT6; use plain words or a placeholder such as AC<N>\n    gavel/ac-template.md:1: bare identifier AT1; use plain words or a placeholder such as AC<N>\n    gavel/ac-template.md:3: bare identifier IE2; use plain words or a placeholder such as AC<N>\n    gavel/ac81-example.md:1: bare identifier AC81; use plain words or a placeholder such as AC<N>\n    gavel/notes.md:1: bare identifier AC4; use plain words or a placeholder such as AC<N>\n    history.md:3: bare identifier AT3; use plain words or a placeholder such as AC<N>\n    history.md:4: bare identifier AC12; use plain words or a placeholder such as AC<N>\n    plan.md:11: bare identifier IE3; use plain words or a placeholder such as AC<N>\n    plan.md:11: bare identifier AC3; use plain words or a placeholder such as AC<N>\n    plan.md:11: bare identifier IE9; use plain words or a placeholder such as AC<N>\n", "bare identifier scan found 13 issue(s); a child repository allows them nowhere\n", true},
		{"child", "plan"}:             {"\n==> Check plan.md line width and layout\n    plan.md lines fit and its IE items sit under ### Deferred or ### Open.\n", "", false},
		{"outside Git", "bare"}:       {"==> Check markdown for bare AC, AT, and IE identifiers\n    gavel/ac-template.md:3: bare identifier IE2; use plain words or a placeholder such as AC<N>\n    gavel/notes.md:1: bare identifier AC4; use plain words or a placeholder such as AC<N>\n    history.md:3: bare identifier AT3; use plain words or a placeholder such as AC<N>\n    README.md:3: bare identifier AC70; use plain words or a placeholder such as AC<N>\n    README.md:3: bare identifier AC71; use plain words or a placeholder such as AC<N>\n    plan.md:11: bare identifier AC3; use plain words or a placeholder such as AC<N>\n    arch.md:1: bare identifier AT6; use plain words or a placeholder such as AC<N>\n", "bare identifier scan found 7 issue(s); identifiers belong only in CHANGELOG.md and gavel/ac<N>-<slug>.md, AC and AT also in gavel/ac-template.md, IE also in plan.md\n", true},
		{"outside Git", "plan"}:       {"\n==> Check plan.md line width and layout\n    plan.md lines fit and its IE items sit under ### Deferred or ### Open.\n", "", false},
		{"no plan", "bare"}:           {"==> Check markdown for bare AC, AT, and IE identifiers\n    No bare AC, AT, or IE identifiers found.\n", "", false},
		{"no plan", "plan"}:           {"\n==> Check plan.md line width and layout\n    No plan.md; nothing to check.\n", "", false},
		{"plan problems", "bare"}:     {"==> Check markdown for bare AC, AT, and IE identifiers\n    No bare AC, AT, or IE identifiers found.\n", "", false},
		{"plan problems", "plan"}:     {"\n==> Check plan.md line width and layout\n    plan.md:3: not filled at 90; this line should start at column 1 with word and end with word; refill the block from here\n    plan.md:5: line ends with →; keep → and its pointer path on one line\n    plan.md:7: IE item sits outside ### Deferred and ### Open; move it under one of them\n    plan.md:14: IE item follows the item above with 0 blank lines; keep exactly one blank line between adjacent IE items\n    plan.md:14: IE2 repeats the number of an earlier item; number it one above the Highest IE number used line and raise that line\n    plan.md:16: ### Deferred follows ### Open; put ### Deferred first\n    plan.md:18: line under ### Deferred does not start an IE item; start it with \"- IE<N>: \" or indent it to continue the item above\n    plan.md:24: ## Product Direction belongs in arch.md; move the section body to that section, right before ## Conventions\n    plan.md:9: ## Ideas To Explore lacks a Highest IE number used line; add \"Highest IE number used: <N>\" above ### Deferred, with the highest IE number ever used\n", "plan.md check found 9 issue(s)\n", true},
		{"plan against HEAD", "bare"}: {"==> Check markdown for bare AC, AT, and IE identifiers\n    No bare AC, AT, or IE identifiers found.\n", "", false},
		{"plan against HEAD", "plan"}: {"\n==> Check plan.md line width and layout\n    plan.md:5: Highest IE number used dropped from 3 to 2; restore 3 or a higher number\n    plan.md:13: IE2 is a new item, but the committed Highest IE number used is 3; number it one above the line and raise the line\n", "plan.md check found 2 issue(s)\n", true},
	}
	child, err := os.ReadFile("../../canon/child/AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	findings := map[string]string{
		// The test naming lint would flag an underscore before AT1 written in one piece.
		"README.md":             "# Widget\n\nUse `Package AC70+AC71` to release.\nACs, FAT32, _" + "AT1, and AC1x hold none.\n",
		"history.md":            "# History\n\nShipped in AT3.\n<!-- Historical: AC12 shipped this -->\n",
		"gavel/notes.md":        "See AC4.\n",
		"arch.md":               "See AT6.\n",
		"docs/guide.md":         "Supports IE11.\n",
		"gavel/ac-template.md":  "**AT1** [Automated]\n\nSee IE2.\n",
		"gavel/ac81-example.md": "# AC81 Example\n",
		"plan.md":               planHead + "- IE3: Explore a scan; see AC3 and IE9.\n",
		"CHANGELOG.md":          "| 1.0.0 | AC12 shipped |\n",
		"gavel/testdata/g.md":   "AC1 fixture\n",
	}
	long := strings.Repeat("word ", 23)
	cases := []struct {
		name      string
		files     map[string]string
		committed string // plan.md at HEAD, if any
		git       bool
	}{
		{"clean", map[string]string{"README.md": "# Clean\n", "plan.md": planHead + "- IE3: One.\n"}, "", true},
		{"findings", findings, "", true},
		{"child", mergeFiles(findings, map[string]string{"AGENTS.md": string(child)}), "", true},
		{"outside Git", findings, "", false},
		{"no plan", map[string]string{"README.md": "# Clean\n"}, "", true},
		{"plan problems", map[string]string{"plan.md": "# Plan\n\n" + long + "\n\nSee →\n\n- IE1: Loose.\n\n## Ideas To Explore\n\n### Open\n\n" +
			"- IE2: Two.\n- IE2: Again.\n\n### Deferred\n\nNot an item.\n\n```\n- IE9: fenced " + long + "\n```\n\n## Product Direction\n"}, "", true},
		{"plan against HEAD", map[string]string{"plan.md": strings.Replace(planHead, ": 3", ": 2", 1) + "- IE1: One.\n\n- IE2: Two.\n"},
			planHead + "- IE1: One.\n", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "build.sh"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.git {
				git(t, dir, "init", "-q")
				if tc.committed != "" {
					writeFiles(t, dir, map[string]string{"plan.md": tc.committed})
					git(t, dir, "add", "-A")
					git(t, dir, "commit", "-qm", "plan")
				}
			}
			writeFiles(t, dir, tc.files)
			for _, check := range []string{"bare", "plan"} {
				want, ok := bash[[2]string{tc.name, check}]
				if !ok {
					t.Fatalf("no Bash result for %s", check)
				}
				var goOut, goErr bytes.Buffer
				b := newBuilder(dir, &goOut, &goErr)
				b.env = fixtureEnv()
				run := b.bareIDCheck
				if check == "plan" {
					run = b.planCheck
				}
				err := run()
				if err != nil {
					fmt.Fprintln(&goErr, err)
				}
				got, wantOut := goOut.String(), want.out
				// Outside Git the listing order is the file system's.
				if !tc.git {
					got, wantOut = sortedLines(got), sortedLines(wantOut)
				}
				if got != wantOut || goErr.String() != want.err || (err != nil) != want.failed {
					t.Errorf("%s differs:\nGo (failed=%v):\n%s%s\nBash (failed=%v):\n%s%s", check, err != nil, goOut.String(), goErr.String(), want.failed, want.out, want.err)
				}
			}
		})
	}
}

// bashLintTestNaming is the Bash build's _lint_test_naming, which the Go
// build replaced. In it and in the fixture, ‹ and › stand for a backtick, §
// for an underscore and ŧ for t, so this file passes the lint itself.
const bashLintTestNaming = `_lint_test_naming() {
  local found=0 file hits line
  local pattern='§[Aa][Tt][0-9]|§[Aa][Cc][0-9]|(^|[({;[:space:]])t[.]Run[(]["‹]([Aa][Tt]|[Aa][Cc])[0-9]'
  for file in "$@"; do
    [ -f "$file" ] || continue
    hits=$(sed '
      s/^[[:space:]]*\/\/.*$//
      s/^[[:space:]]*\/[*].*$//
      s/^[[:space:]]*[*].*$//
      s/[[:space:]]*\/\/[[:space:]]*Historical:.*$//
      s/[[:space:]]*\/[*][[:space:]]*Historical:.*$//
    ' "$file" | grep -nE "$pattern" || true)
    [ -n "$hits" ] || continue
    printf '%s\n' "$hits" | while IFS= read -r line; do
      printf '%s:%s\n' "$file" "$line"
    done
    found=1
  done
  return "$found"
}`

const namingFixture = `package x

func TestA§at1(t *testing.T) {}
// func TestB§AC2(t *testing.T) {}
	ŧ.Run("AT3 case", nil)
	ŧ.Run(‹ac4›, nil)
	x := y // Historical: §at5
/* §ac6 */
 * §at7
	foo.ŧ.Run("AT8")
	_ = "§AC9x"
	{ŧ.Run("ac10")}
`

// TestTestNamingMatchesBash runs the Go test naming lint and the Bash one it
// replaced on the same files, and requires the same output and result.
func TestTestNamingMatchesBash(t *testing.T) {
	t.Parallel()
	bash := bash5(t)
	unmask := strings.NewReplacer("‹", "`", "›", "`", "§", "_", "ŧ", "t")
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"a_test.go": unmask.Replace(namingFixture), "clean_test.go": "package x\n"})
	for _, files := range [][]string{{"a_test.go", "clean_test.go", "missing_test.go"}, {"clean_test.go"}} {
		cmd := exec.Command(bash, append([]string{"-c", unmask.Replace(bashLintTestNaming) + "\n_lint_test_naming \"$@\"", "lint"}, files...)...)
		var bashOut bytes.Buffer
		cmd.Dir, cmd.Env, cmd.Stdout = dir, fixtureEnv(), &bashOut
		bashFound := cmd.Run() != nil
		var goOut bytes.Buffer
		goFound := newBuilder(dir, &goOut, &bytes.Buffer{}).lintTestNaming(files)
		if len(files) == 3 && strings.Count(bashOut.String(), "\n") != 5 {
			t.Fatalf("the fixture did not reach the Bash lint:\n%s", bashOut.String())
		}
		if goOut.String() != bashOut.String() || goFound != bashFound {
			t.Errorf("%v differs:\nGo (found=%v):\n%s\nBash (found=%v):\n%s", files, goFound, goOut.String(), bashFound, bashOut.String())
		}
	}
}

func mergeFiles(sets ...map[string]string) map[string]string {
	all := map[string]string{}
	for _, set := range sets {
		maps.Copy(all, set)
	}
	return all
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// sortedLines sorts the finding lines, indented and naming a path and line,
// among the places they hold, and leaves every other line where it is.
func sortedLines(text string) string {
	lines := strings.Split(text, "\n")
	var at []int
	var findings []string
	for i, line := range lines {
		if strings.HasPrefix(line, "    ") && strings.Contains(line, ".md:") {
			at, findings = append(at, i), append(findings, line)
		}
	}
	slices.Sort(findings)
	for i, line := range findings {
		lines[at[i]] = line
	}
	return strings.Join(lines, "\n")
}

// TestPinToolchain sets GOTOOLCHAIN from go.mod as Go's own parser reads
// it: a trailing comment stays out of the pin, and a go.mod that Go cannot
// parse fails with Go's error.
func TestPinToolchain(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, gomod, preset, want string }{
		{"toolchain directive wins", "module example.com/widget\n\ngo 1.27.0\ntoolchain go1.27.1\n", "", "go1.27.1"},
		{"toolchain comment", "module example.com/widget\n\ngo 1.27\ntoolchain go1.27.1 // CI pin\n", "local", "go1.27.1"},
		{"go version comment", "module example.com/widget\n\n\tgo\t1.27 // supported version\r\n", "local", "go1.27.0"},
		{"two-part go directive gains .0", "module example.com/widget\n\ngo 1.27\n", "", "go1.27.0"},
		{"prerelease go directive passes through", "module example.com/widget\n\ngo 1.28rc1\n", "", "go1.28rc1"},
		{"pin replaces a preset value", "module example.com/widget\n\ngo 1.27.0\n", "local", "go1.27.0"},
		{"a newer Go is read without a download", "module example.com/widget\n\ngo 1.99.0\ntoolchain go1.99.1\n", "auto", "go1.99.1"},
		{"no go directive leaves the preset", "module example.com/widget\n", "local", "local"},
		{"non-version toolchain directive leaves the preset", "module example.com/widget\n\ngo 1.27.0\ntoolchain default\n", "go1.20.0", "go1.20.0"},
		{"a line Go refuses fails", "module example.com/widget\n\ngo 1.27 extra\n", "local", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if tc.gomod != "" {
				writeFiles(t, dir, map[string]string{"go.mod": tc.gomod})
			}
			var stderr bytes.Buffer
			b := newBuilder(dir, &bytes.Buffer{}, &stderr)
			b.env = []string{"GOTOOLCHAIN=" + tc.preset, "PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME")}
			err := b.pinToolchain()
			if tc.want == "" {
				if err == nil || !strings.Contains(stderr.String(), "go directive expects exactly one argument") || b.getenv("GOTOOLCHAIN") != tc.preset {
					t.Fatalf("err %v, GOTOOLCHAIN=%q:\n%s", err, b.getenv("GOTOOLCHAIN"), &stderr)
				}
				return
			}
			if got := b.getenv("GOTOOLCHAIN"); err != nil || got != tc.want {
				t.Fatalf("GOTOOLCHAIN=%q, want %q (%v):\n%s", got, tc.want, err, &stderr)
			}
		})
	}
	// A go that cannot start, found or not, leaves the pin alone.
	for name, bin := range map[string]string{"missing": "", "no interpreter": "#!/nonexistent/sh\n"} {
		t.Run("go that cannot start: "+name, func(t *testing.T) {
			t.Parallel()
			dir, path := t.TempDir(), t.TempDir()
			writeFiles(t, dir, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.27.0\n"})
			if bin != "" {
				writeFiles(t, path, map[string]string{"go": bin})
				if err := os.Chmod(filepath.Join(path, "go"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			var stderr bytes.Buffer
			b := newBuilder(dir, &bytes.Buffer{}, &stderr)
			b.env = []string{"GOTOOLCHAIN=local", "PATH=" + path}
			if err := b.pinToolchain(); err != nil || b.getenv("GOTOOLCHAIN") != "local" || stderr.Len() > 0 {
				t.Fatalf("err %v, GOTOOLCHAIN=%q:\n%s", err, b.getenv("GOTOOLCHAIN"), &stderr)
			}
		})
	}
	// A go that starts, but whose stderr cannot be copied, fails the pin.
	t.Run("stderr copy fails", func(t *testing.T) {
		t.Parallel()
		dir, path := t.TempDir(), t.TempDir()
		writeFiles(t, dir, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.27.0\n"})
		writeFiles(t, path, map[string]string{"go": "#!/bin/sh\necho warning >&2\necho '{\"Go\":\"1.27.0\"}'\n"})
		if err := os.Chmod(filepath.Join(path, "go"), 0o755); err != nil {
			t.Fatal(err)
		}
		b := newBuilder(dir, &bytes.Buffer{}, failOn{"warning", &bytes.Buffer{}})
		b.env = []string{"GOTOOLCHAIN=local", "PATH=" + path}
		if err := b.pinToolchain(); err == nil || !strings.HasPrefix(err.Error(), "build: read go.mod: ") || b.getenv("GOTOOLCHAIN") != "local" {
			t.Fatalf("err %v, GOTOOLCHAIN=%q", err, b.getenv("GOTOOLCHAIN"))
		}
	})
}

// TestChildKeepsToolchain builds a child before the parent pins its own Go
// toolchain, so the child's launcher starts with the caller's setting.
func TestChildKeepsToolchain(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	script := "#!/bin/sh\nprintf '%s' \"${GOTOOLCHAIN-unset}\" > seen\nexit 1\n"
	writeFiles(t, root, map[string]string{
		"parent/go.mod":             "module example.com/parent\n\ngo 1.20\n",
		"parent/gavel/children.txt": "gavel-children-v1\n../child\n",
		"parent/build.sh":           script,
		"child/build.sh":            script,
	})
	if err := os.Chmod(filepath.Join(root, "child", "build.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	b := newBuilder(filepath.Join(root, "parent"), &bytes.Buffer{}, &bytes.Buffer{})
	b.setenv("GOTOOLCHAIN", "local")
	if err := b.goBuild(false); err == nil {
		t.Fatal("the failing child did not stop the build")
	}
	if seen, err := os.ReadFile(filepath.Join(root, "child", "seen")); err != nil || string(seen) != "local" {
		t.Fatalf("child saw GOTOOLCHAIN=%q (%v), want local", seen, err)
	}
}

// TestUtilitiesInGlobPath finds utilities in a checkout whose path holds glob
// characters, and skips a hidden folder as the shell's glob did.
func TestUtilitiesInGlobPath(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "repo[1]")
	main := "package main\n\nconst programVersion = \"1.2.3\"\n"
	writeFiles(t, dir, map[string]string{"cmd/b/main.go": main, "cmd/a/main.go": main, "cmd/.hidden/main.go": main})
	b := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{})
	targets, versions, err := b.programVersions()
	if err != nil || !slices.Equal(targets, []string{"a", "b"}) || !slices.Equal(versions, []string{"1.2.3", "1.2.3"}) {
		t.Fatalf("targets %v, versions %v, err %v", targets, versions, err)
	}
}

// TestProgramVersion reads the declaration as the Bash tokenizer did.
func TestProgramVersion(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		source, version string
		count           int
	}{
		{"package main\nconst programVersion = \"1.2.3\"\n", "1.2.3", 1},
		{"package main\nconst programVersion string = \"1.2.3\"\n", "1.2.3", 1},
		{"package main\nconst (\n\tname = \"x\"\n\tprogramVersion = \"2.0.0\"\n)\n", "2.0.0", 1},
		{"package main\n// const programVersion = \"9.9.9\"\n/* const programVersion = \"8.8.8\" */\nconst programVersion = \"1.0.0\"\n", "1.0.0", 1},
		{"package main\nconst programVersion = \"1.2.3\"\nconst (\n\tprogramVersion = \"1.2.3\"\n)\n", "1.2.3", 2},
		{"package main\nvar programVersion = \"1.2.3\"\n", "", 0},
		{"package main\nconst programVersion = `1.2.3`\n", "", 1},
		{"package main\nconst programVersion = \"1.2.3\n", "", 1},
	} {
		if count, version := programVersion([]byte(tc.source)); count != tc.count || version != tc.version {
			t.Errorf("%q: got %d %q, want %d %q", tc.source, count, version, tc.count, tc.version)
		}
	}
}

// TestGoFmt checks that the format step rewrites and lists each file go fmt
// changed and goes on, as go fix does, and fails only when go fmt fails.
func TestGoFmt(t *testing.T) {
	t.Parallel()
	const tidy = "package widget\n\nfunc A() {}\n"
	for _, tc := range []struct{ name, b, c, out string }{
		{"clean", tidy, tidy, "    No formatting changes needed.\n"},
		{"rewritten", "package widget\nfunc A( ) {}\n", "package widget\nfunc A( ) {}\n", "    Formatted files:\n    b.go\n    c.go\n"},
		// A message on standard error is printed and names no file.
		{"warning", tidy, tidy, "    go: warning: x.go\n    No formatting changes needed.\n"},
		// A file go fmt rewrote before it failed is listed after the error.
		{"unparsable", "package widget\nfunc B( {\n", "package widget\nfunc A( ) {}\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeFiles(t, dir, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.22\n", "a.go": tidy,
				"b.go": strings.Replace(tc.b, "A", "B", 1), "c.go": strings.Replace(tc.c, "A", "C", 1)})
			var stdout, stderr bytes.Buffer
			b := newBuilder(dir, &stdout, &stderr)
			path := os.Getenv("PATH")
			if tc.name == "warning" {
				bin := t.TempDir()
				writeFiles(t, bin, map[string]string{"go": "#!/bin/sh\necho 'go: warning: x.go' >&2\n"})
				if err := os.Chmod(filepath.Join(bin, "go"), 0o755); err != nil {
					t.Fatal(err)
				}
				path = bin + ":" + path
			}
			b.env = []string{"GOTOOLCHAIN=local", "PATH=" + path, "HOME=" + os.Getenv("HOME")}
			err := b.goFmt()
			_, out, _ := strings.Cut(stdout.String(), "==> Format Go code according to standard rules\n")
			if tc.out == "" {
				if err == nil || err.Error() != "go fmt failed" || !strings.Contains(out, "b.go:") || !strings.HasSuffix(out, "    Formatted files:\n    c.go\n") {
					t.Fatalf("err %v:\n%s%s", err, &stdout, &stderr)
				}
				return
			}
			for _, name := range []string{"b", "c"} {
				got, _ := os.ReadFile(filepath.Join(dir, name+".go"))
				if want := "package widget\n\nfunc " + strings.ToUpper(name) + "() {}\n"; string(got) != want {
					t.Errorf("%s.go %q, want %q", name, got, want)
				}
			}
			if err != nil || out != tc.out {
				t.Fatalf("err %v:\n%s%s", err, &stdout, &stderr)
			}
		})
	}
}

// TestColorOn checks when the build colors its output: GAVEL_FORCE_TTY=1
// forces color on a pipe, and the retired GOVNA_FORCE_TTY does not.
func TestColorOn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		env  map[string]string
		want bool
	}{
		{"forced", map[string]string{"GAVEL_FORCE_TTY": "1", "TERM": "xterm-256color"}, true},
		{"forced truecolor", map[string]string{"GAVEL_FORCE_TTY": "1", "TERM": "xterm", "COLORTERM": "truecolor"}, true},
		{"old name", map[string]string{"GOVNA_FORCE_TTY": "1", "TERM": "xterm-256color"}, false},
		{"pipe", map[string]string{"TERM": "xterm-256color"}, false},
		{"forced off", map[string]string{"GAVEL_FORCE_TTY": "0", "TERM": "xterm-256color"}, false},
		{"no color", map[string]string{"GAVEL_FORCE_TTY": "1", "TERM": "xterm-256color", "NO_COLOR": "1"}, false},
		{"dumb", map[string]string{"GAVEL_FORCE_TTY": "1", "TERM": "dumb", "COLORTERM": "truecolor"}, false},
		{"few colors", map[string]string{"GAVEL_FORCE_TTY": "1", "TERM": "xterm"}, false},
	} {
		if got := colorOn(func(name string) string { return tc.env[name] }, &bytes.Buffer{}); got != tc.want {
			t.Errorf("%s: colorOn = %v, want %v", tc.name, got, tc.want)
		}
	}
	// Main, as gavel runs it on a pipe, colors a Go project's --markdown
	// output only under GAVEL_FORCE_TTY=1, and never its standard error.
	dir := scanRepo(t, map[string]string{"go.mod": "module example.com/widget\n\ngo 1.24\n"})
	base := slices.DeleteFunc(scanEnv(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains([]string{"NO_COLOR", "TERM", "COLORTERM", "GAVEL_FORCE_TTY", "GOVNA_FORCE_TTY"}, key)
	})
	for _, key := range []string{"GAVEL_FORCE_TTY", "GOVNA_FORCE_TTY"} {
		out, errOut, code := childBuild(t, dir, append(slices.Clone(base), "TERM=xterm-256color", key+"=1", "GAVEL_GO_BUILD_CHILD_ARGS=--markdown"), "")
		if code != 0 || !strings.Contains(out, "==> Markdown checks only") || strings.Contains(out, "\033[") != (key == "GAVEL_FORCE_TTY") ||
			strings.Contains(errOut, "\033[") {
			t.Errorf("%s=1: exit %d:\n%q%s", key, code, out, errOut)
		}
	}
}
