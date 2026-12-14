# gavel Plan

## Ideas To Explore

Highest IE number used: 13

### Deferred

- IE5: Move each repository that uses Govna to `gavel`, at the Director's pace; DOC
  repositories wait for IE7. Govna is frozen (the Director, 2026-12-14): its canon, scripts and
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

- IE7: Write the DOC `build.sh` master from Govna's final script, in its own AC, with the Go fixes:
  the full message check in prep, the word-bounded AC parse, the restore command, the release branch
  check, the prepared tree, the undo command, and the child fixes. Govna's list of known script
  faults (2026-12-14) adds three: leave out the `plan.md` pointer sweep, as the other masters do;
  make prep use release's strict version check; and run the `plan.md` check before any write, in a
  dry run and with `-B` too. Decide what DOC `./build.sh` does with no arguments. Keep DOC's date
  versions. When the master lands, add DOC to the binary, and add the identity to the DOC
  agreement. Then decide how four masters keep one source for shared script parts.

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check
  whether that retires release-batch rules or adds branch, merge and cleanup rules plus Director git
  commands. Run it as a standalone trial on one direct batch, and measure Director turns, rework, and
  added rules and commands (moved from Govna's plan, the Director, 2026-12-14).
