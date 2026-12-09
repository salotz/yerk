# Decisions inbox — batch-path-lookup

Plan-local Q&A only.
Durable outcome: ADRs under `design/decisions/` (025 path index; amend 015 / 019).
Do **not** cite `Q*` in product code.
Do **not** amend ADR 018 for bimker.

## Open queue

_(none)_

## Locked

| ID | Topic | Answer |
|----|--------|--------|
| Q8 | bimker placement | Host symlink + workspace-dir; no new yerk style |
| Q1 | CLI home for the forward dump | Bulk `yerk path --all` only |
| Q2 | Structured envelope | New kind `LocationIndex` |
| Q3 | Which replica rows | **Live replicas only**; omit missing default |
| Q4 | Batch reverse lookup | Yes, same plan; all-or-error |
| Q5 | Lookup roots outside workspace | Obsolete after Q8; no bimker special case |
| Q6 | Presence on the dump | Cheap `stat`, no git |
| Q7 | Row shape | Reuse `ProjectInfo` / `ReplicaInfo` |

---

## Q8: name-tags path meaning vs a new style

Status: locked

### Answer

**Host symlink + default `workspace-dir`.**
No new yerk style, no `main_dir` / per-replica path map, no name-tags for bimker.

Catalog `default_replica` is `master`, so:

```text
~/tree/personal/devel/bimker/master  →  /home/salotz/.bimker
```

`~/.bimker` itself is not a yerk path.

---

## Q1: CLI home for the forward dump

Status: locked

### Answer

**(1) bulk `yerk path`.** Just the `--all` flag.

Do not add a new verb.
Do not make status the supported index API.
Do not add `--tag` / `--domain` / a selection language on `path` in this plan.

Single-id `yerk path <id>` stays a one-line printer.

### Notes

Operator 2026-12-08: selection language must not block; `--all` is enough.

---

## Q2: Structured envelope

Status: locked

### Answer

**(1) `LocationIndex`.**
Items reuse existing Info types (Q7).
Not a bare mixed array.

### Notes

Human/table output is a URI/path/presence table without a second schema.

Operator 2026-12-08: proposed default accepted.

---

## Q3: Which replica rows

Status: locked

### Answer

**Live replicas only.** If the default is missing, do not show it.

Not the same replica set as `status` (status still includes a missing default).

### Notes

Operator 2026-12-08 wrote this (overrode the “match status” default).

---

## Q4: Batch reverse lookup in this plan?

Status: locked

### Answer

**(1) yes**, same plan, same index.

Human: one URI per line (ADR 015 default).
json/yaml: **single** path stays one Info resource; **two or more** paths
are a JSON/YAML array of existing `ProjectInfo` / `ReplicaInfo` (no new
lookup kind).

Stdin: a `-` argument reads one path per line.

### Notes

Unknown path still errors for single lookup.
Batch mixed hit/miss: **all or error** (no partial stdout).

Operator 2026-12-08: proposed default accepted.

---

## Q5: Lookup of replica roots outside the workspace

Status: locked

### Answer

**Ignore. Q8 made obsolete.**

No bimker special case. `~/.bimker` is not a yerk path.
Do not treat “lookup of the symlink target” as a success criterion.

Lookup still uses the path index (workspace roots + live replica roots +
style path math). Longest root wins. Do not require the query to sit under
the workspace before considering a replica root that the index already
knows (project-dir siblings, name-tags params). That is index correctness,
not a bimker layout.

### Notes

Operator 2026-12-08: “Ignore. Q8 made obsolete.”

---

## Q6: Presence on the dump

Status: locked

### Answer

**(1) include presence**, no git probes.

### Notes

Operator 2026-12-08: proposed default accepted.

---

## Q7: How thin the dump rows are

Status: locked

### Answer

**(1) reuse Info types** inside the new envelope.
No second row schema.

### Notes

If parse time in Emacs becomes the hitch, reopen for thin rows.

Operator 2026-12-08: proposed default accepted.

---

## Changelog

- 2026-12-08: opened Q1–Q7 with proposed defaults from host timings and
  bimker lookup miss.
- 2026-12-08: added Q8 (name-tags path = primary vs new style); Q5 retargeted
  as downstream of Q8.
- 2026-12-08: locked Q8 — host symlink + workspace-dir; no yerk style for bimker.
- 2026-12-08: locked Q1 — bulk `yerk path --all` only.
- 2026-12-08: locked Q2–Q7. Operator overrides: Q3 live-only (omit missing
  default); Q5 obsolete after Q8.
