**High** A failed cleanup can let `sweep` remove a diff folder while its `ask` still runs.

- **High** `buildReview` closes the folder lock even if `RemoveAll` fails. If a transient filesystem error leaves an
  aged diff tree in place, the successful build can start its reviewer and `sweep 1` can remove the now-unlocked tree.
  The original folder is still there, and no other process needs to modify it. I found no other in-scope path that
  removes a running call's folder or removes a folder that fails a listed check. [internal/consult/review.go:579](internal/consult/review.go:579)
- **Medium** The new state lock can stall a streaming `ask -f` before it checks the exchange deadline.
  A same-state `sweep` holds that lock while it reads and deletes a whole tree and prints the result.
  If `sweep` stalls, the wait ignores cancellation. An `ask -d` can also time out waiting to create its diff folder,
  or wait past the build limit when it creates the capture after the build. `compare -f` now waits before output
  validation, where it previously could reject a bad output name immediately. [internal/consult/consult.go:650](internal/consult/consult.go:650), [internal/consult/consult.go:1248](internal/consult/consult.go:1248), [internal/consult/consult.go:1977](internal/consult/consult.go:1977)
- **Low** A failed `compare -f` can leave a newly created state root. Capture setup now creates it before `compare`
  validates the output folder name. The plan names the lock, and omits this side effect on failed calls. [internal/consult/consult.go:1347](internal/consult/consult.go:1347), [internal/consult/consult.go:1967](internal/consult/consult.go:1967)
- **Low** `sweep 3` prints a `kept` line for a two-hour-old matching folder with mode `0755`.
  The mode check runs before the age check, although the plan promises silence for entries that are too young.
  The AT6 symlink fixture also ages only the target, so that case expects a warning for a fresh symlink. [internal/consult/publish.go:675](internal/consult/publish.go:675), [internal/consult/publish.go:701](internal/consult/publish.go:701), [internal/consult/consult_test.go:4980](review/changes.diff:859)

**Tests**

- **Medium** AT8 (`TestSweepWaitsForACallThatMakesItsFolder`) hangs until the suite timeout if `sweep` skips the
  state lock. The test waits for the lock hook before it checks whether `sweep` already finished. [internal/consult/consult_test.go:4857](review/changes.diff:736)
- **Low** The `ask -d` part of AT3 would pass if the capture unlocked after `review-write` and before the reviewer
  started. AT7 would pass if only the late capture's lock error were ignored, since its `ask -d` fails at the first lock.
  AT9 would pass with the tree-emptying loop removed, since it checks that both names exist but never checks that
  the moved tree is empty. [internal/consult/review_test.go:2000](review/changes.diff:1103), [internal/consult/review_test.go:2038](review/changes.diff:1141), [internal/consult/consult_test.go:5010](review/changes.diff:889)
- AT5 still passes with temp discovery removed. It does fail if discovery matches any of its malformed names.
  AT4 still passes without the live capture lock, and fails if `sweep` leaves the killed ask's folder.
  AT10 fails if the help row reverts. AT1, AT2, the shared-file `ask` and `compare` cases of AT3, and the old-entry
  cases of AT6 each have assertions that detect removal of their corresponding checks.

**Scope**

- The approved plan adds `compare`, digit-only matching, the existing temp-root scan, and a recursive `HOURS`
  check with a one-hour minimum. It also adds tree safety checks, live-call locks, startup failure on lock errors,
  removal and retention messages, and help and documentation changes.
- The diff adds the lock waits, early state-root creation, and diagnostic behavior described above.
  The killed-ask test also changes the fake reviewer to record its PID for cleanup.

I reviewed the supplied source and diff without running builds or tests.
The packet omitted `history.md` and unchanged test helpers, so I could not check those helpers or verify runtime behavior.