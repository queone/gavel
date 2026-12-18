# gavel Plan

## Ideas To Explore

Highest IE number used: 46

### Deferred

- IE2: When an agent next stops needlessly for a safety-only fix, or for a mechanical edit in a file the AC
  omits, decide whether such a change may go ahead without a stop when the report names it: a fix that only
  makes approved behavior safer, with no new capability, or an edit an approved change forces with one
  right answer. Today the contract says to stop and ask first. Judge the rule in a Plain session.

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check whether
  that retires release-batch rules or adds branch, merge and cleanup rules plus Director git commands. Run it
  as a standalone trial on one direct batch, and measure Director turns, rework, and added rules and commands
  (moved from Govna's plan, the Director, 2026-12-14).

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

### Open

- IE32: Check whether `swift test` runs tests in parallel by default. If not, decide whether the Swift build
  should require it, as the Go build does in `internal/build/parallel.go`.

- IE45: Close three gaps that one Go project's first release showed. Go prep sets `programVersion` and the
  usage line in `cmd/<utility>/README.md`, but not a usage block in the root `README.md`. That project kept
  its usage block there, and its test of that block against the help output failed after the release. The
  release runs no test on the tree that prep changed, and the last full build ran before prep at the old
  version, so the failure shipped. The build also does not catch a starter placeholder left unfilled: that
  project's `plan.md` shipped with the title `# <repository name> Plan`.

- IE46: Give the help probe a time limit, as the version probe has 5 seconds. A utility that ignores `-h`
  and never ends hangs the build today. Decide the limit, and whether the probe then ends the utility's
  whole process group, as the version probe does.
