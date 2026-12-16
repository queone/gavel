package build

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// serialMark marks a top-level test that must run alone. Its reason names
// what the test changes.
const serialMark = "//gavel:serial"

// testRun records each top-level run and holds quiet output until Go reports
// the package result.
type testRun struct {
	out     io.Writer
	verbose bool
	partial []byte
	held    map[string]*bytes.Buffer
	order   []string // package order for output left by an interrupted run
	active  map[testID]*testResult
	ran     []*testResult
	failed  bool
	// Go identifies compiler output by build action, and test output by
	// package. One dependency build can serve several test binaries.
	buildOutput []testEvent
	showBuild   map[string]bool
	reports     bytes.Buffer // package results held while deciding which compiler output to print
	inputs      testInputs
	inputErr    error
}

type testID struct{ pkg, name string }

// testResult describes one invocation, including repeats of the same test.
type testResult struct {
	testID
	paused, skipped bool
}

type testEvent struct {
	Action, Package, Test, Output string
	ImportPath, FailedBuild       string
}

func newTestRun(out io.Writer, verbose bool) *testRun {
	return &testRun{out: out, verbose: verbose, held: map[string]*bytes.Buffer{}, active: map[testID]*testResult{}, showBuild: map[string]bool{}}
}

// Write takes the run's standard output, one event per line.
func (r *testRun) Write(p []byte) (int, error) {
	r.partial = append(r.partial, p...)
	for {
		i := bytes.IndexByte(r.partial, '\n')
		if i < 0 {
			return len(p), nil
		}
		r.line(r.partial[:i+1])
		r.partial = r.partial[i+1:]
	}
}

// flush handles an unterminated event, interrupted packages, and the overall
// FAIL line that go test omits in JSON mode.
func (r *testRun) flush() {
	if len(r.partial) > 0 {
		r.line(r.partial)
		r.partial = nil
	}
	// All package outcomes are now known. Filter once, in compiler event
	// order, so two failed packages sharing a dependency cannot reorder it.
	for _, e := range r.buildOutput {
		if r.showBuild[e.ImportPath] {
			io.WriteString(r.out, e.Output)
		}
	}
	r.reports.WriteTo(r.out)
	for _, pkg := range r.order {
		if buf := r.held[pkg]; buf != nil {
			r.out.Write(buf.Bytes())
			delete(r.held, pkg)
		}
	}
	if r.failed {
		fmt.Fprintln(r.out, "FAIL")
	}
}

func (r *testRun) line(line []byte) {
	var e testEvent
	if json.Unmarshal(line, &e) != nil || e.Action == "" {
		r.report(line)
		return
	}
	if strings.HasPrefix(e.Test, "Test") && !strings.Contains(e.Test, "/") {
		id := testID{e.Package, e.Test}
		if e.Action == "run" {
			res := &testResult{testID: id}
			r.active[id] = res
			r.ran = append(r.ran, res)
		} else if res := r.active[id]; res != nil {
			switch e.Action {
			case "pause":
				res.paused = true
			case "pass", "fail", "skip":
				res.skipped = e.Action == "skip"
				delete(r.active, id)
			}
		}
	}
	switch e.Action {
	case "build-output":
		if r.verbose {
			io.WriteString(r.out, e.Output)
		} else {
			r.buildOutput = append(r.buildOutput, e)
		}
	case "build-fail":
		r.showBuild[e.ImportPath] = true
		r.failed = true
	case "output":
		if r.verbose {
			io.WriteString(r.out, e.Output)
			return
		}
		buf := r.held[e.Package]
		if buf == nil {
			buf = new(bytes.Buffer)
			r.held[e.Package] = buf
			r.order = append(r.order, e.Package)
		}
		buf.WriteString(e.Output)
	case "pass", "skip", "fail":
		if e.Test != "" {
			return
		}
		if e.Action == "fail" {
			r.failed = true
			r.showBuild[""] = true // diagnostics without a package ID
			r.showBuild[e.FailedBuild] = true
			for _, id := range []string{e.Package, e.Package + ".test"} {
				r.showBuild[id] = true
				for _, dep := range r.inputs.deps[id] {
					r.showBuild[dep] = true
				}
			}
		}
		if buf := r.held[e.Package]; buf != nil {
			output := buf.Bytes()
			if e.Action != "fail" {
				// Go writes its result as the last line, even for a package
				// with no test files. One line can span several events.
				last := bytes.LastIndexByte(bytes.TrimSuffix(output, []byte{'\n'}), '\n') + 1
				output = output[last:]
			}
			r.report(output)
			delete(r.held, e.Package)
		}
	}
}

// report prints immediately unless an earlier compiler event is waiting for
// the outcomes of the packages that used it.
func (r *testRun) report(output []byte) {
	if len(r.buildOutput) == 0 {
		r.out.Write(output)
		return
	}
	r.reports.Write(output)
}

