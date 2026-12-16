package buildtest

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const pinnedStaticcheckInfo = "staticcheck: go1.27.0\n\tpath\thonnef.co/go/tools/cmd/staticcheck\n\tmod\thonnef.co/go/tools\tv0.8.2\th1:fake=\n\tbuild\t-buildmode=exe"

var sandboxCacheLines = regexp.MustCompile(`(?m)^==> Codex sandbox: command installs use this build's temporary folder\n    Go build cache: (.+)\n    staticcheck cache: (.+)\n`)

// TestGoBuildUnderSandboxMarkerInstallsIntoTemporaryFolder runs a full build
// under the Codex marker after an ordinary build installed staticcheck and the
// utilities: the Go cache persists across launches, and installs and the
// staticcheck cache stay in the build's temporary folder.
func TestGoBuildUnderSandboxMarkerInstallsIntoTemporaryFolder(t *testing.T) {
	t.Parallel()
	f := newGoBuildFixture(t)
	if out, err := f.build(t, nil); err != nil {
		t.Fatalf("ordinary build: %v:\n%s", err, out)
	}
	for utility := range fixtureUtilities {
		writeBuildFixture(t, filepath.Join(f.gopath, "bin", utility), []byte("old "+utility+"\n"), 0o755)
	}
	// A clean, tagged commit still installs only into the sandbox's own folder.
	f.release(t)
	bin := filepath.Join(f.gopath, "bin")
	before := f.installed(t, bin)
	if os.Geteuid() == 0 {
		t.Skip("root can write a locked cache folder")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	out, err := f.build(t, []string{
		sandboxMarker + "=seatbelt",
		"FAKE_STATICCHECK_INFO=" + pinnedStaticcheckInfo,
		"GOCACHE=" + filepath.Join(locked, "go"),
		"STATICCHECK_CACHE=" + filepath.Join(locked, "staticcheck"),
	})
	if err != nil {
		t.Fatalf("build under the marker: %v:\n%s", err, out)
	}
	match := sandboxCacheLines.FindStringSubmatch(out)
	if match == nil || strings.Index(out, match[0]) > strings.Index(out, "==> Check markdown") {
		t.Fatalf("the sandbox heading and cache lines do not open the build:\n%s", out)
	}
	private := "gavel-launch-" + strconv.Itoa(os.Getuid())
	if match[1] != filepath.Join(f.tmpRoot, private, "go-cache") || filepath.Dir(filepath.Dir(match[2])) != f.tmpRoot {
		t.Fatalf("wrong Go or staticcheck cache: %q %q", match[1], match[2])
	}
	seen := map[string]bool{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(mustRead(t, f.trace+".env"))), "\n") {
		row := strings.Split(line, "\t")
		seen[row[0]] = true
		if row[0] != "env" && (row[1] != match[1] || row[2] != match[2]) {
			t.Errorf("%s ran with caches %q %q", row[0], row[1], row[2])
		}
	}
	for _, command := range []string{"vet", "test", "build", "staticcheck"} {
		if !seen[command] {
			t.Errorf("environment trace omits %s", command)
		}
	}
	if strings.Contains(f.traceText(t), "install ") {
		t.Fatalf("build ran go install though staticcheck holds the pin:\n%s", f.traceText(t))
	}
	for utility := range fixtureUtilities {
		if want := "    not updated: " + filepath.Join(f.gopath, "bin", utility) + "\n"; strings.Count(out, want) != 1 {
			t.Errorf("build output does not hold %q once", want)
		}
	}
	if !strings.Contains(out, "    Codex sandbox: installed commands were not updated; run ./build.sh outside the sandbox to install.\n") || strings.Contains(out, "\n    installed: ") {
		t.Fatalf("build under the marker misreported its installs:\n%s", out)
	}
	if after := f.installed(t, bin); !maps.Equal(after, before) {
		t.Fatalf("build under the marker changed installed utilities: %v", after)
	}
	if entries, err := os.ReadDir(f.tmpRoot); err != nil || len(entries) != 1 || entries[0].Name() != private {
		t.Fatalf("expected only %s after the build, got %v, %v", private, entries, err)
	}
}
