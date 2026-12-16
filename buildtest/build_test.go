package buildtest

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// goBuildFixture is a three-utility Go repo with a traced fake toolchain. Its
// gopath, temp folder, and trace sit beside the repo folder.
type goBuildFixture struct {
	dir, gopath, tmpRoot, trace string
	env                         []string
}

var fixtureUtilities = map[string]string{"alpha": "1.0.0", "widget": "1.2.3", "zeta": "2.0.0"}

func TestFakeGoTestJSONFlag(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := fakeBinDir(t, map[string]string{"go": fakeGoScript})
	events := filepath.Join(dir, "events.json")
	const fixture = "{\"Action\":\"start\",\"Package\":\"p\"}\n"
	writeBuildFixture(t, events, []byte(fixture), 0o644)
	for _, json := range []bool{false, true} {
		args := []string{"test", "-coverprofile=" + filepath.Join(dir, "cover")}
		want := ""
		if json {
			args = append(args, "-json")
			want = fixture
		}
		cmd := exec.Command(filepath.Join(bin, "go"), append(args, "./...")...)
		cmd.Env = append(environWithout(t, "FAKE_TEST_FAIL"), "FAKE_TRACE="+filepath.Join(dir, "trace"), "FAKE_TEST_JSON="+events)
		out, err := cmd.CombinedOutput()
		if err != nil || string(out) != want {
			t.Errorf("go %v: err=%v, output=%q, want %q", args, err, out, want)
		}
	}
}

