package gavel

// agreementStep is the first step of an install. A running session has not
// loaded the new agreement, so nothing else tells it of the review rules.
const agreementStep = "Read this root's `AGENTS.md` now, since a session loads it only at startup, and follow it here for\n" +
	"the rest of this session, including work already done here. Before you show the Director a plan (AC)\n" +
	"or a change, finish the review that `## Consultation` requires of it."

// rulesStep is what an install leaves to the agent. Init prints it, and
// update prints it only in the run that installs.
const rulesStep = "Add the project's rules under `## Project Rules` in `AGENTS.md`, and its practices under `## Project Practices` in each guide."
