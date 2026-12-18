package build

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// prepCargo is the fake cargo of the prep tests. It logs each call, then
// check prints to both streams and writes Cargo.lock from the manifest's
// version lines, unless NO_LOCK is set. CARGO_FAIL makes check fail with 3
// after the lock; CARGO_BEFORE and CARGO_AFTER name scripts it sources.
const prepCargo = `#!/bin/sh
echo "$*" >>"$CARGO_LOG"
[ -z "${CARGO_BEFORE:-}" ] || . "$CARGO_BEFORE"
rc=0
case "$1" in
check)
  echo checking
  echo "cargo note" >&2
  [ -n "${NO_LOCK:-}" ] || grep '^version' Cargo.toml >Cargo.lock
  if [ -n "${CARGO_FAIL:-}" ]; then echo "cargo failed here" >&2; rc=3; fi ;;
*) rc=99 ;;
esac
[ "$rc" -ne 0 ] || [ -z "${CARGO_AFTER:-}" ] || . "$CARGO_AFTER"
exit "$rc"
`

const rustPrepManifest = "[package]\nname = \"demo\"\nversion = \"0.1.0\"\nedition = \"2021\"\n"

// rustPrepHelp is the Rust prep help, kept apart from the code's copy.
const rustPrepHelp = `./build.sh prep [options] vX.Y.Z "release message"

Stages a release by updating the root Cargo package version and Cargo.lock,
inserting a CHANGELOG row, deleting completed AC files, and validating.

  -h, -?, --help                 show this help
  -v, --verbose                  stream complete phase command output
  --dry-run, -n                  print intended writes without modifying the working tree

Release message must be 80 bytes or fewer.
`

