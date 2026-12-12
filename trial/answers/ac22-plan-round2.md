I've finished reading the revised plan against `review.go`, `consult.go`, `main.go` and `review_test.go`; here is the review.

# Second review of AC22 (`files/govna/ac22-diff-base.md`)

**Verdict: no High finding remains, but four Medium gaps let a wrong implementation pass.** H1's leak is now tested by AT3. Nothing was run; the git behavior below is from reading the code and git's documented behavior.

## Previous findings

| Finding | Status |
|---|---|
| H1 ignored file read from disk | Leak covered by AT3; see M1 and M2 for what is left |
| M1 non-ancestor base | Decided as direct comparison, AT1 tests a diverged branch; header wording left, see M4 |
| M2 hard stop on unchanged content | Accepted; AT6 adds the fixture and a remedy |
| M3 base with no-diff exits | Resolved by AT7 |
| M4 100 MiB unpinned | Resolved by AT6 |
| M5 circular counter, blob path, unit | Mostly resolved by AT5 and line 17; see M3 |
| L1, L3, L5, L6, L7 | Resolved |
| L2 option-shaped and swallowed values | Resolved by AT2 and your decision; see L3 |
| L4 partial clones | Covered by AT8; see L4 |
| Memory-file reads, history exposure | Resolved by line 17 and AT9 |

## Findings

### Medium

**M1. AT3 has no counter-case, so the H1 fix can drop real work.**
- A path removed from the index that is still on disk and not ignored is listed by `ls-files -o`, but `listed[p]` already blocks it as untracked (`review.go:600-604`).
- Today its current content reaches the diff only through the disk read in `add` (`review.go:727`).
- A fix that skips that read for every path absent from the index passes AT3 and shows only a deletion.
- No existing test covers this; `review_test.go` has no `rm --cached` fixture.
- Add: the same path, not ignored, shows its current disk content.

**M2. AT3's case-rename clause cannot fail on a case-sensitive volume, and its expected result is unstated.**
- `foldCase` changes only temp-file names (`review.go:606`, `758-764`; `consult.go:214-215`), not the working-tree lookup.
- On a case-sensitive volume `readDisk` of the old spelling finds nothing, so today's code already passes.
- With folding, the two spellings still collide in `b.names`, so one is left out and the review is marked partial. The plan does not say whether that is acceptable.

**M3. AT5's growing file does not name the timestamp-check read, which is the only unbounded one.**
- `readDisk` is already capped at 10 MiB plus one byte (`review.go:879`). `blobID` copies the whole file (`review.go:289`, called at `921`).
- An implementation that counts those bytes after the copy passes AT4, and passes AT5 if the growing fixture goes through `readDisk`.
- The `opened` hook fires after the size is taken (`review.go:856-858`), so a test can grow the file there. Say so in AT5.

**M4. The header will say "not chosen by the caller" above a base the caller chose.**
- `headerBuilt` is fixed text (`review.go:33`) and `checkHeader` matches it (`consult.go:494-510`).
- With a diverged base, the other branch's commits appear as removals with no label.
- AT1 checks only that the header names the base, and AT9 does not check that the guide explains a diverged base.

### Low

- **L1.** Your decision to keep clean-tree behavior has no test under an explicit base (`review.go:641-648`). AT7's second sentence covers "no base" only; an implementation that stops could pass.
- **L2.** "Reject repeated flags" is ambiguous. `-m` and `-p` take the last value by design (`main.go:300-302`, `370-371`). Say "a repeated base flag".
- **L3.** The plan does not say which layer rejects a leading dash.
  - If only `main.go` does, a `Config` built elsewhere still passes the value to git.
  - `CheckModel` sets the pattern of checking in `consult` (`consult.go:147-152`, `949-957`).
  - Also require `--end-of-options`.
- **L4.** AT8's "Keep lazy fetching disabled" cannot fail with a plain deleted object. It needs a promisor remote that could serve the blob.
- **L5.** AT5's "Observe Git batch commands" needs a new seam. The commands go to stdin (`review.go:407`), and the fake git logs arguments only (`review_test.go:24-25`).
- **L6.** AT7's "each existing no-diff exit" should list the five sites (`review.go:470`, `479`, `483`, `518`, `528`). The existing table covers three (`review_test.go:351-353`).
- **L7.** AT2 checks rejection, not the message. With `-q`, `run` reports only "exit status 1" (`review.go:197-201`, `548`), so the error need not name the base.

## Your questions

**Scope.** Right. `consult.go` will also hold the new test seams and any base check, which line 11 does not mention.

**Side effects.**
- A stopped build charges no ask, because the count is written only after a reviewer starts (`consult.go:1068-1073`, `1093-1098`).
- The existing `stopped` helper already checks no reviewer, an unchanged count, and no temp folder (`review_test.go:561-582`).
- Plain `ask -d` gains a new refusal, now named in the title and AT9.
- With explicit bases, the old "goes on without a diff" exits become stops.

**Summary promises.**
- Promise 1 is covered by AT1–AT3, AT7 and AT8, less M1, M2, M4 and L1.
- Promise 2 is covered by AT4–AT6, less M3.

**Can each test fail?**

| Test | Can fail? | Gap |
|---|---|---|
| AT1 | Yes | Header wording (M4) |
| AT2 | Yes | L2, L3, L7 |
| AT3 | First half yes | M1, M2 |
| AT4 | Yes | The racy fixture pattern exists (`review_test.go:497-509`) |
| AT5 | Partly | M3, L5 |
| AT6 | Yes | — |
| AT7 | Yes | L1, L6 |
| AT8 | By regression only | L4 |
| AT9 | Manual | — |

**Text that could be cut.**
- AT7's second sentence: existing tests already pin it (`review_test.go:346`, `378`, `524`). Replace it with the clean-tree check from L1.
- AT8's "Keep lazy fetching disabled", unless the fixture from L4 is added.
- AT4's "For both default and chosen bases", if the budget code does not branch on the base.

## Could not check

- `main_test.go`, `README.md` and `arch.md` were not shared.
- The memory scan and `hookAt` are defined outside the shared files.
- `consult.go` lines 1460–2163 were searched, not read.
- No git behavior was run. That covers how `diff-index` lists a path absent from the index, how a case-folding volume lists untracked names, and how lazy fetch behaves.