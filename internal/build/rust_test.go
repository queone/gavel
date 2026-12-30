package build

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeCargo stands in for cargo. It traces each call's first argument to
// TRACE and each argument of the call, in brackets, to ARGS, fails the step FAIL_PHASE names with exit
// 3, and during tests can change CHANGE_FILE, remove REMOVE_FILE, or set
// src/main.rs to declare EDIT_VERSION; build makes UNREAD_FILE unreadable. metadata lists the workspace member in
// the real folder MEMBER, then the root package with REPOSITORY, or none. build copies SAMPLE_BIN as the
// compiled sample binary, or FEATURED_BIN when set and the call has
// --all-features; install copies it to --root/bin, after it compiles
// INSTALL_BIN in its place when set, as cargo install does when an input
// changed, and then removes the compiled binary when DROP_COMPILED is set.
const fakeCargo = `#!/usr/bin/env bash
set -eu
echo "$1" >> "$TRACE"
{ printf '[%s]' "$@"; echo; } >> "$ARGS"
if [[ $1 == "${FAIL_PHASE:-}" ]]; then exit 3; fi
if [[ $1 == test && -n ${CHANGE_FILE:-} ]]; then echo changed >> "$CHANGE_FILE"; fi
if [[ $1 == test && -n ${REMOVE_FILE:-} ]]; then rm -f "$REMOVE_FILE"; fi
if [[ $1 == build && -n ${UNREAD_FILE:-} ]]; then chmod 000 "$UNREAD_FILE"; fi
if [[ $1 == test && -n ${EDIT_VERSION:-} ]]; then
  printf 'const PROGRAM_VERSION: &str = "%s";\n\nfn main() {}\n' "$EDIT_VERSION" > src/main.rs
fi
if [[ $1 == metadata ]]; then
  repo="\"${REPOSITORY:-https://example.com/sample/}\""
  if [[ ${REPOSITORY:-} == none ]]; then repo=null; fi
  printf '{"packages":[{"manifest_path":"%s/Cargo.toml","repository":"https://example.com/member"},' "$MEMBER"
  printf '{"manifest_path":"%s/Cargo.toml","repository":%s}]}\n' "$(pwd -P)" "$repo"
fi
if [[ $1 == build && -f src/main.rs ]]; then
  mkdir -p "$CARGO_TARGET_DIR/release"
  compiled=$SAMPLE_BIN
  for arg in "$@"; do
    if [[ $arg == --all-features && -n ${FEATURED_BIN:-} ]]; then compiled=$FEATURED_BIN; fi
  done
  cp "$compiled" "$CARGO_TARGET_DIR/release/sample"
  chmod +x "$CARGO_TARGET_DIR/release/sample"
  # A probe passes the utility no variable of the build, so the fake build
  # saves those that the utility reads beside it.
  for v in PATH HELP HELP_Q BEHAVIOR BREAK_DECL PROBE_PIDS PROBE_VERSION FEATURED_VERSION FEATURED_HELP; do
    [ -z "${!v+x}" ] || printf 'export %s=%q\n' "$v" "${!v}"
  done > "$CARGO_TARGET_DIR/release/sample.env"
fi
if [[ $1 == install ]]; then
  root='' bin='' prev='' featured=''
  for arg in "$@"; do
    if [[ $prev == --root ]]; then root=$arg; fi
    if [[ $prev == --bin ]]; then bin=$arg; fi
    if [[ $arg == --all-features ]]; then featured=1; fi
    prev=$arg
  done
  mkdir -p "$root/bin"
  if [[ -n ${INSTALL_BIN:-} && -n $featured ]]; then cp "$INSTALL_BIN" "$CARGO_TARGET_DIR/release/$bin"; fi
  cp "$CARGO_TARGET_DIR/release/$bin" "$root/bin/$bin"
  if [[ -n ${DROP_COMPILED:-} ]]; then rm -f "$CARGO_TARGET_DIR/release/$bin"; fi
fi
`

// sampleBin answers --version as BEHAVIOR says, -? with HELP_Q when set, and
// prints HELP for any other argument. A hang leaves a child that ignores TERM
// and writes its PID to PROBE_PIDS. --help empties BREAK_DECL when set. It
// reads each variable from the file that the fake cargo saved beside it.
const sampleBin = `#!/bin/bash
[ ! -f "$0.env" ] || . "$0.env"
if [ "$1" = --help ] && [ -n "${BREAK_DECL:-}" ]; then
  printf 'fn main() {}\n' > "$BREAK_DECL"
fi
if [ "$1" = "-?" ] && [ -n "${HELP_Q:-}" ]; then
  printf '%s' "$HELP_Q"
  exit 0
fi
if [ "$1" = --version ]; then
  case "${BEHAVIOR:-}" in
    exit) exit 124 ;;
    wrong) echo wrong; exit 0 ;;
    noisy) echo noisy >&2 ;;
    hang)
      trap '' TERM
      sleep 60 &
      echo "$!" > "$PROBE_PIDS"
      wait "$!" ;;
  esac
  echo "sample v${PROBE_VERSION:-1.2.3}"
  exit 0
fi
printf '%s' "$HELP"
`

