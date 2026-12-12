# Batch 3 review: consumer content, engineering practices, identifiers, utilities, DOC editorial work

Reviewer 3 of 6, 2026-12-11. Groups G7, G8, G9, G10a, G10b, G11, G12.
Functions 24, 33, 40, 42; 31, 32; 35; 37, 38, 39, 41; 43, 44; 45, 47; 48.

Paths: `R/` = `scratchpad/renders/`, `R3/` = `scratchpad/renders-3/` (my renders: `rust`, `swift`,
`rust-child`, `swift-child`, `rust-k`, `swift-u-k`, `go-k`). `V` = `gavel/canon/AGENTS.md`.
Call meaning: keep = the requirement survives where it is or in the `gavel` line named; move = it survives in
another file; reword = it survives with changed text; cut = it goes. A requirement Govna states and `gavel`
already carries is "keep" with the `gavel` line as destination.

## 1. Summary

Counts over 160 requirements: keep 84, cut 38, move 20, reword 18.

Most important calls:

1. **Identifier rule (35): keep a short, exact bare-identifier rule in `gavel`'s `AGENTS.md`.** The scan's
   failure message tells the agent to "move it to a place the AGENTS.md bare-identifier rules allow"
   (`R/go-u/build.sh:2322`). `gavel` has only "no bare AC number" in `history.md` (V113). The rule must list
   the places the script really allows, which differ from Govna's own wording (section 2, 35.b).
2. **`plan.md` rules (31, 32): cut the six rules the build now enforces; move the agent-only rules into
   four `plan.md` header lines.** The four: defer only on the Director's word with the reason; the
   `- IE<N>: ` item form with indented later lines; number one above `Highest IE number used`; the AC
   pointer form, kept through conversion. The trial log shows a rule in an
   unnamed file went unread (`trial/log.md:783-790`); the header is read every time an idea is written.
3. **New defect in `gavel`: "Use plain ASCII" (V11) conflicts with the `→` AC pointer.** Prep finds a
   shipped idea only by `→[ \t]+govna/ac<N>-` (`R/go-u/build.sh:2681`); the 110-limit exception accepts only
   `→ govna/ac<N>-<slug>.md` (`:2424`). An ASCII `->` pointer is silently never swept.
4. **Utilities (45, 47): ship the CLI rules in every CODE profile; cut the abstract "Independent Utility
   Versions" section and keep only the stack declaration forms.** The Go build probes help and version
   whether or not the profile has CLI rules; Swift has no declaration form and no probe at all, and the one
   live Swift consumer (`swift-repo`) has no `--version` and no `-?`.
5. **DOC (48): `gavel` has no DOC path.** The one live DOC repository (`bits`) is a published site. Keep
   `govna/editing-guidelines.md` (named by a DOC `gavel` line), cut its Govna-maintainer line, and fix the
   hard-wrap line that contradicts the 110 `plan.md` check.

New script defects: Swift and Rust prep can sweep `plan.md` without the `plan.md` check (D1); a Go
version-probe message names the wrong form (D2). Details in section 5.

## 2. Requirement records

Columns: ID | requirement | source | profiles | owner | failure if lost | reason found | `gavel` | call |
destination and read trigger | evidence.

### Function 24: same-pass changes

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 24.a | Preserve unrelated local changes | R/go-u/AGENTS.md:457; R/doc/AGENTS.md:459 | All | Agent | User work lost | Bootstrap `c869012`; none found | V59 | keep | V59, every edit | Same text |
| 24.b | Edit only needed files plus affected docs, one commit | go-u/AGENTS.md:458 | All | Agent | Scope creep | None found | V53-58, V94 | keep | V53-58 | Release makes the one commit (V94) |
| 24.c | Update docs in the same pass for a new file, command, flag, decision | :459; doc :461 drops command, flag | All | Agent | Stale docs | None found | V62 | keep | V62 | V62 is wider |
| 24.d | Carry a mid-work decision change through files, docs, tests in one pass | :460; doc :462 | All | Agent | Tests and docs keep the old decision | None found | Partly V47, V62 | reword | V62: "...in the same pass, also after a decision changes" | Inventory gap row 24 |
| 24.e | Update user-facing docs when commands, setup, outputs change | :461; doc :463 | All | Agent | Stale README | None found | V62 | keep | V62 | Covered |
| 24.f | Touch arch, plan, style docs only when materially affected | :462; doc :464 | All | Agent | Doc churn | None found | V58 | cut | V58 "smallest change" carries it | Duplicate intent |
| 24.g | Ship behavior docs with code | R/go-u/govna/development-guidelines.md:109 | Code | Agent | None (V62) | None found | V62 | cut | V62 | Duplicate |
| 24.h | Verify every referenced symbol or path | dev-guidelines:110; R/doc/govna/editing-guidelines.md:44 | All | Agent | Dangling references | None found | Named doc V143 | keep | dev-guidelines, read on code change (V143) | No script checks references |
| 24.i | DOC: ship docs with content; update every affected doc in one pass | editing-guidelines:43,45 | Doc | Agent | Stale pages | None found | Missing | keep | DOC guide (see 48) | No DOC build |

DOC difference: DOC drops "command, flag", "tests", and "architecture" from 24.c-24.f and has no bold
tests line (`R/doc/AGENTS.md:461-464`).

