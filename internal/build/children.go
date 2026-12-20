package build

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const registry = "gavel/children.txt"

// childFail returns one child-build failure with its recovery action.
func childFail(format string, args ...any) error {
	return fmt.Errorf("build: "+format, args...)
}

// childEntries checks gavel/children.txt and returns its entries: the
// gavel-children-v1 header, a final newline, and unique, byte-sorted,
// slash-normalized relative paths. It reads with readRegular, so a pipe
// never stalls it; a registry that is not a regular file, or that it cannot
// read, returns an error.
func (b *builder) childEntries() ([]string, error) {
	data, err := readRegular(filepath.Join(b.dir, registry))
	if errors.Is(err, errNotRegular) {
		return nil, childFail("%s is not a regular file; replace it with a regular file that lists the children", registry)
	}
	if err != nil {
		return nil, childFail("%v", err)
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		return nil, childFail("%s: require the gavel-children-v1 header and a final newline", registry)
	}
	all := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if all[0] != "gavel-children-v1" {
		return nil, childFail("%s: first line must be gavel-children-v1", registry)
	}
	entries := all[1:]
	previous := ""
	for _, entry := range entries {
		if entry == "" || strings.HasPrefix(entry, "/") || strings.HasSuffix(entry, "/") || strings.Contains(entry, `\`) ||
			strings.ContainsFunc(entry, func(r rune) bool { return r < 32 || r == 127 }) {
			return nil, childFail("%s: entry '%s' must be a nonempty relative path without a backslash, a control character, or a leading or trailing slash", registry, entry)
		}
		named := false
		for part := range strings.SplitSeq(entry, "/") {
			switch part {
			case "", ".":
				return nil, childFail("%s: entry '%s' contains an empty or '.' component", registry, entry)
			case "..":
				if named {
					return nil, childFail("%s: entry '%s' contains '..' after a directory name", registry, entry)
				}
			default:
				named = true
			}
		}
		if !named {
			return nil, childFail("%s: entry '%s' names no directory", registry, entry)
		}
		if previous != "" && previous >= entry {
			return nil, childFail("%s: entries must be unique and byte-sorted", registry)
		}
		previous = entry
	}
	return entries, nil
}

// childDirs is _children_dirs for label, prep or release: each declared
// child and its folder, resolved as cd and pwd -P do, and none without a
// registry. It prints a registry it cannot read or check, or the first
// missing child, and returns errFailed. Only an absent registry means no
// child; a link whose target is gone is a registry it cannot check.
func (b *builder) childDirs(label string) (entries, dirs []string, err error) {
	absent, err := b.registryAbsent()
	if err == nil && !absent {
		_, err = os.Stat(filepath.Join(b.dir, registry))
	}
	if err != nil {
		fmt.Fprintf(b.stderr, "%s: %v\n", label, err)
		return nil, nil, errFailed
	}
	if absent {
		return nil, nil, nil
	}
	if entries, err = b.childEntries(); err != nil {
		fmt.Fprintln(b.stderr, err)
		return nil, nil, errFailed
	}
	dirs = make([]string, len(entries))
	for i, entry := range entries {
		if dirs[i], err = enter(filepath.Join(b.dir, entry)); err != nil {
			fmt.Fprintf(b.stderr, "%s: child %s is missing; clone the child repository at %s, or remove its line from %s\n", label, entry, entry, registry)
			return nil, nil, errFailed
		}
	}
	return entries, dirs, nil
}

// registryAbsent reports whether the registry is absent, checking each of
// its two path parts: no gavel entry, or a gavel that resolves to a folder
// with no children.txt entry. A link at either part is an entry, so a link
// whose target is gone is not absence; any error but a missing entry
// returns the error.
func (b *builder) registryAbsent() (bool, error) {
	folder := filepath.Join(b.dir, filepath.Dir(registry))
	if _, err := os.Lstat(folder); errors.Is(err, fs.ErrNotExist) {
		return true, nil
	} else if err != nil {
		return false, err
	}
	if _, err := os.Stat(folder); err != nil {
		return false, err
	}
	_, err := os.Lstat(filepath.Join(b.dir, registry))
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	return false, err
}

// childStates stops label, prep or release, while a declared child is
// changed: its folder is not a Git root, or its HEAD is not a release
// commit, as releaseHead tests one. It prints one line for each such child
// and returns errFailed.
func (b *builder) childStates(label string) error {
	entries, dirs, err := b.childDirs(label)
	if err != nil {
		return err
	}
	failed := false
	for i, entry := range entries {
		switch {
		case !b.gitRoot(dirs[i]):
			fmt.Fprintf(b.stderr, "%s: child %s is not a Git repository; clone the child repository at %s, or remove its line from %s\n", label, entry, entry, registry)
		case b.releaseHead(dirs[i]) == "":
			fmt.Fprintf(b.stderr, "%s: child %s is not at a clean release tag; release it first, as gavel/children.md says\n", label, entry)
		default:
			continue
		}
		failed = true
	}
	if failed {
		return errFailed
	}
	return nil
}

// childChecks runs the child state check, then the child override check, so
// a changed child is released before its override is removed.
func (b *builder) childChecks(label string) error {
	if err := b.childStates(label); err != nil {
		return err
	}
	return b.childOverrides(label)
}

// physical returns path with every link resolved, as pwd -P prints it.
func physical(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

// buildChildren runs each declared child repository's build.sh before the
// parent build. The child's build.sh must match the parent's byte for byte.
func (b *builder) buildChildren() error {
	if _, err := os.Lstat(filepath.Join(b.dir, registry)); err != nil {
		return nil
	}
	entries, err := b.childEntries()
	if err != nil {
		return err
	}
	parent, err := physical(b.dir)
	if err != nil {
		return err
	}
	launcher, _ := os.ReadFile(filepath.Join(b.dir, "build.sh"))
	for _, entry := range entries {
		path := filepath.Join(b.dir, entry)
		if _, err := os.Lstat(path); err != nil {
			return childFail("child %s is missing; clone the child repository at %s, or remove its line from %s", entry, entry, registry)
		}
		child, err := physical(path)
		if info, statErr := os.Stat(child); err != nil || statErr != nil || !info.IsDir() {
			return childFail("child %s is not a directory; restore the child repository or remove its line from %s", entry, registry)
		}
		if strings.HasPrefix(child+"/", parent+"/") {
			return childFail("child %s is inside this repository; keep a child repository outside its parent", entry)
		}
		if strings.HasPrefix(parent+"/", child+"/") {
			return childFail("child %s contains this repository; declare a separate repository beside the parent", entry)
		}
		if theirs, err := os.ReadFile(filepath.Join(child, "build.sh")); err != nil || !bytes.Equal(theirs, launcher) {
			return childFail("child %s: build.sh differs from this repository's copy; copy this repository's build.sh into the child", entry)
		}
		fmt.Fprintf(b.stdout, "%s\n", b.yel7("==> Build child repository "+entry))
		cmd := b.command(filepath.Join(child, "build.sh"))
		cmd.Dir = child
		cmd.Stdout, cmd.Stderr = b.stdout, b.stderr
		begin := b.now()
		err = b.run(cmd)
		b.childTime += b.now().Sub(begin)
		b.childBuilds++
		if err != nil {
			b.childFailed = true
			return childFail("child %s: build failed; fix the child repository and rerun ./build.sh", entry)
		}
		fmt.Fprintln(b.stdout)
	}
	return nil
}

// workspaceChild returns the first declared child that the go.work workspace
// uses, or "".
func (b *builder) workspaceChild() (string, error) {
	if _, err := os.Lstat(filepath.Join(b.dir, registry)); err != nil {
		return "", nil
	}
	entries, err := b.childEntries()
	if err != nil {
		return "", err
	}
	type child struct{ entry, dir string }
	var children []child
	for _, entry := range entries {
		dir, err := physical(filepath.Join(b.dir, entry))
		if info, statErr := os.Stat(dir); err != nil || statErr != nil || !info.IsDir() {
			return "", fmt.Errorf("build: child %s is missing; clone the child repository at %s, or remove its line from %s", entry, entry, registry)
		}
		children = append(children, child{entry, dir})
	}
	if len(children) == 0 {
		return "", nil
	}
	work := b.workspaceFile()
	if work == "" {
		return "", nil
	}
	for _, use := range workspaceUses(work) {
		resolved, err := physical(use)
		if err != nil {
			continue
		}
		if info, err := os.Stat(resolved); err != nil || !info.IsDir() {
			continue
		}
		for _, c := range children {
			if strings.HasPrefix(resolved+"/", c.dir+"/") {
				return c.entry, nil
			}
		}
	}
	return "", nil
}

// workspaceFile returns the go.work file that go env GOWORK would name:
// $GOWORK when set, nothing when it is off, else the nearest go.work upward.
func (b *builder) workspaceFile() string {
	switch work := b.getenv("GOWORK"); work {
	case "off":
		return ""
	case "", "auto":
		dir, err := physical(b.dir)
		if err != nil {
			return ""
		}
		for {
			if info, err := os.Stat(filepath.Join(dir, "go.work")); err == nil && info.Mode().IsRegular() {
				return filepath.Join(dir, "go.work")
			}
			if dir == "/" {
				return ""
			}
			dir = filepath.Dir(dir)
		}
	default:
		if info, err := os.Stat(work); err == nil && info.Mode().IsRegular() {
			return work
		}
		return ""
	}
}

var (
	workComment = regexp.MustCompile(`^[[:space:]]*//`)
	workBlock   = regexp.MustCompile(`^[[:space:]]*use[[:space:]]*\(`)
	workEnd     = regexp.MustCompile(`^[[:space:]]*\)`)
)

// workspaceUses returns each directory that a go.work file uses, and none
// when it cannot read the file.
func workspaceUses(work string) []string {
	data, err := os.ReadFile(work)
	if err != nil {
		return nil
	}
	return usesIn(work, data)
}

// usesIn returns each directory that the go.work file work, whose content
// is data, uses.
func usesIn(work string, data []byte) []string {
	dir := filepath.Dir(work)
	var uses []string
	block := false
	for _, line := range lines(data) {
		fields := strings.Fields(line)
		switch {
		case workComment.MatchString(line):
			continue
		case workBlock.MatchString(line):
			block = true
			continue
		case block && workEnd.MatchString(line):
			block = false
			continue
		}
		path := ""
		if block && len(fields) > 0 {
			path = fields[0]
		} else if !block && len(fields) > 1 && fields[0] == "use" {
			path = fields[1]
		}
		if path = strings.ReplaceAll(path, `"`, ""); path == "" {
			continue
		}
		if !strings.HasPrefix(path, "/") {
			path = dir + "/" + path
		}
		uses = append(uses, path)
	}
	return uses
}
