package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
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
	// Each child pins its own toolchain, and its launcher may need a newer Go
	// than this go.mod names, so the pin waits until the children are built.
	if err := b.buildChildren(); err != nil {
		return err
	}
	if err := b.pinToolchain(); err != nil {
		return err
	}
	if b.noPackage() {
		fmt.Fprintf(b.stdout, "\n%s\n\n", b.yel7("==> Skip Go steps: no .go files yet"))
		return b.markdownChecks()
	}
	targets, versions, err := b.programVersions()
	if err != nil {
		return err
	}

	// The lock keeps a signal from landing between creating the folder and
	// recording it.
	b.mu.Lock()
	owned, err := os.MkdirTemp(tmpRoot(b.getenv("TMPDIR")), "gavel-go-build.")
	b.owned = owned
	b.mu.Unlock()
	if err != nil {
		return errors.New("build: create owned temporary directory failed")
	}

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

	if err := b.goFmt(); err != nil {
		return err
	}
	if err := b.goFix(); err != nil {
		return err
	}
	// The pin check reads the code after format and fix, which can rewrite it.
	if b.worktree {
		if err := b.checkPin(); err != nil {
			return err
		}
	}
	// The install folder is chosen after format, fix and tidy, which can change
	// the files. The release commit is checked again before install, where the
	// private folder is created and checked.
	var installDir, release string
	if len(targets) > 0 {
		if !sandboxed {
			release = b.releaseHead(b.dir)
		}
		if installDir, err = b.installFolder(owned, binDir, sandboxed, release != ""); err != nil {
			return err
		}
		if sandboxed {
			if err := os.MkdirAll(installDir, 0o755); err != nil {
				return fmt.Errorf("build: create temporary install folder failed: %s", installDir)
			}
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
	if err := checkDestinations(targets, installDir, ext); err != nil {
		return err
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
		module := goModule(b.dir, true)
		if module == "" {
			return fmt.Errorf("utility %s: help probe needs the module line in go.mod", target)
		}
		if err := b.validateHelp(compiled, target, versions[i], module, "cmd/"+target+"/README.md", false); err != nil {
			return err
		}
		if err := b.keepForCheck(compiled, target+ext); err != nil {
			return err
		}
	}
	if len(targets) == 0 {
		return nil
	}
	// A release commit must still be the same clean commit after the compile;
	// otherwise the utilities go to the private folder.
	if release != "" && b.releaseHead(b.dir) != release {
		release = ""
	}
	if !sandboxed && release == "" {
		if installDir, err = b.privateFolder(); err != nil {
			return err
		}
		if err := checkDestinations(targets, installDir, ext); err != nil {
			return err
		}
	}
	return b.installAll(targets, owned, installDir, binDir, ext, sandboxed)
}

// checkDestinations fails when a utility's destination in installDir exists
// and is not a regular file.
func checkDestinations(targets []string, installDir, ext string) error {
	for _, target := range targets {
		if err := regularOrAbsent(filepath.Join(installDir, target+ext)); err != nil {
			return fmt.Errorf("utility %s: installed destination must be absent or a regular file: %s", target, filepath.Join(installDir, target+ext))
		}
	}
	return nil
}

// installFolder returns where validated utilities go. In the sandbox it is a
// throwaway folder inside the build's own folder owned. Otherwise it is binDir
// for a release commit, and the path of the repository's private folder for
// any other build; privateFolder creates and checks that folder at install.
func (b *builder) installFolder(owned, binDir string, sandboxed, release bool) (string, error) {
	switch {
	case sandboxed:
		return filepath.Join(owned, "installed"), nil
	case release:
		return binDir, nil
	}
	return b.privatePath()
}

// gitLocation names the variables that point Git at another repository.
var gitLocation = []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE"}

// ownGit returns a function that runs git in dir and returns its output and
// whether it succeeded. Git reads only dir's repository, whatever the
// environment points it at, and its errors are discarded.
func (b *builder) ownGit(dir string) func(args ...string) (string, bool) {
	env := slices.DeleteFunc(slices.Clone(b.env), func(entry string) bool {
		key, _, _ := strings.Cut(entry, "=")
		return slices.Contains(gitLocation, key)
	})
	return func(args ...string) (string, bool) {
		cmd := b.command("git", args...)
		cmd.Dir, cmd.Env = dir, env
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, io.Discard
		err := b.run(cmd)
		return out.String(), err == nil
	}
}

// gitRoot reports whether dir is the root of its own Git work tree.
// Configuration such as core.worktree can still name another work tree.
func (b *builder) gitRoot(dir string) bool {
	root, err := filepath.EvalSymlinks(dir)
	top, ok := b.ownGit(dir)("rev-parse", "--show-toplevel")
	return err == nil && ok && strings.TrimSuffix(top, "\n") == root
}

// releaseHead returns HEAD's commit in dir when dir is its Git root, Git
// shows no changed or untracked files and a vX.Y.Z tag points at HEAD, and
// "" otherwise. Ignored files do not count. A failed Git command, as outside
// Git, means "".
func (b *builder) releaseHead(dir string) string {
	git := b.ownGit(dir)
	if !b.gitRoot(dir) {
		return ""
	}
	if status, ok := git("status", "--porcelain", "--untracked-files=all"); !ok || status != "" {
		return ""
	}
	tags, ok := git("tag", "--no-column", "--points-at", "HEAD")
	if !ok || !slices.ContainsFunc(strings.Split(tags, "\n"), strictTag.MatchString) {
		return ""
	}
	head, ok := git("rev-parse", "--verify", "HEAD")
	if head = strings.TrimSpace(head); !ok || head == "" {
		return ""
	}
	return head
}

// privatePath returns the path of the repository's own install folder,
// ${XDG_CACHE_HOME:-$HOME/.cache}/gavel/dev/<folder name>-<hash>, where hash
// is the first 12 hex digits of the SHA-256 of the repository's path.
func (b *builder) privatePath() (string, error) {
	cache := b.getenv("XDG_CACHE_HOME")
	if cache == "" {
		home := b.getenv("HOME")
		if home == "" {
			return "", errors.New("build: set HOME or XDG_CACHE_HOME for the private install folder")
		}
		cache = filepath.Join(home, ".cache")
	}
	root, err := filepath.EvalSymlinks(b.dir)
	if err != nil {
		root = b.dir
	}
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(cache, "gavel", "dev", filepath.Base(root)+"-"+hex.EncodeToString(sum[:])[:12]), nil
}

// privateFolder returns the repository's own install folder from
// privatePath. It creates the folder with mode 0700, and refuses a link,
// another user's folder, or one that group or others can reach.
func (b *builder) privateFolder() (string, error) {
	dir, err := b.privatePath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return "", fmt.Errorf("build: create the private install folder %s: %v", dir, err)
	}
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("build: create the private install folder %s: %v", dir, err)
	}
	info, err := os.Lstat(dir)
	switch {
	case err != nil:
		return "", fmt.Errorf("build: read the private install folder %s: %v", dir, err)
	case !info.IsDir():
		return "", fmt.Errorf("build: the private install folder %s must be a folder, not a link or file; remove it and retry", dir)
	case !ownedByUser(info):
		return "", fmt.Errorf("build: the private install folder %s belongs to another user; remove it and retry", dir)
	case info.Mode().Perm()&0o077 != 0:
		return "", fmt.Errorf("build: the private install folder %s is open to group or others; run chmod 700 on it and retry", dir)
	}
	return dir, nil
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
	if !sandboxed && installDir != binDir && len(targets) > 0 {
		fmt.Fprintf(b.stdout, "    Not built from one clean, tagged commit, so the utilities in %s stay as they were.\n", b.cya4(binDir))
	}
	return nil
}

