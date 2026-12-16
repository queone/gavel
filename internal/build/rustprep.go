package build

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// rustPrepUsage is the Rust prep help, without the token line of the Bash
// prep_usage, since Rust prep runs no build.
const rustPrepUsage = `./build.sh prep [options] vX.Y.Z "release message"

Stages a release by updating the root Cargo package version and Cargo.lock,
inserting a CHANGELOG row, deleting completed AC files, and validating.

  -h, -?, --help                 show this help
  -v, --verbose                  stream complete phase command output
  --dry-run, -n                  print intended writes without modifying the working tree

Release message must be 80 bytes or fewer.
`

var (
	// The awk patterns of _cargo_version_info and _replace_cargo_version.
	workspaceTable = regexp.MustCompile(`^[[:space:]]*\[workspace\][[:space:]]*($|#)`)
	packageTable   = regexp.MustCompile(`^[[:space:]]*\[package\][[:space:]]*($|#)`)
	anyTable       = regexp.MustCompile(`^[[:space:]]*\[`)
	versionKey     = regexp.MustCompile(`^[[:space:]]*version[[:space:]]*=`)
	versionPrefix  = regexp.MustCompile(`^[[:space:]]*version[[:space:]]*=[[:space:]]*`)
	versionLiteral = regexp.MustCompile(`^"[0-9]+\.[0-9]+\.[0-9]+"[[:space:]]*(#.*)?$`)
	versionQuoted  = longest(`"[0-9]+\.[0-9]+\.[0-9]+"`)
	// The awk patterns of _cargo_path_values.
	tomlComment = regexp.MustCompile(`^[[:space:]]*#`)
	pathsKey    = regexp.MustCompile(`^[[:space:]]*paths[[:space:]]*=`)
	quoted      = longest(`"[^"]*"`)
	pathValue   = longest(`(^|[^A-Za-z0-9_-])path[[:space:]]*=[[:space:]]*"[^"]*"`)
	// The awk patterns of _child_override_recovery.
	crateTable = regexp.MustCompile(`^\[package\]`)
	tableStart = regexp.MustCompile(`^\[`)
)

// sedQuote is the Rust _quote: double quotes around text, with its
// backslashes and double quotes escaped and its final newlines dropped.
func sedQuote(text string) string {
	text = strings.TrimRight(text, "\n")
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}

// cargoVersion is _cargo_version_info: the literal version of the one root
// [package] in path. On a refusal it returns the Bash message and false; a
// file it cannot read prints its error and gives an empty message.
func (b *builder) cargoVersion(path string) (string, bool) {
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return "Cargo.toml is missing", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(b.stderr, err)
		return "", false
	}
	inPackage, workspace, invalid := false, false, false
	packages, versions, literal := 0, 0, ""
	for _, line := range lines(data) {
		if workspaceTable.MatchString(line) {
			workspace = true
		}
		if packageTable.MatchString(line) {
			inPackage = true
			packages++
			continue
		}
		if anyTable.MatchString(line) {
			inPackage = false
		}
		if inPackage && versionKey.MatchString(line) {
			versions++
			value := versionPrefix.ReplaceAllString(line, "")
			if versionLiteral.MatchString(value) {
				value = strings.TrimPrefix(value, `"`)
				literal, _, _ = strings.Cut(value, `"`)
			} else {
				invalid = true
			}
		}
	}
	switch {
	case workspace:
		return "Cargo workspaces are not supported; use a single root package", false
	case packages != 1:
		return "Cargo.toml must contain exactly one root [package] table", false
	case versions != 1:
		return "root [package] must contain exactly one version key", false
	case invalid || literal == "":
		return `root [package] version must be a literal "MAJOR.MINOR.PATCH" value`, false
	}
	return literal, true
}

