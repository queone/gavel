package gavel

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type change struct {
	path, data string
	mode       fs.FileMode
	create     bool
}

func (c change) apply() error {
	dir := filepath.Dir(c.path)
	if c.create {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	f, err := os.CreateTemp(dir, ".gavel-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(c.data)
	if err == nil {
		err = f.Chmod(c.mode)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if c.create {
		return os.Link(f.Name(), c.path)
	}
	return os.Rename(f.Name(), c.path)
}

type destination struct {
	change
	root string
}

// Each parent and its children share one identity, even in a multi-path update.
type projectCheck struct {
	folder layout
	*run
	// install is set when update finds a new repository: it then writes what init writes.
	install     bool
	identity    *destination
	textChanged bool
}

// steps holds what update leaves to the agent in one root.
type steps struct {
	root  string
	items []string
}

type run struct {
	version, command string
	index            catalog
	out, errOut      io.Writer
	status           int
	pending          []destination
	moves            []string
	seen             map[string]string
	byHand           []steps
}

func (r *run) fail(err error) {
	fmt.Fprintln(r.errOut, err)
	r.status = 2
}

// mayBeGovna adds one line to an update refusal in a root with the former
// guide folder. The binary holds no Govna fingerprints, so it cannot say more.
func (r *projectCheck) mayBeGovna(dir string) {
	if r.command == "update" && r.folder == formerFolder {
		fmt.Fprintf(r.errOut, "%s: this project may be on Govna; follow \"Moving from Govna\" in the README.md of gavel\n", dir)
	}
}

func (r *projectCheck) check(dir, stack, name, version string) string {
	key := source(stack, name)
	path := filepath.Join(dir, strings.TrimPrefix(strings.TrimPrefix(r.folder.path(name), "starters/"), "child/"))
	data, err := render(masters, key, r.version)
	if err != nil {
		r.fail(err)
		return ""
	}
	if r.command == "init" || r.install {
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = fmt.Errorf("%s already exists", path)
			}
			r.fail(err)
			return ""
		}
		mode := fs.FileMode(0644)
		if name == script {
			mode = 0755
		}
		r.pending = append(r.pending, destination{change{path, data, mode, true}, dir})
		return ""
	}
	old, mode, err := readFile(path)
	if err != nil && !(r.command == "drift" && errors.Is(err, fs.ErrNotExist)) {
		r.fail(err)
		return ""
	}
	prefix, local, boundaryErr := split(name, old)
	want, _, splitErr := split(name, data)
	if splitErr != nil {
		r.fail(splitErr)
		return ""
	}
	if name == contract {
		version = installedVersion(prefix)
	}
	known := r.index.known(version, r.version, r.folder.path(key), prefix)
	older := version != "" && versionBefore(version, r.version)
	// Compare the complete released prefix before discounting its version token.
	identityOnly := name == contract && older && known &&
		strings.Replace(prefix, "`gavel` "+version+" owns ", "`gavel` "+r.version+" owns ", 1) == want
	if r.command == "drift" {
		invalid := older && !known
		if err != nil || boundaryErr != nil || invalid || (prefix != want && !identityOnly) || (name == script && mode&0111 == 0) {
			fmt.Fprintln(r.out, "drift", path)
			r.status = max(r.status, 1)
		}
		return version
	}
	switch {
	case boundaryErr != nil:
		r.fail(fmt.Errorf("%s: %w", path, boundaryErr))
		if name == contract {
			r.mayBeGovna(dir)
		}
	case version != "" && versionBefore(r.version, version):
		r.fail(fmt.Errorf("%s: refusing downgrade from %s", path, version))
	case !known:
		r.fail(fmt.Errorf("%s: no matching released gavel file", path))
		if name == contract {
			r.mayBeGovna(dir)
		}
	default:
		targetMode := mode
		if name == script {
			targetMode |= 0111
		}
		if prefix != want || mode != targetMode {
			file := destination{change{path, want + local, targetMode, false}, dir}
			if identityOnly {
				r.identity = &file
			} else {
				r.textChanged = r.textChanged || prefix != want
				r.pending = append(r.pending, file)
			}
		}
	}
	return version
}

func (r *run) enter(dir, role string) bool {
	info, err := os.Lstat(dir)
	if err != nil {
		r.fail(err)
		return false
	}
	if !info.IsDir() {
		r.fail(fmt.Errorf("%s: expected directory", dir))
		return false
	}
	if r.command != "drift" && !gitRoot(dir) {
		r.fail(fmt.Errorf("%s: expected Git root", dir))
		return false
	}
	if old, ok := r.seen[dir]; ok {
		if old != role {
			r.fail(fmt.Errorf("%s: conflicting roles", dir))
		}
		return false
	}
	r.seen[dir] = role
	return true
}

func (r *run) project(dir, stack string) {
	if !r.enter(dir, "parent") {
		return
	}
	folder, err := projectLayout(dir)
	if err != nil {
		r.fail(err)
		return
	}
	p := projectCheck{run: r, folder: folder}
	// A root with no agreement is a new repository, where update does what init does.
	if _, err := os.Lstat(filepath.Join(dir, contract)); r.command == "update" && errors.Is(err, fs.ErrNotExist) {
		p.install = true
	}
	install := r.command == "init" || p.install
	if folder == formerFolder {
		old := filepath.Join(dir, formerFolder)
		switch {
		case install:
			r.fail(fmt.Errorf("%s: existing layout, migrate before installing", old))
			return
		case r.command == "drift":
			fmt.Fprintln(r.out, "drift", old)
			r.status = max(r.status, 1)
		case r.command == "update":
			r.moves = append(r.moves, dir)
		}
	}
	if stack == "" {
		var err error
		if p.install {
			stack, err = newStack(dir)
		} else {
			stack, err = r.stack(dir)
		}
		if err != nil {
			r.fail(err)
			p.mayBeGovna(dir)
			return
		}
	}
	if r.command == "init" || r.command == "update" {
		if err := checkManifest(dir, stack, r.command); err != nil {
			r.fail(err)
			return
		}
	}
	version := p.check(dir, stack, contract, "")
	for _, name := range owned(stack)[1:] {
		p.check(dir, stack, name, version)
	}
	p.check(dir, stack, script, version)
	if install {
		for _, name := range initial(stack) {
			p.check(dir, stack, name, "")
		}
		p.check(dir, stack, ".gitignore", "")
	}
	if r.command == "update" {
		var items []string
		if p.install {
			items = append(items, rulesStep)
		}
		if stack != doc && droppedLabel(filepath.Join(dir, "history.md")) {
			items = append(items, trimRequest)
		}
		if len(items) > 0 {
			r.byHand = append(r.byHand, steps{dir, items})
		}
	}
	// A documentation repository has no children, so its list is not read.
	var dirs []string
	if stack != doc {
		dirs, err = p.children(dir)
		if err != nil {
			r.fail(err)
			return
		}
	}
	if len(dirs) > 0 {
		p.check(dir, stack, guide, version)
	}
	if install {
		return
	}
	for _, d := range dirs {
		if r.enter(d, stack) {
			p.check(d, stack, child, version)
			p.check(d, stack, script, version)
		}
	}
	if p.textChanged && p.identity != nil {
		r.pending = append(r.pending, *p.identity)
	}
}

func (r *run) execute(args []string) {
	root, err := os.Getwd()
	if err != nil {
		r.fail(err)
		return
	}
	if r.command == "init" || r.command == "update" {
		h, err := fingerprints(masters, r.version)
		if err != nil || !maps.Equal(h, r.index[r.version]) {
			r.fail(errors.New("embedded files do not match " + r.version))
			return
		}
	}
	switch r.command {
	case "init":
		if len(args) != 1 || !slices.Contains(stacks, args[0]) {
			r.fail(errors.New("expected init go, init rust, init swift or init doc"))
			return
		}
		r.project(root, args[0])
	case "update", "drift":
		if r.command == "drift" && (slices.Contains(args, "--all") || slices.Contains(args, "-a")) {
			r.fail(errors.New("gavel drift --all is gone; run gavel drift in each project"))
			return
		}
		if r.command == "drift" {
			fmt.Fprintln(r.out, "Checking against gavel", Label(r.version))
		}
		if len(args) == 0 {
			args = []string{"."}
		}
		for _, arg := range args {
			if arg == "" || strings.HasPrefix(arg, "-") {
				r.fail(fmt.Errorf("invalid path or option %q", arg))
				continue
			}
			dir, err := filepath.Abs(arg)
			if err != nil {
				r.fail(err)
				continue
			}
			r.project(dir, "")
		}
	default:
		r.fail(fmt.Errorf("unknown command %q", r.command))
	}
	if r.status != 0 {
		return
	}
	if r.command == "update" {
		for _, root := range r.moves {
			if err := r.checkMove(root); err != nil {
				r.fail(err)
			}
		}
		for _, c := range r.pending {
			// A file that an install creates has no tracked copy to check.
			if c.create {
				continue
			}
			if err := c.checkGit(); err != nil {
				r.fail(err)
			}
		}
		if r.status != 0 {
			return
		}
	}
	for _, root := range r.moves {
		if err := r.move(root); err != nil {
			r.fail(err)
			return
		}
	}
	for _, c := range r.pending {
		if err := c.apply(); err != nil {
			r.fail(fmt.Errorf("%s: %w", c.path, err))
			return
		}
	}
	for _, s := range r.byHand {
		fmt.Fprintf(r.out, "%s: finish by hand:\n", s.root)
		for i, item := range s.items {
			fmt.Fprintf(r.out, "%d. %s\n", i+1, strings.ReplaceAll(item, "\n", "\n   "))
		}
	}
}

// Run checks every selected project before applying any pending writes.
func Run(version string, args []string, out, errOut io.Writer) int {
	r := run{version: version, command: args[0], index: releases(), out: out, errOut: errOut, seen: map[string]string{}}
	r.execute(args[1:])
	return r.status
}
