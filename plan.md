# gavel Plan

## Ideas To Explore

Highest IE number used: 8

### Deferred

- IE5: After the proof, compare `gavel` with Govna. Check apart from the three proof releases what they do
  not run: the DOC contract, the stop at the last review round, and parity with Govna's jobs. Then decide the
  small binary (`render`, a read-only copy check, `--version`) and Govna compatibility.
  Include a live session to check which contract loads. Decide whether `gavel` replaces Govna.
  Add `copy` only if manual copying proves costly. Revisit `suspend` if the Director wants trials
  inside working repositories.

- IE6: After the proof, decide whether plan review stays automatic. Keep each attempt here until
  the release that ships this idea moves the outcome to [history](history.md).

  **Proof records** (2026-12-12). Two of three clean releases so far: `parle` v0.26.0 and
  `gavel` v0.4.0. One remains in `gavel`. Count a release only if no framework fault needs a fix
  and both reviews and both stops followed the contract and `parle guide`. Record each skipped step,
  manual correction and framework fix separately.
  Counts below are High / Medium / Low. Record what each plan finding changed, what survived,
  review time and the Director's judgment. Add later results here as they become known.
  Earlier evidence is in the [trial notes](next-steps.md).

  **`parle` plan 29, help screens, v0.26.0.** Claude found 0/2/10 in 2m38s.
  Nine restored meaning in topic order, fallback warning, unnamed choices, reviewer requirement,
  reviewer and caller selection, cleanup age, answer paths, limits, and memory and attribution.
  Three fixed built-in option text, blank lines and alignment. All twelve survived.
  The Director requested the missing breakdown in the change report.
  Change review found 0/0/4 in 2m46s. Two fixed and two declined with reasons.
  Release counted as clean. The Director judged the plan review worth its time.

  **`parle` plan 30, Go cache.** Claude found 0/1/3 in 59s. Individual changes were not recorded.
  The Director moved the workaround into local agent settings and dropped the plan. No release.

  **`parle` plan 30, saved answers.** The number was reused. Codex found 0/5/2 in 1m9s.
  The plan added a full exchange, checked permissions after rule removal, limited added rules,
  clarified cleanup and tightened three tests. An extra review found 0/2/1 in 28s. It separated
  sessions by path, retained working rules and tested two callers. The Director dropped the new
  answer command and kept error paths and cleanup. Survival by finding was not recorded.
  Change review found 0/3/1 in 1m14s. Three fixed and one declined.
  The change skipped an active comparison's saved answer without prior approval.
  It also added a warning without prior approval. The Director kept both and ruled the attempt
  unclean. The live checks passed with the documented rules.

  **`gavel` plan 1, architecture, v0.3.0.** Claude found 0/5/7 in 1m34s. All twelve survived.
  The five linked to adoption steps, fixed link direction, named rule sources, kept the old table
  and used the local contract. The seven dropped update procedures, referred to the guide for limits,
  grouped folders, explained ownership, limited release coverage to Go, stated choices and defined terms.
  The plan report arrived only on request. The Director ruled the attempt unclean.
  Change review found 0/2/5 in 1m58s. All seven fixed.
  The first full build rejected two identifiers in history. The corrected build passed.

  **`gavel` plan 2, trial records, v0.4.0.** Claude found 0/5/3 in 1m38s.
  The five raised the history format, separated decisions from notes, asked where to add outcomes,
  recorded the earlier timing change and retired stale instructions.
  The three clarified proof status, conditional work and checksums for local edits.
  The Director chose release decisions over an appendix, kept the archives and put all proof
  records here. The format and timing findings led to this release's Decisions section.
  The proposed appendix and separate status did not survive approval. The other changes remain.
  Change review found 0/4/7 in 3m14s. It restored missing decisions and Rust library work, clarified
  references and evidence, and corrected the measurements and proof conditions.
  All approved changes survived to release. The Director counted the release as clean.
  The Director judged the plan review worth its time: the history format finding led to a better choice.

  **`gavel` plan 3, Go version checks, v0.5.0.** Claude found 0/1/4 in 1m56s.
  The Medium finding led to a more precise Go guide and a record of who checks the batch.
  The four Low findings made the plan name the release check, use one reader after writing,
  settle raw strings and name the utility README. The Director kept double-quoted constants.
  Change review found 0/1/5 in 4m42s. It preserved function-local constants, separated lookalike
  cases, clarified regression coverage, narrowed tag handling, added failure reasons and restored
  the report's scope. All five plan changes survived. The Director moved the Go behavior summary
  to history before release. The Director's judgment is pending.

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
