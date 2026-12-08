package v1alpha1

// On-disk presence of an expected path (replica checkout or workspace dir).
#Presence: "missing" | "present" | "invalid"

// Workspace layout style (ADR 013/018).
#WorkspaceStyle: "workspace-dir" | "project-dir" | "name-tags"

// ADR 012 identifier segment (regex fragment, no anchors).
_identityPattern: "[A-Za-z0-9._-]+"

#IdentitySegment: string & =~"^\(_identityPattern)$"

#ProjectDomain: #IdentitySegment
#ProjectName:   #IdentitySegment
#ReplicaName:   #IdentitySegment

// Closed-vocabulary member (ADR 010). Same charset as identifier segments.
#Tag: #IdentitySegment

// Canonical URIs (ADR 012). Not url.#AbsoluteURL: scheme and segments are product grammar.
_projectURIPattern: "yerk://\(_identityPattern)/\(_identityPattern)"
_replicaURIPattern: "\(_projectURIPattern)/\(_identityPattern)"

#ProjectURI: string & =~"^\(_projectURIPattern)$"
#ReplicaURI: string & =~"^\(_replicaURIPattern)$"
#YerkURI:    #ProjectURI | #ReplicaURI

// Bare IDs (no scheme).
_projectIDPattern: "\(_identityPattern)/\(_identityPattern)"
_replicaIDPattern: "\(_projectIDPattern)/\(_identityPattern)"

#ProjectID: string & =~"^\(_projectIDPattern)$"
#ReplicaID: string & =~"^\(_replicaIDPattern)$"

// Canonical project identity. URI is determined by domain + name.
#ProjectRef: {
	domain: #ProjectDomain
	name:   #ProjectName
	uri:    #ProjectURI & "yerk://\(domain)/\(name)"
}

// Canonical replica identity. Does not embed #ProjectRef: uri would clash
// (project URI vs replica URI). Same domain + name fields as #ProjectRef.
#ReplicaRef: {
	domain:  #ProjectDomain
	name:    #ProjectName
	replica: #ReplicaName
	uri:     #ReplicaURI & "yerk://\(domain)/\(name)/\(replica)"
}

// CLI/input forms that denote a project (ADR 012). Not a filesystem path.
#ProjectSelector: #ProjectName | #ProjectID | #ProjectURI

// Placement merge layer id (ADR 013).
#PlacementLayer:
	"built-in" |
	"host-config" |
	"dir-local" |
	"catalog" |
	"env" |
	"host-project" |
	"state" |
	"cli"

// Placement key considered in a config-resolve contribution (v1).
#PlacementKey: "workspaceStyle"

#PlacementValue: string

_examples: {
	domain:  #ProjectDomain & "personal"
	name:    #ProjectName & "yerk"
	replica: #ReplicaName & "main"
	tag:     #Tag & "devel"
	uri:     #ProjectURI & "yerk://personal/yerk"
	ruri:    #ReplicaURI & "yerk://personal/yerk/main"
	pid:     #ProjectID & "personal/yerk"
	rid:     #ReplicaID & "personal/yerk/main"
	projectRef: #ProjectRef & {
		domain: "personal"
		name:   "yerk"
	}
	replicaRef: #ReplicaRef & {
		domain:  "personal"
		name:    "yerk"
		replica: "main"
	}
	selectorName:    #ProjectSelector & "yerk"
	selectorID:      #ProjectSelector & "personal/yerk"
	selectorURI:     #ProjectSelector & "yerk://personal/yerk"
	style:           #WorkspaceStyle & "name-tags"
	presence:        #Presence & "present"
	missingPresence: #Presence & "missing"
	invalidPresence: #Presence & "invalid"
	yerkURI:         #YerkURI & "yerk://personal/yerk"
	placementLayer:  #PlacementLayer & "state"
	placementKey:    #PlacementKey & "workspaceStyle"
	placementValue:  #PlacementValue & "workspace-dir"
}
