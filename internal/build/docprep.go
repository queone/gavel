package build

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// prepUsage is the DOC prep help, as prep_usage prints it.
const prepUsage = `./build.sh prep [options] VERSION "release message"

Stages a release by inserting a CHANGELOG row and deleting completed AC files,
then prints the release command. It runs the Markdown checks before any write.

VERSION is vMAJOR.MINOR.PATCH or dated vYY.MM.DDa (a to z orders one day).

  -h, -?, --help   show this help
  --dry-run, -n    print intended writes without modifying the working tree

Release message must be 80 bytes or fewer.
`

// swiftPrepUsage is the Swift prep help, without the build lines of the Bash
// prep_usage, since Swift prep runs no build.
const swiftPrepUsage = `./build.sh prep [options] vX.Y.Z "release message"

Stages a release by inserting a CHANGELOG row and deleting completed AC files,
then prints the release command. The Git tag identifies the package release.

  -h, -?, --help   show this help
  --dry-run, -n    print intended writes without modifying the working tree

Release message must be 80 bytes or fewer.
`

var (
	objectID      = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	porcelainLine = regexp.MustCompile(`^(\?\?|[MTADRCU][ MTADRCU]| [MTADRCU]) .+`)
	acFileNumber  = regexp.MustCompile(`^ac([0-9]+)-.*$`)
	unreleasedRow = regexp.MustCompile(`^\| Unreleased \|`)
	datedTag      = regexp.MustCompile(`^v[0-9]{2}\.(0[1-9]|1[0-2])\.(0[1-9]|[12][0-9]|3[01])[a-z]$`)
	// The reftable connectivity check's notices that an unborn HEAD explains.
	worktreeUnborn = regexp.MustCompile(`^notice: worktrees/.+/HEAD points to an unborn branch \(.*\)$`)
	mainUnborn     = regexp.MustCompile(`^notice: main-worktree/HEAD points to an unborn branch \(.*\)$`)
)

// prep holds one DOC, Swift or Rust prep run, as the Bash prep kept it in
// globals.
type prep struct {
	b                *builder
	swift            bool   // Swift prep: a strict version, the child and SwiftPM checks
	rust             bool   // Rust prep: a strict version, the child check and the Cargo steps
	verbose          bool   // Rust -v: stream the Cargo output
	noPackage        bool   // Rust: no Cargo.toml and no .rs file yet
	lockBefore       string // Rust: the Git blob of Cargo.lock before the writes
	target           string // Rust: prep's Cargo target
	version, message string
	stripped         string   // the version without its v
	base             string   // the checked commit; empty before the first commit
	acfiles          []string // the AC files to delete, as full paths
	required         []string // the paths prep must change, relative and sorted
	before, after    string   // the trees before and after the writes
	writing          bool     // prep has begun its write step
}

func isHelp(arg string) bool { return arg == "-h" || arg == "-?" || arg == "--help" }

