# Batch 5 review: prep records and cleanup, release core, candidate contents, child releases

Reviewer 5 of 6. Groups G14b (55, 56), G14c (36, 59), G16b (64). Canon v0.140.0 renders.

Path forms used below:

- Render paths count from the render folder under `scratchpad/renders/`: `go-u/build.sh:2626` and so on.
  `go-u`, `go-u-k`, and `go-child` hold the same `build.sh` (checked with `cmp`).
- My own renders: `scratchpad/renders-b5/rust-k`, `swift-k`, `swift-child`. Their `build.sh` equals the
  `rust-u` and `swift-u` copies.
- `Spec`, `Read`, `Arch`, `Hist` are the `attach2/govna-*` copies (inventory abbreviations).
- `V<n>` is `gavel/canon/AGENTS.md` line n.
- `A<n>` is `go-u/AGENTS.md` line n. `B<n>` is `go-u/govna/build-release.md`. `Q<n>` is `doc/govna/release.md`.
  `K<n>` is `go-u-k/govna/build-release.md`. `KA<n>` is `go-u-k/AGENTS.md`. `Y<n>` is
  `go-u/govna/development-cycle.md`. `T<n>` is `go-u/govna/ac-template.md`.

The shared fragments (CHANGELOG checks, AC cleanup, release core) are byte-identical in the Go, Rust,
Swift, and DOC scripts. I extracted each from `# --- CHANGELOG checks` to `# --- end release core ---`
and diffed them: no difference. Every finding on those fragments holds for every profile with a script.

## 1. Summary

Counts over 70 requirements: keep 49, cut 1, move 6, reword 14.

| Function | Keep | Cut | Move | Reword |
|---|---|---|---|---|
| 55 Release message and CHANGELOG | 11 | 1 | 0 | 2 |
| 56 AC and idea cleanup | 11 | 0 | 1 | 3 |
| 36 Candidate contents and paths | 4 | 0 | 1 | 2 |
| 59 Git release safety | 17 | 0 | 0 | 3 |
| 64 Child releases | 6 | 0 | 4 | 4 |

A keep row whose `gavel` coverage says missing still needs a reachable home, named in its destination cell.

Most important calls:

1. **56.h keep, with a Govna fix: prep can delete text it must keep, and its own check approves the loss.**
   I reproduced both known defects with the three pure functions copied from `go-u/build.sh`.
   `Support MAC12 devices` selects AC12. The `plan.md` sweep also removes fenced examples, prose lines,
   and an idea that also points at an unshipped AC. Verification builds its expected `plan.md` with the
   same routine (`go-u/build.sh:3165`), so it passes the loss. Until Govna fixes this, `gavel` needs two
   agent guards: no `AC<digits>` inside other words (55.d), and a dry run before prep (56.k).
2. **36.f reword: the release commits every unignored file, but `gavel` tells the agent to keep unrelated
   local changes.** `V59` with `V94` means unrelated edits get published. Under `--yes` the agent cannot
   stop at the candidate list (`go-u/build.sh:2966-2970`), so `V117`'s "check its preview" has no
   moment to happen. Add a pre-prep `git status` check that stops on any path outside the batch.
3. **New defect D3: Rust, Swift, and DOC prep accept a message that holds `|` or a line break.** They
   write the row, delete the AC files, and sweep `plan.md`, and only then fail
   (`_prep_verify_shared_result`, `go-u/build.sh:3199-3229`). Release refuses such a message. Go prep
   checks it first (`go-u/build.sh:155-178`).
4. **56.e reword: the agent owns batch equality; the script does not.** Govna's `README.md` says "Prep
   rejects ... a partial batch", but that sentence uses "Prep" as the Package alias. Commit `52528ab`
   added it along with the Operator rules `A353-354,381-382`, and it changed no batch logic in
   `build.sh`. `V107-110,114` already give this job to the agent. Reword the README; credit no script.
5. **64 move and reword: child releases need contract authority in `gavel`, not only a procedure.**
   `V95,103` allow one release command, and `V144` skips approval rules in the docs. If parents stay in
   scope, four lines belong in `## Release` (64.c, 64.d, 64.e, 64.k). The procedure stays in
   `build-release.md` `## Child Releases`, and `V100` must name it.

New defects: D3 (message checks, above), D4 (no recovery after a prep that already wrote),
D5 (no recovery lines after a failed commit check), D7 (Rust and Swift dry runs omit `plan.md` removals),
D10 (`.env` ignored only for Go), and contract defects C1-C3 in section 5.

## 2. Requirement records

