# Batch 2 review: G4, G5, G6a, G6b

Reviewer 2 of 6. Written 2026-12-11. Functions 25, 27, 28, 29; 26, 49; 14, 15, 16, 17, 18; 19, 20, 21, 22, 23.

## 1. Summary

Counts, over 171 requirements: keep 82 (most already covered by `gavel`), cut 36, reword 33, move 20.
"Keep" means the requirement must survive. It includes requirements that `gavel` already covers.
"Move" means another batch owns the call, or the requirement belongs to a profile block or tool.

Most important calls:

1. **Evidence (26, 49): narrow the build skip to the active AC file.**
   `V66` lets an agent skip the build after Markdown edits while code is still uncommitted.
   That leaves `plan.md`, governed Markdown, nested fences, and Go utility README usage blocks unchecked.
   They stay unchecked until the full build before prep (`V111`).
   `H:895-920` (v0.79.0) records the Director's decision for this mixed case: run the full build again.
   The trial skip (`trial/log.md:311-316`) came from one cost: a Status-only edit started a full build.
   An AC-file exemption removes that cost and still checks every other Markdown file.
   Exact text is below. `V68` stays, but no rule in `gavel` says how to finish that verification.
2. **Readiness and scope growth (20, 21, 23): two lines let the reviewer and the fixes grow scope.**
   `V41` lets the agent fix any problem that has one right answer. Unlike `A:277`, it does not exclude
   Director-owned choices or new behavior. `V74` won over `V57` three times in the trial.
   See `trial/log.md:196-197,206-208` and `trial/conclusion.md:56-57`.
   Also, no check runs before `Awaiting Implement.`, so `ac25` reached it with open design (`log.md:756`).
3. **Acceptance tests (17, 27, 29): no `gavel` rule says who runs a test or whether a pending test blocks a
   release.**
   CODE's checklist (`B:55-79`) has no test step; Govna relied on Ratify, which `gavel` removes.
   `gavel` never tells the agent to run each test in the AC.
   In `ac25` the agent marked a manual test as covered by a run with invalid arguments (`log.md:818-819`).
4. **New defect, in both Govna and `gavel`: a `[Post-release verification]` test has no owner and no record
   after release.** Prep deletes the AC that holds it. No canon text names who runs it or where it is
   kept. See section 5, item 4.
5. **Findings (28): keep severity, cut finding identities.**
   `V129`-`V131` depend on the label High, which only `parle`'s header defines (`parle cmd/parle/main.go:116-117`).
   The fallback self-review in `V135` has no meaning for High.
   `V129` does not say whether a High that Out Of Scope settles (`V126`) still starts a round.

Proposed `gavel` text (exact; line numbers are `canon/AGENTS.md`):

- Replace `V66` with "Run no build for an edit to the active AC file alone."
  `V65`, `V67`, and `V68` stay as written.
- Reword `V111` to "Just before prep, run the full `./build.sh` unless a full build in this session passed
  after the last edit."
- Add after `V68`: "Send direct build, test, or smoke-test output to a path outside the repository."
- Add for DOC only: "Run the checks that `## Project Rules` names in place of `./build.sh`; in a DOC
  repository `./build.sh` only prepares and runs releases."
- Reword `V41` to "Fix each problem that has one right answer and adds no behavior, scope, or Director-owned choice."
- Add before `V48`: "Before `Awaiting Implement.`, settle each open choice in the AC or list it as a numbered question."
- Reword `V47` to "Record each decision the Director gives, at approval or later, in the AC, and make its
  tests match, before you act on it."
- Add after `V49`: "Ask which AC the Director means when `Implement` could apply to more than one."
- Reword `V74` to "Fix each defect inside the approved scope; stop and ask before a fix adds a behavior, a
  check, or a stop condition that the AC does not name."
- Reword `V55` to "Include the tests, exact doc updates, and lockfile changes that an approved change
  requires, even in a file the AC omits."
- Reword `V33` to "Split a request into more than one AC only when the parts have separate goals, risks, or
  release timing; write the first and name the others for the Director, one line each."
- Add to `## Review`: "Run each `[Automated]` test in the AC before you report, and give each result."
- Add to `## Review`: "Leave each `[Manual]` test to the Director, and never report it as passed."
- Add to `## Review`: "Search the repository for each old name after a rename, move, or delete."
- Reword `V112` to "Stop when a required check fails, a `[Pre-release gate]` test has no passing result, or
  a Director decision is open."
- Reword `V129` so that it ends "each later round only after a High finding that Out Of Scope does not settle."
- Add to `V135`'s section: "In your own review, label a finding High only when it loses data, exposes a
  secret, or breaks a Summary promise in a setup the AC covers."
- Template: drop "by phase" from `T:53`, drop the `govna/development-cycle.md` pointer at `T:7`, and align
  `T:32` with `V38`.

## 2. Requirement records

Source abbreviations are render paths under `scratchpad/renders/`, and `renders-b2/` for my own renders.
The coverage column uses `V` for `gavel` `canon/AGENTS.md` lines.

- `A` = `go-u/AGENTS.md`; `D` = `doc/AGENTS.md`; `N` = `go/AGENTS.md`; `K` = `go-u-k/AGENTS.md`.
- `T` = `go-u/govna/ac-template.md`; `R` = `go-u/govna/roles.md`; `Y` = `go-u/govna/development-cycle.md`.
- `E` = `doc/govna/editing-cycle.md`; `B` = `go-u/govna/build-release.md`; `Q` = `doc/govna/release.md`.
- `Go` = `go-u/build.sh`; `Doc` = `doc/build.sh`; `Rs` = `rust-u/build.sh`; `RA` = `rust-u/AGENTS.md`.
- `H` = Govna `history.md`; `Ar` = Govna `arch.md`; `boot` = commit `c869012` (Bootstrap, 2026-08-24).
  A rule first seen in `boot` came from before Govna's history, so no reason is on record.

