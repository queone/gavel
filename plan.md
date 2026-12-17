# gavel Plan

## Ideas To Explore

Highest IE number used: 37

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

- IE37: Use Go for project checks where practical. Run independent checks in parallel.
  Prefer ordinary Go tests with `t.Parallel()` when they fit. Keep `gavel/check.sh` as a thin
  launcher when separate checks are necessary. Keep checks serial when they share state
  or depend on one another. Settle how `gavel` can enforce this direction across all four
  stacks without changing stack detection or requiring unnecessary dependencies.
  Follow the same model as `gavel`'s own build: keep the shell script as a thin launcher,
  put the logic in Go, and run independent checks in parallel where practical.
  The Director chose this direction and put it next after the project check script ships.
  Test the design against a project that wraps its build and browser checks in one command.
  - Distinguish a full build from the full browser tier. Allow the build alone, quick checks of
    affected pages and journeys, a page sweep for visual changes, or full coverage across browser
    engines plus journeys. A missing required engine fails the run.
  - Settle how to refresh the fixture fingerprint before the build and run browser checks afterward
    without building twice. Prepare or reuse fixtures by fingerprint and setup inputs. Give each
    parallel run its own fixture copy, server port and evidence folder.
  - Cache passing validation results separately from fixtures. Record a pass only if its inputs
    stayed unchanged during the run. Reuse it only when the current inputs match, the run covered
    every required check and its log and evidence still exist. Allow a forced run. Decide how to
    check for a reusable pass before starting the build.
  - Report time by stage, fixture preparation, cache hits and slowdowns against prior passing runs.
    Preserve browser results, logs, screenshots and a link to the evidence index on a pass or failure.
  In the release report for this idea, remind the Director to start that project's migration AC.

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
