#!/usr/bin/env bash
set -euo pipefail

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8080}"

echo "healthz..."
curl -fsS "${GATEWAY_URL}/healthz" >/dev/null

echo "readyz..."
curl -fsS "${GATEWAY_URL}/readyz" >/dev/null

if curl -fsS "${GATEWAY_URL}/openapi.json" >/dev/null 2>&1; then
  echo "openapi.json OK"
else
  echo "openapi.json not available (skipped)"
fi
