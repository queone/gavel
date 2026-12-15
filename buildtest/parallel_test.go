package buildtest

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// sequential names each top-level build test that does not call t.Parallel,
// with the reason.
var sequential = map[string]string{
	"TestVersionProbeDeadline": "its timing checks must not share the package with the parallel tests, " +
		"so it runs first and alone; its cases run in parallel with one another",
}

// allowedGetenv matches the variables a build test may read from the process:
// the opt-in switches for the smoke tests against real toolchains. PATH is
// not one of them: a test reads its PATH with getVar, so fake tools stay on it.
var allowedGetenv = regexp.MustCompile(`^GAVEL_[A-Z]+_SMOKE$`)

// parallelFindings lists each top-level test that does not start with
// t.Parallel and is not in sequential, and each use of the process
// environment that would break parallel tests.
func parallelFindings(fset *token.FileSet, files []*ast.File) []string {
	var findings []string
	report := func(node ast.Node, words ...string) {
		findings = append(findings, fset.Position(node.Pos()).String()+": "+strings.Join(words, " "))
	}
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			name := ""
			if ok {
				name = fn.Name.Name
				if param := testParam(fn); param != "" {
					_, listed := sequential[name]
					switch starts := startsParallel(fn, param); {
					case !starts && !listed:
						report(fn, name, "does not start with t.Parallel() and is not in the sequential list")
					case starts && listed:
						report(fn, name, "starts with t.Parallel() but is in the sequential list")
					}
				}
			}
			ast.Inspect(decl, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkg, _ := sel.X.(*ast.Ident)
				isOS := pkg != nil && pkg.Name == "os"
				switch {
				case sel.Sel.Name == "Setenv" && !isOS:
					report(call, "t.Setenv changes the process for every test; use setVar")
				case isOS && slices.Contains([]string{"Setenv", "Unsetenv", "LookupEnv"}, sel.Sel.Name) && name != "TestMain":
					report(call, "os."+sel.Sel.Name, "outside TestMain; use setVar or getVar")
				case isOS && sel.Sel.Name == "Environ" && name != "environWithout":
					report(call, "os.Environ outside environWithout misses the test's variables; use environWithout")
				case isOS && sel.Sel.Name == "Getenv":
					if lit, ok := call.Args[0].(*ast.BasicLit); !ok || !allowedGetenv.MatchString(unquote(lit.Value)) {
						report(call, "os.Getenv reads a variable a test may set; use getVar")
					}
				}
				return true
			})
		}
	}
	return findings
}

// testParam returns the *testing.T parameter's name of a top-level TestX
// function, or "" for anything else, TestMain included.
func testParam(fn *ast.FuncDecl) string {
	if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") || len(fn.Type.Params.List) != 1 || len(fn.Type.Params.List[0].Names) != 1 {
		return ""
	}
	star, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
	if !ok {
		return ""
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "T" {
		return ""
	}
	if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "testing" {
		return ""
	}
	return fn.Type.Params.List[0].Names[0].Name
}

func startsParallel(fn *ast.FuncDecl, param string) bool {
	if fn.Body == nil || len(fn.Body.List) == 0 {
		return false
	}
	stmt, ok := fn.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Parallel" {
		return false
	}
	recv, ok := sel.X.(*ast.Ident)
	return ok && recv.Name == param
}

func unquote(s string) string {
	if u, err := strconv.Unquote(s); err == nil {
		return u
	}
	return s
}