func newGoBuildFixture(t *testing.T) *goBuildFixture {
	t.Helper()
	base := t.TempDir()
	f := &goBuildFixture{
		dir:     filepath.Join(base, "repo"),
		gopath:  filepath.Join(base, "gopath"),
		tmpRoot: filepath.Join(base, "tmp"),
		trace:   filepath.Join(base, "go.trace"),
	}
	writeBuildFixture(t, filepath.Join(f.dir, "build.sh"), masterScript(t), 0o755)
	writeBuildFixture(t, filepath.Join(f.dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
	for utility, version := range fixtureUtilities {
		writeBuildFixture(t, filepath.Join(f.dir, "cmd", utility, "main.go"), []byte("package main\n\nconst programVersion = \""+version+"\"\n\nfunc main() {}\n"), 0o644)
	}
	writeBuildFixture(t, filepath.Join(f.dir, "cmd/shared/shared.go"), []byte("package shared\n\nfunc Value() string { return \"shared\" }\n"), 0o644)
	writeBuildFixture(t, filepath.Join(f.dir, "internal/domain/domain.go"), []byte("package domain\n"), 0o644)
	for _, path := range []string{filepath.Join(f.gopath, "bin"), f.tmpRoot} {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bin := fakeBinDir(t, map[string]string{"go": fakeGoScript})
	f.env = append(environWithout(t, sandboxMarker, "GOCACHE", "STATICCHECK_CACHE", "GOBIN", "GOFLAGS", "TMPDIR", "PATH"),
		"NO_COLOR=1",
		"TERM=dumb",
		"GAVEL_FORCE_TTY=0",
		"FAKE_GOPATH="+f.gopath,
		"FAKE_TRACE="+f.trace,
		"TMPDIR="+f.tmpRoot+"/", // macOS exports TMPDIR with a trailing slash
		"PATH="+bin+":"+getVar(t, "PATH"),
	)
	return f
}

// build runs the fixture's build after it removes the traces of an earlier run.
func (f *goBuildFixture) build(t *testing.T, extraEnv []string, args ...string) (string, error) {
	t.Helper()
	for _, path := range []string{f.trace, f.trace + ".env", f.trace + ".toolchain"} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(bash5, append([]string{"./build.sh"}, args...)...)
	cmd.Dir = f.dir
	cmd.Env = append(append([]string{}, f.env...), extraEnv...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (f *goBuildFixture) traceText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(f.trace)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

// installed returns the content of each utility in folder dir.
func (f *goBuildFixture) installed(t *testing.T, dir string) map[string]string {
	t.Helper()
	contents := map[string]string{}
	for utility := range fixtureUtilities {
		contents[utility] = string(mustRead(t, filepath.Join(dir, utility)))
	}
	return contents
}

// release makes the fixture a clean Git commit tagged v1.2.3 and test, with
// an ignored file, so its build installs into the bin folder.
func (f *goBuildFixture) release(t *testing.T) {
	t.Helper()
	writeBuildFixture(t, filepath.Join(f.dir, ".gitignore"), []byte("ignored.txt\n"), 0o644)
	gitCommitAll(t, f.dir)
	writeBuildFixture(t, filepath.Join(f.dir, "ignored.txt"), []byte("ignored\n"), 0o644)
	gitFixture(t, f.dir, "tag", "v1.2.3")
	gitFixture(t, f.dir, "tag", "test")
}

// private returns the folder where a build that is not from a clean, tagged
// commit installs the fixture's utilities.
func (f *goBuildFixture) private(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(f.dir)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(getVar(t, "XDG_CACHE_HOME"), "gavel", "dev", filepath.Base(root)+"-"+hex.EncodeToString(sum[:])[:12])
}

func (f *goBuildFixture) assertNoArtifacts(t *testing.T) {
	t.Helper()
	var artifacts []string
	if err := filepath.Walk(f.tmpRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		name := info.Name()
		if strings.HasPrefix(name, "gavel-go-build.") || strings.HasPrefix(name, "build-cover.") || strings.HasPrefix(name, "gavel-version.") {
			artifacts = append(artifacts, path)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(f.gopath, "bin"), f.private(t)} {
		installs, err := filepath.Glob(filepath.Join(dir, ".gavel-install-*"))
		if err != nil {
			t.Fatal(err)
		}
		artifacts = append(artifacts, installs...)
	}
	if len(artifacts) != 0 {
		t.Fatalf("owned build artifacts remain: %v", artifacts)
	}
}

func traceFields(trace, prefix string) [][]string {
	rows := [][]string{}
	for line := range strings.SplitSeq(trace, "\n") {
		if strings.HasPrefix(line, prefix) {
			rows = append(rows, strings.Fields(line))
		}
	}
	return rows
}

// TestGoBuildOffline runs the full build with the fake toolchain: the pin, the
// step order, one staticcheck run, per-utility staging, version checks before
// atomic installs, the coverage total, and cleanup after each failure.
func TestGoBuildOffline(t *testing.T) {
	t.Parallel()
	f := newGoBuildFixture(t)
	out, err := f.build(t, nil)
	if err != nil {
		t.Fatalf("build: %v:\n%s", err, out)
	}
	for _, want := range []string{"87.5%", `programVersion = "1.0.0"`, `programVersion = "1.2.3"`, `programVersion = "2.0.0"`} {
		if !strings.Contains(out, want) {
			t.Errorf("build output omits %q:\n%s", want, out)
		}
	}
	// The fixture is outside Git, so the build installs into its private folder.
	for utility := range fixtureUtilities {
		if !strings.Contains(out, "installed: "+filepath.Join(f.private(t), utility)) {
			t.Errorf("build output omits the %s install:\n%s", utility, out)
		}
	}
	if strings.Contains(out, "cmd/shared: programVersion") || strings.Contains(out, "command not found") {
		t.Fatalf("build treated cmd/shared as a utility or ran a missing command:\n%s", out)
	}
	pinAt := strings.Index(out, "==> Pin the Go toolchain from go.mod\n    GOTOOLCHAIN=go1.27.0\n")
	tidyAt := strings.Index(out, "==> Update go.mod to reflect actual dependencies")
	if pinAt < 0 || tidyAt < 0 || pinAt > tidyAt {
		t.Fatalf("build does not print the toolchain pin before the go.mod update:\n%s", out)
	}
	scanAt, planAt := strings.Index(out, bareIDStepHeader), strings.Index(out, "==> Check plan.md line width and layout")
	if formatAt := strings.Index(out, "==> Format Go code"); scanAt < 0 || planAt < scanAt || formatAt < planAt {
		t.Fatalf("the scan and the plan.md check do not run before formatting:\n%s", out)
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(string(mustRead(t, f.trace+".toolchain")), "\n"), "\n") {
		if line != "go1.27.0" {
			t.Fatalf("a go or staticcheck call ran without the go.mod pin: GOTOOLCHAIN=%q", line)
		}
	}
	trace := f.traceText(t)
	for _, step := range []string{"fmt ./...\n", "fix ./...\n", "vet ./...\n"} {
		if !strings.Contains(trace, step) {
			t.Fatalf("trace omits %q:\n%s", step, trace)
		}
	}
	if strings.Count(trace, "staticcheck ./...\n") != 1 {
		t.Fatalf("build did not run staticcheck once:\n%s", trace)
	}
	builds := traceFields(trace, "build ")
	targets := []string{}
	for _, row := range builds {
		targets = append(targets, row[len(row)-1])
		output := row[slices.Index(row, "-o")+1]
		owned := filepath.Dir(output)
		if strings.Contains(output, "//") || filepath.Dir(owned) != f.tmpRoot || !strings.HasPrefix(filepath.Base(owned), "gavel-go-build.") {
			t.Fatalf("build output %s is not in one build-owned folder", output)
		}
	}
	if strings.Join(targets, ",") != "./cmd/alpha,./cmd/widget,./cmd/zeta" {
		t.Fatalf("utility order=%v", targets)
	}
	private := f.private(t)
	for utility, content := range f.installed(t, private) {
		if !strings.Contains(trace, "version "+utility+"\n") || !strings.Contains(content, "printf '"+utility+" v") {
			t.Fatalf("%s was not checked and installed from the fresh build:\n%s", utility, trace)
		}
	}
	if _, err := os.Stat(filepath.Join(private, "shared")); !os.IsNotExist(err) {
		t.Fatalf("cmd/shared was installed: %v", err)
	}
	f.assertNoArtifacts(t)
	// Old contents differ from a fresh build, so a reinstall shows.
	for utility := range fixtureUtilities {
		writeBuildFixture(t, filepath.Join(private, utility), []byte("old "+utility+"\n"), 0o755)
	}
	before := f.installed(t, private)

	t.Run("invalid declaration", func(t *testing.T) {
		main := filepath.Join(f.dir, "cmd/widget/main.go")
		valid := mustRead(t, main)
		for body, found := range map[string]string{
			"const programVersion = \"invalid\"\n":                                           `found 1 declaration(s), value "invalid"`,
			"const programVersion = \"1.2.3\"\n\nconst (\n\tprogramVersion = \"1.2.3\"\n)\n": `found 2 declaration(s), value "1.2.3"`,
		} {
			writeBuildFixture(t, main, []byte("package main\n\n"+body+"\nfunc main() {}\n"), 0o644)
			out, err := f.build(t, nil)
			writeBuildFixture(t, main, valid, 0o644)
			if err == nil || !strings.Contains(out, `build: cmd/widget/main.go: declare one const programVersion as MAJOR.MINOR.PATCH`) || !strings.Contains(out, found) {
				t.Fatalf("invalid declaration: %v:\n%s", err, out)
			}
		}
		if trace := f.traceText(t); strings.Contains(trace, "fmt ") || strings.Contains(trace, "build ") {
			t.Fatalf("invalid declaration ran build work:\n%s", trace)
		}
	})
	// A failed last version check shows that every check precedes every install.
	for _, failure := range []struct{ name, env, want string }{
		{"test", "FAKE_TEST_FAIL=1", "injected test failure"},
		{"install", "", "create adjacent installation staging file failed"},
		{"compile", "FAKE_BUILD_FAIL_TARGET=widget", "injected build failure"},
		{"compiled version", "FAKE_BAD_VERSION_TARGET=widget", "--version output"},
		{"last version", "FAKE_BAD_VERSION_TARGET=zeta", "--version output"},
	} {
		t.Run(failure.name+" failure", func(t *testing.T) {
			if failure.env == "" {
				if os.Geteuid() == 0 {
					t.Skip("root can write a locked install folder")
				}
				// 0500 keeps the private folder closed to others, so only the write fails.
				if err := os.Chmod(private, 0o500); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() {
					if err := os.Chmod(private, 0o700); err != nil {
						t.Error(err)
					}
				})
			}
			var env []string
			if failure.env != "" {
				env = []string{failure.env}
			}
			out, err := f.build(t, env)
			if err == nil || !strings.Contains(out, failure.want) {
				t.Fatalf("%s failure: %v:\n%s", failure.name, err, out)
			}
			for utility, content := range f.installed(t, private) {
				if content != before[utility] {
					t.Fatalf("failed build replaced installed %s", utility)
				}
			}
			f.assertNoArtifacts(t)
		})
	}
}

func TestGoBuildStopsOnFailedGoFix(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		env   []string
		fails bool
	}{
		{"failure", []string{"FAKE_FIX_FAIL=1"}, true},
		{"success", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFixture(t)
			out, err := f.build(t, tc.env)
			if (err != nil) != tc.fails || tc.fails && !strings.Contains(out, "go fix failed\n") {
				t.Fatalf("build failed=%v, want %v:\n%s", err != nil, tc.fails, out)
			}
			trace := f.traceText(t)
			for _, later := range []string{"vet ", "test ", "build "} {
				if ran := strings.Contains(trace, "\n"+later); ran == tc.fails {
					t.Errorf("go %sran=%v in a build with failed=%v:\n%s", later, ran, tc.fails, trace)
				}
			}
			f.assertNoArtifacts(t)
		})
	}
}

// TestGoBuildStopsOnTestNameLint checks that a test name carrying an AT or AC
// number fails the build. The name is built from parts so this file passes.
func TestGoBuildStopsOnTestNameLint(t *testing.T) {
	t.Parallel()
	f := newGoBuildFixture(t)
	name, label := "TestWidget_"+"at"+"3", "A"+"C3 works"
	writeBuildFixture(t, filepath.Join(f.dir, "internal/domain/domain_test.go"), []byte("package domain\n\nimport \"testing\"\n\nfunc "+name+"(t *testing.T) {}\n\n// "+name+" in a comment passes.\nfunc TestLabel(t *testing.T) { t.Run(\""+label+"\", func(t *testing.T) {}) }\n"), 0o644)
	out, err := f.build(t, nil)
	if err == nil || !strings.Contains(out, "domain_test.go:5:") || !strings.Contains(out, "domain_test.go:8:") || strings.Contains(out, "domain_test.go:7:") {
		t.Fatalf("build passed a test name with an AT number: %v:\n%s", err, out)
	}
}

func TestGoBuildPinsToolchainFromGoMod(t *testing.T) {
	t.Parallel()
	script := masterScript(t)
	for _, tc := range []struct {
		name, gomod, preset, want string
	}{
		{"toolchain directive wins", "module example.com/widget\n\ngo 1.27.0\ntoolchain go1.27.1\n", "", "go1.27.1"},
		{"two-part go directive gains .0", "module example.com/widget\n\ngo 1.27\n", "", "go1.27.0"},
		{"prerelease go directive passes through", "module example.com/widget\n\ngo 1.28rc1\n", "", "go1.28rc1"},
		{"pin replaces a preset value", "module example.com/widget\n\ngo 1.27.0\n", "local", "go1.27.0"},
		{"no go directive leaves the preset", "module example.com/widget\n", "local", "local"},
		{"missing go.mod leaves the preset", "", "local", "local"},
		{"non-version toolchain directive leaves the preset", "module example.com/widget\n\ngo 1.27.0\ntoolchain default\n", "local", "local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeBuildFixture(t, filepath.Join(dir, "build.sh"), script, 0o755)
			if tc.gomod != "" {
				writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte(tc.gomod), 0o644)
			}
			command := "unset GOTOOLCHAIN\n"
			if tc.preset != "" {
				command = "export GOTOOLCHAIN=" + tc.preset + "\n"
			}
			command += "source ./build.sh\n_pin_go_toolchain\nprintf '%s' \"${GOTOOLCHAIN:-}\"\n"
			if out, err := run(t, dir, "", "-c", command); err != nil || out != tc.want {
				t.Fatalf("GOTOOLCHAIN=%q err=%v, want %q", out, err, tc.want)
			}
		})
	}
	// gavel pins for the release too, and its prep runs no go, so main hands
	// every command to the launcher with no pin of its own.
	t.Run("main launches with no pin", func(t *testing.T) {
		dir := t.TempDir()
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), script, 0o755)
		writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27.0\n"), 0o644)
		command := "unset GOTOOLCHAIN\nsource ./build.sh\n_pin_go_toolchain() { echo pinned; }\n" +
			"build_launch() { printf '%s|%s\\n' \"$*\" \"${GOTOOLCHAIN:-}\"; }\n" +
			"main prep -h\nmain prep v1.2.3 'update' -n\nmain v1.2.3 'update' --tree=abc\nmain --fix\n"
		want := "prep -h|\nprep v1.2.3 update -n|\nv1.2.3 update --tree=abc|\n--fix|\n"
		if out, err := run(t, dir, "", "-c", command); err != nil || out != want {
			t.Fatalf("main err=%v, got:\n%s\nwant:\n%s", err, out, want)
		}
	})
	// The build pins in gavel, so go run takes no pin from this repository,
	// and every go call of the build takes the pin.
	t.Run("gavel build pins", func(t *testing.T) {
		f := newGoBuildFixture(t)
		writeBuildFixture(t, filepath.Join(f.dir, "go.mod"), []byte("module example.com/widget\n\ngo 1.27\ntoolchain go1.27.1\n"), 0o644)
		out, err := f.build(t, []string{"GOTOOLCHAIN=local"})
		if err != nil || !strings.Contains(out, "GOTOOLCHAIN=go1.27.1\n") {
			t.Fatalf("build: %v:\n%s", err, out)
		}
		for line := range strings.SplitSeq(strings.TrimSuffix(string(mustRead(t, f.trace+".toolchain")), "\n"), "\n") {
			if line != "go1.27.1" {
				t.Fatalf("a go or staticcheck call ran without the go.mod pin: GOTOOLCHAIN=%q", line)
			}
		}
	})
}

