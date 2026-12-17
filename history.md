# gavel History

> One section per release, newest first: what the release added, changed, removed, or deferred in the product, its design, and its code, and why. Governance, toolchain, and release mechanics stay in `CHANGELOG.md` and git. Settled design is in `arch.md`. Search it to learn why a release changed the product.

## v0.54.0

Changed:
- Prep refuses a planned file that its saved tree does not hold at its path, in every stack. Such a file is
  an AC file that Git ignores and no commit holds, one under a `gavel/` that links to another folder, or
  any other planned file, such as an ignored `CHANGELOG.md`. Prep names the file, exits 1 and prints no
  restore command. It stops before its first write to the work tree and before the Swift checks. Before,
  prep deleted the AC file, then failed, and its restore command could not bring the file back.
- Prep reads each planned path from the project's folder, so below the Git root a root file of the same
  name does not stand in.
- `_build_pin` is v0.54.0, since `internal/build` changed.

Removed:
- The `plan.md` idea to refuse an AC file that the restore command cannot bring back: this release ships it.

Deferred:
- A refusal of prep, before any write, when the project folder is below the Git root. Today that prep
  writes, then fails, and its restore command names each path as if the project were the root.

Decisions:
- The rule covers every planned file, not only an AC file. Such a prep always failed after its writes, so
  the rule refuses no setup that worked (the Director, 2026-12-16). This replaces the v0.43.0 decision
  that kept the loss of an ignored AC file.
- The dry run stays as it is. It saves no tree and writes no Git object, so it still lists a file that
  prep then refuses (the Director, 2026-12-16).

Risks:
- A Git filter or line-ending setting can change a file's bytes as Git saves it. The saved tree then holds
  the path, and the restore command may bring back different bytes. The Director accepted this risk
  (2026-12-16).
- After release, check that tag v0.54.0 is on the remote and that `gavel version` prints v0.54.0.

## v0.53.0

Changed:
- Canon: while an agent plans, it answers each question from the code. It runs something only when the code
  cannot settle a decision in the AC, and it gets the Director's approval first for a build, a whole test
  suite, a release step, or a copy of the repository. Before, one plan took 32 minutes, about 24 of them
  for four full builds in a scratch clone that confirmed what the code already showed.
- Canon: `rel` or `release` approves a release only when it is the entire message; otherwise the agent asks
  for the command alone. Before, an agent took a question that quoted `rel` as approval and released.

Decisions:
- The plan rule is two sentences, so it binds only a question of the plan, never the build that follows a
  change or the Markdown validation of the AC file. It says "a build", not "a full build", so a partial
  build needs approval too. It says "a whole test suite", so one focused test runs without approval (the
  Director, 2026-12-16).
- The DOC contract takes the release line without "children first", since it has no children (the
  Director, 2026-12-16).

Risks:
- An agent may read "otherwise ask" as an order to ask for `rel` after any message, such as `prep`. The
  cost is a needless question, never a release. The Director accepted this risk (2026-12-16).
- No check enforces either rule, so each depends on the agent.
- After release, check that tag v0.53.0 is on the remote and that `gavel version` prints v0.53.0.

## v0.52.0

Changed:
- Canon: an AC's Status holds only what a new session needs to continue: the approval and its decisions,
  the work left, and the open items, open review findings included. The rest of each review stays in the
  report. Before, the rule asked for "the finished work", and agents listed each review round in Status.
- Canon: the AC template says to list the work left for partial completion, not what is done.

Decisions:
- The rule names open review findings. A reviewer that had loaded no project contract found that the
  shorter wording let an agent save a finding that is still open for the report, which a new session never
  sees (the Director, 2026-12-16).

Risks:
- No check measures a Status section, so the rule depends on the agent.
- After release, check that tag v0.52.0 is on the remote and that `gavel version` prints v0.52.0.

## v0.51.0

Changed:
- Prep and release each run as one path in code for every stack. Go joins that path as steps, as Rust's
  writes do, and takes the form the other stacks share: the order of the checks, one dry-run layout, red
  failures, the `gavel-prep.*` and `gavel-release.*` temporary folders, and the restore command on a signal.
- A failed write to standard output or to a planned file stops prep with exit 1. Once a file is written,
  the restore command follows.
- Prep runs Git with `GIT_OPTIONAL_LOCKS=0` in every stack, and refuses a detached `HEAD` in every stack.
- The work tree check needs Git to succeed and print `true`, with one text for every stack.
- Go's dry run no longer prints a "prep command:" line, and it shows paths from the root. Go's refusal of
  a bad version no longer quotes the value.
- A first argument of `v`, three dot-separated numbers and optional letters is the release in every stack.
  The release checks the tag before it asks for `--tree`, and again after approval. With an upstream, every
  stack pushes `git push origin HEAD`. The prep command that a refusal suggests quotes its message for the
  shell.
- The child override check fails on a file its scan cannot read, or a folder that hides one from it. It
  skips only a file that is absent or not a regular file.
- The `--version` probe starts the utility itself, in its own process group, with no shell. `gavel` now
  starts no shell.
- The strict and the dated version pattern are each declared once.
- Canon: the AC template says to state each rule once and not to list the cases it covers. The contract
  says a reviewer's finding enters the AC only when it changes the scope, a decision, what a test proves,
  or a risk the Director must accept. The rule on the wording of a plan's test is gone.
- Project Rules here: judge each new or changed canon rule in a fresh `parle ask` exchange, and use the
  answer only if the reviewer confirms it loaded no project contract (a direct change by the Director).
- `_build_pin` is v0.51.0, since `internal/build` changed.

Removed:
- The `plan.md` idea to cut the Bash build scripts: this was its last step. Adopters convert their tests
  in their own `gavel update` work.

Deferred:
- A refusal, before any write, of an AC file that prep's restore command cannot bring back.
- Whether the Swift build should require parallel tests, as the Go build does.

Decisions:
- Where the three shared stacks differed, the Director approved ten choices as written in the plan; the
  bullets above state each result (2026-12-16).
- The tag check still takes any failed lookup as "no tag". Git gives one status for an absent tag and for
  one it cannot read, so a fix needs a new check (the Director, 2026-12-16).
- A signal during Go prep's read-only checks ends prep at once, as in the other stacks. Go waited for the
  running Git command before (the Director, 2026-12-16).
