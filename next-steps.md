> **Archive through v0.3.0.** The directions, tasks and progress reports below and in
> [trial/](trial/) describe the trial at the time. They no longer direct current work.
> See [the plan](plan.md) for open work and proof records under automatic plan review until that decision ships.
> See [history](history.md) for the decisions that still apply.

# Next steps: the slim framework

The Director set this direction on 2026-12-11, after the trial, and asked to stay focused on the plan.
Show the status of these steps when the Director asks what is next or starts a side task.

## Goal

Make `gavel` a slim framework, not only a short `AGENTS.md`: its own contract, templates, docs, build
script, binary, and helper tools. `gavel` has its own `build.sh`, which starts as Govna's final script and is cut
and fixed step by step (the Director, 2026-12-12). Build and prove it in `parle`. Then decide whether it
replaces Govna's canon. The product name stays `govna` in the end.

## What the Director takes from the trial (2026-12-11)

1. Keep personal preferences out of the canon. They live in each agent's local config.
2. Group the contract's rules by the work, in a logical order. This is what shortened the long AC phases.
3. Let a dedicated tool, such as `parle`, carry a part of the canon. The contract then needs fewer rules.
4. Agents that follow the canon cannot judge the canon fairly. A session that tests or improves it starts
   Plain, with no contract loaded.
5. The framework needs a rule that keeps these practices going.
6. The weak spots and the gap between the two writers belong to the agents. Rules curb them for now, and
   better models should shrink them.

## Agreed ground rules (2026-12-11)

- `gavel` owns its `build.sh` (the Director, 2026-12-12). It started as Govna's final script, taken whole
  into `parle` (v0.24.2), and is cut and fixed in the running step. Govna's faults are fixed there, not in
  Govna. (Replaced "Govna keeps owning `build.sh`", set 2026-12-11.)
- Stop Govna syncs into `parle` (`govna audit`, `govna apply`). The docs under `govna/` are kept by hand.
- The `govna` binary is part of the framework being cut down; `gavel` gets its own small binary in the end
  (the Director, 2026-12-12). During the proof in `parle`, hand copying stands in for it. The job map
  decides which binary jobs stay. If `gavel` wins, its files and binary become Govna's next version.
- Set the end now: framework lines before and after, a fixed list of things it must still do, and a count of
  clean `parle` releases on the slim files.
- Shortness comes first (the Director, 2026-12-11). `gavel` exists to be a short form of Govna, so cutting
  rules and framework is the top priority. Keep or add a rule only for a real failure that would go unseen
  and costs more than the rule; prefer an accepted risk, a script check, `parle`, or the Director's own
  review. This applies to every step 3 call and every step 5 note, together with lessons 1-4 above.
  Lesson 3 includes proposing a new helper utility, or a `build.sh` check for step 9, where it can
  replace rules.

## Baseline (2026-12-11, `parle` at v0.24.1)

| Part | Lines |
|------|-------|
| `build.sh` | 3,334 |
| Docs under `govna/` (seven Markdown files) | about 600 |
| `AGENTS.md` | 146 (Govna's full contract: 625) |

## Steps

| # | Step | Status |
|---|------|--------|
| 1 | Fix the end: the must-still-do list, the line targets, and the number of clean releases. | done 2026-12-11, see "The end" below |
Regrouped by the Director on 2026-12-12. Old numbers stay, so older notes still point right.

| # | Step | Status |
|---|------|--------|
| 1 | Fix the end: the must-still-do list, the line targets, and the number of clean releases. | done 2026-12-11, see "The end" below |
| 2 + 4 | Set `parle` up on its own: stop Govna syncs into it, and take Govna's final `build.sh` into it whole. | done 2026-12-11: two lines under `## Project Rules`; `parle` v0.24.2 |
| 3 | Decide, for each of the 64 jobs of Govna's canon, where it lives in `gavel` and how small it can get, across the whole framework: `AGENTS.md`, the AC template, docs, `build.sh`, and helper tools, or nowhere. Done through a job map, walked top-down with the Director. The map becomes the functional view for step 8. | done 2026-12-12: `trial/step3-result.md`; decisions under "Step 3 decisions" |
| 5 + 7 + 9 | Run: make the step 3 changes in `parle` in small releases (contract, template, docs, `build.sh` with its fixes, tools), measure each, and update the notes as we go. End with the agreed clean releases and the decision whether `gavel` replaces Govna's canon. | pending |
| 6 | Write the upkeep rule and `arch.md` for `gavel`. | `upkeep.md` written 2026-12-11; `arch.md` pending |
| 8 | Update Govna's design in its `arch.md` so the functional view of its files is clear, from the step 3 job map (the Director's ask, 2026-12-11). | pending |

## Done before this plan

- IE24 in `parle` (v0.23.0), and four `gavel` rules cut after it.
- IE23 in `parle` (v0.24.0 and v0.24.1); the sandbox build went to Govna.
- The trial's conclusion: `trial/conclusion.md`.
- The Govna ideas on chat rules and the 110 limit, done by the Director in Govna.

## Notes for step 5 (weak spots)

- "Fix the kind of hole" missed twice in `ac23`: a sibling of a fixed High came back in the next round.
- Tests that cannot fail still reach the reviewer in most code rounds.
- Fixes add behavior during a build with no stop; the scope rule works only at a stop.
- "Broken Summary promise" is as wide as the promise, so a wide Summary makes many findings High.
- A forced choice could be listed in one line as "taken", so that only real choices are asked. The rule "even
  when one answer seems right" gave lists of 11, 9, and 9 questions.