### Function 55: release message, version targets, and CHANGELOG row

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` coverage | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 55.a | Message is non-empty, at most 80 bytes, one line, with no `\|` | `go-u/build.sh:155-178,1451`; `B63-65`; `Q53` | All, K | Script for release in all stacks; Go prep; agent drafts | Bad CHANGELOG cell; release refuses | `52528ab` (80 bytes); Spec586 (prep), Spec310 (release) | Partial: `V100` sends the agent to `B61-74`; no length in `V` | keep | Script; `B63-65` read through `V100` at prep | Rust, Swift, and DOC prep lack the `\|` and line-break check (D3) |
| 55.b | Message names the delivered result and every batch AC, and no other AC | `B63,66`; `Q55-56`; `A354` | All | Agent | AC file rides on as if active, or an unshipped AC is deleted | `52528ab` | Covered: `V114` | keep | `V114` | Prep checks only that each named reference selects one file (56.c) |
| 55.c | Name each direct companion change in the result, with no AC reference | `B64`; `Q54` | All | Agent | Readers miss a shipped change | none found | Partial: `V107` puts direct changes in the batch, not in the message | keep | `B64` through `V100` | |
| 55.d | Any `AC` + digits in the message, even inside a word, counts as a reference | `go-u/build.sh:2626-2628`; Spec601 | All, K | Script reads; agent writes | Wrong AC deleted unread (D1) | Spec601 specifies the loose pattern itself | missing | reword | Add to `V114`: "Write `AC` and a digit only in a batch AC's reference, never inside another word." Read at message drafting | Repro: `_prep_parse_ac_refs 'Support MAC12 devices'` prints `12` |
| 55.e | Version is strict `vMAJOR.MINOR.PATCH`, or DOC's dated `vYY.MM.DDa`; prep and release agree | `go-u/build.sh:1445-1449`; `doc/build.sh:113-123,252-256` | All, K | Script | Prep writes files for a tag release refuses | Known defect 7 | Partial: `V102` (class only) | keep | Script; defect stays with batch 1/4 | Confirmed DOC `v01.2.3` path at `doc/build.sh:252` |
| 55.f | Detect and validate version targets before any write; rewrite README usage version (Go) | `go-u/build.sh:1471-1477,1645-1812`; `B74` | Go U, Rust | Script; agent keeps declarations aligned | Mismatched utility version ships | Hist v0.52.0 and earlier; batch 4 owns | Partial: `V100` reaches `B74` | keep | Script; batch 4 judges stack writes | Handoff to batch 4 (57) and batch 3 (47) |
| 55.g | CHANGELOG has the exact 5-line head and a two-column table | `go-u/build.sh:2551-2566`; `B83-86`; `Q72-75` | All, K | Script reads; render writes | Prep and release stop | Spec596-600 (shape step) | Covered: `V142` names the format | keep | `B83-86` through `V142` | Child render ships the same head (`go-child/CHANGELOG.md`) |
| 55.h | No row may already hold the target version (idempotency guard) | `go-u/build.sh:2584-2599` | All, K | Script | Duplicate row | Spec599 | Build only | keep | Script | This guard also blocks a prep rerun after a partial write (D4) |
| 55.i | Insert `\| <v> \| <msg> \|` right after `\| Unreleased \| \|` | `go-u/build.sh:2601-2616` | All, K | Script | No release record | Spec605 | Build only | keep | Script | |
| 55.j | Release requires that exact row once, on line 6 | `go-u/build.sh:2569-2581,1251` | All, K | Script | Release ships without a record | `c2e34bb`, `d363088` | Build only | keep | Script | Also run by `_prep_verify_shared_result` after the writes |
| 55.k | Summaries up to 500 characters; escape a literal pipe as `\|` | `B88-89`; `Q77` | All | Agent | None for new rows: prep writes them, capped at 80 bytes with no `\|` | none found | Reached through `V142` | reword | `B88-89` become "Prep writes each row; leave earlier rows unchanged." | The validator still accepts `\|` in old rows (`go-u/build.sh:2560`) |
| 55.l | Lead the summary with the AC references | `B90`; `Q57` | All | Agent | Rows read unevenly; no script effect | none found | Reached through `V142` | keep | `B90` | The parser accepts references anywhere |
| 55.m | Versions unprefixed in rows | `B91`; `Q79` | All | Script writes, release checks | None; the tool carries it | none found | Build | cut | None; `upkeep.md:7` (tool carries it) | `go-u/build.sh:1444,2606` strip the `v` |
| 55.n | No backfill and no other changelog shapes | `B92`; `Q80` | All | Agent | Agent rewrites history; shape check fails | none found | Reached through `V142` | keep | `B92` | |

### Function 56: remove released ACs and idea pointers, verify prep

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` coverage | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 56.a | Prep deletes each released AC file whole; never mark `DONE` | `A465`; `T53`; `go-u/build.sh:2717-2729` | All | Script; agent | Shipped ACs pile up as if active | Spec606 | Covered: `V116`, `V84` | keep | Script; `T53` | |
| 56.b | Prep parses references from the message | `go-u/build.sh:2626-2628` | All, K | Script | No cleanup | Spec601 | Build | keep | Script, fixed in Govna (D1) | No test covers a word boundary: `internal/buildtest/ac_cleanup_test.go:74` and `build_test.go:1830` test only clean refs |
| 56.c | Each reference selects exactly one `govna/ac<N>-*.md` file, or prep fails before any write | `go-u/build.sh:2630-2667` | All, K | Script | Ambiguous or missing AC deleted or kept | Hist v0.90.0 | Build | keep | Script | Top-level `govna/` only; `ac-template.md` skipped. A child has no `govna/`, so any reference fails safe there |
| 56.d | Prep never reads AC status, so every reference must name a finished batch member | `go-u/build.sh:1485-1491` | All | Agent | Unfinished plan deleted, often untracked | none found | Covered: `V108,114` | keep | `V108,114` | |
| 56.e | Batch equality: the message references equal the whole batch | `A353-354,381-382`; Spec601; `Read:161`; `go-u/README.md:23` | All | Agent | Implemented AC ships with its file kept, or is left out | `52528ab` put it in Package; scripts never checked it | Covered: `V107-110,114` | reword | Govna `README.md:161` and `go-u/README.md:23`: "Package rejects ..." | See section 6 note; the whole tree ships (`go-u/build.sh:2855-2873`) |
| 56.f | Sweep each IE item whose pointer names a shipped AC, with its indented lines | `go-u/build.sh:2669-2715`; Spec607; `Y66` | All | Script | Shipped ideas stay listed | Hist v0.87.0 (wrapped items) | Partial: `V115` makes the agent do it | keep | Script; `V115` as fallback | |
| 56.g | Pointer form: `- IE<N>: <text> → govna/ac<N>-<slug>.md`, with `→` and the path on one line | `Y61-64`; `go-u/plan.md:5-6` | All | Agent writes; prep and plan check read | Prep cannot find the item; the idea stays | Hist v0.87.0 | missing: `V` names no `development-cycle.md` | move | `plan.md` header (batch 3 decides). Read trigger: editing `plan.md` | `next-steps.md` "Notes for step 3" says the same |
| 56.h | Prep leaves every other `plan.md` line unchanged | Spec607 (IE items only); `Y58` | All | Script | Unrelated text lost; verification passes | Fences skipped by plan check since Hist v0.100.0 | missing | keep | Govna fix (D2); agent guard 56.k | Repro: fenced lines, a prose line, and an IE with an unshipped pointer all removed |
| 56.i | Keep one blank line between items after a removal | `go-u/build.sh:2693-2711` | All | Script | Plan check fails next build | Hist v0.100.0 | Build | keep | Script | Test `TestRenderedSweepKeepsOneBlankLineBetweenIEs` |
| 56.j | After the writes, changed paths equal planned paths and each planned file equals its expected form | `go-u/build.sh:3117-3302`; Spec333-334 | All | Script | Stray writes ship | `c2e34bb`, Hist v0.91.0 | Build | keep | Script | Path check is real. `plan.md` check is circular (`:3165`). Version check reuses the same bump routine |
| 56.k | Dry run shows planned deletions and removals before any write | `B69`; `Q60`; `go-u/build.sh:1933-1964` | All (full in Go and DOC) | Agent runs; script prints | No pre-write check for D1 or D2 | none found | missing | reword | `V117` becomes "Run `./build.sh prep -n` first; stop when its AC deletions or `plan.md` removals differ from the batch." | Rust lists AC files only (`rust-u/build.sh:1425-1441`); Swift prints generic text (`swift-u/build.sh:1006-1016`) (D7) |
| 56.l | After prep fails having written files: stop, do not rerun or restore without the Director | none in Govna | All | Agent | Agent hand-edits CHANGELOG, drops references, loses AC numbers | none found | Partial: `V112` (stop on failed check) | reword | Extend `V118` to prep: "When prep fails after it printed `prep: deleted`, stop and report; rerun nothing." | Rerun fails at `go-u/build.sh:2592-2596` or `:2662-2664`. An untracked deleted AC survives only as unreachable objects from `:3237` (D4) |
| 56.m | Remove an idea shipped without a pointer, by hand | `Y66` | All | Agent | Stale idea | none found | Covered: `V115` | keep | `V115` | |
| 56.n | The release request approves prep's AC deletions | `A465` | All | Director, agent | Agent asks again or deletes without approval | none found | Covered: `V116` | keep | `V116` | |
| 56.o | A message is the only durable record of an AC created and shipped in one release | `T4-5`; `go-u/build.sh:1527` | All | Agent | Number reused; numbering source lost | none found | missing (`V28` names the path only) | keep | `T4-5` (batch 2 decides reach) | The AC file never enters Git, since prep deletes it before the one commit (`V94`) |