// replaceCargoVersion is _replace_cargo_version: it sets the first version
// key of the root [package] to version and rewrites Cargo.toml in place, each
// line ending in a newline, as awk prints them. As in Bash, a failed final
// write prints its error and does not fail the step.
func (b *builder) replaceCargoVersion(version string) error {
	path := filepath.Join(b.dir, "Cargo.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(b.stderr, err)
		return b.fail("prep: update Cargo.toml version: failed")
	}
	var out strings.Builder
	inPackage, changed := false, false
	for _, line := range lines(data) {
		switch {
		case packageTable.MatchString(line):
			inPackage = true
		case anyTable.MatchString(line):
			inPackage = false
		case inPackage && !changed && versionKey.MatchString(line):
			// awk's match leaves the line whole after the new value when the
			// pattern is absent.
			loc := versionQuoted.FindStringIndex(line)
			if loc == nil {
				loc = []int{0, 0}
			}
			line = line[:loc[0]] + `"` + version + `"` + line[loc[1]:]
			changed = true
		}
		out.WriteString(line + "\n")
	}
	if !changed {
		return b.fail("prep: update Cargo.toml version: failed")
	}
	if err := os.WriteFile(path, []byte(out.String()), 0o666); err != nil {
		fmt.Fprintln(b.stderr, err)
	}
	return nil
}

// note writes a progress line of _prep_apply to w. errexit did not apply
// there, so a failed write prints its error, as printf did, and prep goes on.
func (b *builder) note(w io.Writer, text string) {
	if _, err := fmt.Fprint(w, text); err != nil {
		fmt.Fprintln(b.stderr, err)
	}
}

// requireCargo is _require_cargo.
func (b *builder) requireCargo() error {
	if _, err := lookPath("cargo", b.getenv("PATH")); err != nil {
		return b.fail("build: cargo is required; install the Rust toolchain from https://rustup.rs/ and retry")
	}
	return nil
}

// refreshLock is the prep phase that runs _refresh_cargo_lock: cargo check
// writes Cargo.lock in prep's Cargo target. Its output streams with -v;
// otherwise a log in the target holds it and replays it on failure.
func (b *builder) refreshLock(verbose bool, target string) error {
	const label = "refresh Cargo.lock"
	b.note(b.stdout, b.yel7("prep: "+label)+"\n")
	out, errOut := b.stdout, b.stderr
	var log *os.File
	code := 0
	if !verbose {
		var err error
		if log, err = os.Create(filepath.Join(target, "prep-phase-1.log")); err != nil {
			fmt.Fprintln(b.stderr, err)
			code = 1
		}
		out, errOut = log, log
	}
	if code == 0 {
		args := []string{"check", "--all-targets", "--all-features", "--target-dir", target}
		b.note(out, "    "+b.grn3("cargo "+strings.Join(args, " "))+"\n")
		cmd := b.command("cargo", args...)
		cmd.Stdout, cmd.Stderr = out, errOut
		if code = b.exitCode(cmd, b.run(cmd), false); code != 0 {
			fmt.Fprintln(errOut, b.red3(fmt.Sprintf("cargo check failed: exit status %d", code)))
		}
	}
	if log != nil {
		if code != 0 {
			_, _ = log.Seek(0, io.SeekStart)
			_, _ = io.Copy(b.stderr, log)
		}
		log.Close()
		_ = os.Remove(log.Name())
	}
	if code != 0 {
		return b.fail("prep: %s failed with exit status %d; resolve the reported error and retry", label, code)
	}
	// The last printf of _prep_phase set its status, so a failed write here
	// fails prep.
	if _, err := fmt.Fprintln(b.stdout, b.grn3("prep: "+label+": passed")); err != nil {
		fmt.Fprintln(b.stderr, err)
		return errFailed
	}
	return nil
}

// removeCargoDir removes prep's Cargo target, as _cleanup_cargo_target does.
// As in Bash, it tries once: a failure is not retried at exit.
func (b *builder) removeCargoDir() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.removeCargoDirLocked()
}

