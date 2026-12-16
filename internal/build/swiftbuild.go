package build

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The variables Swift prep sets for its two builds: a prep build ignores the
// Codex sandbox marker, holds Package.resolved fixed and prints no Next:
// line; GAVEL_SWIFT_INSTALL=0 skips the install.
const (
	swiftPrepVar    = "GAVEL_SWIFT_PREP"
	swiftInstallVar = "GAVEL_SWIFT_INSTALL"
)

// swiftProduct is one executable product: its name, its executable target's
// folder, whether other products share that target, and its version.
type swiftProduct struct {
	name, target, version string
	shared                bool
}

// swiftBuild builds a Swift package: child repositories first, then the
// SwiftPM steps, then the install and the next prep command.
func (b *builder) swiftBuild(verbose bool) error {
	stop := b.trapSignals()
	defer stop()
	defer b.cleanup()
	if err := b.buildChildren(); err != nil {
		return err
	}
	prep := b.getenv(swiftPrepVar) != ""
	if b.swiftNoPackage() {
		fmt.Fprintf(b.stdout, "\n%s\n", b.yel7("==> Skip Swift steps: no Package.swift and no .swift files yet"))
		if err := b.markdownChecks(); err != nil {
			return err
		}
		b.swiftNext(prep)
		return nil
	}
	// Codex marks its macOS sandbox with CODEX_SANDBOX=seatbelt, which blocks
	// writes to the install folder. A build that prep starts ignores it.
	sandboxed := b.getenv("CODEX_SANDBOX") == "seatbelt" && !prep
	if err := b.requireSwift(); err != nil {
		return err
	}
	root, err := physical(b.dir)
	if err != nil {
		return errors.New("build: resolve repository root: check directory access")
	}
	scratch, err := b.swiftScratch(root)
	if err != nil {
		return err
	}
	if sandboxed {
		fmt.Fprintf(b.stdout, "\n%s\n", b.yel7("==> Codex sandbox: command installs use this build's temporary folder"))
		// The sandbox blocks the user's clang module cache, so every Swift
		// command uses one inside this build's scratch folder.
		b.setenv("CLANG_MODULE_CACHE_PATH", filepath.Join(scratch, "clang-module-cache"))
	}
	if err := b.swiftPhases(verbose, root, scratch, sandboxed, prep); err != nil {
		return err
	}
	if err := b.cleanup(); err != nil {
		return err
	}
	b.swiftNext(prep)
	return nil
}

// swiftNext names the next step after a build that ./build.sh started. A
// build that prep runs prints none: prep prints the release command.
func (b *builder) swiftNext(prep bool) {
	if prep {
		return
	}
	if next := b.nextPatchTag(); next != "" {
		fmt.Fprintf(b.stdout, "\nNext: ./build.sh prep %s \"<release message>\"\n", next)
	}
}

// swiftNoPackage reports whether the repository adopted gavel before its
// Swift package exists: no Package.swift and no tracked or unignored .swift
// file.
func (b *builder) swiftNoPackage() bool {
	if _, err := os.Lstat(filepath.Join(b.dir, "Package.swift")); err == nil || !b.inWorkTree() {
		return false
	}
	cmd := b.command("git", "ls-files", "-co", "--exclude-standard", "--", "*.swift")
	var out strings.Builder
	cmd.Stdout = &out
	return b.run(cmd) == nil && out.Len() == 0
}

var (
	swiftVersionLine = regexp.MustCompile(`Swift version ([0-9]+)\.[0-9]+(\.[0-9]+)?`)
	swiftShortLine   = regexp.MustCompile(`Swift ([0-9]+)\.[0-9]+(\.[0-9]+)?`)
)

