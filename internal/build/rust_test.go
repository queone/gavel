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
// src/main.rs to declare EDIT_VERSION. metadata lists the workspace member in
// the real folder MEMBER, then the root package with REPOSITORY, or none. build copies SAMPLE_BIN as the
// compiled sample binary; install copies it to --root/bin.
const fakeCargo = `#!/usr/bin/env bash
set -eu
echo "$1" >> "$TRACE"
{ printf '[%s]' "$@"; echo; } >> "$ARGS"
if [[ $1 == "${FAIL_PHASE:-}" ]]; then exit 3; fi
if [[ $1 == test && -n ${CHANGE_FILE:-} ]]; then echo changed >> "$CHANGE_FILE"; fi
if [[ $1 == test && -n ${REMOVE_FILE:-} ]]; then rm -f "$REMOVE_FILE"; fi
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
  cp "$SAMPLE_BIN" "$CARGO_TARGET_DIR/release/sample"
  chmod +x "$CARGO_TARGET_DIR/release/sample"
fi
if [[ $1 == install ]]; then
  root='' bin='' prev=''
  for arg in "$@"; do
    if [[ $prev == --root ]]; then root=$arg; fi
    if [[ $prev == --bin ]]; then bin=$arg; fi
    prev=$arg
  done
  mkdir -p "$root/bin"
  cp "$CARGO_TARGET_DIR/release/$bin" "$root/bin/$bin"
fi
`

