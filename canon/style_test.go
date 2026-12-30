package canon

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ruleFiles are the canon masters whose top-level bullets are rules.
var ruleFiles = []string{
	"AGENTS.md",
	"doc/AGENTS.md",
	"child/AGENTS.md",
	"orphan/AGENTS.md",
	"gavel/development-guidelines.md",
	"stacks/rust/gavel/development-guidelines.md",
	"stacks/swift/gavel/development-guidelines.md",
	"doc/gavel/editing-guidelines.md",
}

// firstWords are the verbs and condition words a rule may start with. Add a
// word here only when a new rule uses it as a verb in the imperative.
var firstWords = map[string]bool{}

func init() {
	for w := range strings.FieldsSeq(`
		After Before For If In Just Otherwise When While
		Accept Add Append Apply Ask Avoid Back Bring Bump Check Confine Declare
		Describe Document Emit End Exit Fix Follow Give Grep Group Handle Include
		Keep Label Lead Leave List Make Move Name Open Order Prepare Preserve Print
		Propagate Put Raise Read Record Remove Report Require Review Run Scan Search
		Send Skip State Stop Surface Tell Test Treat Update Use Verify Work Write`) {
		firstWords[w] = true
	}
}

// scanRules returns "file:line: word" for each line that starts with "- ",
// at any indent, and whose first word is not in firstWords. It skips no code fence, so a
// fenced "- " line fails loudly instead of hiding a rule after it.
func scanRules(root string, files []string) ([]string, error) {
	var found []string
	for _, name := range files {
		f, err := os.Open(filepath.Join(root, name))
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		for n := 1; sc.Scan(); n++ {
			line := sc.Text()
			item, ok := strings.CutPrefix(strings.TrimLeft(line, " \t"), "- ")
			if !ok {
				continue
			}
			fields := strings.Fields(item)
			word := ""
			if len(fields) > 0 {
				word = strings.TrimRight(fields[0], ",:;")
			}
			if !firstWords[word] {
				found = append(found, fmt.Sprintf("%s:%d: %s", name, n, word))
			}
		}
		err = sc.Err()
		f.Close()
		if err != nil {
			return nil, err
		}
	}
	return found, nil
}

// TestCanonRulesStartWithAVerb checks that each canon rule bullet starts
// with a listed verb or condition word. It cannot tell whether the rest of
// the rule is a command.
func TestCanonRulesStartWithAVerb(t *testing.T) {
	t.Parallel()
	found, err := scanRules(".", ruleFiles)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) > 0 {
		t.Fatalf("start each rule with a verb or a condition word such as When; "+
			"if the word is a verb, add it to firstWords in canon/style_test.go:\n%s", strings.Join(found, "\n"))
	}
}

// TestScanRulesFindsNonCommand shows the scan names a rule that starts with a
// non-verb at any indent, passes a condition word and a listed nested bullet,
// and checks a line inside a code fence.
func TestScanRulesFindsNonCommand(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	name := "gavel/development-guidelines.md"
	text := "  - Removing behavior X needs no new test.\n\n- When X happens, do Y.\n" +
		"  - Keep the nested item.\n  - The nested item.\n```\n- Code line.\n```\n- Only after the fence.\n"
	if err := os.MkdirAll(filepath.Join(root, "gavel"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	found, err := scanRules(root, []string{name})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"gavel/development-guidelines.md:1: Removing", "gavel/development-guidelines.md:5: The",
		"gavel/development-guidelines.md:7: Code", "gavel/development-guidelines.md:9: Only"}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("found %q, want %q", found, want)
	}
	if _, err := scanRules(root, []string{"missing.md"}); err == nil {
		t.Fatal("a missing rule file passed")
	}
}
