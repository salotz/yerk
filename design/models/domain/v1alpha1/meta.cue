package v1alpha1

import rfc039 "salotz.info/rfcs/039_schema-versioning:schemas"

// Document generation for this package (RFC 039).
// Not product B.R.G (RFC 002) and not the CUE module major (@v0).
// Alpha: first draft of generation 1; no compatibility promise.
#APIVersionIdentity: rfc039.#APIVersionStruct & {
	group:     "yerk"
	major:     1
	channel:   "alpha"
	iteration: 1
}

#APIVersion: rfc039.#APIVersion & #APIVersionIdentity.apiVersion

// Closed set of domain resource Kind values (ADR 011).
// Agent dumps (ToolContext, DirContext, EnvVars) live in app/v1alpha1.
#Kind:
	"Catalog" |
	"Project" |
	"ProjectStatus" |
	"ReplicaStatus" |
	"ProjectInfo" |
	"ReplicaInfo" |
	"LocationIndex" |
	"SubprojectInfo" |
	"ConfigResolve" |
	"ToolConfig" |
	"Store" |
	"StoreList" |
	"StoreResolve" |
	"Domain" |
	"Tag"

// Shared resource metadata on every resource kind.
#ResourceMeta: {
	apiVersion: #APIVersion
	kind:       #Kind
}

_examples: {
	kind:  #Kind & "Project"
	api:   #APIVersion & "yerk/v1alpha1"
	ident: #APIVersionIdentity
	resourceMeta: #ResourceMeta & {
		apiVersion: "yerk/v1alpha1"
		kind:       "Project"
	}
}
