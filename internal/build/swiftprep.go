package build

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

// longest compiles expr to match as awk does: leftmost, then longest.
func longest(expr string) *regexp.Regexp {
	re := regexp.MustCompile(expr)
	re.Longest()
	return re
}

var (
	// The awk patterns of _child_override_candidates.
	commentLine   = regexp.MustCompile(`^[[:space:]]*//`)
	pathOverride  = longest(`\.package\([^)]*path:[[:space:]]*"[^"]*"`)
	pathPrefix    = longest(`.*path:[[:space:]]*"`)
	identityLine  = regexp.MustCompile(`"identity"[[:space:]]*:`)
	editedLine    = regexp.MustCompile(`"name"[[:space:]]*:[[:space:]]*"edited"`)
	editPathLine  = regexp.MustCompile(`"path"[[:space:]]*:`)
	jsonKeyPrefix = regexp.MustCompile(`^[^:]*:[[:space:]]*"`)
	jsonValueEnd  = longest(`".*$`)
	// The awk patterns of _package_has_dependencies.
	dependencyList = regexp.MustCompile(`"dependencies"[[:space:]]*:[[:space:]]*\[`)
	listEnd        = regexp.MustCompile(`^[[:space:]]*\]`)
)

// overrideRecovery is the Swift _child_override_recovery.
const overrideRecovery = "remove the override, give the dependency a version in Package.swift, and run swift package resolve"

// childOverrides is _children_check_overrides: label, prep or release, stops
// when a dependency override resolves into a declared child: in Swift a
// .package(path:) or an edited package, in Rust a Cargo path. It prints each
// finding and returns errFailed.
func (b *builder) childOverrides(label string) error {
	if _, err := os.Stat(filepath.Join(b.dir, registry)); err != nil {
		return nil
	}
	entries, err := b.childEntries()
	if err != nil {
		fmt.Fprintln(b.stderr, err)
		return errFailed
	}
	// _children_dirs: each child folder, resolved as cd and pwd -P do.
	dirs := make([]string, len(entries))
	for i, entry := range entries {
		if dirs[i], err = enter(filepath.Join(b.dir, entry)); err != nil {
			fmt.Fprintf(b.stderr, "%s: child %s is missing; clone the child repository at %s, or remove its line from %s\n", label, entry, entry, registry)
			return errFailed
		}
	}
	if len(entries) == 0 {
		return nil
	}
	scan := b.overrideCandidates
	switch b.stack {
	case "rust":
		scan = b.rustOverrideCandidates
	case "go":
		scan = b.goOverrideCandidates
	}
	candidates, err := scan()
	if err != nil {
		return err
	}
	found := false
	for _, c := range candidates {
		target := c.path
		if !filepath.IsAbs(target) {
			target = filepath.Join(b.dir, target)
		}
		resolved, err := enter(target)
		if err != nil {
			continue
		}
		for i, entry := range entries {
			if strings.HasPrefix(resolved+"/", dirs[i]+"/") {
				recovery := overrideRecovery
				switch b.stack {
				case "rust":
					recovery = rustOverrideRecovery(dirs[i])
				case "go":
					recovery = goOverrideRecovery(dirs[i])
				}
				fmt.Fprintf(b.stderr, "%s: %s %s builds against declared child %s; %s\n", label, c.kind, c.path, entry, recovery)
				found = true
				break
			}
		}
	}
	if found {
		return errFailed
	}
	return nil
}

// override is one dependency override: its kind and its path, with ./ before
// a relative one.
type override struct{ kind, path string }

