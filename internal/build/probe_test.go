package build

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Only the gavel utility in gavel's own build accepts the +dirty label that a
// changed checkout prints.
func TestVersionMatches(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		out, utility string
		worktree     bool
		ok           bool
	}{
		{"gavel v1.2.3\n", "gavel", true, true},
		{"gavel v1.2.3+dirty\n", "gavel", true, true},
		{"gavel v1.2.3+x\n", "gavel", true, false},
		{"gavel v1.2.3-dirty\n", "gavel", true, false},
		{"gavel v1.2.3+dirty", "gavel", true, false},
		{"gavel v1.2.3+dirty\n", "gavel", false, false},
		{"w v1.2.3\n", "w", true, true},
		{"w v1.2.3+dirty\n", "w", true, false},
		{"w v1.2.3+dirty\n", "w", false, false},
	} {
		want := tc.utility + " v1.2.3"
		if got := versionMatches(tc.out, tc.utility, want, tc.worktree); got != tc.ok {
			t.Errorf("versionMatches(%q, %q, %q, %v) = %v", tc.out, tc.utility, want, tc.worktree, got)
		}
	}
}

// conformingHelp is help that every rule accepts for widget v1.2.3.
const conformingHelp = "widget v1.2.3\nShape widgets\nexample.com/widget\n\nUsage\n  widget [options]\n\n" +
	"Options\n  -v, --version   print executable version\n  -h, -?, --help  show this help\n"

// TestHelpDefects runs the help check on a stub utility for each help rule,
// and leaves no probe folder behind.
func TestHelpDefects(t *testing.T) {
	t.Parallel()
	// The stub prints the file help for -h, -? and --help, and help-q in
	// place of it for -? when that file exists.
	const helpStub = "#!/bin/sh\nd=$(dirname \"$0\")\ncase \"${1:-}\" in\n" +
		"'-?') [ -f \"$d/help-q\" ] && exec cat \"$d/help-q\"; exec cat \"$d/help\" ;;\n" +
		"-h|--help) exec cat \"$d/help\" ;;\nesac\nexit 2\n"
	swap := func(old, new string) string { return strings.Replace(conformingHelp, old, new, 1) }
	for _, tc := range []struct {
		name, module, help, helpQ, readme, stub, want string
	}{
		{name: "conforming", help: conformingHelp},
		{name: "matching README", help: conformingHelp, readme: "# widget\n\nIntro.\n\n### Usage\n\n```text\n" + conformingHelp + "```\n"},
		{name: "URL sub-path", help: swap("example.com/widget\n", "example.com/widget/tree/main/cmd/widget\n")},
		{name: "module major-version suffix", module: "example.com/widget/v2", help: conformingHelp},
		{name: "Commands and Examples in order", help: swap("Options\n", "Commands\n  run  run it\n\nOptions\n") + "\nExamples\n  widget run\n"},
		{name: "non-zero exit", stub: "#!/bin/sh\nexit 3\n", want: "utility widget: -h exited 3 or wrote to stderr"},
		{name: "stderr output", stub: "#!/bin/sh\nprintf 'noise\\n' >&2\n", want: "utility widget: -h exited 0 or wrote to stderr"},
		{name: "differing output", help: conformingHelp, helpQ: conformingHelp + "extra\n", want: "utility widget: -h, -?, and --help print different help"},
		{name: "escape sequence", help: swap("widget v1.2.3", "\x1b[1mwidget\x1b[0m v1.2.3"), want: "help carries an escape sequence without a terminal"},
		{name: "wrong line 1", help: swap("widget v1.2.3", "widget 1.2.3"), want: "help line 1 must be exactly 'widget v1.2.3'"},
		{name: "description with period", help: swap("Shape widgets\n", "Shape widgets.\n"), want: "help line 2 must be a one-line description with no trailing period"},
		{name: "URL outside module", help: swap("example.com/widget\n", "example.com/other\n"),
			want: "help line 3 must be the utility's URL without a scheme: example.com/widget or example.com/widget/<path>"},
		{name: "URL with scheme", help: swap("example.com/widget\n", "https://example.com/widget\n"), want: "help line 3 must be the utility's URL without a scheme"},
		{name: "URL sub-path with trailing text", help: swap("example.com/widget\n", "example.com/widget/docs and more\n"), want: "help line 3 must carry the URL alone with no scheme"},
		{name: "missing blank line 4", help: swap("\n\nUsage", "\nUsage"), want: "help line 4 must be blank and line 5 must be Usage"},
		{name: "missing Usage", help: swap("Usage\n", "Synopsis\n"), want: "help line 4 must be blank and line 5 must be Usage"},
		{name: "Notes heading", help: conformingHelp + "\nNotes\n  keep\n", want: "heading Notes: Usage appears once; Overview belongs in the README and Notes in arch.md Behavior"},
		{name: "text outside a section", help: conformingHelp + "\nSee also the manual\n", want: "help text outside a section: See also the manual"},
		{name: "second utility-specific section", help: conformingHelp + "\nCheatsheet\n  a\n\nTips\n  b\n", want: "second utility-specific section Tips; at most one is allowed"},
		{name: "Examples not last", help: conformingHelp + "\nExamples\n  widget\n\nCheatsheet\n  a\n", want: "section Cheatsheet is out of order"},
		{name: "missing Options", help: "widget v1.2.3\nShape widgets\nexample.com/widget\n\nUsage\n  widget [options]\n", want: "help has no Options section"},
		{name: "README block differs", help: conformingHelp, readme: "# widget\n\n### Usage\n\n```text\nwidget v1.2.3\n```\n",
			want: "utility widget: cmd/widget/README.md '### Usage' text block differs from the help"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir, tool, tmp := t.TempDir(), t.TempDir(), t.TempDir()
			stub := tc.stub
			if stub == "" {
				stub = helpStub
			}
			files := map[string]string{"help": tc.help}
			if tc.helpQ != "" {
				files["help-q"] = tc.helpQ
			}
			writeFiles(t, tool, files)
			compiled := filepath.Join(tool, "compiled")
			if err := os.WriteFile(compiled, []byte(stub), 0o755); err != nil {
				t.Fatal(err)
			}
			if tc.readme != "" {
				writeFiles(t, dir, map[string]string{"cmd/widget/README.md": tc.readme})
			}
			module := tc.module
			if module == "" {
				module = "example.com/widget"
			}
			// The release passes the go.mod module path without its /vN suffix.
			writeFiles(t, dir, map[string]string{"go.mod": "module " + module + "\n\ngo 1.22\n"})
			b := newBuilder(dir, &bytes.Buffer{}, &bytes.Buffer{})
			b.setenv("TMPDIR", tmp)
			err := b.validateHelp(compiled, "widget", "1.2.3", goModule(dir, true), "cmd/widget/README.md", false)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if left, _ := filepath.Glob(filepath.Join(tmp, "gavel-help.*")); len(left) != 0 {
				t.Fatalf("help probe folder remains: %v", left)
			}
		})
	}
}

