# gavel

`gavel` is a short form of the Govna agent framework. It holds a contract for coding agents (`AGENTS.md`),
a few guides, starter files, and a `build.sh` that builds, checks, prepares, and releases a repository.

`gavel` is a separate product from Govna for now. Govna stays the framework for every other repository.
Three clean releases in `parle` and `gavel` completed the proof. The comparison with Govna remains open.

## Layout

- `canon/`: the files that go into a repository.
- `drift.sh` checks the shared files in Go projects that use `gavel` (adopters).
- `buildtest/` tests the Go build script and the drift check. Run `go test ./buildtest/`.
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
3. Copy `canon/stacks/go/build.sh` to the root and never edit it there.
4. Copy the starters from `canon/starters/` and the stack's `.gitignore` once, in a new repository.
5. Install `parle` v0.25.0 or later: its guide carries the review round limits that the contract leaves out.

Only Go has a `build.sh` master so far. The proof covered Go in `parle` and `gavel`.
The Rust, Swift and DOC files remain unproven.

## Checking for drift

After each release that changes `canon/`, run the example from the `gavel` root with Bash 5 or
later and Git. Report differences and incomplete checks. Pass one or more Go adopter folders.
The script uses the highest local `vMAJOR.MINOR.PATCH` tag in `gavel`. It does not fetch tags.

### Usage

```text
Usage: ./drift.sh PATH [PATH ...]
Check Go adopter files against the latest local gavel release without changing them.
Example: ./drift.sh . ../parle
Exit: 0 match, 1 drift, 2 incomplete check or invalid input.
```

The check covers the shared parts of `AGENTS.md`, `govna/build-release.md` and
`govna/development-guidelines.md`, the full `govna/ac-template.md` and the full executable
`build.sh`. A missing copy counts as drift. A missing adopter folder makes the check incomplete.
It skips starters, children and local sections. Check the adopter's diff for lost local text.
Drift goes to standard output. Incomplete checks go to standard error and take precedence.
