# gavel

`gavel` is a short form of the Govna agent framework. It holds a contract for coding agents (`AGENTS.md`),
a few guides, starter files, and a `build.sh` that builds, checks, prepares, and releases a repository.

`gavel` is a separate product from Govna for now. Three clean releases in the trial repo and `gavel`
completed the proof. The comparison with Govna remains open.

## Layout

- `canon/`: the files that go into a repository.
- `drift.sh` checks the shared files in Go and Rust projects that use `gavel` (adopters).
- `buildtest/` tests the build scripts and the drift check. Run `go test ./buildtest/`.
- [Project Rules](AGENTS.md#project-rules) list the master files by folder and explain how to change
  and copy them. These rules stay in `gavel`.
- [Plan](plan.md) lists open work.
- [History](history.md) records settled decisions by release, including why plan review stays automatic.
- [Trial notes](next-steps.md) and [supporting files](trial/) preserve the original evidence.

`gavel` copies its shared contract, Go build script and guides from the canon.
The root `AGENTS.md` adds [Project Rules](AGENTS.md#project-rules) that say when to use a Plain
session, one with no project contract loaded.

## Adopting

Copy the files by hand.

1. Copy `canon/AGENTS.md` to the repository root (`canon/doc/AGENTS.md` for a DOC repository). Put the
   repository's own rules under `## Project Rules`.
2. Copy the guides from `canon/govna/` into the repository's `govna/` folder. A guide under
   `canon/stacks/<stack>/govna/` replaces the one of the same name.
3. Copy `canon/stacks/go/build.sh` or `canon/stacks/rust/build.sh` to the root as an executable
   `build.sh` and never edit it there.
4. Copy the starters from `canon/starters/` and the stack's `.gitignore` once, in a new repository.
5. Install `parle` v0.25.0 or later: its guide carries the review round limits that the contract leaves out.

Go and Rust have build scripts. The original proof covered Go. Swift and DOC still need scripts.

## Moving from Govna

These steps cover Go and Rust. Skip the final Govna sync. Copy from the same release tag used by
[the drift check](#checking-for-drift), even if the working files have newer changes.
Read each original with `git show <tag>:<path>` from the framework root. For example,
`git show <tag>:canon/AGENTS.md` prints the released agreement.

1. Save the local sections before replacing files. Copy `canon/AGENTS.md` to the project root
   and restore the project's rules under `## Project Rules`. Update rules that refer to Govna's
   layout. For example, point the Product Direction rule to `arch.md` instead of `plan.md`.
   If `CLAUDE.md` is a symlink to `AGENTS.md`, delete the symlink.
2. Copy `canon/govna/ac-template.md` to `govna/`. Copy `build-release.md` and
   `development-guidelines.md` into that folder from `canon/govna/` for Go or
   `canon/stacks/rust/govna/` for Rust. Restore each guide's local text under
   `## Project Practices`. The template has no local section.
3. Copy `canon/stacks/go/build.sh` or `canon/stacks/rust/build.sh` to the project root as
   `build.sh`. Run `chmod +x build.sh` there. Delete the project's tests of Govna's old `build.sh`.
4. Remove the following files if present, plus any other Govna-only files left in `govna/`
   by older versions. Check the old release or project history to identify them. Stop and ask
   before removing a file if it holds local text or its ownership is unclear. Keep all other
   local files, including the root `README.md`.

   - `govna/audit.md`
   - `govna/canon-baseline.txt`
   - `govna/development-cycle.md`
   - `govna/metadata.txt`
   - `govna/preserve.txt`
   - `govna/README.md`
   - `govna/roles.md`

5. Fix references to removed files in the root `arch.md` and `README.md`. The build rejects bare
   change plan (AC) numbers in these docs. Replace old AC references with the release numbers
   that shipped the work.
6. Move Product Direction from `plan.md` to `arch.md`. Follow `canon/starters/plan.md` for
   the layout. Keep ideas under Deferred or Open with their numbers. Use `git log -p plan.md`
   to set Highest IE number used to the largest idea number ever used, including removed ideas.
   Older Govna versions allowed 120 characters per line. Current Govna and `gavel` use 110,
   so you may need to rewrap `plan.md`. Stop and ask before dropping any section without a
   clear destination.
7. If the Unreleased row in `CHANGELOG.md` lists work, check the release history. Clear the row's
   summary only after confirming that all the listed work shipped. Run `./build.sh` in the project.
   Fix project tests that pin Govna's document layout and rerun the build. Report unrelated failures.
8. Add the project's sibling folder name to the private list below. Run `./drift.sh` from
   the framework root. Check the project's diff for lost local rules and practices.

## Checking for drift

After each release that changes `canon/`, run `./drift.sh` from the `gavel` root with Bash 5 or
later and Git. Keep the list and the output private. Write no adopter name into a tracked file.
The script uses the highest local `vMAJOR.MINOR.PATCH` tag in `gavel`. It does not fetch tags.

With no paths, the script checks `gavel` and reads `$XDG_CONFIG_HOME/gavel/adopters.txt`.
If `XDG_CONFIG_HOME` is empty or unset, it uses `$HOME/.config/gavel/adopters.txt`.
The selected base directory must be absolute. Create the list yourself outside the repository.

The script selects Go from a root `go.mod` or Rust from a root `Cargo.toml`. With both files
or neither, the project's `build.sh` must match exactly one released script. Otherwise the
check is incomplete. Both modes use the selected language's guides and script.

Use one literal sibling folder name per line, relative to the physical parent of `gavel`. Spaces and
dots in names are fine. Do not use paths, `.`, `..` or comments. The script ignores blank
lines, repeated names and its own folder name. A missing, unreadable or empty list, a list
with no sibling names or an invalid entry makes the check incomplete. It still checks the
root and valid entries. Explicit paths bypass the list and resolve from the caller's folder.

### Usage

```text
Usage: ./drift.sh [PATH ...]
Check Go and Rust copies against the latest local gavel release without changing them.
No paths: check gavel and the siblings in $XDG_CONFIG_HOME/gavel/adopters.txt.
Paths: check only the folders supplied.
Exit: 0 match, 1 drift, 2 incomplete check or invalid input.
```

The check covers the shared parts of `AGENTS.md`, `govna/build-release.md` and
`govna/development-guidelines.md`, the full `govna/ac-template.md` and the full executable
`build.sh`. A missing copy counts as drift. A missing adopter folder makes the check incomplete.
It skips starters, children and local sections. Check the adopter's diff for lost local text.
Drift goes to standard output. Incomplete checks go to standard error and take precedence.
