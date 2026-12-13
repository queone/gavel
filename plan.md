# gavel Plan

## Ideas To Explore

Highest IE number used: 7

### Deferred

- IE5: After the proof, compare `gavel` with Govna. Check apart from the three proof releases what they do
  not run: the DOC contract, the stop at the last review round, and parity with Govna's jobs. Then decide the
  small binary (`render`, a read-only copy check, `--version`) and Govna compatibility.

- IE6: After the proof, decide whether the plan review stays automatic, from the record kept for each proof
  AC in `next-steps.md`: the change each finding caused, whether it survived, its time, and the Director's
  judgment.

- IE7: Before a Rust, Swift, or DOC repository adopts `gavel`, write its `build.sh` master from Govna's
  final script, with the Go fixes: the full message check in prep, the word-bounded AC parse, the restore
  command, the release branch check, the prepared tree, the undo command, and the child fixes.

### Open

- IE1: Write `arch.md` for `gavel`: what each folder holds, how a repository adopts `gavel`, and the AC
  phases with their consults (the table in `next-steps.md`).

- IE2: Let a fix that only makes approved behavior safer, with no new capability, go ahead without a stop
  when the report names it. Today the contract says to stop and ask first. Judge the rule in a Plain session.

- IE3: Split `next-steps.md` and `trial/` into this plan and a `history.md`: settled decisions and records
  go to history, open work stays here.

- IE4: Update Govna's `arch.md` so the functional view of its files is clear, from the job map in
  `trial/job-map.md` (the Director's ask, 2026-12-11).
