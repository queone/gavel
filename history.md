# gavel History

> One section per release that made a decision or accepted a risk, newest first, with the reason for each. What a release changed is in `CHANGELOG.md` and git, and settled design is in `arch.md`. Search this file before you ask to reopen a decision.

The full text up to v0.54.0, with the blocks that some bullets here refer to, is in `git show v0.54.0:./history.md`, run from this folder.

## v0.100.0

Decisions:
- The root backlog is `backlog.md`, not `plan.md`. An AC is the plan for a change, and a backlog item
  is not approval to change anything.
- `gavel init` and `gavel update` move `plan.md` to `backlog.md` and change its title. gavel owns the
  file, so the v0.65.1 rule of no move step does not apply to it.
- The build reads a lone `plan.md`, and `plan.md` at HEAD, until every adopter has moved. Both files
  fail the build.
- The `IE` prefix and the `## Ideas To Explore` heading stay. A later change can rename the heading.
- No code or test guards against a symlink, a folder or another file type at a path that gavel owns.

## v0.99.0

Decisions:
- An `Awaiting` line ends a reply only when its command is the Director's next step. Otherwise the reply
  ends with the action that comes first.
- The same condition covers `Awaiting Implement.`. Numbered questions do not come first, since `Implement`
  accepts each recommendation.

Risks:
- An agent may read "`Package` or `rel`" as "either is possible" while a test waits. The rule's manual-test
  example covers this case, and a fresh reviewer read it correctly.

## v0.98.0

Decisions:
- A new or renamed utility gets a short name that says its purpose and is easy to say aloud.
  People read a name even when only agents run the utility.
- A utility that agents run in the background may take a longer name. Its help holds the details.
- The rule covers new names and renames only. Existing names stay.

## v0.97.0

Decisions:
- `history.md` records an accepted tradeoff and why; `plan.md` keeps its live actions and triggers until
  resolved or dropped. One file cannot both explain a choice and track what remains.
- Work from a fired trigger stays in its original plan item, so it is tracked once.
- A release command accepts the disclosed residual risks of the batch it covers.

## v0.96.0

Decisions:
- Remove obsolete checks when removing a behavior. Keep or add checks for current requirements,
  including a promised refusal. A passing test can otherwise outlive its purpose.

Risks:
- An agent may mistake a required refusal for evidence that the old behavior is gone and skip its test.

## v0.95.0

Decisions:
- `gavel` owns the text above each boundary, so update replaces an edit there and does not protect
  it. Git keeps the copy it recorded.
- Update compares a project only with the current release. It still refuses an `AGENTS.md` that
  names no release, or one before v0.16.0.
- With no manifest, the DOC guide marks a DOC project. Any other such root is refused.
- The index keeps its 10 newest entries, plus the release gavel's own `AGENTS.md` names.
  `TestReleaseIndex` runs eight sample upgrades in place of every tag.

Risks:
- A rule committed above a boundary is replaced. A Git filter that changes text as Git saves it
  can lose that text.
- A project from before v0.48.0 with no manifest loses its repair command.

## v0.94.0

Decisions:
- Tests no longer prove that withdrawn behavior stays gone, by the v0.91.0 rule. Each
  wider test keeps its checks of current behavior.
- `gavel drift --all` and `-a` get the refusal of any option, since no project uses them.
- gavel no longer refuses a root that holds a `govna` entry. Every project has left Govna,
  and Govna is frozen.
- The agent writes a change's item of open findings and risks at its report, so the
  Director sees it before the release.
- Before prep, the agent makes each change's item list exactly what is still open, so a
  late finding stays and a fixed one goes.

Risks:
- A root that still holds a `govna` folder now gets an ordinary update, with no warning.
- An agent may skip the item at the report; prep then writes it.

## v0.93.0

Decisions:
- Before prep, agents put each finding left unfixed and each residual risk in one
  `plan.md` item. Prep deleted the AC, and its open findings were lost. (replaced in v0.94.0)
- What `history.md` records stays out of the item, so no settled risk reopens.
- The rule names no `plan.md` heading; the plan check keeps each item valid.
- The release writes the item without asking; other follow-up ideas still wait for
  the Director's word.

Risks:
- Agents may skip the rule. A prep step that copies the AC's open items can replace it.

## v0.92.0

Decisions:
- A Go test fails when a bullet in a canon `AGENTS.md` or development or editing guide
  starts with an unlisted word. A check carries the imperative style, not a rule.
- The test checks every `- ` line at any indent, code fences included, so no rule can
  hide behind a fence or an indent.
- The test rule says "previously rejected or withdrawn"; "the Director" added nothing.

Risks:
- The test checks only the first word, so "Build output is stale." passes.
- A Markdown-only canon edit meets the test only at the next full build.
- A reader could take "rejected" to mean rows the code rejected by mistake.

## v0.91.0

Decisions:
- Agents add no test whose only job is to prove that behavior the Director rejected or
  withdrew stays gone. Such a test guards code no one expects to see again.
- The rule goes in the development guide's `## Testing Expectations`, not `AGENTS.md`,
  to keep `AGENTS.md` short.
- The AC template asks for a fail-without-fix check only for a defect fix.
- Existing absence tests stay until a later audit removes them in each repository.

Risks:
- Agents read the guide less often than `AGENTS.md`. If the mistake recurs, the rule
  moves to `AGENTS.md`.

## v0.90.0

Decisions:
- Agents group defects by the promise they break, so a new name for the same failure
  cannot reset the recurrence rule.
- The recurrence rule moves from `## Consultation` to `## Changes`. It now covers builds,
  tests, Director reports and direct changes, not only review findings.
- A recurrence counts across reports and sessions when evidence shows it. An adopter's
  agent patched one kind for hours, across reviews and Director reports.
- Without proof of full coverage, the agent asks the Director for a design that removes
  the kind, or a known limit.
- Rounds still count per exchange. With the recurrence rule in place, a count across
  exchanges adds little.

Risks:
- No check shows that an agent groups defects well. Only later sessions show whether
  the rule stops repeated patching.

## v0.89.0

Decisions:
- The three v0.88.0 rules on proposals, evidence, and pushback are withdrawn, and the
  v0.87.0 concern rule returns. In one before-and-after test, the first two changed nothing.
- The pushback rule differed in one run per version, which cannot tell an effect from
  chance. `plan.md` keeps the idea, its test design, and its trigger.
- The change ships as a forward release, not a Git revert, so the v0.88.0 release index
  and version stay.

## v0.88.0

Decisions:
- Agents weigh each Director proposal on its merits and check each factual claim, an
  instruction's premises included, before they agree. Models tend to agree with their user. (replaced in v0.89.0)
- Agents cite a file and line, command output, a doc link, or a `history.md` entry for each
  premise, and label an unchecked one. Memory alone is no evidence. (replaced in v0.89.0)
- A concern no longer stops at one mention. Agents answer challenges on their merits, keep
  their assessment through pushback, and never argue the point after the decision. (replaced in v0.89.0)
- The rules on proposals and on pushback ship without the named mistake that a new canon
  rule needs, as a one-time exception.

Risks:
- No check can tell whether a reply tested a claim. Only the manual before-and-after test
  shows the rules work, and one case proves little.

## v0.87.0

Decisions:
- `--markdown` names the first changed file that is not Markdown, then runs the full build with
  the tier `default`. A month's audit found 27 refusals, each a wasted run.
- Plain `./build.sh` stays the full build. Automatic Markdown detection is gone: each
  review round found another way for it to skip tests.
- `--markdown` stays: making every Markdown-only build full would cost up to about 1h 48m a month.
- A named tier with `--markdown` still exits 2, and the full build before prep stays.

Risks:
- A `--markdown` run that falls back still never counts as release evidence, so an agent may run
  a second full build before Package.

## v0.86.1

Decisions:
- `gavel`'s own build warns on a stale launcher pin and goes on to its tests. Only Package
  can fix a stale pin, so failing there hid every later step.
- Prep and its dry run stop on a stale pin, and on an untagged pin that is not the version
  being prepared, so no release ships one.
- A missing pin line, a shipped pin without its tag, and a file or commit Git cannot read
  still fail the build: Package fixes none of them.

Risks:
- The compare reads the tag's copies only until the first change, so a missing Git object
  after it goes unseen. Reading every copy costs a Git call per file.
- The release command does not check the pin again: a tag deleted between prep and release
  goes unseen.

