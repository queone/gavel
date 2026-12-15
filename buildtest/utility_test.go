package buildtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// sourceMaster runs script in dir after sourcing build.sh there, with tmpRoot
// as TMPDIR when set and extraPath ahead of PATH when set.
func sourceMaster(t *testing.T, dir, tmpRoot, extraPath, script string) (string, error) {
	t.Helper()
	cmd := exec.Command(bash5, "-c", "source ./build.sh; _color_init; "+script)
	cmd.Dir = dir
	cmd.Env = append(environWithout(t, sandboxMarker), "NO_COLOR=1", "TERM=dumb")
	if tmpRoot != "" {
		cmd.Env = append(cmd.Env, "TMPDIR="+tmpRoot)
	}
	if extraPath != "" {
		cmd.Env = append(cmd.Env, "PATH="+extraPath+":"+getVar(t, "PATH"))
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

const conformingHelp = "widget v1.2.3\nShape widgets\nexample.com/widget\n\nUsage\n  widget [options]\n\nOptions\n  -v, --version   print executable version\n  -h, -?, --help  show this help\n"

func TestHelpProbeRejectsEachDefect(t *testing.T) {
	t.Parallel()
	helpStub := func(help string) string {
		return "#!/bin/bash\ncase \"${1:-}\" in -h | '-?' | --help) printf '%s' " + shellQuote(help) + "; exit 0 ;; esac\nexit 2\n"
	}
	swap := func(old, new string) string { return strings.Replace(conformingHelp, old, new, 1) }
	cases := []struct {
		name, module, help, readme, stub, want string
	}{
		{name: "conforming", help: conformingHelp},
		{name: "conforming with matching README", help: conformingHelp, readme: "# widget\n\nIntro.\n\n### Usage\n\n```text\n" + conformingHelp + "```\n"},
		{name: "URL sub-path", help: swap("example.com/widget\n", "example.com/widget/tree/main/cmd/widget\n")},
		{name: "module major-version suffix", module: "example.com/widget/v2", help: conformingHelp},
		{name: "Commands and Examples in order", help: swap("Options\n", "Commands\n  run  run it\n\nOptions\n") + "\nExamples\n  widget run\n"},
		{name: "non-zero exit", stub: "#!/bin/bash\nexit 3\n", want: "utility widget: -h exited 3 or wrote to stderr"},
		{name: "stderr output", stub: "#!/bin/bash\nprintf 'noise\\n' >&2\nprintf '%s' " + shellQuote(conformingHelp) + "\n", want: "-h exited 0 or wrote to stderr"},
		{name: "differing output", stub: "#!/bin/bash\ncase \"${1:-}\" in '-?') printf '%s' " + shellQuote(conformingHelp+"extra\n") + "; exit 0 ;; *) printf '%s' " + shellQuote(conformingHelp) + "; exit 0 ;; esac\n", want: "-h, -?, and --help print different help"},
		{name: "escape sequence", help: swap("widget v1.2.3", "\x1b[1;38;5;231mwidget\x1b[0m v1.2.3"), want: "help carries an escape sequence without a terminal"},
		{name: "wrong line 1", help: swap("widget v1.2.3", "widget 1.2.3"), want: "help line 1 must be exactly 'widget v1.2.3'"},
		{name: "description with period", help: swap("Shape widgets\n", "Shape widgets.\n"), want: "help line 2 must be a one-line description with no trailing period"},
		{name: "URL outside module", help: swap("example.com/widget\n", "example.com/other\n"), want: "help line 3 must be the utility's URL without a scheme: example.com/widget or example.com/widget/<path>"},
		{name: "URL with scheme", help: swap("example.com/widget\n", "https://example.com/widget\n"), want: "help line 3 must be the utility's URL without a scheme"},
		{name: "URL sub-path with trailing text", help: swap("example.com/widget\n", "example.com/widget/docs and more\n"), want: "help line 3 must carry the URL alone with no scheme"},
		{name: "missing blank line 4", help: swap("\n\nUsage", "\nUsage"), want: "help line 4 must be blank and line 5 must be Usage"},
		{name: "missing Usage", help: swap("Usage\n", "Synopsis\n"), want: "help line 4 must be blank and line 5 must be Usage"},
		{name: "Notes heading", help: conformingHelp + "\nNotes\n  keep\n", want: "heading Notes: Usage appears once; Overview belongs in the README and Notes in arch.md Behavior"},
		{name: "text outside a section", help: conformingHelp + "\nSee also the manual\n", want: "help text outside a section: See also the manual"},
		{name: "second utility-specific section", help: conformingHelp + "\nCheatsheet\n  a\n\nTips\n  b\n", want: "second utility-specific section Tips; at most one is allowed"},
		{name: "Examples not last", help: conformingHelp + "\nExamples\n  widget\n\nCheatsheet\n  a\n", want: "section Cheatsheet is out of order"},
		{name: "missing Options", help: "widget v1.2.3\nShape widgets\nexample.com/widget\n\nUsage\n  widget [options]\n", want: "help has no Options section"},
		{name: "missing go.mod module line", module: "-", help: conformingHelp, want: "help probe needs the module line in go.mod"},
		{name: "README block differs", help: conformingHelp, readme: "# widget\n\n### Usage\n\n```text\nwidget v1.2.3\n```\n", want: "cmd/widget/README.md '### Usage' text block differs from the help"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			tmpRoot := filepath.Join(dir, "tmp")
			if err := os.MkdirAll(tmpRoot, 0o755); err != nil {
				t.Fatal(err)
			}
			writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o644)
			module := tc.module
			if module == "" {
				module = "example.com/widget"
			}
			if module != "-" {
				writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module "+module+"\n\ngo 1.27.0\n"), 0o644)
			}
			if tc.readme != "" {
				writeBuildFixture(t, filepath.Join(dir, "cmd/widget/README.md"), []byte(tc.readme), 0o644)
			}
			stub := tc.stub
			if stub == "" {
				stub = helpStub(tc.help)
			}
			writeBuildFixture(t, filepath.Join(dir, "compiled"), []byte(stub), 0o755)
			out, err := sourceMaster(t, dir, tmpRoot, "", "_validate_utility_help_output ./compiled widget 1.2.3")
			if tc.want == "" && err != nil {
				t.Fatalf("conforming help rejected: %v: %s", err, out)
			}
			if tc.want != "" && (err == nil || !strings.Contains(out, tc.want)) {
				t.Fatalf("expected rejection %q: err=%v output=%s", tc.want, err, out)
			}
			if matches, _ := filepath.Glob(filepath.Join(tmpRoot, "gavel-help.*")); len(matches) != 0 {
				t.Fatalf("help probe workspace remains: %v", matches)
			}
		})
	}
}