// prepMain reads the prep arguments of prep_main and runs prep.
func (b *builder) prepMain(args []string) int {
	usage, short, quote := prepUsage, `usage: prep VERSION "release message"`, awkQuote
	switch b.stack {
	case "swift":
		usage, short = swiftPrepUsage, `usage: prep vX.Y.Z "release message"`
	case "rust":
		usage, short, quote = rustPrepUsage, `usage: prep vX.Y.Z "release message"`, sedQuote
	case "go":
		usage, short = goPrepUsage, `usage: prep vX.Y.Z "release message" [--dry-run|-n]`
	}
	if len(args) == 0 || len(args) == 1 && isHelp(args[0]) {
		// The Go prep_main also ran under errexit.
		if _, err := fmt.Fprint(b.stdout, usage); err != nil && (b.errexit() || b.stack == "go") {
			fmt.Fprintln(b.stderr, err)
			return 1
		}
		return 0
	}
	dry, verbose := false, false
	var positional []string
	for _, arg := range args {
		switch {
		case b.stack == "rust" && (arg == "-v" || arg == "--verbose"):
			verbose = true
		case arg == "--dry-run" || arg == "-n":
			dry = true
		case isHelp(arg):
			b.fail("help flags must be used by themselves")
			return 2
		case strings.HasPrefix(arg, "-"):
			b.fail("unsupported prep option %s", quote(arg))
			return 2
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 2 {
		b.fail("%s", short)
		return 2
	}
	run := b.prepRun
	if b.stack == "go" {
		run = func(dry, _ bool, version, message string) error { return b.goPrepRun(dry, version, message) }
	}
	if run(dry, verbose, positional[0], positional[1]) != nil {
		return 1
	}
	return 0
}

// errexit reports whether the stack's Bash prep ran under errexit: Swift and
// Rust did, DOC did not.
func (b *builder) errexit() bool { return b.stack == "swift" || b.stack == "rust" }

// errexitWrite writes text to standard output. In Swift and Rust a failed
// write prints its error and fails, as errexit ended their Bash prep; the DOC
// prep ignores it.
func (b *builder) errexitWrite(text string) error {
	if _, err := fmt.Fprint(b.stdout, text); err != nil && b.errexit() {
		fmt.Fprintln(b.stderr, err)
		return errFailed
	}
	return nil
}

// isLink reports whether path is a symbolic link.
func isLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// prepRun is prep_run: every check before any write, then the dry run or the
// write step.
func (b *builder) prepRun(dry, verbose bool, version, message string) error {
	const linked = "prep: CHANGELOG.md is a symbolic link; use a regular file for CHANGELOG.md"
	if isLink(filepath.Join(b.dir, "CHANGELOG.md")) {
		return b.fail(linked)
	}
	p := &prep{b: b, swift: b.stack == "swift", rust: b.stack == "rust", verbose: verbose,
		version: version, message: message, stripped: strings.TrimPrefix(version, "v")}
	strict := p.swift || p.rust
	switch {
	case strict && !strictTag.MatchString(version):
		return b.fail("prep: version must match strict vMAJOR.MINOR.PATCH")
	case !strict && !isReleaseVersion(version):
		return b.fail("prep: version must match strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa")
	}
	if strict {
		// The Swift and Rust prep keep the caller's GIT_OPTIONAL_LOCKS; the
		// DOC prep keeps git status from refreshing the index.
		b.useCallerLocks()
	}
	if !b.validMessage("prep", message) {
		return errFailed
	}
	if _, code := b.gitOut(true, nil, "rev-parse", "--is-inside-work-tree"); code != 0 {
		return b.fail("prep: run from the root of a %s work tree", gitWord(b.stack))
	}
	if _, code := b.gitOut(true, nil, "rev-parse", "-q", "--verify", "refs/tags/"+version); code == 0 {
		return b.fail("prep: tag %s already exists", version)
	}
	_, base, err := b.checkedHead("prep", false)
	if err != nil {
		return err
	}
	p.base = base
	if err := b.refuseNothing(base); err != nil {
		return err
	}
	// Bash prep runs the plan.md check before the bare identifier check, and
	// Swift and Rust prep their child override check between them.
	checks := []func() error{b.planCheck, b.bareIDCheck}
	if strict {
		checks = slices.Insert(checks, 1, func() error {
			// childOverrides prints its own findings.
			if b.childOverrides("prep") != nil {
				return errors.New("")
			}
			return nil
		})
	}
	for _, check := range checks {
		if err := check(); err != nil {
			if msg := err.Error(); msg != "" {
				fmt.Fprintln(b.stderr, msg)
			}
			return errFailed
		}
	}
	if reason := b.changelogPrepReason(p.stripped, "CHANGELOG.md"); reason != "" {
		return b.fail("prep: %s", reason)
	}
	current := ""
	if p.rust {
		if p.noPackage = b.rustNoPackage(); !p.noPackage {
			var ok bool
			if current, ok = b.cargoVersion(filepath.Join(b.dir, "Cargo.toml")); !ok {
				return b.fail("prep: %s", current)
			}
		}
	}
	refs := acRefs(message)
	p.acfiles = b.findACFiles(refs)
	if err := b.checkACSelection(refs, p.acfiles); err != nil {
		return err
	}
	if dry {
		lines := []string{fmt.Sprintf("%s\n  CHANGELOG.md: | %s | %s |\n", b.yel7("changelog rows:"), b.grn3(p.stripped), message)}
		if p.swift {
			lines = slices.Insert(lines, 0, b.yel7("version bumps:")+"\n  none; utility versions come from source and the tag versions the package\n")
		}
		if p.rust {
			// One entry for each printf of the Bash dry run.
			lines = []string{b.yel7("version bumps:") + "\n"}
			if p.noPackage {
				lines = append(lines, "  Cargo.toml: absent; no version to update\n")
			} else {
				lines = append(lines, fmt.Sprintf("  Cargo.toml [package].version: %s -> %s\n", current, b.grn3(p.stripped)),
					"  "+b.yel7("Cargo.lock: create or refresh with cargo check")+"\n")
			}
			lines = append(lines, fmt.Sprintf("%s\n  CHANGELOG.md: %s\n", b.yel7("changelog rows:"), b.grn3(p.stripped)))
		}
		for _, file := range p.acfiles {
			lines = append(lines, fmt.Sprintf("%s %s\n", b.yel7("delete completed AC:"), file))
		}
		for _, line := range lines {
			if err := b.errexitWrite(line); err != nil {
				return err
			}
		}
		return nil
	}
	root, err := b.releaseTempRoot("prep")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp(root, "gavel-prep.")
	if err != nil {
		fmt.Fprintln(b.stderr, "prep: create invocation-owned temporary directory failed")
		return errFailed
	}
	b.mu.Lock()
	b.owned = dir
	b.mu.Unlock()
	stop := b.trapSignalsAfterChild()
	b.setenv("TMPDIR", root)
	if p.rust {
		// As _run_isolated does, Rust prep makes its own Cargo target before
		// the writes and removes it after them.
		err = p.isolated(dir)
	} else {
		err = p.apply(dir)
	}
	// The report comes before the signal trap goes, so an interrupt cannot
	// leave the prepared files with neither the release command nor the
	// restore command. A failed report ends Swift and Rust prep at once, as
	// errexit ended their Bash prep, with no restore command.
	reportFailed := false
	if err == nil {
		err = p.report()
		reportFailed = err != nil
	}
	if err != nil && p.writing && !(strict && reportFailed) {
		p.restoreHint()
	}
	// As in Bash, a signal keeps printing the restore command until the
	// traps go.
	_ = b.cleanup()
	stop()
	b.mu.Lock()
	b.signalNote = nil
	b.mu.Unlock()
	return err
}

// changelogPrepReason is _changelog_prep_check: CHANGELOG.md is a regular
// file in the canonical shape with no row for version yet. It returns the
// reason it fails, naming the file as shown, or "".
func (b *builder) changelogPrepReason(version, shown string) string {
	path := filepath.Join(b.dir, "CHANGELOG.md")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return "no canonical CHANGELOG.md target was found"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		// awk names the file it cannot read before the refusal.
		fmt.Fprintln(b.stderr, err)
	}
	if err != nil || !changelogShape(data) {
		return shown + " does not use the canonical changelog heading and two-column table shape"
	}
	count := 0
	for _, line := range changelogLines(data) {
		// awk -F'|' reads the first cell as $2, trimmed of spaces.
		if fields := strings.Split(line, "|"); len(fields) > 1 && strings.Trim(fields[1], " \t\n\v\f\r") == version {
			count++
		}
	}
	if count != 0 {
		return fmt.Sprintf("%s already has a row for %s (prep is not idempotent on CHANGELOG)", shown, version)
	}
	return ""
}

// acRefs is _prep_parse_ac_refs: the numbers of AC references in message,
// each a whole word, sorted by value and unique. Two references may share
// the character between them.
func acRefs(message string) []string {
	var refs []string
	for i := 0; i+2 < len(message); i++ {
		if message[i:i+2] != "AC" || i > 0 && word(message[i-1]) {
			continue
		}
		j := i + 2
		for j < len(message) && message[j] >= '0' && message[j] <= '9' {
			j++
		}
		if j > i+2 && (j == len(message) || !word(message[j])) {
			refs = append(refs, message[i+2:j])
		}
	}
	value := func(n string) string { return strings.TrimLeft(n, "0") }
	// Compare by value; keep the first spelling of each value.
	slices.SortStableFunc(refs, func(a, b string) int {
		a, b = value(a), value(b)
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	})
	return slices.CompactFunc(refs, func(a, b string) bool { return value(a) == value(b) })
}

// findACFiles is _prep_find_ac_files: each regular gavel/ac<N>-*.md file
// whose number a reference names, as a full path, sorted.
func (b *builder) findACFiles(refs []string) []string {
	if len(refs) == 0 {
		return nil
	}
	entries, _ := os.ReadDir(filepath.Join(b.dir, "gavel"))
	var files []string
	for _, entry := range entries {
		name := entry.Name()
		path := filepath.Join(b.dir, "gavel", name)
		if ok, _ := filepath.Match("ac*.md", name); !ok || name == "ac-template.md" {
			continue
		}
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			continue
		}
		if ok, _ := filepath.Match("ac[0-9]*-*.md", name); !ok {
			continue
		}
		num := name
		if m := acFileNumber.FindStringSubmatch(name); m != nil {
			num = m[1]
		}
		if slices.Contains(refs, num) {
			files = append(files, path)
		}
	}
	slices.Sort(files)
	return files
}

