package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func putCheck(t *testing.T, dir, body string, mode os.FileMode) {
	t.Helper()
	writeFiles(t, dir, map[string]string{"gavel/check.sh": body})
	if err := os.Chmod(filepath.Join(dir, "gavel/check.sh"), mode); err != nil {
		t.Fatal(err)
	}
}

// commitCheck commits the script and tags the commit, so a later Markdown
// change is the only change.
func commitCheck(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "add", "gavel/check.sh")
	git(t, dir, "commit", "-qm", "project check")
	git(t, dir, "tag", "v2.0.0")
}

// checkStack returns a committed fixture of one stack with its real
// dispatch, tools and environment. bin gives a code stack its utilities.
func checkStack(t *testing.T, stack string, bin bool) (dir string, env []string) {
	t.Helper()
	kind := "lib"
	if bin {
		kind = "bin"
	}
	switch stack {
	case "go":
		if !bin {
			f := newMarkdownFix(t, false)
			return f.dir, f.env
		}
		f := newGoBuildFix(t)
		writeFiles(t, f.dir, map[string]string{"plan.md": planHead})
		f.release(t)
		return f.dir, f.env
	case "rust":
		f := newRustFix(t, kind)
		return f.dir, f.env
	case "swift":
		f := newSwiftFix(t, kind)
		return f.dir, f.env
	}
	return newDocFix(t).dir, fixtureEnv()
}

// checkBuild runs gavel build in dir with env and returns stdout, stderr and
// the exit status.
func checkBuild(dir string, env []string, args ...string) (string, string, int) {
	var out, errOut bytes.Buffer
	b := fixtureBuilder(dir, slices.Clone(env), &out, &errOut)
	code := b.main("v1.0.0", append([]string{"v1.0.0"}, args...))
	return out.String(), errOut.String(), code
}

// timeLines matches the time lines at the start of the text.
var timeLines = regexp.MustCompile(`^\n==> Time by stage\n(    [a-z ]{12} +[0-9]+\.[0-9]s\n)+`)

// A full build calls the script before its first output and after its last
// step. A Markdown-only build makes the second call alone.
func TestProjectCheck(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"go", "rust", "swift", "doc"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			dir, env := checkStack(t, stack, true)
			putCheck(t, dir, "#!/bin/sh\nprintf 'ran %s %s %s %s %s\\n' \"$#\" \"$1\" \"$2\" \"$(pwd -P)\" \"$NO_COLOR\"\n", 0o755)
			commitCheck(t, dir)
			writeFiles(t, dir, map[string]string{"README.md": "# Change\n"})
			root, err := filepath.EvalSymlinks(dir)
			if err != nil {
				t.Fatal(err)
			}
			call := func(when, tier string) string {
				return "\n==> Run project checks\n    gavel/check.sh " + when + " " + tier + "\nran 2 " + when + " " + tier + " " + root + " 1\n"
			}
			// tail checks what follows the after call: the time lines, then
			// the next command of a full Rust or Swift build.
			tail := func(out, after string, next bool) {
				t.Helper()
				rest := strings.TrimPrefix(after, timeLines.FindString(after))
				if rest == after || next != strings.HasPrefix(rest, "\nNext: ./build.sh prep ") || !next && rest != "" {
					t.Fatalf("unexpected text after the last call: %q\n%s", after, out)
				}
			}
			full := func(tier, last string, args ...string) {
				t.Helper()
				out, errOut, code := checkBuild(dir, env, args...)
				first, rest, began := strings.Cut(out, call("before", tier))
				middle, after, ended := strings.Cut(rest, call("after", tier))
				if code != 0 || !began || !ended || first != "" || !strings.Contains(middle, last) || strings.Count(out, "\nran ") != 2 {
					t.Fatalf("%v: exit %d:\n%s%s", args, code, out, errOut)
				}
				tail(out, after, stack == "rust" || stack == "swift")
			}
			last := "stay as they were."
			if stack == "doc" {
				last = "plan.md lines fit"
			}
			full("default", last)
			full("sweep", last, "-c", "sweep")
			full("sweep", last, "--check=sweep")
			if stack != "doc" {
				for _, flag := range []string{"--markdown", "-m"} {
					out, errOut, code := checkBuild(dir, env, flag)
					first, after, found := strings.Cut(out, call("after", "markdown"))
					if code != 0 || !found || !strings.Contains(first, "plan.md lines fit") || strings.Count(out, "\nran ") != 1 {
						t.Fatalf("%s: exit %d:\n%s%s", flag, code, out, errOut)
					}
					tail(out, after, false)
				}
				writeFiles(t, dir, map[string]string{"notes.txt": "note\n"})
				if out, errOut, code := checkBuild(dir, env, "-m"); code != 1 || strings.Contains(out, "\nran ") ||
					!strings.Contains(errOut, "notes.txt changed") {
					t.Fatalf("a change outside Markdown: exit %d:\n%s%s", code, out, errOut)
				}
				if err := os.Remove(filepath.Join(dir, "notes.txt")); err != nil {
					t.Fatal(err)
				}
			}
			// A failed built-in check stops the build before the after call.
			writeFiles(t, dir, map[string]string{"README.md": "AC42\n"})
			failed := func(calls int, args ...string) {
				t.Helper()
				out, errOut, code := checkBuild(dir, env, args...)
				if code != 1 || !strings.Contains(errOut, "bare identifier") ||
					strings.Contains(out, "gavel/check.sh after") || strings.Count(out, "\nran ") != calls {
					t.Fatalf("%v: failed built-in check: exit %d:\n%s%s", args, code, out, errOut)
				}
			}
			failed(1)
			if stack != "doc" {
				failed(0, "-m")
			}
		})
	}
}

