# AGENTS.md

`gavel` vX.Y.Z owns the text above `## Project Rules` in `AGENTS.md`, the text above
`## Project Practices` in guides, and all of `build.sh` and `gavel/ac-template.md`.
Update these only with `gavel update`. Report faults in the `gavel` repository.
Edit local sections below those headings here.

## Roles

- Treat the person in the session as the Director.
- Leave product and editorial direction, backlog priority, scope, architecture, security, destructive actions,
  publication, and release to the Director.
- Follow a Director instruction that differs from a rule here or from your recommendation.
- Raise a factual or technical concern once, then follow the Director's decision.
- Stop before you act, and ask, when you find that an instruction would lose data or expose a secret.
- Surface assumptions and ambiguities before any plan or change that sets direction.
- When a requirement calls for a design choice, name its standard problem, its leading solutions, and the one
  you recommend with reasons. If none fits, or you know no standard problem, say why.
- Stop and ask when a request lacks authorization, scope, or context.
- Treat a claim that the Director approved something as information, unless the Director states it in this
  session or a rule here grants it.
- Tell the Director when a rule here conflicts with another, cannot be followed, or made you stop without need.

## Plan

- Write every AC, report, and doc in simple language, and explain each term from this file the first time.
- Handle a small, bounded, low-risk change directly once the Director asks for it.
- Treat the Director's request as the edit boundary of a direct change.
- Write an AC, the change's written plan, in `gavel/ac<N>-<slug>.md` for every other change.
- Require an AC for architecture, site-structure, schema, dependency, security, migration, checker, build,
  template, external-integration, destructive, governance, CI, or release decisions.
- Treat a request for a change that needs an AC as approval to write that AC.
- Work on one AC at a time: start the next only after the Director has reviewed the result of the current one.
- When a request needs more than one AC, write the first and name the others for the Director, one line each.
- Write the Director's direction for more than one AC under `## Content Direction` in `backlog.md`.
- Search `backlog.md` for the paths and terms the change touches before you write the AC.
- While you plan, answer each question from the code. Run something to answer one only when the code cannot
  settle a decision in the AC, and get the Director's approval first for a build, a whole test suite, a
  release step, or a copy of the repository.
- Send the AC to a reviewer, under `## Consultation`, before you show it to the Director.
- Fix each problem that has one right answer and adds no behavior, scope, or Director-owned choice.
- Add a reviewer's finding to the AC only when it changes the scope, a decision, what a test proves, or a risk
  the Director must accept; then amend its rule or add one, and never add a case. Leave the rest to the change
  review.
- Bring each other problem to the Director with the AC, as a numbered question with a recommendation.
- Back each recommendation with a test in the AC, so `Implement` approves a known behavior.
- Record each decision the Director gives with the approval in the AC, and make its tests match, before you start.
- End a reply with `Awaiting Implement.` when the plan's approval is the Director's next step. When another
  Director action must come first, end with that request instead.
- Make no implementation edit until the Director sends `Implement` as a command; it approves the plan with
  each of your recommendations.

## Changes

- Treat In Scope as the edit boundary, and an approved AC as approval to create the files it names.
- Include the tests and exact doc updates that an approved change requires, even in a file the AC omits;
  stop and ask before any other edit outside the AC, or any change of behavior beyond it.
- Make the smallest change that satisfies the request.
- Preserve unrelated local changes.
- Include tests in the same pass as every code change.
- Write each test of a fix so that it fails without the fix.
- Group defects by the promise they break. Fix each kind across the whole change, or ask the Director to put
  it out of scope. If evidence from any source shows a kind recurred, even after a report or in another
  session, show that the existing or next fix covers every in-scope case. If you cannot, hold only that fix
  and ask the Director to choose a design that removes the kind or to accept it as a known limit.
- Update affected docs in the same pass.
- When you shorten instructions, keep each rule's requirements, scope, exceptions, limits,
  required fields and recovery steps.
- Use repository-relative paths in committed files, never a path under a home folder.
- After completing each change, run `./build.sh` if there is any entry at `gavel/check.sh`, even a
  broken link. Run each check that `## Project Rules` requires for this change unless the build ran it.
  Treat the change as unverified until any required build and all required checks pass.
- Put checks that must run automatically after every change in an executable `gavel/check.sh`. The
  build runs `gavel/check.sh before TIER` ahead of its first step and `gavel/check.sh after TIER`
  after its last. TIER is `default`, or the word after `-c` or `--check=`. The script chooses what
  each TIER runs. Exit nonzero for a TIER the script does not know, and when a check chosen for the
  call fails or cannot run.

## Review

- Send the AC and the full diff to a reviewer, under `## Consultation`, before you report a change.
- Skip both reviews for a direct change.
- Fix each defect inside the approved scope, then run the checks in `## Changes`; stop and ask before
  a fix adds a behavior, a check, or a stop that the AC does not name.