## v0.86.0

Decisions:
- No build or prep step checks line width. Agents cannot count columns, so a width check made
  them write, then refill. Width is the Director's chat preference only.
- A history bullet takes every later line until the next bullet, label or `## ` heading
  outside fenced code. No word escapes, so no line is refused.
- The 150-word limit counts every word in the section but the labels.

Risks:
- A stray line can count toward a bullet.
- Fence detection is best effort: an edge case can move words between bullets, but the
  section limit still counts every word.

## v0.85.0

Decisions:
- After a parle review, the report follows parle's layout: the outcome, the `Consultation`
  line, then the findings. Findings no longer lead that report, so the two rules agree.
- The line's elapsed time counts every exchange of one plan review, change review or
  `consult`. parle cannot tell which exchanges form one review; only the caller can.
- No separate total line: one line keeps reports short.

Risks:
- The line's finding counts cover only the final review, while its elapsed time covers
  every exchange of that review.
- Time between exchanges is not counted, since no parle output records it.

## v0.84.0

Decisions:
- Each AC gains a short `## Known Solutions` section that names the standard problem, its
  proven solutions and the pick, so plans stop rebuilding what is already solved.
- The agreement asks for the same naming when a requirement calls for a design choice in
  chat, since an AC comes too late for that advice.
- No build check reads the section: a check cannot judge its content, and ACs stay small.

Risks:
- Prep and the release skip child checks when a `gavel` link's target disappears between
  two lookups in one run. Only another process changing the link during the run causes
  this.
- "If none fits" can be read across all problems, and "say why" allows one blanket reason.
  The shorter text stays.

## v0.83.0

Decisions:
- Prep, the release and the build read `gavel/children.txt` without waiting on a pipe, and
  refuse one that is not a regular file. A pipe with no writer hung them before.
- A link to a regular registry file still works.
- `readRegular` returns a failed `Stat` as its own error, so no reader is told to replace
  a valid file.

Risks:
- A pipe test that fails by timeout leaves its reader blocked until the test run ends.

## v0.82.0

Decisions:
- Prep and the release refuse a code-stack parent while a declared child has changed or
  untracked files, or no `vX.Y.Z` tag at `HEAD`. Only the agent kept this rule before.
- The child state check runs before the override check, so the agent releases a child
  before it removes the override.
- The release checks each child again after approval, since a child can change while the
  release waits.
- Only an absent `gavel/children.txt` skips the child checks. Any other error, a broken
  link included, stops prep and the release.

Risks:
- A `gavel` link whose target disappears between two lookups in one run reads as an absent
  registry, so the child checks skip.
- A named pipe as the registry hangs prep and the release, as before.
- A regular file named `gavel` now stops prep and the release, even with no children.

## v0.81.1

Decisions:
- Every `internal/build` test fixture runs Git with maintenance and automatic garbage
  collection off. A commit's background maintenance changed `.git` while a test read it,
  and failed two builds.

Risks:
- No test can force that race, so only later builds can show the failure is gone.

## v0.81.0

Decisions:
- The build checks `plan.md` and each AC, and prep the shipping `history.md` section, at a
  90-character greedy fill, the width the Director reads in chat. (replaced in v0.86.0)
- The check refills each block and names the first line that differs, so one pass fixes
  it.
- Code spans never break; fenced code, headings, tables, quotes and labels are exempt.
- The history check runs at prep only, so builds take no longer.
- This started before the planned week of 90 in chat ended.

Risks:
- Each adopter's next build fails until it refills its `plan.md` and any open AC.
- A line with two spaces between words gets a finding whose words already match.
- Wide characters count as one, and hard line breaks read as plain lines.

## v0.80.0

Decisions:
- Prep refuses a shipping `history.md` bullet over 30 words or a section over 150. The v0.79.0 section
  ran 305 words and restated `arch.md`.
- 30 words, not Govna's 25, leaves room for a decision and its reason.
- Bullets carry no sign-off or date; every decision is the Director's, and the release gives the date.
  Older sign-offs were removed.

Risks:
- No check finds a sign-off, and no check reads what a bullet says.
- Older bullets still date events in their text, such as "On 2026-12-13".

## v0.79.0

Decisions:
- Rust and Swift prep set a lone utility's version, as Go prep does, so a utility that prints it
  matches the tag.
- Prep keeps a declaration that already holds the version; the guides said to raise it by hand.
- Each new or changed canon rule must beat Govna, now read at its GitHub URL; the local copy is gone.

Risks:
- Prep now fails wherever the build's utility reader fails, also with more than one utility.

## v0.78.0

Decisions:
- A Go build whose test step fails saves that step's output to one file, and its failure message names
  the path. One full build failed here with its output cut before any failed test's name, and the next
  run passed, so the name was lost.
- The file is at the path that `git rev-parse --git-path gavel-test-output.txt` prints. One fixed
  command finds it in every repository, and Git never tracks a file there. The private folder for
  development utilities has a hash in its name that a reader cannot work out from the checkout.
- A later build that passes keeps the file. A rare failure then keeps its record through a rerun, and
  the file's time shows its age.
- Only the Go build saves. The Rust and Swift builds hold none of their tools' output.
- The file holds both of the step's streams, in the order printed, from the `go test` line. A `go` that
  cannot start is saved too.
- The file's mode is never wider than 0600, and is 0600 before any text is written. No call makes a
  file with a mode that ignores the umask, so the build sets the mode on the empty file.
- The build removes no access list. An account that an access list on the Git folder lets in can read
  the file, and so can a reader on the same account.

Risks:
- A secret that a test printed stays in the file until the next failed test step replaces it.
- The step's two streams share one lock, to keep the order. A reader that waits for a line on standard
  error and does not drain standard output can block the build.
- The copy of standard error needs a pipe. A `go` wrapper whose helper keeps standard error open after
  the wrapper exits makes the build wait for that helper.
- A passing run writes its output once to the build's temporary folder, and needs the room for it.
- A kill that no program can catch can leave the new file beside the saved one.

## v0.77.0

Decisions:
- An install, by `gavel init` or by `gavel update` in a new repository, fills the two starter blanks as
  it writes the starters: the root folder's name for `<repository name>`, and `Go`, `Rust` or `Swift`
  for `<stack or platform>`. So a new repository's first build no longer fails on a blank, which
  replaces the last sentence of that v0.74.0 decision. The build's check stays, for a project that kept
  a blank.
- The name is the root folder's name. It needs no input and works for every stack. A Go module path or
  a Git remote would need a rule for each stack.
- The install leaves `<repository name>` when the root has no folder name, or when the name holds a
  line break or one of the two blanks. The build then names the blank. No other name is invented.
- A time limit for the help probe, and `--parallel` for the Swift test step, wait in `plan.md`. No
  build has hung on a help probe, and no Swift test step is on record as too slow.
- The help probe keeps its code for a capture file that fails to open. The build stops then and the
  program ends, so the other file closes anyway.

Risks:
- A folder name with a Markdown mark, such as `*`, lands in three headings as it is. The project owns
  those files and can fix the line.
- A test in `internal/build` fails in rare full runs, and its cause is unknown. `TestPrepTagStorage`
  did so earlier, on its check that prep wrote nothing; it now prints the paths that changed.

## v0.76.0

Decisions:
- The agreement gains one rule in `## Plan`: write the Director's direction for more than one change's
  plan in `arch.md` itself. The DOC master says `plan.md`, since a DOC project has no `arch.md`. In one
  project, a document set the direction for twelve changes in a row. It sat in the root folder, in a
  file of its own, and git did not track it. It was lost, and later work drifted from it.
- The rule has 12 words. A wording of 33 words kept a file of its own, with a link from `arch.md` and a
  read before each plan; it was too long. The short rule gives up such a file as the
  only home of direction. Git tracks `arch.md`, and the agent searches it before each plan, so the rule
  needs no link and no git command.
- The rule is in the agreement, not in the plan template. The template shapes one plan, and direction
  is not a plan.
- Govna keeps roadmap decisions in `plan.md` and has no rule for a document of its own. A review by a
  session with no project contract loaded left no Medium or High on either form of the rule.

Risks:
- A search of `arch.md` for a change's terms can miss a recorded point.
- No rule shows a point that no plan has started. An idea in `plan.md` for each point shows it, when
  the Director asks for one.

## v0.75.0

