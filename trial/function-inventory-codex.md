## Findings

1. **High - Release prep can delete an unrelated, unfinished AC.**
   `render_go-u_build.sh:2626-2667,2717-2729` extracts `AC[0-9]+` anywhere in a release message.
   A message such as `Support MAC12 devices` selects `AC12` if exactly one matching file exists.
   Prep deletes that file without reading its status.
   The same code appears in `render_rust-u_build.sh:2236-2257,2327-2339`,
   `render_swift-u_build.sh:1728-1749,1819-1831`, and `render_doc_build.sh:688-709,779-791`.
   This can lose an uncommitted plan and contradicts `gavel-canon-AGENTS.md:108`.
   Check the parsed references against the approved batch before prep.
   Report the parser defect upstream to `govna`.

2. **Medium - The release batch depends on an agent decision that the scripts cannot make.**
   `render_go-u_README.md:23` and `govna-README.md:161` say prep rejects partial batches.
   `render_go-u_build.sh:2648-2667` checks only whether each supplied reference selects one file.
   Lines 2855-2873 and 3002-3010 capture and commit the whole tree.
   An omitted implementation can therefore ship without its AC appearing in the message.
   `govna-canon-spec.md:601` correctly assigns batch equality to the Operator.
   Keep that responsibility separate from message validation.

3. **Medium - A Rust library cannot pass the supplied canonical build.**
   `govna-internal-canon-canon.go:405-408,457-470` supports Rust without utilities.
   `render_rust-u_build.sh:518-521,680-685,1071-1073` requires an explicit binary once a package exists.
   A library with `Cargo.toml` and `src/lib.rs` fails before its tests.
   This also blocks a Rust parent whose child is such a library.
   Include this case in the profile review and report the incompatibility upstream.

4. **Medium - The utility-version rules promise different behavior from the scripts.**
   `render_go-u_govna_build-release.md:41-53` requires independent versions and compiled-output checks before metadata writes.
   `render_go-u_build.sh:1673-1687` bumps a primary or sole utility during prep.
   Lines 1504-1535 write metadata before release compilation at lines 1169-1175.
   `render_swift-u_build.sh:701-749` builds and installs products without probing their utility versions.
   The Swift diff retains the shared utility-version section.
   Review declaration, output, installation, and release-version ownership separately.

5. **Medium - The current `gavel` contract cannot run the DOC workflow.**
   `gavel-canon-AGENTS.md:65-68,99-104,113,141-144` assumes CODE commands, documents, and release history.
   `render_doc_build.sh:1451-1457` prints usage without arguments and rejects `--markdown`.
   `render_doc_govna_release.md:39-68` has a four-step checklist with different step meanings.
   A direct transplant can report an unchecked DOC change as verified or fail to prepare its release.

6. **Medium - The DOC release rules disagree about post-release tests.**
   `render_doc_govna_release.md:37` makes post-release verification a confidence check.
   Lines 43-45 require every acceptance test to pass before release.
   An agent following both instructions cannot release work with a legitimate post-release test.

7. **Medium - Prep can accept inputs that release later refuses.**
   `render_doc_build.sh:251-258,284-296` accepts a version such as `v01.2.3` and writes release files.
   Lines 113-123 and 133-143 reject that version at release.
   Rust and Swift also have weaker initial checks at `render_rust-u_build.sh:1238-1253`
   and `render_swift-u_build.sh:919-926`.
   Their release checks are stricter at lines 1537-1548 and 1088-1099, respectively.
   Keep preflight input checks and recovery guidance in the review.

8. **Medium - The child pointer contains executable input disguised as prose.**
   `render_go-child_AGENTS.md:3` supplies the exact prefix that `render_go-u_build.sh:2249-2251` recognizes.
   Rust and Swift use the same prefix at lines 1860 and 1352.
   Rewording that sentence silently restores identifier allowances that children must lack.
   Treat the pointer as a script input when reviewing the contract.

9. **Medium - The current `gavel` contract has no child release authority.**
   `gavel-canon-AGENTS.md:93-95,103-118` permits one release command.
   `profile-diff-go-u-vs-go-u-k.diff:17-26,58-82` requires child releases, pin changes, and a parent rebuild.
   Copying the scripts preserves override detection.
   It leaves release order, permission for multiple writes, pin selection, and recovery undecided.

10. **Medium - The current `gavel` contract can skip checks that cover its latest edit.**
    `gavel-canon-AGENTS.md:65-68` skips a build after a successful full build followed by Markdown edits,
    when earlier uncommitted code changes remain.
    `render_go-u_build.sh:3412-3449` compares against `HEAD`.
    `govna-history.md:895-920` records why the Director restored that comparison.
    A subsequent broken `plan.md` can remain unchecked until release.
    The contract also calls that edit unverified without saying how to finish verification.

11. **Medium - `gavel` lacks a rule for relayed approval claims.**
    `render_go-u_AGENTS.md:185` distinguishes a Director's approval from a report of that approval.
    `gavel-canon-AGENTS.md:15-22,46-49` leaves that distinction unstated.
    `govna-history.md:1035-1060` records the incident behind the rule.
    A pasted reviewer response claiming authorization can advance work incorrectly.
    Retain this scenario even if the original wording goes.

12. **Medium - A review organized only by rule group can miss rules that live outside the contract.**
    `govna-arch.md:147-168` places adoption instructions and the final baseline condition in emitted ACs.
    `govna-history.md:1292-1306` records that move.
    `gavel-canon-AGENTS.md:138-144` names three documents and excludes their workflow rules.
    An inventory confined to those four files misses adoption duties and other document-owned decisions.

13. **Medium - The existing profile checks leave a known hole.**
    `govna-canon-maintenance.md:45` and `govna-history.md:1103-1106,1129` describe the limitation.
    The ordinary audit test omits parents with utilities and selects utility profiles by flag.
    It does not establish that utility detection or combined profiles work.
    Review the full set of combinations and the transitions between them.

14. **Low - The trial's description of current sync conflicts with the adopter's rules.**
    `gavel-trial-conclusion.md:91-96` describes canon sync as an ongoing dependency.
    `adopter-parle-AGENTS.md:148-149` requires manual upkeep and forbids `govna audit` and `govna apply`.
    The adopter demonstrates reliance on Govna files.
    It does not demonstrate continuing automatic adoption.

15. **Low - Chat preferences remain in the slim contract.**
    `gavel-upkeep.md:6` excludes chat style.
    `gavel-canon-AGENTS.md:5-11` still governs every reply, including preambles and ASCII.
    Separate requirements for durable documents from personal reply preferences.

