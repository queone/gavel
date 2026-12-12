# Batch 6 review: G15a, G15b, G16a (functions 06, 46, 61, 62, 63)

Reviewer 6 of 6, 2026-12-11. Subject: Govna canon v0.140.0 (HEAD `7de784a`), installed `govna` v0.104.0.

Render paths below are relative to
`<scratch>/renders-b6/<profile>/`.
I re-rendered the eight supplied profiles there too. They match the supplied renders except the repo name
(`# x` against `# app`) and the hashes that depend on it, so line numbers hold for both folders.
Code paths are relative to `~/code/govna/`. `V` = `~/code/gavel/canon/AGENTS.md`.

## 1. Summary

Calls: keep 7, cut 38, move 13, reword 5 (63 requirement calls; one more requirement passed on without a call).

Most important calls:

1. `gavel` cannot sit beside the current binary. `govna audit` force-syncs `AGENTS.md` and
   `govna/ac-template.md` even when `govna/preserve.txt` lists them (`internal/audit/audit.go:548`, test
   `TestAuditFormatForcingAndCoherence`). An audit would put back Govna's 592-line contract. `apply --child` and
   `rm --child` stop unless the parent's profile files equal current canon (`internal/repository/repository.go:765-807`).
   If `gavel` text became the embedded canon, audit would refuse to run at all, because
   `checkCoherence` requires 14 Govna lines in the embedded `AGENTS.md` (`internal/audit/audit.go:141-175`).
   These are records for step 7, not a decision.
2. Every sync duty (06, 61, 62) is cut as a binary duty. Three things must replace them, and `gavel/upkeep.md`
   has none: copy each canon change to every adopter; copy only the canon text above each boundary heading;
   copy `build.sh` to every declared child in the same change (63.p). `parle` already shows the gap:
   its `govna/metadata.txt` and `govna/canon-baseline.txt` say v0.132.0, but its docs are hand-synced to
   v0.140.0. `govna version` there prints a `recommend: run govna audit` line that `parle`'s Project Rules forbid.
3. Cut the first-utility trigger (46.a). Ship the two utility sections in every CODE copy of the docs instead
   (46.d). `build.sh` is byte-identical with and without utilities, so the build checks utility versions in
   every profile. The doc sections already scope themselves to utilities.
4. Parent and child support has a live adopter (`parent-repo` with child `child-repo`). If `gavel` keeps it, the child
   rules move to one parent-only doc with a file-exists trigger. Membership changes need a hand procedure,
   because the binary commands refuse a `gavel` parent. The child pointer's text must stay byte-exact:
   the build reads its first line, and the binary matches its whole bytes.
5. Profile matrix: the utility delta and the child delta are the same text on every stack. They do not
   interact: u+k equals u plus k, byte for byte, apart from baseline hashes. The live adopters cover only
   five of the 17 profiles (table in 2.0).

New defects (section 5): D1 `apply --child` and `rm --child` reject a parent that adopted the utility rules
early; D2 the binary's AC numbering reads `AC<N>` inside words in every commit message; D3 `govna/audit.md`
renders without the `--with-utilities` that the AC needs; D4 Rust and Swift parents get a Go-only line;
D5 `apply --child` honors a preserve entry for `AGENTS.md` that audit ignores.

## 2. Requirement records

### 2.0 Profile matrix

Status: S = supplied, R = rendered by me (also re-rendered for S), M = missing (none).
Live = adopters found under `~/code` (read-only check of `govna/metadata.txt`, `children.txt`, manifests).

| Profile | Command | Status | Live adopter | Files / lines | How its canon differs |
|---|---|---|---|---|---|
| go-u | `-s go -m ... -u` | S | attune, private-go-repo, gkit, iq, macfit, skout, govna; parle (hand-kept) | 16 / 4901 | Base. |
| go | `-s go -m ...` | S | none | 16 / 4845 | `AGENTS.md:261` audit-request rule; no CLI or utility-version sections. |
| go-k | `-s go -m ... -k` | R | none | 16 / 4907 | go plus child blocks (row k below). |
| go-u-k | `-s go -m ... -u -k` | S | parent-repo | 16 / 4963 | go-u plus child blocks. |
| rust-u | `-s rust -u` | S | none | 16 / 4416 | `AGENTS.md:347-348` token rules; build-release +27, guidelines +32; `build.sh` 3025. |
| rust | `-s rust` | R | none | 16 / 4360 | rust-u minus utility delta. |
| rust-k | `-s rust -k` | R | none | 16 / 4420 | rust plus child blocks; Rust pin commands. |
| rust-u-k | `-s rust -u -k` | R | none | 16 / 4476 | rust-u plus child blocks. |
| swift-u | `-s swift -u` | S | swift-repo | 16 / 3832 | guidelines +5, build-release -3; `build.sh` 2501. |
| swift | `-s swift` | R | none | 16 / 3776 | swift-u minus utility delta. |
| swift-k | `-s swift -k` | R | none | 16 / 3836 | swift plus child blocks; Swift pin commands. |
| swift-u-k | `-s swift -u -k` | R | none | 16 / 3892 | swift-u plus child blocks. |
| go-child | `-s go -c` | S | child-repo | 4 / 3606 | Pointer `AGENTS.md` (8 lines), `build.sh` = parent's, `.gitignore`, `CHANGELOG.md`. |
| rust-child | `-s rust -c` | R | none | 4 / 3060 | Same pointer and CHANGELOG bytes; Rust `build.sh` and `.gitignore`. |
| swift-child | `-s swift -c` | R | none | 4 / 2535 | Same pointer and CHANGELOG bytes; Swift `build.sh` and `.gitignore`. |
| orphan | `-o` | S | none | 1 / 5 | `AGENTS.md` note only. |
| doc | `-f doc` | S | bits | 15 / 2632 | Own contract (539), `editing-*`, `release.md`, `build.sh` 1532; no utility or child text. |