func TestUtilityDeclarationAndAtomicInstall(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "main.go"), []byte("package main\nconst programVersion = \"1.2.3\"\n"), 0o644)
	compiled := filepath.Join(dir, "compiled")
	setOutput := func(line string) {
		writeBuildFixture(t, compiled, []byte("#!/bin/bash\nprintf '"+line+"\\n'\n"), 0o755)
	}
	destination := filepath.Join(dir, "bin", "widget")
	if err := os.Mkdir(filepath.Dir(destination), 0o755); err != nil {
		t.Fatal(err)
	}
	const install = "_validate_utility_version_output ./compiled widget 1.2.3 && _install_validated_utility ./compiled ./bin/widget widget"
	setOutput("widget v1.2.3")
	if out, err := sourceMaster(t, dir, "", "", `[ "$(_extract_program_version main.go)" = 1.2.3 ] && `+install); err != nil {
		t.Fatalf("install failed: %v: %s", err, out)
	}
	if out, err := exec.Command(destination, "--version").CombinedOutput(); err != nil || string(out) != "widget v1.2.3\n" {
		t.Fatalf("installed output: %v: %s", err, out)
	}
	// Old contents differ from the compiled file, so a reinstall shows.
	writeBuildFixture(t, destination, []byte("old widget\n"), 0o755)
	installed := string(mustRead(t, destination))
	for _, tc := range []struct{ name, output, inject, want string }{
		{"wrong version", "widget 9.9.9", "", "--version output"},
		{"bare version form", "widget 1.2.3", "", `expected exactly "widget v1.2.3" on stdout; print the v form and rebuild`},
		{"stderr diagnostics", "widget v1.2.3'; printf 'warn' >&2; printf '", "", "wrote diagnostics to stderr; write only widget v1.2.3 to stdout"},
		{"staging copy", "widget v1.2.3", "cp", "injected cp"},
		{"staging permission", "widget v1.2.3", "chmod", "injected chmod"},
		{"atomic rename", "widget v1.2.3", "mv", "injected mv"},
	} {
		setOutput(tc.output)
		script := install
		if tc.inject != "" {
			script = tc.inject + "() { printf 'injected " + tc.inject + "\\n'; return 9; }; " + install
		}
		out, err := sourceMaster(t, dir, "", "", script)
		if err == nil || !strings.Contains(out, tc.want) {
			t.Fatalf("%s accepted: %v: %s", tc.name, err, out)
		}
		if string(mustRead(t, destination)) != installed {
			t.Fatalf("%s replaced the installed utility", tc.name)
		}
		if matches, _ := filepath.Glob(filepath.Join(dir, "bin", ".gavel-install-*")); len(matches) != 0 {
			t.Fatalf("%s left staging files: %v", tc.name, matches)
		}
	}
	setOutput("widget v1.2.3")
	if err := os.Remove(destination); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("compiled", destination); err != nil {
		t.Fatal(err)
	}
	if out, err := sourceMaster(t, dir, "", "", install); err == nil || !strings.Contains(out, "must be absent or a regular file") {
		t.Fatalf("unsafe destination accepted: %v: %s", err, out)
	}
}

