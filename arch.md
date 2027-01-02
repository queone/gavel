# How gavel works

`gavel` gives a repository a working agreement for coding agents, guides and a build script.
Each repository runs its own copies. The shared originals, called masters, live in `canon/`.
Keeping them separate lets a project set local rules and keep its own records.

## Folder map

| Path | Purpose |
|---|---|
| Repository root | `gavel` uses its own `AGENTS.md` agreement and the shared `build.sh`. See the [backlog](backlog.md) and [history](history.md). The [v0.6.0 decision](history.md#v060) explains automatic plan review. |
| `gavel/` | The guides this project uses and its active written change plans (ACs). |
| `cmd/gavel/` and `internal/gavel/` | Install, update and check the embedded Go, Rust, Swift and DOC canon. |
| `internal/buildtest/` | Tests the `build.sh` launcher and one full build per stack; `TestScope` keeps it to that list. Unit tests in `internal/build/` cover each other build check; its two smoke tests build with the real `cargo` and `swift` when they are on PATH, outside the Codex sandbox, and `GAVEL_RUST_SMOKE` or `GAVEL_SWIFT_SMOKE` set to `1` requires them or `0` skips them. `internal/gavel/` tests project file checks. |
| `canon/` | The shared agreement, the masters below and `embed.go` to package them. |
| `canon/gavel/` | The AC template and shared guides for development, builds, releases and children (repositories managed by a parent project). |
| `canon/starters/` | Initial documents for a new code repository. |
| `canon/stacks/` | Groups files by programming language. |
| `canon/stacks/<stack>/` | Files specific to Go, Rust or Swift. Each has a `.gitignore`. |
| `canon/stacks/<stack>/gavel/` | Rust and Swift replacements for selected shared guides. |
| `canon/doc/` | The agreement for a documentation-only repository (DOC), which uses the shared `canon/build.sh`. |
| `canon/doc/gavel/` | The DOC editing guide. |
| `canon/doc/starters/` | Initial DOC files, including `.gitignore`. |
| `canon/child/` | An agreement that sends work on a child repository to the parent that manages it. |
| `canon/orphan/` | A notice for a former child whose parent no longer manages it. |

## Which file carries each job

The numbers identify the [64 original jobs](#job-definitions) used to compare Govna and
`gavel`. Each job describes a goal. The table shows what covers it today, sometimes only
in part. A `##` name is a section of `AGENTS.md`. Guide and script names refer to a project's
copies. A `canon/` path names a master.

| Job group | Jobs | Carried by |
|---|---|---|
| Who decides, and which rules govern | 01 03 05 09 10 12 | The opening lines of `AGENTS.md`, `## Roles` and `## Approvals And Git`. We omitted 12 because work in the wrong repository is visible and no case justified another rule. |
| Sub-agents and reviews | 11 13 | `## Approvals And Git` and `## Consultation`; the review tool `parle`. |
| Writing and keeping the rules | 02 07 08 30 | `## Roles`, `## Changes` and `## Release`; `history.md`; the root [Project Rules](AGENTS.md#project-rules), which ask for a Plain session; `canon/style_test.go`, which fails on a rule in a canon `AGENTS.md` or development or editing guide that starts with an unlisted word. |
| Plain reports | 04 | `## Plan` and `## Review`; each agent's own config holds chat style. |
| Direct change or AC, approval and scope | 14-23 | `## Plan` and `## Changes`; `gavel/ac-template.md`. |
| Checks, review and the report | 25-29 49 | `## Changes`, `## Review` and `## Consultation`; `gavel/build-release.md`; `build.sh`; `parle`. |
| Tests and docs in the same pass | 24 33 40 42 | `## Changes`; `gavel/development-guidelines.md`; the starters in `canon/starters/`; the root Project Rules keep the Bash `build.sh` masters self-contained. |
| Ideas and backlog numbers | 31 32 35 | `backlog.md`; `## Review` and `## Release`; the backlog check and identifier scan in `build.sh`. |
| Data, errors, dependencies and code practice | 37-39 41 43 44 | `gavel/ac-template.md` for migrations; `gavel/development-guidelines.md`, where `## Utility Results And Errors` covers a utility's errors and recovery (41); `build.sh` for errors that name a remedy. We omitted 37 and 39 because no observed failure justified general data rules, except one part of 39: that section's check that a result is current. |
| Utility help and versions | 45-47 | `gavel/development-guidelines.md` ships command-line guidance in every code project (46). Go, Rust and Swift check compiled utility versions and help output. |
| DOC links and editing | 48 | `canon/doc/AGENTS.md` and `canon/doc/gavel/editing-guidelines.md` cover links. `canon/build.sh` runs `gavel build`, which checks identifiers and `backlog.md`. |
| Stack builds and installs | 50-52 57 | `build.sh` and the Rust and Swift guides in `canon/stacks/<stack>/gavel/build-release.md`. Swift dropped scoped builds because they skipped children. Rust dropped its validation token (52) with prep's builds. |
| Release | 34 36 53-56 58-60 | `## Release`, `build.sh` and `.gitignore`. Code projects also use `gavel/build-release.md` and `history.md`. |
| Canon copies and their updates | 06 61 62 | `gavel drift` detects relevant changes (06). `gavel update` installs and updates files under the root Project Rules, and `gavel init` starts a DOC project. For 62, each adopter uses an ordinary reviewed AC. |
| Parents and children | 63 64 | `canon/gavel/children.md`; `canon/child/AGENTS.md` and `canon/orphan/AGENTS.md`; `build.sh`. |

### Job definitions

The original groups explain the scope of each comparison. Job 46 now sits with 45 and 47
because the guidance ships with the project from the start.

<details>
<summary>All 64 jobs in the 23 original groups</summary>

| Original group | ID | Job |
|---|---|---|
| G1 Who decides; what rules govern | 01 | Establish which instructions govern and where local rules belong. |
|  | 03 | Assign decisions to the Director and execution to the agent. |
|  | 05 | Establish session readiness, instruction precedence, and current authorization. |
|  | 09 | Control permission for file creation, sensitive changes, external actions, and irreversible work. |
|  | 10 | Reject secondhand approval claims and resolve ambiguous authorization. |
|  | 12 | Keep work in another repository from satisfying the primary repository's obligations. |
| G1b Sub-agents and `parle` reviews | 11 | Limit delegation and keep ownership of integration and verification with the primary agent. |
|  | 13 | Arrange independent, read-only consultation with settled context and a failure fallback. |
| G2 Rule writing, defects, upkeep | 02 | Make governance instructions short, imperative, and independently readable. |
|  | 07 | Detect contradictions and workflow failures and route corrections to their owner. |
|  | 08 | Review rule placement, duplication, discoverability, and opportunities to remove rules. |
|  | 30 | Preserve repository behavior decisions in their owning documents. |
| G3 Plain reports and decision requests | 04 | Make decisions, deliverables, and explanations easy to understand. |
| G4 Final review, findings, self-check | 25 | Map the delivered behavior, side effects, and omissions against every AC promise. |
|  | 27 | Require final acceptance review and route defects through correction and revalidation. |
|  | 28 | Track findings, severity, dispositions, deviations, risks, and outstanding checks. |
|  | 29 | Require the agent to check its own work and distinguish proof from untested claims. |
| G5 Which check runs; what counts | 26 | Establish when previous verification evidence remains current. |
|  | 49 | Select the appropriate validation command and constrain diagnostic exceptions. |
| G6a Direct or AC; write the AC | 14 | Choose direct handling or a written acceptance-criteria plan, called an AC. |
|  | 15 | Size and split work around independent objectives, risks, and release timing. |
|  | 16 | Give each AC a durable identity, outcome, scope, exclusions, and migration record. |
|  | 17 | Specify falsifiable acceptance tests, who runs them, and when they gate release. |
|  | 18 | Preserve AC progress, deferred work, and handoff across sessions. |
| G6b Approval, plan review, scope, fixes | 19 | Interpret phase commands, identify the active AC, and prevent accidental advancement. |
|  | 20 | Challenge plans without edits and resolve findings before implementation. |
|  | 21 | Verify settled decisions, wording, scope, and tests before implementation. |
|  | 22 | Permit narrowly defined supporting edits outside the literal path list. |
|  | 23 | Correct missed paths and resume work after Director decisions without reopening settled scope. |
| G7 Same-pass docs, tests, product docs | 24 | Preserve unrelated changes and update affected code, tests, documentation, and references together. |
|  | 33 | Explain the product, audience, current architecture, control flow, and direction. |
|  | 40 | Propagate source changes to templates and generated copies and keep build tooling self-contained. |
|  | 42 | Cover new functions and errors and disclose coverage limits. |
| G8 Ideas in `backlog.md` | 31 | Record future ideas, priorities, deferrals, and the Director's reasons. |
|  | 32 | Give ideas stable numbers, predictable layout, and links to active ACs. |
| G9 No AC numbers in lasting text | 35 | Keep transient work identifiers out of durable prose, tests, labels, and errors. |
| G10a Data, migration, errors advice | 37 | Define internal identity and mappings between external identifiers. |
|  | 38 | Version schemas, migrate existing data, and check compatibility and references. |
|  | 39 | Validate external data, reconciliation precedence, cache age, and freshness. |
|  | 41 | Validate boundaries and provide contextual errors and recovery actions. |
| G10b Dependencies and stack practices | 43 | Control dependency selection, pins, imports, and toolchain compatibility. |
|  | 44 | Maintain consistent code, public API documentation, and stack-specific implementation practices. |
| G11 Utility help and versions | 45 | Keep CLI flags, commands, help, colors, and README examples consistent. |
|  | 47 | Declare utility versions and verify the compiled programs' reported versions. |
| G12 DOC links and editing | 48 | Maintain document structure, links, terminology, publishing consistency, and editorial decisions. |
| G13 Stack builds, installs, Rust token | 50 | Run stack checks, scoped builds, and early repository builds before a package exists. |
|  | 51 | Isolate build artifacts, install safely, handle sandbox restrictions, and report side effects. |
|  | 52 | Reuse Rust validation evidence for prep and refresh it after a baseline-only change. |
|  | 57 | Apply stack-specific release preparation, compilation, version changes, and installation. |
| G14a Release batch, version, authority | 34 | Preserve release decisions, reasons, and risks and consult them before new work. |
|  | 53 | Select release versions, including dated DOC tags, and identify the release class. |
|  | 54 | Establish the complete release batch and check whether it fits before adding more work. |
|  | 58 | Distinguish release preparation, human execution, and one authorized agent release. |
|  | 60 | Report completion and respect repository-specific publication or promotion steps. |
| G14b Message, CHANGELOG row, AC cleanup | 55 | Validate the release message, version targets, and changelog table and insert the release row. |
|  | 56 | Remove released ACs and their idea pointers and verify planned prep mutations. |
| G14c What ships; publish; recover | 36 | Keep committed paths portable and exclude local files and build outputs. |
|  | 59 | Verify candidate, staged and committed trees, tags, pushes, retries, and failure recovery. |
| G15a Canon copies and their state | 06 | Detect an installed canon update that matters to this repository. |
|  | 46 | Detect the first installable utility and adopt its extra rules before implementation. |
|  | 61 | Render, identify, compare, adopt, preserve, suspend, restore, and remove governed files. |
| G15b Adoption of canon changes | 62 | Review immutable adoption plans, resolve migrations, verify local content, and install the baseline last. |
| G16a Parent, child, orphan rules | 63 | Establish parent authority, child membership, child build obligations, and orphan status. |
| G16b Child releases and pins | 64 | Test changed children locally, publish them first, update pins, rebuild the parent, and recover forward. |

</details>

## Choosing files for a repository

Follow [Adopting](README.md#adopting) for the steps and required version of the review tool `parle`.
For a new Go project, the paths on the right start at the project's root.

| Source in `gavel` | Destination |
|---|---|
| `canon/AGENTS.md` | `AGENTS.md` |
| `canon/gavel/` | Same filenames under `gavel/`. Copy `children.md` only when adding the first child. |
| `canon/build.sh` | `build.sh` |
| `canon/starters/` | `README.md`, `arch.md`, `backlog.md` and `CHANGELOG.md` |
| `canon/stacks/go/.gitignore` | `.gitignore` |

A guide in a stack's `gavel/` replaces the shared guide of the same name. Rust and Swift each supply
their own build and release guide and development guidelines.
For Rust or Swift, substitute that stack's `.gitignore` in the table.
Each Bash script is self-contained, but every script's build runs through `gavel build`;
see [Behavior](#behavior). The Rust build uses Cargo and the Swift build uses SwiftPM. In both,
a full build installs utilities, and release verifies the prepared tree and commits, tags and pushes
without rebuilding. Neither prep runs a build; Rust prep refreshes `Cargo.lock` with `cargo check`.
Each executable target declares its utility version in `ProgramVersion.swift`. In a Rust or Swift
project with one utility, prep sets that utility's version to the release version, as Go prep does;
with more, the tag versions the package and each utility keeps its own.
Go, Rust and Swift give each executable five seconds to report its version, with standard input
closed to user input. `gavel` starts the utility itself, with no shell, in its own process group. On
timeout the build stops that group and names the utility.

DOC uses the agreement, editing guide and four starters under `canon/doc/`, plus the shared
`canon/gavel/ac-template.md` and `canon/build.sh`. It has no children. With no language manifest,
`gavel update` identifies DOC in a root with `AGENTS.md` by its guide, `gavel/editing-guidelines.md`.
Its build, run by `gavel build`, checks
Markdown and `backlog.md`. Prep and the release, both in `gavel build`, take both `vX.Y.Z` and
dated `vYY.MM.DDa` tags.

### Shared prep and release checks

No master holds Bash checks, prep or release code. Every stack runs the identifier scan, backlog check,
changelog checks, AC cleanup, clean-tag check and release in `gavel build`, which ported them from Bash.
The identifier scan waits for
`git ls-files` or, outside Git, `find` to finish. A failed listing stops the build or prep
even if it returned some paths. Git lists only candidate Markdown paths. The scan
checks for inaccessible parents when a listed file appears to be missing. It reports
listing failures separately from errors reading a listed file.

In every stack, prep and its dry run refuse, before any write, a `history.md` section for the shipping
version with a bullet over 30 words, or with over 150 words in all. Outside fenced code, a bullet starts
at an unindented `- `, `* ` or `+ ` line. It takes every later line, indented or not, fenced or not, and
across blank lines, until the next such line, a `Decisions:` or `Risks:` label, or a `## ` heading, each
outside fenced code. A label may be indented. The section limit counts every word but the labels, in a
bullet or not, so no word escapes both limits. List markers and a fence's own marker lines are no words.
A stray line can count toward a bullet, and fence detection is best effort: an edge case can move words
between bullets, but the section still counts every word. No line is refused for its indent. Each long
bullet's line names its first five words. A project with no `history.md`, or no section for the version,
passes; an unreadable `history.md` stops prep. The full build and older sections are not checked. The
section ends at the next `## ` heading outside fenced code. A `## ` heading may sit up to three spaces in.

No build or prep step checks line width, in `backlog.md`, an AC, `history.md` or any other file. Width is a
matter of each writer's own preference.

The scan and the code stacks' `--markdown` change lists keep Git diagnostics separate
from paths. Git warnings and errors stop the check even on exit zero. Traces remain
visible. Only the read-only change diff sets `core.safecrlf=false` to prevent warnings
about future line-ending conversions.

Prep and release each run as one path in `gavel build`, and a stack adds its own steps at fixed
points. Every stack shares the order of the checks, the dry-run layout, the red failure color and the
`gavel-prep.*` or `gavel-release.*` temporary folder. Prep runs Git with `GIT_OPTIONAL_LOCKS=0`; the
release keeps the caller's value. A failed write to standard output or to a planned file stops prep with
exit 1. Once prep has written a file, a failure or a signal prints the command that restores the planned
files; the release prints its own recovery lines for a commit, tag or push. A failed removal of the
temporary folder is reported and leaves the exit status. The work tree check needs Git to succeed and
print `true`. Prep and the release then stop in a project folder below its Git root, before either
writes or makes its temporary folder, and before the Go release reads `go.mod` for its toolchain: Git
names each path from the root, and they name it from the project folder. Each stack keeps
its help. DOC keeps its dated versions and annotated tag. The code stacks keep the child override check,
each with its own scan. A file that scan cannot read, or a folder that hides one from it, fails the
check; the scan skips only a file that is absent or not a regular file. Before it, a child state check
stops them while a declared child is not a Git root with a clean `HEAD` and a `vX.Y.Z` tag at it, as the
install test reads one, with one line for each child; the release checks again after approval. Only an
absent `gavel/children.txt` skips both checks; any other error in checking it stops them. Prep, the
release and the build read the registry without waiting on a pipe, and stop on one that is not a
regular file, a link to one aside. Rust
keeps its Cargo steps and `-v`, Swift its SwiftPM checks, and Go the steps under [The Go prep and release](#the-go-prep-and-release).

A first argument of `v` and three dot-separated numbers, with optional letters, is the release in every
stack. The release checks the tag before it asks for `--tree`, and checks again after approval that the
tag does not exist. With an upstream it pushes the branch with `git push origin HEAD`; with none,
`git push -u origin HEAD`. The prep command that a refusal suggests quotes its message for the shell.

Prep refuses a symbolic link at `CHANGELOG.md` before it writes
anything and checks again before inserting the row. It compares the planned paths to Git's
list of changed paths. A zero byte separates names, and a rename counts as a deletion and an
addition. Only Rust allows an extra change to `Cargo.lock`.

Prep's restore command reads the tree that prep saves before its first write to the work tree. Right
after it saves that tree, prep refuses a planned file that the tree does not hold at its path, such as an
AC file that Git ignores and no commit holds, or one under a `gavel/` that links to another folder. It
names the file, exits 1 and prints no restore command, and the Swift checks have not run. By then prep has
written only its temporary folder and the Git objects of the tree. The dry run saves no tree, so it still
lists such a file. Swift prep learns a lone utility's files only from SwiftPM, after its Swift checks,
so it refuses a missing one then, still before any planned write; `swift package resolve` may have run.
A Git filter or line-ending setting can change a file's bytes as Git saves it; the
restore command may then bring back different bytes.

Prep and release resolve `HEAD` directly and compare it with the full branch reference.
Every prep and every release requires an attached branch.
An empty listing alone cannot establish that a branch has no commits. Git must also confirm
that the named reference is absent. Diagnostic output stays separate from the commit ID.
Release records the full branch name and the commit at `HEAD`, or the absence of a first commit.
After approval, it checks both again before staging or retrying a release. The branch must
still be the default recorded for `origin`, or `main` if Git records none.

Normal and dry prep stop when a local tag points to the
current commit and the tree is clean. The check follows annotated tags to their final
objects. Valid tree and blob tags cannot match a commit. An unreadable tag or failed
status check stops prep because Git may have omitted a tag or a change. Staged, unstaged
and nonignored untracked files count even when Git normally hides untracked files.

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
`build.sh`, and a Go project runs the `gavel build` its copy pins, so different releases can use
different build logic. The release index holds SHA-256
hashes by master path for the 10 newest releases, and for the release that `gavel`'s own `AGENTS.md`
names while it is older. Update and drift compare a project only with the current release. `gavel`
owns the text above each boundary, so update replaces an edit there in a parent and its children,
and Git keeps the copy it recorded. Update refuses an `AGENTS.md` that names a release before
v0.16.0, the first with the guides in `gavel/`. Compatibility with Govna ended when its `govna`
folder became `gavel/`.
Drift checks offline and writes nothing. Update is the one command for a project;
[One command for a project](#one-command-for-a-project) holds its states.

`README.md` holds the steps: [Adopting](README.md#adopting), [Former children](README.md#former-children),
[Checking for drift](README.md#checking-for-drift)
and [Preparing the embedded canon](README.md#preparing-the-embedded-canon).

## Behavior

### Builds through `gavel build`

- Every command of every stack, prep and the release included, runs the launcher, which passes the
  script's arguments to `gavel build <pin>`. Every project holds the same launcher, `canon/build.sh`; it names
  no stack.
- `_build_pin` names a `gavel` release. The launcher runs its own copy from
  `${XDG_CACHE_HOME:-$HOME/.cache}/gavel/<pin>/<uname -s>-<uname -m>/gavel`, or `gavel.exe` on
  Windows. It never runs a `gavel` found on `PATH`. The launcher checks the `gavel` cache
  folder, its pin and platform folders, and the binary. Each must belong to the user, be closed
  to others' writes and carry no access control list. It refuses a symbolic link at any of those paths.
- On a cache miss it runs `go install github.com/queone/gavel/cmd/gavel@<pin>` into a private
  stage inside the key folder, then moves the binary into place, so two builds at once cannot
  break each other. Start-up works offline once the binary is cached. A first install needs the
  modules and a usable Go toolchain; when it fails, the launcher prints Go's output and says so.
- The launcher replaces itself with `gavel`, so a build's message and exit status pass through
  unchanged.
- In `gavel` itself the launcher builds `./cmd/gavel` into a private `gavel-self.*` folder in the
  temporary folder and runs it with the pin `worktree`, naming the folder in `GAVEL_LAUNCH_COPY`.
  That binary removes itself and then the folder, if empty, as it starts. `gavel build` refuses, with exit 2, a missing pin, a pin other than its own version, and
  `worktree` outside `gavel`.
- When a cache miss cannot write the pin or platform folder, the launcher uses the private
  temporary folder `gavel-launch-<uid>`. It reuses a cached pin from either folder before installing,
  including when the normal folder becomes writable again. Under `CODEX_SANDBOX=seatbelt`, when Go's own
  cache is not writable, full builds use `go-cache` in that folder on both cold and warm starts, also
  with a tier: `-c TIER` or `--check=TIER`.
- `go.mod`, `Cargo.toml` and `Package.swift` name the stack, and with none the stack is DOC. `gavel build`
  finds it before it routes help, prep, the release or the build. More than one stops every command with
  exit 1 and names them. A manifest is a regular file, links followed, so a dangling link or a folder
  with a manifest's name is none. Drift and update count manifests with the same function and also
  refuse more than one. `gavel init rust` and `gavel init swift` refuse a root with no manifest and print
  the command that creates it: `cargo init --lib --vcs none` or `swift package init --type empty`, which
  write no `.gitignore`. `gavel init go` with no module path refuses a root with no `go.mod` and names
  `gavel init go <module-path>`. Each also refuses a manifest of another stack, and `gavel init doc`
  refuses any manifest. `gavel update` refuses a root with `AGENTS.md`, no manifest and no DOC guide,
  since it cannot name the stack.
- `gavel init go MODULE-PATH` creates `go.mod` itself. It makes every check of `gavel init go`, except
  that the root must hold no entry named `go.mod`, of any type. For a `go.mod` that is a manifest it
  names `gavel init go` with no module path. It refuses an empty module path and one that starts with
  `-`. Each of these refusals exits 2 and writes nothing. Then it runs
  `go mod init MODULE-PATH` in the root, so Go picks the `go` line and judges the path. With no `go` on
  `PATH`, or when Go fails, it exits 2 with the reason and writes none of its own files. After Go, it
  checks that `go.mod` is a regular file and writes its files; a write that fails then leaves `go.mod`.
  Only `go` takes a module path, since the Rust and Swift commands need no input and choose a project shape.
- The pin moves only in a release that changes the code under `internal/build`. When `gavel`
  builds itself, the step "Check the launcher's gavel pin" reads the pin from `canon/build.sh`. If
  that tag exists, the non-test files under `internal/build`, untracked and ignored ones too,
  must match it, in bytes and in file or link type. A pin at or below the newest entry in the
  last commit's index has shipped, or failed to ship, and must have its tag; an older pin may have
  left the index.
  Otherwise the pin must equal the newest release in the index. A pin that breaks either rule is stale: only
  Package fixes it, so the build prints a warning that names the fix and goes on to vet and
  the tests. A missing pin line, a shipped pin without its tag, a file under
  `internal/build` that the compare with a tagged pin cannot read on disk, even after a change,
  or at the tag before the first change, a file there that is no regular file or link, and a
  last commit, or its release index or tree, that Git
  cannot read still fail the build. Prep and its dry run stop, before
  any write, on each of these, and on an untagged pin that is not the version being
  prepared. `internal/build` imports only the standard
  library and its own `manifest` package, which drift and update also call, so the check covers stack
  detection. The one line in `cmd/gavel/main.go` that calls `internal/build` is outside the check.
- `gavel build` runs only on Unix systems, as `build.sh` does. `gavel` still compiles elsewhere.
- Each child builds before the parent pins its Go toolchain, so the child's launcher starts with
  the caller's `GOTOOLCHAIN`.
- When the help check covers a utility's README, it skips it only when it is absent. A README that is
  not a readable regular file, such as a folder, a pipe or a broken link, fails the build and is named.
- The version and help probes give a utility nothing of the build's, in every stack and in the Go
  release. Each of the four runs, `--version`, `-h`, `-?` and `--help`, works in a new empty folder of
  its own, with only `HOME`, `TMPDIR` and `PATH` set, each to that folder. A utility that acts in place
  of answering then writes its home and working files there, and finds no other variable, and no
  program by name while the folder is empty. The files that capture its output are outside the folder,
  and the build tries to remove it with them. A run that exits nonzero or writes to standard error fails
  with a message that names the empty folder and the three variables. This is no sandbox: a full path,
  a path with `..`, the user database and the network stay in reach, and a utility that acts only in
  the folder and still prints correct help passes. The help probe has no time limit. When the path of
  a run's folder holds a colon, `PATH` would split it into folders that are not empty. The probe then
  fails before it starts the utility, names the folder, and says to set `TMPDIR` to a path with no colon.
- Install writes each utility to a temporary file beside its destination, then renames it.
- The Go build's format step runs `go fmt ./...`, lists each file it rewrote under `Formatted files:` and
  goes on, as the `go fix` step does. It prints the messages `go fmt` writes to standard error, which
  never count as rewritten files. Only a failure of `go fmt`, such as a file it cannot parse, stops the
  build, after the step lists the files `go fmt` rewrote before it failed.
- The build installs utilities into `$(go env GOPATH)/bin` only from a release commit: Git shows no changed
  or untracked files, and a `vX.Y.Z` tag, a whole tag line, points at `HEAD`. Ignored files do not count,
  and a build outside Git, or a failed Git command, is not a release commit. Git ignores variables such as
  `GIT_DIR` that point it at another repository, and the work tree must be the build's own folder. The
  build decides after format, fix and tidy, so a commit those steps change installs privately. Just before
  it installs, it checks again for the same clean, tagged commit. A change still present then, or a new
  commit, sends the utilities to the private folder; an edit made and undone between the checks does not.
- Any other build installs into `${XDG_CACHE_HOME:-$HOME/.cache}/gavel/dev/<folder name>-<hash>`, where
  hash is the first 12 hex digits of the SHA-256 of the repository's path. The build creates the folder
  with mode 0700. It stops when the folder is a link, belongs to another user, or is open to group or
  others. It creates and checks the folder just before it installs. It prints each path and says that
  the utilities in the bin folder stay as they were. Sessions in different
  repositories then never pick up each other's development binaries.
- The Codex sandbox keeps its throwaway install folder, even for a release commit. Outside the sandbox,
  `staticcheck` still installs into the bin folder. A repository gets this rule when its pin moves to
  v0.37.0; a child on an older pin keeps the old install.
- A starter leaves a blank for the project to fill: `<repository name>` or `<stack or platform>`. After
  the backlog check, every stack's build, a `--markdown` run, prep and its dry run fail while the root
  `README.md`, `arch.md` or `backlog.md` holds one outside backticks and outside a fenced block. Each
  finding names the file, the line and the blank. No other file is read, and a starter line with no
  blank is not checked. An install, by `gavel init` or by `gavel update` in a new repository, fills
  both blanks as it writes the starters: the root folder's name, and `Go`, `Rust` or `Swift`. It leaves
  `<repository name>` when the root has no folder name, or when the name holds a line break or one of
  the two blanks; the first build then fails on it. A name with a Markdown mark is written as it is. The check
  reads plain Markdown as the starters and the guides write it. On a rarer form, such as an HTML
  comment, it can report a blank that sits in code, or miss one.
- Earlier releases named the backlog `plan.md`. The backlog check reads `backlog.md`, or `plan.md`
  when only that exists, and names the file it read in its step line and findings. With both it
  fails with one finding that asks to merge all of `plan.md` into `backlog.md`. The guard on the
  highest `IE` number compares with `backlog.md` at HEAD, or with `plan.md` there when HEAD has no
  `backlog.md`, so the commit that renames the file keeps the guard. The bare-identifier scan allows
  `IE` numbers in either file, outside a child, and the starter check reads both.
- `gavel init` and `gavel update` move a root's `plan.md` to `backlog.md` when no `backlog.md`
  exists. The move renames the file, keeping its text and mode, then changes a first line
  `# <name> Plan` to `# <name> Backlog`; an install then writes no backlog starter. That run prints a `finish by hand`
  step to update mentions of `plan.md` in project-owned text. With both files an update stops and
  names them, and an install fails on `backlog.md` as an existing starter.

### Project checks

- Each build looks for `gavel/check.sh` in its own root before its first step or child build.
  An absent script changes nothing. The build follows links and trusts the script even if Git ignores
  it. A failed inspection, broken link, non-regular file or file the current user cannot execute stops
  the build with exit 1. The diagnostic names the path and reason. Only a regular file with no
  execute bit gets the suggestion `chmod +x gavel/check.sh`.
- In a Go, Rust or Swift project, the build then holds the script to the direction of the build
  guide, before any call and any child build, in every build that calls the script, `--markdown`
  included. First it counts the lines of code in the file that the name leads to. A blank line does
  not count, and neither does a line whose first character after any spaces and tabs is `#`. Above
  40 the build exits 1 with the count and the limit, and looks no further. Then it needs one regular
  file named `*_test.go` at any depth under `gavel/check/`, and exits 1 with none. The search
  follows no link: a linked `gavel`, a linked `gavel/check/` and a linked file each hold none. It
  opens no file and starts no command, so it also counts a test file that Go would not run, such as
  one in a `testdata` or `vendor` folder. A folder that the search cannot read
  fails the build, with its path, only when the search finds no test file. A DOC project gets
  neither check.
- A full build runs the script twice in the project root, each time after a heading and the command,
  with the build's output streams: `gavel/check.sh before TIER` before any child's build and any
  step, and `gavel/check.sh after TIER` after the built-in steps succeed. TIER is `default`, even in
  a Go project with no Go files and in a DOC project, or the word after `-c` or `--check=`: a
  lower-case letter, then up to 31 lower-case letters, digits or hyphens. On Go, Rust and Swift,
  `--markdown` or `-m` makes only the `after` call, with `markdown`, after the Markdown checks, and
  skips child builds, when every changed path ends in `.md`. When another path changed, it prints
  `==> Full build: <path> changed, and --markdown covers only Markdown` on standard output, naming
  the first such path in Git's change list, then runs the full build with the tier `default`: both
  calls, child builds, every step and, on Rust and Swift, the next prep command. The build settles
  this once, after the script checks above and before its interrupt handling and any call.
- The build exits 2, before any call, for a tier of another form, for `markdown` as a named tier,
  for a tier with `--markdown`, for a second tier, and for a tier in a project with no entry at
  `gavel/check.sh`. A call that exits nonzero stops the build with exit 1. No exit status of the
  `before` call skips a step: `gavel` records no pass, and a project may skip only its own checks.
- Each child makes its own two calls in its own build, with the tier `default`, after the parent's
  `before` call. A child's failure stops the parent before its steps.
- The `after` call of a full build that built utilities gets `GAVEL_CHECK_BIN`: a folder in the
  build's temporary tree with an executable copy of each utility as this run installs it. That is
  the binary that the build validated. In Rust it is the release build's, compiled with every
  feature, which `cargo install` copies. That
  folder is first on `PATH` in that call. When its path holds a colon, which `PATH` cannot carry,
  the build refuses the `after` call with exit 1 and names `TMPDIR`. A build with such a temporary
  folder stops earlier, at the first probe, for the same reason. Every other call has no such variable and the
  caller's `PATH`, where a command may be an older version. The build drops an inherited
  `GAVEL_CHECK_BIN`, so no step and no child sees one. The `after` call runs after any install and
  before any `Next:` line, so a failed check leaves permanent installs in place.
- The `after` call can use the build's temporary folders. These include Rust's `CARGO_TARGET_DIR`,
  sandboxed Go's `STATICCHECK_CACHE` when redirected, and sandboxed Swift's
  `CLANG_MODULE_CACHE_PATH`, even when Swift needs no Clang modules. In the Codex sandbox, a call
  whose Go cache cannot be written gets `GOCACHE` in a temporary folder of the build's own, the same
  in both calls. The build removes its temporary tree after success or failure, before any `Next:`
  line. It leaves the caller's own caches in place, and keeps no folder for a check's logs.
- A build with a script ends with `==> Time by stage`, before any `Next:` line: one line each, in
  seconds, for `check before`, `children` when it built any, `build`, `check after` and `total`.
  The children's time is in no other stage's line. A failed stage is marked `failed`, a stage that
  did not run has no line, and a failed child leaves no `build` line. A signal prints no time lines.
- In a Go project, a `.go` file under `gavel/check/` does not count as Go code, so a project whose
  only Go files are its checks' still skips the Go steps.
- A script failure stops the build with exit 1. Standard error names the command with its argument
  and the exit status, signal or system error. Help, prep, dry prep and release skip the script,
  its permission check and the two checks of its direction in every stack, including when a Go release compiles and installs utilities.
  Separate builds before prep and on a released tag still run it.

### The Go prep and release

- Go prep and release are steps in the shared path. After the Markdown checks, prep checks the module
  path, the version targets and their links. It bumps each target with the other writes and then
  verifies the README usage line. The dry run lists each bump as `<path> → <version> (<kind>)`.
- The root `README.md` is a version target too, for a utility that prep bumps, when the first text
  block of its `### Usage` section, before the next heading, opens with `<utility> v<current version>`.
  Prep changes only the version on that line. Any other root `README.md` keeps its bytes, and no build
  compares the root block with the help. The reader knows plain Markdown only. On a rarer form, such as
  an indented fence or `### Usage ###`, it skips the bump, or bumps another help line that names the
  current version. Prep runs no test: a later build finds a test that fails only
  on the files prep wrote. Prep writes each target in place, so a target that is a hard link changes
  under its other name too, and the restore command names only this one.
- Prep refuses a version target that is a symbolic link or sits under one, before its first write and
  again just before it writes that file, as it does for `CHANGELOG.md`. Bash wrote through the link.
- Prep and its dry run refuse a version below a `programVersion` that prep would write, before any
  write. They compare each of the three numbers, so 0.9.0 is below 0.10.0. The one line on standard
  error names both versions, the utility's `main.go`, and the two ways out: a version above the
  declared one, or a `programVersion` below the requested version, with the usage line of the
  utility's `README.md` when that file exists. A utility that prep skips refuses nothing. A version equal to `programVersion`
  keeps its own refusal. No option allows the lower version.
- `gavel` pins `GOTOOLCHAIN` from `go.mod` with `GOTOOLCHAIN=local go mod edit -json`, for the build
  and the release, so a trailing comment is not part of the version. Go prep in `gavel` runs no `go`
  command. A `toolchain` line sets the pin when it starts with `go` and a digit; any other `toolchain`
  value, such as `default`, keeps the caller's. With no `toolchain` line, the `go` line sets it, with
  `.0` added to `X.Y`. With neither line, the caller's value stays. A `go.mod` that Go
  cannot parse stops with Go's error. If `go` cannot start, the pin is left alone.
- After the commit and before the tag, the release compiles each utility once from the committed
  tree with `-mod=readonly -buildvcs=true`, checks its version, help and build record, and installs
  every utility into `$(go env GOPATH)/bin`. A library compiles nothing.

### The Rust build

- The Rust build keeps the steps of the Bash build it replaced: children, the
  Markdown checks, the `[[bin]]` and `PROGRAM_VERSION` checks, `cargo fmt --check`, Clippy, tests, the
  release build, the version probe, install, any project checks and the `Next:` line. A failed
  step exits 1, as in the Go build; the message names Cargo's exit status, or for rustfmt and Clippy
  how to install the component.
- Each utility also gets the Go help check. Help line 3 must be the root package's `repository`
  value, without its scheme, alone or followed by `/<path>`. The build reads it with
  `cargo metadata --no-deps --offline`, so a value inherited from the workspace counts. A package with
  a utility and no `repository` fails. The build checks `src/bin/<utility>/README.md` by the
  utility's name, when that file exists, wherever the utility is declared.
- In a project with a utility, the release build compiles with every feature, as `cargo install`
  does, and the version and help probes run that binary, each run in its own empty folder as in the Go
  build. A README `### Usage` block must then show
  the help with every feature on. `cargo install` has the same features, profile and target folder,
  so it compiles nothing and copies that binary while its inputs stay the same. The build records a digest of each binary it
  probes. When the binary in its target folder differs after the install, the build exits 1, names
  where the changed binary is installed, and asks for a rerun; it runs no second probe. A project
  with no utility keeps `cargo build --release`, and only there does a step compile the default
  feature set.
- Install keeps `cargo install --root`. The build checks for a release commit, as the Go build does,
  after `cargo fmt --check` and again just before install. A release commit installs at Cargo's root,
  `CARGO_HOME` or `~/.cargo`. Any other build installs at the Go build's private folder, so the
  utilities land in its `bin/` beside Cargo's tracking files. The Codex sandbox keeps its throwaway
  root and `--offline`.
- The `Next:` line names the version in `Cargo.toml` when it is above the highest `vX.Y.Z` tag, and
  otherwise the patch after that tag. The build compares the three numbers of each version. It reads
  `Cargo.toml` by prep's rules: one root `[package]` table, no `[workspace]` table, and one version
  of the form `MAJOR.MINOR.PATCH`. A file that gives no such version, or one with a number too large
  for 64 bits, gets the patch after the tag, and the build prints nothing about it. With no tag
  there is no line.
- Prep and release run in `gavel build`, as Swift's do. Prep runs no build and takes no validation
  token. It checks `Cargo.toml`, sets the root package version, and refreshes `Cargo.lock` with
  `cargo check --all-targets --all-features` in a Cargo target of its own outside the repository,
  which it then removes. `-v` streams Cargo's output; otherwise a failure replays its log.
- Prep leaves a `Cargo.toml` that already holds the version. It says so, and then requires that the
  file did not change; the restore command still names the file. Before any write it refuses a `Cargo.toml` that is a symbolic link, and one
  that the saved tree does not hold as a regular file, with Git mode 100644 or 100755.
- Prep and its dry run refuse a version below the one in `Cargo.toml`, before any write and any Cargo
  command, comparing as Go prep does. The line names both versions, `Cargo.toml`, and the two ways
  out: the declared version or a higher one, or a version in `Cargo.toml` at or below the requested
  one. It names the declared version without a padded part, the only form that prep takes.
- Before its first write, prep saves `Cargo.lock`'s bytes as a Git blob, ignored or not. After a
  failure, the restore command brings that blob back, or removes a new lockfile.
- Prep reads the binaries with the build's reader, and fails with its message where the build would.
  With one binary, prep also writes the release version into its `PROGRAM_VERSION`, before the Cargo
  step, by the lone-utility rules below, and the dry run lists each such write and refusal. With more
  or none, it writes no utility version.
- Lone-utility rules, for Rust and Swift prep: prep changes only the version literal of the
  declaration. It also bumps the usage line of the utility's `README.md` that the help check reads,
  `src/bin/<utility>/README.md` in Rust and `<target path>/README.md` in Swift, and that of the root
  `README.md` by Go's reader, each when it names the declared version; a root file that is both is
  read once, by the help check's reader. Only the version on each line changes. A declaration that
  already holds the requested version stays, and prep says so; the saved tree must still hold it as a
  regular file. Before any planned write, prep refuses a version below the declared one, naming both,
  the file, and the ways out: that version or a higher one, or a lower declaration and usage line. It
  also refuses a utility `README.md` whose usage line names neither version, and a target that is or
  sits under a link. A linked utility `README.md` that either refusal would ask to edit gets the link
  refusal first. After the writes, the declaration must hold the requested version, written or left,
  and the restore command always names it.
- A Rust release does not build or install. After release, `./build.sh` on the tagged commit installs
  the utilities into Cargo's bin folder.

### The Swift build

- The Swift build keeps the steps of the Bash build it replaced: children, the
  Markdown checks, the Swift 6 check, the `Package.swift` check, `swift format lint --strict`, the
  debug build, tests and release build with `-Xswiftc -warnings-as-errors` in the build's own scratch
  folder, the version probe, install, and the `Next:` line. A failed step exits 1 and names it.
- The build reads `swift package describe --type json` itself. Each executable product needs one
  executable target, and that target exactly one `ProgramVersion.swift`, whose whole content is
  `let programVersion = "X.Y.Z"`.
- The `Next:` line follows the Rust rule, with the highest version among those files in place of
  the one in `Cargo.toml`. A package with no executable product gets the patch after the highest
  tag.
- Each product also gets the Go help check. `Package.swift` names no URL, so help line 3 is checked
  only for its form: a host with a dot, no scheme, and an optional `/<path>`.
  `<executable target path>/README.md` is checked when it exists and that target builds one product.
  Products that share a target print different names on line 1, so their README is not checked; each
  product's help still is. As in every stack, each probe run works in its own empty folder, not the
  package root.
- The build checks for a release commit, as the Go build does, after the format check and again just
  before install. A release commit installs into `SWIFT_BIN_HOME`, or `~/.local/bin`. Any other build
  installs into the Go build's private folder. Install first makes a name-collision probe in the
  folder, then stages every product before the first rename. After a failed rename or a signal, it
  lists the products it installed.
- Under `CODEX_SANDBOX=seatbelt` the build adds `--disable-sandbox`, keeps the clang module cache in
  its scratch folder, adds `-debug-info-format none` to the release build, and installs into a
  throwaway folder, even from a release commit.
- `prep` first runs prep in `gavel`, and a first argument shaped like a version runs the release, both
  after the manifest check and before the build flags. They take only `vX.Y.Z`. Prep and release check that no
  `.package(path:)` in `Package.swift` and no edited package in `.build/workspace-state.json` resolves
  into a declared child; prep runs that check between the starter placeholder check and the bare
  identifier check. The release makes a lightweight tag.
- After its before tree, prep checks Swift 6 and
  `Package.swift`, then runs `swift package resolve --force-resolved-versions` when `Package.resolved`
  exists, or refuses a package with dependencies and no `Package.resolved`. Prep runs no build.
- Prep then reads the products with `swift package describe --type json`, as the build does, and
  fails with its message where the build would. With one executable product, prep writes the release
  version into its `ProgramVersion.swift`, keeping the line ending, by the Rust section's lone-utility
  rules. The dry run runs no `swift` command, so it names no such write and refuses no lower version.
- A Swift release does not build or install. After release, `./build.sh` on the tagged commit installs
  the products into the Swift bin folder.

### The DOC build

- The DOC build makes any project check's `before` call, checks bare identifiers, `backlog.md` and starter
  placeholders, then
  makes the `after` call. It has no children
  and no `Next:` line. The built-in checks write nothing. The script can write with the caller's permissions.
- Its one flag is the tier, `-c TIER` or `--check=TIER`. One help flag alone prints the DOC usage; any other argument exits 2 with
  `build: unsupported argument`, and a refused tier with its own message. All come after the manifest check.
- `prep` first runs prep in `gavel`, after the manifest check and before the help check, so it needs no
  Go. It keeps the Bash prep's checks, order, messages and restore command. Both trees come from the one checked commit, or an empty index before the first
  commit. A signal acts as in the release; after the first write it also prints the restore command.
- A first argument shaped like a version,
  `v` and three dot-separated numbers with optional letters, is the release. It runs in `gavel` before
  the help check and after the manifest check, and keeps the Bash release's messages, prompt, exit codes and recovery
  lines. As in Bash, a signal lets a running Git command finish and starts no other, then removes the
  temporary folder; Git runs with the caller's `GIT_OPTIONAL_LOCKS`.

### The parallel-test check

- The build reads `go test -json`. Quiet mode holds each package's output until Go reports its result.
  A passing package prints its result line. A failing package prints its entire output in order,
  including logs from tests that passed. Compiler diagnostics for a failed package and its dependencies
  print once in build order. When compiler messages arrive, quiet mode holds later reports until
  all outcomes are known so that shared messages keep their order. A failed run ends with one overall `FAIL`.
  With `-v` the build prints each output event as it arrives. The check runs after the tests pass.
- When the Go test step fails, the build also saves what the step printed, from the line that names
  the `go test` command, on standard output and standard error in the order printed, in quiet mode or
  with `-v`, to the path that
  `git rev-parse --git-path gavel-test-output.txt` prints: `.git/gavel-test-output.txt` in a plain
  checkout. Its last line of output then ends with `; its output is in <path>`. Open that
  file when a long build's output is cut. The file holds the last failure that was saved, so a later
  passing build leaves it, and its own time shows its age. Each save writes a new file beside it, with
  mode 0600 before any text, and renames it over the old one; a save that fails leaves the old file whole,
  and of two saves at once the later wins. When the build cannot save, as with no Git folder or in a
  sandbox that keeps that folder closed, it prints `test output not saved: <reason>` and fails as
  before. While the step runs, the copy is a file in the build's temporary folder, so a run needs room
  there for its output. A secret that a test printed stays in the saved file until the next failure
  replaces it. The Rust and Swift builds save nothing.
- Every execution of a top-level test must pause, skip, or carry `//gavel:serial <reason>` on the line
  right above its `func` declaration. Go emits a `pause` event when the test or a helper calls
  `Parallel()`. Each repeated run needs its own pause, skip or mark. A subtest's pause counts only
  for the subtest. Skipped runs pass. Example and fuzz functions are exempt.
- The check fails, naming file, line and test, on a test that is neither, a serial line without
  a reason, and a serial test that calls `Parallel()`.
- Before running the tests, the build uses `go list` to select the internal and external test files.
  It reads their declarations from the configured Go source overlay when one is set. A test that
  rewrites its own file keeps the mark captured before it ran. Sources must stay stable through
  compilation. Go applies the build tags, `go.mod` ignore directives, `testdata` and module boundaries.
  If both test packages declare the same test name, rename one so each run has a single source.
  An executed test with no known declaration is reported by package.
- Go itself panics when one test calls both `t.Setenv` and `t.Parallel()`. For `os.Setenv`, a text
  check looks for `os.Setenv(` inside the declared function body. It misses calls in helpers, calls
  through another import name, parenthesized calls and calls split across lines. It can match text
  in a string or a call on a local variable named `os`.
- Mark a test serial by hand when it changes the working folder, the environment through
  a helper, or package state.
- On success it prints the counts of parallel and serial runs.

### One command for a project

- `gavel update` reads the state of each root, and checks every root before it writes to any.
- A root with no `AGENTS.md` is a new repository. Update writes there what `gavel init` writes for the
  stack that the root manifest names, with each refusal of init. A file that it creates skips the Git
  checks. With no manifest it exits 2 and names `gavel init go <module-path>`, the commands that create a
  Rust or Swift manifest, and `gavel init doc`, since only that command starts a DOC project.
- A `gavel` entry that is a link or a file is refused with exit 2 by each command, so no write follows
  a link out of the root.
- Any other root gets the update. Its `AGENTS.md` must name a release from v0.16.0 on: update refuses
  one that names none or an earlier one, and drift reports it.
- After a run that exits 0, update prints `PATH: finish by hand:` and a numbered list for each root with
  a step left, and nothing for any other root. Two steps print only in the run that installs. The first
  tells the agent to read the root's new `AGENTS.md` at once and follow it for the rest of the session,
  work already done included, and to finish the review of a plan or a change before it shows that work
  to the Director. A session loads its agreement only at startup, so nothing else tells a running one. The second is the step to
  add local rules. `gavel init` makes the same install and prints the same heading and steps, on
  standard output. An update that installs nothing prints no step.
- A request to run `gavel update` approves the run and, after it exits 0, each step under
  `finish by hand`, in project-owned text only, by a rule in the agreement's `## Approvals And Git`.
  The output grants no approval. A session that has not loaded the rule, in a new repository or in
  the one update that brings the rule, may stop after the run and ask. A test keeps the rule's
  quoted heading equal to the one that update prints.
- `history.md` is the project's own file, and update never reads or writes it.
- `gavel drift` prints no step. Each released build since v0.35.0 runs it with no argument for the drift
  notice, so that call's output and exit status stay as they are. The one exception came in v0.94.0: a
  root that holds a `govna` entry no longer prints `drift ROOT/govna`. Nothing reads a list of projects.

### The drift notice

- `gavel build` checks for drift before it runs any command: build, help, Markdown, prep or release.
  It runs once the pin matches, before it finds the stack, so the notice also comes before a stack
  refusal. The launcher starts `gavel build` first, so anything the launcher prints, such as a first
  install's output, comes before the notice, and a launcher that fails prints no notice.
- The check reads the version in the ownership line of `AGENTS.md`, the line above
  `## Project Rules` that starts with `` `gavel` vX.Y.Z owns ``. It compares that version, major,
  minor and patch as numbers of any size, with the reply of `gavel version` from the first regular
  file named `gavel` on the build's `PATH` that this user can run. The check accepts Windows line
  endings and a last line without a newline, and it reads `AGENTS.md` and `go.mod` only when each is
  a readable regular file.
- Only a newer `gavel` runs `gavel drift` in the project. When drift exits 1 and names a file, the
  build prints one line to stderr that names both versions and says to ask the Director about
  `gavel update`. It prints neither the file names nor any other probe or shell message.
- The probes have no deadline, so a `gavel` that hangs also hangs the build.
- No `gavel` on `PATH`, no valid ownership line, an equal or older `gavel`, a failed or malformed
  version reply, or any other drift result leaves the build's output unchanged. The version reply
  must be exactly `gavel vX.Y.Z` and one newline. A NUL byte anywhere in either reply fails it. The
  check never changes the build's exit status, and it uses only local files and commands.
- `gavel`'s own source tree skips the check. The tree is known by `cmd/gavel/main.go` and the
  module line `github.com/queone/gavel` in `go.mod`, bare or in a pair of double quotes, not by its folder name. A
  `go.mod` the build cannot read does not mark the tree.
- The notice is separate from the build pin. Every build runs the `gavel` that
  `_build_pin` names, whatever `gavel` is on `PATH`. The notice tells the Director that a newer
  `gavel` would change the project's shared files. After `gavel update`, the new `build.sh` carries
  the new pin.

### The dirty label

- `gavel version`, `-v` and `--version` print `gavel vX.Y.Z+dirty` when Go's build info has
  `vcs.modified=true`: the binary came from a checkout with uncommitted changes. Drift's
  `Checking against gavel` line shows the same label.
- Nothing else uses the label. Help, `gavel build` and every version that `init`, `update` and
  `drift` compare or write keep the plain version.
- A binary without a changed checkout prints the plain version. That covers a release, which
  compiles from the committed tree, `go install ...@vX.Y.Z`, which stamps no VCS settings, and
  `go build -buildvcs=false`.
- The drift notice accepts only a plain version reply, so it stays silent for a dirty build.
- Only `gavel`'s own build accepts the label in its version check, so that build passes in a
  changed checkout. Every other utility's check, and the release check in `build.sh`, stay exact.

## From request to release

The [root agreement](AGENTS.md) governs work here. The Director is the person who requests the
change and makes the decisions. A review exchange with another reviewer runs through `parle`.

| # | Phase | State at the end | Review exchange |
|---|---|---|---|
| 1 | Request | The Director's request authorizes the agent to write the AC. | - |
| 2 | Draft | The agent has searched `arch.md`, `history.md` and `backlog.md` and written the AC under `gavel/`. | - |
| 3 | Plan review | The agent has fixed clear errors and paired open choices with recommendations and tests. | Automatic, on the AC |
| 4 | Plan stop | The Director has the plan, review report and any numbered questions with recommendations. The agent stops. A reply ends with `Awaiting Implement.` when approval is the Director's next step, and otherwise with the Director action that must come first. | - |
| 5 | Implement | `Implement` approves the plan and recommendations. The agent records decisions, makes the change, adds tests, updates docs and checks the work. | - |
| 6 | Change review | The agent has fixed defects within scope and repeated the applicable checks. | Automatic, on the AC and full diff |
| 7 | Change stop | The agent has recorded approval, work and open items in the AC's Status section. The report names the release batch. A reply ends with `Awaiting Package or rel.` when `Package` or `rel` is the Director's next step, and otherwise with the Director action that must come first, such as a manual test. The agent stops for the Director's review. | - |
| 8 | `Package` or `rel` | `Package` prepares the release and stops. `rel` runs the whole release, including preparation. | - |

The agent runs `./build.sh --markdown` when all changes since the last commit are Markdown; if
another file changed, that run becomes the full build. Otherwise the agent runs `./build.sh`,
unless a full build passed and only the active AC changed since then. Release preparation
requires a full build that covers the latest edit.

`parle guide` sets the round limits and says when to stop each exchange. The Director can request
one extra exchange at any point with `consult`.

The [Plan rules](AGENTS.md#plan) always require an AC for decisions about architecture, schemas,
dependencies, security, migrations, external integrations, destructive changes, governance,
continuous integration or releases. Other small, bounded, low-risk changes can go straight from
the request to the work and report, skipping the AC and both automatic reviews.