### Function 36: committed paths and excluded files

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` coverage | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 36.a | Use repository-relative paths in committed content | `A468`; `D` same | All, K | Agent | Home paths published | `c869012` (bootstrap); none beyond | Covered: `V63` | keep | `V63` | |
| 36.b | Scan staged content for `/Users/`, `/home/`, `C:\` before committing | `A469-470` | All | Agent | Absolute paths published | `c869012`; none beyond | missing | reword | `gavel` `## Release`: scan the worktree changes before prep. Read at prep | The agent never stages: the release runs `add`, `commit`, and push in one run. No script checks paths (`rg` finds none) |
| 36.c | Stack `.gitignore` starters: build, coverage, OS, editor, stack outputs | `go-u/.gitignore:1-35`; `rust-u` adds `/target/`, `**/*.rs.bk`; `swift-u` adds `/.build/`; `doc/.gitignore:1-10` | All, K | Render (batch 6); Git reads | Build outputs and OS files enter the release | `22dd049`; `62c672e` | missing (no starter in `gavel`) | keep | Govna render or a `gavel` starter (batch 6 decides) | `git add -A` respects it (`go-u/build.sh:2866`) |
| 36.d | Ignore `.env` | `go-u/.gitignore:34-35` | Go only | Render | A Rust, Swift, or DOC `.env` ships under `--yes` | none found | missing | keep | Add `.env` to every starter (D10) | Rust and Swift diffs drop it (`profile-diff-go-u-vs-rust-u.diff:19-21`) |
| 36.e | Ignore `go.work` and `go.work.sum` | `go-u/.gitignore:30-32` | Go | Render | A child override ships | `22dd049` | missing | keep | Starter | Release also refuses a child override (64.h) |
| 36.f | Every unignored file ships; stop when the worktree holds a path outside the batch | `go-u/build.sh:2855-2873,2992-3006`; Spec321 | All, K | Agent; script captures | Unrelated local work is published | `c2e34bb` | Conflict: `V59` keeps unrelated changes; `V94` makes one commit of the tree | reword | Add to `## Release`: "Before prep, list `git status --porcelain --untracked-files=all`; stop on a path outside the batch." | Under `--yes` the candidate list prints and the run goes on (`:2966-2970`) |
| 36.g | Child `.gitignore` preserve exception | `go-u-k/govna/audit.md` diff `+k47` | P | Binary | None if sync goes | Hist v0.50.0 | missing | move | Batch 6 (sync) | Listed for completeness |

