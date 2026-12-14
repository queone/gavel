# gavel Plan

## Ideas To Explore

Highest IE number used: 16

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

### Open

- IE15: Resolve the five remaining trial audit findings and both [earlier risks](history.md#v0210).
  - **Confirmed defects**
    - Swift still builds selected products and skips children despite the agreed cut.
    - Go promises a second version check after installation that it no longer runs.
    - The DOC tag preview omits the actual command's `--cleanup=verbatim` flag.
    - Git can skip untracked Markdown in unreadable directories and still exit successfully.
      Catch the omission without rejecting Git tracing.
  - **Decisions to clarify**
    - Does the Swift version exemption cover command-line flags and output?
    - Should migration remove old plan links or rewrite them as the README instructs?
    - Does DOC still need its printed-command rule and plan example alongside the checks?

- IE16: Stop publication if the embedded fingerprint index lacks the shipping version.
  Without that entry, `gavel init` and `gavel update` fail (see [v0.18.1](history.md#v0181)).
  In a separate AC independent of IE7, evaluate checking for the entry when the release runs
  `gavel --version`. This could stop installation, tagging and pushing without changing the shared
  `build.sh`. Preserve development builds and test recovery after the local release commit.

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

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check
  whether that retires release-batch rules or adds branch, merge and cleanup rules plus Director git
  commands. Run it as a standalone trial on one direct batch, and measure Director turns, rework, and
  added rules and commands (moved from Govna's plan, the Director, 2026-12-14).
