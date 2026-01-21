# fiber-grpc-gateway generator

CLI generator that scaffolds a Fiber HTTP gateway + gRPC server project from proto files (or a sample proto when none is provided).

## Install

```bash
go install github.com/agambondan/fiber-grpc-gateway/cmd/fgwgen@latest
```

## Usage

```bash
fgwgen --proto api/proto/service.proto --out ./my-service --arch hexagonal
```

Module path defaults to `go_package` when available, or `example.com/<package>` when not.

Generate a skeleton with a sample proto (or omit `--proto` to do the same):

```bash
fgwgen --sample --out ./my-service --arch hexagonal
```

Customize gateway route prefix:

```bash
fgwgen --proto api/proto/service.proto --out ./my-service --route-prefix /v2
```

Route override from YAML/JSON/TOML:

```bash
fgwgen --proto api/proto/service.proto --out ./my-service --route-config routes.yaml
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
