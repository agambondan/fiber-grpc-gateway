package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHexagonalWithDockerK8s(t *testing.T) {
	root := t.TempDir()
	protoPath := filepath.Join(root, "sample.proto")
	protoContent := `syntax = "proto3";

package promo.campaign;

service CampaignService {
  rpc Ping (PingRequest) returns (PingResponse);
  rpc GetStatus (StatusRequest) returns (StatusResponse);
}

service AuditService {
  rpc List (ListRequest) returns (ListResponse);
}

message PingRequest {}
message PingResponse {}
message StatusRequest {}
message StatusResponse {}
message ListRequest {}
message ListResponse {}
`
	if err := os.WriteFile(protoPath, []byte(protoContent), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}

	outDir := filepath.Join(root, "out")
	cfg := Config{
		ProtoFiles:    []string{protoPath},
		OutDir:        outDir,
		Arch:          "hexagonal",
		HTTPMapping:   "annotations",
		OpenAPI:       true,
		Observability: "otel",
		Auth:          "none",
		K8s:           true,
		Docker:        true,
		GatewayMode:   "grpc",
		BinaryName:    "fgwgen",
	}

	routeConfigPath := filepath.Join(root, "routes.yaml")
	routeConfig := "campaignservice.ping: /config/ping\n"
	if err := os.WriteFile(routeConfigPath, []byte(routeConfig), 0o644); err != nil {
		t.Fatalf("write route config: %v", err)
	}
	cfg.RouteConfig = routeConfigPath
	cfg.RouteMap = map[string]string{
		"campaignservice.ping": "/custom/ping",
	}
	cfg.ServicePrefix = map[string]string{
		"auditservice": "/audit",
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("run: %v", err)
	}

	assertExists(t, filepath.Join(outDir, "cmd", "gateway", "main.go"))
	assertExists(t, filepath.Join(outDir, "cmd", "server", "main.go"))
	assertExists(t, filepath.Join(outDir, "cmd", "combined", "main.go"))
	assertExists(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"))
	assertExists(t, filepath.Join(outDir, "internal", "repository", "grpcclient", "client.go"))
	assertExists(t, filepath.Join(outDir, "mocks", "store.go"))
	assertExists(t, filepath.Join(outDir, "mocks", "store.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "observability", "otel.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "observability", "grpc.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "observability", "metrics.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "errors", "errors.go"))
	assertExists(t, filepath.Join(outDir, "tools", "buf.yaml"))
	assertExists(t, filepath.Join(outDir, "tools", "lint-proto.sh"))
	assertExists(t, filepath.Join(outDir, "tools", "smoke.sh"))
	assertExists(t, filepath.Join(outDir, "example.env"))
	assertExists(t, filepath.Join(outDir, "config.example.yaml"))
	assertExists(t, filepath.Join(outDir, "assets", "logo.txt"))
	assertExists(t, filepath.Join(outDir, ".github", "workflows", "ci.yaml"))
	assertExists(t, filepath.Join(outDir, "Jenkinsfile"))
	assertExists(t, filepath.Join(outDir, "deployments", "docker", "Dockerfile.gateway"))
	assertExists(t, filepath.Join(outDir, "deployments", "docker", "Dockerfile.combined"))
	assertExists(t, filepath.Join(outDir, "deployments", "k8s", "base", "gateway-deploy.yaml"))
	assertExists(t, filepath.Join(outDir, "internal", "service", "ports", "inbound"))
	assertExists(t, filepath.Join(outDir, "internal", "service", "usecase", "campaign_service_ping_test.go"))
	assertExists(t, filepath.Join(outDir, "internal", "transport", "middleware", "http.go"))
	assertExists(t, filepath.Join(outDir, "internal", "transport", "middleware", "grpc.go"))
	assertExists(t, filepath.Join(outDir, "internal", "transport", "middleware", "common.go"))
	assertExists(t, filepath.Join(outDir, "api", "openapi", "openapi.yaml"))
	assertExists(t, filepath.Join(outDir, "docs", "redoc.html"))
	assertExists(t, filepath.Join(outDir, "docs", "redocly.yaml"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "runtime", "wire.go"))
	assertExists(t, filepath.Join(outDir, "pkg", "validation.go"))
	assertFileContains(t, filepath.Join(outDir, "cmd", "gateway", "main.go"), "handler.Register")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "Ping(ctx, req)")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "protojson.Unmarshal")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "applyParams")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "protoreflect")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "/custom/ping")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "campaignservice/getstatus")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "/audit/auditservice/list")
	assertFileContains(t, filepath.Join(outDir, "internal", "common", "config", "config.go"), "getEnv")
	assertFileContains(t, filepath.Join(outDir, "internal", "common", "config", "config.go"), "GRPC_TIMEOUT")
	assertFileContains(t, filepath.Join(outDir, "internal", "common", "config", "config.go"), "Observability")
	assertFileContains(t, filepath.Join(outDir, "tools", "buf.gen.yaml"), "go-grpc")
	assertFileContains(t, filepath.Join(outDir, "tools", "lint.sh"), "go vet")
	assertFileContains(t, filepath.Join(outDir, "tools", "lint-proto.sh"), "buf lint")
	assertFileContains(t, filepath.Join(outDir, "example.env"), "GRPC_RETRY_ATTEMPTS")
	assertFileContains(t, filepath.Join(outDir, "example.env"), "OBSERVABILITY")
	assertFileContains(t, filepath.Join(outDir, "example.env"), "OTEL_EXPORTER_OTLP_INSECURE")
	assertFileContains(t, filepath.Join(outDir, "example.env"), "AUTH_MODE")
	assertFileContains(t, filepath.Join(outDir, "example.env"), "RATE_LIMIT_RPS")
	assertFileContains(t, filepath.Join(outDir, "internal", "repository", "grpcclient", "client.go"), "NewCampaignServiceClient")
	assertFileContains(t, filepath.Join(outDir, "internal", "repository", "grpcclient", "client.go"), "CampaignServiceGetStatus(")
	assertFileContains(t, filepath.Join(outDir, "internal", "repository", "grpcclient", "client.go"), "AuditServiceList(")
	assertFileContains(t, filepath.Join(outDir, "internal", "common", "observability", "metrics.go"), "UnaryClientMetricsInterceptor")

	goModPath := filepath.Join(outDir, "go.mod")
	content, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(content), "module example.com/campaign") {
		t.Fatalf("unexpected go.mod module path: %s", string(content))
	}
}

