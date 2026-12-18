package build

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	checkScript = "gavel/check.sh"
	// checkBinVar names the folder of this run's utilities in the after call.
	checkBinVar = "GAVEL_CHECK_BIN"
	// The tier of a build that names none, and the tier of --markdown.
	defaultTier  = "default"
	markdownTier = "markdown"
	// checkTests is the folder of a code project's Go tests, which hold the
	// script's logic. checkLimit is the most lines of code in that script.
	checkTests = "gavel/check"
	checkLimit = 40
)

// tierShape is a tier that the project names with -c or --check.
var tierShape = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// projectCheck distinguishes a missing script from a link with no target.
func (b *builder) projectCheck() (bool, error) {
	path := b.at(checkScript)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err == nil && info.Mode()&os.ModeSymlink != 0 {
		info, err = os.Stat(path)
	}
	switch {
	case err != nil:
		return false, fmt.Errorf("build: cannot inspect %s: %w", checkScript, err)
	case !info.Mode().IsRegular():
		return false, fmt.Errorf("build: %s must be a regular file", checkScript)
	case info.Mode()&0o111 == 0:
		return false, fmt.Errorf("build: %s has no execute bit; run chmod +x %s", checkScript, checkScript)
	case !searchable(path):
		return false, fmt.Errorf("build: current user cannot execute %s", checkScript)
	}
	return true, nil
}

// checkDirection holds a code project to the direction of its build guide: a
// short script, with Go tests under gavel/check/. The size comes first, and a
// script that is too long hides a missing test file. It reads the script,
// opens no test file and starts no command.
func (b *builder) checkDirection() error {
	data, err := os.ReadFile(b.at(checkScript))
	if err != nil {
		return fmt.Errorf("build: cannot read %s: %w", checkScript, err)
	}
	if n := codeLines(data); n > checkLimit {
		return fmt.Errorf("build: %s has %d lines of code, and the limit is %d; put its logic in Go tests under %s/",
			checkScript, n, checkLimit, checkTests)
	}
	switch found, err := goTestFile(b.at(checkTests)); {
	case found:
		return nil
	case err != nil:
		return fmt.Errorf("build: cannot inspect %s/: %w", checkTests, err)
	}
	return fmt.Errorf("build: %s needs a Go test file, named *_test.go, under %s/; put the script's logic in Go tests there",
		checkScript, checkTests)
}

// codeLines counts the lines that are neither blank nor a comment: a line
// whose first character after any spaces and tabs is #. Only a space or a
// tab may come before that #, since a shell reads any other character there
// as the start of a command.
func codeLines(data []byte) int {
	n := 0
	for line := range bytes.SplitSeq(data, []byte{'\n'}) {
		if line = bytes.TrimLeft(line, " \t"); len(bytes.TrimSpace(line)) > 0 && line[0] != '#' {
			n++
		}
	}
	return n
}

// goTestFile reports whether a regular file named *_test.go is below root,
// at any depth. It follows no link, so a linked root or file holds none, and
// neither does a root whose parent folder, gavel, is a link. It opens no
// file. With none found, it returns the first folder that it could not read;
// a missing root is no error.
func goTestFile(root string) (bool, error) {
	var found bool
	var unread error
	if info, err := os.Lstat(filepath.Dir(root)); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return false, nil
	}
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil && path == root && os.IsNotExist(err):
			return fs.SkipAll
		case err != nil:
			if unread == nil {
				unread = err
			}
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
		case d.Type().IsRegular() && strings.HasSuffix(d.Name(), "_test.go"):
			found = true
			return fs.SkipAll
		}
		return nil
	})
	if unread == nil {
		unread = walkErr
	}
	return found, unread
}

// tierFlag reads a tier flag at args[i]: -c TIER or --check=TIER. It returns
// how many arguments the flag takes, 0 for another argument, and an exit
// status of 2 with its message printed for a tier the build refuses.
func (b *builder) tierFlag(args []string, i int, tier *string) (used, code int) {
	value := ""
	switch arg := args[i]; {
	case arg == "-c":
		if i+1 == len(args) {
			fmt.Fprintln(b.stderr, "build: -c needs a tier, as in -c TIER")
			return 0, 2
		}
		value, used = args[i+1], 2
	case strings.HasPrefix(arg, "--check="):
		value, used = strings.TrimPrefix(arg, "--check="), 1
	default:
		return 0, -1
	}
	switch {
	case *tier != "":
		fmt.Fprintln(b.stderr, "build: name one tier with -c or --check")
	case value == markdownTier:
		fmt.Fprintln(b.stderr, "build: markdown is the tier of --markdown; name another tier")
	case !tierShape.MatchString(value):
		fmt.Fprintf(b.stderr, "build: tier %s must be a lower-case letter, then up to 31 lower-case letters, digits or hyphens\n", goQuote(value))
	default:
		*tier = value
		return used, -1
	}
	return 0, 2
}

// tierNeedsScript refuses a named tier in a project with no entry at
// gavel/check.sh. It returns an exit status of 2, or -1 to go on.
func (b *builder) tierNeedsScript(tier string) int {
	if tier == "" {
		return -1
	}
	if _, err := os.Lstat(b.at(checkScript)); os.IsNotExist(err) {
		fmt.Fprintf(b.stderr, "build: -c, --check passes a tier to %s, and this project has none\n", checkScript)
		return 2
	}
	return -1
}

