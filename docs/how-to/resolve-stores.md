# How to resolve stores for a project

Status: **draft**

List which named stores a project sees, and where they are on this host.
Transfer stays with rclone, DVC, and similar tools.

## Catalog vs host overlay

Definitions live in `catalog.toml` on a **domain**, **tag**, or **project**
([ADR 029](../../design/decisions/029-catalog-stores.md)).
`config.toml` may overlay `url` / `method` / `endpoint` / `remote` /
`default_repository` using the **same nest**.
Do not put overlays under `[domains]` (that table is path roots).

## Catalog-wide

```sh
yerk store list
yerk store get domain:personal private
yerk store get yerk-domain:personal private
yerk store get personal/example data
```

Owner is `domain:<name>`, `tag:<name>`, `yerk-domain:` / `yerk-tag:`, or a
project id.

## One project

A project sees domain stores, then tag stores, then its own.

```sh
yerk project store list personal/example
yerk project store resolve personal/example
yerk project store resolve personal/example data
yerk get 'yerk://personal/example?store=data'
```

`yerk get personal/example` (`ProjectInfo`) includes **effective** stores
(union + overlay).
Catalog `Project` JSON (`catalog show --output json`) has project-owned
**definitions** only.

## Domain and tag

```sh
yerk get domain:personal
yerk get yerk-domain:personal
yerk get 'yerk-domain:personal?store=private'
yerk get tag:devel
```

## See also

- [Catalog reference](../reference/catalog.md)
- [Configuration reference](../reference/configuration.md)
- [Get project info](./get-project-info.md)
- [ADR 029](../../design/decisions/029-catalog-stores.md)
