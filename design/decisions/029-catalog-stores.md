# 029. Catalog stores and repositories

## Status

Accepted (2026-12-28)

Amended (2026-12-29): nested store ownership (no global `[stores.*]`);
closed catalog `domains` vocabulary.

Amends [012](./012-identifiers-and-yerk-uri.md) (closed store-selector query on project URIs only).
Amends [011](./011-api-resources.md) (kinds `Store`, `StoreList`, `StoreResolve`).
Amends [015](./015-get-and-lookup.md) (`get` with a store query returns `StoreResolve`).
Amends [010](./010-catalog-tag-vocabulary.md) analog: catalog root `domains = […]` is closed like `tags`.

## Context

Sidecar data (issues, transcripts) and shared blob remotes (DVC) should not live in git.
Yerk should still answer **which named stores a project gets**, and **where those stores are** on this host.

A **bucket** shared across projects is a URL prefix (`s3://…/bimker/data` vs `…/yerk/data`).
That is not one store identity bound to a whole domain.
Each project’s `data` store is its own store; the URL may be a subpath of the same bucket.
Yerk treats `url` as an opaque string.

Transfer stays with rclone, DVC, and similar tools.
This ADR does not add push, pull, sync, hooks, or dispatch.

Vocabulary is [RFC 34](https://standards.salotz.info/rfcs/salotz.034_storage-vocabulary/) (application-data catalog, not a storage kind):

- **Store**: named collection (sidecar, DVC CAS).
- **Repository**: one location of that store (object-storage URL, local path).
- **Resource**: a dataset inside a store (out of scope; no per-resource catalog).

A yerk **replica** stays a git checkout.
Do not call store repositories “replicas” in the schema or CLI.

CUE wire types live in [`design/models/domain/v1alpha1/store.cue`](../models/domain/v1alpha1/store.cue).

## Decision

### Vocabulary

Yerk catalogs **stores** and their **repositories**.
RFC 34 **resource** entries are not modeled.

A store is **owned** by one of:

- a **domain** (shared identity for every project in that domain)
- a **tag** (shared identity for every project with that tag)
- a **project** (one identity; not shared)

Owner + store name is the identity.
`personal/bimker` `data` and `personal/yerk` `data` are two stores.
A domain store `private` is a third, shared identity.

Repository `kind` is RFC 34 location kind: `object-storage` or `share`.
Yerk records a locator **URL** per repository (`s3://…`, `~/.local/store/…`).
That is a product locator, not a full RFC 34 `#RepositoryLocation` (`ref` + `path`).

Host-only transfer knobs (`method`, `endpoint`, `remote`) are not RFC 34 fields.
They overlay catalog locators on this machine.

### Closed domain vocabulary

`catalog.toml` declares domains the way it declares tags ([010](./010-catalog-tag-vocabulary.md)):

```toml
domains = ["personal", "examol"]
tags = ["science", "config"]
```

- Root `domains` is the **closed set** of allowed domain names.
- Every `[[projects]].domain` must be a member (ADR 012 still requires the field).
- Catalog `[domain.<name>]` tables must use a member.
- Duplicates, blanks, and leading/trailing space are load errors.
- If any `[[projects]]` exist, `domains` cannot be empty.
- Unknown domain is a load error, same class as an undeclared tag.

`config.toml` `[domains]` stays the ADR 014 **path-root map** (`personal = "~/tree/…"`).
Extra config keys (a root for a domain not yet in the catalog) are allowed in v1.

### Catalog vs config

Same split as [004](./004-config-and-catalog-split.md):

| File | Owns |
| --- | --- |
| `catalog.toml` | Store **definitions** on domain / tag / project; closed `domains` / `tags` |
| `config.toml` | Host **overlays** of repository locators and optional `default_repository` |

Do not put secrets in either file.

There is **no** top-level `[stores]` table in catalog or config.

`config.toml` `[domains]` is a string map.
You **cannot** nest `[domains.personal.stores.*]`.
Overlays use singular `[domain.*]` / `[tag.*]` and host `[[projects]]` dotted `[projects.stores.*]`, matching the catalog.

### Catalog shape

Definitions **are** the bindings.
Nest into the last `[[projects]]` row with dotted keys (TOML array-of-tables).

```toml
domains = ["personal", "examol"]
tags = ["science", "config", "mool"]

[domain.personal.stores.private]
default_repository = "local"

[domain.personal.stores.private.repositories.local]
kind = "share"
url = "~/.local/store/personal-private"

[tag.mool.stores.dvc]
default_repository = "local"

[tag.mool.stores.dvc.repositories.local]
kind = "share"
url = "~/.local/store/mool-dvc"

[[projects]]
name = "bimker"
domain = "personal"
remote = "git@example.com:example/bimker.git"
tags = ["config"]

[projects.stores.data]
default_repository = "local"

[projects.stores.data.repositories.local]
kind = "share"
url = "~/.local/store/bimker/data"
```

Table names `[domain.*]` / `[tag.*]` stay **singular** so they do not collide with root `domains` / `tags` or config `[domains]` path roots.

Reject compact `stores = { data = ["~/…"] }` (drops kind, repository name, extra remotes).

Each store:

- Has a required `default_repository` that names one of its repositories.
- Has at least one repository.
- Uses ADR 012 segment charset for store and repository names (`#IdentitySegment`).

Yerk does not sync repositories.
`default_repository` is which locator to prefer when a selector omits `repository`.

### Attachment for one project

A project **sees**:

1. Stores defined on its domain
2. Stores defined on each of its tags (catalog tag order)
3. Stores defined on the project row

Duplicate **local names** in that union are a load error (no shadowing).
Unknown owner (undeclared domain or tag) is a load error.

A domain or tag store table with no matching projects is allowed.

### Config overlay

Same nest as the catalog, overlay fields only:

- `default_repository`
- `url`
- `method` (rclone, dvc, file, …)
- `endpoint`
- `remote` (tool remote name; not credentials)

Overlay must name an existing catalog store and repository at that owner.
Unknown overlay target is a load error.
Overlay does not define new stores or repositories.
`kind` stays on the catalog.

`default_repository` after overlay must still name a repository of that store.

Effective locators (catalog URL plus overlay) are what `yerk store` and resolve print.

### CLI

Read-only.
`--output json|yaml|table` as [019](./019-output-formats.md).

`yerk store` is the catalog of **all** owned stores (definitions + host overlay).

- `yerk store list` — every store after overlay (`StoreList`), each row includes **owner** (`domain` / `tag` / `project` + id)
- `yerk store get <owner> <store-name>` — one store (`Store`)

Owner forms:

- `domain:<name>` — domain-owned store
- `tag:<name>` — tag-owned store
- project id / `yerk://` URI — project-owned store (no replica segment)

Bare `yerk store get <store-name>` is invalid (names are not globally unique).

There is no `yerk store resolve`.
Resolve is project-scoped.

`yerk project store` is attachment for one project (the union above).
Project id is required (ADR 012 forms).
Optional store name filters resolve; it is not a stand-in for the project id.

- `yerk project store list <project-id>` — store names that project sees
- `yerk project store resolve <project-id> [<store-name>]` — those stores with effective repositories

Cwd inference is later, not v1.
No push, pull, sync, hooks, or bulk dispatch.

Examples:

```sh
yerk store list
yerk store get domain:personal private
yerk store get yerk-domain:personal private
yerk store get personal/bimker data
yerk get domain:personal
yerk get 'yerk-domain:personal?store=private'
yerk project store list personal/bimker
yerk project store resolve personal/bimker
yerk project store resolve personal/bimker data
yerk get 'yerk://personal/bimker?store=data'
```

### Store selector URI (amends ADR 012)

ADR 012 rejected query strings and fragments on `yerk://` identity.
This ADR opens a **closed** query set on **project** URIs only.

**Selector, not identity.**
Project / replica / subproject `.uri` fields stay path-only (`yerk://personal/bimker`).
A query is a selector for store commands and for `get` when present.
It does not rename the project.
It selects a store **that project sees** (project-owned, or inherited domain/tag) by local name.

**Grammar** (project URI only: exactly `domain/name`):

```text
store-uri    = "yerk://" domain "/" project "?" store-query
store-query  = "store=" store-name [ "&repository=" repository-name ]
store-name   = segment
repository-name = segment
```

Examples:

- `yerk://personal/bimker?store=data`
- `yerk://personal/bimker?store=data&repository=local`

Canonical query order when printing: `store`, then `repository`.
Parse either order.
One `store` key, optional one `repository` key.

**Allowed**

- Query only on the canonical `yerk://` form, never on bare ids (`personal/bimker?store=` is invalid).
- `store` required if a query is present (`?repository=local` alone is an error).
- Values are the same charset as ADR 012 segments.
  No percent-encoding in v1.
- Omit `repository` → that store’s `default_repository`.
- `yerk get yerk://personal/bimker?store=data` → `StoreResolve` (one store).
- `yerk project store resolve yerk://personal/bimker?store=data` → same; do not also pass a positional store name.

**Rejected**

- Query on replica or subproject URIs (`yerk://personal/bimker/main?store=`).
- Unknown query keys, duplicates, empty values, fragments (`#…`).
- Multiple stores in one URI (`?store=a&store=b`).
  All stores remain `resolve` without a store name / without query.
- A URI that identifies a store with no project.
  Domain- and tag-owned stores use `yerk store get`, not `yerk://`.
- Path hacks (`…/bimker/data`, `…/bimker/store/…`).

Positionals stay the ergonomic CLI form.
The URI form is machine currency (agents, `get`, copy-paste).
Quote it in shells (`?` and `&`).

Identity URIs printed on Project / Replica / Subproject resources stay query-free.

### Wire kinds

Still `apiVersion: yerk/v1alpha1` ([011](./011-api-resources.md)):

| Kind | Role |
| --- | --- |
| `Store` | One store after overlay (`yerk store get`); includes owner |
| `StoreList` | Every owned store after overlay (`yerk store list`) |
| `StoreResolve` | Stores a project sees, effective locators (`yerk project store resolve` / `get` with store query) |
| `Domain` | Catalog domain (`yerk get domain:personal`) |
| `Tag` | Catalog tag (`yerk get tag:mool`) |

`StoreResolve` carries `#ProjectRef` (query-free `uri`).
When the input named one store (query or positional), it may also carry `selectorURI`.

`#StoreSpec` on list/get carries owner (`kind`: `domain` | `tag` | `project`, plus id).

Informal CUE: `#StoreSpec`, `#StoreRepository`, `#StoreOwner`, `#HostStoreOverlay`, `#StoreSelectorURI`.

## Non-goals

- Lifecycle hooks that run rclone or DVC
- Bulk dispatch (“run X for all selected projects”)
- Path expansions or URL templating (subpaths are written in full)
- Audience, purpose, or key-layout fields (operator policy, not yerk behavior)
- Per-resource catalog (RFC 34 resource entries)
- Lab / Tigris bucket provisioning
- Changing git `remote` on `[[projects]]`
- Cwd inference for project id
- A URI that identifies a store with no project
- Calling store repositories “replicas”
- Nesting store overlays under config `[domains]` (string map)

## Consequences

- Catalog validation grows: closed `domains`, store owners, default repository, duplicate local names in a project’s union, overlay keys.
- ADR 012 identity grammar is unchanged; only a closed query selector is added, and only on project URIs.
- ADR 015 `get` stays project / replica / subproject **unless** a store query is present.
- `yerk store get <bare-name>` from the first CLI lock is withdrawn.
- Docs and `examples/` must show nested `[domain.*]` / `[tag.*]` / `[projects.stores.*]`, root `domains`, and matching config overlays.
- Existing name-list catalogs (`[stores.*]` + `stores = ["…"]`) are invalid after this amendment.

## Related

- [RFC 34](https://standards.salotz.info/rfcs/salotz.034_storage-vocabulary/) — store / repository / resource
- [004](./004-config-and-catalog-split.md) — catalog vs config
- [010](./010-catalog-tag-vocabulary.md) — closed tags
- [011](./011-api-resources.md) — API resources
- [012](./012-identifiers-and-yerk-uri.md) — `yerk://` identity
- [014](./014-host-local-path-model.md) — config `[domains]` path roots
- [015](./015-get-and-lookup.md) — `get` / `lookup`
- [019](./019-output-formats.md) — `--output`
- [domain-and-near-term.md](../domain-and-near-term.md)
