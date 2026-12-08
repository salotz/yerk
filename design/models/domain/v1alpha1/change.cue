package v1alpha1

// Git worktree vs HEAD and HEAD vs comparison ref (ADR 020, status model).
// Not a display string. `clean` is derived: !dirty && !untracked && error unset.
// Omitted #ReplicaObservation.change means not probed (presence-only or
// presence ≠ present). Runtime is git; no second VCS arm yet.

#GitChange: {
	vcs:       "git"
	dirty:     bool
	untracked: bool

	// Commits vs comparison ref. Omitted when 0, no-upstream, or sync-unknown.
	ahead?:  int & >=0
	behind?: int & >=0

	noUpstream?:  bool
	syncUnknown?: bool

	// Unexpected probe failure. May accompany local flags.
	error?: string
}

#Change: #GitChange

_examples: {
	gitChangeClean: #Change & {
		vcs:       "git"
		dirty:     false
		untracked: false
	}
	gitChangeAhead: #Change & {
		vcs:       "git"
		dirty:     false
		untracked: false
		ahead:     1
	}
	gitChangeDirty: #Change & {
		vcs:       "git"
		dirty:     true
		untracked: true
		behind:    2
	}
	gitChangeNoUpstream: #Change & {
		vcs:        "git"
		dirty:      false
		untracked:  false
		noUpstream: true
	}
	gitChangeError: #Change & {
		vcs:       "git"
		dirty:     false
		untracked: false
		error:     "rev-parse failed"
	}
}