Decisions:
- The agreement gains one rule in `## Changes`, in the code master and the DOC master: when you shorten
  instructions, keep each rule's requirements, scope, exceptions, limits, required fields and recovery
  steps. In one project, a trim of an agent guide that meant to remove repeats only lost five things: a
  privacy rule for a whole request, a case for a missing tool, a promise that a step stops before any
  charge, the fields of a report, and a recovery step.
- The rule ships under the v0.60.0 decision on the draft guide: its catch is from after the trial's
  first audit. The draft guide's other rules have no catch yet, so they stay out.
- The rule is in the agreement, not in a guide. Every session reads the agreement, and a session reads
  a guide only when the work calls for it.
- The rule has 16 words. A wording of 38 words also named evidence to check and where each rule
  applies, and no loss showed a need for either. Govna's nearest lines keep each section's meaning and
  name no kind of text to keep. A review by a session with no project contract loaded left no Medium or
  High on the wording.
- The rule covers instructions for any reader, not only for agents.

## v0.74.0

Decisions:
- Go prep bumps the usage line of the root `README.md` when the first text block of its `### Usage`
  section opens with `<utility> v<current version>`, for a utility that prep bumps. One Go project kept
  its help there, and its own test of that block failed after its first release.
- No build compares the root usage block with the help. A root `### Usage` section may hold other text,
  and a project that keeps the help there owns that test.
- Nothing runs the tests on the files prep wrote. A test run in prep would make every prep as long as
  the project's tests, and would reopen the decision that no prep runs a build. Both
  stay as they are.
- Every stack's Markdown checks refuse a starter blank, `<repository name>` or `<stack or platform>`,
  left in the root `README.md`, `arch.md` or `plan.md`. One project shipped with the starter title in
  its `plan.md`. So a new repository's first build fails until its blanks are filled (this last
  sentence replaced in v0.77.0).
- The root README reader and the blank check read plain Markdown as the starters and the guides write
  it. Two review rounds found thirteen rarer forms, and no fix could cover every form without a
  Markdown parser, which would be a new dependency. Rarer forms are out of scope.

Risks:
- A test that fails only on the files prep wrote, for a cause other than the root usage line, still
  ships. A later build finds it.
- A project with a starter blank left fails its next build after the update. The message names the
  file, the line and the blank.
- A root `README.md` that is a hard link changes under its other name too when prep writes it, and the
  restore command names only this one. The same holds for every file prep writes.
- On a rarer Markdown form, such as `### Usage ###`, an indented fence or an HTML comment, the reader
  skips a bump or bumps another help line that names the current version, and the blank check reports
  a blank that sits in code or misses one.

## v0.73.0

Decisions:
- Each run of a utility probe, `--version`, `-h`, `-?` and `--help`, gets a new empty folder as its
  working folder, in every stack and in the Go release. A utility that ignored `-h` acted for real on
  the Director's Mac with the build's whole environment.
- A probe run gets only `HOME`, `TMPDIR` and `PATH`. If the other variables stayed, a moved `HOME` would
  not move a set `XDG_CONFIG_HOME`, and a token in the environment would stay in reach.
- `PATH` is the run's empty folder. A compiled utility needs no `PATH` to print help. With `/usr/bin:/bin`
  a utility that acts still finds `git`, `rm` and `curl`, and an unset or empty `PATH` makes the system
  search a default path or the working folder.
- Go and Rust probes run in that folder, not in the package root, so a utility that acts on its working
  folder does not change the repository.
- A probe refuses, before it starts the utility, when the path of its run folder holds a colon. `PATH`
  would split that path into folders that are not empty. The message names the folder and says to set
  `TMPDIR` to a path with no colon. The other choice, a `PATH` of `/dev/null` in that case, would break
  the rule that the three variables name the run's folder.
- A build in a temporary folder with a colon now stops at the first probe, so the refusal of the
  `after` call for the same reason is no longer reached through a build with a utility. That check stays.
- A probe that fails for what the utility did or printed ends its message with a note on the empty
  folder and the three variables, since they can be the cause.
- No canon rule changes: the build now does the job, so no guide tells a utility to print help first.
- The idea on a Go project's first release is a separate, later change. A time limit for the help probe
  is a new plan idea.

Risks:
- This is no sandbox. A utility that calls a program by its full path, writes to a full path or to one
  with `..`, reads the home folder from the user database, or uses the network still acts.
- A utility that acts only inside the run's folder, prints correct help and exits 0 passes its probe.
- The help probe has no time limit. A utility that ignores `-h` and never ends still hangs the build.
- A utility whose help needs a variable, a file in the home folder or the package root, or a program on
  `PATH` fails its first build after the update. Its project fixes it to print help first.
- A build of a project with a utility is refused while `TMPDIR` holds a colon. It is hard to fix only
  where the one writable temporary path holds a colon.

## v0.72.0

Decisions:
- `gavel update` and `gavel init` no longer print the request to trim an older `history.md`, and update
  no longer reads that file. The last project on Govna has moved, and a check of each known project's
  `history.md` found no old label. The request's text stays in
  `git show v0.71.0:internal/gavel/steps.go`.
- The plan idea on moving each Govna repository is closed. Its note on `suspend` left with it, since no
  trial asked for it.
- `README.md` presents `gavel` as its own project. It opens with one sentence, has a short
  `## Why` section, and names Govna in one bullet. The opening and the Why text are settled,
  with no closing line.
- The move guide, `## Moving from Govna`, left `README.md`, since no minimum of Govna mentions was
  reachable with it in place. It stays in `git show v0.71.0:README.md`. The refusal of a `govna` folder
  stays, and its line now names the `README.md` of `gavel` v0.71.0. (replaced in v0.94.0)
- The v0.71.0 paragraph that put the agreement's review rules before step 1 of the move left with the
  guide. The tagged guide still holds it.
- The kept tests of the guide's text went with the guide. The test of a hand move stays, since it proves
  the refusal and that a hand move leaves no drift. (replaced in v0.94.0)
- Govna stays the reference for a canon rule, by the project rule in `AGENTS.md`.

Risks:
- A repository that nobody checked, with an old label in `history.md`, gets no request from this release
  on. Its Director asks for the trim by hand.
- The guide at v0.71.0 is frozen, and no test follows it with a later binary. A later mover uses that
  tag in its steps and then runs `gavel update`.

## v0.71.0

Decisions:
- After an install, `gavel init` and `gavel update` print a first step that tells the agent to read
  the root's new `AGENTS.md` at once, and to finish the review of a plan or a change before it shows
  that work to the Director. A session loads its agreement only at startup. In one new repository and
  in one move from Govna, a plan written before the switch reached the Director with no review.
- The instruction is a printed step for a new repository, since its agent reads the command's output
  and not `gavel`'s `README.md`. A move installs by hand, so `README.md` says the same before step 1
  of the move, and names the agreement that governs from the start.
- The step's wording passed a Plain check, a review by a session with no project contract loaded,
  and the Director approved it. A test holds a copy, so a rewording needs both again.
- `gavel init` prints the heading and the steps that an update prints for an install, the step on
  project rules too. The output grants no approval, as in v0.65.0.
- By the same rule, init also prints the request to trim an older `history.md` where one exists.
  (replaced in v0.72.0)
- The agreement does not change. Its rule on `gavel update` still names that command alone.

Risks:
- A session may ignore the printed step. It is information, as every output line is.

## v0.70.0

Decisions:
- Rust and Go prep refuse a version below the declared one, in prep and in its dry run, before any
  write. The declared version is `[package].version` in `Cargo.toml`, or the `programVersion` that
  prep would write. Before, prep wrote the lower version over it. A check in the tool needs no new
  rule, so the agreement keeps "Use a version above the latest tag".
- No option allows the lower version. A project that wants it lowers the declared version by hand
  first, and the refusal says how far.
- Prep compares the three numbers of each version, of any length. Go does not compare a utility that
  prep skips. An equal version keeps its result: Rust accepts it, and Go refuses it.
- Prep still accepts a version below the highest tag, as for a fix to an older line. Swift prep
  writes no version, so it does not change. (replaced in v0.79.0)
- `README.md` no longer tells an agent to record a bug in `plan.md` when a parallel test run exposes
  one. The agreement says to name it in the report, and the Director decides.

Risks:
- A project whose source declares a version above the one it means to release now fails prep until
  someone edits the declaration.

## v0.69.0

