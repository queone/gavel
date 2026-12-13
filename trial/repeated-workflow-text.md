# Repeated workflow text in `parle`

Read on 2026-12-10, at `parle` commit `89d63df` plus the memory-rule removal. Nothing was changed.

The question: where does `parle` state the workflow, the roles, or the approval rules outside `AGENTS.md`?
Under `gavel`, each of those has one home: `AGENTS.md`.

## 1. Whole files about the long workflow

`gavel` does not name these files, but an agent can still find and read them.

| File | Lines | What it holds | One home under `gavel` |
|---|---|---|---|
| `govna/roles.md` | 68 | Operator and Director duties, self-review rules, the Verified / Red-teamed / Not checked form, what the Operator must defer | `AGENTS.md` `## Roles` and `## Review`. Remove the file. |
| `govna/development-cycle.md`, lines 1-43 | 43 | Pointers to the long phase sections, the Implement evidence snapshot, the closure audit | None. `gavel` has no such steps. Remove. |
| `govna/development-cycle.md` `## Notes`, lines 44-67 | 24 | `plan.md` idea rules, mostly layout that `build.sh` already checks | Keep only what `build.sh` does not check, if the `plan.md` rules are added to `gavel`. |
| `govna/audit.md` | 157 | How `govna audit` works and how its emitted plan is adopted | None while `gavel` has no tool. Remove. |
| `govna/README.md` | 13 | Says this folder explains how work is planned, reviewed, and released; links to Govna | Rewrite in two lines or remove. |

## 2. Product docs that restate the workflow

| File and place | What it says | One home under `gavel` |
|---|---|---|
| `arch.md` `## AC Lifecycle Control Flow`, lines 90-95 | "The governed change path is `Draft -> Audit -> Refine -> Implement -> Ratify -> Package`", plus batch rules | Delete the section, with no pointer. |
| `arch.md` `## Core Files`, lines 37-43 | Lists `AGENTS.md` as the "base governance contract" and `development-cycle.md` as the workflow | Keep the list; fix the two descriptions. |
| `README.md` `## Governance` and `## AC Workflow`, lines 267-281 | A full description of the long phases, audit adoption, and the pending release batch | Delete both sections, or keep one line that names `AGENTS.md`. |
| `plan.md`, line 5 | Points to `govna/development-cycle.md` `## Notes` for its rules | Point to `AGENTS.md`, or drop the sentence. |

## 3. Files `gavel` names that mix formats with workflow

`gavel` tells the agent to skip the workflow parts of these. Each mixed line is a place where that can fail.

| File and line | Workflow text |
|---|---|
| `govna/build-release.md:31` | "before another AC enters Implement" |
| `govna/build-release.md:57` | "only to an explicit Director Package instruction for an established Ratified release batch" |
| `govna/build-release.md:59` | Names `AGENTS.md` `### AC Mechanics`, a section `gavel` lacks |
| `govna/build-release.md:67` | "when Package evidence is missing or stale" |
| `govna/build-release.md:79` | Allows `--yes` "only for an agent-run release under `AGENTS.md` `### Agent Release`", a section `gavel` lacks |
| `govna/build-release.md:96` | "every `history.md` section that Package writes" |
| `govna/ac-template.md:7` | Says `development-cycle.md` describes the cycle and `AGENTS.md` governs drafting |
| `govna/ac-template.md:21` | "Explain each necessary Govna label" |
| `govna/ac-template.md:36-37` | The `## Migration findings` section, for `govna audit` only |
| `govna/development-guidelines.md:4` | "Use `AGENTS.md`, `development-cycle.md`, and `build-release.md` for workflow, validation, and Package" |

## 4. Text printed by `build.sh`

`build.sh` is rendered by `govna`, so these change only through `govna`.

| Line | Text |
|---|---|
| `build.sh:1273` | Prep help: "present the printed command for the director to run" |
| `build.sh:2180` | "move it to a place the AGENTS.md bare-identifier rules allow"; `gavel` has no such rules |
| `build.sh:3112` | Prep report: "Package complete: ..." |
| `build.sh:3224` | "Markdown checks only; run ./build.sh before Package" |

## What this shows

- The long workflow is stated in at least five places outside `AGENTS.md`: `roles.md`, `development-cycle.md`,
  `arch.md`, `README.md`, and the release checklist.
- Three files under `govna/` are only about the long workflow: about 290 lines.
- The lines in section 3 matter most. `gavel` points the agent at those files, so it will read them.
- The `build.sh` text is the least harmful. It uses `Package` and `director`, which `gavel` also uses.

## Not done

- No file was edited. The fixes wait until the first trial change ships.
- I did not read `govna/audit.md` line by line; the table rests on its headings.
