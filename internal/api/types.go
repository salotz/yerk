package api

// APIVersion is the version string stamped on resources in this package.
// RFC 039 generation 1 alpha (CUE domain/app v1alpha1). No compatibility promise.
const APIVersion = "yerk/v1alpha1"

// VCS names for discriminated Head / Change objects.
const (
	VCSGit   = "git"
	VCSPijul = "pijul"
)

// Kind names for TypeMeta-style Kind fields.
const (
	KindCatalog        = "Catalog"
	KindProject        = "Project"
	KindProjectStatus  = "ProjectStatus"
	KindReplicaStatus  = "ReplicaStatus"
	KindProjectInfo    = "ProjectInfo"
	KindReplicaInfo    = "ReplicaInfo"
	KindConfigResolve  = "ConfigResolve"
	KindToolConfig     = "ToolConfig"
	KindToolContext    = "ToolContext"
	KindDirContext     = "DirContext"
	KindEnvVars        = "EnvVars"
	KindLocationIndex  = "LocationIndex"
	KindSubprojectInfo = "SubprojectInfo"
	KindStore          = "Store"
	KindStoreList      = "StoreList"
	KindStoreResolve   = "StoreResolve"
	KindDomain         = "Domain"
	KindTag            = "Tag"
)

// Presence is on-disk presence of an expected path (replica checkout or
// workspace directory).
type Presence string

const (
	// PresenceMissing: expected path does not exist.
	PresenceMissing Presence = "missing"
	// PresencePresent: path exists and is usable for its role (git checkout
	// for replicas; directory for workspaces).
	PresencePresent Presence = "present"
	// PresenceInvalid: path exists but is not usable for its role.
	PresenceInvalid Presence = "invalid"
)

// ProjectRef is canonical project identity. URI is yerk://domain/name.
type ProjectRef struct {
	URI    string `json:"uri"`
	Domain string `json:"domain"`
	Name   string `json:"name"`
}

// ReplicaRef is canonical replica identity. URI is yerk://domain/name/replica.
// Catalog project name is Name (not a "project" field).
type ReplicaRef struct {
	URI     string `json:"uri"`
	Domain  string `json:"domain"`
	Name    string `json:"name"`
	Replica string `json:"replica"`
}

// CatalogProject is a catalog row without a wire envelope: identity + VCS metadata.
// Host workspace paths live in tool config [[projects]] (ADR 014), not here.
type CatalogProject struct {
	ProjectRef
	// Remote is the primary git remote URI (or path).
	Remote string `json:"remote,omitempty"`
	// DefaultReplica overrides remote HEAD when set (main replica name).
	DefaultReplica string `json:"defaultReplica,omitempty"`
	// Tags are bulk-select labels (members of Catalog.Tags).
	Tags []string `json:"tags,omitempty"`
	// Stores are project-owned catalog definitions (no overlay, no inherited).
	Stores []StoreSpec `json:"stores,omitempty"`
}

// Project is a catalog registry resource: identity and VCS metadata.
type Project struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	CatalogProject
}

// Catalog is the host registry: closed tag vocabulary plus projects.
type Catalog struct {
	APIVersion string    `json:"apiVersion"`
	Kind       string    `json:"kind"`
	Tags       []string  `json:"tags,omitempty"`
	Projects   []Project `json:"projects"`
}

// PlacementInfo is the effective placement snapshot (ADR 013/015).
// Why this style won is ConfigResolve.Contributions, not a sources list here.
type PlacementInfo struct {
	Style    string   `json:"style"`
	Bound    bool     `json:"bound"`
	Warnings []string `json:"warnings,omitempty"`
}

// Workspace is the project workspace directory on this host (not a git checkout).
type Workspace struct {
	Path      string         `json:"path"`
	Presence  Presence       `json:"presence,omitempty"`
	Placement *PlacementInfo `json:"placement,omitempty"`
}

// Checkout is a replica path plus presence.
type Checkout struct {
	Path     string   `json:"path"`
	Presence Presence `json:"presence"`
}

// Head is an observed VCS pointer (not replica identity). Runtime is git
// (ADR 020); Channel is the pijul schema arm only.
type Head struct {
	VCS     string `json:"vcs"`
	Branch  string `json:"branch,omitempty"`
	Channel string `json:"channel,omitempty"`
}

// Change is a git probe of a present checkout (not a display string).
// Omit on ReplicaObservation when not probed. clean is derived:
// !Dirty && !Untracked && Error == "".
type Change struct {
	VCS         string `json:"vcs"`
	Dirty       bool   `json:"dirty"`
	Untracked   bool   `json:"untracked"`
	Ahead       *int   `json:"ahead,omitempty"`
	Behind      *int   `json:"behind,omitempty"`
	NoUpstream  bool   `json:"noUpstream,omitempty"`
	SyncUnknown bool   `json:"syncUnknown,omitempty"`
	Error       string `json:"error,omitempty"`
}