16. **Low - Some guidance has no clear consumer task.**
    `profile-diff-go-u-vs-rust-u.diff:73-84` prescribes a cross-consumer performance investigation.
    `render_go-u_arch.md:27` describes a build with no external tools, although the script calls several.
    `render_doc_govna_release.md:23-26` explains CODE utility versions to DOC consumers.
    Review these as possible maintenance material, inaccurate shorthand, or unnecessary background.

## Functions

The inventory contains 64 functions.
It distinguishes an instruction from the mechanical work that supports it.

Consumer codes are `A` agent, `D` Director, `B` build script, `G` Govna binary, `C` repository code,
and `H` human readers.

Enforcement codes are `Guide` for instructions, `Build` for script checks, and `Binary` for Govna operations.
`Mixed` means the named tool covers only part of the function.

Profile codes are `All` for full CODE and DOC repositories, `Code` for all three CODE stacks,
`U` for utilities, `N` for no utilities, `P` for parents, `K` for children, `O` for orphans, and `Doc` for DOC.

Source abbreviations use these supplied files.

- `A` = `render_go-u_AGENTS.md`, `D` = `render_doc_AGENTS.md`.
- `R` = `render_go-u_govna_roles.md`, `T` = `render_go-u_govna_ac-template.md`.
- `Y` = `render_go-u_govna_development-cycle.md`, `E` = `render_doc_govna_editing-cycle.md`.
- `L` = `render_go-u_govna_development-guidelines.md`, `J` = `render_doc_govna_editing-guidelines.md`.
- `B` = `render_go-u_govna_build-release.md`, `Q` = `render_doc_govna_release.md`.
- `U` = `render_go-u_govna_audit.md`.
- `Go`, `Rust`, `Swift`, `Doc` = the respective rendered `build.sh` copies.
- `-u`, `+k`, `+r`, `+s` = the supplied Go-without-utilities, parent, Rust, and Swift diffs.
- `Arch`, `Read`, `Hist`, `Log`, `Spec`, `Canon` = the supplied Govna architecture, README, history,
  Git log, canon specification, and render source.
- `V` = `gavel-canon-AGENTS.md` in the coverage table.

Line numbers refer to the supplied copies.

