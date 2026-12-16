package buildtest

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func gavelCommand(t *testing.T, dir, bin string, want int, args ...string) string {
	t.Helper()
	cmd := command(t, bin, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want {
		t.Fatalf("%s %v: %v: %s", bin, args, err, out)
	}
	return string(out)
}

func TestGavelInstall(t *testing.T) {
	t.Parallel()
	const module = "github.com/queone/gavel"
	dir := t.TempDir()
	version := shippingVersion(t)
	for _, root := range []string{"canon", "internal/gavel", "internal/build", "cmd/gavel", "go.mod", "build.sh", "AGENTS.md"} {
		err := filepath.WalkDir("../"+root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			data := mustRead(t, path)
			if path == "../cmd/gavel/main.go" || path == "../cmd/gavel/README.md" {
				data = regexp.MustCompile("[0-9]+[.][0-9]+[.][0-9]+").ReplaceAll(data, []byte("0.0.1"))
			}
			writeBuildFixture(t, filepath.Join(dir, strings.TrimPrefix(path, "../")), data, 0644)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog+"| 0.0.1 | earlier |\n"), 0644)
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(goPrepPlanHead+"- IE3: Keep this idea.\n"), 0644)
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac29-fixture.md"), []byte("fixture\n"), 0644)
	gitCommitAll(t, dir)
	if out, err := run(t, dir, "", "./build.sh", "prep", version, "AC29 install fixture"); err != nil {
		t.Fatalf("prep: %v: %s", err, out)
	}
	proxy := t.TempDir()
	base := filepath.Join(proxy, module, "@v", version)
	writeBuildFixture(t, filepath.Join(filepath.Dir(base), "list"), []byte(version+"\n"), 0644)
	writeBuildFixture(t, base+".info", fmt.Appendf(nil, `{"Version":%q,"Time":"2026-01-01T00:00:00Z"}`, version), 0644)
	writeBuildFixture(t, base+".mod", mustRead(t, filepath.Join(dir, "go.mod")), 0644)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name := range strings.SplitSeq(string(gitFixtureOutput(t, dir, "ls-files", "-z")), "\x00") {
		if name == "" || strings.HasPrefix(name, "gavel/") {
			continue
		}
		f, err := z.Create(module + "@" + version + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(mustRead(t, filepath.Join(dir, name))); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	writeBuildFixture(t, base+".zip", buf.Bytes(), 0644)
	bin := t.TempDir()
	setVar(t, "GOFLAGS", "-modcacherw")
	setVar(t, "GOBIN", bin)
	setVar(t, "GOMODCACHE", t.TempDir())
	setVar(t, "GOPROXY", "file://"+proxy)
	setVar(t, "GOSUMDB", "off")
	setVar(t, "GOWORK", "off")
	setVar(t, "GOTOOLCHAIN", "local")
	dst := t.TempDir()
	gavelCommand(t, dst, "go", 0, "install", module+"/cmd/gavel@"+version)
	setVar(t, "GOPROXY", "off")
	exe := filepath.Join(bin, "gavel")
	for _, flag := range []string{"-v", "--version", "version"} {
		if got := gavelCommand(t, dst, exe, 0, flag); got != "gavel "+version+"\n" {
			t.Fatal(got)
		}
	}
	help := gavelCommand(t, dst, exe, 0)
	for _, arg := range []string{"help", "--help", "-h", "-?"} {
		if got := gavelCommand(t, dst, exe, 0, arg); got != help || strings.Contains(got, "\033") {
			t.Fatalf("%s: %q", arg, got)
		}
	}
	for _, name := range []string{"init", "drift", "update", "version"} {
		if !strings.Contains(help, name) {
			t.Fatal(help)
		}
	}
	if !bytes.Contains(mustRead(t, filepath.Join(dir, "cmd/gavel/README.md")), []byte(help)) {
		t.Fatal("stale help")
	}
	gavelCommand(t, dst, exe, 2, "init", "go")
	altered := filepath.Join(dir, "canon/gavel/ac-template.md")
	appendFixtureLine(t, altered, "unreleased")
	changed := filepath.Join(bin, "changed")
	gavelCommand(t, dir, "go", 0, "build", "-o", changed, "./cmd/gavel")
	gitFixture(t, dst, "init", "-q")
	// gavel init needs the manifest that names the stack.
	writeBuildFixture(t, filepath.Join(dst, "go.mod"), []byte("module example.com/widget\n"), 0o644)
	gavelCommand(t, dst, changed, 2, "init", "go")
	gavelCommand(t, dst, exe, 0, "init", "go")
	gavelCommand(t, dst, changed, 2, "update")
	if !bytes.Contains(mustRead(t, filepath.Join(dst, "AGENTS.md")), []byte(version+" owns")) {
		t.Fatal("identity")
	}
	gavelCommand(t, dst, exe, 0, "drift")
	gavelCommand(t, dst, exe, 0, "update")
	gavelCommand(t, dst, exe, 2, "init", "go")
	rust := t.TempDir()
	gitFixture(t, rust, "init", "-q")
	writeBuildFixture(t, filepath.Join(rust, "Cargo.toml"), []byte("[package]\nname = \"widget\"\n"), 0o644)
	gavelCommand(t, rust, exe, 0, "init", "rust")
	gavelCommand(t, rust, exe, 0, "drift")
	gavelCommand(t, rust, exe, 0, "update")
	swift := t.TempDir()
	gitFixture(t, swift, "init", "-q")
	writeBuildFixture(t, filepath.Join(swift, "Package.swift"), []byte("// swift-tools-version:5.9\n"), 0o644)
	gavelCommand(t, swift, exe, 0, "init", "swift")
	gavelCommand(t, swift, exe, 0, "drift")
	gavelCommand(t, swift, exe, 0, "update")
	gavelCommand(t, swift, exe, 2, "init", "swift")
	for stack, project := range map[string]string{"go": dst, "rust": rust, "swift": swift} {
		if _, err := os.Lstat(filepath.Join(project, "govna")); !os.IsNotExist(err) {
			t.Fatal(stack, "legacy folder")
		}
		if !bytes.Equal(mustRead(t, filepath.Join(project, ".gitignore")), mustRead(t, canonPath("stacks/"+stack+"/.gitignore"))) {
			t.Fatal(stack, "starter")
		}
	}
	gavelCommand(t, filepath.Join(dst, "gavel"), exe, 2, "init", "go")
}

func TestDriftScriptRetired(t *testing.T) {
	t.Parallel()
	legacy := "drift" + ".sh"
	if _, err := os.Stat("../" + legacy); !os.IsNotExist(err) {
		t.Fatal(legacy)
	}
	for _, name := range []string{"README.md", "arch.md", "plan.md", "AGENTS.md", "buildtest/harness_test.go", "canon/AGENTS.md", "canon/gavel/children.md"} {
		if bytes.Contains(mustRead(t, "../"+name), []byte(legacy)) {
			t.Fatal(name)
		}
	}
}

func TestUpdateRules(t *testing.T) {
	t.Parallel()
	text := func(path string) string { return strings.Join(strings.Fields(string(mustRead(t, "../"+path))), " ") }
	agreement := text("AGENTS.md")
	if !strings.Contains(agreement, "- Never name an adopter in a tracked file.") {
		t.Error("missing adopter privacy rule")
	}
	if strings.Contains(agreement, "After a canon release, run `gavel drift --all`") {
		t.Error("AGENTS.md still requires a post-release drift check")
	}
	readme := text("README.md")
	for _, want := range []string{
		"The Director runs `gavel drift --all` from the gavel root whenever they choose.",
		"The Director runs `gavel update` from each drifted adopter.",
		"Take each update through the adopter's own approval stops and release.",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md missing %s", want)
		}
	}
	for _, path := range []string{"README.md", "arch.md"} {
		doc := text(path)
		for _, flag := range []string{"--all", "-a"} {
			if strings.Contains(doc, "gavel update "+flag) {
				t.Errorf("stale %s", path)
			}
		}
	}
	if _, idea, ok := strings.Cut(text("plan.md"), "- IE8:"); ok {
		idea, _, _ = strings.Cut(idea, "- IE")
		if strings.Contains(idea, "next approved change plan") {
			t.Fatal("stale update instruction")
		}
	}
}