// Replica is one checkout on this host (no git probe).
type Replica struct {
	ReplicaRef
	Checkout
	Remote string   `json:"remote,omitempty"`
	Tags   []string `json:"tags,omitempty"`
}

// ReplicaObservation is a git probe of a present checkout (status only).
type ReplicaObservation struct {
	Change *Change `json:"change,omitempty"`
	Head   *Head   `json:"head,omitempty"`
}

// ObservedReplica is Replica plus observation. Status rows; not get/lookup.
// Fields are flattened (do not embed type Replica: that name shadows ReplicaRef.Replica).
type ObservedReplica struct {
	ReplicaRef
	Checkout
	Remote string   `json:"remote,omitempty"`
	Tags   []string `json:"tags,omitempty"`
	ReplicaObservation
}

// ReplicaStatus is observed state for one replica checkout on this host.
type ReplicaStatus struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	ObservedReplica
}

// ProjectInfo is a single-project read model for get/lookup (ADR 015).
type ProjectInfo struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	CatalogProject
	Workspace   Workspace `json:"workspace"`
	MatchedPath string    `json:"matchedPath,omitempty"`
	// Stores on ProjectInfo are effective (union + overlay), not owned-only defs.
}

// ReplicaInfo is a single-replica read model for get/lookup (ADR 015). Cheap: no change/head.
type ReplicaInfo struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	ReplicaRef
	Checkout
	Remote      string     `json:"remote,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
	Workspace   *Workspace `json:"workspace,omitempty"`
	MatchedPath string     `json:"matchedPath,omitempty"`
}

// StyleSpec is workspace style name plus optional path parameters (ADR 018).
// Product view of config.StyleSpec; not the TOML decoder.
type StyleSpec struct {
	Style      string `json:"style,omitempty"`
	MainDir    string `json:"mainDir,omitempty"`
	ReplicaDir string `json:"replicaDir,omitempty"`
}

// ToolConfig is the host/tool config dump for `config show` (ADR 019).
// Distinct from ConfigResolve (per-project placement stack).
type ToolConfig struct {
	APIVersion        string                 `json:"apiVersion"`
	Kind              string                 `json:"kind"`
	File              string                 `json:"file,omitempty"`
	WorkspaceDefaults *HostWorkspaceDefaults `json:"workspaceDefaults,omitempty"`
	Domains           []ToolConfigDomain     `json:"domains,omitempty"`
	Projects          []HostProjectBinding   `json:"projects,omitempty"`
	StateDir          string                 `json:"stateDir,omitempty"`
}

// HostWorkspaceDefaults is the dump of config.toml [workspace] (style only).
type HostWorkspaceDefaults struct {
	Style string `json:"style,omitempty"`
}

// ToolConfigDomain is one [domains] entry.
type ToolConfigDomain struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	PathExpanded string `json:"pathExpanded,omitempty"`
}

// HostProjectBinding is one host [[projects]] row (paths, not catalog identity).
type HostProjectBinding struct {
	ProjectRef
	Path           string     `json:"path,omitempty"`
	PathExpanded   string     `json:"pathExpanded,omitempty"`
	WorkspaceStyle string     `json:"workspaceStyle,omitempty"`
	Style          *StyleSpec `json:"style,omitempty"`
}

// EnvVars is the live process environment dump for `yerk envvars` (ADR 005/019).
type EnvVars struct {
	APIVersion string        `json:"apiVersion"`
	Kind       string        `json:"kind"`
	Vars       []EnvVarValue `json:"vars"`
}

// EnvVarValue is one live environment entry.
type EnvVarValue struct {
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
	Set   bool   `json:"set"`
	Extra bool   `json:"extra,omitempty"`
}

// ConfigResolveContribution is one layer in a config resolve dump.
type ConfigResolveContribution struct {
	Order   int    `json:"order"`
	Layer   string `json:"layer"`
	Path    string `json:"path,omitempty"`
	Key     string `json:"key"`
	Value   string `json:"value,omitempty"`
	Applies bool   `json:"applies"`
	Note    string `json:"note,omitempty"`
}

// ConfigResolve is the target-scoped placement contribution report (config resolve).
// Resulting path/style/bound live on Workspace; Contributions are the why.
type ConfigResolve struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	ProjectRef
	Target        string                      `json:"target,omitempty"`
	Anchor        string                      `json:"anchor,omitempty"`
	Workspace     Workspace                   `json:"workspace"`
	Files         []string                    `json:"files,omitempty"`
	Contributions []ConfigResolveContribution `json:"contributions"`
}

// ToolContext is a tool-wide agent dump (ADR 017): vocabulary, commands, host paths.
type ToolContext struct {
	APIVersion string           `json:"apiVersion"`
	Kind       string           `json:"kind"`
	Version    string           `json:"version,omitempty"`
	Vocabulary []ContextTerm    `json:"vocabulary,omitempty"`
	Commands   []ContextCommand `json:"commands,omitempty"`
	Paths      ToolContextPaths `json:"paths"`
	EnvPrimary []string         `json:"envPrimary,omitempty"`
	HowTo      []string         `json:"howTo,omitempty"`
	Notes      []string         `json:"notes,omitempty"`
}

// ContextTerm is one vocabulary entry.
type ContextTerm struct {
	Term string `json:"term"`
	Def  string `json:"def"`
}

// ContextCommand is one command map row.
type ContextCommand struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

// ToolContextPaths holds resolved XDG / config locations for this process.
type ToolContextPaths struct {
	ConfigDir   string `json:"configDir,omitempty"`
	ConfigFile  string `json:"configFile,omitempty"`
	CatalogFile string `json:"catalogFile,omitempty"`
	StateDir    string `json:"stateDir,omitempty"`
}

// DirContext is a directory-scoped agent dump (ADR 017): lookup embeddings.
// Style/bound/warnings live on project.workspace.placement / replica.workspace.placement.
type DirContext struct {
	APIVersion   string       `json:"apiVersion"`
	Kind         string       `json:"kind"`
	Path         string       `json:"path"`
	Matched      string       `json:"matched,omitempty"`
	Project      *ProjectInfo `json:"project,omitempty"`
	Replica      *ReplicaInfo `json:"replica,omitempty"`
	LiveReplicas []string     `json:"liveReplicas,omitempty"`
	Notes        []string     `json:"notes,omitempty"`
}

// LocationIndex is a one-process URI↔path dump (ADR 025).
// Projects are catalog workspaces; replicas are live checkouts only (no missing default).
// Reuses ProjectInfo / ReplicaInfo; matchedPath is omitted.
// Subprojects are in-replica sentinel roots (ADR 026 nested identity).
type LocationIndex struct {
	APIVersion  string           `json:"apiVersion"`
	Kind        string           `json:"kind"`
	Projects    []ProjectInfo    `json:"projects"`
	Replicas    []ReplicaInfo    `json:"replicas"`
	Subprojects []SubprojectInfo `json:"subprojects,omitempty"`
}

// SubprojectRef is canonical subproject identity (ADR 026).
// URI is yerk://domain/name/replica/subproject. Catalog project is Name.
type SubprojectRef struct {
	URI        string `json:"uri"`
	Domain     string `json:"domain"`
	Name       string `json:"name"`
	Replica    string `json:"replica"`
	Subproject string `json:"subproject"`
}

// SubprojectInfo is one in-replica subproject root (get/lookup/path index).
type SubprojectInfo struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	SubprojectRef
	Checkout
	Workspace   *Workspace `json:"workspace,omitempty"`
	MatchedPath string     `json:"matchedPath,omitempty"`
}

// ProjectStatus is a project-scoped status view (catalog + workspace + replica observations).
// Presence/change rollups are printer-only (not fields).
type ProjectStatus struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	CatalogProject
	Workspace Workspace         `json:"workspace"`
	Replicas  []ObservedReplica `json:"replicas,omitempty"`
}

// StoreRepository is one location of a store after host overlay (ADR 029).
type StoreRepository struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	URL      string `json:"url"`
	Method   string `json:"method,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
	Remote   string `json:"remote,omitempty"`
}

