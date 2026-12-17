# gavel

`gavel` gives coding agents a project agreement (`AGENTS.md`), guides, starters and a
`build.sh` that checks, prepares and releases a repository. It no longer shares a file layout
or command settings with Govna. `gavel` is the lighter, faster form of Govna.
Govna is frozen. Each repository that uses Govna will move to `gavel`.
Govna stays usable, and it is the reference for judging whether `gavel` should grow.
See [Moving from Govna](#moving-from-govna) for the manual move.

## Layout

- `canon/` holds the masters and `embed.go`, which packages them for the binary.
- `cmd/gavel/` and `internal/gavel/` install and check shared files in Go, Rust, Swift and
  documentation-only projects (DOC).
- `internal/buildtest/` tests the `build.sh` launcher and one full build per stack; unit tests in
  `internal/build/` cover each other build check. Run `go test ./internal/gavel/` for project file checks.
- [Project Rules](AGENTS.md#project-rules) list the master files by folder and explain how to change
  and copy them. These rules stay in `gavel`.
- [Plan](plan.md) lists open work.
- [History](history.md) records settled decisions by release, including why plan review stays automatic.
- The [job map](arch.md#which-file-carries-each-job) explains all 64 jobs.
  Read the decisions in the original evidence with `git show v0.22.0:trial/next-steps.md`.

`gavel` copies its shared contract, Go build script and guides from the canon.
The root `AGENTS.md` adds [Project Rules](AGENTS.md#project-rules) that say when to use a Plain
session, one with no project contract loaded.

## Adopting

Go is required to install the binary for every stack. Run
`go install github.com/queone/gavel/cmd/gavel@latest`. Put Go's binary folder on your PATH.
Install `parle` v0.25.0 or later for reviews. Run `gavel` for help or `gavel version` for the canon version.

Run `gavel init go`, `gavel init rust`, `gavel init swift` or `gavel init doc` at a new Git repository's root.
For Go, Rust or Swift, create the manifest first: `go mod init <module-path>`, `cargo init --lib --vcs none`
or `swift package init --type empty`. The manifest names the stack, and `gavel init` refuses without it.
It installs the agreement, guides, executable Bash build script and starters, including `.gitignore`.
It leaves child repositories alone. It refuses if any destination exists.
Add local rules under `## Project Rules` and
local guide text under `## Project Practices`.

In every project, `./build.sh` runs `gavel build`, which holds the build. The script pins one
`gavel` release in its `_build_pin` line, which it installs once into a cache that only you can write.
Start-up works offline once that binary is cached. The first install needs the Go modules and a usable
Go toolchain, in a Rust, Swift or DOC project too, even for `--help`.
Outside the Codex sandbox, the build installs utilities into Go's, Cargo's or Swift's bin folder only from
a clean commit with a `vX.Y.Z` tag; any other build installs them into a private folder for the
repository and prints its path.
Each executed top-level test must pause, skip, or carry a `//gavel:serial <reason>` line.
See [Making Go tests parallel](#making-go-tests-parallel).

In a DOC project, the build checks Markdown identifiers and the layout of `plan.md` without writing
files. Choose one release format for the project, either `vX.Y.Z` or a date such as `v26.12.14a`.
For dated releases, start with `a` each day and use the next letter for each later release that day.

A Swift project builds a SwiftPM package with Swift 6 on macOS. Its bin folder is `SWIFT_BIN_HOME`, or
`~/.local/bin` when that is unset.

For an existing adoption run `gavel drift`, then `gavel update` under an approved change plan.
Review the Git diff and run the project's build. Both commands default to the current directory
and accept one or more paths instead. The binary uses its embedded canon offline.
Each update target and child must be a Git root. The binary checks every target before writing.
It preserves local sections from the first exact heading
through the end, skips starters and replaces whole files without local sections, including `build.sh`.
A marked copy must match the stated release. In an older unmarked copy each shared file may
come from a different gavel release. Unknown bytes, missing files, downgrades and links in place
of shared files block the update. Resolve differences in Git before trying again.
An older identity alone is clean when all shared files match both releases apart from that
version. Only a shared text change, including a child's, advances the parent's identity.
Restoring execute permission alone keeps the old version.

Update checks Git in each repository before writing anything. A planned destination must be
tracked and clean in the index and working tree. Update respects Git's `core.fileMode` setting.
It refuses files Git cannot verify, including paths marked assume-unchanged or skip-worktree.
Even a script-only text update can need a
new identity, so uncommitted local rules in `AGENTS.md` block that update. The error names the
file. Finish that work first. Edits outside the planned writes can stay. Use Git for recovery
if a write fails partway.

## Updating an earlier gavel project

This route is for projects already using a gavel release with a `govna/` folder.
For a Govna project use the [hand steps](#moving-from-govna) instead.

1. Check `git status --short --untracked-files=all` and `gavel drift`. Old paths count as drift.
   The new `gavel/` destination must be free. If both names exist, stop and ask the owner to
   choose a safe relocation. Do not merge folders or delete local work.
2. After plan approval run `gavel update` from the project root. It validates old shared files
   and checks Git before moving anything. It checks files whose bytes or mode will change.
   Files that only move keep their local edits. A child list must be tracked and clean because its
   header changes to `gavel-children-v1`. The paths below the header stay the same.
3. Continue the active AC at the same filename under `gavel/`. The whole directory moves,
   including untracked plans and hidden files. Review the diff and check untracked files too.
   Keep local sections intact. Resolve any refusal with the owner before retrying.
4. Remove old AC pointers from `plan.md` by hand once, including any pointer to the active AC.
   Keep each idea in its original section with its number and wording. Remove the arrow or Markdown
   link and any link definition it alone uses. Keep descriptive link text as plain words.
   If the pointer is the whole entry, read the moved AC or its Git history and write the idea in
   its place. If the meaning is unclear, ask the owner before removing the pointer.

   Before the hand edit:

   ```markdown
   ### Deferred

   - IE<A>: Export the [list of skipped files][export].

   [export]: govna/ac3-export.md

   ### Open

   - IE<B>: → govna/ac7-report.md
   ```

   After the hand edit, using the summary in `gavel/ac7-report.md`:

   ```markdown
   ### Deferred

   - IE<A>: Export the list of skipped files.

   ### Open

   - IE<B>: Show skipped files in the import report.
   ```

   Before building, check other local docs and settings for old paths.
   Check ignore rules for the new directory and scratch names. Replace `GOVNA_FORCE_TTY`
   with `GAVEL_FORCE_TTY`, and remove `GOVNA_PREP_VALIDATION_TOKEN` and `GOVNA_PREP_CARGO_TARGET_DIR`,
   wherever configured.
5. Run `gavel drift` and `./build.sh`. Review the change and release it in this project.
   Prep selects the approved AC from `gavel/`.

## Making Go tests parallel

From v0.34.0 the Go build checks parallel and serial runs. `gavel update` does not change test
code, so convert the tests in the change that updates a Go project:

1. Run `./build.sh`. The step "Check that tests run in parallel" names each test to convert.
2. Call `t.Parallel()` in each named test. Mark a test serial instead, with
   `//gavel:serial <what it changes>` on the line right above its `func` line, when it changes the
   environment, the working folder or package state, itself or through a helper.
3. When a test of a package starts failing at random, run `go test -race` on that package.
   A race run over a whole large module can take more than an hour.
4. When a parallel run exposes a real bug, mark that test serial and name the bug as its reason.
   Record the bug in the project's `plan.md`, and fix it later.

## Former children

A former child has an agreement and build script already. Use the tag printed by `gavel version`
and the [file map](arch.md#folder-map) to adopt it as a standalone Go, Rust or Swift project by hand.
Save local work. Replace the former child notice with the tagged `canon/AGENTS.md`, fill in its
version and restore any project rules held by the parent. Copy the stack's executable script,
template and guides into place. Keep existing starters, adding only those missing. Check
`gavel drift` and run the full build. Reserve `gavel init` for new projects.

## Moving from Govna

These steps cover Go, Rust, Swift and DOC. Skip the final Govna sync. Use the tag printed by `gavel version`.
Complete these hand steps first. The binary has no Govna fingerprints.
Read each original with `git show <tag>:<path>` from the framework root. For example,
`git show <tag>:canon/AGENTS.md` prints the released agreement.

1. Save local sections, ACs and child paths. If `gavel/` is occupied, stop and resolve the
   collision with the owner. Move the existing `govna/` directory to `gavel/` by hand.
   Keep plans and local files. Copy `canon/doc/AGENTS.md` for DOC or `canon/AGENTS.md` for code
   to the project root and replace the identity placeholder `vX.Y.Z` with that tag.
   Restore the project's rules under `## Project Rules`. Update rules that refer to Govna's
   layout. In code projects, point the Product Direction rule to `arch.md`.
   If `CLAUDE.md` is a symlink to `AGENTS.md`, delete the symlink.
2. Copy `canon/gavel/ac-template.md` to `gavel/`. For DOC, copy `canon/doc/gavel/editing-guidelines.md`
   there too. For code, copy `build-release.md` and
   `development-guidelines.md` into that folder from `canon/gavel/` for Go, or from
   `canon/stacks/<stack>/gavel/` for Rust and Swift. Restore each guide's local text under
   `## Project Practices`. The template has no local section.
   If a code project has children, install the complete `canon/gavel/children.md` guide. Change only
   the header of `gavel/children.txt` to `gavel-children-v1`. Put `canon/child/AGENTS.md` and
   the executable parent script in each child after preserving any local rules in the parent.
3. Copy `canon/build.sh` to the project root as `build.sh`; every stack uses the same script.
   Run `chmod +x build.sh` there. Delete the project's tests of Govna's old `build.sh`.
4. Remove the following files if present, plus any other Govna-only files left in `gavel/`
   by older versions. Check the old release or project history to identify them. Stop and ask
   before removing a file if it holds local text or its ownership is unclear. Keep all other
   local files, including the root `README.md`.

   - `gavel/audit.md`
   - `gavel/canon-baseline.txt`
   - `gavel/development-cycle.md`
   - `gavel/editing-cycle.md`
   - `gavel/metadata.txt`
   - `gavel/preserve.txt`
   - `gavel/README.md`
   - `gavel/release.md`
   - `gavel/roles.md`

5. Add `.env` to `.gitignore` if it is missing. If Git already tracks a `.env` file, stop and ask the owner.
6. Remove old AC pointers from `plan.md` by hand as shown in step 4 of
   [Updating an earlier gavel project](#updating-an-earlier-gavel-project).
   Follow that step for other local paths, environment variables and ignore rules too.
   Fix references to removed files in the root `arch.md` and `README.md`. The build rejects bare
   change plan (AC) numbers in these docs. Replace old AC references with the release numbers
   that shipped the work.
7. For DOC, keep Content Direction in `plan.md` and follow `canon/doc/starters/plan.md`.
   For code, move Product Direction from `plan.md` to `arch.md` and follow `canon/starters/plan.md`.
   Keep ideas under Deferred or Open with their numbers. Use `git log -p plan.md`
   to set Highest IE number used to the largest idea number ever used, including removed ideas.
   Older Govna versions allowed 120 characters per line. Current Govna and `gavel` use 110,
   so you may need to rewrap `plan.md`. Stop and ask before dropping any section without a
   clear destination.
8. If the Unreleased row in `CHANGELOG.md` lists work, check the release history. Clear the row's
   summary only after confirming that all the listed work shipped. Run `./build.sh` in the project.
   Fix project tests that pin Govna's document layout and rerun the build. Report unrelated failures.
9. Check the diff for lost rules and practices. Run `gavel drift` in the project. If the hand
   copies match, `gavel update` has nothing to write. Finish the migration through its own release
   before asking update to overwrite any file changed during the move.
   Add the sibling folder name to the private list and run `gavel drift --all` from the framework root.

To trim a code project's `history.md` later, see [Trimming an older history.md](#trimming-an-older-historymd).

## Trimming an older history.md

Since v0.55.0, `history.md` keeps only each release's decisions and accepted risks. After `gavel update`
has written the new format to `gavel/build-release.md`, give the agent this request:

> Trim `history.md` to `## Release History Format` in `gavel/build-release.md`. Before you edit, stop and
> ask if that format still names an `Added:` label, if `history.md` differs between the newest tag and the
> last commit, or if it has uncommitted changes. Do the trim yourself, and commit no script. Keep each
> version's `Decisions:` block and `Risks:` block. Drop each `Added:`, `Changed:`, `Removed:` and
> `Deferred:` block: its label, its bullets and their indented lines. Under `Risks:`, drop each bullet that
> starts `After release` or `After-release`, with its indented lines, unless it states a risk and no check.
> Keep any text that fits none of these. Drop a label left with no bullet, and a version heading left with
> nothing under it. Replace the intro paragraph with the format's, and add this line under it, with that
> tag: "The full text up to TAG, with the blocks that some bullets here refer to, is in
> `git show TAG:./history.md`, run from this folder." Then prove the trim. For the last commit's file and
> for the new one, list each non-blank line under a `Decisions:` or `Risks:` label, each with its version
> and its label. The first list, less the dropped bullets, must equal the second. After the proof, where a
> dropped bullet says that it replaces a kept decision, add `(replaced in vX.Y.Z)`, with the dropped
> bullet's version, to the end of that decision. Last, change each link into a dropped section to plain
> words. Report the line counts of both files, each kept `After release` bullet, each kept text that fit no
> rule, and each mark.

## Checking for drift

The Director runs `gavel drift --all` from the gavel root whenever they choose. Keep the list and output
private. The Director runs `gavel update` from each drifted adopter.
Take each update through the adopter's own approval stops and release. Only drift accepts `--all` or `-a`.
It checks the root and reads `$XDG_CONFIG_HOME/gavel/adopters.txt`. Never combine paths with `--all`.
If `XDG_CONFIG_HOME` is empty or unset, use `$HOME/.config/gavel/adopters.txt`.
The selected base directory must be absolute. Create the list yourself outside the repository.

The binary selects Go from a root `go.mod`, Rust from a root `Cargo.toml` or Swift from a root
`Package.swift`, and refuses more than one. With none, the project's `build.sh` must match a released
script: the shared script names DOC, and an older script names its own stack. Otherwise the check is
incomplete.
Keep DOC projects free of those root manifests and `gavel/children.txt`, and expect the Markdown
check to scan any root `arch.md` or `history.md`.

Use one literal sibling folder name per line, relative to the physical parent of `gavel`. Spaces and
dots in names are fine. Do not use paths, `.`, `..` or comments. The binary ignores blank
lines, repeated names and its own folder name. A missing, unreadable or empty list, a list
with no sibling names or an invalid entry makes the check incomplete. It still checks the
root and valid entries. Explicit paths bypass the list and resolve from the caller's folder.

Drift prints the version it checks. Exit 0 means clean. Exit 1 means a missing or different shared
file or lost execute permission. Exit 2 means bad input or an incomplete check, even with drift.
Parents with children include the whole `gavel/children.md` guide and each child named in
`gavel/children.txt`. The child gets the whole child agreement and its parent's script.

## Preparing the embedded canon

Before prep, run
`GAVEL_INDEX=vX.Y.Z go test ./internal/gavel -run '^TestReleaseIndex$' -count=1`
with the shipping tag. It writes that release's fingerprints to `internal/gavel/releases/index.json`.
The hashes cover the owned bytes of each file and the full copies used for init.
Each entry in the last commit is a released one. The command keeps those as they are. It accepts
only the next patch, minor or major version after the higher of the newest entry and the
`programVersion` in the last commit. It replaces an uncommitted entry, so run it again
after a later change to a master or to the tag. A test run without `GAVEL_INDEX` writes nothing.

`gavel --version` fails when its version has no entry, so a release without one stops after the
local commit, with `--version failed with exit status`. Roll forward; a rerun fails the same way.
Check that `go run ./cmd/gavel --version` names the missing version and that `HEAD` holds the release
message. Leave that commit in place. Run the command above with the next patch after the failed
version, or the patch its refusal names, then prep that version with a message that names no AC. For this recovery
only, run the full build after prep, because before prep it fails on the failed version. Then run the
printed release command. The failed version never gets a tag.

The version in the root agreement changes only when the release changes the root's shared text:
the text above `## Project Rules` in `AGENTS.md`, the text above `## Project Practices` in the
guides, or any of `build.sh` and `gavel/ac-template.md`. The command above sets it: it checks the
root as `gavel drift` does against the version in the last commit's line, and sets the shipping tag
when that finds a change. Otherwise the root keeps its older version; an older version alone is not
drift. Rerun the command after a later change to the root's shared text. The master keeps `vX.Y.Z`.
In the same way, a release that changes the code under `internal/build` sets `_build_pin` in
`canon/build.sh` to the shipping tag, so projects drift only when that code changes.
The full build fails until you do. When such a release rolls forward, move the pin to the new version too.
Run the full build from a checkout with all tags. Prep sets the binary version.
A development build refuses writes if its embedded files differ from its version's fingerprints.
