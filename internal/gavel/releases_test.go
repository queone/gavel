package gavel

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func tagFiles(t *testing.T, tag string) fs.FS {
	t.Helper()
	b, err := exec.Command("git", "-C", "../..", "archive", "--format=tar", tag, "canon/").Output()
	if err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(bytes.NewReader(b))
	files := fstest.MapFS{}
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		data, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		files[strings.TrimPrefix(h.Name, "canon/")] = &fstest.MapFile{Data: data}
	}
	return files
}

const indexPath = "releases/index.json"

var programVersionLine = regexp.MustCompile(`(?m)^const programVersion = "([0-9]+[.][0-9]+[.][0-9]+)"`)

// nextVersions lists the patch, minor and major versions after base vX.Y.Z.
func nextVersions(base string) []string {
	var major, minor, patch int
	if n, err := fmt.Sscanf(base, "v%d.%d.%d", &major, &minor, &patch); n != 3 || err != nil {
		return nil
	}
	return []string{
		fmt.Sprintf("v%d.%d.%d", major, minor, patch+1),
		fmt.Sprintf("v%d.%d.0", major, minor+1),
		fmt.Sprintf("v%d.0.0", major+1),
	}
}

// indexSize is how many of the newest releases the index keeps.
const indexSize = 10

// writeIndex is writeIndexKeeping with no older release to keep.
func writeIndex(path string, released catalog, lastMain, tag string, h hashes) error {
	return writeIndexKeeping(path, released, lastMain, tag, h, "")
}

