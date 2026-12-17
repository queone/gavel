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
)

// prepSwift is the fake swift of the prep tests. It logs each call with its GIT_OPTIONAL_LOCKS, then answers
// --version, dump-package and resolve. SWIFT_DUMP_FAIL lists the dump calls
// that fail, by number; SWIFT_DUMP names a file that holds the dump.
const prepSwift = `#!/bin/sh
echo "$*|${GIT_OPTIONAL_LOCKS-unset}" >>"$SWIFT_LOG"
[ -z "${SWIFT_BEFORE:-}" ] || . "$SWIFT_BEFORE"
rc=0
case "$*" in
--version) printf '%s\n' "${SWIFT_VERSION_TEXT-Swift version 6.0.3 (swift-6.0.3-RELEASE)}" ;;
'package dump-package')
  n=$(grep -c '^package dump-package|' "$SWIFT_LOG")
  case " ${SWIFT_DUMP_FAIL-} " in
  *" $n "*) echo "dump error $n" >&2; rc=1 ;;
  *) if [ -n "${SWIFT_DUMP:-}" ]; then cat "$SWIFT_DUMP"; else printf '{\n  "dependencies" : [\n\n  ],\n  "name" : "demo"\n}\n'; fi ;;
  esac ;;
'package resolve --force-resolved-versions') [ -z "${SWIFT_RESOLVE_FAIL:-}" ] || rc=1 ;;
*) rc=99 ;;
esac
[ "$rc" -ne 0 ] || [ -z "${SWIFT_AFTER:-}" ] || . "$SWIFT_AFTER"
exit "$rc"
`

// markdownPassed ends the Markdown checks' output, which prep prints first.
const markdownPassed = "No bare AC, AT, or IE identifiers found.\n"

const swiftManifest = "// swift-tools-version:6.0\nimport PackageDescription\n\nlet package = Package(name: \"demo\")\n"

// newSwiftPrepFix is a Swift package ready for prep, committed, with the
// fake git and the fake swift on PATH. Its build.sh would leave a file
// named built, so a build that prep starts shows in the files.
func newSwiftPrepFix(t *testing.T) *relFix {
	t.Helper()
	f := newPrepFix(t, false)
	f.stack = "swift"
	swift := t.TempDir()
	writeFiles(t, swift, map[string]string{"swift": prepSwift})
	writeFiles(t, f.dir, map[string]string{"Package.swift": swiftManifest, ".gitignore": ".build/\n",
		"build.sh": "#!/bin/sh\necho built >\"${0%/*}/built\"\n"})
	for _, path := range []string{filepath.Join(swift, "swift"), filepath.Join(f.dir, "build.sh")} {
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f.toolLog = filepath.Join(t.TempDir(), "swift.log")
	f.env = slices.DeleteFunc(f.env, func(entry string) bool { return strings.HasPrefix(entry, "PATH=") })
	f.env = append(f.env, "PATH="+f.bin+":"+swift+":"+os.Getenv("PATH"), "SWIFT_LOG="+f.toolLog)
	f.commitAll(t)
	return f
}

// calls returns the fake swift's or cargo's log and empties it.
func (f *relFix) calls(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.toolLog)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	_ = os.Remove(f.toolLog)
	return string(data)
}

