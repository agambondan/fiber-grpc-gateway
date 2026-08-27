package generator

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// Config captures generation inputs.
type Config struct {
	ProtoFiles          []string
	ProtoDir            string
	ProtoExcludeFiles   []string
	ProtoExcludeDirs    []string
	OutDir              string
	Arch                string
	HTTPMapping         string
	OpenAPI             bool
	OpenAPITitle        string
	OpenAPIVersion      string
	OpenAPIServer       string
	Observability       string
	Auth                string
	AuthPublicPaths     string
	AuthRequiredPaths   string
	AuthPublicMethods   string
	AuthRequiredMethods string
	K8s                 bool
	K8sCombined         bool
	Docker              bool
	GatewayMode         string
	ModulePath          string
	RoutePrefix         string
	RouteMap            map[string]string
	RouteConfig         string
	ServicePrefix       map[string]string
	RateLimitRPS        float64
	RateLimitBurst      int
	RateLimitKeyOrder   string
	Force               bool
	BinaryName          string
	Sample              bool
}

// Run executes the generator.
func Run(cfg Config) error {
	prepared, meta, err := prepareConfig(cfg)
	if err != nil {
		return err
	}
	cfg = prepared

	if err := ensureOutDir(cfg.OutDir, cfg.Force); err != nil {
		return err
	}

	layout, err := buildLayout(cfg.Arch, cfg.Docker, cfg.K8s)
	if err != nil {
		return err
	}

	if err := createDirectories(cfg.OutDir, layout); err != nil {
		return err
	}

	if len(cfg.ProtoFiles) > 0 {
		if err := copyProtoFiles(cfg.OutDir, cfg.ProtoFiles); err != nil {
			return err
		}
	} else {
		if err := writeSampleProto(cfg.OutDir); err != nil {
			return err
		}
	}

	if err := writeScaffold(cfg, meta); err != nil {
		return err
	}

	if err := writeReadme(cfg, meta); err != nil {
		return err
	}

	return nil
}