// These are the two streams from gavel v0.57.0 with the same fixtures.
// Only the scratch folder names change between runs. Stderr was empty.
func TestProjectCheckAbsent(t *testing.T) {
	t.Parallel()
	const scans = `==> Check markdown for bare AC, AT, and IE identifiers
    No bare AC, AT, or IE identifiers found.

==> Check plan.md line width and layout
`
	const plan = "    plan.md lines fit and its IE items sit under ### Deferred or ### Open.\n"
	const markdown = "\n==> Markdown checks only; run ./build.sh before Package\n\n"
	const next = "\nNext: ./build.sh prep v1.2.4 \"<release message>\"\n"
	const rust = `
==> Check Rust formatting
    cargo fmt --check

==> Run Clippy
    cargo clippy --all-targets --all-features --target-dir <rust-target> -- -D warnings

==> Run tests
    cargo test --all-targets --all-features --target-dir <rust-target>

==> Build release artifacts
    cargo build --release --target-dir <rust-target>
`
	const swift = `
==> Check Swift formatting
    swift format lint --strict Package.swift Sources/kit/Kit.swift Tests/sampleTests/SampleTests.swift

==> Build Swift package
    swift build --scratch-path <swift-build> -Xswiftc -warnings-as-errors

==> Run Swift tests
    swift test --scratch-path <swift-build> -Xswiftc -warnings-as-errors

==> Build Swift release artifacts
    swift build -c release --scratch-path <swift-build> -Xswiftc -warnings-as-errors
`
	for _, stack := range []string{"go", "rust", "swift", "doc"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			var dir string
			var env []string
			checks, want := scans+plan, ""
			switch stack {
			case "go":
				f := newMarkdownFix(t, false)
				dir, env = f.dir, f.env
				checks = scans + "    No plan.md; nothing to check.\n"
				want = "\n==> Skip Go steps: no .go files yet\n\n" + checks
			case "rust":
				f := newRustFix(t, "lib")
				dir, env = f.dir, f.env
				want = "\n==> Validate utility version declarations\n" + checks + rust + next
			case "swift":
				f := newSwiftFix(t, "lib")
				dir, env = f.dir, f.env
				want = checks + swift + next
			case "doc":
				dir, env = newDocFix(t).dir, fixtureEnv()
				want = checks
			}
			git(t, dir, "tag", "v1.2.3")
			run := func(want string, args ...string) {
				t.Helper()
				var out, errOut bytes.Buffer
				b := fixtureBuilder(dir, slices.Clone(env), &out, &errOut)
				code := b.main("v1.0.0", append([]string{"v1.0.0"}, args...))
				got := out.String()
				if stack == "rust" || stack == "swift" {
					tmp, err := filepath.EvalSymlinks(b.getenv("TMPDIR"))
					if err != nil {
						t.Fatal(err)
					}
					scratch := regexp.MustCompile(regexp.QuoteMeta(tmp) + `/gavel-(rust-target|swift-build)\.[0-9]+`)
					got = scratch.ReplaceAllString(got, "<$1>")
				}
				if code != 0 || got != want || errOut.Len() != 0 {
					t.Fatalf("%v: exit %d:\n%s%s\nwant:\n%s", args, code, got, errOut.String(), want)
				}
			}
			run(want)
			if stack != "doc" {
				run(markdown+checks, "--markdown")
			}
		})
	}
}

// Compare a full compile and install with the output captured from v0.57.0.
func TestProjectCheckAbsentGoUtilities(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	f.release(t)
	out, errOut, code := f.build(t, nil)
	out = strings.ReplaceAll(out, filepath.Dir(f.dir), "<base>")
	out = regexp.MustCompile(`(gavel-go-build|build-cover)\.[0-9]+`).ReplaceAllString(out, "$1.N")
	want := readText("testdata/go-without-check.txt")
	if code != 0 || errOut != "" || out != want {
		t.Fatalf("exit %d:\n%s%s\nwant:\n%s", code, out, errOut, want)
	}
}

