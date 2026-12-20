package build

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// verboseHelp is the build help's line for -v, by stack.
var verboseHelp = map[string]string{
	"go":    "run go test in verbose mode",
	"rust":  "show verbose Cargo output",
	"swift": "show verbose SwiftPM output",
}

// rustBin is one declared Cargo binary. digest is the SHA-256 of the
// compiled file that the probes ran.
type rustBin struct {
	name, path, version string
	digest              [sha256.Size]byte
}

// fileDigest returns the SHA-256 of the file at path.
func fileDigest(path string) (digest [sha256.Size]byte, err error) {
	file, err := os.Open(path)
	if err != nil {
		return digest, err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return digest, err
	}
	return [sha256.Size]byte(hash.Sum(nil)), nil
}

// rustBuild builds a Rust repository: child repositories first, then the
// Cargo steps.
func (b *builder) rustBuild(verbose bool) error {
	if err := b.buildChildren(); err != nil {
		return err
	}
	// Codex marks its macOS sandbox with CODEX_SANDBOX=seatbelt, which blocks
	// writes to the Cargo install root.
	sandboxed := b.getenv("CODEX_SANDBOX") == "seatbelt"
	if _, err := lookPath("cargo", b.getenv("PATH")); err != nil {
		return errors.New("build: cargo is required; install the Rust toolchain from https://rustup.rs/ and retry")
	}
	root, err := physical(b.dir)
	if err != nil {
		return errors.New("build: resolve repository root: failed; check directory access")
	}
	target, err := b.cargoTarget(root, &b.owned)
	if err != nil {
		return err
	}
	return b.rustPhases(verbose, root, target, sandboxed)
}

// within reports whether path is root or lies below it.
func within(path, root string) bool { return strings.HasPrefix(path+"/", root+"/") }

// isDir reports whether path is a folder, following links.
func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// cargoTarget makes a Cargo target folder outside the repository, records
// it in owned, which a signal removes, and points CARGO_TARGET_DIR at it. The
// build records it as its own folder, and prep as its Cargo target.
func (b *builder) cargoTarget(root string, owned *string) (string, error) {
	tmp := b.getenv("TMPDIR")
	if tmp == "" {
		tmp = "/tmp"
	}
	parent := ""
	for _, candidate := range []string{tmp, "/tmp"} {
		if resolved, err := physical(candidate); err == nil && isDir(resolved) && writable(resolved) && !within(resolved, root) {
			parent = resolved
			break
		}
	}
	if parent == "" {
		return "", errors.New("build: create Cargo target: no safe temporary directory; set TMPDIR to a writable path outside the repository")
	}
	// The lock keeps a signal from landing between creating the folder and
	// recording it.
	b.mu.Lock()
	dir, err := os.MkdirTemp(parent, "gavel-rust-target.")
	*owned = dir
	b.mu.Unlock()
	if err != nil {
		return "", errors.New("build: create Cargo target: mktemp failed; set TMPDIR to a writable path outside the repository")
	}
	b.setenv("CARGO_TARGET_DIR", dir)
	return dir, nil
}

