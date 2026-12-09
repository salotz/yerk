package v1alpha1

import (
	"salotz.info/git/url"
	"salotz.info/unix/path"
)

// One replica checkout on this host. Not a wire resource (no envelope).
// No git probe: change/head live on #ObservedReplica / ReplicaStatus.
#Replica: {
	#ReplicaRef
	#Checkout
	remote?: url.#Remote
	tags?: [...#Tag]
}

// Single-project read model for get/lookup (ADR 015).
#ProjectInfo: {
	#ResourceMeta
	kind: "ProjectInfo"
	#CatalogProject

	workspace: #Workspace

	// Absolute path that triggered lookup (lookup only).
	matchedPath?: path.#AbsUnixPath
}

// Single-replica read model for get/lookup (ADR 015). Cheap: no change/head.
#ReplicaInfo: {
	#ResourceMeta
	kind: "ReplicaInfo"
	#Replica

	// Owning project workspace.
	workspace?: #Workspace

	matchedPath?: path.#AbsUnixPath
}

// In-replica subproject root (ADR 026). Cheap: no change/head.
#SubprojectInfo: {
	#ResourceMeta
	kind: "SubprojectInfo"
	#SubprojectRef
	#Checkout

	workspace?:   #Workspace
	matchedPath?: path.#AbsUnixPath
}

// Bulk URI↔path dump (ADR 025). Live replica rows only; no missing default.
#LocationIndex: {
	#ResourceMeta
	kind: "LocationIndex"

	projects: [...#ProjectInfo]
	replicas: [...#ReplicaInfo]
	subprojects?: [...#SubprojectInfo]
}

_examples: {
	infoReplica: #Replica & {
		domain:   "personal"
		name:     "yerk"
		replica:  "main"
		path:     "/home/salotz/tree/personal/devel/yerk/main"
		presence: "present"
		remote:   "git@github.com:salotz/yerk.git"
		tags: ["coding-tools", "go"]
	}
	projectInfo: #ProjectInfo & {
		apiVersion:     "yerk/v1alpha1"
		kind:           "ProjectInfo"
		domain:         "personal"
		name:           "yerk"
		remote:         "git@github.com:salotz/yerk.git"
		defaultReplica: "main"
		tags: ["coding-tools", "go"]
		workspace: {
			path:     "/home/salotz/tree/personal/devel/yerk"
			presence: "present"
			placement: {
				style: "workspace-dir"
				bound: true
			}
		}
	}
	replicaInfo: #ReplicaInfo & infoReplica & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ReplicaInfo"
		workspace: {
			path: "/home/salotz/tree/personal/devel/yerk"
			placement: {
				style: "workspace-dir"
				bound: true
			}
		}
		matchedPath: "/home/salotz/tree/personal/devel/yerk/main"
	}
}