func TestPrepDryRunChecksEveryUtility(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget/v3\n\ngo 1.27.0\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/alpha/main.go"), []byte("package main\nconst programVersion = \"1.2.3\"\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "cmd/beta/main.go"), []byte("package main\nconst (\n\tprogramVersion string = \"2.3.4\"\n)\n"), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac14-fixture.md"), []byte("fixture\n"), 0o644)
	gitCommitAll(t, dir)
	before := gitState(t, dir)
	out, err := run(t, dir, "", "./build.sh", "prep", "v3.0.0", "AC14 fixture", "--dry-run")
	if err != nil {
		t.Fatalf("prep dry-run: %v: %s", err, out)
	}
	for _, want := range []string{"multi-utility repo detected (2 programVersion targets", "cmd/alpha/main.go", "cmd/beta/main.go", "prep command:"} {
		if !strings.Contains(out, want) {
			t.Errorf("prep output omits %q: %s", want, out)
		}
	}
	if gitState(t, dir) != before {
		t.Fatal("prep dry-run changed the fixture")
	}
	// Prep ignores the Codex sandbox marker.
	marked, err := run(t, dir, "", "-c", "export "+sandboxMarker+"=seatbelt; exec ./build.sh \"$@\"", "fixture", "prep", "v3.0.0", "AC14 fixture", "--dry-run")
	if err != nil || marked != out {
		t.Fatalf("prep dry-run under the sandbox marker differs: %v\nunmarked:\n%s\nmarked:\n%s", err, out, marked)
	}
	// A third utility with a bad declaration stops the dry run.
	writeBuildFixture(t, filepath.Join(dir, "cmd/gamma/main.go"), []byte("package main\nconst programVersion = \"two\"\n"), 0o644)
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "gamma")
	if out, err := run(t, dir, "", "./build.sh", "prep", "v3.0.0", "AC14 fixture", "--dry-run"); err == nil || !strings.Contains(out, `/cmd/gamma/main.go: declare one const programVersion as MAJOR.MINOR.PATCH with no leading zeroes, prerelease, or build metadata; found 1 declaration(s), value "two"`) {
		t.Fatalf("dry run accepted a bad declaration: %v: %s", err, out)
	}
}

const usageHelp = "widget vVERSION\nShape widgets\nexample.com/widget\n\nUsage\n  widget [options]\n\nOptions\n  -v, --version   print executable version\n  -h, -?, --help  show this help\n"