// requireSwift refuses a missing Swift or one older than 6.
func (b *builder) requireSwift() error {
	if _, err := lookPath("swift", b.getenv("PATH")); err != nil {
		return errors.New("build: Swift 6.0 or newer is required; install Swift and retry")
	}
	out, _ := b.combined("swift", "--version")
	version, major := "", 0
	for line := range strings.SplitSeq(out, "\n") {
		m := swiftVersionLine.FindStringSubmatch(line)
		if m == nil {
			m = swiftShortLine.FindStringSubmatch(line)
		}
		if m != nil {
			version = strings.TrimPrefix(strings.TrimPrefix(m[0], "Swift version "), "Swift ")
			major, _ = strconv.Atoi(m[1])
			break
		}
	}
	if version == "" {
		return errors.New("build: read Swift version: unrecognized output; install a supported Swift 6 toolchain")
	}
	if major < 6 {
		return fmt.Errorf("build: Swift 6.0 or newer is required; found %s", version)
	}
	return nil
}

// swiftScratch makes the build's own scratch folder outside the repository,
// under TMPDIR or /tmp, which the build removes.
func (b *builder) swiftScratch(root string) (string, error) {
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
		return "", errors.New("build: create Swift scratch: set TMPDIR to a writable directory outside the repository")
	}
	// The lock keeps a signal from landing between creating the folder and
	// recording it.
	b.mu.Lock()
	dir, err := os.MkdirTemp(parent, "gavel-swift-build.")
	b.owned = dir
	b.mu.Unlock()
	if err != nil {
		return "", errors.New("build: create Swift scratch: mktemp failed; check temporary-directory access")
	}
	return dir, nil
}

// swiftPhases runs the package checks, the Markdown checks and the SwiftPM
// steps, then probes and installs each executable product.
func (b *builder) swiftPhases(verbose bool, root, scratch string, sandboxed, prep bool) error {
	// A prep build holds the reviewed dependency versions.
	var forced []string
	if _, err := os.Stat(filepath.Join(b.dir, "Package.resolved")); prep && err == nil {
		forced = []string{"--force-resolved-versions"}
	}
	var noSandbox []string
	if sandboxed {
		noSandbox = []string{"--disable-sandbox"}
	}
	pkg := func(args ...string) []string {
		return append(append(append([]string{"package"}, forced...), noSandbox...), args...)
	}
	if err := b.swiftPackageCheck(pkg("dump-package")); err != nil {
		return err
	}
	products, err := b.swiftProducts(pkg("describe", "--type", "json"), len(forced) > 0)
	if err != nil {
		return err
	}
	if err := b.markdownChecks(); err != nil {
		return err
	}
	b.step("==> Check Swift formatting")
	if err := b.swiftFormat(); err != nil {
		return err
	}
	// The install folder is chosen after the format check. The release commit
	// is checked again just before install.
	release := ""
	if !sandboxed {
		release = b.releaseHead()
	}
	common := append(append([]string{"--scratch-path", scratch, "-Xswiftc", "-warnings-as-errors"}, forced...), noSandbox...)
	var verboseArg, releaseExtra []string
	if verbose {
		verboseArg = []string{"--verbose"}
	}
	if sandboxed {
		releaseExtra = []string{"-debug-info-format", "none"}
	}
	b.step("==> Build Swift package")
	if err := b.swift("debug build", slices.Concat([]string{"build"}, verboseArg, common)...); err != nil {
		return err
	}
	b.step("==> Run Swift tests")
	if err := b.swift("tests", slices.Concat([]string{"test"}, verboseArg, common)...); err != nil {
		return err
	}
	b.step("==> Build Swift release artifacts")
	if err := b.swift("release build", slices.Concat([]string{"build"}, verboseArg, []string{"-c", "release"}, common, releaseExtra)...); err != nil {
		return err
	}
	if len(products) == 0 {
		return nil
	}
	binPath, err := b.swiftBinPath(slices.Concat([]string{"build", "-c", "release", "--show-bin-path", "--scratch-path", scratch}, verboseArg, forced, noSandbox), scratch)
	if err != nil {
		return err
	}
	b.step("==> Validate Swift executable versions")
	for _, p := range products {
		artifact := filepath.Join(binPath, p.name)
		if err := swiftArtifact(artifact); err != nil {
			return err
		}
		if err := b.validateVersion(artifact, p.name, p.version); err != nil {
			return err
		}
		fmt.Fprintf(b.stdout, "    %s: %s\n", b.cya4(p.name), b.grn3("--version = v"+p.version))
		// Products that share a target print different names on line 1, so
		// one README cannot match them all.
		readme := ""
		if !p.shared {
			readme = filepath.Join(p.target, "README.md")
		}
		if err := b.validateHelp(artifact, p.name, p.version, "", readme); err != nil {
			return err
		}
	}
	if install := b.getenv(swiftInstallVar); install != "" && install != "1" {
		return nil
	}
	b.step("==> Install Swift executables")
	return b.swiftInstall(products, binPath, root, scratch, release, sandboxed)
}

