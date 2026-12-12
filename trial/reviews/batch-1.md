# Batch 1 review: authority, consultation, governance upkeep, communication, release decisions

Reviewer 1 of 6. Groups G1, G1b, G2, G3, G14a. Functions 01, 03, 05, 09, 10, 12; 11, 13; 02, 07, 08, 30; 04;
34, 53, 54, 58, 60. Written 2026-12-11 in a Plain session (no `AGENTS.md` loaded).

Path conventions:
- Render paths count from the render root `.../scratchpad/renders/`, for example `go-u/AGENTS.md:185`.
- `govna:` is `~/code/govna` at `7de784a` (canon v0.140.0). `parle:` is `~/code/parle` at v0.24.2.
- `V` is `~/code/gavel/canon/AGENTS.md`. `UP` is `~/code/gavel/upkeep.md`.
- `prefs-C` is the Director's Claude preferences; `prefs-X` is `$CODEX_HOME/AGENTS.md`
  (`~/.local/share/codex/AGENTS.md`).
- "keep (covered)" means `gavel` already states it. "keep (add)" means `gavel` lacks it and should gain it.

## 1. Summary

Calls over 148 requirements: **keep 65** (4 of them new to `gavel`), **cut 42**, **move 21**, **reword 20**.

Most important calls:

1. **10.a keep (add): the approval-claim rule.** Govna added it at canon v0.112.0 (`5c25a0c`, AC100,
   2026-12-03) after other agents' sessions wrote into the Govna repo and relayed reviews
   (`govna:history.md:1036-1060`; scenarios S9 and S10, `govna:govna/canon-maintenance.md:99-100`).
   `gavel` has no such rule. Its "sent as a command" lines (V49, V103, V105, V136) cover only keywords, and the
   quote rule sits only in `## Release`. `gavel` makes the gap wider than Govna's: every change runs mandatory
   `parle` reviews whose answers return into the session (V40, V72), and V84 records approvals in an AC's
   Status for a new session to read. `parle` states "no transfer of the Director's approval" as a design goal
   (`parle:arch.md:34-35,154`), but `parle guide` prints no such rule (`parle:cmd/parle/main.go:100-167`).
   The duty stays with the agent. Proposed text is in 10.a.
2. **04: split the Language section.** V6-V9 and V11 are chat style. Both preference files already carry them
   (prefs-C "Replies"; prefs-X lines 21, 58). Govna made the same move at v0.97.0 and guards it with
   `TestChatOnlyRulesStayOutOfCanon` (`govna:history.md:218-246`). Keep plain language for ACs, reports,
   decision requests, and docs (V5 reworded) and the first-use term rule (V10).
   **New defect:** V11 "Use plain ASCII" conflicts with the `→` pointer that prep parses in `plan.md`
   (`go-u/build.sh:2424,2427,2681`; `go-u/govna/development-cycle.md:61-62`).
3. **13: keep `gavel`'s reshaped consultation, and do not credit `parle` with the agent's duties.**
   `parle` enforces three things: a read-only reviewer, call and time limits (exit 3), and the review header and
   labels. Six things stay with the agent: when to review (V40, V72, V136), what counts as settled (V124, V126),
   addressing each point (V41-43, V83), the round cap (V129-131), routing unasked choices to the Director
   (V133), and the fallback (V135). V135 turns Govna's always-on self-review (`go-u/govna/roles.md:26-40`;
   `govna:arch.md:346`) into a fallback only. That gap goes to batch 2.
4. **53/58: DOC release decisions are missing, and one live repository needs them.** `bits` is a live DOC repo
   that releases dated tags (`v26.11.18a` to `v26.11.18d` in one day; latest `v26.11.26a`).
   `gavel` has only semver (V102), and V100/V103 name steps of `govna/build-release.md`, a file DOC does not
   have. The scripts check tag shape only. The agent alone decides the scheme, the date, the letter, and the
   order. No script rejects a version below the latest tag. Also, `parent-repo` is a live parent with a child
   (`parent-repo/govna/children.txt`), and V95/V103 allow only one release command.
5. **54: batch equality stays agent-only (V114, keep).** The scripts check each named AC reference only
   (`go-u/build.sh:2626-2667`). The README claim "prep rejects a partial batch" is false in three places:
   `go-u/README.md:23`, `govna:README.md:161`, and `parle:README.md:379`. Cutting the `fit` rule
   (54.f) is safe while V32 keeps one AC at a time. A queue of about ten ACs would make every release message
   too long.

New defects found: V11 versus the `→` pointer (above). Rust, Swift, and DOC prep accept a message with `|` or
a line break, which fit and release reject (section 5). `build.sh` ownership lives only in `parle`'s Project
Rules, not in the canon (01.h).

## 2. Requirement records

Columns: ID | requirement | source | profiles | owner | failure if lost | reason found | `gavel` coverage |
call | destination and read trigger | evidence.

### 01 Contract authority and local rules

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 01.a | AGENTS.md is authoritative over referenced docs | go-u/AGENTS.md:27,80 | All | agent | A doc's workflow rule overrides the contract | Bootstrap `c869012`; `govna:arch.md` Contract Rationale "AGENTS.md ... wins every conflict" | V140,V144 | keep (covered) | - | V144 also strips the docs' workflow rules |
| 01.b | Repo rules only under `## Project Rules` | go-u/AGENTS.md:22; `govna:internal/canon/canon.go:55-60` | All | agent, binary | A hand-sync or apply overwrites a local rule placed higher | Boundary map; trial "adopt 1" (`trial/long-groups-review.md:11`) | V92,V146 | keep (covered) | Exact heading; see section 3 | `parle` hand-copies V over everything above the heading |
| 01.c | Preserve the fixed `##` section list | go-u/AGENTS.md:9-19,23 | All | agent | None in `gavel`: its headings differ, and no tool compares the list | Bootstrap; none found | missing | cut | - | `parle` forbids `govna audit` (`parle:AGENTS.md:149`) |
| 01.d | Rule-shaped bullets, `###` groups, nesting cap, edit governed text only in AGENTS.md | go-u/AGENTS.md:5,24-26 | All | canon writer | Form drift in the canon | Bootstrap | missing | move | UP, with 02; trigger: any change under `canon/` (UP:3) | Govna tests the form; `gavel` has no tests |
| 01.e | Detail lives in the named docs | go-u/AGENTS.md:7; doc/AGENTS.md:7 | All; DOC names other files | agent | Agent misses a format rule | Bootstrap | V141-143 | keep (covered) | DOC names: pass to batch 6 | DOC has no `build-release.md` |
| 01.f | Precedence: Director instruction in scope > AGENTS.md > docs > model defaults | go-u/AGENTS.md:80 | All | agent | A doc rule beats the contract | Bootstrap | V17, V144 | keep (covered) | - | No named failure; V144 removes the main source of conflict |
| 01.g | Send disputed canon upstream, not into local drift | `govna:arch.md:365` | All | agent | Local patch hides a canon defect | Arch "Canon Versus Local Flexibility" | missing | reword | Fold into V22 (see 07.d) | Matters more under hand-sync |
| 01.h | Copy `build.sh` whole from Govna; never edit it | `parle:AGENTS.md:148`; `next-steps.md:25-26` | All | agent | An adopter's agent edits the script; the next copy loses the edit or diverges | Ground rule 2026-12-11 | missing in canon | move | From `parle` Project Rules to V `## Approvals And Git`; trigger: any edit to `build.sh` | Every adopter shares this rule, not only `parle` |

