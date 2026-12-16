package gavel

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The helpers of the canon, docs and migration tests, which run no build.sh.

// canonPath returns the path of a canon/ file from its canon-relative path.
// go test runs in the package folder, so canon/ is two levels up.
func canonPath(rel string) string {
	return filepath.Join("../..", "canon", filepath.FromSlash(rel))
}

func writeBuildFixture(t *testing.T, path string, content []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, mode); err != nil {
		t.Fatal(err)
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func appendFixtureLine(t *testing.T, path, line string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.WriteString(line + "\n"); err != nil {
		t.Fatal(err)
	}
}

// fixtureEnv is this process's environment without the Git variables that
// point Git at another repository, with extra set after it.
func fixtureEnv(extra ...string) []string {
	env := slices.DeleteFunc(os.Environ(), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains([]string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE"}, key)
	})
	return append(env, extra...)
}

func gitFixture(t *testing.T, dir string, args ...string) {
	t.Helper()
	// Keep fixture setup from leaving background writes in object-store snapshots.
	cmd := exec.Command("git", append([]string{"-c", "maintenance.auto=false", "-c", "gc.auto=0", "-C", dir}, args...)...)
	cmd.Env = fixtureEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func gitFixtureOutput(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = fixtureEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return out
}

// gitCommitAll makes dir a Git repo with one commit of every file in it.
func gitCommitAll(t *testing.T, dir string) {
	t.Helper()
	gitFixture(t, dir, "init", "-q")
	gitFixture(t, dir, "config", "user.name", "Fixture")
	gitFixture(t, dir, "config", "user.email", "fixture@example.com")
	gitFixture(t, dir, "add", ".")
	gitFixture(t, dir, "commit", "-qm", "baseline")
}

func gitState(t *testing.T, dir string) string {
	t.Helper()
	status := gitFixtureOutput(t, dir, "status", "--porcelain")
	head := gitFixtureOutput(t, dir, "rev-parse", "HEAD")
	tags := gitFixtureOutput(t, dir, "tag", "--list")
	return string(status) + string(head) + string(tags)
}

// markdownBuild commits dir and runs gavel build --markdown there with a
// gavel built from this checkout, pinned to its own version as build.sh
// would pin it. It fails unless the scan and the plan check pass and the
// build leaves the tree as it was.
func markdownBuild(t *testing.T, dir string) {
	t.Helper()
	version := regexp.MustCompile(`(?m)^const programVersion = "([0-9.]+)"$`).FindSubmatch(mustRead(t, "../../cmd/gavel/main.go"))
	if version == nil {
		t.Fatal("cmd/gavel/main.go declares no programVersion")
	}
	bin := filepath.Join(t.TempDir(), "gavel")
	env := fixtureEnv("NO_COLOR=1", "GOWORK=off", "GOTOOLCHAIN=local")
	// The checkout's own go.mod picks the toolchain; no inherited workspace or
	// toolchain setting reaches the compile.
	compile := exec.Command("go", "build", "-o", bin, "../../cmd/gavel")
	compile.Env = slices.DeleteFunc(fixtureEnv("GOWORK=off"), func(entry string) bool { return strings.HasPrefix(entry, "GOTOOLCHAIN=") })
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("build gavel: %v: %s", err, out)
	}
	gitCommitAll(t, dir)
	// The fixture's own gavel comes first on PATH, so the drift notice never
	// runs the host's gavel.
	cmd := exec.Command(bin, "build", "v"+string(version[1]), "--markdown")
	cmd.Dir, cmd.Env = dir, append(env, "PATH="+filepath.Dir(bin)+string(filepath.ListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil || strings.Contains(string(out), "finds drift") || !strings.Contains(string(out), "No bare AC, AT, or IE identifiers found.") ||
		!strings.Contains(string(out), "plan.md lines fit and its IE items sit under ### Deferred or ### Open.") {
		t.Fatalf("migrated project's Markdown build: %v:\n%s", err, out)
	}
	if status := gitFixtureOutput(t, dir, "status", "--porcelain", "--untracked-files=all", "--ignored"); len(status) != 0 {
		t.Fatalf("the build left files: %s", status)
	}
}