// testSource describes a declaration selected by the Go tool for this build.
type testSource struct {
	rel    string
	line   int
	marked bool
	reason string
	setenv bool // its body's text holds os.Setenv(
}

// testInputs records declarations before the test binary can change a source
// file. Go lists both the selected files and the build IDs for each binary.
type testInputs struct {
	sources map[testID]*testSource
	deps    map[string][]string
}

type listedTestPackage struct {
	Dir, ImportPath, ForTest  string
	TestGoFiles, XTestGoFiles []string
	Deps                      []string
}

func (b *builder) testInputs() (testInputs, error) {
	inputs := testInputs{sources: map[testID]*testSource{}, deps: map[string][]string{}}
	list, err := b.output("go", "list", "-json=Dir,ImportPath,ForTest,TestGoFiles,XTestGoFiles,Deps", "-test", "-e", "./...")
	if err != nil {
		return inputs, fmt.Errorf("go list: %w", err)
	}
	root, err := physical(b.dir)
	if err != nil {
		return inputs, err
	}
	replacements, sourceErr := b.testOverlay()
	dec := json.NewDecoder(strings.NewReader(list))
	for {
		var pkg listedTestPackage
		switch err := dec.Decode(&pkg); err {
		case io.EOF:
			return inputs, sourceErr
		case nil:
		default:
			return inputs, fmt.Errorf("reading go list output: %w", err)
		}
		if pkg.ForTest != "" {
			continue // the base package lists these source files already
		}
		inputs.deps[pkg.ImportPath] = pkg.Deps
		// Even after a declaration error, keep the build IDs so a failed
		// go test can show its compiler diagnostics.
		if sourceErr == nil && len(pkg.TestGoFiles)+len(pkg.XTestGoFiles) > 0 {
			sourceErr = pkg.readSources(b.dir, root, replacements, inputs.sources)
		}
	}
}

func (pkg *listedTestPackage) readSources(root, physicalRoot string, replacements map[string]string, sources map[testID]*testSource) error {
	relDir, err := filepath.Rel(root, pkg.Dir)
	if err != nil || !filepath.IsLocal(relDir) {
		// Go may have reached the working directory through its physical
		// path. An overlay can supply files even in a directory absent on disk.
		relDir, err = filepath.Rel(physicalRoot, pkg.Dir)
	}
	if err != nil {
		return err
	}
	for _, name := range slices.Concat(pkg.TestGoFiles, pkg.XTestGoFiles) {
		rel := filepath.Join(relDir, name)
		path := filepath.Join(pkg.Dir, name)
		if backing, ok := replacements[path]; ok {
			path = backing
		} else if backing, ok := replacements[rel]; ok {
			path = backing
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := readTestDecls(pkg.ImportPath, filepath.ToSlash(rel), data, sources); err != nil {
			return err
		}
	}
	return nil
}

// GOFLAGS accepts single or double quotes around a whole flag. Quoting does
// not expand escapes. go list has already validated these flags.
var goFlagWords = regexp.MustCompile(`'[^']*'|"[^"]*"|[^ \t\r\n]+`)

// testOverlay resolves the backing files that Go uses for selected paths.
// go env includes flags saved in GOENV, even when GOFLAGS is unset.
func (b *builder) testOverlay() (map[string]string, error) {
	flags, err := b.output("go", "env", "GOFLAGS")
	if err != nil {
		return nil, fmt.Errorf("go env GOFLAGS: %w", err)
	}
	if !strings.Contains(flags, "-overlay=") {
		return nil, nil
	}
	var file string
	for _, word := range goFlagWords.FindAllString(flags, -1) {
		if len(word) >= 2 && (word[0] == '\'' || word[0] == '"') && word[len(word)-1] == word[0] {
			word = word[1 : len(word)-1]
		}
		flag, value, _ := strings.Cut(word, "=")
		if flag == "-overlay" || flag == "--overlay" {
			file = value // like Go, use the last setting
		}
	}
	if file == "" {
		return nil, nil
	}
	if !filepath.IsAbs(file) {
		file = filepath.Join(b.dir, file)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var overlay struct{ Replace map[string]string }
	if err := json.Unmarshal(data, &overlay); err != nil {
		return nil, fmt.Errorf("reading Go overlay %s: %w", file, err)
	}
	paths := make(map[string]string, len(overlay.Replace))
	for from, to := range overlay.Replace {
		if to != "" && !filepath.IsAbs(to) {
			to = filepath.Join(b.dir, to)
		}
		paths[filepath.Clean(from)] = to
	}
	return paths, nil
}

func readTestDecls(pkg, rel string, data []byte, found map[testID]*testSource) error {
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, rel, data, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	pos := fs.File(file.Pos())
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !testDeclaration(fn) {
			continue
		}
		id := testID{pkg, fn.Name.Name}
		src := &testSource{rel: rel, line: pos.PositionFor(fn.Pos(), false).Line}
		if old := found[id]; old != nil {
			return fmt.Errorf("%s:%d and %s:%d both declare %s in %s; rename one of the tests",
				old.rel, old.line, rel, src.line, id.name, pkg)
		}
		found[id] = src
		if fn.Doc != nil {
			last := fn.Doc.List[len(fn.Doc.List)-1]
			rest, mark := strings.CutPrefix(last.Text, serialMark)
			if mark && pos.PositionFor(last.Pos(), false).Line == src.line-1 && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
				src.marked, src.reason = true, strings.TrimSpace(rest)
			}
		}
		if fn.Body != nil {
			body := data[pos.Offset(fn.Body.Pos()):pos.Offset(fn.Body.End())]
			for line := range bytes.SplitSeq(body, []byte{'\n'}) {
				if !bytes.HasPrefix(bytes.TrimSpace(line), []byte("//")) && bytes.Contains(line, []byte("os.Setenv(")) {
					src.setenv = true
					break
				}
			}
		}
	}
	return nil
}

