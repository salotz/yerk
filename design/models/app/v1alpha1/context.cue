package v1alpha1

import (
	"salotz.info/unix/envvar"
	"salotz.info/unix/path"
	domain "salotz.info/yerk/domspec/domain/v1alpha1"
)

// Binary stamp. Not RFC 002 #Version: untagged builds use "0.0.0-dev".
#ProductVersion: string

#CommandName: string

// DirContext: path matched a project workspace or a replica root.
#DirMatch: "project" | "replica"

// Live process environment dump for `yerk envvars` (ADR 005/019).
#EnvVars: {
	#ResourceMeta
	kind: "EnvVars"
	vars: [...#EnvVarValue]
}

#EnvVarValue: {
	name:   envvar.#Name
	value?: string
	set:    bool
	extra?: bool
}

// Tool-wide agent dump (ADR 017): vocabulary, commands, host paths.
#ToolContext: {
	#ResourceMeta
	kind: "ToolContext"

	version?: #ProductVersion
	vocabulary?: [...#ContextTerm]
	commands?: [...#ContextCommand]
	paths: #ToolContextPaths
	envPrimary?: [...envvar.#Name]
	howTo?: [...string]
	notes?: [...string]
}

#ContextTerm: {
	term: string
	def:  string
}

#ContextCommand: {
	name: #CommandName
	role: string
}

#ToolContextPaths: {
	configDir?:   path.#AbsUnixPath
	configFile?:  path.#AbsUnixPath
	catalogFile?: path.#AbsUnixPath
	stateDir?:    path.#AbsUnixPath
}

// Directory-scoped agent dump (ADR 017): lookup embeddings, not a third
// placement document. Style/bound/warnings live on
// project.workspace.placement / replica.workspace.placement.
#DirContext: {
	#ResourceMeta
	kind: "DirContext"

	// Absolute path that was resolved (current working directory or argument).
	path: path.#AbsUnixPath

	matched?: #DirMatch

	project?: domain.#ProjectInfo
	replica?: domain.#ReplicaInfo

	liveReplicas?: [...domain.#ReplicaName]
	notes?: [...string]
}

_examples: {
	productVersion: #ProductVersion & "0.0.0-dev"
	commandName:    #CommandName & "status"
	dirMatch:       #DirMatch & "replica"
	envVarValue: #EnvVarValue & {
		name:  "YERK__CONFIG_DIR"
		value: "/home/salotz/.config/yerk"
		set:   true
	}
	envVars: #EnvVars & {
		apiVersion: "yerk/v1alpha1"
		kind:       "EnvVars"
		vars: [
			envVarValue,
			{
				name: "http_proxy"
				set:  false
			},
			{
				name:  "YERK__WORKSPACE_STYLE"
				set:   true
				extra: true
			},
		]
	}
	contextTerm: #ContextTerm & {
		term: "replica"
		def:  "One checkout under a project workspace"
	}
	contextCommand: #ContextCommand & {
		name: "status"
		role: "presence + change"
	}
	toolContextPaths: #ToolContextPaths & {
		configDir:   "/home/salotz/.config/yerk"
		configFile:  "/home/salotz/.config/yerk/config.toml"
		catalogFile: "/home/salotz/.config/yerk/catalog.toml"
		stateDir:    "/home/salotz/.local/state/yerk"
	}
	toolContext: #ToolContext & {
		apiVersion: "yerk/v1alpha1"
		kind:       "ToolContext"
		version:    "0.0.0-dev"
		vocabulary: [contextTerm]
		commands: [contextCommand]
		paths: toolContextPaths
		envPrimary: ["YERK__CONFIG_DIR", "YERK__CATALOG"]
		howTo: ["Register projects by editing catalog.toml"]
		notes: ["Identity is not a filesystem path"]
	}
	dirContext: #DirContext & {
		apiVersion: "yerk/v1alpha1"
		kind:       "DirContext"
		path:       "/home/salotz/tree/personal/devel/yerk/main"
		matched:    "replica"
		project: {
			apiVersion: "yerk/v1alpha1"
			kind:       "ProjectInfo"
			domain:     "personal"
			name:       "yerk"
			workspace: {
				path:     "/home/salotz/tree/personal/devel/yerk"
				presence: "present"
				placement: {
					style: "workspace-dir"
					bound: true
				}
			}
		}
		replica: {
			apiVersion: "yerk/v1alpha1"
			kind:       "ReplicaInfo"
			domain:     "personal"
			name:       "yerk"
			replica:    "main"
			path:       "/home/salotz/tree/personal/devel/yerk/main"
			presence:   "present"
			workspace: {
				path: "/home/salotz/tree/personal/devel/yerk"
				placement: {
					style: "workspace-dir"
					bound: true
				}
			}
		}
		liveReplicas: ["main"]
		notes: ["cwd is a replica checkout"]
	}
}