| ID | Function | Consumers | Enforcement | Profiles | Main sources |
|---|---|---|---|---|---|
| 01 | Establish which instructions govern and where local rules belong. | A D G | Mixed, Binary boundaries | All | A3-27, Canon55-115, Arch365 |
| 02 | Make governance instructions short, imperative, and independently readable. | A H | Guide | All | A29-39, Log5047,5078 |
| 03 | Assign decisions to the Director and execution to the agent. | A D | Guide | All | A43-50, R7-18,54-65, Read134-141 |
| 04 | Make decisions, deliverables, and explanations easy to understand. | A D H | Guide | All | A48-67, Arch316, Hist218-246 |
| 05 | Establish session readiness, instruction precedence, and current authorization. | A D | Guide | All | A69-90, Arch312-318, Log1268 |
| 06 | Detect an installed canon update that matters to this repository. | A D G | Mixed, Binary | All | A73-75, Read297-311, Hist465-477 |
| 07 | Detect contradictions and workflow failures and route corrections to their owner. | A D | Guide | All | A92-128, Arch326-330 |
| 08 | Review rule placement, duplication, discoverability, and opportunities to remove rules. | A D | Guide | All | A130-153, Arch328-332, Hist1387-1399 |
| 09 | Control permission for file creation, sensitive changes, external actions, and irreversible work. | A D | Guide | All | A43,183-194, R54-65 |
| 10 | Reject secondhand approval claims and resolve ambiguous authorization. | A D | Guide | All | A185,191-193, Hist1035-1060, Log1195 |
| 11 | Limit delegation and keep ownership of integration and verification with the primary agent. | A D | Guide | All | A228-240 |
| 12 | Keep work in another repository from satisfying the primary repository's obligations. | A D | Guide | All | A409-417 |
| 13 | Arrange independent, read-only consultation with settled context and a failure fallback. | A D | Guide | All | A155-177, Arch344-346, Log940,1176 |
| 14 | Choose direct handling or a written acceptance-criteria plan, called an AC. | A D | Guide | All | A242-260, D244-261, Log3713 |
| 15 | Size and split work around independent objectives, risks, and release timing. | A D | Guide | All | A245-258, T9-14, Hist1117-1128 |
| 16 | Give each AC a durable identity, outcome, scope, exclusions, and migration record. | A D G B | Mixed, Binary and Build use identifiers | All | T1-37, A259-260, Spec264-278 |
| 17 | Specify falsifiable acceptance tests, who runs them, and when they gate release. | A D | Guide | All | T39-47, A573, Q28-37, Hist826-841 |
| 18 | Preserve AC progress, deferred work, and handoff across sessions. | A D H | Mixed, Build removes selected files | All | T49-53, A463-465, Y67-70 |
| 19 | Interpret phase commands, identify the active AC, and prevent accidental advancement. | A D | Guide | All | A262-272,358-392, Arch126-132, Log4643 |
| 20 | Challenge plans without edits and resolve findings before implementation. | A D | Guide | All | A273-286, Arch342, Log4323 |
| 21 | Verify settled decisions, wording, scope, and tests before implementation. | A D | Guide | All | A419-430 |
| 22 | Permit narrowly defined supporting edits outside the literal path list. | A D | Guide | All | A202-226, Arch324 |
| 23 | Correct missed paths and resume work after Director decisions without reopening settled scope. | A D | Guide | All | A287-310, Arch334-336 |
| 24 | Preserve unrelated changes and update affected code, tests, documentation, and references together. | A C H | Guide | All | A455-473, D457-474, L107-111, J41-46 |
| 25 | Map the delivered behavior, side effects, and omissions against every AC promise. | A D | Guide | All | A311-325, Y34-42, E34-42, Hist826-841 |
| 26 | Establish when previous verification evidence remains current. | A D | Guide | All | Y13-32, E13-32, Arch338-340, Hist442-463 |
| 27 | Require final acceptance review and route defects through correction and revalidation. | A D | Guide | All | A325-345, D326-347, Log4422 |
| 28 | Track findings, severity, dispositions, deviations, risks, and outstanding checks. | A D H | Guide | All | A475-505, R26-40, Log1587,2484 |
| 29 | Require the agent to check its own work and distinguish proof from untested claims. | A D | Guide | All | R16-42, Arch348-363, Hist826-857 |
| 30 | Preserve repository behavior decisions in their owning documents. | A D H | Guide | All | A472-473, D473-474 |
| 31 | Record future ideas, priorities, deferrals, and the Director's reasons. | A D H | Guide | All | A466-467, Y44-66, E44-65 |
| 32 | Give ideas stable numbers, predictable layout, and links to active ACs. | A B G H | Mixed, Build and Binary | All | Y46-64, Go2362-2514, Hist114-154, Log81 |
| 33 | Explain the product, audience, current architecture, control flow, and direction. | A D H | Guide | All | `render_go-u_README.md:1-13`, `render_go-u_arch.md:3-54`, `render_doc_plan.md:3-5` |
| 34 | Preserve release decisions, reasons, and risks and consult them before new work. | A D H | Guide | Code | A548-565, B94-114, Hist1862-1891, Log2659,2708 |
| 35 | Keep transient work identifiers out of durable prose, tests, labels, and errors. | A B G C H | Mixed, Build and Binary | All K | A571-581, D530-537, Go1096-1139,2249-2342, Spec73-85 |
| 36 | Keep committed paths portable and exclude local files and build outputs. | A B H | Mixed, Git ignores and guidance | All K | A468-470, `render_go-u_.gitignore:1-35`, +r1-26, +s1-25 |
| 37 | Define internal identity and mappings between external identifiers. | A C | Guide | Code | L8-14, Hist1312 |
| 38 | Version schemas, migrate existing data, and check compatibility and references. | A C D | Guide | Code | L16-22, T28 |
| 39 | Validate external data, reconciliation precedence, cache age, and freshness. | A C | Guide | Code | L24-30 |
| 40 | Propagate source changes to templates and generated copies and keep build tooling self-contained. | A C B | Guide | Code | L32-38, B3-9 |
| 41 | Validate boundaries and provide contextual errors and recovery actions. | A C H | Guide | Code | A567-569, L40-49 |
| 42 | Cover new functions and errors and disclose coverage limits. | A C B D | Mixed, Build runs tests | Code | A471, L51-55, Go493-504, Rust722-730 |
| 43 | Control dependency selection, pins, imports, and toolchain compatibility. | A C B D | Mixed, Build | Code | A541-546, L57-62,113-121, +r201-204, +s113-123 |
| 44 | Maintain consistent code, public API documentation, and stack-specific implementation practices. | A C H | Guide, some Build checks | Code | A583-590, L113-121, +r194-204, +s112-123 |
| 45 | Keep CLI flags, commands, help, colors, and README examples consistent. | A C B H | Mixed, Go probes | Code U | A585-586, L64-105, Go740-846, Log4091,4125 |
| 46 | Detect the first installable utility and adopt its extra rules before implementation. | A D G | Mixed, Binary selects profile | Code N | -u8, Canon388-408,457-470, Hist1280-1318 |
| 47 | Declare utility versions and verify the compiled programs' reported versions. | A B C H | Mixed, stack-dependent | Code U | B41-53, Go344-367,665-696, Rust546-649, Log3891 |
| 48 | Maintain document structure, links, terminology, publishing consistency, and editorial decisions. | A D H | Guide | Doc | J7-46, D488-502, Read330-356 |
| 49 | Select the appropriate validation command and constrain diagnostic exceptions. | A B D | Mixed, Build | All | A518-539, D342-343,524, B17-39, Hist895-920 |
| 50 | Run stack checks, scoped builds, and early repository builds before a package exists. | A B C D | Build | Code K | Go264-580, Rust680-880, Swift662-751, Hist756-768,1066-1090 |
| 51 | Isolate build artifacts, install safely, handle sandbox restrictions, and report side effects. | A B C H | Build | Code K | Go369-398,848-965, Rust112-341, Swift191-372,526-661, Hist3-69,156-197 |
| 52 | Reuse Rust validation evidence for prep and refresh it after a baseline-only change. | A B G | Mixed, Build | Rust | +r34-35,86-100, Rust896-1082,1445-1465 |
| 53 | Select release versions, including dated DOC tags, and identify the release class. | A D B H | Mixed, Build validates syntax | All K | A541-544, D519-523, Q46-51, Go3304-3331, Log3457 |
| 54 | Establish the complete release batch and check whether it fits before adding more work. | A D B | Mixed, Build checks message shape | All | A347-355,367-383, Go3349-3384, Hist465-491 |
| 55 | Validate the release message, version targets, and changelog table and insert the release row. | A B C H | Mixed, Build | All K | B61-92, Q52-80, Go1441-1525,2551-2616, Spec582-605 |
| 56 | Remove released ACs and their idea pointers and verify planned prep mutations. | A B D | Mixed, Build | All | Go1527-1543,2626-2745,3117-3302, Hist549-578, Log801 |
| 57 | Apply stack-specific release preparation, compilation, version changes, and installation. | A B C | Build | Code K | Go1169-1176,1645-1719, Rust1367-1465, Swift944-1029 |
| 58 | Distinguish release preparation, human execution, and one authorized agent release. | A D B | Mixed, Build prompt | All | A194-200,394-407, B55-79, Q5-21, Log3125,3218 |
| 59 | Verify candidate, staged and committed trees, tags, pushes, retries, and failure recovery. | A D B | Build plus guidance | All K | Go2813-3025, Spec303-334, Hist518-546, Log777 |
| 60 | Report completion and respect repository-specific publication or promotion steps. | A D H | Guide | All | A407,503-514, Hist1643-1658, Log1966 |
| 61 | Render, identify, compare, adopt, preserve, suspend, restore, and remove governed files. | A D G | Mixed, Binary | All | Canon55-210,539-563, Read192-319, Arch51-57 |
| 62 | Review immutable adoption plans, resolve migrations, verify local content, and install the baseline last. | A D G | Mixed, Binary and guidance | All | A432-453, U26-161, Arch138-178, Spec264-290 |
| 63 | Establish parent authority, child membership, child build obligations, and orphan status. | A D B G | Mixed, Binary and Build | P K O | +k8-26,115-137, Canon299-385, Arch59, Hist1826-1853 |
| 64 | Test changed children locally, publish them first, update pins, rebuild the parent, and recover forward. | A D B C | Mixed, Build detects overrides | P K | +k17-26,58-82, Go1971-2247, Hist1776-1807, Log2400 |

## File and section map

The two full renders contain 16 CODE files and 15 DOC files, including their baseline manifests.
The child render contains four files, including the shared script.
The orphan render contains one file.

