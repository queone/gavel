# gavel Plan

## Ideas To Explore

Highest IE number used: 63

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

- IE53: Have `gavel`'s prep move `_build_pin` and write the release index entry itself, so
  Package needs no hand steps and the two project rules for them can go. Prep would then run
  the index `go test`, adding seconds to every `gavel` prep, and its dry run and restore
  command would have to cover the new writes. Deferred until a release misses either step:
  both fail loudly today.

- IE54: Consider a line in the AC template that makes each Summary promise name the setup
  it covers, such as "in a section of labels and bullets". `parle` counts a broken promise
  as High. Two days of review reports, across `gavel` and an adopter, held 47 Highs in 20
  reports. 8 came from a promise wider than the work, and each was fixed by narrowing it
  in one round; most others were real defects. Such a line would have saved one round in
  two ACs, one of them the AC that removed the width checks. Deferred until a Summary
  promise again costs a review round.

- IE55: Consider canon rules that make agents test the Director's proposals, cite evidence
  for each premise, and keep their view through pushback. v0.88.0 shipped such rules, and
  v0.89.0 withdrew them; `git show v0.88.0:canon/AGENTS.md` holds the wording. In one
  before-and-after test, both versions rejected a false premise with a code citation; under
  pushback with nothing new, the old rules gave way silently and the new kept their view.
  Before a new try, run each version several times on a case where the needed fact sits
  only in a file the agent must open. Deferred until a recorded exchange shows an agent
  accepting a false Director premise, acting on a claim it did not check, or dropping its
  view after pushback that brought nothing new.

- IE57: Watch for tests whose only job is to prove that rejected or withdrawn behavior
  stays gone, written after v0.91.0. If one appears, move the v0.91.0 rule from the
  development guide to `AGENTS.md`. Deferred until a session or audit finds one.

- IE62: Revisit the rule for removing obsolete tests if an agent skips or deletes
  a check for a response the product still promises, such as a retired route's 404.

### Open

- IE63: Watch the rule that ends a reply with an `Awaiting` line only when its command is the Director's
  next step.
  - After the next `gavel update` in an adopter, check that a reply asking for a manual test step ends with
    that request, and that the line returns once every test has passed and nothing else waits.
  - Left open: an agent could read "`Package` or `rel`" as "either is possible" while a test waits, or treat
    numbered plan questions as blockers. Act if either is seen.
