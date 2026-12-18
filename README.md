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

To adopt `gavel` in a repository, or to update one that has it, ask the agent to "run gavel update".
A rule in the agreement, under `## Approvals And Git`, makes that request the approval to run the
command and, after it exits 0, to finish each step that it prints, in the project's own text only.
A session that has not loaded the rule, as in a new repository, may ask first. The release still
waits for you.

`gavel update` reads the state of the Git root:

- A root with no `AGENTS.md` is a new repository. Start a Go project that has no `go.mod` with
  `gavel init go <module-path>`, which creates `go.mod` and then installs. For Rust or Swift, create the manifest first:
  `cargo init --lib --vcs none` or `swift package init --type empty`.
  The manifest names the stack. Update installs the agreement, guides, executable Bash build script
  and starters, including `.gitignore`. It leaves child repositories alone, and it refuses if any
  destination exists. A new DOC project has no manifest, so start it with `gavel init doc`.
  `gavel init go`, `gavel init rust` and `gavel init swift` do the same install by name.
- A root with a `gavel` agreement gets its shared files updated, as the paragraphs below say.
- A root with an entry named `govna` is refused first, whatever else it holds. For a project on
  Govna, use the [hand steps](#moving-from-govna).

After a successful run, update prints `PATH: finish by hand:` and a numbered list for each root with a
step left. After an install, the first step tells the agent to read the root's new `AGENTS.md` at once,
since a session loads it only at startup, and to finish the review of a plan or a change before it
shows you that work. The next step
says to add local rules under `## Project Rules` and local guide text under `## Project Practices`.
`gavel init` prints the same steps. In a code project, while `history.md` holds an `Added:`, `Changed:`,
`Removed:` or `Deferred:` label, the step is the request to trim that file. Update prints the request
on each run until the trim is done.

In every project, `./build.sh` runs `gavel build`, which holds the build. The script pins one
`gavel` release in its `_build_pin` line, which it installs once into a cache that only you can write.
Start-up works offline once that binary is cached. The first install needs the Go modules and a usable
Go toolchain, in a Rust, Swift or DOC project too, even for `--help`.
Outside the Codex sandbox, the build installs utilities into Go's, Cargo's or Swift's bin folder only from
a clean commit with a `vX.Y.Z` tag; any other build installs them into a private folder for the
repository and prints its path.
Each executed top-level test must pause, skip, or carry a `//gavel:serial <reason>` line.
See [Making Go tests parallel](#making-go-tests-parallel).

In a DOC project, the built-in checks for Markdown identifiers and the layout of `plan.md` write
nothing. An optional project script can write files.
Choose one release format for the project, either `vX.Y.Z` or a date such as `v26.12.14a`.
For dated releases, start with `a` each day and use the next letter for each later release that day.

A Swift project builds a SwiftPM package with Swift 6 on macOS. Its bin folder is `SWIFT_BIN_HOME`, or
`~/.local/bin` when that is unset.

For an existing adoption run `gavel drift`, then ask the agent to "run gavel update". The request
approves the run, which applies released rules and makes no new decision, so it needs no change plan.
A new project rule still needs the project's own approval.
Review the Git diff and run the project's build. Both commands default to the current directory
and accept one or more paths instead. The binary uses its embedded canon offline.
Each update target and child must be a Git root. The binary checks every target before writing.
It preserves local sections from the first exact heading
through the end, skips starters and replaces whole files without local sections, including `build.sh`.
A copy must match the release that its `AGENTS.md` names. Unknown bytes, missing files, downgrades and links in place
of shared files block the update. Resolve differences in Git before trying again.
An older identity alone is clean when all shared files match both releases apart from that
version. Only a shared text change, including a child's, advances the parent's identity.
Restoring execute permission alone keeps the old version.

Update checks Git in each repository before writing anything. A planned destination must be
tracked and clean in the index and working tree. A file that an install creates skips these checks,
since the work tree held no file there. Update respects Git's `core.fileMode` setting.
It refuses files Git cannot verify, including paths marked assume-unchanged or skip-worktree.
Even a script-only text update can need a
new identity, so uncommitted local rules in `AGENTS.md` block that update. The error names the
file. Finish that work first. Edits outside the planned writes can stay. Use Git for recovery
if a write fails partway.

## Running project checks

From v0.59.0, `./build.sh` runs an executable `gavel/check.sh` twice: before its first step and
after its last. Use a script you trust. The build follows links and runs the script even if Git
ignores it.

1. Put your checks in `gavel/check.sh` and run `chmod +x gavel/check.sh`. If a wrapper calls
   `./build.sh`, move only its checks into the script to avoid starting another build.
2. Read both arguments. The first is `before` or `after`. The second is the tier: `default`, or
   the word you pass with `./build.sh -c TIER`. `./build.sh --markdown` makes only the `after`
   call, with `markdown`. Choose the checks of each tier in the script. Exit nonzero for a tier
   you do not know, and when a check fails, so the build fails too.
3. Test utilities in the `after` call of a full build. When the build made utilities,
   `$GAVEL_CHECK_BIN` is a folder with them there, and `PATH` starts with it. Every other call
   has no such folder and your own `PATH`, where an older utility may be.
4. Keep logs and other evidence in a folder of your own. The build keeps none, and its
   temporary folders are gone when it ends.
5. After updating, run `./build.sh` and check that the script runs at the start and at the end.
   The build then prints the time of each stage. A script written for v0.58.0 gets `before`
   where it got `full`, so rewrite it.

In a Go, Rust or Swift project, keep the script a short launcher and put its logic in Go tests under
`gavel/check/`. From v0.67.0 the build refuses a script with more than 40 lines of code, where blank
lines and lines that start with `#` do not count. It also refuses a script with no `_test.go` file
under `gavel/check/`. The first build after an update fails in a project that breaks either rule.
A DOC project has neither rule.

Drop a local rule only when the script runs the same check at the same time. This includes
checks after every DOC change. Keep rules that need a person, judgment or a different time.

## Making Go tests parallel

From v0.34.0 the Go build checks parallel and serial runs. `gavel update` does not change test
code, and a request to run it does not approve edits to test code. Ask the agent to convert the
tests in the change that updates a Go project:

1. Run `./build.sh`. The step "Check that tests run in parallel" names each test to convert.
2. Call `t.Parallel()` in each named test. Mark a test serial instead, with
   `//gavel:serial <what it changes>` on the line right above its `func` line, when it changes the
   environment, the working folder or package state, itself or through a helper.
3. When a test of a package starts failing at random, run `go test -race` on that package.
   A race run over a whole large module can take more than an hour.
4. When a parallel run exposes a real bug, mark that test serial and name the bug as its reason.
   Name the bug in the report as a follow-up idea. It goes into the project's `plan.md` only when
   the Director says so, as the agreement requires.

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

The first build may fail: `gavel`'s build runs checks that Govna's did not, such as the Go check in
[Making Go tests parallel](#making-go-tests-parallel). Plan the fixes in the move's AC.

`gavel`'s agreement governs the move from its start, not Govna's. Before step 1, read the agreement
that step 1 installs: `canon/doc/AGENTS.md` for DOC or `canon/AGENTS.md` for code, at the tag. Finish
the review of the move's AC before the Director first sees the AC. Finish the review of the change
before the Director first sees the change.

1. Save local sections, ACs and child paths. If `gavel/` is occupied, stop and resolve the
   collision with the owner. Move the existing `govna/` directory to `gavel/` by hand.
   Keep plans and local files. Copy `canon/doc/AGENTS.md` for DOC or `canon/AGENTS.md` for code
   to the project root and replace the identity placeholder `vX.Y.Z` with that tag.
   Restore the project's rules under `## Project Rules`. Update rules that refer to Govna's
   layout. If `CLAUDE.md` is a symlink to `AGENTS.md`, delete the symlink.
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
6. Remove old AC pointers from `plan.md` by hand once, including any pointer to the active AC.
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
10. For code, once `gavel drift` exits 0, run `gavel update` and finish what it prints. It writes no
    file then. While `history.md` holds an `Added:`, `Changed:`, `Removed:` or `Deferred:` label, it
    prints the request to trim that file to the format in `gavel/build-release.md`.

## Checking for drift

Each project's build prints a notice when a newer `gavel` on `PATH` finds drift there. `gavel drift`
checks the current project, or each path given, and writes nothing.
In each drifted adopter, the Director asks the agent to "run gavel update".
The release of each update still waits for the Director.

The binary selects Go from a root `go.mod`, Rust from a root `Cargo.toml` or Swift from a root
`Package.swift`, and refuses more than one. With none, the project's `build.sh` must match a released
script: the shared script names DOC, and an older script names its own stack. Otherwise the check is
incomplete.
Keep DOC projects free of those root manifests and `gavel/children.txt`, and expect the Markdown
check to scan any root `arch.md` or `history.md`.

Drift prints the version it checks. Exit 0 means clean. Exit 1 means a missing or different shared
file or lost execute permission. Exit 2 means bad input or an incomplete check, even with drift.
Parents with children include the whole `gavel/children.md` guide and each child named in
`gavel/children.txt`. The child gets the whole child agreement and its parent's script.

## Preparing the embedded canon

Before prep, run
`GAVEL_INDEX=vX.Y.Z go test ./internal/gavel -run '^TestReleaseIndex$' -count=1`
with the shipping tag. It writes that release's fingerprints to `internal/gavel/releases/index.json`.
The hashes cover the owned bytes of each file and the full copies used for init.
Each entry in the last commit is a released one. The command keeps those as they are, and drops
any before v0.16.0, since the binary reads no earlier release. It accepts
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
