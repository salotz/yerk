# Implementation design — host-local install

Plan-local design for the first shippable slice.
Promote to [design/decisions/](../../../../design/decisions/) as an ADR
after Qs lock (next unused ADR; 025 is path index).
Do not cite `Q*` in the ADR or in product code.

Operator revision (this session): the **authoring store is not
`$XDG_CONFIG_HOME/yerk/projects`**. On this host it lives in bimker.
Yerk is **configured to look at a library root**, then **installs**
those trees into project workspaces and replicas.

---

## 1. Problem

Creating session replicas (worktrees) is cheap; remembering host-local
files is not.

Motivating file: DVC `.dvc/config.local` (cache dir, link types, extra
remotes). Present on `main`, missing on every new worktree. Gitignored
on purpose.

Same class:

- direnv `.envrc.local`, mise local overlays
- editor/host paths
- anything that must not be committed

A second class is **not a working-tree file**: Git LFS skip-smudge is
`git lfs install --local --skip-smudge` in `.git/config`. Shared across
worktrees. Once per project on a host.

Related later (not this slice): direnv/mise allow, editor workspace
import. Those attach at the same lifecycle point via a future hook
surface ([org: replica lifecycle hooks](yerk://personal/salotz-org) note
`20261114T212900`). This slice is **files + optional git-config**, not
a hook framework.

---

## 2. Prior art (what we keep / change)

| Source | Keep | Change |
| --- | --- | --- |
| Idea note (2026-09-25) “Staging local configuration” | Two dests (workspace vs replica); DVC example; “dotfiles or any location” | Do not treat XDG `projects/<name>/locals/` as the only store |
| Goals / domain spine | Noun **Local (config)**; lifecycle after materialize | Internal verb **install locals** (not `stage`; git collision) |
| ADR 003 path sketch | Config dir can grow a default library | Default is a **fallback**, not SSOT |
| ADR 007 | No host blobs in the yerk repo; examples fake | Library lives **outside** the product tree |
| ADR 009 | `workspace ensure` = mkdir only | Do not auto-install on ensure |
| ADR 013 | `.local/yerk/config.toml` is placement | Install never writes that file |
| ADR 014 | Host knobs on `config.toml` `[[projects]]` | LFS flag lives there, not catalog |
| Oct 7 plan | Overlay merge; overwrite policy; auto after replica mutators | Library **root is configured**; CLI **install**; bimker is dogfood |
| Bimker `lib/setups/yerk.sh` | Tracked trees, setups install onto the host | Yerk does the project/replica install; bimker only **holds** the library |

Yerk does **not** depend on bimker. Bimker is this operator’s git-tracked
place to put the library. Other hosts point `[locals].root` wherever they
keep the files (or use the XDG default).

---

## 3. Product model

### Nouns

| Noun | Meaning |
| --- | --- |
| **Locals library** | Operator-authored directory tree. Location is a **host config knob**. |
| **Library root** | Absolute directory. Children are `<domain>/<name>/…`. |
| **Host name** | Overlay key. Not required to equal kernel hostname. |
| **Workspace locals** | Files whose destination is the **project workspace** (not a git checkout). |
| **Replica locals** | Files whose destination is a **replica root** (untracked, inside the checkout). |
| **Install** | Copy or link library files onto a destination tree. Idempotent. |
| **Git-config local** | Host-only git config applied to a repo (LFS skip-smudge). Not a file in the library. |

### Split of stores (unchanged product rule)

| Store | Owns |
| --- | --- |
| `catalog.toml` | Portable *what* (no host blobs, no paths) |
| `config.toml` | Host *how*: placement, **library root**, host name, per-project knobs |
| Locals library | Opaque files to install (DVC config, etc.) |
| `$XDG_STATE_HOME/yerk` | Tool-written bindings (not the library) |

---

## 4. Config schema

`config.toml` (host-only):

```toml
[host]
name = "mantis"          # overlay key; optional

[locals]
# Where the library lives. Optional.
# Unset → ${YERK__CONFIG_DIR}/projects
#         (else ${XDG_CONFIG_HOME}/yerk/projects)
root = "~/.bimker/lib/configs/yerk/projects"
# How to install files: copy | link. Default copy.
method = "copy"

# Optional per-project host knobs (existing [[projects]] rows):
[[projects]]
name = "darpa-nodes"
domain = "examol"
lfs_skip_smudge = true
```

Env (register in `internal/envvars` + `.appinfo/meta.toml` when implementing):

| Var | Meaning |
| --- | --- |
| `YERK__HOST` | Overlay host name (wins over `[host] name`) |
| `YERK__LOCALS_ROOT` | Library root (wins over `[locals].root`) |
| `YERK__LOCALS_METHOD` | `copy` \| `link` (wins over `[locals].method`) |

Host name resolve: `YERK__HOST` → `[host] name` → short hostname
(`os.Hostname()`, strip domain). Unknown host still applies **common**
`workspace/` and `replica/` trees; overlay `hosts/<name>/` is used only
when the resolved name matches a directory.

Go types (sketch, `internal/config`):

```go
type Config struct {
    Host      Host          `toml:"host"`
    Workspace Workspace     `toml:"workspace"`
    Locals    Locals        `toml:"locals"`
    Domains   map[string]string `toml:"domains"`
    Projects  []HostProject `toml:"projects"`
}

type Host struct {
    Name string `toml:"name"`
}

type Locals struct {
    Root   string `toml:"root"`   // empty → default under config dir
    Method string `toml:"method"` // empty → copy
}

type HostProject struct {
    // existing fields…
    LFSSkipSmudge bool `toml:"lfs_skip_smudge,omitempty"`
}
```

Catalog stays portable. No library paths, no LFS flag.

---

## 5. Library layout

Convention is the mapping. **No manifest in v1.**

```text
<locals.root>/
  <domain>/
    <name>/
      workspace/                 # dest: project workspace
        .local/config/yerk/…     # operator-chosen relative paths
      replica/                   # dest: replica root
        .dvc/config.local
      hosts/
        <host>/
          workspace/
          replica/
            .dvc/config.local    # overlay; host wins per relative path
```

Merge: **common then host overlay**, file-level. Host file replaces the
same relative path. No deep TOML/INI merge (opaque blobs).

Rules:

- Relative paths under `replica/` are relative to the replica root.
- Relative paths under `workspace/` are relative to the project workspace.
- `hosts/` is an overlay key, never copied as a dest path.
- Missing `<domain>/<name>/` or missing overlay → **success, write nothing**.
- Unknown **project id** (not in catalog) is still an error.

Recommend operators **not** put files at `.local/yerk/config.toml`
(ADR 013 placement). Prefer `.local/config/yerk/…` for yerk-owned extras.
Install **refuses** to write `<dest>/.local/yerk/config.toml`.

This host’s dogfood (not product-required):

```text
~/.bimker/lib/configs/yerk/projects/examol/darpa-nodes/replica/.dvc/config.local
```

`lib/setups/yerk.sh` keeps linking `config.toml` / `catalog.toml` only.
The library is **not** copied into `~/.config/yerk`; yerk reads bimker
because `[locals].root` says so.

---

## 6. CLI

Parent command **`yerk locals`**. Verb **`install`** (operator language;
avoids git `stage`).

```text
yerk locals install <project-id>                 # workspace dest
yerk locals install <project-id> <replica>       # replica dest
yerk locals install yerk://domain/name/replica
yerk locals install --all                        # workspace for each project
yerk locals install --all --replicas             # every present replica
```

Id forms: same as the rest of the CLI (ADR 012).

Bulk selectors: same XOR as other mutators (ids / `--all` / `--tag` /
`--domain`). Empty mutate selection → error.

Flags:

| Flag | Meaning |
| --- | --- |
| `--force` | Overwrite different **untracked** dest files |
| `--dry-run` | Print planned writes; no FS / git-config changes |
| `--method copy\|link` | Override `[locals].method` for this run |
| `--no-git-config` | Skip LFS skip-smudge even if the host row asks |
| `--no-locals` | On **materialize** / **replica create** only (opt out of auto-install) |

Replica install requires presence = usable checkout; else error.
Workspace install requires the workspace directory to exist (operator
ran `workspace ensure`); else error with that hint. Do not mkdir the
workspace as a side effect (ADR 009 stays the mkdir atom).

Human output (v1): one line per write (`copy`/`link`/`skip`/`error`)
plus a summary. `--output json` can wait unless it is cheap to reuse
the existing printer; default table/text is enough.

No top-level `stage` / `inject` / `ensure` in this slice.

---

## 7. File install algorithm

Inputs: library files (abs source + relative dest), dest root, method,
`--force`, `--dry-run`.

For each file, dest = `filepath.Join(destRoot, rel)` after
`filepath.Clean`. Reject `rel` that escapes dest root (`..`).

| Dest state | Behavior |
| --- | --- |
| Missing | Create parents; copy bytes **or** `os.Symlink` to source |
| Exists, same bytes (copy) or same symlink target (link) | Success (no-op) |
| Exists, different, **untracked** | **Error** unless `--force` |
| Exists, **git-tracked** (replica dest only) | **Error** (never clobber; `--force` does not override) |
| Dest is a directory when source is a file | Error |
| Dest is a symlink and method is copy (or vice versa) | Treat as different; `--force` replaces |

Other rules:

- Never `git add`.
- Copy: `io.Copy` + `chmod` to match source mode (no preserve-owner).
- Link: relative or absolute symlink? **Absolute** in v1 (library root
  is stable; relative links break when dest depth varies). Follow-on:
  relative.
- Workspace dest: no git-tracked check (workspace is not a checkout).
- Replica dest: `git ls-files --error-unmatch -- <rel>` via `gitcmd`
  (`-C` replica path; works for worktrees).

`--dry-run` lists `method src → dest` and whether it would clobber.

---

## 8. Git-config locals (LFS skip-smudge)

Not a library file. Host `[[projects]]` flag `lfs_skip_smudge = true`.

When installing **replica** locals (explicit or auto):

1. If flag false/absent → skip.
2. If `--no-git-config` → skip.
3. If `git-lfs` missing on `PATH` → **warn**, do not fail the file
   install (LFS is optional on hosts that never smudge).
4. Else run `git lfs install --local --skip-smudge` with
   `git -C <replica>` (shared `.git/config` for worktrees).

Idempotent: running again is a no-op.

Workspace-only install does **not** touch git config (no checkout).

Do not put this flag on the catalog.

---

## 9. Lifecycle

Ordered steps for one project on one host (document in the ADR / spine):

| # | Step | CLI |
| --- | --- | --- |
| 1 | Register | hand-edit `catalog.toml` |
| 2 | Place | hand-edit `config.toml` |
| 3 | Ensure workspace | `yerk workspace ensure` |
| 4 | Install workspace locals | `yerk locals install <id>` |
| 5 | Materialize replica | `yerk materialize` |
| 6 | Install replica locals (+ LFS if flagged) | `yerk locals install <id> <replica>` |
| 7 | Bind style | side effect of mutators (ADR 013) |

**Auto-install (painkiller):** after successful `materialize` and
`replica create`, run replica install for that distinguisher.
Skip if the library is empty for that project. `--no-locals` opt-out.

Already-present replica on `materialize` (skip clone): **still run**
install (idempotent; fills in a checkout that never got locals).

`workspace ensure` does **not** auto-install.

**Composer** (`yerk project ready`): document only; do not ship in the
first implement plan.

**Hooks** (direnv allow, mise trust, editor import): integration point
after step 6. Separate plan; gated on the domain-model refactor card.
This slice does not grow a hook ABI.

---

## 10. Packages and call graph

```text
CLI (cobra)
  yerk locals install
    → config.Load + catalog.Load
    → id expand / bulk select (existing helpers)
    → workspace path + replica path (existing Resolver)
    → locals.ResolveLibrary
    → locals.Install
    → locals.ApplyGitConfig          # replica dest only
  yerk materialize / replica create
    → existing git mutator
    → locals.Install + ApplyGitConfig unless --no-locals
```

New package: **`internal/locals`**.

| File | Owns |
| --- | --- |
| `internal/locals/library.go` | Root resolve, walk, overlay merge |
| `internal/locals/install.go` | Copy/link, overwrite policy, dest-escape check |
| `internal/locals/gitconfig.go` | LFS skip-smudge |
| `internal/locals/*_test.go` | Temp dirs only (ADR 007) |
| `internal/cli/cli.go` | `newLocalsCmd` (keep with other cobra; no stub) |
| `internal/config/config.go` | `[host]`, `[locals]`, `lfs_skip_smudge` |
| `internal/gitcmd` | `IsTracked(ctx, repo, rel)`; maybe `Run` already enough |
| `internal/envvars` + `.appinfo/meta.toml` | `YERK__HOST`, `YERK__LOCALS_ROOT`, `YERK__LOCALS_METHOD` |
| `internal/project` | Call install after materialize / create |

CLI `RunE` stays thin: load → select → domain → print.

Git adapter stays subprocess (ADR 020). File install is filesystem.
Tracked-file check is the only git read besides LFS.

---

## 11. Tests (temp dirs only)

`YERK__CONFIG_DIR` + temp library root + temp workspace/replica.

| Case | Expect |
| --- | --- |
| Missing library for known project | success, 0 writes |
| Common replica file, dest missing | copy/link created |
| Host overlay wins over common | dest bytes/target = overlay |
| Unrelated host overlay ignored | common only |
| Dest same bytes | no-op success |
| Dest different untracked | error; `--force` overwrites |
| Dest git-tracked | error even with `--force` |
| Relpath `../escape` | error |
| Write `.local/yerk/config.toml` | error |
| Workspace dest, no git | no tracked check |
| Replica dest missing checkout | error |
| `method=link` | dest is symlink to source |
| Dry-run | no FS change |
| Auto after materialize | dest file appears (CLI test) |
| `--no-locals` on materialize | no dest file |
| LFS flag + fake git runner | expected argv; missing git-lfs warns |
| Bulk `--all` XOR with ids | same as other mutators |

Do not read `~/.bimker` or the operator catalog in tests.

---

## 12. Docs (after the command exists)

| Doc | Change |
| --- | --- |
| Domain spine | Verb **install locals**; lifecycle table; noun Local in near-term |
| ADR 003 | Pointer: default library under config dir; root is configurable |
| New ADR | This design, accepted |
| `docs/how-to/` | “Install host-local files into a replica” |
| `docs/reference/configuration.md` | `[locals]`, `[host]`, `lfs_skip_smudge` |
| `examples/` | Fake `projects/example/demo/replica/.dvc/config.local` + config snippet with a fake root. No real home paths (ADR 007) |
| Workspace-local `../.agents/host-yerk-config.md` | Dogfood: set `root` to bimker; do not commit into the replica |

---

## 13. Non-goals (this slice)

- Templating (`{{cache_dir}}`), secret injection, git-crypt
- Hook framework / direnv allow / mise trust
- Composer `project ready` / revival of top-level `ensure`
- Status column `locals-missing` / `locals-drift`
- Sync of locals across hosts (bimker git is the operator’s sync)
- RFC 26 collection-sibling `.local` as the **only** store
- Deep merge of TOML/INI
- Relative symlinks
- Changing `workspace ensure` into a file copier
- Pull/push (sync-verbs-design)
- Materialize DWIM
- Committing host-private DVC paths as examples
- Domain-model CUE refactor (not a gate for this filesystem installer)

---

## 14. Implementation sequence (later implement plan)

Do not start this from the design-only plan. After ADR accept, spawn
`host-local-staging-implement` with one-commit chunks:

1. Config types + load + env + appinfo (`[locals]`, `[host]`, LFS flag)
2. `internal/locals` library resolve + overlay (no CLI)
3. `internal/locals` install copy/link + policy + git tracked check
4. `yerk locals install` CLI + bulk select
5. Auto-install from materialize / replica create (`--no-locals`)
6. LFS skip-smudge
7. Docs + portable example tree
8. Close-out: spine, ADR 003 pointer, owner todo

---

## 15. Open policy (lock in decisions.md)

See [decisions.md](./decisions.md). The bundle this design assumes:

- Configurable library root (bimker on this host; XDG default otherwise)
- CLI `yerk locals install`
- v1 method **copy** (product default); `link` via config/flag
- Overlay host name; missing library is success
- Auto-install on replica mutators; not on `workspace ensure`
- LFS as host-row flag, applied on replica install
- No composer / hooks in v1
