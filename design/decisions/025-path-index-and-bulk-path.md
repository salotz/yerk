# 025. Path index, bulk `path --all`, batch lookup

## Status

Accepted (2026-12-08)

## Context

Interactive clients (Emacs jumps, bufler classifier, cite-region) need a
complete **URI ↔ on-disk root** table. Today that means N `yerk path` /
`yerk lookup` processes, or a session-long cache of
`yerk status --presence-only --output json`.

On a ~40-project host catalog the bottleneck is **process spawn + config
load** (~55–65 ms each), not path math. Sequential `yerk path` is seconds;
one `status --presence-only` is ~65 ms. Status is the wrong verb: it is
git-oriented (change probes default **on**, ~1.3 s) and its JSON is
`ProjectStatus`, not a path index.

ADR 019 leaves `--output` off path printers so `yerk path <id>` stays a
single path line. ADR 015 lookup currently requires the query path to sit
under the project **workspace** before considering replica roots, so
`project-dir` siblings and name-tags `main_dir` / `replica_dir` outside
the workspace miss.

This ADR adds a one-process dump and makes lookup share that index.
It does **not** add a selection language, `--tag`, or `--domain` on `path`
(those stay on `status` / `materialize` / `workspace ensure`; ADR 010/022).
It does **not** amend ADR 018 or add a fourth workspace style.

## Decision

### Internal index

Once per command, `internal/project` builds a **path index**:

1. For each selected catalog project, resolve placement / layout **once**.
2. Record the workspace root + cheap presence (directory `stat`, no git).
3. Record **live** replica roots (`ListLiveReplicas`) + cheap checkout
   presence. Do **not** invent a missing catalog default (unlike `status`).
4. Replica roots are first-class even when they are not under the workspace
   directory.

Reverse lookup: longest matching root wins. A replica root beats a
workspace root when both match. Do not require “under workspace” before
testing replica roots.

Single-id `get` / `path` / `lookup` keep their existing payloads.

### Bulk `yerk path --all`

- `yerk path <id> [replica]` stays a **one-line path printer** (ADR 019).
- `yerk path --all` dumps every catalog project workspace and every **live**
  replica checkout in one process.
- `--all` XOR project args. No `--tag` / `--domain` on this verb.
- Human / `--output table`: URI, path, presence table.
- `--output json|yaml` **only with `--all`**: one `LocationIndex` document.
- Empty catalog: human note; structured empty slices (not an error).

### `LocationIndex`

New kind (`apiVersion: yerk/v1alpha1`):

| Field | Type |
| --- | --- |
| `projects` | `[]ProjectInfo` |
| `replicas` | `[]ReplicaInfo` |

Reuse existing Info types (no parallel thin row). Do not change
`ProjectInfo` / `ReplicaInfo` / `ProjectStatus` field meanings.
`matchedPath` stays lookup-only (omit on dump rows).
No git `change` / `head` on this resource.

### Batch `yerk lookup`

`yerk lookup <path> [path…]` accepts many paths in one process (same index).

- Human: one canonical `yerk://…` URI per line (ADR 015).
- `--output json|yaml`: **one** path → one Info resource (unchanged);
  **two or more** → JSON/YAML **array** of `ProjectInfo` / `ReplicaInfo`.
- A `-` argument reads extra paths from stdin (one per line; skip blanks).
- Mixed hit/miss: **all or error** (no partial stdout).
- Noun-scoped `project lookup` / `replica lookup` stay single-path.

### Lookup roots (amend ADR 015)

1. Resolve the argument to an absolute path (`~` expand; relative = cwd).
   Do **not** `EvalSymlinks`: a replica leaf may be a host symlink whose
   target is outside the workspace.
2. For each catalog project, compute the workspace path and replica
   checkout paths (style math + live leaves).
3. A path matches a **replica** when it equals a computed replica root or
   is under it, even if that root is not under the workspace.
4. A path matches a **project** when it equals the workspace path or is
   under it (including under a replica).
5. Longest matched root wins.
6. `replica lookup` errors when no replica root matches.
7. Universal `lookup` prefers replica info when a replica root matches;
   otherwise project info.

Unknown path (no workspace or replica root contains it) → error.

Host-only symlinks that are **not** layout paths (e.g. `~/.bimker` pointing
at a workspace-dir leaf) are not yerk paths.

## Consequences

- Emacs can refetch `yerk path --all --output json` per jump / classifier
  rebuild instead of caching `status`.
- `status` remains presence + change; this dump is path math + cheap
  presence.
- CUE `#Kind` gains `LocationIndex` (alpha).
- ADR 019 `--output` now applies to **bulk** `path` only, not single-id
  path printers.

## Related

- [011](./011-api-resources.md) — API resource package
- [015](./015-get-and-lookup.md) — get/lookup (lookup roots amended here)
- [018](./018-name-tags-workspace-style.md) — name-tags path math (unchanged)
- [019](./019-output-formats.md) — `--output` surface
- [022](./022-domain-bulk-selection.md) — `--tag` / `--domain` stay off `path`
