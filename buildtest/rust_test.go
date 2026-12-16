package buildtest

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const crateManifest = `[package]
name = "sample"
version = "0.1.0"
edition = "2021"
repository = "https://example.com/sample"
`

const binManifest = `
[[bin]]
name = "sample"
path = "src/main.rs"
`

const rustMain = `const PROGRAM_VERSION: &str = "1.2.3";

fn main() {
    println!("sample v{PROGRAM_VERSION}");
}
`

// fakeCargo traces each Cargo step. Check and Clippy write Cargo.lock unless
// NO_LOCK is set. Its sample binary answers --version and prints a help that
// meets the help rules; install copies it to --root/bin.
const fakeCargo = `#!/usr/bin/env bash
set -eu
# The help check reads the root package's repository; the traces leave it out.
if [[ $1 == metadata ]]; then
  printf '{"packages":[{"manifest_path":"%s/Cargo.toml","repository":"https://example.com/sample"}]}\n' "$(pwd -P)"
  exit 0
fi
echo "$1" >> "$TRACE"
if [[ ($1 == check || $1 == clippy) && -z ${NO_LOCK:-} ]]; then
  grep '^version =' Cargo.toml > Cargo.lock
fi
if [[ $1 == "$FAIL_PHASE" ]]; then exit 3; fi
if [[ $1 == build && -f src/main.rs ]]; then
  mkdir -p "$CARGO_TARGET_DIR/release"
  cat > "$CARGO_TARGET_DIR/release/sample" <<EOF
#!/bin/sh
if [ "\$1" = --version ]; then echo "sample v$PROBE_VERSION"; exit 0; fi
printf 'sample v$PROBE_VERSION\nSample utility\nexample.com/sample\n\nUsage\n  sample [options]\n\nOptions\n  -h, -?, --help  show this help\n'
EOF
  if [[ -n ${VERSION_FIXTURE:-} ]]; then cp "$VERSION_FIXTURE" "$CARGO_TARGET_DIR/release/sample"; fi
  chmod +x "$CARGO_TARGET_DIR/release/sample"
fi
if [[ $1 == install ]]; then
  root='' bin='' prev=''
  for arg in "$@"; do
    if [[ $prev == --root ]]; then root=$arg; fi
    if [[ $prev == --bin ]]; then bin=$arg; fi
    prev=$arg
  done
  mkdir -p "$root/bin"
  cp "$CARGO_TARGET_DIR/release/$bin" "$root/bin/$bin"
fi
`

// rustMaster returns the Rust build.sh master with its launcher pinned to the
// gavel that TestMain builds.
func rustMaster(t *testing.T) []byte {
	t.Helper()
	return pinForTest(t, mustRead(t, canonPath("stacks/rust/build.sh")))
}

func rustFixture(t *testing.T, kind string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "rust project")
	setVar(t, "CARGO_HOME", t.TempDir())
	setVar(t, "CARGO_NET_OFFLINE", "true")
	setVar(t, "TRACE", filepath.Join(t.TempDir(), "trace"))
	setVar(t, "FAIL_PHASE", "")
	setVar(t, "PROBE_VERSION", "1.2.3")
	writeBuildFixture(t, getVar(t, "TRACE"), nil, 0o600)
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), rustMaster(t), 0o755)
	writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(emptyChangelog), 0o644)
	writeBuildFixture(t, filepath.Join(dir, "plan.md"), []byte(planHead(1)+"- IE1: Keep this.\n"), 0o644)
	manifest := crateManifest
	if kind == "bin" || kind == "mixed" {
		manifest += binManifest
		writeBuildFixture(t, filepath.Join(dir, "src/main.rs"), []byte(rustMain), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "tests/sample_cli.rs"), []byte("#[test]\nfn smoke() {}\n"), 0o644)
	}
	if kind == "lib" || kind == "mixed" {
		writeBuildFixture(t, filepath.Join(dir, "src/lib.rs"), []byte("pub fn sample() {}\n"), 0o644)
	}
	writeBuildFixture(t, filepath.Join(dir, "Cargo.toml"), []byte(manifest), 0o644)
	gitCommitAll(t, dir)
	return dir
}

func fakeRust(t *testing.T, kind string) string {
	t.Helper()
	dir := rustFixture(t, kind)
	setVar(t, "PATH", fakeBinDir(t, map[string]string{"cargo": fakeCargo})+":"+getVar(t, "PATH"))
	return dir
}

func rustRun(t *testing.T, dir string, pass bool, args ...string) string {
	t.Helper()
	out, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...)
	if (err == nil) != pass {
		t.Fatalf("build.sh %q: %v\n%s", args, err, out)
	}
	return out
}

func cargoTrace(t *testing.T) string {
	t.Helper()
	return string(mustRead(t, getVar(t, "TRACE")))
}

