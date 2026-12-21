package gavel

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// gavelCommand runs bin in dir with env and requires the exit status want.
func gavelCommand(t *testing.T, env []string, dir, bin string, want int, args ...string) string {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir, cmd.Env = dir, env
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
		err := filepath.WalkDir("../../"+root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			data := mustRead(t, path)
			if path == "../../cmd/gavel/main.go" || path == "../../cmd/gavel/README.md" {
				data = regexp.MustCompile("[0-9]+[.][0-9]+[.][0-9]+").ReplaceAll(data, []byte("0.0.1"))
			}
			writeBuildFixture(t, filepath.Join(dir, strings.TrimPrefix(path, "../../")), data, 0644)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	const changelog = "# Changelog\n\n| Version | Summary |\n|---------|---------|\n| Unreleased | |\n| 0.0.1 | earlier |\n"
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(changelog), 0644)
	writeBuildFixture(t, filepath.Join(dir, "plan.md"),
		[]byte("# Plan\n\n## Ideas To Explore\n\nHighest IE number used: 3\n\n### Deferred\n\n### Open\n\n- IE3: Keep this idea.\n"), 0644)
	writeBuildFixture(t, filepath.Join(dir, "gavel/ac29-fixture.md"), []byte("fixture\n"), 0644)
	// Prep refuses a launcher pin that the last commit's index holds without
	// a tag. A pin at the shipping version is the next release, so the
	// baseline commit's index stops before that version, as it does before
	// Package. An older pin gets its tag on the baseline commit, whose
	// internal/build it describes.
	index := filepath.Join(dir, "internal/gavel/releases/index.json")
	full := mustRead(t, index)
	var releases map[string]json.RawMessage
	if err := json.Unmarshal(full, &releases); err != nil {
		t.Fatal(err)
	}
	delete(releases, version)
	earlier, err := json.Marshal(releases)
	if err != nil {
		t.Fatal(err)
	}
	writeBuildFixture(t, index, earlier, 0644)
	gitCommitAll(t, dir)
	writeBuildFixture(t, index, full, 0644)
	pin := regexp.MustCompile(`(?m)^_build_pin=(v[0-9.]+)$`).FindSubmatch(mustRead(t, filepath.Join(dir, "canon/build.sh")))
	if pin == nil {
		t.Fatal("canon/build.sh has no _build_pin line")
	}
	if string(pin[1]) != version {
		gitFixture(t, dir, "tag", string(pin[1]))
	}
	// The fixture's own gavel, as its build.sh would launch it, preps the
	// shipping version into programVersion and the usage line.
	prepEnv := fixtureEnv("NO_COLOR=1", "GOFLAGS=-modcacherw", "GOWORK=off", "GOTOOLCHAIN=local")
	pre := filepath.Join(t.TempDir(), "gavel")
	gavelCommand(t, prepEnv, dir, "go", 0, "build", "-o", pre, "./cmd/gavel")
	gavelCommand(t, prepEnv, dir, pre, 0, "build", "worktree", "prep", version, "AC29 install fixture")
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
	env := fixtureEnv("GOFLAGS=-modcacherw", "GOBIN="+bin, "GOMODCACHE="+t.TempDir(), "GOPROXY=file://"+proxy,
		"GOSUMDB=off", "GOWORK=off", "GOTOOLCHAIN=local")
	dst := t.TempDir()
	gavelCommand(t, env, dst, "go", 0, "install", module+"/cmd/gavel@"+version)
	env = append(env, "GOPROXY=off")
	exe := filepath.Join(bin, "gavel")
	for _, flag := range []string{"-v", "--version", "version"} {
		if got := gavelCommand(t, env, dst, exe, 0, flag); got != "gavel "+version+"\n" {
			t.Fatal(got)
		}
	}
	help := gavelCommand(t, env, dst, exe, 0)
	for _, arg := range []string{"help", "--help", "-h", "-?"} {
		if got := gavelCommand(t, env, dst, exe, 0, arg); got != help || strings.Contains(got, "\033") {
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
	gavelCommand(t, env, dst, exe, 2, "init", "go")
	altered := filepath.Join(dir, "canon/gavel/ac-template.md")
	appendFixtureLine(t, altered, "unreleased")
	changed := filepath.Join(bin, "changed")
	gavelCommand(t, env, dir, "go", 0, "build", "-o", changed, "./cmd/gavel")
	gitFixture(t, dst, "init", "-q")
	// gavel init needs the manifest that names the stack.
	writeBuildFixture(t, filepath.Join(dst, "go.mod"), []byte("module example.com/widget\n"), 0o644)
	gavelCommand(t, env, dst, changed, 2, "init", "go")
	gavelCommand(t, env, dst, exe, 0, "init", "go")
	gavelCommand(t, env, dst, changed, 2, "update")
	if !bytes.Contains(mustRead(t, filepath.Join(dst, "AGENTS.md")), []byte(version+" owns")) {
		t.Fatal("identity")
	}
	gavelCommand(t, env, dst, exe, 0, "drift")
	gavelCommand(t, env, dst, exe, 0, "update")
	gavelCommand(t, env, dst, exe, 2, "init", "go")
	rust := t.TempDir()
	gitFixture(t, rust, "init", "-q")
	writeBuildFixture(t, filepath.Join(rust, "Cargo.toml"), []byte("[package]\nname = \"widget\"\n"), 0o644)
	gavelCommand(t, env, rust, exe, 0, "init", "rust")
	gavelCommand(t, env, rust, exe, 0, "drift")
	gavelCommand(t, env, rust, exe, 0, "update")
	swift := t.TempDir()
	gitFixture(t, swift, "init", "-q")
	writeBuildFixture(t, filepath.Join(swift, "Package.swift"), []byte("// swift-tools-version:5.9\n"), 0o644)
	gavelCommand(t, env, swift, exe, 0, "init", "swift")
	gavelCommand(t, env, swift, exe, 0, "drift")
	gavelCommand(t, env, swift, exe, 0, "update")
	gavelCommand(t, env, swift, exe, 2, "init", "swift")
	for stack, project := range map[string]string{"go": dst, "rust": rust, "swift": swift} {
		if _, err := os.Lstat(filepath.Join(project, "govna")); !os.IsNotExist(err) {
			t.Fatal(stack, "legacy folder")
		}
		if !bytes.Equal(mustRead(t, filepath.Join(project, ".gitignore")), mustRead(t, canonPath("stacks/"+stack+"/.gitignore"))) {
			t.Fatal(stack, "starter")
		}
	}
	gavelCommand(t, env, filepath.Join(dst, "gavel"), exe, 2, "init", "go")
}

func TestDriftScriptRetired(t *testing.T) {
	t.Parallel()
	legacy := "drift" + ".sh"
	if _, err := os.Stat("../../" + legacy); !os.IsNotExist(err) {
		t.Fatal(legacy)
	}
	for _, name := range []string{"README.md", "arch.md", "plan.md", "AGENTS.md", "internal/buildtest/harness_test.go", "canon/AGENTS.md", "canon/gavel/children.md"} {
		if bytes.Contains(mustRead(t, "../../"+name), []byte(legacy)) {
			t.Fatal(name)
		}
	}
}

func TestUpdateRules(t *testing.T) {
	t.Parallel()
	text := func(path string) string { return strings.Join(strings.Fields(string(mustRead(t, "../../"+path))), " ") }
	agreement := text("AGENTS.md")
	if !strings.Contains(agreement, "- Never name an adopter in a tracked file.") {
		t.Error("missing adopter privacy rule")
	}
	if strings.Contains(agreement, "After a canon release, run `gavel drift --all`") {
		t.Error("AGENTS.md still requires a post-release drift check")
	}
	readme := text("README.md")
	for _, want := range []string{
		"ask the agent to \"run gavel update\". A rule in the agreement, under `## Approvals And Git`, makes that request the approval",
		"A new DOC project has no manifest, so start it with `gavel init doc`.",
		"update prints `PATH: finish by hand:`",
		"In each drifted adopter, the Director asks the agent to \"run gavel update\".",
		"The release of each update still waits for the Director.",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md missing %s", want)
		}
	}
	// No code reads the private list.
	for _, root := range []string{"../../internal", "../../cmd"} {
		must(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() && !strings.HasSuffix(path, "_test.go") && bytes.Contains(mustRead(t, path), []byte("adopters")) {
				t.Errorf("%s names the adopter list", path)
			}
			return err
		}))
	}
	// The private list and the trim request left the docs.
	for _, path := range []string{"README.md", "arch.md"} {
		doc := text(path)
		if !strings.Contains(doc, "finish by hand") {
			t.Errorf("%s does not name the printed steps", path)
		}
		for _, old := range []string{"gavel update --all", "gavel update -a", "drift --all", "adopters.txt", "Trimming an older"} {
			if strings.Contains(doc, old) {
				t.Errorf("stale %q in %s", old, path)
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
