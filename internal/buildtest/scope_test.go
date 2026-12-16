package buildtest

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// scope lists every top-level Test function this package may hold: the
// launcher tests, the harness guards and one end-to-end build per stack.
// Every other build check is a unit test in internal/build.
var scope = []string{
	"TestBuildDetectsStack",
	"TestBuildStopsOnOldBash",
	"TestBuildTestsKeepTheEnvironment",
	"TestCommandUsesTestPath",
	"TestDocCheck",
	"TestDriftNotice",
	"TestDropLaunchCopy",
	"TestEnvGuardFindsEachDefect",
	"TestGavelBuildRefusals",
	"TestGoBuildOffline",
	"TestHelperClosure",
	"TestHelperClosureRejectsMutations",
	"TestLauncher",
	"TestMain",
	"TestOneLauncher",
	"TestRustBuild",
	"TestScope",
	"TestSeedLaunchCacheMode",
	"TestSwiftBuild",
	"TestTimeLimit",
}

// TestScope fails when this package gains a test outside its scope or loses
// one of the kept tests.
func TestScope(t *testing.T) {
	t.Parallel()
	scopeRan.Store(true)
	got, err := testNames(".")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, scope) {
		t.Errorf("tests in internal/buildtest:\n%s\nwant:\n%s\nput a new build check in internal/build as a unit test",
			strings.Join(got, "\n"), strings.Join(scope, "\n"))
	}
}

// testNames returns the sorted names of the top-level Test functions in the
// test files that go test builds in dir. A file the build excludes, as by a
// build constraint, is an error, so no kept test can hide in one.
func testNames(dir string) ([]string, error) {
	pkg, err := build.Default.ImportDir(dir, 0)
	if err != nil {
		return nil, err
	}
	if len(pkg.IgnoredGoFiles) > 0 || len(pkg.InvalidGoFiles) > 0 {
		return nil, fmt.Errorf("files go test does not build: %q", append(pkg.IgnoredGoFiles, pkg.InvalidGoFiles...))
	}
	var names []string
	for _, name := range append(pkg.TestGoFiles, pkg.XTestGoFiles...) {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") {
				names = append(names, fn.Name.Name)
			}
		}
	}
	slices.Sort(names)
	return names, nil
}
