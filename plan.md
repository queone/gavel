# gavel Plan

## Ideas To Explore

Highest IE number used: 23

### Deferred

- IE5: Move each repository that uses Govna to `gavel` at the Director's pace.
  Govna is frozen (the Director, 2026-12-14). Its canon, scripts and
  binary take no change, and its known script faults stay unfixed. Govna stays usable, and serves
  as the reference when judging whether `gavel` should grow. Govna sessions update its docs and
  keep its benchmark able to compare Plain, Short (`gavel`) and Long (Govna).
  The [proof checks](history.md#v070), [twenty gap decisions](history.md#v080) and
  [binary decision](history.md#v0100) are done.
  Revisit `suspend` if the Director wants trials inside working repositories.

- IE2: When an agent next stops needlessly for a safety-only fix, or for a mechanical edit in a file
  the AC omits, decide whether such a change may go ahead without a stop when the report names it:
  a fix that only makes approved behavior safer, with no new capability, or an edit an approved
  change forces with one right answer. Today the contract says to stop and ask first. Judge the rule
  in a Plain session.

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check
  whether that retires release-batch rules or adds branch, merge and cleanup rules plus Director git
  commands. Run it as a standalone trial on one direct batch, and measure Director turns, rework, and
  added rules and commands (moved from Govna's plan, the Director, 2026-12-14).

### Open

- IE20: Give Rust and Swift the help check Go has. Only the Go build
  checks a utility's help output: one help text for -h, -? and --help;
  the first four lines; section order; no Overview or Notes heading;
  no escape codes without a terminal; and a README Usage block that
  matches the help. The guides ask the same of all three stacks.
  Bring Rust and Swift to parity unless a technical limit prevents it.

- IE21: Keep the Go cache warm when a build runs in a Codex sandbox.
  There, build.sh moves GOCACHE and the staticcheck cache to a new
  temporary folder when the normal cache is not writable, so every
  build compiles from scratch. Find the Codex sandbox setting that
  lets the build write the normal caches, and document it for
  adopters. Keep the build.sh fallback.

- IE22: Run child builds in parallel. A parent's build runs each
  child's build.sh one at a time, so a parent with many children
  waits for their sum. Decide how to run them in parallel while
  keeping each child's output readable and each failure named, and
  whether prep and release keep their order. Settle this before the
  first repository with children adopts gavel.

- IE23: Cut process starts in the build tests, to bring the full
  build under 1 minute. With the build tests in parallel it takes
  about 65 s and is CPU-bound: buildtest spends about 4.5 of its 7
  CPU-minutes starting Bash and Git, and internal/gavel slows from
  20 s to 32 s beside it.
  Find where tests can share fixtures or start fewer processes,
  without losing any check.

- IE7: Decide how the four `build.sh` masters can share one source. Compare generating self-contained
  scripts with moving work into the `gavel` binary. Compare build and prep times, maintenance effort,
  script size and how much contract text each option can safely remove. Revisit the
  [version decision](history.md#v0140). How would each repository keep its own build behavior offline,
  on a fresh checkout or with a different `gavel` version installed? Assess each group in turn.
  - All four stacks share release and Git safety checks, `CHANGELOG.md` checks, AC cleanup, prep checks
    and reports, and Markdown checks for identifiers and `plan.md`. Message validation varies slightly.
  - Go, Rust and Swift share child repository handling. DOC has no children.
  - Each stack has its own script structure, argument handling and help. Identify what can be shared.
  - Each code stack builds, tests, checks and installs its own utilities. DOC skips those steps.
    Keep track of stack differences in Markdown checks, test naming and prep work such as version bumps.
    The fence scan was removed.