func (b *builder) removeCargoDirLocked() error {
	dir := b.cargoDir
	b.cargoDir = ""
	if dir == "" {
		return nil
	}
	return os.RemoveAll(dir)
}

// rustOverrideCandidates is the Rust _child_override_candidates: each path
// value in a Cargo.toml outside target and .git folders, relative to that
// manifest, then each in .cargo/config.toml and .cargo/config, relative to
// the root. As the Bash function's status was its last loop's, only an
// unreadable .cargo/config fails the check; another unreadable file prints
// its error.
func (b *builder) rustOverrideCandidates() ([]override, error) {
	var manifests []string
	_ = filepath.WalkDir(b.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path != b.dir && d.IsDir() && (d.Name() == "target" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		if d.Name() == "Cargo.toml" && d.Type().IsRegular() {
			rel, _ := filepath.Rel(b.dir, path)
			manifests = append(manifests, "./"+filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(manifests)
	var found []override
	add := func(kind, value string) {
		// read with IFS set to a tab trims tabs around the path.
		found = append(found, override{kind, strings.Trim(value, "\t")})
	}
	for _, file := range manifests {
		dir := strings.TrimSuffix(file, "/Cargo.toml")
		values, _ := b.cargoPathValues(file)
		for _, value := range values {
			if !strings.HasPrefix(value, "/") {
				value = dir + "/" + value
			}
			add(strings.TrimPrefix(file, "./")+" path dependency or [patch] entry", value)
		}
	}
	for _, file := range []string{".cargo/config.toml", ".cargo/config"} {
		if !b.regularFile(file) {
			continue
		}
		values, err := b.cargoPathValues(file)
		if err != nil && file == ".cargo/config" {
			return nil, err
		}
		for _, value := range values {
			if !strings.HasPrefix(value, "/") {
				value = "./" + value
			}
			add(file+" path override or [patch] entry", value)
		}
	}
	return found, nil
}

// cargoPathValues is _cargo_path_values: every quoted value of a path key,
// and every quoted string on a paths line, outside comment lines.
func (b *builder) cargoPathValues(rel string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(b.dir, rel))
	if err != nil {
		fmt.Fprintln(b.stderr, err)
		return nil, errFailed
	}
	var values []string
	for _, line := range lines(data) {
		if tomlComment.MatchString(line) {
			continue
		}
		if pathsKey.MatchString(line) {
			for rest := line; ; {
				loc := quoted.FindStringIndex(rest)
				if loc == nil {
					break
				}
				values = append(values, rest[loc[0]+1:loc[1]-1])
				rest = rest[loc[1]:]
			}
			continue
		}
		// As awk does, the next match starts at the rest of the line, where ^
		// matches again.
		for rest := line; ; {
			loc := pathValue.FindStringIndex(rest)
			if loc == nil {
				break
			}
			_, value, _ := strings.Cut(rest[loc[0]:loc[1]], `"`)
			values = append(values, strings.TrimSuffix(value, `"`))
			rest = rest[loc[1]:]
		}
	}
	return values, nil
}

// rustOverrideRecovery is the Rust _child_override_recovery: the pin update
// that replaces an override, named by the child's crate.
func rustOverrideRecovery(child string) string {
	crate := ""
	if data, err := os.ReadFile(filepath.Join(child, "Cargo.toml")); err == nil {
		inPackage := false
		for _, line := range lines(data) {
			if crateTable.MatchString(line) {
				inPackage = true
				continue
			}
			if tableStart.MatchString(line) {
				inPackage = false
			}
			// awk splits fields at blanks and tabs.
			fields := strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' })
			if inPackage && len(fields) > 0 && fields[0] == "name" {
				if len(fields) > 2 {
					crate = strings.NewReplacer(`"`, "", " ", "").Replace(fields[2])
				}
				break
			}
		}
	}
	if crate == "" {
		crate = "<crate>"
	}
	return "remove the override, then move the pin by setting the dependency tag to <tag> and running cargo update -p " + crate
}
