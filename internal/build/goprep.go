package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

// versionTarget is one file that prep bumps. In Go it is a programVersion
// constant in cmd/<name>/main.go, the usage line of cmd/<name>/README.md, or
// the usage line of the root README.md. A lone Rust or Swift utility has its
// PROGRAM_VERSION or programVersion declaration, the helpUsage line of its
// README.md as the help check reads it, and the root README.md. name is the
// utility that the target belongs to.
type versionTarget struct{ path, kind, name string }

// utility is the name of the target's utility.
func (t versionTarget) utility() string { return t.name }

// helpUsage reads a README as the help check does: the first line of the
// first text block after a "### Usage" heading. It returns that line, and
// when the line is "<utility> v<version>" the version and its offset in data.
func helpUsage(data []byte, utility string) (version string, offset int, line string) {
	state, pos := 0, 0
	for raw := range strings.SplitAfterSeq(string(data), "\n") {
		start := pos
		pos += len(raw)
		text := strings.TrimSuffix(raw, "\n")
		switch {
		case text == "### Usage":
			state = 1
		case state == 1 && text == "```text":
			state = 2
		case state == 2 && text == "```":
			return "", 0, ""
		case state == 2:
			version, ok := strings.CutPrefix(text, utility+" v")
			if !ok {
				return "", 0, text
			}
			return version, start + len(utility) + 2, text
		}
	}
	return "", 0, ""
}

// declaration reads the version declaration of a target: its bytes, the
// version and the version's offset in them. A failure prints its reason.
func (b *builder) declaration(t versionTarget) ([]byte, string, int, error) {
	switch b.stack {
	case "rust":
		bin := rustBin{name: t.name, path: b.rel(t.path)}
		if err := b.readVersion(&bin); err != nil {
			fmt.Fprintln(b.stderr, err)
			return nil, "", 0, errFailed
		}
		data, err := os.ReadFile(t.path)
		if err != nil {
			fmt.Fprintln(b.stderr, err)
			return nil, "", 0, errFailed
		}
		// readVersion found exactly one declaration.
		offset := 0
		for line := range strings.SplitAfterSeq(string(data), "\n") {
			if m := versionDecl.FindStringSubmatchIndex(line); m != nil && line[m[6]:m[7]] == bin.version {
				return data, bin.version, offset + m[6], nil
			}
			offset += len(line)
		}
		fmt.Fprintf(b.stderr, "prep: %s changed while prep read it\n", b.rel(t.path))
		return nil, "", 0, errFailed
	case "swift":
		product := swiftProduct{name: t.name, version: b.rel(t.path)}
		if err := b.swiftVersion(&product); err != nil {
			fmt.Fprintln(b.stderr, err)
			return nil, "", 0, errFailed
		}
		data, err := readRegular(t.path)
		const prefix = `let programVersion = "`
		if err != nil || !strings.HasPrefix(string(data), prefix+product.version+`"`) {
			fmt.Fprintf(b.stderr, "prep: %s changed while prep read it\n", b.rel(t.path))
			return nil, "", 0, errFailed
		}
		return data, product.version, len(prefix), nil
	}
	return b.readProgramVersion(t.path, "prep: ")
}

// usageVersion returns the version on the usage line of a README target, or
// "". The root README has a reader of its own, and a helpUsage target the
// help check's.
func (b *builder) usageVersion(t versionTarget) string {
	if t.kind == "helpUsage" {
		data, err := os.ReadFile(t.path)
		if err != nil {
			return ""
		}
		version, _, _ := helpUsage(data, t.name)
		return version
	}
	if t.path != filepath.Join(b.dir, "README.md") {
		return b.readmeUsageVersion(t.path, t.name)
	}
	data, err := os.ReadFile(t.path)
	if err != nil {
		return ""
	}
	version, _ := rootUsage(data, t.name)
	return version
}

