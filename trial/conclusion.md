# gavel trial: conclusion (draft for the Director)

Written 2026-12-11 from `trial/log.md`. The numbers are close, not exact, where the log says so.

## What was run

Nine written plans and nine releases in `parle`, v0.17.0 to v0.24.1, on 2026-12-10 and 2026-12-11.
`gavel` went from 91 rules to 117, and now has 114.

| # | Plan | Writer / reviewer | Plan lines | Rounds (plan + code) | Findings | High | Lines added |
|---|------|-------------------|-----------|----------------------|----------|------|-------------|
| 1 | `ac20` review rules | Claude / Codex | 70 | 3 + 2 | 23 | 1 | about 820 |
| 2 | `ac18` `ask -d` | Claude / Codex | 200 to 234 | 4 + 4 | 71 | 13 | 3,324 |
| 3 | `ac19` memory report | Claude / Codex | 179 to 248 | 5 + 3 | 80 or more | 18 or more | about 2,400 |
| 4 | `ac21` `ask -p` | Codex / Fable | 48 to 50 | 2 + 1 | 24 | 1 | 200 |
| 5 | `ac22` `-b REV` | Codex / Fable | 55 to 59 | 2 + 1 | 33 | 1 | about 470 |
| 6 | `ac23` `sweep` cleanup | Claude / Codex | 97 to 139 | 2 + 3 | not counted | 9 | 922 |
| 7 | `ac24` review questions | Codex / Opus | 43 to 55 | 2 + 1 | 16 | 0 | 57 |
| 8 | `ac25` `folder`, `answer` | Codex / Opus | 64 to 78 | 2 + 1 | 24 | 0 | 387 |
| 9 | `ac26` test fix | Codex / Opus | 26 to 42 | 1 + 1 | 11 | 0 | 49 |

Changes 1 to 5 ran before the review-loop rules. Changes 6 to 9 ran with them.

## What the trial showed

1. Two stops are enough. No change needed a third planned stop, and both stops were always reached.
2. A reviewer finds about ten things in every round, whoever writes and whoever reviews. More rounds do not
   reach zero. The cap on rounds is what ends a review, and it held every time.
3. Time follows the size and risk of the feature, not the effort on the plan. A long plan review did not
   empty the code review (`ac18`: 22 then 31 findings; `ac19`: 49 then 31).
4. No High finding in code was on the normal path. All twelve needed an odd setup, a race, or a foreign file.
   So the plan's boundary (Out Of Scope names what is not defended) decides how big a change gets.
5. With the boundary, a meaning for High, the cap, and narrow later rounds, Claude's change 6 took about 45
   minutes and five rounds. The like change before them (`ac18`) took hours and eight rounds.
6. A literal form works where a loose rule does not. `Awaiting Implement.` and the count example
   ("0 High, 2 Medium, 1 Low") were followed on first use. "Say what the reviewer found" was not.
7. A check enforces; a note only asks. The numbering line in `plan.md` worked in a test, but the blank-line
   rule sat unread in a file `gavel` does not name.
8. The handoff through a plan's Status section worked across sessions and across agent types.
9. Every release ran clean once `gavel` said that the release command makes the one commit.

## Why the early reviews ran long (the five causes, from 184 sorted findings)

1. High had no meaning. 28 of 41 High findings needed an odd setup or a race, and each one forced a round.
2. Every round reviewed everything again. 110 of 115 later findings repeated an earlier kind.
3. The plan review checked test wording. Weak tests were 54 of 126 plan findings; 3 of all 65 were High.
4. The plan set no boundary. Three families of findings returned 25 times.
5. Fixes patched the case, not the kind. 40 findings sat inside an earlier fix.

The review-loop rules of 2026-12-10 answer these five. One limit they keep: the caller decides whether a
finding falls in Out Of Scope, so the report must name each such finding.

## What stayed weak

- "Fix the kind of hole" missed twice in change 6: a sibling of a fixed High came back in the next round.
- Fixes add behavior during a build with no stop (three cases in changes 2 and 3). The scope rule works at a
  stop, not in the middle of the work.
