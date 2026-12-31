# 027. Project and replica lifecycle

## Status

Accepted (2026-12-09)

Amended (2026-12-10): destroy confirmation (VCS hang-around, `--force`,
TTY `yes`); `workspace destroy` cascades replicas by default
(`--workspace-only` keeps refuse); default locals method is `link`.
This slice assumes `workspace-dir` placement.

Amended (2026-12-30): replica prepare is **files only**. Git LFS
skip-smudge is not a host `[[projects]]` flag and is not part of
classify/prepare/unprepare. It belongs on the hook surface.

Amended (2026-12-31): hook runner is [ADR 030](./030-lifecycle-hooks.md)
(hybrid jobs in host config; no builtins in v1).

## Context

Two happy paths:

1. Project not on disk → one command, **default replica** fully set up
   (host-locals included).
2. Existing project → one command, **new replica** fully set up.

Atoms already exist for some edges (`workspace ensure`, top-level
`materialize`, `replica create`) and were mixed with a later hook surface
and a planned `yerk locals install`. Filesystems are inconsistent, so
observed state and intended transitions must be separate: **classify**
from disk into state files; **mutators** walk edges.

This ADR freezes the machines, commands, classify job, host-local
**prepare**, and materialize nesting. The hook runner is
[ADR 030](./030-lifecycle-hooks.md).

## Decision

### Two machines

Change status (`dirty`, `ahead`, …) is **orthogonal**. Style bind
(ADR 013) is a **side effect** of the first successful mutator, not a
lifecycle state. Presence (`missing` | `present` | `invalid`) stays the
cheap disk probe; lifecycle is the richer FSM.

**Project** (`declared` | `workspace` | `prepared` | `invalid`):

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

| State | Disk |
| --- | --- |
| `declared` | Cataloged. Workspace path missing. |
| `workspace` | Workspace directory exists. Not prepared. |
| `prepared` | Workspace is prepared. |
| `invalid` | Path exists, not a usable workspace directory. |

Catalog row **stays** on destroy. Workspace dir is gone.

**Replica** (`absent` | `present` | `prepared` | `invalid`):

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

| State | Disk |
| --- | --- |
| `absent` | Checkout path missing. |
| `present` | Usable git checkout. Not prepared. |
| `prepared` | Replica is prepared. |
| `invalid` | Path exists, not a usable checkout. |

Story 1 **does** create the default replica (`absent → present`).

Replica presence is **not** a project state.

**Skip / classify:** if there is nothing to install (missing library tree,
empty trees), classify as already **prepared** once the
prior state is reached (workspace dir exists → project `prepared`;
usable checkout → replica `prepared`). Locals **drift** (bytes differ)
is not a lifecycle state.

**Invalid:** observed junk. No mutator except **destroy**. Operator
fixes the path, then `yerk state update`. Composers **stop** on invalid.

**Hooks** are jobs on transitions, not states. Going to prepared is
**preparing**. Pre/post points and the runner are
[ADR 030](./030-lifecycle-hooks.md).

### Classify (`yerk state update`)

Not an edge. Not a checkout mutator. No top-level `yerk update`.

`yerk state update [id …] | --all` does **both**:

1. Existing placement **rebind** (ADR 013).
2. Lifecycle **classify**: best-guess project + replica states from disk,
   write them into the same per-project file.

File (unchanged path):

```text
$XDG_STATE_HOME/yerk/projects/<domain>/<project>/state.json
```

Extend the JSON object; do **not** add a second product root. Sketch:

```json
{
  "apiVersion": "yerk/v1alpha1",
  "workspaceStyle": "workspace-dir",
  "boundAt": "…",
  "updatedAt": "…",
  "lifecycle": {
    "project": "prepared",
    "replicas": {
      "main": "prepared"
    }
  }
}
```

- Rebind must **preserve** `lifecycle`.
- Classify must **preserve** `workspaceStyle` / timestamps except
  `updatedAt`.
- Successful mutators refresh classified fields for that project/replica
  so operators are not forced to classify after every edge.