// goFmt formats the code and lists the files go fmt rewrote, as goFix does,
// and the build goes on. go fmt prints the name of each file it rewrites on
// standard output; its messages, such as a file it cannot parse, go to
// standard error, which the step prints. A failure stops the build after the
// step lists the files go fmt rewrote before it failed.
func (b *builder) goFmt() error {
	b.step("==> Format Go code according to standard rules")
	cmd := b.command("go", "fmt", "./...")
	var out, messages bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &messages
	err := b.run(cmd)
	if cmd.Err != nil {
		fmt.Fprintf(&messages, "%v\n", cmd.Err)
	}
	if !blank(messages.String()) {
		b.indented(messages.String())
	}
	var files []string
	for line := range strings.SplitSeq(out.String(), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			files = append(files, strings.TrimPrefix(line, b.dir+"/"))
		}
	}
	switch {
	case len(files) > 0:
		fmt.Fprintf(b.stdout, "    %s\n", "Formatted files:")
		b.indented(strings.Join(files, "\n"))
	case err == nil:
		fmt.Fprintf(b.stdout, "    %s\n", "No formatting changes needed.")
	}
	if err != nil {
		return errors.New("go fmt failed")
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
// otherwise it leaves it as it is. Go's own parser reads the two lines, through
// go mod edit -json with the local toolchain, so a trailing comment stays out
// of the pin and reading never downloads a toolchain. A go.mod that Go cannot
// parse fails with Go's error. Without a go command to read it, there is
// nothing to pin. gavel build routes here only with a go.mod.
func (b *builder) pinToolchain() error {
	cmd := b.command("go", "mod", "edit", "-json", "go.mod")
	cmd.Env = append(slices.Clone(cmd.Env), "GOTOOLCHAIN=local")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, b.stderr
	if err := b.run(cmd); err != nil {
		// A go that cannot start leaves the pin alone, and the first go
		// command that needs it reports why. Go's own refusal is printed.
		if cmd.Process == nil {
			return nil
		}
		if _, ok := errors.AsType[*exec.ExitError](err); ok {
			return errQuiet
		}
		return fmt.Errorf("build: read go.mod: %v", err)
	}
	var mod struct{ Go, Toolchain string }
	if err := json.Unmarshal(out.Bytes(), &mod); err != nil {
		return fmt.Errorf("build: read go.mod: go mod edit -json printed invalid JSON: %v", err)
	}
	if mod.Toolchain != "" {
		if regexp.MustCompile(`^go[0-9]`).MatchString(mod.Toolchain) {
			b.setenv("GOTOOLCHAIN", mod.Toolchain)
		}
		return nil
	}
	if mod.Go == "" {
		return nil
	}
	if regexp.MustCompile(`^[0-9]+\.[0-9]+$`).MatchString(mod.Go) {
		mod.Go += ".0"
	}
	b.setenv("GOTOOLCHAIN", "go"+mod.Go)
	return nil
}

// noPackage reports whether the repository has no Go code yet: no tracked or
// unignored .go file. The project's own checks under gavel/check/ do not count.
func (b *builder) noPackage() bool {
	if !b.inWorkTree() {
		return false
	}
	cmd := b.command("git", "ls-files", "-co", "--exclude-standard", "--", "*.go", ":(exclude)gavel/check")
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

// stableSemver reports whether version is MAJOR.MINOR.PATCH with no leading zeroes.
func stableSemver(version string) bool { return semver.MatchString(version) }

var versionToken = regexp.MustCompile(`^[[:alnum:]_\x{80}-\x{10FFFF}]+|^"([^"\\]|\\.)*"|^'([^'\\]|\\.)*'|^.`)

// programVersion counts the const programVersion declarations in a Go file
// without the Go toolchain, and returns the value of a lone string literal.
// A newline ends a declaration, as Go's semicolon rule does.
func programVersion(data []byte) (int, string) {
	count, value, _ := programVersionAt(data)
	return count, value
}

// programVersionAt is programVersion that also returns the byte offset of the
// first declaration's value, after its opening quote, as the Bash reader's
// position did.
func programVersionAt(data []byte) (int, string, int) {
	state, endmark, value, offset, start := "", "", "", 0, 0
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
				value, offset = t[1:len(t)-1], start+1
			}
		default:
			state = "other"
		}
	}
	text := string(data)
	text = strings.TrimSuffix(text, "\n")
	consumed := 0 // the bytes of the lines before this one
	for line := range strings.SplitSeq(text, "\n") {
		end := consumed + len(line)
		consumed = end + 1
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
			start = end - len(line)
			token(line[:loc[1]])
			line = line[loc[1]:]
		}
		finish()
	}
	if !valid {
		value = ""
	}
	return count, value, offset
}

// regularOrAbsent fails when path exists and is not a regular file.
func regularOrAbsent(path string) error {
	info, err := os.Lstat(path)
	if err != nil || info.Mode().IsRegular() {
		return nil
	}
	return errQuiet
}
