# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
with modifications from [salotz RFC 002](https://github.com/salotz/rfcs/tree/master/rfcs/salotz.002_semantic-changelog)
(Growth Versioning `B.R.G`; [ADR 023](./design/decisions/023-growth-versioning.md)).
Audience is end users.

## [Unreleased]

### Improvements

- Packslip signer pin lives in `.config/packslip_signer_fingerprint.str` (`mise run packslip:pin`; README `cat`s that file).
- Subprojects are nested `yerk://` segments after the replica (`domain/project/replica/alpha/green`; ADR 026). Sentinel `.prjx-subproject.str` (name in file contents). Catalog `[subproject].sentinels`: omit → default, `[]` → none, list replaces. `yerk get`, `lookup`, `path --all`, `project subprojects`, and `replica subprojects`.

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

[Unreleased]: https://github.com/salotz/yerk/compare/v0.1.2...HEAD
[0.1.2]: https://github.com/salotz/yerk/compare/v0.0.2...v0.1.2
[0.0.2]: https://github.com/salotz/yerk/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/salotz/yerk/releases/tag/v0.0.1