### Function 59: candidate, staged and committed trees, tags, pushes, retries, recovery

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` coverage | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 59.a | Refuse a detached `HEAD` before approval | `go-u/build.sh:2839-2843`; Spec315 | All, K | Script | Tag on a commit no branch holds | `c8d1b1e` | Build | keep | Script | |
| 59.b | Release only from `main` | `V106` | All | Agent | Release from a feature branch | No Govna source; `gavel` only | Covered: `V106` | keep | `V106` | The script checks no branch; batch 1 owns the reason. A child may use another default branch |
| 59.c | Before approval, check the prepared state: tag absent, message, version targets, CHANGELOG row | `go-u/build.sh:1222-1252`; `doc/build.sh:133-150`; Spec310 | All, K | Script | Release of an unprepared tree | `d363088` | Build | keep | Script | |
| 59.d | Capture the candidate tree in a temporary index; leave the real index alone | `go-u/build.sh:2855-2873`; Spec321 | All, K | Script | Approval does not match what is committed | `c2e34bb` | Build | keep | Script | Writes blob and tree objects as a side effect |
| 59.e | Show the candidate files and the full sequence, the same under `--yes` | `go-u/build.sh:2934-2964`; Spec312-313 | All, K | Script; Director reads | Director approves blind | `f65648d` | Build | keep | Script | |
| 59.f | Accept only `y` or `Y`; `--yes` only for an agent-run release | `go-u/build.sh:2966-2976`; `B79`; `Q9` | All, K | Script; agent | Accidental release | Hist v0.91.0 | Covered: `V104` | keep | `V104` | With no terminal input, a run without `--yes` aborts safely |
| 59.g | Refuse a candidate that changed after approval | `go-u/build.sh:2992-2996` | All, K | Script | Unapproved change ships | `c2e34bb` | Build | keep | Script | |
| 59.h | Staged tree and committed tree equal the candidate; message exact; worktree clean after commit | `go-u/build.sh:2876-2894,2998-3010` | All, K | Script | Hooks or races change the release | `c2e34bb`, Hist v0.91.0 | Build | keep | Script | No recovery lines after a failed commit check (D5) |
| 59.i | Reuse a clean `HEAD` commit as a retry only when the full message matches, the tag is absent, and prepared metadata matches | `go-u/build.sh:2918-2928,2980-2992`; Spec327 | All, K | Script | Double commit, or tagging the wrong commit | `c2e34bb`, `d363088` | Build | keep | Script | Does not compare `HEAD`'s tree with any approved tree, by design |
| 59.j | Stack step after commit, before tag (Go: compile, check, install) | `go-u/build.sh:1169-1176` | Go U | Script | Tag on code that fails to build | Hist v0.52.0 and earlier | Build | keep | Batch 4 | Failure leaves a commit with no tag; printed recovery: "rerun the same two-argument release command" |
| 59.k | The tag must name verified `HEAD` before any push | `go-u/build.sh:3016-3020` | All, K | Script | Wrong commit published | Spec332 | Build | keep | Script | |
| 59.l | Push the tag, then the branch; `push -u origin HEAD` when no upstream | `go-u/build.sh:1214-1220,3022-3024`; Spec316-317 | All, K | Script | Branch without tag or the reverse | `c8d1b1e` | Build | keep | Script | Swift pushes `origin HEAD` with an upstream (`swift-u/build.sh:1111-1117`) |
| 59.m | Print the step that failed, the steps done, and a recovery command | `go-u/build.sh:2803-2837` | All, K | Script | Director cannot recover | `c2e34bb` | Build | keep | Script | D5 gap |
| 59.n | The agent retries nothing and reports the failure output and the printed recovery lines | `A403-404` | All | Agent | Agent reruns, makes a second commit or a duplicate tag | `f65648d`, `1f3424c` | Partial: `V118` drops "the printed recovery command" | reword | `V118`: "Report the failure output and its `recovery:` lines; retry nothing." | A new `rel` after a commit fails at prep (CHANGELOG guard), so only the printed command recovers |
| 59.o | No other Git write under the release keyword | `A402` | All | Agent | Unapproved writes | `f65648d` | Covered: `V93-95` | keep | `V93-95` | Children: 64.e |
| 59.p | Temporary state stays outside the worktree; cleaned up on signal | `go-u/build.sh:3029-3074` | All, K | Script | Snapshot includes temp files | Hist v0.91.0 | Build | keep | Script | |
| 59.q | Prep and release write Git objects for snapshots | `B71-72` | All | Human reader, agent | Agent reports the objects as an unexplained side effect | Hist v0.91.0 | Reached through `V100` | reword | `B71-72`: drop "Go"; every stack's core writes them | Shared core in all four scripts |
| 59.r | Make no edit between prep and the release; check the candidate before running it | `A356`; `B77` | All | Agent | Unchecked edit ships | none found | Unclear: `V117` "check its preview" | reword | `V117` as in 56.k plus 36.f | Under `--yes` no preview point exists |
| 59.s | Release creates the first commit in an empty repository | `go-u/build.sh:2845-2853,2911-2916`; Spec319,322 | All, K | Script | First release impossible | `c8d1b1e` | Build | keep | Script | |
| 59.t | Prep refuses when `HEAD` is the latest tag and the tree is clean | `go-u/build.sh:1564-1587`; Spec587 | Go, DOC, Rust | Script | Empty release | none found | Build | keep | Script | Swift's `_validate_git_state` lacks it (`swift-u/build.sh:928-933`); batch 4 |

### Function 64: child testing, publication, pins, parent rebuild, recovery

Profiles: P means a CODE parent in Go, Rust, or Swift, with or without utilities (6 combinations).
K means the child repository the parent session works in. DOC has no children (Hist v0.50.0). An orphan
has none.

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` coverage | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 64.a | A child is changed when its tree or commits differ from its latest tag, or it has no tag | `K97` | P | Agent | Parent ships against an old pin | Hist v0.52.0 | missing | move | `build-release.md` `## Child Releases` (already there); read trigger in `V100` | No script detects a changed child |
| 64.b | Build the parent against each changed child through the stack's local override in Implement and Ratify | `KA428`; `pins/*.md:1` | P | Agent; Go build skips `tidy` while `go.work` names a child | Parent tests the old pinned child | Hist v0.52.0 | missing | move | `## Child Releases`; read when an AC's In Scope names a child | Overrides: Go `go.work`, Rust `[patch]`, Swift `edit` |
| 64.c | Package authorizes each child prep, override removal, and parent pin update | `KA429` | P | Director, agent | Agent stops, or edits a child without approval | Hist v0.52.0 | missing; `V144` skips approval rules in the docs | reword | `gavel` `## Release`, gated on `govna/children.txt` | |
| 64.d | Release each changed child before the pin update; stop before the pin update when a child release fails | `KA430,432` | P | Agent | Pin to a tag that does not exist | Hist v0.52.0 | missing | reword | `## Release` | |
| 64.e | Under `rel`, run each child's printed release command with `--yes`; exempt from the one-release limit | `KA431,437` | P, K | Agent | Contract forbids the needed writes (`V95,103`) | Hist v0.52.0 | Conflict: `V95,103` | reword | `## Release` | |
| 64.f | Plain Package stage 1: child version by semver, plain message with no AC ids, prep in the child, present commands, open with `Package paused for child releases.` | `K98-103` | P, K | Agent | Mixed release order, AC ids in a child | Hist v0.52.0 | missing | move | `## Child Releases` | The child's bare-id scan covers its `CHANGELOG.md` (`go-u/build.sh:2278`) |
| 64.g | Stage 2: remove overrides, move pins, full build after all moves, then `history.md`, then parent prep | `K104-110` | P | Agent | Build tests something other than what ships | Hist v0.52.0 | missing | keep | `## Child Releases` | |
| 64.h | Prep and release refuse while an override resolves to a declared child | `go-u/build.sh:2220-2235,1452,1229` | P | Script | Release built against a local path | Hist v0.52.0 | Build | keep | Script | Misses: a child folder that is missing (`:2197`), Rust `~/.cargo/config.toml` (Hist v0.52.0 risk) |
| 64.i | Move pins with each stack's own command; `GOPRIVATE` or `GOPROXY=direct` for a fresh tag | `pins/go.md:1-5`, `rust.md:1-3`, `swift.md:1-3`; `K114-118` | P | Agent | Fragile manifest edits | Hist v0.52.0 | missing | keep | `## Child Releases` | Rendered for Rust and Swift too (my `rust-k`, `swift-k`) |
| 64.j | Report: child releases first; Go lists `go.mod` changes beyond the pin lines | `K111-112` | P | Agent | Director misses changes Ratify never saw | Hist v0.52.0 | missing | keep | `## Child Releases` | |
| 64.k | Fix a failure after a published child tag forward with a child patch release; never change a published tag | `KA433-434`; `K113` | P, K | Agent, Director | Rewritten published tag | Hist v0.52.0 | missing | reword | `## Release` (authority and stop) | |
| 64.l | Record each child version change in the parent's `history.md` section | `KA435` | P | Agent | Version trail lost | Hist v0.52.0 | missing | move | `## Child Releases` | |
| 64.m | The pin equals the child's latest tag at parent release | `K105-106` | P | Agent | Parent ships against a stale child | Hist v0.52.0 | missing | keep | `## Child Releases` | No script compares pin and tag; the parent build runs the child's own tree, not the pinned one (`go-u/build.sh:2132-2186`) |
| 64.n | The parent build runs each child's full build with its side effects; tooling must match byte for byte | `go-u/build.sh:2132-2186` | P | Script | Child drift | Hist v0.50.0 | Build | keep | Batch 6 (63) | Handoff |

