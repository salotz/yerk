# salotz plans

Owner index for `.agents/plans/salotz/`.
Work-process: agent-guidelines personal work-process (In Progress / Backlog only).

One logical feature (or tight feature set) per plan folder. Do not merge
unrelated tracks into a single “mega plan.”

## In Progress

### host-local-staging

Design-only: install host-local files (DVC `config.local`, etc.) into
workspaces and replicas from a **configurable library root** (this host:
bimker); host identity; lifecycle vs `ensure`; **git-config locals**
(LFS skip-smudge). **Next:** lock Q1–Q13 in decisions.md, then ADR
(025 is path index).
Plan: [./host-local-staging/](./host-local-staging/).

## Backlog

### materialize-dwim

Make `yerk materialize` the DWIM / declarative replica-ensure verb: worktree
when main is present; independent clone only behind a hurdle. Incident:
`materialize … md-next-workflow` cloned LFS instead of worktreeing existing
`darpa-nodes/main`. **Next:** lock Q1–Q8, then a new ADR (025 is path index).
Plan: [./materialize-dwim/](./materialize-dwim/).

### install-distribution

Version stamp + GH Release + **packslip** on `v*` tags (ADR 024). `v0.1.2` live
with `packslip.sigstore.json`. **Pin:** `.config/packslip_signer_fingerprint.str`
(`mise run packslip:pin`). **Still optional/open:** multi-OS (Q2); `go install`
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
