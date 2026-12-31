# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
with modifications from [salotz RFC 002](https://github.com/salotz/rfcs/tree/master/rfcs/salotz.002_semantic-changelog)
(Growth Versioning `B.R.G`; [ADR 023](./design/decisions/023-growth-versioning.md)).
Audience is end users.

## [Unreleased]

## [0.4.4] - 2026-12-31

Lifecycle hook jobs on project and replica atoms.

### Improvements

- Lifecycle hook jobs in host `config.toml`: declare `[[hooks.jobs]]` (`run` PATH argv or `use` a script under config/data `hooks/`), then opt in with `[hooks].enable`, `[domain.<name>].hooks`, and/or `[[projects]].hooks`. Events are `<part>.<atom>.pre|post`. `--no-hooks` / `YERK__HOOKS=0` skips them ([ADR 030](./design/decisions/030-lifecycle-hooks.md)).

## [0.4.3] - 2026-12-30

Replica prepare no longer applies Git LFS skip-smudge.

### Breakages

- `[[projects]].lfs_skip_smudge` is gone. Replica prepare/unprepare no longer run `git lfs install --local --skip-smudge`. A leftover key in `config.toml` is ignored. Skip-smudge is a future hook, not a yerk special case ([ADR 027](./design/decisions/027-project-and-replica-lifecycle.md)).

## [0.3.3] - 2026-12-29

Catalog stores (RFC 34) and a closed domain vocabulary.

### Breakages

- `catalog.toml` must declare `domains = […]`. Every project `domain` must be a member (same class of load error as undeclared tags).
- Stores are owned by a domain, tag, or project row. There is no top-level `[stores.*]` name list. Existing catalogs that used that shape must be rewritten ([ADR 029](./design/decisions/029-catalog-stores.md)).
- `config.toml` store overlays nest the same way (`[domain.*]`, `[tag.*]`, `[projects.stores.*]`). They cannot sit under `[domains]` (path-root string map).

### Improvements

- Read-only store CLI: `yerk store list|get`, `yerk project store list|resolve`.
- `yerk get` accepts domain/tag ids (`domain:personal`, `yerk-domain:personal`, `tag:mool`, `yerk-tag:mool`) and project store selectors (`yerk://personal/yerk?store=data`).
- `ProjectInfo` includes effective stores (domain + tag + project union, host overlay).

## [0.2.3] - 2026-12-15

Default locals link method plants through `linkfarm`.

### Breakages

- `[locals].method = "link"` (the default) plants with `linkfarm apply` ([ADR 028](./design/decisions/028-locals-use-linkfarm.md)). `linkfarm` must be on `PATH`. `copy` does not need it. Prepare fails if the binary is missing.

### Improvements

- `yerk replica unprepare` errors if that replica path is missing (a wrong replica name is not a silent no-op).
- A library file at `.local/yerk/config.toml` is omitted. It does not fail the rest of prepare, and it is not planted.

## [0.2.2] - 2026-12-10

Project and replica lifecycle on disk (ready / prepare / destroy), nested subprojects, and a published packslip signer pin.

### Improvements

- `yerk project ready` and `yerk replica ready` fully set up a project or extra replica (ensure → prepare → create → prepare; [ADR 027](./design/decisions/027-project-and-replica-lifecycle.md)). Atoms: `project ensure|prepare|unprepare|destroy`, `replica create|prepare|unprepare|destroy`.
- Host-local library under `[locals]` (default `${YERK__CONFIG_DIR}/projects`; method `link`). Env: `YERK__LOCALS_ROOT`, `YERK__LOCALS_METHOD`, `YERK__HOST`. Destroy confirms VCS hang-around on a TTY unless `--force`.
- `yerk replica create` is the single checkout verb: omitted replica clones the default; already-present succeeds; worktree clones the default replica first if missing.
- `yerk state update` classifies project/replica lifecycle into `state.json` alongside placement rebind.
- Subprojects are nested `yerk://` segments after the replica (`domain/project/replica/alpha/green`; [ADR 026](./design/decisions/026-subproject-identity.md)). Sentinel `.prjx-subproject.str` (name in file contents). Catalog `[subproject].sentinels`: omit → default, `[]` → none, list replaces. `yerk get`, `lookup`, `path --all`, `project subprojects`, and `replica subprojects`.
- Packslip signer pin lives in `.config/packslip_signer_fingerprint.str` (`mise run packslip:pin`; README `cat`s that file).

### Breakages

- `yerk materialize` and `yerk replica materialize` are gone (hidden commands error). Use `yerk replica create`. Bulk `--all` / `--tag` / `--domain` checkout is not on create.
- `yerk workspace ensure` moved to `yerk project ensure`. There is no `yerk workspace` command.

## [0.1.2] - 2026-12-08

JSON/YAML resources follow the CUE domain model (`yerk/v1alpha1`); path and lookup can run over many locations in one process.

### Improvements

- `yerk path --all` dumps every catalog workspace and live replica path in one process (`LocationIndex` with `--output json|yaml`).
- `yerk lookup` accepts many paths (args or `-` stdin); mixed misses fail the command.

### Breakages

- Resource `apiVersion` is `yerk/v1alpha1` (RFC 039). JSON/YAML shapes follow the CUE domain model:
  nested `workspace` (path, presence, placement); replica views use `name` for the catalog project (not `project`);
  status `change`/`head` are typed objects, omitted when not probed; `ProjectStatus` is facts-only (no `overall` / default-replica snapshot);
  `ToolConfig.workspaceDefaults` replaces `workspace`; `ConfigResolve` nests path/style/bound on `workspace`;
  `DirContext` no longer copies placement or status overall. Table rollups stay printer-only.

## [0.0.2] - 2026-11-01

Inspect dumps that were human-only now share the `--output` surface.

### Improvements

- `catalog show --output json|yaml` emits a `Catalog` resource.
- `config show --output json|yaml` emits a `ToolConfig` resource (host file, workspace style, domains, host project rows, state dir).
- `envvars --output json|yaml` emits an `EnvVars` resource (live names, values, `set` / `extra`).
- `--output table` (or omit) keeps the existing human table or key/value layout on all three.

## [0.0.1] - 2026-10-02

First tagged release.

### Improvements

- Host catalog of projects (`catalog.toml`) with required `domain`, closed tag vocabulary, and `yerk://` identifiers.
- Host placement from `config.toml` (`[domains]`, optional `[[projects]]` path and style overrides) and bound project state.
- Commands: `status`, `path` / `resolve`, `get` / `lookup` (and noun forms), `workspace ensure`, `materialize`, `replica create`, `config` (`path` / `show` / `resolve`), `state update`, `catalog`, `context` / `context dir`, `envvars`, `version`.
- `--output json|yaml|table` on `get`, `lookup`, `status`, `context`, and `config resolve`.
- GitHub Release plus packslip-signed linux/x64 archive.

[Unreleased]: https://github.com/salotz/yerk/compare/v0.4.4...HEAD
[0.4.4]: https://github.com/salotz/yerk/compare/v0.4.3...v0.4.4
[0.4.3]: https://github.com/salotz/yerk/compare/v0.3.3...v0.4.3
[0.3.3]: https://github.com/salotz/yerk/compare/v0.2.3...v0.3.3
[0.2.3]: https://github.com/salotz/yerk/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/salotz/yerk/compare/v0.1.2...v0.2.2
[0.1.2]: https://github.com/salotz/yerk/compare/v0.0.2...v0.1.2
[0.0.2]: https://github.com/salotz/yerk/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/salotz/yerk/releases/tag/v0.0.1
