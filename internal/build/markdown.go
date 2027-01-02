package build

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// markdownMode settles a --markdown build: it stays Markdown-only while
// every change since the last commit is a .md file. A change to any other
// file prints one line that names the first such path, and the build falls
// back to its full steps. Outside Git, or on a failed listing, it stays
// Markdown-only with the error, which markdownRun's place in the build
// reports.
func (b *builder) markdownMode() (bool, error) {
	if !b.inWorkTree() {
		return true, errors.New("build: --markdown needs a Git work tree; run ./build.sh")
	}
	changes, err := b.changeSet()
	if err != nil {
		return true, errors.New("build: --markdown could not list the changed files; check Git diagnostics and file access, then retry")
	}
	for path := range strings.SplitSeq(changes, "\n") {
		if path != "" && !strings.HasSuffix(path, ".md") {
			fmt.Fprintf(b.stdout, "\n%s\n", b.yel7("==> Full build: "+path+" changed, and --markdown covers only Markdown"))
			return false, nil
		}
	}
	return true, nil
}

// markdownRun runs only the Markdown checks for a Markdown-only change set;
// it is never Package evidence.
func (b *builder) markdownRun() error {
	fmt.Fprintf(b.stdout, "\n%s\n\n", b.yel7("==> Markdown checks only; run ./build.sh before Package"))
	return b.markdownChecks()
}

// changeSet lists every path that differs from HEAD, plus every untracked
// path, or every listed path when HEAD does not exist yet.
func (b *builder) changeSet() (string, error) {
	if b.run(b.command("git", "rev-parse", "-q", "--verify", "HEAD")) != nil {
		return b.markdownGit(nil, "-c", "core.quotePath=false", "ls-files", "-co", "--exclude-standard")
	}
	// This read-only diff never writes converted content.
	diff, err := b.markdownGit(nil, "-c", "core.quotePath=false", "-c", "core.safecrlf=false", "diff", "--name-only", "--no-renames", "HEAD", "--")
	if err != nil {
		return "", err
	}
	others, err := b.markdownGit(nil, "-c", "core.quotePath=false", "ls-files", "-o", "--exclude-standard")
	return diff + others, err
}

// markdownGit runs Git with its output untouched. Git can warn about an
// incomplete listing and still exit zero, so a warning, error or fatal line
// fails the listing. Every diagnostic goes to the build's standard error.
func (b *builder) markdownGit(env []string, args ...string) (string, error) {
	cmd := b.command("git", args...)
	cmd.Env = append(append(slices.Clone(cmd.Env), "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0"), env...)
	var out, diag bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &diag
	err := b.run(cmd)
	if cmd.Err != nil {
		fmt.Fprintln(b.stderr, cmd.Err)
	}
	if diag.Len() > 0 {
		text := strings.TrimSuffix(diag.String(), "\n")
		for line := range strings.SplitSeq(text, "\n") {
			fmt.Fprintln(b.stderr, line)
			if strings.HasPrefix(line, "warning:") || strings.HasPrefix(line, "error:") || strings.HasPrefix(line, "fatal:") {
				err = errQuiet
			}
		}
	}
	return out.String(), err
}

// markdownChecks runs the checks that need no Go module: bare identifiers,
// the backlog layout, starter placeholders, and test naming.
func (b *builder) markdownChecks() error {
	if err := b.bareIDCheck(); err != nil {
		return err
	}
	if err := b.planCheck(); err != nil {
		return err
	}
	if err := b.starterCheck(); err != nil {
		return err
	}
	if b.stack != "go" {
		return nil
	}
	files, _ := b.listFiles("*_test.go")
	if len(files) > 0 && b.lintTestNaming(files) {
		return errors.New("test naming violations found (see above)")
	}
	return nil
}

// listFiles returns each tracked or unignored path that matches glob. Outside
// a Git work tree it lists every match under the folder except in .git,
// node_modules, and vendor, with a ./ prefix. Markdown lists only the governed
// paths. The second result reports a failed or incomplete listing.
func (b *builder) listFiles(glob string) ([]string, error) {
	if !b.inWorkTree() {
		return b.findFiles(glob)
	}
	var out string
	var err error
	if glob == "*.md" {
		// Do not ask Git to open unrelated trees, including fixture directories.
		out, err = b.markdownGit([]string{"GIT_LITERAL_PATHSPECS=0", "GIT_ICASE_PATHSPECS=0"},
			"ls-files", "-z", "--cached", "--others", "--exclude-standard", "--",
			"AGENTS.md", "README.md", "arch.md", backlogFile, oldBacklogFile, "history.md", "CHANGELOG.md", ":(glob)gavel/**/*.md",
			":(exclude,glob)*.md/**", ":(exclude,glob)gavel/**/testdata", ":(exclude,glob)gavel/**/testdata/**")
	} else {
		cmd := b.command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", glob)
		var buf bytes.Buffer
		cmd.Stdout = &buf
		err = b.run(cmd)
		out = buf.String()
	}
	// An unterminated final path also means an incomplete listing.
	paths := strings.Split(out, "\x00")
	if last := paths[len(paths)-1]; last != "" {
		err = errQuiet
	}
	return paths[:len(paths)-1], err
}

