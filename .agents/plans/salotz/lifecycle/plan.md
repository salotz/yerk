# Plan: project and replica lifecycle

## Context

Operators want two happy paths:

1. Project not on disk → one command, default replica fully set up
   (host-locals included).
2. Existing project → one command, new replica fully set up.

Atoms stay for composability and debug. Composers walk the edges.

Change status (`dirty`, `ahead`, …) is **not** this machine.

Related (design input, do not run as parallel implement tracks):

- host-local-staging: library layout, LFS skip-smudge. User-facing
  verb here is **prepare**, not `yerk locals install`.
- materialize-dwim: `replica materialize` should worktree when main is
  present. Story 2 depends on that.
- org card `20261114T212900` (replica lifecycle hooks): hooks are
  **on transitions**, not a third state. First implement may only
  reserve the points.

## Goals

1. ADR for lifecycle states, edges, commands, state-file classify.
2. Implement atoms, then composers, with tests (temp dirs only).
3. Host-local library install is how **prepare** works.
4. Domain spine + how-tos match the stories below.

## Non-goals

- Top-level `yerk update` or revived `yerk ensure`
- User-facing `yerk locals …`
- Shipping `pull` / `push`
- Hook framework / direnv / mise / editor adapters (points only)
- Agent derivatives (not replicas)
- Templating or secret injection in the library
- Bimker as a product dependency

---

## State machines

`update` is **not** an edge. Destroy is from **every** state.
Hooks fire on transitions (user scripts). Invalid is observed junk.

### Project

```text
                 ensure              prepare
     declared ──────────► workspace ──────────► prepared
         ▲                    ▲                     │
         │                    └──── unprepare ──────┘
         │                    │
         │                    ▼
         └──────────────── invalid
         ▲
         └──── destroy (from every state) → declared
```

Catalog row stays on destroy. Workspace dir is gone.

| State | Disk |
|---|---|
| `declared` | Cataloged. Workspace path missing. |
| `workspace` | Workspace directory exists. Not prepared. |
| `prepared` | Workspace is prepared. |
| `invalid` | Path exists, not a usable workspace dir. |

**Preparing the workspace** = `workspace → prepared`.

### Replica

```text
                    materialize / create           prepare
          absent ────────────────────────► present ──────────► prepared
            ▲                                 ▲                     │
            │                                 └──── unprepare ──────┘
            │                                 │
            │                                 ▼
            └──────────── invalid ◄───────────┘
            ▲
            └──── destroy (from every state) → absent
```

Story 1 **does** create the default replica (`absent → present`).

| State | Disk |
|---|---|
| `absent` | Checkout path missing. |
| `present` | Usable git checkout. Not prepared. |
| `prepared` | Replica is prepared. |
| `invalid` | Path exists, not a usable checkout. |

**Preparing the replica** = `present → prepared` (host-locals + LFS
skip-smudge if flagged). Unprepare strips that; checkout stays.

If there is nothing to install, classify as already `prepared`.

---

## Commands

### Composers

| Story | Command | Walks |
|---|---|---|
| 1 | `yerk project ready <id>` | workspace ensure → workspace prepare → replica materialize default → replica prepare |
| 2 | `yerk replica ready <id> <replica>` | create (worktree if main `present`) → replica prepare |

Idempotent. Stop on `invalid`.

### Atoms

| Command | Edge |
|---|---|
| `yerk workspace ensure` | project `declared → workspace` (exists) |
| `yerk workspace prepare` | `workspace → prepared` |
| `yerk workspace unprepare` | `prepared → workspace` |
| `yerk workspace destroy` | any → `declared` |
| `yerk replica materialize` | `absent → present` (move from top-level `materialize`) |
| `yerk replica create` | `absent → present`, fail if dest exists (exists) |
| `yerk replica prepare` | `present → prepared` |
| `yerk replica unprepare` | `prepared → present` |
| `yerk replica destroy` | any → `absent` |

No separate locals command. Prepare **is** that job.

### Classify

`yerk state update [id …]` — read the tree, write state files
(lifecycle classification **and** existing placement bind). Not a
mutator of checkouts. No top-level `yerk update`.

---

## Host-local library (prepare)

Authoring store. Configurable root; default
`${YERK__CONFIG_DIR}/projects` else `~/.config/yerk/projects`.

```text
<locals.root>/<domain>/<name>/
  workspace/          → project workspace
  replica/            → replica root
  hosts/<host>/
    workspace/
    replica/          → overlay; host wins per relative path
```

No manifest. Relative path is dest. Missing tree = success, write
nothing. LFS skip-smudge is a host `[[projects]]` flag, not a library
file. This host may set `[locals] root` to bimker; yerk does not
hardcode bimker.

Unprepare removes files prepare wrote (and reverses skip-smudge if
this plan owns that).

---

## Feel-check stories (`examol/darpa-nodes`)

Library: `…/projects/examol/darpa-nodes/replica/.dvc/config.local`.
Start: project `declared`, replicas `absent`.

**Story 1 composer**

```sh
yerk project ready darpa-nodes
cd "$(yerk path darpa-nodes main)"
```

**Story 1 by hand**

```sh
yerk workspace ensure darpa-nodes
yerk workspace prepare darpa-nodes
yerk replica materialize darpa-nodes
yerk replica prepare darpa-nodes main
```

**Story 2 composer** (after story 1)

```sh
yerk replica ready darpa-nodes md-next-workflow
cd "$(yerk path darpa-nodes md-next-workflow)"
```

**Story 2 by hand**

```sh
yerk replica create darpa-nodes md-next-workflow
yerk replica prepare darpa-nodes md-next-workflow
```

Unprepare / destroy as in the session walkthrough. Workspace destroy
only when replicas are `absent` (proposed).

---

## Implementation notes

- ADR 027 drafted as **Proposed**. Amend 009 (ensure still mkdir-only),
  013 (`state update` meaning), 016 (materialize nest + DWIM as decided),
  003 (library default).
- Domain spine: lifecycle table; verbs; drop “stage locals”.
- Move cobra `materialize` under `replica`; keep a hidden top-level
  alias only if Q says so.
- State files under `$XDG_STATE_HOME/yerk` (extend existing
  `state.json` or sibling — lock in ADR, not a second product root).
- Tests: temp dirs only (ADR 007).
- Example project in docs: portable fake, not real DVC paths.

## Phases

See [README.md](./README.md) phase table and [checklist.md](./checklist.md).

## Success

- Both stories work in tests and how-tos
- Manual atom path works
- Unprepare / destroy match the machines
- `yerk state update` classifies without mutating checkouts
- Top-level `materialize` gone (or hidden alias only)
- Spine + ADR landed; this folder deletable
