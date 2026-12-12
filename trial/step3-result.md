# Step 3 result: where each job lives in `gavel` (2026-12-12)

The Director walked the job map (`trial/job-map.md`) and the build map (`trial/build-map.md`) in 8 stops.
All decisions are recorded in `next-steps.md`, "Step 3 decisions". This file sums them up.
Every "after" count is an estimate until the files are written.

## Footprint, before and after

CODE, Go with utilities (what `parle` uses):

| File | Govna today | After |
|---|---:|---:|
| `AGENTS.md` | 592 (`gavel` today: 146) | 123 |
| `govna/ac-template.md` | 53 | 42 |
| `govna/development-guidelines.md` | 123 | 47 |
| `govna/build-release.md` | 116 | 53 |
| `govna/roles.md` | 65 | 0 |
| `govna/development-cycle.md` | 70 | 0 |
| `govna/audit.md` | 161 | 0 |
| `govna/README.md` | 13 | 0 |
| `govna/metadata.txt`, `canon-baseline.txt` | 21 | 0 (`parle` keeps its copies until the end decision) |
| Starters: `README.md`, `arch.md`, `plan.md`, `CHANGELOG.md`, `.gitignore` | 129 | 99 |
| **Contract, docs, starters** | **1,343** | **364** |
| `build.sh` | 3,558 | 3,012 (2,943 after cuts, plus fixes and new checks) |

Other profiles:

| Part | Govna today | After |
|---|---:|---:|
| Parent extras | 62 | 41 (`govna/children.md`; the trigger line is in every CODE contract) |
| Child pointer, orphan note | 8, 5 | 8, 5 (byte for byte) |
| DOC contract, docs, starters | 1,100 | 243 (`release.md` becomes a block in the DOC contract) |
| Rust, Swift docs | 298, 241 | 116, 96 |
| `build.sh` Rust, Swift, DOC | 3,025, 2,501, 1,532 | 2,701, 2,300, 1,422 |

Outside the repos:

| Part | Govna today | After |
|---|---:|---:|
| `govna` binary | 7,768 | 1,500: `render`, a read-only copy check, `--version`. Hand copies during the proof |
| Script tests | 8,808 | 2,500: a slim Go set in `gavel` |
| `upkeep.md` | 9 | 13 |

## Where each job lives

| Group | Jobs | Home in `gavel` |
|---|---|---|
| G1 Who decides | 01 03 05 09 10 12 | `AGENTS.md` `## Roles` and `## Approvals And Git`; one approval-claim rule |
| G1b Sub-agents and reviews | 11 13 | `AGENTS.md` (a sub-agent needs the Director's word); `parle` carries the review mechanics |
| G2 Rule writing and upkeep | 02 07 08 30 | `upkeep.md`, kept in `gavel` only |
| G3 Plain language | 04 | One contract line; chat style in each agent's preferences |
| G4 Final review, findings | 25 27 28 29 | `AGENTS.md` `## Review`; the `parle` code review; `rel` as acceptance |
| G5 Which check runs | 26 49 | `AGENTS.md` `## Changes`; `build-release.md` |
| G6a Writing an AC | 14-18 | `AGENTS.md` `## Plan`; the AC template |
| G6b Approval and scope | 19-23 | `AGENTS.md`; only `Implement` sent as a command approves |
| G7 Same-pass docs and tests | 24 33 40 42 | `AGENTS.md` `## Changes`; the guide; starters |
| G8 Ideas | 31 32 | `plan.md` header; the build's `plan.md` check; no AC pointers |
| G9 No AC numbers in lasting text | 35 | `build.sh` scan (T7 clearer message) |
| G10a Data, migration, errors | 37-39 41 | One AC template line; the rest cut |
| G10b Dependencies, stack practices | 43 44 | The guide, stack lines only |
| G11 Utility help and versions | 45 47 | The CLI section, in every CODE repo; `build.sh` probes |
| G12 DOC editing | 48 | DOC `editing-guidelines.md` |
| G13 Stack builds | 50 51 52 57 | `build.sh`; a few guide lines |
| G14a Release batch, version, authority | 34 53 54 58 60 | `AGENTS.md` `## Release`; `build-release.md`; DOC block |
| G14b Prep, CHANGELOG, AC cleanup | 55 56 | `build.sh` prep (no pointer sweep); a short guide part |
| G14c What ships, recovery | 36 59 | `build.sh` release core (T1, T9); one path-list line until T1 |
| G15a Canon copies | 06 46 61 | Hand copies under `upkeep.md`; later the small binary |
| G15b Adoption plans | 62 | Cut: a hand copy goes through a normal AC |
| G16a Parents, children, orphans | 63 | Trigger line; `govna/children.md`; child additions and removals by hand |
| G16b Child releases | 64 | `govna/children.md`; `rel` approves the whole procedure once |

## Order for the running step (old steps 5, 7, and 9)

Each change to `parle` is a small release, measured, with its own `parle` review.
Each contract edit comes to the Director as a small diff first.

1. Write the masters in `gavel/canon/`: the contract changes, the AC template, the guides, the starters,
   `children.md`, the DOC contract, and the Rust and Swift lines. No `parle` release yet.
2. `parle` release: the contract changes (stops 1 to 8).
3. `parle` release: the doc cuts under `govna/`, in the same release as the V140 and V144 cut; the
   `plan.md` header.
4. Build the slim Go test set for `build.sh` in `gavel`.
5. `parle` releases for `build.sh`, one theme each, after the tests pass:
   - Govna-only and dead code. Reword `parle`'s Project Rules line on copying `build.sh` from Govna.
   - Cuts: the nested-fence scan, single-target builds, the pointer sweep, prep's self-check, `fit`, and
     the small Go cuts.
   - Fixes and checks in Codex's order: T2, T7, T8, T3 (the AC parse), T5, T9, then T1.
   - Once a fix carries a job, drop the contract words that stood in for it, such as V106 after T9.
6. Count the clean releases, measure, and decide whether `gavel` replaces Govna's canon. Then decide the
   small binary and Govna compatibility.

Not proven by `parle`: the DOC contract, `children.md`, Rust, and Swift. `parle` runs only Go with utilities.
They stay written but unproven until a second repo adopts `gavel`.

## Still open outside step 3

- Step 6: `gavel`'s `arch.md`, with the 10-line adoption list.
- Step 8: Govna's `arch.md` functional view, built from the job map.
- `parle` IE27, uncommitted: can `parle` carry the review round limit?