// writeIndexKeeping stores the fingerprints of one unreleased version. The
// version must come next after the newest released entry or the programVersion
// in lastMain, the last commit's cmd/gavel/main.go, whichever is higher. After
// a failed release the last commit holds the failed version, so the
// roll-forward patch passes. The index then keeps the indexSize newest
// entries, tag's among them, and keep's entry, the release that the root's
// ownership line names. Each kept entry in released stays as it is, and any
// other unreleased entry goes.
func writeIndexKeeping(path string, released catalog, lastMain, tag string, h hashes, keep string) error {
	m := programVersionLine.FindStringSubmatch(lastMain)
	if m == nil {
		return fmt.Errorf("the last commit's cmd/gavel/main.go has no programVersion")
	}
	base := "v" + m[1]
	if top := newest(released); top != "" && versionBefore(base, top) {
		base = top
	}
	if next := nextVersions(base); !slices.Contains(next, tag) {
		return fmt.Errorf("%s is not the next version after %s; use one of %s", tag, base, strings.Join(next, ", "))
	}
	c := maps.Clone(released)
	if c == nil {
		c = catalog{}
	}
	c[tag] = h
	for version := range c {
		if version != keep && !slices.Contains(newestOf(c, indexSize), version) {
			delete(c, version)
		}
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return replaceFile(path, append(data, '\n'), 0644)
}

// newestOf returns the n newest versions in c, newest first.
func newestOf(c catalog, n int) []string {
	versions := slices.Collect(maps.Keys(c))
	slices.SortFunc(versions, func(a, b string) int {
		switch {
		case versionBefore(a, b):
			return 1
		case versionBefore(b, a):
			return -1
		}
		return 0
	})
	return versions[:min(n, len(versions))]
}

// replaceFile writes data with mode to path through a temporary file and a
// rename, so a failed write leaves the old file whole.
func replaceFile(path string, data []byte, mode fs.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".gavel-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(mode)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// ownership splits agents around the version in its one ownership line above
// ## Project Rules, the line drift reads.
func ownership(agents string) (before, version, after string, err error) {
	prefix, _, err := split(contract, agents)
	if err != nil {
		return "", "", "", err
	}
	m := versionLine.FindAllStringSubmatchIndex(prefix, -1)
	if len(m) != 1 {
		return "", "", "", fmt.Errorf("AGENTS.md needs one ownership line above ## Project Rules; found %d", len(m))
	}
	return agents[:m[0][2]], agents[m[0][2]:m[0][3]], agents[m[0][3]:], nil
}

// writeRelease writes tag's index entry with writeIndexKeeping, then sets the
// version in the ownership line of root's AGENTS.md. It compares the root with
// the entry of the version that lastAgents, the last commit's AGENTS.md,
// names, and with the current masters: changed shared text moves the line to
// tag; otherwise the line keeps that version, and the index keeps its entry.
// It reads and copies the root's files before its first write, and a rerun
// completes a failed AGENTS.md write.
func writeRelease(root, path string, released catalog, lastMain, lastAgents, tag string, h hashes) error {
	return writeReleaseThen(root, path, released, lastMain, lastAgents, tag, h, func() {})
}

// writeReleaseThen is writeRelease, calling between after its first read of
// AGENTS.md and before its write, so a test can change the file there.
func writeReleaseThen(root, path string, released catalog, lastMain, lastAgents, tag string, h hashes, between func()) error {
	agents := filepath.Join(root, contract)
	data, mode, err := readFile(agents)
	if err != nil {
		return err
	}
	before, _, after, err := ownership(data)
	if err != nil {
		return fmt.Errorf("%s: %w", agents, err)
	}
	_, committed, _, err := ownership(lastAgents)
	if err != nil {
		return fmt.Errorf("the last commit's AGENTS.md: %w", err)
	}
	dir, err := os.MkdirTemp("", "gavel-root-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := copyRoot(root, dir, committed); err != nil {
		return err
	}
	changed, err := sharedTextChanged(dir, committed, tag, released)
	if err != nil {
		return err
	}
	version := committed
	if changed {
		version = tag
	}
	if err := writeIndexKeeping(path, released, lastMain, tag, h, version); err != nil {
		return err
	}
	between()
	if next := before + version + after; next != data {
		// A local rule saved while the command ran must not be lost.
		if again, _, err := readFile(agents); err != nil || again != data {
			return fmt.Errorf("%s changed while the command ran; rerun the command", agents)
		}
		return replaceFile(agents, []byte(next), mode)
	}
	return nil
}

// copyRoot copies root's shared files to dir, with the ownership line naming
// committed. Each copy gets a plain mode, so drift judges only the text.
// gavel's root is a Go project.
func copyRoot(root, dir, committed string) error {
	for _, name := range append(slices.Clone(owned("go")), script) {
		data, _, err := readFile(filepath.Join(root, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue // Drift reports the missing file.
		}
		if err != nil {
			return err
		}
		mode := fs.FileMode(0644)
		switch name {
		case contract:
			before, _, after, err := ownership(data)
			if err != nil {
				return err
			}
			data = before + committed + after
		case script:
			mode = 0755
		}
		copied := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(copied), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(copied, []byte(data), mode); err != nil {
			return err
		}
	}
	return nil
}

// sharedTextChanged reports whether the copy in dir differs from the current
// masters, as drift at tag finds, or from committed's entry in c. A missing
// entry counts as a change.
func sharedTextChanged(dir, committed, tag string, c catalog) (bool, error) {
	var errs bytes.Buffer
	r := run{version: tag, command: "drift", index: c, out: io.Discard, errOut: &errs, seen: map[string]string{}}
	r.project(dir, "go")
	if r.status > 1 {
		return false, fmt.Errorf("drift on a copy of the root: %s", strings.TrimSpace(errs.String()))
	}
	if r.status == 1 || c[committed] == nil {
		return true, nil
	}
	for _, name := range append(slices.Clone(owned("go")), script) {
		key := source("go", name)
		data, _, err := readFile(filepath.Join(dir, name))
		if err != nil {
			return false, err
		}
		prefix, _, err := split(key, data)
		if err != nil {
			return false, err
		}
		if hash(prefix) != c[committed][key] {
			return true, nil
		}
	}
	return false, nil
}

// mainAt is a cmd/gavel/main.go that declares version tag.
func mainAt(tag string) string {
	return "package main\n\nconst programVersion = \"" + tag[1:] + "\"\n"
}

// indexFile writes c as an index file and returns its path and bytes.
func indexFile(t *testing.T, c catalog) (string, string) {
	t.Helper()
	data, err := json.MarshalIndent(c, "", "  ")
	must(t, err)
	path := filepath.Join(t.TempDir(), "index.json")
	must(t, os.WriteFile(path, append(data, '\n'), 0644))
	return path, get(t, filepath.Dir(path), "index.json")
}

func readIndex(t *testing.T, path string) catalog {
	t.Helper()
	var c catalog
	must(t, json.Unmarshal([]byte(get(t, filepath.Dir(path), "index.json")), &c))
	return c
}

func sameCatalog(a, b catalog) bool {
	return maps.EqualFunc(a, b, func(x, y hashes) bool { return maps.Equal(x, y) })
}

// refuses checks that each tag is refused and leaves the index file's bytes unchanged.
func refuses(t *testing.T, released catalog, lastMain string, tags ...string) {
	t.Helper()
	path, before := indexFile(t, released)
	for _, tag := range tags {
		if err := writeIndex(path, released, lastMain, tag, hashes{"AGENTS.md": "new"}); err == nil || get(t, filepath.Dir(path), "index.json") != before {
			t.Fatal("wrote", tag, err)
		}
	}
}

// withEntry returns a deep copy of released plus tag with hashes h, so a
// writer that changes released in place cannot change the expectation too.
func withEntry(released catalog, tag string, h hashes) catalog {
	c := catalog{tag: maps.Clone(h)}
	for version, files := range released {
		c[version] = maps.Clone(files)
	}
	return c
}

// accepts checks that tag is written beside every released entry.
func accepts(t *testing.T, released catalog, lastMain, tag string) {
	t.Helper()
	want := withEntry(released, tag, hashes{"AGENTS.md": tag})
	path, _ := indexFile(t, released)
	must(t, writeIndex(path, released, lastMain, tag, hashes{"AGENTS.md": tag}))
	if !sameCatalog(readIndex(t, path), want) {
		t.Fatal("wrong index after", tag)
	}
}

func TestIndexWriter(t *testing.T) {
	t.Parallel()
	released := catalog{"v0.30.0": {"AGENTS.md": "a"}, "v0.31.0": {"AGENTS.md": "b"}}
	normal := mainAt("v0.31.0")
	// A normal release: the newest entry and the last commit agree.
	for _, tag := range []string{"v0.31.1", "v0.32.0", "v1.0.0"} {
		accepts(t, released, normal, tag)
	}
	replaced := withEntry(released, "v0.31.1", hashes{"AGENTS.md": "second"})
	moved := withEntry(released, "v0.32.0", hashes{"AGENTS.md": "third"})
	path, _ := indexFile(t, released)
	must(t, writeIndex(path, released, normal, "v0.31.1", hashes{"AGENTS.md": "first"}))
	must(t, writeIndex(path, released, normal, "v0.31.1", hashes{"AGENTS.md": "second"}))
	if !sameCatalog(readIndex(t, path), replaced) {
		t.Fatal("unreleased entry not replaced, or a release changed")
	}
	must(t, writeIndex(path, released, normal, "v0.32.0", hashes{"AGENTS.md": "third"}))
	if !sameCatalog(readIndex(t, path), moved) {
		t.Fatal("stray unreleased entry or changed release")
	}
	// Too far, skipped, released and malformed versions.
	refuses(t, released, normal, "v2.0.0", "v0.31.2", "v0.33.0", "v0.30.0", "v0.31.0", "x99.0.0", "v0.31.1-rc.1")
	path, before := indexFile(t, released)
	if err := writeIndex(path, released, normal, "v0.31.0", released["v0.31.0"]); err == nil || get(t, filepath.Dir(path), "index.json") != before {
		t.Fatal("rewrote an unchanged release", err)
	}
	// The version line may carry a comment; a file without one refuses every tag.
	accepts(t, released, "package main\n\nconst programVersion = \"0.31.0\" // released\n", "v0.31.1")
	refuses(t, released, "package main\n", "v0.31.1")
	if c := (catalog{"v0.2.0": nil, "v0.9.0": nil, "v0.10.0": nil}); newest(c) != "v0.10.0" {
		t.Fatal(newest(c))
	}
}

// After a failed v0.32.0 release the newest entry is v0.31.0, but the last
// commit holds v0.32.0, so roll-forward needs v0.32.1.
func TestIndexWriterRollForward(t *testing.T) {
	t.Parallel()
	failed := mainAt("v0.32.0")
	released := catalog{"v0.31.0": {"AGENTS.md": "a"}}
	accepts(t, released, failed, "v0.32.1")
	refuses(t, released, failed, "v0.31.1", "v0.32.0")
	// An entry above the last commit's version sets the base instead.
	released["v0.33.0"] = hashes{"AGENTS.md": "b"}
	accepts(t, released, failed, "v0.33.1")
	refuses(t, released, failed, "v0.32.1")
}

// mastersWith copies the masters and puts extra at the start of the file name,
// in its shared text, when name is not empty.
func mastersWith(t *testing.T, name, extra string) fs.FS {
	t.Helper()
	files := fstest.MapFS{}
	must(t, fs.WalkDir(masters, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(masters, p)
		files[p] = &fstest.MapFile{Data: b}
		return err
	}))
	if name != "" {
		if files[name] == nil {
			t.Fatal("no master", name)
		}
		files[name].Data = append([]byte(extra), files[name].Data...)
	}
	return files
}

// The release writer moves the root's ownership version only when drift
// would find the root's shared text changed since the committed version.
func TestReleaseIdentity(t *testing.T) {
	t.Parallel()
	const committed, tag, local = "v0.40.0", "v0.40.1", "- Local rule.\n"
	h, err := fingerprints(masters, tag)
	must(t, err)
	agentsAt := func(version string) string {
		data, err := render(masters, contract, version)
		must(t, err)
		return data + local
	}
	lastAgents := agentsAt(committed)
	root := t.TempDir()
	for _, name := range append(slices.Clone(owned("go")), script) {
		data, err := render(masters, source("go", name), committed)
		must(t, err)
		put(t, root, name, data)
	}
	must(t, os.Chmod(filepath.Join(root, script), 0755))
	put(t, root, contract, lastAgents)
	// write runs the writer with the committed release's masters old and
	// returns the index path, its bytes before the run, and the error.
	write := func(dir string, old fs.FS, version string) (string, string, error) {
		t.Helper()
		hc, err := fingerprints(old, committed)
		must(t, err)
		released := catalog{committed: hc}
		path, before := indexFile(t, released)
		return path, before, writeRelease(dir, path, released, mainAt(committed), lastAgents, version, h)
	}
	// expect reruns the writer on one index, as a second run of the command does.
	index, _ := indexFile(t, catalog{})
	expect := func(old fs.FS, want string) {
		t.Helper()
		hc, err := fingerprints(old, committed)
		must(t, err)
		released := catalog{committed: hc}
		err = writeRelease(root, index, released, mainAt(committed), lastAgents, tag, h)
		if err != nil || get(t, root, contract) != agentsAt(want) || !sameCatalog(readIndex(t, index), withEntry(released, tag, h)) {
			t.Fatalf("want %s: %v\n%s", want, err, get(t, root, contract))
		}
	}
	unchanged := mastersWith(t, "", "")
	oldGuide := mastersWith(t, source("go", "gavel/build-release.md"), "Old text.\n")
	must(t, os.Chmod(filepath.Join(root, contract), 0600))
	expect(oldGuide, tag)
	if info, err := os.Stat(filepath.Join(root, contract)); err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("the writer changed the mode of AGENTS.md", err)
	}
	expect(unchanged, committed)
	expect(mastersWith(t, source("rust", "gavel/build-release.md"), "Old text.\n"), committed)
	put(t, root, contract, agentsAt(tag))
	expect(unchanged, committed)
	// A lost execute bit is drift, but not a change of shared text.
	must(t, os.Chmod(filepath.Join(root, script), 0644))
	expect(unchanged, committed)
	must(t, os.Chmod(filepath.Join(root, script), 0755))
	// A failed AGENTS.md write leaves the new index entry, and a rerun completes it.
	if os.Geteuid() != 0 {
		hc, err := fingerprints(oldGuide, committed)
		must(t, err)
		released := catalog{committed: hc}
		must(t, replaceFile(index, []byte("{}\n"), 0644))
		must(t, os.Chmod(root, 0555))
		err = writeRelease(root, index, released, mainAt(committed), lastAgents, tag, h)
		must(t, os.Chmod(root, 0755))
		if err == nil || get(t, root, contract) != lastAgents || !sameCatalog(readIndex(t, index), withEntry(released, tag, h)) {
			t.Fatal("a failed AGENTS.md write changed it or lost the index entry", err)
		}
		expect(oldGuide, tag)
		expect(unchanged, committed)
	}
	// A local rule saved while the command runs stops the write and survives.
	meanwhile := lastAgents + "- Saved meanwhile.\n"
	hc, err := fingerprints(oldGuide, committed)
	must(t, err)
	err = writeReleaseThen(root, index, catalog{committed: hc}, mainAt(committed), lastAgents, tag, h, func() {
		put(t, root, contract, meanwhile)
	})
	if err == nil || !strings.Contains(err.Error(), "rerun the command") || get(t, root, contract) != meanwhile {
		t.Fatal("lost a rule saved during the command", err)
	}
	put(t, root, contract, lastAgents)
	// A root file the writer cannot read stops it before the index write.
	guide := filepath.Join(root, "gavel/build-release.md")
	saved := get(t, root, "gavel/build-release.md")
	must(t, os.Remove(guide))
	must(t, os.Mkdir(guide, 0755))
	if path, before, err := write(root, oldGuide, tag); err == nil || get(t, filepath.Dir(path), "index.json") != before || get(t, root, contract) != lastAgents {
		t.Fatal("wrote with an unreadable root guide", err)
	}
	must(t, os.Remove(guide))
	put(t, root, "gavel/build-release.md", saved)
	example := lastAgents + "`gavel` v9.9.9 owns this example.\n"
	put(t, root, contract, example)
	if _, _, err := write(root, unchanged, tag); err != nil || get(t, root, contract) != example {
		t.Fatal("an example below ## Project Rules blocked the writer", err)
	}
	line := "`gavel` " + committed + " owns "
	for _, agents := range []string{strings.Replace(lastAgents, line, "gavel owns ", 1), line + "x\n" + lastAgents} {
		put(t, root, contract, agents)
		path, before, err := write(root, unchanged, tag)
		if err == nil || get(t, filepath.Dir(path), "index.json") != before || get(t, root, contract) != agents {
			t.Fatalf("wrote with a bad ownership line: %v\n%s", err, agents)
		}
	}
	put(t, root, contract, lastAgents)
	if _, _, err := write(root, oldGuide, "v0.42.0"); err == nil || get(t, root, contract) != lastAgents {
		t.Fatal("moved the line for a refused tag", err)
	}
}

// The release writer keeps the indexSize newest entries, plus the entry of
// the release that the root's ownership line still names, several releases
// back. A line that moves takes that entry out, and a missing entry moves it.
func TestReleaseWindow(t *testing.T) {
	t.Parallel()
	const committed, tag, local = "v0.41.0", "v0.50.1", "- Local rule.\n"
	h, err := fingerprints(masters, tag)
	must(t, err)
	agentsAt := func(version string) string {
		data, err := render(masters, contract, version)
		must(t, err)
		return data + local
	}
	lastAgents := agentsAt(committed)
	run := func(old fs.FS, withCommitted bool) (catalog, string) {
		t.Helper()
		root := t.TempDir()
		for _, name := range append(slices.Clone(owned("go")), script) {
			data, err := render(masters, source("go", name), committed)
			must(t, err)
			put(t, root, name, data)
		}
		must(t, os.Chmod(filepath.Join(root, script), 0755))
		put(t, root, contract, lastAgents)
		released := catalog{}
		// With the root line's release, the last commit holds ten entries.
		for minor := 42; minor <= 50; minor++ {
			released[fmt.Sprintf("v0.%d.0", minor)] = hashes{"AGENTS.md": "x"}
		}
		if withCommitted {
			hc, err := fingerprints(old, committed)
			must(t, err)
			released[committed] = hc
		}
		path, _ := indexFile(t, catalog{})
		must(t, writeRelease(root, path, released, mainAt("v0.50.0"), lastAgents, tag, h))
		return readIndex(t, path), get(t, root, contract)
	}
	versions := func(c catalog) string {
		v := newestOf(c, len(c))
		slices.Reverse(v)
		return strings.Join(v, " ")
	}
	window := "v0.42.0 v0.43.0 v0.44.0 v0.45.0 v0.46.0 v0.47.0 v0.48.0 v0.49.0 v0.50.0 v0.50.1"
	// The root still matches the release its line names: the line stays, and so does that entry.
	c, agents := run(mastersWith(t, "", ""), true)
	if versions(c) != "v0.41.0 "+window || agents != lastAgents {
		t.Fatalf("kept line: %s\n%s", versions(c), agents)
	}
	// The root's shared text changed since then: the line moves, and the entry goes.
	c, agents = run(mastersWith(t, source("go", "gavel/build-release.md"), "Old text.\n"), true)
	if versions(c) != window || agents != agentsAt(tag) {
		t.Fatalf("moved line: %s\n%s", versions(c), agents)
	}
	// With no entry for the named release, the line moves.
	c, agents = run(nil, false)
	if versions(c) != window || agents != agentsAt(tag) {
		t.Fatalf("missing entry: %s\n%s", versions(c), agents)
	}
}

// indexFault reports why index c breaks its rule: it holds the indexSize
// newest of the release tags and its own entries, up to its newest entry,
// and the entry of root, the release that the root's ownership line names.
// Each entry whose tag exists matches the fingerprints that hashesAt computes
// from it.
func indexFault(c catalog, tags []string, root string, hashesAt func(string) (hashes, error)) error {
	top := newest(c)
	if top == "" {
		return errors.New("empty release index")
	}
	known := maps.Clone(c)
	for _, tag := range tags {
		if !versionBefore(top, tag) && known[tag] == nil {
			known[tag] = hashes{}
		}
	}
	want := newestOf(known, indexSize)
	if !slices.Contains(want, root) {
		want = append(want, root)
	}
	for _, version := range want {
		if c[version] == nil {
			return fmt.Errorf("the index lacks %s", version)
		}
	}
	for version := range c {
		if !slices.Contains(want, version) {
			return fmt.Errorf("the index holds %s, outside its %d newest entries", version, indexSize)
		}
	}
	for version, h := range c {
		if !slices.Contains(tags, version) {
			continue
		}
		want, err := hashesAt(version)
		if err != nil {
			return fmt.Errorf("%s: %w", version, err)
		}
		if !maps.Equal(h, want) {
			return fmt.Errorf("bad fingerprints for %s", version)
		}
	}
	return nil
}

func TestIndexFault(t *testing.T) {
	t.Parallel()
	c := catalog{}
	var tags []string
	for i := range indexSize + 1 {
		v := fmt.Sprintf("v0.%d.0", 20+i)
		c[v] = hashes{"AGENTS.md": v}
		tags = append(tags, v)
	}
	at := func(v string) (hashes, error) { return hashes{"AGENTS.md": v}, nil }
	if err := indexFault(c, tags, "v0.20.0", at); err != nil {
		t.Fatal("an older root-line entry beside the newest ten:", err)
	}
	if err := indexFault(c, tags, "v0.30.0", at); err == nil || !strings.Contains(err.Error(), "holds v0.20.0") {
		t.Fatal("an 11th entry", err)
	}
	delete(c, "v0.20.0")
	if err := indexFault(c, tags, "v0.30.0", at); err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{newestOf(c, indexSize)[8], "v0.21.0"} {
		missing := maps.Clone(c)
		delete(missing, gone)
		if err := indexFault(missing, tags, "v0.30.0", at); err == nil || !strings.Contains(err.Error(), "lacks "+gone) {
			t.Fatal("a missing entry", gone, err)
		}
	}
	// The root line's release needs its entry, even outside the newest ten.
	if err := indexFault(c, tags, "v0.20.0", at); err == nil || !strings.Contains(err.Error(), "lacks v0.20.0") {
		t.Fatal("a missing root-line entry", err)
	}
	c["v0.25.0"] = hashes{"AGENTS.md": "changed"}
	if err := indexFault(c, tags, "v0.30.0", at); err == nil || !strings.Contains(err.Error(), "bad fingerprints for v0.25.0") {
		t.Fatal("an entry that differs from its tag", err)
	}
	// An untagged entry, such as the shipping one before its release, is not compared.
	c["v0.25.0"] = hashes{"AGENTS.md": "v0.25.0"}
	c["v0.30.1"] = hashes{"AGENTS.md": "shipping"}
	delete(c, "v0.21.0")
	if err := indexFault(c, tags, "v0.30.1", at); err != nil {
		t.Fatal(err)
	}
}

// samples lists the upgrades that TestReleaseIndex runs: for each stack,
// from its first release and from previous, the newest tag before the
// version under test.
func samples(previous string) [][2]string {
	var pairs [][2]string
	for _, stack := range stacks {
		first := firstRead
		if v := firstRelease[stack]; v != "" {
			first = v
		}
		pairs = append(pairs, [2]string{stack, first}, [2]string{stack, previous})
	}
	return pairs
}

func TestReleaseIndex(t *testing.T) {
	t.Parallel()
	if tag := os.Getenv("GAVEL_INDEX"); tag != "" {
		old, err := exec.Command("git", "-C", "../..", "show", "HEAD:internal/gavel/"+indexPath).Output()
		must(t, err)
		var released catalog
		must(t, json.Unmarshal(old, &released))
		last, err := exec.Command("git", "-C", "../..", "show", "HEAD:cmd/gavel/main.go").Output()
		must(t, err)
		agents, err := exec.Command("git", "-C", "../..", "show", "HEAD:AGENTS.md").Output()
		must(t, err)
		h, err := fingerprints(masters, tag)
		must(t, err)
		must(t, writeRelease("../..", indexPath, released, string(last), string(agents), tag, h))
		return
	}
	out, err := exec.Command("git", "tag", "--list", "v[0-9]*").Output()
	if err != nil {
		t.Fatal(err)
	}
	tags := strings.Fields(string(out))
	if len(tags) == 0 {
		t.Fatal("release checks require gavel tags")
	}
	_, root, _, err := ownership(get(t, "../..", contract))
	must(t, err)
	err = indexFault(releases(), tags, root, func(tag string) (hashes, error) { return fingerprints(tagFiles(t, tag), tag) })
	if err != nil {
		t.Fatal(err)
	}
	v := current(t)
	previous := ""
	for _, tag := range tags {
		if versionBefore(tag, v) && (previous == "" || versionBefore(previous, tag)) {
			previous = tag
		}
	}
	pairs := samples(previous)
	seen := map[[2]string]bool{}
	for _, pair := range pairs {
		seen[pair] = true
	}
	if len(pairs) != 8 || len(seen) != 8 {
		t.Fatalf("want 8 distinct sample upgrades, have %d: %v", len(seen), pairs)
	}
	for _, pair := range pairs {
		stack, tag := pair[0], pair[1]
		files := tagFiles(t, tag)
		dir := repo(t, t.TempDir())
		for _, name := range append([]string{script}, owned(stack)...) {
			data, err := render(files, source(stack, name), tag)
			if err != nil {
				t.Fatal(stack, tag, err)
			}
			put(t, dir, name, data)
		}
		putManifest(t, dir, stack)
		baseline(t, dir)
		invoke(t, 0, "update", dir)
		invoke(t, 0, "drift", dir)
	}
}

// cliFixture copies the module's non-test sources to a new folder, so a test
// can build the command with its own canon, index and version.
func cliFixture(t *testing.T) string {
	t.Helper()
	fixture := t.TempDir()
	put(t, fixture, "go.mod", get(t, "../..", "go.mod"))
	must(t, os.CopyFS(filepath.Join(fixture, "canon"), masters))
	put(t, fixture, "canon/embed.go", get(t, "../..", "canon/embed.go"))
	for _, pkg := range []string{"internal/gavel", "internal/build", "internal/build/manifest"} {
		entries, err := os.ReadDir(filepath.Join("../..", pkg))
		must(t, err)
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
				put(t, fixture, pkg+"/"+name, get(t, filepath.Join("../..", pkg), name))
			}
		}
	}
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	return fixture
}

