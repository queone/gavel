# Batch 4 review: G13 stack builds, installs, evidence tokens, and release adapters

Functions 50, 51, 52, 57. Reviewer 4 of 6. Read only; no build, prep, release, or Git write was run.

Path forms used below:

- `go-u/...`, `rust-u/...`, `swift-u/...`, `doc/...`, `go-child/...`: files under the supplied `renders/` folder.
- `b4/<profile>/...`: my renders under `scratchpad/renders-b4/` (rust, rust-k, rust-u-k, rust-child, swift,
  swift-k, swift-child, go-k).
- `A` = rendered `AGENTS.md`; `B` = `govna/build-release.md`; `L` = `govna/development-guidelines.md`;
  `Q` = DOC `govna/release.md`. `Spec` = `~/code/govna/govna/canon-spec.md`.
  `Hist` = `~/code/govna/history.md`, cited by release heading. `gavel N` = line N of
  `~/code/gavel/canon/AGENTS.md`.

## 1. Summary

Counts over 50 requirements: keep 33, cut 6, move 2, reword 9.

Most of G13 is script-guaranteed behavior. It stays in the Govna-owned `build.sh`, which `gavel` keeps whole.
The calls below concern the small set of agent-facing text and the defects the trace found.

Most important calls:

1. **57.l, new defect D1 (High).** Rust and Swift prep delete the batch's AC files and sweep `plan.md`.
   Then they run a full build that can fail: Clippy, tests, `cargo install`, or SwiftPM install.
   Nothing is rolled back. A rerun of prep is refused, because the CHANGELOG row and the missing AC files
   block it. AC files are normally uncommitted (gavel 94, 108), so their only copy is an unreachable Git
   blob from prep's snapshot, and no message names it. `gavel` stops on a failed release (gavel 118), but not
   on a failed prep. Reword gavel 118 to cover prep.
2. **57.k, extends a known defect (D2, Medium).** Rust, Swift, and DOC prep check only that the message is
   non-empty and within 80 bytes. With a raw `|` or a newline, prep fails after it has deleted the AC files.
   With an escaped `\|`, prep succeeds, then release refuses the message, and a prep rerun is refused too.
   Go prep checks the message fully. Every script has `./build.sh fit`. Move a fit check into gavel's
   Release section, before prep.
3. **50.b.** `gavel` says "full build" (gavel 66, 111) but never defines it. A scoped build
   (`./build.sh <target>`) is a different check per stack. The Go scoped build skips every shared package
   (defect D4). Go prep runs no build, and the Go release only compiles. So gavel 111 is the only thing that
   tests Go code before release. Define a full build as `./build.sh` with no target names.
4. **50.k.** In DOC, `./build.sh` prints usage and exits 0, and `./build.sh --markdown` exits 2. gavel 65-67
   therefore send a DOC agent to a command that checks nothing or that always fails. DOC needs one
   DOC-specific line, or a formal DOC exclusion.
5. **52.c, 52.d.** Keep the Rust token mechanism. If the token is lost, prep runs one extra full build and
   nothing breaks. Reword the handoff text so it no longer names Ratify. Cut the
   `refresh-validation-token` guidance: its only trigger, adoption through `govna audit`, is gone under
   `gavel`.

The brief's `govna/*.txt` claim:

- Confirmed: only the Rust script names `govna/canon-baseline.txt`. The token code excludes that file
  (`rust-u/build.sh:952`), and refresh requires and compares it (`rust-u/build.sh:1001-1033`).
- Correction: every CODE script also reads `govna/children.txt` (`go-u/build.sh:2135,2189`;
  `rust-u/build.sh:1745,1799`; `swift-u/build.sh:1237,1291`). The DOC script reads no `.txt` file.
- No script reads `metadata.txt` or `preserve.txt`.
- `next-steps.md` says "`build.sh` reads none of them". That is true for Go (`parle`) and false for Rust.

Profile coverage:

- `build.sh` is byte-identical within each stack across every variant: with and without utilities, parent,
  and child. I checked this with `cmp` on all five Go variants, five Rust variants, and four Swift variants.
- Profile differences live only in the docs:
  - `-u` adds `B` `## Independent Utility Versions` and `L` `## CLI Usage Formatting`.
  - The no-utility variant adds `A:261`, which asks for `govna audit --with-utilities`.
  - Rust adds `A:347-348`, `B:15-42`, and `B:96-98`.
  - Go adds `B:70-72`.
  - Swift adds nothing to `B`.
- A child render carries no `govna/` docs, so its agent follows the parent's docs.

## 2. Requirement records

Owner key: S = script guarantees; A = agent decides; D = Director; H = human reader.