// atxHeading is a Markdown heading line that starts with number signs.
// underline is a line of only equal signs or only hyphens: right after a line
// of text it makes that line a heading, and after a blank line it is a rule.
var (
	atxHeading = regexp.MustCompile(`^ {0,3}#{1,6}([ \t]|$)`)
	underline  = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
)

// rootUsage reads a root README. It returns the version on the first line of
// the first text block in the "### Usage" section, and that version's offset
// in data, when the line is "<utility> v<version>"; otherwise "". The section
// ends at the next heading, so help text that another section shows is no
// usage line. A heading inside a fenced block is no heading. The text block
// is the first fenced block marked text, whatever its fence, and a line may
// end with a carriage return. It reads plain Markdown as the starters and the
// guides write it, and no rarer form, such as an indented fence, a heading
// with closing number signs, or a comment.
func rootUsage(data []byte, utility string) (string, int) {
	var block fenced
	usage, text, prose, offset := false, false, false, 0
	for line := range strings.SplitAfterSeq(string(data), "\n") {
		start := offset
		offset += len(line)
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if text {
			version, ok := strings.CutPrefix(line, utility+" v")
			if !ok {
				return "", 0
			}
			return version, start + len(utility) + 2
		}
		inside := block.mark != 0
		if block.step(line) {
			// The label is what follows the fence's own run of marks.
			_, n, _, _ := fence(line)
			text = usage && !inside && strings.TrimSpace(strings.TrimLeft(line, " \t")[n:]) == "text"
			prose = false
			continue
		}
		if inside {
			continue
		}
		ruled := underline.MatchString(line)
		ends := atxHeading.MatchString(line) || prose && ruled
		prose = !ends && !ruled && strings.TrimSpace(line) != ""
		if !ends {
			continue
		}
		if usage {
			return "", 0
		}
		usage = line == "### Usage"
	}
	return "", 0
}

