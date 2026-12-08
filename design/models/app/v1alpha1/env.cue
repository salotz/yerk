package v1alpha1

import (
	"salotz.info/unix/varsets/posix"
	rfc027 "salotz.info/rfcs/027_env-nexps:schemas"
	xdg "specifications.freedesktop.org/basedir:schemas"
)

// Tool-owned knobs (RFC 027 name form, YERK__ field style).
#ToolEnvVar: rfc027.#EnvName & =~"^YERK__[A-Z][A-Z0-9_]*$"

// Platform names yerk reads. Not product knobs.
#PlatformEnvVar: (xdg.#Var | posix.#Name) & (
			"XDG_CONFIG_HOME" | "XDG_STATE_HOME" | "HOME" | "PATH")

_examples: {
	tool:   #ToolEnvVar & "YERK__CONFIG_DIR"
	xdgCfg: #PlatformEnvVar & "XDG_CONFIG_HOME"
	home:   #PlatformEnvVar & "HOME"
}