// TestRustBuild is the one end-to-end Rust build: the launcher starts gavel,
// which runs Cargo and installs an untagged build into the private folder.
// The Rust build's own cases are unit tests in internal/build.
func TestRustBuild(t *testing.T) {
	t.Parallel()
	master := string(mustRead(t, canonPath("stacks/rust/build.sh")))
	info, err := os.Stat(canonPath("stacks/rust/build.sh"))
	if err != nil || info.Mode()&0o111 == 0 || strings.Contains(master, "{{") || strings.Contains(master, "\nsource ") {
		t.Fatal("expected standalone executable")
	}
	dir := fakeRust(t, "bin")
	out := rustRun(t, dir, true)
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(root))
	installed := filepath.Join(getVar(t, "XDG_CACHE_HOME"), "gavel", "dev", "rust project-"+hex.EncodeToString(sum[:])[:12], "bin", "sample")
	if _, err := os.Stat(installed); err != nil || cargoTrace(t) != "fmt\nclippy\ntest\nbuild\ninstall\n" || !strings.Contains(out, installed) {
		t.Fatalf("trace %q, installed %v:\n%s", cargoTrace(t), err, out)
	}
	assertEmptyDir(t, getVar(t, "CARGO_HOME"))
	writeBuildFixture(t, filepath.Join(dir, "Package.swift"), []byte("// swift\n"), 0o644)
	if out := rustRun(t, dir, false); !strings.Contains(out, "found Cargo.toml and Package.swift") {
		t.Fatal(out)
	}
}

func TestRustMessages(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "lib")
	before := pathSnapshot(t, dir)
	checkInvalidMessages(t, dir, "v1.0.0")
	for _, tag := range []string{"v1.02.3", "v01.0.0", "v1.2.3\n", "1.2.3", "v1.0.0-beta"} {
		if out := rustRun(t, dir, false, "prep", "-n", tag, "update"); !strings.Contains(out, "strict vMAJOR.MINOR.PATCH") {
			t.Fatal(out)
		}
	}
	for _, args := range [][]string{{"prep", "-x", "v1.0.0", "update"}, {"prep", "v1.0.0"}, {"prep", "-B", "v1.0.0", "update"}, {"prep", "-t", "token", "v1.0.0", "update"}} {
		if _, err := run(t, dir, "", append([]string{"./build.sh"}, args...)...); buildExitCode(t, err) != 2 {
			t.Fatal(args, err)
		}
	}
	msg := strings.Repeat("x", 78) + "é"
	rustRun(t, dir, true, "prep", "-n", "v1.0.0", msg)
	if before != pathSnapshot(t, dir) || cargoTrace(t) != "" {
		t.Fatal("refusal or dry run changed the repository or ran Cargo")
	}
}

func TestRustPlans(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "lib")
	for _, file := range []string{"ac1-one.md", "ac2-two.md", "ac3-three.md"} {
		writeBuildFixture(t, filepath.Join(dir, "gavel", file), []byte("plan"), 0o644)
	}
	before := pathSnapshot(t, dir)
	rustRun(t, dir, false, "prep", "v1.0.0", "missing AC4")
	msg := "AC1+AC2 xAC3 AC3_y"
	rustRun(t, dir, true, "prep", "-n", "v1.0.0", msg)
	if before != pathSnapshot(t, dir) {
		t.Fatal("dry run or missing plan wrote files")
	}
	plan := string(mustRead(t, filepath.Join(dir, "plan.md")))
	rustRun(t, dir, true, "prep", "v1.0.0", msg)
	if plan != string(mustRead(t, filepath.Join(dir, "plan.md"))) {
		t.Fatal("plan changed")
	}
	for _, name := range []string{"ac1-one.md", "ac2-two.md"} {
		if _, err := os.Stat(filepath.Join(dir, "gavel", name)); !os.IsNotExist(err) {
			t.Fatal("selected plan remains")
		}
	}
	mustRead(t, filepath.Join(dir, "gavel/ac3-three.md"))
}

func TestRustDetached(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "lib")
	gitFixture(t, dir, "checkout", "--detach", "-q")
	for _, action := range []string{"prep", "release"} {
		args := []string{"prep", "v1.0.0", "update"}
		if action == "release" {
			args = []string{"v1.0.0", "update", "--tree=wrong"}
		}
		if out := rustRun(t, dir, false, args...); !strings.Contains(out, action+": HEAD is detached") ||
			!strings.Contains(out, "rerun the "+action+" command") {
			t.Fatal(out)
		}
	}
}