// sampleHelp is a help text that meets every help rule.
const sampleHelp = "sample v1.2.3\nSample utility\nexample.com/sample\n\nUsage\n  sample [options]\n\n" +
	"Options\n  -h, -?, --help  show this help\n"

const (
	rustManifest = "[package]\nname = \"sample\"\nversion = \"0.1.0\"\nedition = \"2021\"\nrepository = \"https://example.com/sample/\"\n"
	rustBinTable = "\n[[bin]]\nname = \"sample\"\npath = \"src/main.rs\"\n"
	rustMain     = "const PROGRAM_VERSION: &str = \"1.2.3\";\n\nfn main() {}\n"
)

// rustFix is one Rust fixture repository with its own fake cargo, Cargo
// home, cache and traces.
type rustFix struct {
	dir, cargoHome, cache, trace, args string
	env                                []string
}

// newRustFix commits a Rust package of kind bin, mixed, lib, custom or empty.
func newRustFix(t *testing.T, kind string) *rustFix {
	t.Helper()
	root := t.TempDir()
	f := &rustFix{dir: filepath.Join(root, "rust project"), cargoHome: filepath.Join(root, "cargo"),
		cache: filepath.Join(root, "cache"), trace: filepath.Join(root, "trace"), args: filepath.Join(root, "args")}
	bin := filepath.Join(root, "bin")
	writeFiles(t, root, map[string]string{"bin/cargo": fakeCargo, "sample": sampleBin, "trace": "", "args": ""})
	for _, exe := range []string{filepath.Join(bin, "cargo"), filepath.Join(root, "sample")} {
		if err := os.Chmod(exe, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	tmp := filepath.Join(root, "tmp")
	if err := os.Mkdir(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	env := slices.DeleteFunc(fixtureEnv(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return key == "CODEX_SANDBOX" || slices.Contains(gitLocation, key)
	})
	f.env = append(env, "PATH="+bin+":"+os.Getenv("PATH"), "CARGO_HOME="+f.cargoHome, "XDG_CACHE_HOME="+f.cache,
		"HOME="+root, "TMPDIR="+tmp, "TRACE="+f.trace, "ARGS="+f.args, "SAMPLE_BIN="+filepath.Join(root, "sample"),
		"HELP="+sampleHelp, "MEMBER="+filepath.Join(f.dir, "member"))
	// An empty folder Git does not track, so metadata's member resolves.
	if err := os.MkdirAll(filepath.Join(f.dir, "member"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"plan.md": planHead + "- IE1: Keep this.\n"}
	manifest := rustManifest
	if kind == "bin" || kind == "mixed" {
		manifest += rustBinTable
		files["src/main.rs"] = rustMain
		files["tests/sample_cli.rs"] = "#[test]\nfn smoke() {}\n"
	}
	if kind == "lib" || kind == "mixed" {
		files["src/lib.rs"] = "pub fn sample() {}\n"
	}
	if kind == "custom" {
		manifest += "\n[lib]\npath = \"custom.rs\"\n"
		files["custom.rs"] = "pub fn sample() {}\n"
	}
	files["Cargo.toml"] = manifest
	writeFiles(t, f.dir, files)
	git(t, f.dir, "init", "-q")
	git(t, f.dir, "add", "-A")
	git(t, f.dir, "commit", "-qm", "fixture")
	return f
}

// build runs gavel build rust with args and the extra KEY=value entries.
func (f *rustFix) build(t *testing.T, extra []string, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	b := newBuilder(f.dir, &stdout, &stderr)
	b.env = append(slices.Clone(f.env), extra...)
	b.color = false
	code := b.main("v1.0.0", append([]string{"v1.0.0"}, args...))
	return stdout.String(), stderr.String(), code
}

// pass runs the build and fails the test unless it exits 0.
func (f *rustFix) pass(t *testing.T, extra []string, args ...string) string {
	t.Helper()
	out, errOut, code := f.build(t, extra, args...)
	if code != 0 {
		t.Fatalf("build %v exited %d:\n%s%s", args, code, out, errOut)
	}
	return out
}

func (f *rustFix) traced(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.trace)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (f *rustFix) calls(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.args)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// private returns the repository's private install folder.
func (f *rustFix) private(t *testing.T) string {
	t.Helper()
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.env = f.env
	path, err := b.privatePath()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// argv writes args as fakeCargo records them: each in brackets, so two
// arguments never match one.
func argv(args ...string) string {
	return "[" + strings.Join(args, "][") + "]"
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// Each package kind runs the Cargo steps in order, installs only a binary,
// and prints the next prep command, with no validation token.
func TestRustBuildSteps(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"bin", "mixed", "lib", "custom"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, kind)
			git(t, f.dir, "tag", "v0.1.0")
			out := f.pass(t, nil)
			want := "fmt\nclippy\ntest\nbuild\n"
			if kind == "bin" || kind == "mixed" {
				want += "metadata\ninstall\n"
			}
			if f.traced(t) != want ||
				!strings.HasSuffix(out, "\nNext: ./build.sh prep v0.1.1 \"<release message>\"\n") {
				t.Fatalf("trace %q:\n%s", f.traced(t), out)
			}
			if installed := exists(filepath.Join(f.cargoHome, "bin", "sample")); installed != strings.HasSuffix(want, "install\n") {
				t.Fatalf("install into Cargo's bin folder: %v", installed)
			}
			calls := f.calls(t)
			// Only a project with a utility compiles its release build with
			// every feature, as cargo install does.
			release := argv("build", "--release", "--target-dir")
			if strings.HasSuffix(want, "install\n") {
				release = argv("build", "--release", "--all-features", "--target-dir")
			}
			_, target, _ := strings.Cut(calls, release+"[")
			target, _, _ = strings.Cut(target, "]\n")
			if target == "" {
				t.Fatalf("no build call:\n%s", calls)
			}
			lines := []string{argv("fmt", "--check"),
				argv("clippy", "--all-targets", "--all-features", "--target-dir", target, "--", "-D", "warnings"),
				argv("test", "--all-targets", "--all-features", "--target-dir", target)}
			if strings.HasSuffix(want, "install\n") {
				root, err := filepath.EvalSymlinks(filepath.Dir(f.cargoHome))
				if err != nil {
					t.Fatal(err)
				}
				lines = append(lines, argv("metadata", "--format-version", "1", "--no-deps", "--offline"),
					argv("install", "--path", ".", "--bin", "sample", "--all-features", "--locked",
						"--root", filepath.Join(root, "cargo"), "--target-dir", target))
			}
			for _, line := range lines {
				if !strings.Contains(calls, line+"\n") {
					t.Fatalf("calls lack %q:\n%s", line, calls)
				}
			}
		})
	}
}

// A refused manifest, declaration or binary stops the build before install.
// A repository with no package yet passes without Cargo.
func TestRustBuildRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, kind, want string }{
		{"no target", "empty", "no library or explicit [[bin]] targets"},
		{"src/main.rs", "lib", "implicit binary src/main.rs"},
		{"src/bin/sample.rs", "lib", "implicit binary src/bin/sample.rs"},
		{"src/bin/sample/main.rs", "lib", "implicit binary src/bin/sample/main.rs"},
		{"missing test", "mixed", `binary "sample" is missing "tests/sample_cli.rs"`},
		{"bad version", "mixed", "sample: malformed PROGRAM_VERSION declaration in src/main.rs"},
		{"probe version", "mixed", "expected exactly"},
		{"version edited during the build", "mixed", "expected exactly"},
		{"version removed before install", "mixed", "sample: missing PROGRAM_VERSION declaration in src/main.rs"},
		{"quoted name", "mixed", "an explicit [[bin]] name must be an unescaped double-quoted literal"},
		{"duplicate name", "mixed", `duplicate binary name "sample"`},
		{"orphan", "mixed", "orphaned PROGRAM_VERSION declaration in src/other.rs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, tc.kind)
			var extra []string
			switch tc.name {
			case "missing test":
				if err := os.Remove(filepath.Join(f.dir, "tests/sample_cli.rs")); err != nil {
					t.Fatal(err)
				}
			case "bad version":
				writeFiles(t, f.dir, map[string]string{"src/main.rs": strings.ReplaceAll(rustMain, "1.2.3", "01.2.3")})
			case "probe version":
				extra = []string{"PROBE_VERSION=1.2.4"}
			case "version edited during the build":
				extra = []string{"EDIT_VERSION=1.2.4"}
			case "version removed before install":
				// The last help probe runs after the version probe, so only the
				// read before install sees the change.
				extra = []string{"BREAK_DECL=" + filepath.Join(f.dir, "src/main.rs")}
			case "quoted name":
				writeFiles(t, f.dir, map[string]string{"Cargo.toml": strings.Replace(rustManifest+rustBinTable, `name = "sample"`+"\npath", `name = 'sample'`+"\npath", 1)})
			case "duplicate name":
				writeFiles(t, f.dir, map[string]string{"Cargo.toml": rustManifest + rustBinTable + strings.Replace(rustBinTable, "main.rs", "other.rs", 1),
					"src/other.rs": "fn main() {}\n"})
			case "orphan":
				writeFiles(t, f.dir, map[string]string{"src/other.rs": "const PROGRAM_VERSION: &str = \"1.0.0\";\n"})
			default:
				if strings.HasPrefix(tc.name, "src/") {
					writeFiles(t, f.dir, map[string]string{tc.name: "fn main() {}\n"})
				}
			}
			out, errOut, code := f.build(t, extra)
			if code != 1 || !strings.Contains(errOut, tc.want) || strings.Contains(f.traced(t), "install") {
				t.Fatalf("exit %d, trace %q:\n%s%s", code, f.traced(t), out, errOut)
			}
		})
	}
	t.Run("declaration split across lines", func(t *testing.T) {
		t.Parallel()
		f := newRustFix(t, "mixed")
		writeFiles(t, f.dir, map[string]string{"src/other.rs": "/* const PROGRAM_VERSION\n: &str = \"1.0.0\"; */\n"})
		f.pass(t, nil)
	})
	// autobins = false turns off Cargo's implicit binaries, so the refusal of
	// src/main.rs above no longer applies.
	t.Run("autobins off", func(t *testing.T) {
		t.Parallel()
		f := newRustFix(t, "lib")
		writeFiles(t, f.dir, map[string]string{"src/main.rs": "fn main() {}\n",
			"Cargo.toml": strings.Replace(rustManifest, "[package]\n", "[package]\nautobins = false\n", 1)})
		if out := f.pass(t, nil); strings.Contains(f.traced(t), "install") {
			t.Fatalf("trace %q:\n%s", f.traced(t), out)
		}
	})
}

