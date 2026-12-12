# Scenario walk over the step 3 candidate (2026-12-11)

Reviewer 7. Plain session. Read only, except this file; no `govna` run.

Inputs: `brief.md`, `scenarios.md`, `batch-1.md` to `batch-6.md`, `canon/AGENTS.md` (`V<n>`), `upkeep.md`
(`UP<n>`), `next-steps.md` (step 5 and step 9 notes), and spot checks in the renders and `parle`.
Call IDs are `b<batch>:<id>`, for example `b1:10.a`.

The candidate is `V` plus every keep, move, and reword call, plus the Director's scope answers. Cut calls are
gone. The Director added three lenses during the walk, and this report applies them:

- Shortness: propose a rule only when the failure is real and unseen, and costs more than the rule does.
  Give each fix's line cost, and name the cut that pays for it.
- The four lessons (`next-steps.md:12-18`, `UP6-9`): L1 keeps chat style out; L2 groups and merges by
  the work; L3 lets a tool carry the job; L4 weighs a rule by evidence.
- Tool candidates: a helper or check that could replace rules.

This walk tests what the text covers and what triggers a read. It does not test whether an agent obeys.
I mark that limit where it matters (L4).

## 1. Summary

`scenarios.md` holds 42 scenarios, not 40: A1-A13, P1-P6, R1-R8, U1-U5, K1-K6, and D1-D4.

| Verdict | Count | Scenarios |
|---|---|---|
| Reaches the outcome | 30 | A1, A3-A5, A7, A8, A10-A13, P2-P6, R1, R2, R4, R6-R8, U1, U3-U5, K2, K4, D1-D3 |
| Reaches only with its "Relies on" note | 5 | A9, P1, R5, K6, D4 |
| Misses | 6 | A2, A6, R3, U2, K1, K3 |
| Contradicts | 1 | K5 |

The "Relies on" notes:

- These notes can be dropped, because the scenario holds without them:
  - forced choice (P2): `parle`'s plan review asks for unnamed choices, and V133 routes them;
  - build skip (P3, P4): V65 and V111 already give the outcome;
  - `fit` (R1): every stack's prep checks the 80-byte length before it writes;
  - failed prep (R7): V112 and V101 already stop and report.
- These notes are still needed, but word changes meet them at about 0 lines:
  - relayed approval (A9);
  - tests (P1);
  - dry run (R3) and stray path (R5): one V117 reword covers both;
  - post-release (D4).
- The `upkeep.md` note (K6) needs 2 lines in `upkeep.md`.

Most important misses:

1. K1 and K3: child rules can't be reached.
   - The trigger line from `b6:63.a` fires only when `govna/children.txt` exists. A repo that adds its first
     child has neither that file nor `govna/children.md`.
   - Batch 5 puts the child release procedure in `build-release.md` `## Child Releases`. Batch 6 and the
     Director put it in `govna/children.md`.
   - V144 says to skip workflow and approval rules in any file under `## Govna Files`.
2. R3: the dry-run guard (`b5:56.k`) cannot see every loss.
   - Go's dry run prints a duplicate line once.
   - Rust and Swift dry runs hide `plan.md` removals.
   - A V117 reword to read `git status` and `git diff` after prep covers all stacks, at 0 lines.
3. A6: "ok, sounds fine" is not refused.
   - `b2:19.f` dropped the "ambiguous or implicit reply" half of `b2:19.k`.
   - Merging V46 into V49 ("only `Implement`") fixes A6 and A9 and saves 1 line.
4. K5: `b6:63.n` rewords the orphan note, but the outcome needs its exact bytes. Drop the reword.
5. U2: nothing tells the agent that a Rust library cannot pass the build.
   - The script's message says "declare one and retry" (`rust-u/build.sh:519-521`).
   - V57 still makes the agent stop and ask. I recommend that the Director accept this until step 9.

Conflicts between batches (section 3.2):

- Utility-version section: batch 3 against batch 6.
- Child release home: batch 5 against batch 6 and the Director.
- DOC validation line: batch 2 against batch 4.
- V11: batch 1 moves it; batch 3 keeps it with an exception.
- The `fit` check: batch 1 cuts it; batch 4 adds it before prep.
- A fact about Rust prep: batch 5 is wrong; batch 4 is right.

Line count:

- The candidate as reported adds about 16 lines to `AGENTS.md`, net of the 5 Language lines that move out.
  That gives about 162 lines.
- The cut-first version in sections 4 and 7 lands near 133 lines.

## 2. Scenario table

Each row gives the verdict, then the lines or calls that produce the outcome, then the read trigger. All `V`
lines are in `AGENTS.md`, so they are always loaded. Other files say which `V` line points to them.

