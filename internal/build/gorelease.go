package build

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// goValidatePrepared is the Go _release_validate_prepared: a strict tag and
// a valid message, no override into a declared child, no tag yet, every
// version target at the release version, and the release row.
func (r *release) goValidatePrepared() error {
	b := r.b
	version := strings.TrimPrefix(r.tag, "v")
	if !strictTag.MatchString(r.tag) {
		return b.fail("release: tag must use strict stable SemVer: %s", awkQuote(r.tag))
	}
	if !b.validMessage("release", r.message) || b.childOverrides("release") != nil {
		return errFailed
	}
	if _, code := b.gitOut(true, nil, "rev-parse", "-q", "--verify", "refs/tags/"+r.tag); code == 0 {
		return b.fail("release: tag %s already exists", r.tag)
	}
	targets, _, err := b.goVersionTargets("release")
	if err != nil {
		return err
	}
	for _, t := range targets {
		actual := ""
		if t.kind == "programVersion" {
			if actual, err = b.extractProgramVersion(t.path, ""); err != nil {
				return err
			}
		} else {
			actual = b.readmeUsageVersion(t.path, t.utility())
		}
		if actual != version {
			return b.fail("release: prepared %s in %s is %s; require %s", t.kind, t.path, awkQuote(actual), awkQuote(version))
		}
	}
	path := filepath.Join(b.dir, "CHANGELOG.md")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return b.fail("release: no canonical CHANGELOG.md target was found")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		// awk names the file it cannot read before the refusal.
		fmt.Fprintln(b.stderr, err)
	}
	if err != nil || !changelogShape(data) {
		return b.fail("release: %s does not use the canonical changelog heading and two-column table shape", path)
	}
	if !changelogReleaseRow(data, version, r.message) {
		return b.fail("release: %s must contain one exact release row immediately after Unreleased", path)
	}
	return nil
}

// goUtilities returns the utilities of _release_compile_validate_install:
// each cmd/<name> folder that holds main.go, in byte order.
func (b *builder) goUtilities() []string {
	entries, _ := os.ReadDir(filepath.Join(b.dir, "cmd"))
	var targets []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !isDir(filepath.Join(b.dir, "cmd", name)) {
			continue
		}
		if info, err := os.Stat(filepath.Join(b.dir, "cmd", name, "main.go")); err == nil && info.Mode().IsRegular() {
			targets = append(targets, name)
		}
	}
	slices.Sort(targets)
	return targets
}

// goSequence is _release_stack_sequence: the preview's release steps after
// the commit.
func (r *release) goSequence() {
	b := r.b
	if len(b.goUtilities()) == 0 {
		fmt.Fprintln(b.stdout, "- release the library from its tag; compile and install no utility")
		return
	}
	fmt.Fprintln(b.stdout, "- validate every utility declaration")
	fmt.Fprintln(b.stdout, "- compile each utility once from clean committed HEAD")
	fmt.Fprintln(b.stdout, "- validate version, help and provenance for every compiled utility")
	fmt.Fprintln(b.stdout, "- atomically install every validated utility")
}

// goAfterCommit is _release_stack_after_commit: it compiles, checks and
// installs every utility before the tag.
func (r *release) goAfterCommit() error {
	b := r.b
	if err := r.goCompileValidateInstall(); err != nil {
		fmt.Fprintln(b.stderr, "release: utility compilation, validation, or installation failed; no tag or push was attempted")
		fmt.Fprintln(b.stderr, "recovery: fix the reported problem and rerun the same release command")
		return err
	}
	return nil
}

