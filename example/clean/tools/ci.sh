#!/usr/bin/env bash
set -euo pipefail

./tools/lint.sh
if command -v buf >/dev/null 2>&1; then
  ./tools/lint-proto.sh
fi
go test ./...
