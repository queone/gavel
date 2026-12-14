# gavel Plan

## Ideas To Explore

Highest IE number used: 13

### Deferred

- IE5: Move each repository that uses Govna to `gavel` at the Director's pace.
  Govna is frozen (the Director, 2026-12-14). Its canon, scripts and
  binary take no change, and its known script faults stay unfixed. Govna stays usable, and serves
  as the reference when judging whether `gavel` should grow. Govna sessions update its docs and
  keep its benchmark able to compare Plain, Short (`gavel`) and Long (Govna).
  The [proof checks](trial/proof-checks.md), the Director's
  [walk of the twenty open jobs](trial/job-walk.md) and the [binary decision](history.md#v0100) are done.
  Revisit `suspend` if the Director wants trials inside working repositories.

- IE2: When an agent next stops needlessly for a safety-only fix, or for a mechanical edit in a file
  the AC omits, decide whether such a change may go ahead without a stop when the report names it:
  a fix that only makes approved behavior safer, with no new capability, or an edit an approved
  change forces with one right answer. Today the contract says to stop and ask first. Judge the rule
  in a Plain session.

### Open

- IE7: Decide how four masters keep one source for shared script parts.

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check
  whether that retires release-batch rules or adds branch, merge and cleanup rules plus Director git
  commands. Run it as a standalone trial on one direct batch, and measure Director turns, rework, and
  added rules and commands (moved from Govna's plan, the Director, 2026-12-14).