// Only a clean, tagged commit installs into the bin folder. The folder is
// chosen after go fix, so a commit that fix rewrites installs privately, and
// checked again before install, so a tree that changes during the compile
// does too.
func TestGoBuildInstallFolder(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		env     func(f *goBuildFixture) []string
		edit    func(t *testing.T, f *goBuildFixture)
		release bool
	}{
		{name: "clean tagged commit", release: true},
		{name: "go fix rewrites a file", env: func(f *goBuildFixture) []string {
			return []string{"FAKE_FIX_REWRITE=" + filepath.Join(f.dir, "cmd/widget/main.go")}
		}},
		{name: "untracked file", edit: func(t *testing.T, f *goBuildFixture) {
			writeBuildFixture(t, filepath.Join(f.dir, "notes.txt"), []byte("draft\n"), 0o644)
		}},
		{name: "edit undone during the compile", edit: func(t *testing.T, f *goBuildFixture) {
			writeBuildFixture(t, filepath.Join(f.dir, "notes.txt"), []byte("draft\n"), 0o644)
		}, env: func(f *goBuildFixture) []string {
			return []string{"FAKE_BUILD_RUN=rm notes.txt"}
		}},
		{name: "edit made during the compile", env: func(f *goBuildFixture) []string {
			return []string{"FAKE_BUILD_RUN=: >late.txt"}
		}},
		{name: "new tagged commit during the compile", env: func(f *goBuildFixture) []string {
			return []string{"FAKE_BUILD_RUN=git commit -q --allow-empty -m later && git tag v1.2.4"}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newGoBuildFixture(t)
			f.release(t)
			bin, private := filepath.Join(f.gopath, "bin"), f.private(t)
			// Released utilities are in the bin folder before the build.
			for utility := range fixtureUtilities {
				writeBuildFixture(t, filepath.Join(bin, utility), []byte("release "+utility+"\n"), 0o755)
			}
			if tc.edit != nil {
				tc.edit(t, f)
			}
			var env []string
			if tc.env != nil {
				env = tc.env(f)
			}
			out, err := f.build(t, env)
			if err != nil {
				t.Fatalf("build: %v:\n%s", err, out)
			}
			want := private
			if tc.release {
				want = bin
			}
			for utility := range fixtureUtilities {
				if !strings.Contains(out, "installed: "+filepath.Join(want, utility)+"\n") {
					t.Errorf("build did not install %s into %s:\n%s", utility, want, out)
				}
				if got := string(mustRead(t, filepath.Join(want, utility))); !strings.Contains(got, "printf '"+utility+" v") {
					t.Errorf("%s in %s is not the fresh build: %q", utility, want, got)
				}
				if got := string(mustRead(t, filepath.Join(bin, utility))); !tc.release && got != "release "+utility+"\n" {
					t.Errorf("a development build changed %s in the bin folder: %q", utility, got)
				}
				if _, err := os.Stat(filepath.Join(private, utility)); tc.release && !os.IsNotExist(err) {
					t.Errorf("a release build wrote %s into the private folder: %v", utility, err)
				}
			}
			if note := "Not built from one clean, tagged commit, so the utilities in " + bin + " stay as they were."; strings.Contains(out, note) == tc.release {
				t.Errorf("the note on the bin folder is wrong:\n%s", out)
			}
			// The fake go exits on a failed hook, so a passing build ran it.
			if _, err := os.Stat(f.trace + ".ran"); slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, "FAKE_BUILD_RUN=") }) && err != nil {
				t.Errorf("the compile hook did not run: %v", err)
			}
		})
	}
}