// --markdown runs only the Markdown checks for a Markdown-only change and the
// full build after another change, the flags exit 2 on a refused argument,
// and a failed Cargo step exits 1 and says why.
func TestRustBuildFlagsAndFailures(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	writeFiles(t, f.dir, map[string]string{"notes.md": "notes\n"})
	if out := f.pass(t, nil, "--markdown"); !strings.Contains(out, "Markdown checks only") || f.traced(t) != "" {
		t.Fatalf("trace %q:\n%s", f.traced(t), out)
	}
	writeFiles(t, f.dir, map[string]string{"plan.md": planHead + "- IE1: See →\n"})
	if _, errOut, code := f.build(t, nil, "-m"); code != 1 || !strings.Contains(errOut, "plan.md") {
		t.Fatalf("plan fault passed: %d %s", code, errOut)
	}
	writeFiles(t, f.dir, map[string]string{"plan.md": planHead + "- IE1: Keep this.\n", "src/lib.rs": "pub fn other() {}\n"})
	const fallback = "\n==> Full build: src/lib.rs changed, and --markdown covers only Markdown\n"
	git(t, f.dir, "tag", "v0.1.0")
	if out := f.pass(t, nil, "-m"); !strings.HasPrefix(out, fallback) || !strings.Contains(f.traced(t), "test") ||
		!strings.Contains(out, "\nNext: ./build.sh prep ") || strings.Contains(out, "Markdown checks only") {
		t.Fatalf("a .rs change: trace %q:\n%s", f.traced(t), out)
	}
	for _, arg := range []string{"-x"} {
		if _, _, code := f.build(t, nil, arg); code != 2 {
			t.Fatalf("%s exited %d", arg, code)
		}
	}
	if out, _, code := f.build(t, nil, "-h"); code != 0 || !strings.Contains(out, "show verbose Cargo output") {
		t.Fatalf("help exited %d:\n%s", code, out)
	}
	for phase, want := range map[string]string{
		"test":   "cargo test failed: exit status 3",
		"fmt":    "cargo fmt --check failed; if rustfmt is unavailable, run: rustup component add rustfmt",
		"clippy": "cargo clippy failed; if Clippy is unavailable, run: rustup component add clippy",
	} {
		if _, errOut, code := f.build(t, []string{"FAIL_PHASE=" + phase}); code != 1 || !strings.Contains(errOut, want) {
			t.Fatalf("%s: exit %d: %s", phase, code, errOut)
		}
	}
}

