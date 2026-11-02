#!/usr/bin/env bash

set -euo pipefail

SIZE_MB="${1:-20}"
ADDR="${2:-localhost:8081}"
TOKEN_FILE="secrets/auth_token"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

CLI="$WORK/caddr-cli"
go build -o "$CLI" ./cli

SRC="$WORK/src.bin"
DST="$WORK/dst.bin"

head -c "$((SIZE_MB * 1024 * 1024))" /dev/urandom >"$SRC"

KEY="$("$CLI" -token "$TOKEN_FILE" -addr "$ADDR" upload "$SRC")"
"$CLI" -token "$TOKEN_FILE" -addr "$ADDR" info "$KEY"
"$CLI" -token "$TOKEN_FILE" -addr "$ADDR" download "$KEY" "$DST" >/dev/null
"$CLI" -token "$TOKEN_FILE" -addr "$ADDR" rm "$KEY" >/dev/null

if cmp -s "$SRC" "$DST"; then
    echo "OK: ${SIZE_MB}MB matches (key=$KEY)"
else
    echo "FAIL: downloaded file differs from original (key=$KEY)"
    exit 1
fi