`Sync` marks material whose purpose is Govna distribution, comparison, adoption, or removal.
`Mixed` marks files containing both consumer work and sync responsibilities.

| Rendered file or section | Functions | Purpose and review boundary |
|---|---|---|
| `render_go-u_AGENTS.md:3-39` | 01,02 | Contract structure, authority, instruction style, and local section boundary. Mixed. |
| `render_go-u_AGENTS.md:41-90` | 03-06,09 | Interaction, plain language, session entry, precedence, and version check. |
| `render_go-u_AGENTS.md:92-153` | 07,08 | Contract defects, upstream routing, rule review, and scenario coverage. |
| `render_go-u_AGENTS.md:155-177` | 13 | Consultation authorization, reviewer selection, relay, and read-only limits. |
| `render_go-u_AGENTS.md:179-240` | 09-11,22,58 | Permissions, approval claims, supporting edits, delegation, and Git writes. |
| `render_go-u_AGENTS.md:242-260` | 14-16,54 | Direct work, AC selection, sizing, and companion changes. |
| `render_go-u_AGENTS.md:262-356` | 19-21,23,25-27,54 | Lifecycle, corrections, evidence, acceptance, and batch readiness. |
| `render_go-u_AGENTS.md:358-407` | 19,54,58-60 | Command interpretation, batch fit, and release authority. |
| `render_go-u_AGENTS.md:409-430` | 12,21 | Primary scope and implementation readiness. |
| `render_go-u_AGENTS.md:432-453` | 61,62 | Audit adoption and exceptions for generated plans. Sync. |
| `render_go-u_AGENTS.md:455-473` | 18,24,30-32,36,42 | Same-pass work, records, AC status, paths, and tests. |
| `render_go-u_AGENTS.md:475-514` | 28,29,58,60 | Findings, completion reports, and release acknowledgment. |
| `render_go-u_AGENTS.md:516-539` | 49,50 | Full, Markdown, and diagnostic validation. |
| `render_go-u_AGENTS.md:541-565` | 34,43,53 | Dependency pins, semver, release history, and history lookup. |
| `render_go-u_AGENTS.md:567-590` | 17,35,41,44,45 | Errors, acceptance labels, identifier restrictions, flags, and code conventions. |
| `render_go-u_AGENTS.md:592` | 01,61 | Local rules and protected sync boundary. Mixed. |
| `render_go-u_govna_roles.md:1-24` | 03,25,29,49 | Operator duties and verification responsibilities. |
| `render_go-u_govna_roles.md:26-52` | 18,28,29 | Self-review evidence, open checks, and reporting. |
| `render_go-u_govna_roles.md:54-65` | 03,09 | Decisions reserved for the Director. |
| `render_go-u_govna_ac-template.md:1-14` | 15,16 | AC creation, historical numbering, sizing, and deduplication. |
| `render_go-u_govna_ac-template.md:16-37` | 16,22,62 | Outcome, scope, exclusions, schema changes, and audit migration findings. Mixed. |
| `render_go-u_govna_ac-template.md:39-53` | 17,18 | Test design, labels, progress, and AC retirement. |
| `render_go-u_govna_development-cycle.md:1-11` | 19,20 | Lifecycle purpose and references to the contract. |
| `render_go-u_govna_development-cycle.md:13-32` | 26 | Complete evidence identity, dependencies, results, and freshness. |
| `render_go-u_govna_development-cycle.md:34-42` | 25,29 | Exhaustive closure audit of paths, writes, gates, and references. |
| `render_go-u_govna_development-cycle.md:44-70` | 18,31-33,56 | Idea numbering, layout, AC pointers, direction, and unscoped stubs. |
| `render_go-u_govna_development-guidelines.md:1-30` | 01,37-39 | Local boundary, identity, migration, and integration conventions. |
| `render_go-u_govna_development-guidelines.md:32-62` | 40-43 | Propagation, errors, tests, dependency selection, and imports. |
| `render_go-u_govna_development-guidelines.md:64-105` | 45,47 | Utility public interface, help renderer, colors, and README equality. |
| `render_go-u_govna_development-guidelines.md:107-123` | 24,33,43,44,47 | Documentation alignment, Go conventions, and local practices. |
| `render_go-u_govna_build-release.md:1-39` | 49,50,54 | Build entry points, scoped validation, Markdown mode, and message fit. |
| `render_go-u_govna_build-release.md:41-53` | 47,57 | Independent utility-version contract. |
| `render_go-u_govna_build-release.md:55-79` | 53-59 | Release preparation, messages, dry runs, snapshots, and execution. |
| `render_go-u_govna_build-release.md:81-92` | 55 | Changelog format and historical compatibility. |
| `render_go-u_govna_build-release.md:94-116` | 01,34,61 | Release-history format and local practices boundary. Mixed. |
| `render_go-u_govna_audit.md:1-44` | 46,61,62 | Invocation, adoption evidence, and classification vocabulary. Sync. |
| `render_go-u_govna_audit.md:46-82` | 01,61,62 | Protected regions, preserve registry, and standing repository check. Sync. |
| `render_go-u_govna_audit.md:84-123` | 61,62 | Immutable plans, scratch comparison, routing, and local-tail verification. Sync. |
| `render_go-u_govna_audit.md:124-161` | 32,33,61,62 | Adoption procedure, legacy cleanup, plan migration, and verification. Sync. |
| `render_go-u_govna_README.md:1-13` | 19,61,62 | Document navigation and upstream background links. Mixed. |
| `render_go-u_govna_metadata.txt:1-4` | 05,06,61 | Schema, canon version, flavor, and stack. Sync plus session identification. |
| `render_go-u_govna_canon-baseline.txt:1-17` | 61,62 | Installed-region hashes and comparison scopes. Sync, with Rust token reuse. |
| `render_go-u_README.md:1-13` | 03,33 | Product explanation and human introduction to governance. |
| `render_go-u_README.md:15-23` | 14,19,54,58,62 | Workflow vocabulary, adoption, and release batching. Mixed. |
| `render_go-u_arch.md:1-34,42-54` | 33,34 | Built architecture, core files, direction, and durable choices. |
| `render_go-u_arch.md:36-40` | 19,54,62 | Lifecycle and adoption explanation embedded in the architecture starter. Mixed. |
| `render_go-u_plan.md:1-12` | 31,32 | Ideas, highest number, deferred and open sections. |
| `render_go-u_CHANGELOG.md:1-5` | 55,61 | Required release table and legacy audit evidence. Mixed. |
| `render_go-u_.gitignore:1-35` | 36 | Build, coverage, editor, OS, workspace, and environment exclusions. |
| `render_go-u_build.sh:1-233` | 50,51,53-55 | Shell requirements, presentation, argument handling, and cleanup. |
| `render_go-u_build.sh:234-616` | 35,42,43,45,47,49-51,63 | Markdown, child builds, Go mutations, tests, coverage, analysis, compilation, and installation. |
| `render_go-u_build.sh:617-1140` | 35,43,45,47,51 | Version parsing, toolchain pin, help probes, safe installation, caches, fences, and test naming. |
| `render_go-u_build.sh:1145-1970` | 53-59 | Go release, provenance, prep, major-version guard, utility and template version targets, README rewrites. |
| `render_go-u_build.sh:1971-2247` | 63,64 | Workspace, registry, child builds, and override checks. |
| `render_go-u_build.sh:2249-2542` | 32,35 | Governed Markdown scan and `plan.md` validation. |
| `render_go-u_build.sh:2543-2746` | 55,56 | Changelog validation, AC selection and deletion, and wrapped idea removal. |
| `render_go-u_build.sh:2748-3384` | 53-59 | Shared release safety, recovery, snapshots, prep verification, report, and `fit`. |
| `render_go-u_build.sh:3387-3558` | 49,50,58 | Command selection and Markdown-only eligibility. |
| `render_rust-u_build.sh:1-376` | 50,51 | Cargo requirements, external targets, cleanup, sandbox, and installation roots. |
| `render_rust-u_build.sh:377-880` | 42-44,47,50,51 | Explicit binary paths, matching CLI integration tests, versions, Clippy, formatting, tests, and scoped installs. |
| `render_rust-u_build.sh:881-1225` | 49,50,52,61 | Validation fingerprints, baseline refresh, token emission, and Markdown mode. |
| `render_rust-u_build.sh:1226-1617` | 52-59 | Cargo package version and lockfile changes, fallback build, post-change build, and release. |
| `render_rust-u_build.sh:1618-1858` | 63,64 | Cargo path overrides, registry checks, and child builds. |
| `render_rust-u_build.sh:1859-2996` | 32,35,53-59 | Shared Markdown, plan, changelog, cleanup, release, and fit functions. |
| `render_rust-u_build.sh:2997-end` | 49,52,58 | Command routing, including token refresh. |
| `render_swift-u_build.sh:1-372` | 43,50,51 | Swift requirements, formatting, dependency resolution, sandbox, and scratch cleanup. |
| `render_swift-u_build.sh:373-806` | 44,50,51 | Product discovery, safe destinations, debug and release builds, tests, and installation. |
| `render_swift-u_build.sh:807-918` | 49,50 | Markdown-only mode and product selection. |
| `render_swift-u_build.sh:919-1122` | 53-59 | Resolution checks, tag-derived versions, pre/post builds, and release. |
| `render_swift-u_build.sh:1123-1350` | 63,64 | SwiftPM path and edit-mode overrides, registry, and child builds. |
| `render_swift-u_build.sh:1351-2488` | 32,35,53-59 | Shared Markdown, plan, changelog, cleanup, release, and fit functions. |
| `render_swift-u_build.sh:2489-end` | 49,58 | Command routing. |