Profiles: `All` = every CODE combination plus DOC; `Code`; `DOC`; `N` = no utility; `U` = utility;
`P` = parent; `Rust`. The child and orphan renders hold none of these functions: a child session stops and
returns to the parent (`go-child/AGENTS.md:1-8`).
Owner: `A` = agent, `D` = Director, `B` = build script, `P` = `parle` reviewer.

### 25 Closure audit

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 25.a | Implement includes tests, adversarial check of each Summary promise, and defect fixes | A:311 | All | A | Promise breaks ship | v0.81.0 (H:826-841), review-depth trial | V60, V74, V125 | keep | Covered; `parle` reviewer checks promises at V72 | Ar:356-361 |
| 25.b | One exhaustive, non-mutating closure audit after validation | A:312-319 | All | A | Missed paths rely on the reviewer | boot; v0.81.0 order | none | cut | Code review V72 replaces it | Trial: reviewer found 10 per round (conclusion:27) |
| 25.c | Map every entry point, external read, durable write, fallback, gate, and reconciliation path | Y:37 | Code | A | Less coverage of side effects | boot | V125 side effects | cut | Reviewer prompt V125 | `parle` change review also asks for unnamed behaviors |
| 25.d | Map governance docs across source, template, and rendered paths | Y:39 | All | A | None for consumers | boot | none | cut | Govna-only maintenance | Consumers have no render paths |
| 25.e | Compare every path with In Scope, Out Of Scope, and tests | Y:40 | All | A | Out-of-scope edits go unreported | boot | V53, V79 | keep | Covered | - |
| 25.f | Record `Not applicable` with evidence | Y:41 | All | A | None | boot | none | cut | - | Record lives in session only (A:313-315) |
| 25.g | Record every test disposition and residual risk | Y:42, A:322-324 | All | A | Director accepts with unknown test state | boot | V80 risks only | reword | `## Review`: "Run each `[Automated]` test ... give each result" | See 17 and 29.i |
| 25.h | Block completion while a path is unverified or a finding is open | A:320 | All | A | Open finding reported as done | boot | V77, V80, V131 | keep | Covered: open items are reported, not hidden | - |
| 25.i | Check new governance rules against Instruction Style | Y:38 | All | A | Rule quality drifts | boot | none | move | Batch 1 (02) | upkeep.md:6-9 |
| 25.j | DOC: map pages, cross-references, index entries, and editorial decisions | E:37 | DOC | A | Broken links ship | boot | none | move | Batch 3 (48); DOC review request | D:488 |
| 25.k | Name each supporting-edit path in the report | A:224-225 | All | A | Hidden scope growth | boot | V79 | keep | Covered | - |

### 26 Evidence freshness

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 26.a | Snapshot identity: HEAD, index, worktree, untracked, ignored, external inputs, commands, tools, canon | Y:15-25 | All | A | Ratify could not reuse evidence | AC28 `977204c` (2026-08-31); moved v0.94.0 | none | cut | No Ratify phase in `gavel` | Ar:361: "Evidence reuse never ran" in the trial |
| 26.b | Capture after final validation and the last mutation | Y:26 | All | A | - | AC28 | V111 "after the last edit" | cut | Principle survives in V111 | - |
| 26.c | Evidence counts only when it matches; an unknown input counts as stale | Y:27-31 | All | A | A new session reuses a build it cannot see | AC28 | none | reword | V111: "a full build in this session" | Status handoff (V84) records no build state |
| 26.d | Freshness never upgrades a pending, manual, or unexercised test | Y:32, Ar:340 | All | A | Pending test read as passed | AC28 | none | move | 17.d and 17.g | - |
| 26.e | Ratify reuses current evidence; no rebuild only to repeat it | A:327-332 | All | A | Extra builds | AC28 | V111 skip clause | cut | V111 carries the reuse | - |
| 26.f | Parent: record child repository identities | `renders-b2/go-k/govna/development-cycle.md:18` | P | A | A child edit after the parent build goes unchecked | v0.67.0 (H:1320) | none | move | Batch 6 (63) and batch 5 (64) | `gavel` has no child support |
| 26.g | Rust: token proves the tree prep sees equals the built tree | RA:347-348, Rs:1445-1456 | Rust | B | Stale build reaches release | H Rust token entries | via V100 to B step 1 | keep | Script; batch 4 (52) | A mismatch falls back to a pre-change build |
| 26.h | DOC: same snapshot, with document, render, or diff checks | E:13-32, D:342-343 | DOC | A | DOC report claims a check that never ran | AC28 | none | reword | DOC line in `## Changes` (see section 1) | Doc:1451-1453 has no check mode |
| 26.i | Package evidence is the final passing full build | A:346,351 | Code | A | Release on an unbuilt tree | boot | V111 | keep | Covered | - |
| 26.j | The record lives in session only, out of chat, with no separate file | A:313-315 | All | A | - | boot | none | cut | - | - |

