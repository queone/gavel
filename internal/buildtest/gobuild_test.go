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
	scanAt, planAt := strings.Index(out, "==> Check markdown for bare AC, AT, and IE identifiers"), strings.Index(out, "==> Check plan.md line width and layout")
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
