package build

import "testing"

// Only the gavel utility in gavel's own build accepts the +dirty label that a
// changed checkout prints.
func TestVersionMatches(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		out, utility string
		worktree     bool
		ok           bool
	}{
		{"gavel v1.2.3\n", "gavel", true, true},
		{"gavel v1.2.3+dirty\n", "gavel", true, true},
		{"gavel v1.2.3+x\n", "gavel", true, false},
		{"gavel v1.2.3-dirty\n", "gavel", true, false},
		{"gavel v1.2.3+dirty", "gavel", true, false},
		{"gavel v1.2.3+dirty\n", "gavel", false, false},
		{"w v1.2.3\n", "w", true, true},
		{"w v1.2.3+dirty\n", "w", true, false},
		{"w v1.2.3+dirty\n", "w", false, false},
	} {
		want := tc.utility + " v1.2.3"
		if got := versionMatches(tc.out, tc.utility, want, tc.worktree); got != tc.ok {
			t.Errorf("versionMatches(%q, %q, %q, %v) = %v", tc.out, tc.utility, want, tc.worktree, got)
		}
	}
}
