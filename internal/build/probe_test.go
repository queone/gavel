package build

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// TestRegular keeps a failed Stat's own error, so a reader of a valid file
// is never told it is not a regular file; only a file that is not regular
// gets errNotRegular.
func TestRegular(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"file": "x\n"})
	file, err := os.Stat(filepath.Join(dir, "file"))
	if err != nil {
		t.Fatal(err)
	}
	folder, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	failed := errors.New("stat failed")
	if got := regular(nil, failed); got != failed {
		t.Fatalf("failed Stat: %v", got)
	}
	if got := regular(folder, nil); got != errNotRegular {
		t.Fatalf("folder: %v", got)
	}
	if got := regular(file, nil); got != nil {
		t.Fatalf("regular file: %v", got)
	}
}

// emptyNote is how a probe's message ends when its utility did not run cleanly.
const emptyNote = "; the probe runs in an empty folder with only HOME, TMPDIR and PATH set, each to that folder"

// recorderName is the name of a link to the test binary. Run through that
// link, the binary is a utility that records what each probe run gives it. A
// shell script cannot stand in: a shell adds variables of its own.
const recorderName = "probe-recorder"

func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) == recorderName {
		recordProbe()
	}
	os.Exit(m.Run())
}

// recordProbe adds one line to the file beside the link: the flag, the
// working folder, the number of entries in it, whether HOME, TMPDIR and PATH
// each name that folder, and the name of every variable. It then answers as
// widget v1.2.3 does. It ends without the exit hooks of a test binary, which
// can write to standard error.
func recordProbe() {
	cwd, _ := os.Getwd()
	entries, err := os.ReadDir(".")
	here, _ := os.Stat(".")
	same := err == nil
	var names []string
	for _, entry := range os.Environ() {
		name, value, _ := strings.Cut(entry, "=")
		names = append(names, name)
		if info, err := os.Stat(value); err != nil || !os.SameFile(info, here) {
			same = false
		}
	}
	slices.Sort(names)
	line := fmt.Sprintf("%s\t%s\t%d\t%t\t%s\n", os.Args[1], cwd, len(entries), same, strings.Join(names, ","))
	file, err := os.OpenFile(os.Args[0]+".log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_, err = file.WriteString(line)
		file.Close()
	}
	if err != nil {
		syscall.Exit(3)
	}
	if os.Args[1] == "--version" {
		os.Stdout.WriteString("widget v1.2.3\n")
	} else {
		os.Stdout.WriteString(conformingHelp)
	}
	syscall.Exit(0)
}

// TestProbeRoom checks what a utility gets in each of the four runs of the
// probes: a folder of its own that is empty and is no part of the package,
// and the variables HOME, TMPDIR and PATH alone, each naming that folder. The
// build removes the folders.
func TestProbeRoom(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, stack := range []string{"go", "swift"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			dir, tool, tmp := t.TempDir(), t.TempDir(), t.TempDir()
			recorder := filepath.Join(tool, recorderName)
			if err := os.Symlink(exe, recorder); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			b := fixtureBuilder(dir, []string{"TMPDIR=" + tmp, "PATH=/usr/bin:/bin", "HOME=" + dir, "XDG_CONFIG_HOME=" + dir,
				"PROBE_TOKEN=secret"}, &stdout, &stderr)
			b.stack = stack
			module := "example.com/widget"
			if stack == "swift" {
				module = ""
			}
			if err := b.validateVersion(recorder, "widget", "1.2.3"); err != nil {
				t.Fatal(err)
			}
			if err := b.validateHelp(recorder, "widget", "1.2.3", module, "", false); err != nil {
				t.Fatal(err)
			}
			root, err := physical(dir)
			if err != nil {
				t.Fatal(err)
			}
			log, err := os.ReadFile(recorder + ".log")
			if err != nil {
				t.Fatal(err)
			}
			var flags []string
			seen := map[string]bool{}
			for line := range strings.Lines(string(log)) {
				fields := strings.Split(strings.TrimSuffix(line, "\n"), "\t")
				if len(fields) != 5 {
					t.Fatalf("record %q", line)
				}
				flag, cwd := fields[0], fields[1]
				flags = append(flags, flag)
				if fields[2] != "0" || fields[3] != "true" || fields[4] != "HOME,PATH,TMPDIR" {
					t.Errorf("%s: %s entries, the three name the folder: %s, variables %s", flag, fields[2], fields[3], fields[4])
				}
				if seen[cwd] || cwd == root || strings.HasPrefix(cwd, root+"/") {
					t.Errorf("%s ran in %s, which is the package's or another run's", flag, cwd)
				}
				seen[cwd] = true
				if _, err := os.Lstat(cwd); !os.IsNotExist(err) {
					t.Errorf("%s: the folder %s remains", flag, cwd)
				}
			}
			if !slices.Equal(flags, []string{"--version", "-h", "-?", "--help"}) {
				t.Fatalf("runs %q", flags)
			}
			if left, _ := filepath.Glob(filepath.Join(tmp, "*")); len(left) != 0 || stdout.Len()+stderr.Len() != 0 {
				t.Fatalf("left %v, output %q%q", left, stdout.String(), stderr.String())
			}
		})
	}
}

