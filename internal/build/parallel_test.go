package build

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// event returns one go test -json line.
func event(action, pkg, test, output string) string {
	data, _ := json.Marshal(map[string]string{"Action": action, "Package": pkg, "Test": test, "Output": output})
	return string(data) + "\n"
}

// ran returns the events of top-level tests that each run and end with
// their action; a test named in paused also pauses first.
func ran(pkg string, paused map[string]bool, tests ...string) string {
	var out strings.Builder
	for _, spec := range tests {
		name, action, _ := strings.Cut(spec, ":")
		if action == "" {
			action = "pass"
		}
		out.WriteString(event("run", pkg, name, ""))
		if paused[name] {
			out.WriteString(event("pause", pkg, name, ""))
			out.WriteString(event("cont", pkg, name, ""))
		}
		out.WriteString(event(action, pkg, name, ""))
	}
	return out.String()
}

const scopedTests = `package a

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) { os.Setenv("HOME", "/"); os.Exit(m.Run()) }

func TestParallel(t *testing.T) {
	t.Parallel()
	// os.Setenv("A", "b") in a comment
}

func TestLate(t *testing.T) {
	t.Helper()
	t.Parallel()
}

func TestUnmarked(t *testing.T) {}

func TestSubtestsOnly(t *testing.T) {
	t.Run("x", func(t *testing.T) { t.Parallel() })
}

// TestSerial changes HOME.
//
//gavel:serial it changes HOME
func TestSerial(t *testing.T) { os.Setenv("HOME", "/") }

//gavel:serial
func TestNoReason(t *testing.T) {}

//gavel:serial	a stale mark
func TestStale(t *testing.T) { t.Parallel() }

func TestSetenv(t *testing.T) {
	t.Parallel()
	os.Setenv("A", "b")
}

func TestAfter(t *testing.T) {
	t.Parallel()
}

func TestSkipped(t *testing.T) { t.Skip("later") }
`

