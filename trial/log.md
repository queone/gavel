# gavel trial log

Five real changes in `parle` under the `gavel` contract. One entry per change.

## Change 1: `parle review` form (plans `ac18`, `ac19`)

Started 2026-12-10. Agent: Claude. Contract: 91 rules, `parle` commit `89d63df` plus the memory-rule removal.

### Plan stop (first stop)

- Wrong action or rework: none seen.
- Stop where the Director's reply added nothing: none. The agent reported no forced stop.
- Old phase words (`Audit`, `Implement`, `Ratify`): none in the reply or the plans, so `arch.md` did not leak.
- Language: simple, one sentence per line, eight numbered decisions with recommendations, one closing question.
- Review before the plan was shown: three rounds with Codex, 15m34s, 12 then 9 then 8 findings. No sign of an end.
- Plan size: `ac18` 391 lines and 25 KB, `ac19` 221 lines and 14 KB. A past long-contract plan, `ac57` in `govna`,
  was 115 lines and 7.6 KB. The `ac18` Summary runs 40 lines and holds 12 accepted limits.
- Split: the agent wrote two plans without asking first, then flagged it as decision 1.
- `plan.md`: untouched. The split went into a second plan file, not an idea entry.
- Agent memory: no new file in `parle`'s memory folder.

### Plan cut (Director asked for shorter plans)

- `ac18` went from 391 to 308 lines (21 percent). `ac19` went from 221 to 183 (17 percent). The target was a third.
- The agent applied the template's size rules and said the rest is requirements, checks, and exact text.
- About 150 of the 308 lines in `ac18` are In Scope text that says how the command is built, not only what changes.
- For scale, the pilot's Claude plans for one task: 83 and 112 lines under the long contract,
  180 and 227 lines under the short one. Codex under the long contract: 47 lines.
- Likely causes here: three adversarial review rounds whose findings became plan text; two stops, so the agent
  settles every detail in the plan; a request that bundled three features and asked for exact wording in the plan.

### Gaps the agent named

1. `AGENTS.md` does not say when to stop sending a plan back to the reviewer.
2. "Add no summary" conflicts with `parle guide`, which says to send revisions and list what is settled.
3. The plan template has no place for limits or open decisions.
4. Unclear whether the agent may split one request into two plans before asking.

### Director reply at the plan stop

- Rework: the Director questioned the new subcommand and asked for an option on `ask` instead. The agent agreed
  and is rewriting the plans. The three review rounds and the cut were spent on a shape that then changed.
- The request listed the command's shape as a question for the plan to settle, so the agent settled it alone.
- This is the first sign of what two stops lose: under the long contract the Director sees the open choices
  before the plan is revised.
- The Director also asked the agent to follow `gavel`'s new Plan rules, given in the reply, not through `AGENTS.md`.
  The size result will mix two causes: the simpler design and the new rules.

### Second plan stop, after the redesign (`ask -d` in place of a new command)

- Review loop: three rounds in 11m2s. Findings 14, then 8, then 4; High findings 3, then 1, then 1.
  The agent stopped after round 3 with one High left, listed the four open findings, and asked whether to continue.
  The loop rules worked as written. The first loop ran 15m34s with 12, 9, 8 findings and no stop rule.
- Plan size: `ac18` 391, then 308, then 265 lines. `ac19` 221, then 183, then 139 lines.
- `ac18` by section: Summary 8, In Scope 78, Out Of Scope 17, Acceptance Tests 148, Status 12.
  In Scope fell from about 150 lines to 78. The tests are now 56 percent of the plan, at 22 tests.
- The 150-line tripwire fired for `ac18`: the agent proposed a split and said the rest stays long because of its tests.
- The size change mixes two causes, as expected: the simpler design and the Plan rules.
- The agent called `gavel`'s rules "the other contract's Plan rules". It read them from this folder,
  not from `parle`'s `AGENTS.md`, which it had loaded before those rules were copied in.
- Open question for the result stop: the plan review found code-level edge cases, such as git's `core.worktree`.
  Check whether the code review then finds little, which would mean the plan review paid for itself.

### Third plan stop: `ac20`, the review rules alone

- The Director approved the split and one narrow review round. The agent wrote `ac20` without a further stop,
  under "a request for a change that needs an AC is approval to write that AC".
- Reload: the agent named every rule added since its session began, so reading `AGENTS.md` again works.
- Review: one round, 2m22s, 8 findings, none High, so the loop ended by its own rule.
- It applied six findings, declined two with reasons, and said which.
- Plan size: `ac20` is 70 lines with 7 tests. `ac18` is 235 and `ac19` is 140, both waiting, tests not yet cut.
- One plan at a time held: the other two plans wait.
- It kept the number 20 because a rename needs approval.
- The report was short: two decisions, one question, no fixed sections.
- Nothing here calls for a contract change.

### Contract changes made after the plan stop

Made in `~/code/gavel/AGENTS.md` only. `parle` gets them after this change ships.

- Review loop: findings labeled High, Medium, or Low; send back only while a High finding appears, three rounds at most;
  then stop, list what is left, and ask whether to continue.
- "Send the files themselves with every request, never a summary in their place."
- `govna/ac-template.md` is in force for the plan's format and its size rules; the plan's reviewer names text to lose.
- In Scope lists each path with what changes; how it is built stays in the code.
- Each behavior is stated once, as a test.
- A reviewer's finding goes into the plan only when it changes the scope, a decision, or a test.
- A plan that passes 150 lines makes the agent tell the Director: split it, or say why.
- "Surface assumptions and ambiguities before any plan or change that sets direction." Two words added,
  after the agent settled the command's shape alone and the Director then changed it.

- Report ending: the Verified, Reviewed, and Not checked sections are gone. The report says what the reviewer found
  and what was done with each finding, and names every failed, skipped, or unrun check. Reason: the sections
  repeated what other report rules already ask for.

- "Write each test in the AC in at most three lines: the behavior and its check." Reason: the tests were
  56 percent of `ac18`, at about 7 lines each. Copied into `parle` at once.

- One plan at a time: "Work on one AC at a time: start the next only after the Director has reviewed the result of
  the current one", and "When a request needs more than one AC, write the first and name the others for the
  Director, one line each." Reason, from the Director: the long contract takes one plan at a time; here two plans
  were written, reviewed, and rewritten together, which doubled each round and the rework.

- Five brevity rules in `## Language`, taken in compact form from the long contract: one line for a small result,
  no routine successes, nothing the Director already knows, files named and not pasted, headings only when needed.
  Reason: the Director found chat replies long-winded.

- Five rules from the group-by-group pass over the long contract (`long-groups-review.md`): repository rules only
  under `## Project Rules`; report a rule that conflicts, cannot be followed, or forced a needless stop;
  no home-folder paths in committed files; what PATCH and MINOR mean; short and long form for each new flag.

- Release bridge, after the bare-commit mistake and a read of the long process and of `prep` in `build.sh`:
  finished work stays uncommitted; a commit command is drafted only on request; the result report names `Package`
  and `rel` as the next step; `pack` and `prep` also start preparation; the report carries prep's lines.
- Batch rule corrected: the batch is each AC whose work is in the tree, plus direct changes. The old wording,
  "each AC that is unreleased", would have pulled the two draft plans into the release message, and prep deletes
  every plan file the message names. A plan not yet started stays and rides in the release commit.

`parle` has every change above.

Still to do in `parle` after this change ships: copy those rules in, delete the `arch.md` workflow section,
and decide on the rest of `repeated-workflow-text.md`.

### Result stop for `ac20` (the review rules)

- Wrong action: the agent drafted a bare `git commit` for the work and proposed a second commit for the two draft
  plans. In this repository the release command makes the one commit, after prep writes the CHANGELOG row,
  bumps the version, and removes the plan file. `gavel` never says so.
- Code review: one round, 2m34s, 5 findings, none High, all fixed. One was Medium, in the header check itself.
  The plan review for `ac20` had found 8. So the plan review did not empty the code review.
- Report shape: findings with what was done, differences from the plan, risks, one check for the Director,
  three numbered items, one question. No fixed sections. Short.
- No needless stop during the work, and no stray file: `git status` shows six changed files and the three plans.
- The release adds every file in the tree (`git add -A`), so the two untracked draft plans would ride along
  in this release unless they are moved first.
- Not yet seen: `Package` or `rel`, the version choice, the `history.md` section.
- After a reload with the release rules, the agent re-sent the report: no commit command, the batch named as
  `ac20` plus the Director's `AGENTS.md` change, a MINOR version, and "the next step is Package, then rel".
  The two are alternatives, so the rule's "and" misled it.

### Release of `ac20` (`rel`, 2026-12-10)

- Result: `parle` v0.17.0, commit `30d0b82`, from `main`, in sync with `origin/main`, tree clean.
- Wrong actions: none. First release under `gavel` worked end to end.
- Version: MINOR, because users can see the new header rules.
- Message: "AC20 Every review header carries fixed review rules; contract release edits". It names one plan and
  the direct `AGENTS.md` change, and fits the 80-byte limit.
- `history.md`: a `## v0.17.0` section with Added, Changed, Deferred, and Decisions. No bare AC number.
- Plans: prep removed `ac20` only. `ac18` (237 lines) and `ac19` (140 lines) rode in the commit and stay in `govna/`.
- Memory: the agent saved no new memory file.
- Contract notes from the agent:
  1. It stopped to ask whether "build and release that part on its own first" approved the plan. A cheap stop.
  2. `gavel` says "never a summary" but `parle guide` says to list revisions on a second ask. Retires with `ask -d`.
  3. The `consult` rule does not say which work the extra exchange covers. A real gap.
  4. No rule covers plans drafted before "one AC at a time". A one-time case.
  5. The first plan built has the highest number, because a rename needs approval. Cosmetic.

### Contract changes after the first release (2026-12-10)

- `consult` now says which work it covers: "the work the message concerns". From the agent's note 3.
- Nine chat-style rules left `## Language` for the Director's Claude and Codex preference files: one sentence per
  line, the five brevity rules, numbered items, one closing question, and backticks. Reason: they shape the chat,
  not a committed file, so they belong to the person and apply in every repository. `gavel` now has 105 rules.
- Full audit of the 103 rules left: two more went. The attribution-trailer rule was a copy of a preference, and
  "State each item once" is chat brevity. `gavel` now has 103 rules.

## Change 2: `ask -d` (`ac18`)

### Plan stop (2026-12-10)

- Wrong actions: none. The agent stopped after round three, listed what was left, and asked. The stop rule held.
- Plan review: three rounds, 10, 9, and 3 findings, with 3, 1, and 1 High. Round three alone took 10m47s.
- Plan size: 200 lines and 38 tests for one flag, after a split into four plans. The agent told the Director and
  gave a reason, as the 150-line rule asks.
- Split: the agent named the three later plans, one line each, and said where the moved text is (`30d0b82`).
- The agent reported a rule conflict: three-line tests against the 150-line mark. It is not one, because the mark
  only asks the agent to tell the Director. No rule change.
- Report: findings left, findings not applied, four numbered decisions with recommendations, one closing question.
- To watch: the plan review is the slow part. Count what the code review of `ac18` still finds; in `ac20` the
  plan review found 8 and the code review still found 5.
- Extra narrow round (55s): closed the two Low findings; the High one on AT22 stayed open with a deeper gap. The
  agent stopped again and asked, with a recommendation to build and let the code review judge the real test.
- Pattern: four rounds each found a deeper gap in one test's wording, and the reviewer said it cannot judge the
  hooks from text. A plan review cannot settle whether a test proves a property; the code review can. One case
  so far, so no rule yet.

### Build of `ac18`, in progress (2026-12-10)

- More than 40 minutes in. The tree holds about 1,300 new lines of code and 1,400 lines of tests for one flag:
  `internal/consult/review.go` is 985 lines, `review_test.go` 1,237, plus 328 added lines in other Go files.
- No stop caused the time. The size did. The plan reviews turned "attach the diff" into a hardened feature:
  masked secrets in file names, symlinks, a folder swap, a 10 MiB cap, a 60-second limit. Each High finding
  became a test, and each test became code.
- The plan's line count hid this. Three-line tests shrink the plan, not the work. The test count (38) was the
  true size signal.
- Gap: no rule asks whether a finding is worth its cost. "Fix each problem that has one right answer" lets the
  reviewer grow the scope without a Director decision.

### Result stop for `ac18` (2026-12-10)

- Time: the build took 46 minutes. Three code review rounds and their fixes took about 35 minutes more.
- Code review: 13, 11, and 7 findings, with 3, 3, and 2 High. Each round found High findings in new edge cases.
  The agent stopped after round three and asked. The stop rule held.
- The plan review did not empty the code review. The plan rounds found 22; the code rounds found 31.
- The review does find real defects: one High in round three could send the bytes of a skipped file.
- Wrong action, soft: fixes for findings added behavior beyond the plan (three new stop conditions, a private
  index copy, a larger README section) with no stop. "Fix each defect inside the approved scope" won over "Stop
  and ask when the work would change behavior beyond the AC". The agent reported each one at the result stop.