Decisions:
- `gavel init go MODULE-PATH` creates `go.mod` and then installs. In a new, empty repository,
  `gavel init go` refused until an agent ran `go mod init` by hand, so a new Go project took two
  commands.
- Init runs `go mod init` itself, after every check has passed and before its own writes. Go writes
  the file, so Go picks the `go` line and judges the module path. Init refuses only an empty path and
  one that starts with `-`.
- With a module path, init refuses a root that holds an entry named `go.mod`, as it refuses each
  file that it would create.
- Rust and Swift keep the refusal that prints the command. Those commands need no input, and they
  choose a project shape, a library or an empty package.
- In a new repository, the refusals of `gavel init go` and `gavel update` name
  `gavel init go <module-path>`. `gavel update` takes no module path. Its refusal of an older Go
  project with no `go.mod` still names `go mod init <module-path>`, since init refuses a root with an
  agreement.

Risks:
- A write that fails after `go mod init` leaves `go.mod` and the files already written.
- A Go setting that sends `go mod init` elsewhere, such as `-modfile` in `GOFLAGS`, is not checked
  first. Init stops when the root has no regular `go.mod` afterwards, and leaves what Go wrote.

## v0.68.0

Decisions:
- After a full Rust or Swift build, the `Next:` line names the project's declared version when it
  is above the highest tag, and otherwise the patch after that tag, as before. One Swift project
  declared 0.4.0 over a tag of v0.3.1, and the line suggested v0.3.2.
- The declared version in Rust is the one that prep reads from `Cargo.toml`, by prep's rules. In
  Swift it is the highest `ProgramVersion.swift` among the executable products. A project that
  gives none keeps the old line, and the build prints nothing more.
- Rust prep accepts a version that `Cargo.toml` already holds. It skips that write, says so, and
  requires that the file did not change. Before, prep with that version failed after its writes,
  and prep with the patch version wrote `Cargo.toml` down.
- Rust prep refuses a `Cargo.toml` that is a symbolic link before any write, for every version, as
  prep refuses a linked `CHANGELOG.md`. It also requires that the saved tree holds `Cargo.toml` as
  a regular file. Without both, prep with an equal version would pass on a link, and the release
  could tag a commit whose `Cargo.toml` leads nowhere.
- Swift prep, Go prep and every stack's release do not change.

Risks:
- Rust and Go prep still write a version below the declared one. That idea is in `plan.md`.
- A `Cargo.toml` that is a hard link, or one that a Git clean filter rewrites, is not checked.
- A Rust project whose `Cargo.toml` is a symbolic link now fails prep at its checks. It failed
  before too, but after prep's writes.

## v0.67.0

Decisions:
- In a Go, Rust or Swift project, the build refuses a `gavel/check.sh` with more than 40 lines of
  code, where a blank line and a line that starts with `#` do not count, so a comment costs nothing.
  The build guides state the direction as text, and one project's short launcher called a long
  shell script. A launcher that only picks its tests by call and tier needs far fewer lines.
- The build also refuses a script with no Go test file under `gavel/check/`: a regular file named
  `*_test.go`, at any depth, found without following a link. The build opens no such file, so the
  check needs no Go and no parser. A script that only runs one tool now needs a Go test for it.
- Both checks run before the script's first call, in every build that calls it, `--markdown`
  included. The size check comes first. Help, prep, dry prep and release skip both, as they skip
  the script. A DOC project gets neither, by the v0.66.0 decision.
- The build does not check that the tests under `gavel/check/` run in parallel. A step that ran the
  module would ignore the script's tiers and start a project's long entry test. A scan of the
  source would force a mark on a test that must run alone and accept a call that the run never
  reaches. That part of the idea stays deferred in `plan.md`, and the guide rule stays as it is.
- What stays from v0.59.0 and v0.66.0: the three code build guides keep the direction, and a `.go`
  file under `gavel/check/` does not count as a Go project's code.

Risks:
- A launcher can have Go tests and still call a long shell script. The build does not check that
  the script launches the tests.
- The second check counts any file of that name, such as one in a `testdata` or `vendor` folder,
  one that a build tag excludes, or one with no test function.
- The first build after an update fails in a code project that breaks either rule.

## v0.66.0

Decisions:
- The DOC agreement no longer says how a project writes the logic of its check script. It loses the
  rule that made the script a thin launcher with its logic in Go tests, and gains none. Its rules on
  the two calls, the tier and the exit status stay. A DOC project's checks need no Go, and one whose
  check logic is a shell script needed a project rule to set the canon rule aside. The rule before
  it already puts the checks in `gavel/check.sh`, and a line that only permits a script would
  prevent no mistake.
- What stays from v0.59.0: the three code build guides keep the direction, a `.go` file under
  `gavel/check/` does not count as a Go project's code, and no size limit is set. (replaced in v0.67.0)
- The idea of enforcing the direction stays deferred in `plan.md`, for code projects only. (replaced in v0.67.0)

Risks:
- A DOC project that keeps Go tests under `gavel/check/` no longer has a rule that asks for them, or
  for parallel tests. They still run.

## v0.65.1

Decisions:
- The Govna move stays manual, as v0.16.0 decided, and `gavel update` gains no move step. One hand
  move showed that most of its time goes to steps that need judgment, and few Govna projects
  remain. The idea of doing the move in update leaves `plan.md`.
- `README.md` ends the move with a run of `gavel update`, which prints the request to trim an older
  `history.md`. It also warns that the first build may fail on a check that Govna's build lacks.
  (replaced in v0.72.0)

## v0.65.0

Decisions:
- A request to run `gavel update` approves the run and, after it exits 0, each step that it prints
  under `finish by hand`. A rule in the agreement, under `## Approvals And Git`, gives that approval,
  so the Director says "run gavel update" and no more. Before, `README.md` gave a longer request
  for it. Release and publication still wait for the Director.
- What stays from v0.56.0: update prints the request to trim an older `history.md`, `README.md` does
  not hold it, and update never writes that file. (replaced in v0.72.0)
- Update's output does not change. The rule names the heading that update prints, and a test keeps
  the two equal. An output line that granted approval would be a claim, which the agreement treats
  as information.
- The request approves no edit to test code, and no new project rule; the Director asks for those.

Risks:
- A session that has not loaded the rule may stop after the run and ask before it finishes the
  steps: in a new repository, and in the one update that brings the rule to a project. The Director
  then says to finish them.

## v0.64.0

Decisions:
- Prep and the release refuse a project folder below its Git root, before either writes. Git names
  each path from the root, and prep and the release name it from the project folder, so prep wrote
  its files and then failed with a restore command that named the wrong paths. They are not made to
  work there: the release's tag would name a commit of the whole repository.
- "Before any write" covers what prep and the release write: project files, Git's index, objects and
  refs, and their temporary folders. The launcher's install of the pinned `gavel` comes before any
  command and stays outside it, so the launcher gets no Git root check.
- The release makes its work tree check and the new check first, before the Go release reads
  `go.mod` for its toolchain and before the temporary folder. Their errors now win over a `go.mod`
  error.

Risks:
- Not defended: the user's own Git trace settings, such as `trace2.eventTarget`. With one, Git
  writes its trace on every call, the two checks included, as it did before.

## v0.63.0

Decisions:
- In the Codex sandbox, the launcher also sets its own Go cache for a full build that names a tier,
  with `-c` or `--check=`. A plain build already got that cache, which outlives a build. The tier came
  in v0.59.0 and the launcher's rule did not follow it, so a build with a tier compiled from scratch.
- Codex's `sandbox_workspace_write.writable_roots` can open the normal Go and `staticcheck` caches, as
  checked with `codex-cli` 0.178.0. It is not advised, and no doc offers it. The Go cache is already
  warm, the `staticcheck` cache costs about one second, and the setting lets a sandboxed command
  change caches that builds outside the sandbox trust.

## v0.62.0

Decisions:
- In a Rust project with a utility, compile the release build with every feature, as `cargo install`
  does, and run the version and help probes on that binary. Before, the probes ran a binary with the
  default features, and the installed one was never probed. `cargo install` keeps its flags; with
  the same features, profile and target folder it compiles nothing and copies that binary.
- When a feature changes a utility's help, the README `### Usage` block must show the help with
  every feature on, since the installed binary prints it. No message changed.
- Record a digest of each probed binary, and compare the build's own copy after the install. On a
  difference, exit 1 at once with the installed path and "rerun ./build.sh", and run no second probe.
  The changed binary is already installed either way, so a second probe saves nothing.