- Rust prep and release stop on any folder in the work tree that they cannot list, an empty one too (the
  Director, 2026-12-16).

Risks:
- Prep still deletes an AC file that Git ignores, or one under a `gavel/` that links to another folder,
  and its restore command cannot bring that file back.
- With the shell gone, a `gavel` that is killed outright leaves a hung `--version` running past 5 seconds.
- A tag that Git cannot read passes the tag check; the release then commits, `git tag` fails, and the
  recovery lines print.
- One full build failed once in `internal/build`, with its output cut before the test's name. Every later
  run passed, so one test may fail now and then.
- After release, check that tag v0.51.0 is on the remote and that `gavel version` prints v0.51.0.
- After release, at the next adopter round: in one Go project, after `gavel update`, a dry run of prep
  prints the shared layout and exits 0.

## v0.50.0

Changed:
- `gavel build` now runs the drift notice; `build.sh` no longer holds it. The launcher holds only the pin
  and the code that starts `gavel`. The checks, the two probes and the message are the same.
- The notice runs once the pin matches, before `gavel build` finds the stack. The launcher starts `gavel`
  first, so launcher output, such as a first install, comes before the notice, and a launcher that fails
  prints no notice.
- `_build_pin` is v0.50.0, so every project shows drift in `build.sh` until its next `gavel update`. Until
  then its old launcher keeps its own notice and runs an older `gavel`, so no build prints the notice twice.

Decisions:
- The move ports the rules in `arch.md`, not the accidental side effects of Bash. A drift reply with a
  `0x1e` byte no longer silences the notice (the Director, 2026-12-16).
- The notice keeps its own `go.mod` read for the skip in `gavel`'s own tree, and takes the first regular
  file named `gavel` on `PATH` that this user can run, with each `PATH` entry joined as written.
- The probes run with the build's environment, which adds `GIT_OPTIONAL_LOCKS=0`.

Risks:
- The probes still have no time limit, so a `gavel` on `PATH` that hangs also hangs every build command.
- No test covers a probe that cannot start, or the early stop of a read in a large file.
- After release, check that tag v0.50.0 is on the remote and that `gavel version` prints v0.50.0.
- After release, at the next adopter round: in one project on an older `gavel`, `./build.sh` prints the
  notice once; after `gavel update`, `./build.sh` passes and prints none.

## v0.49.0

Changed:
- The Go build's `go fmt` step lists each file it reformatted, then continues, as `go fix` does. Before,
  a reformatted file failed the build. It prints `go fmt` messages apart from that list, and when
  `go fmt` fails it lists the files it rewrote before it reports the failure.
- `_build_pin` is v0.49.0, since `internal/build` changed.

Removed:
- The root `buildtest/` folder. Its kept tests are in `internal/buildtest/`: the launcher tests, the
  harness guards and one end-to-end build per stack. `TestScope` there fails unless the folder holds
  exactly that list. Tests that run no `build.sh` moved to `internal/gavel/`. Every other test was
  deleted, after a unit test in `internal/build` covered each result it checked.

Decisions:
- Coverage rule for a deleted build test: test shared code once, plus one test per stack that shows it
  calls that code. Give each path that exists for only one stack, or only in release, its own test
  (the Director, 2026-12-16).
- The kept Rust and Swift builds in `internal/buildtest/` use fake `cargo` and `swift`, so they do not
  depend on the host. `TestRustOfflineSmoke` and `TestSwiftOfflineSmoke` in `internal/build` build with
  the real tools whenever they are on PATH. They skip when the tool is missing or under
  `CODEX_SANDBOX=seatbelt`. `GAVEL_RUST_SMOKE` or `GAVEL_SWIFT_SMOKE` set to `1` requires the test, and
  `0` skips it. A tool that is found but fails fails the test (the Director, 2026-12-16).

Risks:
- After release, check that tag v0.49.0 is on the remote and that `gavel version` prints v0.49.0.
- After release, at the next adopter round: in one Go project, `./build.sh` passes and installs gavel
  v0.49.0 once, and a file that `go fmt` reformats is listed and does not fail the build.

## v0.48.0

Changed:
- One `build.sh` master, `canon/build.sh`, serves every stack, so every project holds the same file. It holds
  only the pin and runs `gavel build <pin>`. The four per-stack masters are gone. The release index keeps
  its four script keys, so drift and update still read older releases.
- `gavel build` finds the stack from the root manifest: `go.mod` for Go, `Cargo.toml` for Rust,
  `Package.swift` for Swift, and none for DOC. It refuses more than one. Drift and update use the same
  function, so all three agree, and drift and update now refuse two manifests too. A manifest is a regular
  file, links followed; a dangling link or a folder is none.
- `gavel init go`, `rust` or `swift` refuses until the manifest exists, and prints the command that creates
  it: `go mod init <module-path>`, `cargo init --lib --vcs none` or `swift package init --type empty`.
  `gavel init doc` refuses a manifest. `gavel update` refuses a code project from before this release that
  has no manifest.
- The Go, Rust and Swift code for a missing manifest is gone, since nothing reaches it now.
- `_build_pin` is v0.48.0, so every project shows drift in `build.sh` until its next `gavel update`.

Decisions:
- The manifest alone names the stack; nothing reads it from `AGENTS.md` (the Director, 2026-12-16).
- A DOC project with a `go.mod`, whose build was already refused, now preps and releases as Go too.
- Swift keeps `swift package init --type empty`. Its first build fails until a target has tests, since
  every init type that adds tests also writes `.gitignore`, which `gavel init` refuses.
- The detection code lives under `internal/build`, so the pin check covers it.

Risks:
- After release, check that tag v0.48.0 is on the remote and that `gavel version` prints v0.48.0.
- After release, at the next adopter round: in one Go project and one DOC project, `gavel update` writes
  `canon/build.sh` unchanged, and `./build.sh` passes. The first build installs gavel v0.48.0 once.

## v0.47.0

Changed:
- The Go master `build.sh` is now the shared launcher: the DOC master with a Go header and
  `_build_stack=go`. Its unused Bash prep, release and check code is gone, so the file drops from 2,963
  lines to 264. A Go project gets the short script at its next `gavel update`, with no change in behavior.
- No master holds Bash checks, prep or release code now. All four masters differ only in their header lines
  and their `_build_stack` line, and all pin the same `gavel`.