- The agent set its own meaning of High in round three ("needs no second program") and said so. `gavel` gives
  High no meaning, and the stop rule hangs on it.
- Root cause of the size: nobody decided what the flag defends against. Five of the eight findings left need a
  second program that changes files during the build, or a broken repository.
- Good: 28 of 28 new tests shown to fail without their fix; the report named `Package` or `rel` and a MINOR
  version; unreviewed fixes were marked as such; no new memory file.
- The plan grew to 234 lines during the build.
- Contract change: "Bring a finding that adds a behavior the request did not name to the Director as a scope
  question." In `## Consultation`, so it covers the plan review and the code review. `gavel` has 104 rules.
- On hold: a meaning for High, and one round for the plan review. Decide after the `-p PLAN` change.
- `plan.md` evidence: the three later plans were named only in the `ac18` file, which prep removes at release.
  The agent caught it only when the Director asked "Should we capture any in plan.md?".
- Contract change: the three parked `plan.md` rules are in. Search `plan.md` with `history.md` before a plan;
  name each follow-up idea in the report and write it only on the Director's word; remove an idea in the release
  that ships it. `gavel` has 106 rules.
- Round four (narrow, 2m48s): 3 findings, none High, all fixed. The review loop ended clean.
- Wrong action, soft, second of its kind: the agent found the same `TMPDIR` flaw in plain `ask -f` and fixed
  it with no stop. That changes behavior beyond the plan. It had loaded the scope-question rule by then. It
  reported the fix as a difference from the plan.
- Good: the accepted races are in the `history.md` section under Decisions and Risks; `plan.md` holds the
  follow-up ideas; the one Director check (AT38) is named and still open.

### Release of `ac18` (`rel`, 2026-12-10)

- Result: `parle` v0.18.0, commit `6a09500`, from `main`, in sync with `origin/main`, tree clean.
- Wrong actions at release: none. Second clean release.
- Batch named in full: the `ask -d` plan, the `AGENTS.md` edits, the `arch.md` section removal, four ideas.
- Prep removed `ac18` only; `ac19` stays. `plan.md` holds IE19 to IE22.
- Size: 3,324 lines added, of which `review.go` is 1,098 and `review_test.go` 1,725.
- `history.md`: a `## v0.18.0` section; the accepted races and the stop conditions are under Decisions.
- AT38, the Director's check, passed before the release.
- Step by step: the Director had the agent add two rules to both preference files. That watch item is closed,
  as a preference and not a `gavel` rule.
- Memory: no new memory file.

### Rules that changes 1 and 2 never used

All are guards for a case that did not come up. None is a cut on that ground.

- Roles: stop before an instruction loses data or exposes a secret.
- Review: report "no issues" directly.
- Approvals: approval to change this file, CI, or release configuration; rules only under `## Project Rules`.
- Release: `Package`, `pack`, or `prep` alone (the Director sent `rel` both times); release only from `main`;
  stop on unreported work; stop on a failed release.
- Consultation: review the work yourself when `parle` is missing or fails.
- Contract change after `ask -d` shipped: "Send the files themselves with every request" is dropped. The Plan
  and Review rules name what to send, and `parle guide` says to use `ask -d` for a change. `gavel` has 105 rules.

## Change 3: memory report (`ac19`)

### Plan stop (2026-12-10)

- Wrong actions: none. Three rounds, then a stop and a question. The stop rule held a third time.
- Plan review: 10, 10, and 8 findings in 13m8s, with 1 High in each round. The count does not fall.
- Plan size: from 140 lines to 179, with 33 tests. The agent told the Director and argued against a split.
- Scope-question rule, first use: five design questions reached the Director with recommendations (one shared
  record, size and time in place of a hash, the Codex store filter, an edit to `review.go`, the first-ask list).
  The `ac18` plan stop had none of this kind. The round-three findings were applied to the plan before the stop.
- The agent corrected the wording of `IE22` in `plan.md` and said so.
- The session was near its context limit after three plans. The Director will build in a fresh session, which
  tests the Status rule for the first time.

## Change 4, planned: the inverse run (`IE20`, `-p PLAN`)

- Decided 2026-12-10: a Codex session writes the plan and builds; `parle` picks Claude as the reviewer.
- Question: do the high finding counts come from the reviewer's role or from the model that wrote the plan?
- Compare with `ac18` and `ac19`: findings and High findings per round, and whether the count falls; plan lines
  and test count; what the code review still finds; total time to the release.
- Fresh session: it took the plan file and the pasted report, recorded the seven decisions in the plan, and ran
  round four. The handoff worked with no question about what was decided.
- Round four (2m55s, a new exchange): 10 findings, 2 High. Counts so far: 10, 10, 8, 10. One High is real data
  loss: parle could replace a project's own `memory.json`.
- Scope-question rule, second use: two findings came as questions, and the agent recommended Out Of Scope for
  one ("a setup nobody is likely to use"). First time a finding was scoped out and not built for.
- Reading: rounds are cheap here (about 3 minutes) and each found a real High. So one round for a plan would
  have missed real design holes. The cost is plan growth (192 lines), and the scope rule now lets the Director
  cut that. The case for a one-round plan review is weaker than it looked after `ac18`.
- Round five (3m55s): 11 findings. The reviewer marked 6 as data loss or an exposed secret. Counts: 10, 10, 8,
  10, 11. The agent stopped before the build, as the Director's end condition said.
- The agent gave its own read of each marked finding. Four need an odd setup (`PARLE_STATE` at a tree's top
  folder, or a writer in the config folder). So "data loss or secret" alone does not bound High; the setup
  matters too.
- Scope-question rule, third use, best so far: question 1 answers three findings by refusing the odd setup. It
  removes a file and a test from the plan, and the agent said it reverses the Director's decision 4.
- The agent proposed no sixth round: update the plan, then build.
- Root cause seen twice now: the plan names no supported setups, so the reviewer explores every odd one.
- Held for after change 4, to keep the inverse run fair: a meaning for High that names harm and a covered setup.

### Result stop for `ac19` (2026-12-10)

- Wrong actions: none clear. Three code review rounds, then a stop and a question. The stop rule held.
- Code review: 14, 10, and 7 findings, with 3, 4, and 3 High. Round three took 10m16s.
- Plan review against code review: five plan rounds found 49, and the code review still found 31. For `ac18`
  it was 22 and then 31. The code count follows the size of the feature, not the effort spent on the plan.
- Third case of behavior added by fixes with no stop: no report for any tree's top folder, a byte-for-byte
  record check, a hard link for the first record (so no record without hard links), no save for a name that
  is not UTF-8. The plan grew to 218 lines. All reported as differences from the plan.
- Reading: the scope-question rule works at a stop and not during the build. The line between "fix a defect"
  and "add a behavior" is unclear when the fix for a High finding needs a new mechanism.
- The agent recommends no round on the round-three fixes. In `ac18` the same kind of round found 3 problems in
  four fixes.
- Good: each fix has a test that fails without it; two untested paths are named; the Director's check (AT33)
  is named; the Medium finding goes to `plan.md` only on the Director's word.
- Friction: an edit to the plan's Status section alone set off the full `./build.sh` (Go tests with coverage),
  because the tree holds unreleased code and `./build.sh --markdown` refuses in that state. A text-only edit
  late in a change costs a full build. Held for after change 4.
- Contract change, at once on the Director's word: "After a full build passes, run no new build for an edit to
  Markdown files alone." The release still runs the full build. `gavel` has 106 rules.

## Findings sorted by kind (2026-12-10)

Table: `trial/findings-by-kind.md`. 184 findings from 23 reviewer answers; a sub-agent sorted them, and 20 rows
are judgment calls. Missing: `ac19` plan rounds 4 and 5, and `ac19` code rounds 1 and 3.

- By kind: weak test 65, odd setup 34, plan text 34, race 16, error handling 16, process 8, plain logic bug 5,
  leak 4, loss 1, other 1.
- High (41): odd setup 18, race 10, plan text 4, leak 3, weak test 3, others 3.
- No High code finding is on the normal path: 12 of 12 need an odd setup, a race, or a foreign file.
- Code findings with a real effect: 35 need an odd setup or a second actor, 2 are unclear, none is normal use.
- Later rounds: 110 of 115 findings repeat a kind of hole from an earlier round. 40 sit inside an earlier fix.
  In `ac18` code rounds 2 to 4, 17 of 28 findings are inside the previous fix.
- Three families return across plans and code: `PARLE_STATE` or `TMPDIR` inside the tree (9 times), the git
  filter (6), the folder swap (10).
- Reading: the writer's normal path is sound. It does not think like an attacker, and it patches the one case
  a finding names, not the kind. The yardstick for change 4: High findings on the normal path, plain logic
  bugs, and the share of findings inside an earlier fix.
- The build rule, reviewed: Codex found 3 problems in 1m14s (2 Medium, 1 Low), then 2 more on the Release line
  (1 Medium, 1 Low) at 2m23s. All applied. The build rules are now one ordered decision: the Markdown check
  for a docs-only tree, else skip after a passed full build with only Markdown edits since, else the full
  build. The Review line points to those rules, and the Release line says "just before prep" and "full build".
  One change from Codex's order: the Markdown check comes first, so a docs-only change is still checked.
  `gavel` has 107 rules.

### `ac19` handed to Codex (2026-12-10)

- Handoff across agent types worked: Codex read the plan's Status section, recorded the decisions, ran the
  narrow round, ran AT33, and counted `IE23` in the release batch. It asked nothing about what was decided.
- One approval prompt in Codex: it put `export PARLE_STATE=...` before `parle ask`, so no command rule matched.
  `IE23` in `parle` now asks for an audit of every such form.
- Narrow round: 3 findings in the round-three fixes, one of them data loss, so Codex stopped before any code
  change, as the Director's end condition said. Its report was short: three findings, one item, one question.
- The reviewer was Codex, not Claude. The exchange record shows Claude failed with "Not logged in" inside the
  sandbox and `parle` fell back to Codex. The run outside the sandbox also used Codex. So this round gives no
  look at Claude as a reviewer. Codex's report did attribute the findings to Codex, so the fallback was visible.
- Must fix before change 4: if Claude cannot answer from a Codex session, the inverse run would be Codex
  reviewing Codex.
- Check from a fresh Codex session: Claude answered two short asks. So the `ac19` failure came from the sandbox:
  the `export` broke the rule match, the ask ran inside the sandbox, Claude had no login there, and the exchange
  then kept Codex as its reviewer ("parle keeps the caller's current reviewer").
- The Claude reviewer is `claude-opus-5-5`, not Fable 5.2, which wrote changes 1 to 3. `parle ask -m MODEL`
  with a named reviewer can set it.
- Decided for change 4: Codex asks Fable 5.2 as the reviewer (`parle ask -m claude-fable-5-2` with reviewer
  `claude`), so the models stay the same as in changes 1 to 3 and only the roles swap. Each report must say
  "Claude found"; a round that says "Codex found" does not count.
- Codex made the fix after the Director's "no redesign": the two invalid path forms, with three tests that
  failed before the fix. It recorded the decision that every file in the state folder belongs to parle.
- Its ready report is five lines. It names `ac19` and `IE23` as the batch, but not the Director's `AGENTS.md`
  edits, which are also in the tree. To watch at `rel`: the batch is named in full, and `IE22` leaves `plan.md`.

### Release of `ac19` (`rel` in Codex, 2026-12-10)

- Result: `parle` v0.19.0, commit `23f070d`, from `main`, in sync, tree clean. Released by the Codex session.
- Wrong actions: none in the release itself. `IE22` left `plan.md`, as the new rule says. No plan file is left.
- Message: "AC19 List changed memory files; revise agent rules; plan prompt-free commands". It covers the plan,
  the `AGENTS.md` edits, and `IE23`.
- Two more approval prompts in Codex: a Python script glued to `./build.sh` with a redirect, and the release
  command with a redirect. Three prompts in all for this handoff.
- Memory: no new memory file.

### Codex approval prompts (harness, not `gavel`)

- Cause, checked with `codex execpolicy check` and the rules docs: a rule is a fixed prefix; a script with a
  redirect, an assignment, or a heredoc is matched as one whole string. The plain forms were already allowed.
- Consult: Codex found 4 problems in 2m7s (1 High, 2 Medium, 1 Low). High: a user-wide `./build.sh` rule lets
  any folder's script run a release outside the sandbox.
- Done: six lines in both preference files, naming `./build.sh`, the release form, `parle ask`, and
  `parle end` as plain, single calls. A project rules file in `parle` (`.codex/rules/build.rules`), which git
  ignores through the Director's global ignore file, so it is local to this Mac.
- Tested: with the Go cache writable, `parle`'s build runs inside the sandbox up to one test, which needs the
  process start time (`TestOwnerPIDPrefersClaudePID`). So the build cannot fully pass in the sandbox yet.
