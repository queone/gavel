# `build.sh` map by job (2026-12-12)

Govna's `build.sh`, split into parts by job, with proposed cuts and fixes. It fills the `build.sh` gap in
`job-map.md`. Read only; nothing ran.

Short forms:

- `P<n>`: a part of the Go script (section 1). Job IDs are the 64 jobs of `job-map.md`.
- `b<N>`: `trial/reviews/batch-<N>.md`. `T<n>`: a tool candidate (walk section 6, Codex order).
- "est." marks every estimate. A number without "est." is a count from the v0.140.0 renders.

Two facts first:

- `parle`'s `build.sh` (3,594) is Govna's root script, byte for byte. It is the `go-u` render (3,558)
  plus 36 lines of Govna's canon-version check (`_validate_root_canon_version`, `_literal_const_value`).
  In `parle` the check does nothing: `internal/canon/canon.go` does not exist. Cut it first.
- The script is byte-identical in every variant of a stack (b4). Profiles differ only in their docs.

## 1. Go script by job

Counts are physical lines of `go-u/build.sh`, blank lines included. Each line belongs to one part.

| Part | What it does | Lines | Jobs | Call | After |
|---|---|---:|---|---|---:|
| P01 | Frame: header, Bash check, globals, color, run and string helpers, `_go_quote`, `_tmp_root` | 178 | 50 | shrink: drop 4 section banners and "mirrors buildtool" notes (-20 est.) | 158 est. |
| P02 | Argument handling: `main`, `build_main`, `rel_main`, `prep_main` | 127 | 49 50 58 | shrink: `fit` dispatch goes with `fit` (-5 est.) | 122 est. |
| P03 | Help text: `_emit_usage_line` and four usage texts | 57 | 49 58 | shrink: `fit_usage`, scoped-target text (-10 est.) | 47 est. |
| P04 | Ordinary build: no-package state, targets, toolchain pin, tidy, fmt, fix, vet, staticcheck, compile | 321 | 50 43 44 | shrink: scoped builds (-46 est.), "To release, run" hint (-24), `go fix` copy-and-compare (-20 est.) | 231 est. |
| P05 | Tests and coverage summary | 48 | 42 50 | shrink: print the total only (-25 est.) | 23 est. |
| P06 | Utility declarations and probes: `programVersion`, `--version`, help layout, README usage | 240 | 45 47 | keep; merge the three "one strict `programVersion`" checks (-10 est.) | 230 est. |
| P07 | Installs, owned temp folders, signal cleanup, Codex sandbox | 147 | 51 | keep | 147 |
| P08 | Markdown driver and nested-fence scan (`mdcheck`) | 101 | scan: none; driver: 35 32 49 | cut the scan (-78 est.) | 23 est. |
| P09 | Test-name lint (`_at<N>`, `t.Run("AC..`) | 80 | 35 | shrink: drop the `rg`/`find` fallbacks (-20 est.) | 60 est. |
| P10 | Bare-identifier scan | 106 | 35 63 | keep; T7 | 106 |
| P11 | `plan.md` check | 190 | 31 32 33 | keep; drop pointer exceptions if pointers retire (-4 est.); T8 | 186 est. |
| P12 | `--markdown` mode | 42 | 49 50 | keep | 42 |
| P13 | Message check (`_validate_release_message`) and `fit` | 62 | 54 55 | cut `fit` (-39 est.) | 23 est. |
| P14 | CHANGELOG checks and targets | 101 | 55 | keep | 101 |
| P15 | Go prep flow: inputs, Git state, module major, version targets, README usage, bumps, dry run | 490 | 53 55 57 58 47 | shrink: sweep lines (-12 est.), merge module-path, version, and Git-repo checks (-35 est.) | 443 est. |
| P16 | AC cleanup: parse refs, pick files, delete, sweep `plan.md` | 129 | 56 18 | shrink: cut the sweep (-63 est.); T3 parse fix | 66 est. |
| P17 | Prep plan and verify, release class, prep report | 243 | 56 53 60 | shrink: sweep paths (-25 est.), circular expected-content check (-50 est.); T1, T5 | 168 est. |
| P18 | Go release adapter: prepared state, compile from HEAD, probes, provenance, install | 233 | 57 47 59 | shrink: merged version check (-10 est.), recheck of installed copies (-15 est.) | 208 est. |
| P19 | Release core and Git safety: candidate tree, prompt, commit, tag, push, retry, recovery | 283 | 59 58 36 | keep; T9, T1, recovery fix | 283 |
| P20 | Child mode: registry, child builds, overrides, `go.work` | 276 | 63 64 | keep in the Go master (decision 1) | 276 |
| P21 | Govna-only and dead code | 104 | 61 52; none | cut | 0 |
| **Total** | | **3,558** | | **-615 est.** | **2,943 est.** |

