# gavel upkeep

Rules for whoever changes the canon, which is the set of files under `canon/`.
This file stays here. It is not copied into a repository.

- Keep chat style and personal preference out of the canon; put them in the agent's own config.
- Give a job to a tool or a check before you write a rule for it, and cut the rule once the tool carries it.
- Add a rule only for a named mistake that it would have prevented.
- Judge a new or changed canon rule in a Plain session, one that has loaded no project contract; make the
  edit under the contract.
- Find each master by folder: `canon/` holds the CODE files, and its `govna/` guides serve each stack that
  has no copy of its own; `canon/stacks/<stack>/` what differs by stack; `canon/doc/` the DOC files; `child/` and `orphan/` the child notes. DOC also uses
  `canon/govna/ac-template.md`. Starters are in `starters/` folders and each `.gitignore`.
- Make each change to shared text in every master that holds it.
- When a rule moves to another file, add an `AGENTS.md` line that says when to read that file.
- Keep `build.sh` self-contained: no sourced helper modules.
- Install the starter files once, in a new repository, and never copy them again.
- Copy each later canon change into every adopter: only the text above the boundary heading (`## Project Rules`
  in `AGENTS.md`, `## Project Practices` in a guide), and whole files that only the canon owns.
- Copy the stack's `build.sh` to every declared child in the same change.
