package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func putCheck(t *testing.T, dir, body string, mode os.FileMode) {
	t.Helper()
	writeFiles(t, dir, map[string]string{"gavel/check.sh": body})
	if err := os.Chmod(filepath.Join(dir, "gavel/check.sh"), mode); err != nil {
		t.Fatal(err)
	}
}

// Use the stack fixtures' real dispatch, with the same tools and environment
// as the rest of their build tests.
func TestProjectCheck(t *testing.T) {
	t.Parallel()
	for _, stack := range []string{"go", "rust", "swift", "doc"} {
		t.Run(stack, func(t *testing.T) {
			t.Parallel()
			var dir string
			var build func(*testing.T, []string, ...string) (string, string, int)
			switch stack {
			case "go":
				f := newGoBuildFix(t)
				writeFiles(t, f.dir, map[string]string{"plan.md": planHead})
				f.release(t)
				dir, build = f.dir, f.build
			case "rust":
				f := newRustFix(t, "bin")
				dir, build = f.dir, f.build
			case "swift":
				f := newSwiftFix(t, "bin")
				dir, build = f.dir, f.build
			case "doc":
				f := newDocFix(t)
				dir = f.dir
				build = func(_ *testing.T, _ []string, args ...string) (string, string, int) {
					return f.build(args...)
				}
			}
			putCheck(t, dir, "#!/bin/sh\nprintf 'ran %s %s %s %s\\n' \"$#\" \"$1\" \"$(pwd -P)\" \"$NO_COLOR\"\n", 0o755)
			git(t, dir, "add", "gavel/check.sh")
			git(t, dir, "commit", "-qm", "project check")
			git(t, dir, "tag", "v2.0.0")
			writeFiles(t, dir, map[string]string{"README.md": "# Change\n"})
			root, err := filepath.EvalSymlinks(dir)
			if err != nil {
				t.Fatal(err)
			}
			run := func(mode, last string, args ...string) {
				t.Helper()
				out, errOut, code := build(t, nil, args...)
				want := "==> Run project checks\n    gavel/check.sh " + mode + "\nran 1 " + mode + " " + root + " 1\n"
				before, after, ok := strings.Cut(out, want)
				if code != 0 || !ok || !strings.Contains(before, last) || strings.Count(out, "\nran ") != 1 {
					t.Fatalf("%v: expected %q after %q, exit %d:\n%s%s", args, want, last, code, out, errOut)
				}
				if mode == "full" && (stack == "rust" || stack == "swift") {
					if !strings.HasPrefix(after, "\nNext: ./build.sh prep ") {
						t.Fatalf("missing next step after project check:\n%s", out)
					}
				} else if after != "" {
					t.Fatalf("unexpected step after project check: %q", after)
				}
			}
			if stack == "doc" {
				run("full", "plan.md lines fit")
			} else {
				run("full", "stay as they were.")
				run("markdown", "plan.md lines fit", "--markdown")
				run("markdown", "plan.md lines fit", "-m")
			}
			writeFiles(t, dir, map[string]string{"README.md": "AC42\n"})
			failed := func(args ...string) {
				t.Helper()
				out, errOut, code := build(t, nil, args...)
				if code != 1 || !strings.Contains(errOut, "bare identifier") ||
					strings.Contains(out, "gavel/check.sh") || strings.Contains(out, "\nran ") {
					t.Fatalf("%v: failed built-in check: exit %d:\n%s%s", args, code, out, errOut)
				}
			}
			failed()
			if stack != "doc" {
				failed("-m")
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
	if code != 0 || !strings.Contains(out, "no .go files yet") || strings.Count(out, "linked full\n") != 1 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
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
					blocked := filepath.Join(t.TempDir(), "file")
					writeFiles(t, filepath.Dir(blocked), map[string]string{"file": "keep"})
					dir = f.dir
					env = append(f.env, "CODEX_SANDBOX=seatbelt", "GOCACHE="+blocked, "STATICCHECK_CACHE="+blocked)
					prefix, keys = "gavel-go-build.", []string{"GOCACHE", "STATICCHECK_CACHE"}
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
				if status == 0 && code != 0 || status == 3 && (code != 1 || !strings.Contains(errOut.String(), "gavel/check.sh full failed: exit status 3")) ||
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
		putCheck(t, f.dir, fmt.Sprintf("#!/bin/sh\necho checked\nexit %d\n", status), 0o755)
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
			strings.Contains(errOut.String(), "gavel/check.sh full failed: exit status 3") != (status == 3) ||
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
	putCheck(t, f.dir, "#!/bin/sh\ntest -d \"$CLANG_MODULE_CACHE_PATH\"\n", 0o755)
	f.pass(t, env)

	// A file in the cache's place must stop the build before the script.
	tool = fakeSwift + `if [[ $call == release ]]; then : >"$CLANG_MODULE_CACHE_PATH"; fi
`
	writeFiles(t, filepath.Dir(f.dir), map[string]string{"bin/swift": tool})
	out, errOut, code := f.build(t, env)
	if code != 1 || !strings.Contains(errOut, "create temporary Clang module cache") ||
		strings.Contains(out, "gavel/check.sh") || strings.Contains(out, "Next:") {
		t.Fatalf("blocked cache: exit %d:\n%s%s", code, out, errOut)
	}
}

func TestProjectCheckFailure(t *testing.T) {
	t.Parallel()
	f := newSwiftFix(t, "bin")
	putCheck(t, f.dir, "#!/bin/sh\necho output\necho diagnostic >&2\nexit 3\n", 0o755)
	git(t, f.dir, "add", "gavel/check.sh")
	git(t, f.dir, "commit", "-qm", "project check")
	git(t, f.dir, "tag", "v1.2.3")
	for _, mode := range []string{"full", "markdown"} {
		var args []string
		if mode == "markdown" {
			args = []string{"--markdown"}
		}
		out, errOut, code := f.build(t, nil, args...)
		want := "diagnostic\ngavel/check.sh " + mode + " failed: exit status 3\n"
		if code != 1 || !strings.HasSuffix(out, "\noutput\n") || !strings.HasSuffix(errOut, want) || strings.Contains(out, "Next:") {
			t.Fatalf("%s: exit %d:\n%s%s", mode, code, out, errOut)
		}
		if !exists(filepath.Join(f.binHome, "sample")) {
			t.Fatal("lost the installed utility")
		}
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
		if code != 1 || !strings.Contains(errOut, "gavel/check.sh full failed: ") || !strings.Contains(errOut, tc.reason) {
			t.Fatalf("%q: exit %d:\n%s%s", tc.script, code, out, errOut)
		}
	}
}

func TestProjectCheckChild(t *testing.T) {
	t.Parallel()
	f := newGoBuildFix(t)
	child := filepath.Join(filepath.Dir(f.dir), "child")
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f.env = append(f.env, "BUILD_TEST_BIN="+bin)
	// Run the actual build entry point again in the child process.
	launcher := "#!/bin/sh\nexport GAVEL_GO_BUILD_CHILD_DIR=\"$PWD\"\nexec \"$BUILD_TEST_BIN\" -test.run='^TestGoBuildChild$'\n"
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
	out, errOut, code := f.build(t, nil)
	want := "checked " + root + "/child full\n"
	before, after, found := strings.Cut(out, want)
	// Both builds check Markdown. Only the parent has utility declarations.
	const scan = "==> Check markdown for bare"
	if code != 0 || !found || strings.Count(out, "checked ") != 2 ||
		strings.Count(before, scan) != 1 || strings.Count(after, scan) != 1 ||
		!strings.Contains(after, "==> Validate programVersion declarations") ||
		!strings.HasSuffix(after, "checked "+root+"/repo full\n") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	putCheck(t, child, "#!/bin/sh\nexit 3\n", 0o755)
	out, errOut, code = f.build(t, nil)
	if code != 1 || !strings.Contains(errOut, "gavel/check.sh full failed: exit status 3") ||
		!strings.Contains(errOut, "child ../child: build failed") || strings.Contains(out, "checked ") {
		t.Fatalf("child failure: exit %d:\n%s%s", code, out, errOut)
	}
	out, errOut, code = f.build(t, nil, "--markdown")
	if code != 0 || strings.Contains(out, "Build child") || !strings.HasSuffix(out, "checked "+root+"/repo markdown\n") {
		t.Fatalf("markdown: exit %d:\n%s%s", code, out, errOut)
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
