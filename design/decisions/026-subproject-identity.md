# 026. Subproject identity (`yerk://` after replica)

## Status

Accepted (2026-12-09); nesting amended same day.

## Context

In-replica **subproject** roots (sentinel files, prototype `.prjx-subproject.str`)
need a stable id for `get` / `lookup` / path index. ADR 012 used at most three
segments (`domain/project[/replica]`). A three-segment
`yerk://domain/project/<subproject>` collides with replica identity.

Directory trees nest sentinels. Nested **identity** should follow that tree.
`yerk://` names catalog resources (project, replica, subproject), not files.
File locators are a separate proposal.

## Decision

### Grammar (amends ADR 012)

```text
bare = domain "/" project [ "/" replica [ 1*("/" subproject-segment) ] ]
uri  = "yerk://" bare
```

- Segments after the replica are the **subproject path**: one or more
  `segment` tokens (same charset as ADR 012, including `.`).
- Subproject **requires** an explicit replica segment. No default-replica
  expansion (same rule as replica vs project).
- Depth after replica is unbounded. There is no reserved tail for files.

Examples:

| Form | Resource |
| --- | --- |
| `scratch/yerk-test-project` | project |
| `scratch/yerk-test-project/main` | replica |
| `scratch/yerk-test-project/main/alpha` | subproject `alpha` |
| `scratch/yerk-test-project/main/alpha/green` | nested subproject `green` under `alpha` |
| `yerk://scratch/yerk-test-project/main/alpha.green` | a **single** subproject whose name is `alpha.green` (not nesting) |

### Nesting

Sentinel directories may nest. Lookup uses **longest path**.

Identity is the **chain of sentinel names** from the replica down to the hit,
not the relative filesystem path of the directory.

- Sentinel file contents remain **one** id segment (`green`, not `alpha/green`).
- Parent is the longest enclosing sentinel root. URI segments = ancestor
  names + own name.
- Sibling uniqueness: `alpha/green` and `beta/green` may both exist.
  Two hits with the same full subproject path in one replica: first walk hit
  wins; later duplicates are skipped (warn).
- Do **not** auto-compose dotted names (`alpha.green`) from the tree.
- Do **not** put layout prefixes in the URI (`…/main/pkg/alpha/green` if the
  sentinels are named `alpha` and `green`).

### Resources

- `#SubprojectRef`: `domain`, `name` (catalog project), `replica`,
  `subproject` (joined path, e.g. `alpha` or `alpha/green`), `uri`.
  Does **not** embed `#ReplicaRef` (URI clash).
- `#SubprojectInfo`: ref + checkout (`path`, `presence`) + optional workspace /
  `matchedPath`. Checkout path is the sentinel directory (the nested root).
- `yerk get <id-with-replica-plus-subproject-path>` → `SubprojectInfo`.
- `yerk lookup` of a path inside a sentinel root → `SubprojectInfo` (not a
  replica hitchhiker field).
- `yerk project subprojects <project>` → all hits on **live** replicas.
- `yerk replica subprojects <replica-id>` → that replica only.
- `LocationIndex.subprojects` uses the same `SubprojectInfo` rows.

### Non-goals

- File paths in `yerk://` (no fragment or extra identity segments
  meaning “a file”).
  Store selector query is [029](./029-catalog-stores.md) and only on project URIs.
- Catalog rows for subprojects.
- Auto-composing dotted names from parent sentinels.

## Consequences

- `internal/id` Parse/Expand: first three segments domain/project/replica;
  remainder is the subproject path. `IsReplica` is replica-only (no
  subproject segments).
- CUE `#SubprojectURI` / `#SubprojectID` allow one or more segments after
  replica. `#SubprojectRef.subproject` is a joined path, not a single
  `#IdentitySegment`.
- ADR 015 get/lookup grow a third resource kind.
- A later **file locator** proposal must not reuse slash segments after
  replica (those are nested subprojects).

## Related

- [012](./012-identifiers-and-yerk-uri.md) — identifier grammar
- [015](./015-get-and-lookup.md) — get / lookup
