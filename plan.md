# gavel Plan

## Ideas To Explore

Highest IE number used: 38

### Deferred

- IE5: Move each repository that uses Govna to `gavel` at the Director's pace. Govna is frozen (the Director,
  2026-12-14). Its canon, scripts and binary take no change, and its known script faults stay unfixed. Govna
  stays usable, and serves as the reference when judging whether `gavel` should grow. Govna sessions update
  its docs and keep its benchmark able to compare Plain, Short (`gavel`) and Long (Govna). The
  proof checks, [twenty gap decisions](history.md#v080) and
  [binary decision](history.md#v0100) are done. Revisit `suspend` if the Director wants trials inside working
  repositories. When the last repository has moved and each project's `history.md` is trimmed, remove the
  history step from `gavel update`, with its test.

- IE2: When an agent next stops needlessly for a safety-only fix, or for a mechanical edit in a file the AC
  omits, decide whether such a change may go ahead without a stop when the report names it: a fix that only
  makes approved behavior safer, with no new capability, or an edit an approved change forces with one
  right answer. Today the contract says to stop and ask first. Judge the rule in a Plain session.

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check whether
  that retires release-batch rules or adds branch, merge and cleanup rules plus Director git commands. Run it
  as a standalone trial on one direct batch, and measure Director turns, rework, and added rules and commands
  (moved from Govna's plan, the Director, 2026-12-14).

- IE32: Check whether `swift test` runs tests in parallel by default. If not, decide whether the Swift build
  should require it, as the Go build does in `internal/build/parallel.go`.

- IE34: Refuse prep before any write when the project folder is below the Git root. Today prep writes, then
  fails, and its restore command names each path as if the project were the root.

- IE35: Ship the Agent-Optimized Engineering Specification as a guide for utilities that agents mainly
  run. Its goal is the lowest total cost of a correct result: reading, running, fixing and checking. One
  adopter is trying the draft under `## Project Practices`. The trial ends after five changes, or when the
  Director says so. Beside the draft, that adopter keeps one line for each rule that prevented a mistake,
  and names the mistake. When the trial reports:
  - keep only the rules that prevented a named mistake, and that also read true for a Rust or Swift
    utility that calls no agent;
  - give a rule to a `gavel build` check where one can carry it, such as each command's `--help` exiting 0,
    and leave that rule out of the guide; first settle how a project opts in, where the build finds a
    utility's commands, and whether a project's own check should carry the rule instead;
  - put the rest in one master, `canon/gavel/agent-utilities.md`, so every stack shares it, with its
    install list, copies and file lists, and one `## Gavel Files` line that says to read it when the
    project's `## Project Practices` name agents as a utility's main users;
  - spell the name out in the guide, with no acronym;
  - move or cut each line that the guide repeats or contradicts, in any section of the three
    `development-guidelines.md` masters;
  - weigh two candidates that the draft lacks, for a utility that no person runs; a utility that people
    also run keeps the present lines. One: plain text only, with no color, since color adds a second
    output form to keep and test. Two: in a new utility, one exact long name for each option, with `-h`,
    `-?` and `-v` as the only short forms, since a wrong letter can be a valid option that means something
    else, while a wrong long name fails at once. An existing utility keeps its letters, and moves its
    examples, guides and errors to long forms only when that text next changes, since saved command rules
    match the old spelling. Keep either candidate only if the trial record names a mistake it would have
    prevented. If one stays, scope the `## CLI Usage Formatting` lines it contradicts, in all three
    masters, and do not cut them.
  - add no canon text to remove the trial copy; that copy says when to cut itself.
  Deferred until the trial reports.

### Open

- IE37: Enforce the direction for project checks that v0.59.0 states as text: `gavel/check.sh` is a
  thin launcher, its logic is in Go tests under `gavel/check/`, and independent tests run in parallel.
  Tiers, fixtures, the reuse of a pass, timing and evidence are each project's own work.
  - Set a size limit on `gavel/check.sh`. Add a build step that runs the module under
    `gavel/check/`, so the build can check its tests for `t.Parallel()`.
  - Give the `after` call the build's output and stage times as files, only if a project's
    migration needs them.
  In the v0.59.0 release report, remind the Director to start the design project's migration AC.

- IE38: Probe the Rust binary that the build installs. The version and help probes run the release
  build's binary, but `cargo install` installs one built with every feature, so the probes never
  check the installed binary.

- IE21: Keep the Go cache warm when a build runs in a Codex sandbox. There, build.sh moves GOCACHE and the
  staticcheck cache to a new temporary folder when the normal cache is not writable, so every build compiles
  from scratch. Find the Codex sandbox setting that lets the build write the normal caches, and document it
  for adopters. Keep the build.sh fallback.

- IE22: Run child builds in parallel. A parent's build runs each child's build.sh one at a time, so a parent
  with many children waits for their sum. Decide how to run them in parallel while keeping each child's output
  readable and each failure named, and whether prep and release keep their order. Settle this before the first
  repository with children adopts gavel.

- IE29: Do the Govna move in `gavel update`. Today the Director relays a long instruction for each move:
  follow the README's hand steps, use the installed tag and keep local rules. Update already installs in a
  new repository, updates a `gavel` project and prints the steps left, but it refuses a root with a `govna`
  folder and names the hand steps. Have it do the mechanical steps of the move and print the few that need
  judgment, such as placing local rules under `## Project Rules` and reshaping `plan.md`. This reopens the
  v0.16.0 decision that the move is manual; the binary holds no Govna fingerprints. Weigh the work against
  the number of repositories still on Govna.