## 3. Machine-readable dependencies

| Item | Writer | Reader | Accepted form | Failure behavior | `gavel` replacement |
|---|---|---|---|---|---|
| AC references in the message | Agent | Prep (`go-u/build.sh:2626-2628`); AC numbering (`T4-5`, reads `git log --all --pretty=%B`) | Any `AC[0-9]+` substring, no word boundary; `AC012` gives `012`, which matches no `ac12-` file | Wrong AC deleted (D1); `AC012` fails safe | `V114` plus 55.d reword |
| Message shape | Agent | Prep (Go full; Rust, Swift, DOC length only), release, `fit` | Non-empty, at most 80 bytes, no LF, CR, or `\|`; DOC trims ends (`doc/build.sh:1508-1509`) | Go prep fails first; other stacks fail after writes (D3) | `B63-65` via `V100` |
| AC file name | Agent | Prep (`:2630-2646`) | `govna/ac<N>-<slug>.md`, top level; `ac-template.md` skipped | 0 or 2+ matches fail before writes | `V28` |
| IE item and pointer | Agent | Prep find and remove (`:2669-2715`); plan check (`:2427`) | Item: `- IE<N>: ` plus lines indented with space or tab. Pointer: `→`, whitespace, `govna/ac<N>-` on one line | Prep matches any line, inside fences too (D2); a line ending in `→` fails the plan check | 56.g move to the `plan.md` header |
| `Highest IE number used: <N>` | Agent | Plan check | One line above `### Deferred` | Prep never changes it | Batch 3 |
| CHANGELOG head and rows | Render, prep | Prep, release | Lines 1-5 exact; rows match `^\| [^\|]+ \|(\\\||[^\|])*\|$`; release row on line 6 exactly once | Stop before write (prep) or before approval (release) | `B83-92` via `V142` |
| Tag forms | Agent | Prep, release | `vMAJOR.MINOR.PATCH`; DOC also `vYY.MM.DDa`; DOC tags annotated (`doc/build.sh:1475-1476`) | DOC prep accepts forms release refuses (known 7) | `V102` |
| Printed release command | Prep | Agent, Director | `./build.sh vX.Y.Z '<msg>'`; agent appends `--yes` or `-y` as the third argument | Other argument counts print usage, exit 2 | `V104,117` |
| Prep output lines | Prep | Agent, Director; Spec251-262 checks report text (batch 6) | `prep: deleted <path>`, `prep: removed plan.md IE line: <text>`, `Package complete: <v>, <class> because <reason>.`, `Run below to release:` | n/a | `V101` |
| Recovery output | Release | Agent, Director | `<step> failed: ...`, `completed before failure: ...`, `recovery: ...`, `to retry: ...` | Missing after a failed commit check (D5) | `V118` reword (59.n) |
| Retry signature | Release | Release | Clean tree, `HEAD` full message equals the message, tag absent, prepared metadata matches | Otherwise a new commit or a refusal | Script |
| `govna/children.txt` | `govna apply --child` | Build, prep, release (`:2072-2123`) | `govna-children-v1` header, final newline, unique byte-sorted relative paths | Prep and release stop | Batch 6 |
| Child override forms | Agent | Prep and release (`:2029-2062`; Rust and Swift hooks) | Go `go.mod` path `replace`, `go.work` `use` via `GOWORK` lookup; Rust path dep or `[patch]` in `Cargo.toml` or `.cargo/config.toml`; Swift `.package(path:)` or edit mode | Refuse with a pin hint | 64.h script |
| Child pointer prefix | Render | Bare-id scan (`:2249-2251`) | `^This repository is a Govna child repository\.` | Rewording gives a child the parent's allowances | Known; batch 3 and 6 |
| Exit status | Scripts | Agent | Prep and release: 1 on failure, 2 on usage; `fit`: 0, 1, 2; `set -euo pipefail` in all | Swift prep calls rely on `set -e` (`swift-u/build.sh:982-983`) | Script |
| `.gitignore` patterns | Render, Director | `git add -A` in release capture | Git ignore syntax | Ignored files never ship; anything else does | 36.c, 36.d |

