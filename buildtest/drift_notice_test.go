package buildtest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeNoticeGavel records each call with its physical working folder and
// prints noise to stderr and to descriptor 3, which must not reach the build.
const fakeNoticeGavel = `#!/bin/sh
printf 'gavel %s %s\n' "$(pwd -P)" "$*" >>"$TRACE"
printf 'probe noise\n' >&2
printf 'probe descriptor 3\n' >&3 2>/dev/null
case "$1" in
version) printf '%b' "$FAKE_VERSION"; exit "${FAKE_VERSION_STATUS:-0}" ;;
drift) printf '%b' "$FAKE_DRIFT"; exit "${FAKE_DRIFT_STATUS:-0}" ;;
esac
exit 9
`

// fakeTr forwards to the system tr, writes to descriptor 3, and exits 1, so
// neither its status nor its writes may reach the build.
const fakeTr = "#!/bin/sh\n/usr/bin/tr \"$@\"\nprintf 'tr descriptor 3\\n' >&3 2>/dev/null\nexit 1\n"

// fakeNetwork records any network tool the check would start.
const fakeNetwork = "#!/bin/sh\nprintf 'network %s\\n' \"$0\" >>\"$TRACE\"\nexit 1\n"

// noticeHarness sources a master, replaces each command handler with a stub
// that records its arguments, writes to both streams and returns
// HANDLER_STATUS, and then runs main.
const noticeHarness = `source ./build.sh
_stub() { printf 'handler %s\n' "$*" >>"$TRACE"; printf 'handler out\n'; printf 'handler err\n' >&2; return "$HANDLER_STATUS"; }
build_launch() { _stub build_launch "$@"; }
build_main() { _stub build_main "$@"; }
prep_main() { _stub prep_main "$@"; }
rel_main() { _stub rel_main "$@"; }
main "$@"
`

func ownership(version string) string {
	return "# AGENTS.md\n\n`gavel` v" + version + " owns the text above `## Project Rules` in `AGENTS.md`, the text above\n" +
		"`## Project Practices` in guides, and all of `build.sh` and `gavel/ac-template.md`.\n\n## Roles\n\n## Project Rules\n"
}

type noticeCase struct {
	name    string
	folder  string            // the project folder's name
	files   map[string]string // the project's files besides build.sh
	gavel   bool              // a gavel is on PATH
	version string            // its version reply
	vstatus string
	drift   string
	dstatus string
	calls   []string // the gavel calls, in order
	notice  string   // the expected notice line, or ""
	locked  string   // a project file no one may read
	env     []string // more variables for the script
	succeed bool     // the handler returns 0, not 3
	tr      bool     // fakeTr comes first on PATH
}