// buildCLI builds the fixture's command with index c at version tag, adding
// flags to go build.
func buildCLI(t *testing.T, fixture string, c catalog, tag string, flags ...string) string {
	t.Helper()
	data, err := json.Marshal(c)
	must(t, err)
	put(t, fixture, "internal/gavel/releases/index.json", string(data))
	src := get(t, "../../cmd/gavel", "main.go")
	decl := regexp.MustCompile(`const programVersion = "[0-9.]+"`)
	put(t, fixture, "cmd/gavel/main.go", decl.ReplaceAllString(src, `const programVersion = "`+tag[1:]+`"`))
	bin := filepath.Join(t.TempDir(), "gavel")
	cmd := exec.Command("go", append(append([]string{"build"}, flags...), "-o", bin, "./cmd/gavel")...)
	cmd.Dir = fixture
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v %s", tag, err, out)
	}
	return bin
}

// runCLI runs bin in dir and returns its exit status, stdout and stderr.
func runCLI(t *testing.T, bin, dir string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); cmd.ProcessState == nil {
		t.Fatal(args, err)
	}
	return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
}

var versionAliases = []string{"-v", "--version", "version"}

// A release probes --version, so a binary without its own index entry must
// fail there before install, tag and push.
//
//gavel:serial it changes the environment
func TestVersionNeedsIndex(t *testing.T) {
	fixture := cliFixture(t)
	v := current(t)
	c := releases()
	c["v99.0.0"] = c[v]
	c["v97.0.0"] = nil
	c["v98.0.0"] = hashes{}
	outside := t.TempDir()
	// A release ships a version above every entry, so v100.0.0 is the case that matters most.
	for _, tag := range []string{"v100.0.0", "v96.0.0", "v97.0.0", "v98.0.0", v} {
		bin := buildCLI(t, fixture, c, tag)
		for _, alias := range versionAliases {
			code, stdout, stderr := runCLI(t, bin, outside, alias)
			if tag == v {
				if code != 0 || stdout != "gavel "+tag+"\n" || stderr != "" {
					t.Fatalf("%s %s: %d %q %q", tag, alias, code, stdout, stderr)
				}
				continue
			}
			if code == 0 || stdout != "" || !strings.Contains(stderr, "fingerprints for "+tag) ||
				!strings.Contains(stderr, "GAVEL_INDEX="+tag+" go test ./internal/gavel -run '^TestReleaseIndex$'") {
				t.Fatalf("%s %s: %d %q %q", tag, alias, code, stdout, stderr)
			}
		}
	}
}

