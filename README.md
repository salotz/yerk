# yerk

Yerk is a tool for managing the whole **project lifecycle**.

## Goal

The overall goal is to provide a coherent solution to a few inter-related problems:

1. Naming, referencing, and organizing projects in a manner separate from where the code actually lives
2. How to organize projects on your development host
3. How to organize and automate boilerplate when spawning "replicas" of your project for parallel work (like git worktrees)
4. How to keep your personal preferences and configuration out of the pristine VCS record

Maybe you call this "projectology" or just being organized. Yerk simply intends to make this simpler in a not-so-opinionated but useful manner.

The thesis behind designing this system is that with agentic coding (and even before) multitasking across multiple different projects has a high cost due to the mechanical needs of context switching projects.
As AI agents become more autonomous operators are faced with multitasking across many more things than previous and ultimately bottlenecks work.
yerk aims to then automate a lot of the toil required of operators when working on multiple projects and that isn't always easy to explain to agents.
Yerk as a tool is powerful in the hands of agents because it provides context and tools to understand vague requests and guides it to generate structures familiar to the operator, rather than reinventing new patterns every time.

The combination of features might seem a bit strange but they work very well together and provide the basis for simplifying a ton of other ergonomic problems when working on many different projects.

## Brief

`yerk` keeps a **catalog** of **projects**, materializes **replicas** into a **workspace** layout, resolves paths, and reports **presence** and git **change** status.

Each of the transitions in the lifecycle has features for layering in host-local configuration (i.e. config files in your `.gitignore`) directly and for firing hooks.
Hooks are useful, for example, to run `mise trust` after creating a new replica (i.e. worktree).

## Declarations