// Each utility's help meets the help rules, names the package repository on
// line 3, and matches its README's Usage block.
func TestRustHelpCheck(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, help, want string
		files            map[string]string
		env              []string
	}{
		{name: "compliant"},
		// Line 3 comes from Cargo's value for the root package, not from a
		// workspace member's or from the manifest text.
		{name: "repository from Cargo", env: []string{"REPOSITORY=http://example.com/other"},
			want: "help line 3 must be the utility's URL without a scheme: example.com/other"},
		{name: "metadata fails", env: []string{"FAIL_PHASE=metadata"},
			want: "build: read Cargo metadata: cargo metadata failed with exit status 3"},
		{name: "-? differs", env: []string{"HELP_Q=" + strings.Replace(sampleHelp, "Sample utility", "Other", 1)},
			want: "-?"},
		{name: "escape code", help: strings.Replace(sampleHelp, "Sample utility", "\x1b[1mSample\x1b[0m utility", 1),
			want: "help carries an escape sequence without a terminal"},
		{name: "matching README", files: map[string]string{"src/bin/sample/README.md": "### Usage\n\n```text\n" + sampleHelp + "```\n"}},
		{name: "first line", help: strings.Replace(sampleHelp, "sample v1.2.3", "sample 1.2.3", 1), want: "help line 1 must be exactly"},
		{name: "line 3 off repository", help: strings.Replace(sampleHelp, "example.com/sample", "example.com/other", 1),
			want: "help line 3 must be the utility's URL without a scheme: example.com/sample"},
		{name: "Overview", help: sampleHelp + "\nOverview\n  text\n", want: "heading Overview"},
		{name: "no repository", env: []string{"REPOSITORY=none"},
			want: "help probe needs repository in the [package] table of Cargo.toml"},
		{name: "different README", files: map[string]string{"src/bin/sample/README.md": "### Usage\n\n```text\nsample v1.2.3\n```\n"},
			want: "src/bin/sample/README.md '### Usage' text block differs from the help"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, "bin")
			writeFiles(t, f.dir, tc.files)
			extra := tc.env
			if tc.help != "" {
				extra = append(extra, "HELP="+tc.help)
			}
			out, errOut, code := f.build(t, extra)
			if (code == 0) != (tc.want == "") || !strings.Contains(errOut, tc.want) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// Only a clean commit with a vX.Y.Z tag at HEAD, before and after the Cargo
// steps, installs into Cargo's bin folder; any other build installs into the
// private folder and says Cargo's stays as it was.
func TestRustInstallFolder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		release bool
	}{{"release commit", true}, {"changed file", false}, {"no tag", false}, {"change during the build", false},
		{"clean during the build", false}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, "bin")
			if tc.name != "no tag" {
				git(t, f.dir, "tag", "v1.2.3")
			}
			var extra []string
			switch tc.name {
			case "changed file":
				writeFiles(t, f.dir, map[string]string{"notes": "local\n"})
			case "change during the build":
				extra = []string{"CHANGE_FILE=" + filepath.Join(f.dir, "src/lib.rs")}
			case "clean during the build":
				// A build that starts from a changed tree stays private even
				// when the tree is clean by install time.
				writeFiles(t, f.dir, map[string]string{"notes": "local\n"})
				extra = []string{"REMOVE_FILE=" + filepath.Join(f.dir, "notes")}
			}
			out := f.pass(t, extra)
			cargoBin, private := filepath.Join(f.cargoHome, "bin", "sample"), filepath.Join(f.private(t), "bin", "sample")
			if exists(cargoBin) != tc.release || exists(private) == tc.release {
				t.Fatalf("Cargo's bin %v, private %v:\n%s", exists(cargoBin), exists(private), out)
			}
			parent, err := filepath.EvalSymlinks(filepath.Dir(f.cargoHome))
			if err != nil {
				t.Fatal(err)
			}
			note := "so the utilities in " + filepath.Join(parent, "cargo", "bin") + " stay as they were"
			if !tc.release && (!strings.Contains(out, private) || !strings.Contains(out, note)) {
				t.Fatalf("missing the private path or the note:\n%s", out)
			}
		})
	}
}