// findFiles lists the regular files under the folder whose names match glob,
// as find does, and reports a folder it cannot read.
func (b *builder) findFiles(glob string) ([]string, error) {
	var paths []string
	var failed error
	err := filepath.WalkDir(b.dir, func(path string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(b.dir, path)
		rel = "./" + filepath.ToSlash(rel)
		if err != nil {
			fmt.Fprintf(b.stderr, "find: %s: %v\n", strings.TrimSuffix(rel, "/."), errors.Unwrap(err))
			failed = errQuiet
			return nil
		}
		if path != b.dir && slices.Contains([]string{".git", "node_modules", "vendor"}, d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if match, _ := filepath.Match(glob, d.Name()); match && d.Type().IsRegular() {
			paths = append(paths, rel)
		}
		return nil
	})
	if err != nil {
		failed = err
	}
	return paths, failed
}

// --- bare identifier scan ---

var acDoc = regexp.MustCompile(`^gavel/ac[0-9]+-[^/]+\.md$`)
var childPointer = regexp.MustCompile(`^This repository is a gavel child repository\.`)

// isChild reports whether AGENTS.md is the gavel child pointer, whose sentence
// sits under the heading; a quote of it lower down does not count.
func (b *builder) isChild() bool {
	data, err := os.ReadFile(filepath.Join(b.dir, "AGENTS.md"))
	if err != nil {
		return false
	}
	for i, line := range strings.SplitN(string(data), "\n", 4) {
		if i < 3 && childPointer.MatchString(line) {
			return true
		}
	}
	return false
}

// bareIDCheck flags bare AC, AT, and IE identifiers in governed Markdown
// outside the places that the AGENTS.md bare-identifier rules allow.
func (b *builder) bareIDCheck() error {
	name, _ := backlogName(b.dir)
	places := "identifiers belong only in CHANGELOG.md and gavel/ac<N>-<slug>.md, AC and AT also in gavel/ac-template.md, IE also in " + name
	fmt.Fprintf(b.stdout, "%s\n", b.yel7("==> Check markdown for bare AC, AT, and IE identifiers"))
	findings, err := b.bareIDScan()
	if err != nil {
		return err
	}
	if len(findings) > 0 {
		for _, finding := range findings {
			fmt.Fprintf(b.stdout, "    %s\n", strings.ReplaceAll(finding, "\n", "\n    "))
		}
		if b.isChild() {
			places = "a child repository allows them nowhere"
		}
		return fmt.Errorf("bare identifier scan found %d issue(s); %s", countLines(findings), places)
	}
	fmt.Fprintf(b.stdout, "    %s\n", "No bare AC, AT, or IE identifiers found.")
	return nil
}

// countLines counts the lines the findings print, as wc -l does.
func countLines(findings []string) int {
	n := 0
	for _, finding := range findings {
		n += strings.Count(finding, "\n") + 1
	}
	return n
}

var bareID = regexp.MustCompile(`(AC|AT|IE)[0-9]+`)

// bareIDScan returns one "<path>:<line>: bare identifier <ID>; ..." finding
// for each identifier in the governed Markdown.
func (b *builder) bareIDScan() ([]string, error) {
	child := b.isChild()
	paths, listErr := b.listFiles("*.md")
	var files []string
	failed := listErr != nil
	for _, rel := range paths {
		rel = strings.TrimPrefix(rel, "./")
		if strings.HasPrefix(rel, "tests/fixtures/") || strings.HasPrefix(rel, "testdata/") || strings.Contains(rel, "/testdata/") {
			continue
		}
		governed := strings.HasPrefix(rel, "gavel/") || slices.Contains([]string{"AGENTS.md", "README.md", "arch.md", backlogFile, oldBacklogFile, "history.md", "CHANGELOG.md"}, rel)
		if !governed || !child && (rel == "CHANGELOG.md" || acDoc.MatchString(rel)) {
			continue
		}
		if info, err := os.Stat(filepath.Join(b.dir, rel)); err == nil && info.Mode().IsRegular() {
			files = append(files, rel)
			continue
		}
		// A deleted file is fine. The index can also name a tracked file below
		// an ignored directory that Git never tried to open.
		for parent := filepath.Dir(rel); parent != "."; parent = filepath.Dir(parent) {
			path := filepath.Join(b.dir, parent)
			if info, err := os.Stat(path); err == nil && info.IsDir() && !searchable(path) {
				fmt.Fprintf(b.stderr, "bare identifier scan: cannot access directory %s\n", parent)
				failed = true
				break
			}
		}
	}
	if failed {
		return nil, errors.New("bare identifier scan: listing Markdown files failed; check access and retry")
	}
	var findings []string
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(b.dir, rel))
		if err != nil {
			fmt.Fprintf(b.stderr, "bare identifier scan: %v\n", err)
			return nil, errors.New("bare identifier scan: reading Markdown failed; make every listed Markdown file readable and retry")
		}
		findings = append(findings, scanIDs(rel, data, child)...)
	}
	return findings, nil
}