## 4. Handoffs

Checked:

| Row (Codex "Required handoffs") | Result |
|---|---|
| 16, 18, 31, 32, 35, 54-56 | Checked. Selection fails safe on 0 or 2+ files. Parsing (D1) and the sweep (D2) do not. Batch equality is agent-only (56.e). `T4-5` numbering reads the same messages (56.o). |
| 35, 36, 59, 63 | Checked. The candidate is the whole unignored tree (36.f). The child pointer prefix also turns on the child's CHANGELOG scan, so a child message with an AC id fails the child's next build. |
| 43, 45-47, 50, 51, 55, 57 | Checked at the shared call only (55.f). Stack writes and order go to batch 4. |
| 53-60 | Checked 55, 56, 59. Gaps: `V117` has no workable preview point; `V118` drops the recovery lines. |
| 09, 12, 26, 35, 43, 50, 58-64 | Checked 64. Authority conflict with `V95,103,144` (64.c-e). |

Passed on:

| To | What to check |
|---|---|
| Batch 1 (54, 58) | Make 56.k (dry run) and 36.f (stray paths) part of the batch check before prep. Give the reason for `V106` (main only): Govna has none. Fix the README sentence (56.e). |
| Batch 2 (16, 18) | Whether `T4-5` stays reachable in `gavel`. A message that leaves out a same-release AC erases that number's only trace (56.o). `T53` "status by phase" against `gavel`'s phase model. |
| Batch 3 (32, 35) | Home for the pointer form (56.g). Hazard: pointer text in fences, prose, or DOC direction lines (`doc/plan.md`) is deleted. The scan uses word boundaries (`go-u/build.sh:2319`) but the parse does not. |
| Batch 4 (57) | Rust and Swift run a post-change build after deleting ACs: a failure leaves the deletions (D4). Swift prep installs during prep (`swift-u/build.sh:1023-1024`). Rust and Swift prep skip `_plan_check` before writes. D3 and D7 live in the stack callers. |
| Batch 6 (61, 63) | Starters for `.gitignore` (36.c, 36.d). A missing child folder escapes the override check (`go-u/build.sh:2197`). Spec251-262 report text. |
| Batch 2 (26) | Child identity in the evidence snapshot (`go-u-k/govna/development-cycle.md:18`). |