// A development build with changed canon still reports its indexed version,
// and init and update still refuse to write with it.
//
//gavel:serial it changes the environment
func TestDevelopmentBuild(t *testing.T) {
	fixture := cliFixture(t)
	template := "canon/gavel/ac-template.md"
	put(t, fixture, template, get(t, fixture, template)+"\nUnreleased text.\n")
	v := current(t)
	// The refusal must come from a real mismatch, not from a failed fingerprint calculation.
	h, err := fingerprints(os.DirFS(filepath.Join(fixture, "canon")), v)
	must(t, err)
	if maps.Equal(h, releases()[v]) {
		t.Fatal("changed canon kept the released fingerprints")
	}
	bin := buildCLI(t, fixture, releases(), v)
	for _, alias := range versionAliases {
		if code, stdout, stderr := runCLI(t, bin, t.TempDir(), alias); code != 0 || stdout != "gavel "+v+"\n" || stderr != "" {
			t.Fatalf("%s: %d %q %q", alias, code, stdout, stderr)
		}
	}
	empty := repo(t, t.TempDir())
	before := snapshot(t, empty)
	if code, _, stderr := runCLI(t, bin, empty, "init", "go"); code != 2 || !strings.Contains(stderr, "do not match "+v) {
		t.Fatal("init", code, stderr)
	}
	unchanged(t, empty, before)
	dir := fresh(t, t.TempDir(), "go")
	must(t, os.Chmod(filepath.Join(dir, script), 0644))
	baseline(t, dir)
	before = snapshot(t, dir)
	if code, _, stderr := runCLI(t, bin, dir, "update"); code != 2 || !strings.Contains(stderr, "do not match "+v) {
		t.Fatal("update", code, stderr)
	}
	unchanged(t, dir, before)
	// The released build writes this target, so the refusal is what kept it unchanged.
	invoke(t, 0, "update", dir)
	if info, err := os.Stat(filepath.Join(dir, script)); err != nil || info.Mode().Perm()&0100 == 0 {
		t.Fatal("update did not restore the script mode", err)
	}
}