Deltas, checked by `diff -r`:

- Utility (N to U), same text on all three stacks: `AGENTS.md` loses the one audit-request rule;
  `govna/development-guidelines.md` gains `## CLI Usage Formatting` (go-u lines 64-106);
  `govna/build-release.md` gains `## Independent Utility Versions` (go-u lines 41-54). `build.sh` is identical.
- Child (k): `AGENTS.md` gains `### Child Repositories` (go-u-k 419-438); `govna/development-cycle.md` gains
  the snapshot rule (line 18) and `## Child Repositories` (45-55); `govna/audit.md` gains the `manual-fix`
  row (42) and the `..` preserve rule (71); `govna/build-release.md` gains `## Child Releases` with the
  stack's pin commands (Go has four pin lines, Rust and Swift three). `build.sh` is identical.
- u+k equals u plus k exactly on all stacks. Govna's tests never render this combination
  (`internal/canon/canon_test.go:3183-3190`, `internal/audit/audit_test.go:568-583`, 10 profiles), so no test
  guards it. Today it holds.
- A child's `build.sh` is the parent stack's `build.sh`, byte for byte. That includes the child-building code.
- DOC differs from CODE in my functions only in `govna/audit.md` (no Product Direction move, the
  `editing-cycle.md` link) and in having no utility or child text.

### 06 Canon update detection

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 06.a | Loaded line names the canon version from `govna/metadata.txt` | go-u:AGENTS.md:73 | 12 CODE, DOC | Agent | None once no metadata is kept; identity line is 05 (batch 1) | `history.md` v0.72.0: version shows rules in force | missing | cut (version part) | none; line identity to batch 1 | `arch.md:318` |
| 06.b | Run `govna version` once per session, after the loaded line | AGENTS.md:74 | 12 CODE, DOC | Agent | Adopter runs stale canon unnoticed | `33b9d8d` AC68, canon v0.82.0; `arch.md:320` | missing | cut | Replaced by 06.f | `parle` AGENTS.md:149 forbids audit |
| 06.c | Ask the Director about the printed recommendation, at the end of the reply, before `Awaiting` | AGENTS.md:75 | 12 CODE, DOC | Agent | Recommendation ignored | `history.md` v0.93.0 | missing | cut | none | Embedded-canon coherence rule `internal/audit/audit.go:144` |
| 06.d | Binary compares metadata `canon_version` with embedded; runs `audit --check`; prints `recommend:` only when work exists; `suspended:` line; exit 0 | `cmd/govna/main.go:69-91,175-220`; README.md:311 | all adopted | Binary | Nothing for `gavel` | v0.93.0 | missing | cut | Govna keeps it | `parle` metadata v0.132.0 < v0.140.0, and audit would find work, so the line prints |
| 06.e | Binary `update:` line from module proxy, daily cache | `main.go:156-165,253-273`; README.md:309 | any | Binary | Director misses a `govna` upgrade | README | missing | cut | Govna keeps it | Not needed when the tool is not run |
| 06.f | Someone must bring each adopter up to the current canon | binary role of 06.b-d | all | Maintainer | Adopters drift silently from `gavel/canon/` | `arch.md:256` (diff visible in each repo) | missing (`upkeep.md:1-9`) | move | `gavel/upkeep.md`: "Copy each changed canon file to every adopter in the same change, or list the ones left behind." Trigger: a change under `canon/` (upkeep.md:3) | `parle` commit `05794c9` was a hand sync |

### 46 First-utility adoption trigger

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 46.a | Ask the Director to run `govna audit --with-utilities` before Implement of an AC that adds the first utility | go:AGENTS.md:261 (`### AC-First Workflow`) | go, go-k, rust, rust-k, swift, swift-k | Agent | First utility built without CLI and version rules | `46bdc9a` AC94, canon 0.104; v0.68.0: a bare entry point fails the build | missing | cut | Replaced by 46.d; no trigger needed | `build.sh` identical in N and U |
| 46.b | Utility detection: Go `cmd/*/main.go`; Rust `src/main.rs`, `src/bin/*`, `[[bin]]`; Swift `.executableTarget(` or `.executable(` | `internal/repository/repository.go:810-839` | CODE | Binary | Wrong profile rendered | v0.68.0 decision | missing | cut | none (no render in `gavel`) | v0.68.0 risk: Swift text match can miss |
| 46.c | `-u` on render and audit; audit adds `--with-utilities` to the AC's render commands | `internal/audit/audit.go:470,1546-1552,1773-1775` | CODE N | Binary | n/a | v0.68.0, v0.73.0 | missing | cut | none | |
| 46.d | Utility rules: `## CLI Usage Formatting`, `## Independent Utility Versions` | go-u:govna/development-guidelines.md:64-106; go-u:govna/build-release.md:41-54 | CODE U | Agent | Help/version format drifts; version rules unknown | v0.68.0 | partly: V:142-143 reach them in `parle` only | reword | Put both sections in every CODE copy of the docs; add "Apply this section when the repository has an installable utility." before 41. Trigger: V:142-143 doc pointers | CLI section scopes itself already (line 66) |
| 46.e | Accepted risk: a plain audit offers to remove the rules before the first utility | `arch.md:297`; v0.68.0 | CODE N | Director | n/a | v0.68.0 | n/a | cut | none; goes away with 46.d | |
| 46.f | Flag rule (short and long form) in every capable stack | go:AGENTS.md (flag block), asset `profile/utilities/flag-rules.md` | 12 CODE | Agent | Flags without short form | none found beyond asset | V:64 | keep | V:64 | Content owned by batch 3 |

