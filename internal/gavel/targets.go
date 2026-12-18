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

// newStack names the stack of a new repository from its root manifest. With
// no manifest it refuses, since only gavel init doc starts a DOC project.
func newStack(dir string) (string, error) {
	stack, err := manifest.Stack(dir)
	if err != nil {
		return "", fmt.Errorf("%s: %w", dir, err)
	}
	if stack != doc {
		return stack, nil
	}
	var create []string
	for _, m := range manifest.Files {
		if m.Stack != "go" {
			create = append(create, m.Create)
		}
	}
	return "", fmt.Errorf("%s: no AGENTS.md and no manifest; in that folder, for a Go project run %s; for Rust or Swift run %s, then rerun gavel update; for a documentation-only project run gavel init doc",
		dir, initGo, strings.Join(create, " or "))
}

// initGo is the one command that starts a Go project: init creates go.mod.
const initGo = "gavel init go <module-path>"

// checkNoModule refuses init go MODULE-PATH unless the root holds no entry
// named go.mod, of any type, and no manifest of another stack: Go creates
// the file, as init creates each of its own.
func checkNoModule(dir string) error {
	found, err := manifest.Stack(dir)
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	path := filepath.Join(dir, "go.mod")
	_, err = os.Lstat(path)
	switch {
	case found == "go":
		return fmt.Errorf("%s already exists; run gavel init go with no module path", path)
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return err
	case err == nil || found != doc:
		// An entry that is no manifest, or the manifest of another stack.
		return checkManifest(dir, "go", "init")
	}
	return nil
}

// modInit creates go.mod with Go itself, which picks the go line and judges
// the module path. It runs after every check of the run and before any write.
func modInit(dir, module string) error {
	tool, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("%s: gavel cannot create go.mod: %w", dir, err)
	}
	cmd := exec.Command(tool, "mod", "init", module)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: go mod init %s: %w\n%s", dir, module, err, strings.TrimRight(string(out), "\n"))
	}
	stack, err := manifest.Stack(dir)
	if err == nil && stack != "go" {
		err = fmt.Errorf("go mod init %s left no regular go.mod", module)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	return nil
}

func children(dir string) ([]string, error) {
	path := filepath.Join(dir, registry)
	data, _, err := readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lines := strings.Split(data, "\n")
	if lines[0] != currentFolder+"-children-v1" || !strings.HasSuffix(data, "\n") {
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
	return result, nil
}

// checkManifest refuses init or update unless the manifests at dir's root
// name stack, so the manifest alone names a project's stack. For a missing
// manifest it names the command that creates it, which for init go is init
// itself with a module path.
func checkManifest(dir, stack, command string) error {
	found, err := manifest.Stack(dir)
	if err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	if found == stack {
		return nil
	}
	byInit := command == "init" && stack == "go"
	if command == "init" {
		command += " " + stack
	}
	if found == doc {
		for _, m := range manifest.Files {
			if m.Stack != stack {
				continue
			}
			_, err := os.Lstat(filepath.Join(dir, m.File))
			switch {
			case err == nil && byInit:
				return fmt.Errorf("%s: %s is not a regular file; remove it, then in that folder run %s", dir, m.File, initGo)
			case err == nil:
				return fmt.Errorf("%s: %s is not a regular file; remove it, then in that folder run %s and rerun gavel %s", dir, m.File, m.Create, command)
			case byInit:
				return fmt.Errorf("%s: no %s; in that folder, run %s", dir, m.File, initGo)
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
