# gavel Plan

## Ideas To Explore

Highest IE number used: 33

### Deferred

- IE5: Move each repository that uses Govna to `gavel` at the Director's pace. Govna is frozen (the Director,
  2026-12-14). Its canon, scripts and binary take no change, and its known script faults stay unfixed. Govna
  stays usable, and serves as the reference when judging whether `gavel` should grow. Govna sessions update
  its docs and keep its benchmark able to compare Plain, Short (`gavel`) and Long (Govna). The
  [proof checks](history.md#v070), [twenty gap decisions](history.md#v080) and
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

- IE33: Stop prep from deleting an AC file that its restore command cannot bring back: one that Git ignores,
  or one under a `gavel/` that links to another folder. Refuse before any write, in every stack.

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

- IE31: Keep each project's `history.md` to what lasts. It grows by about 20 lines a release, and much of each
  section stops mattering: Changed repeats the release commit and `CHANGELOG.md`, and after-release checks
  under Risks are stale once done. Change the canon history format and release rules, so every adopter gets
  it through `gavel update`:
  - keep Decisions and accepted Risks;
  - cut Changed to one line, or drop it in favor of `CHANGELOG.md`;
  - put after-release checks only in the release report;
  - when a release reopens a decision, mark the old one as replaced, so a search no longer finds it settled.
  Leave existing sections as they are. Judge the changed rules in a Plain session.