func TestRunCleanWithoutDockerK8s(t *testing.T) {
	root := t.TempDir()
	protoPath := filepath.Join(root, "sample.proto")
	protoContent := `syntax = "proto3";

package sample.clean;

service CleanService {
  rpc Ping (PingRequest) returns (PingResponse);
}
message PingRequest {}
message PingResponse {}
`
	if err := os.WriteFile(protoPath, []byte(protoContent), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}

	outDir := filepath.Join(root, "out")
	cfg := Config{
		ProtoFiles:    []string{protoPath},
		OutDir:        outDir,
		Arch:          "clean",
		HTTPMapping:   "annotations",
		Observability: "otel",
		Auth:          "none",
		K8s:           false,
		Docker:        false,
		GatewayMode:   "grpc",
		BinaryName:    "fgwgen",
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("run: %v", err)
	}

	assertExists(t, filepath.Join(outDir, "internal", "service", "interfaces"))
	assertExists(t, filepath.Join(outDir, "internal", "transport", "controllers", "httpfiber"))
	assertExists(t, filepath.Join(outDir, "internal", "transport", "controllers", "httpfiber", "handler.go"))
	assertExists(t, filepath.Join(outDir, "internal", "repository", "grpcclient", "client.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "observability", "otel.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "observability", "grpc.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "observability", "metrics.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "errors", "errors.go"))
	assertExists(t, filepath.Join(outDir, "tools", "buf.gen.yaml"))
	assertExists(t, filepath.Join(outDir, "tools", "lint-proto.sh"))
	assertExists(t, filepath.Join(outDir, "example.env"))
	assertExists(t, filepath.Join(outDir, "config.example.yaml"))
	assertExists(t, filepath.Join(outDir, ".github", "workflows", "ci.yaml"))
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "controllers", "httpfiber", "handler.go"), "Ping(")
	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "controllers", "httpfiber", "handler.go"), "applyParams")
	assertFileContains(t, filepath.Join(outDir, "cmd", "combined", "main.go"), "grpcserver.Register")
	assertFileContains(t, filepath.Join(outDir, "cmd", "combined", "main.go"), "GracefulStop")
	assertFileContains(t, filepath.Join(outDir, "internal", "common", "config", "config.go"), "LOG_LEVEL")
	assertFileContains(t, filepath.Join(outDir, "internal", "common", "config", "config.go"), "GRPC_RETRY_BACKOFF")
	assertFileContains(t, filepath.Join(outDir, "README.md"), "HTTP Mapping")
	assertFileContains(t, filepath.Join(outDir, "Makefile"), "lint-proto")
	assertFileContains(t, filepath.Join(outDir, "Makefile"), "tidy")
	assertFileContains(t, filepath.Join(outDir, "internal", "common", "observability", "metrics.go"), "UnaryServerMetricsInterceptor")
	assertExists(t, filepath.Join(outDir, "internal", "service", "impl", "clean_service_ping_test.go"))
	assertExists(t, filepath.Join(outDir, "internal", "common", "runtime", "wire.go"))
	assertExists(t, filepath.Join(outDir, "pkg", "validation.go"))

	if _, err := os.Stat(filepath.Join(outDir, "deployments", "docker")); err == nil {
		t.Fatalf("expected docker directory to be absent")
	}
	if _, err := os.Stat(filepath.Join(outDir, "deployments", "k8s")); err == nil {
		t.Fatalf("expected k8s directory to be absent")
	}
}