// scanIDs returns the findings in one file.
func scanIDs(rel string, data []byte, child bool) []string {
	var findings []string
	template, plan := !child && rel == "gavel/ac-template.md", !child && (rel == backlogFile || rel == oldBacklogFile)
	for n, line := range lines(data) {
		if !child {
			line = stripHistorical(line)
		}
		last := byte(0)
		for rest := line; ; {
			loc := bareID.FindStringIndex(rest)
			if loc == nil {
				break
			}
			before := last
			if loc[0] > 0 {
				before = rest[loc[0]-1]
			}
			after := byte(0)
			if loc[1] < len(rest) {
				after = rest[loc[1]]
			}
			id := rest[loc[0]:loc[1]]
			last = id[len(id)-1]
			rest = rest[loc[1]:]
			if word(before) || word(after) || template && !strings.HasPrefix(id, "IE") || plan && strings.HasPrefix(id, "IE") {
				continue
			}
			findings = append(findings, fmt.Sprintf("%s:%d: bare identifier %s; use plain words or a placeholder such as AC<N>", rel, n+1, id))
		}
	}
	return findings
}

func word(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

// lines splits data into lines, as awk reads records.
func lines(data []byte) []string {
	if len(data) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// stripHistorical drops each <!-- Historical: ... --> comment.
func stripHistorical(s string) string {
	var out strings.Builder
	for {
		before, rest, found := strings.Cut(s, "<!--")
		if !found {
			break
		}
		_, after, ok := strings.Cut(rest, "-->")
		if ok && strings.HasPrefix(strings.TrimLeft(rest, " \t"), "Historical:") {
			out.WriteString(before)
			out.WriteString(" ")
			s = after
		} else {
			out.WriteString(before)
			out.WriteString("<!--")
			s = rest
		}
	}
	return out.String() + s
}

// --- backlog check ---

// backlogFile names the root backlog. oldBacklogFile is its former name, which
// the build still reads until each adopter has moved.
const (
	backlogFile    = "backlog.md"
	oldBacklogFile = "plan.md"
)

// backlogName returns the backlog file to check: backlog.md, or plan.md when
// only that one is a regular file. both reports that both are.
func backlogName(dir string) (name string, both bool) {
	backlog, old := regularFile(filepath.Join(dir, backlogFile)), regularFile(filepath.Join(dir, oldBacklogFile))
	if old && !backlog {
		return oldBacklogFile, false
	}
	return backlogFile, backlog && old
}

// planCheck checks the backlog's layout.
func (b *builder) planCheck() error {
	name, both := backlogName(b.dir)
	b.step("==> Check " + name + " layout")
	if both {
		fmt.Fprintf(b.stdout, "    %s and %s both exist; merge all of %s into %s, keeping every section and the higher Highest IE number used, then remove %s\n",
			backlogFile, oldBacklogFile, oldBacklogFile, backlogFile, oldBacklogFile)
		return fmt.Errorf("%s check found 1 issue(s)", backlogFile)
	}
	if !regularFile(filepath.Join(b.dir, name)) {
		fmt.Fprintf(b.stdout, "    No %s; nothing to check.\n", name)
		return nil
	}
	data, err := os.ReadFile(filepath.Join(b.dir, name))
	if err != nil {
		return fmt.Errorf("%s check: reading %s failed; make %s readable and retry", name, name, name)
	}
	findings := planScan(name, b.committedBacklog(), data)
	if len(findings) > 0 {
		for _, finding := range findings {
			fmt.Fprintf(b.stdout, "    %s\n", finding)
		}
		return fmt.Errorf("%s check found %d issue(s)", name, len(findings))
	}
	fmt.Fprintf(b.stdout, "    %s IE items sit under ### Deferred or ### Open.\n", name)
	return nil
}

// committedBacklog returns the backlog at HEAD: backlog.md, or plan.md in the
// commit that renames it. It returns nothing when HEAD holds neither.
func (b *builder) committedBacklog() []byte {
	for _, at := range []string{backlogFile, oldBacklogFile} {
		cmd := b.command("git", "show", "HEAD:./"+at)
		cmd.Env = append(slices.Clone(cmd.Env), "GIT_NO_LAZY_FETCH=1")
		var out bytes.Buffer
		cmd.Stdout = &out
		if b.run(cmd) == nil {
			return out.Bytes()
		}
	}
	return nil
}

// --- starter placeholder check ---

// starterFiles are the root files that a starter makes, and
// starterPlaceholders the blanks that a starter leaves for the project to fill.
var (
	starterFiles        = []string{"README.md", "arch.md", backlogFile, oldBacklogFile}
	starterPlaceholders = []string{"<repository name>", "<stack or platform>"}
)

// starterCheck fails when a root file still holds a starter's placeholder.
func (b *builder) starterCheck() error {
	b.step("==> Check root files for starter placeholders")
	var findings []string
	for _, name := range starterFiles {
		path := filepath.Join(b.dir, name)
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("starter placeholder check: reading %s failed; make %s readable and retry", name, name)
		}
		findings = append(findings, starterScan(name, data)...)
	}
	if len(findings) > 0 {
		for _, finding := range findings {
			fmt.Fprintf(b.stdout, "    %s\n", finding)
		}
		return fmt.Errorf("starter placeholder check found %d issue(s)", len(findings))
	}
	fmt.Fprintf(b.stdout, "    %s\n", "No starter placeholder found.")
	return nil
}

// listStart is the first line of a list item.
var listStart = regexp.MustCompile(`^[ \t]*([-*+]|[0-9]{1,9}[.)])([ \t]|$)`)

// starterScan returns a finding for each placeholder on each line of one
// file, outside a fenced block and outside backticks. A code span may run
// over the lines of one paragraph, so the scan reads a paragraph at a time; a
// blank line, a fence line, a heading and a new list item each end one. It
// reads plain Markdown as the starters and the guides write it, and no rarer
// form.
func starterScan(rel string, data []byte) []string {
	var findings, para []string
	var block fenced
	first := 0
	flush := func() {
		for i, prose := range strings.Split(outsideCode(strings.Join(para, "\n")), "\n") {
			for _, placeholder := range starterPlaceholders {
				if strings.Contains(prose, placeholder) {
					findings = append(findings, fmt.Sprintf("%s:%d: starter placeholder %s; replace it with this project's own text", rel, first+i+1, placeholder))
				}
			}
		}
		para = nil
	}
	for n, line := range lines(data) {
		if block.step(line) || block.mark != 0 || strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		heading := atxHeading.MatchString(line)
		if heading || listStart.MatchString(line) {
			flush()
		}
		if len(para) == 0 {
			first = n
		}
		if para = append(para, line); heading {
			flush()
		}
	}
	flush()
	return findings
}

// outsideCode returns text without its code spans. A run of backticks opens
// a span that the next run of the same length closes; a run with no such
// partner stays as text. A backslash outside a span takes the next character
// with it, so a backtick after one backslash is text and after two it opens a
// span. One backtick stands for each span, with the span's line ends, so the
// text on its two sides does not join and each line keeps its number.
func outsideCode(text string) string {
	run := func(i int) int {
		n := 0
		for i+n < len(text) && text[i+n] == '`' {
			n++
		}
		return n
	}
	var out strings.Builder
	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) && (text[i+1] == '`' || text[i+1] == '\\') {
			out.WriteString(text[i : i+2])
			i += 2
			continue
		}
		n := run(i)
		if n == 0 {
			out.WriteByte(text[i])
			i++
			continue
		}
		end := -1
		for j := i + n; j < len(text) && end < 0; j++ {
			if m := run(j); m == n {
				end = j + m
			} else if m > 0 {
				j += m - 1
			}
		}
		if end < 0 {
			out.WriteString(text[i : i+n])
			i += n
			continue
		}
		out.WriteByte('`')
		out.WriteString(strings.Repeat("\n", strings.Count(text[i:end], "\n")))
		i = end
	}
	return out.String()
}

