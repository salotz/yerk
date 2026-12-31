# How to run commands on lifecycle transitions

Host `config.toml` jobs fire on project/replica atoms ([ADR 030](../../design/decisions/030-lifecycle-hooks.md)).
**Declaring a job does not run it.** Enable it host-wide, for a domain, or
on a host `[[projects]]` row. There are no builtins.

cwd is the workspace (`project.*`) or replica (`replica.*`). Relative
paths in `run` are relative to that directory. No expansion in argv.

## One-liner (`run`)

Command name on `$PATH` only (no `/` in `run[0]`).

```toml
[hooks]
enable = ["mark-prepare"]

[[hooks.jobs]]
id = "mark-prepare"
on = ["project.prepare.post"]
run = ["touch", "./hooked"]
```

```sh
yerk project ensure example
yerk project prepare example
# ./hooked exists in the workspace

yerk project prepare --no-hooks example
# jobs skipped (`YERK__HOOKS=0` is the same)
```

Per-project instead of host-wide:

```toml
[[projects]]
name = "example"
domain = "personal"
hooks = ["mark-prepare"]
```

Per-domain:

```toml
[domain.examol]
hooks = ["mark-prepare"]
```

## Script (`use`)

Put an executable at `${YERK__CONFIG_DIR}/hooks/<id>` (or
`${YERK__DATA_DIR}/hooks/<id>`, default `~/.local/share/yerk/hooks/<id>`).

```sh
mkdir -p "${YERK__CONFIG_DIR:-$HOME/.config/yerk}/hooks"
cat > "${YERK__CONFIG_DIR:-$HOME/.config/yerk}/hooks/mark" <<'EOF'
#!/bin/sh
echo "$YERK_HOOK_EVENT $YERK_HOOK_URI" >> "$YERK_HOOK_PATH/.yerk-hook-log"
EOF
chmod +x "${YERK__CONFIG_DIR:-$HOME/.config/yerk}/hooks/mark"
```

```toml
[[hooks.jobs]]
id = "mark"
on = ["project.prepare.post"]
use = "config:mark"
```

Unqualified `use = "mark"` searches config, then data. Still enable the
id (`[hooks].enable` or domain/project lists).

## See also

- [Ready a project](./ready-a-project.md)
- [ADR 030](../../design/decisions/030-lifecycle-hooks.md)
