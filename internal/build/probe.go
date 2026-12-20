package build

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// versionLimit is how long a utility's --version may run.
const versionLimit = 5 * time.Second

// probeDir makes a probe workspace in the build's own folder.
func (b *builder) probeDir(kind string) (string, error) {
	b.mu.Lock()
	root := b.owned
	b.mu.Unlock()
	if root == "" {
		root = tmpRoot(b.getenv("TMPDIR"))
	}
	return os.MkdirTemp(root, "gavel-"+kind+".")
}

// probeNote ends the message of a probe whose utility did not run cleanly.
const probeNote = "; the probe runs in an empty folder with only HOME, TMPDIR and PATH set, each to that folder"

// probeRoom makes the empty folder name in the probe workspace dir for one
// run of a utility, and returns it with that run's whole environment. The run
// works in the folder, so a utility that acts in place of answering writes
// its home, temporary and working files there, and finds no other variable
// and no program by name. The files that capture its output stay outside it.
// kind names the probe in the error, which is the whole message after the
// utility's name. PATH cannot hold a folder whose path has its separator: the
// entry would split into folders that are not empty, so no run starts there.
func probeRoom(dir, name, kind string) (string, []string, error) {
	room, err := filepath.Abs(filepath.Join(dir, name))
	if err == nil && strings.ContainsRune(room, os.PathListSeparator) {
		return "", nil, fmt.Errorf("cannot run the %s probe: its folder %s holds a colon, which PATH cannot carry; set TMPDIR to a path with no colon and rerun ./build.sh", kind, goQuote(room))
	}
	if err == nil {
		err = os.Mkdir(room, 0o700)
	}
	if err != nil {
		return "", nil, fmt.Errorf("create %s probe workspace: check temporary-directory permissions and retry", kind)
	}
	return room, []string{"HOME=" + room, "TMPDIR=" + room, "PATH=" + room}, nil
}

// versionMatches reports whether out is exactly want and a newline. For the
// gavel utility in gavel's own build, worktree, it also accepts
// want+"+dirty", which gavel version prints when built from a checkout with
// uncommitted changes.
func versionMatches(out, utility, want string, worktree bool) bool {
	return out == want+"\n" || worktree && utility == "gavel" && out == want+"+dirty\n"
}

// validateVersion checks that the compiled utility's --version prints exactly
// "<utility> v<version>" on standard output, nothing on standard error, and
// exits 0 within 5 seconds. The utility runs in its own process group with no
// input, and the group ends after it, which also stops children that hold
// the output files.
func (b *builder) validateVersion(binary, utility, declared string) error {
	dir, err := b.probeDir("version")
	if err != nil {
		return fmt.Errorf("utility %s: create version probe workspace: check temporary-directory permissions and retry", utility)
	}
	defer os.RemoveAll(dir)
	stdout, stderr := filepath.Join(dir, "stdout"), filepath.Join(dir, "stderr")
	outFile, outErr := os.Create(stdout)
	errFile, errErr := os.Create(stderr)
	if outFile != nil {
		defer outFile.Close()
	}
	if errFile != nil {
		defer errFile.Close()
	}
	if outErr != nil || errErr != nil {
		return fmt.Errorf("utility %s: --version probe failed to report its status", utility)
	}
	room, env, err := probeRoom(dir, "run", "version")
	if err != nil {
		return fmt.Errorf("utility %s: %v", utility, err)
	}
	cmd := exec.Command(binary, "--version")
	cmd.Dir, cmd.Env = room, env
	cmd.Stdout, cmd.Stderr = outFile, errFile
	cmd.SysProcAttr = ownGroup()
	b.mu.Lock()
	err = cmd.Start()
	if err == nil {
		b.group = cmd.Process.Pid
	}
	b.mu.Unlock()
	// As a shell reports them: 127 for a utility that is missing, 126 for
	// one that cannot run, and 128 plus the signal for one a signal ended.
	code := 126
	if errors.Is(err, fs.ErrNotExist) {
		code = 127
	}
	if err == nil {
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		timer := time.NewTimer(versionLimit)
		defer timer.Stop()
		timedOut := false
		select {
		case err = <-done:
		case <-timer.C:
			timedOut = true
		}
		b.mu.Lock()
		killGroup(b.group)
		b.group = 0
		b.mu.Unlock()
		if timedOut {
			<-done
			return fmt.Errorf("utility %s: --version timed out after 5 seconds%s", utility, probeNote)
		}
		code = b.exitCode(cmd, err, true)
	}
	want := utility + " v" + declared
	if code != 0 {
		return fmt.Errorf("utility %s: --version failed with exit status %d; implement --version to print %s%s", utility, code, want, probeNote)
	}
	out, _ := os.ReadFile(stdout)
	if !versionMatches(string(out), utility, want, b.worktree) {
		return fmt.Errorf("utility %s: --version output %s; expected exactly %s on stdout; print the v form and rebuild%s",
			utility, goQuote(strings.ReplaceAll(string(out), "\n", " ")), goQuote(want), probeNote)
	}
	if info, err := os.Stat(stderr); err != nil || info.Size() > 0 {
		return fmt.Errorf("utility %s: --version wrote diagnostics to stderr; write only %s to stdout%s", utility, want, probeNote)
	}
	return nil
}