func TestProjectCheckRefusal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, reason string
	}{
		{"no bits", "no execute bit"},
		{"other users only", "current user cannot execute"},
		{"folder", "regular file"},
		{"broken link", "cannot inspect"},
		{"inaccessible path", "cannot inspect"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFix(t)
			// A child lookup would fail with a different diagnostic.
			writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "gavel-children-v1\n../absent\n"})
			path := filepath.Join(f.dir, "gavel/check.sh")
			switch tc.name {
			case "no bits":
				putCheck(t, f.dir, "#!/bin/sh\n", 0o644)
			case "other users only":
				if os.Geteuid() == 0 {
					t.Skip("root can execute a file with any execute bit")
				}
				putCheck(t, f.dir, "#!/bin/sh\n", 0o655)
			case "folder":
				if err := os.Mkdir(path, 0o755); err != nil {
					t.Fatal(err)
				}
			case "broken link":
				if err := os.Symlink("missing", path); err != nil {
					t.Fatal(err)
				}
			case "inaccessible path":
				if os.Geteuid() == 0 {
					t.Skip("root can search a locked folder")
				}
				if err := os.Chmod(filepath.Dir(path), 0o600); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(filepath.Dir(path), 0o700)
			}
			out, errOut, code := f.build(t, nil)
			if code != 1 || strings.Contains(out, "==>") || f.traced() != "" ||
				!strings.Contains(errOut, "gavel/check.sh") || !strings.Contains(errOut, tc.reason) ||
				strings.Contains(errOut, "chmod +x gavel/check.sh") != (tc.name == "no bits") {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

func TestProjectCheckLink(t *testing.T) {
	t.Parallel()
	f := newMarkdownFix(t, false)
	writeFiles(t, f.dir, map[string]string{"gavel/actual": "#!/bin/sh\necho \"linked $*\"\n"})
	if err := os.Chmod(filepath.Join(f.dir, "gavel/actual"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("actual", filepath.Join(f.dir, "gavel/check.sh")); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := f.build(t, nil)
	if code != 0 || !strings.Contains(out, "no .go files yet") || strings.Count(out, "linked before default\n") != 1 ||
		strings.Count(out, "linked after default\n") != 1 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}

// The build refuses a tier it cannot pass, before any call, and each
// stack's help names the flag and both calls.
func TestProjectCheckTier(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"go", "rust", "swift", "doc"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			dir, env := checkStack(t, stack, false)
			marker := filepath.Join(t.TempDir(), "calls")
			env = append(env, "CHECK_MARKER="+marker)
			putCheck(t, dir, "#!/bin/sh\necho \"$*\" >>\"$CHECK_MARKER\"\n", 0o755)
			refused := [][]string{{"-c"}, {"-c", "Sweep"}, {"-c", "9a"}, {"--check="}, {"--check=a_b"},
				{"-c", strings.Repeat("a", 33)}, {"-c", "markdown"}, {"--check=markdown"}, {"-c", "a", "--check=b"}}
			if stack != "doc" {
				refused = append(refused, []string{"-c", "a", "-m"}, []string{"--markdown", "--check=a"})
			}
			for _, args := range refused {
				out, errOut, code := checkBuild(dir, env, args...)
				if code != 2 || out != "" || strings.Count(errOut, "\n") != 1 || exists(marker) {
					t.Fatalf("%v: exit %d:\n%s%s", args, code, out, errOut)
				}
			}
			for _, flag := range []string{"-h", "-?", "--help"} {
				out, errOut, code := checkBuild(dir, env, flag)
				if code != 0 || errOut != "" || exists(marker) || !strings.Contains(out, "-c, --check=TIER") ||
					!strings.Contains(out, "gavel/check.sh before TIER") || !strings.Contains(out, "gavel/check.sh after TIER") {
					t.Fatalf("%s: exit %d:\n%s%s", flag, code, out, errOut)
				}
			}
			longest := "a" + strings.Repeat("-1", 15) + "z"
			if out, errOut, code := checkBuild(dir, env, "-c", longest); code != 0 ||
				readText(marker) != "before "+longest+"\nafter "+longest+"\n" {
				t.Fatalf("a tier of 32 characters: exit %d:\n%s%s", code, out, errOut)
			}
			if err := os.Remove(filepath.Join(dir, "gavel/check.sh")); err != nil {
				t.Fatal(err)
			}
			out, errOut, code := checkBuild(dir, env, "--check=sweep")
			if code != 2 || out != "" || strings.Count(errOut, "\n") != 1 || !strings.Contains(errOut, "gavel/check.sh") {
				t.Fatalf("a tier with no script: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// A failed before call stops the build before any child and any step. A
// passing one skips nothing.
func TestProjectCheckBefore(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	child := filepath.Join(filepath.Dir(f.dir), "child")
	marker := filepath.Join(t.TempDir(), "child-built")
	const launcher = "#!/bin/sh\n: >\"$CHILD_MARKER\"\n"
	writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "gavel-children-v1\n../child\n", "build.sh": launcher})
	writeFiles(t, child, map[string]string{"build.sh": launcher})
	for _, dir := range []string{f.dir, child} {
		if err := os.Chmod(filepath.Join(dir, "build.sh"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f.env = append(f.env, "CHILD_MARKER="+marker)
	f.release(t)
	putCheck(t, f.dir, "#!/bin/sh\necho \"checked $*\"\n[ \"$1\" = after ] || exit \"${BEFORE_STATUS:-0}\"\n", 0o755)
	out, errOut, code := f.build(t, []string{"BEFORE_STATUS=3"})
	failedLines := regexp.MustCompile(`\n==> Time by stage\n    check before +[0-9]+\.[0-9]s  failed\n    total +[0-9]+\.[0-9]s\n$`)
	if code != 1 || !strings.HasSuffix(errOut, "gavel/check.sh before default failed: exit status 3\n") ||
		exists(marker) || f.traced() != "" || strings.Count(out, "checked ") != 1 || strings.Contains(out, "Build child") ||
		!failedLines.MatchString(out) {
		t.Fatalf("failed before call: exit %d:\n%s%s", code, out, errOut)
	}
	out, errOut, code = f.build(t, nil)
	if code != 0 || !exists(marker) || !strings.Contains(f.traced(), "\ntest ") || !strings.Contains(out, "checked after default\n") {
		t.Fatalf("passing before call: exit %d:\n%s%s\n%s", code, out, errOut, f.traced())
	}
}

// A failed after call fails the build, with its own output, a marked time
// line and no next command. This run's utilities are gone, and the installed
// ones stay.
func TestProjectCheckAfterFailure(t *testing.T) {
	t.Parallel()
	const script = "#!/bin/sh\n[ \"$1\" = after ] || exit 0\nprintf '%s' \"${GAVEL_CHECK_BIN-unset}\" >\"$CHECK_OUT\"\n" +
		"echo output\necho diagnostic >&2\nexit 3\n"
	failedLines := regexp.MustCompile(`\n    check after +[0-9]+\.[0-9]s  failed\n    total +[0-9]+\.[0-9]s\n$`)
	for _, stack := range []string{"go", "rust", "swift"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			dir, env := checkStack(t, stack, true)
			mark := filepath.Join(t.TempDir(), "bin")
			env = append(env, "CHECK_OUT="+mark)
			putCheck(t, dir, script, 0o755)
			commitCheck(t, dir)
			writeFiles(t, dir, map[string]string{"README.md": "# Change\n"})
			for _, tier := range []string{"default", "markdown"} {
				var args []string
				if tier == "markdown" {
					args = []string{"--markdown"}
				}
				out, errOut, code := checkBuild(dir, env, args...)
				want := "diagnostic\ngavel/check.sh after " + tier + " failed: exit status 3\n"
				if code != 1 || !strings.Contains(out, "\noutput\n") || !strings.HasSuffix(errOut, want) ||
					strings.Contains(out, "Next:") || !failedLines.MatchString(out) {
					t.Fatalf("%s: exit %d:\n%s%s", tier, code, out, errOut)
				}
				bin := readText(mark)
				if tier == "markdown" && bin != "unset" ||
					tier == "default" && (filepath.Base(bin) != checkBinName || exists(bin) || exists(filepath.Dir(bin))) {
					t.Fatalf("%s: this run's utilities at %q", tier, bin)
				}
			}
			if len(checkInstalled(t, stack, dir, env)) == 0 {
				t.Fatal("lost the installed utilities")
			}
		})
	}
}

// checkNames are the utilities that each stack's fixture builds.
var checkNames = map[string][]string{"go": {"alpha", "widget", "zeta"}, "rust": {"sample"}, "swift": {"sample", "second", "alias"}}

// checkInstalled returns the installed utilities' paths in the private
// folder, and fails the test when one is missing.
func checkInstalled(t *testing.T, stack, dir string, env []string) []string {
	t.Helper()
	private, err := fixtureBuilder(dir, slices.Clone(env), &bytes.Buffer{}, &bytes.Buffer{}).privatePath()
	if err != nil {
		t.Fatal(err)
	}
	if stack == "rust" {
		private = filepath.Join(private, "bin")
	}
	var paths []string
	for _, name := range checkNames[stack] {
		path := filepath.Join(private, name)
		if !exists(path) {
			t.Fatalf("no installed utility at %s", path)
		}
		paths = append(paths, path)
	}
	return paths
}

// recordCalls writes what each call sees under CHECK_OUT/<when>: the
// utilities' folder, PATH, where PATH leads for each name in CHECK_NAMES, and
// a copy of the folder. It walks PATH itself, since the shell answers for a
// name such as alias with its own command.
const recordCalls = `#!/bin/sh
set -eu
out="$CHECK_OUT/$1"
mkdir -p "$out"
printf '%s' "${GAVEL_CHECK_BIN-unset}" >"$out/bin"
printf '%s' "$PATH" >"$out/path"
for name in $CHECK_NAMES; do
  found=none
  old_ifs=$IFS
  IFS=:
  for dir in $PATH; do
    if [ "$found" = none ] && [ -x "$dir/$name" ]; then found="$dir/$name"; fi
  done
  IFS=$old_ifs
  echo "$found"
done >"$out/found"
if [ -n "${GAVEL_CHECK_BIN-}" ]; then cp -Rp "$GAVEL_CHECK_BIN" "$out/copies"; fi
`

// Only the after call of a full build that built utilities names this run's
// copies and finds them first on PATH. No other call, step or child does,
// whatever the caller's environment holds.
func TestProjectCheckBin(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"go", "rust", "swift", "doc", "rust lib"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			lib := stack == "rust lib"
			stack := strings.TrimSuffix(stack, " lib")
			dir, env := checkStack(t, stack, !lib)
			names := checkNames[stack]
			if lib {
				names = nil
			}
			// The caller's PATH leads to an older utility of each name.
			old := t.TempDir()
			for _, name := range append([]string{"sample"}, names...) {
				writeFiles(t, old, map[string]string{name: "#!/bin/sh\necho old\n"})
				if err := os.Chmod(filepath.Join(old, name), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			var b builder
			b.env = env
			callerPath := old + ":" + b.getenv("PATH")
			env = append(slices.Clone(env), "PATH="+callerPath, "GAVEL_CHECK_BIN=/caller/value", "CHECK_NAMES="+strings.Join(names, " "))
			putCheck(t, dir, recordCalls, 0o755)
			commitCheck(t, dir)
			writeFiles(t, dir, map[string]string{"README.md": "# Change\n"})
			run := func(args ...string) string {
				t.Helper()
				out := t.TempDir()
				step := "printf '%s' \"${GAVEL_CHECK_BIN-unset}\" >\"$CHECK_OUT/step\""
				stdout, errOut, code := checkBuild(dir, append(slices.Clone(env), "CHECK_OUT="+out, "FAKE_BUILD_RUN="+step), args...)
				if code != 0 {
					t.Fatalf("%v: exit %d:\n%s%s", args, code, stdout, errOut)
				}
				return out
			}
			found := func(folder string) string {
				lines := ""
				for _, name := range names {
					lines += filepath.Join(folder, name) + "\n"
				}
				return lines
			}
			// plain checks a call that must see the caller's environment.
			plain := func(out, when string) {
				t.Helper()
				at := filepath.Join(out, when)
				if readText(at+"/bin") != "unset" || readText(at+"/path") != callerPath || readText(at+"/found") != found(old) {
					t.Fatalf("%s: bin %q, path %q, found %q", when, readText(at+"/bin"), readText(at+"/path"), readText(at+"/found"))
				}
			}
			out := run()
			plain(out, "before")
			if len(names) == 0 {
				plain(out, "after")
				return
			}
			bin := readText(out + "/after/bin")
			if filepath.Base(bin) != checkBinName || exists(bin) || readText(out+"/after/path") != bin+":"+callerPath ||
				readText(out+"/after/found") != found(bin) {
				t.Fatalf("after: bin %q, path %q, found %q", bin, readText(out+"/after/path"), readText(out+"/after/found"))
			}
			// The install folder still holds the utilities, so it is another folder.
			installed := checkInstalled(t, stack, dir, env)
			for i, name := range names {
				built := installed[i]
				if stack != "go" {
					built = b.getenv("SAMPLE_BIN")
				}
				copied := filepath.Join(out, "after/copies", name)
				info, err := os.Stat(copied)
				if err != nil || info.Mode().Perm()&0o111 != 0o111 || readText(copied) != readText(built) || readText(copied) == "" {
					t.Fatalf("%s: this run's copy differs from the built utility: %v", name, err)
				}
			}
			if stack == "go" && readText(out+"/step") != "unset" {
				t.Fatalf("a build step saw the utilities' folder: %q", readText(out+"/step"))
			}
			out = run("--markdown")
			plain(out, "after")
			if exists(filepath.Join(out, "before")) {
				t.Fatal("a Markdown-only build made the before call")
			}
		})
	}
}

// The build chooses its install folder after the before call: a tracked file
// that the call changes makes a release commit install privately.
func TestProjectCheckBeforeEdit(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	writeFiles(t, f.dir, map[string]string{"notes.txt": "note\n"})
	putCheck(t, f.dir, "#!/bin/sh\nif [ \"$1\" = before ] && [ -n \"${EDIT-}\" ]; then echo more >>notes.txt; fi\n", 0o755)
	f.release(t)
	installed := filepath.Join(f.gopath, "bin", "alpha")
	out, errOut, code := f.build(t, []string{"EDIT=1"})
	if code != 0 || exists(installed) || !exists(filepath.Join(f.private(t), "alpha")) || !strings.Contains(out, "stay as they were.") {
		t.Fatalf("a before call that changes a tracked file: exit %d:\n%s%s", code, out, errOut)
	}
	git(t, f.dir, "checkout", "notes.txt")
	if out, errOut, code := f.build(t, nil); code != 0 || !exists(installed) {
		t.Fatalf("a release commit with a script: exit %d:\n%s%s", code, out, errOut)
	}
}

// A Rust check gets the binary that cargo install compiled with every
// feature, which is the installed one, not the one of the release build.
func TestProjectCheckRustInstalled(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "bin")
	featured := filepath.Join(t.TempDir(), "featured")
	var b builder
	b.env = f.env
	writeFiles(t, filepath.Dir(featured), map[string]string{"featured": readText(b.getenv("SAMPLE_BIN")) + "# every feature\n"})
	if err := os.Chmod(featured, 0o755); err != nil {
		t.Fatal(err)
	}
	putCheck(t, f.dir, "#!/bin/sh\n[ \"$1\" = after ] || exit 0\ncmp -s \"$GAVEL_CHECK_BIN/sample\" \"$INSTALL_BIN\"\n", 0o755)
	env := append(slices.Clone(f.env), "INSTALL_BIN="+featured)
	out, errOut, code := checkBuild(f.dir, env)
	if code != 0 || readText(checkInstalled(t, "rust", f.dir, env)[0]) != readText(featured) {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}

// A utility may have the name of the folder's own kind: no name collides.
func TestProjectCheckBinName(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	writeFiles(t, f.dir, map[string]string{"cmd/gavel-check-bin/main.go": "package main\n\nconst programVersion = \"1.0.0\"\n\nfunc main() {}\n"})
	putCheck(t, f.dir, "#!/bin/sh\n[ \"$1\" = after ] || exit 0\ntest -x \"$GAVEL_CHECK_BIN/gavel-check-bin\" && test -x \"$GAVEL_CHECK_BIN/alpha\"\n", 0o755)
	if out, errOut, code := f.build(t, nil); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}

// PATH cannot hold a folder whose path has a colon, so the build refuses the
// after call with one message, after the install, and removes its folders.
func TestProjectCheckBinColon(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	tmp := filepath.Join(filepath.Dir(f.dir), "tmp:dir")
	if err := os.Mkdir(tmp, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "after")
	putCheck(t, f.dir, "#!/bin/sh\n[ \"$1\" = after ] || exit 0\n: >\"$CHECK_MARKER\"\n", 0o755)
	out, errOut, code := f.build(t, []string{"TMPDIR=" + tmp, "CHECK_MARKER=" + marker})
	left, _ := filepath.Glob(filepath.Join(tmp, "*"))
	if code != 1 || exists(marker) || strings.Count(errOut, "\n") != 1 || !strings.Contains(errOut, "holds a colon; set TMPDIR") ||
		!strings.Contains(errOut, filepath.Join(tmp, "gavel-go-build.")) || len(left) != 0 ||
		!exists(filepath.Join(f.private(t), "alpha")) || strings.Contains(out, "Next:") ||
		!regexp.MustCompile(`\n    check after +[0-9]+\.[0-9]s  failed\n`).MatchString(out) {
		t.Fatalf("exit %d, left %v:\n%s%s", code, left, out, errOut)
	}
	if out, errOut, code := f.build(t, []string{"CHECK_MARKER=" + marker}); code != 0 || !exists(marker) {
		t.Fatalf("a folder with no colon: exit %d:\n%s%s", code, out, errOut)
	}
}

// Two builds of one checkout at once each get their own folder of
// utilities, whole while the other build runs.
func TestProjectCheckBinTwoBuilds(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "bin")
	seen := t.TempDir()
	// Each after call waits for the other's, so the two overlap.
	putCheck(t, f.dir, `#!/bin/sh
set -eu
[ "$1" = after ] || exit 0
printf '%s' "$GAVEL_CHECK_BIN" >"$CHECK_OUT/$$"
i=0
while set -- "$CHECK_OUT"/*; [ "$#" -lt 2 ] && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
[ "$#" -eq 2 ]
test -x "$GAVEL_CHECK_BIN/sample"
cmp -s "$GAVEL_CHECK_BIN/sample" "$SAMPLE_BIN"
`, 0o755)
	env := append(slices.Clone(f.env), "CHECK_OUT="+seen)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if out, errOut, code := checkBuild(f.dir, env); code != 0 {
				t.Errorf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
	wg.Wait()
	files, err := filepath.Glob(filepath.Join(seen, "*"))
	if err != nil || len(files) != 2 {
		t.Fatalf("after calls: %v, %v", files, err)
	}
	one, two := readText(files[0]), readText(files[1])
	if one == two || filepath.Base(one) != checkBinName || filepath.Base(two) != checkBinName || exists(one) || exists(two) {
		t.Fatalf("the two builds' folders: %q and %q", one, two)
	}
}

// A signal during the after call ends the build with 128 plus the signal,
// removes this run's utilities and prints no time line.
func TestProjectCheckSignal(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	mark := filepath.Join(t.TempDir(), "bin")
	putCheck(t, f.dir, "#!/bin/sh\n[ \"$1\" = after ] || exit 0\nprintf '%s' \"$GAVEL_CHECK_BIN\" >\"$CHECK_OUT\"\n"+
		"test -x \"$GAVEL_CHECK_BIN/alpha\" || exit 3\nkill -TERM \"$PPID\"\nsleep 5\n", 0o755)
	cmd, out := startGoBuild(t, f, "CHECK_OUT="+mark)
	_ = cmd.Wait()
	bin := readText(mark)
	if cmd.ProcessState.ExitCode() != 143 || filepath.Base(bin) != checkBinName || exists(bin) ||
		!strings.Contains(out.String(), "gavel/check.sh after default") || strings.Contains(out.String(), "Time by stage") {
		t.Fatalf("exit %v, utilities at %q:\n%s", cmd.ProcessState, bin, out)
	}
	f.noArtifacts(t)
}

// In the Codex sandbox a call whose Go cache cannot be written gets one of
// the build's own, the same in both calls and gone after the build. Every
// other call keeps the caller's.
func TestProjectCheckSandboxCache(t *testing.T) {
	t.Parallel()
	const script = "#!/bin/sh\nset -eu\nstate=absent\nif [ -d \"$GOCACHE\" ]; then : >\"$GOCACHE/written-$1\"; state=written; fi\n" +
		"printf '%s %s %s\\n' \"$state\" \"${CODEX_SANDBOX-unset}\" \"$GOCACHE\" >>\"$CHECK_OUT\"\n"
	for _, stack := range []string{"rust", "doc"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			dir, env := checkStack(t, stack, false)
			// The host of the tests may itself be the sandbox.
			env = slices.DeleteFunc(slices.Clone(env), func(entry string) bool { return strings.HasPrefix(entry, "CODEX_SANDBOX=") })
			putCheck(t, dir, script, 0o755)
			// A regular file in the cache's place cannot be written, even by root.
			blocked := filepath.Join(t.TempDir(), "file")
			writeFiles(t, filepath.Dir(blocked), map[string]string{"file": "keep"})
			open := t.TempDir()
			tmp := t.TempDir()
			for _, tc := range []struct {
				name, cache, sandbox string
				own                  bool
			}{
				{"sandbox, closed cache", blocked, "seatbelt", true},
				{"sandbox, open cache", open, "seatbelt", false},
				{"no sandbox, closed cache", blocked, "", false},
			} {
				calls := filepath.Join(t.TempDir(), "calls")
				run := append(slices.Clone(env), "GOCACHE="+tc.cache, "CHECK_OUT="+calls, "TMPDIR="+tmp)
				sandbox := "unset"
				if tc.sandbox != "" {
					run, sandbox = append(run, "CODEX_SANDBOX="+tc.sandbox), tc.sandbox
				}
				out, errOut, code := checkBuild(dir, run)
				lines := strings.Split(strings.TrimSuffix(readText(calls), "\n"), "\n")
				if code != 0 || len(lines) != 2 || lines[0] != lines[1] {
					t.Fatalf("%s: exit %d, calls %q:\n%s%s", tc.name, code, lines, out, errOut)
				}
				fields := strings.SplitN(lines[0], " ", 3)
				state, mode, cache := fields[0], fields[1], fields[2]
				if mode != sandbox {
					t.Fatalf("%s: CODEX_SANDBOX in the calls is %q", tc.name, mode)
				}
				if !tc.own {
					if cache != tc.cache || (state == "written") != (tc.cache == open) ||
						tc.cache == open && !(exists(open+"/written-before") && exists(open+"/written-after")) {
						t.Fatalf("%s: the calls got the Go cache %q, %s", tc.name, cache, state)
					}
					continue
				}
				// Both calls wrote into the folder, and the build then removed it.
				if state != "written" || !strings.HasPrefix(filepath.Base(cache), "gavel-check-cache.") || exists(cache) ||
					readText(blocked) != "keep" {
					t.Fatalf("%s: the calls got the Go cache %q, %s", tc.name, cache, state)
				}
			}
			if left, _ := filepath.Glob(filepath.Join(tmp, "gavel-check-cache.*")); len(left) != 0 {
				t.Fatalf("the build left %v", left)
			}
		})
	}
}

// fileClock is a clock that the fixture's scripts set: a file that holds
// the seconds since the build began.
func fileClock(path string) func() time.Time {
	return func() time.Time {
		seconds, _ := strconv.Atoi(strings.TrimSpace(readText(path)))
		return time.Unix(int64(1000+seconds), 0)
	}
}

// Each stage's line holds its own time: the scripts, the child's launcher
// and the first compile each set the clock.
func TestProjectCheckTimes(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	clock := filepath.Join(t.TempDir(), "clock")
	child := filepath.Join(filepath.Dir(f.dir), "child")
	const launcher = "#!/bin/sh\necho 7 >\"$CLOCK\"\n"
	writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "gavel-children-v1\n../child\n", "build.sh": launcher})
	writeFiles(t, child, map[string]string{"build.sh": launcher})
	for _, dir := range []string{f.dir, child} {
		if err := os.Chmod(filepath.Join(dir, "build.sh"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f.release(t)
	putCheck(t, f.dir, "#!/bin/sh\ncase \"$1\" in before) echo 2 ;; after) echo 20 ;; esac >\"$CLOCK\"\nexit \"${STATUS:-0}\"\n", 0o755)
	run := func(extra ...string) (string, string, int) {
		writeFiles(t, filepath.Dir(clock), map[string]string{"clock": "0\n"})
		// The fake go runs FAKE_BUILD_RUN once for each marker.
		if err := os.Remove(f.trace + ".ran"); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		env := append(slices.Clone(f.env), "CLOCK="+clock, "FAKE_BUILD_RUN=echo 17 >\"$CLOCK\"")
		b := fixtureBuilder(f.dir, append(env, extra...), &out, &errOut)
		b.now = fileClock(clock)
		code := b.main("v1.0.0", []string{"v1.0.0"})
		return out.String(), errOut.String(), code
	}
	const want = `
==> Time by stage
    check before      2.0s
    children          5.0s
    build            10.0s
    check after       3.0s
    total            20.0s
`
	if out, errOut, code := run(); code != 0 || !strings.HasSuffix(out, want) {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	const failed = `
==> Time by stage
    check before      2.0s  failed
    total             2.0s
`
	if out, errOut, code := run("STATUS=3"); code != 1 || !strings.HasSuffix(out, failed) {
		t.Fatalf("failed before call: exit %d:\n%s%s", code, out, errOut)
	}
	// A failed child leaves no build line.
	const broken = "#!/bin/sh\necho 7 >\"$CLOCK\"\nexit 1\n"
	writeFiles(t, f.dir, map[string]string{"build.sh": broken})
	writeFiles(t, child, map[string]string{"build.sh": broken})
	const failedChild = `
==> Time by stage
    check before      2.0s
    children          5.0s  failed
    total             7.0s
`
	if out, errOut, code := run(); code != 1 || !strings.HasSuffix(out, failedChild) {
		t.Fatalf("failed child: exit %d:\n%s%s", code, out, errOut)
	}
	if err := os.Remove(filepath.Join(f.dir, "gavel/check.sh")); err != nil {
		t.Fatal(err)
	}
	writeFiles(t, f.dir, map[string]string{"build.sh": launcher})
	writeFiles(t, child, map[string]string{"build.sh": launcher})
	if out, errOut, code := run(); code != 0 || strings.Contains(out, "Time by stage") {
		t.Fatalf("no script: exit %d:\n%s%s", code, out, errOut)
	}
}

// The time lines of a Rust build come before its next command.
func TestProjectCheckTimesBeforeNext(t *testing.T) {
	t.Parallel()
	f := newRustFix(t, "lib")
	git(t, f.dir, "tag", "v2.0.0")
	putCheck(t, f.dir, "#!/bin/sh\n", 0o755)
	out := f.pass(t, nil)
	_, after, found := strings.Cut(out, "\n    gavel/check.sh after default\n")
	lines := timeLines.FindString(after)
	if !found || lines == "" || strings.Count(lines, "\n") != 6 || !strings.HasPrefix(after[len(lines):], "\nNext: ./build.sh prep v2.0.1 ") {
		t.Fatalf("time lines and the next command:\n%s", out)
	}
}

// checkOutput checks the filesystem at the moment the next command is printed.
type checkOutput struct {
	bytes.Buffer
	atNext func()
}

func (out *checkOutput) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("\nNext:")) {
		out.atNext()
	}
	return out.Buffer.Write(p)
}

func TestProjectCheckTemporaryFolders(t *testing.T) {
	t.Parallel()
	const probe = `#!/bin/sh
set -eu
[ "$1" = after ] || exit 0
probe() {
  test -d "$1"
  echo present >"$1/project-check"
  read -r value <"$1/project-check"
  test "$value" = present
  echo "used $1"
}
`
	for _, stack := range []string{"rust", "go", "swift"} {
		for _, status := range []int{0, 3} {
			t.Run(fmt.Sprintf("%s/exit%d", stack, status), func(t *testing.T) {
				t.Parallel()
				var dir, prefix string
				var env, keys []string
				switch stack {
				case "rust":
					f := newRustFix(t, "lib")
					dir, env = f.dir, f.env
					prefix, keys = "gavel-rust-target.", []string{"CARGO_TARGET_DIR"}
				case "go":
					f := newGoBuildFix(t)
					f.release(t)
					// A regular file forces both caches to move, even for root.
					// The calls get a Go cache of their own.
					blocked := filepath.Join(t.TempDir(), "file")
					writeFiles(t, filepath.Dir(blocked), map[string]string{"file": "keep"})
					dir = f.dir
					env = append(f.env, "CODEX_SANDBOX=seatbelt", "GOCACHE="+blocked, "STATICCHECK_CACHE="+blocked)
					prefix, keys = "gavel-go-build.", []string{"STATICCHECK_CACHE"}
				case "swift":
					f := newSwiftFix(t, "lib")
					dir, env = f.dir, append(f.env, "CODEX_SANDBOX=seatbelt")
					prefix, keys = "gavel-swift-build.", []string{"CLANG_MODULE_CACHE_PATH"}
				}
				git(t, dir, "tag", "v2.0.0")
				script := probe
				for _, key := range keys {
					script += "probe \"$" + key + "\"\n"
				}
				putCheck(t, dir, script+fmt.Sprintf("exit %d\n", status), 0o755)
				var out checkOutput
				var errOut bytes.Buffer
				b := fixtureBuilder(dir, env, &out, &errOut)
				removed := func() {
					t.Helper()
					for _, key := range keys {
						path := b.getenv(key)
						root := path
						if stack != "rust" {
							root = filepath.Dir(path)
						}
						if !strings.HasPrefix(filepath.Base(root), prefix) || !strings.Contains(out.String(), "used "+path+"\n") {
							t.Errorf("script did not use temporary %s=%q", key, path)
						}
						if _, err := os.Lstat(root); !os.IsNotExist(err) {
							t.Errorf("temporary tree %s still present or inaccessible: %v", root, err)
						}
					}
				}
				next := false
				out.atNext = func() {
					next = true
					removed()
				}
				code := b.main("v1.0.0", []string{"v1.0.0"})
				if status == 0 && code != 0 || status == 3 && (code != 1 || !strings.Contains(errOut.String(), "gavel/check.sh after default failed: exit status 3")) ||
					next != (status == 0 && stack != "go") {
					t.Fatalf("exit %d, next %v:\n%s%s", code, next, out.String(), errOut.String())
				}
				removed()
			})
		}
	}
}

func TestProjectCheckCleanupFailure(t *testing.T) {
	t.Parallel()
	for _, status := range []int{0, 3} {
		f := newRustFix(t, "lib")
		git(t, f.dir, "tag", "v2.0.0")
		putCheck(t, f.dir, fmt.Sprintf("#!/bin/sh\n[ \"$1\" = after ] || exit 0\necho checked\nexit %d\n", status), 0o755)
		var out, errOut bytes.Buffer
		b := fixtureBuilder(f.dir, f.env, &out, &errOut)
		// A nonempty directory in place of a staging file makes removal
		// fail even for root, without changing any real permissions.
		stage := t.TempDir()
		writeFiles(t, stage, map[string]string{"keep": "staged"})
		b.temps = []string{stage}
		code := b.main("v1.0.0", []string{"v1.0.0"})
		if code != 1 || !strings.Contains(out.String(), "\nchecked\n") || strings.Contains(out.String(), "Next:") ||
			!strings.Contains(errOut.String(), "cleanup failed for owned path "+stage) ||
			strings.Contains(errOut.String(), "gavel/check.sh after default failed: exit status 3") != (status == 3) ||
			exists(b.getenv("CARGO_TARGET_DIR")) {
			t.Fatalf("script exit %d, build exit %d:\n%s%s", status, code, out.String(), errOut.String())
		}
	}
}

func TestProjectCheckSwiftCache(t *testing.T) {
	t.Parallel()
	f := newSwiftFix(t, "lib")
	// These Swift commands use no Clang modules. Only the hook needs a cache.
	tool := "#!/bin/bash\nif [[ -e ${CLANG_MODULE_CACHE_PATH:-} ]]; then echo 'premature module cache' >&2; exit 2; fi\n" + fakeSwift
	writeFiles(t, filepath.Dir(f.dir), map[string]string{"bin/swift": tool})
	env := []string{"CODEX_SANDBOX=seatbelt"}
	f.pass(t, env)
	putCheck(t, f.dir, "#!/bin/sh\n[ \"$1\" = after ] || exit 0\ntest -d \"$CLANG_MODULE_CACHE_PATH\"\n", 0o755)
	f.pass(t, env)

	// A file in the cache's place must stop the build before the after call.
	tool = fakeSwift + `if [[ $call == release ]]; then : >"$CLANG_MODULE_CACHE_PATH"; fi
`
	writeFiles(t, filepath.Dir(f.dir), map[string]string{"bin/swift": tool})
	out, errOut, code := f.build(t, env)
	if code != 1 || !strings.Contains(errOut, "create temporary Clang module cache") ||
		strings.Contains(out, "gavel/check.sh after") || strings.Contains(out, "Next:") {
		t.Fatalf("blocked cache: exit %d:\n%s%s", code, out, errOut)
	}
}

func TestProjectCheckAbnormalExit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ script, reason string }{
		{"#!/absent/interpreter\n", "no such file or directory"},
		{"#!/bin/sh\nkill -TERM $$\n", "signal: terminated"},
	} {
		f := newDocFix(t)
		putCheck(t, f.dir, tc.script, 0o755)
		out, errOut, code := f.build()
		if code != 1 || !strings.Contains(errOut, "gavel/check.sh before default failed: ") || !strings.Contains(errOut, tc.reason) {
			t.Fatalf("%q: exit %d:\n%s%s", tc.script, code, out, errOut)
		}
	}
}