// rustPhases runs the Markdown checks and the Cargo steps, then installs each
// validated utility.
func (b *builder) rustPhases(verbose bool, root, target string, sandboxed bool) error {
	bins, err := b.loadBinTargets()
	if err != nil {
		return err
	}
	if err := b.utilityDeclarations(bins); err != nil {
		return err
	}
	if sandboxed {
		fmt.Fprintf(b.stdout, "\n%s\n\n", b.yel7("==> Codex sandbox: command installs use this build's temporary folder"))
	}
	if err := b.markdownChecks(); err != nil {
		return err
	}
	fmt.Fprintln(b.stdout)
	fmt.Fprintf(b.stdout, "%s\n", b.yel7("==> Check Rust formatting"))
	if err := b.cargo("cargo fmt --check", "rustfmt", "fmt", "--check"); err != nil {
		return err
	}
	// The install folder is chosen after the format check. The release commit
	// is checked again just before install.
	release := ""
	if !sandboxed {
		release = b.releaseHead(b.dir)
	}
	verboseArg := func(args ...string) []string {
		if verbose {
			return slices.Insert(args, 1, "--verbose")
		}
		return args
	}
	b.step("==> Run Clippy")
	if err := b.cargo("cargo clippy", "clippy", verboseArg("clippy", "--all-targets", "--all-features", "--target-dir", target, "--", "-D", "warnings")...); err != nil {
		return err
	}
	b.step("==> Run tests")
	if err := b.cargo("cargo test", "", verboseArg("test", "--all-targets", "--all-features", "--target-dir", target)...); err != nil {
		return err
	}
	b.step("==> Build release artifacts")
	// A utility is installed with every feature, so the release build compiles
	// it that way: the probes then run the binary that cargo install copies.
	buildArgs := []string{"build", "--release"}
	if len(bins) > 0 {
		buildArgs = append(buildArgs, "--all-features")
	}
	if err := b.cargo("cargo build --release", "", verboseArg(append(buildArgs, "--target-dir", target)...)...); err != nil {
		return err
	}
	if len(bins) == 0 {
		b.sandboxClosing(sandboxed)
		return nil
	}
	b.step("==> Validate compiled utility versions")
	url, err := b.cargoRepository(root)
	if err != nil {
		return err
	}
	for i := range bins {
		if err := b.readVersion(&bins[i]); err != nil {
			return err
		}
		bin := bins[i]
		compiled := filepath.Join(target, "release", bin.name)
		missing := fmt.Errorf("build: validate utility output: %s: compiled binary %s is missing or not executable; restore the Cargo target and retry", bin.name, compiled)
		if info, err := os.Stat(compiled); err != nil || !info.Mode().IsRegular() || !searchable(compiled) {
			return missing
		}
		// Recorded before the probes, so a file that changes later differs.
		if bins[i].digest, err = fileDigest(compiled); err != nil {
			return missing
		}
		if err := b.validateVersion(compiled, bin.name, bin.version); err != nil {
			return err
		}
		fmt.Fprintf(b.stdout, "    %s: %s\n", b.cya4(bin.name), b.grn3("--version = v"+bin.version))
		if url == "" {
			return fmt.Errorf("utility %s: help probe needs repository in the [package] table of Cargo.toml; add the utility's URL", bin.name)
		}
		if err := b.validateHelp(compiled, bin.name, bin.version, url, "src/bin/"+bin.name+"/README.md", false); err != nil {
			return err
		}
	}
	return b.rustInstall(bins, verbose, root, target, release, sandboxed)
}

