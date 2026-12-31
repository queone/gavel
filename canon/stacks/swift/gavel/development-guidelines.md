# Development Guidelines

Use these coding practices. `AGENTS.md` governs the workflow.
Keep repo-specific practices in `## Project Practices`; the shared text above it is copied from the canon.

## Generated Artifact Propagation

- Propagate source-of-truth fixes to every template and rendered-example copy in the same change.
- Grep the full repo for the pattern being changed before considering a fix complete.
- Treat the template as authoritative when it diverges from rendered output.

## Testing Expectations

- Test every new function and error path in the implementation pass.
- Add no test whose only job is to prove that behavior previously rejected or withdrawn stays gone.
- When you remove a behavior, remove its obsolete checks in the same change, including checks that
  only prove it stays gone. Remove a test if no checks remain. Keep or add checks for what the Director
  or the project contract still requires, including a specific refusal.
- Test each documented command against isolated test state: check its stdout, stderr, exit status and
  saved state.
- In the test of a failure, when its error names a recovery command, run it from the failed state, then
  check that the failed operation now succeeds.
- Document every coverage gap caused by out-of-scope mocking infrastructure.
- Label tests that require live systems or manual verification as `[Manual]`.

## Utility Names

- Give each new or renamed utility a name that says what it does and is easy to say aloud;
  people read a name even when only agents run the utility.
- Keep the name short and clear; one that agents run in the background may be longer than one
  people type.
- Put the details in the utility's help.

## CLI Usage Formatting

- Apply these rules to every command-line utility's help and version output.
- Give every new CLI flag a one-letter short form and a long form.
- Accept `-h`, `-?`, and `--help` as help flags in every utility.
- Accept `-v` and `--version` as version flags in every utility.
- Accept `help` and `version` as commands in every multi-command utility.
- Print requested help on stdout.
- Exit 0 after printing requested help.
- Print `<name> v<version>` for `--version`.
- Print the utility name in bold white followed by ` v<version>` in plain text as line one.
- Print a one-line description with no trailing period in gray as line two.
- Print the utility's URL alone, with no scheme, in dark gray as line three. `Package.swift` names no
  URL, so the build checks only its form: a host with a dot and an optional `/<path>`.
- Leave line four blank.
- Order sections as `Usage`, `Commands`, `Options`, one optional utility-specific section, `Examples`.
- Keep `Usage` and `Options` in every utility.
- Keep `Commands` only in a multi-command utility.
- Keep `Examples` last when present.
- Move help `Overview` content to the README and `Notes` content to `arch.md` Behavior.
- Keep a utility README's `### Usage` text block byte-equal to the utility's plain help output. The build
  checks `<executable target path>/README.md` when it exists and that target builds one product.
- Emit no escape sequence when output is not a color terminal.
- Describe each command by what it reads or writes.
- State whether each command changes files.

## Utility Results And Errors

- Check each result before reporting success: it comes from the named input and is current, and it is
  present, readable and non-blank when the command promises content.
- End each error with what failed and the exact command that recovers from the current state; when no
  command alone can, say so and name the next step.

## Swift Practices

- Declare every installable command as an explicit SwiftPM executable product.
- Keep project-level `.swiftpm/` configuration tracked.
- Document public APIs with documentation comments.
- Avoid Xcode-only assumptions in cross-platform SwiftPM code.
- Include one `ProgramVersion.swift` in each executable target's compiled sources.
  Its entire contents must be one line of the form `let programVersion = "1.2.3"`.
  If the package has one executable product, prep sets this value. Otherwise, bump only each changed
  utility's value; it need not match the package's tag.
- Handle version requests before other command work. This example uses the executable product's
  name and supports the `version` command for a multi-command utility.

```swift
import Foundation

let arguments = Array(CommandLine.arguments.dropFirst())
if arguments == ["-v"] || arguments == ["--version"] || arguments == ["version"] {
  let name = URL(fileURLWithPath: CommandLine.arguments[0]).lastPathComponent
  print("\(name) v\(programVersion)")
  exit(0)
}
```

## Project Practices
