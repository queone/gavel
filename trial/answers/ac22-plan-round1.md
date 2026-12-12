# Review of AC22 (`files/govna/ac22-diff-base.md`)

**Verdict: not ready to approve.** One High finding (an ignored file's disk bytes can enter the diff) and five Medium gaps. Nothing was run; git behavior below is from reading `review.go` and from git's documented behavior.

## Findings

### High

**H1. A file tracked at the base and since untracked and ignored has its disk bytes read into the diff.**
- `git diff-index REV` lists a path that is in REV's tree but not in the index as deleted.
- `add` still reads the disk for every listed path (`review.go:727`) and turns a present file into a modification (`review.go:735-743`).
- Effect: the classic `.env` case (committed once, then `git rm --cached` and gitignored) sends the current `.env` to the reviewer, masked only for the secret types parle recognizes. This contradicts the guide's "It leaves out ignored files" (`main.go:124`).
- Today this needs an uncommitted `git rm --cached`; with `-b` it persists for every base older than the removal.
- AT3's "exclusion of ignored new files" passes anyway, because the file is not new against the base.
- The same read makes a committed case-only rename on a case-folding volume show as a modification plus a "name matches another file's" left-out entry (`review.go:762-763`).
- Add a test: a file tracked at base, now ignored, with different bytes on disk, shows as a deletion only.

### Medium

**M1. "Work since a chosen commit" is false for a base that is not an ancestor of HEAD.**
- The build is a two-tree comparison (`review.go:568`). With `-b main` after main has advanced, the diff shows main's newer commits reversed, as if the caller had deleted them.
- The header still says "Built by parle, not chosen by the caller" (`review.go:33`), though the caller chose the base.
- The plan has no rule (reject, use the merge base, or label it) and no test. AT1 only uses bases that are ancestors.

**M2. The budget turns unchanged content into a hard stop for callers who pass no base.**
- Stat-dirty trees: after a copy, cache restore, or bind mount, `diff-index` lists every tracked file. parle reads blob and disk for each (`review.go:718`, `727`) and drops the equal ones. A tree above about 50 MiB then fails, where today it yields a small diff.
- Racy files: `blobID` hashes the whole file with no size cap (`review.go:289`, `921`). A changed 5 GB file is left out as "above 10 MiB" and the review goes on, while an unchanged racy 5 GB file stops the ask.
- No-commit repositories: 100 MiB of unignored binaries produces a tiny diff today and a refusal after.
- The existing remedy text, "commit, stash, or ignore" (`review.go:997-998`), helps in none of the first two cases. The plan names no message or remedy, and the title does not mention a change to plain `ask -d`.

**M3. The plan does not say what `-b REV` does where `ask -d` today goes on without a diff.**
- These are the early exits: git missing, git older than 2.45, not in a working tree, top-folder mismatch (`review.go:470-528`).
- AT2 says to reject a revision that names no commit, but in these paths the base is never resolved. An implementation can pass AT2 and silently drop the base.

**M4. No test pins 100 MiB.**
- AT5 uses "a small test budget", and AT4 needs one too. A default of 10 MiB or 100 MB passes every AT.
- This is half of the Summary.

**M5. AT5 can be circular, and it skips the blob path.**
- "Count bytes actually read" needs a counter independent of the one that enforces the budget. The plan names no seam, and the existing `opened` hook passes file info, not a reader (`review.go:857-858`).
- Once parle sends `contents`, git writes the whole blob (`review.go:430-434`). The check must use the size from `info` first (`review.go:423-428`). AT5 exercises only disk files, so draining a 10 MiB blob past the allowance goes unseen.
- The unit is undefined: parle reads `size+1` bytes per blob plus header lines (`review.go:433`). AT4's "exact budget" and AT5's "bytes actually read" disagree by one byte per blob unless the plan says framing is excluded.

### Low

- **L1.** AT1's "tag" must be an annotated tag, or the test cannot fail on peeling (`review.go:553`).
- **L2.** `parseOptions` takes any next argument as the value (`main.go:393-396`):
  - `-b -d` swallows `-d`.
  - `-b REQUEST ANSWER` swallows REQUEST.
  - `-b claude REQ ANS` uses "claude" as the base.
  - One option-shaped test value proves little. Refuse a leading `-` before any git call, pass `--end-of-options`, and assert through the `review-git` hook (`review.go:173`).
- **L3.** A repeated `-b` silently takes the last value (`main.go:407-412`).
- **L4.** In a blobless clone, `GIT_NO_LAZY_FETCH=1` (`review.go:166`) leaves out nearly every file for an older base as "git lacks its stored copy" (`review.go:420-421`). A treeless clone fails outright. Neither is tested.
- **L5.** An existing REV while HEAD is unborn (orphan branch) is untested. AT2 covers only the missing one.
- **L6.** The In Scope line gives `main.go` only "the base flag, its help, and the guide". The guide's stop list (`main.go:127`) also needs the budget, and no AT checks any help, guide, or README text.
- **L7.** "IE21" is never defined in a plan titled AC22.

## Your questions

**Scope.** The files listed are plausible. Missing decisions are M1, M3, and the fix for H1 in `add`. The budget changes plain `ask -d` and could be its own plan.

**Side effects the plan does not name.**
- New refusals for callers who pass no base (M2).
- An older base sends removed lines of committed history, including unrecognized secrets, to the reviewer and possibly a second provider.
- The header's "not chosen by the caller" line becomes inaccurate.
- Temp disk use becomes bounded, which is a gain.

**Summary promises.**
- Promise 1 (chosen commit) is covered by AT1–AT3 except for H1, M1, M3 and L4.
- Promise 2 (one 100 MiB budget) is covered by AT4–AT5 except for the value (M4) and the unit (M5).

**Can each test fail?**

| Test | Can fail? | Gap |
|---|---|---|
| AT1 | Yes | Ancestor bases only; lightweight tag would not test peeling |
| AT2 | Partly | Missing/empty value passes through existing generic code (`main.go:393-400`); "no ask charged" is trivially true for exit-2 cases; the missing-REV trap of reusing the unborn switch (`review.go:558`) is well aimed |
| AT3 | By regression only | Masking is base-independent in `add`; the ignored-file check misses H1 |
| AT4 | Yes, if the expected total comes from fixture sizes | Unit undefined (M5); needs separate cases per source |
| AT5 | Not as written | Circular without a named seam; no blob case |

**Text that could be cut.** Little; the plan is thin, not wordy.
- The tag pair "[Automated] [Pre-release gate]" is repeated five times; state it once if the format allows.
- AT3's first sentence can go if existing tests already pin the default comparisons.
- AT2's "no reviewer starts and no ask is charged" matters only for the revision case.

## Could not check

- `consult.go`, both test files, `README.md`, and `arch.md` were not shared. That leaves these unchecked:
  - where an ask is charged relative to the build;
  - how the header is assembled and checked;
  - whether existing tests already cover AT3;
  - what the docs say now.
- The `-d` memory-file listing (`main.go:66`) reads files outside `review.go`. The plan does not say whether those reads count against the budget.
- The git behaviors behind H1, M2 and L4 were not run.