// swiftPackageCheck refuses a folder that is no Swift package in a Git work
// tree, or whose manifest SwiftPM cannot read.
func (b *builder) swiftPackageCheck(args []string) error {
	if _, err := os.Stat(filepath.Join(b.dir, "Package.swift")); err != nil {
		return errors.New("build: Package.swift is missing; run from the Swift package root")
	}
	if !b.inWorkTree() {
		return errors.New("build: source discovery requires a Git work tree; initialize Git and retry")
	}
	cmd := b.command("swift", args...)
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if b.run(cmd) != nil {
		return errors.New("build: validate Package.swift: fix its tools-version declaration or manifest syntax")
	}
	return nil
}

// swift prints one SwiftPM command and runs it with its output on the
// build's. A failure names the step.
func (b *builder) swift(label string, args ...string) error {
	fmt.Fprintf(b.stdout, "    %s\n", b.yel5(commandText("swift", args)))
	cmd := b.command("swift", args...)
	cmd.Stdout, cmd.Stderr = b.stdout, b.stderr
	if err := b.run(cmd); err != nil {
		if cmd.Err != nil {
			fmt.Fprintln(b.stderr, cmd.Err)
		}
		return fmt.Errorf("build: %s failed; fix the reported SwiftPM error and retry", label)
	}
	return nil
}

// commandText writes a command for display, quoting each argument that a
// shell would split or expand.
func commandText(name string, args []string) string {
	parts := []string{name}
	for _, arg := range args {
		if arg == "" || strings.ContainsAny(arg, " \t\n'\"\\$`*?[]{}()<>|&;#~") {
			arg = strconv.Quote(arg)
		}
		parts = append(parts, arg)
	}
	return strings.Join(parts, " ")
}

// swiftFormat lints every tracked or unignored Swift source with swift
// format lint --strict.
func (b *builder) swiftFormat() error {
	cmd := b.command("git", "ls-files", "-co", "--exclude-standard", "-z", "--", "Package.swift", "*.swift")
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = b.run(cmd)
	var files []string
	for path := range strings.SplitSeq(strings.TrimSuffix(out.String(), "\x00"), "\x00") {
		if path != "" && !strings.HasPrefix(path, ".build/") && !strings.HasPrefix(path, ".git/") {
			files = append(files, path)
		}
	}
	if len(files) == 0 {
		return errors.New("build: discover Swift sources: no Package.swift or Swift files found")
	}
	return b.swift("Swift formatting", append([]string{"format", "lint", "--strict"}, files...)...)
}

