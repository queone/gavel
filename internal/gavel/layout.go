package gavel

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// formerEntry reports whether root holds an entry named after the earlier
// guide folder. It takes an entry of any type, and follows no link.
func formerEntry(root string) (string, bool, error) {
	path := filepath.Join(root, formerFolder)
	_, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return path, false, nil
	}
	return path, err == nil, err
}

// guideFolder refuses a guide folder that is a link or a file, so no write
// follows a link out of the root.
func guideFolder(root string) error {
	path := filepath.Join(root, currentFolder)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s: expected a directory, not a link or file", path)
	}
	return nil
}
