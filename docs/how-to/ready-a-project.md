# How to fully set up a project or replica

## Story 1 — project not on disk

```sh
yerk project ready <id>
cd "$(yerk path <id> main)"
```

Walks project ensure → project prepare → replica create (default)
→ replica prepare.

## Story 2 — new replica on an existing project

```sh
yerk replica ready <id> <replica>
cd "$(yerk path <id> <replica>)"
```

Creates a worktree from the default replica (cloning it first if needed),
then prepares host-locals.

## Manual atoms

```sh
yerk project ensure <id>
yerk project prepare <id>
yerk replica create <id>
yerk replica prepare <id> main
```

Library files live under `[locals].root` (default
`${YERK__CONFIG_DIR}/projects`) as
`<domain>/<name>/{workspace,replica,hosts/<host>/…}/`.
Missing library is success. Default install is an absolute **symlink**
(`[locals].method = "link"`, via `linkfarm apply`).
Put `linkfarm` on `PATH` (see the [README](../../README.md)).

## Teardown

```sh
yerk replica destroy <id> <replica>
yerk project destroy <id>
```

`replica unprepare` errors if that replica path is missing.

`project destroy` also destroys live replicas, then the workspace
directory. `--workspace-only` refuses if any replica is still present.

Dirty checkouts (and independent clones that are ahead or have no
upstream) ask for `yes` on a TTY. Non-interactive runs fail unless you
pass `--force`.

## See also

- [ADR 027](../../design/decisions/027-project-and-replica-lifecycle.md)
- [Lifecycle hooks](./lifecycle-hooks.md)
- [Create a replica](./create-a-replica.md)