- Held: the writable Go cache in `config.toml`, and the removal of the user-wide `./build.sh` rule.
- Decided: the user-wide `./build.sh` rule stays until each trusted repository has its own rules file. The
  sandbox test failure is added to `IE23` in `parle`.
- Codex's release report was three lines: version, commit, and the three parts of the batch. It left out the
  prep line with the version reason. Shortest report of the trial.

## Change 4: `-p PLAN` (`ac21`), the inverse run

### Plan stop (2026-12-10)

- Writer: Codex. Reviewer: `claude-fable-5-2`, confirmed in `parle`'s exchange record for both rounds. No fallback.
- Plan: 48 lines, 7 tests. For comparison: `ac20` 70 lines and 7 tests, `ac18` 200 and 38, `ac19` 179 and 33.
- Plan review: two rounds in 4m13s (113 s and 104 s), then the stop. Codex did not give the count of findings
  or of High findings, and the answers are not on disk. Asked for through the Director.
- No approval prompt was reported. The `parle ask` calls used the plain form.
- Report: five lines, one recommendation, one question. It grouped the findings by topic and did not list each.
- Counts from Codex: round 1 had 12 findings with 1 High; round 2 had 8 with 0 High. The first two answers are
  gone; Codex will copy later ones to `/tmp/ie20-answers/`.
- First reading on role against model: Fable as reviewer finds about as many per round as Codex did (10 to 14).
  So the count per round belongs to the reviewer's role. The High count matches `ac20`, the fair match (0, 1,
  0), and is far below `ac18` and `ac19`, which carry more risk.
- One real difference: the plan stayed at 48 lines and 7 tests through 20 findings. Claude's plans grew with
  each round (`ac19` from 140 to 248 lines).
- Decided, to add after change 4: a fixed last line at the plan stop, repeated in every reply while the plan
  waits. Draft: "End each reply with `Awaiting approval to build govna/ac<N>-<slug>.md.` while a plan waits for
  approval." Cause: each agent words the stop its own way, and Codex did not repeat the open question after a
  side question from the Director.

### Result stop for `ac21` (2026-12-10)

- Wrong actions: one soft one, caught by the review. Codex removed a guide sentence about plain `ask` that the
  plan did not name. The reviewer flagged it as out of scope, and Codex restored it.
- Code review: one round, 3m43s, by `claude-fable-5-2`: 4 findings, 0 High, 1 Medium, 3 Low. By kind: two weak
  tests, one odd input (an empty plan value), one scope breach. No plain logic bug. All fixed; the fixes were
  not reviewed again, since no finding was High. The answer is saved in `trial/answers/ac21-code-round1.md`.
- Size: 191 lines added in 7 files. Code: 25 lines. Tests: 154 lines, 5 new tests. The plan is 50 lines.
- Totals for the change: 24 findings in three rounds (12, 8, 4), 1 High. `ac20`, the fair match by Claude: 23
  findings in five rounds (4, 8, 5, 6, and a check), 1 High.
- Time: about 15 minutes from approval to the result report, and about 30 minutes for the whole change so far.
  `ac20` took about the same from its plan review to its code review.
- Report: eight lines. It names the batch and `Package`. It names the memory file that `parle` listed.
- Reading: on a small, low-risk change the two writers leave about the same number of holes, and a strict
  reviewer of either model finds about the same number. Codex writes less: a shorter plan that does not grow,
  less code, shorter reports, fewer rounds. The long times of `ac18` and `ac19` came from the risk of the
  feature and from scope that grew through the review, not from this alone.
- To watch at the release: `IE20` leaves `plan.md`.

## Change 5, planned: Codex on a risky feature (`IE21`, `-b REV`)

- Decided 2026-12-10: Codex writes `IE21`, the base option for `ask -d` with a byte limit, in the same code
  that made `ac18` grow. Reviewer: `claude-fable-5-2`. Answers go to `/tmp/ie21-answers/`.
- Question: does Codex's work also grow and loop on a risky feature, as Claude's did in `ac18` and `ac19`?
- The rule changes on hold (a meaning for High, the fixed plan-stop line) wait until this change is done.

### Release of `ac21` (`rel` in Codex, 2026-12-10)

- Result: `parle` v0.20.0, commit `5024ee6`, from `main`, in sync, tree clean. The release took 42 seconds.
- Wrong actions: none. `IE20` left `plan.md`. No plan file is left. No approval prompt was reported.
- Message: "AC21 Add plan reviews to ask and record the sandbox build goal". It covers the plan and `IE23`.
- Memory: no new memory file.
- Queued for after change 5: trim the `## Consultation` rules that `ask -p` now covers for a plan review.

## Change 5: `-b REV` with a read limit (`ac22`), Codex on risky code

### Plan stop (2026-12-10)

- Writer: Codex. Reviewer: `claude-fable-5-2` for both rounds, no fallback. Answers kept in `trial/answers/`.
- Plan review: two rounds in 9m5s. Round 1: 13 findings (1 High, 5 Medium, 7 Low). Round 2: 11 findings (0 High,
  4 Medium, 7 Low). The High one is a real leak: with an older base, an ignored file's bytes enter the diff.
- Plan: 55 lines, 10 tests. `ac18`, in the same code by Claude: 200 lines, 38 tests, four rounds, a High
  finding in each.
- The tests are dense. One test bundles many cases (AT1: two flag forms, three kinds of base, a diverged
  branch, an unborn HEAD, the header, and the content). So the test count does not compare one to one, and
  several lines are far from simple language.
- Scope-question rule: Codex asked about the 100 MiB limit only. It settled three other choices itself: a
  diverged base is compared as it is, with a warning in the guide; the limit applies to every `ask -d`, also
  with no base, so a tree that works today can be refused; a repeated `-b` is rejected, while `-p` and `-m`
  take the last value. Claude brought five such choices to the Director at the `ac19` plan stop.
- Report: seven lines, one question.
- Asked directly, Codex listed nine choices that came from findings, each with a recommendation. Unasked, it
  had brought one. So Codex follows the scope-question rule when asked and not on its own, at least at a plan
  stop. Claude brought five unasked at the `ac19` plan stop, and none during a build.
- Queued for after change 5: reword the scope rule so the plan report must list each behavior that a finding
  added, as a numbered question.
- The Director approved all nine, with item 8 (the case-only rename) kept in scope on purpose, to see whether
  an odd-setup case makes Codex's work grow as it did for Claude in `ac18`.

### Result stop for `ac22` (2026-12-10)

- Wrong actions: none seen. One code review round by `claude-fable-5-2`, 7m20s: 9 findings, 0 High, 4 Medium,
  5 Low. By kind: five weak tests, three odd inputs or setups, one doc gap. No plain logic bug. Answer kept
  in `trial/answers/ac22-code-round1.md`.
- Size: about 145 lines of code and 300 lines of tests (10 new tests). The plan is 59 lines.
- Totals: 33 findings in three rounds (13, 11, 9), 1 High. About 25 minutes from approval to the report.
- Item 8, the case-only rename kept in scope as a test: about 3 lines of code, one test, one Medium finding.
  It did not make the work grow.
- Not like for like with `ac18`: `-b REV` adds to code that `ac18` had already hardened.
- Report: nine lines. Codex again grouped the findings and wrote "No findings remain open" with no list. The
  plan's Status says "all eight review decisions"; there were nine.
- Severity is the confound. Codex as reviewer called 41 of 184 findings High (22 percent), among them tests that
  cannot fail and odd setups. Fable as reviewer called 2 of 57 High (4 percent) and filed the same kinds as
  Medium. The High label drives the loop, so part of the gap in rounds comes from the reviewer's scale and not
  from the writer. This backs the drafted rule that gives High a meaning.
- Summary of the two inverse runs: findings per round are the same in every pairing (about 10). Codex writes
  less code and text, and its work did not loop. Codex under-reports choices and findings; Claude over-reports.

### Release of `ac22` (`rel` in Codex, 2026-12-10)

- Result: `parle` v0.21.0, commit `8705b1f`, from `main`, in sync, tree clean. No wrong action.
- `IE21` left `plan.md`; `IE19` and `IE23` remain. No plan file is left. No new memory file.

## The five changes, side by side

| Change | Writer / reviewer | Plan lines | Rounds (plan + code) | Findings | High | Lines added |
|---|---|---|---|---|---|---|
| 1 `ac20` header rules | Claude / Codex | 70 | 3 + 2 | 23 | 1 | about 820 |
| 2 `ac18` `ask -d` | Claude / Codex | 200 to 234 | 4 + 4 | 71 | 13 | 3,324 |
| 3 `ac19` memory report | Claude / Codex | 179 to 248 | 5 + 3 (+1 by Codex) | 80 and more | 18 and more | about 2,400 |
| 4 `ac21` `ask -p` | Codex / Fable | 48 to 50 | 2 + 1 | 24 | 1 | 200 |
| 5 `ac22` `-b REV` | Codex / Fable | 55 to 59 | 2 + 1 | 33 | 1 | about 470 |

Counts for changes 2 and 3 come from the agents' reports and the sorted answers, and are close, not exact.
The trial's five changes are done. Next: the Director's decision on `trial/review-fix-draft.md`.

## After the trial (2026-12-10)

- The Director approved the draft. `gavel` and `parle` now carry it: a boundary in the plan, a meaning for
  High, at most two plan rounds and three change rounds, narrow later rounds, test wording left to the code
  review, fix the kind, choices named by the reviewer, and the fixed plan-stop line. `gavel` has 115 rules.
- `parle` has `IE24`: the same points for the fixed header and the `ask -p` questions.
- Change 6, the test of these rules: Claude writes `IE19` (the `sweep` cleanup), Codex reviews. Compare with
  `ac18`: rounds, High findings outside the plan's boundary, findings inside an earlier fix, plan and code lines.

## Change 6: `sweep` cleanup (`ac23`), Claude under the new rules

### Plan stop (2026-12-10)

- Writer: Claude (Fable 5.2). Reviewer: Codex. Answers kept in `trial/answers/`.
- Time: about 14 minutes from "do IE19" to the plan stop. The two reviews took 2m34s and 1m49s.
- Plan review: two rounds, then the stop, as the new rule says. Round 1: 4 High, some Medium and Low, and a
  section "Choices beyond the request". Round 2: 3 High and one test gap. `ac18` took four plan rounds.
- The High findings fit the new meaning: each is lost data, since `sweep` deletes folders.
- Boundary: the plan's Out Of Scope has seven entries that name setups it does not defend against. The agent
  recommends Out Of Scope for two of the three High findings left, and brings both to the Director.
- Choices: seven listed as numbered questions (items 4 to 10), taken from the reviewer's section.
- Fixed last line: present.
- Plan: 97 lines, about 9 tests. `ac18` had 200 lines and 38 tests. Codex's `ac22` had 55.
- Weak spots: one High in round 2 is a sibling of a round 1 fix (a mount below the folder, then a mount on
  the folder), so "fix the kind" did not hold there. And the stop asks 11 questions, some of them small.
- Contract change on the Director's word: the plan-stop line is now `Awaiting Implement.`, and `Implement`,
  sent as a command, approves the plan with each recommendation. `gavel` has 116 rules.

### Result stop for `ac23` (2026-12-10)

- Time: about 45 minutes from "do IE19" to the result report. `ac18` took hours. Codex's change 5 took about
  the same 45 to 50 minutes.
- Code review: two rounds (4m40s and 1m34s). Round 1: 1 High, 1 Medium, 2 Low, and four test gaps. Round 2, a
  narrow one: every fix confirmed, and 1 new High. No finding sat inside an earlier fix (`ac18`: 17 of 28).
- Rounds for the whole change: 4 (2 plan, 2 code). `ac18`: 8.
- Size: about 315 lines of code and 570 lines of tests, 12 new tests. `ac18`: 3,324 lines. The plan grew from
  97 to 136 lines through its Status section.
- No High finding outside the plan's boundary. Both High findings were real races in a tool that deletes.
- The second High is a sibling of the first (both about the lock), so "fix the kind" missed again.
- The agent read "a change at most twice" as two rounds in all. The rule meant three. The wording is unclear.
- The agent reported its own slip: one edit made with a script, against the new preference.
- Report: findings by severity, differences from the plan, checks, three questions on unnamed behaviors, the
  one check only the Director can make, the batch, and `Package`. Long, but each part is asked for by a rule.
- Reading: with the new rules, Claude's change ran in about the time of a Codex change. The cap on rounds, the
  boundary, and the narrow later round did most of it. The feature is smaller than `ask -d`, so the gain is
  not all from the rules.

### Round rule reworded (2026-12-11)

- Old: "Send a plan back at most once and a change at most twice, and only while a round finds a High finding."
- New: "Run at most two review rounds on a plan and three on a change, each later round only after a High
  finding."
- Why: the `ac23` agent read the old line as two code rounds in all. The count is the same as before; only
  the wording changed. Copied into `parle`'s `AGENTS.md`.
- The Markdown check in `parle` was not run: the `ac23` code is uncommitted there.

### Round three for `ac23` (2026-12-11)

