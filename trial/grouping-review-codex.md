Keep the 64 functions, but change the review boundaries before assigning reviewers.
All 64 appear exactly once in your table.
The main risk is that several reviewers could approve their own part while the complete operation still fails.

I recommend 21 review groups, six reviewers, and one independent scenario reviewer.

I use the source abbreviations in `trial/function-inventory-codex.md:125-137`.
All findings below concern the proposed review boundaries or a failure those boundaries could hide.

## Findings

1. **High - G6, G8, G9, and G14 divide responsibility for deleting work.**

   - `T:4-5,49-53` governs AC numbering and retirement.
   - `Y:55-66` governs idea numbers, conversion, pointers, and removal.
   - `Go:2313-2321` recognizes identifier boundaries.
   - `Go:2626-2667,2717-2729` extracts AC references without those boundaries and deletes matching files.
   - A direct release named `Support MAC12 devices` can delete an unrelated, unfinished AC12.
   - `Go:2408-2415` skips fenced examples during plan validation.
   - `Go:2669-2715` removes matching pointer lines even outside idea items, including fenced examples.
   - `Go:3162-3165,3193-3196` uses the same removal routine to construct the expected result.
   - Verification can therefore approve the loss of unrelated, uncommitted text.

   Give function 56 one owner responsible for the entire deletion decision.
   Require that owner to reconcile functions 16, 18, 32, 35, 54, and 55 before recommending any cut.

2. **Medium - G14 combines three different operations and a stack-specific implementation.**

   - `A:347-355,370-383` defines batch eligibility before and after implementation.
   - `Go:1441-1544` performs prep mutations.
   - `Go:2904-3025` captures, approves, commits, tags, and publishes a candidate.
   - `Spec:584` assigns materially different prep behavior to Go, Rust, and Swift.
   - `Hist:518-542` and `Log:777-788` establish why the shared release checks exist.

   One reviewer could spend the entire review on Git safety and miss batch formation or stack-specific writes.
   Split release decisions, prep mutations, and publication.
   Move function 57 beside the stack builds.

3. **Medium - G4 combines independent consultation with mandatory lifecycle checks.**

   - `A:157-177` defines a separately authorized read-only exchange.
   - `A:273-286,419-430` governs plan review and readiness to implement.
   - `A:311-346` governs closure and acceptance.
   - `Arch:344-346` explicitly permits phase review and self-review without consultation.
   - `V:40,72-74,135` changes both consultation triggers and the self-review obligation.

   Treating these as one function family makes it easy to credit `parle` with duties that remain with the agent.
   Separate consultation, implementation entry, and final review.

4. **Medium - G3 mixes presentation rules with records that control later decisions.**

   - `A:48-67` covers communication and deliverable placement.
   - `A:478-483` preserves finding identities through successive phases.
   - `R:28-40` makes missing self-review evidence an incomplete implementation.
   - `V:126-135` uses finding severity to decide whether another round runs.

   Cutting report detail can change review behavior.
   Move 28 beside 25, 27, and 29.
   Review 04 separately from finding disposition.

5. **Medium - G6 separates implementation entry from the checks that permit it.**

   - `A:284-310` requires readiness checks during automatic advancement and correction.
   - `A:419-430` specifies those checks and the immutable-plan exception.
   - `Arch:334-336` explains why two different forms of re-entry exist.
   - `gavel-trial-conclusion.md:55-62` records scope expansion and plans reaching approval with open decisions.

   Move 20 and 21 into the group that owns 19, 22, and 23.
   Otherwise a reviewer can approve the reduced phase model without accounting for its lost entry conditions.

6. **Medium - G11 hides a canon-adoption operation inside utility conventions.**

   - `-u:8` asks for an audit before implementation of the first utility.
   - `Read:317` requires adoption of the resulting AC.
   - `Canon:457-465` selects different instructions according to utility presence.
   - `Hist:1306-1318` explains the timing and the risk of removing those rules again.

   Move 46 to canon selection and distribution.
   Removing sync without replacing this trigger can leave a new utility without its required instructions.

7. **Medium - G13 and G5 can disagree about what a successful check proves.**

   - `Y:15-32` requires complete input identity and preserves test dispositions.
   - `Go:407-423` can change dependencies and source during validation.
   - `A:520-538` distinguishes AC-only, Markdown, full, and diagnostic checks.
   - `V:65-68` allows a skipped build after later Markdown edits.
   - `Hist:895-920` records the Director's decision to require another full build in the mixed-change case.

   A successful earlier build can leave the latest edit unchecked.
   Keep one owner for evidence policy and require an explicit account of every build's inputs and writes.