// usageReadme returns a utility README whose first "### Usage" text block
// carries the help at version, then prose that names the old version.
func usageReadme(version string) string {
	return "# widget\n\nIntro.\n\n### Usage\n\n```text\n" + strings.ReplaceAll(usageHelp, "VERSION", version) + "```\n\nMore prose that mentions widget v1.0.0 and stays untouched.\n"
}

// writeUsageFixture commits the bookkeeping fixture plus readme as the utility README.
func writeUsageFixture(t *testing.T, readme string) (string, string) {
	t.Helper()
	dir := writeGoPrepBookkeepingFixture(t)
	path := filepath.Join(dir, "cmd/widget/README.md")
	writeBuildFixture(t, path, []byte(readme), 0o644)
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "readme")
	return dir, path
}

func TestPrepVersionBumpFailures(t *testing.T) {
	t.Parallel()
	dir := writeGoPrepBookkeepingFixture(t)
	before := pathSnapshot(t, dir, ".git")
	for inject, reason := range map[string]string{
		"_extract_program_version() { return 1; }": "cannot locate the version literal",
		"mktemp() { return 1; }":                   "cannot create temporary file",
		"tail() { return 1; }":                     "version rewrite failed",
	} {
		out, err := sourceMaster(t, dir, "", "", inject+`
if _prep_apply_version_bump cmd/widget/main.go programVersion 1.2.3; then exit 1; fi
printf '%s' "$_prep_bump_err"`)
		if err != nil || !strings.Contains(out, reason) || pathSnapshot(t, dir, ".git") != before {
			t.Fatalf("%s: expected %q and unchanged files, got %v: %s", inject, reason, err, out)
		}
	}
}

func TestPrepChangesOnlyVersionLiteral(t *testing.T) {
	t.Parallel()
	const examples = "package main\n// café: programVersion = \"1.0.0\"\n" +
		"const sample = `\nconst programVersion = \"1.0.0\"\n`\n" +
		"/*\nconst programVersion = \"1.0.0\"\n*/\n"
	for name, source := range map[string]string{
		"sole":  "package main\nconst oldprogramVersion = \"keep\"\nconst programVersion = \"VERSION\" // programVersion = \"keep\"",
		"local": "package main\nfunc show() {\n const programVersion = \"VERSION\"\n println(programVersion)\n}",
		"group": examples + "const (\n oldprogramVersion = \"keep\"\n size = len(\"x\")\n programVersion string = \"VERSION\"\n)",
	} {
		t.Run(name, func(t *testing.T) {
			dir, readme := writeUsageFixture(t, usageReadme("1.0.0"))
			path := filepath.Join(dir, "cmd/widget/main.go")
			main := func(v string) string {
				return strings.Replace(source, "VERSION", v, 1) + "\nfunc main() {}"
			}
			writeBuildFixture(t, path, []byte(main("1.0.0")), 0o644)
			helper := filepath.Join(dir, "cmd/helper/main.go")
			if name == "group" {
				writeBuildFixture(t, helper, utilityMain("0.5.0"), 0o644)
			}
			if out, err := run(t, dir, "", "./build.sh", "prep", "v1.2.3", "AC29 version"); err != nil {
				t.Fatalf("prep: %v: %s", err, out)
			}
			if got := string(mustRead(t, path)); got != main("1.2.3") {
				t.Errorf("wrong version edit:\n%s", got)
			}
			if got := string(mustRead(t, readme)); got != usageReadme("1.2.3") {
				t.Errorf("wrong usage edit:\n%s", got)
			}
			if name == "group" && string(mustRead(t, helper)) != string(utilityMain("0.5.0")) {
				t.Error("prep changed secondary utility")
			}
		})
	}
}

