package build

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// errQuiet fails a step whose message is already printed.
var errQuiet = errors.New("")

// staticcheckPin is the only staticcheck the build runs.
const staticcheckPin = "honnef.co/go/tools/cmd/staticcheck@v0.8.2"

// goBuild builds the repository: child repositories first, then the Go steps.
func (b *builder) goBuild(verbose bool) error {
	stop := b.trapSignals()
	defer stop()
	defer b.cleanup()
	// Each child pins its own toolchain, and its launcher may need a newer Go
	// than this go.mod names, so the pin waits until the children are built.
	if err := b.buildChildren(); err != nil {
		return err
	}
	b.pinToolchain()
	if b.noPackage() {
		fmt.Fprintf(b.stdout, "\n%s\n\n", b.yel7("==> Skip Go steps: no .go files yet"))
		return b.markdownChecks()
	}
	if _, err := os.Lstat(filepath.Join(b.dir, "go.mod")); err != nil {
		return errors.New("build: go.mod is missing; run go mod init <module-path> and retry")
	}
	targets, versions, err := b.programVersions()
	if err != nil {
		return err
	}

	owned, err := os.MkdirTemp(tmpRoot(b.getenv("TMPDIR")), "gavel-go-build.")
	if err != nil {
		return errors.New("build: create owned temporary directory failed")
	}
	b.mu.Lock()
	b.owned = owned
	b.mu.Unlock()

	// Codex marks its macOS sandbox with CODEX_SANDBOX=seatbelt. A build there
	// installs into its own temporary folder and leaves the real bin folder alone.
	sandboxed := b.getenv("CODEX_SANDBOX") == "seatbelt"
	if sandboxed {
		if err := b.sandboxSetup(owned); err != nil {
			return err
		}
	}
	gopath, err := b.goEnv("GOPATH")
	if err != nil {
		return err
	}
	ext, err := b.goEnv("GOEXE")
	if err != nil {
		return err
	}
	binDir := gopath + "/bin"
	installDir := installFolder(owned, binDir, sandboxed)
	if sandboxed {
		if err := os.MkdirAll(installDir, 0o755); err != nil {
			return fmt.Errorf("build: create temporary install folder failed: %s", installDir)
		}
	}

	if err := b.markdownChecks(); err != nil {
		return err
	}

	b.step("==> Pin the Go toolchain from go.mod")
	fmt.Fprintf(b.stdout, "    GOTOOLCHAIN=%s\n", b.getenv("GOTOOLCHAIN"))

	child, err := b.workspaceChild()
	if err != nil {
		return err
	}
	if child != "" {
		b.step("==> Skip go mod tidy while go.work names child " + child + "; the release rebuild runs it")
	} else {
		b.step("==> Update go.mod to reflect actual dependencies")
		if err := b.streaming("go", "mod", "tidy"); err != nil {
			return err
		}
	}

	b.step("==> Format Go code according to standard rules")
	fmtOut, _ := b.combined("go", "fmt", "./...")
	if !blank(fmtOut) {
		b.indented(fmtOut)
		return errors.New("go fmt found files that need formatting")
	}
	fmt.Fprintf(b.stdout, "    %s\n", "No formatting changes needed.")

	if err := b.goFix(); err != nil {
		return err
	}
	// The pin check reads the code after format and fix, which can rewrite it.
	if b.worktree {
		if err := b.checkPin(); err != nil {
			return err
		}
	}

	b.step("==> Check code for potential issues")
	vetOut, vetErr := b.combined("go", "vet", "./...")
	switch {
	case vetErr != nil:
		b.indented(vetOut)
		return errors.New("go vet found issues")
	case !blank(vetOut):
		b.indented(vetOut)
	default:
		fmt.Fprintf(b.stdout, "    %s\n", "No issues found by go vet.")
	}

	cover, err := os.CreateTemp(owned, "build-cover.")
	if err != nil {
		return errors.New("build: create coverage output failed")
	}
	cover.Close()
	b.step("==> Run tests for all packages in the repository")
	run, err := b.runTests(verbose, cover.Name())
	if err != nil {
		return err
	}
	coverOut, err := b.output("go", "tool", "cover", "-func="+cover.Name())
	if err != nil {
		return errQuiet
	}
	for line := range strings.Lines(coverOut) {
		if fields := strings.Fields(line); len(fields) > 0 && strings.HasPrefix(line, "total:") {
			fmt.Fprintf(b.stdout, "    total coverage: %s\n", fields[len(fields)-1])
		}
	}
	if err := b.parallelCheck(run); err != nil {
		return err
	}

	b.step("==> Ensure staticcheck is available")
	staticcheck, err := b.ensureStaticcheck(binDir, ext, owned, sandboxed)
	if err != nil {
		return err
	}
	b.step("==> Analyze Go code for potential issues")
	scOut, scErr := b.combined(staticcheck, "./...")
	switch {
	case scErr != nil:
		b.indented(scOut)
		return b.staticcheckHint(scOut)
	case !blank(scOut):
		b.indented(scOut)
	default:
		fmt.Fprintf(b.stdout, "    %s\n", "No issues found by staticcheck.")
	}

	b.step("==> Building all utilities")
	for _, target := range targets {
		if err := regularOrAbsent(filepath.Join(installDir, target+ext)); err != nil {
			return fmt.Errorf("utility %s: installed destination must be absent or a regular file: %s", target, filepath.Join(installDir, target+ext))
		}
	}
	for _, target := range targets {
		fmt.Fprintf(b.stdout, "\n%s %s\n", b.yel7("==> Building"), b.grn3(target))
		if err := b.streaming("go", "build", "-o", filepath.Join(owned, target+ext), "-ldflags", "-s -w", "./cmd/"+target); err != nil {
			return err
		}
	}
	if len(targets) > 0 {
		b.step("==> Validate compiled utility versions")
	}
	for i, target := range targets {
		compiled := filepath.Join(owned, target+ext)
		if err := b.validateVersion(compiled, target, versions[i]); err != nil {
			return err
		}
		if err := b.validateHelp(compiled, target, versions[i]); err != nil {
			return err
		}
	}
	if err := b.installAll(targets, owned, installDir, binDir, ext, sandboxed); err != nil {
		return err
	}
	return b.cleanup()
}

