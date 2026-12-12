# Findings by kind

Source: 23 reviewer answers from the `parle` trial sessions of 2026-12-10, sorted by a sub-agent. 184 rows.

## How to read the table

- One row per numbered or bulleted finding. Severity `none` marks a finding written outside the numbered list.
- `id` is `<answer>.<the reviewer's number>`. Answer 7 has two parts, `7A` and `7B`.
- `rnd`: round inside one review series. `sev`: as the reviewer gave it.
- `normal`: yes, no, unclear. For a TEST row it describes the behavior that the weak test guards.
- `sib`: `-` none. `sib` = later round, same kind of hole next to an earlier fix, or the same hole still open. `fix` = defect inside or caused by an earlier fix (also a sibling). `carry` = first round, but an earlier review of another draft or stage raised the same hole (not a sibling).
- `sure`: `n` marks a judgment call on kind or consequence.
- SETUP also covers odd input. A secret in a changed file or request counts as normal use.
- Seven rows say Git may run a configured filter or write to the repository. They are filed as `loss` with `sure` = `n`.
- No row: answer 11 (live smoke check of a planted claim), answer 16's opening line about `-b`, and items the reviewer marked closed with no new defect (7A items 3 and 4, 15 items 3 and 4).
- Answer 23 is labelled round 1 but checks round 1 fixes, so it is round 2.