// The Codex sandbox installs offline into a throwaway folder, even from a
// release commit or a changed checkout with a Cargo home, and each build
// uses one private Cargo target folder of its own.
func TestRustSandbox(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "bin")
	git(t, f.dir, "tag", "v1.2.3")
	out := f.pass(t, []string{"CODEX_SANDBOX=seatbelt"})
	_, install, _ := strings.Cut(f.calls(t), "[install]")
	install, _, _ = strings.Cut(install, "\n")
	if !strings.Contains(install, "[--offline]") || !strings.Contains(install, "/gavel-sandbox-install]") ||
		!strings.Contains(out, "installed commands were not updated") || exists(f.cargoHome) || exists(f.private(t)) {
		t.Fatalf("calls %q:\n%s", f.calls(t), out)
	}
	first := sandboxTarget(t, f.calls(t))
	writeFiles(t, f.dir, map[string]string{"notes": "local\n"})
	writeFiles(t, f.cargoHome, nil)
	if err := os.Remove(f.args); err != nil {
		t.Fatal(err)
	}
	out = f.pass(t, []string{"CODEX_SANDBOX=seatbelt"})
	if !strings.Contains(out, "Codex sandbox") || exists(f.private(t)) {
		t.Fatalf("a changed checkout dropped the sandbox:\n%s", out)
	}
	if second := sandboxTarget(t, f.calls(t)); second == first {
		t.Fatalf("two builds shared the target folder %s", first)
	}
}

// sandboxTarget returns the one Cargo target folder that every call of a
// build names, as --target-dir PATH or --target-dir=PATH. It fails unless
// each clippy, test, build and install call names the same
// gavel-rust-target. folder.
func sandboxTarget(t *testing.T, calls string) string {
	t.Helper()
	var target string
	for line := range strings.SplitSeq(calls, "\n") {
		if !slices.ContainsFunc([]string{"[clippy]", "[test]", "[build]", "[install]"}, func(cmd string) bool {
			return strings.HasPrefix(line, cmd)
		}) {
			continue
		}
		dir, ok := callTarget(line)
		if !ok {
			t.Fatalf("a call names no target folder: %q", line)
		}
		if target != "" && dir != target || !strings.HasPrefix(filepath.Base(dir), "gavel-rust-target.") {
			t.Fatalf("calls name the target folders %q and %q:\n%s", target, dir, calls)
		}
		target = dir
	}
	if target == "" {
		t.Fatalf("no call names a target folder:\n%s", calls)
	}
	return target
}

// TestCallTarget reads the target folder in both of Cargo's forms, and none
// from a call without one.
func TestCallTarget(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		"[test][--target-dir][/tmp/gavel-rust-target.1][--all-targets]": "/tmp/gavel-rust-target.1",
		"[test][--target-dir=/tmp/gavel-rust-target.2][--all-targets]":  "/tmp/gavel-rust-target.2",
		"[test][--all-targets]": "",
	} {
		if dir, ok := callTarget(line); dir != want || ok != (want != "") {
			t.Errorf("%q: got %q %v", line, dir, ok)
		}
	}
}

