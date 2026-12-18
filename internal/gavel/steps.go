package gavel

import (
	"os"
	"slices"
	"strings"
)

// agreementStep is the first step of an install. A running session has not
// loaded the new agreement, so nothing else tells it of the review rules.
const agreementStep = "Read this root's `AGENTS.md` now, since a session loads it only at startup, and follow it here for\n" +
	"the rest of this session, including work already done here. Before you show the Director a plan (AC)\n" +
	"or a change, finish the review that `## Consultation` requires of it."

// rulesStep is what an install leaves to the agent. Init prints it, and
// update prints it only in the run that installs.
const rulesStep = "Add the project's rules under `## Project Rules` in `AGENTS.md`, and its practices under `## Project Practices` in each guide."

// trimRequest is the one home of the request to trim an older history.md.
// Update prints it while droppedLabel finds a label in the root's history.md.
const trimRequest = "Trim `history.md` to `## Release History Format` in `gavel/build-release.md`. Before you edit, stop and\n" +
	"ask if that format still names an `Added:` label, if `history.md` differs between the newest tag and the\n" +
	"last commit, or if it has uncommitted changes. Do the trim yourself, and commit no script. Keep each\n" +
	"version's `Decisions:` block and `Risks:` block. Drop each `Added:`, `Changed:`, `Removed:` and\n" +
	"`Deferred:` block: its label, its bullets and their indented lines. Under `Risks:`, drop each bullet that\n" +
	"starts `After release` or `After-release`, with its indented lines, unless it states a risk and no check.\n" +
	"Keep any text that fits none of these. Drop a label left with no bullet, and a version heading left with\n" +
	"nothing under it. Replace the intro paragraph with the format's, and add this line under it, with that\n" +
	"tag: \"The full text up to TAG, with the blocks that some bullets here refer to, is in\n" +
	"`git show TAG:./history.md`, run from this folder.\" Then prove the trim. For the last commit's file and\n" +
	"for the new one, list each non-blank line under a `Decisions:` or `Risks:` label, each with its version\n" +
	"and its label. The first list, less the dropped bullets, must equal the second. After the proof, where a\n" +
	"dropped bullet says that it replaces a kept decision, add `(replaced in vX.Y.Z)`, with the dropped\n" +
	"bullet's version, to the end of that decision. Last, change each link into a dropped section to plain\n" +
	"words. Report the line counts of both files, each kept `After release` bullet, each kept text that fit no\n" +
	"rule, and each mark."

// droppedLabel reports whether the regular file at path holds a line that is
// exactly a label that the release history format no longer has. It follows
// no link and opens no other kind of file, and a file that it cannot read
// holds none.
func droppedLabel(path string) bool {
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		if slices.Contains([]string{"Added:", "Changed:", "Removed:", "Deferred:"}, strings.TrimSuffix(line, "\r")) {
			return true
		}
	}
	return false
}