- Keep the copy for the project's check from the build's own target folder, not from the shared
  install path, which another build can replace. The check, the probes and the install see one binary.
- A project with no utility keeps `cargo build --release`. It installs nothing, so a change there
  would lose the default build for no gain.

Risks:
- In a project with a utility, no step compiles the default feature set any more. No step tested,
  linted or installed that build. A project that needs the compile can run it in its `gavel/check.sh`.
- A binary that changed after the checks stays installed. The build exits 1 and names its path.
- The build does not defend against a change to Cargo's own settings during a build, such as a new
  `build.target`, which moves the binary that `cargo install` copies. A `build.target` set from the
  start fails the first probe.

## v0.61.0

Decisions:
- In `gavel/children.md`, ask for each child as a writable session directory before any command that
  may write or build in it, prep and release included. The old line asked for it only before an edit.
  That trigger missed a release whose child no agent had edited: a parent's release stopped when
  `gavel update` had written the child's only change.

## v0.60.0

Decisions:
- Add four rules for any utility to the three development guides: two on its results and errors, two on
  the tests of its commands. They come from the trial of a draft guide in another project. They go in
  the present guides, since they hold for any utility. A separate guide would need an install entry, its
  copies and a `## Gavel Files` line for four lines. No present line of a guide repeats or contradicts
  them, so none changed.
- Ship a draft rule only when it has a catch, a named mistake it helped find, from after the trial's
  first audit. "Resolve a moving reference once" and "Change saved state only after the result reaches
  the caller" have first-audit catches only, and wait for a later one.
- Copy no line from Govna. Its lines on errors, recovery and stale data do the same job in seven lines,
  and it has none on what the test of a command checks or on running a recovery command.
- Pin the guide text with no kept test. Such a test needs an edit with every later rewording, and the
  release index already fails `gavel drift` when a copy differs from its master.
- Add no build check for a command's help with these rules. A check must first settle a command
  inventory, single-command utilities, a `help` command, stdin and option shorthand. It waits for a
  later catch.
- No canon rule sizes a plan to the fault it fixes or the gain it can show. Two plans in another
  project went too far: one added a stored file, with its own name, lock and cleanup, to fix one error
  line; one built a six-run trial with a logging wrapper to judge a change of about 50 tokens. Plan
  review did not stop either, and neither did "Make the smallest change that satisfies the request";
  the Director did. `parle`'s plan review now asks whether a plan's cost is in proportion to its gain.
  A canon rule waits for a case that gets past that question.

## v0.59.0

Decisions:
- Keep one optional `gavel/check.sh` in each project, and call it twice in a full build: with
  `before` ahead of the first step and any child, and with `after` once the other steps succeed. A
  project can then prepare its build and test the result. A `--markdown` build makes only the
  `after` call, since it has no build step to prepare. A child failure still stops the parent.
- Pass a tier as the second argument: `default`, `markdown` under `--markdown`, or one word that the
  caller names with `-c` or `--check=`. `gavel` gives the word no meaning, and the script chooses the
  checks. A child always gets `default`. Refuse a named tier, with exit 2, in a project with no
  script. Require a DOC build after each change only when the script has an entry. Keep local rules
  for checks that need judgment or a different time.
- Leave the reuse of a passing run to the project, for its own checks only. No status of `before`
  skips a build step, so a wrong reuse skips one project's own checks and never a step of the build.
- Give the `after` call this run's own copies of the built utilities, in `GAVEL_CHECK_BIN` and first
  on `PATH`, because another build of the same checkout can replace the installed files while a check
  runs. Drop an inherited value, so no other call, step or child sees one. In Rust the copy is the
  binary that `cargo install` built with every feature, since that is the installed one.
- Refuse the `after` call, with one message, when the path of that folder holds a colon. `PATH`
  would split the entry, and a lookup by name could then find an older utility with no warning.
- Keep no folder for a check's logs or evidence. The project owns them, as it owns the reuse of a pass.
- Keep the build's temporary folders available to the `after` call, then remove them on success or
  failure before printing any next step. In the Codex sandbox, give both calls one Go cache of the
  build's own when Go's cannot be written. A check that the sandbox stops must fail.
- Print the time of each stage only in a build with a script, so every other build prints what it did.
- Let a named tier satisfy a build rule only where the project's `## Project Rules` names it. No
  build rule of the agreements changes.
- State the direction for a project's checks in the build guides and the DOC agreement: a thin
  launcher, logic in Go tests under `gavel/check/`, independent tests in parallel. It answers check
  logic that grew into a long shell wrapper around a build. Set no size limit yet. A `.go` file under
  `gavel/check/` does not count as the project's Go code. (replaced in v0.66.0)

Risks:
- A failed `after` call leaves permanent installs in place because the script runs after installation.
- The `before` call and a `--markdown` build keep the caller's `PATH`, so a check there can find an
  older utility.
- A script written for v0.58.0 gets `before` where it got `full`, and misreads it until its project
  rewrites the script. The build gives no step for old scripts.

## v0.58.0

Decisions:
- Use one optional `gavel/check.sh` in each project so the build can run checks that local rules
  once left to the agent. Each child runs its own checks first. A child failure stops the parent. (replaced in v0.59.0)
- Pass `full` or `markdown` so the script can select the checks for that build. DOC uses `full`.
  Require a DOC build after each change only when the script has an entry, so other DOC projects
  keep their workflow. Keep local rules for checks that need judgment or a different time. (replaced in v0.59.0)
- Check the current user's execute access before any build step or child build to catch a broken
  setup early. Suggest `chmod +x` only for a regular file without an execute bit.
- Run the script once after the other steps succeed. Keep the build's temporary folders available
  to the script, then remove them on success or failure before printing any next step. (replaced in v0.59.0)
- Skip project checks in prep and release to avoid repeating validation on the prepared tree.
  A failed script stops the build and reports the command and cause.

Risks:
- The build trusts the checkout and follows links. An existing or ignored script can run with the
  caller's permissions, even in DOC, because the project supplies its own executable.
- A failed check leaves permanent installs in place because the script runs after installation.
  The build keeps its `PATH`, so a check can find an older utility there. (replaced in v0.59.0)

## v0.57.0

Decisions:
- `gavel` reads only the `gavel/` guide folder, and only releases from v0.16.0, the first with that
  folder. The index holds no earlier release. Govna compatibility stays ended, and the move from Govna
  stays manual.
- In a root with an entry named `govna`, `gavel update` and `gavel init` refuse with one line that names
  the hand steps. The check comes before every check of the root's files, even when the root also
  holds `gavel/`. The
  line names no route for a release before v0.16.0: that layout lived one day, and each agent in a Govna
  project reads the line during its move. The binary still holds no Govna fingerprints. (replaced in v0.94.0)
- `gavel drift` prints one `drift` line for such a root and checks nothing else there. (replaced in v0.94.0)
- Each release from v0.16.0 names itself in `AGENTS.md`. Update checks each shared file against that
  one release, and refuses an `AGENTS.md` that names none. (replaced in v0.95.0)
- With no manifest, only a `build.sh` of a release from v0.16.0 names the stack. The v0.12.0 rule keeps
  its words. (replaced in v0.95.0)
- The Director's Mac was checked for a project on the earlier layout, four folder levels deep, against
  the fingerprints of every release. The check found no project.

Risks:
- The check covered one Mac, four levels deep. A project elsewhere on a release before v0.16.0 must
  first update with `gavel` v0.56.0, the last release that moves the folder.

## v0.56.0

Decisions:
- `gavel update` is the one command for a project: it installs in a new repository, as `gavel init` does,
  and updates a `gavel` project. It keeps its name, since every project's `AGENTS.md` and every older
  build's notice name it.
- `gavel init` stays, and it alone starts a DOC project. A root with no manifest can be a code project
  that lacks one, so update never installs DOC by itself.
- `gavel drift` stays the check, with no check-only flag. Each build since v0.35.0 runs it for the drift
  notice, so a flag would be a second spelling of it.
- `gavel drift --all` is gone, and the binary reads no adopter list, since the notice in each build
  reports drift where the work happens. Each project with drift still gets its own change plan and
  release. Adoption status stays private, and the Director's list stays outside the repository.
- `gavel update` prints the request to trim an older `history.md`, and `README.md` no longer holds it, so
  an agent in any project can read it. Update still leaves a project's `history.md` as it is, since that
  file is the project's own. The request "finish what it prints" approves the trim; in any other run the
  project's own agreement decides. (replaced in v0.65.0)
