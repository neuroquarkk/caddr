#!/usr/bin/env bash

set -euo pipefail

SIZE_MB="${1:-20}"
HOST="${2:-localhost}"
PORT="${3:-8081}"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

CLI="$WORK/caddr-cli"
go build -o "$CLI" ./cli

SRC="$WORK/src.bin"
DST="$WORK/dst.bin"

head -c "$((SIZE_MB * 1024 * 1024))" /dev/urandom >"$SRC"

KEY="$("$CLI" -host "$HOST" -port "$PORT" upload "$SRC")"
"$CLI" -host "$HOST" -port "$PORT" stat "$KEY"
"$CLI" -host "$HOST" -port "$PORT" download "$KEY" "$DST" >/dev/null
"$CLI" -host "$HOST" -port "$PORT" delete "$KEY" >/dev/null

if cmp -s "$SRC" "$DST"; then
    echo "OK: ${SIZE_MB}MB matches (key=$KEY)"
else
    echo "FAIL: downloaded file differs from original (key=$KEY)"
    exit 1
fi
