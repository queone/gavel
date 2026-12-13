# What the three proof releases did not test

13 December 2026

| Question | Result | Limit |
|---|---|---|
| Can a documentation-only project (DOC) follow the agreement? | Three cases match the written rules. The after-publication case depends on earlier automated coverage. | There is no DOC build script here. No site or release ran. |
| Does a serious finding at the limit stop the review? | Yes under the current rules, after two rounds for a plan or three for a change. | The agent must stop. A rule in the tool's guide cannot prove the agent will obey it. |
| Does `gavel` cover all 64 Govna jobs? | No. Eight jobs retain their main outcome, five use a different process, 46 retain only part and five have no equivalent. | These are source comparisons. The jobs vary in size and importance. |

The three releases recorded in [history](../history.md) proved ordinary work.
This report adds manual walkthroughs and a source comparison. It makes no replacement decision.

## What I checked

- `gavel` at `3600786611c944f69c2ff4cad2fbbf28c1859151`. The only local change at the start
  was the untracked written change plan (AC), `govna/ac4-proof-checks.md`. No master differed.
- Govna at `7de784adb81413e4d942e11fb948ef5378e75dc9`, shared file set (canon) version
  `0.140.0`. This matches [the archived baseline](reviews/batch-1.md).
  I read files at that commit with `git show` and `git ls-tree`. I did not generate a new project.
- I ran `parle version` (v0.27.0) and read `parle guide`. The examples below are simulated.
  The [earlier trial log](log.md) describes stops under earlier rules. Those are historical examples.
- The Director is the person making decisions. The agent carries out approved work.
  The later live session will check which instructions actually load.
- In comparing rows I used the inventory's Functions section only. Its later coverage table
  describes a previous version. The count check compared each sorted list of IDs with 01 to 64
  and checked both source cells, the job, the result and the explanation.

## DOC walkthroughs

