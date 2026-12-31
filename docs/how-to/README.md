# How-to guides

**Task-oriented** (Diátaxis).

Concrete goals for someone who already knows the basics.
Name the problem; give practical steps; do not scaffold like a first lesson
or dump every flag.

Publication remains ad hoc plain Markdown
([ADR 006](../../design/decisions/006-ad-hoc-docs-diataxis.md)).

## Pages

| Page | Status | Intent |
| --- | --- | --- |
| [Add a project to the catalog](./add-a-project.md) | Stub | Register a project by editing `catalog.toml` |
| [Fully set up a project or replica](./ready-a-project.md) | Draft | `yerk project ready` / `yerk replica ready` |
| [Run commands on lifecycle transitions](./lifecycle-hooks.md) | Draft | Host hook jobs (`run` / `use`); opt-in enablement |
| [Materialize a default replica](./materialize-a-replica.md) | Stub | Materialize a checkout with `yerk replica materialize` |
| [Create a session replica](./create-a-replica.md) | Stub | `yerk replica create` (worktree \| clone) |
| [Check presence and change status](./check-status.md) | Stub | `yerk status` (change on; `--presence-only`) |
| [Get project or replica info](./get-project-info.md) | Draft | `yerk get` / `lookup` (+ noun forms); `--output json` |
| [Resolve stores for a project](./resolve-stores.md) | Draft | `yerk store` / `project store resolve` / `get ?store=` |
| [Dump agent context](./agent-context.md) | Draft | `yerk context` / `context dir`; JSON for agents |
| [Explain placement](./explain-placement.md) | Draft | `yerk config resolve` — why is my style X? |
| [Refresh host project state](./update-project-state.md) | Draft | `yerk state update` — rebind from ambient |
| [Use example config files](./use-example-config.md) | Stub | Copy `examples/` into a throwaway `YERK__CONFIG_DIR` |