### Function 50: stack checks, scoped builds, early builds

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | gavel | Call | Destination, read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 50.a | A full build runs each stack's checks. Go: tidy, fmt, fix, vet, tests with coverage, staticcheck, compile, version and help probes, install. Rust: `fmt --check`, Clippy `-D warnings`, tests on all targets, release build, version probe, install. Swift: `swift format lint --strict`, debug build with warnings as errors, tests, release build, install. | `go-u/build.sh:264-581`; `rust-u/build.sh:692-784`; `swift-u/build.sh:662-751` | Go, Rust, Swift: all | S | n/a, script | Spec `## Go`, `## Rust`, `## Swift` | gavel 67 (command only) | keep | `build.sh`; trigger gavel 67 | Scripts identical across variants |
| 50.b | The agent's evidence is the full build, meaning `./build.sh` with no targets. A scoped build is never Package evidence. | `go-u/A:527-528,346,353`; `B:39` "Release-prep validation uses the package-wide form" | CODE | A | An agent counts `./build.sh cmd1` as the "full build" of gavel 111. In Go that run skips `internal/` tests (D4), and the release then tests nothing. | AC29 (`c2e34bb`) made Go release reuse Ratify's full build, not rerun it | Partly: gavel 66, 111 say "full" with no definition | reword | gavel 67: "Run `./build.sh` with no target names; a scoped build never counts as the full build." Trigger: every code change. | `go-u/build.sh:400-405` scopes to `./cmd/<t>` only |
| 50.c | `--markdown` runs only the Markdown checks. It refuses when any non-`.md` path differs from HEAD or is untracked. It refuses target names (exit 2). It is never Package evidence. | `go-u/build.sh:3410-3450`; `rust-u/build.sh:1109-1150`; `swift-u/build.sh:805-846`; `A:524-525` | CODE | S, A | An agent runs the full build for prose edits (cost only) | Hist v0.94.0 and v0.93.0 (lines 454-479) | gavel 65 | keep | gavel 65 | Same check text in all three |
| 50.d | The Markdown checks differ by stack. Go adds the nested-fence scan and the test-naming lint. Rust and Swift run only the bare-identifier scan and the `plan.md` check. | `go-u/build.sh:234-261`; `rust-u/build.sh:1143-1150`; `swift-u/build.sh:839-846` | CODE | S | n/a | Go side mirrors the original buildtool (`go-u/build.sh:993`). No reason found for the Rust and Swift omission. | none needed | keep | script | A nested-fence error fails only Go builds |
| 50.e | Scoped build: names must be discovered targets; unknown, duplicate, or path names exit 2. Children are skipped. Go scopes vet, fmt, fix, tests, and staticcheck to `./cmd/<t>`. Rust keeps fmt package-wide and runs Clippy and tests on `--lib`, the selected bins, and `<t>_cli`. Swift keeps format and tests package-wide and builds only the selected products. Only selected utilities are installed (Rust: `--no-track --force`). No Rust token. | `go-u/build.sh:306-342,400-405`; `rust-u/build.sh:786-879,1187-1222`; `swift-u/build.sh:459-496,701-723`; `B:23-29`; `rust-u/L:120,125-129` | CODE | S | n/a | Spec:482,518-519,566-568 | missing; not needed | keep | `B` `## Canonical Build Commands`; trigger gavel 142 | D4 on the Go scope |
| 50.f | Early (no-package) state. Go: no tracked or unignored `.go` file, with or without `go.mod`. Rust: no `Cargo.toml` and no `.rs`. Swift: no `Package.swift` and no `.swift`. Only the Markdown checks run, and no toolchain is needed. Target names exit 2. Sources without a manifest fail. Outside a Git work tree, every CODE build fails as if a manifest were missing. | `go-u/build.sh:223-230,272-287`; `rust-u/build.sh:678-698,1181-1186`; `swift-u/build.sh:240-252,893-901` | CODE, empty repo | S | n/a | Hist v0.74.0 (the `swift-repo` adoption could not be packaged); v0.84.0 (`parle`: `go fmt ./...` matched nothing) | none needed | keep | script | Rust prints a token even in this state (`rust-u/build.sh:1075-1079`) |
| 50.g | Rust: every package needs an explicit literal `[[bin]]` with a `PROGRAM_VERSION` and a `tests/<name>_cli.rs`. A library-only crate fails. A crate from `cargo init` (`src/main.rs` and no `[[bin]]`) fails too. | `rust-u/build.sh:377-540` (`519-521`); `rust-u/L:116-117` (also in `b4/rust/L`) | Rust: all | S, A | The agent meets a failing build with no rule that explains it | Hist v0.68.0 (lines 1307-1309: "a bare entry point fails the build") | via gavel 143 | keep | `L` Rust Practices; trigger gavel 143 | Known defect, extended: Govna counts `src/main.rs` as a utility (Hist line 1309) but the build rejects it. So Rust without utilities is reachable only before a package exists. |
| 50.h | Go pins: `GOTOOLCHAIN` comes from `go.mod`, and staticcheck is pinned to `v0.8.2`. `L:119` tells the consumer to "bump the go directive and the staticcheck pin together". The pin lives in `build.sh`, which consumers never edit. | `go-u/build.sh:21,697-715,910-964`; `go-u/L:118-120` | Go | A, D | An agent edits `build.sh` in a consumer, or raises the `go` directive past what the pin supports, and then the staticcheck export-data failure follows | Hist v0.98.0-v0.99.0 (pin kept across patch versions) | missing; conflicts with the copy-whole ground rule (next-steps "Agreed ground rules") | reword | `L:119`: "Raise the `go` directive only to a version the pinned staticcheck supports; ask Govna to move the pin." Trigger gavel 143. | `go-u/build.sh:966-977` names both remedies |
| 50.i | The build probes utility versions and help. Go probes `--version`, help layout, and the README `### Usage` block. Rust probes `--version` only. Swift probes nothing. | `go-u/build.sh:344-367,543-552,665-846`; `rust-u/build.sh:546-648,742-751`; `swift-u/build.sh:662-751` | CODE with utilities | S | n/a | Hist 1307-1309 | via gavel 142-143 | keep | script; handed to batch 3 (G11) | Known defect confirmed: Swift has no probe, while `swift-u/B:44-53` requires one |
| 50.j | A parent's full build first validates `govna/children.txt`, requires each child's `build.sh` to match its own byte for byte, and runs each child's `./build.sh`. A scoped build skips the children. Go skips `go mod tidy` while `go.work` names a child. | `go-u/build.sh:2132-2184,412-419,2009-2025` | Parents | S | n/a | Hist 1733-1801, 1854 | not in gavel | keep | script; handed to batch 5 (G16b) | Each child build also installs that child's utilities |
| 50.k | DOC has no build. `./build.sh` with no arguments prints usage and exits 0. `--markdown` prints `usage: build` and exits 2. Validation is the two checks that prep runs. | `doc/build.sh:1451-1458`; `Q:14` | DOC | S, A | Under gavel 65-67, the DOC agent's "validation" either checks nothing and reports success, or fails every time | `Q:14`: "define no automated content-validation command" | wrong for DOC: gavel 65-67 | reword | gavel `## Changes`: "In a DOC repository, skip `./build.sh`; prep runs the Markdown checks." Or exclude DOC (question 1). | Known item (grouping review, item 10) |
| 50.l | Failure behavior: every script runs under `set -euo pipefail`. Exit 1 on a failed check, exit 2 on a usage error. Each failure line names a remedy. | e.g. `go-u/build.sh:16,272-287`; `rust-u/build.sh:1172-1207` | all | S | n/a | Spec `## CODE Build Presentation` | gavel 68, 112 | keep | script | none |