### 49 Validation choice

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 49.a | An edit to the active AC alone needs no build; check it against the template | A:520-521,79 | All | A | A Status edit starts a full build | boot | none | reword | New line replaces V66 | `trial/log.md:311-313` friction |
| 49.b | Use `--markdown` as the first and final check when every change since the commit is Markdown | A:522 | Code | A,B | Full build on doc-only trees | v0.77.0 (H:962), v0.79.0 | V65 | keep | Covered | Go:3410-3450 |
| 49.c | A `--markdown` run is never Package evidence | A:523 | Code | A | Release on an unbuilt tree | v0.77.0 | V111 says "full" | keep | Covered | Go:3445 prints "run ./build.sh before Package" |
| 49.d | Each validation cycle starts and ends with `./build.sh` | A:524-525,537 | Code | A | Partial checks claim health | boot | V67 | keep | Covered | - |
| 49.e | `./build.sh` carries format, test, vet, lint, and compile checks | A:526, B:5-6 | Code | B | - | boot | V67 | keep | Covered by build-release.md | - |
| 49.f | No direct formatter, test, or compiler before the first build | A:527-528 | Code | A | Health claimed from a partial check | boot | V68 | cut | V68 already refuses that claim | - |
| 49.g | Run prerequisites such as codegen and migrations before validation | A:529 | Code | A | None | boot | none | cut | - | Normal work order |
| 49.h | Read-only inspection and smoke runs are allowed when they claim no health | A:530-531 | Code | A | None | boot | none | cut | - | - |
| 49.i | A direct tool only diagnoses the latest build failure, scoped to it | A:532-533,536 | Code | A | Same as 49.f | boot | V68 | cut | V68 | - |
| 49.j | Send diagnostic and smoke-build output outside the repository | A:534,539 | Code | A | A stray binary enters the release candidate | boot | none | reword | New line after V68 | Go `.gitignore` ignores `*.exe`, `*.out`, `*.test`, not a root binary; release captures the whole tree (batch 5) |
| 49.k | Rerun the build after a diagnostic that changes files | A:535 | Code | A | Unchecked fix | boot | V68 | keep | Covered | - |
| 49.l | Work is unverified until the final build passes | A:538 | All | A | Unchecked work reported as done | boot | V68 | keep | Covered | - |
| 49.m | Skip the build after a passing full build when later edits are Markdown (`gavel` only) | V66 | Code | A | `plan.md`, fences, IDs, and README usage go unchecked until prep | Trial decision, `log.md:314-316` | V66 | reword | Replace with 49.a | v0.79.0 Decisions (H:895-920): mixed case runs the full build |
| 49.n | DOC: run the repository's own checks before any commit handoff | D:524 | DOC | A | A DOC agent runs `./build.sh`, sees usage with exit 0, and calls the edit checked | AC49 era; boot | none | reword | DOC-only line (section 1) | Doc:1451-1453; `--markdown` exits 2 |
| 49.o | Rust: pass the token to prep; fall back when it is stale | RA:347-348 | Rust | A,B | Extra pre-change build | Rust token history | via V100 | keep | Script plus B step 1; batch 4 | Rs:1445-1456 |
| 49.p | Go utility: README `### Usage` text must equal the help output | Go:836-842 | Go U | B | A README-only edit passes `--markdown` and fails the full build | Utility help AC | V111 catches it at prep | keep | Script; note for the scenario reviewer | `--markdown` runs only `_markdown_checks` (Go:234-262) |

### 27 Final acceptance

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 27.a | Pause after Implement for the Director | A:325 | All | A | Agent releases unreviewed work | boot | V86 | keep | Covered | - |
| 27.b | A standalone acceptance word is the Director's acceptance | A:326 | All | D | - | boot | V109 | keep | Covered: `rel` or `Package` accepts the reported batch | Trial: release stopped at `ac24` (log:684-690) |
| 27.c | Adversarial final review, side effects included, at acceptance | A:333-334 | All | A | Late defects surface only in use | v0.81.0 | V72 (before report) | cut | Code review before the report replaces it | Deliberate: two stops (conclusion:26) |
| 27.d | Clean Ratify report is one sentence plus `Awaiting` | A:335-336 | All | A | - | boot | none | cut | - | - |
| 27.e | Route acceptance feedback: Director-owned to Refine; implementation-only fixed inline, up to 3 rounds | A:337-342 | All | A | A Director change at the result stop has no defined path | boot | V57, V74, V129 | reword | V47 and V74 rewordings | See 23.d |
| 27.f | No second acceptance signal after a clean review | A:343 | All | A | Extra stop | boot | V109 | keep | Covered | - |
| 27.g | Never infer Package from acceptance | A:344-345 | All | A | Unasked release | boot | V99, V103 | keep | Covered | - |
| 27.h | Every batch member is accepted before Package | A:352 | All | A | Unreviewed work ships | boot | V109-110 | keep | Covered | - |
| 27.i | Never prescribe commit, push, or release in Ratify | A:497 | All | A | - | boot | V85 does the opposite | cut | Deliberate | log:696 |
| 27.j | DOC: a doc-only correction skips the build and runs a document, render, or diff check | D:342-343 | DOC | A | No check route for DOC corrections | AC49 era | none | reword | DOC line (section 1) | DOC build has no check (Doc:1451-1457) |
| 27.k | The final build and review count as pre-change Package evidence | A:346 | Code | A | - | boot | V111 | keep | Covered | - |

### 28 Findings and severity

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 28.a | Lead each review with findings | A:477 | All | A | Findings buried | boot | V75 | keep | Covered | - |
| 28.b | IDs `F<#> [High\|Medium\|Low\|Nit]` | A:478 | All | A | Findings hard to cite across rounds | boot | none | cut | `parle` report: one line per finding | `parle` guide, main.go:154-160 |
| 28.c | Keep each ID and severity through Refine; reuse IDs; one sequence per AC | A:479-482 | All | A | A declined finding returns as new | boot | V124, V130, V84 | cut | V130 names fixes; Status keeps open items | Trial: 110 of 115 later findings repeated a kind; narrow rounds, not IDs, fixed it (conclusion:45-50) |
| 28.d | No IDs for tests or evidence | A:483 | All | A | - | boot | none | cut | - | - |
| 28.e | Cite file, line, and concrete behavior | A:484 | All | A | Vague findings | boot | V76 | keep | Covered | - |
| 28.f | Open with what could go wrong, then cause, evidence, and fix | A:485-486 | All | A | - | v0.102.0 `1f4e7ad` | V76 | keep | Covered, plus `parle` guide | - |
| 28.g | Priorities: bugs, regressions, missing tests, drift, broken Summary promises; DOC: links | A:487, D:488 | All | P | Reviewer misses a class | v0.81.0 | `parle` High meaning | move | `parle` header; DOC priorities to batch 3 | main.go:116-117 |
| 28.h | AC ceremony issues are nits after implementation | A:488 | All | A | - | boot | V127 (similar) | cut | - | - |
| 28.i | Report "no issues" directly | A:490 | All | A | - | boot | V78 | keep | Covered | - |
| 28.j | Note each residual risk and verification gap | A:491 | All | A | Hidden gaps | boot | V80 | keep | Covered | - |
| 28.k | Report each change that differs from the AC | A:495 | All | A | Hidden scope growth | boot | V79 | keep | Covered | - |
| 28.l | Always report failures and skipped gates | A:500 | All | A | - | boot | V80 | keep | Covered | - |
| 28.m | A meaning for High (`gavel` only; Govna has none) | V129-131 | All | P,A | Without `parle`, no meaning for High, so the round cap has no trigger | Trial cause 1 (conclusion:44) | `parle` header only | reword | Line in `## Consultation` for the V135 fallback | main.go:116-117 defines High |
| 28.n | A High settled by Out Of Scope does not start a round | V126, V129 | All | A | Rounds run on settled findings | Trial cause 1 | ambiguous | reword | V129 reworded | Codex labels 22% High (conclusion:70) |
| 28.o | A defect found and left is a finding, not a risk | V77 | All | A | - | v0.81.0 review-depth | V77 | keep | Covered | Ar:361 |

