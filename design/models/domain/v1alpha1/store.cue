package v1alpha1

// RFC 34 application-data vocabulary, as yerk catalog/wire types.
// Store: named collection. Repository: one location of that store.
// Resource (a dataset inside a store) is not modeled in v1.
//
// Ownership is nested (ADR 029): a store is defined on a domain, tag, or
// project. Same local name under two owners is two stores.
// Yerk replica remains a git checkout. Do not name repositories "replica".

// Catalog-local name (same charset as ADR 012 segments / tags).
#StoreName:      #IdentitySegment
#RepositoryName: #IdentitySegment

#StoreOwnerKind: "domain" | "tag" | "project"

// Who defines the store. id is a domain name, tag name, or project bare id.
#StoreOwner: {
	kind: "domain"
	id:   #ProjectDomain
} | {
	kind: "tag"
	id:   #Tag
} | {
	kind: "project"
	id:   #ProjectID
}

// RFC 34 #RepositoryLocation.kind
#RepositoryKind: "share" | "object-storage"

// Store selector URI: query on a project identity URI (not on #ProjectRef.uri).
// Selects a store that project sees (owned or inherited) by local name.
// Canonical query order: store, then repository.
_storeSelectorURIPattern: "\(_projectURIPattern)\\?store=\(_identityPattern)(&repository=\(_identityPattern))?"

#StoreSelectorURI: string & =~"^\(_storeSelectorURIPattern)$"

#StoreSelector: {
	#ProjectRef
	store:       #StoreName
	repository?: #RepositoryName
	selectorURI: #StoreSelectorURI
}

// One location of a store (catalog URL, plus optional host overlay fields).
#StoreRepository: {
	name: #RepositoryName
	kind: #RepositoryKind
	url:  string

	// Host overlay / effective resolve only (config.toml). Omit on catalog-only dumps.
	method?:   string
	endpoint?: string
	remote?:   string
}

// Store definition without a wire envelope (nested in Catalog, StoreList, StoreResolve).
#StoreSpec: {
	name:              #StoreName
	description?:      string
	defaultRepository: #RepositoryName
	repositories: [#StoreRepository, ...#StoreRepository]
	// Set on Store / StoreList / resolve dumps. Optional when nested under owner in catalog.
	owner?: #StoreOwner
}

// Catalog [domain.<name>] owned stores.
#DomainStores: {
	name: #ProjectDomain
	stores: [...#StoreSpec]
}

// Catalog [tag.<name>] owned stores (name must be in Catalog.tags).
#TagStores: {
	name: #Tag
	stores: [...#StoreSpec]
}

// config.toml overlay for one owned store (same nest as catalog, not top-level [stores]).
#HostStoreOverlay: {
	owner:              #StoreOwner
	name:               #StoreName
	defaultRepository?: #RepositoryName
	repositories?: [...#HostStoreRepositoryOverlay]
}

#HostStoreRepositoryOverlay: {
	name:      #RepositoryName
	url?:      string
	method?:   string
	endpoint?: string
	remote?:   string
}

#DomainURI: string & =~"^yerk-domain:\(_identityPattern)$"
#TagURI:    string & =~"^yerk-tag:\(_identityPattern)$"

#Domain: {
	#ResourceMeta
	kind: "Domain"
	uri:  #DomainURI
	name: #ProjectDomain
	stores?: [...#StoreSpec]
	projects?: [...#ProjectRef]
}

#TagResource: {
	#ResourceMeta
	kind: "Tag"
	uri:  #TagURI
	name: #Tag
	stores?: [...#StoreSpec]
	projects?: [...#ProjectRef]
}

// Wire resource: one store (`yerk store get`).
#Store: {
	#ResourceMeta
	kind: "Store"
	#StoreSpec
	owner: #StoreOwner
}

// Wire resource: every owned store after host overlay (`yerk store list`).
#StoreList: {
	#ResourceMeta
	kind: "StoreList"
	stores: [...#StoreSpec]
}

// Wire resource: stores a project sees, effective locators
// (`yerk project store resolve` / `yerk get` with store query).
#StoreResolve: {
	#ResourceMeta
	kind: "StoreResolve"
	#ProjectRef
	stores: [...#StoreSpec]
	// Set when the input named one store (query or positional).
	selectorURI?: #StoreSelectorURI
}

_examples: {
	repoLocal: #StoreRepository & {
		name: "local"
		kind: "share"
		url:  "~/.local/store/bimker/data"
	}
	storeSpec: #StoreSpec & {
		name:              "data"
		defaultRepository: "local"
		repositories: [repoLocal]
		owner: {
			kind: "project"
			id:   "personal/bimker"
		}
	}
	domainStores: #DomainStores & {
		name: "personal"
		stores: [{
			name:              "private"
			defaultRepository: "local"
			repositories: [{
				name: "local"
				kind: "share"
				url:  "~/.local/store/personal-private"
			}]
		}]
	}
	tagStores: #TagStores & {
		name: "mool"
		stores: [{
			name:              "dvc"
			defaultRepository: "local"
			repositories: [{
				name: "local"
				kind: "share"
				url:  "~/.local/store/mool-dvc"
			}]
		}]
	}
	hostOverlay: #HostStoreOverlay & {
		owner: {
			kind: "project"
			id:   "personal/bimker"
		}
		name:              "data"
		defaultRepository: "local"
		repositories: [{
			name:   "local"
			method: "file"
		}]
	}
	store: #Store & storeSpec & {
		apiVersion: "yerk/v1alpha1"
		kind:       "Store"
	}
	storeList: #StoreList & {
		apiVersion: "yerk/v1alpha1"
		kind:       "StoreList"
		stores: [storeSpec]
	}
	storeSelector: #StoreSelector & {
		domain:      "personal"
		name:        "bimker"
		store:       "data"
		selectorURI: "yerk://personal/bimker?store=data"
	}
	storeSelectorRepo: #StoreSelector & {
		domain:      "personal"
		name:        "bimker"
		store:       "data"
		repository:  "local"
		selectorURI: "yerk://personal/bimker?store=data&repository=local"
	}
	storeResolve: #StoreResolve & {
		apiVersion: "yerk/v1alpha1"
		kind:       "StoreResolve"
		domain:     "personal"
		name:       "bimker"
		stores: [storeSpec]
		selectorURI: "yerk://personal/bimker?store=data"
	}
}
