# Job map for step 3 (2026-12-12)

Where each of Govna's 64 jobs lives in `gavel`, and how small it can get. Read only; nothing changed.

Short forms:

- `V<n>`: line n of `canon/AGENTS.md`. `A<n>`: line n of the `go-u` render's `AGENTS.md`.
- `b<N>:<id>`: a call in `trial/reviews/batch-<N>.md`. "Walk": `scenario-walk.md`. "Codex": `codex-on-walk.md`.
- `T<n>`: a tool candidate from the walk, section 6.
- "est." marks every estimate. A number without "est." is a `wc -l` count.

## 1. Footprint today and proposed

How I counted:
- Today: `wc -l` on the v0.140.0 renders (`renders/`). Physical lines, blank lines included.
- Proposed: today's lines minus the cuts and plus the adds that the calls name. All are est.
- Proposed takes the call that wins in section 3, and my recommendation on each open decision.
- `build.sh` keeps today's count. Its cuts and the tools' adds come in the running step.

`go-u` render (what `parle` uses), plus `gavel`'s contract:

| File | Today | Proposed | Change |
|---|---:|---:|---:|
| `AGENTS.md` (Govna render) | 592 | 124 est. | -468 |
| `govna/README.md` | 13 | 0 | -13 |
| `govna/roles.md` | 65 | 0 | -65 |
| `govna/ac-template.md` | 53 | 42 est. | -11 |
| `govna/development-cycle.md` | 70 | 0 | -70 |
| `govna/development-guidelines.md` | 123 | 47 est. | -76 |
| `govna/build-release.md` | 116 | 53 est. | -63 |
| `govna/audit.md` | 161 | 0 | -161 |
| `govna/metadata.txt` | 4 | 0 (kept in `parle` until the binary decision) | -4 |
| `govna/canon-baseline.txt` | 17 | 0 (same) | -17 |
| `README.md` starter | 23 | 11 est. | -12 |
| `arch.md` starter | 54 | 38 est. | -16 |
| `plan.md` starter | 12 | 12 est. | 0 |
| `CHANGELOG.md` starter | 5 | 5 | 0 |
| `.gitignore` starter | 35 | 35 | 0 |
| **Subtotal, no `build.sh`** | **1,343** | **367 est.** | **-976** |
| `build.sh` (Go) | 3,558 | 3,558 (running step) | 0 for now |
| **Total `go-u`** | **4,901** | **3,925 est.** | **-976** |
| `canon/AGENTS.md` (`gavel` today; not in the total) | 146 | 124 est. | -22 |

Files and lines that only other profiles add:

| File | Profile | Today | Proposed | Change |
|---|---|---:|---:|---:|
| `AGENTS.md` additions | parent (`-k`) | +20 | 0 (trigger sits in every CODE contract) | -20 |
| `govna/build-release.md` `## Child Releases` | parent | +26 | 0 (moves to `children.md`) | -26 |
| `govna/development-cycle.md` child notes | parent | +13 | 0 (moves to `children.md`) | -13 |
| `govna/audit.md` additions | parent | +3 | 0 | -3 |
| `govna/children.md` (new) | parent | 0 | 40 est. | +40 |
| `AGENTS.md` pointer | child | 8 | 8 (bytes kept) | 0 |
| `.gitignore`, `CHANGELOG.md` | child | 35, 5 | same as the stack starter | 0 |
| `AGENTS.md` orphan note | orphan | 5 | 5 (bytes kept) | 0 |
| `AGENTS.md` | DOC | 539 | 117 est. (DOC variant) | -422 |
| `govna/editing-cycle.md` | DOC | 69 | 0 | -69 |
| `govna/editing-guidelines.md` | DOC | 48 | 26 est. | -22 |
| `govna/release.md` | DOC | 80 | 15 est. (a block; see G14a) | -65 |
| `build-release.md`, `development-guidelines.md` | Rust | 143, 155 | 57, 59 est. | -182 |
| `build-release.md`, `development-guidelines.md` | Swift | 113, 128 | 50, 46 est. | -145 |
| `build.sh` | Rust, Swift, DOC | 3,025, 2,501, 1,532 | same (running step) | 0 for now |

The `govna` binary: Go code in `~/code/govna` at `7de784a`, `wc -l` per package. Test lines count
`*_test.go`. The benchmark test data (1,280 and 1,375) is left out. Proposed is the small binary of
G15a decision 2; during the proof in `parle`, hand copying stands in for it (0 lines).

