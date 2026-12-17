# gavel Plan

## Ideas To Explore

Highest IE number used: 35

### Deferred

- IE5: Move each repository that uses Govna to `gavel` at the Director's pace. Govna is frozen (the Director,
  2026-12-14). Its canon, scripts and binary take no change, and its known script faults stay unfixed. Govna
  stays usable, and serves as the reference when judging whether `gavel` should grow. Govna sessions update
  its docs and keep its benchmark able to compare Plain, Short (`gavel`) and Long (Govna). The
  proof checks, [twenty gap decisions](history.md#v080) and
  [binary decision](history.md#v0100) are done. Revisit `suspend` if the Director wants trials inside working
  repositories.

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
  - add no canon text to remove the trial copy; that copy says when to cut itself.
  Deferred until the trial reports.

### Open

- IE21: Keep the Go cache warm when a build runs in a Codex sandbox. There, build.sh moves GOCACHE and the
  staticcheck cache to a new temporary folder when the normal cache is not writable, so every build compiles
  from scratch. Find the Codex sandbox setting that lets the build write the normal caches, and document it
  for adopters. Keep the build.sh fallback.

- IE22: Run child builds in parallel. A parent's build runs each child's build.sh one at a time, so a parent
  with many children waits for their sum. Decide how to run them in parallel while keeping each child's output
  readable and each failure named, and whether prep and release keep their order. Settle this before the first
  repository with children adopts gavel.

- IE29: Make adopting `gavel` a one-line request. Today the Director relays a long instruction for each move:
  follow the README's hand steps, use the installed tag, keep local rules, and leave the private list alone.
  - Merge `init`, `update` and the Govna move into one command that reads the repository's state: a new
    repository gets shared files and starters, a Govna project is moved, and a `gavel` project is updated.
    The command does the mechanical steps and prints the few that need judgment, such as placing local rules
    under `## Project Rules` and reshaping `plan.md`. A check-only flag replaces `drift`.
  - Drop the adopter list, `drift --all` and the README step that adds a folder to the list. The drift notice
    in each `build.sh` already reports drift where the work happens.
  - The request then reads: "Adopt gavel: run the command and finish what it prints." Weigh the work against
    the number of repositories still on Govna.

- IE30: Let `./build.sh` run a project's own checks. `gavel build` runs only its fixed steps, so a project
  with checks of its own carries rules that tell the agent when to run them: one DOC project runs a
  publishing-filter script, and one code project wraps the build in a browser-check script. Decide on a small
  hook, such as running a project check script when one exists, so a tool carries those rules. Settle where
  the script lives, its arguments for a full and a Markdown-only build, and how its failure is reported.