### 61 Render, identify, compare, adopt, preserve, suspend, restore, remove

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 61.a | Render the selected file set; follow repo profile; no pre-clean; contained writes | README.md:285-295; `internal/render/render.go:17-116`; `internal/canon/canon.go:121-224` | all | Binary | No canonical source for copies | `22dd049` AC4 | missing | move | `gavel/canon/` masters are the source; copy by hand under 06.f | `next-steps.md` "Layout" |
| 61.b | Identify flavor and stack (metadata, manifests, `_config.yml`), refuse retired stacks | `internal/repository/repository.go:327-415` | all | Binary | n/a | AC4; Terraform retirement | missing | cut | none | |
| 61.c | `govna/metadata.txt` records version, type, stack | go-u:govna/audit.md:126; go-u:govna/metadata.txt | all full | Binary, agent (06.a) | `govna version`, render, apply --child lose input | AC4 | missing | cut | none; keep in adopters until step 7 (Q2) | `parle` copy stale (v0.132.0) |
| 61.d | `govna/canon-baseline.txt`: per-path hash, `full` or `before:<boundary>` | go-u:govna/canon-baseline.txt; `canon.go:539-563`; `audit.go:803-851` | all full | Binary; Rust `build.sh` | Audit cannot tell local edits from old canon | README.md:315 | missing | cut | none | Rust token works without it (`rust-u:build.sh:913-955` lists only Git-visible paths) |
| 61.e | Boundary headings split canon text from local text | go-u:govna/audit.md:46-55; `canon.go:55-60` | all full | Agent, binary | Hand copies overwrite local rules | AC4; `history.md` v0.50.0 | partly: V:92, V:146 (`AGENTS.md` only) | keep | Keep `## Project Practices` in the docs; upkeep rule in 61.j | `parle` docs keep the heading |
| 61.f | Classify each file (11 labels, incl. `force-sync`) | go-u:govna/audit.md:26-44; `audit.go:937-1010,548` | all | Binary | n/a | AC4 | missing | cut | none | |
| 61.g | `govna/preserve.txt` registry, strict schema | go-u:govna/audit.md:57-68; `audit.go:857-901` | all full (k adds `..` rule) | Binary, Director | n/a | AC4 | missing | cut | none | `parle` lists `CHANGELOG.md`, `README.md` |
| 61.h | `govna/repo-check.txt` standing command; Director authorizes edits | go-u:govna/audit.md:70-82 | all full | Binary, Director | n/a | README.md:233 | missing | cut | none | |
| 61.i | Immutable emitted stub `govna/ac<N>-audit-<v>.md` | go-u:govna/audit.md:84-86; `internal/emission/emission.go:24-133` | all full | Binary | n/a | `170ebf8` AC24 | missing | cut | none | |
| 61.j | Skip local rewrites of canon-owned text unless an AC declares divergence; pause on Instruction Style breaks | go-u:govna/audit.md:127-128 | all full | Agent | Local edits to canon text are lost at the next hand copy | `arch.md:365` | partly: V:91-92 | move | `upkeep.md`: "Copy canon text only above each boundary heading; keep the local text below it." Trigger: canon copy (06.f) | |
| 61.k | Apply: write, merge above boundary, keep README/CHANGELOG/arch/plan, conform plan.md, emit review AC, `git init` | README.md:192-223; `internal/apply/apply.go:109-353` | all | Binary | No way to adopt `gavel` in a new repo | AC4 | missing | move | `gavel` adoption checklist in `gavel/arch.md` (step 6). Trigger: Director asks to adopt | |
| 61.l | Suspend and resume `AGENTS.md` | README.md:263-283; `internal/suspend/` | all | Binary | n/a | `history.md` v0.96.0 | missing | cut | none | Works on V: needs `## Project Rules` only |
| 61.m | `govna rm`: guarded removal AC; `preserve.txt` last | README.md:247-261; `internal/remove/remove.go:31-140,525-573` | all | Binary | Leaving `gavel` lacks a plan | `22dd049` era | covered: V:90 | cut | V:90 (approval to delete) | |
| 61.n | Canon lives as committed files in each repo | `arch.md:253-275` | all | Director | Canon outside repo, unreviewed | `arch.md:259` decision | implicit (layout) | keep | `gavel/arch.md` (step 6) | `next-steps.md` "Layout" |
| 61.o | `govna/README.md`: index, link to `audit.md`, Govna background links | go-u:govna/README.md:1-13 | all full | Human | Dead link once `audit.md` goes | none found | missing | cut | none | `next-steps.md` step 3 notes |
| 61.p | Consumer README paragraph on `govna audit` | go-u:README.md:21 | all full | Human | Wrong claim | AC24 | missing | cut | none; README template owner (batch 1) | |
| 61.q | Retired `CLAUDE.md` link handling | README.md:223,237 | all | Binary | n/a | README | missing | cut | none | |