### DOC files

| Rendered file or section | Functions | Difference from CODE |
|---|---|---|
| `render_doc_AGENTS.md:1-241` | 01-13,22 | Same governing structure, different document references, no history-settlement rule. |
| `render_doc_AGENTS.md:242-261` | 14-16 | Direct content entries and companions, mandatory ACs for publishing infrastructure. |
| `render_doc_AGENTS.md:263-458` | 12,19-23,25-27,54,58,62 | Editing cycle, DOC correction checks, no CODE full-build evidence rule. |
| `render_doc_AGENTS.md:459-515` | 18,24,28-31,36,48,60 | Content alignment, broken links, editorial decisions, and completion. |
| `render_doc_AGENTS.md:517-539` | 01,17,35,44,49,53 | Dated or semver tags, repository-owned validation, reduced Markdown scope. |
| `render_doc_govna_roles.md:1-65` | 03,09,18,25,28,29,49 | Same role duties, with `govna/release.md` as the release reference. |
| `render_doc_govna_ac-template.md:1-53` | 15-18,22,62 | Same AC structure with editing-cycle reference. |
| `render_doc_govna_editing-cycle.md:1-32` | 19,20,26 | Same evidence model. |
| `render_doc_govna_editing-cycle.md:34-42` | 25,29,48 | Map pages, references, indexes, and editorial decisions. |
| `render_doc_govna_editing-cycle.md:44-69` | 18,31,32,56 | Same idea lifecycle, independent line-length exception, no architecture direction move. |
| `render_doc_govna_editing-guidelines.md:1-19` | 01,48 | Cross-references, inbound links, and internal and external URLs. |
| `render_doc_govna_editing-guidelines.md:21-39` | 04,48 | Heading hierarchy, topics, terminology, definitions, and formatting. |
| `render_doc_govna_editing-guidelines.md:41-48` | 24,40,48,61 | Documentation propagation and local practices boundary. Mixed. |
| `render_doc_govna_release.md:1-26` | 49,53-55,58,59 | No compiler or built-in content validator, dated tags, annotated tags, and prep checks. |
| `render_doc_govna_release.md:28-38` | 17,29 | Manual versus automated evidence and test timing. |
| `render_doc_govna_release.md:39-80` | 53-59 | Four-step checklist, version calendar, message, prep, and changelog. |
| `render_doc_govna_audit.md:1-160` | 32,61,62 | Same adoption model without CODE direction migration. Sync. |
| `render_doc_govna_README.md:1-13` | 19,61,62 | Publishing-oriented navigation and background links. Mixed. |
| `render_doc_govna_metadata.txt:1-3` | 05,06,61 | No stack field. Sync plus session identification. |
| `render_doc_govna_canon-baseline.txt:1-16` | 61,62 | DOC hashes, including a whole-file release guide. Sync. |
| `render_doc_README.md:1-23` | 03,14,19,33,54,58,62 | Audience, publishing purpose, direct entries, workflow, and batch explanation. |
| `render_doc_plan.md:1-16` | 31-33 | Content direction lives here. DOC receives no `arch.md`. |
| `render_doc_CHANGELOG.md:1-5` | 55,61 | Same table, with dated releases allowed. Mixed. |
| `render_doc_.gitignore:1-10` | 36 | OS and editor exclusions only. |
| `render_doc_build.sh:1-310` | 32,35,53-59 | DOC release inputs, dated versions, annotated tag selection, and prep checks. |
| `render_doc_build.sh:312-828` | 32,35,55,56 | DOC Markdown scope and shared plan, changelog, and AC cleanup. |
| `render_doc_build.sh:829-1447` | 53-59 | Shared release core, Git verification, prep verification, report, and fit. |
| `render_doc_build.sh:1451-1532` | 49,58 | Release command routing, with no general validation command. |

