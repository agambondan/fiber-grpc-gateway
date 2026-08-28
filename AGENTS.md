# AGENTS.md

## Purpose

This repository builds a **project generator** that scaffolds a production-ready service for:

- **gRPC** as the internal contract (Protobuf-first).
- **Fiber** as the external HTTP gateway (REST/JSON → gRPC client calls).
- Optional **OpenAPI** generation and consistent request/response mapping.
- Strong operational defaults: config, logging, metrics, tracing, health checks, and CI.
- **Infra-ready** delivery: Docker images and Kubernetes manifests (base + overlays).

We aim to deliver the developer experience of `grpc-ecosystem/grpc-gateway` (proto-driven, predictable, toolable), while choosing **Fiber** as the HTTP runtime for speed and simplicity.

The generator must be delivered as:

- A Go-installable CLI binary (`go install ...`).
- An optional `.deb` package for Linux distribution.

---

## Non-Goals

- Running gRPC server _inside_ Fiber (Fiber is not a native gRPC server runtime).
- Implementing a full gRPC transcoder (HTTP/2 framing, streaming semantics parity) inside Fiber.
- Replacing Envoy/managed gateways for advanced edge features (mTLS termination, L7 policies at scale). We can integrate with them; we don’t compete with them.

---

## Architecture Overview

### High-level Flow

```
HTTP Client (REST/JSON)
  -> Fiber Gateway (auth, rate limit, validation, mapping)
    -> gRPC Client (protobuf)
      -> gRPC Service (business logic)
```

### Core Principles

1. **Proto is the source of truth**
    - Message schema, enums, service methods, and error model are defined in `.proto`.
2. **Separation of concerns**
    - HTTP gateway is an adapter layer; business logic lives in gRPC server.
3. **Repeatable generation**
    - Running the generator twice produces the same structure (idempotent where possible).
4. **Production-first defaults**
    - Observability, config, and safe deployment patterns are not optional.
5. **Explicit contracts**
    - Any mapping between HTTP and gRPC must be deterministic and testable.
6. **Architecture selectable**
    - The generator supports Hexagonal or Clean Architecture while keeping familiar package naming (`common`, `model`, `service`, `repository`, `transport`) similar to campaign-service.

---

## What We Generate

The generator produces a repository that includes:

- `cmd/gateway` (Fiber HTTP gateway)
- `cmd/server` (gRPC server)
- `api/proto` (protobuf contracts)
- `internal/*` (application + adapters + domain, varies by architecture)
- `external/` (third-party clients, event consumers, external proto deps)
- `pkg/` (public packages like generated proto)
- `tools/` (buf + codegen scripts)
- `deployments/` (Docker and Kubernetes)
- CI-ready Makefile targets

### Generation Inputs

- **Proto is optional;** if not provided, the generator creates `api/proto/sample.proto` as a starter.
- The output is a full project folder structure based on the selected architecture and flags.

---

## Selectable Folder Structures

The generator must support at least these modes:

- `--arch=hexagonal`
- `--arch=clean`

Both must:

- keep business logic out of transport layers,
- keep mapping deterministic,
- keep gRPC server and HTTP gateway separated,
- ship with Docker + Kubernetes,
- use familiar package naming aligned with campaign-service: `internal/common`, `internal/model`, `internal/service`, `internal/repository`, `internal/transport`.

### Option A — Hexagonal Architecture (Ports & Adapters)

**Intent:** domain and application depend on ports; adapters depend on ports; infrastructure/transport are outer rings.

```
.
├── api/
│   └── proto/
├── cmd/
│   ├── gateway/
│   └── server/
├── internal/
│   ├── common/                    # config, env, errors, helpers
│   ├── model/                     # domain models and DTOs
│   ├── service/
│   │   ├── ports/
│   │   │   ├── inbound/           # use case interfaces
│   │   │   └── outbound/          # repo/external service interfaces
│   │   └── usecase/               # inbound port implementations
│   ├── repository/
│   │   ├── persistence/           # DB repo -> outbound ports
│   │   └── grpcclient/            # gateway gRPC client wrappers
│   └── transport/
│       ├── grpcserver/            # gRPC service impl -> inbound ports
│       ├── httpfiber/             # Fiber handlers -> gRPC client by default
│       ├── middleware/
│       ├── health/
│       └── converter/
```

**Guidance:**

- `internal/service/ports/inbound` defines “what the system does” (use cases).
- `internal/transport` contains HTTP gateway and gRPC server adapters; no business logic lives here.
- `internal/repository` holds outbound adapters; implementations satisfy outbound ports.
- For grpc-gateway-like behavior, the Fiber gateway should call **gRPC client** wrappers (REST → gRPC) by default; direct service calls are optional (`--gateway-mode=direct`) but not the default.

### Option B — Clean Architecture (Entities / Use Cases / Interface Adapters)

**Intent:** dependencies point inward; use cases orchestrate; interfaces adapt; frameworks are outer.

```
.
├── api/
│   └── proto/
├── cmd/
│   ├── gateway/
│   └── server/
├── internal/
│   ├── common/                    # config, env, errors, helpers
│   ├── model/                     # domain entities and value objects
│   ├── service/
│   │   ├── interfaces/            # input/output boundaries (ports)
│   │   └── impl/                  # use case implementations
│   ├── transport/
│   │   ├── controllers/
│   │   │   ├── httpfiber/         # Fiber controllers (gateway)
│   │   │   └── grpcserver/        # gRPC controllers (server)
│   │   ├── middleware/
│   │   ├── health/
│   │   └── converter/
│   └── repository/
│       ├── persistence/           # DB gateway
│       └── grpcclient/            # gRPC client for gateway
```

**Guidance:**