// callTarget returns the target folder that one logged Cargo call names.
func callTarget(line string) (string, bool) {
	if _, rest, ok := strings.Cut(line, "[--target-dir]["); ok {
		dir, _, _ := strings.Cut(rest, "]")
		return dir, true
	}
	if _, rest, ok := strings.Cut(line, "[--target-dir="); ok {
		dir, _, _ := strings.Cut(rest, "]")
		return dir, true
	}
	return "", false
}

// The version probe refuses a failed, wrong, noisy or hanging --version.
func TestRustVersionProbe(t *testing.T) {
	t.Parallel()
	for behavior, want := range map[string]string{
		"exit":  "exit status 124",
		"wrong": "expected exactly",
		"noisy": "wrote diagnostics to stderr",
		"hang":  "--version timed out after 5 seconds",
	} {
		t.Run(behavior, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, "bin")
			pids := filepath.Join(t.TempDir(), "pids")
			if _, errOut, code := f.build(t, []string{"BEHAVIOR=" + behavior, "PROBE_PIDS=" + pids}); code != 1 ||
				!strings.Contains(errOut, want) || strings.Contains(f.traced(t), "install") {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			if behavior != "hang" {
				return
			}
			// The probe's child ignores TERM; the deadline must still stop it.
			pid, err := os.ReadFile(pids)
			if err != nil {
				t.Fatal(err)
			}
			for start := time.Now(); exec.Command("kill", "-0", strings.TrimSpace(string(pid))).Run() == nil; {
				if time.Since(start) > 5*time.Second {
					t.Fatalf("probe child %s survived the deadline", pid)
				}
				time.Sleep(50 * time.Millisecond)
			}
		})
	}
}

// featuredBin stands in for a utility compiled with every feature: it prints
// FEATURED_VERSION and FEATURED_HELP in place of the sample's.
const featuredBin = `#!/bin/bash
[ ! -f "$0.env" ] || . "$0.env"
if [ "$1" = --version ]; then
  echo "${FEATURED_VERSION:-sample v1.2.3}"
  exit 0
fi
printf '%s' "${FEATURED_HELP:-$HELP}"
`

// putBin writes an executable script outside the fixture and returns its path.
func putBin(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bin")
	writeFiles(t, filepath.Dir(path), map[string]string{"bin": text})
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// The probes run the binary compiled with every feature, which is the one
// cargo install copies: a fault that only a feature adds stops the build
// before install.
func TestRustFeaturedProbe(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ env, want string }{
		"version": {"FEATURED_VERSION=wrong", "expected exactly"},
		"help": {"FEATURED_HELP=" + strings.Replace(sampleHelp, "Sample utility", "Featured utility", 1),
			"src/bin/sample/README.md '### Usage' text block differs from the help"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, "bin")
			writeFiles(t, f.dir, map[string]string{"src/bin/sample/README.md": "### Usage\n\n```text\n" + sampleHelp + "```\n"})
			out, errOut, code := f.build(t, []string{"FEATURED_BIN=" + putBin(t, featuredBin), tc.env})
			if code != 1 || !strings.Contains(errOut, tc.want) || strings.Contains(f.traced(t), "install") {
				t.Fatalf("exit %d, trace %q:\n%s%s", code, f.traced(t), out, errOut)
			}
		})
	}
}

// A binary that cargo install compiles again was never probed, even when it
// would pass: the build stops, and names where that binary now is.
func TestRustChangedAfterChecks(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "bin")
	changed := putBin(t, sampleBin+"# changed\n")
	out, errOut, code := f.build(t, []string{"INSTALL_BIN=" + changed})
	const head, tail = "build: install utility: sample: the binary changed after the checks, and is installed at ", "; rerun ./build.sh\n"
	_, message, found := strings.Cut(errOut, head)
	installed, ok := strings.CutSuffix(message, tail)
	if code != 1 || !found || !ok || !strings.HasSuffix(installed, "/bin/sample") || !strings.HasSuffix(f.traced(t), "install\n") ||
		strings.Count(errOut, "\n") != 1 {
		t.Fatalf("exit %d, trace %q:\n%s%s", code, f.traced(t), out, errOut)
	}
	if readText(installed) != readText(changed) {
		t.Fatalf("%s is not the changed binary", installed)
	}
	// A binary that cannot be read was not compared, so the message differs.
	g := newRustFix(t, "bin")
	if _, errOut, code := g.build(t, []string{"DROP_COMPILED=1"}); code != 1 || strings.Contains(errOut, "changed after the checks") ||
		!strings.Contains(errOut, "build: install utility: sample: cannot read ") ||
		!strings.HasSuffix(errOut, "/release/sample to compare it with the checked binary; rerun ./build.sh\n") {
		t.Fatalf("an unreadable binary: exit %d:\n%s", code, errOut)
	}
}

// Child repositories build first; a missing child stops the build.
func TestRustChildren(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	launcher := "#!/bin/sh\necho child built\n"
	writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "gavel-children-v1\n../child\n", "build.sh": launcher})
	if _, errOut, code := f.build(t, nil); code != 1 || !strings.Contains(errOut, "child ../child is missing") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	child := filepath.Join(filepath.Dir(f.dir), "child")
	writeFiles(t, child, map[string]string{"build.sh": launcher})
	for _, path := range []string{filepath.Join(f.dir, "build.sh"), filepath.Join(child, "build.sh")} {
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	out := f.pass(t, nil)
	if i := strings.Index(out, "child built"); i < 0 || i > strings.Index(out, "cargo fmt") {
		t.Fatalf("the child did not build first:\n%s", out)
	}
}

