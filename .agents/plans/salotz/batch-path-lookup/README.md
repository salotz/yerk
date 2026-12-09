# Plan index — batch-path-lookup

Ephemeral plan: make **forward path dumps** and **reverse path lookup** fast
enough for interactive Emacs (jumps, classifiers) without a stale session cache.

Org card: [yerk implement faster batch path lookup](yerk://personal/salotz-org/master/notes/todo/backlog/20261113T230648--yerk-implement-faster-batch-path-lookup__devel_yerk.org).
Blocks Emacs file-prompt jumps ([20261028T164400](yerk://personal/salotz-org/master/notes/todo/backlog/20261028T164400--file-prompt-jumps-via-yerk-and-bookmarks__emacs_bimker.org)).

| File | Role |
|------|------|
| [plan.md](./plan.md) | Goals, diagnosis, phases, exit criteria |
| [decisions.md](./decisions.md) | **Only** Q&A inbox (`Q*`) |
| [checklist.md](./checklist.md) | Execution track |
| [../todo.md](../todo.md) | Owner index |

## Phase order

| # | Phase | Status |
|---|--------|--------|
| 0 | Lock **Q8 first** (name-tags vs new style), then Q1–Q7 | pending |
| 1 | ADR 018 amendment (and 015 lookup roots) | pending |
| 2 | Internal path index + name-tags path math | pending |
| 3 | CLI bulk path + batch lookup + tests | pending |
| 4 | CUE / docs / host dogfood timing | pending |

## Protocol

- Do not implement until Q1–Q7 are locked enough to draft the ADR.
- No git stage/commit unless asked.
- Never cite `Q*` in product code.
- Prefer additive API: do not change existing `ProjectInfo` / `ReplicaInfo` /
  `ProjectStatus` field meanings.
- Close-out: delete this folder; update owner `todo.md`.
