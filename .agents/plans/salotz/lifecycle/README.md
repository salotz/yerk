# Plan index — lifecycle

Ephemeral plan: project and replica **lifecycle** as state machines,
CLI atoms + composers, host-local **prepare**, and `yerk state update`
as classify. Execute after ADR accept.

Session 2026-12-09: operator user stories, FSM, command surface.
Library layout from host-local-staging / idea note (not redesigned here).

| File | Role |
|------|------|
| [plan.md](./plan.md) | Goals, machines, commands, stories, phases |
| [decisions.md](./decisions.md) | **Only** Q&A inbox (`Q*`) |
| [checklist.md](./checklist.md) | Execution track |
| [../todo.md](../todo.md) | Owner index |

## Phase order

| # | Phase | Status |
|---|--------|--------|
| 0 | Lock remaining Qs; ADR + domain spine | done (ADR 027 accepted) |
| 1 | State files + `yerk state update` classify | done |
| 2 | Move `materialize` under `yerk replica` | done |
| 3 | Prepare / unprepare (workspace + replica) | done |
| 4 | Destroy | done |
| 5 | Composers `project ready` / `replica ready` | done |
| 6 | Docs + close-out | in progress (how-tos updated; folder still live) |

## Protocol

- No git stage/commit unless asked.
- Never cite `Q*` in product code.
- Q&A only in [decisions.md](./decisions.md).
- Do not ship CLI stubs without behavior.
- One execute chunk per “go”.
