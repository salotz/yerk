# Reference: Commands

Status: **stub**

## Authority

For flags and per-command help text, prefer:

```sh
yerk --help
yerk <command> --help
```

This page will summarize the stable command set and point at help, not fork
a second full flag dump.

## Command set (near-term)

| Command | Role | Notes |
| --- | --- | --- |
| `status` | Project or replica presence + change | multi-project: overall rollup; one project: all live replicas; one replica: single row; `--tag` / `--domain`; `--presence-only`; `--network`; `--output json\|yaml\|table` |
| `path` / `resolve` | Print workspace path, or replica path when distinguisher given | `path <id>` → workspace; `path <id> <replica>` or `id/replica` → checkout |
| `project ensure` | Create project workspace dirs only | project ids, `--all`, `--tag`, or `--domain`; no replica leaf; no git |
| `project prepare` / `unprepare` / `destroy` | Host-locals on the workspace; teardown | destroy cascades replicas; `--workspace-only` refuses if any remain; `--force` skips VCS confirm (ADR 027); `--no-hooks` skips jobs (ADR 030) |
| `replica create` | Idempotent checkout | `replica create <id> [replica]`; already-present ok; worktree auto-bootstraps default replica; `--method clone` independent |
| `replica prepare` / `unprepare` / `destroy` | Host-locals on a checkout; teardown | destroy confirms VCS hang-around unless `--force`; `--no-hooks` skips jobs (ADR 030) |
| `project ready` | Story 1 composer | ensure → prepare → create default replica → replica prepare |
| `replica ready` | Story 2 composer | create (idempotent) → replica prepare |
| `get` / `project\|replica get` | One-resource info by id | project, replica, or nested subproject (ADR 015/026); `--output json\|yaml\|table` |
| `lookup` / `project\|replica lookup` | Path → `yerk://` URI (default); full resource with `--output json\|yaml` | ADR 015/019 |
| `context` / `context dir` | Agent dumps (tool or directory) | `--output json\|yaml\|table`; compose lookup + placement + short status (ADR 017) |
| `config` | Tool config path / show / resolve | `config show` → `ToolConfig`; `config resolve <project-id>` → `ConfigResolve`; `--output json\|yaml\|table`; samples in `examples/` |
| `state update` | Rebind host project state from ambient | project ids or `--all`; optional `--workspace-style`; creates or overwrites `state.json` |
| `catalog` | Catalog path / show (table + declared tags) | `catalog show --output json\|yaml\|table` → `Catalog`; samples in `examples/`; ADR 010 |
| `envvars` | Live env values for this process | docs: `yerk help envvars`; `--output json\|yaml\|table` → `EnvVars` |
| `version` | Print version identity | |

## See also

- [How to check status](../how-to/check-status.md)
- [How to get project info](../how-to/get-project-info.md)
- [How to materialize a replica](../how-to/materialize-a-replica.md)
- [How to create a replica](../how-to/create-a-replica.md)
- [Lifecycle hooks](../how-to/lifecycle-hooks.md)
- [Identifiers](../explanation/identifiers.md)
- [Catalog reference](./catalog.md)
- [ADR 005](../../design/decisions/005-cli-help-and-envvars.md)
- [ADR 009](../../design/decisions/009-workspace-subcommand-and-ensure-scope.md)
- [ADR 010](../../design/decisions/010-catalog-tag-vocabulary.md)
- [ADR 011](../../design/decisions/011-api-resources.md)
- [ADR 012](../../design/decisions/012-identifiers-and-yerk-uri.md)
- [ADR 015](../../design/decisions/015-get-and-lookup.md)
- [ADR 016](../../design/decisions/016-replica-create.md)
- [ADR 017](../../design/decisions/017-agent-context-dumps.md)
- [ADR 019](../../design/decisions/019-output-formats.md)
- [ADR 020](../../design/decisions/020-git-adapter-subprocess.md)
- [ADR 025](../../design/decisions/025-path-index-and-bulk-path.md)
- [ADR 026](../../design/decisions/026-subproject-identity.md)
- [ADR 029](../../design/decisions/029-catalog-stores.md)
- [How to resolve stores](../how-to/resolve-stores.md)
- [How to dump agent context](../how-to/agent-context.md)