### Function 33: product, audience, architecture, direction

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 33.a | README starter: what the repo is, `## Why` | R/go-u/README.md:1-7; R/doc/README.md | All | Agent, human | New repo has no product intro | None found | Missing | move | `gavel/canon/README.md` starter; read at repo setup | `gavel` has no starters (next-steps:8 wants templates) |
| 33.b | README `## Governance`, `## AC Workflow` (six phases, batch, audit) | go-u/README.md:9-23 | All | Human | None; text is wrong under `gavel` | Hist v0.68.0 era | Missing | reword | One line in the starter: "`AGENTS.md` holds the working rules." | Line 23 claims prep rejects a partial batch (known defect) |
| 33.c | arch.md starter: Purpose, Summary, Platform, Components, Data flow, Notes | R/go-u/arch.md:3-21,32-34,42-45 | Code | Agent, human | No architecture record | None found | Missing | move | `gavel/canon/arch.md` starter | Stack differs only in Platform line (`R/swift-u/arch.md:13`) |
| 33.d | arch.md `## AC Lifecycle Control Flow` | arch.md:36-40 | Code | Human | None | AC62 era | Missing | cut | - | Describes Draft-Audit-Refine-Ratify, replaced by V26-49 |
| 33.e | arch.md `## Core Files` list | arch.md:22-30 | Code | Human | Wrong map | None found | Missing | reword | Starter: drop `development-cycle.md`; drop "no external tools" | Script calls git, awk, sed, go, staticcheck (`go-u/build.sh:388,506`) |
| 33.f | CODE direction lives in arch.md `## Product Direction`, before `## Conventions` | arch.md:47-49; R/go-u/govna/development-cycle.md:65 | Code | Agent; build | Direction lands in plan.md | Hist v0.87.0 | Missing | keep | arch starter section; build flags the heading in plan.md (`go-u/build.sh:2462-2463`) | Error text names the destination |
| 33.g | DOC direction lives in plan.md `## Content Direction` | R/doc/plan.md:3-5 | Doc | Agent | No editorial goals | Hist v0.87.0 | Missing | keep | DOC plan starter | DOC check runs with `direction=0` (`R/doc/build.sh:428`) |
| 33.h | Keep arch.md to built architecture | dev-guidelines:111 | Code | Agent | Plans in arch.md | None found | Named doc | keep | dev-guidelines (V143) | - |
| 33.i | Update arch.md when architecture changes materially | arch.md:51-54 | Code | Agent | Stale arch | None found | V62 | keep | Starter `## Conventions` | - |

### Function 40: propagation and self-contained tooling

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 40.a | Fix every template and rendered copy in the same change | dev-guidelines:34 | Code | Agent | Copies drift | Bootstrap; none found | Named doc | keep | dev-guidelines (V143) | Agent only |
| 40.b | Grep the repo for the changed pattern before calling a fix done | :35 | Code | Agent | Sibling defect stays | None found | Named doc | keep | Same | Matches V128 "fix the kind of hole" |
| 40.c | Template wins when it diverges from output | :36 | Code | Agent | Wrong copy kept | None found | Named doc | keep | Same | - |
| 40.d | Keep `build.sh` self-contained | :37; R/go-u/govna/build-release.md:9 | Code | Govna maintainer | None for adopters | None found | Missing | move | Govna's maintenance rules; in `gavel` replace with "Copy `build.sh` whole from Govna; never edit it" | Today only a `parle` Project Rule (`parle/AGENTS.md:148`) |
| 40.e | Add no sourced production helper modules | :38 | Code | Govna maintainer | Same | None found | Missing | move | Same as 40.d | Same |
| 40.f | One canonical build command; route checks through it; keep release out of routine work | build-release:5-7 | All | Agent | Direct tool runs claim health | None found | V65-67, V94 | keep | V65-67 | - |
| 40.g | DOC: propagate governance changes across flavor overlays | R/doc/govna/editing-guidelines.md:46 | Doc | Govna maintainer | None; no adopter has overlays | None found | Missing | cut | - | Only Govna renders flavors |

### Function 42: test coverage

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 42.a | Tests in the same pass as every code change | go-u/AGENTS.md:471 | Code | Agent | Untested change | None found | V60 | keep | V60 | - |
| 42.b | Test every new function and error path | dev-guidelines:53 | Code | Agent | Gaps | None found | Named doc | keep | dev-guidelines | Go prints coverage only, no gate (`go-u/build.sh:583-601`) |
| 42.c | Document each coverage gap from out-of-scope mocking | :54 | Code | Agent | Hidden gap | None found | Partly V80 | keep | dev-guidelines | - |
| 42.d | Label live or manual tests `[Manual]` | :55 | Code | Agent | None | None found | AC template | cut | AC label rule (batch 2, function 17) | Duplicates `go-u/AGENTS.md:573`, template :42 |
| 42.e | Rust: each `[[bin]]` has `tests/<name>_cli.rs` | R/rust-u/build.sh:505-508 | Rust | Build | - | None found | Build | keep | Script; its message names the fix | Build guarantee |
| 42.f | Rust: test all targets and features | rust dev-guidelines:145 | Rust | Build | None | None found | Build | cut | Script runs it (`rust-u/build.sh:722-730`) | Upkeep line 7 |
| 42.g | A fix's test fails without the fix | V61 | All | Agent | Tests that cannot fail | `gavel` trial | V61 | keep | V61 | next-steps:63 |

### Function 31: future ideas and deferral

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 31.a | Record follow-on improvements in plan.md | go-u/AGENTS.md:466 | All | Agent | Lost ideas | None found | V82 changes it | cut | V82: name in report, write only on the Director's word | Deliberate; `trial/log.md:219-221` |
| 31.b | Tell the user when no plan file exists | :467 | All | Agent | - | None found | V82 | cut | V82 | Covered |
| 31.c | Keep roadmap decisions and IE items in plan.md | R/go-u/govna/development-cycle.md:46 | All | Agent | - | None found | V82, V115 | cut | Implied by the file and V82 | CODE direction is in arch.md (33.f) |
| 31.d | Defer only when the Director defers; state the reason | :51-52; R/doc/govna/editing-cycle.md:51-52 | All | Agent, Director | Agent parks ideas; reasons lost | Hist v0.87.0 | Missing | move | plan.md header line; read when writing an idea | Build checks placement only (`go-u/build.sh:2466-2479`) |
| 31.e | Hold an idea for the AC-ceremony evaluation in `### AC-First Workflow` | :60 | All | Agent | None | None found | V26-33 | cut | - | Points to a heading `gavel` lacks |
| 31.f | Convert an idea to a pointer when it goes to an AC; keep its number | :63-64 | All | Agent | Number reuse; no sweep | Hist v0.63.0 (`history.md:1512`) | Missing | move | plan.md header, with 32.j | Prep sweep needs the pointer (32.j) |
| 31.g | Remove an idea when rejected, retired, or shipped | :66 | All | Agent; prep | Shipped ideas linger | Hist v0.61.0 | V115 (shipped), V82 | keep | V115 at Package | Trial: IE19-IE24 left on ship (`trial/log.md:371,446,498`) |