// TestVersionProbeStatus reports the status a shell would for a utility that
// is missing, cannot run, or ends on a signal, and gives the utility no input.
func TestVersionProbeStatus(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, script string
		mode         os.FileMode
		want         string
	}{
		{"missing", "", 0, "utility widget: --version failed with exit status 127; implement --version to print widget v1.2.3"},
		{"not executable", "#!/bin/sh\necho widget v1.2.3\n", 0o644, "utility widget: --version failed with exit status 126; implement --version to print widget v1.2.3"},
		{"signal", "#!/bin/sh\nkill -TERM $$\n", 0o755, "utility widget: --version failed with exit status 143; implement --version to print widget v1.2.3"},
		{"exit status", "#!/bin/sh\nexit 7\n", 0o755, "utility widget: --version failed with exit status 7; implement --version to print widget v1.2.3"},
		{"no input", "#!/bin/sh\nread line && exit 9\necho widget v1.2.3\n", 0o755, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			binary := filepath.Join(dir, "widget")
			if tc.mode != 0 {
				if err := os.WriteFile(binary, []byte(tc.script), tc.mode); err != nil {
					t.Fatal(err)
				}
			}
			var stdout, stderr bytes.Buffer
			b := fixtureBuilder(dir, []string{"TMPDIR=" + t.TempDir(), "PATH=/usr/bin:/bin"}, &stdout, &stderr)
			got := ""
			if err := b.validateVersion(binary, "widget", "1.2.3"); err != nil {
				got = err.Error()
			}
			if got != tc.want || stdout.Len()+stderr.Len() != 0 {
				t.Fatalf("got %q, want %q; output %q%q", got, tc.want, stdout.String(), stderr.String())
			}
		})
	}
}