func TestRunSampleProto(t *testing.T) {
	root := t.TempDir()
	outDir := filepath.Join(root, "out")
	cfg := Config{
		ProtoFiles:    nil,
		OutDir:        outDir,
		Arch:          "hexagonal",
		HTTPMapping:   "annotations",
		Observability: "otel",
		Auth:          "none",
		K8s:           false,
		Docker:        false,
		GatewayMode:   "grpc",
		BinaryName:    "fgwgen",
		Sample:        true,
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("run: %v", err)
	}

	assertExists(t, filepath.Join(outDir, "api", "proto", "sample.proto"))
	assertFileContains(t, filepath.Join(outDir, "api", "proto", "sample.proto"), "SampleService")
	assertFileContains(t, filepath.Join(outDir, "api", "proto", "sample.proto"), "go_package")
	assertFileContains(t, filepath.Join(outDir, "go.mod"), "module example.com/sample/ping")
}

func TestRunRouteConflict(t *testing.T) {
	root := t.TempDir()
	protoPath := filepath.Join(root, "sample.proto")
	protoContent := `syntax = "proto3";

package conflict.sample;

service ConflictService {
  rpc First (FirstRequest) returns (FirstResponse);
  rpc Second (SecondRequest) returns (SecondResponse);
}

message FirstRequest {}
message FirstResponse {}
message SecondRequest {}
message SecondResponse {}
`
	if err := os.WriteFile(protoPath, []byte(protoContent), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}

	outDir := filepath.Join(root, "out")
	cfg := Config{
		ProtoFiles:    []string{protoPath},
		OutDir:        outDir,
		Arch:          "hexagonal",
		HTTPMapping:   "annotations",
		Observability: "otel",
		Auth:          "none",
		K8s:           false,
		Docker:        false,
		GatewayMode:   "grpc",
		RouteMap: map[string]string{
			"conflictservice.first":  "/dup",
			"conflictservice.second": "/dup",
		},
		BinaryName: "fgwgen",
	}

	if err := Run(cfg); err == nil {
		t.Fatalf("expected route conflict error")
	}
}

func TestRunRouteConfigJSON(t *testing.T) {
	root := t.TempDir()
	protoPath := filepath.Join(root, "sample.proto")
	protoContent := `syntax = "proto3";

package json.sample;

service JsonService {
  rpc Ping (PingRequest) returns (PingResponse);
}

message PingRequest {}
message PingResponse {}
`
	if err := os.WriteFile(protoPath, []byte(protoContent), 0o644); err != nil {
		t.Fatalf("write proto: %v", err)
	}

	routeConfigPath := filepath.Join(root, "routes.json")
	routeConfig := `{"jsonservice.ping": "/json/ping"}`
	if err := os.WriteFile(routeConfigPath, []byte(routeConfig), 0o644); err != nil {
		t.Fatalf("write route config: %v", err)
	}

	outDir := filepath.Join(root, "out")
	cfg := Config{
		ProtoFiles:    []string{protoPath},
		OutDir:        outDir,
		Arch:          "hexagonal",
		HTTPMapping:   "annotations",
		Observability: "otel",
		Auth:          "none",
		K8s:           false,
		Docker:        false,
		GatewayMode:   "grpc",
		RouteConfig:   routeConfigPath,
		BinaryName:    "fgwgen",
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("run: %v", err)
	}

	assertFileContains(t, filepath.Join(outDir, "internal", "transport", "httpfiber", "handler.go"), "/json/ping")
}

func assertExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected %s to exist: %v", path, err)
	}
}

func assertFileContains(t *testing.T, path string, fragment string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if !strings.Contains(string(content), fragment) {
		t.Fatalf("expected %s to contain %q", path, fragment)
	}
}
