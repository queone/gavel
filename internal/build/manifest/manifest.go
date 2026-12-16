// Package manifest finds a project's stack from the manifest at its root.
// gavel build, drift and update all call Stack, so they agree on the stack.
package manifest

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// DOC is the stack of a folder with no manifest.
const DOC = "doc"

// Files lists each code stack's manifest, its stack, and the command that
// creates it without a .gitignore, which gavel init refuses as existing.
var Files = []struct{ File, Stack, Create string }{
	{"go.mod", "go", "go mod init <module-path>"},
	{"Cargo.toml", "rust", "cargo init --lib --vcs none"},
	{"Package.swift", "swift", "swift package init --type empty"},
}

// Stack returns the stack that the manifests at dir's root name, and DOC
// when there is none. A manifest is a regular file, links followed, so a
// dangling link or a folder with a manifest's name is none. Two or more are
// an error that names them.
func Stack(dir string) (string, error) {
	var found, stacks []string
	for _, m := range Files {
		info, err := os.Stat(filepath.Join(dir, m.File))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode().IsRegular() {
			found, stacks = append(found, m.File), append(stacks, m.Stack)
		}
	}
	switch len(found) {
	case 0:
		return DOC, nil
	case 1:
		return stacks[0], nil
	}
	return "", fmt.Errorf("found %s; keep the manifest of one stack", strings.Join(found, " and "))
}
