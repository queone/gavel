# Children

A child is a separate Git repository that this parent imports at a pinned version and that has no roadmap of
its own. `gavel/children.txt` names each child. Give a repository with its own roadmap, or a second
developing consumer, its own full adoption instead.

## Add Or Drop A Child

- Add a child under an AC: add its path to `gavel/children.txt`, below the `gavel-children-v1` line; copy
  `gavel`'s `canon/child/AGENTS.md` and this parent's `build.sh` into it, and a `.gitignore` and a
  `CHANGELOG.md` starter only where it has none. For a first child, also copy this file into `gavel/`.
- Drop a child under an AC: remove its line from `gavel/children.txt`, and copy `gavel`'s
  `canon/orphan/AGENTS.md` over its `AGENTS.md`. After the last child, delete `gavel/children.txt` and
  `gavel/children.md`.

Use the parent's `gavel update` and `gavel drift` to update and check all listed children.
Keep the whole child guide, child agreement and parent-stack build script in sync.

## Work

- Before any command that may write or build in a child, prep and release included, add that child as a
  writable session directory: `--add-dir <path>` in Claude Code or Codex CLI, or `/add-dir <path>` during
  a Claude Code session.
- Treat a child named in the AC's In Scope as primary scope.
- Allow no bare AC, AT, or IE identifier in child files or child release messages.
- Keep a child's own rules in the parent's `## Project Rules`, under a `###` heading named for the child.
- Make a new child pass its own `./build.sh` before the parent's next full build.
- Build the parent against each changed child through a local override while you work.
- Send each changed child's diff for review with the parent's.

## Release

- Treat a child as changed when its tree or commits differ from its latest tag, or when it has no tag.
- `Package` approves each changed child's prep, the override removal, and the pin update; `rel` also approves
  each changed child's release and the parent's release.
- Stage 1, while any child is changed: pick each changed child's version from its own changes, write its
  message in plain words with no AC reference, and run its prep in the child.
  Under `Package`, stop with the line `Package paused for child releases.` and each child's release command.
  Under `rel`, run each child's printed release command with `--yes`.
- Stage 2, when no child is changed: remove each local override that points to a child, move each pin to
  the child's latest tag, run the full build, then run the parent's prep.
- List each child release before the parent's in the report, and each change to the dependency file
  beyond the pin lines.
- Stop before the pin update when a child release fails.
- Keep every published child tag unchanged; fix a failure after one forward, with a child patch release, and
  say so in the report.

## Go Commands

- Use `go work init . <child>` for a child override, then set its `go` line to match `go.mod` with
  `go work edit -go=<version>`; use `go work use <child>` when `go.work` exists.
- Detect an override in a `go.mod` `replace` directive and in the workspace that `go env GOWORK` names.
- Move a pin with `go mod edit -dropreplace=<module>[@<version>]`, as the directive reads, when a replace
  points to the child, then `go get <module>@<tag>`.
- Set `GOPRIVATE` or `GOPROXY=direct` when `go get` cannot see a just-pushed tag.

## Rust Commands

- Use a `[patch]` entry with a `path` for a child override.
- Detect an override in a `path` dependency or `[patch]` entry in `Cargo.toml` or `.cargo/config.toml`.
- Move a pin by setting the dependency's `tag`, removing the override, then running `cargo update -p <crate>`.

## Swift Commands

- Use `swift package edit --path <child> <package>` for a child override.
- Detect an override in `.package(path:)` and in edit mode.
- Move a pin by setting the version in `Package.swift`, in place of any `.package(path:)` entry; run
  `swift package unedit <package>` for an edited package, then `swift package resolve`.