## 5. Script and canon defects

| ID | Defect | Where | Severity | Confirmed by |
|---|---|---|---|---|
| D1 (known, extended) | Prep reads `AC[0-9]+` inside words. Spec601 specifies the same loose pattern, so fix the spec too. No test covers a boundary. | `go-u/build.sh:2627`; same line range in `rust-u:2236`, `swift-u:1728`, `doc:688`; Spec601 | High | Code, plus extracted-function repro |
| D2 (known, extended) | The sweep (a) ignores fences, (b) removes any line with a matching pointer, not only IE items, beyond Spec607, (c) removes a whole IE that also points at an unshipped AC, (d) drops every line with the same text, and (e) is checked by itself, so verification passes. The dry run prints each matched text once and hides duplicates. | `go-u/build.sh:2669-2715,3162-3165` | High | Repro: a fenced block emptied; prose and IE7 (`ac12` plus `ac13`) removed |
| D3 (new) | Rust, Swift, and DOC prep accept a message with `\|`, LF, or CR. They insert the row, delete ACs, and sweep `plan.md`, then fail in `_prep_verify_shared_result`. | `rust-u/build.sh:1238-1253`; `swift-u/build.sh:919-926`; `doc/build.sh:257-258` | Medium | Code reading |
| D4 (new) | A prep that fails after a write has no rollback and no recovery text. A rerun hits the CHANGELOG guard or a missing AC file. A deleted untracked AC remains only as unreachable objects from the before-snapshot, whose hash is not printed. | `go-u/build.sh:1504-1540,2592-2596,2662-2664,3241`; Rust post-change build `rust-u/build.sh:1393-1394` | Medium | Code reading |
| D5 (new) | After a successful commit, a failed tree or message check prints no recovery lines. A commit-msg hook that rewrites the message leaves a clean tree that the retry check refuses. | `go-u/build.sh:3010,2925` | Low | Code reading |
| D6 (known 7) | DOC, Rust, and Swift prep accept versions release refuses | `doc/build.sh:252`; `rust-u:1240`; `swift-u:921` | Medium | Code |
| D7 (new) | Rust dry run omits `plan.md` removals; Swift prints only generic lines | `rust-u/build.sh:1425-1441`; `swift-u/build.sh:1006-1016` | Low | Code |
| D8 (canon) | Govna README says prep rejects a partial batch | `Read:161`; `go-u/README.md:23`; `doc/README.md:23` | Medium | `git show 52528ab` |
| D9 (canon) | `B88-89` (500 characters, `\|` escape) contradict prep's row; `B71-72` say "Go" for every stack | `go-u/govna/build-release.md` | Low | Code |
| D10 (template) | `.env` ignored only for Go; release commits every unignored file | `internal/canon/assets/stack-ignores/rust.txt`, `swift.txt`; DOC base | Medium | Render diff |
| C1 (`gavel`) | `V59` keeps unrelated changes; `V94` commits the whole tree | `V59,94` | High | Code (`go-u/build.sh:2866`) |
| C2 (`gavel`) | `V117` "check its preview": no point exists under `--yes` | `V117` | Medium | `go-u/build.sh:2966-2970` |
| C3 (`gavel`) | No child release authority; `V144` skips the approval lines in `## Child Releases` | `V95,103,144` | Medium if parents stay | Render diff |

