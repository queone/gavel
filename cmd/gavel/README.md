# gavel

See the [project guide](../../README.md) for installation and migration.

### Usage

```text
gavel v0.43.0
Install, update and check shared project files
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
  gavel init go
```