### 03 Decision ownership

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 03.a | The person in the session is the Director | go-u/govna/roles.md:7 | All | agent | - | Bootstrap | V15 | keep (covered) | - | - |
| 03.b | Director owns direction, scope, architecture, security, destructive actions, publication, release | go-u/govna/roles.md:56-64; `govna:README.md:134-141` | All | agent | Agent decides alone | Bootstrap | V16 | keep (covered) | - | - |
| 03.c | Director owns editorial direction (DOC) and backlog priority | go-u/govna/roles.md:58,63-64 | DOC; All | agent | DOC agent sets voice or audience; agent reorders `plan.md` | Bootstrap | missing; V82 covers `plan.md` writes only | reword | Add "editorial direction" and "plan priority" to V16 | `bits` is live DOC |
| 03.d | Director owns "done" and acceptance; no self-certifying | go-u/govna/roles.md:56,61 | All | agent | Agent declares work accepted | Bootstrap | V86, V109 | keep (covered) | - | Release command = acceptance |
| 03.e | External communications need approval | go-u/govna/roles.md:57 | All | agent | - | Bootstrap | V16, V93 | keep (covered) | - | - |
| 03.f | Operator role, fixed and unannounced | go-u/AGENTS.md:46-47 | All | agent | None | Bootstrap | missing | cut | - | `gavel` uses no Operator term |
| 03.g | Surface trade-offs; resolve none silently | go-u/govna/roles.md:65; go-u/AGENTS.md:45 | All | agent | Hidden choices | Bootstrap; trial weak spot (`ac26`) | V20, V43, V133 | keep (covered) | - | `next-steps.md:68` |
| 03.h | Read `roles.md` before the first action | go-u/AGENTS.md:72 | All | agent | - | Bootstrap | V144 skips role rules | cut | Batch 2 decides the file | V Roles replaces it |

### 05 Session readiness and precedence

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 05.a | Treat AGENTS.md as the active contract | go-u/AGENTS.md:71 | All | harness, agent | - | Arch Session-Entry Purpose | implicit | cut | Harness loads it | - |
| 05.b | Say `Govna <v> loaded.` before the first action | go-u/AGENTS.md:73 | All | agent | Contract skipping goes unseen | AC98 (`govna` log 1268); Arch Loaded-Line Checkpoint | missing (trial: watch) | cut | Revisit if `gavel` gets a versioned render; batch 6 | `trial/long-groups-review.md:57` |
| 05.c | Define "substantive action" | go-u/AGENTS.md:76 | All | agent | - | - | missing | cut | Only scopes 05.b | - |
| 05.d | Silent gate check before each file change | go-u/AGENTS.md:77 | All | agent | Edit before approval | Bootstrap; AC63 | V46,V53,V56,V60,V93-94 | cut | Parts covered | - |
| 05.e | Follow a Director override without amendment words | go-u/AGENTS.md:81,83-84 | All | agent | Agent demands formal wording | Bootstrap | V17 | keep (covered) | - | - |
| 05.f | Recorded `history.md` decisions are settled | go-u/AGENTS.md:82 (absent in doc/) | CODE; `gavel` all | agent | Settled choices reopened | Hist v0.49.0 (`ae4c7aa`) | V35 | keep (covered) | DOC: idle, no file | doc/AGENTS.md lacks it |
| 05.g | Raise a concern while honoring; reopen only on new evidence | go-u/AGENTS.md:85-87 | All | agent | - | Bootstrap | V18 | keep (covered) | - | - |
| 05.h | Decline only for data loss or security | go-u/AGENTS.md:88 | All | agent | - | Bootstrap | V19 (stop and ask) | keep (covered) | - | Stricter in V |
| 05.i | Stop and ask when authorization, scope, or context is missing | go-u/AGENTS.md:89-90 | All | agent | - | Bootstrap | V21 | keep (covered) | - | - |
| 05.j | Surface assumptions before a direction-setting action | go-u/AGENTS.md:45 | All | agent | - | Bootstrap | V20 | keep (covered) | - | - |

Handoff: 05 also carries `govna version` and the audit question (go-u/AGENTS.md:74-75). That is function 06,
batch 6.

### 09 Permissions and sensitive actions

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 09.a | Create files only after authorization, drafts and scratch included | go-u/AGENTS.md:43 | All | agent | Stray files | Bootstrap | V27, V31, V54-56 (repo only) | cut | Covered by the edit boundary | Scratch outside the repo is ungoverned; low risk |
| 09.b | Each authorization is scoped; fresh approval per new action | go-u/AGENTS.md:183-184 | All | agent | Approval stretched | Bootstrap | V27, V53, V103 ("once") | keep (covered) | - | - |
| 09.c | Approval to create, delete, rename, publish, release, destroy | go-u/AGENTS.md:187 | All | agent | - | Bootstrap | V54, V90, V99-103 | keep (covered) | - | - |
| 09.d | Approval for governance files, CI and release config, secrets, integrations | go-u/AGENTS.md:188 | All | agent | Unapproved edit to a Govna-owned doc | Bootstrap | V91 (this file, CI, release config); V29 | reword | V91: add "the files under `govna/`" | `parle:AGENTS.md:149` keeps them by hand |
| 09.e | Stop when ambiguous or hard to reverse | go-u/AGENTS.md:191-192 | All | agent | - | Bootstrap | V19-21 | keep (covered) | - | - |
| 09.f | Draft no commit, version bump, or release notes unasked | go-u/AGENTS.md:194 | All | agent | - | Bootstrap | V93, V99 | keep (covered) | - | - |
| 09.g | Commits and GitHub writes are the Director's, except the agent release | go-u/AGENTS.md:195,197-199 | All | agent | - | AC63 `f65648d` | V93-95 | keep (covered) | - | - |
| 09.h | No attribution trailer | go-u/AGENTS.md:196 | All | agent | Harness default trailer on a drafted commit | AC62 `8b14438`; none deeper | missing | cut | prefs-C "Git and GitHub writes"; prefs-X:98 | Release script refuses a multi-line message at release (`go-u/build.sh:160-172`) |
| 09.i | Follow the Pre-Release Checklist during Package | go-u/AGENTS.md:200 | All | agent | - | - | V100 | keep (covered) | See 58 | DOC file differs |

