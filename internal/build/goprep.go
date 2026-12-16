package build

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// goPrepUsage is the Go prep help, as prep_usage prints it.
const goPrepUsage = `prep vX.Y.Z "release message" [options]

Stages a release by bumping version constants, inserting a CHANGELOG row, and
deleting completed AC files, then prints the release command with the tree.

Flags:
  -h, -?, --help   show this help
  --dry-run, -n    print intended writes without modifying the working tree

Prints the canonical release command on success. Does not run the release
itself — present the printed command for the director to run.

Release message must be 80 bytes or fewer.
Release message must be one table-safe line.
`

// versionTarget is one file that Go prep bumps: a programVersion constant
// in cmd/<name>/main.go or the usage line of cmd/<name>/README.md.
type versionTarget struct{ path, kind string }

// utility is the name of the cmd/<name> folder that holds the target.
func (t versionTarget) utility() string { return filepath.Base(filepath.Dir(t.path)) }

// goPrepRun is the Go prep_run: its own temporary folder and signal handling
// from the start, every check before any write, then the dry run or the
// writes. A failed removal of the folder fails a prep that passed.
func (b *builder) goPrepRun(dry bool, version, message string) error {
	if isLink(filepath.Join(b.dir, "CHANGELOG.md")) {
		return b.fail("prep: CHANGELOG.md is a symbolic link; use a regular file for CHANGELOG.md")
	}
	root, err := b.releaseTempRoot("prep")
	if err != nil {
		return err
	}
	b.mu.Lock()
	dir, err := os.MkdirTemp(root, "gavel-go-prep.")
	if err == nil {
		b.owned = dir
	}
	b.mu.Unlock()
	if err != nil {
		fmt.Fprintln(b.stderr, "prep: create invocation-owned temporary directory failed")
		return errFailed
	}
	stop := b.trapSignalsAfterChild()
	b.setenv("TMPDIR", root)
	p := &prep{b: b, version: version, message: message, stripped: strings.TrimPrefix(version, "v")}
	err = p.goRun(dry, dir)
	if err != nil && p.writing {
		p.restoreHint()
	}
	if cleanupErr := b.cleanup(); err == nil && cleanupErr != nil {
		err = errFailed
	}
	stop()
	return err
}

// goRun is _prep_run_inner.
func (p *prep) goRun(dry bool, tmp string) error {
	b := p.b
	if !strictTag.MatchString(p.version) {
		return b.fail("prep: version must match strict vMAJOR.MINOR.PATCH: %s", awkQuote(p.version))
	}
	if !b.validMessage("prep", p.message) || b.childOverrides("prep") != nil {
		return errFailed
	}
	if err := b.ensureGitRepo("prep"); err != nil {
		return err
	}
	_, base, err := b.checkedHead("prep", true)
	if err != nil {
		return err
	}
	p.base = base
	if _, code := b.gitOut(true, nil, "rev-parse", "-q", "--verify", "refs/tags/"+p.version); code == 0 {
		return b.fail("prep: tag %s already exists", p.version)
	}
	if err := b.refuseNothing(base); err != nil {
		return err
	}
	if err := b.moduleMajor(p.version); err != nil {
		return err
	}
	// Go prep runs the bare identifier check before the plan.md check.
	for _, check := range []func() error{b.bareIDCheck, b.planCheck} {
		if err := check(); err != nil {
			if msg := err.Error(); msg != "" {
				fmt.Fprintln(b.stderr, msg)
			}
			return errFailed
		}
	}
	targets, warning, err := b.goVersionTargets("prep")
	if err != nil {
		return err
	}
	if warning != "" {
		fmt.Fprintln(b.stdout, warning)
	}
	// As for CHANGELOG.md, a write through a link could change a file that
	// the restore command cannot bring back.
	for _, t := range targets {
		if b.throughLink(t.path) {
			return b.fail("prep: %s is a symbolic link or sits under one; use a regular file for %s", b.rel(t.path), b.rel(t.path))
		}
	}
	if err := b.checkVersionPlan(targets, p.stripped); err != nil {
		return err
	}
	if err := b.checkReadmeUsage(targets, p.stripped); err != nil {
		return err
	}
	changelog := filepath.Join(b.dir, "CHANGELOG.md")
	if reason := b.changelogPrepReason(p.stripped, changelog); reason != "" {
		return b.fail("prep: detect CHANGELOG targets: %s", reason)
	}
	refs := acRefs(p.message)
	p.acfiles = b.findACFiles(refs)
	if err := b.checkACSelection(refs, p.acfiles); err != nil {
		return err
	}
	if dry {
		p.goDryRun(targets, changelog)
		return nil
	}
	if p.before, err = b.captureTree(tmp, "before.index", p.base, "prep"); err != nil {
		return err
	}
	required := []string{"CHANGELOG.md"}
	for _, t := range targets {
		required = append(required, b.rel(t.path))
	}
	for _, path := range p.acfiles {
		required = append(required, b.rel(path))
	}
	slices.Sort(required)
	p.required = slices.Compact(required)
	p.writing = true
	for _, t := range targets {
		if reason := b.bump(t, p.stripped); reason != "" {
			return b.fail("prep: bump %s: %s", t.path, reason)
		}
	}
	if reason := p.insertRow(changelog); reason != "" {
		return b.fail("prep: insert CHANGELOG row in %s: %s", changelog, reason)
	}
	if err := p.deleteACFiles(); err != nil {
		return err
	}
	if p.after, err = b.captureTree(tmp, "after.index", p.base, "prep"); err != nil {
		return err
	}
	if err := p.checkPlannedPaths(); err != nil {
		return err
	}
	if err := p.verifyResult(); err != nil {
		return err
	}
	for _, t := range targets {
		actual := ""
		if t.kind == "programVersion" {
			if actual, err = b.extractProgramVersion(t.path, ""); err != nil {
				return err
			}
		} else {
			actual = b.readmeUsageVersion(t.path, t.utility())
		}
		if actual != p.stripped || !stableSemver(actual) {
			return b.fail("prep: resulting %s in %s does not equal strict version %s", t.kind, t.path, p.stripped)
		}
	}
	for _, t := range targets {
		if t.kind == "readmeUsage" {
			fmt.Fprintf(b.stdout, "prep: verified README usage line in %s\n", b.rel(t.path))
		}
	}
	return p.report()
}