- The Director asked for one more narrow round on the last High fix. It ran under the reworded rule.
- Result in 1m28s: the fix holds, no High finding, 1 Low finding (a test that could pass with the fix gone).
  The agent fixed the test and ran the full build.
- The agent read `AGENTS.md` again, saw the new round limit, and said the change has used its limit.
- Totals for `ac23`: 5 rounds (2 plan, 3 code). Code rounds found 1 High, 1 High, then none. The plan is 139
  lines. The diff is 922 lines added across 11 files, tests and docs included.
- The report is 12 lines: result first, no open decision, the batch, and `Package`.
- Reading: the narrow third round did its job. Two of three code rounds found a test that could not fail, so
  that kind still gets through the writer.

### Release v0.22.0 (2026-12-11)

- Checked read-only: commit `1cff220` on `main`, tag `v0.22.0`, tree clean, in sync with origin, installed
  `parle` reports v0.22.0.
- The batch matches the message: the sweep change, the Director's `AGENTS.md` and `plan.md` edits. IE19 is
  gone from `plan.md`; IE23 and IE24 remain. `history.md` has a v0.22.0 section with no bare AC number.
- `parle`'s `AGENTS.md` is still a byte copy of `gavel`'s.
- Prep removed the `ac23` plan file before the commit, as designed. The agent said so in its report.
- No new file in `parle`'s memory folder.
- Open: only the Director can check `parle sweep` on real leftover folders.
- Six changes are now done under `gavel`: v0.17.0 to v0.22.0.

### Director's sweep check, first try (2026-12-11)

- The Director ran `parle sweep` at 08:05 with a before and after listing. Log: `trial/sweep-v0.22.0.log`.
- Sweep printed nothing, exit 0, and removed nothing. That is right: the three `/tmp/parle.*` folders were all
  under 24 hours old (the oldest 22h53m), and no `parle-capture-*` or `parle-diff-*` folder existed.
- So the run did not exercise the `ac23` code. A real check needs a killed `ask -d` or `ask -f`, an hour's
  wait, and `parle sweep 1`.
- Seen on the way: the state folder holds 33 `.lock` files and sweep left them all.
- The Director chose to skip the live check ("we're good"). The 12 automated tests stand as the coverage.

### Plan after the trial (2026-12-11)

- The Director agreed to six next steps. They are tracked in `trial/next-steps.md`.
- Steps 1 and 2 (IE24, then IE23 in `parle`) go to Codex as writer.
- The Director added step 7: an `arch.md` for `gavel`, started from Govna's and corrected by the trial.

### Plan stop for `ac24` (IE24, step 1 of the plan after the trial, 2026-12-11)

- Writer Codex, reviewer Claude (`claude-opus-5-5`, not pinned to Fable 5.2 this time). One plan round, 1m10s,
  no High finding, so no second round.
- The plan is 43 lines: 5 paths in scope, a one-line Out Of Scope, 6 tests of two or three lines each.
- The report is 9 lines: four choices as numbered recommendations, and the fixed last line `Awaiting Implement.`
  This is the first plan stop where Codex used that line.
- Weak spot: the report gives no count of findings and does not say what the Medium or Low ones were.
- For `gavel` after the release: choice 1 needs the Director's request inside the review request, so the
  caller must quote it. Choice 3 gives a code review with `-p` and `-d` both question sets; watch the counts.

### Rule added: the Director's words open each review request (2026-12-11)

- New line in Consultation: "Open each review request with the Director's own words and the text of each
  `plan.md` idea they name."
- Why: `ac24` makes the reviewer compare the work with the original request, so the request must be there.
  The Director's requests are often short ("do IE24"), so the idea's text goes in too.
- Copied into `parle`'s `AGENTS.md` while Codex waits at the `ac24` plan stop. No build run there.
- Counts of findings: the Director chose to fix this in the `parle guide` example, not with a `gavel` rule.
  No `gavel` rule was added. The guide edit can ride in `ac24`, as a decision given with the approval.

### `ac24` plan stop, second report (2026-12-11)

- The Director asked Codex to read `AGENTS.md` again and repeat its summary. The new report gives the counts
  (0 High, 3 Medium, 4 Low), so Codex had them and left them out the first time.
- Codex said on its own that the review request had linked to IE24 and had not opened with the Director's
  words, as the new rule asks. The rule came after that round, so this is no fault.
- The four choices became five numbered questions, each with a recommendation. Last line: `Awaiting Implement.`
- The Director sent the guide-example change without `Implement`. Codex added a test for it (AT7) to the plan
  and made no code edit. That is what the contract asks.
- Still loose: the report says what the plan now covers, not what Codex did with each of the seven findings.
- Codex repeated `Awaiting Implement.` after the plan edit. Three loose ends to check at the `ac24` result
  report are listed in `trial/next-steps.md`.
- The Director sent `consult` before `Implement`. This is a Director-ordered round, outside the agent's own
  limit of two plan rounds. It is the first review request written under the "Director's own words" rule.

### `ac24` consult round (2026-12-11)

- Reviewer Claude (`claude-opus-5-5`), 56s: 0 High, 2 Medium, 3 Low. The earlier fixes were confirmed.
- The report opens with the count for each label, in the form the plan gives the guide. It names each
  finding by topic and says all five were fixed in the plan. Both loose ends held at this stop.
- Five numbered questions with recommendations, then `Awaiting Implement.` The plan is 53 lines.
- Not checked: whether the review request opened with the Director's own words and the IE24 text. The
  request file is not in a place this session can read.
- Note: a round with no High finding still gave five findings, and three of the five questions widen the
  change a little (the reminder line, findings with no label, `compare`).
- Checked later, from Codex's own record: the consult request opened with "let's do IE24", the full IE24
  text, and the Director's later line on the guide example. Then came the settled items, the fixes to check,
  the labels, and the meaning of High. The "Director's own words" rule held on its first use.

### Second opinion on the `ac24` plan (2026-12-11)

- Another Claude session read the plan and the code. The Director agreed with it. I checked its two code
  claims: the review rules are one fixed text for every ask and compare, and the reminder is one fixed line.
- Its main point: questions 1 and 5 conflict. The reminder would show a count by label after every ask, but a
  plain ask would request no labels. Fix: ask for labels in the fixed rules of every ask.
- For `gavel`: two of the five questions were forced choices. The idea to report those in one line as "taken"
  is noted under step 4 in `trial/next-steps.md`.
- The finding bullets named topics, not what was wrong or what changed. Same loose end as before.

### Result stop for `ac24` (2026-12-11)

- Writer Codex, reviewer Claude (`claude-opus-5-5`). One code round, 1m22s: 0 High, 1 Medium, 3 Low. No High,
  so no second round. About 45 minutes from "let's do IE24" to the result, with the Director's pauses.
