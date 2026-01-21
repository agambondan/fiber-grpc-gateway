#!/usr/bin/env bash
set -euo pipefail

buf generate api/proto --template tools/buf.gen.yaml
