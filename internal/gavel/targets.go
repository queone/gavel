package gavel

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/queone/gavel/internal/build/manifest"
)

func readFile(path string) (string, fs.FileMode, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", 0, err
	}
	if !info.Mode().IsRegular() {
		return "", 0, fmt.Errorf("%s: expected regular file", path)
	}
	data, err := os.ReadFile(path)
	return string(data), info.Mode().Perm(), err
}

func gitRoot(dir string) bool {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	a, err := os.Stat(strings.TrimSuffix(string(out), "\n"))
	if err != nil {
		return false
	}
	b, err := os.Stat(dir)
	return err == nil && os.SameFile(a, b)
}

// checkGit reads the index and worktree without refreshing the on-disk index.
// Status alone can omit ignored files and paths marked assume-unchanged or skip-worktree.
func (d destination) checkGit() error {
	name, err := filepath.Rel(d.root, d.path)
	if err != nil {
		return err
	}
	git := func(args ...string) ([]byte, error) {
		opts := []string{"--no-optional-locks", "-C", d.root}
		args = append(args, "--", name)
		return exec.Command("git", append(opts, args...)...).Output()
	}
	tracked, err := git("ls-files", "-v", "-z", "--error-unmatch")
	if err != nil || string(tracked) != "H "+name+"\x00" {
		return fmt.Errorf("%s: Git cannot verify a clean tracked file", d.path)
	}
	status, err := git("status", "--porcelain=v1", "--no-renames", "--untracked-files=no")
	if err != nil {
		return fmt.Errorf("%s: Git status failed: %w", d.path, err)
	}
	if len(status) > 0 {
		return fmt.Errorf("%s: uncommitted changes", d.path)
	}
	return nil
}

func listTargets(root string) ([]string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	mod, _, err := readFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.HasPrefix(mod, "module github.com/queone/gavel\n") || !gitRoot(root) {
		return nil, fmt.Errorf("--all requires the gavel module root")
	}
	paths := []string{root}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home := os.Getenv("HOME")
		if !filepath.IsAbs(home) {
			return paths, errors.New("HOME must be absolute")
		}
		base = filepath.Join(home, ".config")
	}
	if !filepath.IsAbs(base) {
		return paths, errors.New("XDG_CONFIG_HOME must be absolute")
	}
	path := filepath.Join(base, "gavel/adopters.txt")
	data, _, err := readFile(path)
	if err != nil {
		return paths, err
	}
	seen := map[string]bool{filepath.Base(root): true}
	var problems []error
	for line, name := range strings.Split(data, "\n") {
		name = strings.TrimSuffix(name, "\r")
		if strings.TrimSpace(name) == "" || seen[name] {
			continue
		}
		if name == "." || name == ".." || strings.ContainsAny(name, "/\x00") {
			problems = append(problems, fmt.Errorf("%s:%d: expected a sibling folder name", path, line+1))
			continue
		}
		seen[name] = true
		paths = append(paths, filepath.Join(filepath.Dir(root), name))
	}
	if len(paths) == 1 {
		problems = append(problems, fmt.Errorf("%s: no sibling names", path))
	}
	return paths, errors.Join(problems...)
}

func (p *projectCheck) children(dir string) ([]string, error) {
	path := filepath.Join(dir, p.folder.path(registry))
	data, mode, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lines := strings.Split(data, "\n")
	if lines[0] != string(p.folder)+"-children-v1" || !strings.HasSuffix(data, "\n") {
		return nil, fmt.Errorf("%s: invalid header or missing newline", path)
	}
	var result []string
	previous := ""
	for _, entry := range lines[1 : len(lines)-1] {
		if entry <= previous || filepath.IsAbs(entry) || filepath.Clean(entry) != entry || filepath.Base(entry) == ".." || entry == "." || strings.Contains(entry, "\\") || strings.IndexFunc(entry, unicode.IsControl) >= 0 {
			return nil, fmt.Errorf("%s: invalid or unsorted child %q", path, entry)
		}
		result = append(result, filepath.Join(dir, entry))
		previous = entry
	}
	if p.folder == formerFolder && p.command == "update" {
		data = currentFolder + data[len(formerFolder):]
		p.pending = append(p.pending, destination{change{path, data, mode, false}, dir})
	}
	return result, nil
}

// checkManifest refuses init or update unless the manifests at dir's root
// name stack, so the manifest alone names a project's stack. For a missing
// manifest it names the command that creates it.
func checkManifest(dir, stack, command string) error {
	found, err := manifest.Stack(dir)
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	if found == stack {
		return nil
	}
	if command == "init" {
		command += " " + stack
	}
	if found == doc {
		for _, m := range manifest.Files {
			if m.Stack != stack {
				continue
			}
			if _, err := os.Lstat(filepath.Join(dir, m.File)); err == nil {
				return fmt.Errorf("%s: %s is not a regular file; remove it, then in that folder run %s and rerun gavel %s", dir, m.File, m.Create, command)
			}
			return fmt.Errorf("%s: no %s; in that folder, run %s, then rerun gavel %s", dir, m.File, m.Create, command)
		}
	}
	for _, m := range manifest.Files {
		if m.Stack == found {
			return fmt.Errorf("%s: found %s, which names %s; run gavel init %s", dir, m.File, found, found)
		}
	}
	return fmt.Errorf("%s: cannot identify Go, Rust, Swift or DOC", dir)
}

func (r *run) stack(dir string) (string, error) {
	stack, err := manifest.Stack(dir)
	if err != nil {
		return "", fmt.Errorf("%s: %w", dir, err)
	}
	if stack != doc {
		return stack, nil
	}
	// With no manifest, a released script names its stack. From v0.48.0
	// every stack has the same build.sh, which names DOC, as gavel build
	// takes a folder with no manifest.
	s, _, err := readFile(filepath.Join(dir, script))
	if err == nil {
		var matched []string
		for _, lang := range stacks {
			if r.index.known("", "", source(lang, script), s) {
				matched = append(matched, lang)
			}
		}
		switch {
		case len(matched) == 1:
			return matched[0], nil
		case slices.Contains(matched, doc):
			return doc, nil
		case len(matched) > 1:
			return "", fmt.Errorf("%s: ambiguous build script", dir)
		}
	}
	return "", fmt.Errorf("%s: cannot identify Go, Rust, Swift or DOC", dir)
}