// TestSwiftPrepRun prepares each release class with the Swift checks and no
// build, refuses the removed build flags, and dry-runs with no swift call.
func TestSwiftPrepRun(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ tag, version, class string }{
		{"", "v1.0.0", "first release"},
		{"v1.2.3", "v2.0.0", "MAJOR"},
		{"v1.2.3", "v1.3.0", "MINOR"},
		{"v1.2.3", "v1.2.4", "PATCH"},
	} {
		t.Run(tc.class, func(t *testing.T) {
			t.Parallel()
			f := newSwiftPrepFix(t)
			if tc.tag != "" {
				git(t, f.dir, "tag", tc.tag)
			}
			writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
			out, errOut, code := f.prep(t, []string{"GIT_OPTIONAL_LOCKS=1"}, tc.version, "ship (AC1)")
			_, out, _ = strings.Cut(out, markdownPassed)
			want := "prep: deleted " + filepath.Join(f.dir, "gavel", "ac1-one.md") + "\n\nPackage complete: " + tc.version + ", " + tc.class +
				" because <reason>.\n\nRun below to release:\n./build.sh " + tc.version + " 'ship (AC1)' --tree=" + f.tree(t) + "\n"
			calls := f.calls(t)
			if code != 0 || out != want || errOut != "" {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
			// Prep sets GIT_OPTIONAL_LOCKS=0 for the commands it starts.
			if calls != "--version|0\npackage dump-package|0\npackage dump-package|0\n" {
				t.Fatalf("swift calls:\n%s", calls)
			}
			if _, err := os.Stat(filepath.Join(f.dir, "built")); err == nil {
				t.Fatal("prep ran build.sh")
			}
			if row := "| Unreleased | |\n| " + tc.version[1:] + " | ship (AC1) |\n"; !strings.Contains(f.changelog(t), row) {
				t.Fatalf("changelog:\n%s", f.changelog(t))
			}
		})
	}
	t.Run("build flags", func(t *testing.T) {
		t.Parallel()
		f := newSwiftPrepFix(t)
		for _, flag := range []string{"-B", "--no-build"} {
			out, errOut, code := f.prep(t, nil, flag, "v1.0.0", "ship")
			if code != 2 || out != "" || errOut != "unsupported prep option \""+flag+"\"\n" {
				t.Fatalf("%s: exit %d:\n%s%s", flag, code, out, errOut)
			}
		}
	})
	t.Run("dry run", func(t *testing.T) {
		t.Parallel()
		f := newSwiftPrepFix(t)
		writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
		before := f.state(t)
		out, errOut, code := f.prep(t, nil, "--dry-run", "v1.0.0", "ship (AC1)")
		_, out, _ = strings.Cut(out, markdownPassed)
		want := "version bumps:\n  none; utility versions come from source and the tag versions the package\n" +
			"changelog rows:\n  CHANGELOG.md: | 1.0.0 | ship (AC1) |\ndelete completed AC: " + filepath.Join(f.dir, "gavel", "ac1-one.md") + "\n"
		if code != 0 || out != want || errOut != "" || f.state(t) != before || f.calls(t) != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("no package", func(t *testing.T) {
		t.Parallel()
		f := newSwiftPrepFix(t)
		git(t, f.dir, "rm", "-q", "Package.swift")
		f.commitAll(t)
		writeFiles(t, f.dir, map[string]string{"notes.md": "pending\n"})
		if out, errOut, code := f.prep(t, nil, "v1.0.0", "ship"); code != 0 || f.calls(t) != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
	t.Run("resolved", func(t *testing.T) {
		t.Parallel()
		f := newSwiftPrepFix(t)
		writeFiles(t, f.dir, map[string]string{"Package.resolved": "{}\n"})
		f.commitAll(t)
		writeFiles(t, f.dir, map[string]string{"notes.md": "pending\n"})
		out, errOut, code := f.prep(t, []string{"GIT_OPTIONAL_LOCKS=1"}, "v1.0.0", "ship")
		if calls := f.calls(t); code != 0 || calls != "--version|0\npackage dump-package|0\npackage resolve --force-resolved-versions|0\n" {
			t.Fatalf("exit %d, calls:\n%s\n%s%s", code, calls, out, errOut)
		}
	})
	// [ -f ] follows a link and needs no read access.
	t.Run("resolved link", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can read a locked file")
		}
		f := newSwiftPrepFix(t)
		target := filepath.Join(t.TempDir(), "Package.resolved")
		writeFiles(t, filepath.Dir(target), map[string]string{"Package.resolved": "{}\n"})
		if err := os.Chmod(target, 0); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(f.dir, "Package.resolved")); err != nil {
			t.Fatal(err)
		}
		dump := filepath.Join(t.TempDir(), "dump.json")
		writeFiles(t, filepath.Dir(dump), map[string]string{"dump.json": "{\n  \"dependencies\" : [\n    { \"identity\" : \"kit\" }\n  ]\n}\n"})
		out, errOut, code := f.prep(t, []string{"SWIFT_DUMP=" + dump}, "v1.0.0", "ship")
		if calls := f.calls(t); code != 0 || !strings.Contains(calls, "\npackage resolve --force-resolved-versions|") {
			t.Fatalf("exit %d, calls:\n%s\n%s%s", code, calls, out, errOut)
		}
	})
}

// swiftPrepHelp is an independent copy of the Swift prep help.
const swiftPrepHelp = `./build.sh prep [options] vX.Y.Z "release message"

Stages a release by inserting a CHANGELOG row and deleting completed AC files,
then prints the release command. The Git tag identifies the package release.

  -h, -?, --help   show this help
  --dry-run, -n    print intended writes without modifying the working tree

Release message must be 80 bytes or fewer.
`

// TestSwiftMainChild runs Main, the gavel build entry point, in the folder
// and with the arguments that its parent names, as a child process.
func TestSwiftMainChild(t *testing.T) {
	dir := os.Getenv("GAVEL_MAIN_CHILD_DIR")
	if dir == "" {
		t.Skip("runs only as the child of TestSwiftPrepArguments")
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	var args []string
	if err := json.Unmarshal([]byte(os.Getenv("GAVEL_MAIN_CHILD_ARGS")), &args); err != nil {
		t.Fatal(err)
	}
	os.Exit(Main("v1.0.0", append([]string{"v1.0.0"}, args...), os.Stdout, os.Stderr))
}

// mainChild runs Main for the fixture's stack in a child process with args
// and returns its output and exit status.
func (f *relFix) mainChild(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	encoded, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSwiftMainChild$")
	cmd.Env = append(slices.Clone(f.env), "GAVEL_MAIN_CHILD_DIR="+f.dir, "GAVEL_MAIN_CHILD_ARGS="+string(encoded),
		"NO_COLOR=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return stdout.String(), stderr.String(), code
}

// TestSwiftPrepArguments checks the Swift prep and release arguments through
// Main. A tag that is not strict goes to the build.
func TestSwiftPrepArguments(t *testing.T) {
	t.Parallel()
	f := newSwiftPrepFix(t)
	const prepRule = "prep: version must match strict vMAJOR.MINOR.PATCH\n"
	const relRule = "; release tag must match strict vMAJOR.MINOR.PATCH\n"
	const tree = "release: --tree is missing; run the release command that prep printed\n"
	const relUsage = "usage: rel vX.Y.Z \"release message\" --tree=TREE [--yes|-y]\n"
	for _, tc := range []struct {
		name      string
		prep      bool
		args      []string
		out, errs string
		code      int
	}{
		{"prep help", true, []string{"--help"}, swiftPrepHelp, "", 0},
		{"prep alone", true, nil, swiftPrepHelp, "", 0},
		{"prep help with more", true, []string{"-h", "v1.0.0", "ship"}, "", "help flags must be used by themselves\n", 2},
		{"prep usage", true, []string{"v1.0.0"}, "", "usage: prep vX.Y.Z \"release message\"\n", 2},
		{"prep option", true, []string{"--force", "v1.0.0", "ship"}, "", "unsupported prep option \"--force\"\n", 2},
		{"prep leading zero", true, []string{"v01.0.0", "ship"}, "", prepRule, 1},
		{"prep dated", true, []string{"v26.12.16a", "ship"}, "", prepRule, 1},
		{"release usage", false, []string{"v1.0.0"}, "", relUsage, 2},
		{"release option", false, []string{"v1.0.0", "ship", "--tree=a", "--bogus"}, "", relUsage, 2},
		{"release tree", false, []string{"v1.0.0", "ship"}, "", tree, 2},
		{"leading zero, no tree", false, []string{"v01.0.0", "ship"}, "", "unsupported argument \"v01.0.0\"" + relRule, 2},
		{"leading zero", false, []string{"v01.0.0", "ship", "--tree=a"}, "", "unsupported argument \"v01.0.0\"" + relRule, 2},
		{"release message", false, []string{"v1.0.0", "a|b", "--tree=a"}, "", "release: message must fit one Markdown table cell and cannot contain |\n", 2},
		{"dated tag", false, []string{"v2026.1", "ship"}, "", "unsupported argument \"v2026.1\"; run ./build.sh with no target names\n", 2},
		{"DOC dated tag", false, []string{"v26.12.16a", "ship"}, "", "unsupported argument \"v26.12.16a\"" + relRule, 2},
	} {
		args := tc.args
		if tc.prep {
			args = append([]string{"prep"}, args...)
		}
		out, errOut, code := f.mainChild(t, args...)
		if code != tc.code || out != tc.out || errOut != tc.errs {
			t.Errorf("%s: exit %d:\n%s%s", tc.name, code, out, errOut)
		}
	}
}

// TestSwiftPrepRefusals refuses each failed Swift check before the writes,
// with exit 1 and no write.
func TestSwiftPrepRefusals(t *testing.T) {
	t.Parallel()
	deps := "{\n  \"dependencies\" : [\n    {\n      \"identity\" : \"kit\"\n    }\n  ]\n}\n"
	for _, tc := range []struct {
		name, want string
		env        []string
		setup      func(t *testing.T, f *relFix)
	}{
		{"missing swift", "build: Swift 6.0 or newer is required; install Swift and retry\n", nil, func(t *testing.T, f *relFix) {
			f.env = append(f.env, "PATH="+f.bin)
		}},
		{"old swift", "build: Swift 6.0 or newer is required; found 5.10\n", []string{"SWIFT_VERSION_TEXT=Apple Swift version 5.10"}, nil},
		{"unknown swift", "build: read Swift version: unrecognized output; install a supported Swift 6 toolchain\n", []string{"SWIFT_VERSION_TEXT=swiftly"}, nil},
		{"bad manifest", "build: validate Package.swift: fix its tools-version declaration or manifest syntax\n", []string{"SWIFT_DUMP_FAIL=1"}, nil},
		{"second dump", "dump error 2\nprep: read the package manifest failed; fix the reported SwiftPM error and retry\n", []string{"SWIFT_DUMP_FAIL=2"}, nil},
		{"dependencies", "prep: Package.resolved is required for a leaf package with dependencies; run swift package resolve and review it\n", nil, func(t *testing.T, f *relFix) {
			dump := filepath.Join(t.TempDir(), "dump.json")
			writeFiles(t, filepath.Dir(dump), map[string]string{"dump.json": deps})
			f.env = append(f.env, "SWIFT_DUMP="+dump)
		}},
		{"stale", "prep: Package.resolved is stale or ineligible; resolve and review dependencies before retrying\n", []string{"SWIFT_RESOLVE_FAIL=1"}, func(t *testing.T, f *relFix) {
			writeFiles(t, f.dir, map[string]string{"Package.resolved": "{}\n"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSwiftPrepFix(t)
			writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
			if tc.setup != nil {
				tc.setup(t, f)
			}
			before := f.state(t)
			out, errOut, code := f.prep(t, tc.env, "v1.0.0", "ship (AC1)")
			if code != 1 || errOut != tc.want || f.state(t) != before || strings.Contains(out, "Package complete") {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestPackageDependencies reads the first dependencies list of a dump.
func TestPackageDependencies(t *testing.T) {
	t.Parallel()
	for dump, want := range map[string]bool{
		"{\n  \"dependencies\" : [\n\n  ],\n  \"targets\" : [ { \"dependencies\" : [\n \"identity\" : \"x\" ] } ]\n}": false,
		"{\n  \"dependencies\" : [\n    { \"identity\" : \"kit\" }\n  ]\n}":                                           true,
		"{\n  \"name\" : \"demo\"\n}": false,
	} {
		if packageHasDependencies([]byte(dump)) != want {
			t.Errorf("%q: dependencies %v", dump, !want)
		}
	}
}

// swiftChildFix is a Swift fixture with a declared child beside it, at
// ../kid, and a folder outside every child, at ../other.
func swiftChildFix(t *testing.T) (*relFix, string) {
	t.Helper()
	f := newSwiftPrepFix(t)
	kid := filepath.Join(filepath.Dir(f.dir), "kid")
	for _, dir := range []string{filepath.Join(kid, "sub"), filepath.Join(filepath.Dir(f.dir), "other")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFiles(t, f.dir, map[string]string{registry: "gavel-children-v1\n../kid\n"})
	f.commitAll(t)
	return f, kid
}

// TestSwiftPrepChildren stops prep and release on a dependency override
// into a declared child, and on a missing child or a malformed registry.
func TestSwiftPrepChildren(t *testing.T) {
	t.Parallel()
	const fix = "remove the override, give the dependency a version in Package.swift, and run swift package resolve\n"
	pathManifest := func(path string) string {
		return strings.Replace(swiftManifest, "name: \"demo\")", "name: \"demo\",\n  dependencies: [.package(path: \""+path+"\")])", 1)
	}
	edited := func(path string) string {
		return "{\n  \"object\" : {\n    \"dependencies\" : [\n      {\n        \"packageRef\" : {\n          \"identity\" : \"kit\"\n        },\n" +
			"        \"state\" : {\n          \"name\" : \"edited\",\n          \"path\" : \"" + path + "\"\n        }\n      }\n    ]\n  }\n}\n"
	}
	for _, tc := range []struct {
		name  string
		files func(kid string) map[string]string
		want  string // the finding after the label; empty when prep passes
	}{
		{"path", func(string) map[string]string { return map[string]string{"Package.swift": pathManifest("../kid/sub")} },
			"Package.swift .package(path:) ./../kid/sub builds against declared child ../kid; " + fix},
		{"edited", func(kid string) map[string]string {
			return map[string]string{".build/workspace-state.json": edited(kid)}
		}, "edited package kit (undo: swift package unedit kit) %KID% builds against declared child ../kid; " + fix},
		{"outside", func(string) map[string]string { return map[string]string{"Package.swift": pathManifest("../other")} }, ""},
		{"edited outside", func(kid string) map[string]string {
			return map[string]string{".build/workspace-state.json": edited(filepath.Join(filepath.Dir(kid), "other"))}
		}, ""},
		{"comment", func(string) map[string]string {
			return map[string]string{"Package.swift": swiftManifest + "// .package(path: \"../kid\")\n"}
		}, ""},
		{"missing child", func(string) map[string]string {
			return map[string]string{registry: "gavel-children-v1\n../gone\n"}
		}, "child ../gone is missing; clone the child repository at ../gone, or remove its line from gavel/children.txt\n"},
		{"registry", func(string) map[string]string { return map[string]string{registry: "gavel-children-v2\n"} },
			"build: gavel/children.txt: first line must be gavel-children-v1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, kid := swiftChildFix(t)
			writeFiles(t, f.dir, tc.files(kid))
			want := strings.ReplaceAll(tc.want, "%KID%", kid)
			label := func(l string) string {
				if want == "" || strings.HasPrefix(want, "build: ") {
					return want
				}
				return l + ": " + want
			}
			before := f.state(t)
			out, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
			if want == "" {
				if code != 0 {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
				out, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
				if code != 0 || !strings.Contains(f.remoteRefs(t), "refs/tags/v1.0.0") {
					t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
				}
				return
			}
			if code != 1 || errOut != label("prep") || f.state(t) != before {
				t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
			}
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | ship |\n"})
			before = f.state(t)
			out, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
			if code != 1 || errOut != label("release") || f.state(t) != before || f.remoteRefs(t) != "" {
				t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
	// An override file that cannot be read stops both, as awk's failure did;
	// with no declared child, the check reads nothing.
	t.Run("unreadable", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root can read a locked file")
		}
		f, kid := swiftChildFix(t)
		state := filepath.Join(f.dir, ".build", "workspace-state.json")
		writeFiles(t, f.dir, map[string]string{".build/workspace-state.json": edited(filepath.Join(filepath.Dir(kid), "other")),
			"CHANGELOG.md": relChangelog + "| 1.0.0 | ship |\n"})
		if err := os.Chmod(state, 0); err != nil {
			t.Fatal(err)
		}
		want := "open " + state + ": permission denied\n"
		before := f.state(t)
		_, errOut, code := f.prep(t, nil, "v1.0.1", "ship")
		if code != 1 || errOut != want || f.state(t) != before {
			t.Fatalf("prep: exit %d: %q", code, errOut)
		}
		_, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 1 || errOut != want || f.state(t) != before || f.remoteRefs(t) != "" {
			t.Fatalf("release: exit %d: %q", code, errOut)
		}
		writeFiles(t, f.dir, map[string]string{registry: "gavel-children-v1\n"})
		if _, errOut, code := f.prep(t, nil, "v1.0.1", "ship"); code != 0 {
			t.Fatalf("no child: exit %d: %q", code, errOut)
		}
	})
	// Each run clears one fault, so each shows which check comes first.
	t.Run("order", func(t *testing.T) {
		t.Parallel()
		f, _ := swiftChildFix(t)
		writeFiles(t, f.dir, map[string]string{"plan.md": planHead + "- IE1: " + strings.Repeat("word ", 30) + "endx\n",
			"README.md": "See AC7.\n", "Package.swift": pathManifest("../kid")})
		_, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
		if code != 1 || errOut != "plan.md check found 2 issue(s)\n" {
			t.Fatalf("plan: exit %d: %q", code, errOut)
		}
		writeFiles(t, f.dir, map[string]string{"plan.md": planHead})
		_, errOut, code = f.prep(t, nil, "v1.0.0", "ship")
		if code != 1 || !strings.HasPrefix(errOut, "prep: Package.swift .package(path:) ./../kid builds") {
			t.Fatalf("child: exit %d: %q", code, errOut)
		}
		writeFiles(t, f.dir, map[string]string{"Package.swift": swiftManifest})
		_, errOut, code = f.prep(t, nil, "v1.0.0", "ship")
		if code != 1 || !strings.HasPrefix(errOut, "bare identifier scan found 1 issue(s)") {
			t.Fatalf("bare identifier: exit %d: %q", code, errOut)
		}
		// The release checks children before the CHANGELOG row.
		writeFiles(t, f.dir, map[string]string{"README.md": "See the plan.\n", "Package.swift": pathManifest("../kid")})
		_, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 1 || !strings.HasPrefix(errOut, "release: Package.swift .package(path:) ./../kid builds") {
			t.Fatalf("release: exit %d: %q", code, errOut)
		}
	})
	// An edited package added after approval, in the ignored .build folder,
	// leaves the retry tree clean; the retry's second check stops it.
	t.Run("retry", func(t *testing.T) {
		t.Parallel()
		f, kid := swiftChildFix(t)
		writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | ship |\n"})
		git(t, f.dir, "add", "-A")
		git(t, f.dir, "commit", "--cleanup=verbatim", "-qm", "ship")
		before := f.state(t)
		approved := func() { writeFiles(t, f.dir, map[string]string{".build/workspace-state.json": edited(kid)}) }
		out, errOut, code := f.release(t, "", approved, nil, "v1.0.0", "ship", "--tree="+f.git(t, "rev-parse", "HEAD^{tree}"), "--yes")
		want := "release: edited package kit (undo: swift package unedit kit) " + kid + " builds against declared child ../kid; " + fix
		if code != 1 || errOut != want || !strings.Contains(out, "y (--yes)") || f.remoteRefs(t) != "" ||
			f.git(t, "tag", "--list") != "" || !strings.HasPrefix(f.state(t), strings.SplitN(before, "--\n", 4)[0]) {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestSwiftPrepWrite checks a failure after the writes: a resolver that
// changes another tracked file fails the path check, with the restore
// command and no release command.
func TestSwiftPrepWrite(t *testing.T) {
	t.Parallel()
	t.Run("path check", func(t *testing.T) {
		t.Parallel()
		f := newSwiftPrepFix(t)
		writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n", "Package.resolved": "{}\n", "README.md": "# Demo\n"})
		f.commitAll(t)
		before := f.files(t)
		hook := f.hook(t, "case \"$*\" in package\\ resolve*) echo changed >README.md ;; esac\n")
		out, errOut, code := f.prep(t, []string{"SWIFT_AFTER=" + hook}, "v1.0.0", "ship (AC1)")
		if code != 1 || strings.Contains(out, "Run below to release") ||
			!strings.HasPrefix(errOut, "prep: resulting paths differ from the planned transformations\nplanned:\nCHANGELOG.md\ngavel/ac1-one.md\nresult:\nCHANGELOG.md\nREADME.md\ngavel/ac1-one.md\nprep: failed after it began writing;") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		f.restore(t, errOut)
		writeFiles(t, f.dir, map[string]string{"README.md": "# Demo\n"})
		if f.files(t) != before {
			t.Fatal("the restore command did not bring back the planned files")
		}
	})
}

// TestSwiftRelease releases a prepared Swift tree with a lightweight tag and
// the caller's GIT_OPTIONAL_LOCKS, and refuses a missing row or a used tag.
func TestSwiftRelease(t *testing.T) {
	t.Parallel()
	t.Run("success", func(t *testing.T) {
		t.Parallel()
		f := newSwiftPrepFix(t)
		writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | ship |\n"})
		seen := filepath.Join(t.TempDir(), "seen")
		hook := f.hook(t, "echo \"$1|${GIT_OPTIONAL_LOCKS-unset}\" >>\""+seen+"\"\n")
		tree := f.tree(t)
		out, errOut, code := f.release(t, "", nil, []string{"GIT_OPTIONAL_LOCKS=1", "FAKE_BEFORE=" + hook}, "v1.0.0", "ship", "--tree="+tree, "--yes")
		if code != 0 || !strings.Contains(out, "\n- git tag v1.0.0\n") || !strings.Contains(out, "running: git tag v1.0.0\n") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if kind := f.git(t, "cat-file", "-t", "refs/tags/v1.0.0"); kind != "commit" {
			t.Fatalf("tag is a %s", kind)
		}
		head := f.git(t, "rev-parse", "HEAD")
		remote := func(ref string) string {
			out, err := exec.Command("git", "-C", f.remote, "rev-parse", ref).Output()
			if err != nil {
				t.Fatal(ref, err)
			}
			return strings.TrimSpace(string(out))
		}
		if remote("refs/heads/main") != head || remote("refs/tags/v1.0.0") != head || remote(head+"^{tree}") != tree {
			t.Fatalf("remote:\n%s", f.remoteRefs(t))
		}
		data, _ := os.ReadFile(seen)
		for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
			if !strings.HasSuffix(line, "|1") {
				t.Fatalf("git ran without the caller's locks:\n%s", data)
			}
		}
	})
	for _, tc := range []struct{ name, want string }{
		{"row", "release: CHANGELOG.md must contain the exact row | 1.0.0 | ship | immediately after Unreleased in %DIR%; run ./build.sh prep v1.0.0 'ship' in the intended repository\n"},
		{"tag", "release: tag v1.0.0 already exists\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newSwiftPrepFix(t)
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | ship |\n"})
			if tc.name == "row" {
				writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | other |\n"})
			} else {
				git(t, f.dir, "tag", "v1.0.0")
			}
			before := f.state(t)
			out, errOut, code := f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
			if code != 1 || errOut != strings.ReplaceAll(tc.want, "%DIR%", f.dir) || f.state(t) != before || f.remoteRefs(t) != "" {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}