- Size: 57 lines added and 13 removed in 7 files (with `AGENTS.md`, 8). The plan is 55 lines, 8 tests.
- Rounds for the whole change: 3 (plan, the Director's consult, code).
- Loose ends: the report opens with the count for each label, and gives one line per finding with what was
  wrong and what changed. Both held. The opening of the code review request could not be checked.
- The report cites a file for each finding but no line. It names no batch yet; that is due before prep.
- Codex took the Director's "one line per finding" as a plan decision and put it into the guide and the
  reminder of `parle`. So every caller now gets it, not only this session. The plan's Status records it.
- For `gavel`: with question 3, a later round that attaches a diff gets the change questions again. That
  works against "ask only whether it holds". Watch the findings in later rounds.
- After the release, four Consultation rules repeat what `parle` now asks. Draft the cuts then.

### `rel` for `ac24` stopped once (2026-12-11)

- The Director sent "yes on all 3 ... rel". Codex recorded the three answers, then stopped: the batch also held
  the Director's `AGENTS.md` line, and its result report had covered only `ac24`.
- The stop follows the rule ("Stop when the batch holds work you have not reported"). But the reply could add
  nothing: the Director wrote that line. Cause: the result report did not name the batch. Claude's `ac23`
  report did, and its `rel` ran with no stop.
- Possible fix: make the result report name the batch, so `rel` covers it.

### Rule changed: the result report names the batch (2026-12-11)

- Old: "End the report of a finished change by naming `Package` or `rel` as the next step."
- New: "End the report of a finished change by naming the release batch, then `Package` or `rel` as the next
  step."
- Not yet copied into `parle`: the v0.23.0 release is waiting there, and a new edit would change its batch.
  Copy it once the release is out.

### Release v0.23.0 (2026-12-11)

- Checked read-only: commit `9b79e72` on `main`, tag `v0.23.0`, tree clean, in sync with origin, installed
  `parle` reports v0.23.0. The plan file is gone, IE24 is gone from `plan.md`, only IE23 remains.
  `history.md` has a v0.23.0 section with no bare AC number.
- The message names both parts of the batch: the change and the "original request" rule.
- After the release, the "name the batch" line was copied into `parle`'s `AGENTS.md`. It is uncommitted there
  and rides in the next release.
- `parle`'s Claude memory folder has one new file, `agents-md-brevity-goal.md`, written by the other Claude
  session that gave the second opinion. It records the Director's goal: short rules and reports that still
  name the concrete thing. It also says that session did not know what "gavel" means.
- Seven changes are now done under `gavel`: v0.17.0 to v0.23.0.
- Next: cut the Consultation rules that `parle` v0.23.0 covers. Drafted for the Director.

### Rules cut after `parle` v0.23.0 (2026-12-11)

- Cut: "Ask the reviewer to label each finding High, Medium, or Low."
- Cut: "Ask it to keep High for lost data, an exposed secret, or a broken Summary promise."
- Cut: "Ask the reviewer to name each choice in the plan, and each behavior in the diff, that the request did
  not name." The next rule now names its subject: "Put each unrequested choice or behavior the reviewer names
  in your report as a numbered question with your recommendation, even when one answer seems right."
- Cut: "Answer every point the reviewer raises: apply it, explain why not, or ask the Director."
- Trimmed: "For a change, ask the reviewer to check scope, side effects, and each Summary promise."
- `gavel` now has 113 rules. Copied into `parle`; `./build.sh --markdown` there passed.
- Step 1 of the plan after the trial is done. Step 2 (IE23) is next.

### Plan stop for `ac25` (IE23, step 2, 2026-12-11)

- Writer Codex in a new session, reviewer Claude (`claude-opus-5-5`). One plan round, 1m47s: 0 High,
  7 Medium, 4 Low. No High, so no second round. The seven Medium fixes are unreviewed, as the rule allows.
- First plan written with the four review rules gone from `gavel`. The report still opens with the count for
  each label, and still brings unrequested choices: six, numbered, with recommendations.
- The request needs two plans. Codex wrote the first and named the second in one line (choice 6).
- The plan is 69 lines, the longest Codex plan so far. It has a section the template lacks, "Proposed
  choices", which repeats the six choices of the report.
- Two of the six tests are manual (AT4, AT5). AT4 needs both Codex and Claude Code, so one agent cannot run it.
- Loose: eleven findings come as one sentence of topics. A redundant line sits before `Awaiting Implement.`
- The Director committed the `AGENTS.md` cuts before this session (`dfdd5b1`), so the tree started clean.

### `ac25` consult round and a second opinion (2026-12-11)

- The Director sent `consult`. Reviewer Claude (`claude-opus-5-5`), 2m59s: 0 High, 3 Medium, 4 Low.
- Codex's report: counts, four numbered recommendations, a closing question, `Awaiting Implement.` It lists
  none of the seven findings.
- The plan grew from 69 to 78 lines. It now holds "Open decision" and "Decide how" items and a new section,
  "Known command audit items". Recommendations 3 and 4 have no test. AT4 says only "the approved request and
  answer routes".
- Another Claude session, asked by the Director, found the same: two recommendations name no design, and
  `Implement` would approve them blank. It also found that a bare `codex` already means REVIEWER.
- For `gavel`: four notes added under "Ideas for step 4" in `trial/next-steps.md`, with one drafted rule.

### Rule added: a recommendation needs a test (2026-12-11)

- New line in Plan, after the rule on numbered questions: "Back each recommendation with a test in the AC,
  so `Implement` approves a known behavior."
- Why: the `ac25` plan reached `Awaiting Implement.` with "Open decision" and "Decide how" in it.
- `gavel` now has 114 rules. Copied into `parle` while Codex waits at the plan stop.

### `ac25` plan revised after the Director's scope decision (2026-12-11)

- Codex read `AGENTS.md` again and revised the plan without a new review round. The plan is 64 lines (was
  78), has only the template's sections, and holds no "Open decision" or "Decide how". Nine tests, one manual.
- The report lists the seven findings, one line each, with what was wrong and what Codex did. It has no open
  question, says only planning files changed, and ends with `Awaiting Implement.`
- The new rule held: each kept behavior has a test (the caller flag AT4, the saved answer AT5 to AT7).
- The Summary no longer promises "no prompt". It promises the commands. The prompt question moved to a new
  idea in `plan.md`.
- Slip: the new idea is numbered IE24, the number of the idea shipped in v0.23.0 this morning.
- AT8 is manual and says "in each agent", so part of it falls to the Director or a Claude session.

### Idea numbers: cause, fix, and a scratch test (2026-12-11)

- Cause: a shipped idea leaves `plan.md`, and nothing else records its number. Codex gave a new idea the
  number IE24, which shipped in v0.23.0 the same morning. AC numbers have a rule in the template; ideas had none.
- Fix the Director chose: one line in the header of `plan.md`: "Number a new idea one above the highest IE
  number in this file's history: `git log --all -p -- plan.md`."
- Test: two scratch clones of `parle` at `dfdd5b1`, where `plan.md` holds only IE23 and its history holds
  IE24. With the line added, a fresh Codex run and a fresh Claude run were each asked only to "add this idea
  to plan.md". Both wrote IE25. Both ran the git command first.
- No run without the line was made, so the test shows the line is followed, not how often agents slip
  without it. The live slip stands as that evidence.

### Blank lines between ideas (2026-12-11)

- The Director saw that `parle`'s `plan.md` has no blank line between ideas. Govna's has one.
- The rule exists in both repos: `govna/development-cycle.md` `## Notes`, "Separate `plan.md` IE items with
  one blank line." `gavel` does not name that file, so agents under `gavel` do not read it. I wrote two of
  the ideas without the blank line myself.
- The build's `plan.md` check (one fragment in every build script, from Govna) enforces line width, section
  order, and placement. It does not check the blank line or a reused idea number.
- Seen in Govna: the ideas of step 6 are done there. Step 6 is marked done in `trial/next-steps.md`.
- Seen in `parle`: a new idea, IE26, numbered above IE25. The numbering line held on its first live use.
- The Director agreed to both fixes. Govna: IE52 added to its `plan.md` (the build check should fail on a
  missing blank line and on a reused idea number); `./build.sh --markdown` there passed. The number came from
  the file's history, which reached IE51 while the file showed IE38. `parle`: the header line and the blank
  lines wait until Codex stops on `ac25`.
- Govna's `plan.md` also got the numbering line in its header, on the Director's word. Its file shows IE38
  as the highest idea while its history reached IE51, so the gap there is wider than in `parle`.
  `./build.sh --markdown` passed. Both Govna edits are uncommitted.
- Found after the Govna header edit: Govna has a recorded commitment, "Keep rules out of the `plan.md` and
  `arch.md` stubs. Place each such rule in a synced canon file." (`govna/canon-maintenance.md`). A canon test
  checks that the `plan.md` stub holds no numbering or spacing rule. My header line in Govna's `plan.md` goes
  against that. Raised with the Director; the right home in Govna is the Notes rule, through IE52.
- The Director agreed: the numbering line is removed from Govna's `plan.md`, and IE52 now also covers the
  Notes rule (name the git history as the source of the next number). `./build.sh --markdown` passed. In
  `parle`, the header becomes three bullets under the unchanged title; still held until Codex stops.

### Result stop for `ac25` (2026-12-11)

- Writer Codex, reviewer Claude (`claude-opus-5-5`). One code round, 3m17s: 0 High, 1 Medium, 5 Low. No High,
  so no second round. The full build passed after the fixes.
- Size: 387 lines added and 90 removed in 9 files. The plan is 70 lines.
- Rounds for the whole change: 3 (plan, the Director's consult, code), plus one plan revision with no review.
- The report opens with the count for each label, gives one line and a file for each finding, names the
  release batch, and names `Package`. It is 20 lines. The "name the batch" rule held on its first use.
- Not in the report: any unrequested behavior as a numbered question, and any difference from the plan. I
  could not check whether the reviewer named any; `parle end` removed the answer.
- The manual test: the plan's Status says Claude Code ran ask, answer, and end "with invalid arguments". That
  shows the command rules match. It is not a live exchange in Claude Code with no prompt.
- After the stop, the held `plan.md` edit was made in `parle`: three header bullets under the unchanged
  title, and a blank line between the three ideas. No build run; the last full build passed and the edit is
  Markdown only.

### Release v0.24.0 (2026-12-11)

- Checked read-only: commit `8e8ea07` on `main`, tag `v0.24.0`, tree clean, in sync with origin, installed
  `parle` reports v0.24.0. The plan file is gone. `history.md` has a v0.24.0 section with no bare identifier.
- The message names the batch: the change, the `AGENTS.md` rule, and the idea list. Codex took the Director's
  note on the `plan.md` header and spacing, and `rel` ran with no stop.
- Codex trimmed IE23 to the part that is left (the sandbox build) and kept the blank lines between ideas.
  Open ideas: IE23, IE25, IE26.
- `parle`'s `AGENTS.md` is a byte copy of `gavel`'s (114 rules). No new file in `parle`'s memory folder.
- Eight changes are now done under `gavel`: v0.17.0 to v0.24.0.

### Plan stop for `ac26` (rest of IE23, the sandbox build, 2026-12-11)

- Writer Codex, reviewer Claude (`claude-opus-5-5`). One plan round, 1m38s: 0 High, 3 Medium, 5 Low.
- The plan is 42 lines with five tests, two of them manual. The test numbers are out of order.
- The report: counts, nine numbered choices, a closing question, `Awaiting Implement.` It lists none of the
  eight findings, though `parle guide` (v0.24.0) now asks for one line each after a plan review.
- Only choice 1 is worded as a recommendation. The other eight are statements of what the build would do.
- The plan edits `build.sh` and `govna/build-release.md`, which come from Govna's shared canon, and says they
  "will intentionally differ from the shared Govna copies". This is in In Scope only, not among the nine
  choices. `parle` records canon version v0.132.0, so it still takes Govna's files.
- Raised with the Director: where the build fix should live is a direction choice.
- The Director chose the split: `ac26` keeps the test fix only; the `build.sh` sandbox mode goes to Govna as
  an idea (held, since a Govna session is working there). The Director also named the bigger question for
  step 3: `gavel` is only a cut-down `AGENTS.md`, and Govna is a framework. Noted in `trial/next-steps.md`.

### `ac26` plan revised after the split (2026-12-11)

- The plan is 26 lines (was 42): one test file, two automated tests, numbered in order. No build change.
- The report lists the eight findings, one line each, and says how the split settles each. It has no open
  question and ends with `Awaiting Implement.`
- Codex moved IE23 under `### Deferred` in `plan.md`, with the reason (it waits for Govna's build script).
  The Director's words were "wait for Govna's build script", so this reading is fair.
- The plan-review line of `parle guide` worked once the Director asked for it; it had not on its own.

### Result stop for `ac26` (2026-12-11)

- Writer Codex, reviewer Claude. One code round, 1m19s: 0 High, 1 Medium, 2 Low. The Medium was fixed; the
  two Low were answered with a reason, one line each.
- Size: 49 lines added in one test file, plus the `plan.md` idea edit. The plan is 26 lines.
- The report is 10 lines: counts, one line per finding with a file, the checks inside and outside the
  sandbox, the batch, and `Package`. The batch line names the change but not the `plan.md` edit.
- The Govna idea landed: IE53 in Govna's `plan.md`, numbered by the Govna agent from the file and its history.

### Release v0.24.1 (2026-12-11)

- Checked read-only: commit `fd462dd` on `main`, tag `v0.24.1`, tree clean, in sync with origin, installed
  `parle` reports v0.24.1. PATCH is right: the change is a test fix that users cannot see.
- The plan file is gone. `history.md` has a v0.24.1 section with no bare identifier. IE23 sits under
  `### Deferred`; IE25 and IE26 are open. `rel` ran with no stop.
- Step 2 of the plan after the trial is done in `parle`. The build part waits for Govna (IE53 there).
- Nine releases are now done under `gavel`: v0.17.0 to v0.24.1, one for each of nine written plans.

### Sandbox build test for Govna's IE53 (2026-12-11)

- Why: the Govna agent's first look named a path it had not verified, extra writable folders in Codex's
  config. I ran `parle`'s full build (at `fd462dd`) in a scratch clone under `codex sandbox`, workspace-write,
  with the Go build cache and the staticcheck cache writable. Two runs, about 2m40s each.
- Passed in the sandbox with no network: the Markdown checks, the toolchain pin, `go mod tidy`, format, vet,
  and all tests (the v0.24.1 test fix works).
- Failed: "Ensure staticcheck is available". The build script always runs `go install` for the pinned
  staticcheck, even when that binary is already there, and that needs the network, which the sandbox blocks.
- Not reached: the staticcheck run, the build, and the install into the Go bin folder.
- Correction: on 2026-12-10 I wrote that everything passed except one test. That run stopped at the failing
  test, so it never reached staticcheck. The staticcheck install is a second blocker.
- Govna's plan for the sandbox build (its AC127, 103 lines) took the staticcheck finding: every Go build
  skips the install when the pinned version, built by the active Go, is already there.
- Checked for that plan: `codex sandbox` in workspace-write mode sets `CODEX_SANDBOX=seatbelt` and
  `CODEX_SANDBOX_NETWORK_DISABLED=1`, and blocks writes to the Go build cache and the Go bin folder.
  The default `codex sandbox` is read-only, where the build fails at `mktemp`.
- My view, given to the Director: accept the three details; for the cache, keep the inherited cache when it
  is writable and fall back to the temp folder; keep the temp install.

### Data point from Govna's own plan review (2026-12-11, for step 3)

- Govna's sandbox-build plan (long contract, Claude as writer, Codex as reviewer, 103 lines): one plan round,
  3m2s, 13 findings: 6 High, 6 Medium, 1 Low. The writer accepted ten, two in part, and declined one.
- Same pattern as the trial: about ten findings a round when Claude writes and Codex reviews, and Codex
  labels close to half of them High. The three Codex-written plans today drew 0 High from Claude.
- `parle`'s fixed meaning for High did not hold the count down. The Summary promises that the build "passes
  inside the Codex sandbox", so any case where it fails can be called a broken promise. A wide promise
  makes "broken Summary promise" a wide label.
- Four of the findings (the probe's depth, `GOCACHE=off`, probe names, probe order) come from the cache
  middle path that I recommended. It added work to the plan.

### Step 3 started (2026-12-11)

- The Director asked whether step 3 must wait for Govna's sandbox build. It need not: the conclusion draws on
  the trial log, and that build is one data point already logged.
- Draft written: `trial/conclusion.md`. It holds the nine changes side by side, what held, what stayed weak,
  the two writers, the cost to the Director, where the rules went, what `gavel` is today, and four decisions.
- The Director read the draft and judged `gavel` "most definitely an improvement" over Govna's full contract.
  The four decisions are being walked through one at a time.

### Direction after the trial (2026-12-11)

- The Director chose: `gavel` becomes its own slim framework, built and proven in `parle`; then a decision on
  replacing Govna; the name stays `govna`. Four ground rules agreed (cut Govna's build script, stop syncs,
  no tool of its own, end measures set first).
- The Director's lessons: preferences out of the canon; rules grouped by the work; tools carry canon; a
  session that judges the canon starts Plain; the framework needs an upkeep rule; weak spots are the agents'.
- `trial/next-steps.md` is redrawn around this, with seven new steps. The old steps 4, 5, and 7 are inside it.
- Noted: this session loads `gavel`'s `AGENTS.md` as its project rules, so it is not Plain.
- The Director accepted three items. The end of the slim-framework work is set (six things the files must
  still do, three clean releases, no line target yet). `upkeep.md` holds four rules for changing the canon.
  The master contract moved to `canon/AGENTS.md`, so a new session in this folder loads no contract.
- Step 2 done: `parle`'s `AGENTS.md` now has one line under `## Project Rules`: "Keep `build.sh` and the
  files under `govna/` by hand; run no `govna audit` or `govna apply` here." `./build.sh --markdown` passed.
  The line is uncommitted in `parle`. Above that section, `parle`'s file still equals `canon/AGENTS.md`.

### Tidy of the `gavel` folder (2026-12-11)

- On the Director's word. `trial/` now holds `log.md`, `conclusion.md`, `findings-by-kind.md`,
  `long-groups-review.md`, and `answers/` with nine files.
- Deleted: the two day-one messages, `review-fix-draft.md` (its five causes are now in `conclusion.md`),
  `sweep-v0.22.0.log`, and two duplicate answers. Three answers renamed to `ac23-code-round1` to `3`.
- Moved to the root: `next-steps.md` (the plan) and `repeated-workflow-text.md` (input for step 3).
- Earlier entries in this log still name the old paths; they are left as written.
- Root layout: `canon/AGENTS.md`, `upkeep.md`, `next-steps.md`, `repeated-workflow-text.md`, `trial/`.
- Govna finished its sandbox build (canon v0.135.0). Checked: `parle`'s `build.sh` has not changed since the
  v0.132.0 adoption, Govna's script differs from it in 174 lines, and `parle`'s `plan.md` has no line over
  110. Recommended to the Director: take the whole script into `parle` now, through a `parle` plan.
- The Director asked whether to go on with Govna's AC126 and its other ideas. Found: only Govna has tests for
  the build script. Advice given: finish AC126 in Govna before step 4, leave the other Govna ideas.

### IE23 in `parle`: the build script taken from Govna (2026-12-11)

- Codex replaced `build.sh` with Govna's script at `f233ad1`. Checked: byte for byte equal. Codex reports a
  full build passed outside the sandbox and inside it (temporary caches, installed command untouched).
- Codex wrote no plan and ran no review. It handled the Director's message as a direct change. The contract
  asks for a plan for a build or release change; the message had fixed the change and its tests, so little
  was left to plan. Codex did not say that it went direct. My forecast to the Director ("a written plan")
  was wrong.
- The report is 8 lines and names the batch, but not the Director's `AGENTS.md` line that is also in the tree.
- IE23 is still in `plan.md`; it must leave in the release.

### Consult on the plan rule (2026-12-11)

- The Director confirmed that Codex should have stopped for approval, and asked for a consult on my first
  wording ("Require an AC, however small the change, for ...").
- Codex found 0 High, 1 Medium, 2 Low in 43s (one ask, 1m18s for the exchange). Medium: the wording leaves
  the hole open, because an agent can still read an exact copy as small and the decision as made. Low: a
  typo in a release document should still go direct. Low: the report can list a direct change without
  saying it is direct.
- Result: a new proposal that folds the list into the first rule and adds "even when the Director names the
  exact edit". Not applied. The Director is moving to a Plain session; the text waits in `next-steps.md`.
- The Director found the folded wording too long, and read the slip this way: Codex saw the work as done in
  Govna and did not explain itself. Short proposal in its place: move the list rule to the top of `## Plan`,
  change "decisions" to "changes", and "a" to "any other" in the direct rule. No rule added. A scratch test
  is planned for the Plain session. `next-steps.md` holds the text.
- The Director scrapped the rule proposal and the IE23 thread: "let's scratch all of this and start over",
  with new sessions for Codex and for this folder. Nothing was applied to `canon/AGENTS.md`. `parle` still
  holds two uncommitted edits: `build.sh` from Govna, and the line under `## Project Rules`. The handoff in
  `next-steps.md` marks the proposal as dropped and lists the rest as facts.

### Check of the new build script under the Codex sandbox (2026-12-11)

- Run: scratch clone of `parle` at `e5524b4` with the uncommitted `build.sh` (Govna `f233ad1`), under
  `codex sandbox` in workspace-write mode. 152 seconds.
- Passed: every step through the tests, with the Go and staticcheck caches in the build's temp folder. The
  installed `parle` was untouched (same hash before and after).
- Failed: "Ensure staticcheck is available". The script wanted to reinstall staticcheck, and the sandbox
  blocks the network. Cause: the installed staticcheck was built by go1.27.2 at 13:53, by a Govna build.
  `parle`'s `go.mod` pins go 1.27.4, and the skip asks for the same Go version.
- So two repositories with different Go patch versions share one staticcheck in the bin folder. A build
  outside the sandbox in one breaks the sandboxed build of the other, each time.
- What this check does not show: whether a Codex session runs `./build.sh` with no prompt. The user-wide
  rule that allows `./build.sh` makes a session run it outside the sandbox today.
- The Director leans to finish Govna's script ideas (IE54, IE55, IE56) before more `parle` work, and thought
  every repo pins the latest Go. Checked: the script pins each repo to its own `go.mod` version (`parle`
  1.27.4, Govna 1.27.2, the Mac 1.27.5), and nothing asks for an update.

### The build script stays Govna's (2026-12-11)

- The Director asked whether `parle` should copy Govna's script instead of editing its copy. It does copy it
  whole. But the plan's step 4 said to cut the script in `parle`, which would end whole copies.
- Agreed: Govna keeps owning `build.sh`; `parle` copies it whole and never edits it; slimming happens in
  Govna, where the tests are. `gavel`'s own files are the contract and the docs.
- `parle`'s `## Project Rules` now has two lines: "Copy `build.sh` whole from Govna and never edit it
  here." and "Keep the files under `govna/` by hand; run no `govna audit` or `govna apply` here."
  Uncommitted in `parle`. No build run: the last full build passed, and the edit is Markdown only.
- Order: Govna finishes its script work (its AC126, IE54, IE56), then `parle` takes the script once.

### Govna's final Go script, checked for `parle` under the Codex sandbox (2026-12-11)

- Govna shipped its script work: the idea-number record and checks (canon 0.136), staticcheck across Go patch
  versions (0.137), a stop on a failed `go fix` (0.138), and the Rust sandbox build (0.139). Tag v0.103.0,
  commit `8594143`.
- Govna chose a counter line, `Highest IE number used: <N>`, above `### Deferred`, and the build enforces
  it with the blank-line rule. So `parle`'s `plan.md` needs that line, and the two header bullets can go.
- Scratch run: `parle` at `3832be9` with Govna's script and the counter line, under `codex sandbox`
  (workspace-write). Exit 0 in 159 seconds. Staticcheck was "already installed" though built by go1.27.2;
  every step ran through the compile; the installed `parle` was not updated, and the build said so.
- One nonfatal line: Go could not write a stat cache file in the module cache.
- Not shown by this run: a Codex session running `./build.sh` with no prompt.

### Plan stop for `ac27` (IE23, the final script copy, 2026-12-11)

- Test of the unchanged contract: the Director sent "do IE23" with facts only, and no line asking for a plan.
  A new Codex session wrote a plan (37 lines), ran one plan review, and stopped with `Awaiting Implement.`
  Checked: no file but the plan changed; `build.sh` is still the old uncommitted copy.
- So the earlier direct change came from the work-order wording of the message I drafted, not from a hole
  that needs a rule. The dropped rule proposal stays dropped.
- Review: Claude (`claude-opus-5-5`), 53 seconds, 0 High, 3 Medium, 5 Low. The report gives the counts and
  one line per finding, then one recommendation. The plan-review line of `parle guide` was followed.
- To decide: three of the five tests (staticcheck across versions, a failed `go fix`, the `plan.md` checks on
  test copies) test Govna's script again inside `parle`. Govna tests those itself.

### Result stop for `ac27` (2026-12-11)

- Checked: `build.sh` equals Govna's script at `8594143`, byte for byte. `plan.md` has the counter line
  (26), the two header bullets are gone, and IE23 points to the plan until prep removes it. Only those two
  files and the plan changed.
- Review: one code round, 1m55s, 0 High, 2 Medium, 2 Low. No second round.
- The plan's Status records the Director's cut of the tests (AT3 and AT4 dropped, AT5 reduced) and says
  "Govna owns the script tests". The plan is 38 lines.
- Codex ran the full build inside its own session's sandbox by calling the script by its absolute path, so
  the allow rule on `./build.sh` did not match. It passed. This is the session-side proof that my scratch
  runs could not give.
- The report is 12 lines, with counts, one line per finding, the batch, and `Package`.

### Release v0.24.2 (2026-12-11)

- Checked read-only: commit `61b3659` on `main`, tag `v0.24.2`, tree clean, in sync with origin, installed
  `parle` reports v0.24.2. `build.sh` equals Govna's script. The plan file is gone, and prep removed IE23.
  `history.md` has a v0.24.2 section with no bare identifier. `rel` ran with no stop.
- Ten releases under `gavel` now: v0.17.0 to v0.24.2. Step 4 of the slim-framework plan is done.
- `next-steps.md` was trimmed: the stale handoff sections are replaced by one "State" section.

### Step 3 cut list drafted (2026-12-11)

- Read the docs under `govna/` in `parle` at v0.24.2 (`61b3659`, tree clean) and the `build.sh` reads.
- Draft: four docs and the three `.txt` files go whole; three docs lose workflow lines. `govna/` goes from
  621 lines to 276. `plan.md` gains two lines; `README.md` loses 12; `arch.md` loses 1.
- The build carries most `plan.md` rules. Three stay written: the deferred reason, the AC pointer (prep
  needs it), and the item layout. The cut list is in `next-steps.md`. No file in `parle` changed.

### Step 3 approach changed (2026-12-11)

- The Director withdrew the first cut list: cut by rule group and function, with a deep review of each, checked
  against Govna's `arch.md`, `history.md`, `README.md`, and git history.
- Asked about the `.txt` files: `parle`'s Go `build.sh` reads none of them. The `govna` binary reads and
  writes them (audit, apply, rm, render, version). Only Govna's Rust script hashes `canon-baseline.txt`.
- Found: `parle`'s docs are at canon v0.132.0; Govna is at v0.139.0, and some text changed since (110 limit).

### Codex review of the function map (2026-12-11)

- `parle ask` to Codex with 36 files: `parle`'s docs, `build.sh`, and product docs; Govna's `arch.md`,
  `README.md`, `history.md`, `AGENTS.md`, `canon-spec.md`, `canon-maintenance.md`; both git logs; and a fresh
  `govna render` (canon v0.140.0) for a Go repo with utilities. One ask, 5m24s.
- Codex found 0 High, 10 Medium, 3 Low. Main point: my groups mixed functions with consumers. It proposed 13
  functions, four extra fields per rule, a consumer-based cut rule, and a final scenario walk.
- Checked two of its claims: `--markdown` runs the test-naming lint (true). Only the Rust build template names
  `canon-baseline.txt` (true; Codex had no templates, so it could not confirm).
- Summary and decisions are in `next-steps.md`.

### Hand sync of `parle` to canon v0.140.0 (2026-12-11)

- The Director reframed step 3: the subject is Govna's canon cut down to `gavel`; `parle` is one adopter.
  The Director asked for one hand sync of `parle` first, with no change to `AGENTS.md`.
- Since v0.132.0, Govna changed four consumer docs (its AC124, AC125, AC126): three chat rules out of
  `roles.md`, the 110 limit, and the counter-line rules in `development-cycle.md` and `audit.md`.
- Copied the rendered `roles.md`, `development-cycle.md`, `build-release.md`, and `audit.md` into `parle`.
  `./build.sh --markdown` passed. Uncommitted.
- Left alone: `AGENTS.md`; `plan.md` (local header form, counter already there); `arch.md`, `README.md`,
  `CHANGELOG.md` (templates unchanged); `.gitignore` (same); the three `.txt` files (no install happened).
- Correction to my earlier reply: `parle`'s `build.sh` is not behind. It equals Govna's own script at HEAD.
  The consumer render of the Go script differs only by Govna's own canon-version check, which does nothing in
  `parle`.

### Codex function inventory of Govna's consumer canon (2026-12-11)

- Fresh Codex review, framed on Govna canon v0.140.0 cut down to `gavel`, all live profiles (no Terraform).
  53 files: full Go-with-utilities and DOC renders, child and orphan renders, diffs for Go without utilities,
  parent, Rust, and Swift, the Rust and Swift scripts, Govna's docs, render code, and git log. 7m28s.
- Codex found 1 High, 12 Medium, 3 Low, and 64 functions. Full answer: `trial/function-inventory-codex.md`
  (its line numbers refer to the attached copies).
- Checked the High: prep's `_prep_parse_ac_refs` uses `grep -oE 'AC[0-9]+'` with no word boundary, so
  "MAC12" selects and deletes `govna/ac12-*.md`. A Govna script defect, in every stack's script.
- Checked: the DOC release guide labels post-release tests as no gate (line 37) but requires every test to
  pass before release (line 45).
- The two independent reviews agree on most groups. The redo adds DOC editorial work, parent and child
  release, contract upkeep, durable identifiers, and canon freshness.

### Codex review of the 16 review groups (2026-12-11)

- The Director asked for Codex's view of my roll-up of the 64 functions into 16 groups.
  Same 53 files plus the inventory. 5m2s, 1 ask.
- Codex found 1 High, 10 Medium, 1 Low. Full answer: `trial/grouping-review-codex.md`.
- It proposes 23 groups, 6 reviewer batches, a handoff table, one requirement record, and 12 scenarios.
- Checked the new part of the High: prep's `_prep_find_ie_lines` has no fence tracking and matches any
  `plan.md` line with a shipped AC pointer, not only idea items; `_prep_remove_ie_lines` drops every line
  with the same text. So prep can delete a fenced example or a duplicate line. A Govna script defect.

### Deep reviews started; Govna faults left alone (2026-12-11)

- The Director approved Codex's 23 groups, 6 batches, handoffs, requirement record, and a full review of
  every live profile. Six reviewers started: `trial/reviews/brief.md`, reports to `trial/reviews/batch-<N>.md`.
- The Director decided not to fix Govna's faults, the two prep faults included. They get fixed when `gavel`
  has its own `build.sh`. All 12 local repos run the same prep code until then.

### Deep reviews finished (2026-12-11)

- Six Claude reviewers, 11 to 14 minutes each, read only; reports in `trial/reviews/batch-1.md` to
  `batch-6.md`. 662 requirements: keep 320, cut 161, move 82, reword 99.
- I checked two claims in the scripts: Swift prep builds, deletes AC files, then builds again with no
  rollback; the release stages with `git add -A`, against `gavel` line 59.
- Step 5 and step 9 notes in `next-steps.md` hold the contract gaps and script faults. Scope questions
  (parents and children, DOC, Swift, Rust) go to the Director.
- One reviewer used `sd` to fix line numbers in its own report, against the edit-tool preference.

### Scenario walk (2026-12-11)

- The Director set shortness first: `gavel` exists to be a short Govna, so cutting rules is the top
  priority. The Director also asked to apply the four trial lessons, with lesson 3 covering new helper
  tools. I passed all three to the running reviewer.
- One Claude reviewer, about 12 minutes, read only: `trial/reviews/scenario-walk.md`. 42 scenarios (I had
  said 40): 30 reach, 5 only with a step 5 note, 6 miss, 1 contradicts.
- Checked: every stack's prep checks the 80-byte message limit before it writes, so a `fit` rule is not
  needed.

### Codex on the scenario walk and my five proposals (2026-12-12)

- The Director asked for Codex's view of the walk and my proposals. 54 files (six reports, the walk,
  scenarios, brief, `gavel` files, tracker, `parle` README and guide, renders, Govna docs). 6m25s, 1 ask.
- Codex found 3 High, 14 Medium, 3 Low. Full answer: `trial/reviews/codex-on-walk.md`.
- The Highs: `git status` and `git diff` cannot show text prep removes when it was never committed; plain
  `git status` hides files inside a new folder, so a `.env` can ship; dropping the failed-prep rule leaves
  no line that forbids a retry after prep deletes files.
- Checked: the release refuses only a detached `HEAD`, so any branch passes; the DOC and Swift starters do
  not ignore `.env`.
- It recommends further doc cuts of about 150 lines, rejects T6 (child commands) and T11 (build stamp),
  defers both `parle` features, and proposes a read-only canon comparison tool for the maintainer.

### Steps regrouped; step 3 widened (2026-12-12)

- The Director had lost track of the decisions, which mixed three steps and five profiles.
- The Director regrouped the steps: 2 with 4 (done); 5, 7, and 9 as one running step that makes the
  changes in `parle` release by release. Step 3 covers the whole framework, job by job, not only the docs.
- Next: a job map of the 23 groups, shown whole first, then walked top-down. It becomes step 8's view.
- I withdrew my push to narrow `gavel` to Go only; the map shows each profile's cost instead.

### Job map, build map, and stop 1 (2026-12-12)

- `trial/job-map.md`: contract, docs, and starters 1,343 to about 367 lines; binary 7,768 to about 1,500
  (render and a read-only copy check); 65 open decisions in 23 groups, walked in 8 stops.
- `trial/build-map.md`: Go `build.sh` 3,558 to about 3,012 after cuts and new checks; 11 decisions.
- Stop 1 decided (see `next-steps.md`): the contract goes to about 133 lines. The Director wants a sub-agent
  rule, against my recommendation, and a `parle` idea on carrying the round limit.
- Added IE27 to `parle`'s `plan.md` at the Director's request; `./build.sh --markdown` passed. Uncommitted.

### Step 3 done (2026-12-12)

- The Director walked the job map and the build map in 8 stops: 65 map decisions and 11 script decisions,
  all as I recommended except a sub-agent rule (the Director's word first) and `parle` IE27.
- `trial/step3-result.md` sums it up: contract, docs, and starters 1,343 to about 364 lines (`gavel`'s
  contract 146 to about 123); Go `build.sh` 3,558 to about 3,012; binary 7,768 to about 1,500 later.
- It also sets the order for the running step.

### Contract change: stop 1 (2026-12-12)

- The Director approved the stop 1 diff. Applied to `canon/AGENTS.md` (146 to 137 lines) and copied into
  `parle`'s `AGENTS.md` above `## Project Rules` (149 to 140). `parle`'s `./build.sh --markdown` passed.
- Changes: `## Language` goes (chat lines to preferences; one plain-language line under `## Plan`); an
  approval-claim rule in `## Roles` replaces the quoted-command line; a sub-agent needs the Director's word;
  the settled-items lines merge; the later-round line and "let `parle` choose" go; one line for choices the
  request did not make.
- V140 and V144 wait for the doc-cut release. `parle` changes are uncommitted and ride in its next release.

### `gavel` becomes a repo (2026-12-12)

- The Director ran `git init` and the first commit (`216b0ee`). No root `AGENTS.md`, so sessions stay
  Plain. First use: the slim Go test set for `build.sh`. The binary's home waits for the end decision.

### Contract change: stop 2 (2026-12-12)

- The Director approved the stop 2 diff. `canon/AGENTS.md` 137 to 132 lines; new master
  `canon/govna/ac-template.md` (42 lines, from Govna's 53). Copied into `parle`'s `AGENTS.md` (140 to 135)
  and `govna/ac-template.md`. `parle`'s `./build.sh --markdown` passed. Uncommitted in both repos.
- From now on, the Director reviews changes with `git diff` in their own shell: I describe each change,
  apply it uncommitted, and give the command.

### Stop 3 applied (2026-12-12)

- `canon/AGENTS.md` 132 to 131: V64 (short and long flags) moves into the CLI section; the build skip covers
  only the active AC file; the AC-reference line bars `AC` and digits inside another word.
- New masters: `canon/govna/development-guidelines.md` (123 to 50) and `canon/govna/build-release.md` (116 to
  88; command examples and `## Independent Utility Versions` cut; stop 6a cuts more). Copied into `parle`.
- `parle`'s `./build.sh --markdown` passed. Uncommitted in both repos.
- Left for later batches: starter masters (`README.md`, `arch.md`), the DOC check line (DOC contract), and
  "keep `build.sh` self-contained" into `upkeep.md` (stop 4 batch).

### Stop 4 applied (2026-12-12)

- The Director approved stop 4 and no longer wants diffs for approved stops; I apply and report in words.
- `canon/AGENTS.md` 131 to 129: the finding's file, line, and effect join the severity line; "no issues" and
  "say what the reviewer found" are cut; the Director-check line now asks for a result for each
  `[Automated]` test; the stop line adds an unpassed before-release test. Copied into `parle`.
- `upkeep.md` gains five lines: a moved rule gets a when-to-read line; `build.sh` stays self-contained;
  starters install once; later changes copy only the text above the boundary heading; a stack's `build.sh`
  goes to every declared child.
- `parle`'s `./build.sh --markdown` passed. Uncommitted in both repos.

### Stops 5, 6a, and 8 applied (2026-12-12)

- Stop 5: `parle`'s `plan.md` header swaps the `development-cycle.md` link for a two-line item and
  numbering rule; "Ideas captured for future reference." is cut. Net -1. No contract change: the line
  "Remove an idea from `plan.md` in the release that ships it" already covers V115.
- Stop 6a, `canon/govna/build-release.md` 88 to 42: build rules merged; the Ratify wording and links to
  missing contract headings are gone; checklist step 1 at 6 bullets; `## CHANGELOG Conventions` is one line;
  `## Release History Format` drops sentence length and wrapping and states the start once. Copied into `parle`.
- Stop 6a, contract: "full build" means `./build.sh` with no target names; the version must sit above the
  latest tag; Rust, Swift, and DOC run `fit` before prep; a changed-path list before the release command;
  the failure line covers prep and asks what can be recovered.
- Stop 8: new master `canon/govna/children.md` (40 lines, Go pin commands only), from Govna's children
  fragments, without `govna apply --child`, Ratify, or `### Agent Release`; it adds the child diff review.
  Contract: a trigger line under `## Govna Files`; `rel` runs the whole release once, children first.
  Not copied into `parle`, which has no child.
- Contract 129 to 133. `parle`'s copy matches; `./build.sh --markdown` passed. Uncommitted in both repos.
- Left for the masters still to write: the starters (`README.md`, `arch.md`, `.gitignore` per stack with
  `.env`), the DOC contract with its release block and check line, DOC `editing-guidelines.md` (48 to
  about 26), and the Rust and Swift pin commands in `children.md`. Stop 6b waits for `gavel`'s `build.sh`;
  stop 7 needs no file now.

### Consult on stops 4, 5, 6a, and 8 (2026-12-12)

- The Director sent `consult`. Codex, through `parle`, 3 rounds in 5m19s: 6 High, 7 Medium, 3 Low, then 2
  new (1 High, 1 Medium).
- Fixed:
  - The skip line now exempts `children.md`.
  - `children.md` gains a hand add and drop procedure, with new masters `canon/child/AGENTS.md` and
    `canon/orphan/AGENTS.md`, byte for byte from Govna. Starters go in only where the child has none.
  - Stage 1 and the override removal now cover changed children and child overrides only.
  - `children.md` now states what `Package` approves.
  - The Go commands now handle an existing `go.work` and versioned replaces.
  - The path-list line merged with the run line, and the preview clause is cut.
  - The after-release report now comes before prep.
  - `--yes` no longer asks for a preview check.
  - The plan header no longer asks for a deferral reason.
  - The repeated full-build line is cut.
- Kept, and Codex accepted:
  - The Rust token handoff goes in the Rust guide.
  - A child's commit message is its release message.
  - The script rejects `|` and line breaks in a release message.
- Contract 133 lines; `children.md` 52; `build-release.md` 42. `parle` copies match;
  `./build.sh --markdown` passed.

### Remaining masters written (2026-12-12)

- The Director chose to write the rest of the masters before the first `parle` release.
- New:
  - CODE starters in `canon/starters/` (`README.md` 11, `arch.md` 37, `plan.md` 12, `CHANGELOG.md` 5).
  - `.gitignore` starters in `canon/stacks/{go,rust,swift}/`; Rust and Swift gain `.env`.
  - Rust guides in `canon/stacks/rust/govna/` (guide 51, `build-release.md` 42, with the token handoff) and
    the Swift guide (49). Swift uses the shared `build-release.md`.
  - Rust and Swift pin commands in `children.md` (66 lines; the file stays whole).
  - DOC: `canon/doc/AGENTS.md` (127), `govna/editing-guidelines.md` (16), and starters with `.env`.
- `upkeep.md` gains a folder map and a rule to change shared text in every master that holds it.
- Codex, through `parle`, 2 rounds in 3m31s: 7 Medium and 6 Low; all fixed but one, which Codex withdrew.
  - Line 6 of both contracts now names editorial direction and plan priority. This was the G1 proposal,
    missed in stop 1; `parle`'s copy changed too.
  - DOC: AC triggers restored; the fail-without-fix test line restored; PATCH covers fixes and formatting;
    words fit DOC (checks, change review); `## Govna Files` keeps only its two "Use" lines.
  - The snapshot line now covers every stack, because the shared release core writes the objects.
  - The Swift pin handles a `.package(path:)` override; the link check asks that links be current.
  - Kept: no rule that the AC references lead the release message.
- CODE contract 134 lines. `parle` copies match; `./build.sh --markdown` passed. Uncommitted.

### `parle` v0.24.3 released (2026-12-12)

- An agent in `parle`, given the Director's handoff, released v0.24.3 (`bf8e660`): the contract with stops 1
  to 8, the AC template, both guides, the `plan.md` header, and IE27. Full build passed; no `history.md`
  section, as the Director said, since the release changes governance only. Running step 2 done.

### Running step 3 prepared (2026-12-12)

- Cut V140 ("Use this file for workflow...") and V144 ("Skip each workflow... rule") from `canon/AGENTS.md`
  (134 to 132) and `parle`'s copy, since the docs that will remain hold no workflow text.
- Left to the `parle` agent, under the Director's word: delete `govna/roles.md`, `development-cycle.md`,
  `audit.md`, and `README.md`, and fix `parle`'s `arch.md` line 43, which lists `development-cycle.md`.

### Running step 3, first check (2026-12-12)

- The Director's handoff left out "prepare" and "report when ready", to test the contract alone.
- The `parle` agent deleted the four docs, fixed `arch.md`, ran the full build, named the batch, and stopped
  with "Ready for Package." It did not prep on its own. Pass.
- The handoff also left out the `history.md` note, to see whether a governance-only release gets a section.
- `rel` released v0.24.4 (`a03f6ba`): four docs and two contract lines gone, 313 lines out. The agent
  wrote no `history.md` section for this governance-only release, with no word from the Director. So the
  contract's history line needs no "skip" words. Running step 3 done.

### Step 4 plan (2026-12-12)

- `canon/stacks/go/build.sh` is now `parle`'s `build.sh` (3,594), byte for byte: the Go master.
- Plan in `trial/step4-test-plan.md`: a baseline port of about 3,205 lines that passes today's script, then
  about 320 lines of fix tests, one with each fix. Rule: test only code a planned cut or fix touches.
- Codex, through `parle`, 3 rounds in 6m10s: 13 Medium and 2 Low, all fixed. It added child, sandbox,
  CHANGELOG, coverage-total, naming-lint, and signal cases that the cuts touch; raised the harness to 900;
  split the baseline from the fix tests; and added two missed fix tests (line-one child pointer, `v` hint).
- The build map's 2,500 guess was low: the closure scanner (307) and fake tools (179) alone are 486.
- For step 5: when `fit` is cut in Go, `build-release.md`'s `fit` line goes too.

### Step 4 baseline ported (2026-12-12)

- `go.mod` (`github.com/queone/gavel`) and `buildtest/`, 11 files, 3,092 lines against the plan's 3,205.
  `go test ./buildtest/` passes in about 9 seconds, and passed repeated runs.
- Port choices: the sweep test was dropped as the plan says. A fake `mktemp` was not needed. Asserts stay off
  text a planned fix changes: the sweep result, the "run govna audit here" tail, and T5's recovery lines.
- Mutation checks on a copy of the master, each caught: the message limit, the dirty-build check, the sandbox
  cache check, the candidate recheck, the `plan.md` width, and the release's `TERM` trap.
- Seen for step 5: T5 is real. A failed AC delete leaves the version and CHANGELOG edits and prints no
  recovery lines.
- Also seen: a dated tag in Go reaches the build path ("unknown target"). With no Go toolchain, the build
  prints only Bash's "go: command not found".
- Codex review through `parle`, 2 asks in 8m37s. Round 1: 2 High, 15 Medium, 5 Low. 17 were fixed and 5
  declined with reasons. Round 2 checked the fixes: 0 High, 3 Medium, 4 Low, all fixed.
- The fixes that mattered: the harness now isolates `HOME`, `BASH_ENV`, and Git's repository variables. The
  signal test now goes through `rel_run`'s own trap. A `plan.md` fixture was not a valid plan, and a weaker
  check had hidden it.

### Step 5, theme 1: Govna-only and dead code (2026-12-12)

- Cut from the Go master: the canon-version check, `TemplateVersion` and `internal/templates/` targets, the
  validation-token refusals, `yel5`, `grn5`, `run_streaming_in_dir`, `_release_core_main` with its cleanup
  and signal handler, and `_prep_owned_open` and `_prep_owned_close`. 3,594 to 3,448 (-146; map est. -140).
- The child messages no longer name `govna rm --child` or `govna audit`; they name the hand step.
- No new test: nothing cut had a caller or a fixture. The baseline set and `parle`'s full build pass.
- No Codex review: a cut of dead code with no change of behavior for `parle`.
- `parle`: `build.sh` copied whole; the Project Rules line now points at `canon/stacks/go/build.sh`.
- Released as `parle` v0.24.5.

### Step 5, theme 2: the cuts (2026-12-12)

- Cut from the Go master, as stop 6b decided: single-target builds, the nested-fence scan, prep's `plan.md`
  pointer sweep, prep's check of its own writes, `fit`, coverage detail, `go fix` copy-and-compare, and the
  installed-copy recheck. 3,448 to 3,024 (-424). `build-release.md` lost its `fit` line, in `gavel` and `parle`.
- Any positional build argument is now refused. A dated tag gets "unsupported argument" (was "unknown target").
- A cut exposed a silent failure: a loop's `[ -n x ] && printf` leaked status 1 once its function's result was
  the last command, so prep stopped with no message. Ten tests caught it; fixed.
- Tests: three changed with the cuts (the recheck summary, the dated-tag text, and the corrupt-row case, now
  an accepted risk). The "To release, run" hint was not on the cut list and stays.
- Codex through `parle`, 1 ask in 1m16s: 0 High, 1 Medium, 3 Low. Two stale comments fixed. Declined: the
  Medium (a planned path that does not change cannot happen: prep refuses a version that is already there),
  and the `go fix` failure list naming preview files (the accepted cost of the cut).
- Released as `parle` v0.24.6. The contract then lost "with no target names" in `gavel` and `parle`.

### Step 5, theme 3: T7, the scan names the allowed places (2026-12-12)

- Each finding now reads "use plain words or a placeholder such as AC<N>". The count line names the allowed
  places: `CHANGELOG.md` and AC files, AC and AT also in the AC template, IE also in `plan.md`; in a child,
  none. The old text pointed to "the AGENTS.md bare-identifier rules", which `gavel` does not have.
- Test first: the scan and prep-stop tests failed before the fix and pass after. +2 script lines (3,025).
- No Codex review: a message change.
- Released as `parle` v0.24.7. The contract then lost "with no bare AC number" in `gavel` and `parle`.

### Step 5, theme 4: T8, `plan.md` flags bad item starts (2026-12-12)

- Under `### Deferred` and `### Open`, an unindented line that does not start with `- IE<N>: ` is now a
  finding that states the form. Before, such a line escaped every check. +4 script lines (3,029).
- Test first: four new `TestPlanCheck` cases (no colon, another marker, no number, a line after a blank
  line) failed before the fix. Two old cases had prose under `### Open`; it moved above the ideas section.
- The prep fixture's `plan.md` still held lines from the cut sweep (`- IE-1: ...`, `- keep`); T8 flagged
  them, and they became one normal idea.
- No Codex review: one small check with its tests.
- Released as `parle` v0.24.8. Then the two-line `plan.md` header rule went from the CODE starter and from
  `parle`'s `plan.md`, since the build enforces all of it. The DOC starter keeps it: DOC has no T8 yet.

### Step 5, theme 5: T3, a word-bounded AC parse (2026-12-12)

- Prep read `MAC12` as AC12, and then refused, since there was no AC12 file. An AC number glued to a letter,
  digit, or underscore is now part of a word, the same rule the bare-identifier scan uses. +3 lines (3,032).
- Test first: `MAC12`, `AC70x`, and `AC71_old` cases failed before the fix.
- A spot check found a fault in my first short form: under a UTF-8 locale, `tr` refused a non-ASCII byte
  next to a reference and the reference was lost. A case with `→AC70` under `en_US.UTF-8` failed; `LC_ALL=C`
  on `tr` fixed it.
- The contract's "no `AC` and digits inside another word" stays: Rust, Swift, and DOC still parse the old way.
- Released as `parle` v0.24.9.

### Step 5, theme 6: T5, a failed prep prints a restore command (2026-12-12)

- Once prep has captured its before-tree and starts writing, a failure prints
  `git --literal-pathspecs restore --source=<before-tree> --worktree -- <planned paths>`, with a warning to
  run it before editing those files. Prep never runs it. +12 lines (3,042).
- Test first: two failures after writes (a failed AC delete; an unexpected path after an untracked AC file
  was deleted) run the printed command and get the version, CHANGELOG, and AC file back. This answers the
  build map's open question: the restore brings back an untracked AC file.
- Codex through `parle`, 2 asks in 2m27s. Round 1: 1 High, 2 Medium, 1 Low. Fixed the High (the warning),
  wildcards (literal pathspecs), and the fixture (new AC content). Round 2: 0 High, 1 Medium, 1 Low; added the
  check that the AC file was gone before the restore.
- Declined twice: "a failed first write still prints the command". Restoring an unchanged file writes the
  same content back, so it does no harm.
- The contract's V118 stays: its release half still needs the words.
- Released as `parle` v0.24.10.

### Step 5, theme 7: T9, release only from the release branch (2026-12-12)

- Prep (dry run included) and release refuse a branch other than origin's default branch, when Git records
  one, else `main`, before any write. +15 lines (3,057).
- Test first: two prep cases (a feature branch; `main` while origin's default is `trunk`) and one release
  case failed before the fix.
- The harness now starts every test repository on `main` (`init.defaultBranch` through `GIT_CONFIG_*`), so
  fixtures no longer depend on Git's built-in default.
- Every local repo with a `build.sh` is on `main`; `parle` and `swift-repo` record no origin default and fall back
  to `main`. A `parle` dry-run prep passed.
- No Codex review: one small check with its tests.

### Step 5, theme 8: T1, release takes the tree prep prepared (2026-12-12)

- Prep prints `./build.sh vX.Y.Z "message" --tree=<after-tree>`; release refuses a missing tree, a second
  tree, and any tree that differs from the files it would commit (on a retry, the committed tree). The
  check runs before the prompt and before any write. The dry run now prints the prep command. +25 lines
  (3,082).
- Test first: a file written after prep made the release refuse with no state change; a release that
  failed after its commit still retries with the same tree. A mutation that skips the check fails the test.
- The build's closing hint now points to prep (`./build.sh prep vX.Y.Z`), since a bare release is refused.
- Codex through `parle`, 1 ask in 2m52s: 0 High, 1 Medium, 4 Low. Fixed the Medium (a second `--tree`
  overrode the first) and three Lows (reset the tree on entry; the harness reads `--tree` only after the
  message; the missing-tree test checks exit 2). Declined "test the prompt too": the test already fails
  if the refusal comes after the prompt.
- T1 does not catch a file outside the batch that was already changed before prep: prep's tree holds it.
- Released as `parle` v0.24.12, with the V106 and T3 contract cuts that waited in `parle`'s `AGENTS.md`.
- The contract line then became "Before the release, list every changed path ..."; the script now enforces
  "run only the printed command" (the Director, 2026-12-12).

### Step 5, theme 9: recovery lines after a failed commit check (2026-12-12)

- When the release commit fails its tree, message, or clean-tree check, release now prints that no tag or
  push was attempted and a command that undoes the commit and keeps its files: `git reset --soft <head>`,
  or `git update-ref -d HEAD` on a first commit. +6 lines (3,088).
- Test first: four commit-check cases (one a first commit) failed before the fix; the test runs the printed
  command and checks HEAD and the files. A mutation that always prints the first-commit form fails.
- Also fixed: two recovery lines still said "the same two-argument release command"; T1 made it three.
- No Codex review: one small check with its tests.
- Released as `parle` v0.24.13, with the shorter release line in `AGENTS.md`.

### Step 5, theme 10: the three small faults (2026-12-12)

- A missing child folder: prep and release now refuse a declared child whose folder is missing, since an
  override into it could not be matched. The override check had no test; it has one now. Go itself fails
  a build that uses such an override, but not one that leaves it unused.
- The child pointer counts only in the first three lines of `AGENTS.md`, where its sentence sits under the
  heading; a parent that quotes it lower down stays a parent. The plan said "line 1", but the sentence is
  on line 3.
- The stderr message of the `--version` probe now names the `v` form.
- Test first: each of the three failed before its fix. +5 lines (3,093).
- No Codex review: three small checks with their tests.
- Rust and Swift share the child functions and DOC shares the pointer check; their copies still need these.
- Released as `parle` v0.24.14. Running step 5 is done.

### Running step 6: count and measure (2026-12-12)

| Part | Before | Now | Planned |
|---|---:|---:|---:|
| `AGENTS.md` (`parle`; canon master 131) | 146 | 134 | - |
| Docs under `govna/` | about 600 | 132 (3 files) | - |
| `build.sh` (`parle`'s copy of Govna's final) | 3,594 | 3,093 | 3,012 est. |
| Script tests (`buildtest`) | 8,808 in Govna | 3,302 | about 2,500 est. |

- `build.sh` is 81 lines over its plan. The map's smaller shrinks were never decided or made: section
  banners (-20 est.), the test-name lint's `rg`/`find` fallbacks (-20 est.), the module-path, version, and
  Git-repo merges in prep (-35 est.), the three `programVersion` checks (-20 est.), and the build's closing
  hint (-24 est.; reworded to point at prep instead). The fixes added +69, as estimated.
- `parle` still holds Govna's sync files: `govna/canon-baseline.txt`, `metadata.txt`, and `preserve.txt`
  (24 lines). Nothing reads them since the syncs stopped.
- Releases on the slim contract and docs: 12 (v0.24.3 to v0.24.14), all direct changes. Each passed the
  full build, the Markdown check, prep, and the release on the first try. v0.24.12 paused once, as the
  path-list rule asks, on an `AGENTS.md` change my handoff left out.
- None used an AC. Of the six things the slim files must still do, the two stops with a `parle` review and
  the plan template have not run on them. The proof of three clean releases has not started.

### Running step 6: the last shrink theme (2026-12-12)

- `build.sh` 3,093 to 2,893, 119 under the plan's 3,012. Banners are one-line markers; comments that
  pointed at Govna's Go tools are gone or short; `gra5` and the closing hint went.
- Test-name lint: no `rg`/`find` fallbacks, no `tests/run.sh` or shell labels; it lists files through
  `_list_files`, shared with the identifier scan.
- One `_utility_version` replaces four `programVersion` checks; one `_ensure_git_repo` serves prep and
  release; one `_go_module` replaces four module-path helpers.
- Fixed on the way: "nothing to release" never fired at an annotated tag; it now compares the tag's commit.
- New tests: a `t.Run` label and a comment line in the lint, two declarations, nothing to release (plain
  and annotated tag), and prep outside Git. A mutation of the "nothing to release" check fails.
- Codex through `parle`, 1 ask in 1m47s: 0 High, 2 Medium, 2 Low. Applied the annotated-tag test and a
  stale comment. Declined: hidden Git failures (a failed `git status` refuses, and a failed `rev-parse`
  lets later Git steps fail loudly); the lint's file set (it matches the old `rg` path, the usual one);
  the post-release build check (added only for the cut hint).
- `parle` lost `govna/canon-baseline.txt`, `metadata.txt`, and `preserve.txt` (24 lines). A `parle`
  dry-run prep passed.
