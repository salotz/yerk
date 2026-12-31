# 030. Lifecycle hooks

## Status

Accepted (2026-12-31)

Amended (2026-12-31): jobs are opt-in (`[hooks].enable` ∪ domain ∪
`[[projects]].hooks`). Events are `<part>.<atom>.<phase>`. No job `match`.
No tag dispatch.

Amends [027](./027-project-and-replica-lifecycle.md) (hook runner; reserved
pre/post points become this schema).
Amends [003](./003-config-xdg-and-env.md) (`YERK__DATA_DIR`, `YERK__HOOKS`,
`XDG_DATA_HOME`).
Amends [004](./004-config-and-catalog-split.md) (jobs live in host
`config.toml` only).

## Context

ADR 027 reserved pre/post points on lifecycle atoms and left the runner
out. Prepare is files only. Host-tool adapters (Git LFS skip-smudge,
direnv allow, mise trust, pitchfork reverse-proxy) are the same class:
processes on transitions, not in-process special cases and not locals
library files.

Operators need to attach **commands** and **scripts** at those points.
A later library of common adapters is useful; nothing is so core to yerk
that it belongs **inside the binary** today.

This ADR freezes the runner contract. It does not ship contrib scripts
and does not embed builtins.

## Decision

### Jobs

Host `config.toml` only. Not catalog. Job **bodies** are never under
`[[projects]]`; only **enablement ids** are.

A declared job does not run until enabled. Default is nobody.

```toml
[hooks]
timeout = "60s"          # optional; default 60s
enable = ["mark"]        # optional host-wide; omit = nobody

[[hooks.jobs]]
id = "mark"
on = ["project.prepare.post"]
run = ["touch", "./hooked"]

[[hooks.jobs]]
id = "mise-trust"
on = ["replica.prepare.post"]
run = ["mise", "trust"]

[[hooks.jobs]]
id = "git-user-config-examol"
on = ["replica.prepare.post"]
run = ["git", "config", "user.email", "you@examol.example"]

[domain.examol]
hooks = ["git-user-config-examol"]

[[projects]]
name = "thing"
domain = "personal"
hooks = ["mise-trust"]
```

A job has:

- `id` — unique in this file (logging / errors). Same token as enable lists.
- `on` — one or more events (closed vocabulary below).
- **exactly one** of `run` or `use`.

No job-level `match`. No tag enablement (annotations later).

Empty `[[hooks.jobs]]` (or missing `[hooks]`) is success: nothing runs.
Unknown TOML keys on a job are a load error.

Order is TOML array order. Same event, serial. First failure stops the
rest of that phase.

### Enablement

Additive union for one project:

`[hooks].enable` ∪ `[domain.<domain>].hooks` ∪ matching `[[projects]].hooks`

`[domains]` path roots are unchanged (ADR 014). Domain hook lists sit on
`[domain.<name>]` next to store overlays (ADR 029).

Unknown job id in an enable list is a load error. v1 is additive only
(no subtract). Catalog does not list job ids.

A declared job whose id is not in the union is skipped (not an error).

### `run` vs `use`

**`run`** is argv for a **command already on `$PATH`**.