### 29 Self-review

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 29.a | Own edits, tests, and reference integrity | R:13 | All | A | - | boot | V58-62 | keep | Covered | - |
| 29.b | Verify scope, behavior, claims, and references against the contract | R:18 | All | P | - | boot | V125 | move | `parle` code review | Ar:350 Consultation Tool |
| 29.c | Red-team the work; challenge assumptions | R:19-20 | All | A,P | No adversarial check without `parle` | boot | V125, V135 | keep | Covered | - |
| 29.d | Order findings by severity; use objective language | R:21-22 | All | A | - | boot | V75 | keep | Covered | - |
| 29.e | Build only when evidence is missing; skip for AC critique and design talk | R:23-24 | All | A | Needless builds | boot | none | reword | Folded into 49.a | - |
| 29.f | Re-read `AGENTS.md` and the AC before reporting | R:28 | All | A | Small | boot | none | cut | - | Reloading worked when asked (log:73); the reviewer compares AC and diff |
| 29.g | Search for stale references after a rename, move, or delete | R:29 | All | A | Dangling references in unchanged files | boot | V62 (partly) | reword | New `## Review` line | The `parle` diff shows changed files only (main.go:127-131) |
| 29.h | Current evidence shows a passing build for code changes | R:30 | Code | A | - | boot | V68 | keep | Covered | - |
| 29.i | Run each acceptance test whose result is unknown | R:31 | All | A | Automated tests outside the suite never run | AC11 `f73326a` | none | reword | New `## Review` line | `gavel` has no rule to run tests in the AC |
| 29.j | Run a check rather than list it as not checked | R:32 | All | A | Lists replace work | AC74 `d296a99` | V80 permits listing | reword | Same line as 29.i | - |
| 29.k | Say why an unexercised test was only reasoned about | R:33 | All | A | - | boot | V80 | keep | Covered | - |
| 29.l | Verified / Red-teamed / Not checked sections | R:35-39, A:502 | All | A | - | boot | none | cut | Personal preference and `parle` report form | Chat style left the canon (upkeep.md:6) |
| 29.m | Not checked lists only Director actions, each named | R:36-37 | All | A | - | AC74 | V81 | keep | Covered | - |
| 29.n | Work without self-review evidence is incomplete | R:40 | All | A | - | boot | none | cut | - | V80-81 carry the evidence duty |

### 14 Direct work or AC

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 14.a | Weigh direct work against an AC at triage | A:244 | All | A | - | boot | V26-28 | keep | Covered | - |
| 14.b | Direct when small, bounded, low-risk | A:245 | All | A,D | - | boot | V26 | keep | Covered | - |
| 14.c | Quick doc and CLI formatting changes are direct candidates | A:246-247 | Code | A | - | boot | none | cut | - | Examples only |
| 14.d | Count source files; more than eight means AC | A:248-250 | Code | A | - | boot | none | cut | - | Deliberate (long-groups-review.md:22) |
| 14.e | AC required for architecture, schema, dependency, security, and similar decisions | A:251 | All | A | Big decisions taken directly | boot | V29-30 | keep | Covered | - |
| 14.f | Ask the Director about a small governance edit | A:252 | All | A,D | - | boot | V30, V91 | cut | V30 requires an AC; V17 lets the Director override | - |
| 14.g | Direct work keeps authorization, scope, docs, and tests | A:253 | All | A | - | boot | V27, V60, V62 | keep | Covered | - |
| 14.h | Every non-trivial change is AC-first | A:254 | All | A | - | boot | V28 | keep | Covered | - |
| 14.i | DOC: a content entry and its companions are direct; checker, build, template, and site changes need an AC | D:247-248,255 | DOC | A | DOC entries get ACs; plumbing changes go direct | AC49 `9f49c7d` | none | move | DOC block of the contract, if DOC stays (batch 6) | - |
| 14.j | Describe direct companions in the release message; no retroactive AC | A:257-258 | All | A | - | boot | V107, B:64 | keep | Covered through step 1 | - |
| 14.k | Skip both reviews for a direct change (`gavel` only) | V73 | All | A | - | Trial | V73 | keep | - | - |

### 15 Size and split

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 15.a | Keep related changes together; split only for separate goals, risks, or timing | A:255-256 | All | A | Agent splits unasked | AC79 `fb3266c` wording | V33 has no test for a split | reword | V33 reworded | Change 1 split without asking (log:20) |
| 15.b | Size each AC by the template | A:260, T:9-14 | All | A | Bloated ACs | AC85-87 `a5fde00` | V45, V141 | keep | Covered | - |
| 15.c | State each requirement once; leave out discussion history | T:10-13 | All | A | - | AC85-87 | V37, V141 | keep | Covered | - |
| 15.d | One AC at a time (`gavel` only) | V32 | All | A | - | Trial | V32 | keep | - | conclusion:26 |
| 15.e | Check the projected batch fits before another implementation | A:376-380 | All | A,B | Batch outgrows one 80-byte message | H:477-491 | none | move | Batch 1 (54) | - |

