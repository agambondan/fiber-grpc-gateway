#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)

cd "$ROOT_DIR"

go run ./cmd/fgwgen --proto ./example/clean/api/proto/calculator.proto --out ./example/clean --arch clean --route-prefix /v1 --openapi --force

echo "Generated project at ./example/clean"