Line ranges:

- P01: 1-57, 59, 61-78, 94-110, 124-154, 178-181, 191-192, 661-664, 1141-1144, 1397-1400, 1965-1968,
  2543-2550, 2767-2790.
- P02: 3386-3409, 3452-3533, 3538-3558. P03: 79-93, 182-190, 1145-1151, 1401-1419, 3340-3346.
- P04: 223-231, 263-269, 271-343, 368, 399-405, 408-411, 416-491, 506-527, 536-542, 571-575, 582,
  697-716, 904-992.
- P05: 492-505, 583-616. P06: 344-367, 543-553, 617-635, 647-660, 665-696, 717-847, 1721-1729.
- P07: 193-222, 369-398, 528-535, 554-570, 576-581, 848-903. P08: 232-262, 406-407, 993-1060.
- P09: 1061-1140. P10: 2239-2344. P11: 2345-2534. P12: 3410-3451. P13: 155-177, 3347-3385.
- P14: 1821-1826, 1833-1851, 2535-2542, 2551-2618.
- P15: 1420-1451, 1453-1462, 1468-1706, 1713-1720, 1730-1792, 1794-1820, 1852-1861, 1863-1909, 1911-1964.
- P16: 2619-2747. P17: 3076-3088, 3110-3339. P18: 1152-1210, 1222-1239, 1241-1396.
- P19: 1211-1221, 2748-2766, 2791-3043. P20: 270, 412-415, 1452, 1969-2238.
- P21: 58, 60, 111-123, 636-646, 1240, 1463-1467, 1707-1712, 1793, 1827-1832, 1862, 1910, 3044-3075,
  3089-3109, 3534-3537.

P21 in detail (104):

- Govna-only, 36. No profile needs them.
  - `TemplateVersion` and `internal/templates/` targets (636-646, 1240, 1707-1712, 1793, 1827-1832, 1862,
    1910). They serve Govna's layout before AC4. No repo under `~/code` has `internal/templates/`.
  - Validation-token refusals (1463-1467, 3534-3537). The token is Rust's option. Fault b4 D9: an
    exported token blocks Go prep.
- Dead in Go, 68.
  - `yel5`, `grn5`, `run_streaming_in_dir` (58, 60, 111-123): no caller in any profile.
  - `_release_core_main` with its cleanup and signal handler (3044-3075), and `_prep_owned_open` and
    `_prep_owned_close` (3089-3109). They sit in the shared release core. Rust, Swift, and DOC call them,
    so only the Go copy drops them.

Kept code that `parle` does not run, and who needs it:

- Child mode (P20): `parent-repo` (parent) and `child-repo` (child). A child's script must equal its parent's.
- No-package state (P04), multi-utility prep (P15), library release (P18, 1294-1297): new repos, Go repos
  with several utilities, Go libraries.
- DOC-only lines in the shared core: `_rel_tag_annotate`, the dated-release class (3306-3309).
- A copy for `parle` alone would be 2,667 est. without child mode. Decision 1 says no.

Govna words to reword, 0 lines: "Package complete" (3336), "before Package" (3448), `govna rm --child` and
`govna audit` in child recovery text (2154, 2158, 2173).

Why the larger cuts:

- Scoped builds (`./build.sh <target>`): the contract counts only a full build (G13 decision 1). The Go form
  skips shared `internal/` tests (b4 D4). Decision 2.