// goCompileValidateInstall is _release_compile_validate_install: each
// utility compiles once from the clean commit, and every one passes its
// version, help and build-record checks before the first install.
func (r *release) goCompileValidateInstall() error {
	b := r.b
	version := strings.TrimPrefix(r.tag, "v")
	targets := b.goUtilities()
	if len(targets) == 0 {
		b.step("==> Release a library with no cmd/<target>/main.go from its tag alone")
		return nil
	}
	b.step("==> Validate release utility declarations")
	planned, _, err := b.goVersionTargets("release")
	if err != nil {
		return err
	}
	versions := make([]string, len(targets))
	for i, target := range targets {
		rel := "cmd/" + target + "/main.go"
		if versions[i], err = b.extractProgramVersion(filepath.Join(b.dir, rel), "release: "); err != nil {
			return err
		}
		bumped := slices.ContainsFunc(planned, func(t versionTarget) bool { return t.path == filepath.Join(b.dir, rel) })
		if bumped && versions[i] != version {
			return b.fail("release: prep-changed utility %s version %s does not match %s", target, versions[i], version)
		}
		fmt.Fprintf(b.stdout, "    %s: programVersion = %s\n", b.cya4("cmd/"+target), b.grn3(`"`+versions[i]+`"`))
	}
	revision, code := b.gitOut(true, nil, "rev-parse", "HEAD")
	if code != 0 {
		return b.fail("release: resolve committed HEAD failed")
	}
	if status, _ := b.gitOut(true, nil, "status", "--porcelain", "--untracked-files=all"); status != "" {
		return b.fail("release: require clean committed HEAD before compilation")
	}
	gopath, err := b.goEnv("GOPATH")
	if err != nil {
		return b.fail("release: resolve GOPATH failed")
	}
	binDir := gopath + "/bin"
	ext, err := b.goEnv("GOEXE")
	if err != nil {
		return b.fail("release: resolve GOEXE failed")
	}
	b.mu.Lock()
	owned := b.owned
	b.mu.Unlock()
	b.step("==> Compile release utilities")
	for _, target := range targets {
		compiled := filepath.Join(owned, target+ext)
		if err := b.streaming("go", "build", "-mod=readonly", "-buildvcs=true", "-o", compiled, "-ldflags", "-s -w", "./cmd/"+target); err != nil {
			fmt.Fprintln(b.stderr, err)
			return errFailed
		}
	}
	b.step("==> Validate compiled release utilities")
	module := goModule(b.dir, true)
	for i, target := range targets {
		compiled := filepath.Join(owned, target+ext)
		if err := b.validateVersion(compiled, target, versions[i]); err != nil {
			fmt.Fprintln(b.stderr, err)
			return errFailed
		}
		if module == "" {
			fmt.Fprintf(b.stderr, "utility %s: help probe needs the module line in go.mod\n", target)
			return errFailed
		}
		if err := b.validateHelp(compiled, target, versions[i], module, "cmd/"+target+"/README.md", true); err != nil {
			fmt.Fprintln(b.stderr, err)
			return errFailed
		}
		if err := b.provenance(compiled, revision, "compiled "+target); err != nil {
			return err
		}
	}
	fmt.Fprintf(b.stdout, "    verified: %s\n", b.cya4(utilityCount(len(targets))))
	if err := os.MkdirAll(binDir, 0o777); err != nil {
		return b.fail("release: create install directory failed: %s", binDir)
	}
	b.step("==> Install validated release utilities")
	for _, target := range targets {
		if err := b.install(filepath.Join(owned, target+ext), binDir+"/"+target+ext, target); err != nil {
			fmt.Fprintln(b.stderr, err)
			return errFailed
		}
	}
	fmt.Fprintf(b.stdout, "    installed: %s to %s\n", b.cya4(utilityCount(len(targets))), b.cya4(binDir))
	return nil
}

// provenance is _validate_binary_provenance: the binary's Go build record
// names the committed HEAD and a clean tree.
func (b *builder) provenance(binary, revision, label string) error {
	cmd := b.command("go", "version", "-m", binary)
	var out bytes.Buffer
	cmd.Stdout = &out
	if b.run(cmd) != nil {
		return b.fail("release: read %s Go build information failed", label)
	}
	switch {
	case !strings.Contains(out.String(), "vcs.revision="+revision):
		return b.fail("release: %s does not identify committed HEAD", label)
	case !strings.Contains(out.String(), "vcs.modified=false"):
		return b.fail("release: %s build information is dirty", label)
	}
	return nil
}

// replaceBlock opens a replace block in go.mod.
var replaceBlock = regexp.MustCompile(`^[[:space:]]*replace[[:space:]]*\(`)

// goOverrideCandidates is the Go _child_override_candidates: each go.mod
// replace whose target is a file-system path, then each go.work use. A
// go.mod it cannot read prints its error, as awk did; the check goes on.
func (b *builder) goOverrideCandidates() ([]override, error) {
	var found []override
	path := filepath.Join(b.dir, "go.mod")
	if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(b.stderr, err)
		}
		block := false
		for _, line := range lines(data) {
			switch {
			case commentLine.MatchString(line):
				continue
			case replaceBlock.MatchString(line):
				block = true
				continue
			case block && workEnd.MatchString(line):
				block = false
				continue
			}
			fields := strings.Fields(line)
			_, after, ok := strings.Cut(line, "=>")
			if !ok || !block && (len(fields) == 0 || fields[0] != "replace") {
				continue
			}
			target := strings.Fields(after)
			if len(target) == 0 {
				continue
			}
			if value := strings.ReplaceAll(target[0], `"`, ""); localPath.MatchString(value) {
				found = append(found, override{"go.mod replace", value})
			}
		}
	}
	if work := b.workspaceFile(); work != "" {
		for _, use := range workspaceUses(work) {
			found = append(found, override{"go.work use", use})
		}
	}
	return found, nil
}

// localPath is a replace target that names a folder: ., .., or a path that
// starts with ./, ../ or /.
var localPath = regexp.MustCompile(`^(\.\.?(/|$)|/)`)

// goOverrideRecovery is the Go _child_override_recovery for the child in dir.
func goOverrideRecovery(dir string) string {
	module := goModule(dir, false)
	if module == "" {
		module = "<module>"
	}
	return fmt.Sprintf("remove the override, then move the pin with go mod edit -dropreplace=%s when a replace exists and go get %s@<tag>", module, module)
}

// utilityCount is _utility_count_label.
func utilityCount(n int) string {
	if n == 1 {
		return "1 utility"
	}
	return fmt.Sprintf("%d utilities", n)
}