### 16 AC identity and structure

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 16.a | File `govna/ac<N>-<slug>.md`, kebab slug, `# AC<N> Title` | T:1-2, A:259 | All | A,B | Prep cannot select the file | boot | V28, template | keep | Template; read trigger: writing an AC | Go:2630-2667 |
| 16.b | `N` is one above the highest in `govna/` or `git log --all` | T:4-5 | All | A | Reused number; prep deletes the wrong file | AC85-87 | via V141 | keep | Template | Idea reuse happened when the rule sat outside a read file (log:771-775) |
| 16.c | Summary leads with the outcome; explain labels; name Parts | T:18-22 | All | A | - | AC85-87 | V5, V10, template | keep | Template | - |
| 16.d | In Scope lists paths and is authoritative; name schema changes | T:24-28 | All | A | - | boot | V36, V53 | keep | Covered | - |
| 16.e | Out Of Scope holds adjacent work only | T:30-32 | All | A | Template and V38 pull apart | AC85-87 | V38 is wider | reword | Template line 32: add setups and attackers | conclusion:31-32 |
| 16.f | `## Migration findings` for audit-emitted items | T:34-37 | All | A,G | - | audit era | none | cut | Confirm with batch 6 (62) | next-steps.md:89-90 |
| 16.g | Template points to `govna/development-cycle.md` | T:7 | All | A | Agent reads a file `gavel` skips | AC85-87 | V144 | reword | Drop the pointer | next-steps.md:79-80 |
| 16.h | Binary emits ACs with fixed shape and numbering | Ar:136-178 | All | G | - | audit | none | move | Batch 6 | - |

### 17 Acceptance tests

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 17.a | One test per behavior, with a check that fails without the fix | T:41 | All | A | Tests that cannot fail | v0.81.0 | V37, V61 | keep | Covered | Weak tests: 65 of 184 findings (log:322) |
| 17.b | Label `[Automated]`/`[Manual]` and `[Pre-release gate]`/`[Post-release verification]` | T:42, A:573 | All | A | Owner and timing unknown | boot | template | keep | Template | - |
| 17.c | Prefer automated pre-release tests | T:43 | All | A | - | AC85-87 | template | keep | Template | - |
| 17.d | A manual test needs the Director; the agent cannot verify it | Q:33, A:321 | All | D | Agent claims a manual pass | boot | V81 (names, does not forbid) | reword | New `## Review` line | `ac25`: manual test "covered" by an invalid-argument run (log:818-819) |
| 17.e | Run automated tests during work and again before release | Q:32, R:31 | All | A | Tests outside the suite never run | AC11 | none | reword | Line from 29.i | - |
| 17.f | Record a pending manual review; it does not block Implement completion | A:321 | All | A | - | boot | V81 | reword | With 17.g | - |
| 17.g | A pre-release gate must pass before release | Q:43-45 (DOC); CODE relies on Ratify | All | A,D | `rel` ships with a pending manual gate | boot | V112 covers "fails", not "pending" | reword | V112 reworded | B:55-79 has no test step |
| 17.h | Post-release verification: who runs it, and where it lives after prep | none | All | D,A | The check is lost when prep deletes the AC | none found | none | reword | Director question 2 | See section 5, item 4 |
| 17.i | Name tests, labels, and errors by behavior | A:574 | All | A | - | AC80 | none | move | Batch 3 (35) | - |
| 17.j | DOC: post-release is "no gate", yet every test must pass | Q:37 vs Q:43-45 | DOC | A | Contradiction blocks a legitimate post-release test | none found | none | reword | Settled by 17.h | Known defect, confirmed |
| 17.k | Tests at most three lines; recommendations backed by tests (`gavel` only) | V39, V44 | All | A | - | Trial | V39, V44 | keep | - | log:756-757 |

### 18 Progress and handoff

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 18.a | `## Status` uses `PENDING`, `IN PROGRESS`, or `DEFERRED` with a reason | A:463, T:49-53 | All | A | - | boot | V84, template | keep | Template | - |
| 18.b | Status by phase for partial work | A:464, T:53 | All | A | Conflicts with V144 | boot | V144 says skip phase rules | reword | Template: "list what is done and what is open" | Inventory gap 18 |
| 18.c | Never write `DONE`; prep deletes the AC | A:465, T:53 | All | A,B | - | AC85-87 | template | keep | Template | - |
| 18.d | Follow-on ideas go to `plan.md`, or to the user | A:466-467 | All | A | Ideas lost | boot | V82 | keep | Batch 3 (31) | log:219-221 |
| 18.e | Flag completed AC files left after Package | R:47 | All | A | - | boot | none | cut | Prep deletes them | - |
| 18.f | Unscoped stubs stay `PENDING` with TBD scope | Y:68-70 | All | A | - | boot | none | cut | `gavel` writes no stubs (V33) | - |
| 18.g | Status carries approval, finished work, and open items for a new session | V84 | All | A | Session loss | Trial | V84 | keep | - | Worked across agents (log:342-345) |
| 18.h | An unstarted AC rides in the release commit and stays out of the message | V108 | All | A,B | - | Trial | V108 | keep | Batch 5 checks prep's selection | MAC12 defect can delete it |

