package build

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeSwift stands in for swift. It traces each call's name to TRACE, each
// argument of the call, in brackets, to ARGS, and the call with its
// CLANG_MODULE_CACHE_PATH to ENVS. It fails the call FAIL_PHASE names with
// exit 3. describe prints DESCRIBE; the release build copies SAMPLE_BIN as
// each product in PRODUCTS. During tests it can change CHANGE_FILE, or commit
// and tag MOVE_TAG.
const fakeSwift = `#!/usr/bin/env bash
set -eu
call=$1 scratch='' release=0 show=0 previous=''
for arg in "$@"; do
  case "$previous" in
  --scratch-path) scratch=$arg ;;
  -c) [[ $arg != release ]] || release=1 ;;
  esac
  case "$arg" in
  --show-bin-path) show=1 ;;
  dump-package | describe) call=$arg ;;
  esac
  previous=$arg
done
if [[ $1 == build ]]; then
  if ((show)); then call=bin-path; elif ((release)); then call=release; fi
fi
echo "$call" >> "$TRACE"
{ printf '[%s]' "$@"; echo; } >> "$ARGS"
echo "$call ${CLANG_MODULE_CACHE_PATH:-}" >> "$ENVS"
if [[ $call == "${FAIL_PHASE:-}" ]]; then exit 3; fi
case "$call" in
--version) echo "Apple Swift version ${SWIFT_RELEASE:-6.0.3} (swiftlang-6.0.3.1.10 clang-1600.0.30.1)" ;;
dump-package) echo '{}' ;;
describe) printf '%s\n' "$DESCRIBE" ;;
test)
  if [[ -n ${CHANGE_FILE:-} ]]; then echo changed >> "$CHANGE_FILE"; fi
  if [[ -n ${MOVE_TAG:-} ]]; then git commit -q --allow-empty -m move; git tag "$MOVE_TAG"; fi
  ;;
release)
  mkdir -p "$scratch/release"
  for name in $PRODUCTS; do
    cp "$SAMPLE_BIN" "$scratch/release/$name"
    # A probe passes the product no variable of the build, so the fake build
    # saves those that the product reads beside it.
    for v in PATH HELP PROBES VERSIONS BREAK_ARTIFACT BEHAVIOR PROBE_PIDS BAD_HELP; do
      [ -z "${!v+x}" ] || printf 'export %s=%q\n' "$v" "${!v}"
    done > "$scratch/release/$name.env"
    chmod "${PRODUCT_MODE:-0755}" "$scratch/release/$name"
  done
  ;;
bin-path) echo "$scratch/release" ;;
esac
`

// swiftProductBin is each compiled product. It records its name, flag and
// folder to PROBES and refuses to run in the package root. Its version is
// 1.2.3, or the one that VERSIONS gives its name, as name=X.Y.Z. --version answers
// as BEHAVIOR says; a hang leaves a child that ignores TERM and writes its
// PID to PROBE_PIDS. Any other flag prints HELP with NAME replaced by the
// product's name, with a trailing period on line 2 for BAD_HELP. --help
// makes the product BREAK_ARTIFACT names unreadable as an executable.
const swiftProductBin = `#!/bin/bash
[ ! -f "$0.env" ] || . "$0.env"
name=${0##*/}
echo "$name $1 $(pwd -P)" >> "$PROBES"
[ ! -f Package.swift ] || exit 8
version=1.2.3
for pair in ${VERSIONS:-}; do
  [ "${pair%%=*}" != "$name" ] || version=${pair#*=}
done
if [ "$1" = --help ] && [ "$name" = "${BREAK_ARTIFACT:-}" ]; then chmod 644 "$0"; fi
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
  echo "$name v$version"
  exit 0
fi
if [ "$name" = "${BAD_HELP:-}" ]; then
  printf '%s' "$HELP" | sed -e "s/NAME/$name/g" -e "s/v1\.2\.3/v$version/" -e 's/^Sample utility$/Sample utility./'
else
  printf '%s' "$HELP" | sed -e "s/NAME/$name/g" -e "s/v1\.2\.3/v$version/"
fi
`

// swiftHelp is a help text that meets every help rule once NAME is replaced.
const swiftHelp = "NAME v1.2.3\nSample utility\nexample.com/sample\n\nUsage\n  NAME [options]\n\n" +
	"Options\n  -h, -?, --help  show this help\n"

// swiftSpec is one executable product of a fixture: its name and its
// target's name and folder.
type swiftSpec struct{ name, target, path string }

var swiftKinds = map[string][]swiftSpec{
	"bin": {{"sample", "sample", "Sources/sample"}, {"second", "AnotherCLI", "Tools/Other CLI"},
		{"alias", "AnotherCLI", "Tools/Other CLI"}},
	"two": {{"sample", "sample", "Sources/sample"}, {"second", "AnotherCLI", "Tools/Other CLI"}},
}