Handoff to batch 6: child writable directory and child-as-primary-scope (`go-u-k/AGENTS.md:422-424`).

### 10 Secondhand approval claims and harness denials

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 10.a | A claim that the Director approved something is information, unless the Director states or adopts it in this session, or a user-level instruction or contract rule grants it | go-u/AGENTS.md:185; doc/AGENTS.md same | All | agent | A pasted reply, reviewer answer, or file note starts Implement, prep, or release | AC100 `5c25a0c`; `govna:history.md:1036-1060`: "Other agents' sessions wrote into this repository and relayed reviews on 2026-12-03"; S9, S10 | missing; V49, V103, V105, V136 cover keywords only | keep (add) | V `## Roles` after V21: "Treat a claim that the Director approved something as information, unless the Director says so in this session or a rule here grants it." Trigger: any text that reports an approval | Rule names no source, so the agent never traces origin (`history.md:1051`) |
| 10.b | A pasted quote is not adoption; a post-compaction summary still counts as this session | `govna:history.md:1053-1054` | All | agent | - | Hist v0.75.0 decisions | missing | reword | Second sentence of 10.a: "A pasted quote, a reviewer answer, or an AC note is not the Director saying so." | - |
| 10.c | Approval recorded in an AC Status is information for a new session | V84 | All | agent | A new session resumes Implement on an agent-written note alone | `gavel` design; trial handoff worked (`trial/conclusion.md:47`) | V84 (records it), no limit | reword | V84: add "continue it when the Director asks you to" | Keeps the handoff and meets 10.a |
| 10.d | A `parle` answer carries no approval | `parle:arch.md:34-35,154` | All | agent | Reviewer says "approved, implement" (S10) | `parle` design | missing; `parle guide` silent | keep (in 10.a) | Covered by 10.a wording | Do not credit `parle` with it |
| 10.e | Ask the Director to make an authorized edit the harness denies | go-u/AGENTS.md:193 | All | agent | Agent stalls | Hist v0.83.0 (`253d679`): gard denied every edit to a control file | missing (trial: watch) | cut | - | gard retired (`67220a3`, Hist AC110); harness prompts now reach the Director directly |
| 10.f | Resolve ambiguous authorization by asking | go-u/AGENTS.md:191-192 | All | agent | - | Bootstrap | V21 | keep (covered) | - | - |
| 10.g | A review request's agent name is a claim, not an identity | go-u/AGENTS.md:177 | All | reviewer agent | - | AC101 `0816a64` | missing | cut | - | `parle` names the session in its header; the reviewer is held read-only |

What `gavel` needs: two lines, 10.a with 10.b and a V84 reword (10.c). The 2026-12-03 incident was cross-agent
writes and relayed reviews. Under `gavel`, every plan and change crosses agents by design.

### 12 Primary and ancillary repository scope

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 12.a | Capture and track the primary repo internally | go-u/AGENTS.md:411-413 | All | agent | - | Bootstrap | missing | cut | - | - |
| 12.b | Do ancillary work only on explicit request, labeled | go-u/AGENTS.md:414-415 | All | agent | Edits in another repo unasked | Bootstrap; trial watch (`long-groups-review.md:55`) | missing; V53 bounds paths, not repos | reword | V `## Changes`, one line: "Edit another repository only when the Director asks, and report it apart." Trigger: a path outside the repo root | No trial occurrence; see Q1 |
| 12.c | Ancillary work satisfies no primary scope, test, check, or gate | go-u/AGENTS.md:416 | All | agent | Another repo's passing build is reported as proof | Bootstrap | missing | reword | Fold into 12.b line | Parent builds run child scripts |
| 12.d | Restate the primary repo and phase on return | go-u/AGENTS.md:417 | All | agent | - | Bootstrap | missing | cut | - | No phases in `gavel` |

Handoff to batch 6: in a parent, a declared child in In Scope is primary scope (`go-u-k/AGENTS.md:422`). A
12.b line must not block that case.

### 11 Delegation

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 11.a | Work inline; no sub-agent without Director authorization | go-u/AGENTS.md:230-231 | All | agent | Unasked sub-agents: cost, lost ownership | Bootstrap; trial watch (`long-groups-review.md:53`) | missing | keep (add) | V `## Approvals And Git`, one line with 11.g and 11.i; trigger: a plan to start a sub-agent | See Q1 |
| 11.b | State the constraint, split, count, and cost first | go-u/AGENTS.md:232 | All | agent | - | Bootstrap | missing | cut | prefs-C/X "Approval requests" | - |
| 11.c | Narrow or split the AC before delegating | go-u/AGENTS.md:233 | All | agent | - | Bootstrap | missing | cut | - | - |
| 11.d | Delegation stays in the AC's scope | go-u/AGENTS.md:234 | All | agent | - | Bootstrap | V53 | cut | Edit boundary covers it | - |
| 11.e | No recursive spawning | go-u/AGENTS.md:235 | All | agent | - | Bootstrap | missing | cut | Harness limits it | - |
| 11.f | Tool, time, or size alone does not authorize | go-u/AGENTS.md:236 | All | agent | - | Bootstrap | missing | cut | Implied by 11.a | - |
| 11.g | Primary agent owns integration, validation, verification, report | go-u/AGENTS.md:237 | All | agent | Sub-agent result reported unchecked | Bootstrap | V68, V72 (implied) | keep (add) | Same line as 11.a | - |
| 11.h | Parallel shell commands are not sub-agents | go-u/AGENTS.md:238-240 | All | agent | - | Bootstrap | missing | cut | - | - |
| 11.i | A `parle` exchange is a review, not delegation | go-u/AGENTS.md:161 | All | agent | If 11.a is added, every mandatory review needs fresh authorization | AC101; `govna:history.md:1023` | missing | reword | Exemption clause in the 11.a line | V40, V72 make reviews mandatory |