Project declarations per
[RFC 014](https://github.com/salotz/rfcs/tree/master/rfcs/salotz.014_project-declarations.md).

| topic              | stance           |
|--------------------|------------------|
| lifecycle phase    | incubating       |
| maintenance intent | best-effort      |
| authorship         | ai-authored      |
| contributions      | limited          |
| support            | none             |
| license            | [MIT](./LICENSE) |

## Install

### From source

```sh
mise install && mise run build   # → .local/bin/yerk
```

On `PATH`: `git` always, and [`linkfarm`](https://github.com/salotz/linkfarm) when `[locals].method` is `link` (the default). `copy` does not need it.

### With mise (packslip backend)

```sh
# mise 2026.9.2+
mise use -g packslip:github.com/salotz/yerk
```

Releases are signed with GitHub Actions identity via [packslip](https://packslip.dev/) (`.github/workflows/release.yml`).
Signer fingerprint (canonical: [`.config/packslip_signer_fingerprint.str`](.config/packslip_signer_fingerprint.str)):

```sh
cat .config/packslip_signer_fingerprint.str
packslip verify packslip.sigstore.json --pin "$(cat .config/packslip_signer_fingerprint.str)"
```

### Manual download:

GitHub [Releases](https://github.com/salotz/yerk/releases) ship `yerk-<B.R.G>-linux-x64.tar.gz` (and a bare `.bin`),
plus `packslip.sigstore.json`.
Notable changes: [CHANGELOG.md](./CHANGELOG.md).

## Configure

Two files under `~/.config/yerk` (or `$XDG_CONFIG_HOME/yerk`):

| File           | Role                                                               |
|----------------|--------------------------------------------------------------------|
| `config.toml`  | Host placement, locals library, lifecycle hook jobs (this machine) |
| `catalog.toml` | Portable project registry (name, domain, remote, tags)             |

Override paths with `YERK__CONFIG_DIR`, `YERK__CONFIG`, or `YERK__CATALOG`.

### Host config

```toml
# ~/.config/yerk/config.toml
[workspace]
style = "workspace-dir"

[domains]
personal = "~/personal"

# Optional. Default library is ${YERK__CONFIG_DIR}/projects
# [locals]
# method = "link"   # or "copy"

# Optional. Declared jobs do not run until enabled.
# [hooks]
# enable = ["mise-trust"]
#
# [[hooks.jobs]]
# id = "mise-trust"
# on = ["replica.prepare.post"]
# run = ["mise", "trust"]
```

With `workspace-dir`, each project’s workspace defaults to
`<domain-root>/<name>` (here `~/personal/yerk`). Replicas sit
under that directory (`…/yerk/main`, `…/yerk/feature-x`).

There are other options for workspaces that can be configured per-project as well.

### Catalog

```toml
# ~/.config/yerk/catalog.toml
tags = ["devel"]

[[projects]]
name = "yerk"
domain = "personal"
remote = "git@github.com:salotz/yerk.git"
tags = ["devel"]
# default_replica = "main"   # optional; else remote HEAD / main
```

`domain` is required and should be thought of as akin to a domain name or namespace.

Paths stay out of the catalog;
the host config owns placement.

## Use

### 1. Ready a project

```sh
yerk project ready yerk
# or: yerk project ready personal/yerk
# or: yerk project ready yerk://personal/yerk
cd "$(yerk path yerk main)"
```

Walks **ensure** (workspace dir) → **project prepare** (host-local files) →
**replica create** (clone the default replica) → **replica prepare**.
Already-present checkouts are left alone; prepare and hooks are idempotent.

Atoms if you want the steps by hand:

```sh
yerk project ensure yerk
yerk project prepare yerk
yerk replica create yerk
yerk replica prepare yerk main
```

### 2. Status across projects

```sh
yerk status
yerk status yerk
```

Project rows summarize the default replica (presence + change).
Change probes (git status) run by default;
use `--presence-only` to skip git.

List every workspace and live replica path in one process (no git):

```sh
yerk path --all
yerk path --all --output json
```

### 3. Create a session replica (worktree)

```sh
yerk replica ready yerk feature-x
cd "$(yerk path yerk feature-x)"
```

`replica ready` is create (idempotent) then replica prepare. Default create
method is `git worktree` from the main replica (ready or create `main` first).
`--method clone` makes an independent clone.

```sh
yerk replica create yerk feature-x
yerk replica prepare yerk feature-x
```

### 4. Change status on a replica

```sh
yerk status yerk feature-x
```

Change is a space-separated bag of flags from the git probe, for example:

| Situation               | Typical `change`                             |
|-------------------------|----------------------------------------------|
| In sync, clean tree     | `clean`                                      |
| Uncommitted edits       | `dirty`                                      |
| Untracked files         | `untracked` (often with `dirty`)             |
| Commits not on upstream | `clean ahead:N`                              |
| Dirty and unpushed      | `dirty ahead:N`                              |
| No upstream branch      | `clean no-upstream` (or `dirty no-upstream`) |
| Behind remote           | `clean behind:N` (can combine with `ahead:`) |

```sh
# dirty working tree
echo tweak >> README.md
yerk status yerk feature-x
# → … change: dirty …

# commit locally (still ahead of upstream)
git add README.md && git commit -m "tweak"
yerk status yerk feature-x
# → … change: clean ahead:1 …

# after push, clean and in sync
git push -u origin HEAD
yerk status yerk feature-x
# → … change: clean …
```

Project-level `yerk status yerk` rolls change across present replicas
(problem flags win over bare `clean`).

### 5. Bulk: all, domain, tags

In addition to providing a smooth surface for high-level operations on projects yerk makes it easy to manage many projects at once either by all projects, domains, or tags.
Tags are strings declared in your catalog and each project can have many tags.

Mutating commands take **one** selector: project names, `--all`, a single
`--tag`, or a single `--domain` (XOR). `status` defaults to the full catalog;
`--tag` / `--domain` filter it.

#### All projects

```sh
yerk status
yerk project ensure --all
```

`project ready` / `replica create` are one project (or replica) at a time.

#### One domain

`--domain` matches catalog `domain` (identity namespace), not host path roots:

```sh
yerk status --domain personal
yerk project ensure --domain personal
```

#### Tags

`--tag` is one declared catalog tag (must appear in the root `tags = […]`
vocabulary). For several tags, run once per tag (or name the projects):

```sh
yerk status --tag devel
yerk project ensure --tag devel
```

Combine tags in the catalog on each project (`tags = ["devel", "go"]`), then
pick the tag that defines the set you want to operate on.

### 6. Host-locals and hooks

**Locals** plant host-only files into the workspace or replica on prepare
(default: symlink via `linkfarm`). Library layout is
`<locals.root>/<domain>/<name>/{workspace,replica,hosts/<host>/…}/`.
Missing library is success.

**Hooks** run processes on lifecycle atoms. Declare jobs, then opt in.
cwd is the workspace (`project.*`) or replica (`replica.*`).

```toml
# ~/.config/yerk/config.toml
[hooks]
enable = ["mise-trust"]          # every project on this host; omit = nobody

[[hooks.jobs]]
id = "mise-trust"
on = ["replica.prepare.post"]
run = ["mise", "trust"]

[[hooks.jobs]]
id = "direnv-allow"
on = ["replica.prepare.post"]
run = ["direnv", "allow"]

[domain.examol]
hooks = ["direnv-allow"]         # all examol projects

[[projects]]
name = "rfcs"
domain = "personal"
hooks = ["direnv-allow"]         # one project
```

```sh
yerk replica prepare yerk feature-x
yerk replica prepare --no-hooks yerk feature-x
# YERK__HOOKS=0 skips jobs for the process
```

Teardown:

```sh
yerk replica unprepare yerk feature-x
yerk replica destroy yerk feature-x
yerk project destroy yerk
```

See [How to run lifecycle hooks](./docs/how-to/lifecycle-hooks.md) and
[How to ready a project](./docs/how-to/ready-a-project.md).

### 7. Project introspection

`yerk` also provides utilities for introspection on projects.

This is useful as a tool for AI coding agents themselves and integration with
other tools such as AI coding session managers and ephemeral development
environments on branches.

For example your session manager may default to organizing sessions by the
folder name only, which can be ambiguous or verbose. Every resource in your
catalog and host has a unique URI with the prefix `yerk://` and path parts
`yerk://<domain>/<project>/<replica>`. On the CLI you can refer to projects
without the prefix.

By configuring project names, domains, and replica names you can always
unambiguously identify a project/replica from e.g. a filesystem path.

`yerk` has an internal API object model that can return structured output for
agents or tools (`--output json|yaml`, `apiVersion: yerk/v1alpha1`).

#### Path → project / replica

Map a filesystem path (or `.` for cwd) to a canonical URI. Walk-up matches the
longest workspace or replica root. Default output is the URI alone:

```sh
yerk lookup .
# → yerk://personal/yerk/main

yerk lookup /home/you/personal/yerk/main
yerk lookup /home/you/personal/yerk/feature-x/src

yerk project lookup /home/you/personal/yerk
# → yerk://personal/yerk

# expand when you need the full resource
yerk get "$(yerk lookup .)"
yerk lookup . --output json
```

#### Name → path

Resolve the on-disk workspace or replica path from an id (no side effects).
`path` and `resolve` are aliases:

```sh
yerk path yerk                  # project workspace
yerk path yerk main             # replica checkout
yerk path yerk/feature-x
yerk path personal/yerk/main
yerk path yerk://personal/yerk/main

cd "$(yerk path yerk feature-x)"
```

#### URI / id → JSON resource

Fetch one API resource by identifier. A bare project id is **project** info
(not the default replica); include the replica segment for checkout info:

```sh
yerk get yerk --output json
# → kind: ProjectInfo, uri: yerk://personal/yerk, …

yerk get yerk://personal/yerk --output json
yerk get personal/yerk/main --output json
yerk get yerk://personal/yerk/main --output json
# → kind: ReplicaInfo, uri: yerk://personal/yerk/main, path, presence, …

yerk get "$(yerk lookup .)" --output json
```

Same shapes via `yerk project get` and `yerk replica get`. For “where am I?”
plus placement and short status in one dump, see `yerk context dir`.
