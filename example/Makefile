generate-clean:
	#!/usr/bin/env bash
	set -euo pipefail

	ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)

	cd "$ROOT_DIR"

	go run ./cmd/fgwgen --proto ./example/clean/api/proto/calculator.proto --out ./example/clean --arch clean --route-prefix /v1 --force

	echo "Generated project at ./example/clean"

generate-hexagonal:
	#!/usr/bin/env bash
	set -euo pipefail

	ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)

	cd "$ROOT_DIR"

	go run ./cmd/fgwgen --proto ./example/hexagonal/api/proto/calculator.proto --out ./example/hexagonal --arch hexagonal --route-prefix /v1 --force

	echo "Generated project at ./example/hexagonal"