### Function 51: isolation, installs, sandbox, side effects

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | gavel | Call | Destination, read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 51.a | Artifacts go to an invocation-owned folder outside the repository: Go `govna-go-build.*`, Rust `govna-rust-target.*` (as `CARGO_TARGET_DIR`), Swift `govna-swift-build.*`. A folder inside the repository is refused. The folder is removed on exit and on HUP, INT, or TERM. | `go-u/build.sh:193-221,369-377`; `rust-u/build.sh:106-239`; `swift-u/build.sh:266-371,775-793` | CODE | S | n/a | Hist v0.91.0: "External temporary roots protect snapshots, token stability, and compiler provenance" | none needed | keep | script | none |
| 51.b | Every full and scoped build installs utilities outside the repository. Go: `$(go env GOPATH)/bin`, by atomic adjacent staging. Rust: `cargo install --locked --root ${CARGO_HOME:-~/.cargo}`. Swift: `${SWIFT_BIN_HOME:-~/.local/bin}`, by atomic staging with a name-collision probe. | `go-u/build.sh:554-569,848-864`; `rust-u/build.sh:267-317,753-783,851-878`; `swift-u/build.sh:526-660` | CODE with utilities | S | n/a | Spec `## Go`, `## Rust`, `## Swift`; README 412-418 | missing; script prints each path | keep | script | In `parle`, a build replaces the installed `parle`, the consultation tool itself |
| 51.c | Builds write inside the repository. Go `go mod tidy` rewrites `go.mod` and `go.sum`. `go fmt` rewrites files and then fails the build. `go fix` rewrites files and the build passes. Rust Clippy, test, and build run without `--locked`, so `Cargo.lock` can change. Swift builds outside prep can create or update `Package.resolved`. | `go-u/build.sh:412-477`; `rust-u/build.sh:708-740`; `swift-u/build.sh:166-170,703-716` | CODE | S causes it; A must report it | A passing Go build has changed the sources and the dependency files. The agent reports a diff it did not write, or misses those changes in its review. | Spec:436-440 (Go: "Run dependency tidying, formatting, fixes"); Hist v0.98.0 (`go fix`) | partly: gavel 79 ("Report every change that differs from the AC") | move | From Spec `## Go` (consumers never receive it) into `B` `## Canonical Build Commands`: "A Go build can rewrite `go.mod`, `go.sum`, and Go sources; a Rust or Swift build can update its lockfile. Report those changes." Trigger gavel 142. | Handed to batch 2 (G5 evidence) |
| 51.d | The Codex sandbox marker `CODEX_SANDBOX=seatbelt` changes full and scoped builds. Installs go to the temp folder and print `not updated:`. Go moves unwritable caches into the temp folder. Rust adds `--offline`. Swift adds `--disable-sandbox`, a module cache in scratch, and `-debug-info-format none`. Prep and release ignore the marker. A sandboxed build counts as a full build. | `go-u/build.sh:379-398,866-902,952-963`; `rust-u/build.sh:241-262,757-762`; `swift-u/build.sh:188-208,670-698` | CODE | S, D decision | n/a | Hist v0.99.0, v0.103.0, v0.104.0 (decisions: never touch the real bin folder from the sandbox; a sandboxed build counts) | missing; not needed | keep | script | Only the Codex marker is detected (question 4) |
| 51.e | Install safety. The destination must be absent or a regular file. An install root inside the repository is refused, and Swift also refuses `$HOME` and `/`. `rust-u/L:142`: "Resolve installed-binary name conflicts before rerunning." | `go-u/build.sh:529-535,848-853`; `rust-u/build.sh:278-315`; `swift-u/build.sh:536-618`; `rust-u/L:142` | CODE | S, A | n/a | Spec:431-432 (Go), 545 (Swift) | via gavel 143 | keep | script; `L` | none |
| 51.f | A failed install is reported. Swift lists the executables already installed (`_report_installed`). Go and Rust stop at the failing utility, so earlier utilities stay replaced. | `swift-u/build.sh:313-330,641-647`; `go-u/build.sh:557-566` | CODE | S | n/a | Hist v0.104.0: "A Swift build whose install fails now exits non-zero" | gavel 80 | keep | script | none |
| 51.g | Go installs the pinned staticcheck into `GOPATH/bin` when it is missing, which needs the network, and reuses a matching install. | `go-u/build.sh:938-964` | Go | S | n/a | Hist v0.99.0 | none needed | keep | script | An external write and a network call on any Go build |
| 51.h | Builds write no Git metadata (`GIT_OPTIONAL_LOCKS=0`). The Rust token uses read-only Git commands. | `go-u/build.sh:3453-3454`; `rust-u/build.sh:1153-1154`; `swift-u/build.sh:849-850` | CODE | S | n/a | Spec:412; Hist v0.80.0 area (lines 869, 902) | none needed | keep | script | none |
| 51.i | `B:71-72` (Go only): "Expect Go prep and release to write Git objects…". Since v0.91.0, every stack's prep (outside a dry run) and release write snapshot objects through the shared `_capture_worktree_tree`. | `go-u/B:71-72`; `go-u/build.sh:2855-2874` | CODE, DOC | H, A | A Rust, Swift, or DOC Director is surprised by unreachable objects | Hist v0.91.0 (shared core) | missing | reword | `B` step 1: say "prep and release", with no stack name. Render for every stack, or cut. Trigger gavel 100. | D7 |
| 51.j | `rust-u/L:141`: "Set `CARGO_HOME` to an external path when isolating binary installation." The Swift Practices give the same advice for `SWIFT_BIN_HOME`. | `rust-u/L:141`; `swift-u/L` Swift Practices | Rust, Swift | A, H | An agent cannot keep a test build from replacing the installed commands | Spec:505, 545 | via gavel 143 | keep | `L`; trigger gavel 143 | none |
| 51.k | `rust-u/L:122`: "Keep Cargo compilation artifacts in the build-managed temporary target." The script already guarantees this. | `rust-u/L:122` | Rust | S | none: 51.a carries it | Spec:503 | n/a | cut | none; `L:124` (diagnostic `--target-dir`) stays with batch 2 (function 49) | none |

