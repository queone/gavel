package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

// TestStack counts a regular file and a link to one, and neither a dangling
// link nor a folder; none is DOC, and two are refused, naming both.
func TestStack(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		setup func(dir string) error
		stack string
		err   string
	}{
		{"none", func(string) error { return nil }, DOC, ""},
		{"go.mod", func(dir string) error { return os.WriteFile(filepath.Join(dir, "go.mod"), nil, 0o644) }, "go", ""},
		{"link to Cargo.toml", func(dir string) error {
			if err := os.WriteFile(filepath.Join(dir, "real"), nil, 0o644); err != nil {
				return err
			}
			return os.Symlink("real", filepath.Join(dir, "Cargo.toml"))
		}, "rust", ""},
		{"dangling Package.swift", func(dir string) error { return os.Symlink("missing", filepath.Join(dir, "Package.swift")) }, DOC, ""},
		{"folder go.mod", func(dir string) error { return os.Mkdir(filepath.Join(dir, "go.mod"), 0o755) }, DOC, ""},
		{"two", func(dir string) error {
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), nil, 0o644); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "Package.swift"), nil, 0o644)
		}, "", "found go.mod and Package.swift; keep the manifest of one stack"},
	} {
		dir := t.TempDir()
		if err := tc.setup(dir); err != nil {
			t.Fatal(err)
		}
		stack, err := Stack(dir)
		if stack != tc.stack || (err == nil) != (tc.err == "") || (err != nil && err.Error() != tc.err) {
			t.Errorf("%s: stack %q, error %v", tc.name, stack, err)
		}
	}
}