// runNotice runs master in a new project for c with args, and checks the
// gavel calls, the notice, the handler call, and that the handler's output
// and status pass through unchanged.
func runNotice(t *testing.T, master []byte, c noticeCase, call string, args ...string) {
	t.Helper()
	if c.locked != "" && os.Geteuid() == 0 {
		t.Skip("root reads a file whatever its mode")
	}
	folder := c.folder
	if folder == "" {
		folder = "project"
	}
	dir := filepath.Join(t.TempDir(), folder)
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), master, 0o755)
	for name, body := range c.files {
		mode := os.FileMode(0o644)
		if name == c.locked {
			mode = 0
		}
		writeBuildFixture(t, filepath.Join(dir, name), []byte(body), mode)
	}
	trace := filepath.Join(t.TempDir(), "trace")
	writeBuildFixture(t, trace, nil, 0o644)
	tools := map[string]string{"curl": fakeNetwork, "wget": fakeNetwork, "ssh": fakeNetwork, "nc": fakeNetwork, "git": fakeNetwork, "go": fakeNetwork}
	if c.gavel {
		tools["gavel"] = fakeNoticeGavel
	}
	if c.tr {
		tools["tr"] = fakeTr
	}
	vstatus, dstatus := c.vstatus, c.dstatus
	if vstatus == "" {
		vstatus = "0"
	}
	if dstatus == "" {
		dstatus = "0"
	}
	cmd := exec.Command(bash5, append([]string{"-c", noticeHarness, "bash"}, args...)...)
	cmd.Dir = dir
	status := 3
	if c.succeed {
		status = 0
	}
	cmd.Env = append(environWithout(t, "PATH", sandboxMarker), "NO_COLOR=1", "TERM=dumb", "TRACE="+trace,
		"FAKE_VERSION="+c.version, "FAKE_VERSION_STATUS="+vstatus, "FAKE_DRIFT="+c.drift, "FAKE_DRIFT_STATUS="+dstatus,
		"HANDLER_STATUS="+strconv.Itoa(status), "PATH="+fakeBinDir(t, tools)+":/usr/bin:/bin")
	cmd.Env = append(cmd.Env, c.env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	got := 0
	if exit, ok := err.(*exec.ExitError); ok {
		got = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	if got != status {
		t.Fatalf("status %d, want the handler's %d:\n%s%s", got, status, stdout.String(), stderr.String())
	}
	wantErr := "handler err\n"
	if c.notice != "" {
		wantErr = c.notice + "\n" + wantErr
	}
	if stdout.String() != "handler out\n" || stderr.String() != wantErr {
		t.Fatalf("stdout %q, stderr %q, want stderr %q", stdout.String(), stderr.String(), wantErr)
	}
	physical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := ""
	for _, probe := range c.calls {
		want += "gavel " + physical + " " + probe + "\n"
	}
	want += "handler " + call + "\n"
	if got := string(mustRead(t, trace)); got != want {
		t.Fatalf("trace:\n%s\nwant:\n%s", got, want)
	}
}

const driftNotice = "build.sh: gavel v0.10.0 on PATH finds drift in this project, which has gavel v0.9.9; ask the Director about gavel update"

// drifted is a newer gavel that reports two files and exits 1.
var drifted = noticeCase{
	files: map[string]string{"AGENTS.md": ownership("0.9.9")}, gavel: true, version: `gavel v0.10.0\n`,
	drift: `Checking against gavel v0.10.0\ndrift /p/AGENTS.md\ndrift /p/build.sh\n`, dstatus: "1",
	calls: []string{"version", "drift"}, notice: driftNotice,
}

// with returns drifted changed by edit.
func with(name string, edit func(*noticeCase)) noticeCase {
	c := drifted
	c.files = map[string]string{"AGENTS.md": ownership("0.9.9")}
	c.name = name
	edit(&c)
	return c
}

// TestDriftNotice runs each master's check before a stubbed handler.
func TestDriftNotice(t *testing.T) {
	t.Parallel()
	versionOnly := []string{"version"}
	gavelTree := map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module github.com/queone/gavel\n\ngo 1.27\n", "cmd/gavel/main.go": "package main\n"}
	adopter := map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module example.com/gavel\n\ngo 1.27\n", "cmd/gavel/main.go": "package main\n"}
	cases := []noticeCase{
		with("newer gavel finds drift", func(*noticeCase) {}),
		with("newer major", func(c *noticeCase) {
			c.files["AGENTS.md"] = ownership("0.10.0")
			c.version = `gavel v1.0.0\n`
			c.notice = "build.sh: gavel v1.0.0 on PATH finds drift in this project, which has gavel v0.10.0; ask the Director about gavel update"
		}),
		with("adopter named gavel", func(c *noticeCase) { c.folder, c.files = "gavel", adopter }),
		with("renamed gavel checkout", func(c *noticeCase) { c.folder, c.files, c.calls, c.notice = "renamed", gavelTree, nil, "" }),
		with("no binary", func(c *noticeCase) { c.gavel, c.calls, c.notice = false, nil, "" }),
		with("no AGENTS.md", func(c *noticeCase) { c.files, c.calls, c.notice = nil, nil, "" }),
		with("invalid ownership line", func(c *noticeCase) {
			c.files["AGENTS.md"] = ownership("0.09.9")
			c.calls, c.notice = nil, ""
		}),
		with("ownership line only in local rules", func(c *noticeCase) {
			c.files["AGENTS.md"] = "# AGENTS.md\n\n## Project Rules\n\n`gavel` v0.9.9 owns the text above\n"
			c.calls, c.notice = nil, ""
		}),
		with("equal binary", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.9.9\n`, versionOnly, "" }),
		with("older binary compared as numbers", func(c *noticeCase) {
			c.files["AGENTS.md"] = ownership("0.10.0")
			c.version, c.calls, c.notice = `gavel v0.9.10\n`, versionOnly, ""
		}),
		with("clean drift", func(c *noticeCase) { c.drift, c.dstatus, c.notice = `Checking against gavel v0.10.0\n`, "0", "" }),
		with("failed version", func(c *noticeCase) { c.vstatus, c.calls, c.notice = "2", versionOnly, "" }),
		with("malformed version", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel 0.10.0\n`, versionOnly, "" }),
		// A build from a changed checkout is not a release, so the notice ignores it.
		with("newer dirty build", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0+dirty\n`, versionOnly, "" }),
		with("version with a second line", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0\nextra\n`, versionOnly, "" }),
		with("exit 1 without a file", func(c *noticeCase) { c.drift, c.notice = `Checking against gavel v0.10.0\n`, "" }),
		with("exit 2 after a file", func(c *noticeCase) { c.dstatus, c.notice = "2", "" }),
		with("drift line without a file", func(c *noticeCase) { c.drift, c.notice = `Checking against gavel v0.10.0\ndrift \n`, "" }),
		with("version reply with a NUL byte", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0\0\n`, versionOnly, "" }),
		with("unreadable AGENTS.md", func(c *noticeCase) { c.locked, c.calls, c.notice = "AGENTS.md", nil, "" }),
		with("unreadable go.mod", func(c *noticeCase) {
			c.files, c.locked = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module example.com/m\n", "cmd/gavel/main.go": "package main\n"}, "go.mod"
		}),
		with("bare module line", func(c *noticeCase) {
			c.files = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module\n", "cmd/gavel/main.go": "package main\n"}
		}),
		with("renamed checkout with a quoted CRLF module path", func(c *noticeCase) {
			c.folder, c.calls, c.notice = "renamed", nil, ""
			c.files = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module \"github.com/queone/gavel\"\r\n", "cmd/gavel/main.go": "package main\n"}
		}),
		with("version reply with an extra blank line", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0\n\n`, versionOnly, "" }),
		with("version reply without a newline", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0`, versionOnly, "" }),
		with("drift reply with a NUL byte", func(c *noticeCase) { c.drift, c.notice = `dri\0ft x\n`, "" }),
		with("drift reply with a NUL byte for the file", func(c *noticeCase) { c.drift, c.notice = `drift \0\n`, "" }),
		with("notice through a failing tr", func(c *noticeCase) { c.tr = true }),
		with("exit 2 through a failing tr", func(c *noticeCase) { c.tr, c.dstatus, c.notice = true, "2", "" }),
		with("module path with one quote", func(c *noticeCase) {
			c.folder = "renamed"
			c.files = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module \"github.com/queone/gavel\n", "cmd/gavel/main.go": "package main\n"}
		}),
		with("CRLF ownership line", func(c *noticeCase) { c.files["AGENTS.md"] = strings.ReplaceAll(ownership("0.9.9"), "\n", "\r\n") }),
		with("CRLF ownership line only in local rules", func(c *noticeCase) {
			c.files["AGENTS.md"] = "# AGENTS.md\r\n\r\n## Project Rules\r\n\r\n`gavel` v0.9.9 owns the text above\r\n"
			c.calls, c.notice = nil, ""
		}),
		with("ownership line without a final newline", func(c *noticeCase) {
			c.files["AGENTS.md"] = "# AGENTS.md\n\n`gavel` v0.9.9 owns the text above"
		}),
		with("renamed checkout with a one-line go.mod", func(c *noticeCase) {
			c.folder, c.calls, c.notice = "renamed", nil, ""
			c.files = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module github.com/queone/gavel", "cmd/gavel/main.go": "package main\n"}
		}),
		with("numbers past 64 bits", func(c *noticeCase) {
			c.files["AGENTS.md"] = ownership("1.0.0")
			c.version = `gavel v9223372036854775808.0.0\n`
			c.notice = "build.sh: gavel v9223372036854775808.0.0 on PATH finds drift in this project, which has gavel v1.0.0; ask the Director about gavel update"
		}),
		with("older past 64 bits", func(c *noticeCase) {
			c.files["AGENTS.md"] = ownership("9223372036854775808.0.0")
			c.version, c.calls, c.notice = `gavel v1.0.0\n`, versionOnly, ""
		}),
		with("exported shell function named gavel", func(c *noticeCase) {
			c.gavel, c.calls, c.notice = false, nil, ""
			c.env = []string{"BASH_FUNC_gavel%%=() { printf 'gavel function\\n' >>\"$TRACE\"; printf 'gavel v0.10.0\\ndrift x\\n'; return 1; }"}
		}),
		with("handler succeeds", func(c *noticeCase) { c.succeed = true }),
	}
	eachMaster(t, func(t *testing.T, stack string, master []byte) {
		build := "build_main"
		if stack == "go" || stack == "rust" || stack == "swift" {
			build = "build_launch"
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				runNotice(t, master, c, build)
			})
		}
		for _, args := range [][]string{nil, {"-h"}, {"--markdown"}, {"-v"}, {"prep", "v1.2.3", "Ship it"}, {"v1.2.3", "Ship it", "--tree=abc"}} {
			call := strings.TrimSpace(build + " " + strings.Join(args, " "))
			switch {
			case len(args) > 0 && args[0] == "prep":
				call = "prep_main " + strings.Join(args[1:], " ")
			case len(args) > 0 && args[0] == "v1.2.3":
				call = "rel_main " + strings.Join(args, " ")
			}
			t.Run("dispatch "+call, func(t *testing.T) {
				t.Parallel()
				runNotice(t, master, drifted, call, args...)
			})
		}
	})
}