- The `buildtest/` cases that ran the removed Bash are gone. Go unit tests in `internal/build` cover each
  failure they checked, with new tests for the help rules, the install, the version write, the Go release
  signal and the message byte limit. The Markdown check test compares with the v0.46.0 Bash output, kept in
  the test file. Five scan tests now run the same Go scan through the DOC launcher.
- `README.md` now says to run `go test -race` on one package when a test of it starts failing at random, in
  place of a race run over every module, which took more than an hour on a large project.

Decisions:
- Only the trim that the cut forces; trimming the other end-to-end prep and release tests waits for a later
  change (the Director, 2026-12-16).
- The `_build_pin` stays v0.46.0, since this release changes no non-test code in `internal/build`.

Risks:
- After release, check that tag v0.47.0 is on the remote and that `gavel version` prints v0.47.0.
- After release: this release is the first real run of the Go prep and release in `gavel`.
  Check that prep, then the printed release command, pushed the tag and the branch.

## v0.46.0

Changed:
- A Go project's `./build.sh prep` and its release command run in `gavel build go` through the
  launcher. The Go master's `main` now sends every command to `gavel build` and pins nothing itself;
  its Bash prep and release stay in the file, unused, until a later release cuts them.
- The Go prep and release keep the Bash checks and their order, messages, streams and exit codes: the
  `programVersion` and README usage bumps, detached prep, the child override check with its
  `go mod edit -dropreplace` advice, the compile, check and install of every utility after the commit
  and before the tag, the lightweight tag, and `git push origin` when the branch has an upstream.
- `gavel` reads the `go` and `toolchain` lines of `go.mod` with `GOTOOLCHAIN=local go mod edit -json`,
  for the build and the release, so a trailing comment no longer enters the pin. This closes the
  v0.34.0 risk about that comment. A `go.mod` that Go cannot parse stops with Go's error.
- The Go prep and release tests are Go unit tests in `internal/build`. The `buildtest/` fakes of `go`
  hand `go mod edit` to the real Go.

Decisions:
- `gavel` adds no `golang.org/x/mod` dependency; Go itself parses `go.mod` (the Director, 2026-12-16).
- Go prep refuses a version target that is a symbolic link or sits under one, before its first write, as
  it does for `CHANGELOG.md` (the Director, 2026-12-16). Bash wrote through the link, and the restore
  command could not bring back the file it pointed at.
- This release runs prep and the release with the v0.45.0 script, because in `gavel` the launcher runs
  the working tree's code, and this release would otherwise be the new release code's first run (the
  Director, 2026-12-16). Just before prep, the dry runs of the new code and of the v0.45.0 script must
  print the same output.

Risks:
- After release, check that tag v0.46.0 is on the remote and that `gavel version` prints v0.46.0.
- After release, at the next `gavel` release: the new Go prep and release run for real for the first
  time. Check that prep, then the printed release command, push the tag and the branch.

## v0.45.0

Changed:
- A Rust project's `./build.sh prep` and its release command run in `gavel build rust` through the
  launcher, before the build flags and the manifest check. The Rust master is now the DOC launcher with
  its own header and stack line.
- The Go prep and release keep the Bash checks and their order, messages, streams and exit codes: the
  `Cargo.toml` checks and version write, the `Cargo.lock` refresh with `cargo check`, the lockfile
  restore line, the child override check with its `cargo update -p` advice, the lightweight tag, and a
  branch push of `git push origin` when the branch has an upstream.
- The new Rust prep and release tests are Go unit tests in `internal/build`; `buildtest/` keeps its
  end-to-end Rust prep and release checks for now.

Decisions:
- An unreadable `Cargo.toml` or `.cargo` config prints Go's file error in place of awk's, whose text
  differs by platform. The status stays as in Bash.
- Prep looks for a Rust package once, just before its snapshot, and writes a version only when it
  planned to (the Director, 2026-12-16). Bash looked again before the write, so a `Cargo.toml` made in
  between lost its version with no restore line; now the exact-path check refuses it and its bytes stay.
- DOC, Swift and Rust prep print the report while the signal trap is still set, as since v0.43.0 (the
  Director, 2026-12-16): a signal during the report also prints the restore command. Bash cleared the
  trap first.

Removed:
- Rust prep runs no build: its fallback build before the edits and its build after them are gone (the
  Director, 2026-12-16). This replaces the v0.10.0 decision "Rust prep builds and installs utilities
  after updating the files". The contract already requires a full build before prep, and since v0.39.0
  the build after the edits installed only into the private folder.
- The validation token is gone: prep refuses `-t` and `--validation-token`, ignores
  `GAVEL_PREP_VALIDATION_TOKEN`, and the build prints no token. The build's `Next:` line keeps the
  computed tag.
- The Rust build drops `GAVEL_PREP_CARGO_TARGET_DIR`, which only prep's builds set. A build always
  uses a fresh Cargo target and honors the Codex sandbox marker.

Risks:
- After release, at the next release in a Rust project: prep, then the printed release command, push
  the tag and the branch to its remote.

## v0.44.0

Changed:
- A Swift project's `./build.sh prep` and its release command run in `gavel build swift` through the
  launcher, before the build flags and the manifest check. The Swift master keeps only the launcher, the
  drift notice and `main`, which sends every command to `gavel build`.
- The Go prep and release keep the Bash checks and their order, messages, streams and exit codes, the
  Swift checks before the writes, the child override check, and the lightweight tag.
- The Swift prep and release tests are Go unit tests in `internal/build`.
- DOC and Swift prep fail, with the restore command, when the last `prep: deleted` line cannot be
  written, as the Bash prep did, whose deletion step took that write's status.

Removed:
- Swift prep runs no build, and `--no-build`/`-B` is gone, as in Go and DOC prep (the Director,
  2026-12-16). This replaces the v0.19.0 decision "Swift prep keeps Govna's order: build, write, build
  and install". Its second build installed release products, which v0.40.0 made private, and the
  contract already requires a full build before prep.
- The Swift build drops `GAVEL_SWIFT_PREP` and `GAVEL_SWIFT_INSTALL`, which only prep's builds set. A
  build no longer drops the sandbox marker, forces resolved versions, hides `Next:` or skips install
  for them.

