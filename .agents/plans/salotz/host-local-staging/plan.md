# Plan: host-local staging / install (design only)

## Context

Creating session replicas (worktrees) is cheap; remembering to copy
**host-local** files into each one is not. The repeating incident is DVC
`config.local` (cache dir, link types) present on `main` and missing on every
new worktree. Same class of files: direnv `.envrc.local`, mise local overlays,
editor/host paths, anything that must not be committed.

Product already anticipated this:

- [design/goals.md](../../../../design/goals.md) — “Staging local configuration”
- [design/domain-and-near-term.md](../../../../design/domain-and-near-term.md) —
  noun **Local (config)**; verb later (this plan: **install locals**)
- [ADR 003](../../../../design/decisions/003-config-xdg-and-env.md) — later
  `~/.config/yerk/projects/<name>/locals/`
- RFC 26 (domain-local `.local` beside a collection) and RFC 28 (PRJX
  `.local` at a project root)

Idea note (org, 2026-09-25): workspace `.local` propagate; **or** files under
the tool config dir; **or** “dotfiles or any other location.”

Operator first-pass (2026-10-07): library under the yerk config dir; command
`stage`; lifecycle composer `ensure`.

**This session (2026-11-23):** the authoring store on this host is **bimker**.
Configure yerk to look at that tree. A yerk command **installs** files into
checked-out project workspaces and replicas. Yerk does not own bimker and
does not hardcode `~/.bimker`.

Concrete design: [design.md](./design.md). Policy Qs: [decisions.md](./decisions.md).

Product rule: do not ship CLI stubs without behavior. This plan produces an
**ADR** (and pointers). Implementation is a **separate** plan after accept.

---

## Goals

1. Accepted **ADR** for host-local file install: configurable library root,
   host identity, workspace vs replica targets, copy/link, idempotency, CLI
   atoms, LFS skip-smudge as git-config (not a file).
2. Written **lifecycle** (ordered steps) in the ADR / domain spine — even if
   the composer command is deferred.
3. Clear **non-goals** (templates, hook framework, RFC 26 as the only store,
   sync of locals across hosts, bimker as a product dependency).
4. Handoff: implement plan folder or explicit backlog defer.

## Non-goals (this plan)

- Implementing any new cobra commands
- Templating (`{{cache_dir}}`), secret injection, git-crypt
- A general hook system (note integration *points* only; org card
  `20261114T212900` waits on the domain-model refactor)
- Changing `workspace ensure` into a file copier (ADR 009 stays mkdir-only)
- Reviving top-level `yerk ensure` in the same breath as the atoms
- Pull/push (sync-verbs-design)
- Materialize DWIM — only how locals attach after a replica exists
- Committing host-private DVC paths as examples (ADR 007)
- Editing bimker in this plan (dogfood config is a later operator edit)

---

## Iteration

### What to keep (from Oct 7)

| Item | Keep |
| --- | --- |
| Host-specialized files (laptop vs HPC) | Yes — host is a real noun |
| Split **workspace** locals vs **replica** install | Yes |
| Lifecycle as an ordered list | Yes — document even before a composer |
| DVC `config.local` as the motivating file | Yes |
| Missing library / missing-on-HPC is success | Yes |
| Do not name the verb `stage` | Yes — git index collision |
| Do not overload `workspace ensure` | Yes (ADR 009) |
| Reserve `.local/yerk/` for placement (ADR 013) | Yes |
| Auto-install after materialize / replica create | Yes |
| Later hooks | Integration points only |

### What changed (this session)

**1. Library root is configured, not implied.**

Oct 7 put the SSOT at `$XDG_CONFIG_HOME/yerk/projects/<domain>/<name>/`.
That is still the **default** when unset (aligns ADR 003 / state identity).

This host authors the files in bimker (`lib/configs/…`). Yerk grows:

```toml
[locals]
root = "~/.bimker/lib/configs/yerk/projects"
method = "copy"   # or link
```

Env: `YERK__LOCALS_ROOT`, `YERK__LOCALS_METHOD`. Bimker is **dogfood**, not
a product dependency.

**2. CLI verb is `install`, not `apply`.**

Parent still `yerk locals`. Operator language this session is install
(bimker setups “install” tracked trees onto the host). Internal docs drop
`stage`.

**3. Copy is the product default; link is first-class.**

Bimker setups usually symlink. Product default stays **copy** (no dangling
when the library is absent on another machine). `[locals].method = "link"`
or `--method link` for SSOT-in-bimker.

**4. Do not invent a sibling silo `project-configs/`.**

Layout under the root is still identity-shaped:

```text
<locals.root>/<domain>/<name>/{workspace,replica,hosts/<host>/{workspace,replica}}/
```

---

## Proposed model (defaults for Qs)

See [design.md](./design.md) for schema, algorithm, packages, tests, and
implement sequence. Short form:

- **Library:** configurable root; default `${YERK__CONFIG_DIR}/projects`.
- **Host:** `YERK__HOST` → `[host] name` → short hostname; overlay optional.
- **Install:** copy or link; missing dest create; same bytes no-op;
  different untracked error unless `--force`; tracked always error.
- **CLI:** `yerk locals install <id> [replica]`.
- **Auto:** after `materialize` / `replica create`; not after
  `workspace ensure`.
- **LFS:** host `[[projects]] lfs_skip_smudge`; applied on replica install.
- **Composer / hooks:** document only.

---

## Phases

### Phase 0 — Policy

Lock Qs in [decisions.md](./decisions.md) (include Q12 LFS and Q13 library
root / bimker).

**Exit:** enough to write the ADR without re-asking mid-draft.

### Phase 1 — ADR

Draft **ADR 025** (number at write time; next after 024 unless another
plan lands first). Update domain spine: noun Local, verb install locals,
lifecycle table. Amend ADR 003 path sketch. Cross-link ADR 007, 009, 013,
014.

Operator accept → implement plan. Reject/revise stays in this folder.

### Phase 2 — Handoff

- Spawn `host-local-staging-implement` **or** backlog defer in owner todo.
- Do not add cobra commands in this plan.
- How-to stub only after the command ships.

---

## Success criteria

- [ ] Qs locked or explicitly deferred with default
- [ ] ADR accepted (or rejected with rationale)
- [ ] Domain spine lifecycle + locals noun/verb updated **when ADR accepted**
- [ ] No CLI stubs from this plan
- [ ] Owner todo reflects implement vs defer
- [ ] Plan folder removable at close

## Immediate next step

Phase 0: operator lock or flip the proposed bundle in
[decisions.md](./decisions.md). Design text is in [design.md](./design.md).
