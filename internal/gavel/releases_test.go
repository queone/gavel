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

func TestReleaseIndex(t *testing.T) {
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
		if os.Getenv("GAVEL_INDEX") == "" && !maps.Equal(c[tag], h) {
			t.Fatalf("bad fingerprints for %s", tag)
		}
		c[tag] = h
		if os.Getenv("GAVEL_INDEX") == "" && versionBefore(tag, current(t)) {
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
	if tag := os.Getenv("GAVEL_INDEX"); tag != "" {
		h, err := fingerprints(masters, tag)
		if err != nil {
			t.Fatal(err)
		}
		if old, ok := c[tag]; ok && !maps.Equal(old, h) {
			t.Fatal("cannot replace a release")
		}
		c[tag] = h
		data, err := json.MarshalIndent(c, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(string(data))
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
