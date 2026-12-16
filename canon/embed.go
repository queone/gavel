// Package canon embeds the shared Go, Rust, Swift and DOC project files.
package canon

import "embed"

// Files contains the project masters, including hidden starters. build.sh
// serves every stack.
//
//go:embed AGENTS.md build.sh child/AGENTS.md gavel/*.md all:starters stacks/go/.gitignore stacks/rust/.gitignore stacks/rust/gavel/*.md stacks/swift/.gitignore stacks/swift/gavel/*.md doc/AGENTS.md doc/gavel/*.md all:doc/starters
var Files embed.FS