- `run[0]` is a command **name**: no `/`, no `\`, not `.` / `..`, no
  leading `.`.
- Remaining elements are arguments (no implicit shell).
- Example: `run = ["git", "lfs", "install", "--local", "--skip-smudge"]`.

**`use`** is an **id** resolved only in trusted roots (below).

- Id: `^[a-z0-9]+(-[a-z0-9]+)*$`.
- Optional prefix: `config:<id>` or `data:<id>`.
- Unqualified `use = "<id>"` searches **config, then data**.
- No `builtin:` prefix until a builtin exists.
- No absolute or relative filesystem paths.

`use` XOR `run` is required. Both or neither is a load error.

### Script roots

Yerk execs a `use` file from these roots only:

| Root | Path | Who writes it |
| --- | --- | --- |
| **config** | `${YERK__CONFIG_DIR}/hooks/<id>` | host-authored (next to `config.toml`) |
| **data** | `${YERK__DATA_DIR}/hooks/<id>` | installed packs (copy, later SAPM) |

`YERK__DATA_DIR` defaults to `$XDG_DATA_HOME/yerk` (else
`~/.local/share/yerk`).

One **regular file** per id (symlink to a file is ok). If the bare name
is missing, `hooks/<id>.sh` is the alias. The file must be executable.
Exec is the file itself (shebang); yerk does not wrap `sh`.

**Not** script roots: locals library, replica/workspace trees, catalog
remotes, `$PATH` plugin names (`yerk-hook-*`), arbitrary absolute paths,
`contrib/hooks/` on disk at runtime.

Presence of a file does **not** run it. Only a job with `use` does.
Missing `use` id after search is an error (fail closed). Missing hooks
directories are fine.

### Builtin vs contrib vs data

| Layer | In the binary? | v1 |
| --- | --- | --- |
| **builtin** | `go:embed` | **empty**. No embed. No `builtin:` prefix. |
| **contrib** | no | optional files in this repo later; **not** searched; **not** auto-installed |
| **data** | no | installation path for extra / contrib copies |
| **config** | no | host scripts |

Git LFS skip-smudge, direnv allow, and mise trust are **contrib
candidates**, not builtins. They stay operator jobs (`run` or a `use`
file the operator placed). SAPM, if it exists later, only **writes**
`YERK__DATA_DIR/hooks/`; it does not run jobs.

### Events

Closed set. Form `<part>.<atom>.<phase>` (matches CLI: `yerk project prepare`
→ `project.prepare.pre` / `project.prepare.post`).

`<phase>` is `pre` (before the atom mutates) or `post` (after it succeeds).

Atoms:

`project.ensure` · `project.prepare` · `project.unprepare` · `project.destroy` ·
`replica.create` · `replica.prepare` · `replica.unprepare` · `replica.destroy`

No `ready` event. Composers (`project ready`, `replica ready`) fire
whatever each atom fires. No `materialize` event (`yerk materialize` is
the hidden error alias; create is the atom). No events on classify,
`state update`, status, path, get, or store commands.

Workspace destroy that cascades replicas: each `replica.destroy` (with
its hooks), then `project.destroy`.

Guards and destroy confirmation run **before** `*.pre` hooks. A refused
atom (invalid, missing, declined confirm) runs no hooks.

### When they run

Fire on **atom invocation**, not on FSM delta. `yerk replica prepare` on
an already-prepared replica still runs `replica.prepare.post` jobs.
Scripts and `run` commands must be **idempotent**.

```text
pre jobs  →  atom  →  post jobs
```

- **pre fails:** atom does not run; command fails.
- **post fails:** atom already happened; lifecycle state stays at the new
  value; command fails. No implicit rollback. Undo is a job on
  unprepare/destroy.
- Atom error after pre succeeded: no post jobs.

Timeout: `[hooks].timeout` (Go duration string), default `60s`. Timeout
is failure.

cwd: workspace path for `project.*`, replica path for `replica.*`.

### Environment

Hook payload uses `YERK_HOOK_*` so it does not collide with knobs
(`YERK__*`).

```text
YERK_HOOK_EVENT=replica.prepare.post
YERK_HOOK_DOMAIN=examol
YERK_HOOK_PROJECT=nodes
YERK_HOOK_REPLICA=main
YERK_HOOK_PATH=/abs/path
YERK_HOOK_URI=yerk://examol/nodes/main
YERK_HOOK_FROM=present
YERK_HOOK_TO=prepared
```

`YERK_HOOK_REPLICA` / replica URI are empty on project atoms.
`FROM` / `TO` are the lifecycle labels for that machine (ADR 027).

### Skip

`--no-hooks` on mutate commands (atoms and composers).
`YERK__HOOKS=0` disables jobs for the process.

### Locals vs hooks

Unchanged split: locals **install files**; hooks **exec processes**.
Do not put hook scripts in the locals library. Pitchfork **files** may
be locals; pitchfork **apply** is a hook.

## Out of this ADR

- Any builtin embed
- Shipping contrib adapters
- `yerk hooks install` CLI
- SAPM as a runtime dependency
- PATH plugin discovery
- Drop-in auto-run of everything in `hooks/`
- Shell strings as the primary `run` form
- Jobs in catalog (ids or bodies)
- Tag enablement (`[tag.*.hooks]`); annotations later
- Job-level `match`
- Subtract / disable lists
- Implicit rollback on post failure
- Hook events on store/sync verbs

## Consequences

- Implement in `internal/hooks` (load jobs, resolve `use`, exec).
  Lifecycle mutators in `internal/project` call the runner; they do not
  grow per-adapter branches.
- Register `YERK__DATA_DIR`, `YERK__HOOKS`, and `XDG_DATA_HOME` in
  `internal/envvars` and `.appinfo/meta.toml` (ADR 005).
- `--no-hooks` on ensure/prepare/unprepare/destroy/create/ready.
- Tests: temp `YERK__CONFIG_DIR` / `YERK__DATA_DIR` only (ADR 007).
- Examples: commented jobs in `examples/config.toml`. No host scripts
  in-repo.
- Domain spine: hooks are specified (this ADR); they are still not
  states.
- CUE: host TOML file schema stays out of `design/models` (same as other
  config tables). Add types only if a dump kind needs them.
