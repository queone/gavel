package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestPlainHelp(t *testing.T) {
	t.Parallel()
	plain := help(false)
	b, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, ok := strings.Cut(string(b), "### Usage\n\n```text\n")
	usage, _, closed := strings.Cut(block, "```")
	if !ok || !closed || usage != plain {
		t.Fatal("usage differs from help")
	}
	for _, part := range []string{"  gavel init go [MODULE-PATH]\n  gavel init rust|swift|doc\n", "MODULE-PATH adds go.mod\n", "  gavel update [PATH ...]\n", "  gavel drift [PATH ...]\n",
		"  update    Install or update shared files, keep local sections, print the steps left\n", "Examples\n  gavel update\n  gavel drift\n  gavel init doc\n"} {
		if strings.Count(plain, part) != 1 {
			t.Fatal(part)
		}
	}
	if strings.Count(plain, "\nExamples\n") != 1 || strings.Contains(plain, "\033") || strings.Contains(plain, "--all") || strings.Contains(plain, "-a,") {
		t.Fatal(plain)
	}
}

//gavel:serial it changes the environment
func TestHelpColor(t *testing.T) {
	plain := help(false)
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	body := help(colorEnabled(true))
	for _, heading := range []string{"Usage", "Commands", "Options", "Examples"} {
		if strings.Count(body, "\n\033[1m"+heading+"\033[0m\n") != 1 {
			t.Error(heading)
		}
	}
	if regexp.MustCompile("\033\\[[0-9;]*m").ReplaceAllString(body, "") != plain {
		t.Fatal("styled text differs")
	}
	if help(colorEnabled(false)) != plain {
		t.Fatal("color on pipe")
	}
	t.Setenv("NO_COLOR", "1")
	if help(colorEnabled(true)) != plain {
		t.Fatal("NO_COLOR")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if help(colorEnabled(true)) != plain {
		t.Fatal("dumb terminal")
	}
}