- "Broken Summary promise" is as wide as the promise. A wide Summary makes many findings High.
- Tests that cannot fail still reach the reviewer in most code rounds.
- A plan reached `Awaiting Implement.` with open design in it (`ac25`), and the biggest choice of a plan sat
  in In Scope and not among the questions (`ac26`).
- Lists of choices get long (11, 9, 9 questions), because forced choices must be asked too.

## The two writers

- Claude writes more: longer plans that grow with each round, more code, longer reports. It brings choices and
  findings unasked. Its plans drew many High findings from Codex.
- Codex writes less: short plans that stay short, less code, short reports. It leaves out counts, findings,
  and choices unless a literal form or the Director asks. Its plans drew 0 or 1 High from Claude.
- The pairing is a confound. Codex as reviewer labels about 22 percent of findings High; Claude about 4.
  No run so far had the same reviewer for both writers.

## What it cost the Director

- Rework at a removed stop: once. In change 1 the agent settled the command's shape alone, and three review
  rounds were spent on a shape the Director then changed.
- Stops where the reply added nothing: two (a "may I build this part first" in change 1, and the `rel` stop
  for the Director's own `AGENTS.md` line in change 7).
- Wrong actions: a drafted bare commit (change 1), behavior added by fixes (changes 2 and 3), an edit by
  script (change 6), a reused idea number (change 8). All were reported by the agent or caught in review.

## Where the rules went

- Eleven chat-style rules moved to the Director's Claude and Codex preference files.
- Five review rules moved into `parle` (v0.23.0): labels, the meaning of High, unrequested choices, "can each
  test fail", and "answer every point". The report form (counts, one line per finding) lives in `parle guide`.
- What is left in `gavel` is workflow: roles, the two stops, the plan's shape, the review loop, the release.

## What gavel is today

- One file: `AGENTS.md`, 114 rules, 146 lines. No binary, no build script, no template of its own.
- `parle` under `gavel` still runs on Govna's files: `build.sh` (build, prep, release), the plan template,
  `govna/build-release.md`, `govna/development-guidelines.md`, the `plan.md` and `history.md` formats, and
  the canon sync that updates them. `gavel` names three of those files and skips their workflow rules.
- It also leans on `parle` for the review rules and on the preference files for chat style.
- So `gavel` is a cut-down Govna `AGENTS.md`. The trial tested that file, not a framework.

## Limits of this evidence

- One repository, one Director, two days, nine changes of very different size.
- The rules changed during the trial, so no two changes ran under the same contract.
- Writer and reviewer changed together, so the effect of each is not separated.

## Decisions for the Director

1. What `gavel` is. (a) A short contract inside Govna, shipped next to the full one and using the same
   files. (b) Its own framework, with its own build script and templates. (c) An experiment that stays in
   `parle`. Recommendation: (a). The trial shows the short file works because Govna's files and `parle`
   carry the rest.
2. Whether Govna's full contract takes the trial's review-loop rules: the boundary in Out Of Scope, the cap
   on rounds, narrow later rounds, and numbered choices. Recommendation: yes, as Govna ideas, one at a time.
3. Whether to run one clean comparison first: the same feature, both writers, one reviewer.
   Recommendation: only if decision 1 or 2 depends on which writer is better; they do not seem to.
4. Which weak spots to fix now (step 4). The notes are in `next-steps.md`.

## The Director's view (2026-12-11)

- "From having worked with govna since its inception I think gavel is most definitely an improvement, even if
  this trial only involved 8 changes in parle."
- The four decisions are being walked through one at a time. Each answer is recorded below.

## Decisions (2026-12-11)

1. What `gavel` is: its own slim framework, with its own build script and templates, built and proven in
   `parle`. After that, the Director decides whether it fully replaces Govna. The product name stays `govna`.
   No second repo first; the Director does not want a long exercise.
2. Govna's full contract takes no rules from the trial for now. The slim framework is the path.
3. No clean writer comparison.
4. The weak spots become one step of the slim-framework plan (`next-steps.md`).

The Director's own lessons from the trial are listed at the top of `next-steps.md`.
