# Build and Release

## Build and Test Rules

- Keep one build command, `./build.sh`, and route formatting, checks, tests, and packaging through it.
- Expect `./build.sh` to run the `gavel` release that its `_build_pin` line names. The first build on a new
  pin installs that release with `go install`, so it needs a usable Go toolchain.
- Expect a build to install executables into the Swift bin folder, `SWIFT_BIN_HOME` or `~/.local/bin`, only
  from a clean commit with a `vX.Y.Z` tag at `HEAD`. Any other build installs them into a private folder
  for the repository and prints its path.
- Keep release work out of routine implementation.
- Require formatting, static checks, automated tests, and behavior-aligned docs to pass.
- Run `./build.sh --markdown` (`-m`) when only Markdown files changed since the last commit. It runs only the
  Markdown checks, refuses any other changed file, and never counts as release evidence.

## Pre-Release Checklist

1. **Run prep.**
   - Write a release message of at most 80 bytes, on one line, that names the user-visible result and each
     AC in the batch, and no other AC.
   - Name each direct change inside that result, without an AC reference.
   - Meet the version-target rule in `## Project Practices`, if any.
   - Run `./build.sh prep vX.Y.Z "message"`; add `--dry-run` (`-n`) to look without writes or `swift` calls.
   - `--no-build` (`-B`) skips both builds and the install; the checks before the writes still run.
   - Expect prep and release to write Git objects for their snapshots; a declined release leaves objects
     for Git to prune.
   - Prep builds before its edits, then builds again after them and installs each executable product
     into the repository's private folder. Each build checks every release executable's `--version` and
     help before installation. A library-only package has nothing to probe or install. The Git tag versions the package.
   - A failure after writes prints a restore command for the planned files.
     Restoring those files overwrites later edits. It does not undo an installation.
2. **Run the printed release command.**
   - The command includes `--tree` with the snapshot prepared by prep. Release rejects a changed tree.
   - Without `--yes`, check the candidate files and steps it shows, then approve its prompt to commit,
     tag and push. Release does not rebuild or reinstall. If the new commit fails verification,
     the script prints a command to undo that commit and keep the files.
   - Append `--yes` (`-y`) only under `AGENTS.md` `## Release`, after its changed-path list.
   - After release, run `./build.sh` on the tagged commit to install the executables into the Swift bin
     folder.

## CHANGELOG Conventions

- Prep writes each `CHANGELOG.md` row; leave old rows as they are and add no backfill.

## Release History Format

- Start a new `history.md` with the heading `# <repository name> History` and the paragraph below.
- Head each release section `## vMAJOR.MINOR.PATCH`, newest first, from the first release after adoption.
- Order the labels `Added:`, `Changed:`, `Removed:`, `Deferred:`, `Decisions:`, `Risks:`; skip an empty label.
- Write each label on its own line, then one fact per bullet, in condensed Simplified Technical English.
- Indent each later line of a bullet by two spaces.

> One section per release, newest first: what the release added, changed, removed, or deferred in the product, its design, and its code, and why. Governance, toolchain, and release mechanics stay in `CHANGELOG.md` and git. Settled design is in `arch.md`. Search it to learn why a release changed the product.

## Project Practices
