# salotz plans

Owner index for `.agents/plans/salotz/`.
Work-process: agent-guidelines personal work-process (In Progress / Backlog only).

One logical feature (or tight feature set) per plan folder. Do not merge
unrelated tracks into a single “mega plan.”

## In Progress

### batch-path-lookup

One-process path dump + index so Emacs can drop the stale status cache.
**Shipped:** `yerk path --all` (`LocationIndex`) + batch `yerk lookup`
(ADR 025). Live replicas only; no tag/domain DSL. **Next:** close-out
when operator asks (delete folder).
Plan: [./batch-path-lookup/](./batch-path-lookup/).

### host-local-staging

Design-only: install host-local files (DVC `config.local`, etc.) into
workspaces and replicas from a **configurable library root** (this host:
bimker); host identity; lifecycle vs `ensure`; **git-config locals**
(LFS skip-smudge). **Next:** lock Q1–Q13 in decisions.md, then ADR.
Plan: [./host-local-staging/](./host-local-staging/).

## Backlog

### materialize-dwim

Make `yerk materialize` the DWIM / declarative replica-ensure verb: worktree
when main is present; independent clone only behind a hurdle. Incident:
`materialize … md-next-workflow` cloned LFS instead of worktreeing existing
`darpa-nodes/main`. **Next:** lock Q1–Q8, then ADR (025 is path-index).
Plan: [./materialize-dwim/](./materialize-dwim/).

### install-distribution

Version stamp + GH Release + **packslip** on `v*` tags (ADR 024). `v0.1.2` live
with `packslip.sigstore.json`. **Packslip pin unblocked:** CLI 1.12.0 has
`packslip pin` and `verify --pin` (was missing in 1.4.0). **Next:** pin a
trusted bundle and publish `ps1_…` in README (+ ADR 024 / development.md).
Do not hand-derive pins. **Still optional/open:** multi-OS (Q2); `go install`
(Q5); install how-to polish.
Plan: [./install-distribution/](./install-distribution/).

### sync-verbs-design

Design-only ADR for `pull` / `push` (no CLI stubs). Carried from
initial-feature-series Phase 9.
Plan: [./sync-verbs-design/](./sync-verbs-design/).

### status-filter-list-color

Status UX: convenience filters (`--dirty`, `--present`, …), later `--status=`
(same engine as tags; **deferred**), `yerk status --replicas` cross-project
listing, TTY color on presence/change. **Next:** lock Q1–Q10, then ADR.
Plan: [./status-filter-list-color/](./status-filter-list-color/).

### tag-boolean-select

Design-only ADR for boolean / expression bulk select over catalog tags
(e.g. `science AND NOT deprecated`). Lean: small DSL or flags first; CEL
deferred unless predicates grow past tags. No CLI stubs. Status atoms
(`--status=`) wait on this engine ([status-filter-list-color](./status-filter-list-color/)).
Plan: [./tag-boolean-select/](./tag-boolean-select/).

### parallel-change-probes

Parallelize status git change probes (limit, stable order, fake adapter tests).
Plan: [./parallel-change-probes/](./parallel-change-probes/).

### domain-model-glossary

Canonical glossary of product nouns; cross-links from docs hubs.
Plan: [./domain-model-glossary/](./domain-model-glossary/).

### domain-spine-architecture-move

Rename/move `design/domain-and-near-term.md` → architecture home; rewire links.
May bundle link pass with glossary.
Plan: [./domain-spine-architecture-move/](./domain-spine-architecture-move/).

### docs-deadwood-cleanup

Stale docs inventory/fix + reusable agent cleanup checklist/role.
Plan: [./docs-deadwood-cleanup/](./docs-deadwood-cleanup/).

## Done (recent)

### ci-pipelines

Closed 2026-12-09. Check workflow shipped (`.github/workflows/ci.yml`);
operator confirmed remote green. Plan folder removed.

### initial-feature-series

Closed 2026-10-02. Phases 0–8 shipped. Plan folder removed. Sync design and
distribution tracks split into the backlog plans above (not one combined plan).

### distribution-and-followons

Never executed as a mega-plan; **split** 2026-10-02 into ci-pipelines (In
Progress), install-distribution, sync-verbs-design, and the former backlog
items as first-class plan folders.