func TestRustRelease(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"lib", "bin"} {
		t.Run(kind, func(t *testing.T) {
			dir := fakeRust(t, kind)
			remote := filepath.Join(t.TempDir(), "origin.git")
			gitFixture(t, dir, "init", "--bare", "-q", remote)
			gitFixture(t, dir, "remote", "add", "origin", remote)
			if kind == "bin" {
				gitFixture(t, dir, "checkout", "-qb", "stable")
				gitFixture(t, dir, "update-ref", "refs/remotes/origin/stable", "HEAD")
				gitFixture(t, dir, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/stable")
			}
			msg := strings.Repeat("x", 78) + "é"
			prep := []string{"prep", "v1.0.0", msg}
			command := releaseCommand(t, rustRun(t, dir, true, prep...))
			if len(command) != 3 || command[2] != "--tree="+preparedTree(t, dir) {
				t.Fatal(command)
			}
			// Prep runs cargo check and no build.
			trace := cargoTrace(t)
			if trace != "check\n" {
				t.Fatal(trace)
			}
			rustRun(t, dir, false, command[0], msg, "-y")
			rustRun(t, dir, false, command[0], msg, "--tree=wrong", "-y")
			gitFixture(t, dir, "checkout", "-qb", "wrong")
			for _, args := range [][]string{prep, command} {
				if out := rustRun(t, dir, false, args...); !strings.Contains(out, "not the release branch") {
					t.Fatal(out)
				}
			}
			gitFixture(t, dir, "checkout", "-q", "-")
			extra := filepath.Join(dir, "extra")
			writeBuildFixture(t, extra, []byte("changed"), 0o644)
			if out := rustRun(t, dir, false, command...); !strings.Contains(out, "differ from the tree") || strings.Contains(out, "Proceed") {
				t.Fatal(out)
			}
			if err := os.Remove(extra); err != nil {
				t.Fatal(err)
			}
			// Refuse tagging once after commit. Retry must reuse the verified commit.
			hook := filepath.Join(dir, ".git/hooks/reference-transaction")
			writeBuildFixture(t, hook, []byte("#!/bin/sh\nif [ \"$1\" = prepared ] && grep -q refs/tags; then exit 1; fi\nexit 0\n"), 0o755)
			args := append(command, "--yes")
			rustRun(t, dir, false, args...)
			head := revParse(t, dir, "HEAD")
			if headMessage(t, dir) != msg || remoteRefs(t, remote) != "" {
				t.Fatal("commit or remote unexpected before retry")
			}
			if err := os.Remove(hook); err != nil {
				t.Fatal(err)
			}
			rustRun(t, dir, true, args...)
			if head != revParse(t, dir, "v1.0.0") || !strings.Contains(remoteRefs(t, remote), "refs/tags/v1.0.0") || cargoTrace(t) != trace {
				t.Fatal("retry changed the commit, ran Cargo or did not publish locally")
			}
		})
	}
}

// Prep and release check the declared children and refuse a Cargo override
// that points at one. The children's build cases are unit tests.
func TestRustChildren(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "lib")
	child := filepath.Join(filepath.Dir(dir), "child")
	writeBuildFixture(t, filepath.Join(dir, "gavel/children.txt"), []byte("gavel-children-v1\n../child\n"), 0o644)
	check := func(want string) {
		t.Helper()
		for _, args := range [][]string{{"prep", "-n", "v1.0.0", "message"}, {"v1.0.0", "message", "--tree=dummy", "-y"}} {
			if out := rustRun(t, dir, false, args...); !strings.Contains(out, want) {
				t.Fatal(out)
			}
		}
	}
	check("child ../child is missing")
	writeBuildFixture(t, filepath.Join(child, "build.sh"), rustMaster(t), 0o755)
	writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	gitCommitAll(t, child)
	for _, name := range []string{"Cargo.toml", ".cargo/config.toml"} {
		writeBuildFixture(t, filepath.Join(dir, name), []byte(crateManifest+"\n[patch.crates-io]\nchild = { path = \"../child\" }\n"), 0o644)
		check("builds against declared child")
		writeBuildFixture(t, filepath.Join(dir, name), []byte(crateManifest), 0o644)
	}
	appendFixtureLine(t, filepath.Join(dir, "Cargo.toml"), "[dependencies]\nother = { path = \"../other\" }")
	rustRun(t, dir, true, "prep", "-n", "v1.0.0", "message")
}

// TestRustLauncher checks that the Rust master is the DOC launcher with only
// its header and stack changed, so it holds no Bash prep or release.
func TestRustLauncher(t *testing.T) {
	t.Parallel()
	rust := string(mustRead(t, canonPath("doc/build.sh")))
	for _, pair := range [][2]string{
		{"# build.sh — canonical documentation-repository launcher.\n# Requires Bash 5.0 or later. gavel build runs the Markdown checks, prep and the release.\n",
			"# build.sh — Rust build launcher.\n# Requires Bash 5.0 or later. gavel build runs the build, prep and the release.\n"},
		{"\n_build_stack=doc\n", "\n_build_stack=rust\n"},
	} {
		if strings.Count(rust, pair[0]) != 1 {
			t.Fatalf("DOC master lacks %q", pair[0])
		}
		rust = strings.Replace(rust, pair[0], pair[1], 1)
	}
	if string(mustRead(t, canonPath("stacks/rust/build.sh"))) != rust {
		t.Error("Rust master differs from the DOC launcher beyond its header and stack")
	}
}
