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
	// from names a file that apply first renames to path.
	from string
}

// Each parent and its children share one identity, even in a multi-path update.
type projectCheck struct {
	*run
	// install is set when update finds a new repository: it then writes what init writes.
	install     bool
	identity    *destination
	textChanged bool
}

// steps holds what init or update leaves to the agent in one root.
type steps struct {
	root  string
	items []string
}

type run struct {
	version, command string
	// module is the module path of init go MODULE-PATH, which creates go.mod.
	module      string
	index       catalog
	out, errOut io.Writer
	status      int
	pending     []destination
	seen        map[string]string
	byHand      []steps
}

func (r *run) fail(err error) {
	fmt.Fprintln(r.errOut, err)
	r.status = 2
}

// nameBlank and stackBlank are the blanks that a starter leaves for the
// project, and that the build refuses in a root file.
const nameBlank, stackBlank = "<repository name>", "<stack or platform>"

// stackTitle names a code stack as a new arch.md states it.
var stackTitle = map[string]string{"go": "Go", "rust": "Rust", "swift": "Swift"}

// folderName is the name of the root folder dir, for a starter's name blank.
// It is empty when the root has no folder name, and when the name holds a line
// break or a blank, since the build would refuse the blank it carries.
func folderName(dir string) string {
	name := filepath.Base(dir)
	if name == "." || name == string(filepath.Separator) || strings.ContainsAny(name, "\r\n") ||
		strings.Contains(name, nameBlank) || strings.Contains(name, stackBlank) {
		return ""
	}
	return name
}

// fill puts the root folder's name and the stack in a starter's blanks. A
// blank with no value stays as it is, and the build then names it.
func fill(data, dir, stack string) string {
	if name := folderName(dir); name != "" {
		data = strings.ReplaceAll(data, nameBlank, name)
	}
	if title := stackTitle[stack]; title != "" {
		data = strings.ReplaceAll(data, stackBlank, title)
	}
	return data
}

func (r *projectCheck) check(dir, stack, name, version string) string {
	key := source(stack, name)
	path := filepath.Join(dir, strings.TrimPrefix(strings.TrimPrefix(name, "starters/"), "child/"))
	data, err := render(masters, key, r.version)
	if err != nil {
		r.fail(err)
		return ""
	}
	if r.command == "init" || r.install {
		if strings.HasPrefix(name, "starters/") {
			data = fill(data, dir, stack)
		}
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
		r.pending = append(r.pending, destination{change: change{path, data, mode, true}, root: dir})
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
	older := version != "" && versionBefore(version, r.version)
	// gavel owns the prefix, so only the current render counts. An older
	// version token alone is not a change of text.
	identityOnly := name == contract && older &&
		strings.Replace(prefix, "`gavel` "+version+" owns ", "`gavel` "+r.version+" owns ", 1) == want
	if r.command == "drift" {
		unread := name == contract && older && versionBefore(version, firstRead)
		if err != nil || boundaryErr != nil || unread || (prefix != want && !identityOnly) || (name == script && mode&0111 == 0) {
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
	case name == contract && version == "":
		r.fail(fmt.Errorf("%s: names no gavel release", path))
	case name == contract && versionBefore(version, firstRead):
		r.fail(fmt.Errorf("%s: names %s, a release before %s, which this gavel cannot update", path, version, firstRead))
	default:
		targetMode := mode
		if name == script {
			targetMode |= 0111
		}
		if prefix != want || mode != targetMode {
			file := destination{change: change{path, want + local, targetMode, false}, root: dir}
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

// moveBacklog adds the move of dir's plan.md to backlog.md, a rename that then
// renames the title line, and reports whether it did. With both files an update
// stops; an install reports backlog.md as an existing starter.
func (p *projectCheck) moveBacklog(dir string, install bool) bool {
	old, backlog := filepath.Join(dir, "plan.md"), filepath.Join(dir, "backlog.md")
	data, mode, err := readFile(old)
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}
	if err != nil {
		p.fail(err)
		return false
	}
	if _, err := os.Lstat(backlog); !errors.Is(err, fs.ErrNotExist) {
		switch {
		case err != nil:
			p.fail(err)
		case !install:
			p.fail(fmt.Errorf("%s: backlog.md and plan.md both exist; merge all of plan.md into backlog.md, "+
				"keeping every section and the higher Highest IE number used, then remove plan.md", dir))
		}
		return false
	}
	text := data
	first, _, _ := strings.Cut(text, "\n")
	if strings.HasPrefix(first, "# ") && strings.HasSuffix(first, " Plan") {
		text = strings.TrimSuffix(first, " Plan") + " Backlog" + text[len(first):]
	}
	p.pending = append(p.pending, destination{change{backlog, text, mode, false}, dir, old})
	return true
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
	if err := guideFolder(dir); err != nil {
		r.fail(err)
		return
	}
	p := projectCheck{run: r}
	// A root with no agreement is a new repository, where update does what init does.
	if _, err := os.Lstat(filepath.Join(dir, contract)); r.command == "update" && errors.Is(err, fs.ErrNotExist) {
		p.install = true
	}
	install := r.command == "init" || p.install
	if stack == "" {
		var err error
		if p.install {
			stack, err = newStack(dir)
		} else {
			stack, err = r.stack(dir)
		}
		if err != nil {
			r.fail(err)
			return
		}
	}
	if r.command == "init" || r.command == "update" {
		// With a module path, init creates the manifest that it otherwise requires.
		var err error
		if r.module != "" {
			err = checkNoModule(dir)
		} else {
			err = checkManifest(dir, stack, r.command)
		}
		if err != nil {
			r.fail(err)
			return
		}
	}
	version := p.check(dir, stack, contract, "")
	for _, name := range owned(stack)[1:] {
		p.check(dir, stack, name, version)
	}
	p.check(dir, stack, script, version)
	// gavel moves the former plan.md to backlog.md, until every project has moved.
	moved := r.command != "drift" && p.moveBacklog(dir, install)
	if install {
		for _, name := range initial(stack) {
			if moved && name == backlogStarter {
				continue
			}
			p.check(dir, stack, name, "")
		}
		p.check(dir, stack, ".gitignore", "")
	}
	// Init and an update that installs make the same install, and print the same steps.
	var items []string
	if install {
		items = append(items, agreementStep, rulesStep)
	}
	if moved {
		items = append(items, backlogStep)
	}
	if len(items) > 0 {
		r.byHand = append(r.byHand, steps{dir, items})
	}
	// A documentation repository has no children, so its list is not read.
	var dirs []string
	if stack != doc {
		var err error
		dirs, err = children(dir)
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
		switch {
		case len(args) == 2 && args[0] == "go":
			if args[1] == "" || strings.HasPrefix(args[1], "-") {
				r.fail(fmt.Errorf("invalid module path %q", args[1]))
				return
			}
			r.module = args[1]
		case len(args) != 1 || !slices.Contains(stacks, args[0]):
			r.fail(errors.New("expected init go [MODULE-PATH], init rust, init swift or init doc"))
			return
		}
		r.project(root, args[0])
	case "update", "drift":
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
		for _, c := range r.pending {
			// A file that an install creates, or that a move brings, has no
			// tracked copy to check.
			if c.create || c.from != "" {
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
	if r.module != "" {
		if err := modInit(root, r.module); err != nil {
			r.fail(err)
			return
		}
	}
	for _, c := range r.pending {
		var err error
		if c.from != "" {
			err = os.Rename(c.from, c.path)
		}
		if err == nil {
			err = c.apply()
		}
		if err != nil {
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
