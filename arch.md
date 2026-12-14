# How gavel works

`gavel` gives a repository a working agreement for coding agents, guides and a build script.
Each repository runs its own copies. The shared originals, called masters, live in `canon/`.
Keeping them separate lets a project set local rules and keep its own records.

## Folder map

| Path | Purpose |
|---|---|
| Repository root | `gavel` uses its own `AGENTS.md` agreement and Go `build.sh`. See the [plan](plan.md), [history](history.md) and [archived trial notes](trial/next-steps.md). The v0.6.0 history entry explains why plan review stays automatic. |
| `gavel/` | The guides this project uses and its active written change plans (ACs). |
| `cmd/gavel/` and `internal/gavel/` | Install, update and check the embedded Go, Rust, Swift and DOC canon. |
| `buildtest/` | Build and install tests. `internal/gavel/` tests project file checks. |
| `canon/` | The shared agreement, the masters below and `embed.go` to package them. |
| `canon/gavel/` | The AC template and shared guides for development, builds, releases and children (repositories managed by a parent project). |
| `canon/starters/` | Initial documents for a new code repository. |
| `canon/stacks/` | Groups files by programming language. |
| `canon/stacks/<stack>/` | Files specific to Go, Rust or Swift. Each has a `.gitignore` and a `build.sh`. |
| `canon/stacks/<stack>/gavel/` | Rust and Swift replacements for selected shared guides. |
| `canon/doc/` | The agreement and `build.sh` for a documentation-only repository (DOC). |
| `canon/doc/gavel/` | The DOC editing guide. |
| `canon/doc/starters/` | Initial DOC files, including `.gitignore`. |
| `canon/child/` | An agreement that sends work on a child repository to the parent that manages it. |
| `canon/orphan/` | A notice for a former child whose parent no longer manages it. |
| [trial/](trial/) | Archived plans, comparisons and findings from testing `gavel`. |
| `trial/answers/` | Reviewers' answers on individual plans and changes. |
| `trial/reviews/` | Reviews of groups of tasks the framework handles. |

## Which file carries each job

The numbers are Govna's 64 jobs in the [job map](trial/job-map.md). A `##` name is a section of
`AGENTS.md`. Guide and script names are a project's copies. A `canon/` path has no copy here.