- Missing `state.json`: classify still infers; write on update. Style
  bind remains first successful mutator (ADR 013).
- Destroy does **not** delete the binding file (style stays sticky).
  Project lifecycle becomes `declared`; replica keys become `absent`
  or are omitted.

Prepared inference: dest paths for library files **exist** (files or
symlinks). Byte equality is not required. Git-config side effects (LFS
skip-smudge and similar) are **not** part of classify.

### Commands

**Composers** (idempotent; stop on invalid):

| Story | Command | Walks |
| --- | --- | --- |
| 1 | `yerk project ready <id>` | `project ensure` → `project prepare` → `replica create` (default) → `replica prepare` |
| 2 | `yerk replica ready <id> <replica>` | `replica create` (idempotent; worktree auto-bootstraps default) → `replica prepare` |

**Atoms:**

| Command | Edge |
| --- | --- |
| `yerk project ensure` | `declared → workspace` (mkdir only; ADR 009) |
| `yerk project prepare` | `workspace → prepared` |
| `yerk project unprepare` | `prepared → workspace` |
| `yerk project destroy` | any → `declared` (cascade replicas; `--workspace-only` refuses) |
| `yerk replica create` | `absent → present` (already-present success; worktree auto-bootstraps default) |
| `yerk replica prepare` | `present → prepared` |
| `yerk replica unprepare` | `prepared → present` (checkout stays) |
| `yerk replica destroy` | any → `absent` |

No user-facing `yerk locals …`. Prepare **is** that job. Atoms do **not**
auto-prepare; composers chain the edges. No `--no-locals` on materialize.

Bulk selectors on mutate commands stay XOR (ids / `--all` / `--tag` /
`--domain`) where those flags already exist. `replica create` and
`replica ready` stay single-replica. `project ready` is one project
(optional later `--all`; not required to ship the composer).

### Nest `materialize`; DWIM

Public command is **`yerk replica materialize`**. Move the current
top-level cobra command under `replica`. Keep bulk `--all` / `--tag` /
`--domain` and default-replica expansion when the replica arg is omitted.

**DWIM** when dest is **absent**:

| Condition | Behavior |
| --- | --- |
| `--method clone` | Clone catalog remote (explicit independent clone) |
| `--method worktree` | Worktree from main; **hard error** if main missing/invalid (same as create) |
| Target is the **default replica** | Clone catalog remote |
| Default replica checkout is **present** | Worktree from main |
| Else | Clone catalog remote |

Dest **present** (usable) → success (bootstrap idempotency). Dest
**invalid** → error (do not destroy).

`replica create` stays fail-if-exists spin-out; default method
`worktree`; no auto-materialize of main (ADR 016).

**Top-level `yerk materialize`:** remove as a working command. Ship a
**hidden** alias that **errors** with “use `yerk replica materialize`”
for one release, then drop. No silent alias that still mutates.

### Prepare (host-local library)

Authoring store. Configurable root; default
`${YERK__CONFIG_DIR}/projects` else `$XDG_CONFIG_HOME/yerk/projects`.

```text
<locals.root>/<domain>/<name>/
  workspace/          → project workspace
  replica/            → replica root
  hosts/<host>/
    workspace/
    replica/          → overlay; host wins per relative path
```

No manifest. Relative path is dest. Reject `..` escape. Missing
`<domain>/<name>/` or missing overlay → **success, write nothing**.
Host overlay wins per path after the common tree. No deep TOML/INI merge.

Config (host-only; catalog stays portable):

```toml
[host]
name = "mantis"

[locals]
root = "~/.bimker/lib/configs/yerk/projects"  # optional
method = "link"                               # copy | link; default link

[[projects]]
name = "darpa-nodes"
domain = "examol"
```

Env (register when implementing): `YERK__HOST`, `YERK__LOCALS_ROOT`,
`YERK__LOCALS_METHOD`. Host name: env → `[host] name` → short hostname.
Unknown host still applies common trees.

