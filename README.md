# gavel

`gavel` is a short form of the Govna agent framework. It holds a contract for coding agents (`AGENTS.md`),
a few guides, starter files, and a `build.sh` that builds, checks, prepares, and releases a repository.

`gavel` is a separate product from Govna for now. Govna stays the framework for every other repository.
Three clean releases in `parle` and `gavel` completed the proof. The comparison with Govna remains open.

## Layout

- `canon/`: the files that go into a repository.
- `buildtest/`: the Go tests for `canon/stacks/go/build.sh`. Run `go test ./buildtest/`.
- [Project Rules](AGENTS.md#project-rules) list the master files by folder and explain how to change
  and copy them. These rules stay in `gavel`.
- [Plan](plan.md) lists open work.
- [History](history.md) records settled decisions by release, including why plan review stays automatic.
- [Trial notes](next-steps.md) and [supporting files](trial/) preserve the original evidence.

`gavel` copies its shared contract, Go build script and guides from the canon.
The root `AGENTS.md` adds [Project Rules](AGENTS.md#project-rules) that say when to use a Plain
session, one with no project contract loaded.

## Adopting

There is no binary yet; copy the files by hand.

1. Copy `canon/AGENTS.md` to the repository root (`canon/doc/AGENTS.md` for a DOC repository). Put the
   repository's own rules under `## Project Rules`.
2. Copy the guides from `canon/govna/` into the repository's `govna/` folder. A guide under
   `canon/stacks/<stack>/govna/` replaces the one of the same name.
3. Copy `canon/stacks/go/build.sh` to the root and never edit it there.
4. Copy the starters from `canon/starters/` and the stack's `.gitignore` once, in a new repository.
5. Install `parle` v0.25.0 or later: its guide carries the review round limits that the contract leaves out.

Only Go has a `build.sh` master so far. The proof covered Go in `parle` and `gavel`.
The Rust, Swift and DOC files remain unproven.