// rel is path relative to the repository root, as ${path#"$root"/} is.
func (b *builder) rel(path string) string {
	return strings.TrimPrefix(path, b.dir+string(filepath.Separator))
}

// throughLink reports whether path is a symbolic link or sits under one
// inside the repository.
func (b *builder) throughLink(path string) bool {
	root, err := filepath.EvalSymlinks(b.dir)
	if err != nil {
		return true
	}
	real, err := filepath.EvalSymlinks(path)
	return err != nil || real != filepath.Join(root, b.rel(path))
}

// ensureGitRepo is _ensure_git_repo.
func (b *builder) ensureGitRepo(prefix string) error {
	if out, _ := b.gitOut(true, nil, "rev-parse", "--is-inside-work-tree"); out == "true" {
		return nil
	}
	return b.fail("%s: not inside a Git work tree; run it from the repository", prefix)
}

// moduleMajor is _prep_validate_module_major: Go rejects a v2-or-later tag
// unless the module path ends in the matching /v<major> element. A
// repository without a module line passes.
func (b *builder) moduleMajor(version string) error {
	major, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	if major == "0" || major == "1" {
		return nil
	}
	path := goModule(b.dir, false)
	if path == "" || strings.HasSuffix(path, "/v"+major) {
		return nil
	}
	required := goModule(b.dir, true) + "/v" + major
	fmt.Fprintf(b.stderr, "prep: tag %s requires go.mod module path %s; go.mod declares %s\n", version, required, path)
	fmt.Fprintf(b.stderr, "  Go rejects a v%s tag unless the module path ends in /v%s\n", major, major)
	fmt.Fprintf(b.stderr, "  to release %s: set the go.mod module line to %s and update its imports\n", version, required)
	fmt.Fprintf(b.stderr, "  to keep %s: choose a v0 or v1 tag; go install %s/...@latest still resolves\n", path, path)
	return errFailed
}

// extractProgramVersion is _extract_program_version: the file's one
// programVersion as strict MAJOR.MINOR.PATCH. A failure prints its reason
// after prefix.
func (b *builder) extractProgramVersion(path, prefix string) (string, error) {
	_, version, _, err := b.readProgramVersion(path, prefix)
	return version, err
}

