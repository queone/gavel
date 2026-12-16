// Package build runs a repository's build for gavel build. The repository's
// build.sh launcher starts it with the stack and the gavel version it pins.
package build

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Module is gavel's own module path. A worktree build runs only there.
const Module = "github.com/queone/gavel"

// worktree is the pin that gavel's own launcher passes, so gavel builds
// itself with the code in its working tree.
const worktree = "worktree"

// manifests maps each stack's manifest to the stack.
var manifests = []struct{ file, stack string }{
	{"go.mod", "go"}, {"Cargo.toml", "rust"}, {"Package.swift", "swift"},
}

// Main runs gavel build with args STACK PIN [flag ...] in the current folder
// and returns the exit status. version is this gavel's version, vX.Y.Z.
func Main(version string, args []string, stdout, stderr io.Writer) int {
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "build: cannot read the current folder:", err)
		return 1
	}
	b := newBuilder(dir, stdout, stderr)
	return b.main(version, args)
}

func (b *builder) main(version string, args []string) int {
	if !supported {
		fmt.Fprintln(b.stderr, "gavel build: runs only on Unix systems, where build.sh runs")
		return 2
	}
	if len(args) >= 2 && args[1] == worktree {
		b.dropLaunchCopy()
	}
	stacks := []string{"go", "rust", "swift", "doc"}
	if len(args) < 2 || !slices.Contains(stacks, args[0]) {
		fmt.Fprintln(b.stderr, "gavel build: run ./build.sh, which passes the stack and the gavel version it pins")
		return 2
	}
	stack, pin := args[0], args[1]
	switch {
	case pin == worktree && !b.isGavel():
		fmt.Fprintln(b.stderr, "gavel build: worktree builds only gavel itself; run ./build.sh")
		return 2
	case pin != worktree && pin != version:
		fmt.Fprintf(b.stderr, "gavel build: build.sh pins gavel %s, but this is gavel %s; run ./build.sh\n", pin, version)
		return 2
	}
	b.worktree = pin == worktree
	b.stack = stack
	if stack == "doc" {
		// As the DOC main routes it, prep and a version first are the release
		// commands, which read no manifest.
		if len(args) > 2 && args[2] == "prep" {
			return b.prepMain(args[3:])
		}
		if len(args) > 2 && releaseShape.MatchString(args[2]) {
			return b.releaseMain(args[2:])
		}
		if code := b.docArgs(args[2:]); code >= 0 {
			return code
		}
		if code := b.detect(stack); code != 0 {
			return code
		}
		return b.status(b.markdownChecks())
	}
	if stack == "swift" || stack == "rust" || stack == "go" {
		// As the Swift, Rust and Go mains route them, before the build flags
		// and the manifest check. The Go main sent any v*.*.* to the release,
		// which refuses one that is not strict.
		shape := swiftReleaseShape
		if stack == "go" {
			shape = goReleaseShape
		}
		if len(args) > 2 && args[2] == "prep" {
			return b.prepMain(args[3:])
		}
		if len(args) > 2 && shape.MatchString(args[2]) {
			return b.releaseMain(args[2:])
		}
	}
	verbose, markdown, code := b.flags(args[2:])
	if code >= 0 {
		return code
	}
	if code := b.detect(stack); code != 0 {
		return code
	}
	if markdown {
		return b.status(b.markdownRun())
	}
	switch stack {
	case "rust":
		return b.status(b.rustBuild(verbose))
	case "swift":
		return b.status(b.swiftBuild(verbose))
	}
	return b.status(b.goBuild(verbose))
}

// launchCopy prefixes the private folder that gavel's own launcher builds
// this binary into for one run; launchCopyVar names that folder.
const (
	launchCopy    = "gavel-self."
	launchCopyVar = "GAVEL_LAUNCH_COPY"
)

// dropLaunchCopy removes this binary and then its folder, only when the
// launcher named that folder in GAVEL_LAUNCH_COPY and it is a gavel-self.*
// folder. It never removes another file: a folder that holds more stays.
// Unix lets a running program's file go, so the folder is gone however the
// build ends.
func (b *builder) dropLaunchCopy() {
	named := b.getenv(launchCopyVar)
	exe, err := os.Executable()
	if named == "" || err != nil {
		return
	}
	dir, err1 := filepath.EvalSymlinks(filepath.Dir(exe))
	want, err2 := filepath.EvalSymlinks(named)
	if err1 != nil || err2 != nil || dir != want || !strings.HasPrefix(filepath.Base(dir), launchCopy) {
		return
	}
	if os.Remove(exe) == nil {
		_ = os.Remove(dir)
	}
}