### Function 32: idea numbers, layout, pointers

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 32.a | One blank line between IE items | development-cycle:47 | All | Build | None | Hist v0.61.0, v0.100.0 | Build | cut | Build message gives the fix (`go-u/build.sh:2434`) | Rule unread under `gavel` (`trial/log.md:783-790`); now enforced |
| 32.b | Start an item with `- IE<N>: ` | :48 | All | Agent | Malformed item escapes every check | Hist v0.87.0 | Missing | move | plan.md header | Any other form is invisible to the check and the sweep (`:2432,2478,2679`) |
| 32.c | Indent later item lines two spaces | :49 | All | Agent | Wrapped pointer item partly swept | Hist v0.87.0 | Missing | move | Same header line as 32.b | Script accepts any indent (`^[ \t]+[^ \t]`) |
| 32.d | Items under `### Deferred` or `### Open` in `## Ideas To Explore` | :50 | All | Build | None | Hist v0.87.0 | Build | cut | Starter headings; build checks | `:2466-2479,2489-2492` |
| 32.e | Lines about 110 characters or fewer | :53 | All | Build | None | Hist v0.98.0 | Build | cut | Build checks a hard 110 | "about" is wrong (D8) |
| 32.f | Line-limit exception | :54; DOC :54 | All | Build | None | Hist v0.87.0 | Build | cut | Build's own exception (section 3) | CODE points to the history format; script is narrower |
| 32.g | One `Highest IE number used: <N>` line above `### Deferred` | :55 | All | Build | None | Hist v0.100.0 | Build | cut | Starter holds the line | `:2446-2456,2493-2494` |
| 32.h | Number a new item one above the line and raise it | :56-57 | All | Agent; build | Reused number | Hist v0.100.0; incident IE24 (`trial/log.md:768-780`) | Missing | move | plan.md header | Build blocks reuse, not gaps; DOC learns only at prep |
| 32.i | Keep the number when an item leaves | :58 | All | Build | None | Hist v0.100.0 | Build | cut | Build compares with `HEAD` (`:2501-2506`) | - |
| 32.j | Pointer form `- IE<N>: <text> → govna/ac<N>-<slug>.md`, at the item's end; arrow and path on one line | :61-62 | All | Agent; prep | Shipped idea not swept | Hist v0.87.0 | Missing; V11 conflicts | move | plan.md header, with an ASCII exception in V11 | Prep regex `:2681`; arrow-at-end check `:2427` |
| 32.k | ACs live in `govna/ac<N>-<slug>.md` | :67 | All | Agent | - | None found | V28 | keep | V28 | - |
| 32.l | Unscoped stub: marked, TBD, `PENDING` | :68-70 | All | Agent | - | None found | Missing | keep | Batch 2 decides (16, 18) | Handoff |
| 32.m | Header link to `development-cycle.md` `## Notes` | R/go-u/plan.md:5-6 | All | Agent | Link breaks if the file is cut | Hist v0.62.0 | - | reword | Header holds the rules itself | No script reads the link |
| 32.n | Bare IE allowed anywhere in plan.md | go-u/AGENTS.md:576 | All | Build | - | Hist v0.59.0 | Missing | keep | The 35.b rule | `:2321` |
| 32.o | The whole `plan.md` check | `go-u/build.sh:2345-2533` | All | Build | - | Hist v0.87.0, v0.100.0 | Build | keep | Script whole | Brief rule 10 |

Profile notes for 31-32: identical in every CODE stack and parent. A child has no plan.md
(`R/go-u-k/govna/development-cycle.md:48` "no roadmap of its own"); its check prints "No plan.md". DOC runs
the check only at prep (`R/doc/build.sh:262`), so the header rules matter more there.

### Function 35: durable identifiers

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 35.a | Name tests, output labels, comments, errors by behavior | go-u/AGENTS.md:574; doc :530 | Code | Agent | AC numbers leak into code | Bootstrap; none found | Missing | move | dev-guidelines; read on code change (V143) | Only Go test names are linted (35.k) |
| 35.b | Bare AC, AT, IE only in allowed places | :575-579; doc :531-535 | All | Agent; build | Build fails; message points to rules `gavel` lacks | Hist v0.56.0, v0.70.0 | V113 only | reword | V `## Changes`, one rule with the script's real places (below) | Message `:2322` cites "the AGENTS.md bare-identifier rules" |
| 35.c | Governed Markdown list | :577; doc :533 | All | Build | - | Hist v0.70.0, v0.71.0 | Missing | keep | Folded into 35.b | CODE and DOC lists differ |
| 35.d | `Historical:` prefix for a shipped-AC comment; delete irrelevant ones | :580-581 | All | Agent | None | None found | Missing | cut | Script keeps tolerating it | `git grep` in six repos: only the rule text uses it |
| 35.e | Reserve Part identifiers | :575 | All | Agent | Little | Hist v0.56.0: no written form | Missing | reword | Name Part only if batch 2 keeps Parts (template :22) | No script scans Part |
| 35.f | `history.md` has no bare AC number | V113 | Code | Agent; build | - | `gavel` | V113 | reword | V113: "no bare AC, AT, or IE number" | Scan flags all three there |
| 35.g | Child: no allowance anywhere | R/go-u-k/AGENTS.md:422 | K | Build | Child CHANGELOG gets parent AC refs | Hist v0.56.0 | Missing | keep | Script; batch 6 owns child text | Child mode `:2277-2310` |
| 35.h | Child commit messages get no allowance | :422 | K | Build (by accident) | - | Hist v0.56.0 | Missing | keep | Script | Child prep with an AC ref fails selection, "found 0" (`:2660-2662`) |
| 35.i | Scan at every full, scoped, no-package, `--markdown` build and at prep | `go-u/build.sh:246,276,407,1460`; rust `:696,704,800,1148,1405`; swift `:687,844,897,985`; doc `:261` | All | Build | - | Hist v0.56.0 | Build | keep | Script whole | Identical block in Go, Rust, Swift |
| 35.j | Skip `tests/fixtures/`, `testdata/` | `:2272` | All | Build | - | Hist v0.56.0 | Build | keep | Script | - |
| 35.k | Go test-name lint: `_at<N>`, `_ac<N>`, `t.Run("AT..`, `_ok "AC..` | `:1091-1139,249-260` | Go | Build | - | None found (bootstrap) | Build | keep | Script | Rust and Swift have no such lint |

The rule 35.b should state, from the script (`R/go-u/build.sh:2266-2324`), outside a child:

- `CHANGELOG.md` and every `govna/ac<N>-<slug>.md`: any identifier (not only "active" ACs).
- `govna/ac-template.md`: AC and AT; IE is flagged there, unlike Govna's wording.
- `plan.md`: IE anywhere; AC and AT are flagged.
- Other governed Markdown (`AGENTS.md`, `README.md`, `arch.md`, `history.md`, everything under `govna/`):
  none. DOC drops `arch.md` and `history.md`.
- Any other Markdown file, and code: no scan. Release messages: AC references required by V114.
- Placeholders such as `AC<N>` and lower-case `ac12` paths pass; so does an identifier glued to a letter,
  digit, or underscore (`MAC12`).