- Nested-fence scan: no job maps to it. It came with the bootstrap port with no reason recorded. Rust,
  Swift, and DOC run without it. No test makes it find a fault. Decision 3.
- `plan.md` sweep: `parle`'s `plan.md` holds no AC pointer, and G8 decision 1 writes none. The sweep is
  fault D2. Decision 4.
- "To release, run" hint: it skips prep and always offers a patch (b4 D5).
- Expected-content check (`_prep_prepare_expected_files`, `_prep_verify_expected_files`): it rebuilds each
  file with the routine that wrote it, so it cannot catch that routine's faults (b5 56.j). The changed-path
  check, the version reread, and the CHANGELOG row check stay. Decision 6.
- Three copies of the "one strict `programVersion`" check (build 344-367, prep 1730-1754, release
  1309-1319) can share one helper.

## 2. Fixes and new checks

Tool candidates, in Codex's order. "Adds" counts the Go script unless a stack is named.

| Order | Candidate | Adds | Replaces | Part |
|---|---|---|---|---|
| First | T2 full message check in every prep | Go 0 (done); move `_validate_release_message` into the shared core; Rust, Swift, DOC +18 est. each | `fit` words in V114; `build-release.md` 63-65 (3); then `fit` itself (decision 5) | P13, stack prep |
| First | T7 scan message names the allowed places | +2 est. | b3:35.b (1-3 never added); identifier words in V113-114 (1 est.) | P10 |
| First | T8 `plan.md` messages; flag bad item starts | +12 est. | `plan.md` header rules (2 est.); b3:32.m | P11 |
| First | T3 sure AC parse; IE-only sweep outside fences | +2 est. (word-bounded parse) if the sweep goes; +35 est. if it stays | G14b line 1 (1 est.); V114 `MAC12` words | P16, P17 |
| First | T5 prep rollback, or print the snapshot | +12 est.: on failure after a write, print the before-tree and a restore command; Rust, Swift +5 est.: delete ACs after the post-change build | prep half of V118 (words) | P17, stack prep |
| First | T9 release branch check, before prep writes | +15 est. | V106 (1) | P19, P15 |
| Next | T1 candidate equals the prepared batch | +20 est. (decision 8) | G14c line 1 (1 est.); V117 words | P17, P19 |
| Next | T10 DOC `./build.sh` runs the checks | DOC +8 est. | DOC check line (1) | DOC dispatch |
| Next | T14 Rust library crates | Rust +20 est. | none; fixes a visible failure | Rust build |
| Deferred | T4 post-release test record | 0 | - | - |
| Dropped | T6 `child add`/`drop`, T11 full-build stamp | 0 | - | - |

Faults no candidate covers:

| Fault | Fix | Adds | Part |
|---|---|---|---|
| A failed commit check prints no recovery lines (b5 D5) | print them | +4 est. | P19 |
| A missing child folder escapes the override check (b5) | fail on it | +2 est. | P20 |
| Child pointer matched on any `AGENTS.md` line (b3 D7) | read line 1 only | 0 | P10 |
| `--version` hint drops the `v` (b3 D2) | fix the text | 0 | P06 |
| Go scoped build skips `internal/` tests (b4 D4) | goes with scoped builds; else always test `./...` | 0 (+2 est.) | P04 |
| Rust, Swift, DOC prep accept versions release refuses (b5 D6) | use release's version check | +2 est. each | stack prep |
| Rust, Swift skip the `plan.md` check in dry runs and `-B` (b3 D1, b5 D7) | run `_plan_check` before any write | +2 est. each | stack prep |
| Rust, Swift skip "nothing to release" (b4 D3) | add Go's check | +6 est. each | stack prep |
| Go prep writes metadata before any compile (b4) | accept: release compiles from HEAD before the tag | 0 | P15 |
| Swift has no version probe | accept: no Swift utility-version rules (the Director) | 0 | - |

Go adds: T7 2, T8 12, T3 2, T5 12, T9 15, T1 20, recovery 4, child folder 2. Total +69 est.

## 3. Other stacks

Same parts, in short form. "Frame" is P01-P03; "Markdown, stack" is P08, P09, P12; "Markdown, shared" is
P10, P11. Counts follow function bounds; the bucket edges are my calls.