Decisions:
- A `Package.swift` or `.build/workspace-state.json` that the child override check cannot read prints
  Go's error, with the full path, where Bash printed awk's. This difference stays and is not tracked.

Risks:
- After release, in a Swift project on v0.44.0: prep, then the printed release command, push the tag and
  the branch to its remote.

## v0.43.0

Changed:
- A DOC project's `./build.sh prep [--dry-run] VERSION "message"` runs in `gavel build doc` through the
  launcher, before the help and manifest checks, so it reads no `go.mod`. The DOC master keeps only the
  launcher, the drift notice and `main`, which sends every command to `gavel build`.
- The Go prep keeps the Bash prep's checks and their order, messages, streams, exit codes, row insert, AC
  deletion, exact-path check, restore command and Package report.
- The DOC prep tests are Go unit tests in `internal/build`; `buildtest/` keeps the DOC cases that need no
  Bash function and no faked tool.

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

Risks:
- After release, in a DOC project on v0.43.0: prep, then the printed release command, push the tag and
  the branch to its remote.

## v0.42.0

Changed:
- A DOC project's release command, `./build.sh VERSION "message" --tree=TREE [--yes]`, runs in
  `gavel build doc` through the launcher. A first argument shaped like a version goes to the release
  before the help and manifest checks. DOC prep stays in Bash, and the command it prints still runs.
- The Go release keeps the Bash release's checks, preview, prompt, messages, exit codes and recovery
  lines. The DOC master drops its DOC-only release code; it keeps the shared fragments for prep.
- The DOC release tests are Go unit tests in `internal/build`; `buildtest/` keeps the end-to-end release.

Decisions:
- A signal lets a running Git command finish and starts no other, as Bash runs a trap after its
  foreground command. A signal that lands between the last check and the next Git start waits for that
  command, as in Bash.
- Git runs with the caller's `GIT_OPTIONAL_LOCKS`, stdin is shared with Git, and a Git command that a
  signal ends reports 128 plus the signal, as in Bash.
- A failed removal of the temporary folder prints an error but keeps the release's status, as in Bash.
- The shared helpers' `git` lookup, terminal check, and cleanup and unreadable-changelog texts differ
  slightly from Bash; they stay and are not tracked.

Risks:
- After release, in a DOC project on v0.42.0: prep, then the printed release command, push the tag and
  the branch to its remote.

## v0.41.0

Changed:
- A DOC project's `./build.sh` runs `gavel build doc <pin>` through the Go launcher, pin and cache.
  Prep and release stay in Bash, with their own copy of the two Markdown checks.
- The DOC build keeps the Bash build: the bare identifier check and the `plan.md` check, no children,
  no `Next:` line, and no flags. One help flag alone prints the DOC usage; any other argument exits 2.
- The pin check reads the Go, Rust, Swift and DOC masters and fails when their pins differ.
- The DOC build tests are Go unit tests in `internal/build`; `buildtest/` keeps one end-to-end build and
  the prep and release cases.

Decisions:
- A DOC project needs Go and its modules for the first build on a new pin, help included, to install
  `gavel`, as Rust and Swift do.
- A DOC project that holds `go.mod`, `Cargo.toml` or `Package.swift` now fails its build, as a project
  of another stack with the wrong manifest does. The Bash DOC build ignored them.
- Arguments are read before the manifest check, so help works in such a folder.

Risks:
- After release, in a DOC project on v0.41.0 with no cached v0.41.0 `gavel`: the first build installs
  it and passes, and a second build reuses it.

## v0.40.0

Changed:
- A Swift project's `./build.sh` runs `gavel build swift <pin>` through the Go launcher, pin and cache.
  Prep and release stay in Bash; prep's two builds run `./build.sh`. The build keeps the Swift steps; a
  failed step exits 1, and probe and usage messages read as in the Go build.
- The build reads `swift package describe --type json` itself, with the parser script's checks, so that
  script is gone.
- The Swift build gets the Go help check. Its version and help probes run in their probe folder.
- A Swift build installs into `SWIFT_BIN_HOME` or `~/.local/bin` only from a clean commit with a
  `vX.Y.Z` tag at `HEAD`. Any other build outside the Codex sandbox installs into the repository's
  private folder. Prep no longer lists installed products on a signal; each build lists its own.
- The help check in Go, Rust and Swift skips a README only when it is absent. A README that is not a
  readable regular file fails and is named. Reads of the README and of `ProgramVersion.swift` open the
  file once without waiting, so a pipe cannot stall the build.
- The pin check reads the Go, Rust and Swift masters and fails when their pins differ.
- The Swift build tests are Go unit tests in `internal/build`; `buildtest/` keeps one end-to-end build and
  the prep, release, children and signal cases.

Decisions:
- `Package.swift` names no URL, so Swift help line 3 is checked only for its form: a host name with a
  dot, no scheme, and an optional `/<path>`.
- The README is `<executable target path>/README.md`, checked only when that target builds one product,
  because products that share a target print different names on line 1.
- Install keeps Swift's own rules: a name-collision probe in the install folder, every product staged
  before the first rename, and a list of installed paths after a failure.
- The shared bin folder is not compared with the private folder, as in the Go and Rust builds.
- A signal sent to prep alone waits for its running build, as in Rust prep.

Risks:
- After release, in a Swift adopter pinned to v0.40.0: the first build installs `gavel` once, a changed
  tree installs privately, and a build on the released tag installs into `~/.local/bin`.

## v0.39.0

Changed:
- A Rust project's `./build.sh` runs `gavel build rust <pin>` through the Go launcher, pin and cache.
  Prep and release stay in Bash. The build keeps the Rust steps; a failed step exits 1, and probe and
  usage messages read as in the Go build.
- The Rust build gets the Go help check. Help line 3 must be the root package's `repository` value, read
  with `cargo metadata --no-deps --offline`; `src/bin/<utility>/README.md` is checked when present.
- A Rust build installs into Cargo's bin folder only from a clean commit with a `vX.Y.Z` tag at `HEAD`.
  Any other build outside the Codex sandbox installs into the repository's private folder.
- Prep's fallback build is a full `./build.sh`, children included.
- The pin check reads both the Go and the Rust master and fails when their pins differ.
- The Go build creates its own folder under the cleanup lock, so a signal cannot leave it behind.
- The Rust build tests are Go unit tests in `internal/build`; `buildtest/` keeps one end-to-end build and
  the prep, release and signal cases.

