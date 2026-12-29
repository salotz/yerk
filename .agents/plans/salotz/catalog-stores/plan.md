# Plan: catalog stores

## Context

Sidecar data (issues, transcripts) and shared blob remotes (DVC) should not
live in git, but yerk should answer **which named stores a project gets**.
Transfer stays with rclone, DVC, and similar tools.

Vocabulary is [RFC 34](https://standards.salotz.info/rfcs/salotz.034_storage-vocabulary/):

- **Store**: named collection (sidecar, DVC CAS).
- **Repository**: one location of that store (object storage URL, local path).
- **Resource**: a dataset inside a store (out of scope for v1; no per-resource catalog).

Yerk **replica** stays a git checkout.
Do not call store repositories “replicas” in the schema or CLI.

CUE wire types: [`design/models/domain/v1alpha1/store.cue`](../../../../design/models/domain/v1alpha1/store.cue).

## Goals

1. Catalog: define stores once; bind by name on domain, tag, and project.
2. Config: overlay repository URL / method / endpoint / rclone-or-DVC remote name; optional host `default_repository`.
3. Read-only CLI: list and resolve. No push, pull, sync, or hooks.
4. Accepted ADR before Go loaders and cobra commands.

## Non-goals (this plan)

- Lifecycle hooks that run rclone or DVC.
- Bulk dispatch (“run X for all selected projects”).
- Path expansions as a scripting helper (later, if ever).
- Audience, purpose, or key-layout fields (operator policy, not yerk behavior).
- Per-resource catalog (RFC 34 resource entries).
- Lab/Tigris bucket provisioning.
- Changing git `remote` on `[[projects]]`.
- Cwd inference for project id (v1 requires an explicit project id).

## Catalog shape

Stores live in one catalog section, not nested under each tag or domain.

Bindings are name lists:

- `[domain.<domain>] stores = […]`
- `[tag.<tag>] stores = […]` (tag must be in the ADR 010 vocabulary)
- `[[projects]] stores = […]` extra names, unioned

Union order: domain, then each project tag, then the project list.
Duplicate store names collapse.
Unknown store name is a load error.

Each store has a required `default_repository` that names one of its repositories.
Yerk does not sync repositories.

TOML sketch (not a live catalog):

```toml
[stores.personal-sidecar]
default_repository = "tigris"

[stores.personal-sidecar.repositories.tigris]
kind = "object-storage"
url = "s3://salotz-personal-sidecar"

[stores.personal-sidecar.repositories.laptop]
kind = "share"
url = "~/.local/store/personal-sidecar"

[domain.personal]
stores = ["personal-sidecar"]

[tag.mool]
stores = ["mool-dvc"]

[[projects]]
name = "wepy"
domain = "personal"
tags = ["science"]
stores = ["mool-dvc"]
```

`kind` on a repository is RFC 34 location kind: `object-storage` or `share`.

Singular table names (`[domain.*]`, `[tag.*]`) so they do not collide with
catalog `tags = […]` or config.toml `[domains]` path roots.

## Config overlay

`config.toml` is how on this host, not a second catalog.
Overlay by the same `[stores.<name>]` / `[stores.<name>.repositories.<id>]` keys:

- `default_repository`
- `url`
- `method` (rclone, dvc, file, …)
- `endpoint`
- `remote` (tool remote name; not credentials)

Do not restate bindings.
Do not put secrets here.

## Initial CLI

Read-only.
`--output json|yaml|table` like other commands.
Wire kinds in `store.cue`: `Store`, `StoreList`, `StoreResolve`.

### `yerk store` (catalog of stores)

No project.
Effective locators after config overlay.

- `yerk store list` — every named store (`StoreList`)
- `yerk store get <store-name>` — one store and its repositories (`Store`)

There is no `yerk store resolve`.
Resolve is project-scoped.

### `yerk project store` (attachment)

Project id required (ADR 012 forms).
Store name is the optional filter, not a substitute for the project id.

- `yerk project store list <project-id>` — store names bound to that project
- `yerk project store resolve <project-id> [<store-name>]` — those stores with effective repositories; one name limits the dump

Examples:

```sh
yerk store list
yerk store get personal-sidecar
yerk project store list personal/wepy
yerk project store resolve personal/wepy
yerk project store resolve personal/wepy personal-sidecar
yerk get 'yerk://personal/wepy?store=personal-sidecar'
```

Store selector URIs (query on project `yerk://` only): [decisions.md](./decisions.md) Q2 (locked).

## Later (not this plan)

- Cwd → project via `lookup`, then `yerk project store resolve personal-sidecar`.
- Prepare writing DVC `config.local` from a resolve dump.
- Hooks / dispatch / bash path expansions.

## Phases

### Phase 0 — Schema + CLI lock

CUE types and this plan.
Operator confirms CLI (Q1).

### Phase 1 — ADR

Nygard ADR: vocabulary, catalog/config split, bindings, CLI, non-goals.
Update domain spine after accept.
Do not add cobra commands in this phase.

### Phase 2 — Load / validate

`internal/config` TOML for stores, repositories, bindings, overlays.
Validate names, default repository, tag vocabulary, unknown store refs.

### Phase 3 — CLI

Map into `internal/api` resources and print.
No stubs without behavior.

### Phase 4 — Docs + examples

Catalog/config reference, `examples/`, commands stub, how-to for resolve.

## Success criteria

- [ ] ADR accepted.
- [ ] `cue vet` on domain models including `store.cue`.
- [ ] `yerk store list|get` and `yerk project store list|resolve` work on a fixture catalog.
- [ ] No transfer verbs, hooks, or dispatch.
- [ ] Plan folder removable at close.

## Immediate next step

Phase 1 ADR (vocabulary, catalog/config split, bindings, CLI, selector URI amending ADR 012).