// swiftProducts reads each executable product from swift package describe:
// its one executable target and the version that target's one
// ProgramVersion.swift declares. It returns the products sorted by name.
func (b *builder) swiftProducts(args []string, forced bool) ([]swiftProduct, error) {
	cmd := b.command("swift", args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, b.stderr
	if err := b.run(cmd); err != nil {
		if forced {
			return nil, errors.New("build: inspect Swift products: fix Package.swift or resolved dependencies")
		}
		return nil, errors.New("build: inspect Swift products: fix Package.swift and retry")
	}
	products, err := parseSwiftProducts(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("build: inspect executable products: %v; correct the reported target or declaration in Package.swift or its sources", err)
	}
	for i := range products {
		if err := b.swiftVersion(&products[i]); err != nil {
			return nil, err
		}
	}
	return products, nil
}

// parseSwiftProducts reads the executable products from the JSON that swift
// package describe prints. Each version path is its target's one
// ProgramVersion.swift, relative to the package root.
func parseSwiftProducts(data []byte) ([]swiftProduct, error) {
	var root map[string]any
	if json.Unmarshal(data, &root) != nil {
		return nil, errors.New("malformed JSON")
	}
	rawProducts, ok1 := jsonList[map[string]any](root["products"])
	rawTargets, ok2 := jsonList[map[string]any](root["targets"])
	if !ok1 || !ok2 {
		return nil, errors.New("missing products or targets array")
	}
	var products []swiftProduct
	seen := map[string]bool{}
	uses := map[string]int{}
	for _, product := range rawProducts {
		kind, ok := product["type"].(map[string]any)
		if !ok {
			return nil, errors.New("malformed product type")
		}
		if _, ok := kind["executable"]; !ok {
			continue
		}
		name, ok := product["name"].(string)
		if !ok {
			return nil, errors.New("executable product has no name")
		}
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\x00") {
			return nil, errors.New("unsafe executable product name")
		}
		if seen[name] {
			return nil, errors.New("duplicate executable product name")
		}
		seen[name] = true
		members, ok := jsonList[string](product["targets"])
		if !ok {
			return nil, fmt.Errorf("%s: missing targets", name)
		}
		var executables []map[string]any
		for _, target := range rawTargets {
			targetName, _ := target["name"].(string)
			if target["type"] == "executable" && slices.Contains(members, targetName) {
				executables = append(executables, target)
			}
		}
		var path string
		var sources []string
		if len(executables) == 1 {
			path, ok1 = executables[0]["path"].(string)
			sources, ok2 = jsonList[string](executables[0]["sources"])
		}
		if len(executables) != 1 || !ok1 || !ok2 {
			return nil, fmt.Errorf("%s: expected one executable target with source paths", name)
		}
		var versions []string
		for _, s := range sources {
			if filepath.Base(s) == "ProgramVersion.swift" {
				versions = append(versions, s)
			}
		}
		if len(versions) != 1 {
			return nil, fmt.Errorf("%s: include exactly one ProgramVersion.swift in %s", name, path)
		}
		uses[path]++
		products = append(products, swiftProduct{name: name, target: path, version: filepath.Join(path, versions[0])})
	}
	for i := range products {
		products[i].shared = uses[products[i].target] > 1
	}
	slices.SortFunc(products, func(a, b swiftProduct) int { return strings.Compare(a.name, b.name) })
	return products, nil
}

// jsonList returns value as a list whose every item is a T, as the Swift
// parser script's casts required.
func jsonList[T any](value any) ([]T, bool) {
	raw, ok := value.([]any)
	if !ok {
		return nil, false
	}
	list := make([]T, 0, len(raw))
	for _, item := range raw {
		typed, ok := item.(T)
		if !ok {
			return nil, false
		}
		list = append(list, typed)
	}
	return list, true
}

var programVersionLine = regexp.MustCompile(`^let programVersion = "([^"]+)"$`)

// swiftVersion replaces p.version, the declaration's path, with the version
// it declares. The file holds that one line and nothing else.
func (b *builder) swiftVersion(p *swiftProduct) error {
	path := p.version
	full := filepath.Join(b.dir, path)
	// readRegular opens without waiting and reads only a regular file, so a
	// pipe or device cannot stall the build.
	data, err := readRegular(full)
	if err != nil {
		return fmt.Errorf("build: %s needs a readable ProgramVersion.swift", p.name)
	}
	text := string(data)
	if strings.IndexByte(text, 0) >= 0 {
		text = ""
	}
	text = strings.TrimSuffix(strings.TrimSuffix(text, "\n"), "\r")
	m := programVersionLine.FindStringSubmatch(text)
	if m == nil || !stableSemver(m[1]) {
		return fmt.Errorf("build: %s must contain only a literal let programVersion = \"X.Y.Z\"", path)
	}
	p.version = m[1]
	return nil
}