### 19 Phase routing

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 19.a | Lifecycle Draft, Audit, Refine, Implement, Ratify, Package | A:264 | All | A,D | - | boot | two stops | cut | V46-49, V85-86 | conclusion:26 |
| 19.b | Report each automatic transition | A:265 | All | A | - | AC31 `2b2874a` | none | cut | - | - |
| 19.c | Pause when eligibility fails or a Director decision appears | A:266-267 | All | A | - | boot | V20-21 | keep | Covered | - |
| 19.d | Automatic steps never authorize Implement or release | A:268 | All | A | - | AC31 | none | cut | No automatic steps | - |
| 19.e | Draft then automatic review | A:269-272 | All | A | - | AC31 | V31, V40 | keep | Covered | - |
| 19.f | Only explicit action words advance | A:360-363 | All | A | Agent starts on "looks fine" | boot | V46 "approves", V49 | reword | Add to V46: "Treat a reply that asks a question or changes the plan as no approval." | - |
| 19.g | An unnumbered command applies only when one AC qualifies; else ask | A:367-369 | All | A | Wrong AC implemented | AC23 `c2c1e11` | none | reword | New line after V49 | Two plans waited at once (log:71) |
| 19.h | Release batch forms and named-batch syntax | A:370-375 | All | A,D | - | H:465-491 | V107 | move | Batch 1 (54) | - |
| 19.i | `fit` check before another Implement | A:376-380 | All | A,B | Entry condition lost | H:477-491 | none | move | Batch 1 (54) | Entry condition E9 below |
| 19.j | A compound request authorizes only the named action | A:384-385 | All | A | - | boot | V21, V105 | cut | - | - |
| 19.k | Ambiguous or implicit replies do not advance | A:386 | All | A | Same as 19.f | boot | none | reword | Merged into 19.f | - |
| 19.l | Phase words count only as commands, not as coding language | A:387-391 | All | A | - | boot | V49, V99, V105 | keep | Covered | - |
| 19.m | Track the primary repository and phase internally | A:411-417 | All | A | - | boot | none | move | Batch 1 (12) | - |
| 19.n | No utility: ask for `govna audit --with-utilities` before Implement of the first utility | N:261; `renders-b2/rust`, `renders-b2/swift` line 261 | N | A,D | New utility built without its rules | H:1280-1318 | none | move | Batch 6 (46) | An Implement entry condition |
| 19.o | Parent: a child in In Scope is primary; add the child folder before editing | K:422-424 | P | A | Edits in an unreachable folder | v0.67.0 | none | move | Batch 6 (63) | An Implement entry condition |

### 20 Plan review

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 20.a | Challenge paths, side effects, docs, scope, edge cases, omissions, testability, size | A:273 | All | P | Thin plan review | v0.81.0 | V40; `parle ask -p` | keep | Covered by tool | main.go:119-123 |
| 20.b | The plan review edits nothing | A:274 | All | P | - | boot | `parle` read-only | keep | Tool | - |
| 20.c | Pause after Audit unless automatic Refine applies | A:275-276 | All | A | - | AC31 | none | cut | Two stops | - |
| 20.d | Auto-fix only findings outside Director-owned categories with one valid fix | A:277 | All | A | Reviewer grows scope with no Director decision | AC31 | V41 lacks the exclusion | reword | V41 reworded | log:196-197 |
| 20.e | Block on an open contract-integrity finding | A:278 | All | A | - | AC31 | V22 | move | Batch 1 (07) | - |
| 20.f | Report each finding resolved without the Director | A:279 | All | A | Silent fixes | AC31 | V83 | keep | Covered | `parle` guide asks one line per finding |
| 20.g | Resolve findings, add decisions, never implement during review | A:280-285 | All | A | - | boot | V43, V46-47 | keep | Covered | - |
| 20.h | Add a finding to the AC only when it changes scope, a decision, or a test (`gavel` only) | V42 | All | A | Plan bloat | Trial | V42 | keep | - | Plans grew each round (conclusion:66) |
| 20.i | Leave test wording to the code review; cap plan rounds at two (`gavel` only) | V127, V129 | All | A | - | Trial cause 3 | V127, V129 | keep | - | conclusion:46 |

### 21 Readiness before implementation

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 21.a | Run the check after every review question is resolved | A:421 | All | A | - | AC24 `170ebf8` | V47, V49 | keep | Covered | - |
| 21.b | Each settled decision lands in the AC verbatim | A:422 | All | A | Implement against a stale plan | boot | V47 | keep | Covered | - |
| 21.c | Chat record satisfies the check for an immutable emitted AC | A:423 | All | A | - | AC24 | none | move | Batch 6 (62) | - |
| 21.d | Tests match the settled wording | A:424 | All | A | - | boot | V47 | keep | Covered | - |
| 21.e | Title and Summary lead with the outcome | A:425 | All | A | - | AC16 `89704c9` | V5, template | keep | Covered | - |
| 21.f | New `AGENTS.md` rules follow Instruction Style | A:426 | All | A | - | boot | none | move | Batch 1 (02) | - |
| 21.g | Report a clean check; flag gaps; stay before Implement on a gap | A:427-430 | All | A | Plan reaches the stop with open design | boot | none | reword | New line before V48 | `ac25` (log:756), `ac26` In Scope choice (log:842-844) |
| 21.h | Silent gate check before any file change | A:77 | All | A | - | boot | V46, V53, V60, V93 | move | Batch 1 (05) | - |

Implement entry conditions after the cut, so none is lost silently:
E1 explicit `Implement` (V46, V49, plus the 19.f wording); E2 questions answered (V49 takes the recommendations);
E3 decisions in the AC (V47); E4 tests match (V47); E5 no open choice in the AC (new, 21.g);
E6 one AC at a time (V32); E7 history searched (V34); E8 the AC is identified (new, 19.g);
E9 the projected batch fits (missing; batch 1); E10 first-utility audit (missing; batch 6);
E11 child folder writable (missing; batch 6); E12 a High left at the round cap goes to the Director (V131).

### 22 Supporting edits

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 22.a | Applies during work and corrections | A:204 | All | A | - | boot | V55 | keep | Covered | - |
| 22.b | Touch an omitted file only when the change breaks it | A:205-206 | All | A | - | boot | V55 "requires" | keep | Covered | - |
| 22.c | Verification artifacts: tests, fixtures, mocks, goldens | A:207 | All | A | - | boot | V55 "tests" | keep | Covered | - |
| 22.d | Mechanical update to a production reference with one outcome | A:208-210 | Code | A | A needless stop, not harm | boot | none | cut | V56 stop-and-ask | Watch item, no trial case (long-groups-review.md:43) |
| 22.e | Lockfile only as output of a named dependency decision | A:211-212 | Code | A,B | Build-written `go.sum` or `Cargo.lock` sits outside In Scope | boot | none | reword | V55 reworded | Go:417-418 runs `go mod tidy` |
| 22.f | Doc reference only for an exact settled fact | A:213-214 | All | A | - | boot | V55 "exact doc" | keep | Covered | - |
| 22.g | Create a verification file only when no existing file fits | A:215-217 | All | A | - | boot | V54-55 | keep | Covered | - |
| 22.h | No new behavior, interface, dependency, or migration | A:218-220 | All | A | Scope growth | boot | V56-57 | keep | Covered | - |
| 22.i | Return to the Director on a decision, expansion, or several outcomes | A:221-223 | All | A | - | boot | V56-57 | keep | Covered | - |
| 22.j | Record and report each supporting path | A:224-225 | All | A | - | boot | V79 | keep | Covered | - |
| 22.k | No second authorization for an eligible supporting edit | A:226 | All | A | - | boot | V55 | keep | Covered | - |
| 22.l | Emitted-AC routing targets count as scope | A:190,449-452 | All | A | - | audit | none | move | Batch 6 (62) | - |