// sampleBin answers --version as BEHAVIOR says, -? with HELP_Q when set, and
// prints HELP for any other argument. A hang leaves a child that ignores TERM
// and writes its PID to PROBE_PIDS. --help empties BREAK_DECL when set.
const sampleBin = `#!/bin/sh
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
		return key == "CODEX_SANDBOX" || key == sharedTargetVar || slices.Contains(gitLocation, key)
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
	if kind != "none" {
		files["Cargo.toml"] = manifest
	}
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
	code := b.main("v1.0.0", append([]string{"rust", "v1.0.0"}, args...))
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
// and prints the validation token and the next prep command.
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
			if f.traced(t) != want || !strings.Contains(out, "==> Validation token:\n    v3:") ||
				!strings.Contains(out, "\nNext: ./build.sh prep -t v3:") || !strings.Contains(out, " v0.1.1 \"<release message>\"") {
				t.Fatalf("trace %q:\n%s", f.traced(t), out)
			}
			if installed := exists(filepath.Join(f.cargoHome, "bin", "sample")); installed != strings.HasSuffix(want, "install\n") {
				t.Fatalf("install into Cargo's bin folder: %v", installed)
			}
			calls := f.calls(t)
			_, target, _ := strings.Cut(calls, argv("build", "--release", "--target-dir")+"[")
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
		{"no manifest", "none", "Cargo.toml is missing"},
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
			case "no manifest":
				writeFiles(t, f.dir, map[string]string{"src/lib.rs": "pub fn sample() {}\n"})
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
	t.Run("no package", func(t *testing.T) {
		t.Parallel()
		f := newRustFix(t, "none")
		if out := f.pass(t, nil); !strings.Contains(out, "Skip Rust steps: no Cargo.toml and no .rs files yet") || f.traced(t) != "" {
			t.Fatalf("trace %q:\n%s", f.traced(t), out)
		}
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

// --markdown runs only for a Markdown-only change, the flags exit 2 on a
// refused argument, and a failed Cargo step exits 1 and says why.
func TestRustBuildFlagsAndFailures(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	writeFiles(t, f.dir, map[string]string{"notes.md": "notes\n"})
	if out := f.pass(t, nil, "--markdown"); !strings.Contains(out, "Markdown checks only") || f.traced(t) != "" {
		t.Fatalf("trace %q:\n%s", f.traced(t), out)
	}
	writeFiles(t, f.dir, map[string]string{"plan.md": planHead + "- IE1: " + strings.Repeat("word ", 30) + "end\n"})
	if _, errOut, code := f.build(t, nil, "-m"); code != 1 || !strings.Contains(errOut, "characters") && !strings.Contains(errOut, "plan.md") {
		t.Fatalf("plan fault passed: %d %s", code, errOut)
	}
	writeFiles(t, f.dir, map[string]string{"plan.md": planHead + "- IE1: Keep this.\n", "src/lib.rs": "pub fn other() {}\n"})
	if _, errOut, code := f.build(t, nil, "-m"); code != 1 || !strings.Contains(errOut, "src/lib.rs changed") {
		t.Fatalf("a .rs change passed --markdown: %d %s", code, errOut)
	}
	for _, arg := range []string{"sample", "refresh-validation-token", "-x"} {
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
// release commit; prep's shared target turns the marker off.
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
	shared, err := os.MkdirTemp(t.TempDir(), "gavel-rust-target.")
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, f.dir, map[string]string{"notes": "local\n"})
	out = f.pass(t, []string{"CODEX_SANDBOX=seatbelt", sharedTargetVar + "=" + shared})
	resolved, err := filepath.EvalSymlinks(shared)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "Codex sandbox") || !exists(filepath.Join(f.private(t), "bin", "sample")) ||
		!exists(filepath.Join(shared, "release", "sample")) || !strings.Contains(f.calls(t), argv("--target-dir", resolved)+"\n") {
		t.Fatalf("the shared target kept the sandbox, was removed or went unused:\n%s\n%s", out, f.calls(t))
	}
}

// A build with prep's shared target owns only its probe folder: the cleanup
// that a signal runs removes that folder and keeps the shared target.
func TestRustSharedTargetCleanup(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	shared, err := os.MkdirTemp(t.TempDir(), "gavel-rust-target.")
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, shared, map[string]string{"release/artifact": "kept\n"})
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.env = append(slices.Clone(f.env), sharedTargetVar+"="+shared)
	root, err := physical(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.cargoTarget(root, shared); err != nil {
		t.Fatal(err)
	}
	owned, err := filepath.Glob(filepath.Join(filepath.Dir(f.cache), "tmp", "gavel-rust-build.*"))
	if err != nil || len(owned) != 1 {
		t.Fatalf("probe folder %v, %v", owned, err)
	}
	if err := b.cleanup(); err != nil {
		t.Fatal(err)
	}
	if exists(owned[0]) || !exists(filepath.Join(shared, "release", "artifact")) {
		t.Fatalf("probe folder kept %v, shared artifact kept %v", exists(owned[0]), exists(filepath.Join(shared, "release", "artifact")))
	}
}

// Prep's shared target must be an absolute, safe folder outside the
// repository; the old Govna variable does nothing.
func TestRustSharedTarget(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	f.pass(t, []string{"GOVNA_PREP_CARGO_TARGET_DIR=invalid"})
	inside := filepath.Join(f.dir, "gavel-rust-target.x")
	if err := os.Mkdir(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	unsafe, err := os.MkdirTemp(t.TempDir(), "other.")
	if err != nil {
		t.Fatal(err)
	}
	for value, want := range map[string]string{
		"invalid": "shared Cargo target must be an absolute path",
		inside:    "shared Cargo target resolves inside the repository",
		unsafe:    "shared Cargo target has an unsafe name",
	} {
		if _, errOut, code := f.build(t, []string{sharedTargetVar + "=" + value}); code != 1 || !strings.Contains(errOut, want) {
			t.Fatalf("%s: exit %d: %s", value, code, errOut)
		}
	}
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

// The token the build prints is the one Bash prep computes for the same
// files, links and executables included.
func TestRustValidationTokenMatchesPrep(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	writeFiles(t, f.dir, map[string]string{"run.sh": "#!/bin/sh\n", "untracked.md": "new\n"})
	if err := os.Chmod(filepath.Join(f.dir, "run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("src/lib.rs", filepath.Join(f.dir, "link.rs")); err != nil {
		t.Fatal(err)
	}
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.env = f.env
	token, err := b.validationToken()
	if err != nil {
		t.Fatal(err)
	}
	master, err := filepath.Abs("../../canon/stacks/rust/build.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash5(t), "-c", `source "$1"; _validation_token`, "token", master)
	cmd.Dir, cmd.Env = f.dir, f.env
	out, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(out)) != token {
		t.Fatalf("Bash %q %v, Go %q", out, err, token)
	}
}

// The next prep tag follows the highest vX.Y.Z tag by number.
func TestNextPatchTag(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.env = f.env
	if got := b.nextPatchTag(); got != "" {
		t.Fatalf("no tags gave %q", got)
	}
	for _, tag := range []string{"v0.9.9", "v0.10.0", "v1.0", "test"} {
		git(t, f.dir, "tag", tag)
	}
	if got := b.nextPatchTag(); got != "v0.10.1" {
		t.Fatalf("got %q", got)
	}
}

// The Rust and Swift launchers are the Go launcher with their own stack line.
func TestLaunchersMatchGo(t *testing.T) {
	t.Parallel()
	block := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, ok1 := strings.Cut(string(data), "# --- build launcher ---\n")
		body, _, ok2 := strings.Cut(rest, "# --- end build launcher ---\n")
		if !ok1 || !ok2 {
			t.Fatalf("%s has no launcher block", path)
		}
		return body
	}
	goBlock := block("../../canon/stacks/go/build.sh")
	for stack, path := range map[string]string{
		"rust": "../../canon/stacks/rust/build.sh", "swift": "../../canon/stacks/swift/build.sh", "doc": "../../canon/doc/build.sh",
	} {
		other, line := block(path), "\n_build_stack="+stack+"\n"
		if !strings.Contains(other, line) || strings.Replace(other, line, "\n_build_stack=go\n", 1) != goBlock {
			t.Fatalf("the %s launcher block differs from the Go one beyond its _build_stack line", stack)
		}
	}
}

// TestRustOfflineSmoke uses the installed Rust toolchain only on an explicit
// opt-in. An untagged build installs into the private folder.
func TestRustOfflineSmoke(t *testing.T) {
	t.Parallel()
	if os.Getenv("GAVEL_RUST_SMOKE") != "1" {
		t.Skip("opt in with GAVEL_RUST_SMOKE=1 for the real Cargo check")
	}
	for _, kind := range []string{"lib", "bin", "custom"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newRustFix(t, kind)
			if kind == "bin" {
				writeFiles(t, f.dir, map[string]string{"src/main.rs": `const PROGRAM_VERSION: &str = "1.2.3";

fn main() {
    match std::env::args().nth(1).as_deref() {
        Some("--version") => println!("sample v{PROGRAM_VERSION}"),
        _ => print!("sample v{PROGRAM_VERSION}\nSample utility\nexample.com/sample\n\nUsage\n  sample [options]\n\nOptions\n  -h, -?, --help  show this help\n"),
    }
}
`})
				git(t, f.dir, "commit", "-qam", "real binary")
			}
			path := os.Getenv("PATH")
			f.env = append(f.env, "PATH="+path, "CARGO_NET_OFFLINE=true", "HOME="+os.Getenv("HOME"))
			f.pass(t, nil)
			if exists(filepath.Join(f.private(t), "bin", "sample")) != (kind == "bin") {
				t.Fatal("unexpected installation")
			}
			if f.traced(t) != "" {
				t.Fatalf("the fake cargo ran instead of the real one: %q", f.traced(t))
			}
		})
	}
}
