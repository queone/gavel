# gavel Plan

## Ideas To Explore

Highest IE number used: 51

### Deferred

- IE2: When an agent next stops needlessly for a safety-only fix, or for a mechanical edit
  in a file the AC omits, decide whether such a change may go ahead without a stop when
  the report names it: a fix that only makes approved behavior safer, with no new
  capability, or an edit an approved change forces with one right answer. Today the
  contract says to stop and ask first. Judge the rule in a Plain session.

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test
  whether a pull request or issue can carry an AC's scope, decisions and test results in
  place of the AC file. Check whether that retires release-batch rules or adds branch,
  merge and cleanup rules plus Director git commands. Run it as a standalone trial on one
  direct batch, and measure Director turns, rework, and added rules and commands (moved
  from Govna's plan).

- IE39: Add build checks that probe `TOOL CMD --help` for each command, and that match the
  options in `Usage` with the `Options` rows. First settle a command inventory,
  single-command utilities, a `help` command, stdin and option shorthand. Deferred until a
  later catch: a named mistake that such a check would have found.

- IE37: In code projects, check that independent Go tests under `gavel/check/` run in
  parallel, as the build guides ask. No build step checks that yet. Two other checks
  shipped in v0.67.0: the script's size, and a Go test file in that folder. A step that
  runs the module would ignore the script's tiers and start a project's long entry test. A
  scan of the source would force a mark on a test that must run alone, and would accept a
  call that the run never reaches. Deferred until a project's check tests run one at a
  time by mistake.

- IE46: Give the help probe a time limit, as the version probe has 5 seconds. A utility
  that ignores `-h` and never ends hangs the build today. Decide the limit, and whether
  the probe then ends the utility's whole process group, as the version probe does.
  Deferred until a build hangs this way: none has yet.

- IE32: Decide whether the Swift build should add `--parallel` to its test step.
  `swift test` in Swift 6.4 defaults to `--no-parallel`, and the build passes no such
  option, so XCTest tests run one at a time. Swift has no call for each test, as Go has,
  so there is nothing to check per test. A project whose tests share a file or a port
  would fail with the option, and no mark exempts a test. Whether Swift Testing tests run
  in parallel by default is not yet checked. Deferred until a Swift project's test step is
  too slow: none is on record.

### Open

- IE50: Prep and the release skip their child checks when a `gavel` link's target
  disappears between two lookups in one run, since the registry then reads as absent. Only
  another process that changes the link during the run can cause this. Decide whether to
  close it, such as by checking `gavel` again after an absent `children.txt`, or to accept
  the risk in `history.md`.

- IE51: A `gavel/children.txt` that is a named pipe with no writer hangs prep, the release
  and the build, which read it with no time limit. Decide whether to refuse a registry
  that is not a regular file.