Decisions:
- A Rust project needs a Go toolchain for the first build on a new pin, to install `gavel`.
- After release, `./build.sh` on the tagged commit installs Rust utilities into Cargo's bin folder. The
  Go guide gets no such line, because Go's release already installs.
- The build reads `repository` with Cargo, so every form Cargo reads works, an inherited value included.
- The line-based `[[bin]]` reader stays, a ported Bash limit: it reads literal values and refuses others.

Risks:
- After release, in a Rust adopter pinned to v0.39.0: the first build installs `gavel` once, a changed
  tree installs privately, and a build on the released tag installs into `~/.cargo/bin`.

## v0.38.0

Changed:
- The review rule on fixing a whole kind of hole gains a second sentence: when that kind recurs in a
  later round, the agent shows why the next fix covers every in-scope case, or asks the Director before
  making it. Review rounds 4 to 8 of the v0.34.0 Go build move each patched one more path of a kind that
  no source check could cover; this rule would have stopped that at round 5.

Decisions:
- The rule keeps the option to ask the Director to put a kind out of scope.
- A recurrence that the agent can show is fully covered, such as a rename where it removes the old name
  and compiles every affected target, needs no question.
- Only the next fix waits for the Director; other work goes on.
- There is no limit on review rounds; the existing cap stays as it is.

Risks:
- After release, the next review loop that finds a kind again should show the coverage or ask the
  Director before the next fix.

## v0.37.0

Changed:
- A Go build installs its utilities into Go's bin folder only from a clean commit with a `vX.Y.Z` tag at
  `HEAD`. Any other build installs them into a private folder for the repository, under
  `${XDG_CACHE_HOME:-$HOME/.cache}/gavel/dev/`, and prints the path. Sessions in different repositories
  then never pick up each other's development binaries, and the `gavel` on `PATH` stays a release.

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
- After release, a Go adopter that moves its pin to v0.37.0 should see a development build install
  into the private folder while the bin folder keeps its utilities.

## v0.36.1

Changed:
- The command that writes a release's fingerprints also sets the version in the root `AGENTS.md`
  ownership line. It checks the root as `gavel drift` does against the version in the last commit's
  line, and sets the shipping version only when the root's shared text changed. No agent edits that
  version by hand, so the root-identity rule no longer grants that edit.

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

Added:
- `gavel version` prints `gavel vX.Y.Z+dirty` when Go's build info says the binary came from a checkout
  with uncommitted changes. Drift's `Checking against gavel` line shows the same label. A release, or
  `go install ...@vX.Y.Z`, still prints the plain version.

Decisions:
- The label is for display only. Help, `gavel build`, and every version that init, update and drift
  compare or write keep the plain version.
- The build's drift notice accepts only a plain version reply, so it stays silent for a dirty build.
  This closes the v0.35.0 risk of a notice that no release would raise.
- Only `gavel`'s own build accepts the label in its version check, and only for the `gavel` utility.
  Other utilities and the release check in `build.sh` stay exact. The Go launcher's pin moves to v0.36.0.

Risks:
- After release, check that the released binary prints `gavel v0.36.0`, with no label.
- No test fails if the build passes the wrong flag to its version matcher. A build in a changed
  `gavel` checkout covers it by hand.

## v0.35.0

Added:
- Every `build.sh`, in all four stacks, checks for drift before it runs any command. When the `gavel` on
  `PATH` is newer than the project's ownership line and its `gavel drift` names a file, the build prints
  one line to stderr. The line names both versions and says to ask the Director about `gavel update`.

Removed:
- The rule to run `gavel drift --all` after each canon release and write an AC in each drifted adopter.
  The Director runs drift and updates when they choose; the build's notice shows when one is due.

Decisions:
- The check reads only local files and runs only `gavel version` and `gavel drift`. It never changes the
  build's output, apart from the notice, or its exit status. A malformed reply keeps it silent.
- `gavel`'s own source tree skips the check. The module line in `go.mod` marks it, not the folder name.

Risks:
- The probes have no time limit, so a `gavel` on `PATH` that hangs also hangs every build command.
- A `gavel` built from a changed checkout reports the release version, so it can raise a notice that
  no release would. A planned change would mark such builds in `gavel version`.

## v0.34.0

Added:
- `gavel build` runs the Go build. Each project's `build.sh` installs its pinned release into a private
  cache on first use. The launcher can start that copy offline on later runs.
- The build checks each executed top-level Go test. Every run must pause, skip, or have a
  `//gavel:serial <reason>` mark. The check reports where to fix a test and counts parallel and serial runs.

Changed:
- A passing package prints its result line. A failing package prints its full output, including logs
  from tests that passed. Verbose builds show each output event as it arrives.

Deferred:
- The Rust, Swift and documentation builds, plus prep and release, will move into `gavel` in later changes.
- The remaining Go build cases that exercise the launcher will move into unit tests as planned.

Decisions:
- The v0.14.0 decision lets each project keep its own build behavior. Go projects now do this by pinning
  the release that supplies their build. The pin moves when the build behavior changes.
- Go's test events identify which runs paused or skipped. The build reads serial marks from the
  declarations Go selected, including source overlays, before the tests run.

Risks:
- After release, verify that a Go adopter pinned to v0.34.0 installs the release once online and then
  completes its normal build with the network off.
- The check covers executed tests. Its text check for `os.Setenv` can miss calls through helpers or
  other import names and can match text inside a string.
- A signal during a worktree launcher handoff can leave its temporary executable behind. Windows can
  also keep that executable open during cleanup.
- Bash prep and release can still include a trailing `go.mod` comment in the toolchain name.

## v0.33.1

Changed:
- The build tests run in parallel. The full build drops from about 6 minutes to about 65 seconds. Each
  test keeps what it checks: the same tests pass by name, with no skip added.
- Tests no longer change the process environment. Each command a test starts gets that test's variables,
  and a subtest sees its parents' variables.
- A guard test fails when a top-level build test does not start with `t.Parallel()` and is not on its
  named list, and on any test code that reads or changes the process environment.
- The build tests fail when one run takes over 90 seconds, scaled by `-count` and `-cpu`.
- The plan gained ideas for a warm Go cache in a Codex sandbox, parallel child builds, and fewer process
  starts in the build tests.