| Area | Packages | Non-test | Test | Proposed non-test |
|---|---|---:|---:|---:|
| render | `render` | 348 | 759 | 300 est. |
| audit | `audit` (with identifier and reference checks) | 2,491 | 4,886 | 300 est. (read-only check) |
| apply | `apply` | 749 | 1,500 | 0 |
| remove | `remove` | 593 | 580 | 0 |
| suspend | `suspend` | 485 | 606 | 0 |
| emission of adoption ACs | `emission` | 230 | 174 | 0 |
| canon selection, `plan.md` conform | `canon` Go code | 1,222 | 6,606 | 300 est. |
| other | `cmd/govna` 362, `repository` 839, `update` 311, `help` 129, `usererr` 9 | 1,650 | 1,924 | 600 est. |
| **Binary total** | | **7,768** | **17,035** | **1,500 est.** (tests about 1,500 est.) |
| `build.sh` tests | `buildtest` | 0 | 8,808 | go with `gavel`'s `build.sh` |
| canon assets, not Go | `internal/canon/assets`, 62 files | 9,809 | - | become `gavel`'s masters |

- The assets are the masters of the rendered files above, not extra lines: 2,602 contract and doc
  templates; 7,207 `build.sh` templates and shared scan parts.

Totals by part (CODE `go-u`):

- Contract, docs, starters: 1,343 to 367 est. (-73%). Parent extra: 62 to 40 est.
- `build.sh`: 3,558, cut in the running step. Binary: 7,768 to 1,500 est. (0 during the proof).
- DOC contract, docs, starters: 1,100 to 243 est. (-78%).
- Not copied into a repo: `upkeep.md` 9 to 13 est.; adoption list in `gavel`'s `arch.md` 10 est.
- `parle` today: `AGENTS.md` 149, hand-kept Govna docs 625 (with `preserve.txt` 3), `build.sh` 3,594 (v0.139.0).

## 2. Map summary

