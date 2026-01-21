package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/agambondan/fiber-grpc-gateway/internal/generator"
)

func main() {
	printBanner(os.Stdout)
	var (
		protoArg            string
		protoDir            string
		protoExclude        string
		protoExcludeDirs    string
		outDir              string
		arch                string
		httpMapping         string
		openapi             bool
		openapiTitle        string
		openapiVersion      string
		openapiServer       string
		observability       string
		auth                string
		authPublicPaths     string
		authRequiredPaths   string
		authPublicMethods   string
		authRequiredMethods string
		rateLimitRPS        float64
		rateLimitBurst      int
		rateLimitKeyOrder   string
		k8s                 bool
		k8sCombined         bool
		docker              bool
		gatewayMode         string
		modulePath          string
		routePrefix         string
		routeMap            multiString
		routeConfig         string
		servicePrefix       multiString
		force               bool
		binName             string
		sample              bool
		plan                bool
	)

	flag.StringVar(&protoArg, "proto", "", "Comma-separated .proto file paths")
	flag.StringVar(&protoDir, "proto-dir", "", "Scan directory for .proto files (recursive)")
	flag.StringVar(&protoExclude, "proto-exclude", "", "Comma-separated proto filenames or paths to exclude")
	flag.StringVar(&protoExcludeDirs, "proto-exclude-dirs", "", "Comma-separated directory names or paths to exclude")
	flag.StringVar(&outDir, "out", "./out", "Output directory")
	flag.StringVar(&arch, "arch", "hexagonal", "Architecture: hexagonal|clean")
	flag.StringVar(&httpMapping, "http-mapping", "annotations", "HTTP mapping: annotations|config|hybrid")
	flag.BoolVar(&openapi, "openapi", false, "Enable OpenAPI generation")
	flag.StringVar(&openapiTitle, "openapi-title", "", "OpenAPI title (optional)")
	flag.StringVar(&openapiVersion, "openapi-version", "", "OpenAPI version (optional)")
	flag.StringVar(&openapiServer, "openapi-server", "", "OpenAPI server URL (optional)")
	flag.StringVar(&observability, "observability", "otel", "Observability: otel|none")
	flag.StringVar(&auth, "auth", "none", "Auth: none|apikey|jwt")
	flag.StringVar(&authPublicPaths, "auth-public-paths", "/healthz,/readyz,/openapi.json,/openapi.yaml", "Comma-separated public HTTP paths")
	flag.StringVar(&authRequiredPaths, "auth-required-paths", "", "Comma-separated required HTTP paths (overrides public list)")
	flag.StringVar(&authPublicMethods, "auth-public-methods", "", "Comma-separated public gRPC full methods")
	flag.StringVar(&authRequiredMethods, "auth-required-methods", "", "Comma-separated required gRPC full methods (overrides public list)")
	flag.Float64Var(&rateLimitRPS, "rate-limit-rps", 0, "Rate limit requests per second")
	flag.IntVar(&rateLimitBurst, "rate-limit-burst", 0, "Rate limit burst size")
	flag.StringVar(&rateLimitKeyOrder, "rate-limit-key-order", "x-api-key,authorization,ip", "Rate limit key order (comma-separated)")
	flag.BoolVar(&k8s, "k8s", true, "Generate Kubernetes manifests")
	flag.BoolVar(&k8sCombined, "k8s-combined", false, "Generate combined gateway+server deployment")
	flag.BoolVar(&docker, "docker", true, "Generate Dockerfiles")
	flag.StringVar(&gatewayMode, "gateway-mode", "grpc", "Gateway mode: grpc|direct")
	flag.StringVar(&modulePath, "module", "", "Go module path for generated project (optional)")
	flag.StringVar(&routePrefix, "route-prefix", "/v1", "Gateway route prefix")
	flag.Var(&routeMap, "route-map", "Per-RPC route override: Service.Method=/path (repeatable)")
	flag.StringVar(&routeConfig, "route-config", "", "YAML route config file (Service.Method: /path)")
	flag.Var(&servicePrefix, "service-prefix", "Per-service route prefix: Service=/v2 (repeatable)")
	flag.BoolVar(&force, "force", false, "Overwrite existing output directory contents")
	flag.StringVar(&binName, "bin", "fgwgen", "Generator binary name (for metadata only)")
	flag.BoolVar(&sample, "sample", false, "Generate a sample proto when --proto is not provided")
	flag.BoolVar(&plan, "plan", false, "Print planned files and exit")
	flag.Parse()

	if len(os.Args) == 1 {
		cfg, planOnly, err := promptConfig(defaultConfig{
			outDir:              outDir,
			arch:                arch,
			httpMapping:         httpMapping,
			protoDir:            protoDir,
			protoExclude:        protoExclude,
			protoExcludeDirs:    protoExcludeDirs,
			openapi:             openapi,
			openapiTitle:        openapiTitle,
			openapiVersion:      openapiVersion,
			openapiServer:       openapiServer,
			observability:       observability,
			auth:                auth,
			authPublicPaths:     authPublicPaths,
			authRequiredPaths:   authRequiredPaths,
			authPublicMethods:   authPublicMethods,
			authRequiredMethods: authRequiredMethods,
			rateLimitRPS:        rateLimitRPS,
			rateLimitBurst:      rateLimitBurst,
			rateLimitKeyOrder:   rateLimitKeyOrder,
			k8s:                 k8s,
			k8sCombined:         k8sCombined,
			docker:              docker,
			gatewayMode:         gatewayMode,
			modulePath:          modulePath,
			routePrefix:         routePrefix,
			routeConfig:         routeConfig,
			force:               force,
			binName:             binName,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if planOnly {
			if err := printPlan(cfg); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
		if err := generator.Run(cfg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if strings.TrimSpace(protoArg) == "" && strings.TrimSpace(protoDir) == "" {
		sample = true
	}

	protoFiles := splitCommaList(protoArg)
	cfg := generator.Config{
		ProtoFiles:          protoFiles,
		ProtoDir:            protoDir,
		ProtoExcludeFiles:   splitCommaList(protoExclude),
		ProtoExcludeDirs:    splitCommaList(protoExcludeDirs),
		OutDir:              outDir,
		Arch:                arch,
		HTTPMapping:         httpMapping,
		OpenAPI:             openapi,
		OpenAPITitle:        openapiTitle,
		OpenAPIVersion:      openapiVersion,
		OpenAPIServer:       openapiServer,
		Observability:       observability,
		Auth:                auth,
		AuthPublicPaths:     authPublicPaths,
		AuthRequiredPaths:   authRequiredPaths,
		AuthPublicMethods:   authPublicMethods,
		AuthRequiredMethods: authRequiredMethods,
		K8s:                 k8s,
		K8sCombined:         k8sCombined,
		Docker:              docker,
		GatewayMode:         gatewayMode,
		ModulePath:          modulePath,
		RoutePrefix:         routePrefix,
		RouteMap:            routeMap.ToMap(),
		RouteConfig:         routeConfig,
		ServicePrefix:       servicePrefix.ToMap(),
		RateLimitRPS:        rateLimitRPS,
		RateLimitBurst:      rateLimitBurst,
		RateLimitKeyOrder:   rateLimitKeyOrder,
		Force:               force,
		BinaryName:          binName,
		Sample:              sample,
	}

	if plan {
		if err := printPlan(cfg); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if err := generator.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printBanner(w io.Writer) {
	fmt.Fprintln(w, "  _____ ____ _    _  ____ _   _")
	fmt.Fprintln(w, " |  ___/ ___| | _| |/ ___| \\ | |")
	fmt.Fprintln(w, " | |_ | |  _| |/ / | |  _|  \\| |")
	fmt.Fprintln(w, " |  _|| |_| |   <| | |_| | |\\  |")
	fmt.Fprintln(w, " |_|   \\____|_|\\_\\_|\\____|_| \\_|")
	fmt.Fprintln(w, " fiber-grpc-gateway generator (fgwgen)")
	fmt.Fprintln(w)
}

type defaultConfig struct {
	outDir              string
	arch                string
	httpMapping         string
	protoDir            string
	protoExclude        string
	protoExcludeDirs    string
	openapi             bool
	openapiTitle        string
	openapiVersion      string
	openapiServer       string
	observability       string
	auth                string
	authPublicPaths     string
	authRequiredPaths   string
	authPublicMethods   string
	authRequiredMethods string
	rateLimitRPS        float64
	rateLimitBurst      int
	rateLimitKeyOrder   string
	k8s                 bool
	k8sCombined         bool
	docker              bool
	gatewayMode         string
	modulePath          string
	routePrefix         string
	routeConfig         string
	force               bool
	binName             string
	plan                bool
}

func promptConfig(def defaultConfig) (generator.Config, bool, error) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Interactive mode (required/optional prompts):")

	useSample, err := promptBool(reader, "Use sample proto? [optional] (y/N) (auto-enabled if no proto provided): ", false)
	if err != nil {
		return generator.Config{}, false, err
	}

	var protoFiles []string
	if !useSample {
		value, err := promptString(reader, "Proto files (comma-separated) [optional] (leave empty to scaffold with sample): ", "")
		if err != nil {
			return generator.Config{}, false, err
		}
		protoFiles = splitCommaList(value)
		protoDir, err := promptString(reader, "Proto dir to scan [optional] (scans recursively): ", def.protoDir)
		if err != nil {
			return generator.Config{}, false, err
		}
		def.protoDir = protoDir
		if len(protoFiles) == 0 && strings.TrimSpace(def.protoDir) == "" {
			useSample = true
		}
	}

	outDir, err := promptString(reader, "Output directory [optional] ("+def.outDir+") (tip: will be created if missing): ", def.outDir)
	if err != nil {
		return generator.Config{}, false, err
	}
	arch, err := promptChoice(reader, "Architecture [optional] (hexagonal|clean) ("+def.arch+") (note: both generate same runtime): ", []string{"hexagonal", "clean"}, def.arch)
	if err != nil {
		return generator.Config{}, false, err
	}
	httpMapping, err := promptChoice(reader, "HTTP mapping [optional] (annotations|config|hybrid) ("+def.httpMapping+") (note: annotations recommended): ", []string{"annotations", "config", "hybrid"}, def.httpMapping)
	if err != nil {
		return generator.Config{}, false, err
	}
	protoDir := def.protoDir
	if !useSample && protoDir == "" {
		protoDir, err = promptString(reader, "Proto dir to scan [optional] ("+def.protoDir+") (scan recursively): ", def.protoDir)
		if err != nil {
			return generator.Config{}, false, err
		}
	}
	protoExclude, err := promptString(reader, "Proto exclude files [optional] ("+def.protoExclude+") (comma-separated): ", def.protoExclude)
	if err != nil {
		return generator.Config{}, false, err
	}
	protoExcludeDirs, err := promptString(reader, "Proto exclude dirs [optional] ("+def.protoExcludeDirs+") (comma-separated): ", def.protoExcludeDirs)
	if err != nil {
		return generator.Config{}, false, err
	}
	openapi, err := promptBool(reader, "Enable OpenAPI [optional] (y/N) (docs served at /openapi.*): ", def.openapi)
	if err != nil {
		return generator.Config{}, false, err
	}
	openapiTitle, err := promptString(reader, "OpenAPI title [optional] ("+def.openapiTitle+"): ", def.openapiTitle)
	if err != nil {
		return generator.Config{}, false, err
	}
	openapiVersion, err := promptString(reader, "OpenAPI version [optional] ("+def.openapiVersion+"): ", def.openapiVersion)
	if err != nil {
		return generator.Config{}, false, err
	}
	openapiServer, err := promptString(reader, "OpenAPI server URL [optional] ("+def.openapiServer+"): ", def.openapiServer)
	if err != nil {
		return generator.Config{}, false, err
	}
	observability, err := promptChoice(reader, "Observability [optional] (otel|none) ("+def.observability+") (otel recommended): ", []string{"otel", "none"}, def.observability)
	if err != nil {
		return generator.Config{}, false, err
	}
	auth, err := promptChoice(reader, "Auth [optional] (none|apikey|jwt) ("+def.auth+") (note: set keys/secrets in env): ", []string{"none", "apikey", "jwt"}, def.auth)
	if err != nil {
		return generator.Config{}, false, err
	}
	authPublicPaths, err := promptString(reader, "Auth public paths [optional] ("+def.authPublicPaths+") (comma-separated): ", def.authPublicPaths)
	if err != nil {
		return generator.Config{}, false, err
	}
	authRequiredPaths, err := promptString(reader, "Auth required paths [optional] ("+def.authRequiredPaths+") (overrides public): ", def.authRequiredPaths)
	if err != nil {
		return generator.Config{}, false, err
	}
	authPublicMethods, err := promptString(reader, "Auth public gRPC methods [optional] ("+def.authPublicMethods+") (comma-separated): ", def.authPublicMethods)
	if err != nil {
		return generator.Config{}, false, err
	}
	authRequiredMethods, err := promptString(reader, "Auth required gRPC methods [optional] ("+def.authRequiredMethods+") (overrides public): ", def.authRequiredMethods)
	if err != nil {
		return generator.Config{}, false, err
	}
	rateLimitRPS, err := promptFloat(reader, "Rate limit RPS [optional] ("+formatFloat(def.rateLimitRPS)+") (0 disables): ", def.rateLimitRPS)
	if err != nil {
		return generator.Config{}, false, err
	}
	rateLimitBurst, err := promptInt(reader, "Rate limit burst [optional] ("+fmt.Sprintf("%d", def.rateLimitBurst)+") (0 disables): ", def.rateLimitBurst)
	if err != nil {
		return generator.Config{}, false, err
	}
	rateLimitKeyOrder, err := promptString(reader, "Rate limit key order [optional] ("+def.rateLimitKeyOrder+") (comma-separated): ", def.rateLimitKeyOrder)
	if err != nil {
		return generator.Config{}, false, err
	}
	k8s, err := promptBool(reader, "Generate Kubernetes [optional] (Y/n) (includes base + overlays): ", def.k8s)
	if err != nil {
		return generator.Config{}, false, err
	}
	k8sCombined, err := promptBool(reader, "Generate combined K8s deploy [optional] (y/N): ", def.k8sCombined)
	if err != nil {
		return generator.Config{}, false, err
	}
	docker, err := promptBool(reader, "Generate Dockerfiles [optional] (Y/n) (gateway+server): ", def.docker)
	if err != nil {
		return generator.Config{}, false, err
	}
	gatewayMode, err := promptChoice(reader, "Gateway mode [optional] (grpc|direct) ("+def.gatewayMode+") (grpc recommended): ", []string{"grpc", "direct"}, def.gatewayMode)
	if err != nil {
		return generator.Config{}, false, err
	}
	modulePath, err := promptString(reader, "Module path [optional] ("+def.modulePath+") (auto from go_package if empty): ", def.modulePath)
	if err != nil {
		return generator.Config{}, false, err
	}
	routePrefix, err := promptString(reader, "Route prefix [optional] ("+def.routePrefix+") (e.g. /v1): ", def.routePrefix)
	if err != nil {
		return generator.Config{}, false, err
	}
	routeConfig, err := promptString(reader, "Route config file [optional] ("+def.routeConfig+") (YAML/JSON/TOML): ", def.routeConfig)
	if err != nil {
		return generator.Config{}, false, err
	}
	routeMap, err := promptKeyValueList(reader, "Add route-map entry? [optional] (y/N) (Service.Method=/path): ")
	if err != nil {
		return generator.Config{}, false, err
	}
	servicePrefix, err := promptKeyValueList(reader, "Add service-prefix entry? [optional] (y/N) (Service=/v2): ")
	if err != nil {
		return generator.Config{}, false, err
	}
	force, err := promptBool(reader, "Force overwrite output [optional] (y/N) (will replace files): ", def.force)
	if err != nil {
		return generator.Config{}, false, err
	}
	binName, err := promptString(reader, "Binary name [optional] ("+def.binName+") (for README only): ", def.binName)
	if err != nil {
		return generator.Config{}, false, err
	}
	planOnly, err := promptBool(reader, "Plan only (no files written) [optional] (y/N) (preview files): ", def.plan)
	if err != nil {
		return generator.Config{}, false, err
	}

	cfg := generator.Config{
		ProtoFiles:          protoFiles,
		ProtoDir:            protoDir,
		ProtoExcludeFiles:   splitCommaList(protoExclude),
		ProtoExcludeDirs:    splitCommaList(protoExcludeDirs),
		OutDir:              outDir,
		Arch:                arch,
		HTTPMapping:         httpMapping,
		OpenAPI:             openapi,
		OpenAPITitle:        openapiTitle,
		OpenAPIVersion:      openapiVersion,
		OpenAPIServer:       openapiServer,
		Observability:       observability,
		Auth:                auth,
		AuthPublicPaths:     authPublicPaths,
		AuthRequiredPaths:   authRequiredPaths,
		AuthPublicMethods:   authPublicMethods,
		AuthRequiredMethods: authRequiredMethods,
		K8s:                 k8s,
		K8sCombined:         k8sCombined,
		Docker:              docker,
		GatewayMode:         gatewayMode,
		ModulePath:          modulePath,
		RoutePrefix:         routePrefix,
		RouteMap:            routeMap,
		RouteConfig:         routeConfig,
		ServicePrefix:       servicePrefix,
		RateLimitRPS:        rateLimitRPS,
		RateLimitBurst:      rateLimitBurst,
		RateLimitKeyOrder:   rateLimitKeyOrder,
		Force:               force,
		BinaryName:          binName,
		Sample:              useSample,
	}

	if err := confirmSummary(reader, cfg); err != nil {
		return generator.Config{}, false, err
	}
	return cfg, planOnly, nil
}

func promptString(reader *bufio.Reader, label string, fallback string) (string, error) {
	fmt.Print(label)
	value, err := reader.ReadString('\n')
	if err != nil {
		if errors.Is(err, io.EOF) {
			return fallback, nil
		}
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	return value, nil
}

func promptBool(reader *bufio.Reader, label string, fallback bool) (bool, error) {
	value, err := promptString(reader, label, "")
	if err != nil {
		return false, err
	}
	if value == "" {
		return fallback, nil
	}
	switch strings.ToLower(value) {
	case "y", "yes", "true", "1":
		return true, nil
	case "n", "no", "false", "0":
		return false, nil
	default:
		return fallback, nil
	}
}

func promptInt(reader *bufio.Reader, label string, fallback int) (int, error) {
	value, err := promptString(reader, label, "")
	if err != nil {
		return 0, err
	}
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback, nil
	}
	return parsed, nil
}

func promptFloat(reader *bufio.Reader, label string, fallback float64) (float64, error) {
	value, err := promptString(reader, label, "")
	if err != nil {
		return 0, err
	}
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback, nil
	}
	return parsed, nil
}

func formatFloat(value float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".")
}

func confirmSummary(reader *bufio.Reader, cfg generator.Config) error {
	fmt.Println()
	fmt.Println("Summary:")
	fmt.Printf("- proto: %s\n", strings.Join(cfg.ProtoFiles, ","))
	fmt.Printf("- proto-dir: %s\n", cfg.ProtoDir)
	if len(cfg.ProtoExcludeFiles) > 0 {
		fmt.Printf("- proto-exclude: %s\n", strings.Join(cfg.ProtoExcludeFiles, ","))
	}
	if len(cfg.ProtoExcludeDirs) > 0 {
		fmt.Printf("- proto-exclude-dirs: %s\n", strings.Join(cfg.ProtoExcludeDirs, ","))
	}
	fmt.Printf("- sample: %v\n", cfg.Sample)
	fmt.Printf("- out: %s\n", cfg.OutDir)
	fmt.Printf("- arch: %s\n", cfg.Arch)
	fmt.Printf("- http-mapping: %s\n", cfg.HTTPMapping)
	fmt.Printf("- openapi: %v\n", cfg.OpenAPI)
	fmt.Printf("- observability: %s\n", cfg.Observability)
	fmt.Printf("- auth: %s\n", cfg.Auth)
	if cfg.AuthPublicPaths != "" {
		fmt.Printf("- auth-public-paths: %s\n", cfg.AuthPublicPaths)
	}
	if cfg.AuthRequiredPaths != "" {
		fmt.Printf("- auth-required-paths: %s\n", cfg.AuthRequiredPaths)
	}
	if cfg.AuthPublicMethods != "" {
		fmt.Printf("- auth-public-methods: %s\n", cfg.AuthPublicMethods)
	}
	if cfg.AuthRequiredMethods != "" {
		fmt.Printf("- auth-required-methods: %s\n", cfg.AuthRequiredMethods)
	}
	if cfg.RateLimitKeyOrder != "" {
		fmt.Printf("- rate-limit-key-order: %s\n", cfg.RateLimitKeyOrder)
	}
	fmt.Printf("- k8s: %v\n", cfg.K8s)
	fmt.Printf("- k8s-combined: %v\n", cfg.K8sCombined)
	fmt.Printf("- docker: %v\n", cfg.Docker)
	fmt.Printf("- gateway-mode: %s\n", cfg.GatewayMode)
	fmt.Printf("- module: %s\n", cfg.ModulePath)
	fmt.Printf("- route-prefix: %s\n", cfg.RoutePrefix)
	fmt.Printf("- route-config: %s\n", cfg.RouteConfig)
	fmt.Printf("- force: %v\n", cfg.Force)
	fmt.Println()

	ok, err := promptBool(reader, "Proceed? (y/N): ", false)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("aborted by user")
	}
	return nil
}

func printPlan(cfg generator.Config) error {
	files, err := generator.Plan(cfg)
	if err != nil {
		return err
	}
	for _, file := range files {
		fmt.Println(file)
	}
	return nil
}

func promptChoice(reader *bufio.Reader, label string, options []string, fallback string) (string, error) {
	value, err := promptString(reader, label, "")
	if err != nil {
		return "", err
	}
	if value == "" {
		return fallback, nil
	}
	value = strings.ToLower(value)
	for _, option := range options {
		if value == option {
			return value, nil
		}
	}
	return fallback, nil
}

func promptKeyValueList(reader *bufio.Reader, label string) (map[string]string, error) {
	result := map[string]string{}
	for {
		add, err := promptBool(reader, label, false)
		if err != nil {
			return nil, err
		}
		if !add {
			break
		}
		entry, err := promptString(reader, "Entry (key=value) [required]: ", "")
		if err != nil {
			return nil, err
		}
		key, value, ok := parseKeyValue(entry)
		if !ok {
			fmt.Println("Invalid entry, expected key=value.")
			continue
		}
		result[key] = value
	}
	return result, nil
}

func parseKeyValue(input string) (string, string, bool) {
	parts := strings.SplitN(input, "=", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])
	if key == "" || value == "" {
		return "", "", false
	}
	return key, value, true
}

func splitCommaList(input string) []string {
	parts := strings.Split(input, ",")
	var out []string
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

type multiString []string

func (m *multiString) String() string {
	return strings.Join(*m, ",")
}

func (m *multiString) Set(value string) error {
	*m = append(*m, value)
	return nil
}

func (m *multiString) ToMap() map[string]string {
	result := map[string]string{}
	for _, item := range *m {
		parts := strings.SplitN(item, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" || value == "" {
			continue
		}
		result[key] = value
	}
	return result
}