8. **Medium - G15 understates the difference between distribution and adoption.**

   - `Arch:51-57` distinguishes render, apply, audit, and removal.
   - `Arch:147-176` places executable instructions and protected-region checks in emitted ACs.
   - `A:434-453` changes phase authority and effective scope for adoption.
   - `Spec:251-262` requires particular contract and report behavior before audit compares consumer files.

   Cutting sync can remove an entire source of instructions while leaving incompatible references and tooling.
   Split 62 from 61.
   Give 61 separate review records for each operation.

9. **Medium - G16 combines membership changes with a multi-repository release.**

   - `Read:217-219,255-261` assigns different effects to adding, dropping, and removing children.
   - `+k:10-26,60-82` changes scope, release authority, pin updates, and recovery.
   - `Hist:1779-1799` explains why validation uses overrides and publication removes them.
   - `V:93-95,103-118` authorizes one release command.

   A retained child build does not establish authority to publish children or update their parent.
   Split 63 and 64, then review 64 alongside release execution.

10. **Medium - G12 cannot establish whether DOC can leave the framework.**

    - `D:244-255` changes the direct-work decision.
    - `D:342-343,519-525` changes validation, versioning, and acceptance.
    - `Q:37,43-45` contains conflicting post-release test requirements.
    - `Doc:1451-1457` returns success after printing usage without arguments.
    - `render_doc_plan.md:3-12` gives DOC its own direction and planning structure.

    Removing 48 still leaves DOC behavior in many other functions.
    Treat DOC as a profile across the inventory.

11. **Low - G7, G8, and G10 group several functions by subject alone.**

    - `A:472-473` assigns behavior corrections to governance owners.
    - `L:8-30` defines data identity, migration, and reconciliation.
    - `L:57-62,113-121` defines dependency and stack practices.
    - `L:107-111` couples product documentation to implemented behavior.
    - `Y:46-66` defines a separate roadmap lifecycle.

    Move 30 to governance upkeep and 33 to same-pass documentation.
    Separate data correctness from dependency and implementation practices.

## Coherence of the proposed groups

| Group | Can one reviewer trace it whole? | Recommendation |
|---|---|---|
| G1 | Mostly | Keep authority, precedence, and repository scope together. Pair 11 with 13. |
| G2 | Yes | Add 30. The same owner diagnoses, routes, and records corrections. |
| G3 | No | Separate communication from finding identity and disposition. |
| G4 | No | Consultation, plan readiness, and acceptance have different triggers and authority. |
| G5 | Yes | Keep 26 and 49 together. Require build and release inputs. |
| G6 | Partly | Split plan construction from advancement and correction. |
| G7 | Partly | Keep change propagation, product accuracy, and tests. Move 30 and 36. |
| G8 | Partly | Keep idea lifecycle together. Move product documentation. |
| G9 | Yes | Keep independent. One function spans several parsers, profiles, and exceptions. |
| G10 | Theme only | Split data correctness from engineering and dependency practices. |
| G11 | Partly | Keep utility behavior and versions. Move the adoption trigger. |
| G12 | Yes, for editorial work | Review DOC differences separately across every applicable group. |
| G13 | Yes, per stack | Add 57. Trace each stack from ordinary build through release. |
| G14 | No | Split decisions, prep, and publication. |
| G15 | Partly | Separate distribution mechanics from implementation of emitted plans. |
| G16 | No | Separate membership and authority from coordinated release. |

## Recommended grouping

Each function has one primary owner.
The suffixes preserve your original group numbers where practical.

