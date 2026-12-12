package buildtest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReleaseMessageByteBoundary checks that prep takes a message of 80 bytes
// and refuses 81, counting bytes, not characters, before it reads Git state.
func TestReleaseMessageByteBoundary(t *testing.T) {
	t.Parallel()
	script := masterScript(t)
	if !bytes.Contains(script, []byte("Release message must be 80 bytes or fewer.")) || !bytes.Contains(script, []byte("message must be 80 bytes or fewer")) || bytes.Contains(script, []byte("80 characters")) {
		t.Fatal("the master's help or error text does not state the byte limit")
	}
	dir := t.TempDir()
	writeBuildFixture(t, filepath.Join(dir, "build.sh"), script, 0o755)
	const probe = `probe() {
  local reached=0
  _prep_validate_git_state() { reached=1; return 1; }
  prep_run 1 v1.2.3 "$1" >/dev/null 2>&1 || true
  [ "$reached" -eq "$2" ]
}
probe "$1" 1 || exit 10
probe "$2" 0 || exit 11
probe "$3" 1 || exit 12
probe "$4" 0 || exit 13
`
	multibyte80, multibyte82 := strings.Repeat("é", 40), strings.Repeat("é", 41)
	out, err := run(t, dir, "", "-c", "source ./build.sh\n"+probe, "_", strings.Repeat("a", 80), strings.Repeat("a", 81), multibyte80, multibyte82)
	if err != nil {
		t.Fatalf("byte-boundary probe: %v: %s", err, out)
	}
}

// TestPrepChangelogChecks checks that prep and its dry run stop before any
// write on a missing, misshapen, or already released CHANGELOG, and pass when
// the version only resembles an earlier row.
func TestPrepChangelogChecks(t *testing.T) {
	t.Parallel()
	path := toolchainFreePath(t, goToolchain)
	prepArgs := [][]string{{"prep", "--dry-run", "v0.1.0", "Fix parsing"}, {"prep", "v0.1.0", "Fix parsing"}}
	for _, tc := range []struct{ name, changelog, want string }{
		{"missing", "", "no canonical CHANGELOG.md target was found"},
		{"shape", "# Changes\n", "does not use the canonical changelog heading and two-column table shape"},
		{"released", emptyChangelog + "| 0.1.0 | earlier |\n", "already has a row for 0.1.0"},
		// 0.1.0 sits only inside a summary, and 0a1b0 matches it as an unescaped regex.
		{"resembles an earlier row", emptyChangelog + "| 0.0.9 | prepares \\| 0.1.0 |\n| 0a1b0 | dotless |\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := writeNoPackageFixture(t, false)
			if tc.changelog == "" {
				if err := os.Remove(filepath.Join(dir, "CHANGELOG.md")); err != nil {
					t.Fatal(err)
				}
			} else {
				writeBuildFixture(t, filepath.Join(dir, "CHANGELOG.md"), []byte(tc.changelog), 0o644)
			}
			gitFixture(t, dir, "add", "-A")
			gitFixture(t, dir, "commit", "-qm", "change CHANGELOG")
			for _, args := range prepArgs {
				out, err := runNoPackageBuild(t, dir, path, args...)
				if tc.want == "" {
					if err != nil {
						t.Fatalf("%v failed: %v\n%s", args, err, out)
					}
					continue
				}
				if err == nil || !strings.Contains(out, tc.want) {
					t.Errorf("%v: err=%v, want %q:\n%s", args, err, tc.want, out)
				}
				if status := gitFixtureOutput(t, dir, "status", "--porcelain"); len(status) != 0 {
					t.Errorf("%v changed files:\n%s", args, status)
				}
			}
		})
	}
}