// swiftDescribe returns what swift package describe --type json prints for
// the executable products specs, a library product and a test target.
func swiftDescribe(t *testing.T, specs []swiftSpec) string {
	t.Helper()
	type target struct {
		Name    string   `json:"name"`
		Path    string   `json:"path"`
		Sources []string `json:"sources"`
		Type    string   `json:"type"`
	}
	var products []map[string]any
	var targets []target
	for _, s := range specs {
		products = append(products, map[string]any{"name": s.name, "targets": []string{s.target},
			"type": map[string]any{"executable": nil}})
		if !slices.ContainsFunc(targets, func(x target) bool { return x.Name == s.target }) {
			targets = append(targets, target{s.target, s.path, []string{"ProgramVersion.swift", "main.swift"}, "executable"})
		}
	}
	products = append(products, map[string]any{"name": "kit", "targets": []string{"kit"},
		"type": map[string]any{"library": []string{"automatic"}}})
	targets = append(targets, target{"kit", "Sources/kit", []string{"Kit.swift"}, "library"},
		target{"sampleTests", "Tests/sampleTests", []string{"SampleTests.swift"}, "test"})
	data, err := json.Marshal(map[string]any{"name": "sample", "products": products, "targets": targets})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// swiftFix is one Swift fixture repository with its own fake swift, install
// folders and traces.
type swiftFix struct {
	dir, tmp, binHome, trace, args, envs, probes string
	env                                          []string
	rename                                       func(from, to string) error
}

// newSwiftFix commits a Swift package of kind bin, two or lib.
func newSwiftFix(t *testing.T, kind string) *swiftFix {
	t.Helper()
	root := t.TempDir()
	f := &swiftFix{dir: filepath.Join(root, "swift project"), tmp: filepath.Join(root, "tmp"),
		binHome: filepath.Join(root, "swift-bin"), trace: filepath.Join(root, "trace"), args: filepath.Join(root, "args"),
		envs: filepath.Join(root, "envs"), probes: filepath.Join(root, "probes")}
	writeFiles(t, root, map[string]string{"bin/swift": fakeSwift, "product": swiftProductBin, "trace": "", "args": "",
		"envs": "", "probes": ""})
	for _, exe := range []string{filepath.Join(root, "bin", "swift"), filepath.Join(root, "product")} {
		if err := os.Chmod(exe, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(f.tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	specs := swiftKinds[kind]
	var names []string
	for _, s := range specs {
		names = append(names, s.name)
	}
	env := slices.DeleteFunc(fixtureEnv(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return key == "CODEX_SANDBOX" || key == "CLANG_MODULE_CACHE_PATH" ||
			slices.Contains(gitLocation, key)
	})
	f.env = append(env, "PATH="+filepath.Join(root, "bin")+":"+os.Getenv("PATH"), "XDG_CACHE_HOME="+filepath.Join(root, "cache"),
		"HOME="+root, "TMPDIR="+f.tmp, "SWIFT_BIN_HOME="+f.binHome, "TRACE="+f.trace, "ARGS="+f.args, "ENVS="+f.envs,
		"PROBES="+f.probes, "PROBE_PIDS="+filepath.Join(root, "pids"), "SAMPLE_BIN="+filepath.Join(root, "product"),
		"HELP="+swiftHelp, "PRODUCTS="+strings.Join(names, " "), "DESCRIBE="+swiftDescribe(t, specs))
	files := map[string]string{"plan.md": planHead + "- IE1: Keep this.\n"}
	files["Package.swift"] = "// swift-tools-version: 6.0\n"
	files["Sources/kit/Kit.swift"] = "public let kit = 1\n"
	files["Tests/sampleTests/SampleTests.swift"] = "import Testing\n"
	for _, s := range specs {
		files[s.path+"/main.swift"] = "print(programVersion)\n"
		files[s.path+"/ProgramVersion.swift"] = "let programVersion = \"1.2.3\"\n"
	}
	writeFiles(t, f.dir, files)
	git(t, f.dir, "init", "-q")
	git(t, f.dir, "add", "-A")
	git(t, f.dir, "commit", "-qm", "fixture")
	return f
}

// build runs gavel build swift with args and the extra KEY=value entries.
func (f *swiftFix) build(t *testing.T, extra []string, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	b := newBuilder(f.dir, &stdout, &stderr)
	b.env = append(slices.Clone(f.env), extra...)
	b.color = false
	if f.rename != nil {
		b.rename = f.rename
	}
	code := b.main("v1.0.0", append([]string{"v1.0.0"}, args...))
	return stdout.String(), stderr.String(), code
}

// buildWithin runs the build and fails the test when it runs past 60
// seconds, so a read that stalls fails instead of hanging the suite. A
// stalled build's goroutine stays until the test binary exits.
func (f *swiftFix) buildWithin(t *testing.T, extra []string) (string, string, int) {
	t.Helper()
	type result struct {
		out, errOut string
		code        int
	}
	done := make(chan result, 1)
	go func() {
		out, errOut, code := f.build(t, extra)
		done <- result{out, errOut, code}
	}()
	select {
	case r := <-done:
		return r.out, r.errOut, r.code
	case <-time.After(60 * time.Second):
		t.Fatal("the build stalled")
		return "", "", 0
	}
}

// pass runs the build and fails the test unless it exits 0.
func (f *swiftFix) pass(t *testing.T, extra []string, args ...string) string {
	t.Helper()
	out, errOut, code := f.build(t, extra, args...)
	if code != 0 {
		t.Fatalf("build %v exited %d:\n%s%s", args, code, out, errOut)
	}
	return out
}

func (f *swiftFix) read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// private returns the repository's private install folder.
func (f *swiftFix) private(t *testing.T) string {
	t.Helper()
	b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
	b.env = f.env
	path, err := b.privatePath()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// callLine returns the ARGS line of the first call whose first argument is
// first and that contains each of with.
func (f *swiftFix) callLine(t *testing.T, first string, with ...string) string {
	t.Helper()
	for line := range strings.Lines(f.read(t, f.args)) {
		if strings.HasPrefix(line, "["+first+"]") && !slices.ContainsFunc(with, func(w string) bool { return !strings.Contains(line, w) }) {
			return line
		}
	}
	t.Fatalf("no %s call with %v:\n%s", first, with, f.read(t, f.args))
	return ""
}

const swiftSteps = "--version\ndump-package\ndescribe\nformat\nbuild\ntest\nrelease\n"

// AT1: each package kind runs the SwiftPM steps in order, probes each
// product, and names the next prep command only outside prep and with a tag.
func TestSwiftBuildSteps(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"bin", "lib"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newSwiftFix(t, kind)
			git(t, f.dir, "tag", "v0.1.0")
			out := f.pass(t, nil)
			// The products declare 1.2.3, above the tag; a library declares none.
			want, next := swiftSteps, "v0.1.1"
			if kind == "bin" {
				want += "bin-path\n"
				next = "v1.2.3"
			}
			if trace := f.read(t, f.trace); trace != want ||
				!strings.HasSuffix(out, "\nNext: ./build.sh prep "+next+" \"<release message>\"\n") {
				t.Fatalf("trace %q:\n%s", trace, out)
			}
			probes := f.read(t, f.probes)
			for _, name := range swiftKinds[kind] {
				for _, flag := range []string{"--version", "-h", "-?", "--help"} {
					if !strings.Contains(probes, name.name+" "+flag+" ") {
						t.Fatalf("no %s %s probe:\n%s", name.name, flag, probes)
					}
				}
			}
			if kind == "bin" && !strings.Contains(out, "sample: --version = v1.2.3") {
				t.Fatal(out)
			}
			// Format lints strictly, and every compile treats warnings as errors.
			if line := f.callLine(t, "format"); !strings.HasPrefix(line, argv("format", "lint", "--strict", "Package.swift")) {
				t.Fatalf("format call %q", line)
			}
			for _, line := range []string{f.callLine(t, "build", argv("build", "--scratch-path")), f.callLine(t, "test"),
				f.callLine(t, "build", argv("build", "-c", "release", "--scratch-path"))} {
				if !strings.Contains(line, argv("-Xswiftc", "-warnings-as-errors")) {
					t.Fatalf("no -warnings-as-errors in %q", line)
				}
			}
			// The build ignores the removed prep variable.
			if out := f.pass(t, []string{"GAVEL_SWIFT_PREP=1"}); !strings.Contains(out, "Next:") {
				t.Fatalf("GAVEL_SWIFT_PREP hid the next step:\n%s", out)
			}
		})
	}
	t.Run("no tag", func(t *testing.T) {
		t.Parallel()
		if out := newSwiftFix(t, "lib").pass(t, nil); strings.Contains(out, "Next:") {
			t.Fatalf("an untagged build named the next step:\n%s", out)
		}
	})
}

// AT6: the Swift line names the highest version among the executable
// products when it is above the highest tag, wherever that product sorts, and
// prep takes that version. Otherwise the line names the patch after the tag.
func TestSwiftNextDeclared(t *testing.T) {
	t.Parallel()
	const tagged = "v0.3.0 v0.3.1"
	for _, tc := range []struct {
		name, kind, sample, second, tags string
		want                             string // the version in the line; "" for no line
	}{
		{"highest last", "two", "0.9.0", "0.10.0", tagged, "v0.10.0"},
		{"highest first", "two", "0.10.0", "0.9.0", tagged, "v0.10.0"},
		{"at the tag", "two", "0.3.1", "0.2.0", tagged, "v0.3.2"},
		{"below the tag", "two", "0.3.0", "0.1.0", tagged, "v0.3.2"},
		{"library", "lib", "", "", tagged, "v0.3.2"},
		{"no tag", "two", "0.9.0", "0.10.0", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSwiftFix(t, tc.kind)
			files := map[string]string{"CHANGELOG.md": relChangelog}
			if tc.kind == "two" {
				files["Sources/sample/ProgramVersion.swift"] = "let programVersion = \"" + tc.sample + "\"\n"
				files["Tools/Other CLI/ProgramVersion.swift"] = "let programVersion = \"" + tc.second + "\"\n"
			}
			for tag := range strings.FieldsSeq(tc.tags) {
				git(t, f.dir, "tag", tag)
			}
			writeFiles(t, f.dir, files)
			git(t, f.dir, "add", "-A")
			git(t, f.dir, "commit", "-qm", "versions")
			out := f.pass(t, []string{"VERSIONS=sample=" + tc.sample + " second=" + tc.second})
			_, line, _ := strings.Cut(out, "\nNext: ")
			want := ""
			if tc.want != "" {
				want = "./build.sh prep " + tc.want + " \"<release message>\"\n"
			}
			if line != want {
				t.Fatalf("next step %q, want %q:\n%s", line, want, out)
			}
			if tc.name != "highest last" {
				return
			}
			before := f.read(t, filepath.Join(f.dir, "Tools/Other CLI/ProgramVersion.swift"))
			out, errOut, code := f.build(t, nil, "prep", tc.want, "ship")
			if code != 0 || !strings.Contains(out, "\nPackage complete: "+tc.want+", MINOR because <reason>.\n") ||
				f.read(t, filepath.Join(f.dir, "Tools/Other CLI/ProgramVersion.swift")) != before {
				t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// A build with Package.resolved forces no resolved versions, with or
// without the removed GAVEL_SWIFT_PREP.
func TestSwiftForcedVersions(t *testing.T) {
	t.Parallel()
	f := newSwiftFix(t, "two")
	writeFiles(t, f.dir, map[string]string{"Package.resolved": "{}\n"})
	git(t, f.dir, "add", "-A")
	git(t, f.dir, "commit", "-qm", "resolved")
	for _, extra := range [][]string{nil, {"GAVEL_SWIFT_PREP=1"}} {
		writeFiles(t, filepath.Dir(f.dir), map[string]string{"args": ""})
		f.pass(t, extra)
		if strings.Contains(f.read(t, f.args), "--force-resolved-versions") {
			t.Fatalf("%q: the build forced the versions:\n%s", extra, f.read(t, f.args))
		}
	}
}

// AT2: a bad declaration, a refused --version, an old Swift, a failed
// manifest check and a failed SwiftPM step each exit 1 before install. A
// repository with no package yet passes without swift.
func TestSwiftBuildRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, want string }{
		{"missing declaration", "build: sample needs a readable ProgramVersion.swift"},
		{"pipe declaration", "build: sample needs a readable ProgramVersion.swift"},
		{"bin folder is a file", "build: resolve Swift install ancestor: check directory access"},
		{"bad declaration", "build: Sources/sample/ProgramVersion.swift must contain only a literal let programVersion = \"X.Y.Z\""},
		{"extra line", "must contain only a literal"},
		{"NUL", "must contain only a literal"},
		{"exit", "utility alias: --version failed with exit status 124"},
		{"wrong", "expected exactly"},
		{"noisy", "wrote diagnostics to stderr"},
		{"hang", "--version timed out after 5 seconds"},
		{"swift 5", "build: Swift 6.0 or newer is required; found 5.10"},
		{"manifest", "build: validate Package.swift: fix its tools-version declaration or manifest syntax"},
		{"describe", "build: inspect Swift products: fix Package.swift and retry"},
		{"format", "build: Swift formatting failed; fix the reported SwiftPM error and retry"},
		{"test", "build: tests failed; fix the reported SwiftPM error and retry"},
		{"release", "build: release build failed"},
		{"bin path", "build: resolve release binary path failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSwiftFix(t, "bin")
			version := filepath.Join(f.dir, "Sources/sample/ProgramVersion.swift")
			var extra []string
			switch tc.name {
			case "missing declaration":
				if err := os.Remove(version); err != nil {
					t.Fatal(err)
				}
			case "pipe declaration":
				// A pipe with no writer would stall a read.
				if err := os.Remove(version); err != nil {
					t.Fatal(err)
				}
				if out, err := exec.Command("mkfifo", version).CombinedOutput(); err != nil {
					t.Fatalf("mkfifo: %v %s", err, out)
				}
			case "bin folder is a file":
				// The sandbox resolves the bin folder without creating it.
				writeFiles(t, filepath.Dir(f.binHome), map[string]string{"swift-bin": "file\n"})
				extra = []string{"CODEX_SANDBOX=seatbelt", "SWIFT_BIN_HOME=" + filepath.Join(f.binHome, "bin")}
			case "bad declaration":
				writeFiles(t, f.dir, map[string]string{"Sources/sample/ProgramVersion.swift": "let programVersion = \"01.2.3\"\n"})
			case "extra line":
				writeFiles(t, f.dir, map[string]string{"Sources/sample/ProgramVersion.swift": "// utility\nlet programVersion = \"1.2.3\"\n"})
			case "NUL":
				writeFiles(t, f.dir, map[string]string{"Sources/sample/ProgramVersion.swift": "let programVersion = \"1.2.3\"\n\x00"})
			case "exit", "wrong", "noisy", "hang":
				extra = []string{"BEHAVIOR=" + tc.name}
			case "swift 5":
				extra = []string{"SWIFT_RELEASE=5.10"}
			case "manifest":
				extra = []string{"FAIL_PHASE=dump-package"}
			case "bin path":
				extra = []string{"FAIL_PHASE=bin-path"}
			default:
				extra = []string{"FAIL_PHASE=" + tc.name}
			}
			out, errOut, code := f.buildWithin(t, extra)
			// The bin folder check runs inside the install step, before any copy.
			installed := strings.Contains(out, "Install Swift executables") || exists(f.binHome)
			if tc.name == "bin folder is a file" {
				installed = strings.Contains(out, "not updated")
			}
			if code != 1 || !strings.Contains(errOut, tc.want) || installed || exists(f.private(t)) {
				t.Fatalf("exit %d, trace %q:\n%s%s", code, f.read(t, f.trace), out, errOut)
			}
			if tc.name != "hang" {
				return
			}
			// The probe's child ignores TERM; the deadline must still stop it.
			pid, err := os.ReadFile(filepath.Join(filepath.Dir(f.dir), "pids"))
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

// AT3: describe output that names an unsafe or duplicate product, a product
// without one executable target, or a target without exactly one
// ProgramVersion.swift fails before the build steps.
func TestSwiftProductRefusals(t *testing.T) {
	t.Parallel()
	const target = `{"name":"sample","path":"Sources/sample","sources":%s,"type":"executable"}`
	product := func(name string) string {
		return `{"name":"` + name + `","targets":["sample"],"type":{"executable":null}}`
	}
	describe := func(products, sources string) string {
		return `{"products":[` + products + `],"targets":[` + strings.Replace(target, "%s", sources, 1) + `]}`
	}
	good := `["ProgramVersion.swift","main.swift"]`
	for _, tc := range []struct{ name, describe, want string }{
		{"malformed", "{", "malformed JSON"},
		{"no arrays", `{"products":[]}`, "missing products or targets array"},
		{"unsafe name", describe(product("a/b"), good), "unsafe executable product name"},
		{"dot name", describe(product(".."), good), "unsafe executable product name"},
		{"duplicate name", describe(product("sample")+","+product("sample"), good), "duplicate executable product name"},
		{"no target", describe(`{"name":"sample","targets":["other"],"type":{"executable":null}}`, good),
			"sample: expected one executable target with source paths"},
		{"no declaration", describe(product("sample"), `["main.swift"]`),
			"sample: include exactly one ProgramVersion.swift in Sources/sample"},
		{"two declarations", describe(product("sample"), `["ProgramVersion.swift","nested/ProgramVersion.swift","main.swift"]`),
			"sample: include exactly one ProgramVersion.swift in Sources/sample"},
		{"two targets", `{"products":[{"name":"sample","targets":["sample","other"],"type":{"executable":null}}],"targets":[` +
			strings.Replace(target, "%s", good, 1) + "," +
			strings.Replace(strings.Replace(target, `"sample"`, `"other"`, 1), "%s", good, 1) + `]}`,
			"sample: expected one executable target with source paths"},
		{"product not an object", describe("1", good), "missing products or targets array"},
		{"number in targets", describe(`{"name":"sample","targets":["sample",1],"type":{"executable":null}}`, good),
			"sample: missing targets"},
		{"number in sources", describe(product("sample"), `["ProgramVersion.swift",1]`),
			"sample: expected one executable target with source paths"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSwiftFix(t, "two")
			out, errOut, code := f.build(t, []string{"DESCRIBE=" + tc.describe})
			if code != 1 || !strings.Contains(errOut, "build: inspect executable products: "+tc.want) ||
				strings.Contains(f.read(t, f.trace), "format") {
				t.Fatalf("exit %d, trace %q:\n%s%s", code, f.read(t, f.trace), out, errOut)
			}
		})
	}
	t.Run("shared target", func(t *testing.T) {
		t.Parallel()
		f := newSwiftFix(t, "bin")
		out := f.pass(t, nil)
		for _, name := range []string{"alias", "second"} {
			if !strings.Contains(out, name+": --version = v1.2.3") || !exists(filepath.Join(f.private(t), name)) {
				t.Fatalf("%s not built:\n%s", name, out)
			}
		}
	})
}

// AT4: --markdown runs only the Markdown checks for a Markdown-only change and
// the full build after another change, a product name or an unknown flag
// exits 2, and -v adds --verbose to the build steps only.
func TestSwiftBuildFlags(t *testing.T) {
	t.Parallel()
	f := newSwiftFix(t, "bin")
	writeFiles(t, f.dir, map[string]string{"notes.md": "notes\n"})
	if out := f.pass(t, nil, "--markdown"); !strings.Contains(out, "Markdown checks only") || f.read(t, f.trace) != "" {
		t.Fatalf("trace %q:\n%s", f.read(t, f.trace), out)
	}
	// A fixture of its own, since the full build runs swift and installs.
	g := newSwiftFix(t, "bin")
	git(t, g.dir, "tag", "v0.1.0")
	writeFiles(t, g.dir, map[string]string{"notes.md": "notes\n", "Sources/sample/main.swift": "print(1)\n"})
	const fallback = "\n==> Full build: Sources/sample/main.swift changed, and --markdown covers only Markdown\n"
	if out := g.pass(t, nil, "-m"); !strings.HasPrefix(out, fallback) || !strings.Contains(g.read(t, g.trace), "\ntest\n") ||
		!strings.Contains(out, "\nNext: ./build.sh prep ") || strings.Contains(out, "Markdown checks only") {
		t.Fatalf("a .swift change: trace %q:\n%s", g.read(t, g.trace), out)
	}
	for _, args := range [][]string{{"sample"}, {"-v", "sample"}, {"-x"}, {"--"}} {
		if _, _, code := f.build(t, nil, args...); code != 2 {
			t.Fatalf("%v exited %d", args, code)
		}
	}
	for _, flag := range []string{"-h", "-?", "--help"} {
		if out, _, code := f.build(t, nil, flag); code != 0 || !strings.Contains(out, "show verbose SwiftPM output") ||
			!strings.Contains(out, "-m, --markdown") {
			t.Fatalf("%s exited %d:\n%s", flag, code, out)
		}
	}
	if f.read(t, f.trace) != "" || exists(f.private(t)) {
		t.Fatalf("a refusal or help ran swift or installed: %q", f.read(t, f.trace))
	}
	git(t, f.dir, "checkout", "-q", "--", ".")
	f.pass(t, nil, "-v")
	for line := range strings.Lines(f.read(t, f.args)) {
		verbose := strings.Contains(line, "[--verbose]")
		step := strings.HasPrefix(line, "[build]") || strings.HasPrefix(line, "[test]")
		if verbose != step {
			t.Fatalf("--verbose on %q: %v", line, verbose)
		}
	}
	f.callLine(t, "build", "[--show-bin-path]", "[--verbose]")
}

// AT5: each product's help meets the help rules, line 3 has the form of a
// URL without a scheme, and a one-product target's README matches the help.
// Every probe runs in its probe folder.
func TestSwiftHelpCheck(t *testing.T) {
	t.Parallel()
	help := strings.ReplaceAll(swiftHelp, "NAME", "sample")
	usage := func(text string) string { return "### Usage\n\n```text\n" + text + "```\n" }
	for _, tc := range []struct {
		name, help, want string
		files            map[string]string
		env              []string
	}{
		{name: "compliant"},
		{name: "path on line 3", help: strings.Replace(swiftHelp, "example.com/sample", "example.com/sample/tool", 1)},
		{name: "scheme on line 3", help: strings.Replace(swiftHelp, "example.com/sample", "https://example.com/sample", 1),
			want: "help line 3 must be the utility's URL without a scheme"},
		{name: "no host on line 3", help: strings.Replace(swiftHelp, "example.com/sample", "sample", 1),
			want: "help line 3 must be the utility's URL without a scheme"},
		{name: "words on line 3", help: strings.Replace(swiftHelp, "example.com/sample", "sample tool", 1),
			want: "help line 3 must be the utility's URL without a scheme"},
		{name: "dots on line 3", help: strings.Replace(swiftHelp, "example.com/sample", ".../sample", 1),
			want: "help line 3 must be the utility's URL without a scheme"},
		{name: "user on line 3", help: strings.Replace(swiftHelp, "example.com/sample", "user@example.com", 1),
			want: "help line 3 must be the utility's URL without a scheme"},
		{name: "first line", help: strings.Replace(swiftHelp, "NAME v1.2.3", "NAME 1.2.3", 1), want: "help line 1 must be exactly"},
		{name: "matching README", files: map[string]string{"Sources/sample/README.md": usage(help)}},
		{name: "different README", files: map[string]string{"Sources/sample/README.md": usage("sample v1.2.3\n")},
			want: "utility sample: Sources/sample/README.md '### Usage' text block differs from the help"},
		{name: "shared target README", files: map[string]string{"Tools/Other CLI/README.md": usage("other\n")}},
		{name: "bad help in a shared target", env: []string{"BAD_HELP=alias"},
			want: "utility alias: help line 2 must be a one-line description with no trailing period"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSwiftFix(t, "bin")
			writeFiles(t, f.dir, tc.files)
			extra := tc.env
			if tc.help != "" {
				extra = append(extra, "HELP="+tc.help)
			}
			out, errOut, code := f.build(t, extra)
			if (code == 0) != (tc.want == "") || !strings.Contains(errOut, tc.want) {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			root, err := physical(f.dir)
			if err != nil {
				t.Fatal(err)
			}
			tmp, err := physical(f.tmp)
			if err != nil {
				t.Fatal(err)
			}
			// Each run of a probe has its own folder, inside the probe's folder in
			// the build's scratch folder.
			seen := map[string]bool{}
			for line := range strings.Lines(f.read(t, f.probes)) {
				fields := strings.SplitN(strings.TrimSuffix(line, "\n"), " ", 3)
				kind := "gavel-help."
				if len(fields) == 3 && fields[1] == "--version" {
					kind = "gavel-version."
				}
				if len(fields) != 3 {
					t.Fatalf("a probe left no record: %q", line)
				}
				probe := filepath.Dir(fields[2])
				if fields[2] == root || seen[fields[2]] || filepath.Dir(filepath.Dir(probe)) != tmp ||
					!strings.HasPrefix(filepath.Base(filepath.Dir(probe)), "gavel-swift-build.") ||
					!strings.HasPrefix(filepath.Base(probe), kind) || !strings.HasPrefix(filepath.Base(fields[2]), "run") {
					t.Fatalf("a probe ran outside its own folder: %q", line)
				}
				seen[fields[2]] = true
			}
		})
	}
}

// Only an absent README skips the Usage check. A README that is a pipe, a
// folder, a broken link or unreadable fails and is named, without a read
// that could stall. The check is the Go and Rust builds' too.
func TestHelpReadmeRefusals(t *testing.T) {
	t.Parallel()
	const want = "utility sample: Sources/sample/README.md must be a readable regular file; fix or remove it and retry"
	for _, kind := range []string{"pipe", "folder", "broken link", "unreadable"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			f := newSwiftFix(t, "bin")
			readme := filepath.Join(f.dir, "Sources/sample/README.md")
			var err error
			switch kind {
			case "pipe":
				var out []byte
				if out, err = exec.Command("mkfifo", readme).CombinedOutput(); err != nil {
					t.Fatalf("mkfifo: %v %s", err, out)
				}
			case "folder":
				err = os.Mkdir(readme, 0o755)
			case "broken link":
				err = os.Symlink("absent.md", readme)
			case "unreadable":
				if os.Geteuid() == 0 {
					t.Skip("root reads a file without read permission")
				}
				writeFiles(t, f.dir, map[string]string{"Sources/sample/README.md": "### Usage\n"})
				err = os.Chmod(readme, 0)
			}
			if err != nil {
				t.Fatal(err)
			}
			out, errOut, code := f.buildWithin(t, nil)
			if code != 1 || !strings.Contains(errOut, want) || strings.Contains(out, "Install Swift executables") {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// AT6: only a clean commit with a vX.Y.Z tag at HEAD, before and after the
// SwiftPM steps, installs into SWIFT_BIN_HOME; any other build installs into
// the private folder and says the Swift bin folder stays as it was.
func TestSwiftInstallFolder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		release bool
	}{{"release commit", true}, {"changed file", false}, {"no tag", false}, {"moved during the build", false},
		{"install variable", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSwiftFix(t, "two")
			if tc.name != "no tag" {
				git(t, f.dir, "tag", "v1.2.3")
			}
			var extra []string
			switch tc.name {
			case "release commit":
				// A set-ID bit on the product never reaches the installed copy.
				extra = []string{"PRODUCT_MODE=4755"}
			case "changed file":
				writeFiles(t, f.dir, map[string]string{"notes": "local\n"})
			case "moved during the build":
				extra = []string{"MOVE_TAG=v1.2.4"}
			case "install variable":
				// The build ignores the removed GAVEL_SWIFT_INSTALL and installs
				// the release commit.
				extra = []string{"GAVEL_SWIFT_INSTALL=0"}
			}
			out := f.pass(t, extra)
			private := f.private(t)
			for _, name := range []string{"sample", "second"} {
				if exists(filepath.Join(f.binHome, name)) != tc.release ||
					exists(filepath.Join(private, name)) != !tc.release {
					t.Fatalf("%s: bin %v, private %v:\n%s", name, exists(filepath.Join(f.binHome, name)),
						exists(filepath.Join(private, name)), out)
				}
			}
			if tc.release {
				info, err := os.Stat(filepath.Join(f.binHome, "sample"))
				if err != nil || info.Mode() != 0o755 {
					t.Fatalf("installed mode %v, %v", info.Mode(), err)
				}
			}
			if tc.release {
				return
			}
			home, err := physical(filepath.Dir(f.binHome))
			if err != nil {
				t.Fatal(err)
			}
			note := "so the utilities in " + filepath.Join(home, "swift-bin") + " stay as they were"
			if exists(f.binHome) || !strings.Contains(out, "installed: "+filepath.Join(private, "sample")) || !strings.Contains(out, note) {
				t.Fatalf("the private path or the note is missing, or the bin folder exists:\n%s", out)
			}
		})
	}
}

// AT7: the Codex sandbox builds without SwiftPM's sandbox, keeps the clang
// module cache in its scratch, and installs into a throwaway folder, even
// from a release commit.
func TestSwiftSandbox(t *testing.T) {
	t.Parallel()
	f := newSwiftFix(t, "two")
	git(t, f.dir, "tag", "v1.2.3")
	var installs []string
	f.rename = func(from, to string) error {
		installs = append(installs, to)
		return os.Rename(from, to)
	}
	out := f.pass(t, []string{"CODEX_SANDBOX=seatbelt"})
	tmp, err := physical(f.tmp)
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(f.read(t, f.envs)) {
		call, cache, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		scratch := filepath.Dir(cache)
		if (call == "--version") != (cache == "") || cache != "" && (filepath.Base(cache) != "clang-module-cache" ||
			filepath.Dir(scratch) != tmp || !strings.HasPrefix(filepath.Base(scratch), "gavel-swift-build.")) {
			t.Fatalf("%s ran with cache %q", call, cache)
		}
	}
	for _, line := range []string{f.callLine(t, "package", "[dump-package]"), f.callLine(t, "package", "[describe]"),
		f.callLine(t, "build", argv("build", "--scratch-path")), f.callLine(t, "test"),
		f.callLine(t, "build", argv("build", "-c", "release", "--scratch-path")), f.callLine(t, "build", "[--show-bin-path]")} {
		if !strings.Contains(line, "[--disable-sandbox]") {
			t.Fatalf("no --disable-sandbox in %q", line)
		}
	}
	// Only the release build drops debug information.
	for line := range strings.Lines(f.read(t, f.args)) {
		release := strings.HasPrefix(line, argv("build", "-c", "release", "--scratch-path"))
		if strings.Contains(line, argv("-debug-info-format", "none")) != release {
			t.Fatalf("debug info flags on %q", line)
		}
	}
	if len(installs) != 2 || filepath.Base(installs[0]) != "sample" || filepath.Base(installs[1]) != "second" {
		t.Fatalf("installs %v", installs)
	}
	for _, to := range installs {
		throwaway := filepath.Dir(to)
		if filepath.Base(throwaway) != "gavel-sandbox-install" || filepath.Dir(filepath.Dir(throwaway)) != tmp ||
			!strings.HasPrefix(filepath.Base(filepath.Dir(throwaway)), "gavel-swift-build.") {
			t.Fatalf("a sandbox install went to %s", to)
		}
	}
	// The throwaway folder goes with the build's scratch folder.
	if left, _ := filepath.Glob(filepath.Join(f.tmp, "gavel-*")); len(left) != 0 {
		t.Fatalf("the build left %v", left)
	}
	home, err := physical(filepath.Dir(f.binHome))
	if err != nil {
		t.Fatal(err)
	}
	f.rename = nil
	if !strings.Contains(out, "==> Codex sandbox") || !strings.Contains(out, "not updated: "+filepath.Join(home, "swift-bin", "sample")) ||
		!strings.Contains(out, "installed commands were not updated") || exists(f.binHome) || exists(f.private(t)) {
		t.Fatalf("sandbox install:\n%s", out)
	}
	// The build ignores the removed GAVEL_SWIFT_PREP, which once dropped the marker.
	writeFiles(t, filepath.Dir(f.dir), map[string]string{"args": ""})
	out = f.pass(t, []string{"CODEX_SANDBOX=seatbelt", "GAVEL_SWIFT_PREP=1"})
	if !strings.Contains(out, "Codex sandbox") || !strings.Contains(f.read(t, f.args), "--disable-sandbox") {
		t.Fatalf("GAVEL_SWIFT_PREP dropped the sandbox:\n%s", out)
	}
}

// AT8: install refuses names that collide in the install folder, stages
// every product before the first rename, and lists what it installed
// before a failed rename.
func TestSwiftInstallRules(t *testing.T) {
	t.Parallel()
	t.Run("collision", func(t *testing.T) {
		t.Parallel()
		f := newSwiftFix(t, "two")
		probe := filepath.Join(f.tmp, "Case")
		writeFiles(t, f.tmp, map[string]string{"Case": ""})
		if !exists(filepath.Join(f.tmp, "case")) {
			t.Skip("the temporary folder is case-sensitive")
		}
		if err := os.Remove(probe); err != nil {
			t.Fatal(err)
		}
		specs := []swiftSpec{{"Tool", "sample", "Sources/sample"}, {"tool", "sample", "Sources/sample"}}
		out, errOut, code := f.build(t, []string{"DESCRIBE=" + swiftDescribe(t, specs), "PRODUCTS=Tool tool"})
		entries, _ := os.ReadDir(f.private(t))
		if code != 1 || !strings.Contains(errOut, "executable product names collide on the destination filesystem") ||
			len(entries) != 0 {
			t.Fatalf("exit %d, entries %v:\n%s%s", code, entries, out, errOut)
		}
	})
	previous := func(t *testing.T, f *swiftFix) {
		t.Helper()
		git(t, f.dir, "tag", "v1.2.3")
		writeFiles(t, f.binHome, map[string]string{"sample": "previous\n", "second": "previous\n"})
	}
	stages := func(t *testing.T, f *swiftFix) {
		t.Helper()
		if found, _ := filepath.Glob(filepath.Join(f.binHome, "gavel-swift-*")); len(found) != 0 {
			t.Fatalf("staging files remain: %v", found)
		}
	}
	t.Run("failed stage", func(t *testing.T) {
		t.Parallel()
		f := newSwiftFix(t, "two")
		previous(t, f)
		out, errOut, code := f.build(t, []string{"BREAK_ARTIFACT=second"})
		if code != 1 || !strings.Contains(errOut, "build: expected regular executable") ||
			f.read(t, filepath.Join(f.binHome, "sample")) != "previous\n" || f.read(t, filepath.Join(f.binHome, "second")) != "previous\n" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		stages(t, f)
	})
	t.Run("failed rename", func(t *testing.T) {
		t.Parallel()
		f := newSwiftFix(t, "two")
		previous(t, f)
		calls := 0
		f.rename = func(from, to string) error {
			if calls++; calls == 2 {
				return os.ErrPermission
			}
			return os.Rename(from, to)
		}
		out, errOut, code := f.build(t, nil)
		bin, err := physical(f.binHome)
		if err != nil {
			t.Fatal(err)
		}
		if code != 1 || !strings.Contains(errOut, "build: executables installed before interruption or failure:\n    \""+
			filepath.Join(bin, "sample")+"\"\n") || !strings.Contains(errOut, `build: atomically install "second"`) ||
			f.read(t, filepath.Join(f.binHome, "sample")) == "previous\n" || f.read(t, filepath.Join(f.binHome, "second")) != "previous\n" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		stages(t, f)
	})
}

// Child repositories build first; a missing child stops the build before
// swift runs.
func TestSwiftChildren(t *testing.T) {
	t.Parallel()
	f := newSwiftFix(t, "lib")
	launcher := "#!/bin/sh\necho child built\n"
	writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "gavel-children-v1\n../child\n", "build.sh": launcher})
	if _, errOut, code := f.build(t, nil); code != 1 || !strings.Contains(errOut, "child ../child is missing") ||
		f.read(t, f.trace) != "" {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	child := filepath.Join(filepath.Dir(f.dir), "child")
	writeFiles(t, child, map[string]string{"build.sh": "#!/bin/sh\necho other\n"})
	if _, errOut, code := f.build(t, nil); code != 1 || !strings.Contains(errOut, "child ../child: build.sh differs from this repository's copy") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	writeFiles(t, child, map[string]string{"build.sh": launcher})
	for _, path := range []string{filepath.Join(f.dir, "build.sh"), filepath.Join(child, "build.sh")} {
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	out := f.pass(t, nil)
	if i := strings.Index(out, "child built"); i < 0 || i > strings.Index(out, "Check Swift formatting") {
		t.Fatalf("the child did not build first:\n%s", out)
	}
}

// TestSwiftOfflineSmoke builds with the installed Swift toolchain when
// smokeGate allows it. An untagged build installs every product into the
// private folder; a target with two or no ProgramVersion.swift fails.
func TestSwiftOfflineSmoke(t *testing.T) {
	t.Parallel()
	smokeGate(t, "swift", "GAVEL_SWIFT_SMOKE")
	f := newSwiftFix(t, "bin")
	main := `import Foundation

let name = URL(fileURLWithPath: CommandLine.arguments[0]).lastPathComponent
let arguments = Array(CommandLine.arguments.dropFirst())
if arguments == ["-v"] || arguments == ["--version"] || arguments == ["version"] {
  print("\(name) v\(programVersion)")
  exit(0)
}
print(
  "\(name) v\(programVersion)\nSample utility\nexample.com/sample\n\nUsage\n  \(name) [options]\n\n"
    + "Options\n  -h, -?, --help  show this help"
)
`
	manifest := `// swift-tools-version: 6.0
import PackageDescription

let package = Package(
  name: "sample",
  products: [
    .executable(name: "sample", targets: ["sample"]),
    .executable(name: "second", targets: ["AnotherCLI"]),
    .executable(name: "alias", targets: ["AnotherCLI"]),
    .library(name: "kit", targets: ["kit"]),
  ],
  targets: [
    .executableTarget(name: "sample"),
    .executableTarget(name: "AnotherCLI", path: "Tools/Other CLI"),
    .target(name: "kit"),
    .testTarget(name: "sampleTests", dependencies: ["kit"]),
  ]
)
`
	writeFiles(t, f.dir, map[string]string{"Package.swift": manifest, "Sources/sample/main.swift": main,
		"Tools/Other CLI/main.swift": main, "Tests/sampleTests/SampleTests.swift": "import Testing\nimport kit\n\n@Test func smoke() {}\n",
		"Sources/kit/Kit.swift": "/// The kit's value.\npublic let kit = 1\n"})
	git(t, f.dir, "add", "-A")
	git(t, f.dir, "commit", "-qm", "real package")
	f.env = append(f.env, "PATH="+os.Getenv("PATH"), "HOME="+os.Getenv("HOME"))
	out := f.pass(t, nil)
	for _, name := range []string{"sample", "second", "alias"} {
		if !exists(filepath.Join(f.private(t), name)) {
			t.Fatalf("%s not installed:\n%s", name, out)
		}
	}
	if f.read(t, f.trace) != "" {
		t.Fatalf("the fake swift ran instead of the real one: %q", f.read(t, f.trace))
	}
	duplicate := filepath.Join(f.dir, "Tools/Other CLI/nested/ProgramVersion.swift")
	writeFiles(t, f.dir, map[string]string{"Tools/Other CLI/nested/ProgramVersion.swift": "let otherVersion = \"1.0.0\"\n"})
	const want = "include exactly one ProgramVersion.swift in Tools/Other CLI"
	if _, errOut, code := f.build(t, nil); code != 1 || !strings.Contains(errOut, want) {
		t.Fatalf("two declarations: exit %d: %s", code, errOut)
	}
	for _, path := range []string{duplicate, filepath.Join(f.dir, "Tools/Other CLI/ProgramVersion.swift")} {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, errOut, code := f.build(t, nil); code != 1 || !strings.Contains(errOut, want) {
		t.Fatalf("no declaration: exit %d: %s", code, errOut)
	}
}
