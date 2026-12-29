# Domain models (CUE)

Informal, language-neutral **product types** for yerk. Go in `internal/api`
is still hand-written; nothing here generates code.

These files started as a translation of `internal/api` kinds. Identity and
host facets are now fragments (`#ProjectRef`, `#CatalogProject`, `#Workspace`,
`#Checkout`, `#Head`, `#Change`, `#Replica`); Info / Status are thin envelopes
around those. File schema (`internal/config` TOML) is out of scope.

Functions and traces come later.

## Layout

- `cue.mod/`: CUE module `salotz.info/yerk/domspec`
- `cue.mod/module.cue`: pins `salotz.info/{git,std,unix,url}`, RFC 027/033/039, XDG basedir, PRJ Spec (RFC 027 transitive)
- `cue.mod/local-module.cue`: gitignored replaces into RFCs `external/` and `rfcs/`

Two packages, same generation `yerk/v1alpha1` (RFC 039 alpha; no compatibility
promise). Package clause is `v1alpha1` in each directory.

**`domain/v1alpha1/`** — catalog and host resource schemas:

- `meta.cue`: wire envelope (`#APIVersion`, `#Kind`, `#ResourceMeta`)
- `core.cue`: identity scalars, `#ProjectRef` / `#ReplicaRef`, `#ProjectSelector`, `#ProjectLifecycle` / `#ReplicaLifecycle` (ADR 027)
- `common.cue`: generic helpers (`#Warning`)
- `catalog.cue`: `#CatalogProject`, `Project`, `Catalog`
- `placement.cue`: `#PlacementInfo`, `#Workspace`, `#Checkout`, style spec
- `head.cue`: `#Head` (`#GitHead` | `#PijulHead`)
- `change.cue`: `#Change` (`#GitChange` today)
- `info.cue`: `#Replica`, `ProjectInfo`, `ReplicaInfo`, `LocationIndex`
- `status.cue`: `#ReplicaObservation`, `#ObservedReplica`, `ReplicaStatus`, `ProjectStatus`
- `config.cue`: `#ToolConfig` (`#HostWorkspaceDefaults`, `#HostProjectBinding`), `ConfigResolve`
- `layout.cue`: on-disk layouts (RFC 033 dirshape)
- `resources.cue`: `#Resource` tagged union of domain kinds

**`app/v1alpha1/`** — process dumps (`yerk envvars`, `yerk context`). Imports
domain; does not widen domain `#Kind`. Kind strings are unchanged.

- `meta.cue`: dump envelope (`#Kind`, `#ResourceMeta`; `apiVersion` is `domain.#APIVersion`)
- `env.cue`: `#ToolEnvVar`, `#PlatformEnvVar`
- `context.cue`: `EnvVars`, `ToolContext`, `DirContext`

`DirContext` is path + match + `ProjectInfo`/`ReplicaInfo` (+ optional
`liveReplicas`). Placement is not copied at the top level; it lives on
`workspace.placement`.

Field names match JSON (`defaultReplica`, not `DefaultReplica`).

## Identity

`#ProjectRef` and `#ReplicaRef` are the composed identity fragments.
`domain` and `name` are required. `uri` is determined by those fields
(`yerk://<domain>/<name>` / `…/<replica>`): a mismatched URI does not unify.

`#ReplicaRef` does not embed `#ProjectRef` because `uri` would clash
(project URI vs replica URI). Both use the same `domain` + `name` fields.

Replica wire views use `name` for the catalog project name (not `project`).
The replica distinguisher is not a VCS branch or channel.

## Facets

| Fragment | Role |
|---|---|
| `#CatalogProject` | desired catalog row (`#ProjectRef` + remote + defaultReplica name + tags) |
| `#Workspace` | host project directory (`path`, optional `presence`, optional `#PlacementInfo`) |
| `#Checkout` | replica path + presence |
| `#Head` | observed VCS pointer (`#GitHead` \| `#PijulHead`); not replica identity |
| `#Change` | git probe flags (`#GitChange`); not the table string |
| `#Replica` | `#ReplicaRef` + `#Checkout` + optional remote/tags (no probe) |
| `#ReplicaObservation` | `change` + `head` (status only) |
| `#ObservedReplica` | `#Replica` + `#ReplicaObservation` |

`#Head` is a discriminated union (`vcs`). Git uses `branch`; pijul uses
`channel`. Runtime is git (ADR 020). The pijul arm is a schema door only —
no adapter, no CLI.

`#Change` is `#GitChange` today (`dirty`, `untracked`, optional `ahead` /
`behind` / `noUpstream` / `syncUnknown` / `error`). `clean` is derived
(`!dirty && !untracked` and no `error`). Omit `change` when not probed —
no `"-"` sentinel. A second VCS arm can join later; do not invent pijul
change flags yet.