// TestParallelCheck checks the run's events against active declarations
// and names each problem by file, line and test.
func TestParallelCheck(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":             "module example.com/m\n\ngo 1.27\n\nignore ./fixtures\n",
		"root_test.go":       "package m\n\nimport \"testing\"\n\nfunc Test(t *testing.T) { t.Parallel() }\n\nfunc Test_X(t *testing.T) {}\n",
		"a/a_test.go":        scopedTests,
		"b/b_test.go":        "//go:build clock\n\npackage b\n\nimport \"testing\"\n\n//gavel:serial it reads the clock\nfunc TestTagged(t *testing.T) {}\n",
		"b/inactive_test.go": "//go:build !clock\n\npackage b\n\nimport \"testing\"\n\n//gavel:serial old mark\nfunc TestOther(t *testing.T) {}\n",
		"b/active_test.go":   "package b\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) {}\n",
		"b/raw_test.go":      "package b\n\nconst sample = `\n//gavel:serial example\nfunc TestOther(t *testing.T) {}\n`\n",
		// All three paths are outside ./... even though their files declare marked tests.
		"testdata/c_test.go": "package c\n\nimport \"testing\"\n\n//gavel:serial no\nfunc TestGhost(t *testing.T) {}\n",
		"fixtures/f_test.go": "package f\n\nimport \"testing\"\n\n//gavel:serial no\nfunc TestIgnored(t *testing.T) {}\n",
		"nested/go.mod":      "module example.com/m/nested\n",
		"nested/n_test.go":   "package nested\n\nimport \"testing\"\n\n//gavel:serial no\nfunc TestNested(t *testing.T) {}\n",
	})
	paused := map[string]bool{"Test": true, "TestParallel": true, "TestLate": true, "TestStale": true, "TestSetenv": true, "TestAfter": true, "TestSkipped": true}
	events := ran("example.com/m", paused, "Test", "Test_X") +
		ran("example.com/m/a", paused, "TestParallel", "TestLate", "TestUnmarked", "TestSerial", "TestNoReason",
			"TestStale", "TestSetenv", "TestAfter", "TestSkipped:skip", "ExampleE", "FuzzF") +
		event("run", "example.com/m/a", "TestSubtestsOnly", "") +
		event("run", "example.com/m/a", "TestSubtestsOnly/x", "") + event("pause", "example.com/m/a", "TestSubtestsOnly/x", "") +
		event("cont", "example.com/m/a", "TestSubtestsOnly/x", "") + event("pass", "example.com/m/a", "TestSubtestsOnly/x", "") +
		event("pass", "example.com/m/a", "TestSubtestsOnly", "") +
		ran("example.com/m/b", paused, "TestTagged", "TestOther") +
		ran("example.com/m/unknown", paused, "TestUnknown")
	var out strings.Builder
	run := newTestRun(&out, false)
	// The run writes in pieces that split its lines.
	for chunk := range strings.SplitSeq(events, "\"Test") {
		run.Write([]byte(chunk))
		if !strings.HasSuffix(chunk, "\n") {
			run.Write([]byte("\"Test"))
		}
	}
	run.flush()
	if out.Len() != 0 {
		t.Fatalf("events without output printed %q", out.String())
	}
	b := newBuilder(dir, &out, &out)
	b.setenv("GOFLAGS", "-tags=clock")
	b.setenv("GOWORK", "off")
	run.inputs, run.inputErr = b.testInputs()
	err := b.parallelCheck(run)
	if err == nil || !strings.Contains(err.Error(), "found 8 issue(s)") {
		t.Fatalf("err = %v:\n%s", err, out.String())
	}
	want := `
==> Check that tests run in parallel
    a/a_test.go:20: TestUnmarked does not call t.Parallel()
    a/a_test.go:22: TestSubtestsOnly does not call t.Parallel()
    a/a_test.go:32: TestNoReason has a //gavel:serial line with no reason
    a/a_test.go:35: TestStale is marked //gavel:serial but calls t.Parallel()
    a/a_test.go:37: TestSetenv calls os.Setenv but runs in parallel (text check)
    b/active_test.go:5: TestOther does not call t.Parallel()
    example.com/m/unknown: TestUnknown does not call t.Parallel()
    root_test.go:7: Test_X does not call t.Parallel()
`
	if out.String() != want {
		t.Fatalf("findings:\n%s\nwant:\n%s", out.String(), want)
	}

	parallel, serial, findings := parallelFindings(run.ran[:2], nil)
	if parallel != 1 || serial != 0 || len(findings) != 1 {
		t.Fatalf("parallel=%d serial=%d findings=%v", parallel, serial, findings)
	}
	sources := run.inputs.sources
	for _, id := range []testID{
		{"example.com/m/testdata", "TestGhost"},
		{"example.com/m/fixtures", "TestIgnored"},
		{"example.com/m/nested", "TestNested"},
	} {
		if src := sources[id]; src != nil {
			t.Errorf("source from excluded directory: %s for %v", src.rel, id)
		}
	}
	if parallel, serial, _ := parallelFindings(run.ran, sources); parallel != 4 || serial != 2 {
		t.Fatalf("counts: parallel=%d serial=%d, want 4 and 2", parallel, serial)
	}
	if !slices.Contains(run.inputs.deps["example.com/m/a.test"], "example.com/m/a [example.com/m/a.test]") {
		t.Fatal("go list did not supply the test binary's compiler action IDs")
	}
}

func TestParallelRepeatedRuns(t *testing.T) {
	t.Parallel()
	const pkg = "example.com/repeat"
	run := newTestRun(io.Discard, false)
	pauses := map[string]bool{"TestClock": true}
	events := ran(pkg, pauses, "TestClock", "TestMarked") + ran(pkg, nil, "TestClock:skip", "TestMarked") +
		ran(pkg, nil, "TestClock") + ran(pkg, pauses, "TestClock")
	run.Write([]byte(events))
	run.flush()
	sources := map[testID]*testSource{
		{pkg, "TestMarked"}: {marked: true, reason: "uses shared state"},
	}
	parallel, serial, findings := parallelFindings(run.ran, sources)
	if parallel != 2 || serial != 2 || len(findings) != 1 || findings[0].text != "TestClock does not call t.Parallel()" {
		t.Fatalf("parallel=%d serial=%d findings=%v", parallel, serial, findings)
	}
}

