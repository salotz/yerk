# Explanation: Concepts

Status: **stub**

## Intent

Introduce the nouns operators meet in help text and status output, without
turning into a procedure or a full design doc.

## Terms (to expand)

- **Project** — named unit in the catalog
- **Catalog** — host registry of projects (`catalog.toml`)
- **Config (tool)** — how `yerk` runs on this host (`config.toml`)
- **Remote** — canonical VCS URI for a project
- **Domain** — closed catalog namespace (`domains = […]`; ADR 012/029). Id: `yerk-domain:<name>` / `domain:<name>`. Config `[domains]` is a path-root map, not this table.
- **Tag** — declared bulk-select label (catalog root vocabulary; ADR 010). Id: `yerk-tag:<name>` / `tag:<name>`.
- **Workspace** — root + layout **policy** for placing replicas
- **Replica** — one concrete on-disk checkout on this host
- **Presence / change** — see [status model](./status-model.md)
- **Store** — named application-data collection (sidecar, DVC CAS); [ADR 029](../../design/decisions/029-catalog-stores.md)
- **Repository** — one location of a store (not a git replica)

## Avoid conflating

- Project ≠ single directory
- Replica ≠ git branch
- Workspace ≠ one checkout path
- Tag ≠ domain
- `yerk` ≠ PRJX
- Store repository ≠ yerk replica

## See also

- [Workspace and replicas](./workspace-and-replicas.md)
- [yerk and PRJX](./yerk-and-prjx.md)
- Maintainer spine: [design/domain-and-near-term.md](../../design/domain-and-near-term.md)