// StoreOwner is who defines a store (ADR 029).
type StoreOwner struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

// StoreSpec is a store definition without a wire envelope.
type StoreSpec struct {
	Name              string            `json:"name"`
	Description       string            `json:"description,omitempty"`
	DefaultRepository string            `json:"defaultRepository"`
	Repositories      []StoreRepository `json:"repositories"`
	Owner             *StoreOwner       `json:"owner,omitempty"`
}

// Store is one catalog store after overlay (`yerk store get`).
type Store struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	StoreSpec
}

// StoreList is every named store after overlay (`yerk store list`).
type StoreList struct {
	APIVersion string      `json:"apiVersion"`
	Kind       string      `json:"kind"`
	Stores     []StoreSpec `json:"stores"`
}

// StoreResolve is stores bound to one project (`yerk project store resolve` / get ?store=).
type StoreResolve struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	ProjectRef
	Stores      []StoreSpec `json:"stores"`
	SelectorURI string      `json:"selectorURI,omitempty"`
}

// Domain is a catalog domain vocabulary resource (`yerk get domain:personal`).
type Domain struct {
	APIVersion string       `json:"apiVersion"`
	Kind       string       `json:"kind"`
	URI        string       `json:"uri"`
	Name       string       `json:"name"`
	Stores     []StoreSpec  `json:"stores,omitempty"`
	Projects   []ProjectRef `json:"projects,omitempty"`
}

// Tag is a catalog tag vocabulary resource (`yerk get tag:mool`).
type Tag struct {
	APIVersion string       `json:"apiVersion"`
	Kind       string       `json:"kind"`
	URI        string       `json:"uri"`
	Name       string       `json:"name"`
	Stores     []StoreSpec  `json:"stores,omitempty"`
	Projects   []ProjectRef `json:"projects,omitempty"`
}