// testDeclaration follows Go's test naming rule. TestMain(*testing.M) is
// the package entry point, while TestMain(*testing.T) is an ordinary test.
func testDeclaration(fn *ast.FuncDecl) bool {
	suffix, ok := strings.CutPrefix(fn.Name.Name, "Test")
	first, _ := utf8.DecodeRuneInString(suffix)
	if fn.Recv != nil || !ok || unicode.IsLower(first) {
		return false
	}
	if suffix != "Main" {
		return true
	}
	if len(fn.Type.Params.List) != 1 {
		return false
	}
	ptr, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch typ := ptr.X.(type) {
	case *ast.Ident:
		return typ.Name == "T"
	case *ast.SelectorExpr:
		return typ.Sel.Name == "T"
	}
	return false
}

// finding is one parallel-test problem at a place.
type finding struct {
	place string
	line  int
	text  string
}

// parallelFindings checks each top-level test the run reports against the
// scanned sources. It returns the counts of parallel and serial tests and
// each problem, sorted by place. Skipped tests, examples and fuzz tests pass.
func parallelFindings(ran []*testResult, sources map[testID]*testSource) (parallel, serial int, findings []finding) {
	add := func(res *testResult, src *testSource, text string) {
		f := finding{place: res.pkg, text: res.name + " " + text}
		if src != nil {
			f.place, f.line = src.rel, src.line
		}
		findings = append(findings, f)
	}
	for _, res := range ran {
		if res.skipped {
			continue
		}
		src := sources[res.testID]
		marked := src != nil && src.marked
		switch {
		case marked && src.reason == "":
			add(res, src, "has a "+serialMark+" line with no reason")
		case marked && res.paused:
			add(res, src, "is marked "+serialMark+" but calls t.Parallel()")
		case marked:
			serial++
		case !res.paused:
			add(res, src, "does not call t.Parallel()")
		case src != nil && src.setenv:
			add(res, src, "calls os.Setenv but runs in parallel (text check)")
		default:
			parallel++
		}
	}
	slices.SortFunc(findings, func(a, b finding) int {
		return cmp.Or(cmp.Compare(a.place, b.place), cmp.Compare(a.line, b.line), cmp.Compare(a.text, b.text))
	})
	return parallel, serial, findings
}

// parallelCheck checks how the run's top-level tests ran and prints its
// findings or its counts.
func (b *builder) parallelCheck(run *testRun) error {
	b.step("==> Check that tests run in parallel")
	if run.inputErr != nil {
		return fmt.Errorf("parallel-test check: %v", run.inputErr)
	}
	parallel, serial, findings := parallelFindings(run.ran, run.inputs.sources)
	if len(findings) > 0 {
		for _, f := range findings {
			place := f.place
			if f.line > 0 {
				place = fmt.Sprintf("%s:%d", f.place, f.line)
			}
			fmt.Fprintf(b.stdout, "    %s: %s\n", place, f.text)
		}
		return fmt.Errorf("parallel-test check found %d issue(s); call t.Parallel() in each test, or put %s <reason> right above it", len(findings), serialMark)
	}
	fmt.Fprintf(b.stdout, "    %d parallel tests, %d serial tests\n", parallel, serial)
	return nil
}

// runTests runs the module's tests with go test -json and prints what the
// plain run would print, or everything when verbose.
func (b *builder) runTests(verbose bool, cover string) (*testRun, error) {
	args := []string{"test", "-json", "-coverprofile=" + cover, "./..."}
	line := "go " + strings.Join(args, " ")
	fmt.Fprintf(b.stdout, "    %s\n", b.grn3(line))
	run := newTestRun(b.stdout, verbose)
	run.inputs, run.inputErr = b.testInputs()
	cmd := b.command("go", args...)
	cmd.Stdout, cmd.Stderr = run, b.stderr
	err := b.run(cmd)
	run.flush()
	if err != nil {
		if cmd.Err != nil {
			fmt.Fprintln(b.stderr, cmd.Err)
		}
		return nil, fmt.Errorf("%s failed: exit status %d", line, exitStatus(err))
	}
	return run, nil
}
