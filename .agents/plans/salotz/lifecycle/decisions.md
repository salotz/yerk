# Decisions inbox — lifecycle

Plan-local Q&A only. Durable outcome: ADR under `design/decisions/`.
Do **not** cite `Q*` in product code.

## Open queue

| ID | Status | Topic |
|----|--------|--------|
| Q1 | locked | User stories |
| Q2 | locked | States (no hooks-as-state; no ready vs prepared) |
| Q3 | locked | Prepare / unprepare |
| Q4 | locked | Destroy from any state |
| Q5 | locked | Classify is `yerk state update` |
| Q6 | locked | Command surface (composers + atoms) |
| Q7 | locked | Prepare is host-locals (no `yerk locals`) |
| Q8 | locked | Library layout |
| Q9 | locked | `replica materialize` DWIM (worktree if main present) |
| Q10 | locked | Workspace destroy if replicas exist |
| Q11 | locked | Top-level `materialize` alias |
| Q12 | locked | Hooks in first implement |
| Q13 | locked | Relation to host-local-staging / materialize-dwim folders |

## Locked

Session 2026-12-09 chat. Operator answers summarized under each **Answer**.
Q8–Q13 locked 2026-12-09 on “execute implementation” (proposed defaults).

---

## Q1 — User stories

**Proposed:** two composers only.

### Prompt

Is the happy path exactly:

1. `yerk project ready <id>` — not local, default replica fully set up
2. `yerk replica ready <id> <replica>` — new replica fully set up

### Answer

Yes. Story 1 **creates** the default replica. That is the default
behavior.

### Notes

Atoms remain for the manual path.

---

## Q2 — States

**Proposed:** project `declared | workspace | prepared | invalid`;
replica `absent | present | prepared | invalid`. Hooks are not states.

### Prompt

Split `prepared` vs `ready` for hooks?

### Answer

No. Hooks run on **state transitions** (user-defined scripts). Going
to prepared is **preparing** (“preparing the workspace”, “preparing
the replica”).

### Notes

Invalid is observed (path junk). Classify infers it.

---

## Q3 — Prepare / unprepare

### Prompt

Is prepare reversible?

### Answer

Yes. Unprepare rolls back preparations (e.g. pull out host-local
files). Project: `prepared → workspace`. Replica: `prepared → present`
(checkout stays).

### Notes


---

## Q4 — Destroy

### Prompt

From which states?

### Answer

Destroy from **any** other state (including invalid and prepared).
Project destroy → `declared`. Replica destroy → `absent`.

### Notes

Workspace destroy vs live replicas is Q10.

---

## Q5 — Classify vs update

### Prompt

Name of “look at the tree, write state files”? Not a transition.

### Answer

Same as existing **`yerk state update`**. No top-level `yerk update`
(that word usually means something else). Wider job: placement bind
**and** lifecycle classify. Does not mutate checkouts.

### Notes


---

## Q6 — Command surface

### Prompt

Where do materialize and composers live?

### Answer

- Composers: `yerk project ready`, `yerk replica ready`
- `materialize` is a **subcommand of replica**: `yerk replica materialize`
- Workspace: ensure, prepare, unprepare, destroy
- Replica: materialize, create, prepare, unprepare, destroy
- `replica create` stays fail-if-exists spin-out
- `replica materialize` is the `absent → present` atom (bootstrap / DWIM)

### Notes

Feel-check walkthrough is in [plan.md](./plan.md).

---

## Q7 — Locals command

### Prompt

`yerk locals install` vs prepare?

### Answer

Prepare **is** installing host-locals (and LFS skip-smudge if flagged).
No user-facing `yerk locals …` in this plan.

### Notes


---

## Q8 — Library layout

**Proposed:** keep the 2026-11-23 host-local-staging tree.

```text
<locals.root>/<domain>/<name>/{workspace,replica,hosts/<host>/{workspace,replica}}/
```

Configurable root; default under config dir. No manifest. Missing
library = success. LFS flag on host `[[projects]]`, not a file.
Bimker is dogfood only.

### Answer

Yes. Keep that tree. Default root
`${YERK__CONFIG_DIR}/projects` else `$XDG_CONFIG_HOME/yerk/projects`.
Copy default; link allowed. Host overlay wins per relative path.

### Notes

Operator said “okay” in the mockup session; locked on execute.

---

## Q9 — Materialize DWIM

**Proposed:** `yerk replica materialize <id> <replica>` worktrees from
main when main is `present`; independent clone only with an explicit
hurdle. Absorbs materialize-dwim intent. `replica create` still
fail-if-exists.

### Answer

Yes. Hurdle is `--method clone`. Default replica (or main missing) still
clones from the catalog remote.

### Notes

Story 2 composer uses **create** (skip if dest present). DWIM is for the
materialize atom so a named replica does not clone LFS when main exists.

---

## Q10 — Workspace destroy with replicas

**Proposed:** refuse `workspace destroy` unless all replicas are
`absent`. Destroy replicas first.

### Answer

Yes. Refuse unless every replica is `absent`.

### Notes


---

## Q11 — Top-level `materialize` alias