// A child's build makes its own calls with the tier default, after the
// parent's before call, and its launcher never gets the parent's tier or a
// folder of utilities.
func TestProjectCheckChild(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	child := filepath.Join(filepath.Dir(f.dir), "child")
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	seen := filepath.Join(t.TempDir(), "launcher")
	f.env = append(f.env, "BUILD_TEST_BIN="+bin, "LAUNCHER_SEEN="+seen, "GAVEL_CHECK_BIN=/caller/value")
	// Run the actual build entry point again in the child process.
	launcher := "#!/bin/sh\nprintf '%s %s' \"$#\" \"${GAVEL_CHECK_BIN-unset}\" >\"$LAUNCHER_SEEN\"\n" +
		"export GAVEL_GO_BUILD_CHILD_DIR=\"$PWD\"\nexec \"$BUILD_TEST_BIN\" -test.run='^TestGoBuildChild$'\n"
	writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "gavel-children-v1\n../child\n", "build.sh": launcher})
	writeFiles(t, child, map[string]string{"build.sh": launcher, "go.mod": goModFile})
	for _, dir := range []string{f.dir, child} {
		if err := os.Chmod(filepath.Join(dir, "build.sh"), 0o755); err != nil {
			t.Fatal(err)
		}
		putCheck(t, dir, "#!/bin/sh\necho \"checked $(pwd -P) $*\"\n", 0o755)
	}
	f.release(t)
	root, err := filepath.EvalSymlinks(filepath.Dir(f.dir))
	if err != nil {
		t.Fatal(err)
	}
	out, errOut, code := f.build(t, nil, "-c", "sweep")
	var calls []string
	for line := range strings.Lines(out) {
		if rest, ok := strings.CutPrefix(line, "checked "+root+"/"); ok {
			calls = append(calls, strings.TrimSuffix(rest, "\n"))
		}
	}
	want := []string{"repo before sweep", "child before default", "child after default", "repo after sweep"}
	// Both builds check Markdown. Only the parent has utility declarations.
	_, parent, _ := strings.Cut(out, "checked "+root+"/child after default\n")
	if code != 0 || !slices.Equal(calls, want) || strings.Count(out, "==> Check markdown for bare") != 2 ||
		strings.Count(out, "==> Time by stage") != 2 || !strings.Contains(parent, "==> Validate programVersion declarations") ||
		readText(seen) != "0 unset" {
		t.Fatalf("exit %d, calls %q, launcher %q:\n%s%s", code, calls, readText(seen), out, errOut)
	}
	putCheck(t, child, "#!/bin/sh\nexit 3\n", 0o755)
	out, errOut, code = f.build(t, nil)
	if code != 1 || !strings.Contains(errOut, "gavel/check.sh before default failed: exit status 3") ||
		!strings.Contains(errOut, "child ../child: build failed") || strings.Count(out, "checked ") != 1 ||
		strings.Contains(out, "gavel/check.sh after") {
		t.Fatalf("child failure: exit %d:\n%s%s", code, out, errOut)
	}
	out, errOut, code = f.build(t, nil, "--markdown")
	if code != 0 || strings.Contains(out, "Build child") || strings.Count(out, "checked ") != 1 ||
		!strings.Contains(out, "checked "+root+"/repo after markdown\n") {
		t.Fatalf("markdown: exit %d:\n%s%s", code, out, errOut)
	}
}

