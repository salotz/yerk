# ADR 028: Locals link method uses linkfarm

## Status

accepted

Updates [027](./027-project-and-replica-lifecycle.md) (how `method = "link"` is implemented).

## Context

Replica `linkfarm` experiments planting host-locals with
[`linkfarm`](https://github.com/salotz/linkfarm) instead of `os.Symlink`
per file.

Yerk still owns policy: git-tracked dests, `--force`, copy method,
unprepare, overlay merge. linkfarm owns creating absolute dest symlinks
for a package directory.

A library tree is not always one directory: common
`<root>/<domain>/<name>/<kind>/` plus optional
`hosts/<host>/<kind>/`. Overlay wins per relative path at collect time.

## Decision

`method = "link"` calls `linkfarm apply --no-record -f <map> SRC DEST`
once per library directory.

The temp map ignores:

- `.local/yerk/config.toml` (ADR 013)
- relative paths whose merged source is not in that directory (overlay won)

`--overwrite` is passed only when yerk `--force` is set.
Git-tracked replica dests still error before apply (`--force` does not override).
Occupied dests that differ still error unless `--force`.

`copy` is unchanged.
Unprepare still removes dests from the merged file list (not `linkfarm unapply`).
`--no-record` keeps plantings out of XDG; yerk owns lifecycle.

Missing `linkfarm` on `PATH` is an error for `method=link`.

## Consequences

- Tests inject `Options.Apply` so unit tests do not require the binary.
  `TestInstallLinkfarmBinary` runs the real binary when it is on `PATH`
  (CI builds it first).
- Overlay re-prepare is idempotent because each directory plants only its owned rels.
- Bimker remains dogfood, not a dependency. `linkfarm` is a `PATH`
  dependency when `method=link` (the default). A missing binary is an
  error. `copy` does not need it.
- Collect omits `.local/yerk/config.toml`, so that path does not fail the
  rest of prepare. The apply map still ignores it, because `linkfarm apply`
  walks the package directory.