| Group | Review responsibility | Function IDs |
|---|---|---|
| G1 | Authority, precedence, and repository scope | 01, 03, 05, 09, 10, 12 |
| G1b | Delegation and independent consultation | 11, 13 |
| G2 | Governance writing, defects, upkeep, and durable corrections | 02, 07, 08, 30 |
| G3 | Communication and deliverable placement | 04 |
| G4 | Closure, acceptance, findings, and self-review | 25, 27, 28, 29 |
| G5 | Evidence freshness and validation choice | 26, 49 |
| G6a | Direct work, AC construction, tests, and handoff | 14, 15, 16, 17, 18 |
| G6b | Advancement, plan review, readiness, scope, and correction | 19, 20, 21, 22, 23 |
| G7 | Same-pass changes, product accuracy, propagation, and tests | 24, 33, 40, 42 |
| G8 | Ideas, priorities, numbering, and conversion | 31, 32 |
| G9 | Durable identifiers and their exceptions | 35 |
| G10a | Data identity, migration, integration, and boundary failures | 37, 38, 39, 41 |
| G10b | Dependencies, toolchain, and implementation practices | 43, 44 |
| G11 | Utility interface, declarations, and reported versions | 45, 47 |
| G12 | DOC editorial integrity | 48 |
| G13 | Stack builds, installation, evidence tokens, and release adapters | 50, 51, 52, 57 |
| G14a | Release eligibility, decisions, history, authority, and completion | 34, 53, 54, 58, 60 |
| G14b | Prep input validation, records, mutations, and cleanup | 55, 56 |
| G14c | Candidate contents, publication, retries, and recovery | 36, 59 |
| G15a | Canon selection, distribution, and repository state | 06, 46, 61 |
| G15b | Guarded plans, adoption, migration, and verification | 62 |
| G16a | Parent authority, membership, child entry, and orphaning | 63 |
| G16b | Child development, publication, pins, and recovery | 64 |

That gives **23 groups** across the same 64 functions.

Additional placement decisions follow.

- **11 and 13** share the boundary between assigning work and requesting advice.
  `A:161,228-238` makes the distinction explicit.
- **36** belongs with 59 because ignored files, staged paths, and whole-tree capture determine what ships.
  See `A:468-470`, `Go:2855-2873,3002-3010`.
- **34** stays with release decisions because Package authorizes the record.
  Its later lookup remains a required input to planning and review.
  See `A:548-565`.
- **42** stays with change discipline because the author must establish coverage.
  `Go:493-504` runs tests but cannot establish that every required case exists.
- **52** stays with Rust mechanics because a token proves a specific script-defined state.
  It cannot establish general acceptance evidence.
  See `Rust:995-1036,1445-1465`.

I would keep the remaining primary placements.

## Required handoffs

A handoff means the receiving reviewer must check a stated dependency.
Only the primary owner makes the disposition for that requirement.

| Functions | Handoff that must survive the review |
|---|---|
| 01, 05, 06, 61 | Session identity, precedence, installed version, suspension, and update recommendation. `A:69-82`, `Read:263-311`. |
| 02, 07, 08, 30 | Detect a governance defect, establish authority, choose its owner, and record the correction. `A:94-153,472-473`. |
| 03, 09-13 | Distinguish decisions, relayed claims, consultation, delegated work, and primary ownership. `A:155-193,228-238`. |
| 04, 28, 29, 60 | Preserve required evidence and decisions when simplifying reports. `R:26-40`, `A:492-514`. |
| 14-19, 34 | Consult prior decisions, choose direct work, create or resume the correct AC, and preserve unfinished work. `A:242-272,560-565`. |
| 15, 19, 54 | Check the projected batch before another implementation begins. `A:370-383`, `Hist:477-491`. |
| 17, 25-29, 54 | Carry each acceptance test's owner, timing, result, and release consequence through closure. `T:39-47`, `A:320-352`. |
| 20-23, 25, 27 | Distinguish plan correction, supporting edits, missed scope, re-entry, and acceptance correction. `A:202-226,273-342`. |
| 22-24, 38, 40, 42, 43 | Decide whether a migration, generated copy, test, or lockfile change remains authorized. `A:205-226`, `L:16-62`. |
| 24, 30-34, 48 | Choose the durable owner of a changed fact, future idea, decision, or editorial correction. `A:455-473`, `J:41-46`. |
| 16, 18, 31, 32, 35, 54-56 | Allocate identifiers, preserve active work, establish the batch, parse the message, and remove exactly the shipped work. `T:4-5`, `Y:55-70`, `Spec:601-607`. |
| 26, 49-52, 57 | Establish what was checked, what changed during the check, and whether evidence can be reused. `Y:15-32`, `Spec:584`. |
| 35, 36, 59, 63 | Check identifier allowances, excluded paths, child recognition, and actual candidate contents. `Go:2249-2325,2855-2873`. |
| 37-44, 50, 51 | Separate engineering obligations from checks the build actually performs. `L:8-62,113-121`. |
| 43, 45-47, 50, 51, 55, 57 | Follow target discovery through declaration, compilation, help, version output, README rewrites, and installation. `B:41-53`, `Go:1673-1705`. |
| 46, 61, 62 | Detect or anticipate the first utility, request the right profile, adopt it, and handle interim drift. `Hist:1283-1318`. |
| 53-60 | Match approved work, version, message, mutations, candidate, publication, and completion. `Spec:303-334,582-607`. |
| 01, 16-23, 49, 61, 62 | Preserve immutable-plan exceptions, routing authority, scratch review, repository checks, and baseline order. `A:419-453`, `Arch:147-176`. |
| 32, 33, 61, 62 | Preserve idea numbering, historical maxima, existing text, and product-direction migration. `U:142-150`. |
| 52, 61, 62 | Refresh Rust evidence only after the permitted baseline-only change. `Rust:995-1036`. |
| 09, 12, 26, 35, 43, 50, 58-64 | Establish child authority, validation state, override removal, release order, pin changes, and failure recovery. `+k:10-26,60-82,118`. |

