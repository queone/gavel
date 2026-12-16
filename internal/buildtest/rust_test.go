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

// fakeCargo traces each Cargo step. Check and Clippy write Cargo.lock. Its
// sample binary answers --version and prints a help that
// meets the help rules; install copies it to --root/bin.
const fakeCargo = `#!/usr/bin/env bash
set -eu
# The help check reads the root package's repository; the traces leave it out.
if [[ $1 == metadata ]]; then
  printf '{"packages":[{"manifest_path":"%s/Cargo.toml","repository":"https://example.com/sample"}]}\n' "$(pwd -P)"
  exit 0
fi
echo "$1" >> "$TRACE"
if [[ $1 == check || $1 == clippy ]]; then
  grep '^version =' Cargo.toml > Cargo.lock
fi
if [[ $1 == build && -f src/main.rs ]]; then
  mkdir -p "$CARGO_TARGET_DIR/release"
  cat > "$CARGO_TARGET_DIR/release/sample" <<EOF
#!/bin/sh
if [ "\$1" = --version ]; then echo "sample v$PROBE_VERSION"; exit 0; fi
printf 'sample v$PROBE_VERSION\nSample utility\nexample.com/sample\n\nUsage\n  sample [options]\n\nOptions\n  -h, -?, --help  show this help\n'
EOF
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

func rustFixture(t *testing.T, kind string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "rust project")
	setVar(t, "CARGO_HOME", t.TempDir())
	setVar(t, "CARGO_NET_OFFLINE", "true")
	setVar(t, "TRACE", filepath.Join(t.TempDir(), "trace"))
	setVar(t, "PROBE_VERSION", "1.2.3")
	writeBuildFixture(t, getVar(t, "TRACE"), nil, 0o600)
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), masterScript(t), 0o755)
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
	master := string(mustRead(t, canonPath("build.sh")))
	info, err := os.Stat(canonPath("build.sh"))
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
