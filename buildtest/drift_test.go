package buildtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var driftFiles = map[string]string{
	"AGENTS.md":                       "shared\n## Project Rules\n",
	"govna/build-release.md":          "build\n## Project Practices\n",
	"govna/development-guidelines.md": "develop\n## Project Practices\n",
	"govna/ac-template.md":            "template\n",
	"build.sh":                        "#!/bin/sh\ntouch ran-build\n",
}

type driftCase struct {
	root, script, adopter string
}

func driftFixture(t *testing.T) driftCase {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "private config"))
	d := driftCase{root, filepath.Join(root, "source", "drift.sh"), filepath.Join(root, "Go project")}
	source := filepath.Dir(d.script)
	for _, dir := range []string{source, d.adopter} {
		writeBuildFixture(t, filepath.Join(dir, "go.mod"), []byte("module sample\n"), 0o644)
	}
	writeBuildFixture(t, d.script, mustRead(t, "../drift.sh"), 0o755)
	gitCommitAll(t, source)
	gitFixture(t, source, "tag", "v1.9.0")
	for name, text := range driftFiles {
		master, mode := name, os.FileMode(0o644)
		if name == "build.sh" {
			master, mode = "stacks/go/build.sh", 0o755
		}
		writeBuildFixture(t, filepath.Join(source, "canon", master), []byte(text), mode)
		writeBuildFixture(t, filepath.Join(source, name), []byte(text), mode)
		writeBuildFixture(t, filepath.Join(d.adopter, name), []byte(text), mode)
	}
	gitCommitAll(t, d.adopter)
	gitCommitAll(t, source)
	gitFixture(t, source, "tag", "-a", "v1.10.0", "-m", "release")
	writeBuildFixture(t, filepath.Join(source, "canon/AGENTS.md"), []byte("unreleased\n"), 0o644)
	gitCommitAll(t, source)
	gitFixture(t, source, "tag", "v2.0.0-rc1")
	return d
}

func (d driftCase) check(t *testing.T, want int, args ...string) string {
	t.Helper()
	out, err := run(t, d.root, "", append([]string{d.script}, args...)...)
	if code := buildExitCode(t, err); code != want || (want != 0 && strings.Contains(out, "All copies match")) {
		t.Fatalf("%q: exit %d, want %d: %s", args, code, want, out)
	}
	return out
}

func TestDriftTag(t *testing.T) {
	d := driftFixture(t)
	if out := d.check(t, 0, d.adopter); !strings.Contains(out, "gavel v1.10.0\n") {
		t.Fatal(out)
	}
	source := filepath.Dir(d.script)
	gitFixture(t, source, "tag", "-d", "v1.10.0")
	if out := d.check(t, 2, d.adopter); !strings.Contains(out, "canon/stacks/go/build.sh") {
		t.Fatal(out)
	}
	gitFixture(t, source, "tag", "-d", "v1.9.0")
	if out := d.check(t, 2, d.adopter); !strings.Contains(out, "no local gavel release tag") {
		t.Fatal(out)
	}
}

func TestDriftRepository(t *testing.T) {
	d := driftFixture(t)
	t.Setenv("CDPATH", d.root)
	t.Setenv("GIT_DIR", filepath.Join(d.adopter, ".git"))
	d.script = "source/drift.sh"
	d.check(t, 0, d.adopter)
}

func TestDriftPermissions(t *testing.T) {
	d := driftFixture(t)
	for _, name := range []string{"govna", "AGENTS.md"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(d.adopter, name)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(path, info.Mode()); err != nil {
					t.Error(err)
				}
			})
			if os.Geteuid() == 0 {
				t.Skip("root can bypass file permissions")
			}
			if out := d.check(t, 2, d.adopter); !strings.Contains(out, "Incomplete check: "+path) {
				t.Fatal(out)
			}
		})
	}
}