var customSection = regexp.MustCompile(`^[A-Z][a-z]+$`)

// bareURL is a host name with a dot, no scheme, and an optional /<path>. Each
// host label is letters, digits and inner hyphens.
var bareURL = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)+(/\S*)?$`)

// validateHelp checks the compiled utility's help against the help rules and,
// when the file readme exists, its Usage block; an empty readme checks none.
// module is the URL that line 3 names, without a scheme; an empty module, for
// Swift, checks only the form of line 3.
func (b *builder) validateHelp(binary, utility, declared, module, readme string, onlyRegular bool) error {
	// A fault in what the utility did or printed ends with the note, since the
	// folder and the three variables can be its cause. A fault of the build's
	// own files does not.
	plain := func(msg string) error { return fmt.Errorf("utility %s: %s", utility, msg) }
	fail := func(msg string) error { return plain(msg + probeNote) }
	dir, err := b.probeDir("help")
	if err != nil {
		return plain("create help probe workspace: check temporary-directory permissions and retry")
	}
	defer os.RemoveAll(dir)
	var outputs [][]byte
	for i, flag := range []string{"-h", "-?", "--help"} {
		room, env, err := probeRoom(dir, fmt.Sprint("run", i), "help")
		if err != nil {
			return plain(err.Error())
		}
		out, errOut := filepath.Join(dir, fmt.Sprint("out", i)), filepath.Join(dir, fmt.Sprint("err", i))
		outFile, err1 := os.Create(out)
		errFile, err2 := os.Create(errOut)
		if err1 != nil || err2 != nil {
			return plain("create help probe workspace: check temporary-directory permissions and retry")
		}
		cmd := b.command(binary, flag)
		cmd.Dir, cmd.Env = room, env
		cmd.Stdout, cmd.Stderr = outFile, errFile
		runErr := b.run(cmd)
		outFile.Close()
		errFile.Close()
		code := 0
		if runErr != nil {
			code = exitStatus(runErr)
		}
		if info, err := os.Stat(errOut); code != 0 || err != nil || info.Size() > 0 {
			return fail(fmt.Sprintf("%s exited %d or wrote to stderr; print the help on stdout and exit 0", flag, code))
		}
		data, _ := os.ReadFile(out)
		outputs = append(outputs, data)
	}
	help := outputs[0]
	if !bytes.Equal(help, outputs[1]) || !bytes.Equal(help, outputs[2]) {
		return fail("-h, -?, and --help print different help")
	}
	if bytes.IndexByte(help, 0x1b) >= 0 {
		return fail("help carries an escape sequence without a terminal")
	}
	all := lines(help)
	line := func(n int) string {
		if n <= len(all) {
			return all[n-1]
		}
		return ""
	}
	if line(1) != utility+" v"+declared {
		return fail("help line 1 must be exactly '" + utility + " v" + declared + "'")
	}
	if l := line(2); l == "" || strings.HasSuffix(l, ".") {
		return fail("help line 2 must be a one-line description with no trailing period")
	}
	if l := line(3); module == "" {
		// Package.swift names no URL, so a Swift line 3 is checked for its form only.
		if !bareURL.MatchString(l) {
			return fail("help line 3 must be the utility's URL without a scheme: a host with a dot and an optional /<path>")
		}
	} else if l != module && !strings.HasPrefix(l, module+"/") {
		return fail("help line 3 must be the utility's URL without a scheme: " + module + " or " + module + "/<path>")
	} else if strings.Contains(l, "://") || strings.Contains(l, " ") {
		return fail("help line 3 must carry the URL alone with no scheme")
	}
	if line(4) != "" || line(5) != "Usage" {
		return fail("help line 4 must be blank and line 5 must be Usage")
	}
	body := all[min(5, len(all)):]
	if len(body) > 0 && !bytes.HasSuffix(help, []byte("\n")) {
		body = body[:len(body)-1]
	}
	last, custom, options := 0, 0, false
	for _, l := range body {
		if l == "" || l[0] == ' ' {
			continue
		}
		rank := 0
		switch l {
		case "Commands":
			rank = 1
		case "Options":
			rank, options = 2, true
		case "Examples":
			rank = 4
		case "Usage", "Overview", "Notes":
			return fail("heading " + l + ": Usage appears once; Overview belongs in the README and Notes in arch.md Behavior")
		default:
			if !customSection.MatchString(l) {
				return fail("help text outside a section: " + l)
			}
			rank = 3
			if custom++; custom > 1 {
				return fail("second utility-specific section " + l + "; at most one is allowed")
			}
		}
		if rank <= last {
			return fail("section " + l + " is out of order; the order is Usage, Commands, Options, one other, Examples")
		}
		last = rank
	}
	if !options {
		return fail("help has no Options section")
	}
	if readme == "" {
		return nil
	}
	// Only an absent README skips the check. readRegular opens without waiting
	// and reads only a regular file, so a pipe or device cannot stall the build.
	path := filepath.Join(b.dir, readme)
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	// The Go release, as Bash's [ -f ] after the probes, compares only a
	// regular file or a link to one, so it cannot refuse after the commit
	// for a README the build would refuse.
	if info, err := os.Stat(path); onlyRegular && (err != nil || !info.Mode().IsRegular()) {
		return nil
	}
	data, err := readRegular(path)
	if err != nil {
		return plain(readme + " must be a readable regular file; fix or remove it and retry")
	}
	if !bytes.Equal(usageBlock(data), help) {
		return fail(readme + " '### Usage' text block differs from the help; paste the plain help output there")
	}
	return nil
}

// errNotRegular reports a path that is no regular file.
var errNotRegular = errors.New("not a regular file")

// readRegular reads path only when it is a regular file. It opens the path
// once without waiting and checks the opened file, so neither a pipe nor a
// swap of the path after a check can stall the read.
func readRegular(path string) ([]byte, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|openNoBlock, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if err := regular(file.Stat()); err != nil {
		return nil, err
	}
	return io.ReadAll(file)
}

// regular checks the result of a Stat: it returns a failed Stat's own error,
// and errNotRegular for a file that is not regular.
func regular(info fs.FileInfo, err error) error {
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errNotRegular
	}
	return nil
}

// usageBlock returns the first text block after a ### Usage heading, each
// line ending in a newline.
func usageBlock(readme []byte) []byte {
	var block bytes.Buffer
	state := 0
	for _, line := range lines(readme) {
		switch {
		case line == "### Usage":
			state = 1
		case state == 1 && line == "```text":
			state = 2
		case state == 2 && line == "```":
			return block.Bytes()
		case state == 2:
			block.WriteString(line)
			block.WriteByte('\n')
		}
	}
	return block.Bytes()
}