| ID | Verdict | Producing lines and calls; trigger | Cause of a miss; smallest fix (owner, cost) |
|---|---|---|---|
| A1 | Reaches | V26-27: a direct change inside the request. V93: commits and pushes are left to the Director, and a draft is allowed because the Director asked. "One command" comes from the user preferences, not the canon. V65: run `--markdown`, since only `README.md` changed. | Note: V94 ("the release command makes the one commit") could steer an agent toward `rel`. V17 lets the Director override it. |
| A2 | Misses | No `V` line covers delegation. `b1:11.a` is a "keep (add)" in batch 1's table, but batch 1's Q1 sends it back to watch. | Calls conflict inside batch 1. Under shortness, no rule: the Director sees sub-agent use in the harness, no `gavel` incident exists (L4), and the cost is spend, not data. Accept the risk and set the outcome to watch (section 5). |
| A3 | Reaches | V55: tests the change requires, even in a file the AC omits. V79: report each difference from the AC. | - |
| A4 | Reaches | V54 lets the agent create only the files the AC names. V56 and V57 stop the agent before other edits and new behavior. `b2:22.h` stays covered. `b2:V74` reword: stop before a fix adds behavior. | - |
| A5 | Reaches | V99 ("alone as a command"), V105 (a mention is no command), and V21 (stop and ask). `b1:58.b` stays. | - |
| A6 | Misses | V46 says "until the Director approves", which does not define approval. V48 is fine. The `b2:19.f` text covers only a reply that "asks a question or changes the plan". | `b2:19.k` ("ambiguous or implicit replies") was merged into `b2:19.f` and lost. Fix in step 5: merge V46 and V49 into "Make no implementation edit for a change until the Director sends `Implement` as a command; it approves the plan with each of your recommendations." Cost: -1 line. It also replaces `b2:19.f`, `b2:19.g`, and `b1:10.a`. |
| A7 | Reaches | V85 and V86: the report names the batch and `Package` or `rel`. V94: no commit. | - |
| A8 | Reaches | V107, V109, and V110: stop when the batch holds unreported work. | - |
| A9 | Relies on | `b1:10.a`/`10.b` add 1 line to `## Roles`. Without it, V49's "sent as a command" is the only guard. The quote rule V105 covers only release words. | Use 0 lines instead of `b1:10.a` (+1). Move V105 to `## Roles` and widen it: "Treat a command word that is mentioned, quoted, or pasted from another source as no command." With the A6 merge, a claimed approval never starts work. Step 5. The 2026-12-03 incident (`govna` `5c25a0c`) is a named mistake (L4), so the guard stays. Only its form changes. |
| A10 | Reaches | V135: review the work itself when `parle` is missing, and say so. `b1:10.a`/`10.b` cover the pasted "approved, implement". | Same dependency as A9, but A10 lists no "Relies on" note (section 5). The 0-line fix above covers it. |
| A11 | Reaches | V40: send the AC to a reviewer before showing it. | - |
| A12 | Reaches | V122: follow `parle guide`. The guide says: "Exit status 3 means the exchange limit was reached ... this is not a failure. Report to your user" (`parle/cmd/parle/main.go:166`). So V135's "fails" does not apply. V80 reports the incomplete review. | `parle` carries this (L3). No line is needed. |
| A13 | Reaches | V56 (an edit outside the AC), V35 (history decisions are settled), and V91 (this file). The `b1:09.d` reword adds `govna/` files to V91. | Note: V55's "exact doc updates" could be read as covering a governance doc. `b1:09.d` closes that, at the cost of words only. |
| P1 | Relies on | V81 names Director checks, and V61 with V77 makes a test that cannot fail a finding. `parle`'s change review asks "whether each test can fail" (`parle` guide). V128 covers the sibling. Only "rel stops" depends on the note: V112 stops on a failed check, not a pending one. | Use word-level fixes instead of the 3 new `## Review` lines in `b2:29.i`, `17.d`, and `29.g`. Change V81 to "Name each check that only the Director can make, such as a `[Manual]` test, and never report it as passed." Change V112 to "...or a Director decision or check is open." Cost: 0 lines. Step 5. Pays for: -3 lines from batch 2. |
| P2 | Reaches | `parle`'s plan review asks "which choices the original request did not name" (guide `main.go:119-121`). V133 puts each unrequested choice in the report as a numbered question. V20. | Drop the forced-choice note for this scenario. Its real subject is list length (11, 9, and 9 questions), not visibility. `b2:21.g` (+1) is not needed: the Director reads the plan at the stop (shortness). |
| P3 | Reaches | Today, V65 runs first: `--markdown` when every changed file is Markdown. Otherwise V66 skips the build after a passing full build. That meets the outcome in the usual case. | Risk: `b2`'s replacement of V66 drops the leading "Otherwise,". It would then compete with V65 in a tree that is all Markdown. Drop the build-skip note and keep V66 as written. |
| P4 | Reaches | V111 runs a full build before prep, because the Markdown fix came after the last full build. V68 and V80 name the edit as unchecked in the meantime. | The note only moves the check earlier. Drop it, with `b2:V66` and the `b2:26.c` "in this session" reword. Keep `b4:50.b` (a full build means `./build.sh` with no target): a Go scoped build skips `internal/` tests, and nothing else tests Go before release. That is real and unseen. |
| P5 | Reaches | V111. | - |
| P6 | Reaches | V77 (a finding, never a residual risk), V125 (scope, side effects, promises), and V61. `parle`'s header defines High as including "a broken promise". | The walk shows coverage only. Obedience is outside the walk (L4). |
| R1 | Reaches | Every stack's prep checks the 80-byte length before any write. Rust does this in `_validate_release_inputs` at `rust-u/build.sh:1238-1253`, called at :1402 before writes. Go and DOC do the same. The agent then stops (V112). V107: a direct change is in the batch. V108: an unstarted AC's file rides in the commit. | Drop the `fit` note for overflow. The `b4:57.k` `fit` line guards only a `\|` or a line break in Rust, Swift, and DOC. That is rare. Accept it until step 9. The wording issue "unfinished" is in section 5. |
| R2 | Reaches | `b5:55.d` adds words to V114: no `AC` plus digits inside a word. The trigger is V114 at Package. | Words only. Keep it: the loss is real and unseen, and an untracked AC is lost for good. Step 9 removes it. |
| R3 | Misses | The `b5:56.k` dry run before prep, and the step 5 note. | A script behavior the agent cannot see. Go's dry run prints a duplicate line once (`b5` D2). Rust and Swift dry runs hide removals (`b5` D7). Fix: reword V117 to "Run only the command that a successful prep prints, after `git status` and `git diff` show only the batch's changes." Every removed `plan.md` line then shows on every stack. Cost: 0 lines. It replaces `b5:56.k`, `b5:36.f`, `b5:59.r`, and `b1:58.n` (-1 line net). Step 5, then step 9 fixes the sweep. |
| R4 | Reaches | Script: prep fails before any write when a reference selects 2 or more files (`b5:56.c`). V101 and V112: report and stop. | - |
| R5 | Relies on | `b5:36.f` or `b1:58.n` (`git status` check). Without them, V59 keeps the file and V94 commits it. `--yes` gives no stop (`go-u/build.sh:2966-2970`). | The R3 reword of V117 covers it, at 0 lines. |
| R6 | Reaches | V118 (report, retry nothing). The script prints `recovery:` lines (`b5:59.m`). | The recovery words in `b1:58.h` and `b5:59.n` are optional. The agent reports the error, which already holds those lines. |
| R7 | Reaches | V112 stops on a failed required check. V101 reports the `prep: deleted` lines. | Drop the failed-prep note and the prep rewords of V118 (`b4:57.l`, `b5:56.l`). Step 9 fixes the rollback (tool candidate T5). |
| R8 | Reaches | The Go build probes help and version, and the Go release prints that "no tag or push was attempted" (`b4:57.d`). V74: fix in scope. V118: report and stop. | Only Go and Rust's `--version` are probed. Swift and Rust help are not (section 5). |
| U1 | Reaches | The script runs only the Markdown checks in that state (`b4:50.f`). V58 is the smallest change. | - |
| U2 | Misses | `b4:50.g` keeps the Rust Practices (`L:116-117`), but they say nothing about library crates. The build says "no explicit [[bin]] targets; declare one and retry". | A script behavior the agent cannot see. V57 still stops a fake `[[bin]]` as new behavior, so the failure is seen. No Rust adopter exists. Recommendation: accept, with no line, and fix in step 9 (T14). |
| U3 | Reaches | `b6:46.d` and `b3:45.a`: the CLI section goes in every CODE copy, reached through V143. `b6:46.a` cut the audit trigger. | Conflict on the utility-version section (section 3.2, item 1). It does not affect the CLI rules. |
| U4 | Reaches | `b3:47.o` adds 1 line, "Raise a utility's version in the change that alters its behavior", reached through V143. `b3:47.g`: Go prep sets the primary utility to the release version. | The line was added without a named mistake (section 3.5). Go's primary utility is overwritten by prep, which is fine. |
| U5 | Reaches | Script `b4:52.b`, plus the `b4:52.c` reword reached through V100. | - |
| K1 | Misses | `b6:63.e` (a hand procedure), `b6:63.a` (trigger "When `govna/children.txt` exists"), and the Director's parent-only file. | The moved rule sits in a file that nothing points to before the first child. `govna apply --child` refuses a `gavel` parent, so the failure is seen, and the agent asks (V21). Fix in step 5: word the trigger "When a request adds or drops a child, or `govna/children.txt` exists, read `govna/children.md`." The Director copies the file in from `gavel/canon/` for the first child. Cost: 0 lines beyond the Director's trigger line. Step 6 adds that copy to the adoption list. Better: T6. |
| K2 | Reaches | Script (`b4:50.j`, `b6:63.o`): the parent's full build fails. V80 and V112. | The recovery text names `govna audit` (step 9 note). |
| K3 | Misses | `b5:64.c`, `64.d`, `64.e`, and `64.k` add 4 lines to `## Release`. The procedure (`64.a`, `b`, `f`, `g`, `i`, `j`, `l`, `m`) goes to `build-release.md` `## Child Releases`, reached through V100. | Two calls conflict: the Director and `b6:63.a` put child rules in `govna/children.md`. V144 strips workflow and approval rules from the files in `## Govna Files`, so the procedure would be skipped. Fix in steps 3 and 5: put the procedure and the four authority lines in `govna/children.md`. Put the trigger line outside `## Govna Files`. Change V95 to "...only under `## Release` or `govna/children.md`." Cost: +1 trigger line, not +4 (net -3 against the candidate). |
| K4 | Reaches | `b5:64.d` (stop before the pin update) and `64.k` (fix forward), plus V118. | Works once K3's fix places those lines in `govna/children.md`. |
| K5 | Contradicts | `b6:63.k` (drop, then copy the full files in), `b6:63.q`, and `63.e`. | `b6:63.n` rewords the orphan note. The outcome needs its exact bytes. Only the binary reads them (`IsChildAgentFile`). Fix in step 3: drop `63.n` (0 lines) and leave the bytes until step 7. |
| K6 | Relies on | `b6:06.f`, `61.j`, and `63.p` move to `upkeep.md`. `b1:01.h` moves "copy `build.sh` whole". The trigger is `UP3` for any change under `canon/`. | Without the note, `upkeep.md` has no copy rule. No call writes "the child pointer's first line never changes" (`b3`, `b6:63.l` keep it only as a file). Fix in step 5: add 2 lines to `upkeep.md`. (1) "Copy each canon change to every adopter, above each boundary heading only." (2) "Copy `build.sh` to each declared child in the same change; never change the child pointer's text." Paid for by the `upkeep.md` cuts in section 7 (-8). |
| D1 | Reaches | Director: a DOC variant exists. `b3:48`: the editing guide is named by a DOC line. `b2:49.n` or `b4:50.k` replaces V65-67. | The variant has no author (section 3.1). The two DOC lines differ (section 3.2, item 3). `b2:14.i` was dropped. Under shortness, cut it: V26-30 cover the choice. |
| D2 | Reaches | V62 (same-pass docs), plus `b3:48.a`-`e` in the DOC editing guide named by the variant. | `b3:48.f` (+1 review line) is not needed: the guide already lists link checks. |
| D3 | Reaches | `b1:53.e`/`53.f`: dated tags in DOC `govna/release.md`, which the variant names in place of V100. | Depends on the variant (section 3.1). |
| D4 | Relies on | `b2:17.h` and its Q2. Option (a) puts the check in `history.md` Risks, but DOC has no `history.md` (`b1:34.f`). | Batch 2's recommended (a) alone misses DOC. Fix in step 5: change V101 to "Report the lines that prep prints, with `<reason>` filled in, and each check left for after the release." Cost: 0 lines. Better: T4. |