// installFolder returns where validated utilities go: binDir, or in the
// sandbox a throwaway folder inside the build's own folder owned.
func installFolder(owned, binDir string, sandboxed bool) string {
	if sandboxed {
		return filepath.Join(owned, "installed")
	}
	return binDir
}

// installAll installs each compiled utility from owned into installDir. In the
// sandbox, installDir is inside owned and binDir stays as it was.
func (b *builder) installAll(targets []string, owned, installDir, binDir, ext string, sandboxed bool) error {
	if len(targets) > 0 {
		b.step("==> Install validated utilities")
	}
	for _, target := range targets {
		dest := filepath.Join(installDir, target+ext)
		if err := b.install(filepath.Join(owned, target+ext), dest, target); err != nil {
			return err
		}
		if sandboxed {
			fmt.Fprintf(b.stdout, "    not updated: %s\n", b.cya4(binDir+"/"+target+ext))
		} else {
			fmt.Fprintf(b.stdout, "    installed: %s\n", b.cya4(dest))
		}
	}
	if sandboxed && len(targets) > 0 {
		fmt.Fprintf(b.stdout, "    %s\n", "Codex sandbox: installed commands were not updated; run ./build.sh outside the sandbox to install.")
	}
	return nil
}

// goFix lists the files go fix changes, then runs it.
func (b *builder) goFix() error {
	b.step("==> Automatically fix code for API/language changes")
	// go fix rewrites silently, so list the files its -diff mode names first.
	// That preview exits 1 whenever it shows a change, so its status is ignored.
	preview := b.command("go", "fix", "-diff", "./...")
	var diff strings.Builder
	preview.Stdout = &diff
	_ = b.run(preview)
	var files []string
	for line := range strings.SplitSeq(diff.String(), "\n") {
		if path, ok := strings.CutPrefix(line, "--- "); ok && strings.HasSuffix(path, " (old)") {
			path = strings.TrimSuffix(path, " (old)")
			files = append(files, strings.TrimPrefix(path, b.dir+"/"))
		}
	}
	out, fixErr := b.combined("go", "fix", "./...")
	if !blank(out) {
		b.indented(out)
	}
	if len(files) == 0 {
		fmt.Fprintf(b.stdout, "    %s\n", "No fixes applied.")
	} else {
		fmt.Fprintf(b.stdout, "    %s\n", "Fixed files:")
		b.indented(strings.Join(files, "\n"))
	}
	if fixErr != nil {
		return errors.New("go fix failed")
	}
	return nil
}