var (
	ieItem      = regexp.MustCompile(`^- IE[0-9]+: `)
	highestLine = regexp.MustCompile(`^Highest IE number used: [0-9]+$`)
	trailArrow  = regexp.MustCompile(`→[ \t]*$`)
	itemStart   = regexp.MustCompile(`^(- IE[0-9]+: |[ \t]|$|Highest IE number used: )`)
)

// fence reads a fence line: a run of 3 or more backticks or tildes. It
// returns the mark, the run's length, and whether text follows the run.
func fence(line string) (mark byte, n int, info, ok bool) {
	s := strings.TrimLeft(line, " \t")
	if s == "" || s[0] != '`' && s[0] != '~' {
		return 0, 0, false, false
	}
	mark = s[0]
	for n < len(s) && s[n] == mark {
		n++
	}
	if n < 3 {
		return 0, 0, false, false
	}
	rest := strings.TrimRight(s[n:], " \t")
	if mark == '`' && strings.Contains(rest, "`") {
		return 0, 0, false, false
	}
	return mark, n, rest != "", true
}

// fenced tracks whether lines sit in a fenced code block. Only a bare run of
// the same mark, as long or longer, closes the block.
type fenced struct {
	mark  byte
	count int
}

// step reports whether line is a fence line, and updates the block.
func (f *fenced) step(line string) bool {
	mark, n, info, ok := fence(line)
	if !ok {
		return false
	}
	if f.mark == 0 {
		f.mark, f.count = mark, n
	} else if mark == f.mark && n >= f.count && !info {
		f.mark = 0
	}
	return true
}