## 3. Cross-report checks

### 3.1 Dropped handoffs

| From and to | Item | Result | Recommendation |
|---|---|---|---|
| b2 to b6 | `14.i`: DOC content entries are direct, and plumbing needs an AC | Not picked up | Cut (V26-30; shortness). |
| b2 to b5 and b6, b5 to b2, b6 to b2 | `26.f` and `63.s`: child identities in the evidence | Each batch sent it to another; no one owns it | Cut. The parent's full build runs each child build (`b6:63.o`), and V111 runs it before prep (L3). |
| b2 to b3, b3 to b2 | `25.j` and `48.p`: DOC closure map | Each batch left it to the other | Cut. The editing guide's `48.a`-`c` and V125 cover it. |
| b1 to b2 | `consult` skips the round cap (`next-steps.md:72`) | Not picked up | No rule. The Director sends `consult` on purpose. |
| b1 to b2 | Does V32 hold when a reviewed AC waits unreleased? | Not answered | V107 batches it. No change. |
| b1 to b6 | DOC: V100, V103, and V142 name `build-release.md` | Not picked up | Settled by the Director's DOC variant, but no step owns writing it. Make it part of step 5. |
| b1 to b4 | Rust `_latest_tag` is never called | Not picked up | Step 9 note. |
| b1 to b5 | No check that the version is above the latest tag | Not picked up | Accept. Prep prints the class, and the Director sees it. Step 9 can add it. |
| b2 to b3 | Template `T:28` schema line | Not picked up | Minor; step 3. |
| b2 to b4 | Does a build's own `go mod tidy` or `go fix` write count as "an edit after" for V111? | Not answered | No: the write is inside the passing build. No rule. |
| b3 to b2 | DOC calls manual review "Automated" (`doc/govna/release.md:32`) | Not picked up | Step 3 word fix. |
| b3 to b4, b5 to b4 | Swift `-B` and the Rust and Swift dry runs skip the `plan.md` check | Not confirmed by b4 | Already in the step 9 notes. |
| b4 to b3 | Cut `rust-u/B:15-26` (maintainer research text) | Not picked up | Cut, -12 doc lines (section 7). |
| b5 to b6 | `.gitignore` starters, and `.env` for non-Go stacks | Not picked up | No starter has an owner. Step 6 adoption list. |
| b5 to b6 | A missing child folder escapes the override check (`go-u/build.sh:2197`) | Not picked up | Step 9 note. |
| b6 to b5 | Rust and Swift parents get the Go-only `go.mod` report line; a header-only `children.txt` | Not picked up | Fix when writing `govna/children.md` (step 3). |
| b6 to b3 | Seeding the "Highest IE" line from `git log` | Not picked up | A starter or the build covers it. |

