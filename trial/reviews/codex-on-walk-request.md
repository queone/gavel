# Review the scenario walk and five proposals for cutting Govna's canon down to `gavel`

## Context

- Govna is a long agent contract plus the `govna` binary.
  `gavel` is its short form: `gavel-canon-AGENTS.md` (146 lines), plus `gavel-upkeep.md`.
- The subject is Govna's consumer canon, cut down to `gavel`.
  `parle` is one adopter of `gavel` and serves as evidence only.
- The Director's top rule: `gavel` exists to be a short form of Govna, so cutting rules and framework comes first.
  Keep or add a rule only for a real failure that would go unseen and that costs more than the rule.
  Prefer to accept the risk, or to let a script, `parle`, or the Director's own review catch the failure.
- The Director's four lessons from running `gavel` in `parle` (`next-steps.md` lines 12-18):
  1. Keep personal preferences out of the canon.
  2. Group rules by the work.
  3. Let a tool carry part of the canon.
     This includes proposing a new helper utility or a `build.sh` check that could replace rules.
  4. Agents that follow the canon cannot judge it fairly, so weigh each rule by evidence.
- The Director's scope answers:
  - Parents and children stay.
    Child rules go in one parent-only `govna/children.md`, with a trigger line in `AGENTS.md`.
    A child is added or dropped by hand.
  - `gavel` gets a DOC version of the contract.
  - Swift gets no utility-version rules.
  - Rust stays in scope.
- The Director decided not to fix Govna's script faults in Govna.
  Step 9 gives `gavel` its own `build.sh` later, and fixes them there.
- Six reviewers each reviewed part of Govna's canon: `batch-1.md` to `batch-6.md`.
  They followed `brief.md`.
- A seventh reviewer walked 42 scenarios against the combined calls: `scenario-walk.md`.
  The scenarios and their expected outcomes are in `scenarios.md`.
  The walk applied the shortness rule and the four lessons.
- `next-steps.md` holds the tracker.
  It has notes for step 5 (contract changes) and step 9 (script faults).
- The renders are Govna's files at canon v0.140.0, one folder per profile.
  `render_<profile>_build.sh` is each profile's script.
  Where a report cites `go-u/build.sh:N` or `doc/govna/release.md:N`, read `render_go-u_build.sh` or `render_doc_govna_release.md`.
  A report's `V<N>` is line N of `gavel-canon-AGENTS.md`.
- `parle` notes:
  - `parle-README.md` and `parle-guide.txt` describe the review tool.
  - Changing `parle` is the Director's call.

## My proposals to the Director

1. Resolve five conflicts between the batch reports, by the shortness rule:
   - Utility versions: cut the general lines, and keep only the Go and Rust declaration forms.
   - Where child releases live: `govna/children.md`.
   - Plain ASCII (line 11): move it out to the agents' preferences.
   - The `fit` check before prep: cut it.
     Every stack's prep checks the 80-byte message limit before it writes; I confirmed this.
   - The DOC validation line: use one wording, or none if the DOC build gains a check (T10).
2. Drop four step 5 notes, because the walk shows the scenario holds without them:
   - the forced-choice line;
   - narrowing the build skip;
   - `fit` before prep;
   - the failed-prep line.
3. Take the walk's fixes for its misses into the cut list as proposed contract diffs:
   - K1 and K3: one child trigger line outside the `## Govna Files` list, plus a word change to line 95.
   - R3 and R5: reword line 117 so the release runs only after `git status` and `git diff` show only the batch's changes.
   - A6, A9, and A10: merge lines 46 and 49, so only `Implement` sent as a command approves.
     Widen line 105 so that quoted or pasted command words are no command.
   - K5: drop batch 6's rewording of the orphan note, because the note must stay byte-exact.
   - U2 and A2: accept both as risks.
4. Of the `parle` features: add T13 now (an answer approves nothing), and T12 later (a round cap).
5. Merge everything into one cut list with line counts.
   Use the walk's further cuts, which bring `AGENTS.md` to about 129 lines.
   The reports' own calls gave about 162.

## What I want from you

Read-only. Judge the walk and my proposals by the shortness rule and the four lessons.

1. Name each walk verdict, fix, or further cut that is wrong.
   Check it against the renders, the scripts, and `gavel`'s text.
   Cite the file and line.
2. Name each proposal above that you would change, and say why.
3. Name further cuts the walk missed: rules, whole doc sections, or whole files.
   Cover the docs under `govna/` as well as `AGENTS.md`.
   Give each one's line count and the lesson that justifies it.
4. Judge the tool candidates (walk section 6).
   - Which ones save the most rules for their cost?
   - Which ones would add more framework than they remove?
   - What tool did the walk miss?
5. Name any real failure that the cuts would leave unseen, with a scenario.

Rank findings High, Medium, or Low, most severe first.
Keep the answer under about 250 lines.
