#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)

cd "$ROOT_DIR"

go run ./cmd/fgwgen --proto ./example/clean/proto/calculator.proto --out ./example/clean/generated --arch clean --route-prefix /v1 --openapi --force

echo "Generated project at ./example/clean/generated"