| id | ans | stage | change | rnd | sev | kind | normal | conseq | sib | sure | summary |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1.1 | 1 | plan | early-draft | 1 | Critical | LEAK | yes | leak | - | y | Request text from `-r` sent unmasked and with no size limit. |
| 1.2 | 1 | plan | early-draft | 1 | High | SETUP | no | loss | - | n | Git flags leave clean filters, fsmonitor and partial-clone fetch able to run or write. |
| 1.3 | 1 | plan | early-draft | 1 | High | LEAK | yes | leak | - | y | Line-by-line masking exposes PEM key bodies and can corrupt the diff. |
| 1.4 | 1 | plan | early-draft | 1 | High | SETUP | no | leak | - | y | Memory folder or `PARLE_STATE` inside the working tree gets attached automatically. |
| 1.5 | 1 | plan | early-draft | 1 | High | SETUP | no | wrong-output | - | n | Filename with a line break can forge a `---` line or header section. |
| 1.6 | 1 | plan | early-draft | 1 | High | SPEC | yes | wrong-output | - | y | "Whole working tree" promise wider than one HEAD-to-tree diff; staged, base, submodule gaps. |
| 1.7 | 1 | plan | early-draft | 1 | High | RACE | unclear | wrong-output | - | n | Overlapping exchanges or a stale scan overwrite the baseline; 50-name cap hides files. |
| 1.8 | 1 | plan | early-draft | 1 | Medium | SETUP | unclear | wrong-output | - | y | Memory folder lookup wrong for worktrees, env overrides, custom dirs, varying `CODEX_HOME`. |
| 1.9 | 1 | plan | early-draft | 1 | Medium | SPEC | yes | crash-or-stop | - | n | State, lock, budget and cleanup effects of a refused review left undefined. |
| 1.10 | 1 | plan | early-draft | 1 | Medium | SPEC | yes | wrong-output | - | y | Default questions let a plan pass while omitting part of the user's request. |
| 1.11 | 1 | plan | early-draft | 1 | Medium | PROCESS | yes | none-yet | - | y | Split and report-rule change read as settled, but are user decisions. |
| 1.12 | 1 | plan | early-draft | 1 | Medium | TEST | yes | none-yet | - | y | Many acceptance tests can pass without the promised behavior. |
| 2.1 | 2 | plan | early-draft | 2 | High | SETUP | no | loss | sib | n | Dirty submodules run `git status`; `--no-index` step inherits repo config and env. |
| 2.2 | 2 | plan | early-draft | 2 | High | SETUP | no | leak | sib | y | Repo-local `PARLE_STATE` or `TMPDIR` puts `memory.json` and old answers in the attachment set. |
| 2.3 | 2 | plan | early-draft | 2 | High | LOGIC | yes | wrong-output | fix | y | Whole-side masking makes a credential-only change vanish; tree reported as matching base. |
| 2.4 | 2 | plan | early-draft | 2 | High | SPEC | yes | wrong-output | sib | y | Omitted-only tree has contradictory outcomes; rename and symlinked-parent reads undefined. |
| 2.5 | 2 | plan | early-draft | 2 | High | RACE | unclear | wrong-output | sib | y | Global merge lets an older scan overwrite or delete a newer entry. |
| 2.6 | 2 | plan | early-draft | 2 | Medium | ERRORS | yes | crash-or-stop | fix | n | New snapshot lost on fallback, strands caller folder; huge reads held under lock. |
| 2.7 | 2 | plan | early-draft | 2 | Medium | SPEC | no | none-yet | sib | y | Header guard only checks a substring, not delimiter or position. |
| 2.8 | 2 | plan | early-draft | 2 | Medium | SPEC | yes | wrong-output | sib | y | Codex scope overstated; folder presence taken as memory enabled; partial scan looks empty. |
| 2.9 | 2 | plan | early-draft | 2 | Medium | TEST | yes | none-yet | sib | y | Tests miss exact 10 MiB boundary, model validation, doc promises, scan cap. |
| 3.1 | 3 | plan | early-draft | 3 | High | SETUP | no | loss | sib | n | Split index gets an mtime write; Git 2.43 lacks the lazy-fetch guard. |
| 3.2 | 3 | plan | early-draft | 3 | High | SETUP | no | leak | sib | y | `TMPDIR` inside worktree lets one review send another caller's in-progress copies. |
| 3.3 | 3 | plan | early-draft | 3 | Medium | RACE | no | wrong-output | sib | y | Hash-only compare misses H0-H1-H0; older scan overwrites newer entry. |
| 3.4 | 3 | plan | early-draft | 3 | Medium | ERRORS | unclear | crash-or-stop | sib | y | Git gets 60s per call, so collection can hold lock past the deadline. |
| 3.5 | 3 | plan | early-draft | 3 | Medium | SPEC | no | none-yet | sib | y | Rules-only payload plus `---` still passes the header guard. |
| 3.6 | 3 | plan | early-draft | 3 | Medium | SETUP | no | wrong-output | fix | y | Case-insensitive temp volume merges `Foo` and `foo`; submodule-only change reads as clean. |
| 3.7 | 3 | plan | early-draft | 3 | Medium | SETUP | no | wrong-output | sib | y | Symlink at an intermediate path component redirects the memory scan. |
| 3.8 | 3 | plan | early-draft | 3 | Medium | TEST | yes | none-yet | sib | y | Size-boundary test uses source file, not sent patch; sentinel checks too loose. |
| 4.1 | 4 | plan | early-draft | 1 | High | SETUP | no | loss | carry | n | Clean filter decision still open; test misses `core.worktree` redirect. |
| 4.2 | 4 | plan | early-draft | 1 | High | SPEC | yes | wrong-output | carry | y | Review can succeed with no diff or partial diff and not say so. |
| 4.3 | 4 | plan | early-draft | 1 | High | SETUP | no | leak | carry | y | `CODEX_HOME` or Claude memory dir inside the tree reaches reviewer via diff or `-f`. |
| 4.4 | 4 | plan | early-draft | 1 | Medium | LEAK | yes | leak | - | y | Auto-sharing sends unignored local config or unknown-format secrets to reviewer and fallback. |
| 4.5 | 4 | plan | early-draft | 1 | Medium | TEST | no | none-yet | carry | y | Header tests skip new caller-controlled fields (root, skipped-path notices). |
| 4.6 | 4 | plan | early-draft | 1 | Medium | TEST | yes | none-yet | - | y | Fixtures cannot tell working-tree comparison from an index-based one. |
| 4.7 | 4 | plan | early-draft | 1 | Medium | TEST | yes | none-yet | - | y | Package tests check assembly, not what fallback receives or temp copies hold. |
| 4.8 | 4 | plan | early-draft | 1 | Medium | SPEC | yes | none-yet | - | y | Refusal cases mixed; memory scan on refusal contradicts README's one-line promise. |
| 4.9 | 4 | plan | early-draft | 1 | Medium | SPEC | yes | wrong-output | carry | y | Two baselines and their failure behavior undefined; later report can miss or repeat. |
| 4.10 | 4 | plan | early-draft | 1 | Medium | TEST | no | none-yet | - | y | Test passes if partial scan drops unread entries; state path safety unchecked. |
| 4.11 | 4 | plan | early-draft | 1 | Medium | SPEC | unclear | wrong-output | carry | y | Summary claims more than known Claude and Codex memory locations support. |
| 4.12 | 4 | plan | early-draft | 1 | Medium | SPEC | yes | none-yet | carry | y | Final-report rule covers unresolved findings only; gap against request not recorded. |
| 4.13 | 4 | plan | early-draft | 1 | Low | TEST | yes | none-yet | - | y | Several tests pass with a documented entry point or promise missing. |
| 4.14 | 4 | plan | early-draft | 1 | Low | PROCESS | yes | none-yet | - | y | Plans too long; repeated text; "other than this plan" reads as edit permission. |
| 5.1 | 5 | plan | early-draft | 2 | High | SETUP | no | leak | sib | y | `core.worktree` can point collection at a different checkout. |
| 5.2 | 5 | plan | early-draft | 2 | Medium | TEST | yes | none-yet | sib | y | Omission notice enforced for some omissions only; docs still promise every new file. |
| 5.3 | 5 | plan | early-draft | 2 | Medium | TEST | no | none-yet | fix | y | Filter test can pass without exercising both `clean` and `process` filters. |
| 5.4 | 5 | plan | early-draft | 2 | Medium | TEST | yes | none-yet | sib | y | Tests pass if fallback rebuilds package or raw bytes sit in scratch mid-call. |
| 5.5 | 5 | plan | early-draft | 2 | Medium | SPEC | yes | none-yet | fix | y | Revised sentence gives invalid args and lock contention the exchange-limit message. |
| 5.6 | 5 | plan | early-draft | 2 | Medium | SPEC | yes | none-yet | sib | y | Allowed Codex paths ambiguous; Out Of Scope says one store, test supports two. |
| 5.7 | 5 | plan | early-draft | 2 | Low | TEST | yes | none-yet | sib | y | Base-versus-HEAD and NUL-position fixtures too weak to prove behavior. |
| 5.8 | 5 | plan | early-draft | 2 | Low | TEST | yes | none-yet | sib | y | Doc test passes with stale "only `-f` shares files" text left in. |
| 6.1 | 6 | plan | early-draft | 3 | High | SETUP | no | leak | fix | y | `core.worktree` set to parent passes the new guard; sibling files enter diff. |
| 6.2 | 6 | plan | early-draft | 3 | Medium | TEST | no | none-yet | sib | y | Directory-swap test passes if the changed file is silently dropped. |
| 6.3 | 6 | plan | early-draft | 3 | Low | TEST | yes | none-yet | sib | y | Exact 10 MiB limit still tested away from real staging. |
| 6.4 | 6 | plan | early-draft | 3 | Low | TEST | yes | none-yet | sib | y | Stale-text check covers help and guide, not README and arch. |
| 7A.1 | 7 | plan | early-draft | 4 | Low | TEST | yes | none-yet | fix | y | New "reads no file outside checkout" assertion too broad; `-p` plan may be outside. |
| 7A.2 | 7 | plan | early-draft | 4 | Low | TEST | yes | none-yet | sib | y | Production diff cutoff still unpinned; an 11 MiB default would pass. |
| 7B.1 | 7 | plan | AC20 | 1 | Medium | ERRORS | no | wrong-output | - | n | Header rejection fires after version probe, session records and scratch staging. |
| 7B.2 | 7 | plan | AC20 | 1 | Medium | TEST | no | none-yet | - | y | Guard tests miss header without file section and the `x\n---\ny` filename. |
| 7B.3 | 7 | plan | AC20 | 1 | Low | TEST | yes | none-yet | - | y | Regression suite and live smoke test pass on old code. |
| 7B.4 | 7 | plan | AC20 | 1 | Low | PROCESS | yes | none-yet | - | y | Plan length: drop function names, fake-CLI mechanics, generic exclusions. |
| 8.1 | 8 | plan | AC20 | 2 | High | ERRORS | no | wrong-output | sib | n | Promised untouched state conflicts with setup done before header is built. |
| 8.2 | 8 | plan | AC20 | 2 | Medium | TEST | no | none-yet | sib | y | Malformed-header cases vague; snapshot skips directories and metadata. |
| 8.3 | 8 | plan | AC20 | 2 | Medium | TEST | yes | none-yet | sib | y | Delivery tests count calls only; no caller opt-out case. |
| 8.4 | 8 | plan | AC20 | 2 | Medium | SPEC | yes | wrong-output | - | y | Rule 2 names packaging not in this release; reviewer may skip caller's questions. |
| 8.5 | 8 | plan | AC20 | 2 | Low | TEST | no | none-yet | sib | y | Filename test passes even if reviewer cannot read the staged copy. |
| 8.6 | 8 | plan | AC20 | 2 | Low | TEST | yes | none-yet | sib | y | Vocabulary check already passes; doc promises have no positive assertions. |
| 8.7 | 8 | plan | AC20 | 2 | Low | SPEC | yes | none-yet | sib | y | Summary's "nothing else changes" ignores new refusal and path quoting. |
| 8.8 | 8 | plan | AC20 | 2 | Low | PROCESS | yes | none-yet | sib | y | Plan repeats lines; scope entries should be one per file. |
| 9.1 | 9 | plan | AC20 | 3 | Medium | TEST | no | none-yet | sib | y | Case dropped: rules block present only after first `---`. |
| 9.2 | 9 | plan | AC20 | 3 | Medium | TEST | yes | none-yet | sib | y | Fallback test skips the absent-first-reviewer route. |
| 9.3 | 9 | plan | AC20 | 3 | Low | TEST | yes | none-yet | sib | y | Live check can pass without reviewer using the attachment, or via a fallback reviewer. |
| 9.4 | 9 | plan | AC20 | 3 | Low | TEST | yes | none-yet | fix | y | Revision dropped vocabulary check on changed README and arch lines. |
| 9.5 | 9 | plan | AC20 | 3 | Low | SPEC | yes | none-yet | sib | y | Summary preservation promise still omits the new refusal. |
| 10.1 | 10 | code | AC20 | 1 | Medium | LOGIC | no | wrong-output | - | y | `checkHeader` accepts prefix alone, heading without rows, any later `---`. |
| 10.2 | 10 | code | AC20 | 1 | Low | OTHER | yes | none-yet | - | n | Check copies whole request body on each attempt; requests have no size cap. |
| 10.3 | 10 | code | AC20 | 1 | Low | TEST | yes | none-yet | - | y | AT2 checks rules per call but not which request each call got. |
| 10.4 | 10 | code | AC20 | 1 | Low | TEST | yes | none-yet | carry | y | Word filter scans only some changed doc lines. |
| 10.5 | 10 | code | AC20 | 1 | Low | PROCESS | yes | none-yet | - | y | Two doc hunks exceed In Scope; README drops condition on "no issues". |
| 10.6 | 10 | code | AC20 | 1 | none | TEST | no | none-yet | - | y | AT4 session-file check narrow; AT5 misses missing-row and later-separator cases. |
| 12.1 | 12 | plan | AC18 | 1 | High | RACE | no | leak | carry | y | Directory swapped for symlink during capture deferred; outside files can be sent. |
| 12.2 | 12 | plan | AC18 | 1 | High | LEAK | unclear | leak | - | y | Secrets in file paths exempt from masking yet appear in patch, header, stderr. |
| 12.3 | 12 | plan | AC18 | 1 | High | SPEC | yes | crash-or-stop | - | y | Failure tests abort where Summary promises the review goes on. |
| 12.4 | 12 | plan | AC18 | 1 | Medium | SPEC | yes | wrong-output | carry | y | Mixed tree looks fully reviewed; unborn-repo and tracked-symlink cases undefined. |
| 12.5 | 12 | plan | AC18 | 1 | Medium | ERRORS | unclear | crash-or-stop | carry | y | Only Git calls are time-bounded; rest of capture can hold the caller lock. |
| 12.6 | 12 | plan | AC18 | 1 | Medium | TEST | no | none-yet | - | y | Isolation tests lack read assertions, valid-patch checks, helper markers. |
| 12.7 | 12 | plan | AC18 | 1 | Medium | SPEC | yes | none-yet | carry | y | Folder claim on failure and stale diff in scratch left unspecified. |
| 12.8 | 12 | plan | AC18 | 1 | Medium | SPEC | yes | none-yet | - | y | AT28 forbids test edits that AT29's text change requires. |
| 12.9 | 12 | plan | AC18 | 1 | Low | TEST | yes | none-yet | - | y | Many test rows bundle behaviors or let a weaker result pass. |
| 12.10 | 12 | plan | AC18 | 1 | Low | PROCESS | yes | none-yet | - | y | Cut duplicated Status, scope and cross-reference text. |
| 13.1 | 13 | plan | AC18 | 2 | High | TEST | no | none-yet | sib | y | Swap test checks output only; outside file could be read then discarded. |
| 13.2 | 13 | plan | AC18 | 2 | Medium | TEST | yes | none-yet | sib | y | Temp-write scan runs at cleanup; misses raw copy written then removed. |
| 13.3 | 13 | plan | AC18 | 2 | Medium | SPEC | no | wrong-output | sib | y | No-diff message says tree is clean when only skipped paths changed. |
| 13.4 | 13 | plan | AC18 | 2 | Medium | SETUP | no | leak | sib | y | Exclusion covers direct `TMPDIR` children; nested registered folder can enter diff. |
| 13.5 | 13 | plan | AC18 | 2 | Medium | TEST | yes | none-yet | sib | y | Deadline test passes via count limit; deadline-plus-timeout result undefined. |
| 13.6 | 13 | plan | AC18 | 2 | Medium | TEST | no | none-yet | fix | y | `.git` mtime test contradicts allowed split-index write; linked checkout undefined. |
| 13.7 | 13 | plan | AC18 | 2 | Low | SPEC | yes | none-yet | sib | y | Summary's "when git fails" too wide; conflicts with continue-on-no-checkout test. |
| 13.8 | 13 | plan | AC18 | 2 | Low | TEST | yes | none-yet | sib | y | Three checks still allow index-based or unregistered-folder behavior. |
| 13.9 | 13 | plan | AC18 | 2 | Low | TEST | yes | none-yet | sib | y | Doc test passes while README still says name every file with `-f`. |
| 14.1 | 14 | plan | AC18 | 3 | High | TEST | no | none-yet | fix | y | Pathless `git diff` can read working tree without tripping either hook. |
| 14.2 | 14 | plan | AC18 | 3 | Low | SPEC | no | none-yet | fix | y | AT15 wrongly requires the omitted path to appear in the diff. |
| 14.3 | 14 | plan | AC18 | 3 | Low | TEST | yes | none-yet | sib | y | Unborn-tree test still lacks staged file with different on-disk bytes. |
| 15.1 | 15 | plan | AC18 | 4 | High | TEST | no | none-yet | sib | y | Test still passes if Git reads tree via `core.worktree` from separate git dir. |
| 15.2 | 15 | plan | AC18 | 4 | Low | TEST | no | none-yet | fix | y | Fixture has no outside file with distinct content; leak assertion is vacuous. |
| 16.1 | 16 | code | AC18 | 1 | High | RACE | no | loss | carry | n | Filter driver added between config scan and `diff-index` can run. |
| 16.2 | 16 | code | AC18 | 1 | High | RACE | no | leak | carry | y | Checkout path swapped after listing; `os.OpenRoot` follows it and reads elsewhere. |
| 16.3 | 16 | code | AC18 | 1 | High | SETUP | no | leak | carry | y | State and exchange-folder exclusion skips tracked files; failed claim read drops exclusion. |
| 16.4 | 16 | code | AC18 | 1 | Medium | ERRORS | no | crash-or-stop | carry | y | Deadline and interrupt cannot stop a stalled file read; late success unchecked. |
| 16.5 | 16 | code | AC18 | 1 | Medium | ERRORS | no | wrong-output | - | y | Git failures still reach reviewer; raw diagnostic forwarded; exit codes ignored. |
| 16.6 | 16 | code | AC18 | 1 | Medium | SETUP | no | wrong-output | - | y | Git replace refs make base bytes differ from reported HEAD hash. |
| 16.7 | 16 | code | AC18 | 1 | Medium | SETUP | no | wrong-output | - | y | `core.fileMode=false` and user attributes file change what the diff shows. |
| 16.8 | 16 | code | AC18 | 1 | Medium | LOGIC | unclear | wrong-output | - | n | Tracked directory replaced by in-tree symlink shows deletion as edit. |
| 16.9 | 16 | code | AC18 | 1 | Low | SETUP | no | none-yet | - | n | Odd umask makes temp cleanup fail silently; `sweep` ignores `parle-diff-*`. |
| 16.10 | 16 | code | AC18 | 1 | Low | LOGIC | no | wrong-output | carry | y | Checkout name containing ` -> ` lets header with missing lead line pass. |
| 16.11 | 16 | code | AC18 | 1 | Low | PROCESS | yes | none-yet | - | y | Plan file rewritten outside In Scope; Status still says awaiting authorization. |
| 16.12 | 16 | code | AC18 | 1 | Medium | TEST | no | none-yet | - | y | Security and cancel tests pass with protections removed; hooks miss Git reads. |
| 16.13 | 16 | code | AC18 | 1 | Low | TEST | yes | none-yet | - | y | Many assertions weaker than their AT: API not CLI, empty versus absent patch. |
| 17.1 | 17 | code | AC18 | 2 | High | SETUP | no | loss | fix | n | Entry timestamp at or above private index's fixed time still triggers filter. |
| 17.2 | 17 | code | AC18 | 2 | High | RACE | no | leak | fix | y | Another checkout swapped in between discovery and open, or during render. |
| 17.3 | 17 | code | AC18 | 2 | High | SETUP | no | leak | sib | y | Staged change on skip-worktree file sends its on-disk contents. |
| 17.4 | 17 | code | AC18 | 2 | Medium | ERRORS | no | leak | fix | y | `ownFolders` ignores listing error; name-prefix rule hides ordinary files. |
| 17.5 | 17 | code | AC18 | 2 | Medium | SETUP | no | leak | fix | n | Index copy follows symlink to any file; FIFO at index path blocks. |
| 17.6 | 17 | code | AC18 | 2 | Medium | RACE | no | wrong-output | fix | y | Parent swapped for symlink between parent check and leaf open. |
| 17.7 | 17 | code | AC18 | 2 | Medium | ERRORS | no | crash-or-stop | fix | y | After grace period temp folder is left; capture copy can hang forever. |
| 17.8 | 17 | code | AC18 | 2 | Medium | ERRORS | no | wrong-output | sib | y | Broken HEAD treated as no commits; whole tree sent as additions. |
| 17.9 | 17 | code | AC18 | 2 | Medium | SETUP | no | wrong-output | sib | y | Colon in temp path splits ceiling list; render picks up repo config. |
| 17.10 | 17 | code | AC18 | 2 | Low | TEST | no | none-yet | fix | y | CLI exit test fails on supported old Git; skip sits in wrong branch. |
| 17.11 | 17 | code | AC18 | 2 | Low | LOGIC | unclear | wrong-output | - | y | Literal `[REDACTED:...]` text in a file inflates the masked-secret count. |
| 17.12 | 17 | code | AC18 | 2 | none | TEST | no | none-yet | fix | y | Fix tests: hook-reached not asserted, render guards not independent, no tracked stale diff. |
| 17.13 | 17 | code | AC18 | 2 | none | PROCESS | yes | none-yet | sib | y | Plan rewrite and README edits exceed In Scope; Status omits two exceptions. |
| 17.14 | 17 | code | AC18 | 2 | none | SPEC | no | none-yet | - | y | Help, README, arch overstate filter, skip, timeout and replacement guarantees. |
| 17.15 | 17 | code | AC18 | 2 | none | SETUP | no | none-yet | fix | n | Private index copy still uses the umask-affected helper. |
| 18.1 | 18 | code | AC18 | 3 | High | SETUP | no | leak | fix | y | Relative `TMPDIR` from subdirectory makes Git miss index copy; skip flags lost. |
| 18.2 | 18 | code | AC18 | 3 | High | SETUP | no | loss | fix | n | FAT temp volume clamps zero timestamp silently; filter can run again. |
| 18.3 | 18 | code | AC18 | 3 | Medium | RACE | no | leak | fix | y | Swap-and-restore and two early no-diff returns skip the identity check. |
| 18.4 | 18 | code | AC18 | 3 | Medium | RACE | no | leak | fix | y | Pinned directory handle follows a directory moved outside the checkout. |
| 18.5 | 18 | code | AC18 | 3 | Medium | ERRORS | no | crash-or-stop | fix | y | Timeout cleanup `RemoveAll` can hang, fail silently, or worker recreates folder. |
| 18.6 | 18 | code | AC18 | 3 | Medium | ERRORS | no | wrong-output | sib | y | Malformed branch ref still treated as unborn branch. |
| 18.7 | 18 | code | AC18 | 3 | Medium | ERRORS | no | wrong-output | fix | y | Recheck skips unreadable files; changed file vanishes from diff and left-out list. |
| 18.8 | 18 | code | AC18 | 3 | none | SPEC | no | none-yet | sib | y | Docs still overstate guarantees; "index copy holds no file bytes" is false. |
| 18.9 | 18 | code | AC18 | 3 | none | TEST | no | none-yet | sib | y | No test forces a state-listing error or a malformed branch ref. |
| 19.1 | 19 | code | AC18 | 4 | Medium | SETUP | no | crash-or-stop | fix | n | `TMPDIR=link/..` makes `filepath.Abs` name a different directory than `MkdirTemp` used. |
| 19.2 | 19 | code | AC18 | 4 | Medium | RACE | no | wrong-output | fix | y | Identity check runs before path resolve on second no-diff path. |
| 19.3 | 19 | code | AC18 | 4 | Medium | ERRORS | no | wrong-output | sib | y | `Lstat` error still drops a changed file with no "Left out" entry. |
| 19.4 | 19 | code | AC18 | 4 | none | SETUP | no | none-yet | sib | y | If `Abs` fails, relative index and git-dir paths remain. |
| 20.1 | 20 | plan | AC19 | 1 | High | SETUP | no | leak | carry | y | `PARLE_STATE` in worktree: `memory.json` attached by next diff. |
| 20.2 | 20 | plan | AC19 | 1 | Medium | SPEC | unclear | wrong-output | - | y | Size-plus-mtime signature misses same-length edit; tradeoff not disclosed. |
| 20.3 | 20 | plan | AC19 | 1 | Medium | RACE | unclear | wrong-output | carry | y | Two callers both list one change, or one clears it for the other. |
| 20.4 | 20 | plan | AC19 | 1 | Medium | ERRORS | no | wrong-output | carry | y | Partial scan or failed write erases baseline; preservation rule was dropped. |
| 20.5 | 20 | plan | AC19 | 1 | Medium | SETUP | no | wrong-output | carry | y | Invalid override names and long paths: lookup differs from Claude's documented rule. |
| 20.6 | 20 | plan | AC19 | 1 | Medium | TEST | yes | none-yet | - | y | Fixtures cannot tell wider Codex scan from the old filter. |
| 20.7 | 20 | plan | AC19 | 1 | Medium | TEST | yes | none-yet | - | y | Tests allow memory lines on stdout, content reads, symlinked root. |
| 20.8 | 20 | plan | AC19 | 1 | Medium | TEST | yes | none-yet | - | y | Late ANSWER failure, lock, fallback and real retirement cases unchecked. |
| 20.9 | 20 | plan | AC19 | 1 | Low | TEST | yes | none-yet | - | y | In Scope leaves rules implicit; word check covers three outputs only. |
| 20.10 | 20 | plan | AC19 | 1 | Low | TEST | yes | none-yet | - | y | Manual checks lack fresh state; warm record makes correct build fail. |
| 21.1 | 21 | plan | AC19 | 2 | High | SETUP | no | leak | sib | y | `PARLE_STATE` equal to worktree root bypasses the state exclusion. |
| 21.2 | 21 | plan | AC19 | 2 | Medium | SPEC | yes | none-yet | sib | y | Baseline rules conflict: first-delivery-only, failed asks relist, overlap lists twice. |
| 21.3 | 21 | plan | AC19 | 2 | Medium | TEST | no | none-yet | sib | y | Nested unreadable folder and staged-replace failure untested; warning may abort review. |
| 21.4 | 21 | plan | AC19 | 2 | Medium | SETUP | no | wrong-output | sib | y | Override rule accepts `con`; invalid-name tests pass when config dir unset. |
| 21.5 | 21 | plan | AC19 | 2 | Medium | SPEC | yes | none-yet | fix | y | AT19 excludes Codex file kinds that AT20 says to list. |
| 21.6 | 21 | plan | AC19 | 2 | Medium | TEST | yes | none-yet | sib | y | Tests still pass if scanner tries reads and ignores permission errors. |
| 21.7 | 21 | plan | AC19 | 2 | Low | TEST | yes | none-yet | sib | y | Time-only fixture leaves bytes unspecified; same-size edit has no test. |
| 21.8 | 21 | plan | AC19 | 2 | Low | TEST | yes | none-yet | sib | y | Failed `-f` capture case missing from pre-review stops. |
| 21.9 | 21 | plan | AC19 | 2 | Low | TEST | unclear | none-yet | fix | y | Word check would flag a memory filename that holds a contract word. |
| 21.10 | 21 | plan | AC19 | 2 | Low | TEST | yes | none-yet | sib | y | Manual fixtures satisfied by hidden or excluded files; nothing gets listed. |
| 22.1 | 22 | plan | AC19 | 3 | High | RACE | no | leak | fix | n | Second caller's diff can capture the staged replacement copy of `memory.json`. |
| 22.2 | 22 | plan | AC19 | 3 | Medium | SPEC | yes | none-yet | sib | y | Wording ties repeat suppression to delivery, not to a successful save. |
| 22.3 | 22 | plan | AC19 | 3 | Medium | TEST | no | none-yet | sib | y | Tests pass if scan aborts whole folder or write fails early. |
| 22.4 | 22 | plan | AC19 | 3 | Medium | SPEC | yes | none-yet | fix | y | AT21's reference to AT20 can exempt Claude's `MEMORY.md`. |
| 22.5 | 22 | plan | AC19 | 3 | Medium | TEST | yes | none-yet | sib | y | No-read promise untested; read-then-fallback scanner passes. |
| 22.6 | 22 | plan | AC19 | 3 | Low | SPEC | no | none-yet | fix | y | AT12 still accepts `con`, which Out Of Scope excludes. |
| 22.7 | 22 | plan | AC19 | 3 | Low | SPEC | no | none-yet | fix | y | AT23 escapes newline in filename; AT30 says print it as is. |
| 22.8 | 22 | plan | AC19 | 3 | Low | TEST | yes | none-yet | fix | y | AT24 passes if filter drops every file named `memory.json`. |
| 23.1 | 23 | code | AC19 | 2 | High | RACE | no | leak | fix | y | `git init` in state folder after scan; save writes memory paths into repo. |
| 23.2 | 23 | code | AC19 | 2 | High | RACE | no | loss | fix | y | Hard link fails, a file arrives, fallback rename overwrites it. |
| 23.3 | 23 | code | AC19 | 2 | High | RACE | no | loss | sib | y | Save renames over whatever replaced the record after it was read. |
| 23.4 | 23 | code | AC19 | 2 | High | LOSS | no | loss | sib | y | Reader accepts foreign JSON as a record, then rewrites the file. |
| 23.5 | 23 | code | AC19 | 2 | Medium | ERRORS | no | wrong-output | sib | y | Folder walk fails midway but new metadata is saved; next scan omits change. |
| 23.6 | 23 | code | AC19 | 2 | Medium | SETUP | no | wrong-output | sib | y | Separate git metadata makes parle guess the wrong Claude memory folder. |
| 23.7 | 23 | code | AC19 | 2 | Medium | SETUP | no | wrong-output | sib | y | `commondir` behind a symlink rejected; main checkout not found. |
| 23.8 | 23 | code | AC19 | 2 | Low | TEST | no | none-yet | fix | y | Nonregular-record test passes even if the entry became a regular file. |
| 23.9 | 23 | code | AC19 | 2 | Low | TEST | no | none-yet | - | y | AT31 fails when run as root. |
| 23.10 | 23 | code | AC19 | 2 | Low | SPEC | yes | none-yet | - | y | README, arch and guide overstate scan rules and report timing. |
| 23.11 | 23 | code | AC19 | 2 | Low | TEST | no | none-yet | fix | y | Fix tests missing: growing record, oversized update, invalid folder path, hook bypass. |