Decisions:
- The version-probe deadline test runs alone, before the parallel tests, so its timing checks hold. Its
  cases run in parallel with one another.
- An inner case runs in parallel only when it builds its own fixture.
- The release approval test gets no copied fixtures: its longest case takes 1.2 seconds.
- Under 1 minute is out of reach for now. The build is CPU-bound, and most of that time goes to starting
  Bash and Git.

## v0.33.0

Changed:
- The contract keeps `README.md` to what a new user needs to start. Edge cases and detailed behavior go
  in an `arch.md` Behavior section. READMEs in adopters had grown to 400-700 lines of edge cases.
- The Go, Rust and Swift guides send help `Overview` content to the README and `Notes` content to
  `arch.md` Behavior. The Go help check names the same places.

Decisions:
- DOC projects keep their rule, because they have no `arch.md`.
- No starter change and no README size check. Existing READMEs, gavel's own included, stay as they are;
  moving their content is separate work.

## v0.32.1

Changed:
- The fingerprint index writer accepts only the next patch, minor or major version after the higher
  of the newest entry and the `programVersion` in the last commit. A mistyped far version, such as
  `v2.0.0`, is refused before it can be committed. This closes the v0.32.0 risk.
- The writer also refuses to rewrite a released entry, even with unchanged fingerprints.

Decisions:
- The last commit's version joins the base so roll-forward still works: after a failed release it holds
  the failed version, while the newest entry is the release before it.

## v0.32.0

Changed:
- `gavel --version` and its aliases fail when the binary's version has no fingerprint entry. A release
  then stops after its local commit, before install, tag and push. The check reads only the embedded
  index, so a development build at the last released version still passes.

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

## v0.31.0

Changed:
- Go, Rust and Swift give each utility five seconds to finish `--version`. If it times out,
  the build stops the probe and its process group, names the utility and fails before installation.

## v0.30.0

Decisions:
- Keep the DOC instruction to run the command printed by successful prep. It names the prepared tree.
- Remove the numbering guidance from the DOC plan starter because the build checks idea numbers.
  New projects receive the shorter starter. Updates preserve existing plans.

## v0.29.0

Changed:
- Both migration routes now explain how to remove old plan pointers by hand. Keep each idea's number,
  wording and section. Recover a pointer-only idea's meaning before removing its link.
  Continue the active change plan at its moved path under `gavel/`.

## v0.28.0

Changed:
- Swift builds check every release executable's version before installing any product.
  Each executable target declares its own version, so both prep builds can check
  utilities before the package tag exists.

Risks:
- As with Go and Rust, the build waits for each utility's version handler to exit.
  Swift runs the handler from its scratch directory with standard input from `/dev/null`.

## v0.27.0

Changed:
- The Go release preview shows version, help and provenance checks on compiled
  utilities, followed by atomic installation.
- The DOC preview shows `--cleanup=verbatim` on the annotated-tag command.
  Its shell quoting preserves literal dollar signs and tabs in the message.

## v0.26.0

Changed:
- All four scripts stop when Git warns that it could not list Markdown or a locked
  directory hides a listed file. This fixes the omission recorded in v0.21.0.
- Go, Rust and Swift also check the whole change list in `--markdown` mode.
  The read-only diff prevents line-ending warnings without changing Git settings.

Risks:
- Other Git warnings can stop a complete listing. A single listing cannot detect
  a silent omission with no other evidence or guarantee a stable tree during edits.
  The scan still skips unresolved links, including links to inaccessible targets.

## v0.25.0

Removed:
- Swift no longer builds selected products. That mode skipped child repositories.
  Run `./build.sh` to build children and install all executable products.
  The former `fit` command can no longer install products by accident.

## v0.24.0

Changed:
- All four scripts now refuse normal and dry prep on a clean tagged commit. Rust and
  Swift previously allowed it. Go and DOC could miss it after a failed Git read.
- Prep checks all local tags and stops on unreadable or broken references. Valid tree
  and blob tags do not count. For multiple matches, the message names the first tag
  in byte order.
- Prep counts nonignored untracked files even when Git settings hide them.

Risks:
- Git's reftable listing can omit a symbolic tag whose target is missing. Prep also
  checks connectivity in these repositories. This can add time and expose other
  broken references that prevent verification.

## v0.23.0

