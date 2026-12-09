# Decisions inbox — host-local-staging

Plan-local Q&A only. Durable outcome: ADR under `design/decisions/` (next
unused number; 025 is path index).
Do **not** cite `Q*` in product code.

Full design: [design.md](./design.md).

## Open queue

| ID | Status | Topic |
|----|--------|--------|
| Q1 | proposed | Library root (configurable; XDG default) |
| Q2 | proposed | Host identity |
| Q3 | proposed | Host overlay vs required `<host>/` segment |
| Q4 | proposed | CLI names (`locals install`) |
| Q5 | proposed | Copy vs symlink |
| Q6 | proposed | Overwrite / tracked-file policy |
| Q7 | proposed | Auto-install on materialize / replica create |
| Q8 | proposed | Composer (`project ready` / top-level `ensure`) |
| Q9 | proposed | Workspace dest vs reserved `.local/yerk/` |
| Q10 | proposed | Missing library / missing host overlay |
| Q11 | proposed | `workspace ensure` auto-install? |
| Q12 | proposed | Git LFS skip-smudge |
| Q13 | proposed | Bimker is dogfood, not a product dependency |

## Locked

_(none yet)_

---

## Q1 — Library root

First pass: `$XDG_CONFIG_HOME/yerk/project-configs/<domain>/<project>/<host>/`.

ADR 003 sketch: `projects/<name>/locals/`.
Oct 7: hardcode `$XDG_CONFIG_HOME/yerk/projects/<domain>/<name>/…`.

This session: authoring store on this host is bimker. Configure yerk to
look there.

**Proposed:** `[locals].root` in `config.toml` (env `YERK__LOCALS_ROOT`).
Unset → `${YERK__CONFIG_DIR}/projects` (else `$XDG_CONFIG_HOME/yerk/projects`).

Layout under the root (not a sibling silo `project-configs/`):

```text
<locals.root>/<domain>/<name>/{workspace,replica,hosts/<host>/{workspace,replica}}/
```

No catalog paths. Portable samples later under `examples/` with a fake
host (ADR 007).

This host dogfood (not in the ADR as required):

```toml
[locals]
root = "~/.bimker/lib/configs/yerk/projects"
```

### Answer


### Notes

Agent lean: match state identity (`domain` + `name`); config = *where* the
library is; files = operator-authored; state = tool bindings.

---

## Q2 — Host identity

Need a stable **host name** for overlays (laptop `mantis` vs HPC). Glossary
host name ≠ always the kernel hostname.

**Proposed:** resolve `YERK__HOST` → `config.toml` `[host] name` → short
hostname. Document as a product noun. Register `YERK__HOST` in envvars /
`.appinfo` when implementing.

### Answer


### Notes


---

## Q3 — Host overlay vs required path segment

First pass always had `…/<host>/`.

**Proposed:** common `workspace/` and `replica/` plus optional
`hosts/<host>/` overlay (host wins per relative path). HPC with no overlay
dir is a no-op, not an error.

### Answer


### Notes


---

## Q4 — CLI names

First pass: `stage` (fuzzy). Domain spine internal verb: stage locals.
Oct 7: parent `yerk locals`; verb `apply`.
This session: operator said **install**.

**Proposed:** parent `yerk locals`; verb `install`. Internal verb
**install locals**.

```text
yerk locals install <project-id>              # workspace
yerk locals install <project-id> <replica>    # replica
```

No top-level `stage` / `inject` / `apply` in v1.

### Answer


### Notes


---

## Q5 — Copy vs symlink

Replica install can copy bytes or link to the library.
Symlink: one edit, all worktrees; dangling if the library root moves;
matches bimker setups. Copy: simple; drift if someone edits one replica.

**Proposed:** product default **copy**. `[locals].method = "link"` and
`--method copy|link` in v1 (not a follow-on). Absolute symlink targets.

### Answer


### Notes


---

## Q6 — Overwrite policy

**Proposed:** write if missing; identical bytes/target = success; different
**untracked** = error unless `--force`; **tracked** = always error; never
`git add`. `--dry-run` lists planned writes. Refuse path escape and
writing ADR 013 placement `config.toml`.