// readProgramVersion reads path once and returns its bytes with the checked
// version and its offset in them.
func (b *builder) readProgramVersion(path, prefix string) ([]byte, string, int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// awk names the file it cannot read.
		fmt.Fprintln(b.stderr, err)
		return nil, "", 0, errFailed
	}
	count, version, offset := programVersionAt(data)
	if count != 1 || !stableSemver(version) {
		fmt.Fprintf(b.stderr, "%s%s: declare one const programVersion as MAJOR.MINOR.PATCH with no leading zeroes, prerelease, or build metadata; found %d declaration(s), value %s\n",
			prefix, path, count, awkQuote(version))
		return nil, "", 0, errFailed
	}
	return data, version, offset, nil
}

// goVersionTargets is _prep_detect_version_targets: every utility's
// programVersion must be valid; then the primary cmd/<module base>/main.go, or
// a lone utility, is the target, with its README usage line when that line
// names the current version. It returns the targets in byte order and the
// warning that names the utilities it skips.
func (b *builder) goVersionTargets(prefix string) ([]versionTarget, string, error) {
	base := goModule(b.dir, true)
	base = base[strings.LastIndexByte(base, '/')+1:]
	entries, _ := os.ReadDir(filepath.Join(b.dir, "cmd"))
	var mains []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !isDir(filepath.Join(b.dir, "cmd", name)) {
			continue
		}
		path := filepath.Join(b.dir, "cmd", name, "main.go")
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			continue
		}
		if _, err := b.extractProgramVersion(path, prefix+": "); err != nil {
			return nil, "", err
		}
		mains = append(mains, path)
	}
	slices.Sort(mains)
	var primary string
	var secondaries []string
	if base != "" {
		for _, path := range mains {
			if path == filepath.Join(b.dir, "cmd", base, "main.go") {
				primary = path
			} else {
				secondaries = append(secondaries, path)
			}
		}
	}
	var targets []versionTarget
	warning := ""
	switch {
	case primary != "":
		targets = append(targets, versionTarget{primary, "programVersion"})
		if len(secondaries) > 0 {
			warning = fmt.Sprintf("primary cmd/%s/main.go bumped; %d secondary programVersion target(s) skipped (independent versioning, each utility owns its own version per its own AC). Skipped: %s",
				base, len(secondaries), strings.Join(secondaries, ", "))
		}
	case len(mains) == 1:
		targets = append(targets, versionTarget{mains[0], "programVersion"})
	case len(mains) > 1:
		hint := "no go.mod-derived primary cmd"
		if base != "" {
			hint = "no primary cmd/" + base + "/main.go"
		}
		warning = fmt.Sprintf("multi-utility repo detected (%d programVersion targets, %s): per-utility programVersion bumps skipped (each utility owns its own version per its own AC). Skipped: %s",
			len(mains), hint, strings.Join(mains, ", "))
	}
	// A bumped utility's README usage line moves with it, so the help probe
	// keeps matching after the bump.
	for _, t := range slices.Clone(targets) {
		readme := filepath.Join(b.dir, "cmd", t.utility(), "README.md")
		if info, err := os.Stat(readme); err != nil || !info.Mode().IsRegular() {
			continue
		}
		version, _ := b.extractProgramVersion(t.path, "")
		if b.readmeUsageLine(readme) == t.utility()+" v"+version {
			targets = append(targets, versionTarget{readme, "readmeUsage"})
		}
	}
	slices.SortFunc(targets, func(x, y versionTarget) int {
		return strings.Compare(x.path+"\t"+x.kind, y.path+"\t"+y.kind)
	})
	return targets, warning, nil
}

// readmeUsageLine is _readme_usage_line: the first line of the first text
// fence after a "### Usage" heading, or "".
func (b *builder) readmeUsageLine(path string) string {
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(b.stderr, err)
		return ""
	}
	state := 0
	for _, line := range changelogLines(data) {
		switch {
		case line == "### Usage":
			state = 1
		case state == 1 && line == "```text":
			state = 2
		case state == 2 && line == "```":
			return ""
		case state == 2:
			return line
		}
	}
	return ""
}

// readmeUsageVersion is _readme_usage_version: the version after
// "<utility> v" on the usage line, or "".
func (b *builder) readmeUsageVersion(path, utility string) string {
	version, ok := strings.CutPrefix(b.readmeUsageLine(path), utility+" v")
	if !ok {
		return ""
	}
	return version
}