func TestPrepRewritesReadmeUsageVersion(t *testing.T) {
	t.Parallel()
	dir, readme := writeUsageFixture(t, usageReadme("1.0.0"))
	writeBuildFixture(t, filepath.Join(dir, "compiled"), []byte("#!/bin/bash\ncase \"${1:-}\" in -h | '-?' | --help) printf '%s' "+shellQuote(strings.ReplaceAll(usageHelp, "VERSION", "1.2.3"))+"; exit 0 ;; esac\nexit 2\n"), 0o755)
	const probe = "_validate_utility_help_output ./compiled widget 1.2.3"
	if out, err := sourceMaster(t, dir, "", "", probe); err == nil || !strings.Contains(out, "'### Usage' text block differs from the help") {
		t.Fatalf("help probe accepted the stale README before prep: %v: %s", err, out)
	}
	dry, err := run(t, dir, "", "./build.sh", "prep", "--dry-run", "v1.2.3", "AC29 readme")
	if err != nil || !strings.Contains(dry, "cmd/widget/README.md → 1.2.3 (readmeUsage)") {
		t.Fatalf("dry run omits the README usage rewrite: %v: %s", err, dry)
	}
	if string(mustRead(t, readme)) != usageReadme("1.0.0") {
		t.Fatal("dry run changed the README")
	}
	out, err := run(t, dir, "", "./build.sh", "prep", "v1.2.3", "AC29 readme")
	if err != nil || !strings.Contains(out, "prep: verified README usage line in cmd/widget/README.md") {
		t.Fatalf("prep: %v: %s", err, out)
	}
	if got := string(mustRead(t, readme)); got != usageReadme("1.2.3") {
		t.Fatalf("prepared README=%q", got)
	}
	if out, err := sourceMaster(t, dir, "", "", probe); err != nil {
		t.Fatalf("help probe failed after prep: %v: %s", err, out)
	}
	// Release checks every prepared version target again, the README included.
	out, err = sourceMaster(t, dir, "", "", "_release_validate_prepared v1.2.3 'AC29 readme'")
	if err != nil || strings.Contains(out, "prepared readmeUsage") {
		t.Fatalf("release validation rejected the prepared README: %v: %s", err, out)
	}
}

func TestPrepRejectsReadmeWithoutMatchingUsageLine(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, readme, found string }{
		{name: "no usage heading", readme: "# widget\n\nIntro.\n\n```text\nwidget v1.0.0\n```\n"},
		{name: "no text block", readme: "# widget\n\n### Usage\n\nRun widget v1.0.0.\n"},
		{name: "foreign version", readme: "# widget\n\n### Usage\n\n```text\nwidget v9.9.9\n```\n", found: "widget v9.9.9"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir, readme := writeUsageFixture(t, tc.readme)
			want := `prep: cmd/widget/README.md '### Usage' text block must open with "widget v1.0.0" (found "` + tc.found + `"); paste the plain help output there and retry`
			for _, args := range [][]string{
				{"./build.sh", "prep", "--dry-run", "v1.2.3", "AC29 readme"},
				{"./build.sh", "prep", "v1.2.3", "AC29 readme"},
			} {
				if out, err := run(t, dir, "", args...); err == nil || !strings.Contains(out, want) {
					t.Fatalf("%v accepted an unmatchable README: %v: %s", args[1:], err, out)
				}
			}
			if string(mustRead(t, readme)) != tc.readme {
				t.Fatal("refused prep changed the README")
			}
		})
	}
}

func TestBinaryProvenance(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o644)
	gitCommitAll(t, dir)
	for _, tc := range []struct{ name, revision, modified, want string }{
		{"committed HEAD", "$(git rev-parse HEAD)", "false", ""},
		{"other revision", "0000000", "false", "does not identify committed HEAD"},
		{"dirty build", "$(git rev-parse HEAD)", "true", "build information is dirty"},
	} {
		fakeGo := "#!/bin/bash\n[ \"$1\" = version ] || exit 1\nprintf 'path\\twidget\\nbuild\\tvcs.revision=%s\\nbuild\\tvcs.modified=" + tc.modified + "\\n' \"" + tc.revision + "\"\n"
		bin := fakeBinDir(t, map[string]string{"go": fakeGo})
		out, err := sourceMaster(t, dir, "", bin, `_validate_binary_provenance ./widget "$(git rev-parse HEAD)" fixture`)
		if (err != nil) != (tc.want != "") || !strings.Contains(out, tc.want) {
			t.Fatalf("%s: err=%v, want %q:\n%s", tc.name, err, tc.want, out)
		}
	}
}
