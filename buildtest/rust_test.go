package buildtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const crateManifest = `[package]
name = "sample"
version = "0.1.0"
edition = "2021"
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

const fakeCargo = `#!/usr/bin/env bash
set -eu
echo "$1" >> "$TRACE"
if [[ $1 == check || $1 == clippy ]]; then
  grep '^version =' Cargo.toml > Cargo.lock
fi
if [[ $1 == "$FAIL_PHASE" ]]; then exit 3; fi
if [[ $1 == build && -f src/main.rs ]]; then
  mkdir -p "$CARGO_TARGET_DIR/release"
  printf '#!/bin/sh\necho sample v%s\n' "$PROBE_VERSION" > "$CARGO_TARGET_DIR/release/sample"
  if [[ -n ${VERSION_FIXTURE:-} ]]; then cp "$VERSION_FIXTURE" "$CARGO_TARGET_DIR/release/sample"; fi
  chmod +x "$CARGO_TARGET_DIR/release/sample"
fi
`

func rustMaster(t *testing.T) []byte {
	t.Helper()
	return mustRead(t, canonPath("stacks/rust/build.sh"))
}

func rustFixture(t *testing.T, kind string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "rust project")
	setVar(t, "CARGO_HOME", t.TempDir())
	setVar(t, "CARGO_NET_OFFLINE", "true")
	setVar(t, "GAVEL_PREP_VALIDATION_TOKEN", "")
	setVar(t, "GAVEL_PREP_CARGO_TARGET_DIR", "")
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
	if kind == "custom" {
		manifest += "\n[lib]\npath = \"custom.rs\"\n"
		writeBuildFixture(t, filepath.Join(dir, "custom.rs"), []byte("pub fn sample() {}\n"), 0o644)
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

func TestRustTargets(t *testing.T) {
	t.Parallel()
	master := string(rustMaster(t))
	info, err := os.Stat(canonPath("stacks/rust/build.sh"))
	if err != nil || info.Mode()&0o111 == 0 || strings.Contains(master, "{{") || strings.Contains(master, "\nsource ") {
		t.Fatal("expected standalone executable")
	}
	for _, kind := range []string{"bin", "mixed", "lib", "custom"} {
		t.Run(kind, func(t *testing.T) {
			dir := fakeRust(t, kind)
			gitFixture(t, dir, "tag", "v0.1.0")
			out := rustRun(t, dir, true)
			want := "fmt\nclippy\ntest\nbuild\n"
			if kind == "bin" || kind == "mixed" {
				want += "install\n"
			}
			if cargoTrace(t) != want || !strings.Contains(out, "./build.sh prep -t") {
				t.Fatal(out, cargoTrace(t))
			}
		})
	}
}

func TestRustInvalidTargets(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"missing", "src/main.rs", "src/bin/sample.rs", "src/bin/sample/main.rs", "test", "version", "probe"} {
		t.Run(name, func(t *testing.T) {
			kind := "mixed"
			if strings.HasPrefix(name, "src/") {
				kind = "lib"
			} else if name == "missing" {
				kind = "empty"
			}
			dir := fakeRust(t, kind)
			switch name {
			case "test":
				if err := os.Remove(filepath.Join(dir, "tests/sample_cli.rs")); err != nil {
					t.Fatal(err)
				}
			case "version":
				writeBuildFixture(t, filepath.Join(dir, "src/main.rs"), []byte(strings.ReplaceAll(rustMain, "1.2.3", "01.2.3")), 0o644)
			case "probe":
				setVar(t, "PROBE_VERSION", "1.2.4")
			case "missing":
			default:
				writeBuildFixture(t, filepath.Join(dir, name), []byte("fn main() {}\n"), 0o644)
			}
			rustRun(t, dir, false)
			if strings.Contains(cargoTrace(t), "install") {
				t.Fatal("installed invalid binary")
			}
		})
	}
}

func TestRustMarkdown(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "lib")
	plan := filepath.Join(dir, "plan.md")
	line := "- IE1: " + strings.Repeat("word ", 20) + "end"
	writeBuildFixture(t, plan, []byte(planHead(1)+line+"\n"), 0o644)
	rustRun(t, dir, true, "--markdown")
	appendFixtureLine(t, plan, line+"x")
	if out := rustRun(t, dir, false, "-m"); !strings.Contains(out, "111 characters") {
		t.Fatal(out)
	}
	writeBuildFixture(t, plan, []byte(planHead(1)+"- IE1: See AC12.\n"), 0o644)
	rustRun(t, dir, false, "-m")
	writeBuildFixture(t, plan, []byte(planHead(1)), 0o644)
	appendFixtureLine(t, filepath.Join(dir, "src/lib.rs"), "// changed")
	rustRun(t, dir, false, "-m")
	for _, arg := range []string{"sample", "refresh-validation-token"} {
		rustRun(t, dir, false, arg)
	}
	for _, flag := range []string{"-B", "--no-build"} {
		rustRun(t, dir, false, "prep", flag, "v1.0.0", "update")
	}
}

func TestRustMessages(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "lib")
	before := pathSnapshot(t, dir)
	checkInvalidMessages(t, dir, "v1.0.0")
	for _, tag := range []string{"v01.0.0", "v1.2.3\n", "1.2.3", "v1.0.0-beta"} {
		rustRun(t, dir, false, "prep", tag, "update")
		out, err := run(t, dir, "", "-c", `source ./build.sh; rel_main "$1" update --tree=wrong -y`, "fixture", tag)
		if err == nil || !strings.Contains(out, "strict vMAJOR.MINOR.PATCH") {
			t.Fatal(out)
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

func TestRustCorruptRelease(t *testing.T) {
	t.Parallel()
	testCorruptedRelease(t, func(t *testing.T, dir, version, message string) string {
		remote := prepareUnbornReleaseFixture(t, dir, version, message)
		writeBuildFixture(t, filepath.Join(dir, "build.sh"), rustMaster(t), 0o755)
		manifest := strings.Replace(crateManifest, "0.1.0", version, 1)
		writeBuildFixture(t, filepath.Join(dir, "Cargo.toml"), []byte(manifest), 0o644)
		writeBuildFixture(t, filepath.Join(dir, "src/lib.rs"), []byte("pub fn sample() {}\n"), 0o644)
		return remote
	})
}

func TestRustSandbox(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "bin")
	out, err := run(t, dir, "", "-c", "CODEX_SANDBOX=seatbelt ./build.sh")
	if err != nil || !strings.Contains(out, "--offline") || !strings.Contains(out, "gavel-sandbox-install") ||
		!strings.Contains(out, "installed commands were not updated") {
		t.Fatalf("%v: %s", err, out)
	}
	assertEmptyDir(t, getVar(t, "CARGO_HOME"))
}

func TestRustInterruptedPrep(t *testing.T) {
	t.Parallel()
	dir := fakeRust(t, "lib")
	before := pathSnapshot(t, dir, ".git")
	out, err := run(t, dir, "", "-c", `source ./build.sh