- The biggest choice of a plan can sit in In Scope and miss the numbered list (`ac26` and `build.sh`).
- Codex adds its own plan sections ("Proposed choices", "Known command audit items") that no test covers.
- Codex leaves out counts, findings, and choices unless a literal form or the Director asks. The plan-review
  line in `parle guide` was not followed on its first use.
- Each review round widens a Codex plan when the Director sends `consult`; the round cap does not apply.
- From the Codex inventory (2026-12-11): the build-skip rule can leave a later Markdown edit unchecked when
  code changes are still uncommitted; no rule on relayed approval claims (Govna has one, from an incident);
  the Language section still holds chat-style rules that `upkeep.md` keeps out.

## Notes for step 3 (docs)

- `gavel` does not name `govna/development-cycle.md`, whose `## Notes` hold the `plan.md` format rules. The
  build now enforces idea numbers and blank lines, so the header no longer carries them.
- `repeated-workflow-text.md` lists long-workflow text still in `parle`.
- Read on 2026-12-11 at `parle` v0.24.2. Docs under `govna/` total 597 Markdown lines plus 24 `.txt` lines.
- `roles.md` (68): only roles and workflow; `gavel`'s Roles and Review cover it. Cut the file.
- `audit.md` (157): only `govna audit`, which `parle`'s Project Rules forbid. Cut it; `govna/README.md` links it.
- `README.md` under `govna/` (13): cut, or keep two lines.
- `development-cycle.md` (67): lines 1-43 are the long workflow; cut. Most `## Notes` lines are now build
  checks. Its 120-character limit is stale; the build checks 110. Keep only the rules the build does not
  check: the deferred reason, the AC-pointer form, and removal on ship. `plan.md` line 7 links this file.
- `ac-template.md` (53): cut lines 7 and 21 and `## Migration findings` (34-37). Keep the path: `build.sh`
  names it in the bare-identifier scan.
- `build-release.md` (116): cut the workflow text at lines 31, 57, 59, 67, 79, and 96, and the blank lines 14-16.
- `development-guidelines.md` (123): line 4 is a workflow pointer; the rest is code conventions.
  `internal/usage/usage.go:2` cites its CLI section.
- `metadata.txt`, `preserve.txt`, `canon-baseline.txt`: only `govna audit` and `govna apply` use them;
  `build.sh` reads none of them. Candidates to cut.
- Outside `govna/`: `arch.md` line 43 lists `development-cycle.md`. `README.md` `## Governance` and
  `## AC Workflow` (lines 365-379) describe the long workflow.
- `build.sh` still prints "before Package" and "the AGENTS.md bare-identifier rules". Govna owns that text.
- Checked: `build.sh` reads no doc under `govna/` but `ac-template.md` (scan exemption) and AC files. Prep
  removes a shipped idea by its `→ govna/ac<N>-` pointer, so the pointer form must stay written down.
- Already in `gavel` or the build: removal on ship, the 110 limit, `### Deferred`/`### Open`, numbers, blanks.

## Step 3 scope (the Director, 2026-12-11)

- The subject is Govna's consumer canon cut down to `gavel`; `parle` is one adopter and evidence only.
- Cover every live profile: CODE on Go, Rust, and Swift, with and without utilities; parent, child, and orphan;
  and DOC. Terraform is retired from Govna and out.
- A fresh Codex review on that framing found 64 functions: `trial/function-inventory-codex.md`. Proposed
  roll-up into 16 groups, waiting on the Director: authority and approvals; contract upkeep and instruction
  writing; communication and reports; consultation and review; evidence and validation choice; AC lifecycle;
  same-pass work and doc accuracy; ideas and product docs; durable identifiers; code conventions; utilities;
  DOC editorial work; build mechanics per stack; release and its records; canon sync; parent, child, orphan.
- Codex reviewed that roll-up (`trial/grouping-review-codex.md`): it proposes 23 groups, 6 batches, handoffs,
  one requirement record, and 12 scenarios.
- The Director approved (2026-12-11): Codex's 23 groups and 6 batches; its handoffs and one requirement
  record; a full review of every live profile; Codex's method rules; the live contract-loading session in
  step 7; binary compatibility decided in step 7. Six reviews started: brief in `trial/reviews/brief.md`,
  reports to `trial/reviews/batch-<N>.md`. The scenario reviewer runs after them, with expected outcomes
  set first.
- The Director asked whether fixing Govna's faults is worth it while moving to `gavel`. Every local repo runs
  the same prep code (`attune`, `bits`, `private-go-repo`, `gkit`, `govna`, `iq`, `macfit`, `parent-repo`, `child-repo`, `swift-repo`,
  `parle`, `skout`), and `gavel` keeps the scripts whole. Decision: fix none of them in Govna. Fix the prep
  faults (and any other script faults the reviews confirm) when `gavel` has its own `build.sh`.
- Govna script defects to report there: prep reads `AC[0-9]+` inside words (High, checked); prep's `plan.md`
  pointer removal ignores fences and drops any line with the same text (checked); Rust library
  build; utility-version rules versus scripts; DOC release test timing (checked); prep accepts versions
  release refuses; the README's "prep rejects a partial batch" claim.

## First function map (Codex, 2026-12-11; `parle`-centered framing, superseded by the redo)