| Job group | Jobs | Carried by |
|---|---|---|
| Who decides, and which rules govern | 01 03 05 09 10 12 | The opening lines of `AGENTS.md`, `## Roles` and `## Approvals And Git`. 12: [none, by decision](trial/next-steps.md#step-3-decisions-walking-trialjob-mapmd-the-director), no rule for work in another repository (stop 1, 2026-12-12). |
| Sub-agents and reviews | 11 13 | `## Approvals And Git` and `## Consultation`; the review tool `parle`. |
| Writing and keeping the rules | 02 07 08 30 | `## Roles`, `## Changes` and `## Release`; `history.md`; the root [Project Rules](AGENTS.md#project-rules), which ask for a Plain session. |
| Plain reports | 04 | `## Plan` and `## Review`; each agent's own config holds chat style. |
| Direct change or AC, approval and scope | 14-23 | `## Plan` and `## Changes`; `gavel/ac-template.md`. |
| Checks, review and the report | 25-29 49 | `## Changes`, `## Review` and `## Consultation`; `gavel/build-release.md`; `build.sh`; `parle`. |
| Tests and docs in the same pass | 24 33 40 42 | `## Changes`; `gavel/development-guidelines.md`; the starters in `canon/starters/`; the root Project Rules keep `build.sh` self-contained. |
| Ideas and plan numbers | 31 32 35 | `plan.md`; `## Review` and `## Release`; the plan check and identifier scan in `build.sh`. |
| Data, errors, dependencies and code practice | 37-39 41 43 44 | `gavel/ac-template.md` for migrations; `gavel/development-guidelines.md`; `build.sh` for errors that name a remedy. 37 and 39: [none, by decision](trial/next-steps.md#step-3-decisions-walking-trialjob-mapmd-the-director), Govna's general data advice was cut, since no failure was found that it prevents (stop 3, 2026-12-12). |
| Utility help and versions | 45-47 | `gavel/development-guidelines.md`; the help and version probes in `build.sh`; the Swift script has none. |
| DOC links and editing | 48 | `canon/doc/AGENTS.md` and `canon/doc/gavel/editing-guidelines.md` cover links. `canon/doc/build.sh` checks identifiers and `plan.md`. |
| Stack builds and installs | 50-52 57 | `build.sh`; `canon/stacks/<stack>/gavel/build-release.md` for Rust and Swift. |
| Release | 34 36 53-56 58-60 | `## Release`, `build.sh` and `.gitignore`. Code projects also use `gavel/build-release.md` and `history.md`. |
| Canon copies and their updates | 06 61 62 | `gavel init`, `gavel drift` and `gavel update`; the root Project Rules. For 62, an ordinary AC in the adopter replaces Govna's adoption plans. |
| Parents and children | 63 64 | `canon/gavel/children.md`; `canon/child/AGENTS.md` and `canon/orphan/AGENTS.md`; `build.sh`. |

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

A guide in a stack's `gavel/` replaces the shared guide of the same name. Rust and Swift each supply
their own build and release guide and development guidelines.
For Rust or Swift, substitute that stack's `build.sh` and `.gitignore` in the table.
Each script is self-contained. The Rust script uses Cargo and the Swift script uses SwiftPM. In both,
a full build installs utilities, including the build after prep edits, and release verifies the
prepared tree and commits, tags and pushes without rebuilding. The Swift tag alone holds the version.

DOC uses the agreement, editing guide, script and four starters under `canon/doc/`, plus the shared
`canon/gavel/ac-template.md`. It has no children. With no language manifest, the binary identifies
DOC by matching the installed script to a released DOC script. The script checks Markdown and
`plan.md`, then supports prep and release for both `vX.Y.Z` and dated `vYY.MM.DDa` tags.

### Shared prep and release checks

The four scripts share identical sections for the identifier scan, plan check, changelog checks,
AC cleanup and release code. The identifier scan waits for `git ls-files` or, outside Git,
`find` to finish. A failed listing stops the build or prep even if it returned some paths.
The scan reports listing failures separately from errors reading a listed file.

Prep refuses a symbolic link at `CHANGELOG.md` before it writes
anything and checks again before inserting the row. It compares the planned paths to Git's
list of changed paths. A zero byte separates names, and a rename counts as a deletion and an
addition. Only Rust allows an extra change to `Cargo.lock`.

Prep and release resolve `HEAD` directly and compare it with the full branch reference.
An empty listing alone cannot establish that a branch has no commits. Git must also confirm
that the named reference is absent. Diagnostic output stays separate from the commit ID.
Release records the full branch name and the commit at `HEAD`, or the absence of a first commit.
After approval, it checks both again before staging or retrying a release. The branch must
still be the default recorded for `origin`, or `main` if Git records none.

Release previews and runs `git commit --cleanup=verbatim` so Git keeps the approved message,
including trailing spaces and tabs. Release checks the stored message before tagging and
checks it again when retrying an existing commit.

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

The binary embeds the canon for its own version. Each project runs its own Bash copy of
`build.sh`, so different releases can use different build logic. The release index holds SHA-256
hashes by master path and tag. A versioned parent and its children must match that tag. For
earlier gavel releases, the tag's guide paths determine which names to hash. Update checks the
project's existing layout against those hashes. It checks Git at each original path before
moving the whole old folder to `gavel/`. Compatibility with Govna ended with that folder rename.
Drift checks offline and writes nothing.

After a canon release run `gavel drift --all` from the gavel root. For each drifted adopter,
write a separate change plan (AC) there to run `gavel update`. Take each AC through its own
approval stops and release.

`README.md` holds the steps: [Adopting](README.md#adopting), [Former children](README.md#former-children),
[Updating an earlier gavel project](README.md#updating-an-earlier-gavel-project),
[Moving from Govna](README.md#moving-from-govna), [Checking for drift](README.md#checking-for-drift)
and [Preparing the embedded canon](README.md#preparing-the-embedded-canon).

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
