package gavel

import (
	"archive/tar"
	"bytes"
	"encoding/json"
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

// writeIndex stores the fingerprints of one unreleased version. The version
// must come next after the newest released entry or the programVersion in
// lastMain, the last commit's cmd/gavel/main.go, whichever is higher. After a
// failed release the last commit holds the failed version, so the roll-forward
// patch passes. Each entry in released stays as it is, and any other unreleased
// entry goes.
func writeIndex(path string, released catalog, lastMain, tag string, h hashes) error {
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
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	// A failed write must leave the old index whole.
	f, err := os.CreateTemp(filepath.Dir(path), ".index-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(data, '\n'))
	if err == nil {
		err = f.Chmod(0644)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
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

func TestReleaseIndex(t *testing.T) {
	t.Parallel()
	if tag := os.Getenv("GAVEL_INDEX"); tag != "" {
		old, err := exec.Command("git", "-C", "../..", "show", "HEAD:internal/gavel/"+indexPath).Output()
		must(t, err)
		var released catalog
		must(t, json.Unmarshal(old, &released))
		last, err := exec.Command("git", "-C", "../..", "show", "HEAD:cmd/gavel/main.go").Output()
		must(t, err)
		h, err := fingerprints(masters, tag)
		must(t, err)
		must(t, writeIndex(indexPath, released, string(last), tag, h))
		return
	}
	tags, err := exec.Command("git", "tag", "--list", "v[0-9]*").Output()
	if err != nil {
		t.Fatal(err)
	}
	if len(strings.Fields(string(tags))) == 0 {
		t.Fatal("release checks require gavel tags")
	}
	c := releases()
	for tag := range strings.FieldsSeq(string(tags)) {
		files := tagFiles(t, tag)
		h, err := fingerprints(files, tag)
		if err != nil {
			t.Fatal(tag, err)
		}
		if !maps.Equal(c[tag], h) {
			t.Fatalf("bad fingerprints for %s", tag)
		}
		if versionBefore(tag, current(t)) {
			for _, stack := range stacks {
				if _, ok := h[source(stack, script)]; !ok {
					continue
				}
				dir := repo(t, t.TempDir())
				for _, name := range append([]string{script}, owned(stack)...) {
					folder := releaseLayout(files)
					data, err := render(files, folder.path(source(stack, name)), tag)
					must(t, err)
					put(t, dir, folder.path(name), data)
				}
				baseline(t, dir)
				invoke(t, 0, "update", dir)
				invoke(t, 0, "drift", dir)
			}
		}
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
	for _, pkg := range []string{"internal/gavel", "internal/build"} {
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
