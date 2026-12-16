#!/bin/sh
# Throwaway host: yerk project ready + locals planted by linkfarm apply.
# Does not touch ~/.config/yerk.
#
# Need: git, go, linkfarm on PATH.
# Run from anywhere:
#   sh /path/to/yerk/linkfarm/examples/try-locals-linkfarm.sh

set -eu

need() {
	if ! command -v "$1" >/dev/null 2>&1; then
		echo "need $1 on PATH" >&2
		exit 1
	fi
}

need git
need go
need linkfarm

here=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
scratch=$(mktemp -d "${TMPDIR:-/tmp}/yerk-linkfarm-XXXXXX")
xdg="$scratch/xdg"
lib="$scratch/lib"
devel="$scratch/devel"
remote="$scratch/remote.git"
bin="$scratch/bin"
YERK="$bin/yerk"

echo "== scratch $scratch"

mkdir -p "$xdg" "$bin" "$lib/scratch/demo/replica" \
	"$lib/scratch/demo/hosts/testhost/replica" "$remote"

echo "== build yerk (this replica)"
# Isolate Go caches so another project's GOPATH/GOMODCACHE cannot break the build.
export GOPATH="$scratch/go"
export GOMODCACHE="$scratch/gomod"
export GOCACHE="$scratch/gocache"
go build -C "$here" -o "$YERK" ./cmd/yerk

echo "== file remote"
git -C "$remote" init -b main >/dev/null
printf 'demo\n' >"$remote/README"
git -C "$remote" add README
git -C "$remote" -c user.name=demo -c user.email=demo@example.com commit -m init >/dev/null

echo "== library (common + host overlay)"
printf 'from-common\n' >"$lib/scratch/demo/replica/only-common.txt"
printf 'common-shared\n' >"$lib/scratch/demo/replica/shared.txt"
printf 'from-overlay\n' >"$lib/scratch/demo/hosts/testhost/replica/shared.txt"

cat >"$xdg/config.toml" <<EOF
[workspace]
style = "workspace-dir"

[host]
name = "testhost"

[locals]
root = "$lib"
method = "link"

[domains]
scratch = "$devel"
EOF

cat >"$xdg/catalog.toml" <<EOF
tags = []

[[projects]]
name = "demo"
domain = "scratch"
remote = "$remote"
default_replica = "main"
EOF

export YERK__CONFIG_DIR="$xdg"
export YERK__STATE_DIR="$scratch/state"
unset YERK__CONFIG YERK__CATALOG YERK__WORKSPACE_STYLE

echo "== yerk project ready scratch/demo"
"$YERK" project ready scratch/demo
dest="$devel/demo/main"

echo
echo "== planted dests (should be absolute symlinks into the library)"
echo "only-common.txt -> $(readlink "$dest/only-common.txt")"
echo "shared.txt      -> $(readlink "$dest/shared.txt")"
echo
echo "cat only-common.txt: $(cat "$dest/only-common.txt")"
echo "cat shared.txt:      $(cat "$dest/shared.txt")"

echo
echo "== re-prepare is a no-op (already-correct dests)"
"$YERK" replica prepare scratch/demo main

echo
echo "== clash: occupied dest without --force (writes nothing)"
# Replace the dest symlink with a regular file (do not follow the link).
rm -f "$dest/only-common.txt"
printf 'user-file\n' >"$dest/only-common.txt"
if "$YERK" replica prepare scratch/demo main; then
	echo "expected prepare to fail" >&2
	exit 1
fi
echo "only-common.txt still: $(cat "$dest/only-common.txt")"

echo
echo "== done"
echo "scratch left at $scratch"
echo "YERK__CONFIG_DIR=$xdg"
echo "dest $dest"
echo "binary $YERK"
echo
echo "clean: rm -rf $scratch"
