# Background: bimker / name-tags placement

Not a questionnaire. Answers go in [../decisions.md](../decisions.md) Q8.

Org idea (do not implement from the note):
[name-tags workspace uses primary replica](yerk://personal/salotz-org/master/notes/todo/ideas/20261118T150100--name-tags-workspace-uses-primary-replica__devel_yerk.org).

## What is on disk today

Host `config.toml` (this machine):

```toml
[[projects]]
name = "bimker"
domain = "personal"
path = "~/tree/personal/devel/bimker"
workspace_style = { style = "name-tags", main_dir = "~/.bimker", replica_dir = "~/tree/personal/devel/bimker" }
```

| Role | Path |
| --- | --- |
| `yerk path bimker` (workspace) | `~/tree/personal/devel/bimker` |
| Main replica `master` | `~/.bimker` |
| Session `R` | `~/tree/personal/devel/bimker/bimker__R` |

Live session leaves: `bimker__emacs-yerk-jump`, `bimker__test-fixtures`,
`bimker__wraptap`.

Same style family: `salotz-org` (`path` = `…/admin`, `main_dir` = `…/admin/org`)
and `examol/org` (name-tags, no params).

## Why lookup fails

`LookupPath` requires the query to sit under the **workspace directory**
before it considers replica roots.

`~/.bimker` is not under `…/devel/bimker`, so
`yerk lookup ~/.bimker` errors.

Looking up the workspace directory is also wrong: basename `bimker` equals
the project name, so name-tags treats the **container** as the main replica
and `ReplicaInfo.path` comes back as `~/.bimker`.

ADR 018 already allowed `main_dir` for this layout.
The implementation still assumes **workspace is a prefix of every replica**.
That assumption is false for bimker.

## Two different bugs

1. **Index / lookup** (Q5): reverse lookup must match **computed replica
   roots**, not “path under workspace.” Needed for any style whose roots
   are not nested.
2. **Noun binding** (Q8): name-tags bound host `path` to the **session
   container**. `main_dir` is then a second source of truth for the
   checkout people actually mean.

(2) is also the sibling-pollution issue in the idea note:
`yerk lookup …/admin` → `yerk://personal/salotz-org` because the workspace
is the shared parent of `org/` and unrelated folders.

A lookup-only patch makes `~/.bimker` classifiable.
It does not make the bimker config honest, and it does not stop the
container from being a lookup prefix.

## Do not add a fourth style (recommended)

A new style (`home-and-tags`, `split-main`, …) would encode the same math
name-tags already has: bare primary + `name__R` extras, extras optionally
in another directory (`replica_dir`).

Bimker session leaves are already `bimker__*`, not `feat` children of a
workspace-dir. So this is still name-tags, not “detached main +
workspace-dir sessions.”

A fourth style is justified only if session replicas should be
`…/devel/bimker/feat` (workspace-dir leaves) while main stays `~/.bimker`.
That is a different layout; this host does not use it.

## Amend name-tags instead

Host **`path` is the primary replica** (the bare main checkout).
Not the parent of tagged siblings.

| | Today (ADR 018 as implemented) | Proposed |
| --- | --- | --- |
| Host `path` | Session container | Primary checkout |
| Main path | `main_dir` or `path/<name>` | `path` |
| Other `R` | `replica_dir/<name>__R` or `path/<name>__R` | Same, default container = `dir(path)` |
| `main_dir` | Split-home escape hatch | **Unused** (path already is main) |
| `yerk path <project>` | Container | Primary checkout (= default replica) |
| Lookup prefixes | Whole container | Primary root + each tagged root only |
| `workspace ensure` | mkdir container | Ensure `replica_dir` (and parents of `path`); do not treat `path` as an empty workspace to create |

Bimker would become:

```toml
[[projects]]
name = "bimker"
domain = "personal"
path = "~/.bimker"
workspace_style = { style = "name-tags", replica_dir = "~/tree/personal/devel/bimker" }
```

`salotz-org` (leaf name ≠ project name) needs no `main_dir` either:

```toml
path = "~/tree/personal/admin/org"
workspace_style = "name-tags"
# tagged extras: ~/tree/personal/admin/salotz-org__R
```

`replica_dir` stays **only** for bimker-like splits (tagged extras not
beside the primary).

## Domain tension (do not paper over)

The spine says **project workspace ≠ replica**.
This amendment makes name-tags `path` **coincide with the primary replica**.

That is the idea-note claim: project-level / workspace-local state should
live in a **gitignored directory inside the primary**, not in a shared
parent container.

Host-local install (plan `host-local-staging`) already distinguishes
workspace locals vs replica locals.
For name-tags after this change those dests collapse unless a named
in-replica workspace-local dir is specified later.
Do not block the path-math fix on that dir’s name.

## Lookup rule after the amendment

Longest **replica root** wins.
The parent of the primary, and `replica_dir` itself, are **not** project
matches.

Then `~/.bimker` → `yerk://personal/bimker/master`.
`…/devel/bimker` (the session container) is uncategorized unless it is
exactly a tagged leaf.
`…/admin` is not `salotz-org`; `…/admin/org` is.
