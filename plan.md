# gavel Plan

## Ideas To Explore

Highest IE number used: 13

### Deferred

- IE7: Before a Swift or DOC repository adopts `gavel`, write its `build.sh` master from Govna's
  final script, with the Go fixes: the full message check in prep, the word-bounded AC parse, the restore
  command, the release branch check, the prepared tree, the undo command, and the child fixes.
  When a second stack adopts, keep one source for shared script parts. When a stack's `build.sh`
  master lands, add that stack to the binary. Add the identity to the DOC agreement with DOC support.

- IE5: Freeze Govna once each repository that uses Govna has moved to `gavel` (the Director,
  2026-12-14). Each repository moves at the Director's pace; Swift and DOC repositories wait for
  IE7. Govna stays usable, and serves as the reference when judging whether `gavel` should grow.
  Govna sessions update its docs and keep its benchmark able to compare Plain, Short (`gavel`)
  and Long (Govna).
  The [proof checks](trial/proof-checks.md), the Director's
  [walk of the twenty open jobs](trial/job-walk.md) and the [binary decision](history.md#v0100) are done.
  Revisit `suspend` if the Director wants trials inside working repositories.

- IE2: When an agent next stops needlessly for a safety-only fix, or for a mechanical edit in a file
  the AC omits, decide whether such a change may go ahead without a stop when the report names it:
  a fix that only makes approved behavior safer, with no new capability, or an edit an approved
  change forces with one right answer. Today the contract says to stop and ask first. Judge the rule
  in a Plain session.

### Open

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check
  whether that retires release-batch rules or adds branch, merge and cleanup rules plus Director git
  commands. Run it as a standalone trial on one direct batch, and measure Director turns, rework, and
  added rules and commands (moved from Govna's plan, the Director, 2026-12-14).

- IE8: Report outstanding [script issues](trial/next-steps.md#step-3-scope-the-director-2026-12-11) to Govna.
  Follow the root Project Rules for each adopter that `gavel drift` flags.
  Report confirmed faults in reading plan numbers inside words (High), clearing unrelated lines
  and conflicting DOC release test timing. Flag Govna's claim that prep rejects a partial batch.
  Check Govna's utility rules against its scripts, Rust library builds and versions that Rust,
  Swift and DOC prep accept but release rejects.