// goEnv returns one go env value.
func (b *builder) goEnv(key string) (string, error) {
	out, err := b.output("go", "env", key)
	if err != nil {
		return "", errQuiet
	}
	return strings.TrimRight(out, "\n"), nil
}

// tmpRoot returns TMPDIR, or /tmp, without trailing slashes.
func tmpRoot(dir string) string {
	if dir == "" {
		dir = "/tmp"
	}
	if dir = strings.TrimRight(dir, "/"); dir == "" {
		dir = "/"
	}
	return dir
}

// pinToolchain sets GOTOOLCHAIN from go.mod's toolchain or go directive;
// otherwise it leaves it as it is.
func (b *builder) pinToolchain() {
	data, err := os.ReadFile(filepath.Join(b.dir, "go.mod"))
	if err != nil {
		return
	}
	directive, toolchain := "", ""
	for line := range strings.Lines(string(data)) {
		statement, _, _ := strings.Cut(line, "//")
		fields := strings.Fields(statement)
		if len(fields) != 2 {
			continue
		}
		switch {
		case fields[0] == "toolchain" && toolchain == "":
			toolchain = fields[1]
		case fields[0] == "go" && directive == "":
			directive = fields[1]
		}
	}
	if toolchain != "" {
		if regexp.MustCompile(`^go[0-9]`).MatchString(toolchain) {
			b.setenv("GOTOOLCHAIN", toolchain)
		}
		return
	}
	if directive == "" {
		return
	}
	if regexp.MustCompile(`^[0-9]+\.[0-9]+$`).MatchString(directive) {
		directive += ".0"
	}
	b.setenv("GOTOOLCHAIN", "go"+directive)
}

// noPackage reports whether the repository has no Go code yet: no tracked or
// unignored .go file, with or without go.mod.
func (b *builder) noPackage() bool {
	if !b.inWorkTree() {
		return false
	}
	cmd := b.command("git", "ls-files", "-co", "--exclude-standard", "--", "*.go")
	var out strings.Builder
	cmd.Stdout = &out
	if err := b.run(cmd); err != nil {
		return false
	}
	return out.Len() == 0
}

// inWorkTree reports whether the build folder is inside a Git work tree.
func (b *builder) inWorkTree() bool {
	return b.run(b.command("git", "rev-parse", "--is-inside-work-tree")) == nil
}

