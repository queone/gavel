package gavel

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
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

type run struct {
	version, command string
	index            catalog
	out, errOut      io.Writer
	status           int
	pending          []change
	seen             map[string]string
}

func (r *run) fail(err error) {
	fmt.Fprintln(r.errOut, err)
	r.status = 2
}

func (r *run) check(dir, stack, name, version string) string {
	key := source(stack, name)
	path := filepath.Join(dir, strings.TrimPrefix(strings.TrimPrefix(name, "starters/"), "child/"))
	data, err := render(masters, key, r.version)
	if err != nil {
		r.fail(err)
		return ""
	}
	if r.command == "init" {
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
		r.pending = append(r.pending, change{path, data, mode, true})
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
	if r.command == "drift" {
		if err != nil || boundaryErr != nil || prefix != want || (name == script && mode&0111 == 0) {
			fmt.Fprintln(r.out, "drift", path)
			r.status = max(r.status, 1)
		}
		return version
	}
	switch {
	case boundaryErr != nil:
		r.fail(fmt.Errorf("%s: %w", path, boundaryErr))
	case version != "" && versionBefore(r.version, version):
		r.fail(fmt.Errorf("%s: refusing downgrade from %s", path, version))
	case !r.index.known(version, r.version, key, prefix):
		r.fail(fmt.Errorf("%s: no matching released gavel file", path))
	default:
		targetMode := mode
		if name == script {
			targetMode |= 0111
		}
		if prefix != want || mode != targetMode {
			r.pending = append(r.pending, change{path, want + local, targetMode, false})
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
	guides := filepath.Join(dir, "govna")
	if info, err := os.Lstat(guides); err == nil {
		if !info.IsDir() {
			r.fail(fmt.Errorf("%s: expected directory", guides))
			return
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		r.fail(err)
		return
	}
	if stack == "" {
		var err error
		stack, err = r.stack(dir)
		if err != nil {
			r.fail(err)
			return
		}
	}
	version := r.check(dir, stack, contract, "")
	for _, name := range shared[1:] {
		r.check(dir, stack, name, version)
	}
	r.check(dir, stack, script, version)
	if r.command == "init" {
		for _, name := range starters {
			r.check(dir, stack, name, "")
		}
		r.check(dir, stack, ".gitignore", "")
	}
	dirs, err := children(dir)
	if err != nil {
		r.fail(err)
		return
	}
	if len(dirs) > 0 {
		r.check(dir, stack, guide, version)
	}
	if r.command == "init" {
		return
	}
	for _, d := range dirs {
		if r.enter(d, stack) {
			r.check(d, stack, child, version)
			r.check(d, stack, script, version)
		}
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
		if len(args) != 1 || (args[0] != "go" && args[0] != "rust") {
			r.fail(errors.New("expected init go or init rust"))
			return
		}
		r.project(root, args[0])
	case "update", "drift":
		if r.command == "drift" {
			fmt.Fprintln(r.out, "Checking against gavel", r.version)
		}
		if len(args) == 0 {
			args = []string{"."}
		}
		if len(args) == 1 && (args[0] == "--all" || args[0] == "-a") {
			args, err = listTargets(root)
			if err != nil {
				r.fail(err)
			}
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
	for _, c := range r.pending {
		if err := c.apply(); err != nil {
			r.fail(fmt.Errorf("%s: %w", c.path, err))
			return
		}
	}
}

// Run checks every selected project before applying any pending writes.
func Run(version string, args []string, out, errOut io.Writer) int {
	r := run{version: version, command: args[0], index: releases(), out: out, errOut: errOut, seen: map[string]string{}}
	r.execute(args[1:])
	return r.status
}