### Function 37: internal identity

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 37.a | Choose a key strategy early; record it in arch.md | dev-guidelines:10 | Code | Agent | Late key migration | Bootstrap; none found | Named doc | keep | dev-guidelines (V143) | Agent only |
| 37.b | Surrogate keys for internal identity | :11 | Code | Agent | Coupling to vendors | None found | Named doc | keep | Same | - |
| 37.c | External IDs as indexed attributes | :12 | Code | Agent | Same | None found | Named doc | keep | Same | - |
| 37.d | Explicit mapping layer between ID systems | :13 | Code | Agent | Same | None found | Named doc | keep | Same | - |
| 37.e | Never assume external IDs interchangeable | :14 | Code | Agent | Wrong joins | None found | Named doc | keep | Same | Hist v0.68.0 retired the per-profile data guidance |

### Function 38: schema and data migrations

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 38.a | Version, document, and test each schema change | dev-guidelines:18 | Code | Agent | Unversioned data | None found | V29 + doc | keep | dev-guidelines; V29 forces an AC | - |
| 38.b | Verify old data against the new schema | :19 | Code | Agent | Data loss | None found | Named doc | keep | Same | - |
| 38.c | Write migration logic for old data | :20 | Code | Agent | Same | None found | Named doc | keep | Same | - |
| 38.d | Fail explicitly without migration logic | :21 | Code | Agent | Silent corruption | None found | Named doc | keep | Same | - |
| 38.e | Audit foreign keys when identity changes | :22 | Code | Agent | Broken refs | None found | Named doc | keep | Same | - |

### Function 39: external integrations

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 39.a | Validate external data at the boundary | dev-guidelines:26 | Code | Agent | None | None found | Named doc | cut | 41.a carries it (`:42` names external APIs) | Duplicate |
| 39.b | Treat upstream shape as untrusted | :27 | Code | Agent | Crashes on bad input | None found | Named doc | keep | dev-guidelines | - |
| 39.c | Document reconciliation precedence | :28 | Code | Agent | Inconsistent merges | None found | Named doc | keep | Same | - |
| 39.d | Cache with TTL or versioning | :29 | Code | Agent | Stale data | None found | Named doc | keep | Same | - |
| 39.e | Never serve stale data as fresh | :30 | Code | Agent | Same | None found | Named doc | keep | Same | V29-30 also force an AC |

### Function 41: boundary validation and errors

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 41.a | Validate at system boundaries | dev-guidelines:42 | Code | Agent | Bad input passes | None found | Named doc | keep | dev-guidelines | - |
| 41.b | Trust internal code | :43 | Code | Agent | Defensive clutter | None found | Named doc | keep | Same | - |
| 41.c | Explicit error, never wrong output | :44 | Code | Agent | Silent wrong output | None found | Named doc | keep | Same | - |
| 41.d | Error states the condition, names path or option, gives recovery | :45-47 | Code | Agent | Unusable errors | None found | Named doc | keep | Same | Scripts follow it |
| 41.e | Wrap user errors with context and recovery | go-u/AGENTS.md:569 | Code | Agent | None | None found | Missing | cut | 41.d carries it | Duplicate |
| 41.f | Static analysis and lint errors fail the build | dev-guidelines:48 | Code | Build | None | None found | Build | cut | staticcheck `go-u/build.sh:511-515`, clippy `-D warnings` `rust-u:714`, Swift `-warnings-as-errors` `swift-u:692` | Upkeep line 7 |
| 41.g | Validate target declarations before compile or install | :49 | Code | Build | Swift: nothing validated | None found | Build | cut | Script design; Swift gap reported (D4) | Go `:344-367`, Rust `:576-610` |
| 41.h | Rust: contextual errors, keep sources | rust dev-guidelines:147 | Rust | Agent | Lost causes | None found | Named doc | keep | Rust section | - |

### Function 43: dependencies and toolchain

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 43.a | Pin dependencies to explicit versions | go-u/AGENTS.md:545 | Code | Agent | Drift | None found | Missing | move | dev-guidelines `## Dependency And Import Hygiene` | Rust line :152 is the Cargo form |
| 43.b | Record each reason to stay on an older version | :546 | Code | Agent | Pins never revisited | None found | Missing | move | Same, naming where: the AC and `history.md` Decisions | No destination stated today |
| 43.c | Prefer the standard library | dev-guidelines:59; rust :150 | Code | Agent | Bloat | None found | Named doc | keep | Generic line; cut Rust :150 | Duplicate |
| 43.d | Justify each dependency; convenience is not enough | :60-61; rust :151 | Code | Agent | Bloat | None found | V29 + doc | keep | Generic line naming the AC; cut Rust :151 | V29 forces an AC |
| 43.e | Keep import paths consistent after renames | :62 | Code | Agent | Broken templates | None found | Named doc | keep | dev-guidelines | - |
| 43.f | Go: scan `.go` and `.go.tmpl` after a module rename | dev-guidelines:121 | Go | Agent | Stale template imports | None found | Named doc | keep | Go section | Compiler misses `.go.tmpl` |
| 43.g | Go: staticcheck at the governed pin, pinned path | :118 | Go | Build | - | Hist v0.101.0 | Build | reword | "Run staticcheck only through `./build.sh`" | Pin is `go-u/build.sh:21`; adopters cannot edit it |
| 43.h | Go: bump `go` directive and staticcheck pin together | :119 | Go | Govna; agent | Build fails on new Go | None found | Missing | reword | Adopter: "Raise the `go` directive only to a version Govna's pinned staticcheck supports"; pin bump moves to Govna | Hint at `:514` |
| 43.i | Go: build with go.mod's toolchain | :120 | Go | Build | None | None found | Build | cut | `_pin_go_toolchain` `:697-715` | Script guarantee |
| 43.j | Rust: pin direct deps in Cargo.toml; track Cargo.lock in apps | rust :152-153 | Rust | Agent | Unreproducible builds | None found | Named doc | keep | Rust section | `.gitignore` does not ignore it |
| 43.k | Swift: require Swift 6.0 | swift :116 | Swift | Build | None | None found | Build | cut | `swift-u/build.sh:151-163` | Script guarantee |
| 43.l | Swift: keep `.swiftpm/` tracked | swift :118 | Swift | Agent | Lost config | None found | Named doc | keep | Swift section | - |