// goPlan is Go prep's part of the checks before any write: the module path
// fits the version's major, and each version target is a regular file with a
// strict version that differs from the requested one.
func (p *prep) goPlan() error {
	b := p.b
	if err := b.moduleMajor(p.version); err != nil {
		return err
	}
	targets, warning, err := b.goVersionTargets("prep")
	if err != nil {
		return err
	}
	if warning != "" {
		if err := b.say(warning + "\n"); err != nil {
			return err
		}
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
	p.targets = targets
	return nil
}

// goVerify checks, after the writes, that each version target holds the
// requested version, and names each README usage line it verified. A Rust
// or Swift declaration that prep left must still hold it too: a change before
// the saved tree would pass the path check.
func (p *prep) goVerify() error {
	b := p.b
	targets := p.targets
	if p.held != nil {
		targets = append(slices.Clone(targets), *p.held)
	}
	for _, t := range targets {
		actual := ""
		var err error
		switch {
		case t.kind == "readmeUsage" || t.kind == "helpUsage":
			actual = b.usageVersion(t)
		case b.stack == "go":
			actual, err = b.extractProgramVersion(t.path, "")
		default:
			_, actual, _, err = b.declaration(t)
		}
		if err != nil {
			return err
		}
		if actual != p.stripped || !stableSemver(actual) {
			return b.fail("prep: resulting %s in %s does not equal strict version %s", t.kind, t.path, p.stripped)
		}
	}
	for _, t := range p.targets {
		if t.kind == "readmeUsage" || t.kind == "helpUsage" {
			if err := b.say(fmt.Sprintf("prep: verified README usage line in %s\n", b.rel(t.path))); err != nil {
				return err
			}
		}
	}
	return nil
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
		targets = append(targets, versionTarget{primary, "programVersion", base})
		if len(secondaries) > 0 {
			warning = fmt.Sprintf("primary cmd/%s/main.go bumped; %d secondary programVersion target(s) skipped (independent versioning, each utility owns its own version per its own AC). Skipped: %s",
				base, len(secondaries), strings.Join(secondaries, ", "))
		}
	case len(mains) == 1:
		targets = append(targets, versionTarget{mains[0], "programVersion", filepath.Base(filepath.Dir(mains[0]))})
	case len(mains) > 1:
		hint := "no go.mod-derived primary cmd"
		if base != "" {
			hint = "no primary cmd/" + base + "/main.go"
		}
		warning = fmt.Sprintf("multi-utility repo detected (%d programVersion targets, %s): per-utility programVersion bumps skipped (each utility owns its own version per its own AC). Skipped: %s",
			len(mains), hint, strings.Join(mains, ", "))
	}
	// A bumped utility's README usage line moves with it, so the help probe
	// keeps matching after the bump. So does the usage line of a root README
	// that shows the utility's help.
	for _, t := range slices.Clone(targets) {
		version, _ := b.extractProgramVersion(t.path, "")
		readme := filepath.Join(b.dir, "cmd", t.name, "README.md")
		if info, err := os.Stat(readme); err == nil && info.Mode().IsRegular() && b.readmeUsageLine(readme) == t.name+" v"+version {
			targets = append(targets, versionTarget{readme, "readmeUsage", t.name})
		}
		root := versionTarget{filepath.Join(b.dir, "README.md"), "readmeUsage", t.name}
		if info, err := os.Stat(root.path); err == nil && info.Mode().IsRegular() && version != "" && b.usageVersion(root) == version {
			targets = append(targets, root)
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
// version that differs from the requested one. A programVersion above the
// requested version also stops prep, which would write the lower one over it.
func (b *builder) checkVersionPlan(targets []versionTarget, requested string) error {
	for _, t := range targets {
		current := ""
		if t.kind == "programVersion" {
			var err error
			if current, err = b.extractProgramVersion(t.path, "prep: "); err != nil {
				return err
			}
		} else {
			current = b.usageVersion(t)
		}
		if !stableSemver(current) {
			return b.fail("prep: %s has invalid %s %s; require strict stable SemVer", t.path, t.kind, awkQuote(current))
		}
		if current == requested {
			return b.fail("prep: %s %s already equals requested version %s", t.path, t.kind, requested)
		}
		if t.kind == "programVersion" && lowerVersion(requested, current) {
			// A lower programVersion alone fails the README usage check, and one
			// equal to the requested version fails the check above.
			lower := "first lower programVersion there"
			readme := filepath.Join(filepath.Dir(t.path), "README.md")
			if info, err := os.Stat(readme); err == nil && info.Mode().IsRegular() {
				lower += ", and the usage line in " + b.rel(readme) + ","
			}
			return b.fail("prep: v%s is below programVersion %s in %s; use a version above v%s, or %s below %s",
				requested, current, b.rel(t.path), current, lower, requested)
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

// bump is _prep_apply_version_bump: it writes version into the target in
// place and returns the reason it fails, or "".
func (b *builder) bump(t versionTarget, version string) string {
	var out []byte
	if t.kind == "helpUsage" {
		// Only the version changes, as in the root README.
		data, err := os.ReadFile(t.path)
		if err != nil {
			fmt.Fprintln(b.stderr, err)
			return "cannot read " + t.path
		}
		old, offset, _ := helpUsage(data, t.name)
		if old == "" {
			return fmt.Sprintf("no '### Usage' text fence opening with %s v<version> in %s", t.name, t.path)
		}
		out = append(append(slices.Clone(data[:offset]), version...), data[offset+len(old):]...)
	} else if t.kind == "readmeUsage" && t.path == filepath.Join(b.dir, "README.md") {
		// Only the version changes: every other byte of a root README stays.
		data, err := os.ReadFile(t.path)
		if err != nil {
			fmt.Fprintln(b.stderr, err)
			return "cannot read " + t.path
		}
		old, offset := rootUsage(data, t.name)
		if old == "" {
			return fmt.Sprintf("no '### Usage' text fence opening with %s v<version> in %s", t.name, t.path)
		}
		out = append(append(slices.Clone(data[:offset]), version...), data[offset+len(old):]...)
	} else if t.kind == "readmeUsage" {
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
		data, old, offset, err := b.declaration(t)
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
