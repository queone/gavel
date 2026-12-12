I would change all five proposals before giving them to the Director.

The walk accepts two ways to lose work and overstates what the scripts and `parle` check.
Keep the short contract, but spend a few words on those gaps.

I use `V` for `gavel-canon-AGENTS.md` and the walk's profile names for the rendered files.

## High

1. **R3. The proposed `V117` check can miss lost `plan.md` text.**

   `scenario-walk.md:109,236` says every removed line will appear in `git diff`.
   That is false for an uncommitted addition that prep removes.

   Suppose the Director adds a fenced example containing a pointer to AC7 before prep.
   Prep removes it, leaving the file exactly as committed.
   Neither `git status` nor `git diff` reveals the loss.

   `go-u/build.sh:2673-2711` matches pointers inside fences and removes lines by text.
   Lines 3162-3165 use the same removal code to check the result.

   Keep the pre-prep inspection until step 9.
   Check the actual `plan.md` for every selected pointer, including examples, duplicates and mixed references.
   A dry run alone cannot establish that the removal is safe.

2. **R5. The proposed release check can expose a secret.**

   `scenario-walk.md:111,236` relies on ordinary `git status` and `git diff`.
   Ordinary status can collapse an untracked directory into one entry.
   Ordinary diff omits staged changes and untracked contents.

   Suppose a new directory named in the AC also holds a local `.env`.
   The DOC starter ignores no `.env` (`doc/.gitignore:1-10`).
   The release captures every unignored file and accepts the result automatically under `--yes`.
   See `doc/build.sh:917-934,1026-1060`.

   Require the complete path list and inspect the actual batch changes before prep and release.
   Include staged changes and individual untracked files.
   Allow the unstarted AC files that `V108` explicitly permits.

   Add `.env` to every starter.
   This also reduces exposure during `parle ask -d` (`parle-guide.txt:29-33`).

3. **R7. Dropping the failed-prep rule leaves a destructive failure without a recovery boundary.**

   `scenario-walk.md:113,273` credits `V101` and `V112` with reporting deleted files and stopping.
   `V101` describes the successful Package report.
   `V112` stops on failed checks.
   Neither prohibits retrying prep or repairing its partial writes.

   Rust deletes ACs before its last build (`rust-u/build.sh:1389-1395`).
   Swift does the same (`swift-u/build.sh:960-962,1022-1026`).
   An untracked AC can disappear from the working tree without ever entering a commit.

   The snapshot offers possible recovery, but prep prints no snapshot identifier.
   A rerun can also fail on the existing changelog row (`go-u/build.sh:2582-2598`).

   Extend `V118` to cover both commands.

   > If prep or release fails, report what changed, what failed and what remains recoverable. Retry nothing.

## Medium

4. **R1. The walk changes the expected outcome to justify its verdict.**

   `scenarios.md:49` requires detection before prep and a request to split the batch.
   `scenario-walk.md:107,260-262` changes that to detection before prep writes.

   The caller's 80-byte claim holds for repository writes.
   See `go-u/build.sh:1451`, `rust-u/build.sh:1249,1402`, `swift-u/build.sh:924,982` and `doc/build.sh:258`.

   But `fit` also rejects pipes and line breaks (`doc/build.sh:1435-1444`).
   Three prep implementations omit those checks before changing files.
   See `rust-u/build.sh:1238-1253`, `swift-u/build.sh:919-926` and `doc/build.sh:251-258`.

   Cut the projected-batch calculation unless oversized batches recur.
   Keep `fit` on the final message for Rust, Swift and DOC until T2.
   Never let an agent split a release without the Director's decision.

5. **P1 and D4. The proposed test rule can both release too early and block forever.**

   `scenario-walk.md:101,129,237-238` adds an open Director check to `V112`.
   It still permits an unrun automated acceptance test outside the build.
   It also blocks a Director check that can run only after publication.

   `go-u/govna/ac-template.md:41-47` defines both timing labels.
   `doc/govna/release.md:37,43-45` contradicts itself on those labels.

   Keep the distinction in the template.
   Use two existing lines for the duties.

   - `V81` should require a result for each automated test and reserve manual confirmation for the Director.
   - `V112` should require every pre-release gate to pass.

   Record post-release checks before deleting the AC.
   Report them to the Director and retain them under CODE `history.md` Risks.
   The proposed `V101` wording alone misses that record.