### Function 44: code conventions

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 44.a | Follow existing repo patterns unless approved otherwise | go-u/AGENTS.md:587; doc :526 | All | Agent | Style drift | None found | Missing | move | dev-guidelines; DOC guide | - |
| 44.b | Comment public functions | :588 | Code | Agent | - | None found | Missing | cut | Stack lines 44.d, rust :146, swift :121 | Conflicts with Go's narrower "shared packages" |
| 44.c | No product or vendor names in identifiers, unless naming a real artifact | :589-590; doc :527-528 | All | Agent | Vendor lock in names | None found | Missing | move | dev-guidelines; DOC guide | - |
| 44.d | Go: single-line godoc on exported functions in shared packages | dev-guidelines:115 | Go | Agent | - | None found | Named doc | keep | Go section | staticcheck's comment checks are off by default |
| 44.e | Rust: rustfmt, Clippy failures | rust :143-144 | Rust | Build | None | None found | Build | cut | `rust-u/build.sh:708,714` | - |
| 44.f | Rust: rustdoc on public items; `unsafe` small and documented | rust :146,148-149 | Rust | Agent | Unsafe code unexplained | None found | Named doc | keep | Rust section | - |
| 44.g | Rust/Swift: run all validation through `./build.sh` | rust :115; swift :115 | Rust, Swift | Agent | - | None found | V65-67 | cut | V65-67 | Duplicate |
| 44.h | Rust script-behavior lines (targets, installs, tokens) | rust :120-122,125-141 | Rust | Build | - | None found | Build | move | Batch 4 decides; out of code conventions | They describe the script |
| 44.i | Swift: formatter and warnings fail | swift :119-120 | Swift | Build | None | None found | Build | cut | `swift-u/build.sh:263,692` | - |
| 44.j | Swift: doc comments; no Xcode-only assumptions | swift :121-122 | Swift | Agent | - | None found | Named doc | keep | Swift section | - |
| 44.k | Swift: executables are explicit products (stated twice) | swift :117,124 | Swift | Agent; build | Command not installed | None found | Named doc | reword | Keep one line | Build installs products only (`swift-u/build.sh:373-418`) |
| 44.l | Scoped-build argument form | rust :120; swift :125-126 | Rust, Swift | Agent | - | None found | Build usage | move | `build-release.md` `## Canonical Build Commands` | Same text at build-release:29 |

### Function 45: CLI interface

The Go build checks, for each `cmd/<id>`, after compile (`R/go-u/build.sh:740-846`): `-h`, `-?`, `--help`
exit 0 with empty stderr and equal output; no escape byte without a terminal; line 1 `<id> v<ver>`; line 2 non-empty,
no final period; line 3 the go.mod module path or a subpath, no scheme or space; line 4 blank; line 5
`Usage`; later headings in order, at most one custom, `Options` present, no `Overview` or `Notes`, no
unindented text; `cmd/<id>/README.md` `### Usage` text fence byte-equal to the help. Rust and Swift check
none of this.

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 45.a | Section scope: every utility's help and version | dev-guidelines:66 | Code U | Agent | - | AC38 `ee64fe1` | Named doc | move | Render the CLI section in every CODE profile | Go probes without the rules (no-u) |
| 45.b | `-h -? --help`; `-v --version` | :67-68 | Code U | Agent; Go build | Bad flags | AC38 | Named doc | keep | CLI section | Go probes `--version` only, not `-v` |
| 45.c | `help`, `version` commands in multi-command tools | :69 | Code U | Agent | - | AC38 | Named doc | keep | Same | Unchecked everywhere |
| 45.d | Help on stdout, exit 0 | :70-71 | Code U | Agent; Go build | - | AC38 | Named doc | keep | Same | Go `:753-761` |
| 45.e | `--version` prints `<name> v<version>` | :72 | Code U | Agent; Go, Rust build | - | AC44 `c70aef7` | Named doc | keep | Same | Swift: `swift-repo` has no `--version` |
| 45.f | One shared renderer, same header per command | :73-74 | Code U | Agent | Drift between commands | AC38 | Named doc | keep | Same | Unchecked |
| 45.g | Header lines 1-4 and colors | :75-78,105 | Code U | Agent; Go build | - | AC38, AC39 | Named doc | keep | Same | Go checks text only |
| 45.h | Section order and presence | :79-83 | Code U | Agent; Go build | - | AC38 | Named doc | keep | Same | Go `:799-835` |
| 45.i | Heading form, 2-space indent, blank between sections, no stray lines | :84-87 | Code U | Agent; Go build | - | AC38 | Named doc | keep | Same | Go partial |
| 45.j | Usage, Commands, Options row rules, alignment, closing rows | :88-96 | Code U | Agent | Inconsistent help | AC38 | Named doc | keep | Same | Unchecked |
| 45.k | README `### Usage` block byte-equal to plain help | :97 | Code U | Agent; Go build | Stale README | AC39 `01e65a5` | Named doc | reword | Name `cmd/<name>/README.md`, the file the build checks | Root README unchecked (D5) |
| 45.l | One escape per span; none off a terminal | :98-99 | Code U | Agent; Go build | Garbage in pipes | AC38 | Named doc | keep | Same | Go `:766-769` |
| 45.m | New flags in the shared renderer, not framework defaults | :100-101 | Code U | Agent | - | AC38 | Named doc | keep | Same | - |
| 45.n | Describe each command's reads and writes; say if it changes files | :102-103 | Code U | Agent | - | AC38 | Named doc | keep | Same | - |
| 45.o | Every new flag gets short and long forms | go-u/AGENTS.md:585 | Code | Agent | - | Bootstrap | V64 | keep | V64 | - |
| 45.p | Migrate old flags when their code is next touched | :586 | Code | Agent | Mixed flag styles | Bootstrap | Missing | move | CLI section | - |

Profiles: Go, Rust, Swift with utilities render the section; without utilities it is absent
(`R/go/govna/development-guidelines.md`, `R3/rust`, `R3/swift`). Parents and stacks do not change its text.

### Function 47: utility versions