"Govna" counts `go-u` lines by section (sections split at the lines in each group's "Today"). The 23 rows add up
to 1,343. "V" counts `canon/AGENTS.md` lines (sum 146). Proposed counts are `go-u` files, all est.

| Group | Jobs | What it does | Today | Proposed | Profiles | Open |
|---|---|---|---|---|---|---:|
| G1 | 01 03 05 09 10 12 | Who decides; what rules govern | Govna 118; V 29 | 33 est.: V 28, guides 5 | All | 3 |
| G1b | 11 13 | Sub-agents and `parle` reviews | Govna 38; V 20 | V 17 est. | All | 4 |
| G2 | 02 07 08 30 | Rule writing, defects, upkeep | Govna 77; V 1 | V 1; `upkeep.md` 13 est. | All | 3 |
| G3 | 04 | Plain reports and decision requests | Govna 26; V 9 | V 1 est. | All | 2 |
| G4 | 25 27 28 29 | Final review, findings, self-check | Govna 101; V 12 | V 9 est. | All | 3 |
| G5 | 26 49 | Which check runs; what counts | Govna 79; V 5 | 18 est.: V 5, guide 13 | All | 4 |
| G6a | 14-18 | Direct or AC; write the AC | Govna 81; V 18 | 55 est.: V 13, template 42 | All | 5 |
| G6b | 19-23 | Approval, plan review, scope, fixes | Govna 122; V 14 | V 11 est. | All | 4 |
| G7 | 24 33 40 42 | Same-pass docs, tests, product docs | Govna 107; V 8 | 66 est.: V 8, guide 9, starters 49 | All | 2 |
| G8 | 31 32 | Ideas in `plan.md` | Govna 37; V 1 | 13 est.: V 1, `plan.md` 12 | All | 3 |
| G9 | 35 | No AC numbers in lasting text | Govna 11; V 0 | 0 (words in V113, V114) | All, child | 2 |
| G10a | 37 38 39 41 | Data, migration, errors advice | Govna 39; V 0 | 0 (1 template line in G6a) | CODE | 2 |
| G10b | 43 44 | Dependencies and stack practices | Govna 27; V 0 | guide 8 est. | CODE | 2 |
| G11 | 45 47 | Utility help and versions | Govna 59; V 1 | guide 26 est. | CODE | 3 |
| G12 | 48 | DOC links and editing | Govna 0 (DOC 48+); V 0 | DOC guide 26 est. | DOC | 2 |
| G13 | 50 51 52 57 | Stack builds, installs, Rust token | Govna 5 + `build.sh`; V 0 | guide 3 est. + `build.sh` | CODE, child | 3 |
| G14a | 34 53 54 58 60 | Release batch, version, authority | Govna 126; V 22 | 46 est.: V 21, guide 25 | All | 4 |
| G14b | 55 56 | Message, CHANGELOG row, AC cleanup | Govna 27 + `build.sh`; V 3 | 20 est.: V 4, guide 11, starter 5 | All | 3 |
| G14c | 36 59 | What ships; publish; recover | Govna 38 + `build.sh`; V 3 | 39 est.: V 4, `.gitignore` 35 | All | 4 |
| G15a | 06 46 61 | Canon copies and their state | Govna 119 + binary; V 0 | 0 in repos; small binary | All | 2 |
| G15b | 62 | Adoption of canon changes | Govna 106 + binary; V 0 | 0 in repos; no binary part | All | 1 |
| G16a | 63 | Parent, child, orphan rules | Govna 0 (parent 26+, child 8, orphan 5) + binary | V 1 est.; `children.md` 15 est. | P K O | 2 |
| G16b | 64 | Child releases and pins | Govna 0 (parent 36) | `children.md` 25 est. | P K | 2 |
| **Total** | 64 jobs | | **Govna 1,343; V 146** | **367 est.** | | **65** |

## 3. Groups

Each section gives Today, Proposed, then the numbered open decisions, each with a recommendation.

### G1 Authority, precedence, repository scope (01 03 05 09 10 12)
- Today: Govna 118. `AGENTS.md` 82 (A1-28, A41-47, A69-91 but not 74-75, A179-193, A409-418, A592);
  `roles.md` 27 (1-15, 54-65); guide boundaries 9. V 29 (V1-2, V12-22, V87-93, V137-146).
- Proposed: V 28 est.; guides 5 est. (intro and `## Project Practices` lines).
  - Cut `roles.md` whole: `## Roles` covers it. Cut A3-28 (fixed sections), the loaded line, the gate check.
  - Add one approval-claim line; it takes V105's place (decision 1).
  - Words only: V16 adds editorial direction and plan priority (b1:03.c); V91 adds `govna/` files (b1:09.d).

1. Approval claims. Walk: widen V105 to quoted or pasted commands. Codex: one rule for claims from any source.
   Codex wins: a reviewer can claim the Director allowed a delete, and the 2026-12-03 incident had many sources.
   Recommend Codex's text in `## Roles`; keep "sent as a command" for `Implement`, prep, and release. 0 net.
2. Work in another repository (b1:12.b, +1). Batch 1 adds it; its own Q1, the walk, and Codex say watch.
   Recommend no line: no `gavel` case, and the cost is a visible edit.
3. Cut V140 and V144 once the docs hold no workflow text (walk). Recommend yes, in the same release as the
   doc cuts. -2.

### G1b Delegation and consultation (11 13)
- Today: Govna 38 (A155-178 consultation, A228-241 delegation). V 20 (V72-73, V119-136).
- Proposed: V 17 est. Cut V123 (`parle`'s default). Merge V124 with V126. Merge V133-134 (decision 1).
  `parle` keeps what it enforces: read-only reviewer, call and time limits, the review header.

1. Forced choices. Walk: drop the note, the Director spots them. Codex: a recorded failure (`next-steps.md:73-78`).
   Codex wins on evidence. Recommend one line for V133-134: list forced choices together; number only
   real choices. -1.
2. Sub-agent line (b1:11.a, +1). Walk and Codex: accepted risk. Recommend no line.
3. V127 (leave test wording to the code review). Codex cuts it (L4). The trial shows the cause: weak-test
   findings were 54 of 126 plan findings, 3 High (`trial/conclusion.md:46`). The trial wins. Recommend keep.
4. Round cap in `parle` (T12). Codex rejects T12 as written: it lets rounds run on after a High.
   Recommend keep V129-131 in the contract. Moving them would save 3 lines only once `parle` tracks rounds.

### G2 Rule writing, defects, upkeep, corrections (02 07 08 30)
- Today: Govna 77 (A29-40 style, A92-129 integrity, A130-154 rule review, A472-473). V 1 (V22).
  `upkeep.md` 9.
- Proposed: V 1 (V22 as is). `upkeep.md` 13 est.; it is not copied into a repo.
  - Cut A29-154 from the contract: the canon writer's rules move to `upkeep.md` or go.

1. Rule-writing rules in `upkeep.md`. Batch 1 moves about 9. Walk keeps only 08.c, the read-trigger rule.
   Walk wins: only 08.c has a `gavel` case (blank-line rule went unread). Recommend +1.
2. Copy rules. Walk: 2 lines, copy each change to every adopter. Codex: that overwrites adopter files.
   Codex wins. Recommend 3 lines: install starters once; copy text above each boundary heading and whole
   owned files; copy the stack's `build.sh` to each child in the same change. +3.
3. No agent memory for corrections (b1:30.b, +1). Walk cuts: no incident, and `parle ask -d` names memory
   files. Codex is silent. Recommend no line.

### G3 Communication (04)
- Today: Govna 26 (A48-68, `roles.md` 49-53). V 9 (V3-11).
- Proposed: V 1 est. The chat lines go to each agent's preferences, which already hold them (lesson 1).

1. Move V6-9 and V11 to the preferences. Batch 3 would keep V11 with an exception for the `→` pointer.
   Batch 1, the walk, and Codex move it: it is chat style, and the move ends the `→` clash at 0 lines.
   Recommend move. -5.
2. Fold V5 and V10 into one plain-language line under `## Plan` (Codex, -3). Recommend yes.

### G4 Closure, acceptance, findings, self-review (25 27 28 29)
- Today: Govna 101 (A311-345 Ratify, A475-502 review style, `roles.md` 16-43 self-review,
  `development-cycle.md` 34-43 closure audit). V 12 (V69-71, V75-81, V83, V86).
- Proposed: V 9 est. Cut the closure audit, finding IDs, three-part self-review, and Ratify.
  The `parle` code review (V72) and the release command as acceptance (V109) replace them.

1. Test duties. Batch 2: three new lines. Walk: words in V81 and V112, but its V112 can block a
   post-release check forever. Codex wins: V81 asks a result for each automated test and leaves manual tests
   to the Director; V112 needs each pre-release gate to pass. Recommend Codex. 0 lines.
2. Meaning of High in self-review, and High settled by Out Of Scope (b2:28.m, 28.n, +1).
   Walk: the fallback is rare and `parle` defines High. Recommend no line.
3. Cut V78 and V83 (walk; `parle guide` asks for counts and one line per finding). Merge V75 and V76 (Codex).
   Recommend all three. -3.

### G5 Evidence and validation choice (26 49)
- Today: Govna 79 (A346, A516-540 build verification, `development-cycle.md` 13-33 evidence snapshot,
  `build-release.md` 1-30 and 39-40). V 5 (V65-68, V111).
- Proposed: 18 est.: V 5 and `build-release.md` 13. Cut the evidence snapshot (no Ratify in `gavel`).

1. Build skip (V66). Walk: keep as is. Codex: narrow it to an edit of the active AC alone, keeping
   "Otherwise". Codex wins: the walk misses a mixed tree with no passing build, and the Director chose a
   full build for the mixed case (Govna v0.79.0). Recommend Codex. 0 lines.
2. DOC check line. Batch 2: run the checks `## Project Rules` names. Batch 4: skip `./build.sh`.
   Batch 2 wins (walk, Codex): `bits` has its own check script. Recommend one DOC line for V65-67. DOC -2.
3. Send diagnostic output outside the repo (b2:49.j, +1). Walk cuts: no case, and the G14c check catches a
   stray binary. Recommend no line.
4. Cut `build-release.md` 17-30, the command examples (Codex, -14; the script prints usage).
   Recommend yes.

### G6a Direct work, AC writing, tests, handoff (14 15 16 17 18)
- Today: Govna 81 (A242-261, A463-465, A573; `ac-template.md` 48; `roles.md` 44-48;
  `development-cycle.md` 67-70). V 18 (V23-33, V36-39, V44-45, V84).
- Proposed: 55 est.: V 13, `ac-template.md` 42. Cut stubs, the file-count rule, the Operator AC rules.

1. Move V36, V38, V39 into the template (walk, -3). Cut V37: the template already says one test per
   behavior (Codex, -1). Recommend both.
2. V45, the 150-line alert. Walk cuts it on wrong grounds: the template has no size limit (Codex).
   Codex still cuts it as an accepted risk. Recommend cut. -1.
3. Post-release tests. Walk: words in V101 only, which leave no record. Codex wins: keep the timing labels;
   report each post-release check, and keep it under CODE `history.md` Risks, before prep deletes the AC.
   DOC has no `history.md`, so DOC only reports it. Recommend Codex; T4 deferred. 0 lines.
4. Template cuts: T7, T21, T34-38 (notes) and T11-13, T22, T27 (Codex); add one migration prompt (G10a).
   Recommend yes. -11.
5. DOC content entries go direct (b2:14.i, +1 DOC). Walk: V26-30 cover the choice. Recommend no line.

### G6b Approval, plan review, readiness, scope, correction (19 20 21 22 23)
- Today: Govna 122 (A202-227 supporting edits, A262-310 phases, A358-369 and A384-393 advancement,
  A419-431 readiness, `development-cycle.md` 1-12). V 14 (V40-43, V46-49, V53-57, V74).
- Proposed: V 11 est. Cut the six phases, automatic steps, and the bounded completeness exception.

1. Merge V46 and V49: only `Implement`, sent as a command, approves (walk, Codex). It replaces b1:10.a,
   b2:19.f, and b2:19.g. Recommend yes. -1.
2. Scope growth. V74 beat V57 three times in the trial. Recommend the batch 2 rewords of V41 and V74, words
   only. Skip b2:21.g (+1): the Director reads the plan at the stop (walk).
3. Merge V53 with V54, and V55 with V56-57, keeping the test and doc exception (Codex). Recommend yes. -2.
4. Ask which AC `Implement` means (b2:19.g, +1). Walk: V32 allows one plan at a time. Recommend no line.

### G7 Same-pass changes, product docs, propagation, tests (24 33 40 42)
- Today: Govna 107 (A455-462, A471, A474; guide 20: propagation 32-39, testing 51-56, alignment 107-112;
  `README.md` 23; `arch.md` 54). V 8 (V50-52, V58-62).
- Proposed: 66 est.: V 8; guide 9 (propagation 5, testing 4); `README.md` 11; `arch.md` 38.
  "Keep `build.sh` self-contained" (guide 37-38, `build-release.md` 9) moves to `gavel`'s own upkeep.

1. Starters. `gavel` has none. Recommend masters in `canon/`, installed once (G2 decision 2):
   `README.md` keeps 1-8 plus one governance line; `arch.md` drops 22-31 (core files) and 36-41 (lifecycle).
2. Guide `## Documentation Alignment` (107-111). Batch 3 keeps 24.h (check each referenced path).
   Codex cuts the section: the `arch.md` boundary sits in its starter, V62 covers alignment, and the
   propagation rule already says to search for the changed pattern. Codex wins. Recommend cut. -6.

### G8 Ideas and numbering (31 32)
- Today: Govna 37 (A466-467; `development-cycle.md` 44-66; `plan.md` 12). V 1 (V82).
- Proposed: 13 est.: V 1, `plan.md` 12. `development-cycle.md` goes; its build-checked rules go with it.

1. AC pointers (` → govna/ac<N>-<slug>.md`). Batch 3 keeps them. Walk and Codex: write no new pointers;
   V115 removes the shipped idea by hand. Walk and Codex win: prep's sweep is unsafe until it is fixed.
   Recommend no new pointers. Existing pointers stay guarded (G14b decision 1).
2. `plan.md` header. Walk: the build checks it all. Codex: the build ignores a malformed item start and
   allows number gaps. Codex wins. Recommend one item-form example and the next-number rule. +2, -2 link.
3. Defer only on the Director's word, with the reason (b3:31.d). Walk: no case. Recommend no line.

### G9 Durable identifiers (35)
- Today: Govna 11 (A571-572, A574-582). V 0 (words in V113). Build: Go 2249-2342 scan, 1091-1139 lint.
- Proposed: 0 lines. The scan in `build.sh` carries the job (lesson 3).

1. List the allowed places for bare identifiers (b3:35.b, +1 to +3). Walk: the build fails on each case,
   so the failure is seen. Codex ranks T7, a clearer scan message, first. Recommend no line; add T7.
2. "No `AC` and digits inside another word" in V114 (b5:55.d). It guards the `MAC12` loss until T3.
   Recommend keep these words. 0 lines.

### G10a Data identity, migration, integration, errors (37 38 39 41)
- Today: Govna 39 (A567-570; guide 8-31 and 40-50). V 0; V29-30 force an AC for these changes.
- Proposed: 0 in the guide; one migration prompt in the template (counted in G6a).

1. Cut the general advice (guide 8-31, 40-50). Batch 3 keeps it; every reason is "none found". Walk and
   Codex cut it (lesson 4). Recommend cut. -35.
2. Migrations. Codex: guide 19-22 protect old data, and an AC alone adds no compatibility test.
   Recommend one template prompt in place of those four lines (+1 template).

### G10b Dependencies, toolchain, practices (43 44)
- Today: Govna 27 (A545-547, A583-584, A587-591; guide 57-63, Go practices 113-122). V 0.
  Rust practices 42, Swift practices 15.
- Proposed: Go practices 8 est. Cut lines the script guarantees (Go toolchain, Swift 6, Rust fmt and Clippy).

1. Generic dependency advice (guide 57-63). Codex drops it and keeps the stack exceptions. Batch 3 keeps it.
   Codex wins (lesson 4). Recommend cut. -7.
2. Pin versions, record reasons to stay old, follow patterns, no vendor names (b3:43.a-b, 44.a, 44.c, +4).
   Walk: no reason found. Recommend no lines.

### G11 Utility help and versions (45 47)
- Today: Govna 59 (guide `## CLI Usage Formatting` 64-106; `build-release.md` 41-54; A585-586). V 1 (V64).
- Proposed: CLI section 26 est., in every CODE copy. V64 moves into it. Swift loses its version lines,
  as the Director decided.

1. `## Independent Utility Versions`. Batch 6 ships it whole. Batch 3 cuts it; the walk agrees (the
   scripts carry the checks). Codex adds one Go and Rust line: a changed secondary utility must raise its
   version; the Go primary is set by prep. Codex wins: a changed secondary can ship with the old version and
   pass every probe. Recommend cut the section, add that line. -13.
2. CLI detail. Codex drops renderer design, colors, and alignment (73-74, 84-96, 98, 100-101, 105).
   Keep what users depend on and the README usage rule. Recommend Codex. -19.
3. Ship the CLI section in every CODE profile, with no scope line (b6:46.d, walk). It ends the first-utility
   trigger (G15a). Recommend yes. No-utility repos gain about 26 lines est.

### G12 DOC editorial integrity (48)
- Today: DOC only: `editing-guidelines.md` 48, `editing-cycle.md` 34-42, DOC `AGENTS.md` lines. V 0.
- Proposed: `editing-guidelines.md` 26 est., named by the DOC contract. `editing-cycle.md` goes.

1. Guide cuts. Codex drops heading, layout, and typography advice (21-37) and folds 41-45 into the
   cross-reference section and V62. Batch 3 keeps most. Codex wins (lessons 1, 4). Keep the link checks.
   Recommend Codex. -22.
2. A DOC review line for links (b3:48.f, +1). Walk: the guide covers it. Recommend no line.

### G13 Stack builds, installs, Rust token, release adapters (50 51 52 57)
- Today: Govna 5 (`build-release.md` 70-74), plus most of each `build.sh`. Rust adds `build-release.md`
  15-43 and Rust practices lines. V 0.
- Proposed: guide 3 est.: B71-72 say every stack writes snapshot objects; B78 per stack. Cut B70.
  `build.sh` stays whole until the running step.

1. "Full build" means `./build.sh` with no target names (b4:50.b), in V67 and V111. A Go scoped build skips
   shared tests. Walk and Codex agree. Recommend these words. 0 lines.
2. Rust doc cuts: research text B15-26, `refresh-validation-token` (B33-34, L137), script descriptions
   (B36-39, L139-140), B41-42. Keep the token handoff (B96-98) without "Ratify". Recommend yes. Rust -20 est.
3. Rust library crates fail the build (U2). Walk and Codex accept it as a visible limit. Recommend no line;
   fix with T14 in `gavel`'s `build.sh`.

### G14a Release batch, version, history, authority (34 53 54 58 60)
- Today: Govna 126 (A194-201, A347-357, A370-383, A394-408, A503-515, A541-544, A548-566;
  `build-release.md` 31-38, 55-60, 75-80, 94-115). V 22 (V34-35, V85, V94-110, V112-113).
- Proposed: 46 est.: V 21; guide 25 (checklist 9, final-message check 5, history format 11).
  Cut the named-batch form, projected-batch `fit`, and `## Completed Release`. V105 moves to G1.

1. V106, release only from `main`. Walk cuts it. Codex keeps it: the script accepts a feature branch.
   Codex wins. Recommend keep until T9. 0.
2. DOC release text. Codex: drop `govna/release.md` (80) for a short block: scheme, dated tag and letter,
   message, prep, printed command. Recommend a block of about 15 lines est. in the DOC contract.
3. `## Release History Format`. Codex cuts sentence length and wrapping (102-110) and states no backfill
   once (111-112). Batch 1 limits V113 to CODE and skips empty sections. Recommend both. -10.
4. Version order. Walk accepts it, citing the printed class. Codex: the class reports a downgrade as
   MINOR. Codex wins. Recommend "above the latest tag" in V102 (0 lines) until the script checks it.

### G14b Prep inputs, CHANGELOG row, AC cleanup (55 56)
- Today: Govna 27 (`build-release.md` 61-69 and 81-93; `CHANGELOG.md` 5). Build: Go 1441-1543,
  2543-2746, 3117-3302. V 3 (V114-116).
- Proposed: 20 est.: V 4; guide 11 (step 1 at 8, CHANGELOG 3); `CHANGELOG.md` 5.

1. Pre-prep `plan.md` check (R3, High). Walk: `git status` and `git diff` show every loss. Codex: they miss
   a new fenced pointer example that prep removes. Codex wins. Recommend one line until T3: before prep,
   find each selected `govna/ac<N>-` pointer in `plan.md`, and stop unless it ends an idea. +1.
2. Message check before prep. Walk cuts `fit`. Codex keeps `fit` on the final message for Rust, Swift,
   and DOC, whose prep writes before it rejects `|` or a line break. Codex wins. Recommend words in V114
   until T2. 0 lines.
3. `## CHANGELOG Conventions`. Codex: keep the starter and the script's shape check (-13). Batch 5 keeps
   "no backfill". Recommend heading plus "prep writes each row; leave old rows and add no backfill". -10.

### G14c What ships, publication, recovery (36 59)
- Today: Govna 38 (A468-470; `.gitignore` 35). Build: Go 2748-3384. V 3 (V63, V117-118).
- Proposed: 39 est.: V 4; `.gitignore` 35. Stack `.gitignore` files gain `.env`.

1. Candidate check (R5, High). Walk: `git status` and `git diff` before the run. Codex: plain status hides
   files in a new folder, so a `.env` ships under `--yes`. Codex wins. Recommend one line: list every path
   with `git status --porcelain --untracked-files=all`; stop on any path outside the batch. +1 until T1.
2. Add `.env` to the Rust, Swift, and DOC `.gitignore` starters (b5 D10, Codex). Recommend yes. +1 each.
3. V118. Walk keeps it as is. Codex: a release can fail where no `recovery:` line prints, and Rust and Swift
   prep delete ACs before their last build. Codex wins. Recommend: "If prep or release fails, report what
   changed, what failed, and what can be recovered; retry nothing." 0 lines.
4. Scan for home paths before prep (b5:36.b, +1). Walk: no case; V63 states the rule. Recommend no line.

### G15a Canon selection, distribution, repository state (06 46 61)
- Today: Govna 119 (A74-75; `audit.md` 1-83; `govna/README.md` 13; `metadata.txt` 4;
  `canon-baseline.txt` 17). The no-utility render adds A261 (first-utility audit). V 0.
  Binary: `render`, `audit`, `apply`, `remove`, `suspend`, `update`, `repository`, `canon` Go code.
- Proposed: 0 in repos. During the proof, hand copies under the G2 copy rules stand in for the binary.
  Batch 6's "cut as a binary duty" calls mean "not needed during the proof", not final cuts.
- Binary jobs, with home and reason:
  - Render a new repo by flavor, stack, and parent or child (61.a-b): small binary. Picking files by hand
    across 17 profiles is slow and easy to get wrong.
  - Compare copies with the masters (audit's classify, 61.f; `govna version`'s recommend line, 06.d): small
    binary, as a read-only check. It reports same, differs, or missing above each boundary and for whole
    owned files. It writes nothing and needs no hashes.
  - `metadata.txt`, `canon-baseline.txt`, `preserve.txt`, `repo-check.txt` (61.c-d, 61.g-h): cut. The check
    compares with the current master; a person judges each "differs".
  - Apply to an existing repo: merge above the boundary, conform `plan.md`, emit a review AC (61.k): hand
    copy inside a normal AC. The check shows what to copy; the build checks `plan.md`.
  - Utility detection and `-u` (46.b-c): cut. The CLI section ships in every CODE copy (G11).
  - Update line and canon-version compare (06.b-e): cut; keep `--version`. The check replaces them.
  - Suspend and resume (61.l): cut. A Plain session starts in a folder with no `AGENTS.md`.
  - `govna rm` (61.m): cut. Deleting files needs only V90's approval.
  - Audit's identifier and reference checks (`identifiers.go`, `references.go`): cut. `build.sh` runs them.

1. The three `.txt` files. Only the binary reads `metadata.txt` and `preserve.txt`. Rust's `build.sh`
   reads `canon-baseline.txt` only in the cut refresh command. Recommend: `gavel`'s canon ships none;
   `parle` keeps its copies until the binary decision at the end. -24.
2. Small binary scope. Recommend it keeps only render, the read-only check, and `--version`: about
   1,500 non-test lines est., against 7,768. It also is Codex's missed tool. Hand copy until the proof ends.

### G15b Adoption plans and migration (62)
- Today: Govna 106 (A432-454; `audit.md` 84-161; `ac-template.md` 34-38). V 0.
  Binary: `emission` (230), most of `audit` (adoption plans, routing, protected-region checks).
- Proposed: 0 in repos, and no part in the small binary.
  - Emitted adoption ACs, routing, protected-region hashes, baseline last (62.a-h, 62.j-l): cut. With no
    sync, nothing is adopted; a hand copy goes through a normal AC, the build, and the check.
  - `plan.md` conform and the `## Product Direction` move (62.m-n): cut. The build checks `plan.md`.
  - Run the repo check after an update (62.i): V65-68 already do it.
  - Final only if the end decision drops compatibility with `govna audit`; until then, "not needed in `parle`".

1. Adopting `gavel` in a new repo (b6:61.k). Recommend a short list in `gavel`'s own `arch.md` (step 6,
   about 10 lines est.): copy the contract, docs, starters, and stack `build.sh`; then run the full build.

### G16a Parent authority, membership, child entry, orphan (63)
- Today: Govna 0 in `go-u`. Parent render: `AGENTS.md` K421-427, `development-cycle.md` +13,
  `audit.md` +3. Child pointer 8; orphan note 5. Build: Go 1971-2247.
- Proposed: V 1 est. (trigger, every CODE contract); `children.md` 15 est.; pointer 8 and orphan 5 kept.
  `children.md` holds child scope, folder access, no identifiers in child messages, and add or drop by hand.
- Binary jobs (`apply --child`, `rm --child`, `emission/profile.go`, child parts of `repository`):
  - Add or drop a child, copy its files, write the orphan note (63.e, h, k, n): hand, as the Director decided.
  - First or last child changes the parent's files (63.q): a hand step in `children.md`.
  - Registry parse and child build checks (63.o): already in `build.sh`.
  - Child pointer bytes and child `build.sh` equal to the parent's (63.l, 63.p): the small binary's check.
  - Suspend's child warning (63.t): cut with suspend.

1. Trigger wording. Walk: "when a request adds or drops a child, or `govna/children.txt` exists".
   Codex: after the last child, a header-only registry still fires it; a first child has no local file.
   Codex wins. Recommend one permanent line: first-child requests read the master in `gavel`; otherwise
   read the local `govna/children.md` while the registry names a child. +1.
2. Orphan note bytes. b6:63.n rewords it. Walk and Codex keep the bytes until the binary decision.
   It still says "Run `govna apply`", so a peer promotion replaces it at once. Recommend keep bytes. 0.

### G16b Child development, release, pins, recovery (64)
- Today: Govna 0 in `go-u`. Parent render: `build-release.md` `## Child Releases` 26, `AGENTS.md`
  K428-437. Build: Go override checks 2009-2061 and child builds 2132-2247.
- Proposed: `children.md` 25 est.: changed-child test, release order, pause, pins, forward fix,
  `history.md` line. Drop the Go-only `go.mod` report line for Rust and Swift (b6 D4).

1. Release authority. Walk: reword V95 only. Codex: V103 still allows one release. Codex wins.
   Recommend: V103 authorizes the applicable release procedure once; `children.md` owns the child order,
   pause, failure, and forward fix. Keep `Package` apart from `rel`. 0 lines.
2. Child diff for review (Codex). `parle ask -d` in the parent cannot see a sibling repo. Recommend one
   `children.md` line: send each changed child's diff for review. +1.

## 4. Tools

Candidates that survive Codex's check, in its order. All land in `gavel`'s own `build.sh` in the
running step. Line counts are what they would replace.

| Rank | Tool | Group | Replaces |
|---|---|---|---|
| First | T2 full message check in every prep | G14b | `fit` words in V114; `build-release.md` 63-65 (3) |
| First | T7 scan message names the allowed places | G9 | b3:35.b (1-3 never added); identifier words in V113-114 |
| First | T8 `plan.md` messages; flag bad item starts | G8 | `plan.md` header rules (2 est.) |
| First | T3 sure AC parse; IE-only sweep outside fences | G14b, G9 | G14b line 1 (1 est.); V114 `MAC12` words |
| First | T5 prep rollback, or print the snapshot | G14c, G13 | prep half of V118 (words) |
| First | T9 release branch check, before prep writes | G14a | V106 (1) |
| Next | T1 candidate equals the reviewed batch | G14c | G14c line 1 (1 est.); V117 words |
| Next | T10 DOC `./build.sh` runs the checks | G5, G12 | DOC check line (1); repo-owned checks stay |
| Next | T14 Rust library crates | G13 | none; fixes a visible failure |

- Deferred: T4 post-release record (G6a; V101 and V113 words). T13 `parle` reminder (G1).
- Rejected: T6 (conflicts with hand-managed children), T11 (reopens a rejected design), T12 as written.
- Missed tool: read-only canon comparison. It goes in the small binary (G15a decision 2); it replaces no line.

## 5. Notes

- No count of `canon/AGENTS.md` after the merges exists. 124 est. comes from the walk's 129 and Codex's
  changes. The DOC variant (117 est.) and `children.md` (40 est.) are unwritten.
- Today's split by group follows section headings. A few sections mix two jobs; I gave each line to one group.
- `build.sh` cut sizes are not counted: the Rust refresh command (`rust-u/build.sh:983-1061`), recovery text
  that names `govna audit`. Tool sizes are not estimated.
- I did not count Rust and Swift no-utility or parent docs by section. Batch 4 reports that the utility and
  child deltas are the same text on every stack.
- `parle`'s `build.sh` (3,594) is the v0.139.0 script, not the v0.140.0 render (3,558). I did not diff them.
- Line numbers in the reports were not all re-checked. I re-read A41-54, A69-91, A181-201, A340-393,
  A455-474, A495-515, A541-592, `build-release.md`, the template, and the starters.
- Binary counts are per package, not per job. `repository` and `canon` serve several areas; I put them
  under "other" and "canon". The small binary's 1,500 est. is a guess from the kept packages' sizes.
- `next-steps.md:28` ("`gavel` stays a set of files with no tool of its own") no longer matches the
  Director's plan for a small binary and `gavel`'s own `build.sh`.
- Not checked: agent behavior, any build, prep, or release. I ran no `govna` command.