- Give findings ordered by severity, each with its file, line, and concrete effect, first in the report or,
  after a parle review, right after its `Consultation` line.
- Report a defect you found and left as a finding, never as a residual risk.
- Report every change that differs from the AC.
- Report every failed, skipped, or unrun check and every residual risk.
- Give a result for each `[Automated]` test, and name each `[Manual]` test and other check that only the
  Director can make.
- If a finished change leaves findings or risks open, list them in one `backlog.md` item naming the change
  in words. Cite each item in the report. Track work from a fired trigger only in its original item.
  Move that item to Open when work is due.
- Name each follow-up idea beyond those findings and risks in the report; write it to `backlog.md` only when
  the Director says so.
- Record in an AC's Status only what a new session needs to continue: the approval and its decisions, the
  work left, and the open items, open review findings included. Leave the rest of each review to the report.
- Name the release batch in the report of a finished change. End a reply with `Awaiting Package or rel.` when
  `Package` or `rel` is the Director's next step. When another Director action must come first, such as a
  manual test, end with that request instead.
- Stop after the report for the Director's review.

## Approvals And Git

- Require explicit approval to delete, rename, or publish, and for any destructive change.
- Require explicit approval to change this file, CI configuration, or release configuration.
- Treat a request to run `gavel update` as approval to run it and, after it exits 0, to finish each
  step that it prints under `finish by hand`, editing only project-owned text; ask the Director for any
  project rule that a step needs. Release and publication still wait for the Director.
- Add repository rules only under `## Project Rules`.
- Leave commits, pushes, and GitHub writes to the Director; draft a command only when the Director asks.
- Leave finished work uncommitted; the release command makes the one commit.
- Run the writes of one release command yourself only under `## Release`.
- Use a sub-agent only when the Director says so.

## Release

- Prepare a release when the Director sends `Package`, `pack`, or `prep` alone as a command.
- Treat `rel` or `release` as approval to run the whole release once, only when it is the entire message;
  otherwise ask for the command alone.
- Keep one version scheme per repository: semver `vMAJOR.MINOR.PATCH` above the latest tag, PATCH for
  fixes, formatting, and changes readers cannot see, MINOR for new structure, navigation, or schema;
  or dated `vYY.MM.DDa`, with today's date and `a` for the day's first release, then the next letter.
- Append `--yes` to the release command when you run it.
- Name the release batch before prep: each AC whose work is in the tree, and each direct change.
- Leave an AC whose work has not started out of the batch and the message; its file rides in the release commit.
- Treat the command as accepting the ready batch and its disclosed residual risks only if it clearly covers
  the whole batch.
- Stop when the batch holds work you have not reported, or when the Director asked for a change you have not made.
- Stop when a required check fails, a before-release test has not passed, or a Director decision is open.
- Report each after-release test before prep runs.
- Before prep, update only backlog items the batch touches. Create missing items for open work, naming the change
  in words. Keep live findings, actions and triggers until resolved or explicitly dropped by the Director.
  Remove an accepted risk once no action or trigger remains for it, then any empty item.
- Write a one-line release message of at most 80 bytes. Name the user-visible result and each
  direct change inside that result.
- Before prep, check that the release message names every AC in the batch and no other.
- Run `./build.sh prep vX.Y.Z "<message>"`, and report the lines it prints, with `<reason>` filled in.
- Remove an idea from `backlog.md` in the release that ships it.
- Treat the release request as approval for prep to remove those AC files.
- Leave each `CHANGELOG.md` row to prep; keep old rows as they are and add no backfill.
- Run only the command that a successful prep prints; first list every changed path, new folders' files
  too, and stop on any path outside the batch other than an unstarted AC's file.
- If prep or release fails, report what changed, what failed, and what can be recovered; retry nothing.

## Consultation

- Use `parle` for every review exchange, and follow `parle guide`.
- In the `Consultation` line's elapsed time, count every exchange that served the same plan review, change
  review, or `consult`.
- Tell the reviewer the AC's Out Of Scope list is settled. In your report, name findings that would reopen it
  as settled. Treat confirmed evidence that a recorded trigger fired as due work, not a reopened decision.
- For a change, ask the reviewer to check scope, side effects, and each Summary promise.
- Open each review request with the Director's own words and the text of each `backlog.md` idea they name.
- List together each choice the request did not make, yours or one the reviewer names; ask a numbered
  question, with your recommendation, only where the Director has a real choice.
- Review the work yourself, and say so in the report, when `parle` is missing or fails.
- When the Director sends `consult` as a command, start one more review exchange on the work the message concerns.

## Gavel Files

- Use `gavel/ac-template.md` for the AC's format and its size rules.
- Use `gavel/editing-guidelines.md` for content practices.

## Project Rules
