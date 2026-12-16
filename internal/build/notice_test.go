package build

import (
	"bytes"
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// fakeNoticeGavel records each call with its physical working folder and
// prints noise to stderr, which must not reach the build.
const fakeNoticeGavel = `#!/bin/sh
printf 'gavel %s %s\n' "$(pwd -P)" "$*" >>"$TRACE"
printf 'probe noise\n' >&2
case "$1" in
version)
	printf '%b' "$FAKE_VERSION"
	[ "$FAKE_VERSION_STATUS" != kill ] || kill -9 $$
	exit "${FAKE_VERSION_STATUS:-0}" ;;
drift) printf '%b' "$FAKE_DRIFT"; exit "${FAKE_DRIFT_STATUS:-0}" ;;
esac
exit 9
`

// fakeNetwork records any network tool the check would start.
const fakeNetwork = "#!/bin/sh\nprintf 'network %s\\n' \"$0\" >>\"$TRACE\"\nexit 1\n"

func ownership(version string) string {
	return "# AGENTS.md\n\n`gavel` v" + version + " owns the text above `## Project Rules` in `AGENTS.md`, the text above\n" +
		"`## Project Practices` in guides, and all of `build.sh` and `gavel/ac-template.md`.\n\n## Roles\n\n## Project Rules\n"
}

type noticeCase struct {
	name    string
	folder  string            // the project folder's name
	files   map[string]string // the project's files
	gavel   bool              // a gavel is on PATH
	version string            // its version reply
	vstatus string
	drift   string
	dstatus string
	calls   []string          // the gavel calls, in order
	notice  string            // the expected notice line, or ""
	locked  string            // a project file no one may read
	fifo    string            // a project file that is a named pipe with no writer
	hidden  bool              // an earlier gavel on PATH that only group and others may run
	tools   map[string]string // executable files in the project
	path    string            // the PATH, with BIN for the fake tools and DIR for the project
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

// noticeFixture makes the project for c and returns its folder, the trace
// file and the build's environment.
func noticeFixture(t *testing.T, c noticeCase) (dir, trace string, env []string) {
	t.Helper()
	folder := c.folder
	if folder == "" {
		folder = "project"
	}
	dir = filepath.Join(t.TempDir(), folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, c.files)
	if c.locked != "" {
		if err := os.Chmod(filepath.Join(dir, c.locked), 0); err != nil {
			t.Fatal(err)
		}
	}
	if c.fifo != "" {
		if err := syscall.Mkfifo(filepath.Join(dir, c.fifo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	trace = filepath.Join(t.TempDir(), "trace")
	writeFiles(t, filepath.Dir(trace), map[string]string{"trace": ""})
	bin := t.TempDir()
	tools := map[string]string{"curl": fakeNetwork, "wget": fakeNetwork, "ssh": fakeNetwork, "nc": fakeNetwork, "git": fakeNetwork, "go": fakeNetwork}
	if c.gavel {
		tools["gavel"] = fakeNoticeGavel
	}
	for name, body := range tools {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range c.tools {
		writeFiles(t, dir, map[string]string{name: body})
		if err := os.Chmod(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// No system folder is on PATH, so no host gavel can answer a probe.
	path := strings.NewReplacer("BIN", bin, "DIR", dir).Replace(cmp.Or(c.path, "BIN"))
	if c.hidden {
		hidden := t.TempDir()
		if err := os.WriteFile(filepath.Join(hidden, "gavel"), []byte(fakeNetwork), 0o011); err != nil {
			t.Fatal(err)
		}
		path = hidden + ":" + path
	}
	vstatus, dstatus := c.vstatus, c.dstatus
	if vstatus == "" {
		vstatus = "0"
	}
	if dstatus == "" {
		dstatus = "0"
	}
	return dir, trace, []string{"PATH=" + path, "HOME=" + t.TempDir(), "NO_COLOR=1", "TERM=dumb", "TRACE=" + trace,
		"FAKE_VERSION=" + c.version, "FAKE_VERSION_STATUS=" + vstatus, "FAKE_DRIFT=" + c.drift, "FAKE_DRIFT_STATUS=" + dstatus}
}

// wantTrace is the trace of c's gavel calls in dir.
func wantTrace(t *testing.T, dir string, calls []string) string {
	t.Helper()
	physical, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := ""
	for _, probe := range calls {
		want += "gavel " + physical + " " + probe + "\n"
	}
	return want
}

// TestDriftNotice runs the notice in a new project for each case and checks
// the gavel calls and the notice, the only output.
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
		with("clean drift", func(c *noticeCase) { c.dstatus, c.notice = "0", "" }),
		with("failed version", func(c *noticeCase) { c.vstatus, c.calls, c.notice = "2", versionOnly, "" }),
		with("malformed version", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel 0.10.0\n`, versionOnly, "" }),
		// A build from a changed checkout is not a release, so the notice ignores it.
		with("newer dirty build", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0+dirty\n`, versionOnly, "" }),
		with("version with a second line", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0\nextra\n`, versionOnly, "" }),
		with("exit 1 without a file", func(c *noticeCase) { c.drift, c.notice = `Checking against gavel v0.10.0\n`, "" }),
		with("exit 2 after a file", func(c *noticeCase) { c.dstatus, c.notice = "2", "" }),
		with("drift line without a file", func(c *noticeCase) { c.drift, c.notice = `Checking against gavel v0.10.0\ndrift \n`, "" }),
		with("drift line without a newline", func(c *noticeCase) { c.drift = `drift /p/build.sh` }),
		with("version reply with a NUL byte", func(c *noticeCase) { c.version, c.calls, c.notice = `gavel v0.10.0\0\n`, versionOnly, "" }),
		with("unreadable AGENTS.md", func(c *noticeCase) { c.locked, c.calls, c.notice = "AGENTS.md", nil, "" }),
		with("unreadable go.mod", func(c *noticeCase) {
			c.files, c.locked = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module github.com/queone/gavel\n", "cmd/gavel/main.go": "package main\n"}, "go.mod"
		}),
		with("go.mod is a named pipe", func(c *noticeCase) {
			c.files, c.fifo = map[string]string{"AGENTS.md": ownership("0.9.9"), "cmd/gavel/main.go": "package main\n"}, "go.mod"
		}),
		with("AGENTS.md is a named pipe", func(c *noticeCase) { c.files, c.fifo, c.calls, c.notice = nil, "AGENTS.md", nil, "" }),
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
		// A lone quote is not a pair: the notice neither drops it nor the last byte.
		with("module path with one quote", func(c *noticeCase) {
			c.folder = "renamed"
			c.files = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module \"github.com/queone/gavel\n", "cmd/gavel/main.go": "package main\n"}
		}),
		with("module path with one quote and one more byte", func(c *noticeCase) {
			c.folder = "renamed"
			c.files = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module \"github.com/queone/gavelx\n", "cmd/gavel/main.go": "package main\n"}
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
		with("ownership line after a rules heading with two CRs", func(c *noticeCase) {
			c.files["AGENTS.md"] = "# AGENTS.md\n\n## Project Rules\r\r\n\n`gavel` v0.9.9 owns the text above\n"
		}),
		with("module word followed by a CR", func(c *noticeCase) {
			c.files = map[string]string{"AGENTS.md": ownership("0.9.9"), "go.mod": "module\r\nmodule github.com/queone/gavel\n", "cmd/gavel/main.go": "package main\n"}
			c.calls, c.notice = nil, ""
		}),
		with("version probe killed by a signal", func(c *noticeCase) { c.vstatus, c.calls, c.notice = "kill", versionOnly, "" }),
		// The system resolves "..", so an entry through a missing folder holds nothing.
		with("PATH entry through a missing folder", func(c *noticeCase) {
			c.tools, c.path = map[string]string{"decoy/gavel": fakeNetwork}, "DIR/missing/../decoy:BIN"
		}),
		with("relative PATH entry", func(c *noticeCase) {
			c.gavel, c.tools, c.path = false, map[string]string{"tools/gavel": fakeNoticeGavel}, "tools:BIN"
		}),
		// type -P skips a file this user cannot run and takes a later one.
		with("earlier gavel that this user cannot run", func(c *noticeCase) { c.hidden = true }),
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if (c.locked != "" || c.hidden) && os.Geteuid() == 0 {
				t.Skip("root reads and runs a file whatever its mode")
			}
			dir, trace, env := noticeFixture(t, c)
			var stdout, stderr bytes.Buffer
			fixtureBuilder(dir, env, &stdout, &stderr).driftNotice()
			want := ""
			if c.notice != "" {
				want = c.notice + "\n"
			}
			if stdout.String() != "" || stderr.String() != want {
				t.Fatalf("stdout %q, stderr %q, want stderr %q", stdout.String(), stderr.String(), want)
			}
			if got, want := readText(trace), wantTrace(t, dir, c.calls); got != want {
				t.Fatalf("trace:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// orderedLog holds the bytes of two streams in the order they were written.
// A tag marks each change of stream, so write sizes do not show.
type orderedLog struct {
	text strings.Builder
	last string
}

// streamLog writes one stream's bytes to log under tag.
type streamLog struct {
	tag string
	log *orderedLog
}

func (w streamLog) Write(p []byte) (int, error) {
	if len(p) > 0 && w.log.last != w.tag {
		w.log.text.WriteString(w.tag)
		w.log.last = w.tag
	}
	w.log.text.Write(p)
	return len(p), nil
}

// TestDriftNoticeFirst runs gavel build with a drifted gavel on PATH and
// again with none. The notice is the first output of either stream, and the
// rest of the output, in order, and the exit status stay the same. It covers
// help in each stack; the DOC build, prep help, and the prep and release
// refusals outside Git; flags DOC refuses; and the refusal of two manifests.
func TestDriftNoticeFirst(t *testing.T) {
	t.Parallel()
	manifests := map[string]map[string]string{
		"doc": nil, "go": {"go.mod": "module example.com/m\n\ngo 1.27\n"}, "rust": {"Cargo.toml": "[package]\nname = \"m\"\n"},
		"swift": {"Package.swift": "// swift-tools-version: 6.0\n"},
		"two":   {"go.mod": "module example.com/m\n\ngo 1.27\n", "Cargo.toml": "[package]\nname = \"m\"\n"},
	}
	type run struct {
		stack string
		args  []string
		code  int
	}
	runs := []run{{"go", []string{"-h"}, 0}, {"rust", []string{"-h"}, 0}, {"swift", []string{"-h"}, 0}, {"doc", []string{"-h"}, 0},
		{"doc", nil, 0}, {"doc", []string{"--markdown"}, 2}, {"doc", []string{"-v"}, 2}, {"doc", []string{"prep"}, 0},
		{"doc", []string{"prep", "v1.2.3", "Ship it"}, 1}, {"doc", []string{"v1.2.3", "Ship it", "--tree=abc"}, 1},
		{"two", nil, 1}}
	for _, r := range runs {
		t.Run(r.stack+" "+strings.Join(r.args, " "), func(t *testing.T) {
			t.Parallel()
			logs := make([]string, 2)
			for i, gavel := range []bool{true, false} {
				c := drifted
				c.files = map[string]string{"AGENTS.md": ownership("0.9.9")}
				maps.Copy(c.files, manifests[r.stack])
				c.gavel = gavel
				dir, trace, env := noticeFixture(t, c)
				var log orderedLog
				code := fixtureBuilder(dir, env, streamLog{"out:", &log}, streamLog{"err:", &log}).main("v1.0.0", append([]string{"v1.0.0"}, r.args...))
				if code != r.code {
					t.Fatalf("gavel on PATH %v: exit %d, want %d:\n%s", gavel, code, r.code, log.text.String())
				}
				logs[i] = log.text.String()
				calls := c.calls
				if !gavel {
					calls = nil
				}
				// The build's own steps may start the fake git; only the
				// gavel calls belong to the notice.
				var got strings.Builder
				for line := range strings.SplitAfterSeq(readText(trace), "\n") {
					if strings.HasPrefix(line, "gavel ") {
						got.WriteString(line)
					}
				}
				if want := wantTrace(t, dir, calls); got.String() != want {
					t.Fatalf("trace:\n%s\nwant:\n%s", got.String(), want)
				}
			}
			if logs[0] != "err:"+driftNotice+"\n"+strings.TrimPrefix(logs[1], "err:") {
				t.Fatalf("with the notice:\n%s\nwithout:\n%s", logs[0], logs[1])
			}
		})
	}
}
