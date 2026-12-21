package build

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// docFix is a committed documentation repository with no manifest.
type docFix struct{ dir string }

const docAgents = "# AGENTS.md\n\nRules for this repository.\n"

func newDocFix(t *testing.T) *docFix {
	t.Helper()
	f := &docFix{dir: t.TempDir()}
	writeFiles(t, f.dir, map[string]string{
		"AGENTS.md": docAgents,
		"README.md": "# Guide\n\nClean text.\n",
		"plan.md":   planHead,
	})
	git(t, f.dir, "init", "-q")
	f.commit(t)
	// Make git status refresh a clean file's index entry unless optional locks are off.
	old := time.Unix(1000000000, 0)
	if err := os.Chtimes(filepath.Join(f.dir, "README.md"), old, old); err != nil {
		t.Fatal(err)
	}
	return f
}

// commit commits every file, with no background maintenance that could
// change .git during a snapshot.
func (f *docFix) commit(t *testing.T) {
	t.Helper()
	git(t, f.dir, "add", "-A")
	git(t, f.dir, "-c", "maintenance.auto=false", "-c", "gc.auto=0", "commit", "-qm", "fixture")
}

// build runs gavel build doc with args. GIT_OPTIONAL_LOCKS comes only from
// newBuilder, so the no-write checks see what a user's build sets.
func (f *docFix) build(args ...string) (string, string, int) {
	var stdout, stderr bytes.Buffer
	b := newBuilder(f.dir, &stdout, &stderr)
	isLocks := func(entry string) bool { return strings.HasPrefix(entry, "GIT_OPTIONAL_LOCKS=") }
	locks := slices.DeleteFunc(slices.Clone(b.env), func(entry string) bool { return !isLocks(entry) })
	b.env = append(slices.DeleteFunc(fixtureEnv(), isLocks), locks...)
	b.color = false
	code := b.main("v1.0.0", append([]string{"v1.0.0"}, args...))
	return stdout.String(), stderr.String(), code
}