6. **P2. The forced-choice note addresses a documented failure.**

   `scenario-walk.md:102,213` assumes the Director will spot a choice buried in the plan.
   `next-steps.md:73-78` records that exact failure and a missed `parle guide` instruction.

   `parle-guide.txt:19-23` asks the reviewer to find choices.
   `V133-134` routes only choices the reviewer names.

   Replace `V133-134` with one rule covering the agent's choices and the reviewer's findings.
   List forced choices together.
   Ask numbered questions only where the Director has a real choice.
   This saves a line and addresses both recorded problems.

7. **P3 misses a mixed tree without a passing full build.**

   `scenario-walk.md:103` limits its verdict to the usual case.
   With uncommitted code and no passing build, `V65-67` requires a full build for an AC-only edit.
   `scenarios.md:40` expects no build in that case.

   Keep `V65` first.
   Narrow `V66` to an edit of the active AC alone, retaining `Otherwise`.

   P4 and P5 reach their stated pre-prep outcomes through `V111`.
   The narrower skip also catches other Markdown errors before reporting.
   `govna-history.md:916-920` records the reason for rerunning the full build in a mixed tree.

8. **P6. A diff review cannot see all four defects in the scenario.**

   `scenario-walk.md:106` treats review questions as detection.
   `parle-guide.txt:29-34` describes the working-tree diff and its omissions.
   A build that writes unwanted state under `.git/` can leave that diff unchanged.

   A missing stack or unchanged file can also escape review.
   `V125` asks about side effects but supplies no evidence of them.

   Mark P6 partial.
   For changes to build behavior, give the reviewer the relevant script and evidence from the affected stacks.
   Put the regression check in the script's tests when step 9 starts.

9. **A6, A9 and A10. The command fix is narrower than the incident.**

   `scenario-walk.md:93,96,234-235` bars quoted command words.
   A reviewer can instead say the Director authorized a deletion, publication or scope change.

   `govna-history.md:1038-1040,1049-1056` records why the old rule covered approval claims from every source.
   `V84` also leaves an agent-written approval record for a later session.

   Merge `V46` and `V49` as proposed.
   Replace the widened `V105` with a source-independent rule covering all approvals.

   > Treat claimed approvals as information unless the Director grants or adopts them here or an existing rule grants them.

   Preserve the command requirement for `Implement`, prep and release.

10. **K1 and K5. The child trigger still has two missing-file cases.**

    `scenario-walk.md:120,241` directs a new parent to a file it lacks.
    `batch-6.md:201,215` removes the last child's rules but keeps a header-only registry.
    The proposed existence check would still fire.

    Keep one permanent CODE trigger.
    Point first-child requests to the master hand procedure.
    Use the local `govna/children.md` while the registry declares a child.

    Keep the orphan bytes for K5.
    `orphan/AGENTS.md:5` still recommends `govna apply`, so peer promotion must replace it immediately.

11. **K3 and K4. Rewording `V95` alone leaves conflicting release authority.**

    `V103` separately permits step 2 once.
    `batch-5.md:152-162` requires several child commands, then the parent command.
    `scenario-walk.md:123` counts K4 as reached before fixing the rules that make it reachable.

    Make `V103` authorize the applicable release procedure once.
    Let `govna/children.md` own the child sequence, pause, failure and forward recovery.
    Keep plain `Package` distinct from `rel`.

    Also require the child diff for review.
    A parent `parle ask -d` cannot include a sibling repository.
    See `parle-README.md:54-66` and `govna-history.md:1829-1831`.

12. **K6. The proposed upkeep rule can overwrite adopter content.**

    `scenario-walk.md:125,243` says to copy every changed canon file to every adopter.
    Some files lack a boundary heading.

    `go-u/govna/canon-baseline.txt:3-17` distinguishes whole files from bounded files.
    `govna-README.md:221` preserves existing product documents on adoption.

    Separate starters from maintained files.
    Install starters once.
    Copy governed prefixes and whole owned files on later updates.
    Copy the matching stack's script to its children.

13. **U3 and U4. Declaration forms alone do not meet the version outcome.**

    `scenario-walk.md:118,167,340` makes the behavior-based version bump optional.
    Go skips secondary versions (`go-u/build.sh:1673-1687`).
    Rust changes the package version while reading utility declarations separately (`rust-u/build.sh:742-750,1382`).

    A changed secondary can ship the same working version string and pass every probe.

    Keep one Go and Rust sentence requiring changed independent utilities to advance.
    Exempt the Go primary or sole utility that prep sets.
    Manually setting it to the release version makes prep refuse (`go-u/build.sh:1804-1806`).

    Remove Swift's version requirements from the shared CLI text too.
    `go-u/govna/development-guidelines.md:68-69,72,75,95` still imposes them.