func TestParallelDuplicateNames(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":    "module example.com/p\n\ngo 1.27\n",
		"p_test.go": "package p\nimport \"testing\"\nfunc TestMain(m *testing.M) {}\n//gavel:serial clock\nfunc TestClock(t *testing.T) {}\n",
		"x_test.go": "package p_test\nimport . \"testing\"\nfunc TestMain(t *T) { t.Parallel() }\nfunc TestClock(t *T) { t.Parallel() }\n",
	})
	b := newBuilder(dir, io.Discard, io.Discard)
	b.setenv("GOWORK", "off")
	b.setenv("GOFLAGS", "")
	run := newTestRun(io.Discard, false)
	run.inputs, run.inputErr = b.testInputs()
	run.Write([]byte(ran("example.com/p", nil, "TestClock") + ran("example.com/p", map[string]bool{"TestClock": true}, "TestClock")))
	err := b.parallelCheck(run)
	want := "p_test.go:5 and x_test.go:4 both declare TestClock in example.com/p; rename one"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

// TestTestRunOutput checks interleaved packages, repeated progress-like text,
// the order of failure output and the single overall FAIL.
func TestTestRunOutput(t *testing.T) {
	t.Parallel()
	const a, b, c = "example.com/m/a", "example.com/m/b", "example.com/m/c"
	const okLine = "ok  \texample.com/m/c\t0.1s\tcoverage: 87.5% of statements\n"
	const noTests = "?   \texample.com/empty\t[no test files]\n"
	const first = "=== RUN   TestP\nsetting up database\n--- PASS: TestP (0.00s)\n"
	const second = "=== RUN   TestF\n=== RUN   TestF\n=== RUN phase two\n--- FAIL: TestF (0.00s)\n    a_test.go:9: boom\n" +
		"FAIL\ncoverage: 50.0% of statements\nFAIL\texample.com/m/a\t0.1s\n"
	const panicOutput = "=== RUN   TestK\npanic: test timed out\nFAIL\texample.com/m/b\t0.1s\n"
	events := `{"Action":"build-output","ImportPath":"example.com/m/c","Output":"pass-only compiler warning\n"}` + "\n" +
		`{"Action":"build-output","ImportPath":"example.com/m/bonly","Output":"B dependency diagnostic\n"}` + "\n" +
		`{"Action":"build-output","ImportPath":"example.com/m/vendor/shared","Output":"shared dependency diagnostic\n"}` + "\n" +
		`{"Action":"build-output","ImportPath":"example.com/m/a_test [example.com/m/a.test]","Output":"external test diagnostic\n"}` + "\n" +
		event("run", a, "TestP", "") + event("output", a, "TestP", "=== RUN   TestP\n") +
		event("output", a, "TestP", "setting up database\n") +
		event("output", a, "TestP", "--- PASS: TestP (0.00s)\n") + event("pass", a, "TestP", "") +
		event("output", c, "", "starting TestMain\n") +
		event("run", b, "TestK", "") + event("output", b, "TestK", "=== RUN   TestK\n") +
		event("run", a, "TestF", "") + event("output", a, "TestF", "=== RUN   TestF\n") +
		event("output", a, "TestF", "=== RUN   TestF\n") +
		event("output", a, "TestF", "=== RUN phase two\n") +
		event("output", a, "TestF", "--- FAIL: TestF (0.00s)\n") +
		event("output", a, "TestF", "    a_test.go:9: boom\n") + event("fail", a, "TestF", "") +
		event("output", a, "", "FAIL\n") + event("output", a, "", "coverage: 50.0% of statements\n") +
		event("output", a, "", "FAIL\texample.com/m/a\t0.1s\n") + event("fail", a, "", "") +
		event("output", b, "TestK", "panic: test timed out\n") +
		event("output", b, "", "FAIL\texample.com/m/b\t0.1s\n") + event("fail", b, "", "") +
		"not an event\n" +
		event("output", c, "", "PASS\n") + event("output", c, "", "coverage: 87.5% of statements\n") +
		event("output", c, "", okLine[:8]) + event("output", c, "", okLine[8:]) + event("pass", c, "", "") +
		event("output", "example.com/empty", "", noTests) + event("skip", "example.com/empty", "", "")
	for _, tc := range []struct {
		verbose bool
		want    string
	}{
		{false, "B dependency diagnostic\nshared dependency diagnostic\nexternal test diagnostic\n" + first + second + panicOutput + "not an event\n" + okLine + noTests + "FAIL\n"},
		{true, "pass-only compiler warning\nB dependency diagnostic\nshared dependency diagnostic\nexternal test diagnostic\n" + first + "starting TestMain\n=== RUN   TestK\n" + second +
			"panic: test timed out\nFAIL\texample.com/m/b\t0.1s\nnot an event\nPASS\ncoverage: 87.5% of statements\n" + okLine + noTests + "FAIL\n"},
	} {
		var out strings.Builder
		run := newTestRun(&out, tc.verbose)
		run.inputs.deps = map[string][]string{
			a + ".test": {"example.com/m/vendor/shared", a + "_test [" + a + ".test]"},
			b + ".test": {"example.com/m/bonly", "example.com/m/vendor/shared"},
		}
		run.Write([]byte(events))
		run.flush()
		if out.String() != tc.want {
			t.Errorf("verbose=%v:\n%q\nwant:\n%q", tc.verbose, out.String(), tc.want)
		}
	}
}