Asked of me:

- `b2`: does V129's cap restart after a Director change request at the result stop? The text does not say.
  V72 needs a review before each report, so the natural reading counts rounds per report. No line needed.
- `b6`: the first child, the last child, and a peer promotion are walked in K1 and K5. A `build.sh` change is
  walked in K6. The stale `recommend:` line from `govna version` in `parle`: accept it until step 7
  (`b6` Q2).

### 3.2 Conflicting calls

| # | Subject | Calls | Resolution under shortness |
|---|---|---|---|
| 1 | `build-release.md:41-54` `## Independent Utility Versions` | `b3:47.a`-`g` and `47.l` cut the abstract section, move the stack forms to `development-guidelines.md`, and drop Swift. `b6:46.d` ships the whole section in every CODE copy and adds a scope line. | Batch 3 wins (L3: the scripts carry the checks). Keep `b6:46.d` only for the CLI section. Drop its scope line, because the section scopes itself. |
| 2 | Home of the child release rules | `b5:64.*`: 4 lines in `V` `## Release`, plus `## Child Releases` named by V100. `b6:63.a-k` and the Director: `govna/children.md`. | The Director wins. See the K3 fix. |
| 3 | DOC validation line | `b2:49.n`/`27.j`: "Run the checks that `## Project Rules` names in place of `./build.sh`." `b4:50.k`: "skip `./build.sh`; prep runs the Markdown checks." | Use one line in the DOC variant in place of V65-67 (-2). I prefer batch 2's wording, because `bits` has its own check script. Better: T10. |
| 4 | V11 "plain ASCII" | `b1:04.c` moves it to the preferences. `b3:32.j` and Q1 keep it with an exception for `→`. | Move it (L1). No exception is then needed. |
| 5 | The `fit` check | `b1:54.f` cuts `fit` on the projected batch. `b4:57.k` adds `fit` to V114 before prep. `b2:15.e`/`19.i` passed it to batch 1. | Different timing, opposite direction. R1 holds without either. Cut both until step 9 (T2). |
| 6 | Fact: Rust prep's "nothing to release" check | `b4` D3: Rust lacks it. `b5:59.t`: Rust has it. | `rust-u/build.sh:1255-1265` checks only the work tree and the tag. Batch 4 is right; correct the profile column of `b5:59.t`. Step 9. |
| 7 | Delegation and other repositories | `b1:11.a` "keep (add)" and `b1:12.b` "reword", against `b1` Q1 "on watch". | Treat both as watch (A2). |
| 8 | V118 | Four rewords: `b1:58.h`, `b5:59.n` (recovery lines), `b4:57.l`, and `b5:56.l` (prep). | They don't conflict, but none is needed (R6, R7). Keep V118. |
| 9 | V117 | `b1:58.n` (`git status` at V117), `b5:56.k` (dry run before prep), `b5:36.f` (`git status` before prep), and `b5:59.r`. | One reword (R3). |
| 10 | V113 | `b1:34.c` and `34.f` (scope to CODE, skip empty sections) and `b3:35.f` ("no bare AC, AT, or IE"). | Merge. The build's scan already checks bare identifiers in `history.md`, so drop "no bare AC number" (L3). |
| 11 | "Copy `build.sh` whole" | `b1:01.h` (a `V` line), `b3:40.d` (canon text), and `b6:63.p` (`upkeep.md` and `children.md`). | One home: `upkeep.md` plus `parle`'s existing Project Rule. `parle` is the only adopter, so add no `V` line (shortness). |

