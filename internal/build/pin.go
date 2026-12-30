package build

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// launcherMaster is the one launcher master, which carries the pin.
const launcherMaster = "canon/build.sh"

// indexPath is the release index, relative to gavel's root.
const indexPath = "internal/gavel/releases/index.json"

var pinLine = regexp.MustCompile(`(?m)^_build_pin=(v[0-9]+\.[0-9]+\.[0-9]+)$`)

// checkPin keeps the launcher's pin in step with the build code when gavel
// builds itself. A stale pin, which only Package can fix, prints a warning and
// the build goes on to its tests; prep stops on it. Any other fault fails.
func (b *builder) checkPin() error {
	b.step("==> Check the launcher's gavel pin")
	pin, tagged, stale, err := b.pinState()
	switch {
	case err != nil:
		return fmt.Errorf("build: %v", err)
	case stale != "":
		fmt.Fprintf(b.stdout, "    warning: %s; prep stops until then.\n", stale)
	case tagged:
		fmt.Fprintf(b.stdout, "    _build_pin=%s; internal/build matches that tag.\n", pin)
	default:
		fmt.Fprintf(b.stdout, "    _build_pin=%s is the next release.\n", pin)
	}
	return nil
}

// prepPin stops gavel's prep of version, before any write, on every pin that
// checkPin warns or fails on, and on an untagged pin that is not version.
func (b *builder) prepPin(version string) error {
	pin, tagged, stale, err := b.pinState()
	switch {
	case err != nil:
		return b.fail("prep: %v", err)
	case stale != "":
		return b.fail("prep: %s", stale)
	case !tagged && pin != version:
		return b.fail("prep: _build_pin=%s is not the version being prepared, %s; move the pin to %s and write its release index entry",
			pin, version, version)
	}
	return nil
}

// pinState reads the launcher's pin and whether its tag exists. A pin with a
// tag must still describe the build code: the non-test files under
// internal/build match that tag. A pin without a tag is the next release, so
// it must be the newest version in the release index. stale names the fix for
// a pin that breaks either rule; err reports a fault that Package cannot fix.
func (b *builder) pinState() (pin string, tagged bool, stale string, err error) {
	data, err := os.ReadFile(filepath.Join(b.dir, launcherMaster))
	match := pinLine.FindSubmatch(data)
	if err != nil || match == nil {
		return "", false, "", fmt.Errorf("%s has no _build_pin=vX.Y.Z line; restore it", launcherMaster)
	}
	pin = string(match[1])
	if b.run(b.command("git", "rev-parse", "-q", "--verify", "refs/tags/"+pin)) == nil {
		changed, err := b.buildCodeChanged(pin)
		if err != nil {
			return pin, true, "", err
		}
		if changed {
			stale = fmt.Sprintf("internal/build changed since %s; move _build_pin in %s to the shipping version and write its release index entry", pin, launcherMaster)
		}
		return pin, true, stale, nil
	}
	// A pin at or below the newest entry in the last commit's index has
	// shipped, or failed to ship, so a missing tag cannot mean the next
	// release. The index keeps only recent releases, so an older pin may have
	// left it. gavel always has a last commit. One with no index holds no pin;
	// any other failure to read the index there fails the check.
	show := b.command("git", "show", "HEAD:"+indexPath)
	var committed bytes.Buffer
	show.Stdout = &committed
	var shipped map[string]json.RawMessage
	if b.run(show) == nil {
		if err := json.Unmarshal(committed.Bytes(), &shipped); err != nil {
			return pin, false, "", fmt.Errorf("read the last commit's release index: %v", err)
		}
	} else {
		// The index is absent only when Git can list the last commit's tree
		// and finds no index there.
		list := b.command("git", "ls-tree", "-r", "-z", "HEAD", "--", indexPath)
		list.Env = b.with("GIT_LITERAL_PATHSPECS=1")
		var out bytes.Buffer
		list.Stdout = &out
		if b.run(list) != nil || out.Len() > 0 {
			return pin, false, "", fmt.Errorf("read the last commit's release index: git show HEAD:%s failed", indexPath)
		}
	}
	last := ""
	for version := range shipped {
		if last == "" || versionLess(last, version) {
			last = version
		}
	}
	if last != "" && !versionLess(last, pin) {
		return pin, false, "", fmt.Errorf("_build_pin=%s has no tag here, but it is not above %s, the newest entry in the last commit's release index; fetch the tags, or after a failed release move the pin to the roll-forward version", pin, last)
	}
	newest, err := newestRelease(filepath.Join(b.dir, indexPath))
	if err != nil {
		return pin, false, "", fmt.Errorf("read the release index: %v", err)
	}
	if newest != pin {
		stale = fmt.Sprintf("_build_pin=%s has no tag, so it must be the newest release index entry, %s; write the shipping version's entry or move the pin", pin, newest)
	}
	return pin, false, stale, nil
}

