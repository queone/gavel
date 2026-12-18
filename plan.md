# gavel Plan

## Ideas To Explore

Highest IE number used: 41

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

- IE39: Add build checks that probe `TOOL CMD --help` for each command, and that match the options in
  `Usage` with the `Options` rows. First settle a command inventory, single-command utilities, a
  `help` command, stdin and option shorthand. Deferred until a later catch: a named mistake that
  such a check would have found.

- IE37: In code projects, check that independent Go tests under `gavel/check/` run in parallel, as the
  build guides ask. No build step checks that yet. Two other checks shipped in v0.67.0: the script's
  size, and a Go test file in that folder. A step that runs the module would ignore the script's tiers
  and start a project's long entry test. A scan of the source would force a mark on a test that must
  run alone, and would accept a call that the run never reaches. Deferred until a project's check
  tests run one at a time by mistake.

- IE40: Run the help and version probes with `HOME` and `TMPDIR` set to the probe folder and a bare `PATH`,
  so a utility that ignores `-h` fails instead of acting. One adopter's first build ran a utility that
  treated `-h` as a normal run, and the probe made real changes on the Director's Mac. Decide what `PATH`
  a utility needs only to print help. Deferred until the adopter round ends.

### Open

- IE41: On Rust and Swift, name the project's declared version in the build's
  `Next: ./build.sh prep vX.Y.Z` line when that version is above the latest tag. Today `nextPatchTag` in
  `internal/build/rustbuild.go` reads only Git tags. With a declared version of 0.4.0 and a latest tag
  of v0.3.1, the line suggests v0.3.2, and prep with that version writes the declared version down to
  0.3.2. One move from Govna showed it.