### 13 Consultation

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 13.a | Review only on the Director's `consult` | go-u/AGENTS.md:158 | All | agent | - | AC101 `0816a64`; AC108 | V40, V72 mandatory; V136 extra | reword (done, deliberate) | - | `trial/conclusion.md:17-38` |
| 13.b | A quote or mention of `consult` is no request | go-u/AGENTS.md:159 | All | agent | - | AC101 | V136 "sent as a command" | keep (covered) | - | - |
| 13.c | One `consult` = one exchange | go-u/AGENTS.md:160 | All | agent | - | AC101 | V136 | keep (covered) | - | Cap does not bind `consult` (`next-steps.md:72`), batch 2 |
| 13.d | `parle` v0.5.1 or later, or a tool named in Project Rules | go-u/AGENTS.md:162 | All | agent | - | AC108 | V122 (no version) | cut | - | `gavel` is built around `parle` |
| 13.e | Follow the tool's guide and printed instructions | go-u/AGENTS.md:163 | All | agent | - | AC108 | V122 | keep (covered) | - | - |
| 13.f | Send the work with settled decisions marked | go-u/AGENTS.md:164 | All | agent | Reviewer reopens settled items | AC101 | V124, V126, V132 | keep (covered) | Agent duty | `parle guide` only prompts it (`main.go:108`) |
| 13.g | Reviewer: named, else the tool picks | go-u/AGENTS.md:165-166 | All | agent | - | Hist v0.93.0 | V123 | keep (covered) | - | - |
| 13.h | Relay through the Director when the tool is missing or fails | go-u/AGENTS.md:167-170 | All | agent | Independence lost | AC108 | V135 self-review | reword (done, deliberate) | - | Risk: V135 drops independence; it only says so in the report |
| 13.i | Leave tool install and upgrade to the Director | go-u/AGENTS.md:171 | All | agent | - | AC108 | missing | cut | - | Harness asks before an install |
| 13.j | Address every point: apply, dispute, or ask | go-u/AGENTS.md:172-173 | All | agent | Findings dropped | AC101 | V41-43, V83 | keep (covered) | V is the source; `parle guide` (`main.go:158`) repeats it | Do not credit `parle` |
| 13.k | Answer an incoming review request read-only, with no edits and no validation | go-u/AGENTS.md:174-175 | All | reviewer agent | Reviewer edits files | AC101 | missing | cut | - | `parle` holds its reviewer read-only (`parle:arch.md:29,151,187`); a Govna repo can still relay a request into a `gavel` session |
| 13.l | Requester alone answers for authorization | go-u/AGENTS.md:177 | All | agent | - | AC101 | missing | cut | - | See 10.g |
| 13.n | Round cap and stop (`gavel` only) | V129-131 | All | agent | Endless rounds | Trial | V129-131 | keep (covered) | Agent counts rounds | `parle` limits are calls and time (exit 3), not rounds |
| 13.o | Unasked choices go to the Director | V133-134 | All | agent | Hidden choices | Trial | V133 | keep (covered) | - | `parle` asks; the agent routes |
| 13.p | Treat an out-of-scope finding as settled and name it | V124, V126 | All | agent | - | Trial | V126 | keep (covered) | - | - |
| 13.q | Open each request with the Director's words and the idea text | V132 | All | agent | - | Trial | V132 | keep (covered) | - | - |

Self-review (`go-u/govna/roles.md:26-40`) is not a consultation duty: run each acceptance test, search for stale
references, and re-read the AC. `gavel` keeps it only as a fallback (V135). Batch 2 owns it (29).

### 02 Instruction writing

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 02.a | Apply the style to every new or rewritten rule | go-u/AGENTS.md:31 | All | canon writer | Rules drift into prose | AC12 (`govna` log 5047) | missing | move | UP; trigger: a canon change | - |
| 02.b | Start with an imperative verb; one action per bullet | go-u/AGENTS.md:32-33,37 | All | canon writer; Govna tests | Compound rules hide actions | AC11 (log 5078); `govna:internal/canon/instruction_style_test.go:430,457` | missing; no `gavel` check | move | UP, one rule | UP:7 prefers a check; `gavel` has no tool |
| 02.c | Put the scope or trigger as the section's first bullet | go-u/AGENTS.md:34 | All | canon writer | Trigger missed | Hist1387-1399 lesson | missing | move | UP, with 08.c | - |
| 02.d | Clean headings; rationale in a note below | go-u/AGENTS.md:35-36,39 | All | canon writer | - | Bootstrap | missing | cut | - | - |
| 02.e | Pre-Implementation check of new rule style | go-u/AGENTS.md:426 | All | agent | - | - | missing | cut | No phases | - |

### 07 Contract defects

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 07.a | Report contradictory, circular, or unexecutable rules and loops | go-u/AGENTS.md:94-96 | All | agent | - | Arch "Why Contract Integrity..." | V22 | keep (covered) | - | Trial found 4 gaps this way |
| 07.b | Evidence threshold and exclusions | go-u/AGENTS.md:97-99 | All | agent | Noise | Bootstrap | missing | cut | - | V22 is narrow |
| 07.c | Cite the rule, the effect, and one fix | go-u/AGENTS.md:100-103 | All | agent | Vague reports | Bootstrap | missing | reword | V22: add "with the rule, its effect, and one fix" | - |
| 07.d | Say whether the fix is local or canon; never patch canon locally | go-u/AGENTS.md:104-116 | All | agent | A Project Rules patch masks a canon defect | Arch365 | missing | reword | V22 tail: "say whether the fix belongs in Project Rules or in the canon" | Manual sync raises the risk |
| 07.e | Block or continue; report blockers first | go-u/AGENTS.md:117-120 | All | agent | - | Bootstrap | V19-21 | cut | - | - |
| 07.f | Do not repeat an acknowledged finding | go-u/AGENTS.md:121,123-124 | All | agent | - | Bootstrap | missing | cut | prefs "State each item once" | - |
| 07.g | Recheck at phase ends | go-u/AGENTS.md:122 | All | agent | - | - | missing | cut | No phases | - |
| 07.h | A finding authorizes no edit, phase, or release | go-u/AGENTS.md:126-128 | All | agent | - | Bootstrap | V91 | keep (covered) | - | - |

No machine reader exists for `Consumer-local` or "Upstream Govna canon change required."
(grep of `govna` code outside templates).