// newRustPrepFix is a committed Rust package ready for prep, or with kind
// none a repository with no package yet, with the fake git and the fake
// cargo on PATH. Its build.sh would leave a file named built, so a build that
// prep starts shows in the files.
func newRustPrepFix(t *testing.T, kind string) *relFix {
	t.Helper()
	f := newPrepFix(t, false)
	f.stack = "rust"
	cargo := t.TempDir()
	writeFiles(t, cargo, map[string]string{"cargo": prepCargo})
	files := map[string]string{"build.sh": "#!/bin/sh\necho built >\"${0%/*}/built\"\n"}
	if kind == "lib" {
		files["Cargo.toml"] = rustPrepManifest
		files["src/lib.rs"] = "pub fn demo() {}\n"
	}
	writeFiles(t, f.dir, files)
	for _, path := range []string{filepath.Join(cargo, "cargo"), filepath.Join(f.dir, "build.sh")} {
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f.toolLog = filepath.Join(t.TempDir(), "cargo.log")
	f.env = slices.DeleteFunc(f.env, func(entry string) bool { return strings.HasPrefix(entry, "PATH=") })
	f.env = append(f.env, "PATH="+f.bin+":"+cargo+":"+os.Getenv("PATH"), "CARGO_LOG="+f.toolLog)
	f.commitAll(t)
	return f
}

func (f *relFix) read(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// checkTarget returns the Cargo target of the one logged cargo check, which
// must be gone.
func checkTarget(t *testing.T, calls string) string {
	t.Helper()
	target, ok := strings.CutPrefix(calls, "check --all-targets --all-features --target-dir ")
	target = strings.TrimSuffix(target, "\n")
	if !ok || strings.Contains(target, "\n") || !strings.HasPrefix(filepath.Base(target), "gavel-rust-target.") || exists(target) {
		t.Fatalf("cargo calls:\n%s", calls)
	}
	return target
}

// TestRustPrepRun prepares a release: the version, the lockfile, the row, the
// deletion and the report, with no build, whatever the removed token
// variable says.
func TestRustPrepRun(t *testing.T) {
	t.Parallel()
	report := func(f *relFix, version, message string) string {
		return "prep: deleted " + filepath.Join(f.dir, "gavel", "ac1-one.md") + "\n\nPackage complete: " + version +
			", first release because <reason>.\n\nRun below to release:\n./build.sh " + version + " " + shellQuote(message) + " --tree="
	}
	t.Run("package", func(t *testing.T) {
		t.Parallel()
		f := newRustPrepFix(t, "lib")
		writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
		out, errOut, code := f.prep(t, []string{"GAVEL_PREP_VALIDATION_TOKEN=v3:unborn:x"}, "v1.0.0", "ship (AC1)")
		_, out, _ = strings.Cut(out, markdownPassed)
		want := "prep: updated Cargo.toml [package].version to 1.0.0\nprep: refresh Cargo.lock\nprep: refresh Cargo.lock: passed\n" +
			report(f, "v1.0.0", "ship (AC1)") + f.tree(t) + "\n"
		if code != 0 || out != want || errOut != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		checkTarget(t, f.calls(t))
		if f.read(t, "Cargo.toml") != strings.Replace(rustPrepManifest, "0.1.0", "1.0.0", 1) || f.read(t, "Cargo.lock") != "version = \"1.0.0\"\n" ||
			exists(filepath.Join(f.dir, "built")) || !strings.Contains(f.changelog(t), "| Unreleased | |\n| 1.0.0 | ship (AC1) |\n") {
			t.Fatalf("files:\n%s", f.files(t))
		}
	})
	// awk rewrites only the root package's version and ends each line.
	t.Run("manifest form", func(t *testing.T) {
		t.Parallel()
		f := newRustPrepFix(t, "lib")
		manifest := "[package]\nname = \"demo\"\n  version  =  \"0.1.0\"  # keep\n\n[dependencies]\nkit = { version = \"2.0.0\" }\nversion = \"3.0.0\""
		writeFiles(t, f.dir, map[string]string{"Cargo.toml": manifest})
		if out, errOut, code := f.prep(t, nil, "v1.0.0", "ship"); code != 0 {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if got := f.read(t, "Cargo.toml"); got != strings.Replace(manifest, `"0.1.0"`, `"1.0.0"`, 1)+"\n" {
			t.Fatalf("Cargo.toml:\n%s", got)
		}
	})
	// With -v, cargo writes to prep's own output while it runs: a hook in
	// cargo finds its line already in the file that prep writes to.
	t.Run("verbose", func(t *testing.T) {
		t.Parallel()
		f := newRustPrepFix(t, "lib")
		outPath := filepath.Join(t.TempDir(), "out")
		outFile, err := os.Create(outPath)
		if err != nil {
			t.Fatal(err)
		}
		defer outFile.Close()
		seen := filepath.Join(t.TempDir(), "seen")
		hook := f.hook(t, "grep -q '^checking$' \""+outPath+"\" && : >\""+seen+"\"\n")
		var stderr bytes.Buffer
		b := fixtureBuilder(f.dir, append(slices.Clone(f.env), "CARGO_AFTER="+hook), outFile, &stderr)
		code := b.main("v1.0.0", []string{"v1.0.0", "prep", "-v", "v1.0.0", "ship"})
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		out := string(data)
		target := checkTarget(t, f.calls(t))
		if code != 0 || stderr.String() != "cargo note\n" || !exists(seen) ||
			!strings.Contains(out, "prep: refresh Cargo.lock\n    cargo check --all-targets --all-features --target-dir "+target+"\nchecking\nprep: refresh Cargo.lock: passed\n") {
			t.Fatalf("exit %d, streamed %v:\n%s%s", code, exists(seen), out, &stderr)
		}
	})
	t.Run("version moved", func(t *testing.T) {
		t.Parallel()
		f := newRustPrepFix(t, "lib")
		before := f.files(t)
		hook := f.hook(t, "printf '[package]\\nname = \"demo\"\\nversion = \"9.9.9\"\\n' >Cargo.toml\n")
		out, errOut, code := f.prep(t, []string{"CARGO_AFTER=" + hook}, "v1.0.0", "ship")
		if code != 1 || strings.Contains(out, "Run below") ||
			!strings.HasPrefix(errOut, "prep: unexpected Cargo.toml version after validation\nprep: failed after it began writing;") {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		f.restore(t, errOut)
		if f.files(t) != before {
			t.Fatal("the restore commands did not bring back the planned files")
		}
	})
	t.Run("dry run", func(t *testing.T) {
		t.Parallel()
		f := newRustPrepFix(t, "lib")
		writeFiles(t, f.dir, map[string]string{"gavel/ac1-one.md": "plan\n"})
		before := f.state(t)
		out, errOut, code := f.prep(t, nil, "-n", "v1.0.0", "ship (AC1)")
		_, out, _ = strings.Cut(out, markdownPassed)
		bumps := "  Cargo.toml [package].version: 0.1.0 -> 1.0.0\n  Cargo.lock: create or refresh with cargo check\n"
		want := "version bumps:\n" + bumps + "changelog rows:\n  CHANGELOG.md: | 1.0.0 | ship (AC1) |\ndelete completed AC: " + filepath.Join(f.dir, "gavel", "ac1-one.md") + "\n"
		if code != 0 || out != want || errOut != "" || f.state(t) != before || f.calls(t) != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestRustPrepEqual is AT2: prep with the version that Cargo.toml already
// holds leaves the file byte for byte, refreshes the lockfile and says so; the
// release then tags that manifest as a regular file. A rewrite would end the
// last line with a newline.
func TestRustPrepEqual(t *testing.T) {
	t.Parallel()
	const manifest = "[package]\nname = \"demo\"\nversion = \"0.4.0\""
	fixture := func(t *testing.T) *relFix {
		f := newRustPrepFix(t, "lib")
		git(t, f.dir, "tag", "v0.3.0")
		git(t, f.dir, "tag", "v0.3.1")
		writeFiles(t, f.dir, map[string]string{"Cargo.toml": manifest, "Cargo.lock": "stale\n"})
		f.commitAll(t)
		return f
	}
	t.Run("prep", func(t *testing.T) {
		t.Parallel()
		f := fixture(t)
		out, errOut, code := f.prep(t, nil, "v0.4.0", "ship")
		_, out, _ = strings.Cut(out, markdownPassed)
		want := "prep: Cargo.toml [package].version is already 0.4.0\nprep: refresh Cargo.lock\nprep: refresh Cargo.lock: passed\n" +
			"\nPackage complete: v0.4.0, MINOR because <reason>.\n\nRun below to release:\n./build.sh v0.4.0 'ship' --tree=" + f.tree(t) + "\n"
		if code != 0 || out != want || errOut != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		checkTarget(t, f.calls(t))
		if f.read(t, "Cargo.toml") != manifest || f.read(t, "Cargo.lock") != "version = \"0.4.0\"\n" ||
			!strings.Contains(f.changelog(t), "| Unreleased | |\n| 0.4.0 | ship |\n") {
			t.Fatalf("files:\n%s", f.files(t))
		}
		out, errOut, code = f.release(t, "", nil, nil, "v0.4.0", "ship", "--tree="+f.tree(t), "--yes")
		if code != 0 {
			t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
		}
		// The tag holds the manifest at its exact path, as a regular file.
		entry := f.git(t, "ls-tree", "refs/tags/v0.4.0", "--", "Cargo.toml")
		if mode, name, _ := strings.Cut(entry, "\t"); !strings.HasPrefix(mode, "100644 blob ") || name != "Cargo.toml" ||
			f.raw(t, "show", "refs/tags/v0.4.0:Cargo.toml") != manifest {
			t.Fatalf("the tag's Cargo.toml: %q", entry)
		}
	})
	// A Cargo step that changes the manifest and fails: the restore command
	// still brings Cargo.toml back, though prep planned no write to it.
	t.Run("restore", func(t *testing.T) {
		t.Parallel()
		f := fixture(t)
		before := f.files(t)
		hook := f.hook(t, "printf '\\n# edit\\n' >>Cargo.toml\n")
		out, errOut, code := f.prep(t, []string{"CARGO_BEFORE=" + hook, "CARGO_FAIL=1"}, "v0.4.0", "ship")
		if code != 1 || !strings.Contains(errOut, " --worktree -- 'CHANGELOG.md' 'Cargo.toml'\n") || f.files(t) == before {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		f.restore(t, errOut)
		if f.files(t) != before {
			t.Fatal("the restore commands did not bring back the files")
		}
	})
	t.Run("dry run", func(t *testing.T) {
		t.Parallel()
		f := fixture(t)
		before := f.state(t)
		out, errOut, code := f.prep(t, nil, "-n", "v0.4.0", "ship")
		_, out, _ = strings.Cut(out, markdownPassed)
		want := "version bumps:\n  Cargo.toml [package].version: already 0.4.0\n  Cargo.lock: create or refresh with cargo check\n" +
			"changelog rows:\n  CHANGELOG.md: | 0.4.0 | ship |\n"
		if code != 0 || out != want || errOut != "" || f.state(t) != before || f.calls(t) != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
	})
}

// TestLowerVersion checks that versions compare part by part as numbers, of
// any length.
func TestLowerVersion(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"0.9.0", "0.10.0", true},
		{"0.10.0", "0.9.0", false},
		{"0.4.0", "0.4.0", false},
		{"0.4.0", "0.4.1", true},
		{"1.0.0", "0.99.99", false},
		{"0.99.99", "1.0.0", true},
		{"0.9.0", "0.010.0", true},
		{"0.9.0", "0.008.0", false},
		{"0.0.18446744073709551616", "0.0.18446744073709551617", true},
		{"0.0.18446744073709551617", "0.0.18446744073709551616", false},
	} {
		if got := lowerVersion(tc.a, tc.b); got != tc.want {
			t.Errorf("lowerVersion(%q, %q) = %v", tc.a, tc.b, got)
		}
	}
}

// TestRustPrepLower checks that prep and its dry run refuse a version below
// the one in Cargo.toml before any write and any cargo call, and that each
// way out in the refusal works: the declared version, or a lower manifest.
func TestRustPrepLower(t *testing.T) {
	t.Parallel()
	const refusal = "prep: v0.9.0 is below the version 0.10.0 in Cargo.toml; use v0.10.0 or a higher version, or first lower the version there to 0.9.0 or below\n"
	declare := func(t *testing.T, version string) *relFix {
		f := newRustPrepFix(t, "lib")
		writeFiles(t, f.dir, map[string]string{"Cargo.toml": strings.Replace(rustPrepManifest, "0.1.0", version, 1)})
		f.commitAll(t)
		return f
	}
	fixture := func(t *testing.T) *relFix { return declare(t, "0.10.0") }
	passes := func(t *testing.T, f *relFix, version string) {
		t.Helper()
		if out, errOut, code := f.prep(t, nil, "v"+version, "ship"); code != 0 || errOut != "" {
			t.Fatalf("exit %d:\n%s%s", code, out, errOut)
		}
		if got := f.read(t, "Cargo.toml"); got != strings.Replace(rustPrepManifest, "0.1.0", version, 1) {
			t.Fatalf("Cargo.toml:\n%s", got)
		}
	}
	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		f := fixture(t)
		before := f.state(t)
		for _, args := range [][]string{{"v0.9.0", "ship"}, {"-n", "v0.9.0", "ship"}} {
			out, errOut, code := f.prep(t, nil, args...)
			if _, rest, _ := strings.Cut(out, markdownPassed); code != 1 || rest != "" || errOut != refusal || f.state(t) != before || f.calls(t) != "" {
				t.Fatalf("%v: exit %d:\n%s%s", args, code, out, errOut)
			}
		}
	})
	// The line names the version to ask for with no padded part, since prep
	// takes no other form.
	t.Run("padded", func(t *testing.T) {
		t.Parallel()
		f := declare(t, "0.010.0")
		before := f.state(t)
		_, errOut, code := f.prep(t, nil, "v0.9.0", "ship")
		want := strings.Replace(refusal, "the version 0.10.0", "the version 0.010.0", 1)
		if code != 1 || errOut != want || f.state(t) != before || f.calls(t) != "" {
			t.Fatalf("exit %d:\n%s", code, errOut)
		}
	})
	t.Run("the declared version", func(t *testing.T) {
		t.Parallel()
		passes(t, fixture(t), "0.10.0")
	})
	t.Run("a lower manifest", func(t *testing.T) {
		t.Parallel()
		f := fixture(t)
		writeFiles(t, f.dir, map[string]string{"Cargo.toml": strings.Replace(rustPrepManifest, "0.1.0", "0.8.0", 1)})
		f.commitAll(t)
		passes(t, f, "0.9.0")
	})
}

// TestRustPrepManifestKinds is AT3: prep stops before any write and any cargo
// call, for the version in Cargo.toml and for another, when the saved tree
// would not hold the manifest as a regular file.
func TestRustPrepManifestKinds(t *testing.T) {
	t.Parallel()
	const (
		missing = "prep: the saved tree does not hold Cargo.toml, so prep cannot restore it; check for an ignore rule or a link on its path\n"
		linked  = "prep: Cargo.toml is a symbolic link; use a regular file for Cargo.toml\n"
		mode    = "prep: the saved tree holds Cargo.toml with Git mode 120000, which is no regular file; commit Cargo.toml as a regular file\n"
	)
	link := func(t *testing.T, f *relFix) {
		t.Helper()
		path := filepath.Join(f.dir, "Cargo.toml")
		if err := os.Rename(path, filepath.Join(f.dir, "real.toml")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("real.toml", path); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, kind, want string // kind none starts with no package
		setup            func(t *testing.T, f *relFix)
	}{
		// Git ignores the manifest, and no commit ever held it.
		{"ignored", "none", missing, func(t *testing.T, f *relFix) {
			writeFiles(t, f.dir, map[string]string{".gitignore": "Cargo.toml\n", "src/lib.rs": "pub fn demo() {}\n"})
			f.commitAll(t)
			writeFiles(t, f.dir, map[string]string{"Cargo.toml": rustPrepManifest})
		}},
		{"committed link", "lib", linked, func(t *testing.T, f *relFix) {
			link(t, f)
			f.commitAll(t)
		}},
		{"new link", "lib", linked, link},
		// Git tracks neither the link nor a file of its name.
		{"untracked link", "none", linked, func(t *testing.T, f *relFix) {
			writeFiles(t, f.dir, map[string]string{"real.toml": rustPrepManifest, "src/lib.rs": "pub fn demo() {}\n"})
			f.commitAll(t)
			if err := os.Symlink("real.toml", filepath.Join(f.dir, "Cargo.toml")); err != nil {
				t.Fatal(err)
			}
			if tracked := f.git(t, "ls-files", "--", "Cargo.toml"); tracked != "" {
				t.Fatalf("Git tracks %s", tracked)
			}
		}},
		// Git saved a link that the folder shows as a plain file.
		{"saved link", "lib", mode, func(t *testing.T, f *relFix) {
			f.git(t, "config", "core.symlinks", "false")
			f.git(t, "update-index", "--cacheinfo", "120000,"+f.git(t, "hash-object", "-w", "Cargo.toml")+",Cargo.toml")
			f.git(t, "-c", "maintenance.auto=false", "-c", "gc.auto=0", "commit", "-qm", "link")
			if status := f.git(t, "status", "--porcelain"); status != "" {
				t.Fatalf("the fixture is not clean:\n%s", status)
			}
		}},
	} {
		for _, version := range []string{"v0.1.0", "v1.0.0"} {
			t.Run(tc.name+"/"+version, func(t *testing.T) {
				t.Parallel()
				f := newRustPrepFix(t, tc.kind)
				tc.setup(t, f)
				before := f.state(t)
				out, errOut, code := f.prep(t, nil, version, "ship")
				if code != 1 || errOut != tc.want || f.state(t) != before || f.calls(t) != "" || strings.Contains(out, "prep: ") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
			})
		}
	}
}

// TestRustPrepArguments checks the Rust prep and release arguments through
// Main. The token options are gone, and a refused option is quoted as in
// every stack.
func TestRustPrepArguments(t *testing.T) {
	t.Parallel()
	f := newRustPrepFix(t, "lib")
	const prepRule = "prep: version must match strict vMAJOR.MINOR.PATCH\n"
	const tree = "release: --tree is missing; run the release command that prep printed\n"
	unsupported := func(option string) string { return "unsupported prep option \"" + option + "\"\n" }
	for _, tc := range []struct {
		name      string
		args      []string
		out, errs string
		code      int
	}{
		{"prep help", []string{"prep", "--help"}, rustPrepHelp, "", 0},
		{"prep alone", []string{"prep"}, rustPrepHelp, "", 0},
		{"prep help with more", []string{"prep", "-h", "v1.0.0", "ship"}, "", "help flags must be used by themselves\n", 2},
		{"prep usage", []string{"prep", "-v", "v1.0.0"}, "", "usage: prep vX.Y.Z \"release message\"\n", 2},
		{"token", []string{"prep", "-t", "v3:x", "v1.0.0", "ship"}, "", unsupported("-t"), 2},
		{"long token", []string{"prep", "--validation-token", "v3:x", "v1.0.0", "ship"}, "", unsupported("--validation-token"), 2},
		{"build flag", []string{"prep", "-B", "v1.0.0", "ship"}, "", unsupported("-B"), 2},
		{"quote", []string{"prep", "-a\tb\\\"", "v1.0.0", "ship"}, "", unsupported(`-a\tb\\\"`), 2},
		{"prep leading zero", []string{"prep", "v01.0.0", "ship"}, "", prepRule, 1},
		{"release usage", []string{"v1.0.0"}, "", "usage: rel vX.Y.Z \"release message\" --tree=TREE [--yes|-y]\n", 2},
		{"release tree", []string{"v1.0.0", "ship"}, "", tree, 2},
		{"leading zero, no tree", []string{"v01.0.0", "ship"}, "", "unsupported argument \"v01.0.0\"; release tag must match strict vMAJOR.MINOR.PATCH\n", 2},
		{"leading zero", []string{"v01.0.0", "ship", "--tree=a"}, "", "unsupported argument \"v01.0.0\"; release tag must match strict vMAJOR.MINOR.PATCH\n", 2},
		{"dated tag", []string{"v26.12.16a", "ship"}, "", "unsupported argument \"v26.12.16a\"; release tag must match strict vMAJOR.MINOR.PATCH\n", 2},
	} {
		out, errOut, code := f.mainChild(t, tc.args...)
		if code != tc.code || out != tc.out || errOut != tc.errs {
			t.Errorf("%s: exit %d:\n%s%s", tc.name, code, out, errOut)
		}
	}
}

// TestRustPrepRefusals refuses each manifest problem, and a folder outside a
// Git work tree, before any write and any cargo call.
func TestRustPrepRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, manifest, want string // manifest "" removes Cargo.toml and keeps the sources
	}{
		{"workspace", "[workspace]\nmembers = []\n\n" + rustPrepManifest, "prep: Cargo workspaces are not supported; use a single root package\n"},
		{"two packages", rustPrepManifest + "[package]\nname = \"other\"\n", "prep: Cargo.toml must contain exactly one root [package] table\n"},
		{"no package", "[lib]\nname = \"demo\"\n", "prep: Cargo.toml must contain exactly one root [package] table\n"},
		{"no version", "[package]\nname = \"demo\"\n", "prep: root [package] must contain exactly one version key\n"},
		{"two versions", rustPrepManifest + "version = \"0.2.0\"\n", "prep: root [package] must contain exactly one version key\n"},
		{"not literal", "[package]\nname = \"demo\"\nversion = \"1.0\"\n", "prep: root [package] version must be a literal \"MAJOR.MINOR.PATCH\" value\n"},
		{"work tree", rustPrepManifest, "prep: run from the root of a Git work tree\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRustPrepFix(t, "lib")
			var extra []string
			switch {
			case tc.name == "work tree":
				extra = []string{"GIT_DIR=" + t.TempDir()}
			case tc.manifest == "":
				if err := os.Remove(filepath.Join(f.dir, "Cargo.toml")); err != nil {
					t.Fatal(err)
				}
			default:
				writeFiles(t, f.dir, map[string]string{"Cargo.toml": tc.manifest})
			}
			before := f.state(t)
			out, errOut, code := f.prep(t, extra, "v1.0.0", "ship")
			if code != 1 || errOut != tc.want || f.state(t) != before || f.calls(t) != "" || strings.Contains(out, "Package complete") {
				t.Fatalf("exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestRustPrepFailures fails prep after the version write: a missing cargo,
// a failed cargo check and a Cargo target that cannot be removed. Each
// prints the restore commands, which bring back Cargo.toml and the old
// lockfile, ignored or not, or remove a new one.
func TestRustPrepFailures(t *testing.T) {
	t.Parallel()
	const restore = "prep: failed after it began writing; to restore the planned files as they were before prep, run this\n" +
		"from the repository root before you edit them; it overwrites them:\n  git --literal-pathspecs restore --source="
	const failed = "cargo check failed: exit status 3\nprep: refresh Cargo.lock failed with exit status 3; resolve the reported error and retry\n"
	for _, tc := range []string{"no cargo", "new lock", "ignored lock", "edited lock", "verbose", "cleanup"} {
		t.Run(tc, func(t *testing.T) {
			t.Parallel()
			f := newRustPrepFix(t, "lib")
			if tc == "ignored lock" {
				writeFiles(t, f.dir, map[string]string{".gitignore": "Cargo.lock\n"})
				f.commitAll(t)
				writeFiles(t, f.dir, map[string]string{"Cargo.lock": "old lock\n"})
			}
			// A tracked lockfile with a local edit comes back as edited.
			if tc == "edited lock" {
				writeFiles(t, f.dir, map[string]string{"Cargo.lock": "committed lock\n"})
				f.commitAll(t)
				writeFiles(t, f.dir, map[string]string{"Cargo.lock": "edited lock\n"})
			}
			lock := ""
			if tc == "ignored lock" || tc == "edited lock" {
				lock = f.git(t, "hash-object", "Cargo.lock")
			}
			tree := f.tree(t)
			before := f.files(t)
			extra := []string{"CARGO_FAIL=1"}
			args := []string{"v1.0.0", "ship"}
			switch tc {
			case "no cargo":
				extra = []string{"PATH=" + f.bin}
			case "verbose":
				args = append([]string{"-v"}, args...)
			case "cleanup":
				if os.Geteuid() == 0 {
					t.Skip("root removes a file whatever its folder's mode")
				}
				// A folder in the target that its owner cannot empty.
				extra = []string{"CARGO_AFTER=" + f.hook(t, "mkdir -p \"$5/stuck/x\" && chmod 500 \"$5/stuck\"\n")}
			}
			out, errOut, code := f.prep(t, extra, args...)
			calls := f.calls(t)
			target := ""
			if tc != "no cargo" {
				target = strings.TrimSuffix(strings.TrimPrefix(calls, "check --all-targets --all-features --target-dir "), "\n")
				t.Cleanup(func() { _ = os.Chmod(filepath.Join(target, "stuck"), 0o700) })
			}
			var want string
			switch tc {
			case "no cargo":
				want = "build: cargo is required; install the Rust toolchain from https://rustup.rs/ and retry\n"
			case "verbose":
				want = "cargo note\ncargo failed here\n" + failed
			case "cleanup":
				want = "build: cleanup failed for Cargo target " + target + "; remove it manually\n"
			default:
				want = "    cargo check --all-targets --all-features --target-dir " + target + "\nchecking\ncargo note\ncargo failed here\n" + failed
			}
			want += restore + tree + " --worktree -- 'CHANGELOG.md' 'Cargo.toml'\n"
			switch {
			case lock != "":
				want += "  git cat-file blob " + lock + " > Cargo.lock\n"
			case tc != "no cargo":
				want += "  rm -- Cargo.lock\n"
			}
			if code != 1 || errOut != want || !strings.Contains(out, "prep: updated Cargo.toml [package].version to 1.0.0\n") ||
				strings.Contains(out, "Package complete") || tc == "verbose" != strings.Contains(out, "\nchecking\n") {
				t.Fatalf("exit %d:\n%s%q\nwant %q", code, out, errOut, want)
			}
			f.restore(t, errOut)
			if f.files(t) != before {
				t.Fatal("the restore commands did not bring back the planned files")
			}
			if tc == "edited lock" && f.read(t, "Cargo.lock") != "edited lock\n" {
				t.Fatalf("Cargo.lock:\n%s", f.read(t, "Cargo.lock"))
			}
		})
	}
}

// TestRustPrepChildren stops prep and release on a Cargo path into a
// declared child: in any Cargo.toml outside target folders, relative to it,
// or in either Cargo config, relative to the root. The recovery names the
// child's crate.
func TestRustPrepChildren(t *testing.T) {
	t.Parallel()
	const fix = "remove the override, then move the pin by setting the dependency tag to <tag> and running cargo update -p "
	const found = " builds against declared child ../kid; " + fix
	deps := func(line string) map[string]string {
		return map[string]string{"Cargo.toml": rustPrepManifest + "\n[dependencies]\n" + line + "\n"}
	}
	for _, tc := range []struct {
		name    string
		files   map[string]string
		noCrate bool
		want    string // the finding after the label; empty when prep passes
	}{
		{"manifest", deps(`kit = { path = "../kid" }`), false, "Cargo.toml path dependency or [patch] entry ./../kid" + found + "kidcrate\n"},
		{"nested", map[string]string{"tools/x/Cargo.toml": "[dependencies]\nkit = { path = \"../../../kid/sub\" }\n"}, false,
			"tools/x/Cargo.toml path dependency or [patch] entry ./tools/x/../../../kid/sub" + found + "kidcrate\n"},
		{"config paths", map[string]string{".cargo/config.toml": "paths = [\"../other\", \"../kid\"]\n"}, false,
			".cargo/config.toml path override or [patch] entry ./../kid" + found + "kidcrate\n"},
		{"config patch", map[string]string{".cargo/config": "[patch.crates-io]\nkit = { path = \"../kid/sub\" }\n"}, false,
			".cargo/config path override or [patch] entry ./../kid/sub" + found + "kidcrate\n"},
		{"no crate", deps(`kit = { path = "../kid" }`), true, "Cargo.toml path dependency or [patch] entry ./../kid" + found + "<crate>\n"},
		{"outside", deps(`kit = { path = "../other" }`), false, ""},
		{"comment", deps(`# kit = { path = "../kid" }`), false, ""},
		{"other key", deps(`kit = { mypath = "../kid" }`), false, ""},
		{"target folder", map[string]string{"target/Cargo.toml": "[dependencies]\nkit = { path = \"../../kid\" }\n"}, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRustPrepFix(t, "lib")
			kid := filepath.Join(filepath.Dir(f.dir), "kid")
			if err := os.MkdirAll(filepath.Join(filepath.Dir(f.dir), "other"), 0o755); err != nil {
				t.Fatal(err)
			}
			writeFiles(t, kid, map[string]string{"sub/lib.rs": "\n"})
			if !tc.noCrate {
				writeFiles(t, kid, map[string]string{"Cargo.toml": "[package]\nname = \"kidcrate\"\nversion = \"1.0.0\"\n"})
			}
			writeFiles(t, f.dir, map[string]string{registry: "gavel-children-v1\n../kid\n"})
			f.commitAll(t)
			writeFiles(t, f.dir, tc.files)
			before := f.state(t)
			out, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
			if tc.want == "" {
				if code != 0 {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
				out, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
				if code != 0 || !strings.Contains(f.remoteRefs(t), "refs/tags/v1.0.0") {
					t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
				}
				return
			}
			if code != 1 || errOut != "prep: "+tc.want || f.state(t) != before || f.calls(t) != "" {
				t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
			}
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | ship |\n"})
			before = f.state(t)
			out, errOut, code = f.release(t, "", nil, nil, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
			if code != 1 || errOut != "release: "+tc.want || f.state(t) != before || f.remoteRefs(t) != "" {
				t.Fatalf("release: exit %d:\n%s%s", code, out, errOut)
			}
		})
	}
}

// TestRustRelease releases a prepared tree with a lightweight tag. With an
// upstream, the branch push is git push origin HEAD, without one git push -u
// origin HEAD, alike in the preview, the run and the recovery text. It
// refuses a Cargo.toml that does not match the tag.
func TestRustRelease(t *testing.T) {
	t.Parallel()
	for _, upstream := range []bool{true, false} {
		for _, fail := range []string{"", "tag", "branch"} {
			push := "push -u origin HEAD"
			if upstream {
				push = "push origin HEAD"
			}
			t.Run(push+"/"+fail, func(t *testing.T) {
				t.Parallel()
				f := newRustPrepFix(t, "lib")
				if upstream {
					git(t, f.dir, "push", "-qu", "origin", "HEAD")
				}
				out, errOut, code := f.prep(t, nil, "v1.0.0", "ship")
				if code != 0 {
					t.Fatalf("prep: exit %d:\n%s%s", code, out, errOut)
				}
				var extra []string
				switch fail {
				case "tag":
					extra = []string{"FAKE_BEFORE=" + f.hook(t, "case \"$*\" in \"push origin v1.0.0\") exit 1 ;; esac\n")}
				case "branch":
					extra = []string{"FAKE_BEFORE=" + f.hook(t, "case \"$*\" in \""+push+"\") exit 1 ;; esac\n")}
				}
				out, errOut, code = f.release(t, "", nil, extra, "v1.0.0", "ship", "--tree="+f.tree(t), "--yes")
				if !strings.Contains(out, "\n- git tag v1.0.0\n- git push origin v1.0.0\n- git "+push+"\nReview") {
					t.Fatalf("preview:\n%s", out)
				}
				switch fail {
				case "tag":
					if code != 1 || !strings.Contains(errOut, "\nrecovery: tag v1.0.0 exists locally but was not pushed\n"+
						"  to retry push: git push origin v1.0.0 && git "+push+"\n  to remove tag: git tag -d v1.0.0\n") {
						t.Fatalf("exit %d:\n%s%s", code, out, errOut)
					}
					return
				case "branch":
					if code != 1 || !strings.Contains(out, "running: git "+push+"\n") ||
						!strings.HasSuffix(errOut, "\nrecovery: tag v1.0.0 was pushed but the branch push failed\n  to retry: git "+push+"\n") {
						t.Fatalf("exit %d:\n%s%s", code, out, errOut)
					}
					return
				}
				head := f.git(t, "rev-parse", "HEAD")
				if code != 0 || !strings.Contains(out, "running: git tag v1.0.0\n") || !strings.Contains(out, "running: git push origin v1.0.0\n") || !strings.Contains(out, "running: git "+push+"\n") {
					t.Fatalf("exit %d:\n%s%s", code, out, errOut)
				}
				if kind := f.git(t, "cat-file", "-t", "refs/tags/v1.0.0"); kind != "commit" {
					t.Fatalf("tag is a %s", kind)
				}
				if refs := f.remoteRefs(t); !strings.Contains(refs, head+" commit\trefs/heads/main\n") || !strings.Contains(refs, head+" commit\trefs/tags/v1.0.0\n") {
					t.Fatalf("remote:\n%s", refs)
				}
			})
		}
	}
	for _, tc := range []struct{ name, message, want string }{
		{"version", "ship", "release: prepared Cargo.toml [package].version is 1.0.1; require 1.0.0 in DIR; run ./build.sh prep v1.0.0 'ship' in the intended repository\n"},
		{"row", "ship\tit", "release: CHANGELOG.md must contain the exact row | 1.0.0 | ship\tit | immediately after Unreleased in DIR; run ./build.sh prep v1.0.0 'ship\tit' in the intended repository\n"},
		{"work tree", "ship", "release: run from the root of a Git work tree\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newRustPrepFix(t, "lib")
			writeFiles(t, f.dir, map[string]string{"CHANGELOG.md": relChangelog + "| 1.0.0 | ship |\n",
				"Cargo.toml": strings.Replace(rustPrepManifest, "0.1.0", "1.0.1", 1)})
			var extra []string
			switch tc.name {
			case "work tree":
				extra = []string{"GIT_DIR=" + t.TempDir()}
			}
			before := f.state(t)
			out, errOut, code := f.release(t, "", nil, extra, "v1.0.0", tc.message, "--tree=x", "--yes")
			if code != 1 || errOut != strings.ReplaceAll(tc.want, "DIR", f.dir) || f.state(t) != before || f.remoteRefs(t) != "" {
				t.Fatalf("exit %d:\n%s%q", code, out, errOut)
			}
		})
	}
}