| ID | Requirement | Source | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 47.a | Repo version is the version input for release metadata | R/go-u/govna/build-release.md:43 | Code U | - | None | None found | Partly V100 | cut | - | Vague; scripts define it |
| 47.b | One normalized record per utility | :44 | Code U | Build | - | Bootstrap `c869012` | Partly V100 | reword | Replace with the stack forms 47.h, 47.i | Abstract; Swift has no form |
| 47.c | Strict SemVer regex | :45 | Code U | Build | None | Bootstrap | Build | cut | Go `:359-362`, Rust `:562` | Message gives the form |
| 47.d | `--version` exit 0, exact stdout, no stderr | :46-48 | Code U | Build (Go, Rust) | None in Go, Rust | AC44 | Build | cut | Kept once in CLI section (45.e) | Go `:665-695`, Rust `:624-648` |
| 47.e | Validate declarations before compile; outputs before install and metadata writes | :49-51 | Code U | Build | - | Bootstrap | Build | cut | Script design; Go breaks the last (known defect) | Go prep writes, release compiles after commit (`:1169-1175`) |
| 47.f | Reject bad records with a named, recoverable error | :52 | Code U | Build | - | Bootstrap | Build | cut | Script design | - |
| 47.g | Preserve independent declarations during prep | :53 | Code U | Build | - | Bootstrap | Build | reword | "Prep sets the primary or sole Go utility to the release version; others keep theirs" | Go `:1673-1688`; Rust never bumps |
| 47.h | Go: one non-empty `const programVersion` in each `cmd/<name>/main.go` | dev-guidelines:116 | Go (all, also no-u) | Agent; build | Build fails | Bootstrap | Named doc | keep | Go section | `:344-367` |
| 47.i | Rust: literal `[[bin]]` name and path; one `PROGRAM_VERSION: &str` in its path | rust :116-118 | Rust (all) | Agent; build | Build fails | Bootstrap | Named doc | keep | Rust section | `rust-u/build.sh:546-610`; library-only fails (`:518-521`, known) |
| 47.j | Go: validate `programVersion` through the build | :117 | Go | Build | None | Bootstrap | Build | cut | Script | - |
| 47.k | Rust: validate compiled utility before metadata | rust :119 | Rust | Build | None | Bootstrap | Build | cut | Script | - |
| 47.l | Swift utility versions | R/swift-u/govna/build-release.md:41-53 | Swift U | None | Unmet already | - | Named doc | cut | Drop for Swift until Govna adds a form and a probe (Q4) | No form, no probe (D4) |
| 47.m | Prep step: satisfy the version-target contract | build-release:74 | Code | Agent | - | None found | V100 | reword | Name the stack forms in one line | Vague today |
| 47.n | DOC: utility versions do not apply | R/doc/govna/release.md:23-26 | Doc | - | None | None found | - | cut | - | Inventory finding 16 |
| 47.o | When to bump a secondary utility's version | absent | Code U | Director | Versions never move | None | Missing | reword | Q3 | Rust `PROGRAM_VERSION` is never bumped by prep |

### Function 48: DOC editorial integrity

| ID | Requirement | Source (R/doc/govna/editing-guidelines.md unless named) | Prof. | Owner | Failure if lost | Reason | gavel | Call | Destination, trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 48.a | Verify a referenced file, section, heading exists before publishing | :9 | Doc | Agent | Broken published links | Bootstrap; none found | Missing | keep | DOC guide, named by a DOC `gavel` line | No DOC script checks links |
| 48.b | Grep for references on rename or move; fix all in one pass | :10-11 | Doc | Agent | Same | None found | Missing | keep | Same | - |
| 48.c | Check inbound links before deleting a heading | :12 | Doc | Agent | Same | None found | Missing | keep | Same | - |
| 48.d | Internal links repo-relative; external full URL | :16-17 | Doc | Agent | Broken site links | None found | V63 partly | keep | Same | `bits` is a published site |
| 48.e | Verify links are not stale before publishing | :18 | Doc | Agent | Dead links | None found | Missing | keep | Same | `bits/check.sh` is repo-owned |
| 48.f | Broken links and missing cross-references are findings | :19; R/doc/AGENTS.md:488 | Doc | Agent, reviewer | Review misses them | None found | Missing | move | `gavel` DOC review line: ask the reviewer to check links | V125 asks only scope, side effects, promises |
| 48.g | Consistent heading levels, none skipped | :23-24 | Doc | Agent | - | None found | Missing | keep | DOC guide | - |
| 48.h | One topic per file; split unrelated files | :25-26 | Doc | Agent | - | None found | Missing | keep | Same | - |
| 48.i | Flat `##` sections with bullets; avoid deep nesting | :27-28 | Doc | Agent | - | None found | Missing | keep | Same | - |
| 48.j | Plain text over tables; code formatting for paths, commands, values | :32-33 | Doc | Agent | - | None found | Missing | reword | Say "inline code", not "code fences" | Fences for a path is wrong |
| 48.k | No hard wraps at arbitrary widths | :34 | Doc | Agent | Contradicts `plan.md` 110 | None found | Missing | reword | Except `plan.md`, which wraps at 110 | Build enforces 110 (`R/doc/build.sh` plan check) |
| 48.l | One term, one definition, reference it | :35-37 | Doc | Agent | Drifting terms | None found | Missing | keep | DOC guide | - |
| 48.m | Lead with the outcome; explain Govna labels at first use | :38-39 | Doc | Agent | - | None found | V8, V10 | cut | V8, V10 | Duplicate |
| 48.n | Local practices under `## Project Practices`; "update via canon syncs" | :5,48 | Doc | Agent | - | None found | V92 analog | reword | Drop the sync clause | No sync under `gavel` |
| 48.o | Editorial decision shape: one, two, or best two options plus a recommendation | R/doc/AGENTS.md:502 | Doc | Agent | - | None found | V43, V133 | cut | V43, V133 | Numbered question with recommendation covers it |
| 48.p | Closure maps pages, cross-references, index entries | R/doc/govna/editing-cycle.md:37 | Doc | Agent | - | None found | Partly V125 | keep | Batch 2 (25) decides | Handoff |
| 48.q | DOC kind and page-type advice | Govna `README.md:330-356` | Doc | Human | None | - | - | keep | Govna README only; not consumer canon | "Govna does not ... copy it into a repository" |

DOC differences I found in my other functions:

- 24: narrower doc-update lines; no tests line (`R/doc/AGENTS.md:461-464`).
- 31-32: same idea rules; DOC states its own line-limit exception (`R/doc/govna/editing-cycle.md:54`); no
  `## Product Direction` rule; `## Content Direction` sits in `plan.md`; the check runs only at prep.
- 33: no `arch.md`; different README; direction in `plan.md`.
- 35: governed list drops `arch.md` and `history.md` (`R/doc/build.sh:337`); rules sit under
  `## Base Rules`, no `### AC Mechanics` heading; scan only at prep.
