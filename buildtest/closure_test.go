package buildtest

import (
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestHelperClosure checks that every `_`-prefixed helper the master calls is
// defined exactly once, and that Bash parses the master. It misses plain names
// such as `mdcheck`, names built at run time, and quoted signal handlers.
func TestHelperClosure(t *testing.T) {
	t.Parallel()
	if err := scanShellHelperClosure(string(masterScript(t))).validate(); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(bash5, "-n", canonPath("stacks/go/build.sh")).CombinedOutput(); err != nil {
		t.Fatalf("bash syntax: %v: %s", err, out)
	}
}

func TestHelperClosureRejectsMutations(t *testing.T) {
	t.Parallel()
	script := string(masterScript(t))
	removed := strings.Replace(script, "_extract_program_version() {", "extract_program_version_removed() {", 1)
	if removed == script {
		t.Fatal("definition-removal mutation did not change the script")
	}
	mutations := map[string]string{
		"definition removed":          removed,
		"definition duplicated":       script + "\n_extract_program_version() { :; }\n",
		"direct call":                 script + "\n_missing_helper\n",
		"command-boundary call":       script + "\ntrue && _missing_helper\n",
		"conditional call":            script + "\nif ! _missing_helper; then :; fi\n",
		"command substitution":        script + "\nvalue=$(_missing_helper)\n",
		"nested command substitution": script + "\nvalue=$(printf '%s' \"$(_missing_helper)\")\n",
		"input process substitution":  script + "\ncat < <(_missing_helper)\n",
		"output process substitution": script + "\ncat > >(_missing_helper)\n",
		"active heredoc substitution": script + "\ncat <<EOF\n$(_missing_helper)\nEOF\n",
		"call after here-string":      "cat <<< \"$input\"\n_missing_helper\n",
	}
	for name, mutated := range mutations {
		t.Run(name, func(t *testing.T) {
			if err := scanShellHelperClosure(mutated).validate(); err == nil {
				t.Fatal("mutation passed helper-closure validation")
			}
		})
	}
}

type shellHelperClosure struct {
	definitions map[string]int
	references  map[string]bool
}

type shellLexState struct {
	quote            byte
	heredoc          string
	heredocQuoted    bool
	heredocStripTabs bool
}

var shellFunctionDefinitionRE = regexp.MustCompile(`^[\t ]*(_[A-Za-z][A-Za-z0-9_]*)[\t ]*\(\)[\t ]*\{`)
var shellDirectStartRE = regexp.MustCompile(`^[\t ]*((if|elif|while|until|then|do|else)[\t ]+)?(![\t ]+)?(?P<helper>_[A-Za-z][A-Za-z0-9_]*)`)
var shellDirectBoundaryRE = regexp.MustCompile(`[;|&{}(][\t ]*((if|elif|while|until|then|do|else)[\t ]+)?(![\t ]+)?(?P<helper>_[A-Za-z][A-Za-z0-9_]*)`)

func scanShellHelperClosure(script string) shellHelperClosure {
	closure := shellHelperClosure{definitions: map[string]int{}, references: map[string]bool{}}
	state := shellLexState{}
	for line := range strings.SplitSeq(script, "\n") {
		if state.heredoc != "" {
			candidate := line
			if state.heredocStripTabs {
				candidate = strings.TrimLeft(candidate, "\t")
			}
			if candidate == state.heredoc {
				state = shellLexState{quote: state.quote}
				continue
			}
			if !state.heredocQuoted {
				scanHeredocSubstitutions(line, closure.references)
			}
			continue
		}
		code := maskShellLine(line, &state.quote, closure.references)
		if match := shellFunctionDefinitionRE.FindStringSubmatch(code); match != nil {
			closure.definitions[match[1]]++
		}
		addDirectShellHelpers(code, closure.references)
		if delimiter, quoted, stripTabs, ok := shellHeredocStart(line, code); ok {
			state.heredoc = delimiter
			state.heredocQuoted = quoted
			state.heredocStripTabs = stripTabs
		}
	}
	return closure
}

func (closure shellHelperClosure) validate() error {
	issues := []string{}
	names := make([]string, 0, len(closure.definitions))
	for name := range closure.definitions {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if closure.definitions[name] > 1 {
			issues = append(issues, fmt.Sprintf("duplicate helper %s has %d definitions", name, closure.definitions[name]))
		}
	}
	references := make([]string, 0, len(closure.references))
	for name := range closure.references {
		references = append(references, name)
	}
	sort.Strings(references)
	for _, name := range references {
		if closure.definitions[name] == 0 {
			issues = append(issues, "undefined helper "+name)
		}
	}
	if len(issues) != 0 {
		return fmt.Errorf("shell helper closure: %s", strings.Join(issues, "; "))
	}
	return nil
}

func maskShellLine(line string, quote *byte, references map[string]bool) string {
	masked := []byte(strings.Repeat(" ", len(line)))
	for index := 0; index < len(line); index++ {
		char := line[index]
		if *quote != 0 {
			if *quote == '"' && char == '$' && index+1 < len(line) && line[index+1] == '(' {
				end := shellMatchingParen(line, index+1)
				if end == len(line) {
					continue
				}
				if index+2 >= len(line) || line[index+2] != '(' {
					scanShellFragment(line[index+2:end], references)
				}
				index = end
				continue
			}
			if char == '\\' && *quote != '\'' && index+1 < len(line) {
				index++
				continue
			}
			if char == *quote {
				*quote = 0
			}
			continue
		}
		if char == '#' && shellCommentStart(line, index) {
			break
		}
		if char == '\'' || char == '"' || char == '`' {
			*quote = char
			continue
		}
		if char == '\\' && index+1 < len(line) {
			index++
			continue
		}
		if (char == '$' || char == '<' || char == '>') && index+1 < len(line) && line[index+1] == '(' {
			end := shellMatchingParen(line, index+1)
			if end == len(line) {
				masked[index] = char
				masked[index+1] = line[index+1]
				index++
				continue
			}
			if char != '$' || index+2 >= len(line) || line[index+2] != '(' {
				scanShellFragment(line[index+2:end], references)
			}
			index = end
			continue
		}
		if char == '$' && index+1 < len(line) && line[index+1] == '{' {
			if end := shellMatchingBrace(line, index+1); end < len(line) {
				index = end
				continue
			}
		}
		masked[index] = char
	}
	return string(masked)
}

func scanShellFragment(fragment string, references map[string]bool) {
	quote := byte(0)
	addDirectShellHelpers(maskShellLine(fragment, &quote, references), references)
}

func scanHeredocSubstitutions(line string, references map[string]bool) {
	for index := 0; index+1 < len(line); index++ {
		if line[index] == '\\' {
			index++
			continue
		}
		if line[index] != '$' || line[index+1] != '(' {
			continue
		}
		end := shellMatchingParen(line, index+1)
		if index+2 >= len(line) || line[index+2] != '(' {
			scanShellFragment(line[index+2:end], references)
		}
		index = end
	}
}

func shellMatchingParen(line string, open int) int {
	depth := 0
	quote := byte(0)
	for index := open; index < len(line); index++ {
		char := line[index]
		if quote != 0 {
			if char == '\\' && quote != '\'' && index+1 < len(line) {
				index++
				continue
			}
			if char == quote {
				quote = 0
			}
			continue
		}
		if char == '\'' || char == '"' || char == '`' {
			quote = char
			continue
		}
		if char == '\\' && index+1 < len(line) {
			index++
			continue
		}
		switch char {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return len(line)
}

func shellMatchingBrace(line string, open int) int {
	depth := 0
	for index := open; index < len(line); index++ {
		if line[index] == '\\' && index+1 < len(line) {
			index++
			continue
		}
		switch line[index] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return len(line)
}

func shellCommentStart(line string, index int) bool {
	return index == 0 || strings.ContainsRune(" \t;|&(){}", rune(line[index-1]))
}

func addDirectShellHelpers(code string, references map[string]bool) {
	for _, expression := range []*regexp.Regexp{shellDirectStartRE, shellDirectBoundaryRE} {
		group := expression.SubexpIndex("helper")
		for _, match := range expression.FindAllStringSubmatchIndex(code, -1) {
			start, end := match[group*2], match[group*2+1]
			if start < 0 || end < 0 {
				continue
			}
			if end < len(code) && strings.ContainsRune("=([+-", rune(code[end])) {
				continue
			}
			references[code[start:end]] = true
		}
	}
}

func shellHeredocStart(line, code string) (string, bool, bool, bool) {
	for index := 0; index+1 < len(code); index++ {
		if code[index] != '<' || code[index+1] != '<' {
			continue
		}
		if index+2 < len(code) && code[index+2] == '<' {
			// Skip the whole here-string operator, including its final two bytes.
			index += 2
			continue
		}
		cursor := index + 2
		stripTabs := false
		if cursor < len(line) && line[cursor] == '-' {
			stripTabs = true
			cursor++
		}
		for cursor < len(line) && (line[cursor] == ' ' || line[cursor] == '\t') {
			cursor++
		}
		if cursor >= len(line) {
			return "", false, false, false
		}
		quoted := false
		quote := byte(0)
		if line[cursor] == '\'' || line[cursor] == '"' {
			quoted = true
			quote = line[cursor]
			cursor++
		} else if line[cursor] == '\\' {
			quoted = true
			cursor++
		}
		start := cursor
		for cursor < len(line) {
			if quote != 0 {
				if line[cursor] == quote {
					break
				}
			} else if strings.ContainsRune(" \t;|&<>", rune(line[cursor])) {
				break
			}
			cursor++
		}
		if cursor > start {
			return line[start:cursor], quoted, stripTabs, true
		}
	}
	return "", false, false, false
}