// checkACSelection is _prep_validate_ac_selection: each reference selects
// exactly one file.
func (b *builder) checkACSelection(refs, files []string) error {
	for _, number := range refs {
		count := 0
		for _, path := range files {
			if ok, _ := filepath.Match("ac"+number+"-*.md", filepath.Base(path)); ok {
				count++
			}
		}
		if count != 1 {
			fmt.Fprintf(b.stderr, "prep: AC%s must select exactly one gavel/ac%s-*.md file; found %d\n", number, number, count)
			return errFailed
		}
	}
	return nil
}

// apply is _prep_apply: it captures the tree, writes, and verifies the writes.
func (p *prep) apply(tmp string) error {
	b := p.b
	// As _prep_apply does, Rust prep looks for the package again here; this
	// answer plans Cargo.toml and its final check.
	if p.rust {
		p.noPackage = b.rustNoPackage()
	}
	before, err := b.captureTree(tmp, "before.index", p.base, "prep")
	if err != nil {
		return err
	}
	p.before = before
	// Swift prep checks SwiftPM after the capture, since resolving may write.
	if p.swift && !b.swiftNoPackage() {
		if err := b.swiftPrepChecks(); err != nil {
			return err
		}
	}
	required := []string{"CHANGELOG.md"}
	if p.rust && !p.noPackage {
		required = append(required, "Cargo.toml")
	}
	for _, path := range p.acfiles {
		required = append(required, strings.TrimPrefix(path, b.dir+string(filepath.Separator)))
	}
	slices.Sort(required)
	p.required = slices.Compact(required)
	// The lockfile may even be ignored by Git, so its bytes go into a blob of
	// their own before Cargo can create or refresh it.
	if p.rust && b.regularFile("Cargo.lock") {
		blob, code := b.gitOut(false, nil, "hash-object", "-w", "--no-filters", "--", "Cargo.lock")
		if code != 0 {
			return errFailed
		}
		p.lockBefore = blob
	}
	p.writing = true
	b.mu.Lock()
	b.signalNote = p.restoreHint
	b.mu.Unlock()
	if p.rust {
		if err := p.cargoSteps(); err != nil {
			return err
		}
	}
	if reason := p.insertRow("CHANGELOG.md"); reason != "" {
		return b.fail("prep: %s", reason)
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
	if p.rust && !p.noPackage {
		if version, ok := b.cargoVersion(filepath.Join(b.dir, "Cargo.toml")); !ok || version != p.stripped {
			return b.fail("prep: unexpected Cargo.toml version after validation")
		}
	}
	return nil
}

// isolated is _run_isolated around _prep_apply: Rust prep's own Cargo target
// exists for the writes. A failed removal after a passing apply fails prep.
func (p *prep) isolated(dir string) error {
	b := p.b
	root, err := physical(b.dir)
	if err != nil {
		return b.fail("build: resolve repository root: failed; check directory access")
	}
	if p.target, err = b.cargoTarget(root, &b.cargoDir); err != nil {
		return b.fail("%s", err)
	}
	err = p.apply(dir)
	if b.removeCargoDir() != nil && err == nil {
		return b.fail("build: cleanup failed for Cargo target %s; remove it manually", p.target)
	}
	return err
}

// cargoSteps is the Rust part of _prep_apply before the row: the version
// write, then the Cargo.lock refresh.
func (p *prep) cargoSteps() error {
	b := p.b
	// _prep_apply asked _no_package a second time here. The planned answer
	// stands instead, so prep never writes a Cargo.toml that its restore
	// command leaves out; the exact-path check refuses one that appears.
	if p.noPackage {
		b.note(b.stdout, b.yel7("prep: Cargo.toml: absent; no version to update")+"\n")
		return nil
	}
	if err := b.replaceCargoVersion(p.stripped); err != nil {
		return err
	}
	b.note(b.stdout, b.yel7("prep: updated Cargo.toml [package].version to")+" "+b.grn3(p.stripped)+"\n")
	if err := b.requireCargo(); err != nil {
		return err
	}
	return b.refreshLock(p.verbose, p.target)
}

// gitWord is how the stack's Bash prep and release spelled Git in their work
// tree refusal.
func gitWord(stack string) string {
	if stack == "rust" {
		return "git"
	}
	return "Git"
}

// deleteACFiles is _prep_delete_ac_files.
func (p *prep) deleteACFiles() error {
	b := p.b
	for i, path := range p.acfiles {
		if err := unlink(path); err != nil {
			fmt.Fprintln(b.stderr, err)
			fmt.Fprintf(b.stderr, "prep: delete %s: failed\n", path)
			return errFailed
		}
		// As in _prep_delete_ac_files, a failed write prints its error, and
		// the last one's status is the deletion step's.
		if _, err := fmt.Fprintf(b.stdout, "prep: deleted %s\n", path); err != nil {
			fmt.Fprintln(b.stderr, err)
			if i == len(p.acfiles)-1 {
				return errFailed
			}
		}
	}
	return nil
}

// insertRow is _prep_apply_changelog_insert: the release row goes right after
// the Unreleased row, and the file is rewritten in place. It returns the
// reason it fails, naming the file as shown, or "".
func (p *prep) insertRow(shown string) string {
	b := p.b
	path := filepath.Join(b.dir, "CHANGELOG.md")
	if isLink(path) {
		return shown + " is a symbolic link; use a regular file for CHANGELOG.md"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(b.stderr, err)
	}
	if err != nil || !changelogShape(data) {
		return shown + " does not use the canonical changelog heading and two-column table shape"
	}
	var out bytes.Buffer
	done := false
	for _, line := range changelogLines(data) {
		out.WriteString(line + "\n")
		if !done && unreleasedRow.MatchString(line) {
			out.WriteString("| " + p.stripped + " | " + p.message + " |\n")
			done = true
		}
	}
	if err := os.WriteFile(path, out.Bytes(), 0o666); err != nil {
		return "write failed: " + shown
	}
	return ""
}

// checkPlannedPaths is _prep_check_planned_paths: Git's changed paths are
// exactly the planned ones, compared as literal names.
func (p *prep) checkPlannedPaths() error {
	b := p.b
	out, code := b.gitOut(true, nil, "diff", "--no-renames", "--name-only", "-z", p.before, p.after)
	if code != 0 {
		fmt.Fprintln(b.stderr, "prep: compare planned and resulting trees failed")
		return errFailed
	}
	actual := strings.Split(out, "\x00")
	if actual[len(actual)-1] == "" {
		actual = actual[:len(actual)-1]
	}
	bad := false
	for _, path := range p.required {
		if !slices.Contains(actual, path) {
			bad = true
		}
	}
	for _, path := range actual {
		// Rust prep may also create or refresh Cargo.lock.
		if !slices.Contains(p.required, path) && !(p.rust && path == "Cargo.lock") {
			bad = true
		}
	}
	if !bad {
		return nil
	}
	fmt.Fprintf(b.stderr, "prep: resulting paths differ from the planned transformations\nplanned:\n%s\nresult:\n", strings.Join(p.required, "\n"))
	if len(actual) == 0 {
		actual = []string{""}
	}
	for _, path := range actual {
		fmt.Fprintln(b.stderr, bashQuote(path, b.utf8Locale()))
	}
	return errFailed
}

// verifyResult is _prep_verify_shared_result: the exact release row, and no
// selected AC file left.
func (p *prep) verifyResult() error {
	b := p.b
	path := filepath.Join(b.dir, "CHANGELOG.md")
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(b.stderr, err)
	}
	switch {
	case err != nil || !changelogShape(data):
		fmt.Fprintf(b.stderr, "prep: %s does not use the canonical changelog heading and two-column table shape\n", path)
		return errFailed
	case !changelogReleaseRow(data, p.stripped, p.message):
		fmt.Fprintf(b.stderr, "prep: %s must contain one exact release row immediately after Unreleased\n", path)
		return errFailed
	}
	for _, file := range p.acfiles {
		if _, err := os.Lstat(file); err == nil {
			fmt.Fprintf(b.stderr, "prep: planned AC deletion remains: %s\n", file)
			return errFailed
		}
	}
	return nil
}

