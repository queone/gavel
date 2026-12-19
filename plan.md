# gavel Plan

## Ideas To Explore

Highest IE number used: 48

### Deferred

- IE48: Check the files the Director reads most at 80 characters: `plan.md`,
  each AC, and each new `history.md` section, such as the shipping version's at
  prep. Use the greedy fill the Director now uses in chat: break a line only
  before a word that would pass 80, or where the paragraph or list item ends,
  and indent each later line of an item to its text. Also flag a line broken
  early; each finding names the word to move up, so an agent fixes it in one
  pass. Today `internal/build/markdown.go` checks only that `plan.md` lines fit
  in 110. Leave older `history.md` sections, `AGENTS.md`, the guides,
  `README.md` and `arch.md` as they are, so the canon needs no refill. Code,
  tables and URLs stay exempt. Each adopter refills its `plan.md` once.
  Deferred until the Director has tried 80 in chat for about a week, from
  2026-12-19.

- IE2: When an agent next stops needlessly for a safety-only fix, or for a mechanical edit in a file the AC
  omits, decide whether such a change may go ahead without a stop when the report names it: a fix that only
  makes approved behavior safer, with no new capability, or an edit an approved change forces with one
  right answer. Today the contract says to stop and ask first. Judge the rule in a Plain session.

- IE13: Explore git branches for `gavel` work. Try one branch per direct batch, and test whether a pull
  request or issue can carry an AC's scope, decisions and test results in place of the AC file. Check whether
  that retires release-batch rules or adds branch, merge and cleanup rules plus Director git commands. Run it
  as a standalone trial on one direct batch, and measure Director turns, rework, and added rules and commands
  (moved from Govna's plan).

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

- IE46: Give the help probe a time limit, as the version probe has 5 seconds. A utility that ignores `-h`
  and never ends hangs the build today. Decide the limit, and whether the probe then ends the utility's
  whole process group, as the version probe does. Deferred until a build hangs this way: none has yet.

- IE32: Decide whether the Swift build should add `--parallel` to its test step. `swift test` in
  Swift 6.4 defaults to `--no-parallel`, and the build passes no such option, so XCTest tests run one at
  a time. Swift has no call for each test, as Go has, so there is nothing to check per test. A project
  whose tests share a file or a port would fail with the option, and no mark exempts a test. Whether
  Swift Testing tests run in parallel by default is not yet checked. Deferred until a Swift project's
  test step is too slow: none is on record.

### Open
