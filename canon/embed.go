// Package canon embeds the shared Go, Rust, Swift and DOC project files.
package canon

import "embed"

// Files contains the project masters, including hidden starters.
//
//go:embed AGENTS.md child/AGENTS.md gavel/*.md all:starters stacks/go/build.sh stacks/go/.gitignore stacks/rust/build.sh stacks/rust/.gitignore stacks/rust/gavel/*.md stacks/swift/build.sh stacks/swift/.gitignore stacks/swift/gavel/*.md doc/AGENTS.md doc/build.sh doc/gavel/*.md all:doc/starters
var Files embed.FS