// snapshot lists every path under the fixture, .git included, with its mode,
// time and content.
func (f *docFix) snapshot(t *testing.T) string {
	t.Helper()
	var s strings.Builder
	err := filepath.WalkDir(f.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		fmt.Fprintf(&s, "%s %v %d", path, info.Mode(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			fmt.Fprintf(&s, " %x", sha256.Sum256(data))
		}
		s.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return s.String()
}

// TestDocBuild runs the two Markdown checks with no Next: line, writes
// nothing, and ignores gavel/children.txt as the Bash build did.
func TestDocBuild(t *testing.T) {
	t.Parallel()
	f := newDocFix(t)
	writeFiles(t, f.dir, map[string]string{"gavel/children.txt": "../missing\n"})
	before := f.snapshot(t)
	out, errOut, code := f.build()
	if code != 0 || !strings.Contains(out, "No bare AC, AT, or IE identifiers found.") ||
		!strings.Contains(out, "plan.md IE items sit") || strings.Contains(out+errOut, "Next:") || strings.Contains(out, "child") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	if f.snapshot(t) != before {
		t.Fatal("the DOC build changed the repository")
	}
}

// docUsage is the DOC build's help text with color off.
const docUsage = `Usage:
  build [-c TIER|--check=TIER]
  build prep [--dry-run|-n] VERSION "release message"
  build VERSION "release message" --tree=TREE [--yes|-y]
  -c, --check=TIER                    pass TIER, not default, to gavel/check.sh
  -h, -?, --help                      show this help

With no release arguments, check Markdown for bare AC, AT, and IE identifiers
and check plan.md. These built-in checks write nothing.
An executable gavel/check.sh runs as gavel/check.sh before TIER ahead of the
first step, and as gavel/check.sh after TIER after the last.
It can write files.
VERSION is vMAJOR.MINOR.PATCH or dated vYY.MM.DDa.
`

// TestDocHelp prints the DOC usage, which names prep and release.
func TestDocHelp(t *testing.T) {
	t.Parallel()
	f := newDocFix(t)
	for _, flag := range []string{"-h", "-?", "--help"} {
		if out, errOut, code := f.build(flag); code != 0 || errOut != "" || out != docUsage {
			t.Fatalf("%s: exit %d:\n%s%s", flag, code, out, errOut)
		}
	}
}

// TestDetectStack runs the stack that the one manifest at the root names,
// and DOC with none; two manifests stop every command, help included. A
// dangling link or a folder is no manifest. The
// old form, with a stack before the pin, is refused.
func TestDetectStack(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ manifest, stack string }{
		{"", "doc"}, {"go.mod", "go"}, {"Cargo.toml", "rust"}, {"Package.swift", "swift"},
	} {
		f := newDocFix(t)
		if tc.manifest != "" {
			writeFiles(t, f.dir, map[string]string{tc.manifest: ""})
		}
		b := newBuilder(f.dir, &bytes.Buffer{}, &bytes.Buffer{})
		if stack, code := b.detect(); stack != tc.stack || code != 0 {
			t.Fatalf("%q: stack %q, exit %d", tc.manifest, stack, code)
		}
		if out, _, code := f.build("-h"); code != 0 || (out == docUsage) != (tc.stack == "doc") {
			t.Fatalf("%q: -h exit %d:\n%s", tc.manifest, code, out)
		}
	}
	// As drift and update do, a dangling link and a folder are no manifest.
	f := newDocFix(t)
	if err := os.Symlink("missing", filepath.Join(f.dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(f.dir, "Cargo.toml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, _, code := f.build("-h"); code != 0 || out != docUsage {
		t.Fatalf("dangling go.mod link: -h exit %d:\n%s", code, out)
	}
	f = newDocFix(t)
	writeFiles(t, f.dir, map[string]string{"go.mod": "", "Package.swift": ""})
	for _, args := range [][]string{nil, {"-h"}, {"prep", "v1.0.0", "ship"}, {"v1.0.0", "ship", "--tree=abc"}} {
		if out, errOut, code := f.build(args...); code != 1 || out != "" || errOut != "build: found go.mod and Package.swift; keep the manifest of one stack\n" {
			t.Fatalf("%q: exit %d:\n%s%s", args, code, out, errOut)
		}
	}
	var stderr bytes.Buffer
	b := newBuilder(f.dir, &bytes.Buffer{}, &stderr)
	if code := b.main("v1.0.0", []string{"go", "v1.0.0"}); code != 2 || stderr.String() != "gavel build: run ./build.sh, which passes the gavel version it pins\n" {
		t.Fatalf("old form: exit %d: %s", code, &stderr)
	}
}

// TestDocArguments refuses every argument but one help flag, with exit 2,
// before any check and with no write.
func TestDocArguments(t *testing.T) {
	t.Parallel()
	f := newDocFix(t)
	before := f.snapshot(t)
	for quoted, args := range map[string][]string{
		`"--markdown"`: {"--markdown"}, `"-v"`: {"-v"}, `"pages"`: {"pages"}, `"-h"`: {"-h", "pages"},
		`"1.2.3"`: {"1.2.3", "update", "--tree=wrong"}, `"say \"hi\"\tnow"`: {"say \"hi\"\tnow"},
	} {
		out, errOut, code := f.build(args...)
		want := "build: unsupported argument " + quoted + "; run ./build.sh alone, or with -c TIER, prep, a release version, or --help\n"
		if code != 2 || errOut != want || out != "" {
			t.Fatalf("%q: exit %d:\n%s%s", args, code, out, errOut)
		}
	}
	if f.snapshot(t) != before {
		t.Fatal("a usage error changed the repository")
	}
}

// TestDocFindings fails on a bare identifier and on a plan.md layout finding,
// and passes a wide plan.md line.
func TestDocFindings(t *testing.T) {
	t.Parallel()
	f := newDocFix(t)
	writeFiles(t, f.dir, map[string]string{"README.md": "# Guide\n\nSee AC7 for the reason.\n"})
	if out, errOut, code := f.build(); code != 1 || !strings.Contains(out, "README.md:3:") || !strings.Contains(out, "bare identifier AC7") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	plan := func(line string) string {
		return "# Plan\n\nIntro.\n\n" + line + "\n\n## Ideas To Explore\n\nHighest IE number used: 3\n\n### Deferred\n\n### Open\n"
	}
	writeFiles(t, f.dir, map[string]string{"README.md": "# Guide\n\nClean text.\n", "plan.md": plan(strings.Repeat("word ", 30) + "endx")})
	if out, errOut, code := f.build(); code != 0 {
		t.Fatalf("wide line: exit %d:\n%s%s", code, out, errOut)
	}
	writeFiles(t, f.dir, map[string]string{"plan.md": plan("See →")})
	if out, errOut, code := f.build(); code != 1 || !strings.Contains(out, "plan.md:5: line ends with →") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}

// TestDocChildSentence treats AGENTS.md as the child pointer only when the
// sentence sits under its heading; a quote lower down keeps the idea legal.
func TestDocChildSentence(t *testing.T) {
	t.Parallel()
	f := newDocFix(t)
	const pointer = "This repository is a gavel child repository.\n"
	writeFiles(t, f.dir, map[string]string{
		"AGENTS.md": docAgents + "\nA child says:\n" + pointer,
		"plan.md":   planHead + "- IE3: Keep this.\n",
	})
	f.commit(t)
	if out, errOut, code := f.build(); code != 0 {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
	writeFiles(t, f.dir, map[string]string{"AGENTS.md": "# AGENTS.md\n\n" + pointer})
	if out, errOut, code := f.build(); code != 1 || !strings.Contains(errOut, "a child repository allows them nowhere") {
		t.Fatalf("exit %d:\n%s%s", code, out, errOut)
	}
}