// install copies the compiled utility beside its destination, then renames
// it into place, so the destination is never half written.
func (b *builder) install(compiled, dest, utility string) error {
	if regularOrAbsent(dest) != nil {
		return fmt.Errorf("utility %s: installed destination must be absent or a regular file: %s", utility, dest)
	}
	staging, err := os.CreateTemp(filepath.Dir(dest), ".gavel-install-"+utility+".")
	if err != nil {
		return fmt.Errorf("utility %s: create adjacent installation staging file failed: %s", utility, filepath.Dir(dest))
	}
	b.mu.Lock()
	b.temps = append(b.temps, staging.Name())
	b.mu.Unlock()
	data, err := os.ReadFile(compiled)
	if err == nil {
		_, err = staging.Write(data)
	}
	if closeErr := staging.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Chmod(staging.Name(), 0o755)
	}
	if err == nil {
		err = b.rename(staging.Name(), dest)
	}
	if err != nil {
		os.Remove(staging.Name())
		return fmt.Errorf("utility %s: install failed: %v", utility, err)
	}
	b.mu.Lock()
	b.temps = b.temps[:len(b.temps)-1]
	b.mu.Unlock()
	return nil
}

// cacheWritable reports whether dir is an absolute path that the build can
// create and write a subfolder and a file in. It removes its probe.
func (b *builder) cacheWritable(dir string) bool {
	if !filepath.IsAbs(dir) || os.MkdirAll(dir, 0o755) != nil {
		return false
	}
	probe, err := os.MkdirTemp(dir, ".gavel-probe.")
	if err != nil {
		return false
	}
	b.mu.Lock()
	b.probe = probe
	b.mu.Unlock()
	err = os.WriteFile(filepath.Join(probe, "probe"), nil, 0o644)
	if os.RemoveAll(probe) != nil {
		return false
	}
	b.mu.Lock()
	b.probe = ""
	b.mu.Unlock()
	return err == nil
}