| Bucket | Go | Rust | Swift | DOC |
|---|---:|---:|---:|---:|
| Frame, arguments, help | 362 | 341 | 257 | 213 |
| Stack build, tests, no-package | 369 | 436 | 371 | 0 |
| Utility declarations and probes | 240 | 104 | 0 | 0 |
| Installs, temp folders, sandbox | 147 | 273 | 312 | 0 |
| Markdown, stack | 223 | 41 | 41 | 0 |
| Markdown, shared (scan, `plan.md`) | 296 | 296 | 296 | 295 |
| Rust validation token | 0 | 102 | 0 | 0 |
| Message check and `fit` | 62 | 39 | 39 | 39 |
| CHANGELOG checks | 101 | 76 | 76 | 76 |
| Prep flow, stack | 490 | 217 | 119 | 116 |
| AC cleanup | 129 | 129 | 129 | 129 |
| Prep verify and report | 243 | 264 | 264 | 264 |
| Release adapter | 233 | 78 | 75 | 89 |
| Release core | 283 | 304 | 304 | 304 |
| Child mode | 276 | 231 | 218 | 0 |
| Govna-only and dead | 104 | 94 | 0 | 7 |
| **Total** | **3,558** | **3,025** | **2,501** | **1,532** |

- Go's release core is 21 lines short of the others' because its dead copies sit in "Govna-only and dead".
  It also holds `_rel_choose_branch_push` (11), which the others keep in their adapters.
- Rust "Govna-only and dead": `refresh-validation-token` (983-1062, 80; its only trigger was `govna audit`,
  b4 52.d) and `grn5`, `gra5`, `_latest_tag` (14). DOC: `rel_usage` (7), never called.
- Swift's frame holds `_quote` (32-54, 23), a copy of `_go_quote` in the same file.

Proposed, all est.:

- Rust: -446 (`fit` 50, sweep 98, expected-content 50, hint 19, Govna-only and dead 94, token extras 15,
  scoped builds 120); +122 (T2 18, T3 2, T5 17, T9 15, T1 20, T14 20, recovery 4, T7 2, T8 12, version 2,
  `plan.md` check 2, nothing-to-release 6, child folder 2).
- Swift: -303 (`fit` 50, sweep 98, expected-content 50, hint 22, scoped builds 60, `_quote` 23); +102 (as
  Rust, without T14).
- DOC: -205 (`fit` 50, sweep 98, expected-content 50, `rel_usage` 7); +95 (T2 18, T3 2, T5 12, T9 15, T1 20,
  recovery 4, version 2, T7 2, T8 12, T10 8).

Byte-identical across stacks:

| Part | Go | Rust | Swift | DOC |
|---|---|---|---|---|
| CHANGELOG checks (83), AC cleanup (128), release core (638) | same | same | same | same |
| Bare-identifier scan (105) | same | same | same | file list differs (3 lines) |
| `plan.md` check (189) | same | same | same | `direction=0`, one comment (2 lines) |
| Child mode block (175) | same | same | same | none |
| `--markdown` helpers (27), `_next_patch_tag` (13), `_color_init` (14), `bold` (11) | same | same | same | color differs |
| `_shell_quote`, `_is_strict_stable_semver` | same | same | same | same |
| `markdown_run`, `_wrap`, `_emit_usage_line`, `_rel_choose_branch_push` | small edits per stack | | | |
| Build, targets, probes, installs, prep flow, adapter, override hooks | stack's own | | | |

One shared file:

- Yes, it could. After cuts and fixes, the four-way parts come to about 1,050 est.: CHANGELOG 84, AC cleanup
  68, release core 593, scan 108, `plan.md` check 198. DOC needs two variables for its scan and check.
- Saving: those parts are stored once, not four times: about 3,150 est. master lines. Child mode and the
  `--markdown` helpers, held once for the three CODE stacks, save about 410 est. more.
- Per repo, the lines stay the same. Either way, the six "shared by every script" tests (172) go.
- Way a, a runtime file sourced by `build.sh`. Cost: two files to copy in every repo; +5 est. lines per
  script; the child check lists both files (it already takes a list); the "self-contained `build.sh`"
  rule goes.
