# Checklist — lifecycle

## Phase 0 — ADR

- [x] Q8–Q13 answered or explicitly deferred ([decisions.md](./decisions.md))
- [x] ADR drafted (`design/decisions/027-project-and-replica-lifecycle.md`)
- [x] Amend pointers: 003, 009, 013, 016
- [x] Domain spine: states, edges, commands
- [x] Operator accept (keep going)

## Phase 1 — State classify

- [x] State files record project + replica lifecycle states
- [x] `yerk state update` classifies from disk (no checkout mutate)
- [x] Tests: missing / present / prepared / invalid / empty library

## Phase 2 — Nest materialize

- [x] `yerk replica materialize` (behavior of today’s top-level)
- [x] Top-level `materialize` per Q11
- [x] Help, envvars command paths, tests

## Phase 3 — Prepare / unprepare

- [x] Library load (Q8)
- [x] `workspace prepare` / `unprepare`
- [x] `replica prepare` / `unprepare`
- [x] ~~LFS skip-smudge on replica prepare (host flag)~~ withdrawn 2026-12-30: files only; LFS is a future hook
- [x] Tests: copy, missing library, unprepare, tracked-file refuse

## Phase 4 — Destroy

- [x] `replica destroy` from any replica state
- [x] `workspace destroy` (Q10)
- [x] Tests: refuse invalid policies; catalog row remains

## Phase 5 — Composers

- [x] `yerk project ready` (story 1)
- [x] `yerk replica ready` (story 2; DWIM per Q9)
- [x] Idempotent re-run tests

## Phase 6 — Docs / close-out

- [x] How-tos: both stories + manual atom path
- [x] README / commands reference
- [ ] Examples fake library tree (ADR 007)
- [x] Durable ADR + spine; no `Q*` in product
- [ ] Delete this folder; update [../todo.md](../todo.md)