// The next prep tag follows the highest vX.Y.Z tag by number, unless a
// declared version is above that tag.
func TestNextTag(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.env = f.env
	if got := b.nextTag("0.4.0"); got != "" {
		t.Fatalf("no tags gave %q", got)
	}
	for _, tag := range []string{"v0.9.9", "v0.10.0", "v1.0", "test"} {
		git(t, f.dir, "tag", tag)
	}
	for _, tc := range []struct {
		declared []string
		want     string
	}{
		{nil, "v0.10.1"},
		{[]string{""}, "v0.10.1"},
		{[]string{"0.10.0"}, "v0.10.1"},
		{[]string{"0.9.10"}, "v0.10.1"},
		{[]string{"0.10.1"}, "v0.10.1"},
		{[]string{"0.11.0"}, "v0.11.0"},
		{[]string{"1.0.0", "0.2.0"}, "v1.0.0"},
		{[]string{"0.2.0", "1.0.0"}, "v1.0.0"},
		{[]string{"0.11.0-rc.1", "0.11", "0.11.0.0", "v0.11.0", "+0.11.0"}, "v0.10.1"},
		{[]string{"18446744073709551616.0.0"}, "v0.10.1"},
		{[]string{"18446744073709551615.0.0"}, "v18446744073709551615.0.0"},
	} {
		if got := b.nextTag(tc.declared...); got != tc.want {
			t.Errorf("declared %q: got %q, want %q", tc.declared, got, tc.want)
		}
	}
}

// AT1 and AT5: the Rust line names the version in Cargo.toml when it is above
// the highest tag. Otherwise, and when Cargo.toml gives no version, it names
// the patch after that tag and the build prints nothing more.
func TestRustNextDeclared(t *testing.T) {
	t.Parallel()
	manifest := func(version string) string { return strings.Replace(rustManifest, "0.1.0", version, 1) }
	const next = "\nNext: ./build.sh prep %s \"<release message>\"\n"
	// Every case prints the same lines before the Next: line as a build of
	// the plain fixture, which has no tag and so no such line.
	plain := strings.Count(newRustFix(t, "lib").pass(t, nil), "\n")
	for _, tc := range []struct {
		name, manifest string
		tags           []string
		want           string // the version in the line; "" for no line
	}{
		{"above", manifest("0.4.0"), []string{"v0.3.0", "v0.3.1"}, "v0.4.0"},
		{"by number", manifest("0.10.0"), []string{"v0.9.0"}, "v0.10.0"},
		{"equal", manifest("0.3.1"), []string{"v0.3.0", "v0.3.1"}, "v0.3.2"},
		{"below", manifest("0.2.0"), []string{"v0.3.0", "v0.3.1"}, "v0.3.2"},
		{"workspace", manifest("0.4.0") + "\n[workspace]\n", []string{"v0.3.0", "v0.3.1"}, "v0.3.2"},
		{"suffix", manifest("0.4.0-rc.1"), []string{"v0.3.0", "v0.3.1"}, "v0.3.2"},
		{"too large", manifest("18446744073709551616.0.0"), []string{"v0.3.0", "v0.3.1"}, "v0.3.2"},
		{"unreadable", manifest("0.4.0"), []string{"v0.3.0", "v0.3.1"}, "v0.3.2"},
		{"no tag", manifest("0.4.0"), nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, "lib")
			writeFiles(t, f.dir, map[string]string{"Cargo.toml": tc.manifest})
			git(t, f.dir, "commit", "-qam", "manifest")
			for _, tag := range tc.tags {
				git(t, f.dir, "tag", tag)
			}
			var extra []string
			if tc.name == "unreadable" {
				if os.Geteuid() == 0 {
					t.Skip("root reads a file whatever its mode")
				}
				// The last Cargo step, after the build's own read of the file.
				path := filepath.Join(f.dir, "Cargo.toml")
				extra = []string{"UNREAD_FILE=" + path}
				t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
			}
			out, errOut, code := f.build(t, extra)
			line, rest := "", out
			if i := strings.Index(out, "\nNext: "); i >= 0 {
				line, rest = out[i:], out[:i]
			}
			want := ""
			if tc.want != "" {
				want = strings.Replace(next, "%s", tc.want, 1)
			}
			if code != 0 || errOut != "" || line != want || strings.Count(rest, "\n") != plain {
				t.Fatalf("exit %d, %d lines before the next step, want %d:\n%s%s", code, strings.Count(rest, "\n"), plain, out, errOut)
			}
		})
	}
}