### Profile blocks

| Diff or special render | Functions | Effect |
|---|---|---|
| `profile-diff-go-u-vs-go.diff:1-11` | 46 | Adds the first-utility audit request. |
| Same diff, 12-35 | 47 | Removes the independent utility-version section. |
| Same diff, 36-59 | 61 | Changes three baseline hashes. Sync. |
| Same diff, 60-112 | 45 | Removes CLI help and formatting rules. General flag rules remain. |
| `profile-diff-go-u-vs-go-u-k.diff:1-30` | 09,12,35,58,63,64 | Child authority, session access, identifier exclusions, release delegation, and recovery. |
| Same diff, 31-48 | 61-63 | Child changelog manual repair and the `.gitignore` preserve exception. Sync. |
| Same diff, 51-86 | 53-59,64 | Changed-child detection, two-stage Package, pin movement, and Go workspace commands. |
| Same diff, 87-110 | 61 | Changes four parent document hashes. Sync. |
| Same diff, 111-121 | 26,63 | Adds child state to the evidence snapshot. |
| Same diff, 122-140 | 14,63 | Child eligibility, peer promotion, session directory access, first build, and follow-up AC. |
| `profile-diff-go-u-vs-rust-u.diff:1-26` | 36 | Rust build and backup exclusions. |
| Same diff, 27-38 | 52 | Rust prep token and fallback eligibility. |
| Same diff, 39-65 | 33 | Repository name substitution and Rust platform. |
| Same diff, 66-104 | 50-52,57 | Rust compilation reuse investigation, token handling, shared target, and diagnostics. |
| Same diff, 105-118 | 52,57 | Rust evidence instructions replace Go bookkeeping notes. |
| Same diff, 119-148 | 61 | Rust and repository-name-dependent hashes. Sync. |
| Same diff, 149-206 | 42-44,47,49-52,57 | Rust manifest, scoped validation, installation, safety, documentation, dependency, and token rules. |
| Same diff, 207-215 | 61 | Rust metadata. Sync. |
| Same diff, 216-224 | 31,33 | Repository name substitution in the plan. |
| `profile-diff-go-u-vs-swift-u.diff:1-25` | 36 | Swift `.build/` exclusion. |
| Same diff, 26-52 | 33 | Repository name substitution and Swift platform. |
| Same diff, 53-65 | 57 | Removes Go-specific prep notes. |
| Same diff, 66-94 | 61 | Swift and repository-name-dependent hashes. Sync. |
| Same diff, 95-125 | 43,44,49-51 | Swift 6, SwiftPM products, formatting, warnings, portability, scopes, and installation. |
| Same diff, 126-134 | 61 | Swift metadata. Sync. |
| Same diff, 135-143 | 31,33 | Repository name substitution in the plan. |
| `render_go-child_AGENTS.md:1-8` | 03,12,35,63 | Stop a child-root session, return to the parent, and identify child mode to the script. |
| `render_go-child_.gitignore:1-35` | 36,63 | Ordinary Go exclusions, with child-specific preservation choices. |
| `render_go-child_CHANGELOG.md:1-5` | 35,55,63 | Independent release table without parent AC references. |
| Child `build.sh` | 35,42-47,49-59,63,64 | Same stack tooling, with child behavior selected from repository state. |
| `render_orphan_AGENTS.md:1-5` | 61,63 | Ends parent authority and explains standalone adoption. |

### Profile combinations and inputs outside the renders

`govna-internal-canon-canon.go:379-470` selects child and utility text independently.
The inventory therefore needs these 12 full CODE combinations.

| Stack | No utility | Utility | Parent without utility | Parent with utility |
|---|---|---|---|---|
| Go | Supplied diff | Supplied render | Derived | Supplied diff |
| Rust | Derived | Supplied diff and script | Derived | Derived |
| Swift | Derived | Supplied diff and script | Derived | Derived |

The child and orphan states sit outside those 12 combinations.
DOC is a separate flavor.

The following inputs also carry functions, although a normal render does not supply them.

| Input | Functions | Dependency |
|---|---|---|
| `history.md` | 34,35 | CODE agent creates it at release. The build scans it. `Hist1881-1891`. |
| `govna/ac<N>-<slug>.md` | 16-29,54,56 | Agent writes and updates ordinary ACs. Prep consumes their names. `T1-53`, `Go2626-2667`. |
| Generated adoption and removal ACs | 16,61,62 | Guarded bodies, routing choices, conditional tests, and session-owned phase state. `Arch138-178`, `Spec264-290`. |
| `govna/preserve.txt` | 61-63 | Durable local preservation decisions, including the child exception. `U57-68`, `+k47`. |
| `govna/repo-check.txt` | 49,62 | Standing Director choice of adoption check. `U70-82`, `Spec173-181`. |
| `govna/children.txt` | 26,61,63,64 | Parent membership and build input. `Spec183-205,353-369`. |
| Stack manifests, lockfiles, and workspace overrides | 43,46,47,50-52,57,64 | Stack detection, dependency resolution, target selection, versions, and child pins. `Arch59-61`, `Spec421-569`. |
| Utility source, tests, and README usage blocks | 42,45,47,55,57 | Code-level inputs to build probes and version rewrites. `Go344-367,740-846,1690-1705`, `Rust505-521`. |
| Git history, index, worktree, tags, and remotes | 16,26,32,53-59 | Number allocation, evidence, release classification, snapshots, and publication. `T4-5`, `Spec303-334,385-419`. |
| Worktree-private suspension state | 01,61 | Saves and restores the entry contract independently per worktree. `Read263-283`. |

The audit registers four possible mixed-content paths at `Canon55-60`.
CODE uses three of them.
DOC uses two.

`govna/release.md` is a whole-file DOC sync target.
It has no protected local section.
The CODE release guide does.

The baseline is mainly sync data.
Rust also reads it during validation-token refresh at `render_rust-u_build.sh:995-1036`.