// programVersions returns the utilities under cmd/, sorted, and each one's
// declared programVersion.
func (b *builder) programVersions() ([]string, []string, error) {
	// Read cmd/ itself: the checkout path may hold glob characters. Like the
	// shell's cmd/*/main.go, this skips names that start with a dot.
	entries, _ := os.ReadDir(filepath.Join(b.dir, "cmd"))
	var targets, versions []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if info, err := os.Stat(filepath.Join(b.dir, "cmd", entry.Name(), "main.go")); err == nil && info.Mode().IsRegular() {
			targets = append(targets, entry.Name())
		}
	}
	slices.Sort(targets)
	if len(targets) == 0 {
		return nil, nil, nil
	}
	b.step("==> Validate programVersion declarations")
	for _, target := range targets {
		rel := "cmd/" + target + "/main.go"
		data, err := os.ReadFile(filepath.Join(b.dir, rel))
		if err != nil {
			return nil, nil, fmt.Errorf("build: %s: %v", rel, err)
		}
		count, version := programVersion(data)
		if count != 1 || !stableSemver(version) {
			return nil, nil, fmt.Errorf("build: %s: declare one const programVersion as MAJOR.MINOR.PATCH with no leading zeroes, prerelease, or build metadata; found %d declaration(s), value %s",
				rel, count, goQuote(version))
		}
		versions = append(versions, version)
		fmt.Fprintf(b.stdout, "    %s: programVersion = %s\n", b.cya4("cmd/"+target), b.grn3(`"`+version+`"`))
	}
	return targets, versions, nil
}

var semver = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// stableSemver reports whether version is MAJOR.MINOR.PATCH with no leading zeroes.
func stableSemver(version string) bool { return semver.MatchString(version) }

var versionToken = regexp.MustCompile(`^[[:alnum:]_\x{80}-\x{10FFFF}]+|^"([^"\\]|\\.)*"|^'([^'\\]|\\.)*'|^.`)

// programVersion counts the const programVersion declarations in a Go file
// without the Go toolchain, and returns the value of a lone string literal.
// A newline ends a declaration, as Go's semicolon rule does.
func programVersion(data []byte) (int, string) {
	state, endmark, value := "", "", ""
	group, valid := false, false
	parens, count := 0, 0
	finish := func() {
		if count == 1 && state == "literal" {
			valid = true
		}
		state = ""
	}
	token := func(t string) {
		if t == "const" {
			state = "const"
			return
		}
		if t == "(" {
			if state == "const" {
				group = true
			}
			parens++
		}
		if t == ")" {
			if group && parens == 1 {
				finish()
				group = false
			}
			parens--
		}
		if t == ";" {
			finish()
			return
		}
		switch {
		case (state == "const" || (group && state == "" && parens == 1)) && t == "programVersion":
			count++
			state = "name"
		case state == "name" && t == "string":
			state = "typed"
		case (state == "name" || state == "typed") && t == "=":
			state = "value"
		case state == "value" && strings.HasPrefix(t, `"`):
			state = "literal"
			// An unterminated quote is a token of its own, with no value.
			if count == 1 && len(t) >= 2 {
				value = t[1 : len(t)-1]
			}
		default:
			state = "other"
		}
	}
	text := string(data)
	text = strings.TrimSuffix(text, "\n")
	for line := range strings.SplitSeq(text, "\n") {
		for line != "" {
			if endmark != "" {
				i := strings.Index(line, endmark)
				if i < 0 {
					break
				}
				line, endmark = line[i+len(endmark):], ""
				continue
			}
			if trimmed := strings.TrimLeft(line, " \t\r"); trimmed != line {
				line = trimmed
				continue
			}
			if strings.HasPrefix(line, "//") {
				break
			}
			if rest, ok := strings.CutPrefix(line, "/*"); ok {
				line, endmark = rest, "*/"
				continue
			}
			if rest, ok := strings.CutPrefix(line, "`"); ok {
				token("raw")
				line, endmark = rest, "`"
				continue
			}
			loc := versionToken.FindStringIndex(line)
			token(line[:loc[1]])
			line = line[loc[1]:]
		}
		finish()
	}
	if !valid {
		value = ""
	}
	return count, value
}

// regularOrAbsent fails when path exists and is not a regular file.
func regularOrAbsent(path string) error {
	info, err := os.Lstat(path)
	if err != nil || info.Mode().IsRegular() {
		return nil
	}
	return errQuiet
}