// smokeDecision says whether a smoke test runs against the real tool. The
// switch set to 1 requires the tool and 0 skips the test. Otherwise the test
// runs when the tool is on PATH and the build is outside the Codex sandbox,
// whose seatbelt blocks the toolchain's own sandbox. An empty reason with
// run false means the test must fail.
func smokeDecision(getenv func(string) string, lookPath func(string) (string, error), tool, name string) (run bool, reason string) {
	_, missing := lookPath(tool)
	switch getenv(name) {
	case "0":
		return false, name + "=0 skips the real " + tool + " check"
	case "1":
		if missing != nil {
			return false, ""
		}
		return true, ""
	}
	if getenv("CODEX_SANDBOX") == "seatbelt" {
		return false, "the real " + tool + " check does not run under CODEX_SANDBOX=seatbelt; set " + name + "=1 to require it"
	}
	if missing != nil {
		return false, tool + " is not on PATH; set " + name + "=1 to require the real check"
	}
	return true, ""
}

// smokeGate skips or fails a smoke test as smokeDecision says. A tool that
// is found but fails is a failure of the test that follows.
func smokeGate(t *testing.T, tool, name string) {
	t.Helper()
	switch run, reason := smokeDecision(os.Getenv, exec.LookPath, tool, name); {
	case run:
	case reason == "":
		t.Fatalf("%s=1 requires %s, which is not on PATH", name, tool)
	default:
		t.Skip(reason)
	}
}

// TestSmokeDecision covers each switch value with the tool found and
// missing, inside and outside the Codex sandbox.
func TestSmokeDecision(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		value, sandbox string
		found, run     bool
		reason         string
	}{
		{"", "", true, true, ""},
		{"", "", false, false, "cargo is not on PATH; set GAVEL_RUST_SMOKE=1 to require the real check"},
		{"", "seatbelt", true, false, "the real cargo check does not run under CODEX_SANDBOX=seatbelt; set GAVEL_RUST_SMOKE=1 to require it"},
		{"1", "", true, true, ""},
		{"1", "seatbelt", true, true, ""},
		{"1", "", false, false, ""},
		{"0", "", true, false, "GAVEL_RUST_SMOKE=0 skips the real cargo check"},
	} {
		env := map[string]string{"GAVEL_RUST_SMOKE": tc.value, "CODEX_SANDBOX": tc.sandbox}
		look := func(tool string) (string, error) {
			if tool != "cargo" || !tc.found {
				return "", exec.ErrNotFound
			}
			return "/bin/cargo", nil
		}
		run, reason := smokeDecision(func(name string) string { return env[name] }, look, "cargo", "GAVEL_RUST_SMOKE")
		if run != tc.run || reason != tc.reason {
			t.Errorf("%+v: got %v %q", tc, run, reason)
		}
	}
}

// TestRustOfflineSmoke builds with the installed Rust toolchain when
// smokeGate allows it. An untagged build installs into the private folder.
func TestRustOfflineSmoke(t *testing.T) {
	t.Parallel()
	smokeGate(t, "cargo", "GAVEL_RUST_SMOKE")
	for _, kind := range []string{"lib", "bin", "custom"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, kind)
			if kind == "bin" {
				// The feature adds a help row, and the README shows it, so only
				// the binary compiled with every feature passes the help probe.
				const row = "  -x, --extra     use the extra feature\n"
				help := strings.Replace(sampleHelp, "Options\n", "Options\n"+row, 1)
				writeFiles(t, f.dir, map[string]string{
					"Cargo.toml":               rustManifest + "\n[features]\nextra = []\n" + rustBinTable,
					"src/bin/sample/README.md": "### Usage\n\n```text\n" + help + "```\n",
					"src/main.rs": `const PROGRAM_VERSION: &str = "1.2.3";

fn main() {
    let extra = if cfg!(feature = "extra") {
        "` + strings.TrimSuffix(row, "\n") + `\n"
    } else {
        ""
    };
    match std::env::args().nth(1).as_deref() {
        Some("--version") => println!("sample v{PROGRAM_VERSION}"),
        _ => print!("sample v{PROGRAM_VERSION}\nSample utility\nexample.com/sample\n\nUsage\n  sample [options]\n\nOptions\n{extra}  -h, -?, --help  show this help\n"),
    }
}
`})
				git(t, f.dir, "add", "-A")
				git(t, f.dir, "commit", "-qm", "real binary")
			}
			path := os.Getenv("PATH")
			f.env = append(f.env, "PATH="+path, "CARGO_NET_OFFLINE=true", "HOME="+os.Getenv("HOME"))
			if kind == "bin" {
				// One stream keeps Cargo's progress, on stderr, after the heading.
				var both bytes.Buffer
				b := newBuilder(f.dir, &both, &both)
				b.env, b.color = f.env, false
				code := b.main("v1.0.0", []string{"v1.0.0", "-v"})
				_, install, found := strings.Cut(both.String(), "==> Building and installing")
				if code != 0 || !found || !strings.Contains(install, "Finished") || strings.Contains(install, "Compiling") {
					t.Fatalf("exit %d; cargo install must copy the release build's binary:\n%s", code, both.String())
				}
			} else {
				f.pass(t, nil)
			}
			if exists(filepath.Join(f.private(t), "bin", "sample")) != (kind == "bin") {
				t.Fatal("unexpected installation")
			}
			if f.traced(t) != "" {
				t.Fatalf("the fake cargo ran instead of the real one: %q", f.traced(t))
			}
		})
	}
}
