# gavel Plan

## Ideas To Explore

Highest IE number used: 11

### Deferred

- IE7: Before a Rust, Swift, or DOC repository adopts `gavel`, write its `build.sh` master from Govna's
  final script, with the Go fixes: the full message check in prep, the word-bounded AC parse, the restore
  command, the release branch check, the prepared tree, the undo command, and the child fixes.
  Make the Rust build work for library-only crates. When a second stack adopts, keep one source
  for shared script parts. When a stack's `build.sh` master lands, add that stack to the drift script
  in the same change. When an adopter declares its first child, add child checks.

### Open

- IE5: Finish the comparison of `gavel` with Govna. The [proof checks](trial/proof-checks.md),
  the Director's [walk of the twenty open jobs](trial/job-walk.md) and the [binary decision](history.md#v0100)
  are done. Decide Govna compatibility, then whether `gavel` replaces Govna.
  Revisit `suspend` if the Director wants trials inside working repositories.

- IE11: Replace the change-stop line "End the report of a finished change by naming the release
  batch, then `Package` or `rel` as the next step." with "Name the release batch in the report of a
  finished change, and end each reply with `Awaiting Package.` until the Director sends `Package` or
  `rel`." In v0.9.0 the agent ended with "Ready for rel.",
  choosing the step for the Director. Judge it in a Plain session. Update both contracts, `gavel`'s
  copy and the phase table in `arch.md` (the Director, 2026-12-13).

- IE2: Let a fix that only makes approved behavior safer, with no new capability, go ahead without a stop
  when the report names it. Today the contract says to stop and ask first. Judge the rule in a Plain session.

- IE4: Update Govna's `arch.md` so the functional view of its files is clear, from the job map in
  `trial/job-map.md` (the Director's ask, 2026-12-11).

- IE8: Report outstanding [script issues](next-steps.md#step-3-scope-the-director-2026-12-11) to Govna.
  When `./drift.sh` flags an adopter's Go `build.sh` and `govna/development-guidelines.md`,
  copy the updates from `gavel` at that adopter's next change. Preserve its local practices.
  Report confirmed faults in reading plan numbers inside words (High), clearing unrelated lines
  and conflicting DOC release test timing. Flag Govna's claim that prep rejects a partial batch.
  Check Govna's utility rules against its scripts, Rust library builds and versions that Rust,
  Swift and DOC prep accept but release rejects.
