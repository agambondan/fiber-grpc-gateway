#!/usr/bin/env bash
set -euo pipefail

fmt_out=$(gofmt -l .)
if [ -n "$fmt_out" ]; then
  echo "gofmt issues:"
  echo "$fmt_out"
  exit 1
fi

go vet ./...