// rustInstall installs each utility with cargo install: into Cargo's root from
// a release commit, into the repository's private folder from any other
// build, and into a throwaway folder in the Codex sandbox.
func (b *builder) rustInstall(bins []rustBin, verbose bool, root, target, release string, sandboxed bool) error {
	cargoRoot, err := b.cargoInstallRoot(root, sandboxed)
	if err != nil {
		return err
	}
	dest, shown := cargoRoot, cargoRoot
	var offline []string
	switch {
	case sandboxed:
		// The sandbox blocks the network, which cargo install uses to check
		// for yanked crates.
		dest, offline = filepath.Join(target, "gavel-sandbox-install"), []string{"--offline"}
	case release == "" || b.releaseHead(b.dir) != release:
		release = ""
		if dest, err = b.privateFolder(); err != nil {
			return err
		}
		shown = dest
	}
	for i := range bins {
		if err := b.readVersion(&bins[i]); err != nil {
			return err
		}
		bin := bins[i]
		output := filepath.Join(shown, "bin", bin.name)
		state := "Installing"
		if _, err := os.Stat(output); err == nil {
			state = "Replacing"
		}
		fmt.Fprintf(b.stdout, "\n%s %s\n", b.yel7("==> Building and installing"), b.grn3(bin.name))
		args := []string{"install"}
		if verbose {
			args = append(args, "--verbose")
		}
		args = append(args, "--path", ".", "--bin", bin.name, "--all-features", "--locked")
		args = append(append(args, offline...), "--root", dest, "--target-dir", target)
		if verbose {
			if err := b.cargo("cargo install "+bin.name, "", args...); err != nil {
				return err
			}
		} else {
			fmt.Fprintf(b.stdout, "    %s\n", b.grn3("cargo "+strings.Join(args, " ")))
			out, err := b.combined("cargo", args...)
			if err != nil {
				fmt.Fprint(b.stderr, out)
				return fmt.Errorf("build: install utility: %s: cargo install failed with exit status %d; resolve the reported Cargo error and retry", bin.name, exitStatus(err))
			}
		}
		// cargo install copies the binary in the build's own target. With the
		// release build's features and inputs it compiles nothing, so that
		// binary is the probed one; a different file was never checked.
		compiled := filepath.Join(target, "release", bin.name)
		digest, err := fileDigest(compiled)
		if err != nil {
			return fmt.Errorf("build: install utility: %s: cannot read %s to compare it with the checked binary; rerun ./build.sh", bin.name, compiled)
		}
		if digest != bin.digest {
			return fmt.Errorf("build: install utility: %s: the binary changed after the checks, and is installed at %s; rerun ./build.sh",
				bin.name, filepath.Join(dest, "bin", bin.name))
		}
		// The project's check gets the same file, from this run's own folder.
		if err := b.keepForCheck(compiled, bin.name); err != nil {
			return err
		}
		if sandboxed {
			fmt.Fprintf(b.stdout, "    not updated: %s\n", b.cya4(output))
		} else {
			fmt.Fprintf(b.stdout, "    %s %s %s\n", b.yel5(state), b.cya4(output), b.grn3("v"+bin.version))
		}
	}
	b.sandboxClosing(sandboxed)
	if !sandboxed && release == "" {
		fmt.Fprintf(b.stdout, "    Not built from one clean, tagged commit, so the utilities in %s stay as they were.\n", b.cya4(filepath.Join(cargoRoot, "bin")))
	}
	return nil
}

// sandboxClosing prints the sandbox's closing line.
func (b *builder) sandboxClosing(sandboxed bool) {
	if sandboxed {
		fmt.Fprintf(b.stdout, "    %s\n", "Codex sandbox: installed commands were not updated; run ./build.sh outside the sandbox to install.")
	}
}

// cargo runs one Cargo step with its output on the build's. A failure names
// the step, and for rustfmt or Clippy how to install the component.
func (b *builder) cargo(step, component string, args ...string) error {
	fmt.Fprintf(b.stdout, "    %s\n", b.grn3("cargo "+strings.Join(args, " ")))
	cmd := b.command("cargo", args...)
	cmd.Stdout, cmd.Stderr = b.stdout, b.stderr
	err := b.run(cmd)
	if err == nil {
		return nil
	}
	if cmd.Err != nil {
		fmt.Fprintln(b.stderr, cmd.Err)
	}
	switch component {
	case "rustfmt":
		return fmt.Errorf("%s failed; if rustfmt is unavailable, run: rustup component add rustfmt", step)
	case "clippy":
		return fmt.Errorf("%s failed; if Clippy is unavailable, run: rustup component add clippy", step)
	}
	return fmt.Errorf("%s failed: exit status %d", step, exitStatus(err))
}