The existing `govna` binary has compatibility requirements beyond these file formats.
`govna-canon-spec.md:251-262` requires specific release-report and audit-adoption behavior in embedded canon.
A future replacement must account for those checks.

## Current `gavel` coverage

`Contract` means the slim contract states the responsibility.
`Doc` means one of its three named Govna documents supplies it within the scope allowed by `V140-144`.
`Build` means the unchanged script carries mechanics when present.

`Unexplained` identifies a missing function or a material missing part for which the supplied trial and upkeep files give no specific reason.
It does not establish that the omission was accidental.

| Function | Current coverage | Gap |
|---|---|---|
| 01 Contract authority | Contract, V17,91-92,138-146 | Local rules retained. Fixed structure and full precedence order dropped. Unexplained. |
| 02 Instruction writing | None | Atomic instructions, imperative form, and placement rules dropped. Unexplained. |
| 03 Decision ownership | Contract, V13-22 | Editorial direction, backlog priority, quality certification, and external communications are less explicit. |
| 04 Clear communication | Contract, V3-11,43,75-83 | Personal chat rules were deliberately moved out. Some remain. Deliverable placement is unexplained. |
| 05 Session readiness | Partial contract, V17-22 | No entry checkpoint, contract identity, or initial gate check. Unexplained. |
| 06 Canon freshness | None | No installed-version comparison or update recommendation. Unexplained at framework level. |
| 07 Contract defects | Contract, V22 | No evidence threshold, ownership routing, temporary mitigation, or repeat suppression. Unexplained. |
| 08 Rule review | Partial upkeep rules, `gavel-upkeep.md:6-9` | No consumer rule review, overlap check, or observable-trigger test. Unexplained. |
| 09 Sensitive actions | Contract, V16-21,29-31,54,90-95 | Explicit creation approval, secrets, integrations, and other governance files have narrower coverage. |
| 10 Approval provenance | None | Relayed approval claims and harness-denied edits. Unexplained. |
| 11 Delegation | None | Bounded authorization, recursion limits, and ownership. Unexplained. |
| 12 Ancillary scope | None | Cross-repository authority and separate verification. Unexplained. |
| 13 Consultation | Contract, V40,72-74,120-136 | Deliberately changes review triggers, tool choice, round limits, and fallback. Incoming read-only review rules are absent. |
| 14 Direct or AC | Contract, V26-33 | General triage retained. DOC content and infrastructure distinctions dropped. Unexplained. |
| 15 Size and split | Contract and Doc, V32-45,141 | Replaces file-count guidance with one AC at a time and a 150-line alert. |
| 16 AC structure | Contract and Doc, V28,36-39,141, T1-37 | Numbering depends on reading the template. Audit migration handling lacks its workflow. |
| 17 Acceptance tests | Contract and Doc, V37-44,61,141, T39-47 | Test design retained. No complete rule for pending manual checks or release disposition. |
| 18 Progress and handoff | Contract and Doc, V84,141, T49-53, Build | Status retained. Template phase instructions conflict with the instruction to skip phases. |
| 19 Phase routing | Contract, V26-33,46-49,85-86 | Deliberate two-stop replacement. No general rule for ambiguous actions or resumed eligibility. |
| 20 Adversarial plan review | Contract, V40-45,120-135 | Independent review replaces Audit and Refine. Direct work skips it deliberately. |
| 21 Readiness check | Contract, V44-49 | Decisions and tests must match. No separate readiness checklist or emitted-plan exception. |
| 22 Supporting edits | Contract, V53-57 | Tests and exact documentation allowed. Mechanical production references and lockfiles omitted. Unexplained. |
| 23 Correction and re-entry | Partial contract, V47,56-57,74,128 | No bounded completeness procedure or explicit resumption rule. Unexplained. |
| 24 Same-pass changes | Contract and Doc, V58-63,143 | Core responsibility retained. Mid-work decision propagation is less explicit. |
| 25 Closure audit | Partial contract, V72-83,125,128 | Review covers scope, side effects, and promises. Exhaustive path mapping and closure conditions dropped. Unexplained. |
| 26 Evidence freshness | Partial contract and Build, V65-68,111 | No snapshot of inputs, tool versions, external state, child state, or test dispositions. Unexplained. |
| 27 Final acceptance | Contract, V85-86,109-112 | Deliberately combines acceptance with the release request. Separate Ratify and its correction loop disappear. |
| 28 Findings and reports | Contract, V75-86,126-135 | Retains severity, evidence, gaps, and responses. Stable finding identities dropped. Unexplained. |
| 29 Self-review | Partial contract, V135 | Self-review becomes the consultation fallback. Routine independent self-check duties disappear. Unexplained. |
| 30 Durable corrections | Partial contract, V62,92 | No requirement to record behavioral corrections in their owner or avoid session memory. Unexplained. |
| 31 Future ideas | Contract, V82,115 | Director controls recording. Deferral reasons, priorities, and idea-to-AC conversion are outside the named docs. |
| 32 Idea identity and layout | Build, V115 | Script checks much of the format. No named source for allocation, pointer creation, conversion, or deferral semantics. |
| 33 Product and architecture | Partial Doc, V62,143, L107-111 | No owned README, architecture, or plan starter. No DOC direction guidance. Unexplained. |
| 34 Release history | Contract and Doc, V34-35,113,142 | No explicit exception for releases without product facts. Lookup before later review is absent. |
| 35 Durable identifiers | Build and partial contract, V113 | Scripts cover selected identifiers. Behavior naming, Part references, and child exceptions lack contract coverage. |
| 36 Paths and exclusions | Contract, V63 | Staged-content scan and owned ignore templates absent. Unexplained. |
| 37 Internal identity | Doc, V143, L8-14 | Retained through the named coding guide. |
| 38 Data migrations | Contract and Doc, V29,143, L16-22 | Retained through the guide and AC trigger. |
| 39 External integrations | Contract and Doc, V29-30,143, L24-30 | Engineering conventions retained. Explicit action approval is narrower. |
| 40 Generated copies | Doc, V143, L32-38 | Retained for CODE. DOC propagation absent. |
| 41 Errors and validation | Doc, V143, L40-49 | Retained through the coding guide. |
| 42 Test coverage | Contract, Doc, Build, V60-61,143 | Core testing requirements retained. Scripts cannot establish behavioral completeness. |
| 43 Dependencies | Contract, Doc, Build, V29,143 | General version pins and reasons for remaining on old versions dropped. Unexplained. |
| 44 Code conventions | Doc and Build, V143 | Stack conventions retained when supplied. General vendor naming and existing-pattern rules dropped. Unexplained. |
| 45 CLI consistency | Contract, Doc, Build, V64,143 | New flag pairs retained. Existing-flag migration absent. Help enforcement varies by stack. |
| 46 First utility | None | No pre-implementation transition to utility guidance. Unexplained. |
| 47 Utility versions | Doc and Build, V142-143 | Depends on the utility profile being present. Swift lacks equivalent output enforcement. |
| 48 Editorial integrity | None | No named editing guide, link checks, publishing conventions, or editorial ownership. Unexplained. |
| 49 Validation selection | Contract and Build, V65-68,111 | No AC-only exception, diagnostic boundaries, or applicable DOC route. Unexplained. |
| 50 Stack validation | Build and Doc, V65-68,142 | Whole scripts carry stack checks. Rust library-only support remains blocked. |
| 51 Installation and isolation | Build | Script carries sandbox, cleanup, artifact destinations, and installation behavior. |
| 52 Rust evidence | Doc and Build, V100,142 | Token mechanism remains. The workflow exclusion makes explicit token handoff uncertain. |
| 53 Version selection | Contract and Build, V102 | PATCH and MINOR retained. Dated DOC versions and PATCH batching absent. Unexplained. |
| 54 Batch completeness and fit | Contract and Build, V107-114 | Batch matching retained. No requirement to use `fit` before adding another implementation. Unexplained. |
| 55 Release records | Contract, Doc, Build, V100-102,114,142 | CODE checklist and changelog retained. DOC checklist absent. |
| 56 AC and idea cleanup | Contract and Build, V108,115-116 | Prep removal retained. Unstarted AC protection depends on correct reference parsing. |
| 57 Stack release mechanics | Build and Doc, V100,142 | Preserved through copied scripts, subject to stack differences. |
| 58 Release authority | Contract, Doc, Build, V90-118 | Explicit keywords and one execution retained. Adds `main` restriction. No child exception. |
| 59 Git release safety | Build and contract, V104-118 | Script safeguards retained. Explicit recovery-command reporting dropped. Unexplained. |
| 60 Completed release | None | No `shipped` acknowledgment, later promotion step, or return to backlog. Unexplained. |
| 61 Canon distribution | None in `gavel` | Current framework supplies no equivalent. The one adopter explicitly maintains files by hand. |
| 62 Adoption review | None | No guarded-plan handling, routing, protected-tail checks, or baseline-last procedure. Unexplained. |
| 63 Parent and child authority | Build only | Registry checks survive. Membership, session routing, pointer, orphan, and promotion rules are absent. Unexplained. |
| 64 Child release | Build only | Override detection survives. Changed-child decisions, release authority, pins, sequence, and recovery are absent. Unexplained. |