// swiftBinPath asks SwiftPM for the release binary folder, which must lie in
// the build's scratch folder.
func (b *builder) swiftBinPath(args []string, scratch string) (string, error) {
	fmt.Fprintf(b.stdout, "    %s\n", b.yel5(commandText("swift", args)))
	cmd := b.command("swift", args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, b.stderr
	if err := b.run(cmd); err != nil {
		return "", errors.New("build: resolve release binary path failed; fix the reported SwiftPM error and retry")
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 1 || lines[0] == "" {
		return "", errors.New("build: resolve release binary path: SwiftPM returned malformed output")
	}
	path, err := physical(lines[0])
	if err != nil || !isDir(path) {
		return "", errors.New("build: resolve release binary path: reported directory is inaccessible")
	}
	if !within(path, scratch) {
		return "", errors.New("build: release binary path resolved outside invocation scratch")
	}
	return path, nil
}

// swiftArtifact refuses a compiled product that is no regular executable.
func swiftArtifact(path string) error {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return fmt.Errorf("build: expected regular executable %s", goQuote(path))
	}
	return nil
}

// swiftInstall installs every product: into the Swift bin folder from a
// release commit, into the repository's private folder from any other
// build, and into a throwaway folder in the Codex sandbox. It checks that no
// two names collide in the folder and stages every product before the first
// rename.
func (b *builder) swiftInstall(products []swiftProduct, binPath, root, scratch, release string, sandboxed bool) error {
	dest := ""
	switch {
	case sandboxed:
		dest = filepath.Join(scratch, "gavel-sandbox-install")
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return errors.New("build: create the temporary Swift install folder: check temporary-directory access")
		}
	case release == "" || b.releaseHead() != release:
		release = ""
		var err error
		if dest, err = b.privateFolder(); err != nil {
			return err
		}
	}
	binDir, err := b.swiftBinDir(root, dest == "")
	if err != nil {
		return err
	}
	if dest == "" {
		dest = binDir
	}
	b.mu.Lock()
	probe, err := os.MkdirTemp(dest, "gavel-swift-probe.")
	b.probe = probe
	b.mu.Unlock()
	if err != nil {
		return errors.New("build: create destination collision probe: check install-directory permissions")
	}
	for _, p := range products {
		if os.Mkdir(filepath.Join(probe, p.name), 0o700) != nil {
			return fmt.Errorf("build: executable product names collide on the destination filesystem: %s", goQuote(p.name))
		}
	}
	if os.RemoveAll(probe) != nil {
		return fmt.Errorf("build: remove destination collision probe: remove it manually at %s", goQuote(probe))
	}
	b.mu.Lock()
	b.probe = ""
	b.mu.Unlock()
	for _, p := range products {
		if regularOrAbsent(filepath.Join(dest, p.name)) != nil {
			return fmt.Errorf("build: destination is not an absent or regular file: %s", goQuote(filepath.Join(dest, p.name)))
		}
	}
	stages := make([]string, len(products))
	for i, p := range products {
		if stages[i], err = b.swiftStage(filepath.Join(binPath, p.name), dest, p.name); err != nil {
			return err
		}
	}
	for i, p := range products {
		destination := filepath.Join(dest, p.name)
		if regularOrAbsent(destination) != nil {
			b.reportInstalled()
			return fmt.Errorf("build: destination changed before install: %s; resolve it and retry", goQuote(destination))
		}
		// The lock holds a signal off until the rename and its record agree.
		b.mu.Lock()
		err := b.rename(stages[i], destination)
		if err == nil {
			b.temps = slices.DeleteFunc(b.temps, func(path string) bool { return path == stages[i] })
			if !sandboxed {
				b.installed = append(b.installed, destination)
			}
		}
		b.mu.Unlock()
		if err != nil {
			b.reportInstalled()
			return fmt.Errorf("build: atomically install %s: resolve destination access and retry", goQuote(p.name))
		}
		if sandboxed {
			fmt.Fprintf(b.stdout, "    not updated: %s\n", b.cya4(filepath.Join(binDir, p.name)))
		} else {
			fmt.Fprintf(b.stdout, "    installed: %s\n", b.cya4(destination))
		}
	}
	b.mu.Lock()
	b.installed = nil
	b.mu.Unlock()
	b.sandboxClosing(sandboxed)
	if !sandboxed && release == "" {
		fmt.Fprintf(b.stdout, "    Not built from one clean, tagged commit, so the utilities in %s stay as they were.\n", b.cya4(binDir))
	}
	return nil
}

