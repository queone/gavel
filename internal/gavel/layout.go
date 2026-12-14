package gavel

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Inspect both names without following a link at either one.
func projectLayout(root string) (layout, error) {
	var found layout
	for _, folder := range []layout{formerFolder, currentFolder} {
		path := filepath.Join(root, string(folder))
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", fmt.Errorf("%s: expected a directory, not a link or file", path)
		}
		if found != "" {
			return "", fmt.Errorf("%s: both guide directories exist", path)
		}
		found = folder
	}
	if found == "" {
		found = currentFolder
	}
	return found, nil
}

// A missing worktree destination can still have staged or unstaged deletions.
func (r *run) checkMove(root string) error {
	// Different spellings of one repository must not schedule a second rename.
	base, err := os.Stat(root)
	if err != nil {
		return err
	}
	old := filepath.Join(root, formerFolder)
	canonical, err := filepath.EvalSymlinks(old)
	if err != nil {
		return err
	}
	for path := range r.seen {
		if path == root {
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if os.SameFile(base, info) {
			return fmt.Errorf("%s: duplicate move for %s", path, root)
		}
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return err
		}
		if path == old || strings.HasPrefix(path, old+string(filepath.Separator)) ||
			resolved == canonical || strings.HasPrefix(resolved, canonical+string(filepath.Separator)) {
			return fmt.Errorf("%s: selected repository inside %s", path, old)
		}
	}
	for _, args := range [][]string{{"ls-files", "--", currentFolder}, {"ls-tree", "HEAD", "--", currentFolder}} {
		cmd := exec.Command("git", append([]string{"--no-optional-locks", "-C", root}, args...)...)
		out, err := cmd.Output()
		if err != nil || len(out) != 0 {
			return fmt.Errorf("%s: cannot verify an unused Git destination", filepath.Join(root, currentFolder))
		}
	}
	return nil
}

// Rename the directory as a unit so local files move without being rewritten.
func (r *run) move(root string) error {
	old, next := filepath.Join(root, formerFolder), filepath.Join(root, currentFolder)
	if err := os.Rename(old, next); err != nil {
		return err
	}
	for i, d := range r.pending {
		if d.root == root && strings.HasPrefix(d.path, old+string(filepath.Separator)) {
			r.pending[i].path = next + d.path[len(old):]
		}
	}
	return nil
}