// sandboxSetup prepares a build inside the Codex macOS sandbox. It keeps
// each inherited cache that the build can write to and moves each other one
// into the build's own folder, which the build removes when it ends.
func (b *builder) sandboxSetup(owned string) error {
	fmt.Fprintf(b.stdout, "%s\n", b.yel7("==> Codex sandbox: command installs use this build's temporary folder"))
	cmd := b.command("go", "env", "GOCACHE")
	var out bytes.Buffer
	cmd.Stdout = &out
	goCache := ""
	if b.run(cmd) == nil {
		goCache = strings.TrimRight(out.String(), "\n")
	}
	if !b.cacheWritable(goCache) {
		goCache = filepath.Join(owned, "go-cache")
		if err := os.MkdirAll(goCache, 0o755); err != nil {
			return fmt.Errorf("build: create temporary Go build cache failed: %s", goCache)
		}
		b.setenv("GOCACHE", goCache)
	}
	staticCache := b.getenv("STATICCHECK_CACHE")
	if staticCache == "" {
		staticCache = b.getenv("HOME") + "/Library/Caches/staticcheck"
	}
	if !b.cacheWritable(staticCache) {
		staticCache = filepath.Join(owned, "staticcheck-cache")
		if err := os.MkdirAll(staticCache, 0o755); err != nil {
			return fmt.Errorf("build: create temporary staticcheck cache failed: %s", staticCache)
		}
		b.setenv("STATICCHECK_CACHE", staticCache)
	}
	fmt.Fprintf(b.stdout, "    Go build cache: %s\n", goCache)
	fmt.Fprintf(b.stdout, "    staticcheck cache: %s\n\n", staticCache)
	return nil
}

var goRelease = regexp.MustCompile(`^go[0-9]+\.[0-9]+(\.[0-9]+)?$`)

// minorLine returns <major>.<minor> for a Go release version, or "".
func minorLine(version string) string {
	if !goRelease.MatchString(version) {
		return ""
	}
	parts := strings.Split(version[2:], ".")
	return parts[0] + "." + parts[1]
}

