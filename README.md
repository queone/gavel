# gavel

`gavel` is a short form of the Govna agent framework. It holds a contract for coding agents (`AGENTS.md`),
a few guides, starter files, and a `build.sh` that builds, checks, prepares, and releases a repository.

`gavel` is a separate product from Govna for now. Govna stays the framework for every other repository.
`gavel` is proved in `parle` first and then compared with Govna.

## Layout

- `canon/`: the files that go into a repository. `upkeep.md` says which folder holds which master.
- `buildtest/`: the Go tests for `canon/stacks/go/build.sh`. Run `go test ./buildtest/`.
- `upkeep.md`: the rules for changing the canon. It is not copied into a repository.
- `next-steps.md` and `trial/`: the plan and the records of the trial.

`gavel` follows its own contract: the root `AGENTS.md`, `build.sh`, and the guides under `govna/` are copies
of the canon. `plan.md` holds the open work. A new canon rule is judged in a Plain session, as `upkeep.md` says.

## Adopting

There is no binary yet; copy the files by hand.

1. Copy `canon/AGENTS.md` to the repository root (`canon/doc/AGENTS.md` for a DOC repository). Put the
   repository's own rules under `## Project Rules`.
2. Copy the guides from `canon/govna/` into the repository's `govna/` folder. A guide under
   `canon/stacks/<stack>/govna/` replaces the one of the same name.
3. Copy `canon/stacks/go/build.sh` to the root and never edit it there.
4. Copy the starters from `canon/starters/` and the stack's `.gitignore` once, in a new repository.
5. Install `parle` v0.25.0 or later: its guide carries the review round limits that the contract leaves out.

Only Go has a `build.sh` master so far, and only Go is proved, in `parle`. The Rust, Swift, and DOC files
stay unproven until a second repository adopts `gavel`.
