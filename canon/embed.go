// Package canon embeds the shared Go, Rust and Swift project files.
package canon

import "embed"

// Files contains the project masters, including hidden starters.
//
//go:embed AGENTS.md child/AGENTS.md gavel/*.md all:starters stacks/go/build.sh stacks/go/.gitignore stacks/rust/build.sh stacks/rust/.gitignore stacks/rust/gavel/*.md stacks/swift/build.sh stacks/swift/.gitignore stacks/swift/gavel/*.md
var Files embed.FS