// cargoInstallRoot returns Cargo's resolved install root, CARGO_HOME or
// HOME/.cargo, outside the repository. In the sandbox it creates nothing.
func (b *builder) cargoInstallRoot(root string, sandboxed bool) (string, error) {
	install := b.getenv("CARGO_HOME")
	if install == "" {
		home := b.getenv("HOME")
		if home == "" {
			return "", errors.New("build: resolve Cargo install root: set CARGO_HOME or HOME to an external writable directory")
		}
		install = home + "/.cargo"
	}
	if !filepath.IsAbs(install) {
		install = filepath.Join(root, install)
	}
	inside := errors.New("build: Cargo install root resolves inside the repository; set CARGO_HOME outside the repository")
	if within(install, root) {
		return "", inside
	}
	parent, leaf := filepath.Dir(install), filepath.Base(install)
	if sandboxed {
		for !isDir(parent) {
			leaf = filepath.Base(parent) + "/" + leaf
			parent = filepath.Dir(parent)
		}
	} else if err := os.MkdirAll(parent, 0o777); err != nil {
		return "", errors.New("build: create Cargo install parent: failed; check CARGO_HOME or HOME permissions")
	}
	unresolved := errors.New("build: resolve Cargo install root: failed; check CARGO_HOME or HOME")
	resolved, err := physical(parent)
	if err != nil {
		return "", unresolved
	}
	install = filepath.Join(resolved, leaf)
	if _, err := os.Stat(install); err == nil {
		if install, err = physical(install); err != nil {
			return "", unresolved
		}
	}
	if within(install, root) {
		return "", inside
	}
	return install, nil
}