- Way b, assembled whole scripts. `gavel` holds the shared parts once, and a short assembler (15 est.)
  writes each stack's `build.sh`, as Govna's render does. Repos keep one file. Cost: one step before each
  hand copy. Decision 10.

## 4. Tests

`internal/buildtest`: 8,808 lines, 137 tests. Lines by part, grouped by test and helper names (approx.):

| Part | Test lines | Tests | Main tests |
|---|---:|---:|---|
| P01 helper closure (meta) | 523 | 4 | `TestRenderedGoHelperClosure` and three self-tests |
| P01-P03 frame, arguments, help | 544 | 2 | `TestSupportedProfileCommandParity`, `TestBuildScriptsStopOnOldBash` |
| P04 Go build | 554 | 5 | `TestRenderedGoBuildExecutesWithoutNetwork`, `TestGoBuildStopsOnFailedGoFix`, `TestRenderedGoPinsToolchainFromGoMod` |
| P04 no-package | 417 | 9 | `TestNoPackage*`, `TestGoBuild*WithGoMod*` |
| P05, P08, P09 | 0 | 0 | named only in step-order and closure checks; no test makes them find a fault |
| P06 utility probes | 374 | 8 | `TestRenderedGoHelpProbeRejectsEachDefect`, `TestGoPrepRewritesReadmeUsageVersion` |
| P07 installs, sandbox, signals | 1,356 | 17 | `TestGoBuildUnderSandboxMarker*`, `TestGoBuildSignalsTerminate*`; Swift sandbox about 430 |
| P10 bare-id scan | 309 | 5 | `TestBareIdentifierScanFindsOnlyDisallowedIdentifiers`, `TestPrepStopsOnBareIdentifierBeforeAnyWrite` |
| P11 `plan.md` check | 333 | 4 | `TestRenderedPlanCheck*PerStack` |
| P12 `--markdown`, options | 154 | 4 | `TestMarkdownBuild*` |
| P13 message, `fit` | 131 | 2 | `TestFitChecksReleaseMessageInEveryScript`, `TestRenderedReleaseMessageByteBoundary` |
| P14 CHANGELOG | 276 | 4 | `TestChangelogFragmentFunctions`, `TestPrepChangelogChecksPerStack` |
| P15 Go prep | 337 | 7 | `TestGoPrepIsBookkeepingOnly*`, `TestGoPrepGuardsModuleMajorVersion` |
| P16 AC cleanup | 555 | 13 | `TestPrepDeletesACAndSweepsPlanPerStack`, sweep tests |
| P17 prep verify, report | 509 | 9 | `TestPrepCoreRejectsUnplannedChanges`, `TestPackageReportNamesReleaseClass` |
| P18 Go release adapter | 602 | 11 | `TestGoReleaseCompilesEachUtilityOnceBeforeInstall`, `TestReleaseBinaryProvenanceVerification` |
| P19 release core | 708 | 14 | `TestReleaseCoreCandidateAndRetry`, `TestReleaseRejectsCandidateChangeAfterApproval`, `TestDetachedHeadReleaseIsRefused` |
| P20 child mode | 326 | 6 | `TestChildBuildHelperRunsMatchingChildren`, `TestChildOverrideChecksNameTheChild` |
| P21 Govna-only | 201 | 5 | `TestRenderedGoBuildMatchesRoot`, `TestCanonAssetChangesRequireVersionIncrease`, `TestGoBuildRejectsValidationTokens` |
| Shared identity | 172 | 6 | `Test*IsSharedByEveryScript` |
| Other helpers, Rust suite, preambles | 427 | 2 | `TestMain`, `TestRenderedRustBuildSuitePasses` |

What a `gavel` copy needs:

- A home. `parle` has no tests of the script and should not get them; it runs the script. Put a Go test
  package in `gavel`, which gets a Go binary later.
- File input. The tests render each script through Govna's `canon.Render` (about 30 places). The copy reads
  `gavel`'s master files instead.
