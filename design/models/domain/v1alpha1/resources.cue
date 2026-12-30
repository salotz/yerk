package v1alpha1

// Tagged union of domain wire resource kinds. Discriminator is kind.
// Application dumps (ToolContext, DirContext, EnvVars) are app/v1alpha1.
#Resource:
	#Catalog |
	#Project |
	#ProjectStatus |
	#ReplicaStatus |
	#ProjectInfo |
	#ReplicaInfo |
	#LocationIndex |
	#SubprojectInfo |
	#ConfigResolve |
	#ToolConfig |
	#Store |
	#StoreList |
	#StoreResolve |
	#Domain |
	#TagResource

_examples: {
	asProject: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "Project"
		domain:     "personal"
		name:       "yerk"
	}
	asCatalog: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "Catalog"
		projects: []
	}
	asProjectStatus: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ProjectStatus"
		domain:     "personal"
		name:       "yerk"
		workspace: {
			path: "/home/salotz/tree/personal/devel/yerk"
		}
	}
	asReplicaStatus: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ReplicaStatus"
		domain:     "personal"
		name:       "yerk"
		replica:    "main"
		path:       "/home/salotz/tree/personal/devel/yerk/main"
		presence:   "present"
	}
	asProjectInfo: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ProjectInfo"
		domain:     "personal"
		name:       "yerk"
		workspace: {
			path: "/home/salotz/tree/personal/devel/yerk"
		}
	}
	asReplicaInfo: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ReplicaInfo"
		domain:     "personal"
		name:       "yerk"
		replica:    "main"
		path:       "/home/salotz/tree/personal/devel/yerk/main"
		presence:   "present"
	}
	asLocationIndex: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "LocationIndex"
		projects: []
		replicas: []
	}
	asConfigResolve: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ConfigResolve"
		domain:     "personal"
		name:       "yerk"
		workspace: {
			path: "/home/salotz/tree/personal/devel/yerk"
			placement: {
				style: "workspace-dir"
				bound: false
			}
		}
		contributions: []
	}
	asToolConfig: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ToolConfig"
	}
	asStore: #Resource & {
		apiVersion:        "yerk/v1alpha1"
		kind:              "Store"
		name:              "data"
		defaultRepository: "local"
		owner: {
			kind: "project"
			id:   "personal/bimker"
		}
		repositories: [{
			name: "local"
			kind: "share"
			url:  "~/.local/store/bimker/data"
		}]
	}
	asStoreList: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "StoreList"
		stores: []
	}
	asStoreResolve: #Resource & {
		apiVersion: "yerk/v1alpha1"
		kind:       "StoreResolve"
		domain:     "personal"
		name:       "wepy"
		stores: []
	}
}
