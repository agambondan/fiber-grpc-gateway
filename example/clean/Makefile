BINARY_GATEWAY ?= gateway
BINARY_SERVER ?= server
BINARY_COMBINED ?= combined

.PHONY: build
build:
	go build -o bin/$(BINARY_GATEWAY) ./cmd/gateway
	go build -o bin/$(BINARY_SERVER) ./cmd/server
	go build -o bin/$(BINARY_COMBINED) ./cmd/combined

.PHONY: build-combined
build-combined:
	go build -o bin/$(BINARY_COMBINED) ./cmd/combined

.PHONY: generate
generate:
	buf generate api/proto --template tools/buf.gen.yaml

.PHONY: lint-proto
lint-proto:
	./tools/lint-proto.sh

.PHONY: lint
lint:
	./tools/lint.sh

.PHONY: test
test:
	go test ./...

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: dev
dev:
	go run ./cmd/combined

.PHONY: dev-combined
dev-combined:
	go run ./cmd/combined

.PHONY: dev-gateway
dev-gateway:
	go run ./cmd/gateway

.PHONY: smoke
smoke:
	./tools/smoke.sh

.PHONY: docker-combined
docker-combined:
	docker build -f deployments/docker/Dockerfile.combined -t $(BINARY_COMBINED):latest .