### Prep's AC handling

Give G14b responsibility for the complete operation.

- G6a supplies the AC identity, implementation state, and retirement conditions.
- G8 supplies the idea identity, pointer grammar, and numbering rules.
- G9 supplies allowed identifier forms and their context.
- G14a supplies the authorized batch and exact message.
- G14b checks selection, deletion, pointer removal, preservation, and failure after partial writes.
- G14c checks the resulting candidate and recovery constraints.

Require G14b to identify every file and line that must remain unchanged.

`Spec:601` assigns batch equality to the Operator.
`Read:161` claims prep rejects partial batches.
`Go:2648-2667` checks only the references supplied.

The deep review must resolve that contradiction before crediting the script with batch enforcement.

## Cross-cutting views

1. **Maintain one profile matrix.**

   - Cover all 12 full CODE combinations across stack, utility presence, and parent status.
   - Add each stack's child profile, orphan status, and DOC.
   - Include empty repositories, libraries, first utilities, first and last children, and promotion to peer.
   - Include the interim states at `Arch:296-302`.
   - Mark each combination supplied, derived, missing, or observed.

   `govna-canon-maintenance.md:45` confirms that ordinary audit coverage omits parents with utilities.
   It also bypasses utility detection.

2. **Review each shared script operation once.**

   - G9 owns shared identifier scanning.
   - G8 owns plan structure and numbering checks.
   - G14b owns common prep transformations.
   - G14c owns common Git safety.
   - G13 owns stack-specific callers, preconditions, additional writes, and failure behavior.
   - G12 supplies DOC differences to those owners.

   `Arch:292` and `Hist:518-542` support this division.
   Verify equivalent behavior across the supplied copies before treating them as interchangeable.

3. **Track every machine-readable dependency.**

   - Include exact headings, protected boundaries, marker bodies, metadata, baseline hashes, and child pointer text.
   - Include message syntax, AC filenames, idea pointers, version declarations, reports, and exit statuses.
   - Record the writer, reader, accepted form, failure behavior, and replacement.

   `Canon:356-364` compares the complete child or orphan text.
   `Go:2249-2251` recognizes a sentence prefix.
   A wording change can satisfy one reader and break the other.

4. **Separate policy, enforcement, and side effects.**

   - Record what the agent decides, what the tool proves, and what the tool changes.
   - Include installs, source formatting, dependency updates, external directories, Git objects, and child builds.
   - Record failures after each irreversible step.

   `Go:1169-1175,3008-3024` permits a committed release to fail before tagging.
   `A:403-404` forbids the agent from retrying and requires recovery reporting.

5. **Use one requirement record across all reviewers.**

   Record the following for each requirement.

   - Function ID, source, line, profile, trigger, owner, action, exception, failure, and result.
   - Supporting or conflicting evidence from `Arch`, `Hist`, `Read`, and `Log`.
   - Keep, cut, move, or reword.
   - Exact destination, read trigger, remaining callers, and evidence for the decision.
   - Named failure scenario and expected outcome.

   `Hist:1389-1397` records five missing rules that size comparisons missed.
   `Arch:332` explains why a relocated procedure needs a visible read trigger.

## Six reviewer batches

| Reviewer | Groups | Shared work |
|---|---|---|
| 1 | G1, G1b, G2, G3, G14a | Authority, governance, communication, release decisions, and Director commands. |
| 2 | G4, G5, G6a, G6b | Complete AC lifecycle, evidence, correction, acceptance, and review records. |
| 3 | G7, G8, G9, G10a, G10b, G11, G12 | Consumer content, engineering practices, identifiers, utilities, and DOC differences. |
| 4 | G13 | All three stack adapters, including early builds, installation, prep, and post-commit behavior. |
| 5 | G14b, G14c, G16b | Destructive prep, shared release core, publication, child ordering, and recovery. |
| 6 | G15a, G15b, G16a | Profile selection, binary compatibility, adoption, removal, membership, and orphaning. |

