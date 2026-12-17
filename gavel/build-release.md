# Build and Release

## Build and Test Rules

- Keep one build command, `./build.sh`, and route formatting, checks, tests, and packaging through it.
- Keep release work out of routine implementation.
- Require formatting, static checks, automated tests, and behavior-aligned docs to pass.
- Run `./build.sh --markdown` (`-m`) when only Markdown files changed since the last commit. It runs only the
  Markdown checks, refuses any other changed file, and never counts as release evidence.
- Put the project's own automated checks for every full build, every Markdown-only build, or both
  in an executable `gavel/check.sh`. The build runs it last with `full` or, under `--markdown`, `markdown`.
  Select each check by argument. Run only Markdown checks for `markdown`. Exit 0 if none apply.
  Exit nonzero if any selected check fails. This fails the build.

## Pre-Release Checklist

1. **Run prep.**
   - Write a release message of at most 80 bytes, on one line, that names the user-visible result and each
     AC in the batch, and no other AC.
   - Name each direct change inside that result, without an AC reference.
   - Meet the version-target rule in `## Project Practices`, if any.
   - Run `./build.sh prep vX.Y.Z "message"`; add `--dry-run` (`-n`) to look without writes.
   - Expect prep and release to write Git objects for their snapshots; a declined release leaves objects
     for Git to prune.
2. **Run the printed release command.**
   - Without `--yes`, check the candidate files and steps it shows, then approve its prompt to commit,
     build, install, tag, and push.
   - Append `--yes` (`-y`) only under `AGENTS.md` `## Release`, after its changed-path list.

## CHANGELOG Conventions

- Prep writes each `CHANGELOG.md` row; leave old rows as they are and add no backfill.

## Release History Format

- Start a new `history.md` with the heading `# <repository name> History` and the paragraph below.
- Head each release section `## vMAJOR.MINOR.PATCH`, newest first, from the first release after adoption.
- Write no section for a release with no decision and no accepted risk.
- Use only the labels `Decisions:` and `Risks:`, in that order; skip an empty label.
- Write each label on its own line, then one decision or accepted risk per bullet, with its reason, in
  condensed Simplified Technical English.
- Indent each later line of a bullet by two spaces.
- When a release replaces an earlier decision, add `(replaced in vX.Y.Z)`, with the new release's version,
  to the end of the old bullet.

> One section per release that made a decision or accepted a risk, newest first, with the reason for each. What a release changed is in `CHANGELOG.md` and git, and settled design is in `arch.md`. Search this file before you ask to reopen a decision.

## Project Practices