### 62 Emitted adoption ACs, migration, verification, baseline install

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 62.a | Integrated audit adoption only on an explicit `govna audit` request | go-u:AGENTS.md:186,434-436 | all full | Agent | n/a | `170ebf8` AC24 | missing | cut | none | `parle` AGENTS.md:149 |
| 62.b | Audit the AC at once; scratch authority: one system-temp dir; ends with Audit | AGENTS.md:437-440; govna/audit.md:88-103 | all full | Agent | n/a | `history.md` v0.51.0 | missing | cut | none | |
| 62.c | Pause on blockers; new emission for any AC change; no-edit Refine; PIV; stop before Implement | AGENTS.md:441-447 | all full | Agent | n/a | AC24 | missing | cut | none; PIV exception to batch 2 | |
| 62.d | Effective scope: routing targets, migration destinations, `preserve.txt`, CHANGELOG phrase | AGENTS.md:448-452 | all full | Agent | n/a | v0.68.0 | missing | cut | none | |
| 62.e | Follow `govna/audit.md` `## Adoption procedure` | AGENTS.md:453; govna/audit.md:130-161 | all full | Agent | n/a | AC24 | missing | cut | none | |
| 62.f | Routing outcomes: sync, preserve, named migration, delete; no restore | govna/audit.md:105-112 | all full | Director | n/a | README.md:233 | missing | cut | none | |
| 62.g | Protected region (boundary to EOF) unchanged after adoption, by SHA-256 | govna/audit.md:114-122; `arch.md:170-176`; `audit.go:1663-1668` | all full | Agent, binary | Hand copy damages local rules | `arch.md:170-176` | missing | move | Merged into the 61.j upkeep rule; check: `git diff` below the heading is empty | |
| 62.h | Install `canon-baseline.txt` last, only after all else passes | emitted AC only: `audit.go:1589`; govna/audit.md:68 (partial) | all full | Agent | n/a | v0.68.0 | missing | cut | none | |
| 62.i | Run the repository check after the file updates | govna/audit.md:150; `audit.go:1994-2025` | all full | Agent | Copied canon breaks the build | `arch.md:202-232` | covered: V:65-68 | keep | V:65-68 apply to a hand copy | |
| 62.j | Emitted-only duties (list below) | `audit.go:1418-1734,1764-1807` | all full | Agent | n/a | `arch.md:147-168`; v0.68.0 | missing | cut | none | |
| 62.k | Apply review AC: AT on `AGENTS.md` and `roles.md` hashes; local sections kept | `apply.go:708-737` | all | Agent | n/a | AC4 | missing | cut | none | |
| 62.l | Removal AC: keep-local choices before deleting `preserve.txt` | `remove.go:525-573` | all | Agent | n/a | README.md:255 | missing | cut | none | |
| 62.m | Conform legacy `plan.md`: spacing, Highest IE line from `git log` | govna/audit.md:142-147,149 | all full | Agent | Old adopter without the line | `history.md` v0.87.0 | missing | cut | Build checks layout; batch 3 confirms the git-log rule's home | `parle` plan.md:9 has the line |
| 62.n | Move `## Product Direction` from `plan.md` to `arch.md` | govna/audit.md:148 | CODE | Agent | n/a | README.md:221 | missing | cut | none; batch 3 | `parle` arch.md:245 done |
| 62.o | Rust `refresh-validation-token` after baseline-only adoption | rust-u:govna/build-release.md:33-34; rust-u:build.sh:995-1036 | Rust | Agent, build | n/a | AC130 era | missing | cut | none; batch 4 cuts the doc line | |

Emitted-AC duties that no rendered doc holds (62.j), from `internal/audit/audit.go`:

- Audit Review (1764-1807): use the executable that emitted the AC; match its marker; pass `--with-children`
  or `--with-utilities` to the render; render child files into a second scratch with
  `govna render --child --stack <S>`; one exact compare command per path, including a canon-zone compare
  above the exact boundary; keep every consumer file unchanged; ignore JSON diff fields.
- Adoption Instructions (1546-1616): confirm each selected file exists in the CODE render (parent and child
  renders separately); `Do not re-run govna audit as an implementation gate`; conform `plan.md`
  "after syncing `build.sh`"; for a build guide with no boundary, move local release mechanics below a new
  `## Project Practices` heading; install a replacement before routing its retired source; convert legacy
  CHANGELOG phrases into `govna/preserve.txt`, verify first, then remove them; the full baseline-last condition.
- Routing Decisions (1617-1643): fixed question forms; the repository-check question comes last.
- Migration findings (1645-1659): create `govna/metadata.txt` before the baseline; the baseline is the last update.
- Acceptance tests (1661-1730): protected-region SHA-256 per mixed file; conditional route checks; child
  CHANGELOG shape; bare-identifier checks; IE spacing with an exact shell check; retired-file and `CLAUDE.md`
  absence; repository-check tests in four forms; the baseline from the same render.