func TestLabel(t *testing.T) {
	t.Parallel()
	setting := func(value string) *debug.BuildInfo {
		return &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs", Value: "git"}, {Key: "vcs.modified", Value: value}}}
	}
	for _, tc := range []struct {
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{setting("true"), true, "v1.2.3+dirty"},
		{setting("false"), true, "v1.2.3"},
		{&debug.BuildInfo{}, true, "v1.2.3"},
		{setting("true"), false, "v1.2.3"},
		{nil, false, "v1.2.3"},
	} {
		if got := labelFrom("v1.2.3", tc.info, tc.ok); got != tc.want {
			t.Errorf("labelFrom(%v, %v) = %q, want %q", tc.info, tc.ok, got, tc.want)
		}
	}
}

// A build from a changed checkout labels its version and drift's header, and
// nothing else: help, init, update and drift's findings stay as a clean build's.
//
//gavel:serial it changes the environment
func TestDirtyBuild(t *testing.T) {
	fixture := cliFixture(t)
	v := current(t)
	put(t, fixture, "note.txt", "committed\n")
	// No VCS settings: the build ignores any checkout around the fixture.
	plain := buildCLI(t, fixture, releases(), v, "-buildvcs=false")
	repo(t, fixture)
	baseline(t, fixture)
	clean := buildCLI(t, fixture, releases(), v, "-buildvcs=true")
	put(t, fixture, "note.txt", "changed\n")
	dirty := buildCLI(t, fixture, releases(), v, "-buildvcs=true")
	for _, bin := range []struct{ path, want string }{{plain, v}, {clean, v}, {dirty, v + "+dirty"}} {
		for _, alias := range versionAliases {
			if code, stdout, stderr := runCLI(t, bin.path, t.TempDir(), alias); code != 0 || stdout != "gavel "+bin.want+"\n" || stderr != "" {
				t.Fatalf("%s %s: %d %q %q", bin.want, alias, code, stdout, stderr)
			}
		}
		if code, stdout, _ := runCLI(t, bin.path, t.TempDir(), "help"); code != 0 || !strings.HasPrefix(stdout, "gavel "+v+"\n") {
			t.Fatalf("%s help: %d %q", bin.want, code, stdout)
		}
	}
	dir := repo(t, t.TempDir())
	owner := "`gavel` " + v + " owns "
	putManifest(t, dir, "go")
	if code, _, stderr := runCLI(t, dirty, dir, "init", "go"); code != 0 || !strings.Contains(get(t, dir, contract), owner) {
		t.Fatal("init", code, stderr)
	}
	header := "Checking against gavel " + v + "\n"
	for _, want := range []int{0, 1} {
		if want == 1 {
			// Update can repair this drift, so the update below writes.
			must(t, os.Chmod(filepath.Join(dir, script), 0644))
		}
		baseline(t, dir)
		code, stdout, stderr := runCLI(t, clean, dir, "drift")
		dcode, dstdout, dstderr := runCLI(t, dirty, dir, "drift")
		labeled := strings.Replace(stdout, header, "Checking against gavel "+v+"+dirty\n", 1)
		if code != want || dcode != code || dstderr != stderr || !strings.HasPrefix(stdout, header) || dstdout != labeled ||
			want == 1 && !strings.Contains(stdout, "drift ") {
			t.Fatalf("drift %d: clean %d %q %q, dirty %d %q %q", want, code, stdout, stderr, dcode, dstdout, dstderr)
		}
	}
	if code, _, stderr := runCLI(t, dirty, dir, "update"); code != 0 || !strings.Contains(get(t, dir, contract), owner) {
		t.Fatal("update", code, stderr)
	}
	if info, err := os.Stat(filepath.Join(dir, script)); err != nil || info.Mode().Perm()&0100 == 0 {
		t.Fatal("update did not restore the script mode", err)
	}
	if code, stdout, _ := runCLI(t, clean, dir, "drift"); code != 0 {
		t.Fatal("drift after update", code, stdout)
	}
	// A dirty build of a newer release advances the ownership line to its plain version.
	template := "canon/gavel/ac-template.md"
	put(t, fixture, template, get(t, fixture, template)+"\nNew release text.\n")
	c := releases()
	h, err := fingerprints(os.DirFS(filepath.Join(fixture, "canon")), "v1.0.0")
	must(t, err)
	c["v1.0.0"] = h
	newer := buildCLI(t, fixture, c, "v1.0.0", "-buildvcs=true")
	if code, stdout, _ := runCLI(t, newer, dir, "version"); code != 0 || stdout != "gavel v1.0.0+dirty\n" {
		t.Fatal("newer version", code, stdout)
	}
	baseline(t, dir)
	if code, _, stderr := runCLI(t, newer, dir, "update"); code != 0 || installedVersion(get(t, dir, contract)) != "v1.0.0" ||
		!strings.Contains(get(t, dir, contract), "`gavel` v1.0.0 owns ") {
		t.Fatal("newer update", code, stderr)
	}
}