Reviewer 4 has one group because the three scripts contain substantially different control flows.
Reviewer 5 carries the greatest data-loss and publication risk.
Reviewer 6 owns the profile matrix and records every missing render or binary dependency.

I would have reviewers 4 and 5 agree on the script boundaries before reviewing.
That avoids reading the shared release core three times.

## Final scenario review

Give the final reviewer all six reports, the candidate files, the original requirements, and the expected outcomes.

| Groups to read together | Scenario |
|---|---|
| G1, G1b, G4, G6b | A relayed reviewer claims approval. Consultation fails or reaches its limit. |
| G1, G2, G6b, G7 | A governance correction needs an omitted file or changes an approved decision. |
| G3, G4, G5, G6a, G6b | A manual test remains pending, another test cannot fail, and a later review finds a sibling defect. |
| G6a, G6b, G8, G14a | A second AC exceeds message capacity. Direct work accompanies an unfinished AC. |
| G6a, G8, G9, G14a, G14b, G14c | `MAC12`, duplicate AC files, wrapped pointers, fenced examples, and an unrelated uncommitted plan. |
| G5, G7, G13, G14a | Code remains uncommitted after a full build. A later Markdown correction breaks `plan.md`. |
| G10a, G10b, G11, G13, G15a | Empty repository, library-only package, first utility, and multiple independently versioned utilities. |
| G11, G13, G14b, G14c | Version or help output fails before installation or after commit. |
| G1, G5, G13, G14a-c | Unrelated files enter the candidate. The release fails after commit, tag, or tag push. |
| G1, G6a-b, G8, G13, G15a-b | Adoption encounters local changes, a guarded AC, a migration, or a stale Rust token. |
| G1, G5, G13, G14a-c, G15a-b, G16a-b | First child, missing child, changed child, failed child publication, last child, and peer promotion. |
| G4, G5, G6a-b, G7, G8, G12, G14a-c | DOC content entry, publishing change, broken link, dated release, and post-release verification. |

Retain the applicable scenarios at `govna-canon-maintenance.md:91-106`.
Mark deliberate changes to their expected outcomes explicitly.

A scenario walk establishes semantic coverage.
It cannot establish that an agent actually loads and follows the contract.
`govna-canon-maintenance.md:87` makes that distinction explicit.

## Cut fit

Every live Govna profile needs review before the initial cut decision.

`gavel-trial-conclusion.md:124-129` settles the choice of a standalone slim framework.
It leaves full replacement of Govna open.
It does not establish that DOC, children, or any live stack has been excluded.

| Candidate cut | Recommended depth |
|---|---|
| DOC editorial rules | Full review while scope is open. Lighter review after an explicit DOC exclusion. |
| Parent, child, and orphan support | Full review of authority, shared tooling, and publication effects. Lighter review of isolated procedures after exclusion. |
| Canon distribution and binary operations | Full review of consumer dependencies and migration. Lighter review of binary internals if compatibility is explicitly excluded. |
| Stack-specific implementation | Full review for every retained stack. Lighter review for a formally excluded stack. |
| Personal chat style | Lighter review after separating durable document and decision requirements. |
| Retired Terraform support | None. Already outside the requested scope. |

For every lighter review, record:

- The Director's exclusion decision, rationale, affected profiles, and function IDs.
- The last supporting source revision, paths, and available evidence.
- Every shared dependency that remains.
- The behavior for existing consumers and unsupported requests.
- The owner of retained files, data, and migration duties.
- The conditions, source material, and scenarios required to restore support.

`Arch:70-101` provides a useful precedent for reversible retirement.

## Evidence limits

- The Rust and Swift combined profiles and child pin instructions were absent.
- The child build script was absent as a separate copy.
- The binary implementations of audit, application, removal, suspension, and emission were absent.
- The Git log supplies commit messages and file statistics, with no historical file bodies.
- The trial's automatic-sync account conflicts with `adopter-parle-AGENTS.md:148-149`, which requires manual upkeep.
- I could not independently verify trial results or consultation-tool enforcement.
- The script findings come from static inspection. I did not reproduce them.

My recommendation is to approve the revised review boundaries, establish the handoffs, and then start the six reviews.
Keep every live profile in scope until its exclusion has an explicit decision and a restoration record.