// Plan returns the file list that would be generated.
func Plan(cfg Config) ([]string, error) {
	prepared, meta, err := prepareConfig(cfg)
	if err != nil {
		return nil, err
	}
	cfg = prepared

	files := []string{
		"go.mod",
		".gitignore",
		"Makefile",
		"example.env",
		"config.example.yaml",
		"Jenkinsfile",
		"routes.yaml",
		"assets/logo.txt",
		filepath.Join("cmd", "api", "main.go"),
		filepath.Join("cmd", "grpc", "main.go"),
		filepath.Join("cmd", "worker", "main.go"),
		filepath.Join("internal", "common", "config", "config.go"),
		filepath.Join("internal", "common", "logger", "logger.go"),
		filepath.Join("internal", "common", "errors", "errors.go"),
		filepath.Join("internal", "common", "runtime", "wire.go"),
		filepath.Join("internal", "common", "observability", "otel.go"),
		filepath.Join("internal", "common", "observability", "grpc.go"),
		filepath.Join("internal", "common", "observability", "metrics.go"),
		filepath.Join("internal", "repository", "persistence", "persistence.go"),
		filepath.Join("internal", "adapter", "outbound", "persistence", "persistence.go"),
		filepath.Join("mocks", "store.go"),
		filepath.Join("internal", "repository", "grpcclient", "client.go"),
		filepath.Join("internal", "adapter", "outbound", "grpcclient", "client.go"),
		filepath.Join("internal", "app", "container.go"),
		filepath.Join("internal", "app", "routes.go"),
		filepath.Join("internal", "model", "model.go"),
		filepath.Join("internal", "transport", "middleware", "http.go"),
		filepath.Join("internal", "transport", "middleware", "grpc.go"),
		filepath.Join("internal", "transport", "middleware", "common.go"),
		filepath.Join("pkg", "validation.go"),
		filepath.Join("cmd", "gateway", "main.go"),
		filepath.Join("cmd", "server", "main.go"),
		filepath.Join("cmd", "combined", "main.go"),
		filepath.Join("tools", "buf.yaml"),
		filepath.Join("tools", "buf.gen.yaml"),
		filepath.Join("tools", "generate.sh"),
		filepath.Join("tools", "lint.sh"),
		filepath.Join("tools", "lint-proto.sh"),
		filepath.Join("tools", "format.sh"),
		filepath.Join("tools", "ci.sh"),
		filepath.Join("tools", "smoke.sh"),
		".github/workflows/ci.yaml",
	}

	if cfg.Arch == "clean" {
		files = append(files, filepath.Join("internal", "service", "interfaces", "usecase.go"))
	} else {
		files = append(files,
			filepath.Join("internal", "service", "ports", "inbound", "usecase.go"),
			filepath.Join("internal", "service", "ports", "outbound", "ports.go"),
		)
	}

	services := buildServiceTemplates(meta.Services)
	if cfg.Arch == "clean" {
		files = append(files,
			filepath.Join("internal", "transport", "controllers", "grpcserver", "register.go"),
			filepath.Join("internal", "transport", "controllers", "httpfiber", "handler.go"),
		)
	} else {
		files = append(files,
			filepath.Join("internal", "transport", "grpcserver", "register.go"),
			filepath.Join("internal", "transport", "httpfiber", "handler.go"),
			filepath.Join("internal", "adapter", "inbound", "grpcserver", "register.go"),
			filepath.Join("internal", "adapter", "inbound", "httpfiber", "handler.go"),
		)
	}
	for _, svc := range services {
		files = append(files,
			filepath.Join("internal", "app", "routes_"+fileSlug(svc.Name)+".go"),
			filepath.Join("internal", "port", fileSlug(svc.Name), "inbound.go"),
			filepath.Join("internal", "port", fileSlug(svc.Name), "outbound.go"),
			filepath.Join("internal", "worker", fileSlug(svc.Name), "processor.go"),
		)
		if cfg.Arch == "clean" {
			files = append(files,
				filepath.Join("internal", "service", "impl", fileSlug(svc.Name)+"_usecase.go"),
			)
			for _, method := range svc.Methods {
				files = append(files, filepath.Join("internal", "service", "impl", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go"))
				files = append(files, filepath.Join("internal", "service", "impl", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+"_test.go"))
			}
			files = append(files, filepath.Join("internal", "transport", "controllers", "grpcserver", fileSlug(svc.Name)+"_handler.go"))
			for _, method := range svc.Methods {
				files = append(files, filepath.Join("internal", "transport", "controllers", "grpcserver", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go"))
			}
		} else {
			files = append(files,
				filepath.Join("internal", "service", "usecase", fileSlug(svc.Name)+"_usecase.go"),
			)
			for _, method := range svc.Methods {
				files = append(files, filepath.Join("internal", "service", "usecase", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go"))
				files = append(files, filepath.Join("internal", "service", "usecase", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+"_test.go"))
			}
			files = append(files, filepath.Join("internal", "transport", "grpcserver", fileSlug(svc.Name)+"_handler.go"))
			files = append(files, filepath.Join("internal", "adapter", "inbound", "grpcserver", fileSlug(svc.Name)+"_handler.go"))
			for _, method := range svc.Methods {
				files = append(files, filepath.Join("internal", "transport", "grpcserver", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go"))
				files = append(files, filepath.Join("internal", "adapter", "inbound", "grpcserver", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go"))
			}
		}
	}

	if cfg.OpenAPI {
		files = append(files,
			filepath.Join("api", "openapi", "openapi.yaml"),
			filepath.Join("api", "openapi", "openapi.json"),
			filepath.Join("docs", "redocly.yaml"),
			filepath.Join("docs", "redoc.html"),
		)
	}

	if cfg.Docker {
		files = append(files,
			filepath.Join("deployments", "docker", "Dockerfile.gateway"),
			filepath.Join("deployments", "docker", "Dockerfile.server"),
			filepath.Join("deployments", "docker", "Dockerfile.combined"),
			filepath.Join("deployments", "docker", ".dockerignore"),
		)
	}
	if cfg.K8s {
		files = append(files,
			filepath.Join("deployments", "k8s", "base", "gateway-deploy.yaml"),
			filepath.Join("deployments", "k8s", "base", "gateway-svc.yaml"),
			filepath.Join("deployments", "k8s", "base", "server-deploy.yaml"),
			filepath.Join("deployments", "k8s", "base", "server-svc.yaml"),
			filepath.Join("deployments", "k8s", "base", "configmap.yaml"),
			filepath.Join("deployments", "k8s", "base", "secret.yaml"),
			filepath.Join("deployments", "k8s", "base", "kustomization.yaml"),
			filepath.Join("deployments", "k8s", "overlays", "dev", "kustomization.yaml"),
			filepath.Join("deployments", "k8s", "overlays", "dev", "patch-env.yaml"),
			filepath.Join("deployments", "k8s", "overlays", "prod", "kustomization.yaml"),
			filepath.Join("deployments", "k8s", "overlays", "prod", "patch-resources.yaml"),
		)
		if cfg.K8sCombined {
			files = append(files,
				filepath.Join("deployments", "k8s", "base", "combined-deploy.yaml"),
				filepath.Join("deployments", "k8s", "base", "combined-svc.yaml"),
			)
		}
	}

	return files, nil
}

func prepareConfig(cfg Config) (Config, ProtoMeta, error) {
	if len(cfg.ProtoFiles) == 0 && strings.TrimSpace(cfg.ProtoDir) == "" {
		cfg.Sample = true
	}

	arch := strings.ToLower(cfg.Arch)
	if arch != "hexagonal" && arch != "clean" {
		return Config{}, ProtoMeta{}, fmt.Errorf("unsupported arch: %s", cfg.Arch)
	}
	cfg.Arch = arch

	cfg.HTTPMapping = strings.ToLower(cfg.HTTPMapping)
	if !isAllowed(cfg.HTTPMapping, "annotations", "config", "hybrid") {
		return Config{}, ProtoMeta{}, fmt.Errorf("unsupported http-mapping: %s", cfg.HTTPMapping)
	}

	cfg.Observability = strings.ToLower(cfg.Observability)
	if !isAllowed(cfg.Observability, "otel", "none") {
		return Config{}, ProtoMeta{}, fmt.Errorf("unsupported observability: %s", cfg.Observability)
	}

	cfg.Auth = strings.ToLower(cfg.Auth)
	if !isAllowed(cfg.Auth, "none", "apikey", "jwt") {
		return Config{}, ProtoMeta{}, fmt.Errorf("unsupported auth: %s", cfg.Auth)
	}

	cfg.GatewayMode = strings.ToLower(cfg.GatewayMode)
	if !isAllowed(cfg.GatewayMode, "grpc", "direct") {
		return Config{}, ProtoMeta{}, fmt.Errorf("unsupported gateway-mode: %s", cfg.GatewayMode)
	}

	cfg.RoutePrefix = normalizeRoutePrefix(cfg.RoutePrefix)
	routeMap := cfg.RouteMap
	if cfg.RouteConfig != "" {
		loaded, err := loadRouteConfig(cfg.RouteConfig)
		if err != nil {
			return Config{}, ProtoMeta{}, err
		}
		routeMap = mergeRouteMap(loaded, routeMap)
	}
	cfg.RouteMap = normalizeRouteMap(routeMap)
	cfg.ServicePrefix = normalizeServicePrefixMap(cfg.ServicePrefix)

	if strings.TrimSpace(cfg.ProtoDir) != "" {
		collected, err := collectProtoFiles(cfg.ProtoDir, cfg.ProtoExcludeFiles, cfg.ProtoExcludeDirs)
		if err != nil {
			return Config{}, ProtoMeta{}, err
		}
		cfg.ProtoFiles = append(cfg.ProtoFiles, collected...)
	}

	meta, err := loadProtoMeta(cfg)
	if err != nil {
		return Config{}, ProtoMeta{}, err
	}

	if cfg.RoutePrefix == "" || cfg.RoutePrefix == "/v1" {
		if meta.RoutePrefix != "" {
			cfg.RoutePrefix = meta.RoutePrefix
		}
	}
	if len(meta.ServicePrefix) > 0 {
		cfg.ServicePrefix = mergeServicePrefix(meta.ServicePrefix, cfg.ServicePrefix)
	}

	if cfg.ModulePath == "" {
		if modulePath := modulePathFromGoPackage(meta.GoPackage); modulePath != "" {
			cfg.ModulePath = modulePath
		} else {
			cfg.ModulePath = defaultModulePath(meta)
		}
	}

	if strings.TrimSpace(cfg.AuthPublicPaths) == "" {
		cfg.AuthPublicPaths = "/healthz,/readyz,/openapi.json,/openapi.yaml"
	}
	if strings.TrimSpace(cfg.RateLimitKeyOrder) == "" {
		cfg.RateLimitKeyOrder = "x-api-key,authorization,ip"
	}

	return cfg, meta, nil
}

func loadProtoMeta(cfg Config) (ProtoMeta, error) {
	if len(cfg.ProtoFiles) > 0 {
		return ParseProtoFiles(cfg.ProtoFiles)
	}
	return sampleProtoMeta(), nil
}

func collectProtoFiles(root string, excludeFiles []string, excludeDirs []string) ([]string, error) {
	root = filepath.Clean(root)
	fileExcludes := normalizeExcludeFiles(excludeFiles)
	dirExcludes := normalizeExcludeDirs(excludeDirs)
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if shouldSkipDir(path, root, dirExcludes) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".proto" {
			return nil
		}
		if shouldSkipFile(path, fileExcludes) {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

func normalizeExcludeFiles(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		out = append(out, filepath.Clean(trimmed))
	}
	return out
}

func normalizeExcludeDirs(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		out = append(out, filepath.Clean(trimmed))
	}
	return out
}

func shouldSkipDir(path string, root string, excludeDirs []string) bool {
	for _, exclude := range excludeDirs {
		if exclude == "" {
			continue
		}
		if filepath.IsAbs(exclude) {
			if path == exclude || strings.HasPrefix(path, exclude+string(os.PathSeparator)) {
				return true
			}
			continue
		}
		base := filepath.Base(path)
		if base == exclude {
			return true
		}
		rel, err := filepath.Rel(root, path)
		if err == nil && rel == exclude {
			return true
		}
		if strings.Contains(path, string(os.PathSeparator)+exclude+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func shouldSkipFile(path string, excludeFiles []string) bool {
	base := filepath.Base(path)
	for _, exclude := range excludeFiles {
		if exclude == "" {
			continue
		}
		if filepath.IsAbs(exclude) || strings.Contains(exclude, string(os.PathSeparator)) || strings.HasSuffix(exclude, ".proto") {
			if filepath.Clean(path) == filepath.Clean(exclude) {
				return true
			}
			continue
		}
		if base == exclude {
			return true
		}
	}
	return false
}

func ensureOutDir(outDir string, force bool) error {
	info, err := os.Stat(outDir)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(outDir, 0o755)
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("output path is not a directory: %s", outDir)
	}
	if !force {
		entries, err := os.ReadDir(outDir)
		if err != nil {
			return err
		}
		if len(entries) > 0 {
			return fmt.Errorf("output directory not empty: %s (use --force to overwrite)", outDir)
		}
	}
	return nil
}

func buildLayout(arch string, docker bool, k8s bool) ([]string, error) {
	dirs := []string{
		".github/workflows",
		"api/proto",
		"api/openapi",
		"assets",
		"docs",
		"cmd/api",
		"cmd/grpc",
		"cmd/worker",
		"cmd/combined",
		"cmd/gateway",
		"cmd/server",
		"internal/app",
		"internal/domain",
		"internal/port",
		"internal/worker",
		"internal/adapter/inbound/httpfiber",
		"internal/adapter/inbound/grpcserver",
		"internal/adapter/outbound/persistence",
		"internal/adapter/outbound/grpcclient",
		"internal/common",
		"internal/model",
		"internal/repository/persistence",
		"internal/repository/grpcclient",
		"internal/transport/middleware",
		"internal/transport/health",
		"internal/transport/converter",
		"external",
		"pkg",
		"tools",
	}

	switch arch {
	case "hexagonal":
		dirs = append(dirs,
			"internal/service/ports/inbound",
			"internal/service/ports/outbound",
			"internal/service/usecase",
			"internal/transport/grpcserver",
			"internal/transport/httpfiber",
		)
	case "clean":
		dirs = append(dirs,
			"internal/service/interfaces",
			"internal/service/impl",
			"internal/transport/controllers/httpfiber",
			"internal/transport/controllers/grpcserver",
		)
	default:
		return nil, fmt.Errorf("unknown arch: %s", arch)
	}

	if docker {
		dirs = append(dirs, "deployments/docker")
	}
	if k8s {
		dirs = append(dirs,
			"deployments/k8s/base",
			"deployments/k8s/overlays/dev",
			"deployments/k8s/overlays/prod",
		)
	}

	return dirs, nil
}

func createDirectories(outDir string, dirs []string) error {
	for _, dir := range dirs {
		path := filepath.Join(outDir, dir)
		if err := os.MkdirAll(path, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func copyProtoFiles(outDir string, files []string) error {
	protoDir := filepath.Join(outDir, "api", "proto")
	for _, src := range files {
		base := filepath.Base(src)
		dst := filepath.Join(protoDir, base)
		if err := copyFile(src, dst); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func isAllowed(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

func modulePathFromGoPackage(goPackage string) string {
	if goPackage == "" {
		return ""
	}
	parts := strings.Split(goPackage, ";")
	path := strings.TrimSpace(parts[0])
	if strings.Contains(path, "/") {
		return path
	}
	return ""
}

func loadRouteConfig(path string) (map[string]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read route config: %w", err)
	}
	var raw any
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".json":
		if err := json.Unmarshal(content, &raw); err != nil {
			return nil, fmt.Errorf("parse route config: %w", err)
		}
	case ".toml":
		if err := toml.Unmarshal(content, &raw); err != nil {
			return nil, fmt.Errorf("parse route config: %w", err)
		}
	default:
		if err := yaml.Unmarshal(content, &raw); err != nil {
			return nil, fmt.Errorf("parse route config: %w", err)
		}
	}
	out := map[string]string{}
	parseRouteConfig(raw, "", out)
	return out, nil
}

func parseRouteConfig(value any, prefix string, out map[string]string) {
	switch data := value.(type) {
	case map[string]any:
		for key, val := range data {
			parseRouteEntry(key, val, prefix, out)
		}
	case map[any]any:
		for key, val := range data {
			text, ok := key.(string)
			if !ok {
				continue
			}
			parseRouteEntry(text, val, prefix, out)
		}
	}
}

func parseRouteEntry(key string, value any, prefix string, out map[string]string) {
	switch entry := value.(type) {
	case string:
		if prefix != "" {
			out[prefix+"."+key] = entry
			return
		}
		out[key] = entry
	case map[string]any, map[any]any:
		nextPrefix := key
		if prefix != "" {
			nextPrefix = prefix + "." + key
		}
		parseRouteConfig(entry, nextPrefix, out)
	}
}

func normalizeRoutePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return "/v1"
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix == "" {
		return "/v1"
	}
	return prefix
}

func normalizeRouteMap(input map[string]string) map[string]string {
	if len(input) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if key == "" || value == "" {
			continue
		}
		if !strings.HasPrefix(value, "/") {
			value = "/" + value
		}
		out[key] = value
	}
	return out
}

func normalizeServicePrefixMap(input map[string]string) map[string]string {
	if len(input) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		key = strings.ToLower(strings.TrimSpace(key))
		value = normalizeRoutePrefix(value)
		if key == "" || value == "" {
			continue
		}
		out[key] = value
	}
	return out
}

func mergeRouteMap(base map[string]string, overrides map[string]string) map[string]string {
	out := map[string]string{}
	for key, value := range base {
		out[key] = value
	}
	for key, value := range overrides {
		out[key] = value
	}
	return out
}

func mergeServicePrefix(base map[string]string, overrides map[string]string) map[string]string {
	out := map[string]string{}
	for key, value := range base {
		out[key] = value
	}
	for key, value := range overrides {
		out[key] = value
	}
	return out
}

func sampleProtoMeta() ProtoMeta {
	return ProtoMeta{
		Package: "example.sample",
		Services: []ServiceMeta{
			{
				Name: "SampleService",
				Methods: []RPCMethod{
					{
						Name:         "Ping",
						RequestType:  "PingRequest",
						ResponseType: "PingResponse",
					},
				},
			},
		},
		PrimaryService: "SampleService",
		PrimaryRPC: RPCMethod{
			Name:         "Ping",
			RequestType:  "PingRequest",
			ResponseType: "PingResponse",
		},
		GoPackage: "example.com/sample/ping;ping",
	}
}

func writeSampleProto(outDir string) error {
	protoDir := filepath.Join(outDir, "api", "proto")
	if err := os.MkdirAll(protoDir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(protoDir, "sample.proto")
	return os.WriteFile(path, []byte(sampleProtoContent), 0o644)
}

const sampleProtoContent = `syntax = "proto3";

package example.sample;

option go_package = "example.com/sample/ping;ping";

service SampleService {
  rpc Ping (PingRequest) returns (PingResponse);
}

message PingRequest {}
message PingResponse {
  string message = 1;
}
`