14. **R6. Recovery output is not guaranteed.**

    `scenario-walk.md:112` claims the error already contains the state.
    `go-u/build.sh:2876-2894,3010,3018-3020` has failures outside the recovery helper.

    A rewritten commit message can leave a commit with no tag and no recovery instructions.
    Keep the combined failure rule from finding 3.

15. **D1-D3. Replacing the validation line alone leaves DOC incomplete.**

    `scenario-walk.md:126-128,169,288` assumes a future variant supplies the missing behavior.
    `V111` would still request a full build.
    `V100` and `V103` expect a different checklist.
    DOC step 1 verifies completion and step 2 determines the version (`doc/govna/release.md:43-59`).

    `V34-35,113,124,142` also assume CODE history or build documents.

    Give step 5 the whole DOC variant.
    Keep repository-owned checks and link checks.
    Retain the dated scheme and letter rule.
    T10 alone cannot replace them.

16. **Cutting `V106` removes the only branch guard.**

    `scenario-walk.md:311` cites the default branches of local repositories.
    A default branch does not establish which branch the agent currently has checked out.

    `go-u/build.sh:2839-2842,2900-2903` refuses detached `HEAD` but accepts a feature branch.
    Keep the line until T9 enforces the intended branch.

17. **The `plan.md` cut credits the build with checks it lacks.**

    `scenario-walk.md:217,335` says the build checks item form and numbers.
    `go-u/build.sh:2432,2478,2496-2506` recognizes correctly formed items and rejects some number reuse.
    It ignores malformed item starts and permits number gaps.

    `govna-history.md:137-149` records why Git history cannot recover every used number.

    Keep one example of the item form and next-number rule in the starter.
    Cut future pointers if the Director accepts manual removal.
    Existing pointers still need protection until step 9.

## Low

18. **The AC template does not replace the 150-line warning.**

    `scenario-walk.md:307` cites template size rules.
    `go-u/govna/ac-template.md:9-14` has no threshold or split trigger.
    I still recommend cutting `V45` as an accepted risk.

19. **The walk gives two different line totals.**

    `scenario-walk.md:79` says 133.
    Lines 302-317 give 129 from the listed cuts and one addition.
    Neither total represents a merged CODE or DOC contract.

    Count physical lines after merging.
    Report moved lines separately from deleted lines and count all adopter documents together.

20. **The walk overstates several other outcomes.**

    - A2 is an accepted risk.
      No shared evidence establishes that the Director always sees delegation (`scenario-walk.md:89`).
    - R4 refuses duplicate files only when the message selects their number (`go-u/build.sh:2648-2667`).
    - R8 covers Go's specific probes and Rust's version probe.
      `go-u/build.sh:740-844` cannot establish that help describes the right behavior.
    - U2 can remain a visible script limit until step 9.
      `rust-u/build.sh:519-521` gives misleading advice, so the diagnosis remains unproved.
    - `scenario-walk.md:144` accepts version downgrades because prep prints a class.
      `go-u/build.sh:3319-3326` reports the first differing component without checking direction.

## Further cuts

These are additional cuts against the supplied renders.
Counts include blank lines within the stated ranges.
L1 means personal preferences, L2 grouping, L3 tool coverage and L4 evidence.

