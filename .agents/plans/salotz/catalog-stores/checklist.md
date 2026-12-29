# Checklist — catalog-stores

## Phase 0 — Schema + CLI lock

- [x] Replica `stores` created
- [x] Plan + CLI written ([plan.md](./plan.md), [decisions.md](./decisions.md) Q1)
- [x] CUE types in `design/models/domain/v1alpha1/store.cue` (and Catalog / ToolConfig / Kind wiring)
- [x] `mise run models:vet` / `models:fmt` on this replica
- [x] Q1 CLI locked
- [x] Q2 store selector URI locked (`#StoreSelectorURI` in `store.cue`)

## Phase 1 — ADR

- [ ] ADR drafted under `design/decisions/`
- [ ] Operator accept (or revise)
- [ ] Domain spine / catalog reference pointers after accept

## Phase 2 — Load / validate

- [ ] Catalog TOML: `[stores.*]`, `[domain.*]`, `[tag.*]`, project `stores`
- [ ] Config TOML overlay: URL / method / endpoint / remote / default_repository
- [ ] Unknown store name, missing default repository, bad tag binding → load errors
- [ ] Tests on fixture catalogs

## Phase 3 — CLI

- [ ] `yerk store list` / `yerk store get`
- [ ] `yerk project store list` / `yerk project store resolve`
- [ ] `--output json|yaml|table` maps to `StoreList` / `Store` / `StoreResolve`
- [ ] No transfer verbs or stubs

## Phase 4 — Docs + examples

- [ ] `docs/reference/catalog.md` and `configuration.md`
- [ ] `examples/` snippets
- [ ] Commands reference stub
- [ ] How-to: resolve stores for a project

## Close-out

- [ ] Success criteria checked
- [ ] Delete this plan folder
- [ ] Update [../todo.md](../todo.md)
