#!/usr/bin/env bash

set -euo pipefail

dir="secrets/certs"
src="/data/caddy/pki/authorities/local/root.crt"

mkdir -p "${dir}"

echo "waiting for caddy root cert..."
tries=0
until docker compose exec -T caddy test -f "${src}" 2>/dev/null; do
    tries=$((tries + 1))
    if [ "${tries}" -ge 15 ]; then
        echo "root cert not found"
        exit 1
    fi
    sleep 2
done

docker compose cp "caddy:${src}" "${dir}/root.crt" 2>/dev/null
chmod 644 "${dir}/root.crt"

echo "root cert written to ${dir}/root.crt"
