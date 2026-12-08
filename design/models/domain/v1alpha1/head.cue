package v1alpha1

import "salotz.info/git/refs"

// Observed VCS pointer of a checkout. Not replica identity (ADR 012)
// and not catalog defaultReplica. Runtime is git (ADR 020); pijul is a
// schema arm only.

#GitHead: {
	vcs: "git"

	// Current branch short name. Omitted when detached or unknown.
	branch?: refs.#BranchName
}

// Pijul channel name. Not specified beyond non-empty; no adapter yet.
#PijulChannel: string & =~"^[^[:space:]]+$"

#PijulHead: {
	vcs:      "pijul"
	channel?: #PijulChannel
}

#Head: #GitHead | #PijulHead

_examples: {
	gitHead: #Head & {
		vcs:    "git"
		branch: "main"
	}
	gitHeadDetached: #GitHead & {
		vcs: "git"
	}
	pijulHead: #Head & {
		vcs:     "pijul"
		channel: "main"
	}
}
