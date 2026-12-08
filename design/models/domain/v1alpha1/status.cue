package v1alpha1

// Git probe of a present checkout. Not identity, not path.
#ReplicaObservation: {
	change?: #Change
	head?:   #Head
}

// Replica plus observation. Status rows; not get/lookup.
#ObservedReplica: {
	#Replica
	#ReplicaObservation
}

// Observed state for one replica checkout on this host.
#ReplicaStatus: {
	#ResourceMeta
	kind: "ReplicaStatus"
	#ObservedReplica
}

// Project-scoped status: catalog identity, workspace, replica observations.
// Presence/change rollups are printer-only (not fields).
#ProjectStatus: {
	#ResourceMeta
	kind: "ProjectStatus"
	#CatalogProject

	workspace: #Workspace
	replicas?: [...#ObservedReplica]
}

_examples: {
	replicaObservation: #ReplicaObservation & {
		change: {
			vcs:       "git"
			dirty:     false
			untracked: false
			ahead:     1
		}
		head: {
			vcs:    "git"
			branch: "main"
		}
	}
	statusReplica: #ObservedReplica & {
		domain:   "personal"
		name:     "yerk"
		replica:  "main"
		path:     "/home/salotz/tree/personal/devel/yerk/main"
		presence: "present"
		change: {
			vcs:       "git"
			dirty:     false
			untracked: false
			ahead:     1
		}
		head: {
			vcs:    "git"
			branch: "main"
		}
		tags: ["coding-tools", "go"]
		remote: "git@github.com:salotz/yerk.git"
	}
	replicaStatus: #ReplicaStatus & statusReplica & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ReplicaStatus"
	}
	projectStatus: #ProjectStatus & {
		apiVersion:     "yerk/v1alpha1"
		kind:           "ProjectStatus"
		domain:         "personal"
		name:           "yerk"
		remote:         "git@github.com:salotz/yerk.git"
		defaultReplica: "main"
		tags: ["coding-tools", "go"]
		workspace: {
			path:     "/home/salotz/tree/personal/devel/yerk"
			presence: "present"
		}
		replicas: [{
			domain:   "personal"
			name:     "yerk"
			replica:  "main"
			path:     "/home/salotz/tree/personal/devel/yerk/main"
			presence: "present"
			change: {
				vcs:       "git"
				dirty:     false
				untracked: false
				ahead:     1
			}
			head: {
				vcs:    "git"
				branch: "main"
			}
			tags: ["coding-tools", "go"]
			remote: "git@github.com:salotz/yerk.git"
		}]
	}
}
