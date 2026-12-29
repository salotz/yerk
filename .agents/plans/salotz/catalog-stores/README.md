# Plan index — catalog-stores

Ephemeral plan: catalog **stores** and **repositories** (RFC 34 vocabulary),
bindings from domain / tag / project, host URL overlays in `config.toml`,
and a read-only CLI.

Replica: [`yerk://personal/yerk/stores`](yerk://personal/yerk/stores)
([`/home/salotz/tree/personal/devel/yerk/stores`](/home/salotz/tree/personal/devel/yerk/stores)).

| File | Role |
|------|------|
| [plan.md](./plan.md) | Goals, schema, CLI, phases |
| [decisions.md](./decisions.md) | **Only** Q&A inbox (`Q*`) |
| [checklist.md](./checklist.md) | Execution track |
| [../todo.md](../todo.md) | Owner index |

## Phase order

| # | Phase | Status |
|---|--------|--------|
| 0 | Schema + CLI lock | done (Q1 CLI, Q2 selector URI) |
| 1 | ADR | pending |
| 2 | Load / validate TOML | pending |
| 3 | CLI (`store`, `project store`) | pending |
| 4 | Docs + examples | pending |

## Protocol

- No git stage/commit unless asked.
- Never cite `Q*` in product code.
- Q&A only in [decisions.md](./decisions.md).
- Do not ship CLI stubs without behavior.
- One execute chunk per “go”.
- No rclone/DVC/hooks/dispatch in this plan.
