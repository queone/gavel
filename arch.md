# How gavel works

`gavel` gives a repository a working agreement for coding agents, guides and a build script.
Each repository runs its own copies. The shared originals, called masters, live in `canon/`.
Keeping them separate lets a project set local rules and keep its own records.

## Folder map

| Path | Purpose |
|---|---|
| Repository root | `gavel` uses its own `AGENTS.md` agreement and Go `build.sh`. The root also holds the plan, history and [archived trial notes](next-steps.md). |
| `govna/` | The guides this project uses and its active written change plans (ACs). |
| `drift.sh` | Read-only check for missing or changed copies in Go and Rust projects. |
| `buildtest/` | Go tests for both build scripts and the drift check. |
| `canon/` | The shared agreement for code repositories and the masters below. |
| `canon/govna/` | The AC template and shared guides for development, builds, releases and children (repositories managed by a parent project). |
| `canon/starters/` | Initial documents for a new code repository. |
| `canon/stacks/` | Groups files by programming language. |
| `canon/stacks/<stack>/` | Files specific to Go, Rust or Swift. Each has a `.gitignore`. Go and Rust have a `build.sh`. |
| `canon/stacks/<stack>/govna/` | Rust and Swift replacements for selected shared guides. |
| `canon/doc/` | The agreement for a documentation-only repository (DOC). |
| `canon/doc/govna/` | The DOC editing guide. |
| `canon/doc/starters/` | Initial DOC files, including `.gitignore`. |
| `canon/child/` | An agreement that sends work on a child repository to the parent that manages it. |
| `canon/orphan/` | A notice for a former child whose parent no longer manages it. |
| [trial/](trial/) | Archived plans, comparisons and findings from testing `gavel`. |
| `trial/answers/` | Reviewers' answers on individual plans and changes. |
| `trial/reviews/` | Reviews of groups of tasks the framework handles. |

Use [the plan](plan.md) for open work and [history](history.md) for settled decisions.
The v0.6.0 history entry explains why plan review stays automatic.

## Choosing files for a repository

Follow [Adopting](README.md#adopting) for the steps and required version of the review tool `parle`.
For a new Go project, the paths on the right start at the project's root.

| Source in `gavel` | Destination |
|---|---|
| `canon/AGENTS.md` | `AGENTS.md` |
| `canon/govna/` | Same filenames under `govna/`. Copy `children.md` only when adding the first child. |
| `canon/stacks/go/build.sh` | `build.sh` |
| `canon/starters/` | `README.md`, `arch.md`, `plan.md` and `CHANGELOG.md` |
| `canon/stacks/go/.gitignore` | `.gitignore` |

A guide in a stack's `govna/` replaces the shared guide of the same name. Rust supplies its own
build and release guide and development guidelines. Swift replaces only the development guidelines.
DOC uses its own agreement, editing guide and starters, plus the shared `canon/govna/ac-template.md`.
For Rust, substitute `canon/stacks/rust/build.sh` and `canon/stacks/rust/.gitignore` in the table.
Go and Rust have self-contained scripts. The Rust script checks libraries and utilities with
Cargo. A full build installs utilities, including the build after prep edits. Release verifies
the prepared tree and commits, tags and pushes without rebuilding.

### Why the guides stay separate

Agents load `AGENTS.md` in every session. They load guides only when the work calls for them.
The guides differ by stack. Merging them into `AGENTS.md` would require a separate contract
master for each stack.

### Who owns each copy

- The project owns the starters, including `.gitignore`, after the first copy into a new repository.
- The project owns the text under `## Project Rules` in `AGENTS.md` and `## Project Practices` in
  guides that have that heading. The text above each heading comes from the master.
- `gavel` owns the whole build script and shared files without a local section, such as the AC template.

In this repository, `build.sh` and the guides in `govna/` match their masters byte for byte.
The root [Project Rules](AGENTS.md#project-rules) list the master locations, say when to use a
Plain session without a project contract and specify what to copy to adopters.
The local rules stay in `gavel`.

### Checking released copies

After a release changes `canon/`, the agent runs `./drift.sh` from the `gavel` root.
It checks this repository and the sibling folders named in the [private list](README.md#checking-for-drift).
Adoption status stays outside tracked files. Explicit paths bypass the list and select only
the requested folders. The script compares working files with the masters at the highest
local release tag. A missing, empty or unreadable list makes the default check incomplete.
The root manifest selects the script and guides. A lone `go.mod` selects Go and a lone
`Cargo.toml` selects Rust. With both or neither, an exact match to one tagged script selects
the language. An ambiguous project makes the check incomplete.

It checks the bytes above the first matching boundary in the agreement and the build and
development guides. It checks the entire change plan template and selected build script, including
whether the script is executable. Missing copies count as drift. A missing project folder
makes the check incomplete. The script skips children and starters. It cannot detect lost local
practices below a boundary. Review the adopter's diff after copying.

## From request to release

The [root agreement](AGENTS.md) governs work here. The Director is the person who requests the
change and makes the decisions. A review exchange with another reviewer runs through `parle`.

| # | Phase | State at the end | Review exchange |
|---|---|---|---|
| 1 | Request | The Director's request authorizes the agent to write the AC. | - |
| 2 | Draft | The agent has searched `history.md` and `plan.md` and written the AC under `govna/`. | - |
| 3 | Plan review | The agent has fixed clear errors and paired open choices with recommendations and tests. | Automatic, on the AC |
| 4 | Plan stop | The Director has the plan, review report and any numbered questions with recommendations. The agent stops at `Awaiting Implement.` | - |
| 5 | Implement | `Implement` approves the plan and recommendations. The agent records decisions, makes the change, adds tests, updates docs and checks the work. | - |
| 6 | Change review | The agent has fixed defects within scope and repeated the applicable checks. | Automatic, on the AC and full diff |
| 7 | Change stop | The agent has recorded approval, work and open items in the AC's Status section. The report ends with the release batch and `Package` or `rel`. The agent stops for the Director's review. | - |
| 8 | `Package` or `rel` | `Package` prepares the release and stops. `rel` runs the whole release, including preparation. | - |

The agent runs `./build.sh --markdown` when all changes since the last commit are Markdown.
Otherwise the agent runs `./build.sh`, unless a full build passed and only the active AC changed
since then. Release preparation requires a full build that covers the latest edit.

`parle guide` sets the round limits and says when to stop each exchange. The Director can request
one extra exchange at any point with `consult`.

The [Plan rules](AGENTS.md#plan) always require an AC for decisions about architecture, schemas,
dependencies, security, migrations, external integrations, destructive changes, governance,
continuous integration or releases. Other small, bounded, low-risk changes can go straight from
the request to the work and report, skipping the AC and both automatic reviews.