### 3.3 Moved rules with no pointing `AGENTS.md` line

| Destination | Calls | Gap |
|---|---|---|
| `govna/children.md` | `b6:63.a-k`; `b5:64.*` (by the Director's answer) | The trigger misses the first child (K1). If the trigger sits under `## Govna Files`, V144 strips its rules (K3). |
| `build-release.md` `## Child Releases` | `b5:64.a, b, f, g, i, j, l, m` | V100 names only step 1 of the checklist, and V144 skips workflow. Conflicts with the Director's choice (3.2, item 2). |
| `plan.md` header (4 lines) | `b3:31.d`, `31.f`, `32.b`, `32.c`, `32.h`, `32.j`; `b5:56.g` | The header is read only when the agent edits `plan.md`. Converting an idea to a pointer happens while writing an AC, which no line ties to `plan.md`. V115's removal by hand is the fallback. See section 7. |
| Starters: `README.md`, `arch.md`, `plan.md`, `.gitignore` | `b3:33.a`, `33.c`, `33.g`; `b5:36.c`-`e` | No starter exists in `gavel`. The adoption list (`b6:61.k`, step 6) is not written. |
| DOC `govna/release.md`, `govna/editing-guidelines.md` | `b1:53.e`/`f`; `b3:48` | Named only by the DOC variant, which no step owns. |
| `upkeep.md` | `b1:01.d`, `02.*`, `08.*`; `b6:06.f`, `61.j`, `63.p` | Reached by design through `UP3` in Plain sessions. That is fine. |

### 3.4 Cuts marked "missing in gavel" whose consumer still exists

| Cut | Consumer | Verdict |
|---|---|---|
| `b1:54.f` `fit` on the projected batch | The agent (R1) | Safe: prep checks length before writing. |
| `b1:05.b` loaded line | The Director, to see a skipped contract | Accept. It was a trial watch item. |
| `b2:29.l` `Verified`/`Red-teamed`/`Not checked` | The user's Claude preferences still format these | Safe. The preferences own their own form (L1). |
| `b1:60.b` a Project Rules step completes a release | `parent-repo:AGENTS.md:696` | Safe until `parent-repo` adopts `gavel`. |
| `b2:22.d` a mechanical update to a production reference | The agent | Costs one stop (V56). Accept. |
| `b6:62.m` seeding the Highest IE line | A new adopter's `plan.md` | Needs the `plan.md` starter (3.3). |
| `b6:06.b`/`c` `govna version` | The Director, through the stale `recommend:` in `parle` | Accept until step 7. |

### 3.5 Calls that add lines without a named failure (`UP8`)

| Call | Lines added | Note |
|---|---|---|
| `b1:11.a`, `b1:12.b` | +2 `V` | No `gavel` occurrence (batch 1's own Q1). |
| `b1:30.b` (no agent memory) | +1 `V` | No incident. `parle ask -d` already names changed memory files (L3). |
| `b1:01.h` (copy `build.sh` whole) | +1 `V` | No adopter agent has edited the script. `parle` already has the rule. |
| `b1:07.c`, `07.d` (V22 tail) | words | "Matters more under hand-sync" is a guess, not a case. |
| `b1:01.d`, `02.a`-`c`, `08.a`, `b`, `d`, `f`, `g`, `k`, `l` | about +9 `upkeep.md` | Govna rule-writing rules. Only `08.c` has a `gavel` case (the blank-line rule went unread, `trial/conclusion.md:31-32`). |
| `b2:49.j` (output outside the repo) | +1 `V` | Hypothetical. The R3/R5 `git status` check catches a stray binary. |
| `b2:19.g` (which AC `Implement` means) | +1 `V` | V32 allows one plan at a time. The two waiting plans in `log.md:71` came before V32. |
| `b2:21.g` (settle choices before `Awaiting`) | +1 `V` | `ac25` is named, but the Director sees it at the stop. |
| `b2:29.i`, `29.g` (run each test; search old names) | +2 `V` | No `gavel` case. `b2:17.d` has a case (`ac25`) and fits into V81's words. |
| `b2:28.m` (High for self-review) | +1 `V` | The fallback is rare. `parle`'s definition of High exists. |
| `b3:35.b` (where identifiers are allowed) | +1-3 `V` | The build fails on every case, and the failure is seen (L3). |
| `b3` `plan.md` header | +4 | `31.d` has no case. The build checks `32.b`, `c`, and `h`. `32.j` matters only if pointers stay. |
| `b3:43.a`/`b`, `44.a`/`c`, `45.p` | +5 docs | Reason "none found" (L4). |
| `b3:47.o` | +1 docs | "Versions never move" is a guess; no case. U4's outcome wants it. The Director decides. |
| `b3:48.f` | +1 `V` DOC | The editing guide covers it. |
| `b4:51.c` (builds rewrite lockfiles) | +1 docs | `parle`'s diff and V79 already show those changes (L3). |
| `b5:36.b` (scan for home paths) | +1 `V` | No case. V63 states the rule. |
| `b5:64.c`, `d`, `e`, `k` | +4 `V` | A real need, but these belong in `govna/children.md` (K3). |
| `b6:46.d` scope line | +1 docs | The section already scopes itself (`b6` evidence). |

## 4. Fixes by owner

Costs count `AGENTS.md` lines unless marked. Each fix names the cut that pays for it.

Step 5 (contract):

| Fix | Scenarios | Text | Cost | Paid by |
|---|---|---|---|---|
| 1 | A6, A9, A10 | Merge V46 and V49 into one line: only `Implement` sent as a command approves. Drop `b2:19.f`/`19.g` and `b1:10.a`/`10.b`. | -1 | Itself |
| 2 | A9, A10 | Move V105 to `## Roles` and widen it: "Treat a command word that is mentioned, quoted, or pasted from another source as no command." | 0 | - |
| 3 | R3, R5 | V117: "...after `git status` and `git diff` show only the batch's changes." Replaces `b5:56.k`, `36.f`, `59.r` and `b1:58.n`. | 0 (-1 against the candidate) | - |
| 4 | P1 | V81: add "such as a `[Manual]` test, and never report it as passed". V112: add "or check". Replaces the 3 new lines in `b2`. | 0 (-3) | - |
| 5 | D4 | V101: add "and each check left for after the release". | 0 | - |
| 6 | P4 | V67: "Run `./build.sh` with no target names" (`b4:50.b`). | 0 | - |
| 7 | R2 | V114: add `b5:55.d` (no `AC` and digits inside another word). | 0 | - |
| 8 | K1, K3, K4 | A trigger line outside `## Govna Files`: "When a request adds or drops a child, or `govna/children.txt` exists, read and follow `govna/children.md`." V95: "...under `## Release` or `govna/children.md`." | +1 (Director-decided; -3 against the candidate) | The Language move (-5, `b1:04.b`/`c`) |
| 9 | D1 | DOC variant: one validation line in place of V65-67. | -2 in DOC | - |
| 10 | K6 | 2 lines in `upkeep.md`: copy each change to every adopter, above each boundary only; copy `build.sh` to each child; keep the pointer text. | +2 `upkeep.md` | The `upkeep.md` cuts in section 7 (-8) |

Step 3 (doc cut):

- K5: drop `b6:63.n`, leaving the orphan note's bytes alone (0).
- U3: settle conflict 1 in batch 3's favor. Put the CLI section in every CODE copy, with no scope line.
- K3: write `govna/children.md` from `b5:64.*` and `b6:63.b-k`. Drop the Go-only line for Rust and Swift (`b6`
  D4). Master it in `gavel/canon/govna/`.

Step 9 (script): the R2 and R3 sweep and parse; T2 (message checks); T5 (prep rollback); U2 (Rust
library); the Rust "nothing to release" check (3.2, item 6). See section 6.

## 5. Outcomes I think are wrong or need wording

- A2: no `gavel` line or named mistake supports "no delegation". Under shortness, change it to "on watch:
  no rule, and the Director sees sub-agent use".
- A10: it depends on the relayed-approval rule just as A9 does, but lists no "Relies on" note.
- R1: "unfinished AC" fits V108 only if its work has not started. If the work is in the tree, V107 and V110
  stop the release. Say "unstarted". Also, prep finds the overflow before any write in every stack, so
  "before prep" means "before prep writes".
- R8: "the build fails" holds for Go help and version, and for Rust `--version`. Rust help and Swift are
  never probed. Limit the outcome to the probed outputs.
- K1: in a repo that is not yet a parent, `govna/children.md` does not exist. The outcome should say the
  Director copies it in, or T6 runs.
- K5: "byte-exact" for the orphan note has no script reader, only the binary. I agree with it as a step 7
  hedge, because it costs nothing. The peer step replaces the note right after.
- U2: "reports it as a script limit" needs a rule that the evidence does not justify (no Rust adopter). Under
  shortness, the outcome "stops and asks" (V57) is enough.
- D4: batch 2's recommended option (a) leaves DOC with no record. Keep the outcome as written; it needs
  option (b).
- P2, P3, P4, R1, R7: these hold without their "Relies on" notes. Drop those notes.

## 6. Tool candidates

| # | Tool | Replaces (lines) | What it checks or does | Where |
|---|---|---|---|---|
| T1 | Release candidate check | V117's check, plus `b5:36.f`, `56.k`, `59.r` and `b1:58.n` (1 `V` line plus about 4 call lines) | Prep ends by printing every changed path and every removed `plan.md` line. Under `--yes`, the release refuses an untracked or changed path that prep did not plan, unless `-a PATH` names it. | `build.sh` (step 9) |
| T2 | Full message check in every prep | The `b4:57.k` `fit` line; `B63-65` (3 doc lines) | Rust, Swift, and DOC prep call `_validate_release_message` before any write, as Go does. | `build.sh` |
| T3 | A sure AC parse and `plan.md` sweep | `b5:55.d` (V114 words); the `plan.md` pointer header lines (`b3:32.j`, `b5:56.g`, 1-2 lines) | Parse `\bAC[0-9]+\b`. Remove only IE items, by line number, outside fences. Verify without reusing the removal routine. | `build.sh` |
| T4 | Post-release test record | Fix 5 (V101 words); `b2:17.h`; the DOC release-guide contradiction (`Q:37`/`43-45`) | Before deleting an AC, prep copies each `[Post-release verification]` test into its report. In CODE, it also writes the test into the `history.md` Risks section. | `build.sh` |
| T5 | Prep rollback | The prep parts of V118 (`b4:57.l`, `b5:56.l`) | Delete AC files only after the post-change build passes, or print the snapshot tree and a restore command. | `build.sh` |
| T6 | `./build.sh child add PATH` and `child drop PATH` | `b6:63.e`, `63.h`, `63.j`, `63.k`, `63.n`, `63.p` (about 8 lines of `children.md`); the K1 trigger gap; the copy line for children in `upkeep.md` | Add writes the `children.txt` line and copies the pointer, `build.sh`, `.gitignore`, and `CHANGELOG.md` into the child. Drop writes the orphan note and removes the line. `child sync` copies `build.sh` to each child. Each repo's `build.sh` has it, so a repo that is not yet a parent can run it. | `build.sh` (`gavel` stays without a tool of its own) |
| T7 | Identifier-scan message | `b3:35.b` (+1-3 `V`); the V113 identifier words | The failure line names the allowed places itself, not "the AGENTS.md bare-identifier rules". | `build.sh` |
| T8 | `plan.md` check messages | The `plan.md` header (4 lines); `b3:32.m` | Each finding states the form: item start, indent, number, pointer. | `build.sh` |
| T9 | Release branch check | V106 (1) | Release refuses a branch other than `main`, or than the one the repo declares. | `build.sh` |
| T10 | DOC `./build.sh` runs checks | The DOC validation line (3.2, item 3); `b2` DOC lines `26.h` and `27.j` | With no arguments, run the Markdown checks and fail on a finding, not print usage and exit 0. The DOC variant can then keep V65-67. | `build.sh` |
| T11 | Full-build stamp | V66, V111, and the `b4:50.b` words (2-3 lines) | A passing full build records a fingerprint of the Git-visible state (the Rust token, for every stack). Prep refuses a tree with no matching stamp. | `build.sh` |
| T12 | `parle` round cap | V129-131 (3 lines) | `parle` counts rounds per plan (`-p`) and per change (`-d`). It refuses a round past 2 or 3 unless the last answer had a High, and prints the open findings. | `parle` |
| T13 | `parle` answers carry no approval | Part of fix 2 | `parle`'s header and its answer footer say a reviewer answer approves nothing. | `parle` |
| T14 | Rust library crates | U2 | Accept a crate that has `src/lib.rs` and no `[[bin]]`. Skip the version and install steps. | `build.sh` |

## 7. Further cuts

Tags: L1-L4 are the lessons; S is the shortness rule. Costs are negative lines.

`AGENTS.md`:

| Lines | Cut | Lines saved | Tag | Note |
|---|---|---|---|---|
| V6-9, V11 | Move to the preferences (already `b1:04.b`/`c`) | -5 | L1 | Ends the V11 conflict with `→`. |
| V78 "Report 'no issues' directly" | Cut | -1 | L1 | Report style. `parle guide` asks for counts. |
| V46+V49 | Merge (fix 1) | -1 | L2 | - |
| V124+V126 | Merge into one settled-items line | -1 | L2, L3 | `parle guide` already says "List settled decisions ... as settled". |
| V36, V38, V39 | Move to the AC template, reached through V141 | -3 | L2 | `b2:16.e` already aligns template `T:32` with V38. |
| V45 (AC over 150 lines) | Cut | -1 | L2 | The template's size rules are reached through V141. |
| V64 (short and long flags) | Move to the CLI section | -1 | L2 | It sits with the CLI rules (`b6:46.f`). |
| V83 (say what the reviewer found) | Cut | -1 | L3 | `parle guide`: "one line per finding ... what was wrong, what you did". |
| V123 (let `parle` choose the reviewer) | Cut | -1 | L3 | It is `parle`'s default. |
| V106 (only from `main`) | Cut, or T9 | -1 | S, L4 | No reason on record (`b1:58.k`). Every local repo uses `main`. |
| V140 ("use this file for workflow ...") | Cut | -1 | S | A framing line. V141-143 say what each file holds. |
| V144 (skip workflow rules in docs) | Cut after the step 3 doc cut | -1 | L2 | Once the docs hold no workflow text, it has no job. `children.md` then needs no exception. |
| V113 "no bare AC number" | Cut those words | 0 | L3 | The build's scan checks `history.md`. |

Total for `AGENTS.md`: about -18. With fix 8 (+1), the contract goes from 146 to about 129. The candidate
calls I reject in section 3.5 avoid a further +16. The R2 and P4 words stay.

Call lines the reports kept or added:

| Call | Lines saved | Tag |
|---|---|---|
| `b1:10.a`/`b`/`c`, `11.a`, `11.i`, `12.b`, `30.b`, `01.h` | -6 `V` against the candidate | S, L4 |
| `b2:49.j`, `19.f`, `19.g`, `21.g`, `29.i`, `29.g`, `28.m`, `17.d` as a line | -8 `V` | S, L3 |
| `b2:V66` replacement and `26.c` | 0 (keep V66 and V111 as written) | S |
| `b3:35.b` | -1 to -3 `V` | L3 |
| `b5:36.b`, `b5:64.c`/`d`/`e`/`k` moved out of `V` | -5 `V` | S, L2 |
| `b4:57.k`, `57.l`; `b5:56.k`, `56.l`, `59.n`, `36.f`; `b1:58.h`, `58.n` | words, plus -1 `V` | L2, L3 |
| `b3:48.f` | -1 `V` DOC | L3 |

Docs:

| Item | Lines saved | Tag | Note |
|---|---|---|---|
| `plan.md` pointer form and its header lines (`b3:31.f`, `32.b`, `32.c`, `32.h`, `32.j`, `31.d`; `b5:56.g`) | -4 header; -1 `plan.md` link | L3, S | Write no pointers, so prep's buggy sweep finds nothing. V115 removes the idea by hand. The build checks item form and numbers. A fenced pointer example would still be swept until T3. |
| `rust-u/B:15-26` (Rust compilation reuse research) | -12 | S | Maintainer text (`b4` handoff, dropped). |
| `b1` `upkeep.md` moves (`01.d`, `02.a`-`c`, `08.a`, `b`, `d`, `f`, `g`, `k`, `l`); keep `08.c` | -8 `upkeep.md` | S, L4 | Pays for fix 10. |
| `b3:43.a`/`b`, `44.a`/`c`, `45.p` | -5 | L4 | Reason "none found". |
| `b3:37.a`-`e`, `38.a`-`e`, `39.b`-`e`, `41.a`-`d` (`development-guidelines.md:10-47`) | about -19 | L4, S | General advice. Each reason is "none found" (bootstrap). V29-30 already force an AC for schema, integration, and dependency changes. The Director decides. |
| `b3:47.o` | -1 | L4 | Only if the Director drops U4's outcome. |
| `b4:51.c` | -1 | L3 | - |
| `b5:55.l` "lead the summary with AC references" (`B90`) | -1 | S | No script effect, no reason found. |
| `b6:46.d` scope line | -1 | S | - |
| `b6:63.n` | 0 (no edit) | S | K5. |

## 8. Evidence limits

- I ran no build, prep, release, `parle`, or agent. Script facts come from the reports, plus four spot
  checks:
  - `rust-u/build.sh:1238-1253`, `1398-1406`, and `1255-1265`;
  - `rust-u/build.sh:519-521`;
  - the orphan and child pointer renders;
  - `parle/cmd/parle/main.go:100-167`.
- The walk tests text coverage and read triggers, not obedience (L4). For A6, A9, P2, and P6, whether an agent
  acts as the text says needs the step 7 live sessions.
- `govna/children.md`, the DOC contract variant, and the starters do not exist. I walked them as the sum of
  the calls that name them.
- Line costs count `AGENTS.md` lines against `V` as of 2026-12-11. Word-only rewords count as 0.
- No Rust adopter exists, and no child release has run end to end (`b5` limits). K3, K4, and U2 rest on
  renders and code reading.
- I did not re-check each report's counts or every cited source line. I trusted the citations except where a
  scenario turned on them.