### Risks in the proposed review method

1. **Review the entire function before cutting any of its rules.**
   Record the trigger, decision owner, permitted action, exception, failure response, and required result.
   A script can perform the action while leaving its authorization and timing entirely to the agent.
   `govna-history.md:487-492` records exactly that distinction for `fit`.

2. **Trace every moved rule to its destination.**
   Record whether it survives, changes, becomes mechanical, or disappears.
   The earlier compression trial found five missing rules that size comparisons missed.
   See `govna-history.md:1387-1399`.

3. **Review combinations and transitions, including invalid states.**
   Cover each of the 12 CODE combinations, the three child stacks, orphan status, and DOC.
   Include first utility, first child, last child, child promotion, and an existing repository with local edits.
   Include no-package and library-only repositories separately.

4. **Distinguish script guarantees from script side effects.**
   A successful build can rewrite source, update dependencies, install programs, or build another repository.
   A release can capture unrelated local files.
   Include failed prep, interrupted publication, stale verification, and recovery in the scenarios.
   See `govna-arch.md:348-361` and `govna-history.md:518-546`.

5. **Check access to the rules before testing compliance.**
   A rule buried in a guide cannot trigger the first read of that guide.
   Check whether the agent knows when to consult it and what decision must wait.
   `govna-arch.md:328-332` explains the failure.
   `govna-AGENTS.md:612-614` already distinguishes inventory, semantic review, observed behavior, and mechanical checks.

6. **Use both a Plain review and an actual contract-loading session.**
   The Plain reviewer can inspect the proposed framework independently.
   A separate session should demonstrate that an agent receives and follows the intended instructions.
   The existing scenario walk explicitly runs no agent session at `govna-canon-maintenance.md:87`.
   A walk alone cannot establish retrieval or execution behavior.

7. **Establish expected outcomes before the final reviewer starts.**
   Include allowed actions, forbidden actions, necessary stops, and expected file changes.
   Preserve the existing adverse cases at `govna-canon-maintenance.md:91-106`.
   Add the specific failures above and the trial weaknesses at `gavel-trial-conclusion.md:53-62`.
   Give the reviewer the Director's original requirements alongside the candidate files.

8. **Keep the build scripts whole and report script defects upstream.**
   Record each exception where the desired slim rule relies on behavior the script lacks.
   Do not count those functions as mechanically covered until the corresponding Govna change is available.

9. **Keep compatibility with Govna's binary as a separate decision.**
   A slim standalone framework and a future replacement for Govna's embedded canon have different compatibility requirements.
   The current adopter proves neither binary compatibility nor safe migration.
   Preserve a list of required file names, exact headings, marker text, generated instructions, and comparison regions.

## Not checked

- I reviewed the supplied copies only.
  I ran no builds, validation, renders, audits, releases, or agent trials.
- The script findings come from control-flow inspection.
  I did not reproduce them in disposable repositories.
- The Rust and Swift no-utility renders and combined parent profiles were absent.
  I derived their rule selection from `govna-internal-canon-canon.go:379-470`.
- The Rust and Swift child pin templates were absent.
  Their scripts expose override detection and recovery hints, but I could not verify the complete instructions.
- The child build script was absent as a separate copy.
  The renderer supports the caller's description at `govna-internal-canon-canon.go:318-344`.
  I could not compare its bytes.
- I could not inspect the binary implementations of apply, audit, removal, suspension, or emission.
  Their described guarantees come from the supplied specification, architecture, and README.
- The Git log contains commit messages and file statistics.
  It does not supply historical file contents or establish the reason for every inherited rule.
- I could not verify the trial counts, review outcomes, personal preference files, or consultation-tool enforcement independently.
- The earlier review and the referenced `next-steps.md` were absent.
  The unexplained gaps above may have decisions recorded there.