- Controllers call use cases via interfaces.
- `internal/repository` hosts gateways that satisfy output boundaries.
- For grpc-gateway-like behavior, the Fiber gateway controllers should call **gRPC client** wrappers by default; direct use case execution is optional (`--gateway-mode=direct`) but not the default.

---

## How Fiber “gRPC Gateway” Works Here

We implement **REST → gRPC** translation in the gateway by:

- Parsing JSON body/query/path params
- Mapping to protobuf request messages (type-safe helpers)
- Calling gRPC client method
- Mapping protobuf response to JSON
- Mapping gRPC status codes to HTTP codes + error bodies

This is **not** HTTP/2 gRPC ingress. It’s an adapter.

### Mapping Sources

Support at least one of these mapping modes (select via generator flags):

1. **Proto annotations-driven mapping (recommended)**
    - Use `google.api.http` annotations.
2. **Config-driven mapping**
    - A YAML/JSON file binds routes to RPC methods.
3. **Hybrid**
    - Annotations for paths, config for advanced mapping options.

---

## Infra: Docker and Kubernetes (Required)

### Docker (Required)

Generated repository must include **two images**:

- `gateway` image: runs Fiber HTTP server
- `server` image: runs gRPC server

Requirements:

- Multi-stage builds
- Minimal runtime base (e.g., distroless or alpine) with CA certs
- Non-root user at runtime
- Reproducible builds (pin versions where sensible)
- Health endpoints and/or `grpc_health_probe` support (configurable)

**Expected files (minimum):**

- `deployments/docker/Dockerfile.gateway`
- `deployments/docker/Dockerfile.server`
- `deployments/docker/.dockerignore` (optional but recommended)

### Kubernetes (Required)

Generated repository must include a Kustomize layout:

```
deployments/k8s/
  base/
    server-deploy.yaml
    server-svc.yaml
    gateway-deploy.yaml
    gateway-svc.yaml
    configmap.yaml
    secret.yaml                # template only; no real secrets
    hpa.yaml                   # optional
    kustomization.yaml
  overlays/
    dev/
      kustomization.yaml
      patch-env.yaml
    prod/
      kustomization.yaml
      patch-resources.yaml
      ingress.yaml             # optional
```

Requirements:

- Separate Deployments for gateway and server
- Config via ConfigMap; secrets via Secret template (never commit real values)
- Liveness/Readiness probes:
    - gateway: HTTP health endpoint (e.g., `/healthz`, `/readyz`)
    - server: gRPC health probe or HTTP sidecar endpoint (choose one; default is gRPC health)
- Resource requests/limits included in prod overlay
- Namespaced and label-consistent (`app.kubernetes.io/*` labels)

---

## Observability Requirements

Generated project must include:

- **Structured logging** (JSON logs) with request_id and method names
- **Metrics**:
    - HTTP: request count, latency, status codes
    - gRPC: client/server latency and code counts
- **Tracing** (OpenTelemetry):
    - propagate trace context from HTTP → gRPC
    - span naming:
        - `http.gateway.<route>`
        - `grpc.client.<Service>/<Method>`
        - `grpc.server.<Service>/<Method>`

---

## Security Requirements

Baseline expectations:

- Input validation at gateway boundary (reject invalid early)
- Auth at gateway and/or server via interceptors (configurable)
- Rate limiting (optional but easy to enable)
- Strict CORS config for browser use-cases
- Safe error responses (no stack trace leakage)
- No secrets in repo; use env + Secret templates

---

## Generator Design

The generator itself should be:

- **Composable**: templates + modules
- **Deterministic**: same inputs → same outputs
- **Tested**: golden file tests for generated output
- **Extensible**: adding modules doesn’t break existing projects
- **Installable**:
    - Provide a Go CLI entrypoint for `go install`.
    - Support packaging into a `.deb` for distribution.

### Recommended Approach

- Use a minimal CLI (e.g., `cobra` or `urfave/cli`)
- Template engine: Go `text/template` (keep dependencies small)
- Keep template logic simple; prefer Go helper functions over complex templates
- Use `buf` to drive protobuf generation consistently

### Suggested Flags (Minimum)

- `--http-mapping=annotations|config|hybrid`
- `--openapi=true|false`
- `--observability=otel|none`
- `--auth=none|apikey|jwt`
- `--k8s=true|false` (default true)
- `--docker=true|false` (default true)

---

## Agent Responsibilities

If you are an agent/maintainer working on this repo:

1. **Maintain Architectural Integrity**
    - Keep gRPC server independent of the HTTP gateway.
    - Don’t add business logic into Fiber handlers.
    - Ensure mapping logic is deterministic and covered by tests.

2. **Preserve Production Defaults**
    - Generated project must compile and run locally via one command (`make dev` or equivalent).
    - Must include config, logging, health checks, and infra scaffolding.

3. **Code Quality Rules**
    - Prefer explicitness over cleverness.
    - Keep packages cohesive; avoid cyclic deps.
    - Avoid global mutable state; hide behind constructors.

---

## Development Workflow

Expected commands (generator repo):

- `make lint`
- `make test`
- `make generate`
- `make snapshot` (updates golden outputs)
- `make verify` (CI-equivalent)

### Golden Tests

We maintain snapshot tests where a sample input config generates a project, and we compare the output tree against committed golden files.

Agents must:

- update snapshots only when intentional changes occur
- explain snapshot diffs in PR description

---

## Pull Request Expectations

A PR should include:

- Clear description of user-facing changes to generated output
- Updated golden snapshots (if output changes)
- Tests for mapping/generator logic
- Minimal scope (one feature per PR if possible)

---

## Quick Mental Model

- **Proto defines reality**
- **gRPC server is the product**
- **Fiber is the adapter**
- **Generator is the factory**
- **Factory must be deterministic, tested, and production-ready by default**
