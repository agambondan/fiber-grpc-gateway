#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)

cd "$ROOT_DIR"

go run ./cmd/fgwgen --proto ./example/hexagonal/api/proto/calculator.proto --out ./example/hexagonal --arch hexagonal --route-prefix /v1 --openapi --force

echo "Generated project at ./example/hexagonal"
