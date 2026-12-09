# Plan: faster batch path lookup

## Context

Emacs yerk UI (jumps, bufler classifier, cite-region) needs a full
**URI ↔ on-disk root** table.
The original approach cached per-project `yerk path` / `yerk lookup` results;
that cache goes stale (new replicas, materialize, path overrides).

Today the Elisp module caches **`yerk status --output json --presence-only`**
and does longest-prefix match locally.
That is the right *shape* (one process, then in-process classify),
but the wrong *verb* (status is git-oriented),
and the cache is still session-long because nobody trusted the dump to be
cheap and complete.

Org card: faster batch path lookup so interfaces can **refetch every time**.

Design spine: [design/domain-and-near-term.md](../../../../design/domain-and-near-term.md).
Current reads: [ADR 015](../../../../design/decisions/015-get-and-lookup.md),
[ADR 011](../../../../design/decisions/011-api-resources.md),
[ADR 019](../../../../design/decisions/019-output-formats.md).

---

## Diagnosis (this host, 42 catalog projects, 2026-12-08)

| Action | Wall |
| --- | --- |
| `yerk path <one id>` | ~56 ms |
| `yerk lookup . --output json` | ~66 ms |
| `yerk catalog show --output json` | ~62 ms |
| `yerk status --presence-only --output json` | ~65 ms |
| `yerk status` (git probes on) | ~1.3–1.4 s |
| 42 sequential `yerk path` | **~2.7 s** |
| 20 sequential `yerk lookup .` | **~1.2 s** |

Almost all of the one-shot cost is **process + config/catalog load**,
not path math.
N invocations are what make Emacs cache.

`status --presence-only` already dumps workspace + replica paths in one
process (~65 ms, 57 replica rows).
That is fast enough to skip a persistent cache **if** Emacs can call one
dedicated dump instead of N lookups,
and if that dump is a stable path index rather than a status resource.

### Lookup correctness (not only speed)

`LookupPath` requires the query path to sit **under the project workspace**
before it considers replica roots
([internal/project/info.go](../../../../internal/project/info.go)).

Replicas may live **outside** the workspace
(`name-tags` / host path overrides).
Host example: [yerk://personal/bimker/master](yerk://personal/bimker/master)
checkout is [`/home/salotz/.bimker`](/home/salotz/.bimker);
workspace is [`…/devel/bimker`](/home/salotz/tree/personal/devel/bimker).

```text
yerk lookup /home/salotz/.bimker
→ path is not under a known project workspace
```

cite-region already documents this and refuses `yerk lookup`.
A batch dump of **computed replica roots** (same as status live list)
is the classifier source of truth;
lookup must use the same roots.

`layoutFor` / `ProjectInfo` / `ReplicaInfo` also re-resolve placement
several times per resource.
Cheap at N=42; still the wrong collector once we index.

---

## Goals

1. **One process** can emit all selected project workspace paths and live
   replica checkout paths (URI, path, presence).
2. Wall time on this host catalog stays in the **~100 ms** band (same order
   as today’s `--presence-only` status), so Emacs can refetch per jump /
   classifier rebuild.
3. **Batch reverse lookup**: many paths in one process, longest root wins,
   using that index (not N× full catalog scans).
4. Single-id `path` / `get` / `lookup` **behavior and schemas stay**.
   Additive CLI and kinds only unless a locked decision says otherwise.
5. Lookup matches replica roots even when they are **not** under the
   workspace directory.

## Non-goals

- Emacs / bimker changes in this plan (consumer follows the ADR).
- Parallel git probes ([parallel-change-probes](../parallel-change-probes/)).
- A long-lived yerk daemon or in-Emacs FFI.
- Changing default `yerk status` (git probes remain on).
- Streaming NDJSON unless Q2 locks it.
- `pull` / `push`.

---

## Recommended shape (defaults in decisions.md)

Internal **path index** built once per command:

```text
for each selected catalog project:
  resolve placement/layout once
  record workspace root + presence
  list live replicas + default replica path
  record replica roots (even if outside the workspace)
```

Reverse lookup: longest matching root (replica beats workspace when both
match, same as ADR 015 intent).

CLI (proposed):

- Keep `yerk path <id> [replica]` as a **single path line** (ADR 019).
- Add bulk selection on `path` (`--all` / `--tag` / `--domain` / several ids),
  same XOR model as status/materialize (ADR 022).
- Structured `--output json|yaml` on bulk path only, additive envelope.
- `yerk lookup` accepts **multiple paths** (args and/or stdin); human stays
  one URI per line; json is existing Info resources (array, same precedent
  as multi `status`).

Schemas: **do not** add replica lists onto `ProjectInfo`.
**Do not** change `ProjectStatus` JSON.
New envelope kind (or json array of existing Info) is additive;
CUE `#Kind` widening is alpha-ok.

---

## Phases

0. Lock remaining Q2–Q7 in [decisions.md](./decisions.md). (Q8 and Q1 locked.)
1. ADR for the path index + bulk `path --all` + (if Q4) batch lookup;
   amend 015 lookup roots. Do **not** amend ADR 018 for bimker.
2. `internal/project` index + lookup on replica roots + `layoutFor` once per project.
3. CLI + tests: single-id unchanged; `path --all`; batch lookup if locked.
4. CUE if a new kind; help / how-to; dogfood timing vs the table above.

## Success criteria

- [x] One invocation (`yerk path --all`) lists all host catalog workspace + live replica paths.
- [x] That invocation is in the same ~100 ms band as current
      `status --presence-only` on this catalog (not N× `path`).
      Dogfood 2026-12-08: `path --all --output json` ~6 ms; 42 projects / 45 live replicas.
- [x] `yerk lookup` of a workspace-dir replica leaf (e.g. `…/bimker/master`) hits;
      `~/.bimker` remains a non-yerk path.
- [x] `yerk path personal/yerk` still prints one path line.
- [x] Existing Info/Status json field names unchanged.
- [x] Tests green; plan removable at close.

## Immediate next step

Shipped. Close-out: delete this folder when the operator asks.