- 37-47: none apply; DOC still carries 44.a and 44.c (`R/doc/AGENTS.md:526-528`) and a utility note (47.n).
- 40: DOC adds the overlay line (40.g, cut).
- 42: no tests; DOC calls "manual review of rendered content" Automated (`R/doc/govna/release.md:32`).
- `gavel` V65-67 tell a DOC agent to run `./build.sh --markdown`, which the DOC script refuses.

## 3. Machine-readable dependencies

| Item | Writer | Reader | Accepted form | Failure behavior | In `gavel` |
|---|---|---|---|---|---|
| Child pointer | `govna render -c`, `apply --child` | Every `build.sh` `_bare_id_is_child` (`go-u:2249-2251`, `rust-u:1859`, `swift-u:1351`, `doc:312`) | Any `AGENTS.md` line starting `This repository is a Govna child repository.` | Reworded: child silently gets every allowance. Quoted at a line start in a normal repo: it loses all allowances | Keep the sentence verbatim unless Govna changes the script (batch 6) |
| Governed Markdown list | Render (`canon.GovernedRootMarkdown`) | Scan (`go-u:2273-2276`; `doc:337`); `govna audit` copy | CODE: root `AGENTS.md README.md arch.md plan.md history.md CHANGELOG.md`, any `govna/**`. DOC: no `arch.md`, `history.md` | Other files unscanned | State in the 35.b rule |
| AC file exemption | Agent | Scan `:2267,2279`; prep `:2634-2640` | `^govna/ac[0-9]+-[^/]+\.md$` | Other names scanned; prep ignores them | V28 form; keep |
| Template exemption | Agent; render | Scan `:2308,2320` | Exactly `govna/ac-template.md`; AC and AT only | Moving it fails the build on `AT1` | Keep path (next-steps:89-90) |
| `Historical:` strip | Agent | Scan `:2285-2299`; Go lint `:1110-1118` | One-line `<!-- Historical: ... -->`; code `# // /*` tails | Otherwise flagged | Cut the rule; script stays |
| Identifier pattern | - | Scan `:2313-2321` | `(AC|AT|IE)[0-9]+`, no `[A-Za-z0-9_]` neighbor; upper case | Non-ASCII letter before counts as bare | Record in 35.b |
| Scan message | Script | Agent | `<path>:<line>: bare identifier <ID>; ... the AGENTS.md bare-identifier rules allow`; exit 1 | Points to rules | `gavel` must hold them (35.b) |
| Go test-name lint | - | `go-u:1096-1139` | `_at<N>`, `_ac<N>`; `t.Run("AT|AC<N>`; `_ok|_fail "AT|AC<N>`; in `*_test.go`, `tests/run.sh` | "test naming violations found", exit 1 | Script only |
| plan.md layout | Starter; agent | `_plan_scan` `go-u:2362-2510`; `govna apply` conform (batch 6) | `## Ideas To Explore`; `### Deferred` before `### Open`; `^Highest IE number used: [0-9]+$` in Ideas above both; items `^- IE[0-9]+: `; one blank line between adjacent items | `plan.md:<line>: <problem>; <recovery>`, exit 1 | Starter plus build |
| plan.md width | Agent | `:2416-2428` | At most 110 characters (UTF-8 aware, tab = 1), except fenced, one-word, or `→ govna/ac[0-9]+-[^ ]+\.md` remainder; no line ends with `→` | Finding | Build |
| Number history | Git | `:2365,2501-2506` | `git show HEAD:./plan.md`; line never drops; new item above HEAD's line | Skipped when HEAD has no plan.md or no line | Build |
| CODE direction | Agent | `:2462-2463`; `apply` move | No `## Product Direction` in plan.md; arch.md before `## Conventions` | Finding | arch starter |
| AC pointer | Agent | Prep `_prep_find_ie_lines` `:2669-2691` (batch 5) | `→[ \t]+govna/ac<N>-` on any line of an item; item = `^- IE[0-9]+: ` plus indented lines | Other forms (`->`, no space) never swept | Header line; ASCII exception (Q1) |
| plan.md header link | Starter | Humans, agent | `govna/development-cycle.md` `## Notes` | Dead if the file goes | Reword (32.m) |
| Go version decl. | Agent | `go-u:617-634,344-367`; prep `:1657` | `const programVersion = "X.Y.Z"` (optional `string`, or in a `const (` group), once per `cmd/<name>/main.go` | Exit 1 with fix text | Go section |
| Rust version decl. | Agent | `rust-u:546-610` | `[[bin]]` literal name and path; `tests/<name>_cli.rs`; one `[pub] const PROGRAM_VERSION: &str = "X.Y.Z";` in that path; none elsewhere | Exit 1 | Rust section |
| `--version` output | Utility | Go `:665-695`, Rust `:624-648` | Exactly `<id> v<X.Y.Z>\n` on stdout, exit 0, empty stderr | Build fails before install | CLI section |
| Go help layout | Utility | `:740-846` | See function 45 | Build fails before install | CLI section |
| README usage block | Agent; Go prep | Help probe `:836-843`; prep rewrite `:1690-1705` | `cmd/<id>/README.md`: first `### Usage`, then a fence opened by exactly three backticks plus `text` | Mismatch fails the build; prep rewrites line 1 `<id> v<old>` | CLI section (45.k) |
| Primary utility | Go layout | Prep `:1662-1688` | `cmd/<module basename>/main.go`, else the sole utility | Others skipped with a warning | 47.g |
| staticcheck pin | Govna | `go-u/build.sh:21` | `honnef.co/go/tools/cmd/staticcheck@v0.8.2` | Install hint | Govna-owned (43.g) |
| CLI heading in code | Guide | `parle/internal/usage/usage.go:1-2` comment | `govna/development-guidelines.md ## CLI Usage Formatting` | Stale comment if renamed | Keep heading name |

## 4. Handoffs

Checked:

| Row | Result |
|---|---|
| 22-24, 38, 40, 42, 43 | Partly. V55 allows tests and doc updates outside the AC, not lockfiles or generated copies. The Go build runs `go mod tidy` (`go-u/build.sh:417-418`); Rust prep refreshes `Cargo.lock`. A build can change files that V56 says need a stop. To batch 2 (22). |
| 24, 30-34, 48 | Partly. Facts: V62. Ideas: V82, V115. Decisions: V47, V113. Editorial corrections: no `gavel` owner (48). |
| 16, 18, 31, 32, 35, 54-56 | Grammar supplied (section 3). The scan treats `MAC12` as not bare; prep reads it as AC12 (`:2627`, known). The check skips fences; the sweep does not (`:2673-2690`, known). Confirmed both by reading. |
| 35, 36, 59, 63 | Child recognition is a line-start grep of any `AGENTS.md` line (D7). Orphan has no pointer, so normal allowances apply. Promotion to peer restores allowances. |
| 37-44, 50, 51 | Done in functions 37-44: build-checked rows are cut or marked "Build"; agent-only rows are kept. |
| 43, 45-47, 50, 51, 55, 57 | Done for 45, 47 (Go discovery `cmd/*/main.go` to declaration, compile, help, version, README, install). Install and prep order go to batch 4. |
| 32, 33, 61, 62 | `govna apply` seeds the line from the file alone (Hist v0.100.0 risk) and moves CODE direction into arch.md. Without sync, `gavel` loses both; the starter and the build carry the layout. |