//gavel:serial it changes the environment
func TestInstalledDowngrade(t *testing.T) {
	fixture := cliFixture(t)
	c := releases()
	install := func(tag string) string {
		t.Helper()
		h, err := fingerprints(os.DirFS(filepath.Join(fixture, "canon")), tag)
		must(t, err)
		c[tag] = h
		return buildCLI(t, fixture, c, tag)
	}
	older := install(current(t))
	template := "canon/gavel/ac-template.md"
	revised := get(t, fixture, template) + "\nNew release text.\n"
	put(t, fixture, template, revised)
	newer := install("v1.0.0")
	dir := repo(t, t.TempDir())
	runTool := func(bin string, want int, args ...string) {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	putManifest(t, dir, "go")
	runTool(older, 0, "init", "go")
	baseline(t, dir)
	runTool(newer, 1, "drift")
	runTool(newer, 0, "update")
	if get(t, dir, "gavel/ac-template.md") != revised || installedVersion(get(t, dir, contract)) != "v1.0.0" {
		t.Fatal("upgrade did not install the changed text and identity")
	}
	baseline(t, dir)
	runTool(newer, 0, "drift")
	before := snapshot(t, dir)
	runTool(older, 1, "drift")
	runTool(older, 2, "update")
	runTool(older, 2, "update", "--allow-downgrade", newer)
	unchanged(t, dir, before)
}
