# Step 4 plan: a slim Go test set for `gavel`'s `build.sh` (2026-12-12)

Running step 4. The aim: tests that must pass before any `build.sh` change reaches `parle`. Every count is an
estimate. Sources: `trial/build-map.md` sections 1, 2, and 4; Govna's `internal/buildtest` (8,808 lines, 137
tests, 82 helpers of 1,738 lines). Codex reviewed a first draft through `parle`; its findings are folded in.

## Done

- `canon/stacks/go/build.sh` is `parle`'s `build.sh` (3,594 lines), byte for byte. It is the Go master
  from now on, for `parle` and later `parent-repo` and `child-repo`.

## Proposed home and run

- A Go module at `gavel`'s root (`go.mod`) and one test package, `buildtest/`. The later binary joins the
  same module.
- Each test copies `canon/stacks/go/build.sh` into a temp Git repo and runs it with Bash 5. The port reads
  the master file in place of Govna's `canon.Render` calls (about 30).
- Offline and fast, as in Govna: fake `go`, `staticcheck`, `mv`, and `mktemp` on `PATH`, a bare temp remote
  for pushes, and `GIT_CONFIG_GLOBAL=/dev/null`.
- Run with `go test ./...` in `gavel`. Hosts need Bash 5, Go, and Git.

## Proposed keep rule

A test stays when a planned cut or fix touches the code it guards, or when it guards a fault that would go
unseen. Code that no planned change touches gets its test in the change that first touches it.

- Left out now: most of P07 (signals, the Codex sandbox, installs), the P14 shape tests, and most of P20
  (child mode). The cases that a planned cut does touch stay (rows below).
- The helper-closure test catches a removed `_`-prefixed helper that a call still names. It misses plain
  names such as `mdcheck`, names built at run time, and quoted signal handlers, so one signal-cleanup case
  stays.

## Baseline set: ported first, passes against today's script

Several Govna refusal tests become rows of one table each (about 5 lines a row).

| Group | Parts | Govna tests kept or merged | Port |
|---|---|---|---:|
| Harness and helper closure | P01 | `TestMain`, fixtures, fake tools (179 in Govna), run and Git helpers, tree digest; the closure scanner (307) with `TestRenderedGoHelperClosure` and one mutation test | 900 |
| Go build | P04 P05 P08 P09 | `...ExecutesWithoutNetwork`, asserting the coverage total in place of the per-package line; `...PinsToolchainFromGoMod`; `...StopsOnFailedGoFix`; one offending `_test.go` for the naming lint | 270 |
| No-package and odd states | P04 | `TestNoPackage*` (Go rows), `TestGoBuild*WithGoMod*`, unsupported option, old Bash, Git metadata unchanged | 200 |
| `--markdown` | P12 P08 | three `TestMarkdownBuild*` as one table | 60 |
| Utility probes | P06 | help probe defects, declaration and atomic install, dry run checks every utility, README usage (3), provenance | 250 |
| Installs and signals | P07 | the sandbox build installs into a temp folder and leaves installed utilities alone; one signal-cleanup case | 100 |
| Scan and `plan.md` | P10 P11 | scan finds only disallowed IDs, scan before format, prep stops before writes, plan check findings, numbers, against HEAD, prep stops | 300 |
| Message and CHANGELOG | P13 P14 | message byte boundary; prep's missing `CHANGELOG.md`, malformed table, and existing version row (the template-target cut touches that code) | 85 |
| Prep | P15 P16 P17 | bookkeeping only, direct changes, composite AC refs, AC select and delete, report class, module major (2); refusals as one table: named AC without file, capture fails before edit, an AC delete failure with its cleanup (recovery lines come with T5), an unexpected path and a corrupt CHANGELOG row after prep writes, dry run writes no Git objects, no commits | 450 |
| Release | P18 P19 | compiles each utility once, first commit in empty repo, upstream (3), library from its tag, candidate and retry (it covers a change after approval), command emission; refusals as one table: cancel, approval ordering, detached `HEAD`, `--yes` keeps refusals, dated tag, corrupted results | 520 |
| Child mode | P20 | `TestRenderedGoBuildRunsChildFirst` and a mismatched child script, both through the parent's full build (the scoped-build cut touches the child call) | 70 |
| **Baseline total** | | | **3,205** |

## Fix tests: one with each fix, failing before it

Each comes with its fix in running step 5, so the baseline can pass first.

- T7, T8, T3, T5 (with the recovery lines of an AC delete failure), T9, the commit-failure recovery lines,
  and the child-folder check.
- T1: the release takes the prepared tree. The test runs prep, release, and a retry with it, and a file
  changed after prep makes the release refuse before approval. The two-argument command tests change with it.
- The child pointer read from line one only, and the `--version` hint with its `v`.
- About 320 lines, so the set ends near 3,525.

## Dropped, with the reason

| Govna tests | Lines | Reason |
|---|---:|---|
| `*IsSharedByEveryScript` (6), `TestChildBuildHelperIsSharedByEveryStack` | 192 | Rust, Swift, DOC scripts are out of the Go set |
| Rust, Swift, DOC, and "non-Go" tests (about 20) | 700 | same; they come back when a second stack adopts `gavel` |
| Govna-only: matches root, canon version, validation tokens, Bash 3.2 docs | 165 | P21 is cut |
| Sweep tests (5) | 230 | the sweep is cut |
| `TestFitChecksReleaseMessageInEveryScript` | 57 | `fit` is cut in Go |
| `TestRenderedProfilesHaveNoBareIdentifiers` | 58 | Govna's renders; a check of `gavel`'s masters can come with T7 |
| `TestReleaseRejectsCandidateChangeAfterApproval` | 31 | candidate and retry covers it |
| The rest of P07, P14, and P20 | 1,100 | no planned change touches them |
| Helper self-tests, call forms and non-calls | 58 | one mutation test is enough |

## Order of work

1. Write `go.mod` and the harness; port the baseline set; it passes against today's script.
2. A Codex review of the ported set through `parle`, then the Director's review.
3. The `build.sh` releases by theme (running step 5), each fix with its failing test first.

## Open for the Director

1. Module path for `gavel`'s `go.mod`. Recommend `github.com/queone/gavel`, beside `github.com/queone/govna`.
2. The keep rule above. Recommend yes: about 3,500 lines at the end, against 6,500 for a full Go port.