Passed on:

- Batch 1: V11 "plain ASCII" against the `→` pointer (Q1). V10 already covers J39 (48.m). The "copy
  `build.sh` whole, never edit" rule belongs in `gavel` canon, not one repo's Project Rules (40.d).
- Batch 2: L55 `[Manual]` duplicates the AC labels (42.d); unscoped-stub rules (32.l); DOC "Automated"
  includes manual review (`R/doc/govna/release.md:32`); DOC closure mapping (48.p); build side effects on
  lockfiles (row above); the Rust and Go diagnostic carve-outs (rust :123-124, 43.g); DOC has no
  `--markdown`, so plan and identifier failures appear only at prep.
- Batch 4: D1 (Swift `-B` and Rust/Swift `--dry-run` skip the plan check); Rust rejects `--no-build` even
  with no utility (`rust-u/build.sh:1420-1422`) while Rust Practices :132 limits it to utility repos; the
  Rust script-behavior lines (44.h); Go compiles after commit (`go-u/build.sh:1169-1175`); Go `TemplateVersion`
  target (`:1707-1712`); Rust library-only refusal confirmed at `rust-u/build.sh:518-521`.
- Batch 5: the prep pointer regex accepts `→` plus any spaces anywhere in an item, while the width exception
  accepts only `→ ` plus the path; child release messages with AC refs fail only by AC-file selection.
- Batch 6: the child pointer prefix; the binary's Go copy of the scan and of `plan.md` conform must match;
  if `gavel` always ships the CLI section, the first-utility audit trigger (46) loses its purpose. Go and Rust
  no-u profiles already carry the version declaration rules; Go no-u repos get help probes without help rules.

## 5. Script and canon defects

| ID | Defect | Where | Severity | Confirmed |
|---|---|---|---|---|
| D1 | Swift prep with `-B` runs the identifier scan but never the `plan.md` check, then sweeps `plan.md`; Swift and Rust `--dry-run` also skip it. Go and DOC run it first. | `R/swift-u/build.sh:985,1020-1025`; `R/rust-u/build.sh:1402-1442`; contrast `go-u/build.sh:1461`, `doc/build.sh:262` | Low | Read code |
| D2 | Go `--version` stderr message tells the user to print `<id> <ver>`, without the `v` | `R/go-u/build.sh:689-690` | Low | Read code |
| D3 | Govna's identifier rule says template examples of all kinds and only "active" AC files; the script flags IE in the template and exempts every `govna/ac<N>-*.md` | `R/go-u/AGENTS.md:575` vs `build.sh:2279,2320` | Low (rule text) | Read code |
| D4 | Swift utility-version contract is rendered but Swift defines no declaration and no probe; live `swift-repo` has no `--version` and no `-?` | `R/swift-u/govna/build-release.md:41-53`; `swift-repo/Sources/SwiftRepoCore/Command.swift:43` | Medium (extends known) | Read code |
| D5 | README equality is checked only in `cmd/<id>/README.md`; the rule says "a utility README" | `R/go-u/build.sh:836` vs dev-guidelines:97 | Low | Read code |
| D6 | Go lint drops comment-only lines, so comments are never checked; the rule names comments | `R/go-u/build.sh:1110-1114` vs `AGENTS.md:574` | Low (gap) | Read code |
| D7 | Child detection matches the pointer sentence at the start of any line of `AGENTS.md` | `R/go-u/build.sh:2250` | Low; no instance found | Read code |
| D8 | Notes say "about 110" and cite the history exception; the script is a hard 110 with a narrower exception | `R/go-u/govna/development-cycle.md:53-54` vs `build.sh:2419-2425` | Low (doc) | Read code |
| D9 | arch starter says `build.sh` uses "no external tools" | `R/go-u/arch.md:27` | Low (known) | Read |
| D10 | `gavel` V11 "plain ASCII" breaks the `→` pointer that prep parses | V11; `go-u/build.sh:2681` | Medium (`gavel`, new) | Read code |

Known defects confirmed: `AC[0-9]+` without a boundary (`go-u/build.sh:2627`); pointer sweep ignores fences
and drops every line with the same text (`:2673-2690,2708`); Go prep bumps the primary utility and compiles after
commit (`:1673-1688,1169-1175`); Rust library-only refusal (`rust-u/build.sh:518-521`).

## 6. Questions for the Director

1. Keep the `→ govna/ac<N>-<slug>.md` pointer (prep sweeps it), or drop pointers and rely on V115?
   Recommendation: keep it, write its form in the `plan.md` header, and exempt it from V11.
2. Where do the four agent-only `plan.md` rules live? Recommendation: the `plan.md` header, three to four
   lines; then `development-cycle.md` `## Notes` can go once batch 2 places the stub rules.
3. When does a secondary utility's version change? Go prep moves only the primary; Rust prep moves none.
   Recommendation: "Raise a utility's version in the change that alters its behavior", in the CLI section.
4. Swift utility versions: define a form with no check, or drop the contract for Swift? Recommendation:
   drop it from `gavel` for Swift and report the gap to Govna.
5. Does `gavel` ship a DOC path now? `bits` is live. Recommendation: yes; a DOC contract variant that names
   `govna/editing-guidelines.md` "for content conventions" and drops the `--markdown` lines.
6. Ship the CLI section in every CODE profile? Recommendation: yes; its first line already scopes it.

## 7. Evidence limits

- I ran no build, prep, or utility; script facts come from reading the renders.
- No local Rust consumer exists, so Rust rows rest on the renders only.
- I did not read the binary's Go code for the scan copy or `plan.md` conform; batch 6 owns it.
- Reasons: most rules in functions 24, 37-44, and 48 date from the bootstrap commit `c869012`; the history
  starts later. For those I found no reason beyond the commit.
- Counts in section 1 are my tally of the rows above; a few rows group two or three source lines.