// restoreHint is _prep_restore_hint: the command that brings back the
// planned files as they were before prep's first write.
func (p *prep) restoreHint() {
	var s strings.Builder
	fmt.Fprintf(&s, "prep: failed after it began writing; to restore the planned files as they were before prep, run this\n"+
		"from the repository root before you edit them; it overwrites them:\n  git --literal-pathspecs restore --source=%s --worktree --", p.before)
	for _, path := range p.required {
		s.WriteString(" " + shellQuote(path))
	}
	if p.rust {
		if p.lockBefore != "" {
			fmt.Fprintf(&s, "\n  git cat-file blob %s > Cargo.lock", p.lockBefore)
		} else if p.b.regularFile("Cargo.lock") {
			s.WriteString("\n  rm -- Cargo.lock")
		}
	}
	fmt.Fprintln(p.b.stderr, s.String())
}

// report is _prep_emit_package_report. As with its two printf calls in DOC,
// each write is tried and reports its own error, and a failed release
// command fails prep, so the restore command follows. In Swift and Rust,
// errexit ends prep at the first failed write.
func (p *prep) report() error {
	b := p.b
	if _, err := fmt.Fprintf(b.stdout, "\nPackage complete: %s, %s because <reason>.\n\n", p.version, b.releaseClass(p.version)); err != nil {
		fmt.Fprintln(b.stderr, err)
		if b.errexit() {
			return errFailed
		}
	}
	if _, err := fmt.Fprintf(b.stdout, "Run below to release:\n./build.sh %s %s --tree=%s\n", p.version, shellQuote(p.message), p.after); err != nil {
		fmt.Fprintln(b.stderr, err)
		return errFailed
	}
	return nil
}