// buildCodeChanged reports whether the non-test files under internal/build
// differ from tag. It compares the files on disk with the tag's, so untracked
// and ignored files, and edits Git is told to skip, all count: the compiler
// reads them.
func (b *builder) buildCodeChanged(tag string) (bool, error) {
	code := func(rel string) bool { return !strings.HasSuffix(rel, "_test.go") }
	list := b.command("git", "ls-tree", "-r", "-z", tag, "--", "internal/build")
	list.Env = b.with("GIT_LITERAL_PATHSPECS=1")
	var out bytes.Buffer
	list.Stdout = &out
	if err := b.run(list); err != nil {
		return false, fmt.Errorf("list internal/build at %s: %v", tag, err)
	}
	// tagged maps each file at tag to whether Git stores it as a link, so a
	// link that replaces a file whose text is its target still counts.
	tagged := map[string]bool{}
	for entry := range strings.SplitSeq(strings.TrimSuffix(out.String(), "\x00"), "\x00") {
		meta, rel, ok := strings.Cut(entry, "\t")
		if ok && code(rel) {
			tagged[rel] = strings.HasPrefix(meta, "120000 ")
		}
	}
	changed := false
	err := filepath.WalkDir(filepath.Join(b.dir, "internal", "build"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(b.dir, path)
		rel = filepath.ToSlash(rel)
		if !code(rel) {
			return nil
		}
		// Git stores a link as its target path. Every file on disk is read,
		// even after a change: one that cannot be read fails the check, since
		// it is no stale pin and Package cannot fix it. The tag's copies are
		// read only until the first change.
		var data []byte
		link := d.Type()&fs.ModeSymlink != 0
		if !d.Type().IsRegular() && !link {
			// A pipe or device could block the read.
			return fmt.Errorf("%s is not a regular file", rel)
		}
		if link {
			var target string
			target, err = os.Readlink(path)
			data = []byte(target)
		} else {
			data, err = os.ReadFile(path)
		}
		if err != nil {
			return err
		}
		if changed {
			return nil
		}
		wasLink, ok := tagged[rel]
		if !ok || wasLink != link {
			changed = true
			return nil
		}
		delete(tagged, rel)
		show := b.command("git", "show", tag+":"+rel)
		var blob bytes.Buffer
		show.Stdout = &blob
		if err := b.run(show); err != nil {
			return fmt.Errorf("read %s at %s: %v", rel, tag, err)
		}
		changed = !bytes.Equal(data, blob.Bytes())
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("compare internal/build with %s: %v", tag, err)
	}
	return changed || len(tagged) > 0, nil
}

// newestRelease returns the highest version in the release index.
func newestRelease(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var index map[string]json.RawMessage
	if err := json.Unmarshal(data, &index); err != nil {
		return "", err
	}
	newest := ""
	for version := range index {
		if newest == "" || versionLess(newest, version) {
			newest = version
		}
	}
	return newest, nil
}

// versionLess compares two vMAJOR.MINOR.PATCH versions.
func versionLess(a, b string) bool {
	pa, pb := strings.Split(strings.TrimPrefix(a, "v"), "."), strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := range min(len(pa), len(pb)) {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			return x < y
		}
	}
	return len(pa) < len(pb)
}