// status turns a step result into an exit status.
func (b *builder) status(err error) int {
	if err == nil {
		return 0
	}
	if msg := err.Error(); msg != "" {
		fmt.Fprintln(b.stderr, msg)
	}
	return 1
}

// flags reads the build flags. It returns an exit status of 0 or more when the
// build must stop: after help, or on a refused argument.
func (b *builder) flags(args []string) (verbose, markdown bool, code int) {
	if len(args) == 1 && slices.Contains([]string{"-h", "-?", "--help"}, args[0]) {
		b.usage()
		return false, false, 0
	}
	for _, arg := range args {
		switch arg {
		case "-v", "--verbose":
			verbose = true
		case "-m", "--markdown":
			markdown = true
		case "-h", "-?", "--help":
			fmt.Fprintln(b.stderr, "help flags must be used by themselves")
			return false, false, 2
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(b.stderr, "unsupported option %s; use -v, --verbose or -m, --markdown\n", goQuote(arg))
			} else {
				fmt.Fprintf(b.stderr, "unsupported argument %s; run ./build.sh with no target names\n", goQuote(arg))
			}
			return false, false, 2
		}
	}
	return verbose, markdown, -1
}

func (b *builder) usage() {
	fmt.Fprintf(b.stdout, "%s %s\n", b.bold(b.whi5("Usage:")), "build [-v|--verbose] [-m|--markdown]")
	for _, line := range [][2]string{
		{"-v, --verbose", verboseHelp[b.stack]},
		{"-m, --markdown", "run only the Markdown checks for a Markdown-only change"},
		{"-h, -?, --help", "show this help"},
	} {
		pad := "  "
		if col := 2 + len(line[0]); col < 38 {
			pad = strings.Repeat(" ", 38-col)
		}
		fmt.Fprintf(b.stdout, "  %s%s%s\n", line[0], pad, line[1])
	}
}

// docArgs reads a DOC build's arguments, which take no flags: the build is
// the two Markdown checks. It returns an exit status of 0 or more when the
// build must stop: after help, or on any other argument.
func (b *builder) docArgs(args []string) int {
	if len(args) == 1 && slices.Contains([]string{"-h", "-?", "--help"}, args[0]) {
		fmt.Fprintln(b.stdout, b.bold(b.whi5("Usage:")))
		for _, line := range []string{
			"build",
			`build prep [--dry-run|-n] VERSION "release message"`,
			`build VERSION "release message" --tree=TREE [--yes|-y]`,
			"-h, -?, --help" + strings.Repeat(" ", 38-2-len("-h, -?, --help")) + "show this help",
		} {
			fmt.Fprintf(b.stdout, "  %s\n", line)
		}
		fmt.Fprint(b.stdout, "\nWith no arguments, check Markdown for bare AC, AT, and IE identifiers, check\n"+
			"plan.md, and write nothing. VERSION is vMAJOR.MINOR.PATCH or dated vYY.MM.DDa.\n")
		return 0
	}
	if len(args) > 0 {
		fmt.Fprintf(b.stderr, "build: unsupported argument %s; run ./build.sh alone, or with prep, a release version, or --help\n", goQuote(args[0]))
		return 2
	}
	return -1
}

// detect refuses a folder whose manifests name no stack or another stack
// than the launcher's.
func (b *builder) detect(stack string) int {
	var found []string
	named := ""
	for _, m := range manifests {
		if _, err := os.Lstat(filepath.Join(b.dir, m.file)); err == nil {
			found = append(found, m.file)
			named = m.stack
		}
	}
	switch {
	case len(found) > 1:
		fmt.Fprintf(b.stderr, "build: found %s; keep the manifest of one stack\n", strings.Join(found, " and "))
		return 1
	case len(found) == 1 && named != stack:
		fmt.Fprintf(b.stderr, "build: found %s, which names the %s stack, but build.sh is the %s launcher; keep one stack\n", found[0], named, stack)
		return 1
	}
	return 0
}

