package v1alpha1

import "salotz.info/git/url"

// Catalog record without a wire envelope: identity + VCS metadata.
// Host workspace paths live in tool config [[projects]] (ADR 014), not here.
#CatalogProject: {
	#ProjectRef

	// Primary git remote URI (or path).
	remote?: url.#Remote

	// Override for remote HEAD when set (main replica). Policy, not identity.
	defaultReplica?: #ReplicaName

	// Bulk-select labels (members of Catalog.tags).
	tags?: [...#Tag]

	// Extra store names, unioned after domain and tag bindings.
	stores?: [...#StoreName]
}

// Catalog registry resource.
#Project: {
	#ResourceMeta
	kind: "Project"
	#CatalogProject
}

// Host registry: closed tag vocabulary plus projects.
#Catalog: {
	#ResourceMeta
	kind: "Catalog"

	// Closed vocabulary of allowed project tags.
	tags?: [...#Tag]

	// Named stores (RFC 34). Bindings below attach them by name.
	stores?: [...#StoreSpec]

	// Catalog [domain.<name>] store lists.
	domainStores?: [...#DomainStoreBinding]

	// Catalog [tag.<name>] store lists (name must be in tags).
	tagStores?: [...#TagStoreBinding]

	// Registered project list.
	projects: [...#Project]
}

_examples: {
	catalogProject: #CatalogProject & {
		domain:         "personal"
		name:           "yerk"
		remote:         "git@github.com:salotz/yerk.git"
		defaultReplica: "main"
		tags: ["coding-tools", "go"]
	}
	project: #Project & catalogProject & {
		apiVersion: "yerk/v1alpha1"
		kind:       "Project"
	}
	catalog: #Catalog & {
		apiVersion: "yerk/v1alpha1"
		kind:       "Catalog"
		tags: ["coding-tools", "go", "context"]
		projects: [project]
	}
}
