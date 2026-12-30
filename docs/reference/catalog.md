# Reference: Catalog

Status: **stub**

## Layout

| Item | Notes |
| --- | --- |
| File | `$XDG_CONFIG_HOME/yerk/catalog.toml` (or `YERK__CATALOG`) |
| Role | Portable **registry** of projects on this host’s mental model |
| Not owned here | Host workspace paths (see [configuration](./configuration.md), ADR 014) |

## Root fields

| Field | Required | Meaning |
| --- | --- | --- |
| `domains` | yes* | Closed vocabulary; every `[[projects]].domain` must be a member ([ADR 029](../../design/decisions/029-catalog-stores.md)). *Required when any project exists. |
| `tags` | no | Closed vocabulary; project `tags` must be members (ADR 010) |
| `[domain.<name>.stores.<store>]` | no | Domain-owned store definition (shared identity). `<name>` must be in `domains`. |
| `[tag.<name>.stores.<store>]` | no | Tag-owned store definition. `<name>` must be in root `tags`. |
| `[subproject].sentinels` | no | Marker **basenames** scanned in live replicas. **Omitted** (or omitted key) → hardcoded default (`.prjx-subproject.str`; name = first non-empty line). `sentinels = []` → no subprojects. An explicit list **replaces** the default (does not union). |

There is **no** top-level `[stores.*]` table.
A store is owned by a domain, a tag, or a project row ([ADR 029](../../design/decisions/029-catalog-stores.md)).

## Store tables

Each store:

| Field | Required | Meaning |
| --- | --- | --- |
| `default_repository` | yes | Name of one repository of this store |
| `description` | no | Free text |
| `repositories.<id>.kind` | yes | `object-storage` or `share` |
| `repositories.<id>.url` | yes | Locator (`s3://…`, `~/…`). Opaque string; subpaths are written in full. |

Same local store name under two owners is two stores.
A project **sees** domain stores, then tag stores, then its own.
Duplicate local names in that union are a load error.

## `[[projects]]` fields

| Field | Required | Meaning |
| --- | --- | --- |
| `name` | yes | Short name; bare id `domain/name` |
| `domain` | yes | Logical namespace (ids/URIs; ADR 012). Must be in root `domains`. Optional host `[domains]` root uses the same string |
| `remote` | yes* | Clone URI (*required for materialize) |
| `tags` | no | Subset of root `tags` |
| `default_replica` | no | Default distinguisher when ops omit one |
| `workspace_style` | no | Ambient per-project style override |
| `replica_method` | no | Later: replica create method |
| `[projects.stores.<store>]` | no | Project-owned store (dotted tables on the last `[[projects]]` row) |

**No `path` field.** Host workspace paths come from `config.toml`:

- optional `[domains.<domain>]` → default `<root>/<name>`
- optional `[[projects]]` host row for overrides

A legacy catalog `path` key is a **load error**.

```toml
domains = ["personal"]
tags = ["devel"]

[domain.personal.stores.private]
default_repository = "local"

[domain.personal.stores.private.repositories.local]
kind = "share"
url = "~/.local/store/personal-private"

[[projects]]
name = "example"
domain = "personal"
remote = "git@github.com:example/example.git"
tags = ["devel"]

[projects.stores.data]
default_repository = "local"

[projects.stores.data.repositories.local]
kind = "share"
url = "~/.local/store/example/data"
```

Host counterpart (paths stay out of the catalog):

```toml
# config.toml
[domains]
personal = "~/tree/personal/devel"
# personal/example → ~/tree/personal/devel/example
```

Do not nest store overlays under that `[domains]` string map.
See [configuration](./configuration.md).

## See also

- [Configuration reference](./configuration.md)
- [How to resolve stores](../how-to/resolve-stores.md)
- [ADR 010](../../design/decisions/010-catalog-tag-vocabulary.md),
  [ADR 012](../../design/decisions/012-identifiers-and-yerk-uri.md),
  [ADR 014](../../design/decisions/014-host-local-path-model.md),
  [ADR 016](../../design/decisions/016-replica-create.md),
  [ADR 018](../../design/decisions/018-name-tags-workspace-style.md),
  [ADR 029](../../design/decisions/029-catalog-stores.md)
