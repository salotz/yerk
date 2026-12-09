# Checklist — batch-path-lookup

## Phase 0 — Decisions

- [x] **Q8 locked** (host symlink + workspace-dir; no yerk style)
- [x] **Q1 locked** (`yerk path --all` only; no tag/domain/select DSL)
- [x] Q2–Q7 locked ([decisions.md](./decisions.md))

## Phase 1 — ADR

- [x] Draft ADR 025: path index, bulk `path --all`, batch lookup
- [x] Amend ADR 015 lookup: match replica roots (not workspace-prefix only)
- [x] Do not amend ADR 018 for bimker
- [x] No field-meaning changes on existing Info/Status kinds
- [x] Operator accept (“Questions answered. Go”)

## Phase 2 — Internal index

- [x] Build path index once per command (`layoutFor` once per project)
- [x] Replica roots recorded even when outside workspace
- [x] Lookup uses longest root on that index
- [x] Unit tests: live-only dump; name-tags main_dir; project-dir sibling; symlink leaf; single-id path unchanged

## Phase 3 — CLI

- [x] `yerk path --all` + `--output` on bulk only (no `--tag` / `--domain`)
- [x] Batch `yerk lookup` (all-or-error; `-` stdin)
- [x] CLI tests for human line output vs json envelope

## Phase 4 — Models / docs / dogfood

- [x] CUE `#Kind` + `LocationIndex`
- [x] Help / how-to / command reference
- [x] Time dump vs the plan.md table on this host catalog (~6 ms `path --all --output json`; 42 projects / 45 live replicas)

## Close-out

- [x] Success criteria in plan.md
- [ ] Delete folder; update todo (leave until operator asks to close)