// overrideCandidates is _child_override_candidates: each .package(path:) in
// Package.swift outside a comment line, then each edited package in
// .build/workspace-state.json. A file it cannot read prints its error and
// fails the check.
func (b *builder) overrideCandidates() ([]override, error) {
	var found []override
	add := func(kind, value string) {
		// read with IFS set to a tab trims tabs around the path.
		value = strings.Trim(value, "\t")
		if !strings.HasPrefix(value, "/") {
			value = "./" + value
		}
		found = append(found, override{kind, value})
	}
	data, ok, err := b.overrideFile(filepath.Join(b.dir, "Package.swift"))
	if err != nil {
		return nil, err
	}
	if ok {
		var text strings.Builder
		for _, line := range lines(data) {
			if !commentLine.MatchString(line) {
				text.WriteString(" " + line)
			}
		}
		rest := text.String()
		for {
			loc := pathOverride.FindStringIndex(rest)
			if loc == nil {
				break
			}
			value := pathPrefix.ReplaceAllString(rest[loc[0]:loc[1]], "")
			add("Package.swift .package(path:)", strings.TrimSuffix(value, `"`))
			rest = rest[loc[1]:]
		}
	}
	data, ok, err = b.overrideFile(filepath.Join(b.dir, ".build/workspace-state.json"))
	if err != nil {
		return nil, err
	}
	if ok {
		identity, edited := "", false
		value := func(line string) string {
			return jsonValueEnd.ReplaceAllString(jsonKeyPrefix.ReplaceAllString(line, ""), "")
		}
		for _, line := range lines(data) {
			if identityLine.MatchString(line) {
				identity = value(line)
			}
			if editedLine.MatchString(line) {
				edited = true
				continue
			}
			if edited && editPathLine.MatchString(line) {
				add("edited package "+identity+" (undo: swift package unedit "+identity+")", value(line))
				edited = false
			}
		}
	}
	return found, nil
}

// overrideFile reads path for an override scan when it is a regular file,
// links followed. It skips a file that is absent, also when it goes before
// the read, or of another kind. Any other failure to find or read it prints
// the error and fails the check, in every stack.
func (b *builder) overrideFile(path string) ([]byte, bool, error) {
	info, err := os.Stat(path)
	var data []byte
	if err == nil {
		if !info.Mode().IsRegular() {
			return nil, false, nil
		}
		data, err = os.ReadFile(path)
	}
	switch {
	case err == nil:
		return data, true, nil
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		return nil, false, nil
	}
	fmt.Fprintln(b.stderr, err)
	return nil, false, errFailed
}

// swiftPrepChecks is the Swift part of _prep_apply before the writes: the
// Swift 6 check, the package check and _prep_validate_resolution.
func (b *builder) swiftPrepChecks() error {
	if err := b.requireSwift(); err != nil {
		return b.fail("%s", err)
	}
	if err := b.swiftPackageCheck([]string{"package", "dump-package"}); err != nil {
		return b.fail("%s", err)
	}
	if b.regularFile("Package.resolved") {
		cmd := b.command("swift", "package", "resolve", "--force-resolved-versions")
		if b.run(cmd) != nil {
			return b.fail("prep: Package.resolved is stale or ineligible; resolve and review dependencies before retrying")
		}
		return nil
	}
	// A failed dump must not read as a package without dependencies.
	dump, err := b.output("swift", "package", "dump-package")
	if err != nil {
		return b.fail("prep: read the package manifest failed; fix the reported SwiftPM error and retry")
	}
	if packageHasDependencies([]byte(dump)) {
		return b.fail("prep: Package.resolved is required for a leaf package with dependencies; run swift package resolve and review it")
	}
	return nil
}

// swiftPlan finds the executable products as the build does, and plans the
// version writes of a lone one. A package with more or none gets no
// utility write.
func (p *prep) swiftPlan() error {
	b := p.b
	products, err := b.swiftProducts([]string{"package", "describe", "--type", "json"})
	if err != nil {
		return b.fail("%s", err)
	}
	if len(products) != 1 {
		return nil
	}
	product := products[0]
	return p.utilityPlan(product.name, product.file, "programVersion", filepath.Join(product.target, "README.md"))
}

// packageHasDependencies is _package_has_dependencies: an identity inside the
// first dependencies list of a manifest dump.
func packageHasDependencies(dump []byte) bool {
	inside := false
	for _, line := range lines(dump) {
		switch {
		case dependencyList.MatchString(line):
			inside = true
		case inside && listEnd.MatchString(line):
			return false
		case inside && identityLine.MatchString(line):
			return true
		}
	}
	return false
}
