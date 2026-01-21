BINARY_NAME ?= fgwgen
VERSION ?= 0.1.0

.PHONY: build
build:
	go build -o bin/$(BINARY_NAME) ./cmd/fgwgen

.PHONY: install
install:
	go install ./cmd/fgwgen

.PHONY: deb

deb:
	BIN_NAME=$(BINARY_NAME) VERSION=$(VERSION) ./scripts/build_deb.sh