### 08 Rule review and upkeep

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 08.a | Check each new rule for overlap and placement | go-u/AGENTS.md:134 | canon | canon writer | Duplicates | Bootstrap | missing | move | UP | - |
| 08.b | Triggers, authority, and safety stay in the contract; procedure goes in named docs | go-u/AGENTS.md:135-136 | canon | canon writer | A deciding rule loads too late | Hist1393 lesson | missing | move | UP | Key for `gavel`, which moved rules into docs and `parle` |
| 08.c | Name each read trigger as a state seen without the target doc | go-u/AGENTS.md:149; `govna:arch.md` "Why Rule Changes Are Reviewed" | canon | canon writer | Circular trigger, rule unread | Hist1394-1395 (compression trial) | missing | move | UP | `trial/conclusion.md:31-32`: blank-line rule sat unread |
| 08.d | One rule in one file; refer by heading | go-u/AGENTS.md:145-146 | canon | canon writer | Copies drift | Bootstrap | missing; the trial called it a "practice" | move | UP | `long-groups-review.md:18` |
| 08.e | Retire, merge, or enforce before adding | go-u/AGENTS.md:147-148 | canon | canon writer | Growth | Hist v0.93.0 | UP:7-8 | keep (covered) | - | - |
| 08.f | A rule about what an agent cannot observe is a defect | go-u/AGENTS.md:150 | canon | canon writer | No report while prompts rose from 0.1 to 43 per 100 | Hist v0.75.0 | missing | move | UP | prefs-C still has such a rule ("Report a newly observed redundant prompt") |
| 08.g | Label each proposal that loosens approval or scope | go-u/AGENTS.md:151 | canon | canon writer | Silent loosening | Bootstrap | missing | move | UP | - |
| 08.h | An unusable or slowing rule is evidence | go-u/AGENTS.md:152-153 | All | agent | - | Bootstrap | V22 | keep (covered) | - | - |
| 08.i | Test triggers and boundaries after a restructure; record scenarios | go-u/AGENTS.md:142-143; `govna:govna/canon-maintenance.md:91-106` | canon | canon writer | Untested boundary | Bootstrap | UP:9 (Plain session) | reword | UP:9 add "against a kept scenario list with expected outcomes" | Step 7 scenario reviewer |
| 08.j | Run review during Audit and Refine | go-u/AGENTS.md:132-133 | All | agent | - | - | missing | cut | Trigger moves to UP | No phases |
| 08.k | Group rules by theme, not a flat list | go-u/AGENTS.md:138; `next-steps.md:16` | canon | canon writer | Long phases return | Director lesson 2 | missing in UP | move | UP | UP holds lessons 1, 3, 4 but not 2 |
| 08.l | No compression through compound rules | go-u/AGENTS.md:137 | canon | canon writer | - | Hist1387-1399 | missing | move | UP, with 02.b | - |

### 30 Durable corrections

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 30.a | Record an authorized behavior correction in its owning doc | go-u/AGENTS.md:472; doc/AGENTS.md:473 | All | agent | Correction lost | Bootstrap | V62, V92 | keep (covered) | - | - |
| 30.b | Never record it in agent memory, `feedback.md`, or a session note | go-u/AGENTS.md:473 | All | agent | One agent "knows" a rule the repo lacks; Codex and Claude diverge | Bootstrap | missing | keep (add) | V after V92: "Record a correction to how this repository works in its file, never in agent memory." Trigger: a Director correction | `parle ask -d` names changed memory files (`parle:history.md:104-115`), detection only |

### 04 Communication

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 04.a | Plain language in ACs, findings, reports, decision requests, docs | go-u/AGENTS.md:57-58 | All | agent | Director cannot judge a decision | Arch "Why Plain Language Matters" | V5 (mixed with "reply") | reword | V5: "Write every AC, report, decision request, and doc in simple language." | Govna keeps Plain Language in canon after v0.97.0 |
| 04.b | Short common words, one idea per sentence, lead with the answer, skip preambles (chat) | V6-V9; Govna removed its STE and chat rules | All | agent | None for this Director | `govna:history.md:218-246` | V6-V9 | move | prefs-C "Replies"; prefs-X:21 (already there) | UP:6 |
| 04.c | Plain ASCII | V11 | All | agent | - | none found in Govna canon | V11 | move | prefs-C; prefs-X:58 (already there) | **Conflicts with `→` pointer in `plan.md`** (section 5) |
| 04.d | Explain each contract term at first use | go-u/AGENTS.md:59; go-u/govna/ac-template.md:21 | All | agent | Labels hide meaning | Arch; TestPlainLanguageFirstUseExplanations | V10 | keep (covered) | - | - |
| 04.e | Put each structured deliverable in its target file | go-u/AGENTS.md:51 | All | agent | - | Bootstrap | V28, V82, V113 (specific homes) | cut | Specific lines cover it | - |
| 04.f | Report a written file with a summary and its path | go-u/AGENTS.md:52 | All | agent | - | Bootstrap | missing | move | prefs-C "Name a file you wrote or changed" | Chat only |
| 04.g | Paste literal output when asked | go-u/AGENTS.md:53 | All | agent | - | Bootstrap | missing | move | prefs-C "Place any summary after the literal output" | Chat only |
| 04.h | Ask each decision as a direct question with a recommendation; one or two bounded options | go-u/AGENTS.md:50,501 (doc/: editorial) | All | agent | Director must design the options | Bootstrap | V43, V133 | keep (covered) | - | prefs also number and recommend |
| 04.i | Number Director-actionable lists | go-u/AGENTS.md:64 | All | agent | - | Hist v0.97.0 kept it ("names the Director") | V43, V133 | keep (covered) | - | Finding IDs: batch 2 |
| 04.j | One step per reply when asked | go-u/AGENTS.md:66-67 | All | agent | - | Hist v0.97.0 | missing | move | prefs (done 2026-12-10, `trial/log.md:240`) | - |
| 04.k | Address the Director as "you"; third person in records | go-u/AGENTS.md:48-49 | All | agent | - | AC36 `0ec2681` | missing | cut | - | No failure seen |

Profile note: DOC renders "editorial decisions" where CODE renders "architectural decisions" (doc/AGENTS.md:502).
V43 is generic, so both are covered.