_prep_phase() {
  if [[ $1 == 'post-change build' ]]; then kill -TERM "$BASHPID"; fi
  shift
  "$@"
}
main prep v1.0.0 update`)
	_, hint, found := strings.Cut(out, "it overwrites them:\n")
	if !found || buildExitCode(t, err) != 143 {
		t.Fatal(out, err)
	}
	if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
		t.Fatalf("%s: %v %s", out, err, got)
	}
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

func TestRustTokens(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"current", "stale", "missing", "legacy", "old-variable"} {
		t.Run(state, func(t *testing.T) {
			dir := fakeRust(t, "mixed")
			out := rustRun(t, dir, true)
			_, rest, ok := strings.Cut(out, "Validation token:")
			if !ok {
				t.Fatal(out)
			}
			args := []string{"prep", "v1.0.0", "update"}
			token := strings.Fields(rest)[0]
			switch state {
			case "old-variable":
				setVar(t, "GOVNA_PREP_VALIDATION_TOKEN", token)
			case "current":
				setVar(t, "GAVEL_PREP_VALIDATION_TOKEN", token)
			case "stale":
				appendFixtureLine(t, filepath.Join(dir, "src/lib.rs"), "// edit")
				args = append(args, "-t", token)
			case "legacy":
				args = append(args, "-t", "v2:old:token:format")
			}
			writeBuildFixture(t, getVar(t, "TRACE"), nil, 0o600)
			out = rustRun(t, dir, true, args...)
			expected := "check\nfmt\nclippy\ntest\nbuild\ninstall\n"
			if state != "current" {
				expected = "fmt\nclippy\ntest\nbuild\n" + expected
			}
			if cargoTrace(t) != expected || !strings.Contains(string(mustRead(t, filepath.Join(dir, "Cargo.lock"))), "1.0.0") ||
				string(mustRead(t, filepath.Join(dir, "src/main.rs"))) != rustMain {
				t.Fatal(out, cargoTrace(t))
			}
		})
	}
}

func TestRustRestore(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"new", "existing"} {
		for _, phase := range []string{"clippy", "install"} {
			t.Run(state+"/"+phase, func(t *testing.T) {
				dir := fakeRust(t, "bin")
				if state == "existing" {
					writeBuildFixture(t, filepath.Join(dir, "Cargo.lock"), []byte("original lock\n"), 0o644)
					gitCommitAll(t, dir)
					appendFixtureLine(t, filepath.Join(dir, "Cargo.lock"), "local change")
				}
				writeBuildFixture(t, filepath.Join(dir, "gavel/ac1-two words.md"), []byte("local plan"), 0o644)
				appendFixtureLine(t, filepath.Join(dir, "Cargo.toml"), "# local manifest edit")
				writeBuildFixture(t, filepath.Join(dir, "notes"), []byte("unrelated"), 0o644)
				before := pathSnapshot(t, dir, ".git")
				setVar(t, "FAIL_PHASE", phase)
				out := rustRun(t, dir, false, "prep", "v1.0.0", "update AC1")
				_, hint, found := strings.Cut(out, "it overwrites them:\n")
				if !found || !strings.Contains(hint, "git --literal-pathspecs restore") || !strings.Contains(hint, "Cargo.lock") {
					t.Fatal(out)
				}
				if got, err := run(t, dir, "", "-ec", hint); err != nil || before != pathSnapshot(t, dir, ".git") {
					t.Fatalf("%s: %v %s", out, err, got)
				}
			})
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
			trace := cargoTrace(t)
			if strings.Contains(trace, "install") != (kind == "bin") {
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
	rustRun(t, dir, false)
	writeBuildFixture(t, filepath.Join(child, "build.sh"), []byte("wrong"), 0o755)
	rustRun(t, dir, false)
	writeBuildFixture(t, filepath.Join(child, "build.sh"), rustMaster(t), 0o755)
	writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), mustRead(t, canonPath("child/AGENTS.md")), 0o644)
	gitCommitAll(t, child)
	if out := rustRun(t, dir, true); !strings.Contains(out, "Skip Rust steps") ||
		strings.Index(out, "Skip Rust steps") > strings.Index(out, "cargo fmt") {
		t.Fatal(out)
	}
	for _, name := range []string{"Cargo.toml", ".cargo/config.toml"} {
		writeBuildFixture(t, filepath.Join(dir, name), []byte(crateManifest+"\n[patch.crates-io]\nchild = { path = \"../child\" }\n"), 0o644)
		check("builds against declared child")
		writeBuildFixture(t, filepath.Join(dir, name), []byte(crateManifest), 0o644)
	}
	appendFixtureLine(t, filepath.Join(dir, "Cargo.toml"), "[dependencies]\nother = { path = \"../other\" }")
	rustRun(t, dir, true, "prep", "-n", "v1.0.0", "message")
	pointer := string(mustRead(t, filepath.Join(child, "AGENTS.md")))
	writeBuildFixture(t, filepath.Join(child, "CHANGELOG.md"), []byte("AC12\n"), 0o644)
	rustRun(t, child, false, "-m")
	writeBuildFixture(t, filepath.Join(child, "AGENTS.md"), []byte("\n"+pointer), 0o644)
	rustRun(t, child, true, "-m")
}

// TestRustOfflineSmoke uses the installed Rust toolchain only on an explicit opt-in.
func TestRustOfflineSmoke(t *testing.T) {
	t.Parallel()
	if getVar(t, "GAVEL_RUST_SMOKE") != "1" {
		t.Skip("opt in with GAVEL_RUST_SMOKE=1 for the real Cargo check")
	}
	for _, kind := range []string{"lib", "bin", "custom"} {
		t.Run(kind, func(t *testing.T) {
			dir := rustFixture(t, kind)
			rustRun(t, dir, true)
			if _, err := os.Stat(filepath.Join(getVar(t, "CARGO_HOME"), "bin/sample")); (err == nil) != (kind == "bin") {
				t.Fatal("unexpected installation", err)
			}
			if kind == "lib" {
				writeBuildFixture(t, filepath.Join(dir, "src/main.rs"), []byte("fn main() {}\n"), 0o644)
				rustRun(t, dir, false)
				appendFixtureLine(t, filepath.Join(dir, "Cargo.toml"), "autobins = false")
				rustRun(t, dir, true)
			}
		})
	}
}