// cargoRepository asks Cargo for the repository value of the package whose
// manifest is in root, so every form Cargo reads works, an inherited value
// included. It returns the value without its scheme or a trailing slash, or
// "" when the package has none.
func (b *builder) cargoRepository(root string) (string, error) {
	args := []string{"metadata", "--format-version", "1", "--no-deps", "--offline"}
	fmt.Fprintf(b.stdout, "    %s\n", b.grn3("cargo "+strings.Join(args, " ")))
	cmd := b.command("cargo", args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, b.stderr
	if err := b.run(cmd); err != nil {
		if cmd.Err != nil {
			fmt.Fprintln(b.stderr, cmd.Err)
		}
		return "", fmt.Errorf("build: read Cargo metadata: cargo metadata failed with exit status %d; resolve the reported Cargo error and retry", exitStatus(err))
	}
	var meta struct {
		Packages []struct {
			ManifestPath string  `json:"manifest_path"`
			Repository   *string `json:"repository"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(out.Bytes(), &meta); err != nil {
		return "", errors.New("build: read Cargo metadata: cargo metadata printed invalid JSON; check the Rust toolchain")
	}
	for _, pkg := range meta.Packages {
		if dir, err := physical(filepath.Dir(pkg.ManifestPath)); err != nil || dir != root || pkg.Repository == nil {
			continue
		}
		url := *pkg.Repository
		if _, rest, ok := strings.Cut(url, "://"); ok {
			url = rest
		}
		return strings.TrimRight(url, "/"), nil
	}
	return "", nil
}

var (
	tableHeader   = regexp.MustCompile(`^[[:space:]]*\[`)
	packageHeader = regexp.MustCompile(`^[[:space:]]*\[package\]`)
)

// The manifest shapes that loadBinTargets reads, line by line.
var (
	autobinsOff  = regexp.MustCompile(`^[[:space:]]*autobins[[:space:]]*=[[:space:]]*false[[:space:]]*(#.*)?$`)
	autolibOff   = regexp.MustCompile(`^[[:space:]]*autolib[[:space:]]*=[[:space:]]*false[[:space:]]*(#.*)?$`)
	binHeader    = regexp.MustCompile(`^[[:space:]]*\[\[bin\]\][[:space:]]*(#.*)?$`)
	libHeader    = regexp.MustCompile(`^[[:space:]]*\[lib\][[:space:]]*(#.*)?$`)
	binLike      = regexp.MustCompile(`^[[:space:]]*\[\[?bin(\]|\.|[[:space:]])`)
	nameKey      = regexp.MustCompile(`^[[:space:]]*name[[:space:]]*=`)
	pathKey      = regexp.MustCompile(`^[[:space:]]*path[[:space:]]*=`)
	quotedKey    = regexp.MustCompile(`^[[:space:]]*["']|^[[:space:]]*(name|path)[.]`)
	literalTail  = regexp.MustCompile(`"[[:space:]]*(#.*)?$`)
	safeName     = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
	reservedName = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
)

// binKey reads one literal key of an explicit [[bin]] table: name or path.
// It returns the value, or a manifest error.
func binKey(line, key string) (string, string) {
	prefix := regexp.MustCompile(`^[[:space:]]*` + key + `[[:space:]]*=[[:space:]]*"`)
	loc := prefix.FindStringIndex(line)
	if loc == nil || !literalTail.MatchString(line[loc[1]:]) {
		return "", "an explicit [[bin]] " + key + " must be an unescaped double-quoted literal"
	}
	value := line[loc[1]:]
	value = value[:literalTail.FindStringIndex(value)[0]]
	if strings.ContainsAny(value, `"\`) {
		return "", "an explicit [[bin]] " + key + " must not contain escapes"
	}
	return value, ""
}

// rustQuote quotes text with a backslash before each backslash and double quote.
func rustQuote(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}

// loadBinTargets reads the explicit [[bin]] tables of the root Cargo.toml and
// returns them sorted by name. It refuses an unsupported manifest shape, an
// unsafe or duplicate name or path, a binary without its integration test,
// an undeclared implicit binary, and a package with no target.
func (b *builder) loadBinTargets() ([]rustBin, error) {
	fail := func(detail string) error { return errors.New("build: inspect Cargo targets: " + detail) }
	data, err := os.ReadFile(filepath.Join(b.dir, "Cargo.toml"))
	if err != nil {
		return nil, fail("Cargo.toml is missing; restore the root manifest and retry")
	}
	type record struct{ kind, name, path string }
	var records []record
	firstError := ""
	report := func(message string) {
		if firstError == "" {
			firstError = message
		}
	}
	inPackage, inBin := false, false
	name, path := "", ""
	haveName, havePath := false, false
	flush := func() {
		if !inBin {
			return
		}
		if name == "" {
			report("an explicit [[bin]] table is missing a literal name")
		}
		if path == "" {
			report("an explicit [[bin]] table is missing a literal path")
		}
		if name != "" && path != "" {
			records = append(records, record{"BIN", name, path})
		}
		name, path, haveName, havePath, inBin = "", "", false, false, false
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(nil, len(data)+1)
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if tableHeader.MatchString(line) {
			inPackage = packageHeader.MatchString(line)
		}
		if inPackage && autobinsOff.MatchString(line) {
			records = append(records, record{kind: "NO_BINS"})
		}
		if inPackage && autolibOff.MatchString(line) {
			records = append(records, record{kind: "NO_LIB"})
		}
		switch {
		case binHeader.MatchString(line):
			flush()
			inBin = true
			continue
		case libHeader.MatchString(line):
			flush()
			records = append(records, record{kind: "LIB"})
			continue
		case binLike.MatchString(line):
			flush()
			report("unsupported bin-like table header")
			continue
		case tableHeader.MatchString(line):
			flush()
			continue
		case !inBin:
			continue
		}
		key := ""
		switch {
		case nameKey.MatchString(line):
			key = "name"
		case pathKey.MatchString(line):
			key = "path"
		}
		if key != "" {
			have := &haveName
			if key == "path" {
				have = &havePath
			}
			if *have {
				report("an explicit [[bin]] table repeats " + key)
				continue
			}
			*have = true
			value, problem := binKey(line, key)
			switch {
			case problem != "":
				report(problem)
			case key == "name":
				name = value
			default:
				path = value
			}
			continue
		}
		if quotedKey.MatchString(line) {
			report("quoted or dotted keys are unsupported in explicit [[bin]] tables")
		}
	}
	flush()
	if firstError != "" {
		return nil, fail(firstError + "; use the documented literal manifest shape and retry")
	}

	autoBins, autoLib, hasLib := true, true, false
	var bins []rustBin
	names, paths := map[string]bool{}, map[string]bool{}
	for _, r := range records {
		switch r.kind {
		case "NO_BINS":
			autoBins = false
			continue
		case "NO_LIB":
			autoLib = false
			continue
		case "LIB":
			hasLib = true
			continue
		}
		switch {
		case !safeName.MatchString(r.name):
			return nil, fail("unsafe binary name " + rustQuote(r.name) + "; use ASCII letters, digits, underscore, dot, or hyphen")
		case reservedName.MatchString(r.name):
			return nil, fail("binary name " + rustQuote(r.name) + " is reserved for release dispatch; rename it and retry")
		case names[r.name]:
			return nil, fail("duplicate binary name " + rustQuote(r.name) + "; use unique names")
		case paths[r.path]:
			return nil, fail("duplicate binary path " + rustQuote(r.path) + "; use unique paths")
		case unsafeBinPath(r.path):
			return nil, fail("unsafe binary path " + rustQuote(r.path) + "; use a normalized repository-relative path")
		case b.pathHasLink(r.path):
			return nil, fail("binary path " + rustQuote(r.path) + " traverses a symlink; use a repository file path")
		case !b.regularFile(r.path):
			return nil, fail("binary path " + rustQuote(r.path) + " is not a regular file; restore it and retry")
		case !b.regularFile("tests/" + r.name + "_cli.rs"):
			return nil, fail("binary " + rustQuote(r.name) + " is missing " + rustQuote("tests/"+r.name+"_cli.rs") + "; add its integration test and retry")
		}
		names[r.name], paths[r.path] = true, true
		bins = append(bins, rustBin{name: r.name, path: r.path})
	}
	if autoBins {
		// Read src/bin itself: the checkout path may hold glob characters. Like
		// the shell's globs, this skips names that start with a dot.
		candidates := []string{"src/main.rs"}
		entries, _ := os.ReadDir(filepath.Join(b.dir, "src", "bin"))
		var files, folders []string
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			if strings.HasSuffix(entry.Name(), ".rs") {
				files = append(files, "src/bin/"+entry.Name())
			}
			folders = append(folders, "src/bin/"+entry.Name()+"/main.rs")
		}
		candidates = append(append(candidates, files...), folders...)
		for _, candidate := range candidates {
			if b.regularFile(candidate) && !paths[candidate] {
				return nil, fail("implicit binary " + candidate + "; declare it with an explicit [[bin]] name and path")
			}
		}
	}
	if autoLib && b.regularFile("src/lib.rs") {
		hasLib = true
	}
	if len(bins) == 0 && !hasLib {
		return nil, fail("no library or explicit [[bin]] targets; declare a target and retry")
	}
	slices.SortFunc(bins, func(x, y rustBin) int { return strings.Compare(x.name, y.name) })
	return bins, nil
}

// unsafeBinPath reports whether a declared path is absolute, empty, or not
// normalized.
func unsafeBinPath(path string) bool {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "//") {
		return true
	}
	return slices.ContainsFunc(strings.Split(path, "/"), func(part string) bool { return part == "." || part == ".." })
}

// pathHasLink reports whether any component of rel is a symbolic link.
func (b *builder) pathHasLink(rel string) bool {
	current := b.dir
	for part := range strings.SplitSeq(rel, "/") {
		current = filepath.Join(current, part)
		if info, err := os.Lstat(current); err == nil && info.Mode()&fs.ModeSymlink != 0 {
			return true
		}
	}
	return false
}

// regularFile reports whether rel is a regular file, following links.
func (b *builder) regularFile(rel string) bool {
	info, err := os.Stat(filepath.Join(b.dir, rel))
	return err == nil && info.Mode().IsRegular()
}

var (
	versionMention = regexp.MustCompile(`PROGRAM_VERSION`)
	versionDecl    = regexp.MustCompile(`^[[:space:]]*(pub([[:space:]]*\([^)]*\))?[[:space:]]+)?const[[:space:]]+PROGRAM_VERSION[[:space:]]*:[[:space:]]*&str[[:space:]]*=[[:space:]]*"([^"]*)"[[:space:]]*;`)
	versionAny     = regexp.MustCompile(`const[[:space:]]+PROGRAM_VERSION[[:space:]]*:[[:space:]]*&str[[:space:]]*=`)
)

// readVersion sets bin.version from the one PROGRAM_VERSION declaration in
// its source. The build reads it again before the probe and the install, so
// an edit during the Cargo steps is checked against the binary.
func (b *builder) readVersion(bin *rustBin) error {
	data, _ := os.ReadFile(filepath.Join(b.dir, bin.path))
	mentions, declarations, value := 0, 0, ""
	for line := range strings.SplitSeq(strings.TrimSuffix(string(data), "\n"), "\n") {
		if versionMention.MatchString(line) {
			mentions++
		}
		if m := versionDecl.FindStringSubmatch(line); m != nil {
			declarations++
			value = m[3]
		}
	}
	reason := ""
	switch {
	case mentions == 0:
		reason = "missing"
	case declarations == 0:
		reason = "malformed"
	case declarations > 1:
		reason = "duplicate"
	case !stableSemver(value):
		reason = "malformed"
	}
	if reason != "" {
		return fmt.Errorf("build: validate utility declaration: %s: %s PROGRAM_VERSION declaration in %s; require exactly one literal PROGRAM_VERSION: &str strict stable MAJOR.MINOR.PATCH value",
			bin.name, reason, bin.path)
	}
	bin.version = value
	return nil
}

// utilityDeclarations reads each binary's one PROGRAM_VERSION declaration,
// and refuses a declaration outside every declared binary path.
func (b *builder) utilityDeclarations(bins []rustBin) error {
	b.step("==> Validate utility version declarations")
	for i := range bins {
		if err := b.readVersion(&bins[i]); err != nil {
			return err
		}
		fmt.Fprintf(b.stdout, "    %s: PROGRAM_VERSION = %s\n", b.cya4(bins[i].name), b.grn3(`"`+bins[i].version+`"`))
	}
	declared := map[string]bool{}
	for _, bin := range bins {
		declared[bin.path] = true
	}
	orphan := ""
	_ = filepath.WalkDir(b.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || orphan != "" {
			return nil
		}
		if entry.IsDir() {
			if path != b.dir && (entry.Name() == ".git" || entry.Name() == "target") {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || !strings.HasSuffix(entry.Name(), ".rs") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		// Match one line at a time, as Bash's grep did, so a declaration
		// split across lines is no declaration.
		found := false
		for line := range strings.SplitSeq(string(data), "\n") {
			if versionAny.MatchString(line) {
				found = true
				break
			}
		}
		if !found {
			return nil
		}
		rel, _ := filepath.Rel(b.dir, path)
		if !declared[rel] {
			orphan = rel
		}
		return nil
	})
	if orphan != "" {
		return fmt.Errorf("build: validate utility declaration: orphaned PROGRAM_VERSION declaration in %s; move it into one declared [[bin]].path or remove it", orphan)
	}
	return nil
}

// nextTag returns the version that the Next: line names, or "" with no
// vX.Y.Z tag: the highest of the declared versions when it is above the
// highest tag, and otherwise the patch after that tag. It compares the three
// numbers of each version. A declared version that is no MAJOR.MINOR.PATCH of
// numbers that fit 64 bits counts as none.
func (b *builder) nextTag(declared ...string) string {
	cmd := b.command("git", "tag", "--list")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, io.Discard
	if b.run(cmd) != nil {
		return ""
	}
	var best [3]uint64
	found := false
	for line := range strings.Lines(out.String()) {
		line = strings.TrimSuffix(line, "\n")
		if !reservedName.MatchString(line) {
			continue
		}
		if v, ok := threeNumbers(line[1:]); ok && (!found || slices.Compare(v[:], best[:]) > 0) {
			best, found = v, true
		}
	}
	if !found {
		return ""
	}
	top := best
	for _, text := range declared {
		if v, ok := threeNumbers(text); ok && slices.Compare(v[:], top[:]) > 0 {
			top = v
		}
	}
	if top == best {
		top[2]++
	}
	return fmt.Sprintf("v%d.%d.%d", top[0], top[1], top[2])
}

// threeNumbers reads text as MAJOR.MINOR.PATCH, each a run of digits that
// fits 64 bits.
func threeNumbers(text string) ([3]uint64, bool) {
	var v [3]uint64
	parts := strings.Split(text, ".")
	if len(parts) != 3 {
		return v, false
	}
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return v, false
		}
		v[i] = n
	}
	return v, true
}