- Status (1730): exact `PENDING` text.
- Child apply AC (`internal/apply/apply.go:657-693`): run the child's `./build.sh` before the parent's next
  full build; follow-up work as a second AC in the same batch; move replaced child rules under `### <name>`.
- Parent Profile Update (`internal/emission/profile.go:24-62`): first child: do this section first;
  last child: do it after the orphan rewrite and the registry edit; replace only above the boundary;
  replace each updated file's baseline line after the file matches.
- Removal AC (`internal/remove/remove.go:295-333,525-573`): copy the orphan note; remove the registry line;
  delete `govna/preserve.txt` last.

### 63 Parent authority, child membership, child build, orphan

Profiles: P = the six `-k` profiles, K = the three child profiles, O = orphan. DOC has no children
(`audit.go:461-464` rejects `children.txt` in DOC). If the Director excludes children, every move below
becomes a cut with a restoration note (Q1).

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | `gavel` | Call | Destination and read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 63.a | Child rules apply when `govna/children.txt` declares a child | go-u-k:AGENTS.md:421 | P | Agent | Child work runs under single-repo rules | `5e8175e` AC73; v0.67.0 gating | missing | move | New parent-only `govna/children.md`; trigger line in V: "When `govna/children.txt` exists, read `govna/children.md` before work on a child." | `parent-repo` live |
| 63.b | A declared child in the AC's In Scope is primary scope, not ancillary | AGENTS.md:422 | P | Agent | Child edits treated as out of scope | AC73 | missing | move | `govna/children.md` | |
| 63.c | No bare-identifier allowance in child files or child commit messages | AGENTS.md:423 | P, K | Agent; build for files | IDs leak into a public child | v0.56.0 | missing | move | `govna/children.md` (messages); the build enforces files | `go-u:build.sh:2249-2251` |
| 63.d | Add each child as a writable session dir before editing; `--add-dir` forms | AGENTS.md:424-425; govna/development-cycle.md:52-53 | P | Agent | Edits fail or go to the wrong tree | AC73 | missing | move | `govna/children.md` | |
| 63.e | Change membership only through `govna apply --child` and `govna rm --child` | AGENTS.md:426 | P | Agent, binary | Half-made children | AC73 | missing | reword | `govna/children.md`: add or drop a child only in an AC; list the files copied (63.h) and the registry line | Binary refuses a `gavel` parent (D5 aside) |
| 63.f | Record a child's own rules under the parent's `## Project Rules` `### <child>` | AGENTS.md:427; `apply.go:609-612` | P | Agent | Child rules lost | AC73 | missing | move | `govna/children.md` | |
| 63.g | Child: separate repo, pinned, no roadmap; peer when it has its own roadmap or a second developing consumer | govna/development-cycle.md:47-49 | P | Director | Wrong governance shape | v0.50.0 decisions | missing | move | `govna/children.md` | |
| 63.h | Child holds pointer `AGENTS.md`, stack `build.sh`, `.gitignore`, `CHANGELOG.md` | govna/development-cycle.md:50; `canon.go:320-345` | P, K | Agent, binary | Child build or session breaks | v0.50.0 | missing | move | `govna/children.md` membership list; masters in `gavel/canon/child/` | |
| 63.i | A new child passes its own build before the parent's next full build | govna/development-cycle.md:51 | P | Agent | Parent build fails | v0.50.0 | n/a | cut | Build enforces (`go-u:build.sh:2131-2185`) and prints the recovery | |
| 63.j | Plan follow-up child work as a second AC in the apply-child batch | govna/development-cycle.md:52 | P | Agent | n/a | AC73 | missing | reword | `govna/children.md`: "Add the child in its own AC; plan child work as a second AC in the same batch." | |
| 63.k | Promote to peer: drop with `rm --child`, then adopt in the child | govna/development-cycle.md:55 | P | Agent | Child keeps a pointer after leaving | AC73 | missing | reword | `govna/children.md`: drop step (63.n), then copy the full `gavel` files into it | |
| 63.l | Pointer text is byte-exact; the first line is script input; it never names the parent | go-child:AGENTS.md:1-8; `canon.go:357-366` | K | Build, binary | Child loses its no-allowance scan, or exposes the parent | v0.50.0 ("pointer never names the parent") | missing | keep | `gavel/canon/child/AGENTS.md`, copied whole | Confirms known defect 8 and extends it to `IsChildAgentFile` |
| 63.m | Pointer session rules: stop when the session started here; open the parent's session; follow its contract | go-child:AGENTS.md:5-8 | K | Agent | Child edited under no contract | AC73 | missing | keep | Same master file | |
| 63.n | Orphan note: no contract applies; how to adopt | orphan:AGENTS.md:1-5 | O | Agent | Former child looks governed | v0.50.0 | missing | reword | `gavel/canon/child/orphan-AGENTS.md`; replace "Run `govna apply` here" with `gavel` adoption wording (61.k) | |
| 63.o | Parent full build runs each child's build first, only if `build.sh` matches; scoped build skips; missing child fails | `go-u:build.sh:2066-2237` (Rust 1676-1847, Swift 1168-1339) | P | Build | n/a (script kept whole) | v0.50.0, v0.52.0 | n/a | keep | `build.sh` | |
| 63.p | Child tooling stays equal to the parent's (audit force-syncs it) | go-u-k:govna/audit.md:42,71; `audit.go:1870-1940` | P | Binary | Parent full build fails after any `build.sh` update | v0.50.0 | missing | move | `upkeep.md` and `govna/children.md`: "Copy `build.sh` to every declared child in the same change." Trigger: a `build.sh` change in a parent | Build error text names `govna audit` (`go-u:build.sh:2173`) |
| 63.q | First or last child changes the parent profile via the AC's Parent Profile Update | `internal/emission/profile.go`; `arch.md:282` | P | Binary, agent | n/a | v0.67.0 | missing | cut | Hand step inside 63.e (add or remove `govna/children.md` and the trigger line) | |
| 63.r | DOC repositories have no children | `audit.go:461-464`; README.md:217 | DOC | Binary | n/a | v0.50.0 | n/a | cut | none | |
| 63.s | Record the same evidence identities for each in-scope child | go-u-k:govna/development-cycle.md:18 | P | Agent | Stale child evidence | AC73 | missing | passed on | Batch 2 (G5, 26/49) owns evidence | |
| 63.t | Suspend warns that child pointers are unchanged | `internal/suspend/suspend.go:311-312` | P | Binary | n/a | v0.96.0 | n/a | cut | none | |