- When update cannot read a root's `history.md` as a regular file, it prints no history step and exits 0,
  with no refusal. The file is the project's own, and update never writes it.
  (replaced in v0.72.0)
- The Govna move stays manual. When update refuses a project that may be on Govna, it adds a line that
  names the hand steps. The binary holds no Govna fingerprints, so it cannot say more.
  (replaced in v0.57.0)

Risks:
- `gavel update` installs in a wrong Git root that holds a manifest, no `AGENTS.md` and none of the files
  that init writes. It writes only paths that the work tree lacks, one that Git tracks as deleted
  included.

## v0.55.0

Decisions:
- `history.md` keeps only each release's decisions and accepted risks, each with its reason. `CHANGELOG.md`
  and git already hold what a release changed, and the file grew by about 20 lines a release.
- An after-release test goes only to the Director, before prep. Under Risks it was stale once done. This
  replaces the v0.4.0 decision to record such checks under Risks.
- A release that replaces a decision marks the old bullet, so a search no longer finds it settled. Here,
  only the three replacements that this release or a dropped bullet names got a mark; older ones that a
  kept bullet names stay unmarked.
- This file was trimmed to the new format, since tag v0.54.0 keeps the full text.
- `gavel update` leaves a project's `history.md` as it is, since that file is the project's own. Each
  project trims it with the request in `README.md`, when its Director says so.
  (replaced in v0.56.0)
- A parent's release no longer writes child version changes here, since the format has no place for a
  change.
- The plan search also reads `arch.md`, which holds the settled design.

Risks:
- No build check reads this file's format, so the format depends on the agent.
- Some kept bullets refer to a dropped block, such as "the bullets above" in v0.51.0. A reader must run
  the `git show` command in the intro to see that block.

## v0.54.0

Decisions:
- The rule covers every planned file, not only an AC file. Such a prep always failed after its writes, so
  the rule refuses no setup that worked. This replaces the v0.43.0 decision
  that kept the loss of an ignored AC file.
- The dry run stays as it is. It saves no tree and writes no Git object, so it still lists a file that
  prep then refuses.

Risks:
- A Git filter or line-ending setting can change a file's bytes as Git saves it. The saved tree then holds
  the path, and the restore command may bring back different bytes.

## v0.53.0

Decisions:
- The plan rule is two sentences, so it binds only a question of the plan, never the build that follows a
  change or the Markdown validation of the AC file. It says "a build", not "a full build", so a partial
  build needs approval too. It says "a whole test suite", so one focused test runs without approval.
- The DOC contract takes the release line without "children first", since it has no children.

Risks:
- An agent may read "otherwise ask" as an order to ask for `rel` after any message, such as `prep`. The
  cost is a needless question, never a release.
- No check enforces either rule, so each depends on the agent.

## v0.52.0

Decisions:
- The rule names open review findings. A reviewer that had loaded no project contract found that the
  shorter wording let an agent save a finding that is still open for the report, which a new session never
  sees.

Risks:
- No check measures a Status section, so the rule depends on the agent.

## v0.51.0

Decisions:
- Where the three shared stacks differed, ten choices follow the plan as written; the
  bullets above state each result.
- The tag check still takes any failed lookup as "no tag". Git gives one status for an absent tag and for
  one it cannot read, so a fix needs a new check.
- A signal during Go prep's read-only checks ends prep at once, as in the other stacks. Go waited for the
  running Git command before.
- Rust prep and release stop on any folder in the work tree that they cannot list, an empty one too.

Risks:
- Prep still deletes an AC file that Git ignores, or one under a `gavel/` that links to another folder,
  and its restore command cannot bring that file back.
- With the shell gone, a `gavel` that is killed outright leaves a hung `--version` running past 5 seconds.
- A tag that Git cannot read passes the tag check; the release then commits, `git tag` fails, and the
  recovery lines print.
- One full build failed once in `internal/build`, with its output cut before the test's name. Every later
  run passed, so one test may fail now and then.

## v0.50.0

Decisions:
- The move ports the rules in `arch.md`, not the accidental side effects of Bash. A drift reply with a
  `0x1e` byte no longer silences the notice.
- The notice keeps its own `go.mod` read for the skip in `gavel`'s own tree, and takes the first regular
  file named `gavel` on `PATH` that this user can run, with each `PATH` entry joined as written.
- The probes run with the build's environment, which adds `GIT_OPTIONAL_LOCKS=0`.

Risks:
- The probes still have no time limit, so a `gavel` on `PATH` that hangs also hangs every build command.
- No test covers a probe that cannot start, or the early stop of a read in a large file.

## v0.49.0

Decisions:
- Coverage rule for a deleted build test: test shared code once, plus one test per stack that shows it
  calls that code. Give each path that exists for only one stack, or only in release, its own test.
- The kept Rust and Swift builds in `internal/buildtest/` use fake `cargo` and `swift`, so they do not
  depend on the host. `TestRustOfflineSmoke` and `TestSwiftOfflineSmoke` in `internal/build` build with
  the real tools whenever they are on PATH. They skip when the tool is missing or under
  `CODEX_SANDBOX=seatbelt`. `GAVEL_RUST_SMOKE` or `GAVEL_SWIFT_SMOKE` set to `1` requires the test, and
  `0` skips it. A tool that is found but fails fails the test.

## v0.48.0

Decisions:
- The manifest alone names the stack; nothing reads it from `AGENTS.md`.
- A DOC project with a `go.mod`, whose build was already refused, now preps and releases as Go too.
- Swift keeps `swift package init --type empty`. Its first build fails until a target has tests, since
  every init type that adds tests also writes `.gitignore`, which `gavel init` refuses.
- The detection code lives under `internal/build`, so the pin check covers it.

## v0.47.0

Decisions:
- Only the trim that the cut forces; trimming the other end-to-end prep and release tests waits for a later
  change.
- The `_build_pin` stays v0.46.0, since this release changes no non-test code in `internal/build`.

## v0.46.0

Decisions:
- `gavel` adds no `golang.org/x/mod` dependency; Go itself parses `go.mod`.
- Go prep refuses a version target that is a symbolic link or sits under one, before its first write, as
  it does for `CHANGELOG.md`. Bash wrote through the link, and the restore
  command could not bring back the file it pointed at.
- This release runs prep and the release with the v0.45.0 script, because in `gavel` the launcher runs
  the working tree's code, and this release would otherwise be the new release code's first run. Just
  before prep, the dry runs of the new code and of the v0.45.0 script must print the same output.

## v0.45.0

Decisions:
- An unreadable `Cargo.toml` or `.cargo` config prints Go's file error in place of awk's, whose text
  differs by platform. The status stays as in Bash.
- Prep looks for a Rust package once, just before its snapshot, and writes a version only when it
  planned to. Bash looked again before the write, so a `Cargo.toml` made in
  between lost its version with no restore line; now the exact-path check refuses it and its bytes stay.
- DOC, Swift and Rust prep print the report while the signal trap is still set, as since v0.43.0: a
  signal during the report also prints the restore command. Bash cleared the trap first.

## v0.44.0

Decisions:
- A `Package.swift` or `.build/workspace-state.json` that the child override check cannot read prints
  Go's error, with the full path, where Bash printed awk's. This difference stays and is not tracked.

## v0.43.0

Decisions:
- Signals act as in the release: a running Git command finishes and no other starts. After the first
  write, a signal also prints the restore command. Before the temporary folder exists, a signal ends prep
  at once, as in Bash.
- Prep deletes an AC file with `unlink`, which refuses a folder as `rm` did. A failed write of the release
  command fails prep and prints the restore command, as a failed `printf` did.
- An untracked, ignored AC file that prep deletes is not in the before tree, so the restore command cannot
  bring it back. This keeps the Bash behavior and is not tracked.
- These differences from Bash stay and are not tracked: a failed deletion prints Go's error; an unreadable
  `plan.md` gets the v0.41.0 Go plan check's output; a locale that is neither UTF-8 nor C quotes paths in
  the "paths differ" error as C does; Go reads Git's output whole, so Bash's short-read checks are gone.

## v0.42.0

Decisions:
- A signal lets a running Git command finish and starts no other, as Bash runs a trap after its
  foreground command. A signal that lands between the last check and the next Git start waits for that
  command, as in Bash.
