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

// writeIndex stores the fingerprints of one unreleased version. Each entry in
// released stays as it is, and any other unreleased entry goes.
func writeIndex(path string, released catalog, tag string, h hashes) error {
	if !regexp.MustCompile("^v[0-9]+[.][0-9]+[.][0-9]+$").MatchString(tag) {
		return fmt.Errorf("%s is not vX.Y.Z", tag)
	}
	if old, ok := released[tag]; ok && !maps.Equal(old, h) {
		return fmt.Errorf("cannot replace released %s", tag)
	}
	c := catalog{tag: h}
	for version, files := range released {
		if versionBefore(tag, version) {
			return fmt.Errorf("%s is below released %s", tag, version)
		}
		c[version] = files
	}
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

func TestIndexWriter(t *testing.T) {
	released := releases()
	path := filepath.Join(t.TempDir(), "index.json")
	must(t, os.WriteFile(path, index, 0644))
	read := func() catalog {
		t.Helper()
		var c catalog
		must(t, json.Unmarshal([]byte(get(t, filepath.Dir(path), "index.json")), &c))
		return c
	}
	// The newest release is below no other, so only the changed hash can refuse it.
	// A malformed version that would sort above every release must not pass as one.
	for tag, h := range map[string]hashes{newest(released): {"AGENTS.md": "changed"}, "v0.0.1": {"AGENTS.md": "new"}, "x99.0.0": {"AGENTS.md": "new"}} {
		if err := writeIndex(path, released, tag, h); err == nil || get(t, filepath.Dir(path), "index.json") != string(index) {
			t.Fatal("changed a release, wrote below one or took a malformed version", tag, err)
		}
	}
	must(t, writeIndex(path, released, "v99.0.0", hashes{"AGENTS.md": "first"}))
	kept := strings.TrimSuffix(string(index), "\n}\n") + ",\n"
	if got := get(t, filepath.Dir(path), "index.json"); !strings.HasPrefix(got, kept) || read()["v99.0.0"]["AGENTS.md"] != "first" {
		t.Fatal("new entry or earlier lines differ")
	}
	must(t, writeIndex(path, released, "v99.0.0", hashes{"AGENTS.md": "second"}))
	if read()["v99.0.0"]["AGENTS.md"] != "second" {
		t.Fatal("unreleased entry not replaced")
	}
	must(t, writeIndex(path, released, "v99.1.0", hashes{"AGENTS.md": "third"}))
	want := maps.Clone(released)
	want["v99.1.0"] = hashes{"AGENTS.md": "third"}
	if got := read(); !maps.EqualFunc(got, want, func(a, b hashes) bool { return maps.Equal(a, b) }) {
		t.Fatal("stray unreleased entry or changed release")
	}
	if c := (catalog{"v0.2.0": nil, "v0.9.0": nil, "v0.10.0": nil}); newest(c) != "v0.10.0" {
		t.Fatal(newest(c))
	}
}

func TestReleaseIndex(t *testing.T) {
	if tag := os.Getenv("GAVEL_INDEX"); tag != "" {
		old, err := exec.Command("git", "-C", "../..", "show", "HEAD:internal/gavel/"+indexPath).Output()
		must(t, err)
		var released catalog
		must(t, json.Unmarshal(old, &released))
		h, err := fingerprints(masters, tag)
		must(t, err)
		must(t, writeIndex(indexPath, released, tag, h))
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
			for _, stack := range []string{"go", "rust"} {
				if _, ok := h[source(stack, script)]; !ok {
					continue
				}
				dir := repo(t, t.TempDir())
				for _, name := range append([]string{script}, shared...) {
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

func TestInstalledDowngrade(t *testing.T) {
	fixture := t.TempDir()
	put(t, fixture, "go.mod", get(t, "../..", "go.mod"))
	must(t, os.CopyFS(filepath.Join(fixture, "canon"), masters))
	put(t, fixture, "canon/embed.go", get(t, "../..", "canon/embed.go"))
	entries, err := os.ReadDir(".")
	must(t, err)
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			put(t, fixture, "internal/gavel/"+name, get(t, ".", name))
		}
	}
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	c := releases()
	install := func(tag string) string {
		t.Helper()
		h, err := fingerprints(os.DirFS(filepath.Join(fixture, "canon")), tag)
		must(t, err)
		c[tag] = h
		data, err := json.Marshal(c)
		must(t, err)
		put(t, fixture, "internal/gavel/releases/index.json", string(data))
		src := get(t, "../../cmd/gavel", "main.go")
		decl := regexp.MustCompile(`const programVersion = "[0-9.]+"`)
		put(t, fixture, "cmd/gavel/main.go", decl.ReplaceAllString(src, `const programVersion = "`+tag[1:]+`"`))
		bin := t.TempDir()
		t.Setenv("GOBIN", bin)
		cmd := exec.Command("go", "install", "./cmd/gavel")
		cmd.Dir = fixture
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("install %s: %v %s", tag, err, out)
		}
		return filepath.Join(bin, "gavel")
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