Get/lookup use `#Replica` (no `change`/`head`). Status uses
`#ObservedReplica`. `#ReplicaInfo` is a closed definition, so probe fields
do not unify there.

Wire views embed those:

- `Project` = envelope + `#CatalogProject` (optional extra `stores` names)
- `Catalog` may list `#StoreSpec` plus `domainStores` / `tagStores` bindings
- `Store` = envelope + `#StoreSpec`; `StoreList` / `StoreResolve` are list and per-project resolve dumps
- `#StoreSelectorURI` is a query on a project identity URI (`?store=` / `&repository=`); `#ProjectRef.uri` stays query-free
- `ProjectInfo` = envelope + `#CatalogProject` + `#Workspace`
- `ReplicaInfo` = envelope + `#Replica` + optional owning `#Workspace`
- `ReplicaStatus` = envelope + `#ObservedReplica`
- `ProjectStatus` = envelope + `#CatalogProject` + `#Workspace` + `[...#ObservedReplica]`

`#ReplicaSummary` and `#ProjectOverall` are gone. Rollups (all-present,
counts, mashed change) are printer-only. `ProjectStatus.defaultReplica` is
the catalog **name**; the snapshot is the matching row in `replicas`
(include default even if missing). Replica list items are `#ObservedReplica`
fragments, not `ReplicaStatus` resources.

`ProjectInfo.workspace` and `ConfigResolve.workspace` are `#Workspace`
(path + optional presence + `#PlacementInfo`). `ToolConfig` uses
`workspaceDefaults` (`#HostWorkspaceDefaults`, style only) so the JSON key
does not collide. Host `[[projects]]` rows are `#HostProjectBinding`, not
`#Project`.

`#PlacementInfo` is `style` + `bound` + optional `warnings`. The merge
trail is `ConfigResolve.contributions` only (no `sources` on the snapshot).

`#ProjectSelector` is CLI/input (short name | bare id | project URI), not a
path. `#ConfigResolve.target` uses it.

Go `internal/api` stamps `apiVersion: yerk/v1alpha1` and matches these
fragments (hand-written; still not generated from CUE).

## External and RFC types

Reuse rather than re-encode. Product grammar stays here.

| Product type | Source |
|--------------|--------|
| `#APIVersion`, `#APIVersionIdentity` | RFC 039 `#APIVersion` / `#APIVersionStruct`, pinned to `yerk/v1alpha1` |
| `#GitHead.branch` | `salotz.info/git/refs` `#BranchName` (optional; omitted if detached) |
| `#ToolEnvVar` (app) | RFC 027 `#EnvName` constrained to `YERK__*` |
| `#PlatformEnvVar` (app) | XDG `#Var` ∪ POSIX `#Name`, closed to names yerk reads |
| host/dir-local/workspace-dir layouts | RFC 033 `#LayoutSpec` |

Do not re-export unix/git types. Call sites import them:

- `path.#AbsUnixPath`, `path.#HostPath` — `salotz.info/unix/path`
- `url.#Remote` — `salotz.info/git/url`
- `refs.#BranchName` — `salotz.info/git/refs`
- `envvar.#Name` — `salotz.info/unix/envvar` (mixed-case live dumps)

`#ProjectDomain` is an ADR 012 segment, not `net.FQDN` and not RFC 025
`#DomainName`. `#WorkspaceStyle` is `workspace-dir` | `project-dir` |
`name-tags`. Product `yerk://` URIs stay in domain; generic URL strings are
`salotz.info/url/core` (schemes in `…/common`). App `#ProductVersion` is a
string, not RFC 002 `#Version` (untagged builds stamp `0.0.0-dev`).
Wire `apiVersion` is RFC 039 (`yerk/v1alpha1`) in both CUE and Go.

Not imported (wrong grammar or out of scope):

- RFC 028 `#ProjectID` / PRJ Spec IDs — not `domain/name`
- RFC 030/031 appinfo env tables — `.appinfo/meta.toml`, not the wire dump
- RFC 032 type/policy names — Go registry only today (`internal/envvars`)
- RFC 023 agent paths — not ADR 017 `ToolContext` / `DirContext`

Those modules live in `yerk://personal/rfcs` (`external/` and `rfcs/`).
`cue vet` resolves them through `cue.mod/local-module.cue` (gitignored)
with relative `replaceWith` paths; this workspace must have the RFCs
checkout next to yerk (`devel/rfcs/master` beside `devel/yerk`). A
registry would drop the need for that file.

Shared modelling conventions (envelope, later call-records) belong in
[`../external/domspec/`](../external/domspec/) (`salotz.info/domspec/core`),
not here. This module does not import it yet.

## Check

```sh
mise install
mise run models:vet
mise run models:fmt
```
