One High finding remains. The failed-cleanup lock fix holds, but `sweep` can still remove a capture whose folder became too young.

- **High** `lockOldTemp` samples the folder's age before taking its lock, and `removeOldTemp` checks only the descendants.
  An `ask` can remove one top-level directory from an aged capture during cleanup, then die before removing the rest.
  If `sweep` already sampled the old timestamp, it can acquire the released lock and delete the rest.
  Removing the first directory refreshed the capture's timestamp, so the age rule should keep it.
  Recheck the opened folder's modification time after acquiring its lock. [internal/consult/publish.go:720](internal/consult/publish.go:720), [internal/consult/publish.go:756](internal/consult/publish.go:756)

**Fixes checked**

1. **Failed cleanup holds the lock.** Both cleanup paths call `removeTemp`, which retains the open file in `leftTemp`
   when removal fails. The new test would catch the previous unconditional close. [internal/consult/consult.go:642](internal/consult/consult.go:642), [internal/consult/review.go:579](internal/consult/review.go:579)
2. **The recursive sweep releases the state lock.** `cleanTemp` finishes taking the folder lock before it releases
   the state lock. It then walks and removes the tree under the folder lock alone. [internal/consult/publish.go:687](internal/consult/publish.go:687)
3. **The young-entry diagnostic fix holds for the initial check.** Age now precedes type and mode. The tests cover
   a young `0755` folder and age the refused symlink itself. [internal/consult/publish.go:714](internal/consult/publish.go:714)
4. **All four test revisions are present.** The wait test detects a sweep that returns without taking the state lock.
   The swap test checks that the old tree is empty. The diff test checks the capture while the reviewer waits.
   The third lock-failure case targets the capture made after the diff build.

This was a static review. I could not verify runtime behavior, the unchanged test helpers, or the omitted `history.md`.