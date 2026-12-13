// Package canon embeds the shared Go and Rust project files.
package canon

import "embed"

// Files contains the project masters, including hidden starters.
//
//go:embed AGENTS.md child/AGENTS.md govna/*.md all:starters stacks/go/build.sh stacks/go/.gitignore stacks/rust/build.sh stacks/rust/.gitignore stacks/rust/govna/*.md
var Files embed.FS