Edge states for my functions:

- Empty repo: render and apply need `govna/metadata.txt`, a manifest, or `--flavor` (`repository.go:402`, `render.go:325`).
  In `gavel` the adopter copies files by hand (61.k). `govna version` stays quiet with no metadata.
- Library only: the N profile; with 46.d the utility sections are present but vacuous.
  The Rust library build failure is a known defect; detection (46.b) treats it as N correctly.
- First utility: no trigger under 46.d. The build checks version declarations in every profile.
- First child: the parent build fails at once until the child's build passes (63.i). The accepted gap
  "parent has a child but no child rules" (`arch.md:296`) goes away when the hand procedure adds both together.
- Last child: the registry keeps a header-only file. The build, audit, and apply all accept it.
- Missing child: full build fails with a clone hint; a scoped build skips children (`go-u:build.sh:2152-2156`).
- Promotion to peer: 63.k. `apply` replaces an unedited pointer or orphan note without warning (`canon.go:357`).

## 3. Machine-readable dependencies

`gavel` replacement column: what a `gavel` adopter has instead today.

| Dependency | Exact form | Writer | Reader | Failure behavior | `gavel` replacement |
|---|---|---|---|---|---|
| `govna/metadata.txt` | `schema_version = 1`, `canon_version = vX.Y.Z`, `repo_type = CODE\|DOC`, `code_stack = Go\|Rust\|Swift`; `key = value`; final newline; no duplicates | apply; adoption AC | `version` (`main.go:185-206`), render/audit/apply flavor, `apply --child` (parent adopted; child rejected if present), `rm` stack | Malformed: error before writes. Newer than embedded: audit error. Absent: `version` silent | None; `parle` copy says v0.132.0 |
| `govna/canon-baseline.txt` | `govna-canon-baseline-v1`, `canon_version = vX.Y.Z`, then sorted `<path>\t<full\|before:<boundary>>\t<sha256>`; excludes itself and `preserve.txt` | render; adoption AC (last) | audit (`audit.go:803-851`), apply AT1, Parent Profile AC, Rust `refresh-validation-token` (`rust-u:build.sh:1001-1023`) | Malformed: audit stops | None; `parle` copy v0.132.0 |
| `govna/preserve.txt` | `govna-preserve-v1`, then sorted unique repo paths; outside root only `../<child>/.gitignore` | Director via adoption AC | audit (strict), `rm`, `ChildProfileFiles` (loose: `TrimSpace`, no header check) | Malformed: audit stops | None; `parle` lists `CHANGELOG.md`, `README.md` |
| Force-sync paths | `AGENTS.md`, `govna/ac-template.md` | - | audit `audit.go:548` | Any difference syncs to canon, even when preserved | None: audit would replace `gavel` text |
| `govna/repo-check.txt` | `govna-repo-check-v1`, then one command, no backtick | Director | audit | Malformed: audit stops | None |
| `govna/children.txt` | `govna-children-v1`, then unique byte-sorted relative paths (leading `..` only), final newline | `apply --child`; `rm --child` AC | `build.sh` (full build, prep/release override checks), render/audit/apply/rm, suspend | Malformed: build, prep, and release stop | Hand edit (63.e); no rule yet |
| Boundary headings | Exact lines `## Project Rules` (`AGENTS.md`); `## Project Practices` (CODE `build-release.md`, `development-guidelines.md`; DOC `editing-guidelines.md`); CRLF accepted | canon | audit, apply merge, rm, suspend, `ChildProfileFiles`, baseline scope | Missing: apply replaces the whole file; audit asks; child commands stop | V:146 has `## Project Rules`; `parle` docs keep `## Project Practices` |
| Repository-check declarations | Exactly one `- Run \`./build.sh\` as the first validation command…` and one `- Use \`./build.sh\` for repository-wide …validation…` in `AGENTS.md` (go-u:AGENTS.md:525-526); DOC: exact sentence in `govna/release.md` | canon | audit `audit.go:1994-2025` | Absent: unresolved Director question in the AC | V has neither, so the question would always be asked |
| Adoption evidence | `AGENTS.md` plus `govna/ac-template.md`, `govna/release.md`, or `govna/build-release.md`, or CHANGELOG naming `govna apply`/`govna render` | - | audit, rm (`repository.go:467-491`) | Refuses | `gavel` adopters pass |
| Child pointer | Exact bytes of go-child:AGENTS.md (same on all stacks); first line `This repository is a Govna child repository.` | apply --child; audit force-sync | `build.sh` `_bare_id_is_child` regex `^This repository is a Govna child repository\.`; binary `IsChildAgentFile` exact match | Changed text: child gets parent allowances; apply warns about lost rules | None |
| Orphan note | Exact bytes of orphan:AGENTS.md | rm AC (copy of `render -o`) | `IsChildAgentFile` | Changed text: apply warns | None |
| Child tooling | Child `build.sh` byte-equal to parent's | apply --child; audit force-sync | parent `build.sh` `_build_children` (`cmp -s`) | Parent full build fails, text says run `govna audit` | None (63.p) |
| Emitted AC names | `govna/ac<N>-audit-v<canon>.md`, `ac<N>-govna-apply.md`, `ac<N>-govna-apply-child.md`, `ac<N>-govna-rm-v<canon>.md`, `ac<N>-govna-rm-child-<slug>-v<canon>.md` | binary | binary reuse and supersede | More than one match: refuse | n/a |
| Guarded marker | First line `<!-- audit: emitted-by govna executable vX with embedded canon vY sha256:<body hash> -->` (`govna-rm:` for removal) | binary | binary on rerun | Edited body: refuse to rerun | n/a |
| AC numbering | max of `govna/ac<N>-` files and `(?i)AC([0-9]+)` anywhere in `git log --all --pretty=%B`, plus 1 (`emission.go:17,138-166`) | - | binary | Gaps only (D2) | `gavel` uses the same `govna/ac<N>-<slug>.md` form |
| Utility detection | Go `cmd/*/main.go`; Rust `src/main.rs`, `src/bin/*`, `[[bin]]` line; Swift `.executableTarget(`/`.executable(` | - | render, audit, apply, rm | Wrong profile | n/a (46.d) |
| Flavor inference | metadata `repo_type`; else `go.mod`, `Cargo.toml`, `Package.swift`, `.terraform.lock.hcl`, `*.tf` against `_config.yml` | - | render, apply, audit, rm | Both or neither: error | n/a |
| Legacy CHANGELOG phrases | In the Unreleased row: `preserve <path>`, `do not sync <path>`, `intentional divergence: <path>`, `<path>: keep local` | humans | audit `audit.go:1124-1173` | Becomes a routing item | Avoid these phrases if step 7 keeps audit |
| Suspension state | `git rev-parse --git-path govna-suspended` | suspend | apply, audit, rm, version | Commands refuse | n/a |
| `govna version` output | `govna vX`; `Embedded governance-file version (canon version): vY`; `update: …`; `recommend: run govna audit (repository canon vA, installed vB)`; stderr `audit check: …`; exit 0 | binary | agent (06.b), Director | - | n/a |
| Audit exit status | 0 clean or written, 1 error, 2 usage, 3 check mode found work | binary | `version`, callers | - | n/a |
| Embedded coherence | Embedded `AGENTS.md` holds exactly one copy of 14 lines; `govna/audit.md` 4 lines; `govna/roles.md` names the release doc; `build.sh` holds `_prep_emit_package_report` | canon | audit (`audit.go:136-175,742-800`) | Audit refuses for every repo | Would fail if `gavel` became the embedded canon |
| Build recovery text | `remove it with govna rm --child`; `run govna audit here and apply its child updates` | Govna (`build.sh`) | Agent, Director | Points to forbidden commands in a `gavel` adopter | None; see Q5 |

