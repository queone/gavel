Three High findings remain. The revised plan closes the original creation-to-lock gap for commands that share a state directory.

- **High — In Scope and Out Of Scope, lines 25–31 and 49–51.** Sweep can erase answers stored under a genuine abandoned capture directory.
  An `ask` can register a new answer inside an old `parle.answers` subfolder without changing its age.
  Sweep checks the capture's lock, so it can erase prior answers and leave the live ask unable to publish.
  The lookalike exclusion covers names chosen by the user or another program. It leaves this `parle`-created parent in scope.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:25), [internal/consult/publish.go](internal/consult/publish.go:225)

- **High — In Scope and Out Of Scope, lines 25–31 and 58.** The device check misses a different filesystem mounted at the candidate itself.
  Every entry can match the mounted candidate's device, so sweep can erase the mounted files before removal of the mount point fails.
  The same-device exclusion leaves this case in scope. Check the candidate's device against its opened parent too.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:31)

- **High — In Scope, lines 15–19.** The timeout fix covers failed removal, but successful removal can also leave a live builder without protection.
  The timeout path can remove the directory while the builder is stalled. When the builder resumes, `MkdirAll` can recreate it by name.
  The original lock protects the removed directory. If the process remains stuck past the cutoff, sweep can delete the replacement.
  Keep builder writes tied to the opened directory so they cannot recreate it after cleanup.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:15), [internal/consult/consult.go](internal/consult/consult.go:1187), [internal/consult/review.go](internal/consult/review.go:1020)

The other fixes hold at the plan level. Lock failure stops the call before a reviewer starts, and AT7 checks that outcome.
The shared state lock closes the creation gap, and checking and deleting through the opened directory closes the stale name gap.
AT8 checks the creation gap only. The identity check remains untested.
The discovery wording now matches the resolved-root rule, and AT1–AT4 address the earlier fixture and coverage gaps.

I could not verify the implementation, test hooks, or lock behavior from the plan and current source copies.