### 34 Release history

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 34.a | Package authorizes the `history.md` write | go-u/AGENTS.md:550-551 | CODE | agent | Agent asks again or skips | AC71 `968c3c0` | V113 (implied) | keep (covered) | - | - |
| 34.b | One section per release, before prep | go-u/AGENTS.md:552 | CODE | agent | Missing record | AC71 | V113 | keep (covered) | - | Prep never reads it |
| 34.c | Skip the section when the release has no product, design, or code fact; record only those | go-u/AGENTS.md:553,557; go-u/govna/build-release.md:114 | CODE | agent | Governance or tooling noise in `history.md` | AC71 | V113 (no skip) | reword | V113: "for a release that changes the product, its design, or its code" | Each `history.md` header repeats it (`parle:history.md:3`) |
| 34.d | Create `history.md` from the format when absent | go-u/AGENTS.md:554 | CODE | agent | - | AC71 | V142 | keep (covered) | build-release.md | - |
| 34.e | Record what changed and why, Director decisions, and risks | go-u/AGENTS.md:555-556; build-release.md:94-112 | CODE | agent | - | AC71 | V142 | keep (covered) | build-release.md | - |
| 34.f | DOC has no history rules | Hist v0.48.0 (`govna:history.md:1887`) | DOC | agent | `gavel` V113 orders a section that DOC lacks the format for | Hist v0.48.0 | V113 applies to every flavor | reword | V113 scope: "in a CODE repository", or a DOC decision (Q3) | DOC scan omits `history.md` (`doc/build.sh:337`) |
| 34.g | Search `history.md` before writing an AC | go-u/AGENTS.md:560-565 | CODE; `gavel` all | agent | Reopened decisions | AC72 `ae4c7aa` | V34 | keep (covered) | - | - |

Handoff to batch 5: parent records each child version in its section (`go-u-k/AGENTS.md:435`).

### 53 Version selection

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 53.a | PATCH for invisible, MINOR for visible | go-u/AGENTS.md:543; doc/AGENTS.md:522; doc/govna/release.md:49-50 | All semver | agent | Wrong class | Bootstrap | V102 | keep (covered) | - | DOC defines visible as structure, navigation, or schema |
| 53.b | Batch PATCH-level changes | go-u/AGENTS.md:544 | All | agent | - | Bootstrap | missing | cut | - | V16 leaves release timing to the Director |
| 53.c | Bump from the latest tag | doc/govna/release.md:51 | All | agent | Skipped or lower version | Bootstrap | missing | reword | V102: "above the latest tag" | No script checks order; class mislabels a downgrade (section 5) |
| 53.d | Report the class with the reason | go-u/AGENTS.md:503; `go-u/build.sh:3336` | All | script prints; agent fills reason | - | Hist v0.95.0 (`history.md:433-436`) | V101 | keep (covered) | - | Script guarantees the class line |
| 53.e | DOC dated tag `vYY.MM.DDa`, today's date, next letter | doc/AGENTS.md:519-521; doc/govna/release.md:12,47-48 | DOC | agent; script checks shape | DOC repo cannot pick a valid dated version | AC58 `c0254cc`; none deeper | missing | move | DOC release doc, with V `## Govna Files` naming `govna/release.md` for DOC; trigger: `Package` in a DOC repo | `bits` uses it daily |
| 53.f | One version scheme per repository | doc/AGENTS.md:520 | DOC | agent only | Mixed tags; semver after dated gives `first release` | AC58 | missing | move | Same as 53.e | `doc/build.sh:113-123` checks shape only |
| 53.g | Go module major matches the version | `go-u/build.sh:1455` | Go | script | - | - | n/a | keep (script) | - | Script guarantee |

Handoff: utility versions (47) go to batch 3; child versions (`go-u-k/govna/build-release.md` Child Releases)
go to batch 5.

### 54 Release batch and fit

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 54.a | The batch is every unreleased AC with work present, plus direct changes | go-u/AGENTS.md:347-350 | All | agent | Work ships unnamed | AC27 `52528ab` | V107 | keep (covered) | - | - |
| 54.b | Every member accepted before prep | go-u/AGENTS.md:352 | All | agent | Unreviewed work ships | AC27 | V109-110 | keep (covered) | - | - |
| 54.c | Message AC set equals the batch | go-u/AGENTS.md:353-354,381 | All | agent only | Omitted AC's code ships; its file stays | AC27 | V114 | keep (covered) | - | Script checks named refs only (`go-u/build.sh:2626-2667`); whole tree commits |
| 54.d | Named-batch form `Package AC<N>+AC<M>` | go-u/AGENTS.md:372 | All | Director | - | AC65 | missing | cut | - | Deliberate; V107 batch is all work |
| 54.e | Ask the Director to name the batch when several are ready | go-u/AGENTS.md:375 | All | agent | - | AC27 | missing | cut | - | V32 one AC at a time |
| 54.f | Run `fit` on the projected batch before another AC starts | go-u/AGENTS.md:376-380 | All | agent; script checks shape | A queue of about ten ACs makes every message too long, which blocks release | AC27; Hist v0.93.0 | missing (trial: watch) | cut | Re-add on first overflow | V32 and V85 keep the queue short |
| 54.g | Refuse an oversized or partial batch; never split | go-u/AGENTS.md:382-383 | All | script (size); agent (partial) | - | AC27 | V110, V114 | keep (covered) | - | Prep refuses more than 80 bytes |
| 54.h | Name direct changes in the message without an AC | go-u/AGENTS.md:257,355; go-u/govna/build-release.md:64 | All | agent | - | Bootstrap | V100 (step 1) | keep (covered) | build-release.md | DOC: release.md:54 |
| 54.i | README: "Prep rejects ... a partial batch" | go-u/README.md:23; `govna:README.md:161`; `parle:README.md:379` | All | human readers | Readers trust a check that does not exist | - | n/a | reword | Fix in Govna's README starter and `parle` README | Known defect confirmed |