// checkVersionPlan is _prep_validate_version_plan: each target holds a strict
// version that differs from the requested one.
func (b *builder) checkVersionPlan(targets []versionTarget, requested string) error {
	for _, t := range targets {
		current := ""
		if t.kind == "programVersion" {
			var err error
			if current, err = b.extractProgramVersion(t.path, "prep: "); err != nil {
				return err
			}
		} else {
			current = b.readmeUsageVersion(t.path, t.utility())
		}
		if !stableSemver(current) {
			return b.fail("prep: %s has invalid %s %s; require strict stable SemVer", t.path, t.kind, awkQuote(current))
		}
		if current == requested {
			return b.fail("prep: %s %s already equals requested version %s", t.path, t.kind, requested)
		}
	}
	return nil
}

// checkReadmeUsage is _prep_validate_readme_usage: a bumped utility's README
// usage line names its current or the requested version.
func (b *builder) checkReadmeUsage(targets []versionTarget, requested string) error {
	for _, t := range targets {
		if t.kind != "programVersion" {
			continue
		}
		name := t.utility()
		readme := filepath.Join(b.dir, "cmd", name, "README.md")
		if info, err := os.Stat(readme); err != nil || !info.Mode().IsRegular() {
			continue
		}
		current, _ := b.extractProgramVersion(t.path, "")
		line := b.readmeUsageLine(readme)
		if line != name+" v"+current && line != name+" v"+requested {
			return b.fail(`prep: cmd/%s/README.md '### Usage' text block must open with "%s v%s" (found "%s"); paste the plain help output there and retry`,
				name, name, current, line)
		}
	}
	return nil
}

// goDryRun is _prep_print_dry_run and _prep_emit_prep_command. As in Bash,
// a failed write does not fail the dry run.
func (p *prep) goDryRun(targets []versionTarget, changelog string) {
	var s strings.Builder
	s.WriteString("\n--- dry run (no writes) ---\nversion bumps:\n")
	for _, t := range targets {
		fmt.Fprintf(&s, "  %s → %s (%s)\n", t.path, p.stripped, t.kind)
	}
	fmt.Fprintf(&s, "CHANGELOG inserts:\n  %s: | %s | %s |\nAC deletions:\n", changelog, p.stripped, p.message)
	for _, file := range p.acfiles {
		fmt.Fprintf(&s, "  delete %s\n", file)
	}
	s.WriteString("--- end dry run ---\n")
	// As Bash's printf, a failed write prints its error and the dry run
	// still passes; the prep command is a write of its own.
	for _, text := range []string{s.String(), fmt.Sprintf("\nprep command:\n  ./build.sh prep %s %s\n", p.version, shellQuote(p.message))} {
		if _, err := fmt.Fprint(p.b.stdout, text); err != nil {
			fmt.Fprintln(p.b.stderr, err)
		}
	}
}

// bump is _prep_apply_version_bump: it writes version into the target in
// place and returns the reason it fails, or "".
func (b *builder) bump(t versionTarget, version string) string {
	var out []byte
	if t.kind == "readmeUsage" {
		name := t.utility()
		if !strings.HasPrefix(b.readmeUsageLine(t.path), name+" v") {
			return fmt.Sprintf("no '### Usage' text fence opening with %s v<version> in %s", name, t.path)
		}
		data, err := os.ReadFile(t.path)
		if err != nil {
			fmt.Fprintln(b.stderr, err)
			return "awk failed on " + t.path
		}
		// The awk rewrite: the first line in the first text fence after the
		// first "### Usage" heading, unless the fence is empty.
		state := 0
		for _, line := range changelogLines(data) {
			switch {
			case state == 0 && line == "### Usage":
				state = 1
			case state == 1 && line == "```text":
				state = 2
			case state == 2:
				if line != "```" {
					line = name + " v" + version
				}
				state = 3
			}
			out = append(out, line+"\n"...)
		}
	} else {
		// One read: the literal's offset applies to the bytes it came from.
		data, old, offset, err := b.readProgramVersion(t.path, "prep: ")
		if err != nil {
			return "cannot locate the version literal"
		}
		out = append(append(slices.Clone(data[:offset]), version...), data[offset+len(old):]...)
	}
	// Checked again just before the write, as insertRow does for the row.
	if b.throughLink(t.path) {
		return "symbolic link: " + t.path
	}
	if err := os.WriteFile(t.path, out, 0o666); err != nil {
		return "write failed: " + t.path
	}
	return ""
}