- Git runs with the caller's `GIT_OPTIONAL_LOCKS`, stdin is shared with Git, and a Git command that a
  signal ends reports 128 plus the signal, as in Bash.
- A failed removal of the temporary folder prints an error but keeps the release's status, as in Bash.
- The shared helpers' `git` lookup, terminal check, and cleanup and unreadable-changelog texts differ
  slightly from Bash; they stay and are not tracked.

## v0.41.0

Decisions:
- A DOC project needs Go and its modules for the first build on a new pin, help included, to install
  `gavel`, as Rust and Swift do.
- A DOC project that holds `go.mod`, `Cargo.toml` or `Package.swift` now fails its build, as a project
  of another stack with the wrong manifest does. The Bash DOC build ignored them.
- Arguments are read before the manifest check, so help works in such a folder.

## v0.40.0

Decisions:
- `Package.swift` names no URL, so Swift help line 3 is checked only for its form: a host name with a
  dot, no scheme, and an optional `/<path>`.
- The README is `<executable target path>/README.md`, checked only when that target builds one product,
  because products that share a target print different names on line 1.
- Install keeps Swift's own rules: a name-collision probe in the install folder, every product staged
  before the first rename, and a list of installed paths after a failure.
- The shared bin folder is not compared with the private folder, as in the Go and Rust builds.
- A signal sent to prep alone waits for its running build, as in Rust prep.

## v0.39.0

Decisions:
- A Rust project needs a Go toolchain for the first build on a new pin, to install `gavel`.
- After release, `./build.sh` on the tagged commit installs Rust utilities into Cargo's bin folder. The
  Go guide gets no such line, because Go's release already installs.
- The build reads `repository` with Cargo, so every form Cargo reads works, an inherited value included.
- The line-based `[[bin]]` reader stays, a ported Bash limit: it reads literal values and refuses others.

## v0.38.0

Decisions:
- The rule keeps the option to ask the Director to put a kind out of scope.
- A recurrence that the agent can show is fully covered, such as a rename where it removes the old name
  and compiles every affected target, needs no question.
- Only the next fix waits for the Director; other work goes on.
- There is no limit on review rounds; the existing cap stays as it is.

## v0.37.0

Decisions:
- The build decides after format, fix and tidy, and checks again just before install for the same
  commit. Git variables that point at another repository are ignored, and the Git work tree must be
  the build's own folder, so a module below its Git root installs privately.
- The private folder has mode 0700; the build stops when it is a link, belongs to another user, or is
  open to group or others.
- The Codex sandbox keeps its throwaway folder. `staticcheck` still installs into the bin folder.
- A repository gets this rule when its pin moves to v0.37.0. Rust and Swift wait until their builds
  move into `gavel`.

Risks:
- An edit made and undone between the two checks still counts as a release build.

## v0.36.1

Decisions:
- The writer judges only text: a lost execute bit does not move the line.
- It reads the root's files before it writes the index, and reads `AGENTS.md` again before it writes
  it. A file changed in between stops the command, which says to rerun it.
- A root line left at a failed release's version stays: the root matches that indexed release.

Risks:
- The writer does not read the root's child registry, so it would miss a change to
  `gavel/children.md`. Fix this before the root gets its first child.
- No test fails if the command in `README.md` goes back to the old writer.

## v0.36.0

Decisions:
- The label is for display only. Help, `gavel build`, and every version that init, update and drift
  compare or write keep the plain version.
- The build's drift notice accepts only a plain version reply, so it stays silent for a dirty build.
  This closes the v0.35.0 risk of a notice that no release would raise.
- Only `gavel`'s own build accepts the label in its version check, and only for the `gavel` utility.
  Other utilities and the release check in `build.sh` stay exact. The Go launcher's pin moves to v0.36.0.

Risks:
- No test fails if the build passes the wrong flag to its version matcher. A build in a changed
  `gavel` checkout covers it by hand.

## v0.35.0

Decisions:
- The check reads only local files and runs only `gavel version` and `gavel drift`. It never changes the
  build's output, apart from the notice, or its exit status. A malformed reply keeps it silent.
- `gavel`'s own source tree skips the check. The module line in `go.mod` marks it, not the folder name.

Risks:
- The probes have no time limit, so a `gavel` on `PATH` that hangs also hangs every build command.
- A `gavel` built from a changed checkout reports the release version, so it can raise a notice that
  no release would. A planned change would mark such builds in `gavel version`.

## v0.34.0

Decisions:
- The v0.14.0 decision lets each project keep its own build behavior. Go projects now do this by pinning
  the release that supplies their build. The pin moves when the build behavior changes.
- Go's test events identify which runs paused or skipped. The build reads serial marks from the
  declarations Go selected, including source overlays, before the tests run.

Risks:
- The check covers executed tests. Its text check for `os.Setenv` can miss calls through helpers or
  other import names and can match text inside a string.
- A signal during a worktree launcher handoff can leave its temporary executable behind. Windows can
  also keep that executable open during cleanup.
- Bash prep and release can still include a trailing `go.mod` comment in the toolchain name.

## v0.33.1

Decisions:
- The version-probe deadline test runs alone, before the parallel tests, so its timing checks hold. Its
  cases run in parallel with one another.
- An inner case runs in parallel only when it builds its own fixture.
- The release approval test gets no copied fixtures: its longest case takes 1.2 seconds.
- Under 1 minute is out of reach for now. The build is CPU-bound, and most of that time goes to starting
  Bash and Git.

## v0.33.0

Decisions:
- DOC projects keep their rule, because they have no `arch.md`.
- No starter change and no README size check. Existing READMEs, gavel's own included, stay as they are;
  moving their content is separate work.

## v0.32.1

Decisions:
- The last commit's version joins the base so roll-forward still works: after a failed release it holds
  the failed version, while the newest entry is the release before it.

## v0.32.0

Decisions:
- Recover by rolling forward: leave the failed commit, index a higher patch version, prep it, then run
  the full build and the release. The failed version never gets a tag. No step is added before prep.
- The full build runs after prep only in this recovery, because before prep it fails on the failed
  version. The `AGENTS.md` build rule stays as it is.
- The recovery was proven once by hand in a scratch clone. No test nests full builds.

Risks:
- The index writer accepts any version above the newest entry. A committed entry far above the next
  version, such as `v2.0.0` in a module without `/v2`, blocks roll-forward, because prep refuses the
  patch. A `plan.md` idea tracks the fix.

## v0.30.0

Decisions:
- Keep the DOC instruction to run the command printed by successful prep. It names the prepared tree.
- Remove the numbering guidance from the DOC plan starter because the build checks idea numbers.
  New projects receive the shorter starter. Updates preserve existing plans.

## v0.28.0

Risks:
- As with Go and Rust, the build waits for each utility's version handler to exit.
  Swift runs the handler from its scratch directory with standard input from `/dev/null`.

## v0.26.0

Risks:
- Other Git warnings can stop a complete listing. A single listing cannot detect
  a silent omission with no other evidence or guarantee a stable tree during edits.
  The scan still skips unresolved links, including links to inaccessible targets.

## v0.24.0

Risks:
- Git's reftable listing can omit a symbolic tag whose target is missing. Prep also
  checks connectivity in these repositories. This can add time and expose other
  broken references that prevent verification.

## v0.23.0

Decisions:
- In v0.1.1, review limits moved to `parle guide` without new enforcement. This required
  `parle` v0.25.0 or later.
- In v0.1.1, an unnecessary upgrade test for temporary data led us to require migration
  plans only for data that outlives a run.

## v0.22.0

Risks:
- Swift now treats `fit` as a product name. An old command can build and install products
  if all its arguments name executable products in the package.

## v0.21.0

Risks:
- Git can warn about an unreadable directory, omit untracked Markdown files and exit successfully.
  The scan accepts that exit status. Rejecting all diagnostic output would also reject Git tracing.
- The DOC tag preview omits `--cleanup=verbatim`. The actual tag command uses it.

## v0.20.0

Decisions:
- DOC uses its own agreement, editing guide, script and starters, plus the shared AC template.
  It has no children. Its release tags hold the release message.
- Keep each script self-contained. A single source for the shared sections remains open.

Risks:
- A failed Git file listing can let the Markdown scan pass without checking the files.
- Git can strip trailing spaces from the release message. Verification then stops after the commit.

## v0.19.0