Install method: **link** default (absolute symlink to the library
source via `linkfarm apply`, [028](./028-locals-use-linkfarm.md));
**copy** is opt-in. Same-bytes / same-target → success no-op. Different
**untracked** dest → error unless `--force`. **Git-tracked** replica dest
→ error (`--force` does not override). Refuse writing
`<dest>/.local/yerk/config.toml` (ADR 013 placement): omit it from the
install set; do not fail the rest of prepare. Never `git add`.

Workspace prepare requires the workspace directory (ensure first); does
not mkdir. Replica prepare requires a usable checkout. Prepare installs
library files only. Git LFS skip-smudge and other host-tool adapters
are **hooks** ([ADR 030](./030-lifecycle-hooks.md)), not in-process
special cases.

Unprepare removes dest files the library maps (untracked only).
Checkout / workspace dir stay.
Replica unprepare of a **missing** path is an error (wrong replica name
is not a silent no-op).

Bimker is dogfood, not a product dependency.

### Destroy

From **every** state, including invalid and prepared.

- `replica destroy` → `absent`. Remove the checkout (`git worktree remove`
  when it is a linked worktree and main is present; otherwise remove the
  path). Catalog row stays.
- Before delete, confirm when the replica has **VCS hang-around** state:
  dirty or untracked working tree (gitignored paths do not count;
  yerk-managed library dests are not “untracked hang-around”). Independent
  clones also confirm if ahead of upstream or have no upstream. Linked
  worktrees: dirty working tree only (commits stay in the shared git dir).
  TTY: print the reason and require `yes`. No TTY: fail closed unless
  `--force`. `--force` skips confirmation. Unknown extra files and locals
  drift are out of scope.
- `workspace destroy` → `declared`. **Default:** destroy each live replica
  (same guards; non-main first, then main), then remove the workspace
  directory. `--workspace-only`: refuse unless every replica is `absent`.
  Catalog and `state.json` style bind stay.
- Destroy math in this amendment assumes **workspace-dir**. Other styles
  stay implemented but are frozen (no new destroy special cases).

### Out of this ADR

- Top-level `yerk update` or revived `yerk ensure`
- User-facing `yerk locals …`
- Hook runner → [ADR 030](./030-lifecycle-hooks.md) (no in-process
  adapters here)
- `pull` / `push`
- Agent derivatives as replicas
- Templating / secret injection
- RFC 26 workspace `.local` as a second automatic source
- Locals drift as a status column
- Bimker as a dependency

## Consequences

- Amend ADR 009: ensure stays mkdir-only; prepare/destroy are siblings;
  no auto-prepare on ensure.
- Amend ADR 013: `state update` classifies lifecycle as well as rebind;
  `state.json` gains `lifecycle`.
- Amend ADR 016: materialize lives under `replica`; DWIM as above; create
  unchanged.
- Amend ADR 003: default library under the config dir; root is
  `[locals].root` / `YERK__LOCALS_ROOT`. The old
  `projects/<name>/locals/` sketch is superseded by the domain/name tree.
- Domain spine: states, edges, composers; noun **Local** in near-term;
  drop “stage locals later”.
- CUE: `#ProjectLifecycle` / `#ReplicaLifecycle` scalars.
- New package `internal/locals` at implement time. Tests: temp dirs only
  (ADR 007).
- Docs how-tos after composers ship. Example library trees are fake
  (no host DVC paths in-repo).
- Host-local-staging and materialize-dwim **intents** are absorbed here.
  Do not ship `yerk locals install`.

## Related

- [003](./003-config-xdg-and-env.md) — XDG / default library fallback
- [007](./007-examples-and-host-local-data.md) — no host fixtures in-repo
- [009](./009-workspace-subcommand-and-ensure-scope.md) — ensure mkdir-only
- [013](./013-placement-policy-and-host-state.md) — state.json / rebind
- [014](./014-host-local-path-model.md) — host paths
- [016](./016-replica-create.md) — create vs materialize
- [030](./030-lifecycle-hooks.md) — hook runner
- [domain-and-near-term.md](../domain-and-near-term.md)