### Function 52: Rust validation token

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | gavel | Call | Destination, read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 52.a | A successful full Rust build prints `==> Validation token:` and then `v2:<HEAD or unborn>:<sha256 full>:<sha256 without canon-baseline>`. The hashes cover every Git-visible path (cached and untracked, not ignored) with its type, mode, and content. | `rust-u/build.sh:896-981,1075-1079`; `rust-u/L:133-134` | Rust: all | S | n/a | Since AC4 (`22dd049`), a port from earlier tooling. Arch:61 "specific to Rust". `B:15-26`: Rust builds are slow. | missing | reword | Merge `L:133-134` into `B:30`: "Use the token that the last full build printed." Trigger gavel 100. | none |
| 52.b | Prep takes `-t TOKEN` once, or `GOVNA_PREP_VALIDATION_TOKEN`, and recomputes the token. On an exact match it skips the fallback pre-change build. On any mismatch or a missing token it prints a warning and runs the fallback build (no install). A token never causes an error. | `rust-u/build.sh:1445-1457,1481-1498`; `B:32,35`; `L:135-136,138` | Rust | S | Cost only: one extra full build | Same as 52.a | partly via `B:96` | keep | script | A stale token is safe |
| 52.c | The agent passes the token at Package. `A:347-348` gate this on "Rust validation-token support". `B:30-31` say to use the token "reviewed during Ratify". | `rust-u/A:347-348`; `rust-u/B:30-31,96-98` | Rust | A | Cost only (52.b) | AC29 analog for Go (`c2e34bb`) | `A` lines missing in gavel; `B:96` reachable via gavel 100 | reword | `B:30-31`: drop "during Ratify"; keep `B:96-98` in step 1. Trigger gavel 100. gavel 144 skips phase rules, which makes "Ratify" ambiguous. | none |
| 52.d | `./build.sh refresh-validation-token -b <scratch> -t <token>` runs after a baseline-only audit adoption. It needs a regular `govna/canon-baseline.txt` equal to the scratch copy, the same HEAD, and an unchanged reduced fingerprint. | `rust-u/build.sh:983-1061`; `B:33-34`; `L:137` | Rust | S, A | None under `gavel`: the syncs are stopped, so the trigger cannot occur | AC73-AC74 era (`5e8175e`, `d296a99`) | n/a | cut (the guide lines; the script stays) | none | If `canon-baseline.txt` is cut, refresh fails (`rust-u/build.sh:1001`) and the token changes once (harmless) |
| 52.e | The token hashes `govna/canon-baseline.txt` separately, so a baseline-only change can be refreshed. | `rust-u/build.sh:952-954` | Rust | S | n/a | 52.d | n/a | keep | script | Machine dependency (section 3) |
| 52.f | `--no-build`/`-B` is refused for Rust except with a dry run. | `rust-u/build.sh:1420-1423`; `B:42`; `L:132` | Rust | S | None: the script refuses it with a message | Spec `## What prep does` | n/a | cut (the guide lines) | none | none |
| 52.g | Prep `-v` streams each phase's output. The default mode replays a failed phase's log. | `rust-u/build.sh:1344-1365`; `B:40-41` | Rust | S, A | Slower diagnosis | none found | n/a | reword | Keep `B:40`; cut `B:41`, which only describes the script | none |
| 52.h | Lines that describe the script: "recompute HEAD…", "one post-change full build", "reuse one prep-owned Cargo target", "keep prep responsible for cleanup". | `B:36-39`; `L:139-140` | Rust | S | None: the script carries them; Spec:499-520 keeps the maintainer copy | Spec `## Rust` | n/a | cut | none | Description, not an instruction |
| 52.i | `A:347-348` profile lines on the token | `rust-u/A:347-348` | Rust | A | None: 52.c's destination carries them | Hist v0.67.0 (line 1335: "Validation-token rules render only for the Rust stack") | missing | cut | Covered by `B:96-98` through gavel 100 | none |
| 52.j | A token proves only "same Git-visible state as a passing full build". Scoped builds print none. Sandboxed builds keep it. | `rust-u/build.sh:1075-1082`; Hist v0.103.0 | Rust | S | n/a | Hist v0.103.0 decision | n/a | keep | script; handed to batch 2 (G5) | none |