### Answer


### Notes


---

## Q7 — Auto-install on replica mutators

The pain is forgetting install after worktrees.

**Proposed:** after successful `materialize` and `replica create`, install
replica locals for that distinguisher. `--no-locals` opt-out. Empty library
= skip (success). Already-present replica on materialize still runs install
(idempotent).

### Answer


### Notes


---

## Q8 — Lifecycle composer

First pass: bundle into `ensure`. ADR 009 removed top-level `ensure` and
locked `workspace ensure` = mkdir only. Materialize-DWIM wants `materialize`
as declarative replica ensure.

**Proposed:** document the lifecycle in the ADR **now**. Do **not** ship a
composer in the first implement plan. Candidate later: `yerk project ready`
(not a quiet revival of `yerk ensure` without an ADR that amends 009).

### Answer


### Notes


---

## Q9 — Workspace destination for staged library

First pass: `<project>/.local/config/yerk/…` and `<project>/mise.toml`.
ADR 013 reserves `<dir>/.local/yerk/config.toml` for placement.

**Proposed:** workspace-scoped library files go exactly where `workspace/`
relative paths say (so `mise.toml` at workspace root is allowed).
Recommend operators put yerk-owned extras under `.local/config/yerk/` not
`.local/yerk/`. Install never writes placement `config.toml`.

### Answer


### Notes


---

## Q10 — Missing overlay

**Proposed:** no `<root>/<domain>/<name>/` tree, or no matching
`hosts/<this>/` and no common files → install succeeds, writes nothing.
Unknown project id is still an error (catalog resolve).

### Answer


### Notes


---

## Q11 — Auto-install on `workspace ensure`

**Proposed:** **no**. Keep ADR 009 (mkdir only, no git, no extra file
policy). Workspace locals are `yerk locals install <id>` or a future
composer.

### Answer


### Notes


---

## Q12 — Git LFS skip-smudge

Some LFS remotes should not smudge on every checkout on this host.
That is `git lfs install --local --skip-smudge` (shared `.git/config`,
all worktrees), not a working-tree file.

**Proposed:** host `[[projects]]` flag `lfs_skip_smudge = true` (config,
not catalog). Applied during **replica** install (explicit or auto).
Missing `git-lfs` → warn, do not fail file install. `--no-git-config`
skips. Workspace-only install does not touch git config.

### Answer


### Notes


---

## Q13 — Bimker vs product

This host will keep the library under `~/.bimker/lib/configs/yerk/projects`
and point `[locals].root` there. Bimker already symlinks
`config.toml` / `catalog.toml` into XDG.

**Proposed:** yerk **never** imports bimker as a concept. ADR documents a
configurable root + XDG default. Dogfood layout lives in workspace-local
`yerk/.agents/host-yerk-config.md` and bimker setups — not as a required
path in product docs. Do not change bimker in the yerk implement plan
until the operator asks.

### Answer


### Notes


---

## Constraints from product

- No unimplemented CLI stubs.
- Catalog remains portable (no host file blobs, no `path`).
- Tests: temp dirs only (ADR 007).
- `workspace ensure` scope is ADR 009 unless this ADR explicitly amends it.
- Placement dir-local `.local/yerk/config.toml` (ADR 013) is not the locals
  library.
- Do not cite plan-local Q ids in product code or ADRs as `Q*`.
- Git adapter stays subprocess (ADR 020); file install is filesystem, not
  git, except a tracked-file check and LFS argv.
- Domain-model CUE refactor is **not** a gate for this installer. Hook
  framework is (org card `20261114T212900`).

## Changelog

- 2026-10-07 — opened Q1–Q11 with proposed defaults from first-pass iteration.
- 2026-10-07 — Q12 Git LFS skip-smudge (git-config local, host flag).
- 2026-11-23 — Q12 body filled; Q1 root configurable; Q4 verb `install`;
  Q5 copy default + link in v1; Q13 bimker dogfood; design.md written.