func ieNumber(line string) int {
	s := strings.TrimPrefix(line, "- IE")
	s, _, _ = strings.Cut(s, ":")
	n, _ := strconv.Atoi(s)
	return n
}

// planScan returns one "<name>:<line>: <problem>; <recovery>" finding for
// each problem in plan, checked against the backlog at HEAD when head holds one.
func planScan(name string, head, plan []byte) []string {
	var findings []string
	problem := func(line int, text string) { findings = append(findings, fmt.Sprintf("%s:%d: %s", name, line, text)) }

	// Note the line and the item numbers of the backlog at HEAD.
	var f fenced
	hideas, hbelow, hhave, hnum := false, false, false, 0
	hitem := map[int]bool{}
	headText := strings.TrimRight(string(head), "\n") + "\n"
	for _, line := range lines([]byte(headText)) {
		line = strings.TrimSuffix(line, "\r")
		if f.step(line) {
			continue
		}
		if f.mark != 0 {
			continue
		}
		switch {
		case strings.HasPrefix(line, "## "):
			hideas = line == "## Ideas To Explore"
		case hideas && (line == "### Deferred" || line == "### Open"):
			hbelow = true
		case highestLine.MatchString(line) && hideas && !hbelow && !hhave:
			hhave = true
			hnum, _ = strconv.Atoi(line[24:])
		case ieItem.MatchString(line):
			hitem[ieNumber(line)] = true
		}
	}

	f = fenced{}
	after, initem, blanks := false, false, 0
	ideas, seen, deferred, open, have, misplaced := false, false, false, false, false, false
	sub, ideasline, highest, highline := "", 0, 0, 0
	used := map[int]bool{}
	var itemnum, itemline []int
	for i, line := range lines(plan) {
		n := i + 1
		line = strings.TrimSuffix(line, "\r")
		if f.step(line) {
			after, initem = false, false
			continue
		}
		if f.mark != 0 {
			continue
		}
		if trailArrow.MatchString(line) {
			problem(n, "line ends with →; keep → and its pointer path on one line")
		}
		// Spacing: an item is its first line plus the indented lines that continue
		// it, and two items are adjacent when only blank lines separate them.
		switch {
		case ieItem.MatchString(line):
			if after && blanks != 1 {
				problem(n, fmt.Sprintf("IE item follows the item above with %d blank lines; keep exactly one blank line between adjacent IE items", blanks))
			}
			after, initem, blanks = true, true, 0
		case line == "":
			if after {
				blanks++
			}
			initem = false
		case !(initem && (line[0] == ' ' || line[0] == '\t')):
			after, initem = false, false
		}
		if highestLine.MatchString(line) {
			switch {
			case !ideas || deferred || open:
				misplaced = true
				problem(n, "Highest IE number used line sits in the wrong place; move it into ## Ideas To Explore, above ### Deferred")
			case have:
				problem(n, "second Highest IE number used line; keep one line above ### Deferred")
			default:
				have = true
				highest, _ = strconv.Atoi(line[24:])
				highline = n
			}
		}
		if strings.HasPrefix(line, "## ") {
			ideas = line == "## Ideas To Explore"
			sub = ""
			if ideas {
				seen, ideasline = true, n
			}
			if line == "## Product Direction" {
				problem(n, "## Product Direction belongs in arch.md; move the section body to that section, right before ## Conventions")
			}
			continue
		}
		if strings.HasPrefix(line, "### ") && ideas {
			sub = ""
			switch line {
			case "### Deferred":
				if open {
					problem(n, "### Deferred follows ### Open; put ### Deferred first")
				}
				deferred, sub = true, "deferred"
			case "### Open":
				open, sub = true, "open"
			}
			continue
		}
		if ideas && sub != "" && !itemStart.MatchString(line) {
			heading := "Deferred"
			if sub == "open" {
				heading = "Open"
			}
			problem(n, `line under ### `+heading+` does not start an IE item; start it with "- IE<N>: " or indent it to continue the item above`)
		}
		if ieItem.MatchString(line) {
			if !ideas || sub == "" {
				problem(n, "IE item sits outside ### Deferred and ### Open; move it under one of them")
			}
			k := ieNumber(line)
			if used[k] {
				problem(n, fmt.Sprintf("IE%d repeats the number of an earlier item; number it one above the Highest IE number used line and raise that line", k))
			}
			used[k] = true
			itemnum, itemline = append(itemnum, k), append(itemline, n)
		}
	}
	if !seen {
		problem(1, "no ## Ideas To Explore section; add it with ### Deferred and ### Open")
	} else {
		if !deferred {
			problem(ideasline, "## Ideas To Explore lacks ### Deferred; add it before ### Open")
		}
		if !open {
			problem(ideasline, "## Ideas To Explore lacks ### Open; add it after ### Deferred")
		}
		if !have && !misplaced {
			problem(ideasline, `## Ideas To Explore lacks a Highest IE number used line; add "Highest IE number used: <N>" above ### Deferred, with the highest IE number ever used`)
		}
	}
	if have {
		for i, k := range itemnum {
			if k > highest {
				problem(itemline[i], fmt.Sprintf("IE%d is above Highest IE number used: %d; raise that line to the highest IE number", k, highest))
			}
		}
	}
	if hhave {
		if have && highest < hnum {
			problem(highline, fmt.Sprintf("Highest IE number used dropped from %d to %d; restore %d or a higher number", hnum, highest, hnum))
		}
		for i, k := range itemnum {
			if !hitem[k] && k <= hnum {
				problem(itemline[i], fmt.Sprintf("IE%d is a new item, but the committed Highest IE number used is %d; number it one above the line and raise the line", k, hnum))
			}
		}
	}
	return findings
}

