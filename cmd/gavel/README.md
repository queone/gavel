# gavel

See the [project guide](../../README.md) for installation and migration.

### Usage

```text
gavel v0.100.0
Install, update and check shared project files
github.com/queone/gavel

Usage
  gavel update [PATH ...]
  gavel init go [MODULE-PATH]
  gavel init rust|swift|doc
  gavel drift [PATH ...]
  gavel build PIN [-v] [-m]
  gavel version

Commands
  update    Install or update shared files, keep local sections, print the steps left
  init      Write shared files and starters in a new Git repository; MODULE-PATH adds go.mod
  drift     Check shared files offline without writing files
  build     Build the repository; ./build.sh runs it with its pin
  version   Print the embedded canon version without writing files

Options
  -h, -?, --help  Show help
  -v, --version   Show the version

Examples
  gavel update
  gavel drift
  gavel init doc
```