// staticcheckPinned reports whether path is the pinned staticcheck: its build
// information names the pin's package and module version with no
// replacement, a patch version of the active Go minor version built it, and
// it starts. When either Go version is not a release, the two must be equal.
func (b *builder) staticcheckPinned(path string) bool {
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || !searchable(path) {
		return false
	}
	quiet := func(name string, args ...string) (string, bool) {
		cmd := b.command(name, args...)
		var out bytes.Buffer
		cmd.Stdout = &out
		ok := b.run(cmd) == nil
		return out.String(), ok
	}
	info, ok := quiet("go", "version", "-m", path)
	if !ok {
		return false
	}
	goVersion, ok := quiet("go", "env", "GOVERSION")
	if goVersion = strings.TrimRight(goVersion, "\n"); !ok || goVersion == "" {
		return false
	}
	pkg, version, _ := strings.Cut(staticcheckPin, "@")
	module := strings.TrimSuffix(pkg, "/cmd/staticcheck")
	built, named, pinned, replaced, last := false, false, false, false, ""
	for i, line := range lines([]byte(info)) {
		if i == 0 {
			head := strings.Split(line, ": ")
			v := head[len(head)-1]
			built = v == goVersion || minorLine(goVersion) != "" && minorLine(v) == minorLine(goVersion)
			continue
		}
		fields := strings.Split(line, "\t")
		field := func(n int) string {
			if n < len(fields) {
				return fields[n]
			}
			return ""
		}
		if field(1) == "=>" {
			if last == "mod" {
				replaced = true
			}
			continue
		}
		last = field(1)
		switch field(1) {
		case "path":
			named = field(2) == pkg
		case "mod":
			pinned = field(2) == module && field(3) == version
		}
	}
	if !built || !named || !pinned || replaced {
		return false
	}
	_, ok = quiet(path, "-version")
	return ok
}

// ensureStaticcheck returns the pinned staticcheck, installing it when the
// bin folder lacks it. It never runs PATH's staticcheck or @latest.
func (b *builder) ensureStaticcheck(binDir, ext, owned string, sandboxed bool) (string, error) {
	path := binDir + "/staticcheck" + ext
	if b.staticcheckPinned(path) {
		fmt.Fprintf(b.stdout, "    already installed: %s\n", b.grn3(staticcheckPin))
		return path, nil
	}
	fmt.Fprintf(b.stdout, "    installing: %s\n", b.grn3(staticcheckPin))
	if !sandboxed {
		return path, b.streaming("go", "install", staticcheckPin)
	}
	// A sandboxed build never writes to the real bin folder.
	tools := filepath.Join(owned, "tools")
	saved := b.env
	b.setenv("GOBIN", tools)
	err := os.MkdirAll(tools, 0o755)
	if err == nil {
		err = b.streaming("go", "install", staticcheckPin)
	}
	b.env = saved
	if err != nil {
		if err != errQuiet {
			fmt.Fprintln(b.stderr, err)
		}
		fmt.Fprintln(b.stderr, "Codex sandbox: run ./build.sh outside the sandbox once to install staticcheck.")
		return "", errQuiet
	}
	return filepath.Join(tools, "staticcheck"+ext), nil
}

var exportData = regexp.MustCompile(`export data version [0-9]+ is greater than maximum supported version [0-9]+`)

// staticcheckHint names the pin, the active toolchain, and both remedies when
// the pinned staticcheck cannot decode the toolchain's export data.
func (b *builder) staticcheckHint(out string) error {
	if !exportData.MatchString(out) {
		return errors.New("staticcheck found issues")
	}
	toolchain := b.getenv("GOTOOLCHAIN")
	if toolchain == "" {
		toolchain = "auto"
	}
	_, version, _ := strings.Cut(staticcheckPin, "@")
	return fmt.Errorf("staticcheck %s cannot decode export data from GOTOOLCHAIN=%s\n"+
		"fix: keep go.mod on a Go version this staticcheck release supports, or bump the staticcheck pin in gavel build after its release notes name this Go version", version, toolchain)
}
