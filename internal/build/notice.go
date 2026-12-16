package build

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// noticeVersion matches MAJOR.MINOR.PATCH with no leading zeros, at any size.
const noticeVersion = `(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)`

var (
	ownerLine    = regexp.MustCompile("^`gavel` v" + noticeVersion + " owns ")
	versionReply = regexp.MustCompile(`^gavel v` + noticeVersion + "\n$")
)

// driftNotice prints one line to the build's stderr when the gavel file on
// PATH is newer than the version in this project's AGENTS.md ownership line
// and its gavel drift names a file here. It prints nothing else, uses only
// local files and commands, and leaves the build's status alone. gavel's own
// source tree skips it. arch.md "The drift notice" holds its rules.
func (b *builder) driftNotice() {
	if b.noticeSkips() {
		return
	}
	project := b.ownership()
	if project == nil {
		return
	}
	gavel, err := b.runnable("gavel")
	if err != nil {
		return
	}
	out, status := b.noticeProbe(gavel, "version")
	m := versionReply.FindStringSubmatch(out)
	if status != 0 || m == nil {
		return
	}
	installed := m[1:]
	if !newerVersion(installed, project) {
		return
	}
	out, status = b.noticeProbe(gavel, "drift")
	if status != 1 || strings.ContainsRune(out, 0) {
		return
	}
	for line := range strings.SplitSeq(out, "\n") {
		if len(line) > len("drift ") && strings.HasPrefix(line, "drift ") {
			fmt.Fprintf(b.stderr, "build.sh: gavel v%s on PATH finds drift in this project, which has gavel v%s; ask the Director about gavel update\n",
				strings.Join(installed, "."), strings.Join(project, "."))
			return
		}
	}
}

// regularFile reports whether path, links followed, is a regular file.
func regularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// eachLine calls fn with each line of the regular file at path, its newline
// dropped, until fn returns true. A last line without a newline counts. It
// reads only as far as fn needs and reports whether fn returned true.
func eachLine(path string, fn func(string) bool) bool {
	if !regularFile(path) {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadString('\n')
		if line != "" && fn(strings.TrimSuffix(line, "\n")) {
			return true
		}
		if err != nil {
			return false
		}
	}
}

// noticeSkips reports whether this is gavel's own tree: cmd/gavel/main.go and
// a go.mod whose first module line names Module, bare or in a pair of double
// quotes. A go.mod that is not a readable regular file does not mark it.
func (b *builder) noticeSkips() bool {
	if !regularFile(filepath.Join(b.dir, "cmd", "gavel", "main.go")) {
		return false
	}
	gavel := false
	eachLine(filepath.Join(b.dir, "go.mod"), func(line string) bool {
		// The shell splits words at spaces and tabs only.
		words := strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' })
		if len(words) == 0 || words[0] != "module" {
			return false
		}
		module := ""
		if len(words) > 1 {
			module = strings.TrimSuffix(words[1], "\r")
		}
		if len(module) >= 2 && strings.HasPrefix(module, `"`) && strings.HasSuffix(module, `"`) {
			module = module[1 : len(module)-1]
		}
		gavel = module == Module
		return true
	})
	return gavel
}

// ownership returns the version in the ownership line of AGENTS.md, the first
// line above "## Project Rules" that starts with "`gavel` vX.Y.Z owns ", or
// nil. A Windows line ending and a last line without a newline count.
func (b *builder) ownership() []string {
	var version []string
	eachLine(filepath.Join(b.dir, "AGENTS.md"), func(line string) bool {
		line = strings.TrimSuffix(line, "\r")
		if line == "## Project Rules" {
			return true
		}
		if m := ownerLine.FindStringSubmatch(line); m != nil {
			version = m[1:]
			return true
		}
		return false
	})
	return version
}

// runnable finds name as the shell's type -P does: the first regular file on
// the build's PATH that this user can run. Each entry is joined as written,
// so the system resolves any "..", and a relative entry starts at the
// project folder.
func (b *builder) runnable(name string) (string, error) {
	for _, dir := range filepath.SplitList(b.getenv("PATH")) {
		if dir == "" {
			dir = "."
		}
		if !filepath.IsAbs(dir) {
			dir = b.dir + "/" + dir
		}
		candidate := dir + "/" + name
		if regularFile(candidate) && searchable(candidate) {
			return candidate, nil
		}
	}
	return "", exec.ErrNotFound
}

// noticeProbe runs gavel with one argument in the project, with no standard
// input and its standard error discarded. It returns the standard output and
// the exit status, or -1 when gavel did not run to an exit.
func (b *builder) noticeProbe(gavel, arg string) (string, int) {
	cmd := exec.Command(gavel, arg)
	cmd.Dir, cmd.Env = b.dir, b.env
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return string(out), 0
	case errors.As(err, &exit) && exit.Exited():
		return string(out), exit.ExitCode()
	}
	return string(out), -1
}

// newerVersion compares two MAJOR.MINOR.PATCH lists with no leading zeros:
// a longer number is larger, and at equal length byte order decides.
func newerVersion(a, b []string) bool {
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		return len(a[i]) > len(b[i]) || len(a[i]) == len(b[i]) && a[i] > b[i]
	}
	return false
}