- Codex found my 7 groups mixed what a rule does with who depends on it. Proposed: map functions and
  consumers separately (Govna's `arch.md` Guidance, Delivery, and Audiences make the same split).
- Functions: F1 authority, roles, approvals; F2 review, evidence, closure; F3 reports and style; F4 ACs; F5
  `plan.md` and doc placement; F6 build runs and toolchain; F7 release prep and batch; F8 release records
  (`CHANGELOG.md`, `history.md`); F9 code design; F10 utility help and versions; F11 tests, doc accuracy,
  propagation; F12 canon sync (the `.txt` files, `audit.md`, boundaries); F13 navigation and rationale.
- Per rule, also record: audience, local authority (`gavel` needs it, superseded, inactive), dependency (parsed,
  checked, agent instruction, human reference), and provenance (v0.132.0, later canon, local decision).
- Cut rule: cut a requirement only when every active consumer has another reachable source or no longer needs
  it. Judge each requirement, not each line. End with one reviewer who walks real scenarios.
- Confirmed: `--markdown` also runs the test-naming lint; `development-cycle.md` 120 and "sequential" disagree
  with the build (110, the counter line); `build-release.md` line 116 `## Project Practices` is empty.
- My claim held: among Govna's build templates, only the Rust one names `canon-baseline.txt`.

## First cut list for step 3 (withdrawn 2026-12-11: the Director wants a cut by function, reviewed in depth)

| File | Before | After | Cut |
|------|--------|-------|-----|
| `govna/README.md` | 13 | 0 | whole file |
| `govna/roles.md` | 68 | 0 | whole file |
| `govna/audit.md` | 157 | 0 | whole file |
| `govna/development-cycle.md` | 67 | 0 | whole file; three rules move to `plan.md` |
| `govna/ac-template.md` | 53 | 45 | lines 7-8, 21, 34-38; reword 53 (drop "status by phase") |
| `govna/build-release.md` | 116 | 110 | lines 14-15, 57-58, 62, 67; reword 31, 39, 59, 79, 96, 105 |
| `govna/development-guidelines.md` | 123 | 121 | lines 4-5 (workflow pointer, "govna-maintained canon") |
| `govna/*.txt` (three) | 24 | 0 | whole files |
| Total under `govna/` | 621 | 276 | |
| `plan.md` header | 1 | 3 | line 7 becomes the three rules |
| `arch.md` | - | -1 | line 43 |
| `README.md` | 15 | 3 | lines 365-379 become one `AGENTS.md` line |

- Rewordings: 31 "To check a draft release message:"; 39 drops "Package evidence" and the missing "stack
  guidance"; 59 names the allowed places for a bare identifier (AC files, `CHANGELOG.md`, `plan.md` IE
  items) instead of `### AC Mechanics`; 79 drops "under `### Agent Release`"; 96 drops "that Package
  writes"; 105 changes 120 to 110, as Govna's copy now says.
- The three `plan.md` rules: defer only when the Director does, with the reason; end an item that has an AC
  with ` → govna/ac<N>-<slug>.md` and keep its number; start items with `- IE<N>: `, indent later lines two.
- After it ships: `gavel`'s line "Skip each workflow, phase, role, and approval rule in those files" can go,
  and the three kept docs could become masters under `canon/govna/`.

## Note for step 6 (Plain sessions)

- This session sits in the `gavel` folder, so it loads `gavel`'s `AGENTS.md` as its own rules. It is not
  Plain. Fixed for later sessions on 2026-12-11: the master copy moved to `canon/AGENTS.md`.

## For `gavel`'s `arch.md`: the AC phases and their consults (the Director, 2026-12-12)

Put this table in `arch.md`, updated to the contract as it then stands.

| # | Phase | State at the end | Consult |
|---|---|---|---|
| 1 | Request | The Director asks; the request approves writing the AC | - |
| 2 | Draft | Agent searches `history.md` and `plan.md`, writes the AC | - |
| 3 | Plan review | Agent fixes the clear problems and turns the others into questions | Automatic, 1 to 2 rounds |
| 4 | Plan stop | `Awaiting Implement.` | - |
| 5 | Implement | Code, tests, docs, full build | - |
| 6 | Change review | Agent fixes defects in scope, rebuilds | Automatic, 1 to 3 rounds |
| 7 | Change stop | Report; the Director reviews | - |
| 8 | `Package` or `rel` | Prep, then release; or the whole release at once | - |

- `parle guide` sets the round limits and the stop at the last round; `consult` adds one exchange at any point.
- A direct change has no consult. One AC costs 2 exchanges and 2 to 5 asks.

## The end (agreed 2026-12-11)

- The slim files must still do six things: the full build, the Markdown check, prep, the release, the two
  stops with a `parle` review, and the plan template.
- Proof: three clean `parle` releases on the slim files.
- `build.sh` gets its line target from the step 3 job map; the running step cuts it (2026-12-12).

## Layout (agreed 2026-12-11)

- `canon/` holds the files that go into a repository. `canon/AGENTS.md` is the master contract; `parle`'s
  `AGENTS.md` is its copy.
- `upkeep.md` holds the four rules for changing the canon. It is not copied into a repository.
- No `AGENTS.md` sits at the root, so a session started in this folder is Plain.
- `gavel` is a git repo since 2026-12-12 (first commit `216b0ee`), still with no root `AGENTS.md`. It will
  hold the slim Go test set for `build.sh` (running step, item 4). Where the small binary lives, here or as
  Govna's next version, is part of the end decision. The Director runs every git write.

## State on 2026-12-11, after `parle` v0.24.2