- Drops: Govna-only (201); shared identity (172) once the shared parts live once; tests of cut code
  (`fit`, the sweep, scoped builds, the hint, the coverage line), about 500 est.
- Keeps first: the helper closure (523). It fails when a cut removes a helper that is still called.
- Adds: one test per fix (T3, T5, T7, T8, T9, T1, recovery, child folder), about 300 est. Also one finding
  test each for the test-name lint and the nested-fence scan if they stay.
- Size: a full port of the kept tests is about 6,500 est. A slim Go set, one test per kept behavior a cut
  could break plus each fix, is about 2,500 est. Decision 11.
- Hosts need Bash 5, Go, and Git; Rust and Swift only for those stacks.

## 5. Totals

| Script | Today | After cuts | After fixes and new checks |
|---|---:|---:|---:|
| Go (`go-u` render) | 3,558 | 2,943 est. | 3,012 est. |
| `parle`'s copy | 3,594 | 2,943 est. | 3,012 est. |
| Rust | 3,025 | 2,579 est. | 2,701 est. |
| Swift | 2,501 | 2,198 est. | 2,300 est. |
| DOC | 1,532 | 1,327 est. | 1,422 est. |
| All four masters | 10,616 | 9,047 est. | 9,435 est. |
| Masters with the four-way parts held once | - | - | about 6,290 est. |
| Script tests (`buildtest`) | 8,808 | - | about 2,500 est. (slim Go set) |

- Go after cuts, by group: frame 327 est.; build, tests, probes, installs 631 est.; Markdown checks 417 est.;
  prep, cleanup, verify 677 est.; release 491 est.; message and CHANGELOG 124 est.; child mode 276.
- Without child mode, `parle`'s copy would be 2,667 est. after cuts (decision 1).

## 6. Open decisions

1. One Go master for every Go profile.
   Recommend yes: keep child mode, utility code, and the sandbox in it. A copy for `parle` alone saves 276
   lines but adds a second master and breaks "child equals parent".
2. Scoped builds (`./build.sh <target>`).
   Recommend cut in every CODE stack: Go -46 est., Rust -120 est., Swift -60 est. Only a full build counts,
   and the Go form skips shared tests.
3. The nested-fence scan.
   Recommend cut (-78 est.). No job needs it, no reason is recorded, and the other stacks run without it.
4. Retire AC pointers and cut prep's `plan.md` sweep.
   Recommend yes (-98 est. per stack). It removes fault D2 and the hard half of T3. A repo that adopts
   `gavel` removes its old pointers by hand once.
5. `fit`.
   Recommend cut in Go now, and in Rust, Swift, and DOC with T2. `prep -n` then checks the message first.
6. Prep's expected-content check.
   Recommend drop (-50 est. per stack). It checks each write with the routine that made it.
7. Small Go shrinks: coverage total only (-25 est.), `go fix` without copy-and-compare (-20 est.), no
   recheck of installed copies (-15 est.).
   Recommend all three.
8. T1 form.
   Recommend: prep prints its result tree in the release command; release refuses a candidate tree that
   differs. No state file is needed. It ties the release to prep, not to the `parle` review, which records
   no tree.
9. T9 branch.
   Recommend: refuse a branch other than the remote's default (`origin/HEAD`), else `main`. A child may use
   another default branch (b5 59.b).
10. Shared parts.
    Recommend no change during the proof: `parle` needs Go only. When a second stack adopts `gavel`, hold
    the four-way parts once and assemble whole scripts (way b). Repos keep one file.
11. Tests.
    Recommend a slim Go test set in `gavel` (about 2,500 est.), in place before the first cut lands in
    `parle`.

## 7. Limits

- I ran nothing: no build, prep, release, test, or `govna` command.
- Rust, Swift, and DOC follow function bounds. The totals are counts; the bucket edges are my calls.
- Test lines by part come from test and helper names. They are approximate.
- I did not check other local repos for AC pointers, Go libraries, or scoped-build use.
- I did not check how often agents run scoped builds or `fit`.
- I did not check that `git restore --source=<tree>` brings back an untracked AC file (T5).
- Fix sizes are guesses from similar code in the script.
- I re-read review line numbers only where this file cites them.