### 23 Correction and re-entry

| ID | Requirement | Source | Prof | Owner | Failure if lost | Reason found | `gavel` | Call | Destination / read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 23.a | A scope, contract, or decision change returns to the Director | A:288 | All | A | - | boot | V56-57 | keep | Covered | - |
| 23.b | An implementation-only correction stays in the work | A:289 | All | A | - | boot | V74 | keep | Covered | - |
| 23.c | Bounded completeness exception: up to 3 missed-path fixes | A:290-305 | All | A | One stop per missed path | boot; Ar:334 | none | cut | V56 stop-and-ask | No missed-path stop seen in the trial |
| 23.d | Decision re-entry: record mid-work decisions, then resume without a new `Implement` | A:306-309 | All | A | The agent stalls, or acts on an unrecorded decision | AC93 `28b41dd`, v0.67.0 | V47 covers approval time only | reword | V47 reworded | "yes on all 3 ... rel" (log:686) |
| 23.e | Exceptions never authorize Implement or release | A:310 | All | A | - | boot | none | cut | No exceptions remain | - |
| 23.f | A Director-owned acceptance finding returns to the Director | A:338 | All | A | - | boot | V57, V110 | keep | Covered | - |
| 23.g | Fixes stay inside scope during the work (`gavel` V74 vs V57) | V57, V74, V128 | All | A | Behavior added with no stop | Trial | conflict | reword | V74 reworded | Three cases (conclusion:56-57; log:206-208,222-225) |

## 3. Machine-readable dependencies

| Item | Writer | Reader | Accepted form | On failure | In `gavel` |
|---|---|---|---|---|---|
| AC file name | Agent | Prep `_prep_find_ac_files` (Go:2630-2667); bare-ID scan exemption (Go:2267); `plan.md` pointer check (Go:2424) | `govna/ac<N>-<slug>.md`; regex `^govna/ac[0-9]+-[^/]+\.md$` | Prep: "AC<N> must select exactly one ..." exit 1; scan flags IDs in a misnamed AC | Same (V28) |
| Template path | Govna | Bare-ID scan (Go:2308) allows AC and AT IDs there | `govna/ac-template.md` | Moving it makes its examples fail the scan | Same (V141) |
| AC heading and sections | Agent | Agent, Director, `govna audit` (batch 6); no script | `# AC<N> Title`; `## Summary`, `## In Scope`, `## Out Of Scope`, `## Acceptance Tests`, `## Status` | None mechanical | Same, through the template |
| Test labels | Agent | Agent, Director | `**AT<N>** [Automated\|Manual] [Pre-release gate\|Post-release verification]` | None mechanical; AT IDs outside AC files fail the scan | Template |
| Status values | Agent | Agent | `PENDING`, `IN PROGRESS`, `DEFERRED` + reason; no `DONE` | None mechanical | Template; V84 |
| Plan-stop line | Agent | Director | `Awaiting Implement.` | None | V48 (`gavel` only) |
| Command words | Director | Agent | `Implement`; `Package`/`pack`/`prep` alone; `rel`/`release`; `consult` | Mention or quote is not a command (V105) | V49, V99, V103, V136; Govna's Draft/Audit/Refine/Ratify and `Package AC<N>+AC<M>` dropped (batch 1) |
| `--markdown` refusal | Build | Agent | Exit 1: "`--markdown` covers Markdown-only changes; `<path>` changed; run ./build.sh"; exit 2 with targets | Agent falls back to the full build (V67) | V65 |
| DOC `./build.sh` with no arguments | Build | Agent | Prints usage, exit 0 (Doc:1451-1453); `--markdown` gives "usage: build", exit 2 | Agent can read exit 0 as a pass | Missing; DOC line in section 1 |
| Rust validation token | Full build (Rs:1077-1079) | Prep `-t` or `GOVNA_PREP_VALIDATION_TOKEN` (Rs:1445-1456) | Token equals a fresh fingerprint of `HEAD` and the Git-visible state | "missing or stale; running fallback pre-change build" | Through V100 and step 1; batch 4 |
| Go utility README usage | Agent | Full build help probe (Go:836-842) | `cmd/<u>/README.md` `### Usage` then a text fence equal to the help | Full build fails; `--markdown` does not check it | V111 catches it before prep |
| Finding labels | `parle` reviewer | Agent: round cap V129-131 | High, Medium, Low (`parle` main.go:116-117); Govna used `F<#> [High\|Medium\|Low\|Nit]` | No High means no later round | `parle` only; fallback missing (28.m) |
| `parle` count line | Agent | Director | "found 0 High, 2 Medium, 1 Low in 2m13s" | None | `parle guide` |

Compatibility note for `govna audit` (no decision): Govna's emitted adoption ACs rely on A:79, 190, 423,
and 432-453. `gavel` has none of them, so an emitted AC would lose its phase and scope rules (batch 6).

## 4. Handoffs

Checked:

| Row (Codex table) | Result |
|---|---|
| 04, 28, 29, 60 | Partly kept. Findings, risks, failed checks, and Director checks survive (V75-81). Test results per test are missing (25.g, 29.i). |
| 14-19, 34 | History lookup (V34), direct choice (V26), and Status resume (V84) survive. Picking the AC when several wait is missing (19.g). |
| 15, 19, 54 | `gavel` has no projected-batch check before work starts; V32 only orders the work. Passed to batch 1. |
| 17, 25-29, 54 | Gap. Owner and timing of each test do not reach the release gate (V112). Post-release tests have no home (new defect). |
| 20-23, 25, 27 | Plan fixes (V41-43), supporting edits (V55), missed scope (V56-57), and acceptance fixes (V74) exist. Re-entry is missing; V41 and V74 let scope grow. |
| 22-24, 38, 40, 42, 43 | Lockfile missing (22.e). Generated copies and migrations passed to batch 3. |
| 16, 18, 31, 32, 35, 54-56 | I supply: AC name form, numbering source, and Status, which no script reads. V108 protection of an unstarted AC depends on prep's parser. |
| 26, 49-52, 57 | Evidence policy set in section 1. Build side effects passed to batch 4. |
| 01, 16-23, 49, 61, 62 | Every immutable-plan exception (A:79, 190, 423, 436-453) is cut only if batch 6 cuts audit adoption. |
| 09, 12, 26, 35, 43, 50, 58-64 | Child state in evidence (26.f) and parent builds through child overrides (K:428) passed to batches 5 and 6. |

Passed on:

| To | What to check |
|---|---|
| Batch 1 | 15.e, 19.h, 19.i: batch fit before another Implement (entry condition E9). 21.h session gate check. 20.e, 25.i, 21.f. |
| Batch 3 | 25.j and 28.g DOC review priorities (links, cross-references). 17.i behavior naming. Generated copies (40) and migrations (38) under V55-56. Template `T:28` schema line. |
| Batch 4 | Go full build runs `go mod tidy` and `go fix` (Go:417-477): files can change during a passing build. Does that count as "an edit after" for V111? Rust token after a skip-era Markdown edit. Rust library-only repos can never satisfy V68. |
| Batch 5 | V108: an unstarted AC must survive prep (MAC12 defect). A stray root binary from a direct `go build` is not ignored, and release captures the whole tree (49.j). |
| Batch 6 | 19.n first-utility audit (E10) and 19.o child folder (E11) are Implement entry conditions. 16.f, 21.c, 22.l depend on keeping audit adoption. 26.f child evidence. 14.i DOC direct entries, if DOC stays. |
| Scenario reviewer | After a Director change request at the result stop, does V129's three-round cap restart? V72 requires a review before each report. |

## 5. Script and canon defects

1. **Known, confirmed (reading code).** DOC `./build.sh` with no arguments prints usage and exits 0
   (`doc/build.sh:1451-1453`). `--markdown` exits 2 with "usage: build". Under `V67` a DOC agent can
   report an edit as checked when nothing ran.
2. **Extends a known item, confirmed (reading code).** Go `--markdown` (`go-u/build.sh:3442-3450`) runs only
   `_markdown_checks` (`:234-262`). The utility README usage check at `:836-842` runs only in the full build.
   A Markdown-only edit to `cmd/<u>/README.md` passes `--markdown` and fails the full build.
   This is a design limit, from v0.78.0 "Only `.md` files qualify" (`H:956`), not a broken promise.
   It means "Markdown-only" does not mean "checked by the Markdown checks". The full build before prep catches it.
3. **New, canon (reading text).** DOC Ratify revalidation (`doc/AGENTS.md:342-343`) skips `./build.sh` only
   when the correction is "not covered by this repo's own build validation". DOC's `build.sh` validates
   nothing, so the condition never applies and no DOC route to run a build exists.
4. **New, canon (reading text; `rg` over `internal/canon/assets`).** A `[Post-release verification]` test
   has no owner and no record after release. It appears only at `go-u/govna/ac-template.md:42-43`,
   `go-u/AGENTS.md:573`, and `doc/govna/release.md:37`. Prep deletes the AC that holds it. No Completed
   Release rule (`A:507-514`) or `history.md` rule asks anyone to run it or keep it.
5. **Known, confirmed (reading text).** `doc/govna/release.md:37` calls a post-release test "not a gate".
   Lines 43-45 require every test to pass before release.
6. **New, for `gavel` (reading text).** CODE's Pre-Release Checklist (`go-u/govna/build-release.md:55-79`)
   has no test step; DOC's does (`doc/govna/release.md:43-45`). Govna CODE gates tests through Ratify
   (`A:352`). `gavel` follows step 1 only (`V100`) and has no Ratify, so nothing in its release path checks
   a pending test.

## 6. Questions for the Director

1. Build skip (`V66`): narrow it to the active AC file, or keep it for all Markdown?
   Narrowing restores your v0.79.0 rule for the mixed case and still removes the trial's Status-edit build.
   Keeping it needs a reworded `V68`: "Name each edit that no build has checked in the report."
   Recommendation: narrow it.
2. Post-release tests: where do they live after prep deletes the AC?
   (a) Drop the timing label in `gavel`'s template, so every test gates the release. A check that can only run
   after release goes into the `history.md` section under Risks, in plain words.
   (b) Keep the label and add a rule to list each one in the release report for the Director.
   Recommendation: (a). It also settles the DOC contradiction (section 5, item 5).
3. Forced choices in a plan: must every In Scope choice that the request did not make become a numbered question?
   Without it, `ac26` hid its main choice in In Scope. With it, the lists ran to 9 to 11 questions.
   Recommendation: list forced choices in one "Taken:" line, and ask only the real choices (next-steps.md:66-67).

## 7. Evidence limits

- I ran no agent session, build, or release. Every script claim comes from reading code.
- I read `parle guide` from `parle`'s `cmd/parle/main.go:100-170`; I did not run `parle`.
- Most rules in these functions first appear in `c869012` (Bootstrap). They came from before Govna's history,
  so no reason is on record. Later wording commits are cited where `git log -S` found them.
- My renders covered Rust and Swift without utilities, a Go parent, a Rust parent, and a Swift parent with
  utilities (`renders-b2/`). Profile differences in these functions are only: DOC; no-utility line 261;
  the Rust token lines; parent child-state and child-build lines.
- I did not check Rust's or Swift's `--markdown` code paths line by line; batch 4 owns them.
- The trial log is one repository and two days. A rule kept or cut here on trial evidence has thin support.