// A Go project whose only Go files are its checks' has no Go code yet.
func TestProjectCheckGoModule(t *testing.T) {
	t.Parallel()
	f := newMarkdownFix(t, false)
	writeFiles(t, f.dir, map[string]string{"gavel/check/go.mod": "module example.com/widget/check\n\ngo 1.24\n",
		"gavel/check/check_test.go": "package check\n"})
	if out, errOut, code := f.build(t, nil); code != 0 || !strings.Contains(out, "==> Skip Go steps: no .go files yet") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	writeFiles(t, f.dir, map[string]string{"gavel/checker/main.go": "package main\n"})
	if out, _, _ := f.build(t, nil); strings.Contains(out, "no .go files yet") {
		t.Fatalf("a Go file beside gavel/check/ did not count:\n%s", out)
	}
}

func TestProjectCheckSkipsRelease(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"go", "rust", "swift", "doc"} {
		for _, mode := range []os.FileMode{0o755, 0o644} {
			t.Run(fmt.Sprintf("%s/%o", stack, mode), func(t *testing.T) {
				t.Parallel()
				var f *relFix
				switch stack {
				case "go":
					f = newGoFix(t, goModFile, "widget")
				case "rust":
					f = newRustPrepFix(t, "lib")
				case "swift":
					f = newSwiftPrepFix(t)
				case "doc":
					f = newPrepFix(t, true)
				}
				marker := filepath.Join(t.TempDir(), "ran")
				f.env = append(f.env, "CHECK_MARKER="+marker)
				putCheck(t, f.dir, "#!/bin/sh\n: >\"$CHECK_MARKER\"\nexit 3\n", mode)
				f.commitAll(t)
				for _, args := range [][]string{
					{"--help"}, {"prep", "-n", "v1.0.0", "ship"}, {"prep", "v1.0.0", "ship"},
					{"v1.0.0", "ship", "--yes"},
				} {
					if args[0] == "v1.0.0" {
						args = append(args, "--tree="+f.tree(t))
					}
					out, errOut, code := f.release(t, "", nil, nil, args...)
					if code != 0 || exists(marker) {
						t.Fatalf("%v: marker %v, exit %d:\n%s%s", args, exists(marker), code, out, errOut)
					}
				}
				if stack == "go" && !exists(filepath.Join(f.gopath(), "bin", "widget")) {
					t.Fatal("the release did not install the Go utility")
				}
			})
		}
	}
}