// TestProbeActs runs the help probe on a utility that ignores -h and acts: it
// writes in its home, in its working folder and in the config folder that its
// environment names, then runs git. The caller's home, config folder and
// package stay as they were, the utility sees neither the config variable nor
// a token, and finds no git, so the probe fails and says where it ran.
func TestProbeActs(t *testing.T) {
	t.Parallel()
	const acting = "#!/bin/sh\nd=${0%/*}\n[ \"${1:-}\" != --version ] || { echo widget v1.2.3; exit 0; }\n" +
		"printf '%s|%s' \"${XDG_CONFIG_HOME-unset}\" \"${PROBE_TOKEN-unset}\" >\"$d/seen\"\n" +
		": >\"$HOME/home-marker\"\n: >work-marker\n" +
		"[ -z \"${XDG_CONFIG_HOME-}\" ] || : >\"$XDG_CONFIG_HOME/config-marker\"\n" +
		"git --version >/dev/null\nstatus=$?\nprintf '%s' \"$status\" >\"$d/status\"\nexit \"$status\"\n"
	home, config, dir, tool, tmp := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	binary := filepath.Join(tool, "widget")
	if err := os.WriteFile(binary, []byte(acting), 0o755); err != nil {
		t.Fatal(err)
	}
	// The build's PATH holds a git that runs, so only the probe's PATH hides it.
	programs := t.TempDir()
	if err := os.WriteFile(filepath.Join(programs, "git"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	b := fixtureBuilder(dir, []string{"TMPDIR=" + tmp, "PATH=" + programs, "HOME=" + home, "XDG_CONFIG_HOME=" + config,
		"PROBE_TOKEN=secret"}, &stdout, &stderr)
	if err := b.validateVersion(binary, "widget", "1.2.3"); err != nil {
		t.Fatal(err)
	}
	err := b.validateHelp(binary, "widget", "1.2.3", "example.com/widget", "", false)
	if want := "utility widget: -h exited 127 or wrote to stderr; print the help on stdout and exit 0" + emptyNote; err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
	if seen, status := readText(filepath.Join(tool, "seen")), readText(filepath.Join(tool, "status")); seen != "unset|unset" || status != "127" {
		t.Fatalf("the utility saw %q and git ended with %q", seen, status)
	}
	for _, folder := range []string{home, config, dir, tmp} {
		if left := folderNames(t, folder); len(left) != 0 {
			t.Errorf("the run left %v", left)
		}
	}
}

// folderNames returns the name of each entry in dir. It reads the folder
// itself, so no character in its path is taken as a pattern.
func folderNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// TestProbeColon gives each probe a temporary folder whose path holds a
// colon. PATH would split that path into folders that are not empty, so
// neither probe starts the utility, each names the folder and TMPDIR, and
// nothing remains. The same utility passes both probes in a folder with no colon.
func TestProbeColon(t *testing.T) {
	t.Parallel()
	dir, tool := t.TempDir(), t.TempDir()
	marker := filepath.Join(tool, "ran")
	binary := filepath.Join(tool, "widget")
	const script = "#!/bin/sh\nprintf '%s\\n' \"$1\" >>\"${0%/*}/ran\"\n[ \"$1\" != --version ] || { echo widget v1.2.3; exit 0; }\n" +
		"/bin/cat <<'EOF'\n" + conformingHelp + "EOF\n"
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(t.TempDir(), "tmp:dir")
	if err := os.Mkdir(tmp, 0o755); err != nil {
		t.Fatal(err)
	}
	probes := func(tmp string) (output string, version, help error) {
		var stdout, stderr bytes.Buffer
		b := fixtureBuilder(dir, []string{"TMPDIR=" + tmp, "PATH=/usr/bin:/bin"}, &stdout, &stderr)
		version = b.validateVersion(binary, "widget", "1.2.3")
		help = b.validateHelp(binary, "widget", "1.2.3", "example.com/widget", "", false)
		return stdout.String() + stderr.String(), version, help
	}
	output, version, help := probes(tmp)
	const remedy = `" holds a colon, which PATH cannot carry; set TMPDIR to a path with no colon and rerun ./build.sh`
	for _, tc := range []struct {
		err          error
		kind, folder string
	}{{version, "version", "run"}, {help, "help", "run0"}} {
		start := "utility widget: cannot run the " + tc.kind + ` probe: its folder "` + tmp + "/gavel-" + tc.kind + "."
		if tc.err == nil || !strings.HasPrefix(tc.err.Error(), start) || !strings.HasSuffix(tc.err.Error(), "/"+tc.folder+remedy) {
			t.Errorf("%s probe: got %v", tc.kind, tc.err)
		}
	}
	if left := folderNames(t, tmp); exists(marker) || len(left) != 0 || output != "" {
		t.Fatalf("the utility ran %q, left %v, output %q", readText(marker), left, output)
	}
	if _, version, help := probes(t.TempDir()); version != nil || help != nil || readText(marker) != "--version\n-h\n-?\n--help\n" {
		t.Fatalf("a folder with no colon: %v, %v, ran %q", version, help, readText(marker))
	}
}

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
	// A probe gives the stub no PATH with a program on it, so it names cat in full.
	const helpStub = "#!/bin/sh\nd=${0%/*}\ncase \"${1:-}\" in\n" +
		"'-?') [ -f \"$d/help-q\" ] && exec /bin/cat \"$d/help-q\"; exec /bin/cat \"$d/help\" ;;\n" +
		"-h|--help) exec /bin/cat \"$d/help\" ;;\nesac\nexit 2\n"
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
		{"missing", "", 0, "utility widget: --version failed with exit status 127; implement --version to print widget v1.2.3" + emptyNote},
		{"not executable", "#!/bin/sh\necho widget v1.2.3\n", 0o644, "utility widget: --version failed with exit status 126; implement --version to print widget v1.2.3" + emptyNote},
		{"signal", "#!/bin/sh\nkill -TERM $$\n", 0o755, "utility widget: --version failed with exit status 143; implement --version to print widget v1.2.3" + emptyNote},
		{"exit status", "#!/bin/sh\nexit 7\n", 0o755, "utility widget: --version failed with exit status 7; implement --version to print widget v1.2.3" + emptyNote},
		{"stderr", "#!/bin/sh\necho widget v1.2.3\necho noise >&2\n", 0o755, "utility widget: --version wrote diagnostics to stderr; write only widget v1.2.3 to stdout" + emptyNote},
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
