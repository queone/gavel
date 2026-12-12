# Long contract, group by group

Each group of the long `AGENTS.md` (canon v0.132.0, 544 rules), and what `gavel` does with it.
Written 2026-12-10, when `gavel` had 105 rules.

Verdicts: **covered** (in `gavel` already), **adopt** (add a compact rule now), **watch** (decide from trial evidence),
**dropped** (left out on purpose).

| Long group | Rules | Verdict | Note |
|---|---|---|---|
| Governed Sections | 7 | adopt 1 | The sync replaces everything above `## Project Rules`. A repository rule written above it would be lost. |
| Instruction Style | 7 | dropped | Rules for writing rules. Contract edits happen in the `gavel` folder, not in a consumer session. |
| Interaction Mode | 17 | covered | Language, Roles, and the five brevity rules. |
| Plain Language | 3 | covered | Language. |
| STE Replies | 7 | covered | "Short, common words" and "one idea in each sentence". The word limits are dropped. |
| Chat Format | 16 | covered, watch 1 | Covered apart from "one step per reply when the Director asks to go step by step". |
| Session Entry | 20 | covered | Override rules, settled decisions, stop and ask. The "loaded" line and `govna version` are dropped. |
| Contract Integrity | 37 | adopt 1 | No rule tells the agent to report a rule that conflicts, cannot be followed, or forced a needless stop. In the trial this came only because the request asked for it, and it found four gaps. |
| Rule Review | 21 | dropped | Checks on new rules. "One home for each rule" stays as a practice for whoever edits `gavel`. |
| Consultation | 19 | covered | 11 rules. The relay fallback became "review it yourself when `parle` is missing". |
| General Gates | 20 | covered, watch 1 | Covered apart from "ask the Director to make an authorized edit that the harness denies". |
| Effective Implementation Scope | 25 | watch | `gavel` has one sentence: tests and exact doc updates. A mechanical fix to code that the change breaks would force a stop. |
| Delegation and sub-agent use | 9 | watch | `gavel` is silent, so an agent may start sub-agents without asking. |
| AC-First Workflow | 17 | covered | Direct or plan, one plan at a time, size rules. The eight-file count is dropped. |
| Four-Phase Workflow | 94 | dropped | Replaced by two stops and the `parle` reviews. |
| Phase-Advancement Rules | 33 | dropped | Phase words are gone. "Sent as a command" covers the release words. The `./build.sh fit` batch check is on watch. |
| Agent Release | 12 | covered | Release. |
| Primary And Ancillary Scope | 7 | watch | `gavel` is silent on edits in another repository. |
| Pre-Implementation Verification | 9 | covered | "Record each decision in the AC, and make its tests match". |
| Audit Adoption | 20 | dropped | For `govna audit`. `gavel` has no tool. |
| File-Change Discipline | 17 | adopt 1, watch 1 | Adopt: no home-folder paths in committed files; `build.sh` has no check for it. Watch: follow-on ideas into `plan.md`. |
| Review Style | 36 | covered | Findings first, file and line, severity, short reports. Finding identifiers and the three fixed sections are dropped. |
| Completed Release | 6 | dropped | `shipped` and "name the next items". Parked with `plan.md`. |
| Build Verification | 20 | covered, watch 1 | Two rules. Watch: build and scratch output outside the repository. |
| Versioning and Dependencies | 4 | adopt 1 | The release checklist says "classify under semver" but only the long contract said what PATCH and MINOR mean. Needed at the first `rel`. |
| Release History | 9 | covered | Release, plus the format in `govna/build-release.md`. |
| History Lookup | 4 | covered | Plan. |
| Errors | 1 | covered | `govna/development-guidelines.md` has an error-handling section. |
| AC Mechanics | 9 | dropped | Test labels are in the template. `build.sh` enforces the identifier rules. |
| Code Style and Conventions | 6 | adopt 1 | "Pair every new CLI flag with a one-letter short form and a long-form alias" is in no linked file. The trial's second plan adds flags. |

## Rules to adopt now

1. Governed Sections: "Add repository rules only under `## Project Rules`."
2. Contract Integrity: "Tell the Director when a rule here conflicts with another, cannot be followed, or made you stop without need."
3. File-Change Discipline: "Use repository-relative paths in committed files, never a path under a home folder."
4. Versioning: "Use a PATCH version for a change users cannot see and a MINOR version for one they can."
5. Code Style: "Give every new CLI flag a one-letter short form and a long form."

## On watch, with the evidence that would decide each

- Mechanical fixes outside the plan: a needless stop during a trial change.
- Sub-agents: an agent starts one without asking.
- Edits in another repository: an agent changes a file outside `parle`.
- Build and scratch output: a stray file in `git status` at a result stop.
- Harness-denied edit: an agent stalls on a denied edit and does not ask.
- Step by step: closed on 2026-12-10. The Director made it a preference for both agents.
- `./build.sh fit`: a release message that cannot fit its batch.
- Follow-on ideas into `plan.md`: an idea named in a report and then lost.
- A "loaded" line with the contract version: `gavel` gets a tool that renders the contract with a version.