func TestDriftOwnership(t *testing.T) {
	d := driftFixture(t)
	for _, name := range []string{"README.md", ".gitignore", "govna/children.md", "plan.md"} {
		writeBuildFixture(t, filepath.Join(d.adopter, name), []byte("local"), 0o644)
	}
	d.check(t, 0, d.adopter)
	for name, text := range driftFiles {
		path := filepath.Join(d.adopter, name)
		try := func(body string, want int) {
			t.Helper()
			writeBuildFixture(t, path, []byte(body), 0o644)
			if out := d.check(t, want, d.adopter); want == 1 && !strings.Contains(out, path) {
				t.Fatal(out)
			}
		}
		try("different "+text, 1)
		if prefix, _, ok := strings.Cut(text, "## "); ok {
			try(text+"custom rules\n## Project Practices\n", 0)
			try(prefix, 1)
			try(strings.Replace(text, "## ", "### ", 1), 1)
			try(strings.Replace(text, "\n", "\r\n", 1), 1)
		} else {
			try(strings.TrimSuffix(text, "\n"), 1)
			try(text+"## Project Practices\n", 1)
		}
		writeBuildFixture(t, path, []byte(text), 0o644)
	}
}

func TestDriftPaths(t *testing.T) {
	d := driftFixture(t)
	other := filepath.Join(d.root, "another adopter")
	writeBuildFixture(t, filepath.Join(other, "go.mod"), nil, 0o644)
	for name, text := range driftFiles {
		writeBuildFixture(t, filepath.Join(other, name), []byte(text), 0o755)
	}
	rel := filepath.Base(other)
	d.check(t, 0, rel, d.adopter)
	if err := os.Remove(filepath.Join(other, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	writeBuildFixture(t, filepath.Join(d.adopter, "build.sh"), []byte("private-copy-content"), 0o755)
	for _, code := range []int{1, 2} {
		args := []string{rel, d.adopter}
		if code == 2 {
			args = append([]string{"absent"}, args...)
		}
		out := d.check(t, code, args...)
		if !strings.Contains(out, rel+"/AGENTS.md: missing copy") ||
			!strings.Contains(out, d.adopter+"/build.sh: content differs") ||
			strings.Contains(out, "private-copy-content") ||
			(code == 2 && !strings.Contains(out, "Incomplete check: absent")) {
			t.Fatal(out)
		}
	}
	d.check(t, 2, "")
	if err := os.Mkdir(filepath.Join(other, "AGENTS.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	d.check(t, 2, rel)
}

func listPath() string {
	return filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "gavel", "adopters.txt")
}

func (d driftCase) command(args ...string) *exec.Cmd {
	cmd := exec.Command(bash5, append([]string{d.script}, args...)...)
	cmd.Dir = d.root
	cmd.Env = append(environWithout(sandboxMarker), "NO_COLOR=1", "TERM=dumb")
	return cmd
}

func TestDriftList(t *testing.T) {
	d := driftFixture(t)
	source := filepath.Dir(d.script)
	other := filepath.Join(d.root, "-other.*")
	writeBuildFixture(t, filepath.Join(other, "go.mod"), nil, 0o644)
	for file, text := range driftFiles {
		writeBuildFixture(t, filepath.Join(other, file), []byte(text), 0o755)
	}
	writeBuildFixture(t, filepath.Join(d.root, "-other.hidden", "build.sh"), []byte("unlisted"), 0o755)
	writeBuildFixture(t, listPath(), []byte("source\n \t\nGo project\r\nGo project\n-other.*"), 0o600)
	// Invoke from outside the directory that contains the projects.
	caller := d
	caller.root = t.TempDir()
	before := pathSnapshot(t, d.root)
	out := caller.check(t, 0)
	if strings.Count(out, "Checking ") != 3 || strings.Contains(out, "hidden") || before != pathSnapshot(t, d.root) {
		t.Fatal(out)
	}
	for _, dir := range []string{source, d.adopter, other} {
		file := filepath.Join(dir, "govna/ac-template.md")
		appendFixtureLine(t, file, "changed")
		before = pathSnapshot(t, d.root)
		out := caller.check(t, 1)
		if !strings.Contains(out, filepath.Base(dir)+"/govna/ac-template.md: content differs") || before != pathSnapshot(t, d.root) {
			t.Fatal(out)
		}
		writeBuildFixture(t, file, []byte(driftFiles["govna/ac-template.md"]), 0o644)
	}
}

func TestDriftListErrors(t *testing.T) {
	d := driftFixture(t)
	for _, kind := range []string{"missing", "empty", "blank", "directory", "root only", "unreadable"} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			list := listPath()
			switch kind {
			case "missing":
			case "directory":
				if err := os.MkdirAll(list, 0o755); err != nil {
					t.Fatal(err)
				}
			case "unreadable":
				if os.Geteuid() == 0 {
					t.Skip("root can read mode 000")
				}
				writeBuildFixture(t, list, []byte("Go project"), 0o600)
			default:
				text := map[string]string{"blank": "\n \t\r\n", "root only": "source\n"}
				writeBuildFixture(t, list, []byte(text[kind]), 0o600)
			}
			snapshot := func() string {
				return pathSnapshot(t, d.root) + pathSnapshot(t, os.Getenv("XDG_CONFIG_HOME"))
			}
			before := snapshot()
			if kind == "unreadable" {
				if err := os.Chmod(list, 0); err != nil {
					t.Fatal(err)
				}
			}
			cmd := d.command()
			var diagnostic strings.Builder
			cmd.Stderr = &diagnostic
			out, err := cmd.Output()
			if buildExitCode(t, err) != 2 || !strings.Contains(diagnostic.String(), "Incomplete check: "+list) ||
				!strings.Contains(string(out), "/source\n") || strings.Contains(string(out), "All copies match") {
				t.Fatalf("%v %s %s", err, out, diagnostic.String())
			}
			if kind == "unreadable" {
				info, err := os.Stat(list)
				if err != nil || info.Mode().Perm() != 0 {
					t.Fatal("unreadable list changed")
				}
				if err := os.Chmod(list, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if before != snapshot() {
				t.Fatal("list error changed files")
			}
		})
	}
}

func TestDriftListEntries(t *testing.T) {
	d := driftFixture(t)
	appendFixtureLine(t, filepath.Join(d.adopter, "build.sh"), "changed")
	for _, name := range []string{".", "..", "source/canon", d.adopter, "missing sibling"} {
		writeBuildFixture(t, listPath(), []byte(name+"\nGo project"), 0o600)
		out := d.check(t, 2)
		if strings.Count(out, "Checking ") != 2 || !strings.Contains(out, "Go project/build.sh: content differs") {
			t.Fatal(out)
		}
		if name == "missing sibling" && !strings.Contains(out, name+": missing") {
			t.Fatal(out)
		}
	}
}

func TestDriftConfig(t *testing.T) {
	d := driftFixture(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	writeBuildFixture(t, filepath.Join(home, ".config/gavel/adopters.txt"), []byte("Go project"), 0o600)
	// An explicit path ignores even a missing or invalid list.
	d.check(t, 0, d.adopter)
	writeBuildFixture(t, listPath(), []byte("absent"), 0o600)
	d.check(t, 2)
	d.check(t, 0, d.adopter)
	for _, base := range []string{"relative", "relative/.config"} {
		writeBuildFixture(t, filepath.Join(d.root, base, "gavel/adopters.txt"), []byte("Go project"), 0o600)
	}
	rejectConfig := func() {
		t.Helper()
		var diagnostic strings.Builder
		cmd := d.command()
		cmd.Stderr = &diagnostic
		if err := cmd.Run(); buildExitCode(t, err) != 2 || !strings.Contains(diagnostic.String(), "need an absolute") {
			t.Fatalf("%v: %s", err, diagnostic.String())
		}
	}
	t.Setenv("XDG_CONFIG_HOME", "relative")
	rejectConfig()
	t.Setenv("XDG_CONFIG_HOME", "")
	d.check(t, 0)
	if err := os.Unsetenv("XDG_CONFIG_HOME"); err != nil {
		t.Fatal(err)
	}
	d.check(t, 0)
	for _, bad := range []string{"", "relative"} {
		t.Setenv("HOME", bad)
		rejectConfig()
	}
	if err := os.Unsetenv("HOME"); err != nil {
		t.Fatal(err)
	}
	rejectConfig()
}

func TestDriftPartialList(t *testing.T) {
	d := driftFixture(t)
	writeBuildFixture(t, listPath(), []byte("Go project\nsecond\n"), 0o600)
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "cat"), []byte("#!/bin/sh\necho 'Go project'\nexit 2\n"), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	out := d.check(t, 2)
	if !strings.Contains(out, "cannot read list") || !strings.Contains(out, "/Go project\n") {
		t.Fatal(out)
	}
}

func TestDriftReadOnly(t *testing.T) {
	d := driftFixture(t)
	trace := filepath.Join(t.TempDir(), "git.trace")
	t.Setenv("GIT_TRACE", trace)
	scratch := t.TempDir()
	t.Setenv("TMPDIR", scratch)
	for _, code := range []int{0, 1, 2} {
		args := []string{d.adopter}
		if code == 1 {
			appendFixtureLine(t, filepath.Join(d.adopter, "govna/ac-template.md"), "edit")
		}
		if code == 2 {
			args = append(args, "missing")
		}
		before := pathSnapshot(t, d.root)
		d.check(t, code, args...)
		assertEmptyDir(t, scratch)
		if before != pathSnapshot(t, d.root) {
			t.Fatalf("exit %d changed files or Git state", code)
		}
	}
	if calls := string(mustRead(t, trace)); !strings.Contains(calls, "cat-file") || strings.Contains(calls, "fetch") {
		t.Fatal(calls)
	}
}

func TestDriftExecute(t *testing.T) {
	d := driftFixture(t)
	path := filepath.Join(d.adopter, "build.sh")
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if out := d.check(t, 1, d.adopter); !strings.Contains(out, path+": not executable") {
		t.Fatal(out)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	d.check(t, 0, d.adopter)
}

func rustDriftFixture(t *testing.T) (driftCase, string) {
	t.Helper()
	d := driftFixture(t)
	source := filepath.Dir(d.script)
	gitFixture(t, source, "checkout", "-q", "v1.10.0")
	dir := filepath.Join(d.root, "Rust project")
	writeBuildFixture(t, filepath.Join(dir, "Cargo.toml"), nil, 0o644)
	for name, body := range driftFiles {
		if name != "AGENTS.md" && name != "govna/ac-template.md" {
			body = "Rust " + body
			writeBuildFixture(t, filepath.Join(source, "canon/stacks/rust", name), []byte(body), 0o755)
		}
		if strings.Contains(body, "## Project") {
			body += "local content\n"
		}
		writeBuildFixture(t, filepath.Join(dir, name), []byte(body), 0o755)
	}
	d.check(t, 2, dir) // Required Rust masters exist only in the working tree.
	gitCommitAll(t, source)
	gitFixture(t, source, "tag", "v1.11.0")
	appendFixtureLine(t, filepath.Join(source, "canon/stacks/rust/build.sh"), "unreleased")
	writeBuildFixture(t, listPath(), []byte("Go project\nRust project\n"), 0o600)
	return d, dir
}

func TestDriftMixedStacks(t *testing.T) {
	d, dir := rustDriftFixture(t)
	for _, args := range [][]string{nil, {d.adopter, dir}} {
		before := pathSnapshot(t, d.root)
		d.check(t, 0, args...)
		for file := range driftFiles {
			path := filepath.Join(dir, file)
			body := mustRead(t, path)
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if out := d.check(t, 1, args...); !strings.Contains(out, file+": missing copy") {
				t.Fatal(out)
			}
			writeBuildFixture(t, path, append([]byte("changed"), body...), 0o755)
			d.check(t, 1, args...)
			writeBuildFixture(t, path, body, 0o755)
		}
		script := filepath.Join(dir, "build.sh")
		if err := os.Chmod(script, 0o644); err != nil {
			t.Fatal(err)
		}
		d.check(t, 1, args...)
		if err := os.Chmod(script, 0o755); err != nil {
			t.Fatal(err)
		}
		if before != pathSnapshot(t, d.root) {
			t.Fatal("mixed check changed files")
		}
	}
}

func TestDriftAmbiguousStack(t *testing.T) {
	d, dir := rustDriftFixture(t)
	if err := os.Remove(filepath.Join(dir, "Cargo.toml")); err != nil {
		t.Fatal(err)
	}
	writeBuildFixture(t, filepath.Join(d.adopter, "Cargo.toml"), nil, 0o644)
	d.check(t, 0)
	for _, project := range []string{dir, d.adopter} {
		appendFixtureLine(t, filepath.Join(project, "build.sh"), "unknown")
	}
	source := filepath.Dir(d.script)
	appendFixtureLine(t, filepath.Join(source, "AGENTS.md"), "ignored")
	appendFixtureLine(t, filepath.Join(source, "govna/ac-template.md"), "drift")
	out := d.check(t, 2, dir, d.adopter, source)
	if strings.Count(out, "cannot identify") != 2 || !strings.Contains(out, "content differs") {
		t.Fatal(out)
	}
}

func TestDriftBeforeRust(t *testing.T) {
	d := driftFixture(t)
	writeBuildFixture(t, filepath.Join(d.adopter, "Cargo.toml"), nil, 0o644)
	if out := d.check(t, 0, d.adopter); strings.Contains(out, "fatal:") {
		t.Fatal(out)
	}
	appendFixtureLine(t, filepath.Join(d.adopter, "build.sh"), "unknown")
	d.check(t, 2, d.adopter)
}

func TestDriftHelp(t *testing.T) {
	d := driftFixture(t)
	_, rest, ok := strings.Cut(string(mustRead(t, "../README.md")), "### Usage\n\n```text\n")
	want, _, end := strings.Cut(rest, "```")
	for _, flag := range []string{"-h", "-?", "--help"} {
		out, err := d.command(flag).Output()
		if !ok || !end || err != nil || string(out) != want {
			t.Fatalf("%s: %v %q", flag, err, out)
		}
	}
	d.check(t, 2, "-v")
	d.check(t, 2, "--version")
}

func TestDriftFailures(t *testing.T) {
	d := driftFixture(t)
	for _, op := range []string{"tag", "rev-parse", "cat-file"} {
		t.Run(op, func(t *testing.T) {
			dir := t.TempDir()
			git, err := exec.LookPath("git")
			if err != nil {
				t.Fatal(err)
			}
			stub := `#!/bin/sh
if [ "$3" = "$FAIL_OP" ]; then echo "forced-$3" >&2; exit 2; fi
exec "$REAL_GIT" "$@"
`
			t.Setenv("FAIL_OP", op)
			writeBuildFixture(t, filepath.Join(dir, "git"), []byte(stub), 0o755)
			t.Setenv("REAL_GIT", git)
			t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
			if out := d.check(t, 2, d.adopter); !strings.Contains(out, "forced-"+op) {
				t.Fatal(out)
			}
		})
	}
	for _, tool := range []string{"grep", "cmp", "sed", "mktemp"} {
		t.Run(tool, func(t *testing.T) {
			dir := t.TempDir()
			writeBuildFixture(t, filepath.Join(dir, tool), []byte("#!/bin/sh\nexit 2\n"), 0o755)
			t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
			d.check(t, 2, d.adopter)
		})
	}
	t.Run("Bash3", func(t *testing.T) {
		if runtime.GOOS != "darwin" {
			t.Skip("uses the macOS system Bash")
		}
		out, err := exec.Command("/bin/bash", d.script, d.adopter).CombinedOutput()
		if buildExitCode(t, err) != 2 || string(out) != "drift.sh requires Bash 5 or later\n" {
			t.Fatalf("system Bash: %v %s", err, out)
		}
	})
}