// swiftStage copies one compiled product into a staging file in dest, which
// cleanup removes until the product is renamed into place.
func (b *builder) swiftStage(artifact, dest, name string) (string, error) {
	if err := swiftArtifact(artifact); err != nil {
		return "", err
	}
	b.mu.Lock()
	stage, err := os.CreateTemp(dest, "gavel-swift-stage.")
	if err == nil {
		b.temps = append(b.temps, stage.Name())
	}
	b.mu.Unlock()
	if err != nil {
		return "", errors.New("build: create executable staging file: check install-directory permissions")
	}
	failed := fmt.Errorf("build: stage executable %s: check destination access", goQuote(name))
	source, err := os.Open(artifact)
	if err == nil {
		_, err = io.Copy(stage, source)
		source.Close()
	}
	if closeErr := stage.Close(); err == nil {
		err = closeErr
	}
	info, statErr := os.Stat(artifact)
	if err != nil || statErr != nil {
		return "", failed
	}
	// The stage keeps the permission bits and becomes runnable. It drops set-ID
	// bits, which cp -p also drops when it cannot keep the owner and group.
	if os.Chmod(stage.Name(), info.Mode().Perm()|0o100) != nil {
		return "", fmt.Errorf("build: preserve executable access for %s", goQuote(name))
	}
	// cp -p kept the modification time; so does the stage.
	if os.Chtimes(stage.Name(), time.Time{}, info.ModTime()) != nil {
		return "", failed
	}
	return stage.Name(), nil
}

// reportInstalled lists the products this build installed before a failure.
func (b *builder) reportInstalled() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.reportInstalledLocked()
}

func (b *builder) reportInstalledLocked() {
	if len(b.installed) == 0 {
		return
	}
	fmt.Fprintln(b.stderr, "build: executables installed before interruption or failure:")
	for _, path := range b.installed {
		fmt.Fprintf(b.stderr, "    %s\n", goQuote(path))
	}
}

// swiftBinDir returns the Swift bin folder, SWIFT_BIN_HOME or
// HOME/.local/bin, resolved, outside the repository and not / or HOME. With
// create it creates the folder and requires it to be writable; without, it
// creates nothing.
func (b *builder) swiftBinDir(root string, create bool) (string, error) {
	dir := b.getenv("SWIFT_BIN_HOME")
	if dir == "" {
		home := b.getenv("HOME")
		if home == "" {
			return "", errors.New("build: resolve Swift install directory: set SWIFT_BIN_HOME or HOME")
		}
		dir = filepath.Join(home, ".local", "bin")
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New("build: Swift install directory must be absolute")
	}
	inside := errors.New("build: Swift install directory resolves inside the repository; set SWIFT_BIN_HOME outside it")
	ancestor := dir
	for filepath.Dir(ancestor) != ancestor {
		if _, err := os.Lstat(ancestor); err == nil {
			break
		}
		ancestor = filepath.Dir(ancestor)
	}
	resolved, err := physical(ancestor)
	if err != nil || !isDir(resolved) {
		return "", errors.New("build: resolve Swift install ancestor: check directory access")
	}
	rest, _ := filepath.Rel(ancestor, dir)
	resolved = filepath.Join(resolved, rest)
	if create {
		if within(resolved, root) {
			return "", inside
		}
		if os.MkdirAll(dir, 0o755) != nil {
			return "", errors.New("build: create Swift install directory: check destination permissions")
		}
		if resolved, err = physical(dir); err != nil {
			return "", errors.New("build: resolve Swift install directory after creation")
		}
	}
	if home, err := physical(b.getenv("HOME")); resolved == "/" || err == nil && b.getenv("HOME") != "" && resolved == home {
		return "", errors.New("build: unsafe Swift install directory; choose a dedicated bin directory")
	}
	if within(resolved, root) {
		return "", inside
	}
	if create && (!isDir(resolved) || !writable(resolved)) {
		return "", errors.New("build: Swift install directory is not a writable directory")
	}
	return resolved, nil
}