func parseSources(t *testing.T, sources map[string]string) (*token.FileSet, []*ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		file, err := parser.ParseFile(fset, name, sources[name], 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return fset, files
}

// TestBuildTestsRunInParallel keeps the build tests parallel, so the full
// build stays fast.
func TestBuildTestsRunInParallel(t *testing.T) {
	t.Parallel()
	names, err := filepath.Glob("*_test.go")
	if err != nil || len(names) == 0 {
		t.Fatal("no test files", err)
	}
	sources := map[string]string{}
	for _, name := range names {
		sources[name] = string(mustRead(t, name))
	}
	if findings := parallelFindings(parseSources(t, sources)); len(findings) != 0 {
		t.Fatalf("build tests that block parallel runs:\n%s", strings.Join(findings, "\n"))
	}
	for name, reason := range sequential {
		if strings.TrimSpace(reason) == "" {
			t.Errorf("%s is sequential without a reason", name)
		}
	}
}

func TestParallelGuardFindsEachDefect(t *testing.T) {
	t.Parallel()
	sample := `package buildtest

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) { os.Setenv("HOME", "x"); os.Unsetenv("ENV"); os.Exit(m.Run()) }

func TestFine(t *testing.T) {
	t.Parallel()
	_ = os.Getenv("GAVEL_RUST_SMOKE")
}

func environWithout(t *testing.T) []string { return os.Environ() }

func TestVersionProbeDeadline(t *testing.T) {}

func helper(t *testing.T) {}

func TestSerial(t *testing.T) {
	t.Run("x", func(t *testing.T) { t.Parallel() })
}

func TestLate(t *testing.T) {
	t.Helper()
	t.Parallel()
}

func TestEnv(t *testing.T) {
	t.Parallel()
	t.Setenv("TRACE", "x")
	_ = os.Getenv("TRACE")
	os.Setenv("A", "b")
	_, _ = os.LookupEnv("A")
	os.Unsetenv("A")
	name := "PATH"
	_ = os.Getenv(name) + os.Getenv("GAVEL_FOO") + os.Getenv("PATH")
	_ = os.Environ()
}
`
	findings := parallelFindings(parseSources(t, map[string]string{"sample_test.go": sample}))
	want := []string{
		"TestSerial does not start with t.Parallel()",
		"TestLate does not start with t.Parallel()",
		"t.Setenv changes the process",
		"os.Getenv reads a variable",
		"os.Setenv outside TestMain",
		"os.LookupEnv outside TestMain",
		"os.Unsetenv outside TestMain",
		"os.Getenv reads a variable",
		"os.Getenv reads a variable",
		"os.Getenv reads a variable",
		"os.Environ outside environWithout",
	}
	if len(findings) != len(want) {
		t.Fatalf("got %d findings, want %d:\n%s", len(findings), len(want), strings.Join(findings, "\n"))
	}
	for i, part := range want {
		if !strings.Contains(findings[i], part) {
			t.Errorf("finding %d: %q lacks %q", i, findings[i], part)
		}
	}
	listed := `package buildtest

import "testing"

func TestVersionProbeDeadline(t *testing.T) { t.Parallel() }
`
	if findings := parallelFindings(parseSources(t, map[string]string{"listed_test.go": listed})); len(findings) != 1 ||
		!strings.Contains(findings[0], "but is in the sequential list") {
		t.Fatalf("stale sequential entry not found: %q", findings)
	}
}

func TestTimeLimit(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		elapsed time.Duration
		count   int
		fail    bool
	}{
		{89 * time.Second, 1, false},
		{90 * time.Second, 1, false},
		{91*time.Second + 250*time.Millisecond, 1, true},
		{269 * time.Second, 3, false},
		{271 * time.Second, 3, true},
		{91 * time.Second, 0, true},
	} {
		err := timeLimit(tc.elapsed, tc.count)
		if (err != nil) != tc.fail {
			t.Fatalf("%s for %d run(s): %v", tc.elapsed, tc.count, err)
		}
		if err != nil && !strings.Contains(err.Error(), tc.elapsed.Round(time.Millisecond).String()) {
			t.Fatalf("failure does not name the measured time %s: %v", tc.elapsed, err)
		}
	}
	for _, tc := range []struct {
		count, cpu string
		want       int
	}{
		{"1", "", 1}, {"3", "", 3}, {"0", "", 1}, {"", "", 1}, {"1", "1,2,4", 3}, {"2", "4", 2}, {"1", "1,,2", 2},
	} {
		if got := runs(tc.count, tc.cpu); got != tc.want {
			t.Errorf("runs(%q, %q) = %d, want %d", tc.count, tc.cpu, got, tc.want)
		}
	}
	for _, name := range []string{"test.count", "test.cpu"} {
		if flag.Lookup(name) == nil {
			t.Errorf("runCount reads flag %s, which this test binary lacks", name)
		}
	}
}

// A Git helper finds a fake git a test puts on its PATH.
func TestCommandUsesTestPath(t *testing.T) {
	t.Parallel()
	setVar(t, "PATH", fakeBinDir(t, map[string]string{"git": "#!/bin/sh\necho fake git\n"})+":"+getVar(t, "PATH"))
	if out := string(gitFixtureOutput(t, t.TempDir(), "status")); out != "fake git\n" {
		t.Fatalf("helper ran another git: %q", out)
	}
	t.Run("hidden", func(t *testing.T) {
		setVar(t, "PATH", t.TempDir())
		if err := command(t, "git", "--version").Run(); err == nil {
			t.Fatal("a tool missing from the test's PATH ran")
		}
	})
}
