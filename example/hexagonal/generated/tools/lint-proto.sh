#!/usr/bin/env bash
set -euo pipefail

buf lint api/proto
if [ -z "${BUF_BREAKING_REF:-}" ] && [ -d .git ]; then
  BUF_BREAKING_REF=".git#branch=main"
fi
if [ -n "${BUF_BREAKING_REF:-}" ]; then
  buf breaking api/proto --against "${BUF_BREAKING_REF}"
fi
