package v1alpha1

import "salotz.info/unix/path"

// Host/tool config dump for `config show` (ADR 019).
// Distinct from ConfigResolve (per-project placement stack).
#ToolConfig: {
	#ResourceMeta
	kind: "ToolConfig"

	// Resolved config.toml path.
	file?: path.#AbsUnixPath

	// Dump of the [workspace] table (default style). Not #Workspace.
	workspaceDefaults?: #HostWorkspaceDefaults

	// Optional domain-name → root map (stable name order).
	domains?: [...#ToolConfigDomain]

	// Optional host-local placement rows (stable ID order).
	projects?: [...#HostProjectBinding]

	// Optional overlays of owned catalog stores (URL / method / default repository).
	stores?: [...#HostStoreOverlay]

	stateDir?: path.#AbsUnixPath
}

// Default workspace style from host config.toml [workspace].
#HostWorkspaceDefaults: {
	style?: #WorkspaceStyle
}

// One [domains] entry.
#ToolConfigDomain: {
	name:          #ProjectDomain
	path:          path.#HostPath
	pathExpanded?: path.#AbsUnixPath
}

// One host [[projects]] row (path/style overrides, not a catalog Project).
#HostProjectBinding: {
	#ProjectRef
	path?:           path.#HostPath
	pathExpanded?:   path.#AbsUnixPath
	workspaceStyle?: #WorkspaceStyle
	style?:          #StyleSpecification
}

// One layer in a config resolve dump.
#ConfigResolveContribution: {
	order:   int
	layer:   #PlacementLayer
	path?:   path.#AbsUnixPath
	key:     #PlacementKey
	value?:  #PlacementValue
	applies: bool
	note?:   string
}

// Target-scoped placement contribution report (`config resolve`).
// Resulting path/style/bound live on workspace; contributions are the why.
#ConfigResolve: {
	#ResourceMeta
	kind: "ConfigResolve"
	#ProjectRef

	target?: #ProjectSelector
	anchor?: path.#AbsUnixPath
	workspace: #Workspace & {
		placement: #PlacementInfo
	}
	files?: [...path.#AbsUnixPath]
	contributions: [...#ConfigResolveContribution]
}

_examples: {
	workspaceDefaults: #HostWorkspaceDefaults & {
		style: "workspace-dir"
	}
	toolConfigDomain: #ToolConfigDomain & {
		name:         "personal"
		path:         "~/tree/personal/devel"
		pathExpanded: "/home/salotz/tree/personal/devel"
	}
	hostProjectBinding: #HostProjectBinding & {
		domain:         "personal"
		name:           "bimker"
		path:           "~/tree/personal/devel/bimker"
		pathExpanded:   "/home/salotz/tree/personal/devel/bimker"
		workspaceStyle: "name-tags"
		style: {
			style:      "name-tags"
			mainDir:    "~/.bimker"
			replicaDir: "~/tree/personal/devel/bimker"
		}
	}
	toolConfig: #ToolConfig & {
		apiVersion:        "yerk/v1alpha1"
		kind:              "ToolConfig"
		file:              "/home/salotz/.config/yerk/config.toml"
		workspaceDefaults: workspaceDefaults
		domains: [toolConfigDomain]
		projects: [hostProjectBinding]
		stateDir: "/home/salotz/.local/state/yerk"
	}
	configResolveContribution: #ConfigResolveContribution & {
		order:   1
		layer:   "built-in"
		key:     "workspaceStyle"
		value:   "workspace-dir"
		applies: true
		note:    "default style"
	}
	configResolve: #ConfigResolve & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ConfigResolve"
		domain:     "personal"
		name:       "yerk"
		target:     "personal/yerk"
		anchor:     "/home/salotz/tree/personal/devel/yerk"
		workspace: {
			path: "/home/salotz/tree/personal/devel/yerk"
			placement: {
				style: "workspace-dir"
				bound: true
			}
		}
		files: [
			"/home/salotz/.config/yerk/config.toml",
			"/home/salotz/.local/state/yerk/projects/personal/yerk/state.json",
		]
		contributions: [
			configResolveContribution,
			{
				order:   2
				layer:   "host-config"
				path:    "/home/salotz/.config/yerk/config.toml"
				key:     "workspaceStyle"
				value:   "workspace-dir"
				applies: true
			},
			{
				order:   3
				layer:   "state"
				path:    "/home/salotz/.local/state/yerk/projects/personal/yerk/state.json"
				key:     "workspaceStyle"
				value:   "workspace-dir"
				applies: true
			},
		]
	}
}
