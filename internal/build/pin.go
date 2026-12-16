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

// launcherMaster is the Go launcher's master, which carries the pin.
const launcherMaster = "canon/stacks/go/build.sh"

// The Rust, Swift and DOC launchers' masters pin the same gavel.
const (
	rustLauncherMaster  = "canon/stacks/rust/build.sh"
	swiftLauncherMaster = "canon/stacks/swift/build.sh"
	docLauncherMaster   = "canon/doc/build.sh"
)

// indexPath is the release index, relative to gavel's root.
const indexPath = "internal/gavel/releases/index.json"

var pinLine = regexp.MustCompile(`(?m)^_build_pin=(v[0-9]+\.[0-9]+\.[0-9]+)$`)

// checkPin keeps the launcher's pin in step with the build code when gavel
// builds itself. A pin with a tag must still describe the build code: the
// non-test files under internal/build match that tag. A pin without a tag is
// the next release, so it must be the newest version in the release index.
func (b *builder) checkPin() error {
	b.step("==> Check the launcher's gavel pin")
	data, err := os.ReadFile(filepath.Join(b.dir, launcherMaster))
	match := pinLine.FindSubmatch(data)
	if err != nil || match == nil {
		return fmt.Errorf("build: %s has no _build_pin=vX.Y.Z line; restore it", launcherMaster)
	}
	pin := string(match[1])
	// Every launcher pins the same gavel.
	for _, master := range []string{rustLauncherMaster, swiftLauncherMaster, docLauncherMaster} {
		data, err := os.ReadFile(filepath.Join(b.dir, master))
		other := pinLine.FindSubmatch(data)
		if err != nil || other == nil {
			return fmt.Errorf("build: %s has no _build_pin=vX.Y.Z line; restore it", master)
		}
		if string(other[1]) != pin {
			return fmt.Errorf("build: %s pins %s but %s pins %s; set every _build_pin line to the same version", launcherMaster, pin, master, other[1])
		}
	}
	if b.run(b.command("git", "rev-parse", "-q", "--verify", "refs/tags/"+pin)) == nil {
		changed, err := b.buildCodeChanged(pin)
		if err != nil {
			return err
		}
		if changed {
			return fmt.Errorf("build: internal/build changed since %s; move _build_pin in %s to the shipping version and write its release index entry", pin, launcherMaster)
		}
		fmt.Fprintf(b.stdout, "    _build_pin=%s; internal/build matches that tag.\n", pin)
		return nil
	}
	// A pin in the last commit's index has shipped, or failed to ship, so a
	// missing tag cannot mean the next release.
	show := b.command("git", "show", "HEAD:"+indexPath)
	var committed bytes.Buffer
	show.Stdout = &committed
	var shipped map[string]json.RawMessage
	if b.run(show) == nil && json.Unmarshal(committed.Bytes(), &shipped) == nil && shipped[pin] != nil {
		return fmt.Errorf("build: _build_pin=%s is in the last commit's release index but has no tag here; fetch the tags, or after a failed release move the pin to the roll-forward version", pin)
	}
	newest, err := newestRelease(filepath.Join(b.dir, indexPath))
	if err != nil {
		return fmt.Errorf("build: read the release index: %v", err)
	}
	if newest != pin {
		return fmt.Errorf("build: _build_pin=%s has no tag, so it must be the newest release index entry, %s; write the shipping version's entry or move the pin", pin, newest)
	}
	fmt.Fprintf(b.stdout, "    _build_pin=%s is the next release.\n", pin)
	return nil
}

// buildCodeChanged reports whether the non-test files under internal/build
// differ from tag. It compares the files on disk with the tag's, so untracked
// and ignored files, and edits Git is told to skip, all count: the compiler
// reads them.
func (b *builder) buildCodeChanged(tag string) (bool, error) {
	code := func(rel string) bool { return !strings.HasSuffix(rel, "_test.go") }
	list := b.command("git", "ls-tree", "-r", "-z", "--name-only", tag, "--", "internal/build")
	list.Env = b.with("GIT_LITERAL_PATHSPECS=1")
	var out bytes.Buffer
	list.Stdout = &out
	if err := b.run(list); err != nil {
		return false, fmt.Errorf("build: list internal/build at %s: %v", tag, err)
	}
	tagged := map[string]bool{}
	for rel := range strings.SplitSeq(strings.TrimSuffix(out.String(), "\x00"), "\x00") {
		if rel != "" && code(rel) {
			tagged[rel] = true
		}
	}
	changed := false
	err := filepath.WalkDir(filepath.Join(b.dir, "internal", "build"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || changed || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(b.dir, path)
		rel = filepath.ToSlash(rel)
		if !code(rel) {
			return nil
		}
		if !tagged[rel] {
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
		// Git stores a link as its target path.
		var data []byte
		if d.Type()&fs.ModeSymlink != 0 {
			var target string
			target, err = os.Readlink(path)
			data = []byte(target)
		} else {
			data, err = os.ReadFile(path)
		}
		changed = err != nil || !bytes.Equal(data, blob.Bytes())
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("build: compare internal/build with %s: %v", tag, err)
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