- `parle` is released at v0.24.2 (`61b3659`), tree clean. Its `build.sh` equals Govna's script at `8594143`
  (canon v0.139.0), byte for byte. IE23 is closed. Open `parle` ideas: IE25 and IE26.
- `parle`'s `plan.md` now carries `Highest IE number used: 26`. The build enforces idea numbers and blank
  lines, so the header bullets on those are gone.
- The full build passes inside the Codex sandbox, in a scratch run and in a Codex session.
- A proposal to reword the first Plan rules was dropped by the Director. A later test showed no need: with a
  facts-only "do IE23" message, Codex wrote a plan and stopped. Write messages for agents as facts, with no
  work orders.
- The user-wide Codex rule that allows `./build.sh` stays for now (the Director's choice). Ten other repos
  still carry the old script. A prefix rule cannot tell a plain build from a release.
- Only Govna tests the build script. Govna's Swift sandbox idea is still open there.

## Step 3 deep reviews (done 2026-12-11)

- Six reports in `trial/reviews/batch-1.md` to `batch-6.md` (2,140 lines). 662 requirements: keep 320,
  cut 161, move 82, reword 99.
- Live adopter profiles: Go with utilities; Go parent (`parent-repo`) and Go child (`child-repo`); Swift with
  utilities (`swift-repo`); DOC (`bits`). No Rust adopter exists.
- `build.sh` is byte-identical within each stack across every variant; only the docs differ. Utility and
  child additions are the same text on every stack.
- Scope questions that gate the cut list: parents and children; DOC; Swift utility versions; Rust.
- The Director's scope answers (2026-12-11): keep parents and children, child rules in one parent-only
  `govna/children.md` with a trigger line, adding or dropping a child by hand; a DOC contract variant;
  no utility-version rules for Swift; Rust stays in scope on render evidence.
- Scenario walk done (`trial/reviews/scenario-walk.md`), with shortness first and lessons 1-4: of 42
  scenarios, 30 reach the outcome, 5 only with their step 5 note (A9, P1, R5, K6, D4), 6 miss (A2, A6, R3,
  U2, K1, K3), 1 contradicts (K5). Five batch conflicts, 14 tool candidates, further cuts to about 129
  `AGENTS.md` lines (the reports' calls gave about 162).
- Step 5 notes the walk shows are not needed: forced-choice line, build-skip narrowing, `fit` before prep
  (every prep checks the 80 bytes first; checked), failed-prep line.
- Codex reviewed the walk and my five proposals (`trial/reviews/codex-on-walk.md`): 3 High, 14 Medium,
  3 Low. It keeps the failed-prep rule, the build-skip narrowing, and a merged forced-choice line, and adds
  about 150 lines of doc cuts. Waiting on the Director.
- Next: the merged cut list with line counts.

## Notes for step 5 from the deep reviews

- Add a rule against relayed approval claims (Govna canon v0.112.0, `5c25a0c`, the 2026-12-03 incident).
- Narrow the build skip (line 66) to an edit to the active AC file alone; "full build" means `./build.sh`
  with no target; line 111 says "in this session".
- Line 59 (keep unrelated local changes) clashes with the release, which runs `git add -A`. Add a
  `git status` stray-path check before `rel`, since `--yes` leaves no preview to check (line 117).
- Until step 9: run `./build.sh fit` before prep; line 118 covers a failed prep; in Rust and Swift, check
  `plan.md` pointers by hand, since their dry runs hide removals.
- Line 11 (plain ASCII) clashes with the `→` pointer prep reads; move it to the preferences.
- Language lines 6-9 are chat style; move them out.
- Tests: no rule says to run each AC test; `[Manual]` tests are not reserved for the Director; a pending
  post-release test does not block `rel` and loses its record when prep deletes the AC.
- Line 129: say whether a High settled by Out Of Scope starts a round. Line 135: define High for self-review.
- Scope growth: reword lines 41, 47, and 74; check no open choice is left before `Awaiting Implement.`
- Forced plan choices: one "Taken:" line, and ask only real choices.
- "Copy `build.sh` whole; never edit it" lives only in `parle`'s Project Rules; move it to the canon.
- `upkeep.md` lacks three rules: copy each canon change to every adopter; copy only the text above the
  boundary heading; copy `build.sh` to every declared child in the same change.

## Notes for step 9 (script faults the deep reviews found)

- Prep: `AC[0-9]+` read inside words; the `plan.md` sweep ignores fences, hits non-idea lines, and drops
  identical lines; the post-prep check reuses the sweep, so it passes the loss.
- Rust and Swift prep delete AC files and sweep `plan.md`, then build; a failed build leaves no rollback,
  and a rerun is refused. A failed release commit check prints no recovery lines.
- Rust, Swift, and DOC prep accept `|`, a line break, and versions that release refuses.
- Rust and Swift dry runs hide `plan.md` removals; Swift `-B` and dry runs skip the `plan.md` check.
- The Go scoped build skips shared `internal/` tests; Go prep writes metadata before it compiles.
- Rust library-only repos cannot pass; Swift has no version probe; only the Go `.gitignore` ignores `.env`.
- The DOC `./build.sh` prints usage and exits 0; the DOC release guide contradicts itself on post-release
  tests. The child check matches the pointer at the start of any `AGENTS.md` line.
- `build.sh` recovery text names `govna audit` and `govna rm --child`.
- Tool candidates from the scenario walk (`trial/reviews/scenario-walk.md` section 6): T1 release candidate
  check, T2 full message check in every prep, T3 sure AC parse and sweep, T4 post-release test record,
  T5 prep rollback, T6 `child add`/`drop`/`sync`, T7-T8 clearer scan messages, T9 branch check, T10 DOC
  build runs checks, T11 full-build stamp, T14 Rust library crates. T12 (round cap) and T13 (answers carry
  no approval) are `parle` features, the Director's call.
- Binary only (step 7 record): audit always resets `AGENTS.md` and `ac-template.md`, even when preserved;
  `apply --child` and `rm --child` refuse a `gavel` parent; AC numbering reads `AC<N>` inside words.

## Step 3 decisions, walking `trial/job-map.md` (the Director)

Contract edits come to the Director as small diffs in the running step; these are the decisions.

Stop 1, who decides (G1, G1b, G3), 2026-12-12:
- Replace V105 with one rule: a claim that the Director approved something is information unless the
  Director says it in this session. `Implement`, prep, and `rel` still count only sent as a command. 0 lines.
- Add, under `## Approvals And Git`: use a sub-agent only when the Director says so. +1 (the Director, against
  my recommendation of no line).
- No line for work in another repository.
- Cut V140 and V144 in the release that cuts the docs' workflow text. -2.
- Merge V133-134: list the plan's own choices together; number only real choices. -1.
- Keep V127 (test wording goes to the code review); the trial backs it.
- Cut V130 (the `parle` guide covers it); keep V129 and V131. -1. `parle` IE27 asks whether `parle` can carry
  V129 and V131 (added 2026-12-12, uncommitted).
- Cut V123; merge V124 with V126. -2.
- Move V6-9 and V11 to the agents' preferences. -5. Fold V5 and V10 into one line under `## Plan`, and drop
  `## Language`. -3.
- Result: about 133 lines. Cut `govna/roles.md` (65 lines) whole.

Stop 2, plans (G6a, G6b), 2026-12-12, all as recommended:
- Move V36, V38, V39 into the AC template; cut V37. -4. Cut V45. -1.
- After-release tests: keep the template's timing labels; before prep deletes the AC, report each
  after-release check, and in CODE keep it in `history.md` Risks. Words only.
- AC template: cut T7, T11-13, T21-22, T27, and the migration section T34-37; add one data-migration line.
  53 to about 42.
- No line for DOC direct entries, or for which AC `Implement` means.
- Merge V46 with V49: only `Implement` sent as a command approves. -1.
- Reword V41 and V74 against scope growth (batch 2 wording). Words only.
- Merge V53 with V54, and V55 with V56-57, keeping the test and doc exception. -2.
- Result: about 125 lines.

Stop 3, making the change (G5, G7, G9, G10a, G10b, G11), 2026-12-12, all as recommended:
- Narrow V66 to an edit of the active AC file alone. Words only.
- DOC: one check line, run the checks `## Project Rules` names.
- No lines for: diagnostic output outside the repo; a list of allowed bare-identifier places (T7 instead);
  pins, old-version reasons, patterns, vendor names.
- Cut `build-release.md` command examples (17-30). -14.
- Starter masters of `README.md` (8 lines plus one) and `arch.md` (no file list or lifecycle) in `gavel`,
  installed once.
- Cut the guide's Documentation Alignment section (-6), general engineering advice (-35), and general
  dependency advice (-7). Migrations: the stop 2 template line.
- V114 gains words: no "AC" and digits inside another word in the release message.
- Cut `## Independent Utility Versions`; add one Go and Rust line: a secondary utility whose behavior changed
  raises its version; prep sets the Go primary. -13.
- Cut CLI renderer, color, and alignment detail; keep what users rely on and the README usage rule. -19.
- Ship the CLI section in every CODE repo; V64 moves into it. Ends the first-utility audit step.
- Result: contract about 124; `development-guidelines.md` 123 to about 47.

Stop 4, review and rule upkeep (G2, G4), 2026-12-12, all as recommended:
- `upkeep.md` gains a read-trigger rule (+1) and three copy rules (+3): install starters once; later copy
  only the shared text above each boundary heading and whole `gavel`-owned files; copy the stack's
  `build.sh` to each child in the same change.
- No lines for: agent memory and corrections; the meaning of High in self-review.
- Reword V81 (a result for each automated test; manual tests are the Director's) and V112 (stop until
  every before-release test passes). Words only.
- Cut V78 and V83; merge V75 with V76. -3.
- Result: contract about 121; `upkeep.md` 9 to about 13.

Stop 5, ideas (G8), 2026-12-12, all as recommended:
- Write no new AC pointers in `plan.md`; V115 removes a shipped idea by hand. Existing pointers stay guarded
  until the script fix (stop 6). Lets `build.sh` drop its pointer sweep.
- `plan.md` header: replace the `development-cycle.md` link with an item example and the next-number rule.
  Net 0.
- No line for deferring only on the Director's word.
- `govna/development-cycle.md` (70) goes whole.

Stop 6a, release rules (G13, G14a, G14b, G14c), 2026-12-12, all as recommended:
- "Full build" in V67 and V111 means `./build.sh` with no target names. Words only.
- Cut about 20 lines of Rust doc text; keep the token handoff without "Ratify".
- No lines for: Rust library crates (T14 instead); a `plan.md` pointer check before prep (pointers retired in
  stop 5, none in `parle`); a home-path scan.
- Keep V106 until T9.
- DOC: `govna/release.md` (80) becomes a block of about 15 lines in the DOC contract.
- History format: cut sentence length and wrapping, say "no backfill" once; V113 for CODE only, skip empty
  sections. -10.
- V102 gains "above the latest tag" until the script checks it.
- V114 gains: in Rust, Swift, and DOC run `./build.sh fit` before prep, until T2.
- CHANGELOG conventions: the heading plus one line. -10.
- Add before `rel`: list every path, files in new folders included; stop on any path outside the batch. +1
  (T1 does not replace it: prep's tree holds a stray file changed before prep.)
- Add `.env` to the Rust, Swift, and DOC `.gitignore` starters.
- Reword V118: if prep or release fails, report what changed, what failed, and what can be recovered;
  retry nothing.
- Result: contract about 122; `build-release.md` 116 to about 53.

Stop 6b, `build.sh` (`trial/build-map.md` section 6), 2026-12-12, all as recommended:
- One Go script for every Go repo, child mode inside.
- Cut single-target builds in every CODE stack; the nested-fence scan; prep's `plan.md` pointer sweep (an
  adopting repo removes old pointers by hand once); prep's check of its own writes; `fit` in Go now, in Rust,
  Swift, and DOC with T2; coverage detail, `go fix` copy-and-compare, and the installed-copy recheck.
- T1: prep puts its result tree in the printed release command; release refuses a tree that differs.
- T9: refuse any branch other than the remote's default, else `main`.
- Shared four-stack parts stay as they are during the proof; held once when a second stack adopts `gavel`.
- A slim Go test set in `gavel` (about 2,500 lines) before the first script cut lands in `parle`.
- Result: Go script 3,558 to about 2,943 after cuts, about 3,012 with fixes and new checks.

Stop 7, canon copies and the binary (G15a, G15b), 2026-12-12:
- `gavel` ships no `metadata.txt`, `canon-baseline.txt`, or `preserve.txt`; `parle` keeps its copies until
  the end decision on Govna compatibility. -24 per repo.
- Adopting `gavel` in a new repo: a list of about 10 lines in `gavel`'s `arch.md` (step 6).
- The small binary starts with `render`, a read-only copy check, and `--version` (about 1,500 lines against
  7,768). Hand copies stand in during the proof. Add a `copy` command later if hand copying across repos
  proves costly; bring back `suspend` if the Director wants trials inside real repos.

Stop 8, parents, children, and DOC editing (G16a, G16b, G12), 2026-12-12, all as recommended:
- One trigger line in every CODE contract: a first child reads `gavel`'s master `children.md`; otherwise read
  the local `govna/children.md` while `govna/children.txt` names a child. +1.
- Keep the orphan note byte for byte until the end compatibility decision.
- Reword V103: `rel` approves the whole release procedure once (children first for a parent);
  `children.md` owns order, pause, failure, and forward fix. `Package` stays apart.
- `children.md` gains: send each changed child's diff for review. +1.
- DOC `editing-guidelines.md` 48 to about 26: keep cross-reference and link checks; cut structure and
  formatting advice (21-37); fold alignment (41-45) into cross-references and V62; no new link review line.

## Next

- The running step (old 5, 7, 9), in the order of `trial/step3-result.md`: first write the masters in
  `gavel/canon/`, then the `parle` releases. An approved stop is applied and reported in words.
- Done 2026-12-12: stops 1 to 5, 6a, and 8 in the contract, `build-release.md`, `children.md`, `upkeep.md`,
  and `parle`'s `plan.md` header (contract 146 to 133). Uncommitted in `gavel` and `parle`.
- Done 2026-12-12: the rest of the masters (running step 1): CODE starters, `.gitignore` per stack, Rust and
  Swift guides, Rust and Swift pin commands, the DOC contract (127 lines), DOC guide and starters. The folder
  map is in `upkeep.md`.
- Running step 2 done: `parle` v0.24.3. Step 3 done: v0.24.4 cut the four docs.
- Step 4 done: the baseline set (`buildtest/`, 3,092 lines), Codex reviewed; `gavel` is public at 7a9b6f0.
- Step 5, theme 1 (Govna-only and dead code): `build.sh` 3,594 to 3,448, copied into `parle` with its
  Project Rules line reworded. Released as `parle` v0.24.5.
- Theme 2 (the cuts): `build.sh` 3,448 to 3,024. Released as `parle` v0.24.6.
- T7 (scan names the allowed places) and the "no target names" contract cut: `parle` v0.24.7.
- T8 (`plan.md` flags bad item starts) and the "no bare AC number" contract cut: `parle` v0.24.8.
- T3 (word-bounded AC parse) and the `plan.md` header cut: `parle` v0.24.9.
- T5 (a failed prep prints a restore command): `parle` v0.24.10.
- T9 (release only from the release branch): `parle` v0.24.11. The contract then lost "Run a release only
  from `main`" and "no `AC` and digits inside another word" (the Director, 2026-12-12).
- Before a Rust, Swift, or DOC repo adopts `gavel`: give its `build.sh` T3 and T9 first; the contract no
  longer guards those.
- T1 (release takes prep's tree; the build hint points to prep): `parle` v0.24.12. The contract's
  release line then lost "Run only the command that a successful prep prints" (the Director, 2026-12-12).
- Recovery lines after a failed commit check: `parle` v0.24.13.
- The missing child folder, the child pointer in the first three lines, and the `v` hint: `parle`
  v0.24.14. Rust, Swift, and DOC copies still need them. Running step 5 is done.
- Running step 6 measured (2026-12-12, `trial/log.md`): `build.sh` 3,093 (plan 3,012 est.); no AC release
  yet on the slim files, so the proof has not started.
- The Director (2026-12-12), all as recommended: one last shrink theme (about -95 est.) with a Codex review;
  cut the three Govna sync files from `parle` in that release; then three AC releases in `parle` as the
  proof (both stops with a `parle` review run, and no framework fault needs a fix); hold the replace,
  binary, and compatibility decisions until the proof is done.
- The Director (2026-12-12): `gavel` stays a separate product for now, compared with Govna after the proof,
  while Govna stays the product for every other local repo. The tree follows Govna's only where a product
  needs it: `README.md` now; `CHANGELOG.md` and tags at the first proof release; `cmd/`, `internal/`, and
  the move of `canon/` under the binary after the binary decision; no root `AGENTS.md`; `trial/` and
  `next-steps.md` may become `history.md` and `plan.md` once the proof ends.
- The last shrink theme: `build.sh` 2,893; the sync files are cut from `parle`. `parle` v0.24.15.
- The proof runs on `gavel` v0.1.0. First proof release: an AC for IE27 (the review round limit in `parle`),
  the Director's pick (2026-12-12). If it cuts the two round-limit lines, copy that cut into `canon/AGENTS.md`.
- Consults during the proof (the Director, 2026-12-12): both reviews stay automatic with today's caps. For
  each proof AC, record whether a plan-review finding changed scope, a decision, or a test that the
  Director would have missed; decide on the plan review after the three ACs.
- AC28 plan review: Claude found 0 High, 3 Medium, 4 Low in 2m13s. The findings seem to have added
  edge-case scope (conflicting verdicts, failed answer delivery, old state records), not a missed choice.
  The plan came out at 103 lines with 15 tests, to cut two contract lines.
- The Director (2026-12-12): narrow AC28 to moving the two round rules into the `parle guide` text, with no
  new enforcement; copy the two-line cut into `canon/AGENTS.md` once AC28 ships. After the proof: limit the
  `ac-template.md` data-change line to data that outlives one run (AC28's plan tested an upgrade of a
  record that lives under 30 minutes).
- AC28 change stop: 4 lines (the two rules moved into `parle guide`, with a test). Claude found 0 High,
  1 Medium, 4 Low in 1m19s. The report did not give one line for each Low, as `parle guide` asks. The
  plan review's added edge cases all fell away with the narrowing; none was a choice the Director missed.
- The Director (2026-12-12), for the end of the proof: `gavel` gets a canon-format `plan.md` (IE items), a
  byte copy of the Go `build.sh` at its root, and its own `AGENTS.md`: it adopts its contract, as Govna
  does. Plain sessions are only for judging new contract rules. Open: how a self-adopted `gavel` keeps that
  practice (lesson 5).
- The Director (2026-12-12): AC28 released with `rel`. AC28 changed the slim files, so the proof counts from
  the next AC. `gavel` v0.1.1 makes the two-line round cut in both contracts and the template's data-change
  fix now, ahead of that AC. When `gavel` adopts its contract, `upkeep.md` gains: "Judge a new or changed
  canon rule in a Plain session, one that has loaded no project contract; make the edit under the contract."
- Codex check of the proof plan (2026-12-12), 0 High, 4 Medium, 2 Low, all applied:
  - Adopters need `parle` v0.25.0 or later, now that the round limits live only in its guide (`README.md`).
  - Before the first counted AC, `parle`'s canon files match `gavel` v0.1.1 (checked: the template copied;
    the contract, guides, and `build.sh` already matched).
  - A proof release counts only when each stop and review followed the contract and `parle guide`. Log each
    skipped step, manual correction, and framework fix on its own line.
  - Plan-review record for each proof AC: the change each finding caused, whether it survived to release,
    and the review's time; the Director's judgment as a separate field.
  - Three ordinary ACs prove ordinary work only. DOC, the stop at the last round, and parity with Govna need
    their own checks before the comparison (the Director, 2026-12-12: keep three ACs; check those apart).
- `gavel` v0.1.1 and `parle` v0.25.1 are out. The first counted proof AC is IE26 (the Director, 2026-12-12).
- Proof AC 1, AC29 (IE26), plan stop: Claude found 0 High, 2 Medium, 10 Low in 2m38s; the plan holds both
  full screens, with the Director's approval of them as a gate (AT1). The meaning matches the live screens;
  help lines drop from 406 to 101 columns; the guide grows 69 to 96 lines through blank lines only, at about
  the same characters. The AC does not record the findings, so the Director's `Implement` asks the agent to
  list each plan finding with its change in the change report.
- AC29 change stop: Claude found 0 High, 0 Medium, 4 Low in 2m46s; two fixed, two left with reasons. Diff:
  4 files, +308 -170, no behavior change. Installed screens match the approved previews byte for byte.
- AC29 plan-review record: 12 findings in 2m38s. 9 put back meaning the rewrite lost or changed (topic
  order, the general fallback warning, "did not name", the reviewer requirement, reviewer and caller
  selection, the cleanup age, answer paths, limits and memory and attribution details); 3 were scope or
  layout (built-in option text, empty blank lines, alignment). All survived to the final screens. The
  Director's judgment: pending.
- Proof release 1 of 3: AC29 released as `parle` v0.26.0 with `rel`, clean (2026-12-12). Ideas left in
  `parle`'s `plan.md`: IE25 and IE28.
- Proof AC 2: IE28, written by Codex (the Director, 2026-12-12). IE25 can go to a Claude agent later, which
  would also run the contract with the other writer.
- AC30 (IE28) plan stop: Claude found 0 High, 1 Medium, 3 Low in 59s. The fix (a temporary `GOCACHE` for
  focused tests) is one agent's habit in one environment, so it went into the Director's Codex preferences
  instead of `parle`'s rules (lesson 1; the Director, 2026-12-12). AC30 is dropped and does not count;
  IE28 and the AC file leave `parle` as a direct change in the next release. Proof AC 2 needs another idea.
  (That dropped plan was never committed, so the IE25 plan below reuses the number AC30.)
- Proof AC 2, AC30 (IE25), written by Claude, plan stop: Codex found 0 High, 5 Medium, 2 Low in 1m9s. Plan
  findings: AT8 now runs a full exchange (scope), AT9 passes when rules fail and are removed, only the rules
  AT8 shows are added, `end`/`sweep` text says they clear more than one answer; the rest strengthened tests
  (AT1, AT3, AT6). Recommended narrowing: drop `parle answer --own/--other`, since `compare` already refuses
  a non-empty, locked OUTDIR; keep the path in the error and the `end`/`sweep` cleanup.
- AC30 second plan round (the Director's `consult`): Codex found 0 High, 2 Medium, 1 Low in 28s. It agreed
  with the agent's flag form but did not weigh dropping the command. Findings: AT8 needs a fresh session for
  each path form (an approval in the first run could hide a prompt in the second), AT9 keeps each working
  rule, AT6 uses two callers.
- The Director (2026-12-12): `Implement` AC30 narrowed: no `parle answer --own/--other`; the error keeps the
  path; `end` and `sweep` clear saved compare answers.
- AC30 change stop: Codex found 0 High, 3 Medium, 1 Low in 1m14s; three fixed, one rejected with a reason.
  7 files, +210 -10; full build passes; three tests shown to fail without the fix. Deviation: two behaviors
  the AC did not name were added during the change (skip a saved answer while its compare runs; a
  `parle: kept` warning) and reported afterwards, against "stop and ask before a fix adds a behavior".
  Recommended: keep both, count AC30 as not clean. Candidate rule for after the proof: a fix that only makes
  approved behavior safer, with no new capability, may go ahead without a stop if the report names it.
  AT7 (live prompt check) waits on the Director.
- AC30 live checks: in default mode, Claude Code's Write and Read tools prompted under both `/tmp` and
  `/private/tmp`; `parle`'s four new README rules stop every prompt, so `parle` need not handle exchange
  files. The Director (2026-12-12): release AC30 with `rel`; keep both added behaviors; AC30 counts as not
  clean, so proof AC 2 needs another AC. `parle`'s README rules are now in the Director's global Claude
  settings (pushed with `macfit`).
- The Director (2026-12-12): with no new `parle` work, `gavel` adopts its own contract now, and the rest of
  the proof runs in `gavel`. One direct change: root `AGENTS.md` (canon plus two Project Rules), byte copies
  of `build.sh`, the three guides, and the Go `.gitignore`, and a canon-format `plan.md` (IE1 to IE7) from
  the open items here. `upkeep.md`'s Plain-session line now reads as decided. `gavel`'s first full build
  passed. This replaces the layout notes above on a Plain root. Next proof AC: IE1, `gavel`'s `arch.md`.
- `gavel` v0.2.0 released at `b120770` with `rel` (2026-12-12): the first release through its own `build.sh`.
- Proof AC 2, AC1 (IE1, `arch.md`) in `gavel`, plan stop: a 46-line plan with six manual tests.
- AC1 plan review: Claude found 0 High, 5 Medium, 7 Low in 1m34s, one round, all 12 applied, none open.
  Changes: link to README's Adopting instead of copying it (M1, M2); name `AGENTS.md` and `parle guide` as
  the rule sources (M3, L2); the phase table stays in `next-steps.md` too (M4); cover `gavel`'s own contract
  (M5); drop update procedures (L1); group like paths (L3); explain file ownership (L4); Go is the only
  working release path (L5); explicit scope and test choices (L6); define contract terms (L7).
  Survival: check at the change stop.
- Deviation: the plan stop reply gave no review report; `parle guide` says "Give your user one report".
  The report came only when the Director asked. Seen by the Director, so no new rule.
- The Director (2026-12-12): AC1 counts as not clean; proof AC 2 needs another AC. `Implement` AC1.
- AC1 change stop: Claude found 0 High, 2 Medium, 5 Low in 1m58s, one round, all 7 fixed. New `arch.md`,
  84 lines; Markdown build passes; the agent ran AT1 to AT6 itself. All 12 plan-review changes survived.
  Spot check: the folder map matches `git ls-files`, and the starter and stack files match `canon/`.
  The report asked whether this file joins the batch, as the release rules require, before naming `rel`.
- `gavel` v0.3.0 released at `93269c6` with `rel` (2026-12-12): AC1 plus this file as a direct change.
  The first full build failed on two identifiers in `history.md`; the agent fixed them and the build passed.
- After AC28 ships, add this idea to `parle`'s `plan.md` (the Director, 2026-12-12): in the Codex sandbox, a
  focused `go test` still asks the Director for access to the Go build cache, though the full build runs
  there without a prompt since AC27. Find a way for focused tests to run without that prompt.
- Cutting the Govna sync files from `parle` replaces stop 7's "`parle` keeps its copies until the end
  decision on Govna compatibility"; Git history keeps them.
- Open: step 6 (`gavel`'s `arch.md`); step 8 (Govna's functional view).
