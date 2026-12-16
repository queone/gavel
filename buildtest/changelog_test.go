package buildtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