Decisions:
- Govna is frozen, as of its v0.104.2. Each repository that uses Govna will move to `gavel`. This
  replaces the v0.18.0 wording.
- The Swift master takes its shared parts from the Rust master as they are, and holds a third copy.
  One source for the shared parts is a later idea.
- The Swift script does not probe a utility's `--version` output. The Swift guide says so.
- The Swift master has no guard for a plan file that Git ignores.
- Swift prep keeps Govna's order: build, write, build and install. It writes no version into a
  Swift file; the Git tag holds it. (replaced in v0.44.0)
- A Swift dry run calls no `swift`. A build's closing hint names prep, and only a finished prep
  prints the release command.
- Swift prep stops when `swift package dump-package` fails. Govna read that as a package without
  dependencies.

Risks:
- The Swift override scan reads `Package.swift` as text. It misses a `.package(path:)` whose path
  is held in a variable or follows a comment, so prep and release can accept that child override.
  A comment that holds `.package(path:)` after other text can block them.
- The masters hold three copies of the shared script parts, and no test compares them.
- The Swift tests ran on macOS with Swift 6.4.2. Linux and Xcode projects are not covered.

## v0.18.1

Decisions:
- The version stays in the ownership line. Dropping it would weaken the downgrade check.
- The root follows the adopter policy of v0.15.0: an older identity is clean until shared text changes.

Risks:
- No check stops a release whose index lacks the shipping entry. Prep is a canon file, so a Project
  Rule carries that step. Without the entry, the released binary refuses `init` and `update`.

## v0.18.0

Decisions:
- Each repository that uses Govna will move to `gavel`, and then Govna is frozen.
  This replaces the v0.17.0 deferral.
- `gavel` is the lighter, faster form of Govna. Govna stays usable, and it is the reference for
  judging whether `gavel` should grow.

## v0.17.0

Decisions:
- The agent no longer names the release step. In v0.9.0 it ended with "Ready for rel." and chose the
  step for the Director.
- A Plain session judged the three wordings.

Risks:
- No rule says which line ends a reply when one change waits for release and the next plan waits for
  approval. A rule would need its own Plain session.

## v0.16.0

Decisions:
- This release ends Govna compatibility. Moving from Govna, a `README.md` section up to v0.71.0,
  remains a manual process. The binary recognizes earlier gavel releases only. (replaced in v0.57.0)
- Keep the former child notice under gavel. It points to [standalone adoption](README.md#former-children).

## v0.15.0

Decisions:
- Keep `gavel drift --all` read-only. Each project with drift gets its own change plan and release.
  (replaced in v0.56.0)

## v0.14.0

Decisions:
- This reopens the v0.10.0 decision. Updates now write into adopters, meeting the trigger
  for a binary. The binary carries its release's canon and restores `--version`.
- Govna's v0.88.0 reason still holds. Each repository runs its own Bash copy of `build.sh` so
  projects on different canon versions can use different build logic.
- An unmarked repository can hold files from several releases after file-by-file updates.
  Check each shared file against its own gavel release history. (replaced in v0.57.0)

## v0.12.0

Decisions:
- A single root manifest selects the language. With both manifests or neither, the build
  script must match exactly one released master. Otherwise the check is incomplete.
- Rust prep builds and installs utilities after updating the files. Release verifies the
  prepared tree and publishes it without a second build or install. (replaced in v0.45.0)

## v0.11.0

Decisions:
- The name stays `gavel`. This replaces the v0.4.0 decision to use `govna` if
  the shorter framework replaces Govna.
- Adoption status stays private. Keep the adopter list outside the repository.

## v0.10.0

Decisions:
- The tool is a read-only script, without the planned `render` and `--version` commands.
- Keep the shared `build.sh` logic in Bash and copy it into each repository. Govna's v0.88.0
  reason still holds. One installed version would run the same logic for projects using
  different versions of the canon.
- Build a binary only when a tool such as `copy` must write to adopters or the script grows
  past about 300 lines.
- A hand copy can erase local practices without causing drift.
  The adopter's diff shows the loss.

## v0.8.0

Decisions:
- All twenty open gaps between `gavel` and Govna stay, with no rule added to the canon.
  A safeguard must catch a real failure that would escape detection and cost more than the rule.
- Existing rules cover reporting contradictions (07), recording decisions (21) and
  keeping build results current (26). The upkeep guide and a Plain session cover 08.
- Review covers 02, 09, 25, 29 and 41. The Director approves delegation (11) and
  can request another review after a self-review (13).
- Visible stops cover 05, 15 and 23. The harness reports denied edits (10).
  More labels would not have caught the counting error in 17.
- The scan and diff cover 35. The agent names the batch and prep checks its message (54).
  Ordinary code practice covers 44. Personal settings handle 60.

## v0.6.0

Decisions:
- Plan review stays automatic. All three
  qualifying reviews were worth their combined 6 minutes and 12 seconds.
- Three clean releases completed the proof. Each followed both reviews and both stops
  without needing a framework fix.
- In the trial repo at v0.26.0, the review restored meaning lost in the help rewrite. All twelve
  changes survived to release.
- In `gavel` v0.4.0, the review caught a conflict with the history format. Settled
  decisions went in release entries, and proof records stayed in the plan
  until this decision.
- In `gavel` v0.5.0, the review caught a mismatch between the Go guide and the script's
  version checks. All five plan changes survived to release.

## v0.5.0

Decisions:
- Go prep matches whole plan references and leaves `plan.md` untouched.
- Prep checks the plans named in the release message. The agent checks that the batch is complete.
- Prep sets the primary or sole utility's version.
- The author raises a secondary utility's version when its behavior changes.
- Fix inherited script faults in `gavel` only.

## v0.4.0

Decisions:
- The records split during the proof, superseding the
  proposal to wait.
- Keep proof records in [the plan](backlog.md) until the release that decides automatic plan review
  records the outcome here.
- After nine trial releases, the next step was to
  shorten the whole framework before deciding whether to replace Govna.
- Keep the name `govna` if the shorter framework replaces it.
- Keep trial rules out of Govna's full contract for now.
- Use the findings to address weak spots without ranking the writers.
- Keep personal preferences in each agent's settings.
- Group rules by task.
- Give reviewers the original request so they can check the work against it.
- Test each recommendation so approval covers a known behavior.
- Prefer a tool or check over a rule when it can prevent the same mistake.
- Review 64 jobs in 23 groups across six batches of supported projects.
- Keep Rust in scope on the evidence of generated files, as agreed on 2026-12-11.
- Leave utility version rules out of Swift.
- Give documentation-only repositories their own agreement.
- Exclude retired Terraform support from the review.
- Use the eight stops on 2026-12-12 to assign each job to the contract, a guide or a tool.
- Accept approval only from the Director in the session or from a rule in the agreement.
- Require the Director's permission for a sub-agent.
- Require the Director's `Implement` command before carrying out a written plan.
- Keep tests and migration details in the plan template.
- Record checks due after release under Risks before preparation removes the plan. (replaced in v0.55.0)
- Keep tests and documentation with the change.
- Limit the exception after a passing full build to edits to the active plan alone.
- Install starter files once.
- Preserve local sections when [copying shared rules](AGENTS.md#project-rules).
- Give each child the same build script as its parent.
- Remove shipped ideas by hand because automatic removal by reference could delete unrelated text.
- Check every changed path against the batch because preparation can include unrelated files.
- Stop on failed preparation or release and report recovery options.
- Maintain one tested Go build script for parents and children.
- Fix inherited build defects in `gavel`.
- Restrict releases to the release branch.
- Release only the exact tree that preparation produced.
- Cut duplicate work in the Go script. On 2026-12-12 it had 3,594 lines initially, 3,024 after cuts, 3,093 after
  fixes and 2,893 after the final pass.
- Copy files by hand during the proof.
- Omit Govna's sync files from `gavel` and remove the copies from an adopter.
- Release children before their parent.
- Keep the former child notice until the compatibility decision.
- Retain link and cross-reference checks in the documentation editing guide.
- Require three clean releases of planned changes with no framework fault
  needing a fix.
- Count a release only when both reviews and both stops follow the agreement and `parle guide`.
- Test gaps in coverage separately before comparing the frameworks.

## v0.3.0

Decisions:
- The architecture guide does not count toward the clean releases because the plan report arrived
  only on request.

## v0.2.0

Decisions:
- The rest of the proof runs in `gavel`, since the trial repo has no open work.
