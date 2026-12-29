# Decisions inbox — catalog-stores

Plan-local Q&A only. Durable outcome: an ADR under `design/decisions/`.
Do **not** cite `Q*` in product code.

## Open queue

_(none)_

## Locked

| ID | Topic |
|----|--------|
| Q1 | Initial CLI: `yerk store` vs `yerk project store` |
| Q2 | `yerk://` store selector (query parameters) |

---

## Q1: Initial CLI surface

Status: locked

### Prompt

What read-only commands ship first, and how are catalog-wide vs project-scoped verbs split?

### Context

Operator: `yerk store` for working across all stores (e.g. `yerk store list`);
under project, `yerk project store resolve 'sidecar'`.
No hooks, no dispatch in this slice.

### Answer

Two prefixes, read-only, `--output json|yaml|table`.

`yerk store` is the catalog of stores (definitions + host overlay). No project id.

- `yerk store list`
- `yerk store get <store-name>`

`yerk project store` is attachment for one project.
Project id is required (ADR 012 forms).
Optional store name filters resolve; it is not a stand-in for the project id.

- `yerk project store list <project-id>`
- `yerk project store resolve <project-id> [<store-name>]`

No `yerk store resolve`.
No push, pull, sync, hooks, or bulk dispatch.
Cwd inference is later, not v1.

Wire kinds: `Store`, `StoreList`, `StoreResolve`.

### Notes

`yerk project store resolve personal/wepy personal-sidecar` is the v1 form of resolve-one-store.
Locked in the opening session with the CUE draft.

---

## Q2: Store selector URI (query on `yerk://`)

Status: locked

### Prompt

How does a project-attached store (and optional repository) show up as a `yerk://` URI?
ADR 012 currently rejects query strings and fragments.

### Context

Store attachment is project-level, orthogonal to replica (third path segment).
A path tail would collide with replica/subproject.
Query parameters are the remaining hierarchical-URI tool.

### Answer

**Selector, not identity.**
Project / replica / subproject `.uri` fields stay path-only (`yerk://personal/wepy`).
A query is a **selector** for store commands and for `get` when present.
It does not rename the project.

**Grammar** (project URI only: exactly `domain/name`):

```text
store-uri    = "yerk://" domain "/" project "?" store-query
store-query  = "store=" store-name [ "&repository=" repository-name ]
store-name   = segment
repository-name = segment
```

Examples:

- `yerk://personal/wepy?store=personal-sidecar`
- `yerk://personal/wepy?store=personal-sidecar&repository=tigris`

Canonical query order when printing: `store`, then `repository`.
Parse either order.
One `store` key, optional one `repository` key.

**Allowed**

- Query only on the canonical `yerk://` form, never on bare ids (`personal/wepy?store=` is invalid).
- `store` required if a query is present (`?repository=tigris` alone is an error).
- Values are `#StoreName` / `#RepositoryName` (same charset as ADR 012 segments). No percent-encoding in v1.
- Omit `repository` → that store’s `default_repository`.
- `yerk get yerk://personal/wepy?store=personal-sidecar` → `StoreResolve` (one store).
- `yerk project store resolve yerk://personal/wepy?store=personal-sidecar` → same; do not also pass a positional store name.

**Rejected**

- Query on replica or subproject URIs (`yerk://personal/wepy/main?store=`).
- Unknown query keys, duplicates, empty values, fragments (`#…`).
- Multiple stores in one URI (`?store=a&store=b`). All stores remain `resolve` without a store name / without query.
- A URI for a catalog store **definition** with no project. `yerk store get personal-sidecar` stays a bare store name.
- Path hacks (`…/wepy/personal-sidecar`, `…/wepy/store/…`).

**CLI (Q1 unchanged)**

Positionals stay the ergonomic form:

```sh
yerk project store resolve personal/wepy personal-sidecar
```

The URI form is machine currency (agents, `get`, copy-paste):

```sh
yerk get 'yerk://personal/wepy?store=personal-sidecar'
```

Quote it in shells (`?` and `&`).

This amends ADR 012 (“query rejected in v1”) for this closed query set only.
Identity URIs printed on Project/Replica/Subproject resources stay query-free.

### Notes

Locked 2026-12-28 (operator: “Yep perfect”).
`#ProjectURI` / `#ProjectRef.uri` stay query-free.
Selector type is `#StoreSelector` / `#StoreSelectorURI` in `store.cue`.

---

## Changelog

- 2026-12-28: Q1 locked (CLI split); plan opened on replica `stores`.
- 2026-12-28: Q2 proposed (store selector query on project `yerk://` URIs).
- 2026-12-28: Q2 locked.