func TestTestRunInterruptedOutput(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	run := newTestRun(&out, false)
	events := event("output", "a", "TestA", "first\n") + event("output", "b", "TestB", "second\n")
	run.Write([]byte(strings.TrimSuffix(events, "\n")))
	if out.Len() != 0 {
		t.Fatalf("printed before a package finished: %q", out.String())
	}
	run.flush()
	if want := "first\nsecond\n"; out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestTestRunBuildFailure(t *testing.T) {
	t.Parallel()
	const trouble = `{"Action":"build-output","ImportPath":"dependency","Output":"compiler error\n"}` + "\n" +
		`{"Action":"build-fail","ImportPath":"dependency"}` + "\n"
	const failure = `{"Action":"fail","Package":"a","FailedBuild":"dependency"}` + "\n"
	for _, tc := range []struct{ events, want string }{
		{trouble, "compiler error\nFAIL\n"},
		{trouble + event("output", "a", "", "FAIL\ta [build failed]\n") + failure, "compiler error\nFAIL\ta [build failed]\nFAIL\n"},
	} {
		var out strings.Builder
		run := newTestRun(&out, false)
		run.Write([]byte(tc.events))
		run.flush()
		if out.String() != tc.want {
			t.Fatalf("got %q, want %q", out.String(), tc.want)
		}
	}
}

func TestParallelSourcesBeforeTest(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const source = "package p\nimport \"testing\"\nfunc TestClock(t *testing.T) {}\n"
	writeFiles(t, dir, map[string]string{"p_test.go": source})
	// The fake test step replaces the file after compilation and reports the
	// unmarked run. The check must retain the declaration used for that run.
	const script = `#!/bin/sh
case "$1" in
env) exit 0 ;;
list) printf '%s\n' "$PACKAGES" ;;
test)
  printf '%s\n' "$REPLACEMENT" >p_test.go
  printf '%s' "$EVENTS"
  ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	list, err := json.Marshal(map[string]any{"Dir": dir, "ImportPath": "p", "TestGoFiles": []string{"p_test.go"}})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	b := newBuilder(dir, &out, &out)
	b.setenv("PATH", dir)
	b.setenv("PACKAGES", string(list))
	b.setenv("REPLACEMENT", strings.Replace(source, "func TestClock", "//gavel:serial added by the test\nfunc TestClock", 1))
	b.setenv("EVENTS", ran("p", nil, "TestClock"))
	run, err := b.runTests(false, filepath.Join(dir, "cover"))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.parallelCheck(run); err == nil || !strings.Contains(out.String(), "p_test.go:3: TestClock does not call t.Parallel()") {
		t.Fatalf("check used a later declaration: %v\n%s", err, out.String())
	}
}

func TestParallelOverlay(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const plain = "package p\nimport \"testing\"\nfunc TestClock(t *testing.T) {}\n"
	const marked = "package p\nimport \"testing\"\n//gavel:serial holds the clock\nfunc TestClock(t *testing.T) {}\n"
	writeFiles(t, dir, map[string]string{
		"go.mod":                "module example.com/p\n\ngo 1.27\n",
		"clock_test.go":         marked,
		"removed_test.go":       "package p\nimport \"testing\"\nfunc TestGone(t *testing.T) {}\n",
		"testdata/plain":        plain,
		"testdata/marked":       marked,
		"testdata/virtual-base": "package p\n",
	})
	root, err := physical(dir)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]any{"Replace": map[string]string{
		"clock_test.go":   "testdata/plain",
		"removed_test.go": "",
		"virtual/p.go":    "testdata/virtual-base",
		filepath.Join(root, "virtual", "clock_test.go"): filepath.Join(dir, "testdata", "marked"),
	}})
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{
		"testdata/source map.json": string(data),
		"testdata/goenv":           "GOFLAGS=-overlay=unused.json '--overlay=testdata/source map.json'\n",
	})
	b := newBuilder(dir, io.Discard, io.Discard)
	b.setenv("GOWORK", "off")
	b.setenv("PWD", root)
	b.setenv("GOFLAGS", "")
	b.setenv("GOENV", filepath.Join(dir, "testdata", "goenv"))
	inputs, err := b.testInputs()
	if err != nil {
		t.Fatal(err)
	}
	base := inputs.sources[testID{"example.com/p", "TestClock"}]
	virtual := inputs.sources[testID{"example.com/p/virtual", "TestClock"}]
	if base == nil || base.marked || base.rel != "clock_test.go" || base.line != 3 ||
		virtual == nil || !virtual.marked || virtual.rel != "virtual/clock_test.go" || virtual.line != 4 ||
		inputs.sources[testID{"example.com/p", "TestGone"}] != nil {
		t.Fatalf("overlay declarations: base=%+v virtual=%+v sources=%v", base, virtual, inputs.sources)
	}
}

func TestParallelSourceErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	b := newBuilder(dir, io.Discard, io.Discard)
	b.setenv("PATH", dir)
	b.setenv("GOFLAGS", "")
	_, err := b.testInputs()
	if err == nil || !strings.Contains(err.Error(), "go list") {
		t.Fatalf("missing Go: %v", err)
	}
	// The fake Go prints the fixture listing from the build's environment.
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte("#!/bin/sh\ncase $1 in env) printf '%s' \"$GOFLAGS\" ;; list) printf '%s' \"$PACKAGES\" ;; esac\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	b.setenv("PACKAGES", "{")
	if _, err := b.testInputs(); err == nil || !strings.Contains(err.Error(), "reading go list output") {
		t.Fatalf("malformed listing: %v", err)
	}
	list, err := json.Marshal(map[string]any{"Dir": dir, "ImportPath": "p", "TestGoFiles": []string{"p_test.go"}})
	if err != nil {
		t.Fatal(err)
	}
	b.setenv("PACKAGES", string(list)+"\n"+`{"ImportPath":"q.test","Deps":["compile-q"]}`)
	inputs, err := b.testInputs()
	if !os.IsNotExist(err) || !slices.Contains(inputs.deps["q.test"], "compile-q") {
		t.Fatalf("missing test file: %v, compile actions: %v", err, inputs.deps)
	}
	writeFiles(t, dir, map[string]string{"p_test.go": "package p\nfunc {"})
	if _, err := b.testInputs(); err == nil || !strings.Contains(err.Error(), "p_test.go:2") {
		t.Fatalf("malformed declaration: %v", err)
	}
	b.setenv("GOFLAGS", "-overlay=missing.json")
	if _, err := b.testOverlay(); !os.IsNotExist(err) {
		t.Fatalf("missing overlay: %v", err)
	}
	writeFiles(t, dir, map[string]string{"bad.json": "{"})
	b.setenv("GOFLAGS", "-overlay=bad.json")
	if _, err := b.testOverlay(); err == nil || !strings.Contains(err.Error(), "reading Go overlay") {
		t.Fatalf("malformed overlay: %v", err)
	}
}
