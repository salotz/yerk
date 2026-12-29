package v1alpha1

// RFC 34 application-data vocabulary, as yerk catalog/wire types.
// Store: named collection. Repository: one location of that store.
// Resource (a dataset inside a store) is not modeled in v1.
//
// Yerk replica remains a git checkout. Do not name repositories "replica".

// Catalog-local name (same charset as ADR 012 segments / tags).
#StoreName:      #IdentitySegment
#RepositoryName: #IdentitySegment

// RFC 34 #RepositoryLocation.kind
#RepositoryKind: "share" | "object-storage"

// Store selector URI: query on a project identity URI (not on #ProjectRef.uri).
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
}

// Domain → store names (catalog [domain.<name>]).
#DomainStoreBinding: {
	name: #ProjectDomain
	stores: [#StoreName, ...#StoreName]
}

// Declared tag → store names (catalog [tag.<name>]; tag must be in Catalog.tags).
#TagStoreBinding: {
	name: #Tag
	stores: [#StoreName, ...#StoreName]
}

// config.toml overlay for one store (same table path as catalog [stores.<name>]).
#HostStoreOverlay: {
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

// Wire resource: one store (`yerk store get`).
#Store: {
	#ResourceMeta
	kind: "Store"
	#StoreSpec
}

// Wire resource: every catalog store after host overlay (`yerk store list`).
#StoreList: {
	#ResourceMeta
	kind: "StoreList"
	stores: [...#StoreSpec]
}

// Wire resource: stores bound to one project, effective locators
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
	repoTigris: #StoreRepository & {
		name: "tigris"
		kind: "object-storage"
		url:  "s3://salotz-personal-sidecar"
	}
	repoLaptop: #StoreRepository & {
		name:   "laptop"
		kind:   "share"
		url:    "~/.local/store/personal-sidecar"
		method: "file"
	}
	storeSpec: #StoreSpec & {
		name:              "personal-sidecar"
		defaultRepository: "tigris"
		repositories: [repoTigris, repoLaptop]
	}
	domainBinding: #DomainStoreBinding & {
		name: "personal"
		stores: ["personal-sidecar"]
	}
	tagBinding: #TagStoreBinding & {
		name: "mool"
		stores: ["mool-dvc"]
	}
	hostOverlay: #HostStoreOverlay & {
		name:              "personal-sidecar"
		defaultRepository: "laptop"
		repositories: [{
			name:     "tigris"
			method:   "rclone"
			endpoint: "https://t3.storage.dev"
			remote:   "tigris"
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
		name:        "wepy"
		store:       "personal-sidecar"
		selectorURI: "yerk://personal/wepy?store=personal-sidecar"
	}
	storeSelectorRepo: #StoreSelector & {
		domain:      "personal"
		name:        "wepy"
		store:       "personal-sidecar"
		repository:  "tigris"
		selectorURI: "yerk://personal/wepy?store=personal-sidecar&repository=tigris"
	}
	storeResolve: #StoreResolve & {
		apiVersion: "yerk/v1alpha1"
		kind:       "StoreResolve"
		domain:     "personal"
		name:       "wepy"
		stores: [storeSpec]
		selectorURI: "yerk://personal/wepy?store=personal-sidecar"
	}
}