### Function 57: stack release adapters

| ID | Requirement | Source | Profiles | Owner | Failure if lost | Reason found | gavel | Call | Destination, read trigger | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| 57.a | Go prep is bookkeeping only and runs no Go command. It finds the version targets: the primary `cmd/<module base>/main.go`, or the single utility, its README `### Usage` line, and `internal/templates/version.go`. It runs the bare-identifier scan and the `plan.md` check before any write. It validates the full message. | `go-u/build.sh:1441-1544,1645-1719` | Go | S | n/a | Arch:61; Spec:582-587 | gavel 100, 111 | keep | script | none |
| 57.b | `B:70`: "Keep Go prep free of canonical build, Go build, and Go dependency commands." | `go-u/B:70` | Go | maintainer text | None: the consequence (build before prep) is gavel 111 | Spec:584 | gavel 111 | cut | none | A maintainer rule in a consumer file |
| 57.c | Go with several utilities: prep bumps only the primary utility, and only to the release tag. It warns about and skips the secondary utilities. Every utility must hold one strict version. | `go-u/build.sh:1662-1688,1730-1754` | Go with utilities | S | n/a | `B:43,53` | via gavel 142 | keep | script; handed to batch 3 | Known defect confirmed: Go prep writes release metadata before compiling anything (`B:51`), and it changes the primary utility's declaration (`B:53`) |
| 57.d | The Go release compiles each `cmd/*` from clean committed HEAD (`-mod=readonly -buildvcs=true`). It validates the version, the help, and provenance (`vcs.revision`=HEAD, `vcs.modified=false`), installs atomically, and rechecks the installed utilities. Then it tags. A failure after the commit prints "no tag or push was attempted; rerun the same two-argument release command", and the rerun reuses the commit. | `go-u/build.sh:1158-1176,1254-1382`; core `go-u/build.sh:3013-3016` | Go with utilities | S, D | n/a | AC63 (`f65648d`), AC65 (`1f3424c`) | gavel 118 (report and stop) | keep | script | Earlier utilities may already be replaced when a later one fails |
| 57.e | A Go library (no `cmd/*/main.go`) is released by its tag alone. | `go-u/build.sh:1294-1297` | Go without utilities | S | n/a | Arch:59; Hist 1784 | n/a | keep | script | Swift library: passes. Rust library: fails (50.g). |
| 57.f | Rust prep needs one root `[package]`, no workspace, and one literal version. It bumps that version, refreshes `Cargo.lock` (`cargo check`), and runs the fallback build when the token is stale. After the writes it runs `./build.sh` in a new process, which installs utilities and builds the children. Verification allows `Cargo.lock` to change. | `rust-u/build.sh:1267-1325,1367-1466` | Rust | S | n/a | Spec:513-516 | via gavel 100 | keep | script | Side effects: utilities installed during prep, child builds |
| 57.g | `B:105`: "Approve the interactive prompt to commit, compile, validate, install, tag, and push." The Rust and Swift releases compile and install nothing (no-op `_release_stack_after_commit`). | `rust-u/B:105`; `rust-u/build.sh:1581-1583`; `swift-u/build.sh:1072-1074` | Rust, Swift | H, A | The Director expects a release install that never happens; in fact prep did the install | Hist v0.91.0 ("retaining its own builds") | n/a | reword | `B:105` per stack: Go "commit, compile, install, tag, push"; Rust and Swift "commit, tag, push". Trigger gavel 100. | D6 |
| 57.h | Swift prep runs a pre-change build (no install). Before any write it checks `Package.resolved` (`swift package resolve --force-resolved-versions`), which a leaf package with dependencies must have. It changes no version file. After the writes it runs a build that installs. `-B` skips both builds. Prep builds use `--force-resolved-versions`. | `swift-u/build.sh:936-1030,166-170` | Swift | S | n/a | Spec:539-543,584 | none | keep | script | `-B` is accepted but documented nowhere for consumers. Children are built twice. |
| 57.i | The Swift release checks the CHANGELOG row only. It compiles and installs nothing. The branch push is `push origin HEAD`. | `swift-u/build.sh:1080-1119` | Swift | S | n/a | Spec:326-327 | n/a | keep | script | none |
| 57.j | DOC prep and release run no build. The version is SemVer or dated `vYY.MM.DDa`. The tag is annotated. Prep runs the bare-identifier scan and the `plan.md` check before writes. | `doc/build.sh:117-300,1466-1498` | DOC | S | n/a | Spec `## DOC Release` | gavel 100 | keep | script; dated tags go to batch 1 (53) | Known: prep's version check is looser (`doc/build.sh:253`) |
| 57.k | Check the release message against release's rules before prep. Rust, Swift, and DOC prep do not reject `|` or a newline (D2). `fit` applies every rule in every script. | `go-u/A:378`; `doc/Q:19`; `rust-u/build.sh:1238-1253`; `swift-u/build.sh:919-926`; `doc/build.sh:257-258` | Rust, Swift, DOC | A | AC files are deleted, then release refuses, and prep cannot rerun | none found for the prep gap | missing (gavel 114 checks only the AC references) | move | gavel 114: "…and check it with `./build.sh fit`." Trigger: Package. | D2 |
| 57.l | Stop when prep fails, and report what prep already wrote and deleted. Rust and Swift prep delete files before a build that can fail. | `rust-u/build.sh:1389-1394`; `swift-u/build.sh:1022-1027` | Rust, Swift (Go and DOC: verification only) | A, D | The agent reruns or "fixes" prep, and the deleted AC files are lost for good | none found | partly: gavel 112, 118 cover a failed check and a failed release | reword | gavel 118: "…when prep or the release command fails…" Trigger: Package. | D1 |
| 57.m | Install timing differs by stack. Go installs at release, from the committed HEAD. Rust and Swift install during prep's post-change build, from the uncommitted prepared tree. A declined release still leaves the new binaries installed. | `go-u/build.sh:1287-1382`; `rust-u/build.sh:1393-1394`; `swift-u/build.sh:1023-1024` | CODE with utilities | S | n/a | Hist v0.103.0 ("prep's post-change build installs outside the marker") | none | keep | script | none |
| 57.n | Prep and release ignore the sandbox marker, so they install into the real folders. | `rust-u/build.sh:245-250`; `swift-u/build.sh:191-196`; Go: no marker check in `go-u/build.sh:1287-1382` | CODE | S, D | n/a | Hist v0.99.0 decision | none | keep | script | An agent-run release inside a sandbox can fail after the commit (question 4) |
| 57.o | Prep and release refuse a local override that points at a declared child. Go: `replace` with a path, or `go.work use`. Rust: `path=`, `[patch]`, or `.cargo/config`. Swift: `.package(path:)`, or edit mode. | `go-u/build.sh:2027-2061`; `rust-u/build.sh:1615-1671`; `swift-u/build.sh:1121-1163` | Parents | S | n/a | Hist 1779-1801 | n/a | keep | script; handed to batch 5 (G16b) | none |
| 57.p | Prep's nested builds re-run the child builds: Rust once (the post-change `./build.sh`), Swift twice. The children inherit `GOVNA_PREP_CARGO_TARGET_DIR` or `GOVERNA_SWIFT_*`. | `rust-u/build.sh:1393-1394`; `swift-u/build.sh:1020-1024,890-892` | Rust and Swift parents | S | n/a | none found | none | keep | script; handed to batch 5 | Child installs happen during parent prep |
| 57.q | Go prep refuses a tag of v2 or later unless the `go.mod` module path ends in `/v<major>`, and prints both remedies. | `go-u/build.sh:1620-1641` | Go | S | n/a | Spec:476 | none | keep | script | none |