### 58 Release authority

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 58.a | Standalone `Package`, `package`, `pack`, `prep` start prep | go-u/AGENTS.md:373,388 | All | agent | - | AC27 | V99 (no lowercase `package`) | keep (covered) | - | Lowercase gap is minor |
| 58.b | Phrases like `pack the binary` do not advance | go-u/AGENTS.md:389-390 | All | agent | - | AC27 | V99 "alone", V105 | keep (covered) | - | - |
| 58.c | Explicit wording before any other repo command | go-u/AGENTS.md:391 | All | agent | - | Bootstrap | missing | cut | - | V65-67 name the builds the agent runs |
| 58.d | `rel`/`release` = prep plus one agent release | go-u/AGENTS.md:392,396-399 | All | agent | - | AC63 `f65648d`, AC65 `1f3424c` | V103 | keep (covered) | - | - |
| 58.e | Stop before release when prep fails or needs a decision | go-u/AGENTS.md:400 | All | agent | - | AC65 | V112, V118 | keep (covered) | - | - |
| 58.f | Run the printed command with `--yes` as the whole shell command | go-u/AGENTS.md:401 | All | agent | Harness prompt on a wrapped command | Hist v0.82.0 | V104 (no "whole") | move | prefs-C/X "Commands and tools" (already there) | Harness concern |
| 58.g | No other git or GitHub write under the keyword | go-u/AGENTS.md:402 | All | agent | - | AC63 | V95 | keep (covered) | - | - |
| 58.h | Retry nothing; report output and the printed recovery command | go-u/AGENTS.md:403-404 | All | agent | Director lacks the recovery step | AC63 | V118 (no recovery) | reword | V118: "report the error and the recovery command it prints" | Script prints it (`go-u/build.sh:2820-2825`); batch 5 |
| 58.i | One report; release result replaces `Run below to release:` | go-u/AGENTS.md:405-406 | All | agent | - | AC65 | missing | cut | - | Low |
| 58.j | Package report = prep lines with `<reason>` filled | go-u/AGENTS.md:503-505 | All | agent | - | Hist v0.95.0 | V101 | keep (covered) | - | Spec-checked by binary: batch 6 |
| 58.k | Release only from `main` (`gavel` only) | V106 | All | agent only | - | Trial (`trial/log.md:251`); no reason recorded | V106 | keep (covered) | - | Script refuses only detached HEAD (`go-u/build.sh:2839-2841`); all 12 local repos use `main` |
| 58.n | Check the preview before running the printed command | V117; go-u/govna/build-release.md:77 | All | agent | Unrelated files enter the release commit unseen | AC63 had a status snapshot, dropped at AC65 | V117 ("its preview" has no object under `--yes`) | reword | V117: "after `git status` shows only the batch's files" | `--yes` auto-answers the prompt (`go-u/build.sh:2965-2968`); batch 5 |

Profile: a parent with a changed child needs several releases (`go-u-k/AGENTS.md:429-437`). V95 and V103 forbid
that. `parent-repo` is such a parent. This goes to batch 5 (64), with the 58 exception to be made there.

### 60 Completed release

| ID | Req | Source | Prof | Owner | Failure if lost | Reason | gavel | Call | Dest / trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 60.a | `shipped`, or a successful agent release, is a completed release | go-u/AGENTS.md:407,509 | All | agent | - | AC62; AC81 (Hist v0.57.0) | missing | cut | - | Trial dropped it (`long-groups-review.md:33`) |
| 60.b | A Project Rules step can complete a release | go-u/AGENTS.md:510 | All | agent | Agent treats a pushed tag as done | Hist v0.57.0 | missing | cut | - | `parent-repo:AGENTS.md:696` states its step without the canon term |
| 60.c | Confirm no completed release with git or gh | go-u/AGENTS.md:511 | All | agent | - | AC62 | missing | cut | - | - |
| 60.d | Acknowledge in one line; name the next 1-3 ideas and recommend one | go-u/AGENTS.md:512-514 | All | agent | - | AC62 | missing | cut | - | Deliberate |

## 3. Machine-readable dependencies

| Item | Writer | Reader | Accepted form | Failure | `gavel` replacement |
|---|---|---|---|---|---|
| `## Project Rules` heading | canon | `govna` binary (boundary, `canon.go:55-60`); hand-sync | Exact line | No boundary: audit cannot split the file; a sync can overwrite local rules | V146, V92: same text |
| `## Project Practices` in `govna/build-release.md` | canon | `govna` binary | Exact line | Same | `parle` keeps the doc by hand |
| Command keywords `Package` `pack` `prep` `rel` `release` `Implement` `consult` | Director | agent | Standalone, "sent as a command" | Missed or spurious action | V49, V99, V103, V105, V136; `package` lowercase dropped |
| Release message | agent | prep, `fit`, release | Non-empty, at most 80 bytes, one line, no `|` | Go prep exit 1; Rust/Swift/DOC prep accept `|` and line breaks (section 5); release exit 1 or 2 | V114, build-release.md:63-66 |
| AC references in the message | agent | prep `_prep_parse_ac_refs` | `AC[0-9]+` anywhere (known MAC12 defect) | Wrong file deleted | V114 (agent); batch 5 |
| Version argument | agent | prep and release | Go: strict `vX.Y.Z`; Rust/Swift prep `v[0-9]+...` (loose), release strict; DOC adds `vYY.MM.DDa` | Exit 1 or 2 | V102 semver only; DOC missing (53.e) |
| Package report lines `Package complete: <v>, <class> because <reason>.` and `Run below to release:` | script | agent, Director; `govna` spec (batch 6) | Literal | Agent misreports | V101, V117 |
| `--yes` / `-y` | agent | `rel_main` (`go-u/build.sh:3491`) | Third argument only | Usage exit 2 | V104 |
| `fit` result `fit: message fits (N of 80 bytes)` | script | agent | Exit 0, 1, or 2 | - | Not used (54.f cut) |
| `history.md` headings and labels | agent | humans; bare-identifier scan (CODE only) | `## vX.Y.Z`; label order | No script reads headings; DOC scan skips the file | V113, V142 |
| `plan.md` pointer ` → govna/ac<N>-<slug>.md` | agent | prep IE removal (`go-u/build.sh:2681`), plan check (`2424,2427`) | Literal `→` | `->` is not removed at ship and not flagged | Not named in V; V11 pushes toward ASCII |
| AC Status approval record | agent | next session's agent | Free text | Read as authority (10.c) | V84 |
| `parle` exit status 3 | `parle` | agent | Limit reached | - | `parle guide`; V129-131 count rounds separately |
| Canon style and chat-rule tests | Govna tests | Govna CI | Test pass | Drift | None; UP:6-7 (no check) |
| `Upstream Govna canon change required.`, `Consumer-local` | agent | none (no code reader found) | - | - | Cut safely |

`govna audit` compatibility would need the `## Project Rules` heading, the Package report lines, and the release
report behavior in `govna:govna/canon-spec.md:251-262`. Batch 6 owns that question.

## 4. Handoffs

Checked:

| Row | Result |
|---|---|
| 01, 05, 06, 61 | Precedence covered (V17, V144). Loaded line and `govna version` dropped; batch 6 decides 06. |
| 02, 07, 08, 30 | Detection V22; authority V91; owner routing missing (07.d reword); memory ban missing (30.b add); writing and review rules move to UP. |
| 03, 09-13 | Decisions V16 (03.c reword). Relayed claims missing (10.a add). Consultation reshaped; agent duties listed in 13. Delegation missing (11.a add, `parle` exempt). Ancillary missing (12.b reword). |
| 04, 28, 29, 60 | Reports keep evidence lines V75-83. prefs-C formats `Verified:`/`Red-teamed:`/`Not checked:`, a structure that `gavel` drops (V144 skips `roles.md`). Passed to batch 2. |
| 14-19, 34 | Prior decisions consulted (V34-35). Rest: batch 2. |
| 15, 19, 54 | `fit` check cut; V32 keeps one AC at a time. Batch 2 confirms V32 holds when a reviewed AC waits unreleased. |
| 17, 25-29, 54 | V109 makes `rel` the acceptance; V80-81, V112 carry unrun and Director-only checks. Post-release tests: batch 2. |
| 24, 30-34, 48 | Decisions to `history.md` (CODE). DOC has no home for release decisions. Corrections to Project Rules or docs; no memory. |
| 16, 18, 31, 32, 35, 54-56 | Batch equality is agent-only (V114). Passed: MAC12 parsing and pointer removal to batch 5. |
| 53-60 | Version, message, and authority checked. Candidate review under `--yes` passed to batch 5. |
| 09, 12, 26, 35, 43, 50, 58-64 | `gavel` has no child authority; V95/V103 block a parent release. Passed to batches 5 and 6. |
| 01, 16-23, 49, 61, 62 | No adoption flow in `gavel`; nothing in 01 depends on it. Batch 6. |

Passed on:

| To | What to check |
|---|---|
| Batch 2 | Self-review is a fallback only (V135) versus Govna's always-on duties (`roles.md:26-40`); prefs-C assumes the three sections. AC Status approvals versus 10.a. `consult` bypasses the round cap (`next-steps.md:72`). V32 versus several unreleased reviewed ACs. |
| Batch 3 | DOC scan skips `history.md` while V113 orders one in every flavor. Scan error text cites "the AGENTS.md bare-identifier rules" that `gavel` lacks (`go-u/build.sh:2322`). The `→` pointer form needs a named home. |
| Batch 4 | Rust `_latest_tag` (`rust-u/build.sh:1226-1235`) is defined and never called. |
| Batch 5 | Prep accepts `|` and line breaks in Rust, Swift, and DOC (section 5). Under `--yes` no one sees the candidate list. Recovery command reporting (V118). Child release authority versus V95/V103 (`parent-repo`). No version-order check. |
| Batch 6 | DOC profile: V100, V103, V142 name `govna/build-release.md`, which DOC lacks. `bits` is live DOC with dated tags. `parent-repo`/`child-repo` is a live parent and child. Loaded line and `govna version`. |

## 5. Script defects

1. **Rust, Swift, and DOC prep accept a release message that release refuses (new; extends known defect 7).**
   Prep checks only empty and 80 bytes: `rust-u/build.sh:1238-1253` (called at 1402),
   `swift-u/build.sh:919-926` (called at 982), and `doc/build.sh:252-258`. `fit` and release reject `|`, CR, and
   LF: `rust-u/build.sh:1546-1547`, `swift-u/build.sh:1097-1098`, and `doc/build.sh:141-142`. Go prep runs the full check
   (`go-u/build.sh:1451`, rules at 160-172). After a bad message, DOC prep inserts the raw row
   (`doc/build.sh:663-678`) and deletes the AC files, and then release refuses. Confirmed by reading code, not
   reproduced. I did not trace whether `_prep_plan_verify` rechecks the row shape; batch 5 should confirm.
2. **No script checks that the new version is above the latest tag (new, low).** `_prep_release_class`
   (`go-u/build.sh:3305-3330`; same at `rust-u/build.sh:2914`, `swift-u/build.sh:2406`, `doc/build.sh:1366`)
   labels a downgrade by its first differing part. After `v0.24.2`, `v0.23.9` reports MINOR. Govna already
   records the nearest-tag risk (`govna:history.md:440`). Confirmed by reading code.
3. **DOC dated versions: the shape is checked, the meaning is not (new, low).** `doc/build.sh:117-119` accepts
   `26.02.31a`. No check covers one scheme per repo, today's date, or letter order. A semver tag after a dated one
   reports `first release`. Confirmed by reading code. These checks are agent-owned by design
   (doc/AGENTS.md:519-521).
4. **README partial-batch claim (known, confirmed).** `go-u/build.sh:2626-2667` checks each named reference only.
   The false claim also appears in `parle:README.md:379`.

Contract defect (not script): V11 "Use plain ASCII" versus the required `→` in `plan.md` pointers
(`go-u/build.sh:2424,2427,2681`). An ASCII `->` pointer leaves a shipped idea in `plan.md`, and the plan check
does not flag it. Confirmed by reading code. No `parle` plan item carries a pointer today.

## 6. Questions for the Director

1. The brief's cut rule and UP:8 ("add a rule only for a named mistake") disagree for 11.a and 12.b. No `gavel`
   mistake is recorded, but Govna's rules guard real costs. Recommendation: add 10.a now, since Govna's
   2026-12-03 incident is a named mistake. Keep 11.a and 12.b on watch, as the trial chose.
2. Should "copy `build.sh` whole; never edit it" move from `parle`'s Project Rules into the canon (01.h)?
   Recommendation: yes, since every `gavel` adopter shares it.
3. DOC: does `gavel` serve DOC repositories? `bits` is live DOC with dated tags. Recommendation: either add a
   DOC line to `## Govna Files` (name `govna/release.md`, dated tags, no `history.md`) or record an explicit
   DOC exclusion with the restoration record from `grouping-review-codex.md:372-379`.
4. Under `rel`, `--yes` skips the only candidate-file review. Recommendation: reword V117 so that the agent
   checks that `git status` lists only the batch's files before it runs the command.
5. Should committed docs keep an ASCII rule? Recommendation: no. Move V11 to the preferences, which already
   carry it, and keep required literals such as `→`.

## 7. Evidence limits

- I used the supplied renders. I rendered no Rust or Swift no-utility or parent combinations. My functions do
  not vary by utility or stack, except version syntax (53) and child authority (58, handed off).
- The incident behind 10.a is known only from `history.md` and the commit. The AC100 file was deleted by prep
  and is not in git history.
- I ran no script and reproduced no defect. Section 5 comes from reading control flow.
- I did not test agent behavior under the harness. Claims about harness prompts come from Govna history and
  the trial log.
- Codex preferences were read from `$CODEX_HOME/AGENTS.md`. I assumed that is the file Codex loads.
- Reasons for most bootstrap-era rules (`c869012`, 2026-08-24) are not recorded. I marked them "Bootstrap".
