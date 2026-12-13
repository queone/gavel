// Command gavel installs and checks released project files.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/queone/gavel/internal/gavel"
)

const programVersion = "0.14.0"

const description = `Install, update and check shared project files
github.com/queone/gavel

Usage
  gavel init go|rust
  gavel update [PATH ... | --all]
  gavel drift [PATH ... | --all]
  gavel version

Commands
  init      Write shared files and starters in a new Git repository
  update    Check all targets, then write shared files and keep local sections
  drift     Check shared files offline without writing files
  version   Print the embedded canon version without writing files

Options
  -a, --all       Select the gavel root and private siblings
  -h, -?, --help  Show help
  -v, --version   Show the version

Examples
  gavel init go
  gavel update .
  gavel drift --all`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"help"}
	}
	version := "v" + programVersion
	if len(args) == 1 {
		switch args[0] {
		case "-v", "--version", "version":
			fmt.Println("gavel", version)
			return
		case "-h", "-?", "--help", "help":
			name, body := "gavel", description
			if info, err := os.Stdout.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "" && os.Getenv("TERM") != "dumb" && os.Getenv("NO_COLOR") == "" {
				name = "\033[1;97mgavel\033[0m"
				lines := strings.Split(body, "\n")
				lines[0] = "\033[37m" + lines[0] + "\033[0m"
				lines[1] = "\033[90m" + lines[1] + "\033[0m"
				body = strings.Join(lines, "\n")
			}
			fmt.Println(name, version)
			fmt.Println(body)
			return
		}
	}
	os.Exit(gavel.Run(version, args, os.Stdout, os.Stderr))
}
