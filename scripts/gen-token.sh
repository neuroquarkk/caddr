#!/usr/bin/env bash

set -euo pipefail

dir="secrets/"
file="${dir}/auth_token"

mkdir -p "${dir}"
if [ -s "${file}" ]; then
    echo "token already exists"
    exit 0
fi

printf '%s' "$(openssl rand -hex 32)" >"${file}"
chmod 644 "${file}"
echo "token written"