Expected outcomes come from [cases D1 through D4](reviews/scenarios.md#doc).
I applied [the DOC agreement](../canon/doc/AGENTS.md), [editing guide](../canon/doc/govna/editing-guidelines.md)
and [shared template](../canon/govna/ac-template.md). The example project puts a local link check
under Project Rules. The DOC master leaves that section empty. Without a local check
the agreement names no command to run. The sample content already has an index. No new site structure is needed for D1.

**D1. Add a short entry.** The Director supplies the text and requests a new entry and index link.
Expect the DOC rules, local checks and no code build. Under Plan and Changes, this bounded edit
can proceed directly. Update the entry and index, verify both references and run the local check.
If it fails, the edit remains unverified. No automatic review or `--markdown` command applies.
This matches the case. A change to the site structure would require a plan instead.

**D2. Repair a link before publication.** A proposed navigation change points to
`guide.md#arrival`, but the heading is now `Arrivals`. Expect a same-pass repair.
Site structure requires a plan. Search the project's plan, review the proposed change and wait for
`Implement`, the Director's approval. Under Cross-References And Links, search for all affected
references, correct the target to `guide.md#arrivals`, verify the heading and run the local check.
Report the stale link and its fix in review. Editing approval alone cannot authorize publication
(Approvals And Git). This matches the case.

**D3. Prepare another release on 18 November 2026.** The project uses dates and already has
`v26.11.18a`. Expect `v26.11.18b`. Release lines 81-98 give that result and require the
`main` branch, batch and message checks, then `fit` and preparation. `Package` requests preparation
only. The printed example uses a numeric version, so a reader must substitute the dated tag.
The date rule matches. Neither command can be verified with the DOC files in this tree.

**D4. Check the public page after publishing.** Expect the Director to see the outstanding check
before preparation removes the plan. Assume an automated test already checks the generated
navigation target before release. In the shared template's Acceptance Tests section, label a
second check `[Manual] [Post-release verification]` and ask the Director to open the public index
and follow the link to Arrivals. Without the automated coverage the template disallows that timing.
Review lists the manual check. Release lines 92-93 require the earlier test to pass and the agent
to report the later check before preparation. No code history file is required. This matches D4 only in the covered case.
Without that automated test, the same public-only check has no permitted after-release label
and cannot pass before publication. The agent must flag this gap before release. A local link
check counts only if it covers the same behavior. The bare DOC master provides no such test.

Govna's DOC release guide lines 37 and 45 allow a later check but also demand that every test
pass before preparation. In contrast, the current DOC agreement gates only before-release tests.
That resolves the contradictory timing rule, but the shared template still requires coverage.
The report is the handoff. The DOC agreement does not promise a permanent test record.

## Review stop walkthroughs

Both agreements refer to `parle guide` in Consultation. Its Handling the answer section limits
each automatic exchange. A High is a finding such as lost data, an exposed secret or a broken
promise of the plan. The examples use one fictional reviewer and sample elapsed times.

| Input | Expected | Result from the rules |
|---|---|---|
| First reply has one Medium, no High | Report after one round | Address it, report and close. No second round, even if the agent made edits. |
| First reply has a High | A follow-up is allowed | Send a revision or ask for clarification within the limit. A High permits another round without requiring one. |
| Plan round two or change round three has no High | Finish without a request for another round | Report findings and dispositions and close. The normal plan or change stop still applies. |
| Final reply still has a High | Ask whether to continue and stop | Both sample reports below stop. No additional ask follows automatically. |
| After closing, the Director sends `consult` | One new exchange | Consultation grants one exchange on the work in question. Closing the old one grants none. |

**Plan example.** Round one finds that the plan would overwrite local notes. A revised plan
saves the notes but round two finds that an empty backup can still replace them.
The resulting report would read as follows.

> Reviewer A found 1 High, 0 Medium and 0 Low in 2m10s.
>
> High, plan section 2. The backup step still permits an empty file to overwrite local notes. Open.
>
> 1. I recommend keeping the original when the backup is empty. Test that the original stays intact.
>
> Should I continue the review with that correction?
>
> Awaiting Implement.

The last line is the required plan sign-off. Under Plan, a bare `Implement` approves the
recommendation. Record it and its test first. It grants no extra review. Roles line 10 still
requires the agent to stop and ask before any action that would lose data. Neither the sign-off
nor the command makes an unsafe overwrite acceptable.

**Change example.** Round one finds lost notes on save. Round two finds the same fault
on retry. In round three, retry still loses notes and the warning omits the filename.

> Reviewer A found 1 High, 1 Medium and 0 Low in 3m20s.
>
> High, save.go line 42. The normal save is fixed. Retry still overwrites local notes. Open.
>
> Medium, save.go line 45. The warning still omits the filename. Open.
>
> 1. I recommend continuing the review before any release. Should I continue?

The change is unfinished. The rule to end a finished report with a batch and `Package` or `rel`
does not apply yet. Release lines 90-96 in the code agreement block release with an open
Director decision or a failed required check. The DOC agreement has the same stop at line 92.

In both cases the agent reports, closes with `parle end` and waits. No implementation or release
follows from a review request. The tool's exchange limit (exit status 3) is separate from the
round limits. Clearing tool state cannot authorize another exchange.

## Job comparison

The [inventory](function-inventory-codex.md#functions) defines the 64 jobs.
I used the [job map](job-map.md) to locate evidence, then checked the source.
A job can contain several requirements. The result covers the whole job across applicable projects.

| Result | Count | Meaning |
|---|---:|---|
| Same | 3 | The same main requirement remains in place. |
| Moved | 5 | Another rule, guide or tool carries the main requirement. |
| Changed | 5 | A recorded choice replaces the original process. |
| Partial | 46 | At least one part or project type lacks equivalent coverage, even if deliberate. |
| Missing | 5 | No equivalent for the central job in the shared files or tools here. |
| Unclear | 0 | Source evidence did not suffice to classify the job. |

The missing jobs are 06 (installed updates), 12 (separate repository obligations), 37 (identity
mapping), 39 (external data freshness and reconciliation) and 62 (controlled adoption).
Each Partial or Missing row names the difference. These are differences from Govna, not proposed
new rules. In particular, the recorded decisions deliberately leave several jobs to projects.
No claim about a live run follows from a source match.

### Which differences were deliberate?

The following groups account for each of the 51 Partial or Missing rows once.
A recorded choice explains the named part only. It does not mean the Director accepted every
difference in that row. Stop numbers refer to the [decision record](../next-steps.md#step-3-decisions-walking-trialjob-mapmd-the-director).
Group names such as G1 refer to [the recorded assignments](step3-result.md#where-each-job-lives).

- **Five missing jobs have a recorded reason.** Hand copies defer 06 (G15a, stop 7).
  Stop 1 explicitly omitted 12 despite its assignment to Roles and approvals in G1.
  Stop 3 removed general engineering advice, including 37 and 39 (G10a).
  Ordinary plans replaced the adoption plan in 62 (G15b).
- **Seventeen partial jobs have a documented choice for at least one difference.**
  Stops 4 and 7 use manual copying for 01 and 61. Stop 2 narrows 14 and 22.
  Stop 4 omits a memory rule for 30. Stop 5 changes 31 and 32.
  Stop 6a drops the path scan for 36. Stops 2 and 3 narrow 38, 43, 45, 47 and 49.
  Stop 8 removes editorial detail in 48 and uses manual child changes in 63.
  Stops 5 and 6b cut scoped builds and the idea sweep in 50 and 56.
- **Nine partial jobs need scripts still deferred in [the plan](../plan.md).**
  These are 42, 51, 52, 53, 55, 57, 58, 59 and 64. The written guidance alone
  cannot demonstrate execution. Other rows also mention missing scripts when relevant.
- **Twenty partial jobs need closer comparison.** For 02, 05, 07, 08, 09, 10, 11, 13,
  15, 17, 21, 23, 25, 26, 29, 35, 41, 44, 54 and 60, I found no decision that clearly
  accounts for the full difference. A proposal in the job map alone does not settle a choice.

### Reading the evidence

Numbers after a source are source lines at the recorded revisions. A heading or function name
locates other entries. Read paths from the root of the project in that column.

- Govna's `internal/render/render.go` (`Run`, `runChildFiles`) selects the project type, language,
  children and utilities. `internal/canon/canon.go` (`Render`, `profileValues`, `RenderChild`,
  `RenderOrphan`) selects the files. DOC replaces the base agreement. Code adds language files.
  Utility projects get extra rules. Other code projects get the first-utility audit request.
  Parents get the child rules and their language's pin commands.
- Govna paths below start at `internal/canon/assets/` unless they begin with `internal/`.
  A is `base/AGENTS.md.tmpl`. D is `overlays/doc/files/AGENTS.md.tmpl`.
  Code and DOC file templates live in `overlays/code/files/` and `overlays/doc/files/`.
  Within their `govna/` folders, roles, audit and template mean `roles.md.tmpl`,
  `audit.md.tmpl` and `ac-template.md.tmpl`. Cycles means `development-cycle.md.tmpl`
  for code and `editing-cycle.md.tmpl` for DOC. Code build-release and DOC release mean
  `build-release.md.tmpl` and `release.md.tmpl` there. L and E are the code development
  and DOC editing guides, `development-guidelines.md.tmpl` and `editing-guidelines.md.tmpl`.
  Profile fragments use `.md`. Go, Rust and Swift point to `overlays/code/stacks/<language>/build.sh.tmpl`
  with lowercase language names. DOC prep is in `overlays/doc/files/build.sh.tmpl`.
- In `gavel`, C and D are `canon/AGENTS.md` and `canon/doc/AGENTS.md`.
  T is `canon/govna/ac-template.md`. B is `canon/govna/build-release.md` with the Rust
  replacement under `canon/stacks/rust/govna/`. L is `canon/govna/development-guidelines.md`
  or its Rust and Swift replacements under `canon/stacks/<language>/govna/`.
  E is `canon/doc/govna/editing-guidelines.md`. Children means `canon/govna/children.md`.
  Child and orphan agreements live in `canon/child/` and `canon/orphan/`.
  Starters live under `canon/starters/` and `canon/doc/starters/`.
- Go in the right column means `canon/stacks/go/build.sh`. Named tests are source evidence
  in `buildtest/`. P means the installed `parle guide`. The absent Rust, Swift and DOC scripts
  affect every row that calls for their execution. No scripts from Govna were counted as local.
- H1, H2 and H3 point to [history](../history.md). H1 is the v0.4.0 decision to keep personal
  style with the agent. H2 covers the eight [decision stops](../next-steps.md#step-3-decisions-walking-trialjob-mapmd-the-director)
  on 12 December, including the procedure cuts, profile choices and manual copying.
  The [recorded assignments](step3-result.md#where-each-job-lives) explain replacement of the
  separate Ratify acceptance phase (G4), the approval gate (G6b) and manual adoption (G15b).
  H3 is the v0.6.0 decision to keep automatic plan review.

### Authority and review

| ID | Job | Govna source | `gavel` source | Result | Evidence and difference |
|---|---|---|---|---|---|
| 01 | Governing rules and local text | A/D 3, canon.go Boundary | C/D Project Rules, upkeep copying | Partial | The boundary survives. Copying the shared part by hand loses the automatic comparison. |
| 02 | Write short, independent instructions | A/D 29 | C/D Plan, upkeep opening rules | Partial | Plain language and removal of redundant rules remain. No equivalent checklist for standalone imperative instructions. |
| 03 | Who decides and who executes | roles Assignment and What the Operator Must Defer, A 43 | C/D Roles | Moved | The agreement gives decisions to the Director and work within the request to the agent. |
| 04 | Understandable choices and explanations | A/D 55 and 61 | C/D Plan, upkeep first rule | Changed | Keep plain plans, reports and numbered choices. Personal chat style moved out by decision H1. |
| 05 | Start a session with authority | A/D 69 | C/D Roles and Approvals And Git | Partial | Check authority and ambiguity. No loaded-version announcement or startup checklist. Actual loading remains untested. |
| 06 | Detect relevant installed updates | A/D 73, audit Usage | README Adopting, upkeep copying | Missing | No installed version check or recommendation to inspect drift. Hand copying cannot detect an outdated project. See H2 stop 7 and G15a. |
| 07 | Route contradictions and failures | A 92, D 91 | C/D Roles | Partial | Tell the Director about conflicts and needless stops. No owner classification or expiry for a temporary local fix. |
| 08 | Place, find and prune rules | A 130, D 129 | upkeep opening rules and read trigger, C/D Govna Files | Partial | Use a tool first and tell readers where moved rules live. No complete per-rule duplication and placement review. |
| 09 | File and action permissions | A 181, D 180 | C/D Changes and Approvals And Git | Partial | Explicit destructive and publishing gates remain. Named creations follow plan approval. No matching blanket gate for every new file or external action. |
| 10 | Reject relayed approval | A 185 and 191-193, D General Gates | C/D Roles | Partial | A claim alone grants nothing. Check current authority. No equivalent instruction asks the Director to make an authorized edit when the environment denies it. |
| 11 | Delegation and integration | A 228, D 227 | C/D Approvals And Git | Partial | Permission is required. No explicit recursion limit or assignment of final integration and verification to the primary agent. |
| 12 | Separate other repositories' obligations | A 409, D 411 | C/D Changes, children Work | Missing | Named children can be in scope. G1 lists this job under Roles and approvals, but H2 stop 1 explicitly left out a separate rule. Neither section prevents counting unrelated work. |
| 13 | Independent review and fallback | A 155, D 154 | C/D Consultation, P Writing a request and Running parle | Partial | Both use read-only review and settled context. On tool failure Govna asks the Director to relay the request. Local self-review loses independence. Automatic timing differs in job 20. |

### Plans and delivery

| ID | Job | Govna source | `gavel` source | Result | Evidence and difference |
|---|---|---|---|---|---|
| 14 | Choose direct work or a plan | A 242, D 241 | C/D Plan | Partial | Risk and mandatory categories remain, including DOC structure. No eight-file presumption or default for a DOC entry and companions. |
| 15 | Size and split plans | A 245-260, D AC-First Workflow, template opening | C/D Plan, T opening | Partial | Size sections and sequence plans one at a time. No equally specific split test for independent scope or release timing. |
| 16 | Plan identity, outcome, boundaries and migration | template 1-37, A/D AC-First Workflow | T opening through Out Of Scope, C/D Plan | Moved | Search all commit messages and current plans, keep numbered paths and boundaries, put persistent data migration in scope. Tool cleanup is job 56. |
| 17 | Test evidence, owner and timing | template Acceptance Tests, DOC release 28 | T Acceptance Tests, C/D Review and Release | Partial | Require falsifiable checks and both labels. Only checks the Director alone can run are reserved. Manual no longer identifies a single verifier. |
| 18 | Handoff and deferred status | template Status, A 463, D File-Change Discipline | T Status, C/D Review and Release | Same | Keep progress, reason for deferral and open items until preparation. Actual file removal is checked separately in job 56. |
| 19 | Active plan and phase gates | A 262 and 358, D 263 and 359 | C/D Plan, Review and Release | Changed | One plan at a time. Implement approves work and the change report stops for review. No separate Ratify command. See H2. |
| 20 | Challenge plans before editing the product | A 270-286 and 155, D Four-Phase Workflow | C/D Plan and Consultation, P Reviewing a plan | Changed | Automatic review of a copy followed by corrections and choices replaces the separate Audit and Refine steps. See H3. |
| 21 | Verify settled decisions before work | A 419, D 421 | C/D Plan | Partial | Record decisions and align tests before starting. No verbatim check, instruction audit or clean checklist report. |
| 22 | Supporting edits beyond listed paths | A 202, D 201 | C/D Changes | Partial | Tests and exact documentation follow the change. Other omitted paths require a stop even for mechanical production edits. |
| 23 | Missed paths and resumption | A 287-310, D Four-Phase Workflow | C/D Changes and Review | Partial | Fix in scope and ask before expanding. No detailed route back after bounded corrections or decision changes. |
| 24 | Preserve local work and related references | A 455, D 457, L 64, E 41 | C/D Changes, E Cross-References And Links | Same | Preserve unrelated changes, include tests and affected docs together, search DOC references on moves. |
| 25 | Check each promise and side effect | A 311, D Four-Phase Workflow, cycles Closure Audit | C/D Review and Consultation | Partial | Review the plan and diff against the Summary and effects. No explicit verification map for every implementation path. |
| 26 | Know when evidence expires | cycles Implement Evidence Snapshot, A Build Verification | C Changes and Release, D Changes | Partial | Code limits reuse after a full build and DOC uses project checks. Neither records the full input, tool and environment identities. |
| 27 | Final acceptance and revalidation | A 325, D Four-Phase Workflow | C/D Review, Changes and Release | Changed | Fix and check defects, then pause for the Director. Acceptance attaches to the release request. No separate Ratify pass. See H2. |
| 28 | Findings and dispositions | A 475, D 476, roles Review and verification | C/D Review, P Handling the answer | Moved | The report covers severity, deviations, unrun checks and risks. The tool guide adds counts and the disposition of each finding. |
| 29 | Independent self-check | roles Required Self-review | C/D Review and Consultation | Partial | Report evidence gaps and self-review on failure. No general reread and adversarial self-check list when external review succeeds. |
| 30 | Keep behavior decisions with their owner | A 472, D File-Change Discipline | C/D Changes, C Release, B Release History Format | Partial | Update docs and keep code release decisions. No explicit bar on substituting memory or session notes for the owning rule. |

### Records and project practices

| ID | Job | Govna source | `gavel` source | Result | Evidence and difference |
|---|---|---|---|---|---|
| 31 | Ideas, priority and deferral reasons | A 466, cycles Notes | C/D Roles and Review, plan starters | Partial | Director controls priority and additions. Deferred items have a place but need no recorded reason. See H2. |
| 32 | Stable idea numbers, layout and links | cycles Notes, build-scan/plan-check.sh _plan_scan | plan starters, Go _plan_scan, scan tests | Partial | Both starters keep a high mark. Only DOC explains how to number a new item. Go checks the high mark and layout. No active plan pointers by H2. No other stack checker here. |
| 33 | Product, audience, architecture and direction | code README and arch templates, DOC README and plan templates | starters README Why, arch Data And Control Flow and Product Direction, DOC plan Content Direction | Moved | Code starters carry architecture and direction. DOC starters describe audience and editorial direction. The architecture guide here shows the workflow. |
| 34 | Release history and prior decisions | A 548 and 560, code build-release 77 | C Plan and Release, B Release History Format | Same | Code searches history before planning and records reasons and checks due after release. DOC has no such history duty. |
| 35 | Keep temporary identifiers out of durable work | A 571, D 530, Go 1096, build-scan/bare-id-scan.sh | Go _bare_id_scan and _lint_test_naming, children Work | Partial | Go scans selected Markdown and tests. No equivalent general prose and error rule, Part coverage or other stack scanners. |
| 36 | Portable paths and ignored files | A 468, D File-Change Discipline, stack-ignores, DOC .gitignore | C/D Changes, stack ignores and DOC starters, children Add Or Drop | Partial | Relative paths and ignore starters remain. No required staged path scan. The child receives starters only where missing. |
| 37 | Internal keys and external identities | L 8 | L Go, Rust and Swift Practices, arch Architecture Notes | Missing | No general key policy, index or explicit mapping between external systems. See H2, stop 3. |
| 38 | Migrate schemas and check references | L 16, template Migration findings | C Plan, T In Scope | Partial | Version persistent changes, migrate and test old data. Explicit failure without migration and foreign key audit are absent. |
| 39 | External data, precedence and freshness | L 24 | C Plan, L Testing Expectations | Missing | A plan for integrations does not require boundary checks, conflict precedence, cache expiry or stale data handling. See H2. |
| 40 | Propagate generated changes and keep scripts standalone | L 32, code build-release 9 | L Generated Artifact Propagation, upkeep copying and script rules | Moved | All three guides cover source and copies. The maintainer keeps the script self-contained and copies it to adopters. |
| 41 | Validation and actionable errors | A 567, L 40 | L Testing Expectations, Go _validate_release_message and _recovery_error | Partial | Specific build failures have remedies. No equivalent project-wide rule for boundaries, context and recovery. |
| 42 | Test new functions and error paths | L 51, Go build_run, Rust _build_all_phases, Swift _build_pipeline | C Changes and Review, L Testing Expectations, Go build_run | Partial | All code guides require coverage and disclosure. Only Go has a runner here. See TestGoBuildOffline. |
| 43 | Dependency pins and imports | A 541, L 57, stack-guidelines | C Plan, L stack practices, Go _pin_go_toolchain | Partial | Go couples tool pins and checks renamed imports. Rust tracks application locks. Swift tracks configuration. Explicit pin reasons and other stack runners are absent. |
| 44 | Code conventions and public interfaces | A 583, stack-guidelines | L stack practices, Go build_run | Partial | Go documents exported shared functions. Rust covers public items and unsafe blocks. Swift covers public interfaces. General conventions and non-Go formatting checks are narrower. |

### Utilities, editing and builds

| ID | Job | Govna source | `gavel` source | Result | Evidence and difference |
|---|---|---|---|---|---|
| 45 | Command flags, help, colors and usage examples | A 585, profile/utilities flag-rules and development-guidelines, Go 740 | L CLI Usage Formatting, Go _validate_utility_help_output | Partial | All code guides retain flags, layout, color and usage. Some rendering detail was cut. Only Go probes help here. See TestHelpProbeRejectsEachDefect. |
| 46 | First installable command | profile/utilities/audit-request-rule, canon.go profileValues | L CLI Usage Formatting, Go build_run | Changed | All code projects already get the guide. Go discovers commands. No first-command audit is needed to install extra rules. See H2. |
| 47 | Utility versions and output | profile/utilities/build-release, Go 665 and 1645, Rust 624, Swift 662 | L stack practices, Go _extract_program_version and _validate_utility_version_output | Partial | Go checks literals and compiled output. Prep sets the primary or sole version without compiling. Rust has declaration rules only here. Swift has no independent version policy by H2. |
| 48 | Editorial structure, terms, links and publication | E 7-46, D Review Style | E Cross-References And Links, D Roles and Changes | Partial | Retain link and reference checks and editorial authority. Structural, terminology and formatting prescriptions were reduced. See H2 and case D2. |
| 49 | Validation command and diagnostics | A 518, D 524, code build-release Minimum Validation | C/D Changes, B Build and Test Rules | Partial | Code distinguishes full and Markdown checks. DOC uses project checks. Diagnostic restrictions and external output paths are narrower. Only Go has a script. |
| 50 | Full, scoped and early builds | Go 225 and 264, Rust 680-786, Swift 242 and 662 | Go build_run and _no_package, TestNoPackageBuild, children Work | Partial | Go supports full and early builds including children. Single-target builds were cut by H2. Rust and Swift scripts are absent. |
| 51 | Build isolation and safe installation | Go 848-965, Rust 112-341, Swift 266-372 and 587 | Go _sandbox_build_setup and _install_validated_utility, sandbox tests | Partial | Go isolates outputs and stages installs for utilities. No corresponding Rust or Swift runner for standalone or child repositories. |
| 52 | Reuse and refresh Rust build evidence | Rust 896-1063, profile/rust/build-release-token | Rust B Pre-Release Checklist | Partial | The guide accepts a token or a full build. No executable token check or refresh after a baseline change. |

### Release and adoption

| ID | Job | Govna source | `gavel` source | Result | Evidence and difference |
|---|---|---|---|---|---|
| 53 | Release scheme and class | A 541, D 519, DOC release 46, build-scan/release-core.sh _prep_release_class | C/D Release, Go _prep_release_class and _is_strict_stable_semver, children Release | Partial | Rules select version classes and DOC dates. Go checks syntax and prints the class. The agent checks order. Other scripts are absent. |
| 54 | Complete batch and message fit | A 347, D Four-Phase Workflow, build-scan/release-core.sh fit_main | C/D Release, B Pre-Release Checklist, Go _validate_release_message | Partial | Agent matches batch and message. Go prep checks length and named plans, without a separate fit command. Other stacks require fit but lack scripts. See H2. |
| 55 | Message, targets and changelog | Go _prep_run_inner, Rust _prep_apply, Swift _prep_apply, DOC prep_run, build-scan/changelog.sh | Go _prep_run_inner and _changelog_prep_check, B CHANGELOG Conventions, D Release | Partial | Go validates and inserts the row, including child releases. Other stacks have instructions only. See TestPrepChangelogChecks. |
| 56 | Remove plans, update ideas and verify edits | build-scan/ac-cleanup.sh _prep_sweep_plan and release-core.sh _prep_plan_verify | C/D Release, Go _prep_delete_ac_files and _prep_plan_verify | Partial | Go removes selected plans and checks planned paths. The agent removes shipped ideas by H2. No pointer sweep, identical replay of writes or other stack prep. |
| 57 | Build, version and install on release | Go _release_compile_validate_install, Rust _prep_apply, Swift _prep_apply | Go _release_compile_validate_install and _validate_binary_provenance, L stack practices | Partial | Go builds committed commands and verifies versions before install. Libraries release from tags. No Rust or Swift execution, including children. |
| 58 | Separate preparation and release authority | A 394, D 396, build-scan/release-core.sh _release_core_run | C/D Release, children Release, Go _release_core_run | Partial | Package prepares and pauses. A release request grants one run. Go has a confirmation prompt and an approved bypass. Other runners cannot be checked here. |
| 59 | Candidate, commit, push and recovery | build-scan/release-core.sh _release_core_run and _recovery_error | Go _release_core_run and _verify_release_commit, C/D Release | Partial | Go checks the prepared, staged and committed trees and reports recovery. The agent must stop on failure. Other stacks lack this execution path. |
| 60 | Report release completion and local promotion | A 507, D 508 | C/D Review and Release, Project Rules | Partial | The change report names the batch and next command. No equivalent completed-release acknowledgement, next-idea recommendation or general promotion sequence. |
| 61 | Render, compare, adopt, suspend and remove | canon.go Render and Boundary, audit Preserve registry, internal/suspend/suspend.go RunSuspend and RunResume, internal/remove/remove.go Run | README Adopting, upkeep copying, arch Who owns each copy | Partial | Manual installation and preservation remain. No renderer, installed identity, automatic comparison, suspension, restore or removal command. See H2. |
| 62 | Review immutable adoption plans and install baseline last | A 432, D 434, audit Emitted AC stub and Preserve registry | C/D Plan, upkeep copying | Missing | Ordinary plans cannot replace immutable emission, migration routing, local verification and final baseline installation. Sync files were omitted by H2. |
| 63 | Child membership, authority and detachment | profile/children/agents, canon.go RenderChild and RenderOrphan | C Govna Files, children Add Or Drop and Work, child and orphan agreements | Partial | Parent authority and manual add, drop and orphan instructions remain. No tool-managed membership. Only Go has a child script. See H2. |
| 64 | Test children, release first, pin and recover | profile/children/build-release and pins, Go _build_children, Rust and Swift _children_check_overrides | children Work and Release, Go _build_children and _children_check_overrides | Partial | All three have pin instructions and forward recovery. Go tests local builds and override refusal. Other scripts are absent. No live parent release was observed. |

## What remains for comparison

The live session still needs to establish which agreement loads. The comparison can then
weigh the original jobs against the deliberate cuts, missing tools and untested project types.
The three proof releases say nothing about running a DOC release, a non-Go build or a parent
release with children. The small command-line tool and Govna compatibility remain undecided.