All D items were read in code. Only D1 and D2 were reproduced, by running the three pure functions copied
from `go-u/build.sh` on a scratch `plan.md`. I did not run `build.sh`.

## 6. Questions for the Director

1. Do parents and children stay in `gavel`?
   Recommendation: yes; parent-repo uses them (Hist v0.52.0).
   Then add four lines to `## Release`, gated on `govna/children.txt`: 64.c, 64.d, 64.e, and 64.k.
   Point `V100` at `## Child Releases` too.
2. Should `gavel` require a dry run and a stray-path check before every prep until Govna fixes D1 and D2?
   Recommendation: yes for both.
   In Rust and Swift, also search `plan.md` for each `govna/ac<N>-` pointer, because their dry runs hide removals (D7).
3. Should D1-D5 and D10 go to Govna as one AC?
   Recommendation: yes, with D1 and D2 first; all twelve local repos run this code.
   Suggested fixes: a boundary-aware parse; a fence-aware, IE-only removal by line number; and a check that does not reuse the removal routine.
4. How should the batch-equality contradiction be settled?
   The evidence settles it: the agent owns batch equality.
   Recommendation: reword the README sentence to "Package rejects" and credit no script with it.

## 7. Evidence limits

- I ran no prep, release, or build. Only D1 and D2 were reproduced, with copied pure functions.
- I did not test Git hooks, signing, or push failures against a real remote. D5 comes from reading the code.
- I read the Rust and Swift prep callers only around the shared calls. Their stack writes belong to batch 4.
- I did not read Swift edit-mode detection or Rust `.cargo/config.toml` parsing.
- No child release flow has run end to end, per Govna's own risk note (Hist v0.52.0). I did not run one.
- I did not verify that `git fsck` recovers the unreachable before-snapshot. D4's recovery path is inferred.
- I found no reason for `A469-470`, `B88-91`, or `V106` beyond the bootstrap commit or `gavel` itself.
