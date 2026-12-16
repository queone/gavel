package buildtest

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestPrepRefusesChildOverride checks that prep refuses a go.mod replace that
// resolves to a declared child, and a declared child whose folder is missing,
// since a missing folder hides the override.
func TestPrepRefusesChildOverride(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"present": "prep: go.mod replace ../child builds against declared child ../child; remove the override",
		"missing": "prep: child ../child is missing; clone the child repository at ../child, or remove its line from gavel/children.txt",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := writeGoPrepBookkeepingFixture(t)
			if name == "present" {
				writeBuildFixture(t, filepath.Join(filepath.Dir(dir), "child", "go.mod"), []byte("module example.com/child\n"), 0o644)
			}
			writeBuildFixture(t, filepath.Join(dir, "gavel", "children.txt"), []byte("gavel-children-v1\n../child\n"), 0o644)
			appendFixtureLine(t, filepath.Join(dir, "go.mod"), "replace example.com/child => ../child")
			if out, err := run(t, dir, "", "./build.sh", "prep", "--dry-run", "v1.0.1", "AC29 Ship it"); err == nil || !strings.Contains(out, want) {
				t.Fatalf("prep took the override: %v:\n%s", err, out)
			}
		})
	}
}

// TestParentBuildRunsChildFirst runs a parent's full build with one child in
// gavel/children.txt: the child builds before the parent's own steps, and a
// child whose build.sh differs from the parent's stops the parent's build
// before any child or parent step. A child test that is neither parallel nor
// marked serial fails the child's build, and so the parent's.
func TestParentBuildRunsChildFirst(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"matching", "mismatched", "unconverted"} {
		mismatch := mode == "mismatched"
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			parent, child := filepath.Join(base, "parent"), filepath.Join(base, "child")
			// Each repo pins its own Go version, so the pin lines show which repo ran.
			for dir, goVersion := range map[string]string{parent: "1.27.0", child: "1.26.0"} {
				writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
				writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module example.com/widget\n\ngo "+goVersion+"\n"), 0o644)
				writeBuildFixture(t, filepath.Join(dir, "cmd/widget/main.go"), []byte("package main\n\nconst programVersion = \"1.2.3\"\n\nfunc main() {}\n"), 0o644)
				writeBuildFixture(t, filepath.Join(dir, "internal/domain/domain.go"), []byte("package domain\n"), 0o644)
			}
			if mismatch {
				appendFixtureLine(t, filepath.Join(child, "build.sh"), "# local edit")
			}
			if mode == "unconverted" {
				writeBuildFixture(t, filepath.Join(child, "internal/domain/domain_test.go"), []byte("package domain\n\nimport \"testing\"\n\nfunc TestShape(t *testing.T) {}\n"), 0o644)
			}
			writeBuildFixture(t, filepath.Join(parent, "gavel", "children.txt"), []byte("gavel-children-v1\n../child\n"), 0o644)
			gopath, tmpRoot, trace := filepath.Join(base, "gopath"), filepath.Join(base, "tmp"), filepath.Join(base, "go.trace")
			// The fake go test reports TestShape as run, without a pause.
			events := filepath.Join(base, "test.json")
			writeBuildFixture(t, events, []byte(`{"Action":"run","Package":"example.com/widget/internal/domain","Test":"TestShape"}`+"\n"+
				`{"Action":"pass","Package":"example.com/widget/internal/domain","Test":"TestShape"}`+"\n"), 0o644)
			for _, dir := range []string{filepath.Join(gopath, "bin"), tmpRoot} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(bash5, "./build.sh")
			cmd.Dir = parent
			cmd.Env = append(environWithout(t, sandboxMarker, "GOCACHE", "STATICCHECK_CACHE", "GOBIN", "GOFLAGS"), "NO_COLOR=1", "TERM=dumb", "GAVEL_FORCE_TTY=0",
				"FAKE_GOPATH="+gopath, "FAKE_TRACE="+trace, "TMPDIR="+tmpRoot+"/",
				"PATH="+fakeBinDir(t, map[string]string{"go": fakeGoScript})+":"+getVar(t, "PATH"))
			if mode == "unconverted" {
				packages := filepath.Join(base, "packages.json")
				data, err := json.Marshal(map[string]any{
					"ImportPath":  "example.com/widget/internal/domain",
					"Dir":         filepath.Join(child, "internal", "domain"),
					"TestGoFiles": []string{"domain_test.go"},
				})
				if err != nil {
					t.Fatal(err)
				}
				writeBuildFixture(t, packages, data, 0o644)
				cmd.Env = append(cmd.Env, "FAKE_TEST_JSON="+events, "FAKE_TEST_PACKAGES="+packages)
			}
			raw, err := cmd.CombinedOutput()
			out := string(raw)
			tidies := 0
			if data, readErr := os.ReadFile(trace); readErr == nil {
				tidies = strings.Count(string(data), "mod tidy\n")
			}
			if mismatch {
				if err == nil || !strings.Contains(out, "build: child ../child: build.sh differs from this repository's copy") || tidies != 0 {
					t.Fatalf("mismatched child: err=%v tidies=%d:\n%s", err, tidies, out)
				}
				return
			}
			if mode == "unconverted" {
				if err == nil || !strings.Contains(out, "internal/domain/domain_test.go:5: TestShape does not call t.Parallel()") ||
					!strings.Contains(out, "build: child ../child: build failed") || tidies != 1 {
					t.Fatalf("unconverted child test: err=%v tidies=%d:\n%s", err, tidies, out)
				}
				return
			}
			if err != nil {
				t.Fatalf("parent build with a child: %v:\n%s", err, out)
			}
			header, childPin, parentPin := strings.Index(out, "==> Build child repository ../child"), strings.Index(out, "GOTOOLCHAIN=go1.26.0\n"), strings.Index(out, "GOTOOLCHAIN=go1.27.0\n")
			if header < 0 || childPin < header || parentPin < childPin || strings.Count(out, "GOTOOLCHAIN=go1.2") != 2 || tidies != 2 {
				t.Fatalf("the child build did not run once before the parent's steps (tidies=%d):\n%s", tidies, out)
			}
		})
	}
}
