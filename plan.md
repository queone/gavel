# gavel Plan

## Ideas To Explore

Highest IE number used: 8

### Deferred

- IE5: After the proof, compare `gavel` with Govna. Use the [proof checks](trial/proof-checks.md)
  for the DOC contract, the last-round stop and all 64 jobs. Weigh the gaps and untested behavior.
  Then decide the small binary (`render`, a read-only copy check, `--version`) and Govna compatibility.
  Decide whether the `build.sh` base shared by Go, Rust, Swift and DOC moves into the binary. Answer
  why Govna v0.90.0 rejected `govna build`: one installed version runs one logic for every repository.
  Include a live session to check which contract loads. Decide whether `gavel` replaces Govna.
  Add `copy` only if manual copying proves costly. Revisit `suspend` if the Director wants trials
  inside working repositories.

- IE7: Before a Rust, Swift, or DOC repository adopts `gavel`, write its `build.sh` master from Govna's
  final script, with the Go fixes: the full message check in prep, the word-bounded AC parse, the restore
  command, the release branch check, the prepared tree, the undo command, and the child fixes.
  Make the Rust build work for library-only crates. When a second stack adopts, keep one source
  for shared script parts.

### Open

- IE2: Let a fix that only makes approved behavior safer, with no new capability, go ahead without a stop
  when the report names it. Today the contract says to stop and ask first. Judge the rule in a Plain session.

- IE4: Update Govna's `arch.md` so the functional view of its files is clear, from the job map in
  `trial/job-map.md` (the Director's ask, 2026-12-11).

- IE8: Report outstanding [script issues](next-steps.md#step-3-scope-the-director-2026-12-11) to Govna.
  At the next change in `parle`, copy the updated Go `build.sh` and `govna/development-guidelines.md`
  from `gavel` into `parle`. Preserve its local practices.
  Report confirmed faults in reading plan numbers inside words (High), clearing unrelated lines
  and conflicting DOC release test timing. Flag Govna's claim that prep rejects a partial batch.
  Check Govna's utility rules against its scripts, Rust library builds and versions that Rust,
  Swift and DOC prep accept but release rejects.
