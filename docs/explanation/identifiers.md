# Identifiers vs paths

Status: **stub**

## Why two concepts

A **project** or **replica** has a stable **identity** independent of where it
sits on disk. Workspace **style** can change path math; the id does not.

| Concept | Example | Role |
| --- | --- | --- |
| Bare id | `personal/yerk`, `personal/yerk/main` | Human/CLI shorthand |
| Canonical URI | `yerk://personal/yerk/main` | Machine currency (API, agents) |
| Filesystem path | `…/tree/personal/devel/yerk/main` | Layout result of style + config |

## Forms (ADR 012)

- **Two spellings only:** bare id and `yerk://…`. No `yerk:…` opaque form.
- Catalog row identity: required **`domain`** + **`name`** → bare `domain/name`.
- Unique **short** names (`yerk`, `yerk/main`) expand when unambiguous.
- Ambiguous short names **error** with candidates listed.
- A project id does **not** auto-mean the default replica; replica needs an
  explicit third segment or second CLI argument.
- Identity URIs stay query-free.
  A closed **store selector** query is allowed on **project** `yerk://` URIs only
  (`?store=` / optional `&repository=`; [ADR 029](../../design/decisions/029-catalog-stores.md)).
  Not on bare ids, replica URIs, or subproject URIs.
  `yerk get 'yerk://personal/wepy?store=personal-sidecar'` is the machine form.

## Commands

`status`, `path`, `get`, `workspace ensure`, and `materialize` accept id forms
(and legacy “name + optional replica” positionals where applicable).

**Forward get** (id → resource):

```sh
yerk get domain:personal            # Domain (yerk-domain:personal)
yerk get tag:devel                  # Tag (yerk-tag:devel)
yerk get personal/yerk              # project info (effective stores)
yerk get personal/yerk/main         # replica info
yerk get personal/yerk/main/alpha         # subproject info
yerk get personal/yerk/main/alpha/green   # nested subproject (name chain)
yerk project subprojects personal/yerk
yerk replica subprojects personal/yerk/main
yerk project get personal/yerk
yerk replica get personal/yerk main
```

**Reverse lookup** (path → URI by default; walk-up under workspace/replica):

```sh
yerk lookup .                    # → yerk://domain/name[/replica]
yerk lookup /path/under/replica
yerk project lookup /path/under/workspace
yerk replica lookup /path/under/replica

yerk get "$(yerk lookup .)"      # expand URI → full resource (human)
```

Full resource from a path: `yerk lookup . --output json` (or yaml), or
`yerk get <uri> --output json`. See [ADR 015](../../design/decisions/015-get-and-lookup.md).

## See also

- [ADR 012](../../design/decisions/012-identifiers-and-yerk-uri.md)
- [ADR 015](../../design/decisions/015-get-and-lookup.md)
- [ADR 029](../../design/decisions/029-catalog-stores.md)
- [API resources (ADR 011)](../../design/decisions/011-api-resources.md)
- [Commands reference](../reference/commands.md)