## 4. Handoffs

Checked:

| Row | Result |
|---|---|
| 01, 05, 06, 61 (session identity, installed version, suspension, update recommendation) | Installed version and recommendation: cut (06.a-e); replaced by 06.f. Suspension works on V but is cut (61.l). Identity and precedence go to batch 1. |
| 46, 61, 62 (first utility, profile, adoption, interim drift) | All mine. Trigger cut; utility sections everywhere (46.d); interim-drift risk goes away (46.e). D1 found here. |
| 01, 16-23, 49, 61, 62 (immutable-plan exception, routing authority, scratch review, repo checks, baseline order) | Every adoption-only exception and scope rule is cut with 62. The repository check survives as V:65-68 (62.i). |
| 32, 33, 61, 62 (idea numbering, maxima, existing text, product direction) | Adoption-only copies cut (62.m, 62.n). `parle` already has the Highest IE line and moved direction. |
| 52, 61, 62 (Rust refresh after baseline-only change) | Refresh never applies in `gavel` (62.o). The Rust token does not need `canon-baseline.txt` to exist. |
| 35, 36, 59, 63 (identifier allowances, child recognition) | Child recognition: the build reads the pointer's first line; the binary matches the whole bytes (63.l). |
| 09, 12, 26, 35, 43, 50, 58-64 (child authority … recovery) | Authority and membership: 63.a-k. Release order, pins, overrides, recovery: batch 5. |

Passed on:

| To | What to check |
|---|---|
| Batch 1 | 06.a: is the `Govna <v> loaded.` line kept without a version? `README.md:21` and `govna/README.md` cuts (61.o, 61.p). Governed Sections and the boundary as function 01. DOC Session Entry lacks the `history.md` line (doc:AGENTS.md against go-u:AGENTS.md:82). |
| Batch 2 | PIV exception for emitted ACs (go-u:AGENTS.md:423) and effective-scope lines (449-452) lose their only use. Child snapshot rule 63.s. |
| Batch 3 | 46.d content of the two utility sections and the flag rule; the git-log Highest-IE rule (62.m) needs a home only for a `plan.md` without the line. |
| Batch 4 | Cut rust-u:govna/build-release.md:33-34 (62.o); confirm the Rust token with no `canon-baseline.txt`. Every stack's child-build code is identical in parent and child copies. |
| Batch 5 | Child release (`go-u-k:AGENTS.md:428-437`, `## Child Releases`). D4. Q5 build recovery text. Header-only `children.txt` after the last child. |
| Scenario reviewer | First child, last child, peer promotion, and a parent `build.sh` change, all without the binary (63.e, 63.p). A `version` run in `parle` (06.d). |

## 5. Script and binary defects

| ID | Severity | Where | Defect | Confirmed |
|---|---|---|---|---|
| D1 | Low | `internal/apply/apply.go:580`; `internal/remove/remove.go:240` | `apply --child` (first child) and `rm --child` (last child) render the parent with `Utilities: HasUtility(...)` only. A parent that adopted the utility rules through `audit --with-utilities` before its first utility differs in `AGENTS.md` and `build-release.md`, so `ChildProfileFiles` stops with "differs from this executable's Govna files … run govna audit". A plain audit then offers to remove the utility rules. `--child` takes no `-u`. No test covers it. | By reading code |
| D2 | Low | `internal/emission/emission.go:17,161-166` | AC numbering takes `(?i)AC([0-9]+)` anywhere in every commit message, so "MAC12" or "mac2" raise the next number. It only causes gaps. It extends the known prep `MAC12` defect to the binary. | By reading code |
| D3 | Low | go-u:govna/audit.md:134 | "Render canon … using `govna render <scratch>`" omits `--with-utilities`, which the emitted AC requires after a forced-utility audit (`audit.go:1546-1552`). An agent that follows the doc gets a render without the utility sections. | By reading code and render |
| D4 | Low | rust-k and swift-k:govna/build-release.md (`## Child Releases`); asset `profile/children/build-release.md` | Rust and Swift parents get "List every `go.mod` change beyond the child pin lines in a Go parent's Package completion report." | By render diff |
| D5 | Low | `internal/repository/repository.go:770-781` against `internal/audit/audit.go:548` | `ChildProfileFiles` keeps a profile file listed in `preserve.txt`, including `AGENTS.md`. Audit force-syncs `AGENTS.md` even when preserved. The commands disagree. It also parses `preserve.txt` loosely (no header check, `TrimSpace`). | By reading code |

Known defects: I confirm known defect 8 (the child pointer is script input) and extend it: the binary
also matches the pointer's and the orphan note's exact bytes (`internal/canon/canon.go:357-366`).
Known finding 13 (the u+k combination is untested) holds; my renders show no defect from it today.

## 6. Questions for the Director

1. Does `gavel` cover parents and children? `parent-repo` and `child-repo` are live.
   Recommendation: yes, as one parent-only `govna/children.md` plus one trigger line in `AGENTS.md`,
   and child master files under `gavel/canon/child/`.
   If not, record the exclusion, its scope, and restoration notes, as the grouping review asks.
2. Do the three `.txt` control files stay in `gavel` adopters until step 7?
   Recommendation: keep them until step 7 decides binary compatibility; they do not affect the build.
   Accept the stale `recommend:` line in `parle` until then, or delete `govna/metadata.txt` to silence it.
3. How does a `gavel` parent add or drop a child? The binary refuses one (call 1 in the summary).
   Recommendation: a hand procedure in `govna/children.md`, done inside an AC.
4. Does a `gavel` adopter need a canon version stamp, since `metadata.txt` no longer tracks it?
   Recommendation: no stamp; the 06.f upkeep rule propagates each change, or lists the adopters it left behind.
5. `build.sh` recovery text names `govna audit` and `govna rm --child` (`go-u:build.sh:2154,2158,2173`).
   Govna owns the script. Recommendation: raise it in Govna only if step 7 makes `gavel` Govna's canon.

## 7. Evidence limits

- I ran only `govna render`. I did not run audit, apply, rm, suspend, or version in any repo,
  so the audit results for `parle` and the D1 and D5 behavior come from reading the code.
- I read `audit.go`, `apply.go`, `remove.go`, `emission/*.go`, `canon.go`, `render.go`, and the `repository.go`
  parts I cite. I skimmed `suspend.go` and did not read `update.go` or most of the tests.
- I assumed the installed v0.104.0 binary matches HEAD source. Its version string and embedded canon v0.140.0
  agree, and its renders match the supplied ones.
- I did not check `parent-repo` or `child-repo` files against their renders. Adopter profiles come from
  `metadata.txt`, `children.txt`, and the utility manifests only.
- `history.md` starts at v0.48.0. Reasons for the baseline, preserve registry, and immutable stub date from
  the bootstrap (`c869012`, `22dd049`) and earlier `governa` work. I found no incident record for them.
- No Rust adopter exists, so Rust rows have only render evidence.