## 3. Machine-readable dependencies

| Dependency | Writer | Reader | Accepted form | Failure behavior | Replacement in `gavel` |
|---|---|---|---|---|---|
| `govna/children.txt` | `govna apply --child`, Director | all CODE `build.sh` (`_children_validate`, `_build_children`, `_children_dirs`), binary | `govna-children-v1` header; final newline; unique, byte-sorted, normalized relative paths | Build, prep, and release fail with a recovery line | Keep while parents are supported (batch 6) |
| `govna/canon-baseline.txt` | render, apply | Rust token (excluded from the reduced hash); `refresh-validation-token` (regular file, `cmp` to scratch) | Any content; must be a regular file for refresh | Refresh exits 1; token unaffected | Cutting it breaks only refresh, which is unreachable without syncs |
| Rust token `v2:<40hex or unborn>:<64hex>:<64hex>` | full Rust build stdout after `==> Validation token:` | prep `-t`/`--validation-token` (exact string match), env `GOVNA_PREP_VALIDATION_TOKEN`; refresh regex `rust-u/build.sh:997` | Exact; refresh also needs the regex | Mismatch: fallback build with a warning. Malformed token at refresh: exit 1. SHA-256 repositories: the refresh regex rejects the 64-hex HEAD (unverified). | Keep; `B:30` reworded |
| `GOVNA_PREP_VALIDATION_TOKEN` (env) | caller | Rust prep; Go prep refuses when it is set (`go-u/build.sh:1463-1466`) | Rust: token. Go: must be empty. | Go prep exits 1 if a Rust value is still exported (D9) | Agent uses `-t` only |
| Go `const programVersion = "X.Y.Z"` in `cmd/<n>/main.go` | agent; prep (primary) | build, prep, release | One declaration (a grouped `const` is allowed), strict SemVer | Build or release exits 1 with a remedy | Keep; `L:116` (batch 3) |
| Go primary utility `cmd/<module base without /vN>/main.go` | `go.mod` module line | prep | Exact directory name | Without a primary, no bump and a warning | Batch 3 |
| Go `cmd/<n>/README.md` `### Usage` ```` ```text ```` block | agent; prep rewrites line 1 | build help probe, prep | Byte-equal to the help; line 1 `<n> v<ver>` | Build or prep exits 1 | Batch 3 |
| `--version` output `<id> v<ver>\n` on stdout only, exit 0 | utility code | Go and Rust builds; Go release | Exact | Exit 1 with a remedy | Batch 3; Swift has no reader |
| Go module major `/vN` | `go.mod` | Go prep | A tag of v2 or later needs the suffix | Prep exits 1 | Script |
| `internal/templates/{base/,version.go,CHANGELOG.md}` | Govna's own layout | Go prep and release | `const TemplateVersion = "…"` | Bumped and verified when present | Fires in any Go consumer with that layout (low risk) |
| Rust `Cargo.toml` | agent | build, prep, release | Literal `[[bin]]` name and path; one root `[package]`; no `[workspace]`; one literal `version` | Exit 1 (50.g) | `L:116-117` |
| Rust `tests/<bin>_cli.rs`; `PROGRAM_VERSION: &str = "X.Y.Z";` once per bin path; no orphan declaration | agent | Rust build | Exact | Exit 1 | `L:116-118` |
| Swift executable products (`swift package describe --type json`); `Package.resolved` | agent, SwiftPM | Swift build and prep | Safe unique names; resolved file required for a leaf package with dependencies | Exit 1 | `L` Swift Practices |
| Env `CODEX_SANDBOX=seatbelt` | Codex | all CODE builds | Exact value | Sandboxed path | Script |
| Env `GOVNA_PREP_CARGO_TARGET_DIR`, `GOVERNA_SWIFT_PREP`, `GOVERNA_SWIFT_INSTALL` | prep (internal) | nested builds | Rust: absolute path outside the repository named `govna-rust-target.*` | Exit 1 | Script-internal (Swift spells it `GOVERNA`) |
| Env `CARGO_HOME`, `SWIFT_BIN_HOME`, `GOPATH`, `GOTOOLCHAIN`, `GOWORK`, `TMPDIR`, `STATICCHECK_CACHE`, `GOCACHE` | user | builds | Absolute, outside the repository | Refusal with a remedy | `L` |
| Exit statuses | scripts | agent | 0 pass; 1 failure; 2 usage. DOC `./build.sh` with no arguments exits 0 and checks nothing. | n/a | gavel 68; 50.k |
| Output `==> To release, run: ./build.sh vX.Y.Z+1 "<release message>"` | Go, Rust, and Swift builds | agent, Director | A hint only | Release refuses an unprepared repository (D5) | gavel 117 overrides it |
| Output `release command:` and `./build.sh <tag> '<msg>'` | prep | agent (gavel 117) | Two arguments, shell-quoted | n/a | Batch 5 |
| Subcommands `prep`, `fit`, `refresh-validation-token` (Rust); release dispatch | scripts | agent | Go and Rust `^v\d+\.\d+\.\d+$`; Swift glob `v[0-9]*.[0-9]*.[0-9]*`; DOC adds a letter suffix; a Rust `[[bin]]` named like a tag is rejected | Usage error | Batch 1 (53) |
| Child pointer sentence `This repository is a Govna child repository.` | render | bare-identifier scan `go-u/build.sh:2249-2251` | Line prefix | Wrong scan scope | Known; batch 6 |

## 4. Handoffs

Checked:

| Row | Result |
|---|---|
| 26, 49-52, 57 (what was checked, what changed, reuse) | Builds change inputs: Go tidy, fmt, and fix; Rust `Cargo.lock`; Swift `Package.resolved`; installs (51.b, 51.c). Reuse is exact-state only, through the Rust token. Go reuses nothing at prep. Swift always rebuilds unless `-B`. DOC has no build. gavel 66 (skip the build after Markdown-only edits) is safe for Rust and Swift, because their prep rebuilds. For Go it is load-bearing, because prep and release run no tests. |
| 37-44, 50, 51 (obligations versus build checks) | Enforced: Go `programVersion`, the staticcheck pin, and `GOTOOLCHAIN`; Rust `[[bin]]`, `PROGRAM_VERSION`, `--version`, fmt, Clippy, and tests; Swift 6, formatter, warnings as errors. Not enforced: godoc and rustdoc comments, `unsafe` docs, dependency pins, `Cargo.lock` tracked, `.swiftpm/` tracked, stale import scan. |
| 43, 45-47, 50, 51, 55, 57 (discovery to install) | Go: whole chain, with the README rewrite at prep and recheck plus provenance at release. Rust: no help probe; `cargo install` rebuilds, so the installed file is never probed. Swift: no version or help probe. Confirms the known defect. |
| 52, 61, 62 (refresh after a baseline-only change) | Refresh requires an identical HEAD, an identical reduced fingerprint, and an installed baseline equal to the scratch copy (`rust-u/build.sh:995-1036`). Under `gavel` the trigger is gone. |
| 09, 12, 26, 35, 43, 50, 58-64 (child validation state) | The parent full build runs the child builds; a scoped build skips them. Rust and Swift prep re-run them (57.p). Override refusal is a stack hook (57.o). |

Passed on:

- Batch 2 (G5, function 49):
  - 51.c: builds write sources and lockfiles.
  - 50.b: the definition of a full build.
  - `rust-u/L:123-124`: diagnostic `cargo` rules.
  - The Go facts in the first row above.
- Batch 3 (G11):
  - Utility versions differ by stack. Go ties the primary utility to the tag. Rust never bumps `PROGRAM_VERSION`. Swift has none.
  - `rust-u/B:15-26` ("Rust Compilation Reuse") is maintainer research text in a consumer file. Recommend a cut; gavel 29-30 already require an AC for dependency and CI decisions.
  - `go-u/L:119`, as 50.h.
- Batch 5:
  - D1 (failure after partial writes, in the shared prep core's callers).
  - D2 (`_validate_changelog_shape` rejects a raw `|` only after the writes).
  - D3 (git-state checks); 57.o and 57.p (children).
  - Swift's `push origin HEAD`.
  - Agree the boundary: I treated each stack's `prep_main`/`prep_run` input checks as mine and the shared fragments as yours.
- Batch 6:
  - Rust without utilities has no reachable package state (50.g).
  - `canon-baseline.txt` is a Rust script input (52.d).
  - `children.txt` is read by every CODE script.
- Batch 1:
  - 57.k (`fit` before prep).
  - gavel 106 (`main` only) is not enforced by any script; only a detached HEAD is refused.

## 5. Script defects

Each was confirmed by reading code. None was reproduced.

- **D1 (High, new).** Rust and Swift prep delete AC files and sweep `plan.md`, then run a full build that
  can fail: `rust-u/build.sh:1389-1394`, `swift-u/build.sh:1022-1027`. Nothing is rolled back. A rerun is
  refused by `_changelog_prep_check` ("already has a row") and by AC selection (no file). The deleted
  content survives only as unreachable blobs of `_prep_plan_begin`'s snapshot (`go-u/build.sh:3234-3253`
  in the shared core), and that tree hash is never printed.
- **D2 (Medium; extends known).** Rust, Swift, and DOC prep check only for an empty message and 80 bytes:
  `rust-u/build.sh:1238-1253`, `swift-u/build.sh:919-926`, `doc/build.sh:257-258`. Spec:586 requires a
  single-line, table-safe message. Release refuses `|` and newlines (`rust-u/build.sh:1545-1548`,
  `swift-u/build.sh:1096-1099`, `doc/build.sh:140-143`). Go prep uses `_validate_release_message`
  (`go-u/build.sh:155-177,1451`).
- **D3 (Low).** Rust and Swift prep skip the "nothing to release" check that Spec:587 requires of every
  stack: `rust-u/build.sh:1255-1265`, `swift-u/build.sh:928-934`. Compare `go-u/build.sh:1546-1588` and
  `doc/build.sh:186-213`.
- **D4 (Medium).** A Go scoped build runs fmt, fix, vet, tests, and staticcheck only on `./cmd/<target>`
  (`go-u/build.sh:400-405`). Spec:482 says "retaining package-wide shared validation". Rust (`--lib`) and
  Swift (package-wide tests) do keep it.
- **D5 (Low).** After each build the script prints `==> To release, run: ./build.sh vX.Y.(Z+1)
  "<release message>"` (`go-u/build.sh:571-575`, `rust-u/build.sh:1083-1087`, `swift-u/build.sh:753-759`).
  That command skips prep, always picks a patch version, and fails without prep.
- **D6 (Low, docs).** `B:105` promises compile and install at release for Rust and Swift, which do neither.
- **D7 (Low, docs).** `B:71-72` say Git snapshot objects are written for Go only. Every stack writes them.
- **D8 (Low; known item).** DOC `./build.sh` with no arguments exits 0 after printing usage
  (`doc/build.sh:1451-1458`).
- **D9 (Low).** Go prep fails when `GOVNA_PREP_VALIDATION_TOKEN` is set in the environment
  (`go-u/build.sh:1463-1466`). A value exported for Rust work blocks Go prep.
- **D10 (Low, not run).** Swift `prep --dry-run` runs `swift package resolve --force-resolved-versions`
  (`swift-u/build.sh:1000-1004,944-947`). That can write `.build/` (ignored) and use the network. The Go,
  Rust, and DOC dry runs write nothing.
- **Known items, confirmed:**
  - The Rust library or `cargo init` default fails (`rust-u/build.sh:519-521`).
  - Swift has no version probe (`swift-u/build.sh:662-751`).
  - Prep accepts versions that release refuses: `rust-u/build.sh:1240`, `swift-u/build.sh:921`,
    `doc/build.sh:253`.
  - Go prep writes release metadata before any compile (`go-u/build.sh:1441-1544`, against `B:51`).

## 6. Questions for the Director

1. Does `gavel` cover DOC? gavel 65-67 do not work there (50.k).
   - Recommendation: add one DOC line under `## Changes` that says to skip `./build.sh`, because prep runs
     the checks.
