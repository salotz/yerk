package v1alpha1

import "salotz.info/unix/path"

// Effective placement snapshot (ADR 013/015).
// Why this style won is ConfigResolve.contributions, not sources here.
#PlacementInfo: {
	// Effective workspace style name.
	style: #WorkspaceStyle

	// True when host project state supplied the winning style.
	bound: bool

	// Ambient drift messages when bound state wins.
	warnings?: [...#Warning]
}

// Project workspace directory on this host (not a git checkout).
#Workspace: {
	path:       path.#AbsUnixPath
	presence?:  #Presence
	placement?: #PlacementInfo
}

// Replica checkout path on this host.
#Checkout: {
	path:     path.#AbsUnixPath
	presence: #Presence
}

// Workspace style name plus optional path parameters (ADR 018).
// Product view; not the TOML decoder.
#StyleSpecification: {
	style?:      #WorkspaceStyle
	mainDir?:    path.#HostPath
	replicaDir?: path.#HostPath
}

_examples: {
	placementInfo: #PlacementInfo & {
		style: "workspace-dir"
		bound: true
	}
	hostWorkspace: #Workspace & {
		path:      "/home/salotz/tree/personal/devel/yerk"
		presence:  "present"
		placement: placementInfo
	}
	checkout: #Checkout & {
		path:     "/home/salotz/tree/personal/devel/yerk/main"
		presence: "present"
	}
	styleSpec: #StyleSpecification & {
		style:      "name-tags"
		mainDir:    "~/.bimker"
		replicaDir: "~/tree/personal/devel/bimker"
	}
	styleSpecNameOnly: #StyleSpecification & {
		style: "workspace-dir"
	}
}