// --- test naming ---

var (
	testNaming = regexp.MustCompile("_[Aa][Tt][0-9]|_[Aa][Cc][0-9]|(^|[({;[:space:]])t[.]Run[(][\"`]([Aa][Tt]|[Aa][Cc])[0-9]")
	namingSkip = []*regexp.Regexp{
		regexp.MustCompile(`^[[:space:]]*//.*$`),
		regexp.MustCompile(`^[[:space:]]*/[*].*$`),
		regexp.MustCompile(`^[[:space:]]*[*].*$`),
		regexp.MustCompile(`[[:space:]]*//[[:space:]]*Historical:.*$`),
		regexp.MustCompile(`[[:space:]]*/[*][[:space:]]*Historical:.*$`),
	}
)

// lintTestNaming prints each line, outside comment lines and Historical:
// tails, with an _at<N> or _ac<N> identifier or a t.Run label that starts
// with an AT or AC number, and reports whether it found one.
func (b *builder) lintTestNaming(files []string) bool {
	found := false
	for _, file := range files {
		data, err := os.ReadFile(filepath.Join(b.dir, file))
		if err != nil {
			continue
		}
		for n, line := range lines(data) {
			for _, skip := range namingSkip {
				line = skip.ReplaceAllString(line, "")
			}
			if testNaming.MatchString(line) {
				fmt.Fprintf(b.stdout, "%s:%d:%s\n", file, n+1, line)
				found = true
			}
		}
	}
	return found
}