// runProjectCheck runs gavel/check.sh WHEN TIER, with when before or after.
// It keeps the system error for a failed start or a signal.
func (b *builder) runProjectCheck(when, tier string) error {
	b.step("==> Run project checks")
	line := checkScript + " " + when + " " + tier
	fmt.Fprintf(b.stdout, "    %s\n", b.grn3(line))
	env, err := b.checkEnv(when)
	if err != nil {
		return err
	}
	cmd := b.command(checkScript, when, tier)
	cmd.Env = env
	cmd.Stdout, cmd.Stderr = b.stdout, b.stderr
	if err := b.run(cmd); err != nil {
		return fmt.Errorf("%s failed: %w", line, err)
	}
	return nil
}

// checkEnv returns the environment of one call. Only the after call of a
// build that kept utilities names their folder and finds it first on PATH.
func (b *builder) checkEnv(when string) ([]string, error) {
	var entries []string
	cache, err := b.checkGoCache()
	if err != nil {
		return nil, err
	}
	if cache != "" {
		entries = append(entries, "GOCACHE="+cache)
	}
	if when == "after" && b.checkBin != "" {
		// PATH cannot hold a folder whose path has its separator: the entry
		// would split, and a lookup could find an older utility.
		if strings.ContainsRune(b.checkBin, os.PathListSeparator) {
			return nil, fmt.Errorf("build: cannot put this run's utilities first on PATH: %s holds a colon; set TMPDIR to a path with no colon and rerun ./build.sh", goQuote(b.checkBin))
		}
		path := b.checkBin
		if rest := b.getenv("PATH"); rest != "" {
			path += string(os.PathListSeparator) + rest
		}
		entries = append(entries, checkBinVar+"="+b.checkBin, "PATH="+path)
	}
	return b.with(entries...), nil
}

// checkGoCache returns a Go cache for the script's calls in the Codex
// sandbox when Go's own cannot be written, and "" otherwise. Both calls get
// the same folder, which cleanup removes.
func (b *builder) checkGoCache() (string, error) {
	if b.getenv("CODEX_SANDBOX") != "seatbelt" {
		return "", nil
	}
	if b.checkCache != "" {
		return b.checkCache, nil
	}
	// The local toolchain answers, so the question downloads none.
	cmd := b.command("go", "env", "GOCACHE")
	cmd.Env = append(slices.Clone(cmd.Env), "GOTOOLCHAIN=local")
	var out bytes.Buffer
	cmd.Stdout = &out
	current := ""
	if b.run(cmd) == nil {
		current = strings.TrimRight(out.String(), "\n")
	}
	if b.cacheWritable(current) {
		return "", nil
	}
	// The lock keeps a signal from landing between creating the folder and
	// recording it.
	b.mu.Lock()
	dir, err := os.MkdirTemp(tmpRoot(b.getenv("TMPDIR")), "gavel-check-cache.")
	b.checkCache = dir
	b.mu.Unlock()
	if err != nil {
		return "", fmt.Errorf("build: create temporary Go build cache for %s failed", checkScript)
	}
	return dir, nil
}

// checkBinName is the folder of this run's utilities inside the build's own
// folder. No utility has its name: Go skips a cmd folder that starts with a dot.
const checkBinName = ".gavel-check-bin"

// keepForCheck copies one utility that this run built into the folder that
// the after call gets, inside the build's own folder. It does nothing
// without a script.
func (b *builder) keepForCheck(compiled, name string) error {
	if !b.check {
		return nil
	}
	failed := fmt.Errorf("build: copy utility %s for %s failed", name, checkScript)
	if b.owned == "" {
		return failed
	}
	dir := filepath.Join(b.owned, checkBinName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return failed
	}
	data, err := os.ReadFile(compiled)
	if err != nil {
		return failed
	}
	copied := filepath.Join(dir, name)
	if os.WriteFile(copied, data, 0o700) != nil || os.Chmod(copied, 0o755) != nil {
		return failed
	}
	b.checkBin = dir
	return nil
}

// stage is one timed part of a build with a script.
type stage struct {
	name   string
	took   time.Duration
	failed bool
}

// timed runs one stage and records its time.
func (b *builder) timed(stages *[]stage, name string, run func() error) error {
	begin := b.now()
	err := run()
	*stages = append(*stages, stage{name, b.now().Sub(begin), err != nil})
	return err
}

// stackStages splits the stack's time into the children's and the build's
// own. A failed child leaves no build line, since no step of the build ran.
func (b *builder) stackStages(took time.Duration, err error) []stage {
	var stages []stage
	if b.childBuilds > 0 {
		stages = append(stages, stage{"children", b.childTime, b.childFailed})
	}
	if !b.childFailed {
		stages = append(stages, stage{"build", took - b.childTime, err != nil})
	}
	return stages
}

// printTimes prints each stage's time in seconds, then the whole run's.
func (b *builder) printTimes(stages []stage, total time.Duration) {
	b.step("==> Time by stage")
	for _, s := range append(stages, stage{name: "total", took: total}) {
		mark := ""
		if s.failed {
			mark = "  " + b.red3("failed")
		}
		fmt.Fprintf(b.stdout, "    %-12s %8.1fs%s\n", s.name, s.took.Seconds(), mark)
	}
}
