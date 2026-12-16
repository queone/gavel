package build

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
)

// releaseShape is the loose form of a release version that the DOC launcher
// sends to the release, so that the release refuses a malformed version.
// swiftReleaseShape is the form that the Swift and Rust mains send there, and
// goReleaseShape the glob v*.*.* of the Go main.
var (
	releaseShape      = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+[A-Za-z]*$`)
	swiftReleaseShape = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
	goReleaseShape    = regexp.MustCompile(`(?s)^v.*\..*\..*$`)
)

var (
	strictSemver = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	datedVersion = regexp.MustCompile(`^[0-9]{2}\.(0[1-9]|1[0-2])\.(0[1-9]|[12][0-9]|3[01])[a-z]$`)
	// changelogRow is one table row: a version cell, then a summary cell
	// that holds no bare |.
	changelogRow = regexp.MustCompile(`^\| [^|]+ \|(\\\||[^|])*\|$`)
)

// releaseUsage is the DOC release usage; swiftReleaseUsage the Swift and Rust
// one.
const (
	releaseUsage      = `usage: rel VERSION "release message" --tree=TREE [--yes|-y]`
	swiftReleaseUsage = `usage: rel vX.Y.Z "release message" --tree=TREE [--yes|-y]`
)

// errFailed ends a release step whose message is already printed.
var errFailed = errors.New("release step failed")

// release holds one DOC, Swift, Rust or Go release run, as the Bash release
// kept it in globals.
type release struct {
	b        *builder
	swift    bool // the Swift release: a strict version, the child check and a lightweight tag
	rust     bool // the Rust release: as Swift, with the Cargo.toml version check
	golang   bool // the Go release: as Rust, with Go's checks and its utilities built before the tag
	tag      string
	message  string
	tree     string   // --tree, the tree prep prepared
	yes      bool     // --yes
	push     []string // the branch push, after git
	dir      string   // the run's temporary folder outside the work tree
	approved func()   // a test hook run after approval; nil otherwise
}

// releaseMain reads the release arguments of rel_main and runs the release.
// The Swift and Rust rel_main check --tree before the tag, and only a strict
// tag.
func (b *builder) releaseMain(args []string) int {
	strict := b.stack == "swift" || b.stack == "rust" || b.stack == "go"
	usage, rule := releaseUsage, "strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa"
	valid := isReleaseVersion
	if strict {
		usage, rule, valid = swiftReleaseUsage, "strict vMAJOR.MINOR.PATCH", strictTag.MatchString
	}
	if len(args) < 2 {
		fmt.Fprintln(b.stderr, usage)
		return 2
	}
	r := &release{b: b, swift: b.stack == "swift", rust: b.stack == "rust", golang: b.stack == "go", tag: args[0], message: args[1], approved: b.approved}
	// The release's version probe wants the exact version, even in gavel's
	// own checkout.
	b.worktree = false
	for _, arg := range args[2:] {
		switch {
		case arg == "-y" || arg == "--yes":
			r.yes = true
		case strings.HasPrefix(arg, "--tree=") && len(arg) > len("--tree="):
			if r.tree != "" {
				fmt.Fprintln(b.stderr, usage)
				return 2
			}
			r.tree = strings.TrimPrefix(arg, "--tree=")
		default:
			fmt.Fprintln(b.stderr, usage)
			return 2
		}
	}
	badTag := func() bool {
		if valid(r.tag) {
			return false
		}
		fmt.Fprintf(b.stderr, "unsupported argument %s; release tag must match %s\n", awkQuote(r.tag), rule)
		return true
	}
	if !strict && badTag() {
		return 2
	}
	if r.tree == "" {
		fmt.Fprintln(b.stderr, "release: --tree is missing; run the release command that prep printed")
		return 2
	}
	if strict && badTag() {
		return 2
	}
	if !b.validMessage("release", r.message) {
		return 2
	}
	// The Bash release runs Git with the caller's GIT_OPTIONAL_LOCKS.
	b.useCallerLocks()
	// The Go main pinned the toolchain before the release's first go command.
	if r.golang {
		if err := b.pinToolchain(); err != nil {
			if err.Error() != "" {
				fmt.Fprintln(b.stderr, err)
			}
			return 1
		}
	}
	if r.coreMain() != nil {
		return 1
	}
	return 0
}

// useCallerLocks gives the commands the build starts the caller's
// GIT_OPTIONAL_LOCKS, or none, in place of the build's own 0.
func (b *builder) useCallerLocks() {
	b.env = slices.DeleteFunc(slices.Clone(b.env), func(entry string) bool { return strings.HasPrefix(entry, "GIT_OPTIONAL_LOCKS=") })
	if b.callerLocks != "" {
		b.env = append(b.env, b.callerLocks)
	}
}

// isReleaseVersion is the one version check of prep and release.
func isReleaseVersion(version string) bool {
	rest, ok := strings.CutPrefix(version, "v")
	return ok && (strictSemver.MatchString(rest) || datedVersion.MatchString(rest))
}

// validMessage applies the release message rules and prints the first broken one.
func (b *builder) validMessage(prefix, message string) bool {
	reason := ""
	switch {
	case message == "":
		reason = "message must be non-empty"
	case len(message) > 80:
		reason = fmt.Sprintf("message must be 80 bytes or fewer (got %d)", len(message))
	case strings.Contains(message, "|"):
		reason = "message must fit one Markdown table cell and cannot contain |"
	case strings.ContainsAny(message, "\n\r"):
		reason = "message must be one line"
	}
	if reason != "" {
		fmt.Fprintf(b.stderr, "%s: %s\n", prefix, reason)
	}
	return reason == ""
}

// awkQuote quotes text as the Bash scripts' awk quoting does: as goQuote, but
// awk reads a final newline as the end of the last line and drops it.
func awkQuote(text string) string { return goQuote(strings.TrimSuffix(text, "\n")) }

// shellQuote quotes one shell argument in single quotes.
func shellQuote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

// fail prints a release failure on standard error: in red, but plain in Go,
// whose Bash _failure printed no color.
func (b *builder) fail(format string, args ...any) error {
	text := fmt.Sprintf(format, args...)
	if b.stack != "go" {
		text = b.red3(text)
	}
	fmt.Fprintln(b.stderr, text)
	return errFailed
}

// gitOut runs git and returns its standard output without trailing newlines,
// as a shell command substitution does, and its exit status: 127 when git
// cannot start. quiet drops its standard error, as 2>/dev/null does.
func (b *builder) gitOut(quiet bool, env []string, args ...string) (string, int) {
	cmd := b.command("git", args...)
	cmd.Env = append(slices.Clone(cmd.Env), env...)
	var out bytes.Buffer
	cmd.Stdin, cmd.Stdout = b.stdin, &out
	if !quiet {
		cmd.Stderr = b.stderr
	}
	code := b.exitCode(cmd, b.run(cmd), quiet)
	return strings.TrimRight(out.String(), "\n"), code
}

// gitShow runs git with the build's own output streams.
func (b *builder) gitShow(args ...string) int {
	cmd := b.command("git", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = b.stdin, b.stdout, b.stderr
	return b.exitCode(cmd, b.run(cmd), false)
}

// exitCode turns a finished command's error into a shell exit status.
func (b *builder) exitCode(cmd *exec.Cmd, err error, quiet bool) int {
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case cmd.Err != nil:
		if !quiet {
			fmt.Fprintln(b.stderr, cmd.Err)
		}
		return 127
	case errors.As(err, &exit) && exit.ExitCode() > 0:
		return exit.ExitCode()
	}
	// A child that a signal ended has the shell's status, 128 plus the signal.
	if exit != nil {
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal())
		}
	}
	return 1
}

// coreMain runs the release in a temporary folder outside the work tree,
// which a signal also removes, as _release_core_main does.
func (r *release) coreMain() error {
	b := r.b
	root, err := b.releaseTempRoot("release")
	if err != nil {
		return err
	}
	prefix := "gavel-release."
	if r.golang {
		prefix = "gavel-go-release."
	}
	b.mu.Lock()
	dir, err := os.MkdirTemp(root, prefix)
	if err == nil {
		b.owned = dir
	}
	b.mu.Unlock()
	if err != nil {
		return b.fail("release: create invocation-owned temporary directory failed")
	}
	stop := b.trapSignalsAfterChild()
	defer stop()
	r.dir = dir
	b.setenv("TMPDIR", root)
	err = r.run()
	// As in Bash, a failed removal prints its error but keeps the release's
	// status; the Go release fails a release that passed.
	if cleanupErr := b.cleanup(); err == nil && cleanupErr != nil && r.golang {
		err = errFailed
	}
	return err
}

// releaseTempRoot finds a writable temporary folder outside the work tree,
// even when TMPDIR is relative or a link.
func (b *builder) releaseTempRoot(operation string) (string, error) {
	worktree, code := b.gitOut(true, nil, "rev-parse", "--show-toplevel")
	if code != 0 {
		worktree = b.dir
	}
	worktree, err := enter(worktree)
	if err != nil {
		return "", errFailed
	}
	tmp := b.getenv("TMPDIR")
	if tmp == "" {
		tmp = "/tmp"
	}
	for _, candidate := range []string{tmp, "/tmp", "/var/tmp"} {
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Join(b.dir, candidate)
		}
		resolved, err := enter(candidate)
		if err != nil || !writable(resolved) || strings.HasPrefix(resolved+"/", worktree+"/") {
			continue
		}
		return resolved, nil
	}
	return "", b.fail("%s: no writable temporary directory outside the worktree; set TMPDIR to an external writable directory and retry", operation)
}

// enter resolves the folder that cd path && pwd -P would print, and fails
// where cd fails: on a missing path, a file, or a folder it cannot search.
func enter(path string) (string, error) {
	resolved, err := physical(path)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(resolved); err != nil || !info.IsDir() || !searchable(resolved) {
		return "", errFailed
	}
	return resolved, nil
}

// run is _release_core_run with the DOC, Swift or Rust release hooks.
func (r *release) run() error {
	b := r.b
	if err := r.validate(); err != nil {
		return err
	}
	branch, head, err := b.checkedHead("release", false)
	if err != nil {
		return err
	}
	r.choosePush()
	if err := r.validatePrepared(); err != nil {
		return err
	}
	candidate, err := r.captureTree("candidate.index", head)
	if err != nil {
		return err
	}
	status, code := b.gitOut(true, nil, "status", "--porcelain", "--untracked-files=all")
	if code != 0 {
		return b.fail("release: inspect index and working tree failed")
	}
	// A repository with no commits has no HEAD: the release creates the first
	// commit, so the candidate is compared with the empty tree and never retried.
	var base string
	if head == "" {
		if base, code = b.gitOut(true, nil, "hash-object", "-t", "tree", os.DevNull); code != 0 {
			return b.fail("release: resolve the empty tree failed; check the Git installation and retry")
		}
	} else if base, code = b.gitOut(true, nil, "rev-parse", head+"^{tree}"); code != 0 {
		return b.fail("release: cannot read the tree at HEAD")
	}
	retry := false
	if head != "" && status == "" {
		if r.headMessage() != r.message {
			return b.fail("release: clean tree is not a retry because the full HEAD commit message differs from the release message")
		}
		retry = true
	} else if candidate == base {
		return b.fail("release: no candidate tree changes are available to commit")
	}
	// The release command names the tree prep left; a retry's commit holds it.
	released := candidate
	if retry {
		released = base
	}
	if released != r.tree {
		return b.fail("release: the files differ from the tree prep prepared; undo the changes made since prep and rerun the release command")
	}
	if err := r.preview(retry, head, base, candidate); err != nil {
		return err
	}
	if !r.approve() {
		fmt.Fprintln(b.stderr, "release aborted")
		return errFailed
	}
	if r.approved != nil {
		r.approved()
	}
	currentBranch, currentHead, err := b.checkedHead("release", false)
	if err != nil {
		return err
	}
	if currentBranch != branch {
		return b.fail("release: branch changed after approval")
	}
	if currentHead != head {
		return b.fail("release: HEAD changed after approval")
	}
	completed := ""
	if retry {
		status, code := b.gitOut(true, nil, "status", "--porcelain", "--untracked-files=all")
		if code != 0 {
			return b.fail("release: cannot read Git status on retry")
		}
		if status != "" {
			return b.fail("release: retry tree changed after approval")
		}
		if r.headMessage() != r.message {
			return b.fail("release: retry commit message changed after approval")
		}
		if err := r.validatePrepared(); err != nil {
			return err
		}
		completed = "git commit (retry)"
	} else {
		current, err := r.captureTree("recheck.index", currentHead)
		if err != nil {
			return err
		}
		if current != candidate {
			return b.fail("release: candidate tree changed after approval; nothing was staged")
		}
		if err := r.step("git add", completed, "add", "-A", "--", "."); err != nil {
			return err
		}
		completed = "git add"
		if staged, _ := b.gitOut(true, nil, "write-tree"); staged != candidate {
			return b.fail("release: staged tree differs from the approved candidate; inspect the index before retrying")
		}
		if err := r.step("git commit", completed, "commit", "--cleanup=verbatim", "-m", r.message); err != nil {
			return err
		}
		completed = "git add, git commit"
		if err := r.verifyCommit(candidate); err != nil {
			undo := "git update-ref -d HEAD"
			if head != "" {
				undo = "git reset --soft " + head
			}
			b.fail("recovery: no tag or push was attempted; to undo the release commit and keep its files, run:")
			return b.fail("  %s", undo)
		}
	}
	// The Go release compiles, checks and installs its utilities before the tag.
	if r.golang {
		if err := r.goAfterCommit(); err != nil {
			return err
		}
		completed += ", release compilation and installation"
	}
	// A DOC release makes an annotated tag that holds the release message; a
	// Swift, Rust or Go release makes a lightweight tag.
	if err := r.step("git tag", completed, r.tagArgs()...); err != nil {
		return err
	}
	completed += ", git tag"
	tagged, _ := b.gitOut(true, nil, "rev-parse", r.tag+"^{commit}")
	verified, _ := b.gitOut(true, nil, "rev-parse", "HEAD")
	if tagged != verified {
		return b.fail("release: created tag does not identify verified HEAD; push was not attempted")
	}
	if err := r.step("git push tag", completed, "push", "origin", r.tag); err != nil {
		return err
	}
	completed += ", git push tag"
	return r.step("git push branch", completed, r.push...)
}

// strict reports whether the release takes only a strict version and makes a
// lightweight tag, as the Swift, Rust and Go releases do.
func (r *release) strict() bool { return r.swift || r.rust || r.golang }

// tagArgs is the git tag command of _release_stack_tag.
func (r *release) tagArgs() []string {
	if r.strict() {
		return []string{"tag", r.tag}
	}
	return []string{"tag", "-a", r.tag, "-m", r.message, "--cleanup=verbatim"}
}

// validate repeats the version, message and Git checks of the release. The
// Go release checks the work tree here, and the rest in goValidatePrepared.
func (r *release) validate() error {
	b := r.b
	if r.golang {
		return b.ensureGitRepo("release")
	}
	switch {
	case r.strict() && !strictTag.MatchString(r.tag):
		return b.fail("release: version must match strict vMAJOR.MINOR.PATCH")
	case !r.strict() && !isReleaseVersion(r.tag):
		return b.fail("release: version must match strict vMAJOR.MINOR.PATCH or dated vYY.MM.DDa")
	}
	if !b.validMessage("release", r.message) {
		return errFailed
	}
	if _, code := b.gitOut(true, nil, "rev-parse", "--is-inside-work-tree"); code != 0 {
		return b.fail("release: run from the root of a %s work tree", gitWord(b.stack))
	}
	if _, code := b.gitOut(true, nil, "rev-parse", "-q", "--verify", "refs/tags/"+r.tag); code == 0 {
		return b.fail("release: tag %s already exists", r.tag)
	}
	return nil
}

// choosePush pushes the branch plainly when it tracks an upstream, and sets
// origin as its upstream when it has none. With an upstream, the Rust push
// names no ref, so Git's push configuration picks it; the others push HEAD.
// The preview, the push and the recovery text all use r.push.
func (r *release) choosePush() {
	r.push = []string{"push", "-u", "origin", "HEAD"}
	if _, code := r.b.gitOut(true, nil, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"); code == 0 {
		r.push = []string{"push", "origin", "HEAD"}
		if r.rust || r.golang {
			r.push = []string{"push", "origin"}
		}
	}
}

// validatePrepared refuses a release that prep did not prepare here: the
// exact CHANGELOG row right after Unreleased. A Swift or Rust release first
// checks that no dependency override points into a declared child, and a Rust
// release then checks the prepared Cargo.toml version.
func (r *release) validatePrepared() error {
	b := r.b
	if r.golang {
		return r.goValidatePrepared()
	}
	if r.strict() {
		if err := b.childOverrides("release"); err != nil {
			return err
		}
	}
	quote := awkQuote
	if r.rust {
		quote = sedQuote
	}
	refuse := func(condition string) error {
		return b.fail("release: %s in %s; run ./build.sh prep %s %s in the intended repository", condition, b.dir, r.tag, quote(r.message))
	}
	path := filepath.Join(b.dir, "CHANGELOG.md")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return refuse("CHANGELOG.md is missing")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		// awk names the file it cannot read before the refusal.
		fmt.Fprintln(b.stderr, err)
	}
	if err != nil || !changelogShape(data) {
		return refuse("CHANGELOG.md does not use the canonical changelog heading and two-column table shape")
	}
	version := strings.TrimPrefix(r.tag, "v")
	if !changelogReleaseRow(data, version, r.message) {
		return refuse(fmt.Sprintf("CHANGELOG.md must contain the exact row | %s | %s | immediately after Unreleased", version, r.message))
	}
	if !r.rust || b.rustNoPackage() {
		return nil
	}
	cargo, ok := b.cargoVersion(filepath.Join(b.dir, "Cargo.toml"))
	if !ok {
		return refuse("Cargo.toml: " + cargo)
	}
	if cargo != version {
		return refuse(fmt.Sprintf("prepared Cargo.toml [package].version is %s; require %s", cargo, version))
	}
	return nil
}

// changelogLines splits a file into lines as awk reads records.
func changelogLines(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// changelogShape checks the canonical heading and two-column table.
func changelogShape(data []byte) bool {
	lines := changelogLines(data)
	if len(lines) < 5 {
		return false
	}
	for i, want := range []string{"# Changelog", "", "| Version | Summary |", "|---------|---------|", "| Unreleased | |"} {
		if lines[i] != want {
			return false
		}
	}
	for _, line := range lines[4:] {
		if !changelogRow.MatchString(line) {
			return false
		}
	}
	return true
}

// changelogReleaseRow checks that the release row appears once, on line 6.
func changelogReleaseRow(data []byte, version, message string) bool {
	row := "| " + version + " | " + message + " |"
	lines := changelogLines(data)
	return changelogShape(data) && len(lines) >= 6 && lines[5] == row && slices.Index(lines[6:], row) < 0
}

// headMessage returns HEAD's full commit message without trailing newlines.
func (r *release) headMessage() string {
	message, _ := r.b.gitOut(true, nil, "show", "-s", "--format=%B", "HEAD")
	return message
}

// captureTree writes the work tree, as git add -A sees it, into a temporary
// index that starts from the checked commit, and returns its tree.
func (r *release) captureTree(name, base string) (string, error) {
	return r.b.captureTree(r.dir, name, base, "release")
}

// captureTree is _capture_worktree_tree: it writes the work tree into the
// index name in folder dir, which starts from base, the checked commit, or
// empty before the first commit. prefix names prep or release in a failure.
func (b *builder) captureTree(dir, name, base, prefix string) (string, error) {
	index := filepath.Join(dir, name)
	_ = os.Remove(index)
	env := []string{"GIT_INDEX_FILE=" + index}
	if base != "" {
		if _, code := b.gitOut(true, env, "read-tree", base); code != 0 {
			return "", b.fail("%s: initialize temporary candidate index failed", prefix)
		}
	}
	if _, code := b.gitOut(true, env, "add", "-A", "--", "."); code != 0 {
		return "", b.fail("%s: capture candidate files in temporary index failed", prefix)
	}
	tree, code := b.gitOut(true, env, "write-tree")
	if code != 0 {
		return "", b.fail("%s: write candidate tree failed", prefix)
	}
	return tree, nil
}

// preview prints the release, its files and its steps.
func (r *release) preview(retry bool, head, base, candidate string) error {
	b := r.b
	fmt.Fprintf(b.stdout, "%s %s\n", b.yel7("release tag:"), b.grn3(r.tag))
	fmt.Fprintf(b.stdout, "%s %s\n", b.yel7("release message:"), b.grn3(awkQuote(r.message)))
	fmt.Fprintf(b.stdout, "%s %s\n", b.yel7("remote:"), b.cya4("origin"))
	var code int
	switch {
	case retry:
		fmt.Fprintln(b.stdout, b.yel7("\nRetry commit files:"))
		code = b.gitShow("diff-tree", "--no-commit-id", "--name-status", "-r", "HEAD")
	case head != "":
		fmt.Fprintln(b.stdout, b.yel7("\nCandidate tree files:"))
		code = b.gitShow("diff", "--name-status", "HEAD", candidate)
	default:
		fmt.Fprintln(b.stdout, b.yel7("\nCandidate tree files:"))
		code = b.gitShow("diff", "--name-status", base, candidate)
	}
	if code != 0 {
		return errFailed
	}
	fmt.Fprintln(b.stdout, b.yel7("\nrelease sequence:"))
	if retry {
		fmt.Fprintln(b.stdout, "- reuse the displayed clean HEAD commit")
	} else {
		fmt.Fprintln(b.stdout, "- git add -A and verify the staged tree")
		fmt.Fprintf(b.stdout, "- git commit --cleanup=verbatim -m %s and verify the committed tree\n", awkQuote(r.message))
	}
	if r.golang {
		r.goSequence()
	}
	if r.strict() {
		fmt.Fprintf(b.stdout, "- git tag %s\n", r.tag)
	} else {
		fmt.Fprintf(b.stdout, "- git tag -a %s -m %s --cleanup=verbatim\n", r.tag, shellQuote(r.message))
	}
	fmt.Fprintf(b.stdout, "- git push origin %s\n", r.tag)
	fmt.Fprintf(b.stdout, "- git %s\n", strings.Join(r.push, " "))
	return nil
}

// approve asks for approval, or takes it from --yes, and reports a yes.
func (r *release) approve() bool {
	b := r.b
	fmt.Fprint(b.stdout, b.yel7("Review the file list and sequence above. Proceed with release? (y/N): "))
	if r.yes {
		fmt.Fprintln(b.stdout, "y (--yes)")
		return true
	}
	answer := readLine(b.stdin)
	return answer == "y" || answer == "Y"
}

// readLine reads one line a byte at a time, as the shell's read does, so the
// rest of the input stays for later readers. A last line may lack its newline,
// and read drops NUL bytes.
func readLine(in io.Reader) string {
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := in.Read(buf)
		if n == 1 {
			if buf[0] == '\n' {
				return string(line)
			}
			if buf[0] != 0 {
				line = append(line, buf[0])
			}
		}
		if err != nil {
			return string(line)
		}
	}
}

// verifyCommit checks the new commit's tree and message, and a clean tree.
func (r *release) verifyCommit(candidate string) error {
	b := r.b
	committed, code := b.gitOut(true, nil, "rev-parse", "HEAD^{tree}")
	if code != 0 {
		return b.fail("release: resolve committed tree failed")
	}
	if committed != candidate {
		return b.fail("release: new commit differs from the approved candidate tree")
	}
	if r.headMessage() != r.message {
		return b.fail("release: new commit message differs from the approved release message")
	}
	status, code := b.gitOut(true, nil, "status", "--porcelain", "--untracked-files=all")
	if code != 0 {
		return b.fail("release: cannot read Git status after commit")
	}
	if status != "" {
		return b.fail("release: working tree is not clean after commit")
	}
	return nil
}

// step runs one release Git step and prints its recovery on failure.
func (r *release) step(name, completed string, args ...string) error {
	b := r.b
	fmt.Fprintf(b.stdout, "%s %s\n", b.yel7("running:"), b.grn3("git "+strings.Join(args, " ")))
	code := b.gitShow(args...)
	if code == 0 {
		return nil
	}
	w := b.stderr
	fmt.Fprintf(w, "%s failed: %s failed: exit status %d\n", name, name, code)
	if completed == "" {
		return errFailed
	}
	fmt.Fprintf(w, "\ncompleted before failure: %s\n", completed)
	push := strings.Join(r.push, " ")
	switch all := "," + completed + ","; {
	case strings.Contains(all, ", git push tag,"):
		fmt.Fprintf(w, "\nrecovery: tag %s was pushed but the branch push failed\n", r.tag)
		fmt.Fprintf(w, "  to retry: git %s\n", push)
	case strings.Contains(all, ", git tag,"):
		fmt.Fprintf(w, "\nrecovery: tag %s exists locally but was not pushed\n", r.tag)
		fmt.Fprintf(w, "  to retry push: git push origin %s && git %s\n", r.tag, push)
		fmt.Fprintf(w, "  to remove tag: git tag -d %s\n", r.tag)
	case strings.Contains(all, "git commit"):
		fmt.Fprintf(w, "\nrecovery: the approved release commit exists without tag %s\n", r.tag)
		fmt.Fprintln(w, "  fix the reported problem, then rerun the same release command")
	case strings.Contains(all, "git add"):
		fmt.Fprintln(w, "\nrecovery: the repository index may contain the approved candidate")
		fmt.Fprintln(w, "  inspect the index and working tree before retrying the release command")
	}
	return errFailed
}

// checkedHead checks the branch policy and returns HEAD's branch ref and
// commit; the commit is empty before the first commit. Release always needs
// an attached branch; Go prep, with detached, also takes a detached commit.
func (b *builder) checkedHead(prefix string, detached bool) (string, string, error) {
	branchRef, code := b.gitOut(true, nil, "symbolic-ref", "-q", "HEAD")
	switch {
	case code == 1 && detached:
		commit, code := b.gitOut(true, nil, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
		if code != 0 || commit == "" {
			return "", "", b.fail("%s: cannot read HEAD", prefix)
		}
		return "", commit, nil
	case code == 1:
		return "", "", b.fail("%s: HEAD is detached; check out the release branch and rerun the %s command", prefix, prefix)
	case code != 0 || !strings.HasPrefix(branchRef, "refs/heads/"):
		return "", "", b.fail("%s: cannot read the current branch", prefix)
	}
	branch := strings.TrimPrefix(branchRef, "refs/heads/")
	want, code := b.gitOut(true, nil, "symbolic-ref", "-q", "refs/remotes/origin/HEAD")
	switch code {
	case 0:
		want = strings.TrimPrefix(want, "refs/remotes/origin/")
	case 1:
		want = "main"
	default:
		return "", "", b.fail("%s: cannot read the default branch for origin", prefix)
	}
	if branch != want {
		return "", "", b.fail("%s: branch %s is not the release branch %s; check out %s and rerun", prefix, branch, want, want)
	}
	// Resolve HEAD independently of the listing. Only a quiet missing revision,
	// an empty listing and a confirmed absent branch can mean a first commit.
	commit, code := b.gitOut(true, nil, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	listed, listCode := b.gitOut(false, nil, "for-each-ref", "--format=%(objectname)", "--", branchRef)
	if listCode != 0 {
		return "", "", b.fail("%s: cannot read HEAD", prefix)
	}
	if code == 1 && commit+listed == "" && b.branchRefMissing(branchRef) {
		return branchRef, "", nil
	}
	if listed != commit {
		return "", "", b.fail("%s: cannot read HEAD consistently with %s", prefix, branchRef)
	}
	if code != 0 || commit == "" {
		return "", "", b.fail("%s: cannot read HEAD", prefix)
	}
	return branchRef, commit, nil
}

// branchRefMissing needs an independent check for a missing ref: an empty
// listing alone can also mean that Git could not read a branch folder.
func (b *builder) branchRefMissing(ref string) bool {
	_, code := b.gitOut(true, nil, "show-ref", "--exists", ref)
	switch code {
	case 2:
		return true
	case 129: // Older Git does not know --exists.
	default:
		return false
	}
	// On older Git, check the named ref directly, packed refs included. A
	// broken loose ref or an unreadable path is not absent.
	if _, code := b.gitOut(true, nil, "show-ref", "--verify", "--quiet", ref); code != 1 {
		return false
	}
	path, code := b.gitOut(false, nil, "rev-parse", "--git-path", ref)
	if code != 0 || path == "" || present(b.at(path)) {
		return false
	}
	for strings.Contains(path, "/") {
		path = path[:strings.LastIndex(path, "/")]
		if !present(b.at(path)) {
			continue
		}
		info, err := os.Stat(b.at(path))
		return err == nil && info.IsDir() && searchable(b.at(path))
	}
	return true
}

// at resolves a path that Git printed relative to the build folder.
func (b *builder) at(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(b.dir, path)
}

// present reports whether path exists or is a link, as -e or -L does.
func present(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Lstat(path)
	return err == nil
}
