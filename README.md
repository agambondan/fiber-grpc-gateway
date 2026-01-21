# fiber-grpc-gateway generator

CLI generator that scaffolds a Fiber HTTP gateway + gRPC server project from proto files.

## Install

```bash
go install github.com/agambondan/fiber-grpc-gateway/cmd/fgwgen@latest
```

## Usage

```bash
fgwgen --proto api/proto/service.proto --out ./generated --arch hexagonal
```

Module path defaults to `go_package` when available, or `example.com/<package>` when not.

Generate with a sample proto:

```bash
fgwgen --sample --out ./generated --arch hexagonal
```

Customize gateway route prefix:

```bash
fgwgen --proto api/proto/service.proto --out ./generated --route-prefix /v2
```

Route override from YAML/JSON/TOML:

```bash
fgwgen --proto api/proto/service.proto --out ./generated --route-config routes.yaml
```

## Combined Mode

```bash
go run ./cmd/combined
```

## Proto Lint

```bash
make lint-proto
```

## Example

- `example/hexagonal/README.md`
- `example/clean/README.md`

## Build .deb

```bash
make deb
```

Release details in `RELEASE.md`.