// isGavel reports whether the folder is gavel's own repository.
func (b *builder) isGavel() bool {
	if _, err := os.Stat(filepath.Join(b.dir, "cmd", "gavel", "main.go")); err != nil {
		return false
	}
	return goModule(b.dir, false) == Module
}

// goModule returns the module path that dir/go.mod declares, or "". With
// strip, it drops a trailing /v<major> element.
func goModule(dir string, strip bool) string {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return ""
	}
	path := ""
	for line := range strings.Lines(string(data)) {
		if fields := strings.Fields(line); len(fields) > 1 && fields[0] == "module" {
			path = fields[1]
			break
		}
	}
	if strip {
		if i := strings.LastIndex(path, "/v"); i >= 0 {
			if major := path[i+2:]; len(major) >= 1 && len(major) <= 3 && major[0] != '0' && strings.Trim(major, "0123456789") == "" {
				path = path[:i]
			}
		}
	}
	return path
}

// command returns a command that runs in the build folder with the build's
// environment. A missing program fails when it starts.
func (b *builder) command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	if !strings.Contains(name, "/") {
		if path, err := lookPath(name, b.getenv("PATH")); err == nil {
			cmd.Path, cmd.Err = path, nil
		} else {
			cmd.Err = fmt.Errorf("%s: command not found", name)
		}
	}
	cmd.Dir = b.dir
	cmd.Env = b.env
	return cmd
}

// lookPath finds name on path, the build's PATH.
func lookPath(name, path string) (string, error) {
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			dir = "."
		}
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

// output runs name and returns its standard output. Its standard error goes
// to the build's.
func (b *builder) output(name string, args ...string) (string, error) {
	cmd := b.command(name, args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, b.stderr
	if err := b.run(cmd); err != nil {
		if cmd.Err != nil {
			fmt.Fprintln(b.stderr, cmd.Err)
		}
		return out.String(), err
	}
	return out.String(), nil
}

// combined runs name and returns its standard output and error together.
func (b *builder) combined(name string, args ...string) (string, error) {
	cmd := b.command(name, args...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := b.run(cmd)
	if cmd.Err != nil {
		fmt.Fprintf(&buf, "%v\n", cmd.Err)
	}
	return buf.String(), err
}

// streaming prints the command, then runs it with its output on the build's.
// A failure names the command and its exit status.
func (b *builder) streaming(name string, args ...string) error {
	line := strings.Join(append([]string{name}, args...), " ")
	fmt.Fprintf(b.stdout, "    %s\n", b.grn3(line))
	cmd := b.command(name, args...)
	cmd.Stdout, cmd.Stderr = b.stdout, b.stderr
	if err := b.run(cmd); err != nil {
		if cmd.Err != nil {
			fmt.Fprintln(b.stderr, cmd.Err)
		}
		return fmt.Errorf("%s failed: exit status %d", line, exitStatus(err))
	}
	return nil
}

// exitStatus returns a failed command's exit status, or 127 when it did not start.
func exitStatus(err error) int {
	if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() > 0 {
		return exit.ExitCode()
	}
	if _, ok := err.(*exec.ExitError); ok {
		return 1
	}
	return 127
}

// indented prints text with each line indented four spaces and FAIL lines red.
func (b *builder) indented(text string) {
	text = strings.TrimRight(text, "\n")
	for line := range strings.SplitSeq(text, "\n") {
		if strings.Contains(line, "FAIL") {
			line = b.red3(line)
		}
		fmt.Fprintf(b.stdout, "    %s\n", line)
	}
}

// blank reports whether text holds only white space.
func blank(text string) bool { return strings.TrimSpace(text) == "" }

// step prints a step heading after a blank line.
func (b *builder) step(title string) { fmt.Fprintf(b.stdout, "\n%s\n", b.yel7(title)) }

// goQuote quotes text as Go does for bytes: escapes for backslash, the double
// quote and control bytes, every other byte as it is.
func goQuote(text string) string {
	var s strings.Builder
	s.WriteByte('"')
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch c {
		case '\\':
			s.WriteString(`\\`)
		case '"':
			s.WriteString(`\"`)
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
		default:
			if c < 32 || c == 127 {
				fmt.Fprintf(&s, `\x%02x`, c)
			} else {
				s.WriteByte(c)
			}
		}
	}
	s.WriteByte('"')
	return s.String()
}
