# Brief for the step 3 deep reviews (2026-12-11)

Six reviewers run in parallel; each takes one batch below. A seventh reviewer walks scenarios afterwards.

## Subject

- Govna is a long agent contract plus the `govna` binary that renders, audits, applies, and removes canon
  files. Repo: `~/code/govna` (canon v0.140.0 at HEAD; installed binary v0.104.0 embeds it).
- `gavel` is a cut-down Govna: a short contract, `~/code/gavel/canon/AGENTS.md` (146 lines),
  plus a slim framework still to be built. Its upkeep rules: `~/code/gavel/upkeep.md`.
- The subject is Govna's consumer canon cut down to `gavel`. `parle` (`~/code/parle`) is one
  adopter; use it as evidence only, never as the subject.
- Scope: every live Govna profile. CODE on Go, Rust, and Swift, each with and without utilities, each as a
  parent with children or not (12 combinations); each stack's child profile; orphan; DOC. Include
  transitions and edge states: empty repo, library only, first utility, first and last child, promotion to
  peer. Terraform is retired and out of scope. DOC is a profile every reviewer covers, not one group.
- The Director has chosen a full review of every live profile. No profile is excluded yet.

## Inputs

- Function inventory (64 functions, sources, consumers): `~/code/gavel/trial/function-inventory-codex.md`.
  Its line numbers refer to the copies in
  `<scratch>/attach2/`;
  its source abbreviations are at lines 125-137.
- Grouping, handoffs, cross-cutting views, and scenarios: `~/code/gavel/trial/grouping-review-codex.md`.
  Use its 23-group table ("Recommended grouping") and its "Required handoffs" table.
- Renders of each profile at canon v0.140.0:
  `<scratch>/renders/`
  (`go-u`, `go`, `rust-u`, `swift-u`, `go-u-k`, `go-child`, `orphan`, `doc`).
  For any other combination, render it yourself into a new folder under
  `<scratch>/renders-<you>/`,
  for example `govna render -f code -s rust -k <dir>` or `govna render -f code -s swift -c <dir>`.
  `-m` does not mix with `-c`; `-s` does not mix with `-o`; Go needs `-m github.com/example/x` outside a Go repo.
- The Govna repo itself: `arch.md`, `history.md`, `README.md`, `AGENTS.md`, `internal/canon/` (render code
  and `assets/`), the binary's Go code and tests, and `git log` / `git show` / `git log -S`.
- Earlier step 3 notes: `~/code/gavel/next-steps.md`, sections "Notes for step 3", "Step 3
  scope", and "First function map".

## Rules for reviewers

- Read only. Write nothing except your own report file and render folders under the scratchpad.
- Never run any `build.sh`, release, prep, or install, and no git or gh write. Read-only git is fine.
- Run `govna` only as `govna render` into a scratchpad folder. No `govna audit`, `apply`, or `remove`.

## Method

1. Review each function whole: trigger, owner, action, exception, failure, and result.
2. Split each function into requirements. Judge each requirement, not lines or files.
3. Cut rule: cut a requirement only when every active consumer has another reachable source for it, or no
   longer needs it. Consumers: agent, Director, build script, govna binary, repository code, human readers.
4. Check each call against Govna's `arch.md`, `history.md`, `README.md`, and git history. Find why the rule
   exists (the commit or history entry that added it, any incident). Say when you could not find a reason.
5. Compare with `gavel`'s contract: covered (cite the line), partly covered, or missing.
6. Trace every moved rule to its exact destination and to the trigger that makes an agent read it there.
7. Cover the profile matrix: say which profiles each requirement applies to and how it differs among them.
8. Separate what a script guarantees from what it changes as a side effect, and from what only the agent
   decides.
9. Record every machine-readable dependency: exact headings, markers, protected regions, metadata, baseline
   hashes, child pointer text, message syntax, AC filenames, idea pointers, version declarations, exit
   statuses. For each: writer, reader, accepted form, failure behavior, and what replaces it in `gavel`.
   This also records what compatibility with `govna audit` would need; do not decide that question.
10. Keep build scripts whole. Report script defects; do not propose cutting script code.
11. Check the handoff rows of Codex's "Required handoffs" table that name your functions. Check what you
    must, and list what you hand to which batch.

## Report

Write `~/code/gavel/trial/reviews/batch-<N>.md`, under about 600 lines. Sections:

1. Summary: counts of keep, cut, move, and reword; the 3 to 5 most important calls.
2. Requirement records: one table per function. Columns: ID (function.letter, for example 56.c);
   requirement in a few words; source file:lines (render path, counting from the profile's render folder);
   profiles; owner; failure if lost; reason found (commit, history, or "none found"); `gavel` coverage
   (line or "missing"); call (keep, cut, move, reword); destination and read trigger; evidence.
3. Machine-readable dependencies table.
4. Handoffs: checked (row, result) and passed on (to batch, what to check).
5. Script defects, each with file:line and whether you confirmed it by reading code.
6. Questions for the Director: only what the evidence cannot settle, each with your recommendation.
7. Evidence limits: what you could not check.

Be concrete. Quote at most short snippets. Do not pad.

## Batches

| Batch | Groups | Functions |
|---|---|---|
| 1 | G1, G1b, G2, G3, G14a | 01, 03, 05, 09, 10, 12; 11, 13; 02, 07, 08, 30; 04; 34, 53, 54, 58, 60 |
| 2 | G4, G5, G6a, G6b | 25, 27, 28, 29; 26, 49; 14, 15, 16, 17, 18; 19, 20, 21, 22, 23 |
| 3 | G7, G8, G9, G10a, G10b, G11, G12 | 24, 33, 40, 42; 31, 32; 35; 37, 38, 39, 41; 43, 44; 45, 47; 48 |
| 4 | G13 | 50, 51, 52, 57 |
| 5 | G14b, G14c, G16b | 55, 56; 36, 59; 64 |
| 6 | G15a, G15b, G16a | 06, 46, 61; 62; 63 |

Script ownership, so no script part is read three times:

- Batch 3 owns shared identifier scanning (G9) and `plan.md` structure and numbering checks (G8).
- Batch 4 owns each stack's own callers, preconditions, extra writes, and failure behavior, in Go, Rust,
  and Swift, plus the DOC script's differences.
- Batch 5 owns the shared prep transformations and the shared Git safety and publication core.
- Batch 6 owns the profile matrix and every binary dependency (render, audit, apply, remove, emitted ACs).

Known defects already logged (confirm or extend, do not rediscover from scratch):

- Prep's `_prep_parse_ac_refs` uses `grep -oE 'AC[0-9]+'` with no word boundary ("MAC12" selects AC12).
- Prep's `_prep_find_ie_lines` ignores code fences and matches any `plan.md` line with a shipped AC pointer;
  `_prep_remove_ie_lines` drops every line with the same text.
- Govna's `README.md` says prep rejects a partial batch; the scripts only check each named reference.
- A Rust library-only repo cannot pass the Rust build.
- Utility-version rules disagree with the scripts (Go prep order; Swift has no version probe).
- DOC release guide: post-release tests are "no gate" yet every test must pass before release.
- DOC, Rust, and Swift prep accept versions that release refuses.
- The child pointer sentence is also script input.
