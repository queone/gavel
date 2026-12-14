# How gavel works

`gavel` gives a repository a working agreement for coding agents, guides and a build script.
Each repository runs its own copies. The shared originals, called masters, live in `canon/`.
Keeping them separate lets a project set local rules and keep its own records.

## Folder map

| Path | Purpose |
|---|---|
| Repository root | `gavel` uses its own `AGENTS.md` agreement and Go `build.sh`. See the plan, history and [archived trial notes](trial/next-steps.md). |
| `gavel/` | The guides this project uses and its active written change plans (ACs). |
| `cmd/gavel/` and `internal/gavel/` | Install, update and check the embedded Go and Rust canon. |
| `buildtest/` | Build and install tests. `internal/gavel/` tests project file checks. |
| `canon/` | The shared agreement, the masters below and `embed.go` to package them. |
| `canon/gavel/` | The AC template and shared guides for development, builds, releases and children (repositories managed by a parent project). |
| `canon/starters/` | Initial documents for a new code repository. |
| `canon/stacks/` | Groups files by programming language. |
| `canon/stacks/<stack>/` | Files specific to Go, Rust or Swift. Each has a `.gitignore`. Go and Rust have a `build.sh`. |
| `canon/stacks/<stack>/gavel/` | Rust and Swift replacements for selected shared guides. |
| `canon/doc/` | The agreement for a documentation-only repository (DOC). |
| `canon/doc/gavel/` | The DOC editing guide. |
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
| `canon/gavel/` | Same filenames under `gavel/`. Copy `children.md` only when adding the first child. |
| `canon/stacks/go/build.sh` | `build.sh` |
| `canon/starters/` | `README.md`, `arch.md`, `plan.md` and `CHANGELOG.md` |
| `canon/stacks/go/.gitignore` | `.gitignore` |

A guide in a stack's `gavel/` replaces the shared guide of the same name. Rust supplies its own
build and release guide and development guidelines. Swift replaces only the development guidelines.
DOC uses its own agreement, editing guide and starters, plus the shared `canon/gavel/ac-template.md`.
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

In this repository, `build.sh` and the guides in `gavel/` match their masters byte for byte.
The root [Project Rules](AGENTS.md#project-rules) list the master locations, say when to use a
Plain session without a project contract and specify what to copy to adopters.
The local rules stay in `gavel`.

### Checking released copies

Go is required. Install with `go install github.com/queone/gavel/cmd/gavel@latest`.
The binary embeds the canon for its own version. Each project runs its own Bash copy of
`build.sh`, so different releases can use different build logic. Bare `gavel` prints help.
Use `gavel version` to identify the release and `gavel init go` or `gavel init rust` in a fresh Git root.
Move Govna projects by the [hand steps](README.md#moving-from-govna) first. Compatibility ended
with the folder rename. A [former child](README.md#former-children) can adopt independently.

For earlier gavel releases, the tag's guide paths determine which names to hash. Update checks
the project's existing layout against those hashes. It checks Git at each original path before
moving the whole old folder to `gavel/`. It preserves untracked plans, local sections and child
paths. It changes the registry header to `gavel-children-v1`. An occupied destination blocks the
move. Review [local links and environment settings](README.md#updating-an-earlier-gavel-project)
by hand. Continue the active AC and run prep from the new layout.

`gavel drift` and `gavel update` default to the working directory. Both accept explicit paths.
Only drift accepts `--all` or `-a` for the root and the [private list](README.md#checking-for-drift).
A lone root manifest selects Go or Rust. Otherwise a unique released script selects the stack.
Both include children from `gavel/children.txt`. Drift checks offline and writes nothing.
After a canon release run `gavel drift --all` from the gavel root. For each drifted adopter,
write a separate change plan (AC) there to run `gavel update`. Take each AC through its own
approval stops and release.

Update checks all targets before writing. It rejects downgrades and unknown shared bytes.
The release index holds SHA-256 hashes by master path and tag. A versioned parent and its
children must match that tag. Without an identity, each file can match a different release.
If the shared files match both releases except for an older identity version, drift is clean.
A shared text change anywhere in that parent or its children advances the identity.
An execute-bit repair alone leaves it unchanged.

Each pending write requires a clean tracked file in its own Git repository. Staged or unstaged
work in any destination blocks the whole update. For example, local edits in `AGENTS.md` block
a script-only text update that must advance the identity. Other edits can stay. Finish a manual
Govna move before updating files changed by that move.
Update keeps local bytes from the first exact boundary onward, skips starters and replaces the
whole executable script. Review the Git diff. Use Git for recovery after a partial write.
[Before prep](README.md#preparing-the-embedded-canon), refresh the root identity and index.

## From request to release

The [root agreement](AGENTS.md) governs work here. The Director is the person who requests the
change and makes the decisions. A review exchange with another reviewer runs through `parle`.

| # | Phase | State at the end | Review exchange |
|---|---|---|---|
| 1 | Request | The Director's request authorizes the agent to write the AC. | - |
| 2 | Draft | The agent has searched `history.md` and `plan.md` and written the AC under `gavel/`. | - |
| 3 | Plan review | The agent has fixed clear errors and paired open choices with recommendations and tests. | Automatic, on the AC |
| 4 | Plan stop | The Director has the plan, review report and any numbered questions with recommendations. The agent stops at `Awaiting Implement.` | - |
| 5 | Implement | `Implement` approves the plan and recommendations. The agent records decisions, makes the change, adds tests, updates docs and checks the work. | - |
| 6 | Change review | The agent has fixed defects within scope and repeated the applicable checks. | Automatic, on the AC and full diff |
| 7 | Change stop | The agent has recorded approval, work and open items in the AC's Status section. The report names the release batch. Each reply ends with `Awaiting Package or rel.` while the change waits for release. The agent stops for the Director's review. | - |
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
