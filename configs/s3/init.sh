#!/usr/bin/env bash

set -euo pipefail

ENDPOINT_URL="${ENDPOINT_URL:-http://localhost:8333}"
BUCKET_NAME="${BUCKET_NAME:-caddr}"

tries=0
echo "waiting for s3..."
until aws --endpoint-url "${ENDPOINT_URL}" s3api list-buckets >/dev/null 2>&1; do
    tries=$((tries + 1))
    if [ "${tries}" -ge 30 ]; then
        echo "s3 not reachable at ${ENDPOINT_URL} after ${tries}"
        exit 1
    fi
    sleep 2
done

echo "ensuring bucket exists..."
aws --endpoint-url "${ENDPOINT_URL}" s3api head-bucket --bucket "${BUCKET_NAME}" 2>/dev/null ||
    aws --endpoint-url "${ENDPOINT_URL}" s3api create-bucket --bucket "${BUCKET_NAME}"

echo "applying s3 lifecycle..."

aws s3api put-bucket-lifecycle-configuration \
    --endpoint-url "${ENDPOINT_URL}" \
    --bucket "${BUCKET_NAME}" \
    --lifecycle-configuration file:///configs/s3/lifecycle.json

echo "s3 lifecycle applied"
