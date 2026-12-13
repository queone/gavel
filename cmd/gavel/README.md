# gavel

See the [project guide](../../README.md) for installation and migration.

### Usage

```text
gavel v0.14.0
Install, update and check shared project files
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
  gavel drift --all
```