2. Should `gavel` carry a stopgap for D1 and D2 until Govna fixes them?
   - Recommendation: move the `fit` check into gavel 114 (57.k), and extend gavel 118 to cover a failed
     prep (57.l).
   - Report D1 to Govna as High: delete AC files only after the post-change build, or print the snapshot
     tree.
3. Should Govna fix D4 (the Go scoped scope) or the spec wording?
   - Recommendation: fix the spec or the script in Govna. `gavel`'s full-build definition (50.b) makes it
     harmless here.
4. Only `CODEX_SANDBOX` is detected. A Claude Code sandbox that blocks `GOPATH/bin` would fail an ordinary
   build at the install step, and an agent-run Go release after its commit.
   - Recommendation: no `gavel` text. Open a Govna idea only if a Claude session hits it.

## 7. Evidence limits

- Nothing was executed except `govna render` into `scratchpad/renders-b4/`.
- The following are inferred from tool behavior, not observed: Rust `Cargo.lock` and Swift
  `Package.resolved` writes, `.build/` from SwiftPM, the SHA-256 token regex case, and signal-trap behavior
  across nested `_run_isolated` calls.
- Govna `history.md` starts in the v0.5x range. The token, refresh, `[[bin]]`, and `_cli.rs` rules date from
  the AC4 import (`22dd049`, 2026-08-24). Their original reason was not found; 52.a gives the inferred
  reason (Rust build cost, `B:15-26`).
- The child pin files (`internal/canon/assets/profile/children/pins/`) and the shared prep and release core
  were read only at their boundaries.
- Rust-u-k and Swift-k docs were rendered but not diffed beyond `build.sh`. Batch 6 owns them.
