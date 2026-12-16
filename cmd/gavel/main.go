// Command gavel installs and checks released project files.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/queone/gavel/internal/build"
	"github.com/queone/gavel/internal/gavel"
)

const programVersion = "0.47.0"

const description = `Install, update and check shared project files
github.com/queone/gavel

Usage
  gavel init go|rust|swift|doc
  gavel update [PATH ...]
  gavel drift [PATH ... | --all]
  gavel build STACK PIN [-v] [-m]
  gavel version

Commands
  init      Write shared files and starters in a new Git repository
  update    Check all targets, then write shared files and keep local sections
  drift     Check shared files offline without writing files
  build     Build the repository; ./build.sh runs it with its stack and pin
  version   Print the embedded canon version without writing files

Options
  -a, --all       Drift only: check the gavel root and private siblings
  -h, -?, --help  Show help
  -v, --version   Show the version

Examples
  gavel drift --all
  gavel update
  gavel init go`

func help(color bool) string {
	name, body := "gavel", description
	if color {
		name = "\033[1;97mgavel\033[0m"
		lines := strings.Split(body, "\n")
		lines[0] = "\033[37m" + lines[0] + "\033[0m"
		lines[1] = "\033[90m" + lines[1] + "\033[0m"
		for i, line := range lines {
			switch line {
			case "Usage", "Commands", "Options", "Examples":
				lines[i] = "\033[1m" + line + "\033[0m"
			}
		}
		body = strings.Join(lines, "\n")
	}
	return name + " v" + programVersion + "\n" + body + "\n"
}

func colorEnabled(terminal bool) bool {
	return terminal && os.Getenv("TERM") != "" && os.Getenv("TERM") != "dumb" && os.Getenv("NO_COLOR") == ""
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"help"}
	}
	version := "v" + programVersion
	if args[0] == "build" {
		os.Exit(build.Main(version, args[1:], os.Stdout, os.Stderr))
	}
	if len(args) == 1 {
		switch args[0] {
		case "-v", "--version", "version":
			// A release probes this, so a missing index entry stops it before install, tag and push.
			if !gavel.Indexed(version) {
				fmt.Fprintf(os.Stderr, "gavel: no fingerprints for %s; before prep, run GAVEL_INDEX=%s go test ./internal/gavel -run '^TestReleaseIndex$' -count=1; after a failed release, roll forward as README.md says\n", version, version)
				os.Exit(2)
			}
			fmt.Println("gavel", gavel.Label(version))
			return
		case "-h", "-?", "--help", "help":
			info, err := os.Stdout.Stat()
			fmt.Print(help(colorEnabled(err == nil && info.Mode()&os.ModeCharDevice != 0)))
			return
		}
	}
	os.Exit(gavel.Run(version, args, os.Stdout, os.Stderr))
}