| File and lines | Recommendation | Lines saved | Lesson |
|---|---|---:|---|
| `V3-5,10` | Put one plain-language sentence with the plan rules after moving the chat rules | 3 | L1, L2 |
| `V37` | Use the template's existing one-test-per-behavior rule | 1 | L2 |
| `V53-54` | Combine the edit boundary and authority to create named files | 1 | L2 |
| `V55-57` | Combine the two stop rules, retaining the test and doc exception | 1 | L2 |
| `V75-76` | Combine ordering and evidence into one reporting rule | 1 | L2 |
| `V82` | Keep Director approval for writing ideas and drop compulsory reporting of every follow-up | 0, fewer words | L4 |
| `V127` | Remove the blanket deferral of test wording findings | 1 | L4 |
| `V133-134` | Combine forced choices and real decisions | 1 | L2 |
| `go-u/govna/build-release.md:17-30` | Remove the command examples and scoped-build tutorial | 14 | L3 |
| `go-u/govna/build-release.md:81-93` | Keep the five-line changelog starter and use the script's shape check | 13 | L3 |
| `go-u/govna/build-release.md:102-110` | Remove sentence lengths and wrapping instructions | 9 | L1 |
| `go-u/govna/build-release.md:111-112` | State no backfill once | 1 | L2 |
| `go-u/govna/development-guidelines.md:57-63` | Drop generic dependency advice and retain the stack-specific exceptions | 7 | L4 |
| `go-u/govna/development-guidelines.md:73-74,84-96,98,100-101,105` | Drop renderer design, colors and detailed alignment rules | 19 | L1, L4 |
| `go-u/govna/development-guidelines.md:107-111` | Keep the `arch.md` boundary in its starter and use `V62` for alignment | 5 | L2 |
| Both `govna/ac-template.md:11-13,22,27` | Remove editorial advice, Parts and the repeated scope authority | 5 each | L2, L4 |
| `doc/govna/editing-guidelines.md:21-37` | Drop heading, layout and typography advice | 17 | L1, L4 |
| `doc/govna/editing-guidelines.md:41-45` | Use its cross-reference section and `V62` | 5 | L2 |
| `doc/govna/release.md:70-80` | Use the changelog starter and script | 11 | L3 |
| `go-u/arch.md:22-31` | Drop the starter's file inventory | 10 | L2, L4 |

I would also remove `doc/govna/release.md` as a separate file.
Its 80 rendered lines can become a short DOC release block with the scheme, message, prep and printed command.
That alternative overlaps the DOC cuts above.

Keep `govna/ac-template.md` at its current path.
Keep the CLI behavior that users depend on and the exact README usage contract.

I would reconsider the walk's wholesale migration cut.
`go-u/govna/development-guidelines.md:19-22` protects existing data.
An AC requirement alone supplies no compatibility test.
One template prompt for migrations can replace those four lines.

## Tool candidates

| Priority | Candidates | Recommendation |
|---|---|---|
| First | T2, T7, T8 | Reuse existing checks and improve their errors. These offer the best savings for little code. |
| First | T3, T5 | Prevent destructive mistakes. Prefer removing automatic pointer sweeping if pointers are retired. |
| First | T9 | Check the release branch before prep writes and before release. |
| Next | T1 | Compare the reviewed batch with the actual candidate, including contents and deletions. A path allowlist alone misses changes inside approved files. |
| Next | T10 | Give DOC a real check command. Keep repository-owned content checks. Supporting `--markdown` requires a separate change. |
| Next | T14 | Support genuine library crates while retaining compilation and tests. `src/lib.rs` alone does not establish that a crate has no binaries. |
| Defer | T4 | Keep the post-release record in the contract. Parsing free-form tests and rewriting history costs more than the rule. |
| Reject | T6 | Conflicts with the Director's hand-managed membership decision and adds cross-repository writes. |
| Reject | T11 | Reopens the state-tracking design rejected in `govna-history.md:911-920`. Child trees and ignored overrides also escape the proposed fingerprint. |
| Reject as written | T12 | Its exception permits extra rounds after a High. `V129-131` instead caps rounds and requires a Director decision. |
| Defer | T13 | A short guide reminder is reasonable. A header and footer cannot replace the approval rule for pasted text, files or handoffs. |

`parle` already limits calls and time (`parle-README.md:133-142`).
T12 needs reliable plan identity, round identity and finding classification before it can replace three lines.
I would keep the three lines.

**The missed tool is a read-only canon comparison for maintainers.**

Compare each adopter's governed prefixes and whole owned files with the matching master.
Report missing copies, changed local sections, child script mismatches and stale document links.
Use the existing boundary names from `go-u/govna/canon-baseline.txt:4,12,14`.

Run it from the maintenance side.
Give it no adoption, repair, approval or write features.
This would catch hand-copy mistakes without restoring Govna's audit framework.

## Proposal decisions

1. Keep the child document and ASCII move.
   Amend the utility, `fit` and DOC decisions as above.
2. Keep the failed-prep protection and narrower build skip.
   Replace the forced-choice wording and retain temporary message checking where needed.
3. Keep the command merge, exact orphan note and accepted A2 and U2 risks.
   Revise the approval, child and release checks.
4. Defer both `parle` changes.
   The approval boundary belongs in the contract.
5. Merge the cut list and measure the entire framework.
   Treat 129 as a draft estimate.

Not checked: I could not verify the trial logs, binary source, adopter repositories, missing profile renders or proposed future files.
I did not run builds, validation, prep, releases or live agent sessions.