**Proposed:** remove public top-level `yerk materialize`. Hidden
no-op-help alias that errors with “use `yerk replica materialize`”
for one release, then drop. No silent alias that still works.

### Answer

Yes. Hidden error-alias one release, then drop. No silent working alias.

### Notes


---

## Q12 — Hooks in first implement

**Proposed:** document pre/post points on ensure, prepare, unprepare,
materialize, create, destroy. Do **not** ship a hook runner in the
first implement chunks. Org card stays the consumer backlog.

### Answer

Yes. Document points only. No runner in this plan.

### Notes


---

## Q13 — Other plan folders

host-local-staging is In Progress (design-only, Qs still open).
materialize-dwim has a folder but sits on the owner backlog.

### Prompt

Leave those folders until this ADR lands, then delete/supersede?
Or fold their remaining Qs in here now?

### Answer

Leave the folders until this ADR is **accepted**. Do not fold their
remaining Qs into this inbox (intents already absorbed). Do not
execute those plans in parallel. After accept: they are **superseded**.
Delete both folders at this plan’s close-out (phase 6), with
[../todo.md](../todo.md). Never ship `yerk locals install`.

### Notes


---

## Q14 — Workspace destroy with live replicas (revises Q10)

**Proposed:** default `yerk workspace destroy` destroys each live replica
(same guards as replica destroy), then the workspace directory.
`--workspace-only` restores Q10: refuse unless every replica is `absent`.

Cascade order: non-main replicas first, then main (existing “no live
siblings” rule), then remove workspace dir.

Catalog row and `state.json` style bind still stay.

### Prompt

Accept cascade as the new default, and `--workspace-only` for the old
refuse?

### Answer

Yes. Cascade is the default. `--workspace-only` restores Q10 refuse.

### Notes

Cascade order: non-main replicas, then main, then remove workspace dir.
No extras walk (Q15/Q18). Catalog row and style bind stay.

---

## Q15 — Destroy confirmation

**Proposed:** before deleting, prompt when a replica is VCS-dirty.

### Answer

Yes, with a cut: **do not handle unknown files** this slice. Confirm
only on replica VCS hang-around:

- Porcelain dirty (modified / staged / untracked-not-ignored).
- Independent clones also if ahead of upstream or no upstream.
- Linked worktrees: dirty working tree only (commits stay in the shared
  git dir).
- Gitignored paths do not prompt.

TTY: print what would be lost, require explicit yes.
No TTY: fail closed unless `--force`.
`--force`: skip prompt, still destroy.
Later: elicitation protocol; this slice is stdin confirm only.

VCS details go through today’s git adapter. A generic change-status
protocol is an idea card, not a blocker.

Workspace sidecar / unknown-file confirm is Q18 (later).

### Notes

Stow-managed links are not “unknown.” Destroy unlinks them with the
tree. No drift compare.

---

## Q16 — How we know a staged local is “ours”

**Proposed:** symlink / stow-like. No hash store.

### Answer

Yes. **Only manage placed symlinks** (file-level, absolute, into the
library). Do not detect extras. Do not solve copy drift.

Default `[locals].method` is **`link`**. `copy` remains opt-in and is
out of the destroy-guard design.

No GNU stow directory folding. `os.RemoveAll` does not follow
symlinks.

### Notes

Revises Q8’s copy default. ADR 003/027 need the method default
amended at implement.

---

## Q17 — Workspace styles in this work

**Proposed:** destroy and remaining lifecycle work assume
`workspace-dir` only. Keep the `workspace_style` field. Do not extend
or plan around `name-tags` / `project-dir` here. Reintroduce styles
later.

### Answer

Yes. Remove `name-tags` as something this feature work plans around.
Operator only wants `workspace-dir`. Keep the field.

### Notes

Do **not** delete ADR 018 or existing style math in the same destroy
chunk (this host still has `name-tags` rows). Freeze: no new
style-specific destroy logic. Hiding/rejecting other styles is a
later ADR if wanted.

---

## Q18 — Hang-around extras / well-known workspace layout

**Proposed:** configurable detection of unmanaged workspace/replica
files, with good defaults, documented by RFCs for `workspace-dir`
layout and well-known components. `.gitignore` is insufficient
(those files are often exactly the ignored ones).

### Answer

Later. Out of this slice. Do not scan unknown files now.

### Notes

Idea/RFC track, not destroy v1. Destroy v1: VCS dirty prompt + unlink
our stow links + cascade.

---

## Changelog

- 2026-12-09 — opened from lifecycle design session; Q1–Q7 locked
  from chat; Q8–Q13 remaining.
- 2026-12-09 — Q8–Q13 locked on execute (proposed defaults); ADR 027
  drafted as Proposed.
- 2026-12-10 — Q14–Q16 proposed (destroy cascade, confirm, symlink
  ownership).
- 2026-12-10 — Q14–Q18 locked from chat: cascade default; VCS dirty
  confirm only; stow links + default `link`; `workspace-dir` only
  for this work; extras/RFC later. VCS protocol idea filed on the
  yerk project board.
- 2026-12-30 — withdraw LFS skip-smudge from prepare (Q7 host flag).
  Prepare is files only. LFS is a future hook, not an in-process
  special case. Durable: ADR 027 amendment.
