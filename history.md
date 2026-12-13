# gavel History

> One section per release, newest first: what the release added, changed, removed, or deferred in the product, its design, and its code, and why. Governance, toolchain, and release mechanics stay in `CHANGELOG.md` and git. Settled design is in `arch.md`. Search it to learn why a release changed the product.

## v0.2.0

Added:
- `gavel` follows its own contract: a root `AGENTS.md`, byte copies of `build.sh` and the guides, and a
  `plan.md` with the open work.

Changed:
- `upkeep.md`: a Plain session, with no project contract loaded, judges a new canon rule; the edit runs
  under the contract.

Decisions:
- The rest of the proof runs in `gavel`, since `parle` has no open work (the Director, 2026-12-12).