// releaseClass is _prep_release_class: dated release for a dated version;
// otherwise the first part that differs from the tag git describe reports,
// or first release when either is not strict vX.Y.Z.
func (b *builder) releaseClass(version string) string {
	if datedTag.MatchString(version) {
		return "dated release"
	}
	latest, code := b.gitOut(true, nil, "describe", "--tags", "--abbrev=0")
	if code != 0 {
		latest = ""
	}
	if !strictTag.MatchString(latest) || !strictTag.MatchString(version) {
		return "first release"
	}
	old, next := strings.Split(latest[1:], "."), strings.Split(version[1:], ".")
	for i, part := range []string{"MAJOR", "MINOR", "PATCH"} {
		if old[i] != next[i] {
			return part
		}
	}
	return "PATCH"
}

// utf8Locale reports whether the caller's character locale is UTF-8, as
// Bash reads it from LC_ALL, LC_CTYPE and LANG.
func (b *builder) utf8Locale() bool {
	for _, key := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if value := strings.ToLower(b.getenv(key)); value != "" {
			return strings.Contains(value, "utf-8") || strings.Contains(value, "utf8")
		}
	}
	return false
}

// bashQuote quotes a word as Bash's printf %q does, in a UTF-8 locale when
// utf8Locale is true and in the C locale otherwise.
func bashQuote(word string, utf8Locale bool) string {
	if word == "" {
		return "''"
	}
	// printable reports whether the rune at word[i:] prints as it is, and
	// its length in bytes.
	printable := func(i int) (bool, int) {
		r, size := utf8.DecodeRuneInString(word[i:])
		switch {
		case r < 0x80:
			return r >= 0x20 && r != 0x7f, 1
		case !utf8Locale || r == utf8.RuneError && size == 1:
			return false, 1
		}
		return unicode.IsPrint(r), size
	}
	ansi := false
	for i := 0; i < len(word); {
		ok, size := printable(i)
		ansi = ansi || !ok
		i += size
	}
	var s strings.Builder
	if ansi {
		s.WriteString("$'")
		for i := 0; i < len(word); {
			ok, size := printable(i)
			c := word[i]
			if c >= 0x80 {
				if ok {
					s.WriteString(word[i : i+size])
				} else {
					for _, c := range []byte(word[i : i+size]) {
						fmt.Fprintf(&s, `\%03o`, c)
					}
				}
				i += size
				continue
			}
			i++
			switch c {
			case '\a':
				s.WriteString(`\a`)
			case '\b':
				s.WriteString(`\b`)
			case '\t':
				s.WriteString(`\t`)
			case '\n':
				s.WriteString(`\n`)
			case '\v':
				s.WriteString(`\v`)
			case '\f':
				s.WriteString(`\f`)
			case '\r':
				s.WriteString(`\r`)
			case 0x1b:
				s.WriteString(`\E`)
			case '\'', '\\':
				s.WriteString(`\` + string(c))
			default:
				if c < 0x20 || c == 0x7f {
					fmt.Fprintf(&s, `\%03o`, c)
				} else {
					s.WriteByte(c)
				}
			}
		}
		s.WriteString("'")
		return s.String()
	}
	for i := 0; i < len(word); i++ {
		c := word[i]
		if strings.IndexByte(" \t'\"\\|&;()<>!{}*[?]^$`,", c) >= 0 || i == 0 && c == '#' ||
			c == '~' && (i == 0 || word[i-1] == '=' || word[i-1] == ':') {
			s.WriteByte('\\')
		}
		s.WriteByte(c)
	}
	return s.String()
}

// tagEnv is the environment of the clean-tag check's Git commands: C
// collation, no optional locks, no lazy fetch and no trace output.
func (b *builder) tagEnv() []string {
	env := slices.DeleteFunc(slices.Clone(b.env), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return strings.HasPrefix(key, "GIT_TRACE") || key == "LC_ALL" || key == "GIT_OPTIONAL_LOCKS" || key == "GIT_NO_LAZY_FETCH"
	})
	return append(env, "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0", "GIT_NO_LAZY_FETCH=1", "GIT_TRACE2=0", "GIT_TRACE2_EVENT=0", "GIT_TRACE2_PERF=0")
}

// tagGit runs git for the clean-tag check, with input on stdin when it is
// not nil, and returns its output, its error output and its exit status.
// With merged, both streams go to the output in the order Git writes them.
func (b *builder) tagGit(input *string, merged bool, args ...string) (string, string, int) {
	cmd := b.command("git", args...)
	cmd.Env = b.tagEnv()
	cmd.Stdin = b.stdin
	if input != nil {
		cmd.Stdin = strings.NewReader(*input)
	}
	var out, errs bytes.Buffer
	diagnostics := &errs
	if merged {
		diagnostics = &out
	}
	cmd.Stdout, cmd.Stderr = &out, diagnostics
	code := b.exitCode(cmd, b.run(cmd), true)
	if cmd.Err != nil {
		fmt.Fprintln(diagnostics, cmd.Err)
	}
	return out.String(), errs.String(), code
}

// tagRead is _prep_tag_read: Git's output, without trailing newlines, when
// it succeeds and writes no diagnostic; a warning may mean Git omitted a ref
// or a path even though the command succeeded.
func (b *builder) tagRead(operation string, input *string, args ...string) (string, error) {
	out, errs, code := b.tagGit(input, false, args...)
	if code != 0 || errs != "" {
		fmt.Fprint(b.stderr, errs)
		return "", b.fail("prep: cannot read %s; check the references and repository access", operation)
	}
	return strings.TrimRight(out, "\n"), nil
}

// tagState is the clean-tag check's view of the tags.
type tagState struct {
	head   string
	tags   []string
	listed map[string]bool
}

// refuseNothing is _prep_refuse_nothing: prep stops when HEAD, the checked
// commit, already has a tag and the work tree is clean. It reads every tag
// and stops on any it cannot read.
func (b *builder) refuseNothing(head string) error {
	// Bash looked up the temporary folder inside the check's environment too.
	saved := b.env
	b.env = b.tagEnv()
	_, err := b.releaseTempRoot("prep")
	b.env = saved
	if err != nil {
		return err
	}
	s := &tagState{head: head, listed: map[string]bool{}}
	refs, err := b.tagRead("tags", nil, "for-each-ref", "--sort=refname", "--format=%(objectname) %(refname)", "refs/tags/")
	if err != nil {
		return err
	}
	var ids, targets []string
	if refs != "" {
		for row := range strings.SplitSeq(refs, "\n") {
			oid, ref, found := strings.Cut(row, " ")
			if !found {
				ref = row
			}
			if !objectID.MatchString(oid) || !strings.HasPrefix(ref, "refs/tags/") || ref == "refs/tags/" {
				return b.fail("prep: cannot read tag listing: %s; check the references", ref)
			}
			name := strings.TrimPrefix(ref, "refs/tags/")
			s.tags = append(s.tags, name)
			ids = append(ids, oid)
			s.listed[name] = true
			targets = append(targets, oid+"^{}")
		}
	}
	if len(s.tags) == 0 {
		return b.checkTagStore(s)
	}
	input := strings.Join(targets, "\n") + "\n"
	objects, err := b.tagRead("tag targets", &input, "cat-file", "--batch-check=%(objectname) %(objecttype)")
	if err != nil {
		// A broken annotation can make Git report only an object ID.
		for i, id := range ids {
			if _, _, code := b.tagGit(nil, false, "cat-file", "-t", id+"^{}"); code != 0 {
				b.fail("prep: cannot read tag target refs/tags/%s; check the reference and its object", s.tags[i])
				break
			}
		}
		return err
	}
	rows := strings.Split(objects, "\n")
	if len(rows) != len(s.tags) {
		return b.fail("prep: cannot read tag targets; check the references and temporary storage")
	}
	match := ""
	for i, row := range rows {
		oid, kind, found := strings.Cut(row, " ")
		if !found {
			kind = row
		}
		if !objectID.MatchString(oid) || kind != "commit" && kind != "tree" && kind != "blob" {
			return b.fail("prep: cannot read tag target refs/tags/%s; check the reference and its object", s.tags[i])
		}
		if kind == "commit" && oid == head && match == "" {
			match = s.tags[i]
		}
	}
	if err := b.checkTagStore(s); err != nil {
		return err
	}
	if match == "" {
		return nil
	}
	status, err := b.tagRead("working tree status", nil, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return err
	}
	if status != "" {
		for row := range strings.SplitSeq(status, "\n") {
			if !porcelainLine.MatchString(row) {
				return b.fail("prep: cannot read working tree status; check Git porcelain output")
			}
		}
		return nil
	}
	return b.fail("prep: nothing to release: HEAD is at %s and working tree is clean", match)
}

// checkTagStore is _prep_check_tag_store. Some Git versions silently skip
// inaccessible loose refs, so it checks the tag folder as well as the Git
// listing; reftable has no loose files, so its connectivity check runs.
// Older Git echoes an option it does not know.
func (b *builder) checkTagStore(s *tagState) error {
	format, err := b.tagRead("reference format", nil, "rev-parse", "--show-ref-format")
	if err != nil {
		return err
	}
	switch format {
	case "reftable":
		// The ordinary iterator omits dangling symbolic tags. Git's
		// connectivity check sees them.
		out, _, code := b.tagGit(nil, true, "fsck", "--connectivity-only", "--no-reflogs", "--no-dangling", "--no-progress")
		if code != 0 {
			fmt.Fprint(b.stderr, out)
			return b.fail("prep: cannot read tag references; check the references and repository access")
		}
		diagnostics := strings.TrimRight(out, "\n")
		if diagnostics == "" {
			return nil
		}
		for row := range strings.SplitSeq(diagnostics, "\n") {
			// Another worktree may be unborn even when the current one has commits.
			if worktreeUnborn.MatchString(row) || mainUnborn.MatchString(row) {
				continue
			}
			if s.head == "" && (strings.HasPrefix(row, "notice: HEAD points to an unborn branch ") || row == "notice: No default references") {
				continue
			}
			return b.fail("prep: cannot read tag references: %s; check the references and repository access", row)
		}
		return nil
	case "files", "--show-ref-format":
	default:
		return b.fail("prep: cannot read reference format: %s", format)
	}
	root, err := b.tagRead("tag directory", nil, "rev-parse", "--git-path", "refs/tags")
	if err != nil {
		return err
	}
	if root == "" {
		return b.fail("prep: cannot read tag directory")
	}
	at := func(path string) string {
		if filepath.IsAbs(path) {
			return path
		}
		return filepath.Join(b.dir, path)
	}
	parent := root
	if i := strings.LastIndexByte(root, '/'); i >= 0 {
		parent = root[:i]
	}
	if _, err := os.Lstat(at(root)); err != nil && searchable(at(parent)) {
		return nil
	}
	for _, path := range append([]string{root}, globAll(at(root), root)...) {
		info, err := os.Stat(at(path))
		switch {
		case err == nil && info.IsDir():
			if readable(at(path)) && searchable(at(path)) {
				continue
			}
		case err == nil && path != root && info.Mode().IsRegular() && readable(at(path)):
			name := strings.TrimPrefix(path, root+"/")
			if strings.HasSuffix(path, ".lock") || s.listed[name] || sameAsTag(info, at(root), s.tags) {
				continue
			}
		}
		return b.fail("prep: cannot read tag path %s; check the reference and access permissions", path)
	}
	return nil
}

// sameAsTag reports whether info is the file of a listed tag: macOS can
// expose a different Unicode spelling of the same tag.
func sameAsTag(info fs.FileInfo, root string, tags []string) bool {
	for _, tag := range tags {
		if other, err := os.Stat(filepath.Join(root, tag)); err == nil && os.SameFile(info, other) {
			return true
		}
	}
	return false
}

// globAll lists what Bash's globstar root/**/* lists: every path below root
// but hidden ones, not following links to folders, sorted bytewise and
// spelled from shown, root's own spelling.
func globAll(root, shown string) []string {
	var paths []string
	var walk func(dir, rel string)
	walk = func(dir, rel string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			paths = append(paths, rel+"/"+entry.Name())
			if entry.IsDir() {
				walk(filepath.Join(dir, entry.Name()), rel+"/"+entry.Name())
			}
		}
	}
	walk(root, shown)
	slices.Sort(paths)
	return paths
}
