The scope fits the request, but the plan can delete a live call's files even on a volume that supports `flock`.
AT4 also fails as written under the plan's own age rule.

### Findings

- **High — Lock failure leaves a live call unprotected.**
  The plan lets a call continue after any lock error, including temporary file descriptor exhaustion on a volume that supports locks.
  Once the tree ages past the cutoff, sweep can delete it before a fallback reviewer or compare's second pass reads it.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:15),
  [internal/consult/consult.go](internal/consult/consult.go:817)

- **High — Age alone does not close the gap between creation and locking.**
  A call stalled after `MkdirTemp` can leave an empty directory unlocked past the cutoff.
  A stale check can also apply to the wrong directory if a second sweep removes the first one and a call reuses its name.
  Coordinate creation with sweep, use the same opened directory for the age check and lock, and verify its name before removal.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:15),
  [internal/consult/consult.go](internal/consult/consult.go:627)

- **High — A lock on the candidate ignores live uses below it.**
  An old capture directory can also be both commands' `TMPDIR`, while `/tmp` discovery finds that directory as a deletion candidate.
  Sweep can then remove an old, locked capture or diff inside it.
  An old candidate can also hold a registered `ask` answer directory, a locked `compare` output directory, or another call's `PARLE_STATE`.
  Protect temp roots and their ancestors, and account for claims, output locks, and state below the candidate.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:18),
  [internal/consult/publish.go](internal/consult/publish.go:305),
  [internal/consult/publish.go](internal/consult/publish.go:471)

- **High — Recursive removal can cross a mount.**
  An existing mount inside a genuine stale capture can expose unrelated files that satisfy every listed check.
  Sweep can erase those files before it fails to remove the mount point.
  Specify whether traversal refuses mount boundaries, including bind mounts.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:20)

- **Medium — Scope needs to name the timeout cleanup path.**
  `review` can remove the diff directory from outside the builder while the builder is still stuck.
  Define who owns the lock through that cleanup, keep it through the final removal, and update the `captureFiles` comment that says sweep never touches captures.
  [internal/consult/consult.go](internal/consult/consult.go:1187),
  [internal/consult/consult.go](internal/consult/consult.go:663)

- **Low — The Summary overstates discovery.**
  Qualify it to eligible trees under the existing scan roots.
  A relative `TMPDIR` can create a capture, but sweep skips relative roots even when it receives the same `TMPDIR`.
  Clarify that the no-symlink rule starts below the resolved temp root so it permits root aliases such as `/tmp` on macOS.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:5),
  [internal/consult/publish.go](internal/consult/publish.go:50)

The settled exclusions already account for same-user lookalikes, old binaries, and volumes without working locks.
The copies confirm that stale discovery currently scans only `parle.*`, and that live calls already attempt their own cleanup.
The plan can preserve that cleanup, subject to the timeout path above.

### Acceptance tests

- **Medium — AT4 can fail with correct code.**
  It backdates only the capture directory.
  Its freshly staged subdirectories and files still make the tree too young for removal.
  [govna/ac23-sweep-temp-folders.md](govna/ac23-sweep-temp-folders.md:63)
- **Medium — AT1 through AT3 can catch regressions if their fixtures isolate the intended rule.**
  AT1 needs both scan roots and released locks, since the folder maker will now acquire them.
  AT2 needs all entries except the target nested file to be old in its second fixture.
  AT3 needs populated, fully old trees to establish that the lock is what prevents removal.
- **Low — AT5 through AT7 can fail independently.**
  They catch an overly broad name match, unsafe cleanup or wrong refusal reporting, and missing CLI help.
- **Medium — Coverage gaps.**
  The tests miss `compare`, capture creation by `ask -d` without shared files, normal and timeout cleanup, and a `HOURS` value above one.
  They also miss lock acquisition failure and deletion of an ancestor of a live folder.

### Choices beyond the request

1. Include `compare` and preserve a still-running stuck call's folders until it exits.
2. Use directory `flock`, try it without waiting in sweep, and let the producer proceed if locking fails.
   I recommend narrowing that fallback to the settled no-lock case.
3. Use the existing roots and one-hour floor, require a numeric suffix, and apply `HOURS` to every descendant.
   Name the timestamp used. Existing stale discovery uses modification time.
4. Require a private, user-owned directory outside state, accept only directories and regular files, and recurse through the whole tree.
   The settled name rule also makes eligible same-user lookalikes removable.
5. Print removals on stdout and refusals on stderr, stay silent for young trees, and keep per-folder refusals from failing the command.
6. Update CLI help, `README.md`, and `arch.md`, and add automated pre-release tests.

**Low — Cuts.**
Cut the Summary's two folder definitions and AT1's final sentence, which repeats the removal assertion.
Cut the Status section if approval is tracked elsewhere.

I could not check the current CLI help, guide, `README.md`, `arch.md`, or test helpers because those files were absent.
Lock behavior and concurrent removal remain unverified until implementation.