Changed:
- The [job map](arch.md#which-file-carries-each-job) pairs the 64 original jobs with their
  current homes. The [plan](plan.md) separates audit defects from open decisions.
- The Director asked Govna to update its citation to distinguish the original evidence
  from the current map and to evaluate the benchmark suggestions.

Removed:
- Retired the 35 trial files. Use `git ls-tree -r v0.22.0 trial` to list the evidence
  and `git show v0.22.0:trial/next-steps.md` to read the decisions.

Decisions:
- In v0.1.1, review limits moved to `parle guide` without new enforcement. This required
  `parle` v0.25.0 or later.
- In v0.1.1, an unnecessary upgrade test for temporary data led us to require migration
  plans only for data that outlives a run.

## v0.22.0

Removed:
- Rust, Swift and DOC no longer offer `./build.sh fit`. Prep and release already check
  every message rule before writing, as they do in Go.

Risks:
- Swift now treats `fit` as a product name. An old command can build and install products
  if all its arguments name executable products in the package.

## v0.21.0

Changed:
- Go, Rust, Swift and DOC stop the Markdown scan when `git ls-files` or `find` fails,
  even after returning some paths. The scan reports listing and reading errors separately.
- All four scripts preview and run `git commit --cleanup=verbatim` to preserve the approved
  release message, including trailing spaces and tabs.

Risks:
- Git can warn about an unreadable directory, omit untracked Markdown files and exit successfully.
  The scan accepts that exit status. Rejecting all diagnostic output would also reject Git tracing.
- The DOC tag preview omits `--cleanup=verbatim`. The actual tag command uses it.

## v0.20.0

Added:
- `gavel init doc`, `gavel update` and `gavel drift` handle documentation-only projects (DOC).
  With no root language manifest, the binary identifies DOC by its released `build.sh`.
- The DOC script checks Markdown identifiers and the layout of `plan.md` without writing files.
  It prepares and releases numbered versions and dated versions such as `v26.12.14a`.
- `README.md` covers the move from Govna for DOC projects.

Changed:
- All four scripts check the branch and commit again after approval. A first release requires
  confirmation that the branch has no commit. Git tracing no longer affects the comparison.
- Prep refuses a symbolic link at `CHANGELOG.md` and uses the checked commit for both snapshots.
- Prep compares exact filenames, including accented names. Git lists both sides of a rename.
- Tests compare the five shared sections of all four scripts byte for byte.

Decisions:
- DOC uses its own agreement, editing guide, script and starters, plus the shared AC template.
  It has no children. Its release tags hold the release message.
- Keep each script self-contained. A single source for the shared sections remains open.

Risks:
- A failed Git file listing can let the Markdown scan pass without checking the files.
- Git can strip trailing spaces from the release message. Verification then stops after the commit.
- After-release test: in the adopter round, the first DOC repository passes `./build.sh` and one
  release with this master.

## v0.19.0

Added:
- The canon has a Swift `build.sh` master, written from Govna's final Swift script. It builds, tests
  and installs a SwiftPM package, prepares a release and releases it.
- `gavel init swift`, `gavel update` and `gavel drift` handle a Swift project. A lone root
  `Package.swift` selects Swift.
- Swift has its own build and release guide.
- `README.md` covers Swift in the move from Govna. That move now asks each stack to add `.env` to
  `.gitignore`.

Changed:
- A Go or Rust project that also holds a root `Package.swift` counts as having two manifests, so its
  `build.sh` must match a released script.

Decisions:
- Govna is frozen, as of its v0.104.2. Each repository that uses Govna will move to `gavel` (the
  Director, 2026-12-14). This replaces the v0.18.0 wording.
- The Swift master takes its shared parts from the Rust master as they are, and holds a third copy.
  One source for the shared parts is a later idea.
- The Swift script does not probe a utility's `--version` output. The Swift guide says so.
- The Swift master has no guard for a plan file that Git ignores.
- Swift prep keeps Govna's order: build, write, build and install. It writes no version into a
  Swift file; the Git tag holds it.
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
- After-release test: in the adopter round, the first Swift repository passes `./build.sh` and one
  release with this master.

## v0.18.1

Changed:
- One command writes a release's fingerprints to the release index, so nobody pastes JSON. It keeps
  each entry of the last commit. It refuses a malformed version, a changed release and a version
  below a release.
- The root ownership line changes only in a release that changes the root's shared text. The build
  fails when that text changed and the line did not.
- The tests take the version under test from the newest index entry, not from the root line.
- The fingerprint rule moved above the canon-only Project Rules, so it covers every release.

Decisions:
- The version stays in the ownership line. Dropping it would weaken the downgrade check.
- The root follows the adopter policy of v0.15.0: an older identity is clean until shared text changes.

Risks:
- No check stops a release whose index lacks the shipping entry. Prep is a canon file, so a Project
  Rule carries that step. Without the entry, the released binary refuses `init` and `update`.

## v0.18.0

Added:
- The [job map](arch.md#which-file-carries-each-job) shows which file or tool carries
  each of Govna's 64 jobs. We chose to omit 12, 37 and 39.

Changed:
- `arch.md` no longer repeats the adoption, update and drift steps. `README.md` holds them.
- `README.md` says how `gavel` relates to Govna.
- A root Project Rule asks the agent to read how Govna handles a job before it adds or changes a
  canon rule, and to keep the shortest form that still does the job.

Decisions:
- Each repository that uses Govna will move to `gavel`, and then Govna is frozen (the Director,
  2026-12-14). This replaces the v0.17.0 deferral.
- `gavel` is the lighter, faster form of Govna. Govna stays usable, and it is the reference for
  judging whether `gavel` should grow.

## v0.17.0

Changed:
- After a finished change, the agent names the release batch in its report. It ends each reply with
  `Awaiting Package or rel.` while that change waits for release. Both agreements hold the line.
- The ownership line names `gavel/ac-template.md`. `gavel` already owned the whole template.
- The release checklist asks for a version-target rule only where a repository has one.

Deferred:
- The decision on whether `gavel` replaces Govna waits until the remaining Govna repositories have
  moved or the Swift and DOC script work lands. Both run side by side until then.

Decisions:
- The agent no longer names the release step. In v0.9.0 it ended with "Ready for rel." and chose the
  step for the Director.
- A Plain session judged the three wordings.

Risks:
- No rule says which line ends a reply when one change waits for release and the next plan waits for
  approval. The Director accepted this. A rule would need its own Plain session.

## v0.16.0

Changed:
- Shared guides, plans and child lists now live in `gavel/`. Update moves the earlier gavel
  layout and keeps local files. Go and Rust use the new paths and `GAVEL_*` settings.
- The trial notes moved from the root into the trial records.

Decisions:
- This release ends Govna compatibility. [Moving from Govna](README.md#moving-from-govna)
  remains a manual process. The binary recognizes earlier gavel releases only.
- Keep the former child notice under gavel. It points to [standalone adoption](README.md#former-children).

## v0.15.0

Changed:
- `gavel update` checks every file it would write before changing any project. It names files
  with uncommitted work and stops the whole update if Git cannot confirm they are clean.
- An older identity stays clean when the shared text matches both releases apart from its version.
  Only a shared text change advances the identity. A missing execute bit still counts as drift.
- Help shows bold headings on color terminals and examples for checking and updating projects.

Removed:
- `gavel update` no longer accepts `--all` or `-a`. It updates the current project or the paths given.

Decisions:
- Keep `gavel drift --all` read-only. Each project with drift gets its own change plan and release.

## v0.14.0

Added:
- `gavel` installs, checks and updates shared Go and Rust project files from its own release.

Removed:
- `gavel drift` replaces `drift.sh` for offline checks.

Decisions:
- The Director reopened the v0.10.0 decision. Updates now write into adopters, meeting the trigger
  for a binary. The binary carries its release's canon and restores `--version`.
- Govna's v0.88.0 reason still holds. Each repository runs its own Bash copy of `build.sh` so
  projects on different canon versions can use different build logic.
- An unmarked repository can hold files from several releases after file-by-file updates.
  Check each shared file against its own gavel release history.

## v0.13.0

Changed:
- [Moving from Govna](README.md#moving-from-govna) now covers local rules, old plan references,
  obsolete build tests and the `CLAUDE.md` symlink.
- The guide explains when to clear the Unreleased summary so unshipped work stays visible.

## v0.12.0

Added:
- The Rust build script builds and releases utilities and
  library-only crates. It applies the Go release checks and prints recovery commands on failure.
- `drift.sh` checks Rust and Go projects together against the latest local release.

Changed:
- [Moving from Govna](README.md#moving-from-govna) covers both languages, older files and
  the 110-character limit for `plan.md`.

Decisions:
- A single root manifest selects the language. With both manifests or neither, the build
  script must match exactly one released master. Otherwise the check is incomplete.
- Rust prep builds and installs utilities after updating the files. Release verifies the
  prepared tree and publishes it without a second build or install.

## v0.11.0

Added:
- [Moving from Govna](README.md#moving-from-govna) explains how to keep local rules and practices.

Changed:
- With no arguments, `./drift.sh` checks `gavel` and the sibling folders on a private list.
  Explicit paths bypass the list.
- The release rule now uses the no-argument check and keeps adopter names out of tracked files.

Decisions:
- The Director keeps the name `gavel`. This replaces the v0.4.0 decision to use `govna` if
  the shorter framework replaces Govna.
- Adoption status stays private. Keep the adopter list outside the repository.

## v0.10.0

Added:
- `drift.sh` checks Go projects for missing or changed copies of shared files against the latest
  local `gavel` release tag. It leaves local rules and practices alone.
- After a release changes `canon/`, the agent runs `./drift.sh` with paths for `gavel` and an adopter.

Changed:
- The workflow notes moved into the trial records.

Decisions:
- The Director chose a read-only script and dropped the planned `render` and `--version` commands.
- Keep the shared `build.sh` logic in Bash and copy it into each repository. Govna's v0.88.0
  reason still holds. One installed version would run the same logic for projects using
  different versions of the canon.
- Build a binary only when a tool such as `copy` must write to adopters or the script grows
  past about 300 lines.
- The Director accepts that a hand copy can erase local practices without causing drift.
  The adopter's diff shows the loss.

## v0.9.0

Changed:
- The eleven rules for maintaining the canon now load with the root [Project Rules](AGENTS.md#project-rules).
  They stay local to `gavel`.
- The plan and the v0.7.0 entry now give v0.88.0 as the release in which Govna rejected `govna build`.

Removed:
- The separate `upkeep.md` guide is no longer needed.

## v0.8.0

Decisions:
- The Director kept all twenty open gaps between `gavel` and Govna and added no rule to the canon.
  A safeguard must catch a real failure that would escape detection and cost more than the rule.
- Existing rules cover reporting contradictions (07), recording decisions (21) and
  keeping build results current (26). The upkeep guide and a Plain session cover 08.
- Review covers 02, 09, 25, 29 and 41. The Director approves delegation (11) and
  can request another review after a self-review (13).
- Visible stops cover 05, 15 and 23. The harness reports denied edits (10).
  More labels would not have caught the counting error in 17.
- The scan and diff cover 35. The agent names the batch and prep checks its message (54).
  Ordinary code practice covers 44. Personal settings handle 60.

## v0.7.0

Added:
- Proof checks used walkthroughs of the documentation rules and the final review stop.
  Neither tested a live session.
- Of 64 Govna jobs, eight retain their main outcome, five use a different process, 46 retain
  only part and five have no equivalent in `gavel`.

Changed:
- The comparison in `plan.md` now asks whether the shared part of `build.sh` belongs in the
  binary and why Govna rejected that approach in v0.88.0.

## v0.6.0

Changed:
- Removed the completed plan review decision and its proof records from `plan.md`.

Decisions:
- On 2026-12-13 the Director kept plan review automatic. The Director judged all three
  qualifying reviews worth their combined 6 minutes and 12 seconds.
- Three clean releases completed the proof. Each followed both reviews and both stops
  without needing a framework fix.
- In the trial repo at v0.26.0, the review restored meaning lost in the help rewrite. All twelve
  changes survived to release.
- In `gavel` v0.4.0, the review caught a conflict with the history format. The Director
  chose to record settled decisions in release entries and keep proof records in the plan
  until this decision.
- In `gavel` v0.5.0, the review caught a mismatch between the Go guide and the script's
  version checks. All five plan changes survived to release.

## v0.5.0

Changed:
- Go prep and release check the entire tag and every utility version before prep writes files
  or release commits. This includes repositories with a single utility.
- Go prep changes only the selected `programVersion` literal and its matching README usage line.
  It preserves comments, examples and similarly named constants.
- The Go guide specifies one double-quoted `MAJOR.MINOR.PATCH` constant per utility.
- `plan.md` records the second clean release and the Director's assessment of its plan review.

Decisions:
- Go prep matches whole plan references and leaves `plan.md` untouched.
- Prep checks the plans named in the release message. The agent checks that the batch is complete.
- Prep sets the primary or sole utility's version.
- The author raises a secondary utility's version when its behavior changes.
- Fix inherited script faults in `gavel` only.

## v0.4.0

Changed:
- [The plan](plan.md) holds open work and the evidence for deciding whether plan review stays automatic.
- The project kept the trial notes and source files together as evidence.

Decisions:
- On 2026-12-12 the Director chose to split the records during the proof, superseding the
  proposal to wait.
- Keep proof records in [the plan](plan.md) until the release that decides automatic plan review
  records the outcome here.
- After nine trial releases, the Director chose on 2026-12-11 to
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
- Record checks due after release under Risks before preparation removes the plan.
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

Added:
- `arch.md` maps the folders and shows which files a Go repository copies and which text it owns.
- The guide traces a written change plan (AC) from request to release and identifies both reviews.

Changed:
- The former `next-steps.md` recorded the first release through `gavel` and both reviews of the architecture guide.

Decisions:
- The architecture guide does not count toward the clean releases because the plan report arrived
  only on request.

## v0.2.0

Added:
- `gavel` follows its own contract: a root `AGENTS.md`, byte copies of `build.sh` and the guides, and a
  `plan.md` with the open work.

Changed:
- `upkeep.md`: a Plain session, with no project contract loaded, judges a new canon rule; the edit runs
  under the contract.

Decisions:
- The rest of the proof runs in `gavel`, since the trial repo has no open work (the Director, 2026-12-12).
