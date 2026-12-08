package v1alpha1

import domain "salotz.info/yerk/domspec/domain/v1alpha1"

// Closed set of application dump kinds (ADR 005/017).
// Same document generation as domain resources (domain.#APIVersion).
#Kind:
	"ToolContext" |
	"DirContext" |
	"EnvVars"

#ResourceMeta: {
	apiVersion: domain.#APIVersion
	kind:       #Kind
}

_examples: {
	kind: #Kind & "ToolContext"
	api:  domain.#APIVersion & "yerk/v1alpha1"
	resourceMeta: #ResourceMeta & {
		apiVersion: "yerk/v1alpha1"
		kind:       "EnvVars"
	}
}
