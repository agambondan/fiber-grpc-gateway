package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

func writeScaffold(cfg Config, meta ProtoMeta) error {
	projectName := projectName(meta)
	k8sName := sanitizeK8sName(projectName)

	if err := writeGoMod(cfg, projectName); err != nil {
		return err
	}
	if err := writeGitignore(cfg); err != nil {
		return err
	}
	if err := writeMakefile(cfg); err != nil {
		return err
	}
	if err := writeConfig(cfg); err != nil {
		return err
	}
	if err := writeLogger(cfg); err != nil {
		return err
	}
	if err := writeErrors(cfg); err != nil {
		return err
	}
	if err := writeConfigExample(cfg); err != nil {
		return err
	}
	if err := writeObservability(cfg); err != nil {
		return err
	}
	if err := writeRuntimeWire(cfg, meta); err != nil {
		return err
	}
	if err := writeDomainLayers(cfg, meta); err != nil {
		return err
	}
	if err := writeExampleEnv(cfg); err != nil {
		return err
	}
	if err := writeLogo(cfg); err != nil {
		return err
	}
	if err := writeMiddleware(cfg); err != nil {
		return err
	}
	if err := writeGatewayMain(cfg); err != nil {
		return err
	}
	if err := writeServerMain(cfg, meta); err != nil {
		return err
	}
	if err := writeCombinedMain(cfg, meta); err != nil {
		return err
	}
	if err := writeAPIMain(cfg); err != nil {
		return err
	}
	if err := writeGRPCMain(cfg); err != nil {
		return err
	}
	if err := writeWorkerMain(cfg); err != nil {
		return err
	}
	if err := writeAppContainer(cfg, meta); err != nil {
		return err
	}
	if err := writeAppRoutes(cfg, meta); err != nil {
		return err
	}
	if err := writeGatewayHandler(cfg, meta); err != nil {
		return err
	}
	if err := writeValidation(cfg, meta); err != nil {
		return err
	}
	if cfg.OpenAPI {
		if err := writeRedocDocs(cfg); err != nil {
			return err
		}
	}
	if err := writeGRPCClient(cfg, meta); err != nil {
		return err
	}
	if err := writeGRPCServerHandler(cfg, meta); err != nil {
		return err
	}
	if err := writePortByService(cfg, meta); err != nil {
		return err
	}
	if err := writeWorkerByService(cfg, meta); err != nil {
		return err
	}
	if err := writeTools(cfg); err != nil {
		return err
	}
	if err := writeRouteConfigTemplate(cfg); err != nil {
		return err
	}
	if cfg.OpenAPI {
		if err := writeOpenAPI(cfg, meta); err != nil {
			return err
		}
	}
	if err := writeCI(cfg); err != nil {
		return err
	}
	if err := writeJenkinsfile(cfg); err != nil {
		return err
	}
	if cfg.Docker {
		if err := writeDockerfiles(cfg); err != nil {
			return err
		}
	}
	if cfg.K8s {
		if err := writeK8s(cfg, k8sName); err != nil {
			return err
		}
	}
	return nil
}

func defaultModulePath(meta ProtoMeta) string {
	name := projectName(meta)
	return "example.com/" + name
}

func projectName(meta ProtoMeta) string {
	if meta.Package == "" {
		return "service"
	}
	parts := strings.Split(meta.Package, ".")
	name := parts[len(parts)-1]
	return sanitizeName(name)
}

func sanitizeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ReplaceAll(name, "_", "-")
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ToLower(name)
	if name == "" {
		return "service"
	}
	return name
}

func sanitizeK8sName(name string) string {
	name = sanitizeName(name)
	name = strings.Trim(name, "-")
	if name == "" {
		return "service"
	}
	return name
}

func writeGoMod(cfg Config, project string) error {
	data := struct {
		ModulePath string
	}{
		ModulePath: cfg.ModulePath,
	}
	path := filepath.Join(cfg.OutDir, "go.mod")
	return writeTemplate(path, goModTemplate, data)
}

func writeGitignore(cfg Config) error {
	path := filepath.Join(cfg.OutDir, ".gitignore")
	return os.WriteFile(path, []byte(gitignoreContent), 0o644)
}

func writeMakefile(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "Makefile")
	return writeTemplate(path, projectMakefileTemplate, nil)
}

func writeConfig(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "internal", "common", "config", "config.go")
	return writeTemplate(path, configTemplate, nil)
}

func writeLogger(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "internal", "common", "logger", "logger.go")
	return writeTemplate(path, loggerTemplate, nil)
}

func writeErrors(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "internal", "common", "errors", "errors.go")
	return writeTemplate(path, errorsTemplate, nil)
}

func writeConfigExample(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "config.example.yaml")
	return writeTemplate(path, configExampleTemplate, nil)
}

func writeRuntimeWire(cfg Config, meta ProtoMeta) error {
	path := filepath.Join(cfg.OutDir, "internal", "common", "runtime", "wire.go")
	data := struct {
		ModulePath   string
		UsecasePkg   string
		UsecaseAlias string
		ServerPkg    string
		Services     []serviceTemplate
	}{
		ModulePath:   cfg.ModulePath,
		UsecasePkg:   usecasePackage(cfg.Arch),
		UsecaseAlias: usecaseAlias(cfg.Arch),
		ServerPkg:    grpcServerPackage(cfg.Arch),
		Services:     buildServiceTemplates(meta.Services),
	}
	return writeTemplate(path, runtimeWireTemplate, data)
}

func writeExampleEnv(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "example.env")
	data := struct {
		AuthMode            string
		AuthAPIKey          string
		AuthJWTSecret       string
		AuthPublicPaths     string
		AuthRequiredPaths   string
		AuthPublicMethods   string
		AuthRequiredMethods string
		RateLimitRPS        float64
		RateLimitBurst      int
		RateLimitKeyOrder   string
	}{
		AuthMode:            cfg.Auth,
		AuthAPIKey:          "",
		AuthJWTSecret:       "",
		AuthPublicPaths:     cfg.AuthPublicPaths,
		AuthRequiredPaths:   cfg.AuthRequiredPaths,
		AuthPublicMethods:   cfg.AuthPublicMethods,
		AuthRequiredMethods: cfg.AuthRequiredMethods,
		RateLimitRPS:        cfg.RateLimitRPS,
		RateLimitBurst:      cfg.RateLimitBurst,
		RateLimitKeyOrder:   cfg.RateLimitKeyOrder,
	}
	return writeTemplate(path, exampleEnvTemplate, data)
}

func writeLogo(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "assets", "logo.txt")
	return os.WriteFile(path, []byte(logoText), 0o644)
}

func writeObservability(cfg Config) error {
	base := filepath.Join(cfg.OutDir, "internal", "common", "observability")
	files := map[string]string{
		filepath.Join(base, "otel.go"):    observabilityTemplate,
		filepath.Join(base, "grpc.go"):    observabilityGRPCTemplate,
		filepath.Join(base, "metrics.go"): observabilityMetricsTemplate,
	}
	for path, tmpl := range files {
		if err := writeTemplate(path, tmpl, nil); err != nil {
			return err
		}
	}
	return nil
}

func writeMiddleware(cfg Config) error {
	base := filepath.Join(cfg.OutDir, "internal", "transport", "middleware")
	files := map[string]string{
		filepath.Join(base, "http.go"):   httpMiddlewareTemplate,
		filepath.Join(base, "grpc.go"):   grpcMiddlewareTemplate,
		filepath.Join(base, "common.go"): middlewareCommonTemplate,
	}
	data := struct {
		ModulePath string
	}{
		ModulePath: cfg.ModulePath,
	}
	for path, tmpl := range files {
		if err := writeTemplate(path, tmpl, data); err != nil {
			return err
		}
	}
	return nil
}

func writeDomainLayers(cfg Config, meta ProtoMeta) error {
	modelPath := filepath.Join(cfg.OutDir, "internal", "model", "model.go")
	if err := writeTemplate(modelPath, modelTemplate, nil); err != nil {
		return err
	}

	persistencePath := filepath.Join(cfg.OutDir, "internal", "repository", "persistence", "persistence.go")
	if err := writeTemplate(persistencePath, repositoryPersistenceTemplate, nil); err != nil {
		return err
	}
	adapterPersistencePath := filepath.Join(cfg.OutDir, "internal", "adapter", "outbound", "persistence", "persistence.go")
	if err := writeTemplate(adapterPersistencePath, repositoryPersistenceTemplate, nil); err != nil {
		return err
	}
	if err := writePersistenceMocks(cfg); err != nil {
		return err
	}

	services := buildServiceTemplates(meta.Services)
	data := struct {
		ModulePath string
		HasRPC     bool
		HasMethods bool
		Services   []serviceTemplate
	}{
		ModulePath: cfg.ModulePath,
		HasRPC:     len(meta.Services) > 0,
		HasMethods: meta.PrimaryRPC.Name != "",
		Services:   services,
	}

	if cfg.Arch == "clean" {
		if err := writeTemplate(filepath.Join(cfg.OutDir, "internal", "service", "interfaces", "usecase.go"), cleanServiceInterfacesTemplate, data); err != nil {
			return err
		}
		for _, svc := range services {
			baseData := serviceBaseTemplate{
				ModulePath:    cfg.ModulePath,
				ServiceName:   svc.Name,
				StructName:    svc.StructName,
				InterfaceName: svc.InterfaceName,
			}
			basePath := filepath.Join(cfg.OutDir, "internal", "service", "impl", fileSlug(svc.Name)+"_usecase.go")
			if err := writeTemplate(basePath, cleanServiceImplBaseTemplate, baseData); err != nil {
				return err
			}
			for _, method := range svc.Methods {
				methodData := serviceMethodTemplate{
					ModulePath:   cfg.ModulePath,
					ServiceName:  svc.Name,
					StructName:   svc.StructName,
					MethodName:   method.Name,
					RequestType:  method.RequestType,
					ResponseType: method.ResponseType,
				}
				methodPath := filepath.Join(cfg.OutDir, "internal", "service", "impl", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go")
				if err := writeTemplate(methodPath, cleanServiceImplMethodTemplate, methodData); err != nil {
					return err
				}
				testData := serviceMethodTestTemplate{
					ModulePath:   cfg.ModulePath,
					ServiceName:  svc.Name,
					StructName:   svc.StructName,
					MethodName:   method.Name,
					RequestType:  method.RequestType,
					ResponseType: method.ResponseType,
				}
				testPath := filepath.Join(cfg.OutDir, "internal", "service", "impl", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+"_test.go")
				if err := writeTemplate(testPath, cleanServiceImplTestTemplate, testData); err != nil {
					return err
				}
			}
		}
		return nil
	}

	for _, svc := range services {
		domainPath := filepath.Join(cfg.OutDir, "internal", "domain", fileSlug(svc.Name), "domain.go")
		domainData := struct {
			ServiceName string
		}{
			ServiceName: svc.Name,
		}
		if err := writeTemplate(domainPath, domainServiceTemplate, domainData); err != nil {
			return err
		}
	}

	if err := writeTemplate(filepath.Join(cfg.OutDir, "internal", "service", "ports", "inbound", "usecase.go"), hexServiceInboundTemplate, data); err != nil {
		return err
	}
	if err := writeTemplate(filepath.Join(cfg.OutDir, "internal", "service", "ports", "outbound", "ports.go"), hexServiceOutboundTemplate, nil); err != nil {
		return err
	}
	for _, svc := range services {
		baseData := serviceBaseTemplate{
			ModulePath:    cfg.ModulePath,
			ServiceName:   svc.Name,
			StructName:    svc.StructName,
			InterfaceName: svc.InterfaceName,
		}
		basePath := filepath.Join(cfg.OutDir, "internal", "service", "usecase", fileSlug(svc.Name)+"_usecase.go")
		if err := writeTemplate(basePath, hexServiceUsecaseBaseTemplate, baseData); err != nil {
			return err
		}
		for _, method := range svc.Methods {
			methodData := serviceMethodTemplate{
				ModulePath:   cfg.ModulePath,
				ServiceName:  svc.Name,
				StructName:   svc.StructName,
				MethodName:   method.Name,
				RequestType:  method.RequestType,
				ResponseType: method.ResponseType,
			}
			methodPath := filepath.Join(cfg.OutDir, "internal", "service", "usecase", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go")
			if err := writeTemplate(methodPath, hexServiceUsecaseMethodTemplate, methodData); err != nil {
				return err
			}
			testData := serviceMethodTestTemplate{
				ModulePath:   cfg.ModulePath,
				ServiceName:  svc.Name,
				StructName:   svc.StructName,
				MethodName:   method.Name,
				RequestType:  method.RequestType,
				ResponseType: method.ResponseType,
			}
			testPath := filepath.Join(cfg.OutDir, "internal", "service", "usecase", fileSlug(svc.Name)+"_"+fileSlug(method.Name)+"_test.go")
			if err := writeTemplate(testPath, hexServiceUsecaseTestTemplate, testData); err != nil {
				return err
			}
		}
	}
	return nil
}

func writePersistenceMocks(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "mocks", "store.go")
	return writeTemplate(path, persistenceMockTemplate, nil)
}

func writeGatewayMain(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "cmd", "gateway", "main.go")
	data := struct {
		ModulePath string
		HandlerPkg string
	}{
		ModulePath: cfg.ModulePath,
		HandlerPkg: gatewayHandlerPackage(cfg.Arch),
	}
	return writeTemplate(path, gatewayMainTemplate, data)
}

func writeServerMain(cfg Config, meta ProtoMeta) error {
	path := filepath.Join(cfg.OutDir, "cmd", "server", "main.go")
	constructors := buildServiceConstructors(meta.Services)
	usecasePkg := usecasePackage(cfg.Arch)
	usecaseAlias := usecaseAlias(cfg.Arch)
	data := struct {
		ModulePath   string
		ServerPkg    string
		UsecasePkg   string
		UsecaseAlias string
		Services     []serviceConstructor
		HasRPC       bool
	}{
		ModulePath:   cfg.ModulePath,
		ServerPkg:    grpcServerPackage(cfg.Arch),
		UsecasePkg:   usecasePkg,
		UsecaseAlias: usecaseAlias,
		Services:     constructors,
		HasRPC:       len(meta.Services) > 0,
	}
	return writeTemplate(path, serverMainTemplate, data)
}

func writeCombinedMain(cfg Config, meta ProtoMeta) error {
	path := filepath.Join(cfg.OutDir, "cmd", "combined", "main.go")
	constructors := buildServiceConstructors(meta.Services)
	usecasePkg := usecasePackage(cfg.Arch)
	usecaseAlias := usecaseAlias(cfg.Arch)
	data := struct {
		ModulePath   string
		HandlerPkg   string
		ServerPkg    string
		UsecasePkg   string
		UsecaseAlias string
		Services     []serviceConstructor
		HasRPC       bool
	}{
		ModulePath:   cfg.ModulePath,
		HandlerPkg:   gatewayHandlerPackage(cfg.Arch),
		ServerPkg:    grpcServerPackage(cfg.Arch),
		UsecasePkg:   usecasePkg,
		UsecaseAlias: usecaseAlias,
		Services:     constructors,
		HasRPC:       len(meta.Services) > 0,
	}
	return writeTemplate(path, combinedMainTemplate, data)
}

func writeAPIMain(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "cmd", "api", "main.go")
	data := struct {
		ModulePath string
	}{
		ModulePath: cfg.ModulePath,
	}
	return writeTemplate(path, apiMainTemplate, data)
}

func writeGRPCMain(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "cmd", "grpc", "main.go")
	data := struct {
		ModulePath string
	}{
		ModulePath: cfg.ModulePath,
	}
	return writeTemplate(path, grpcMainTemplate, data)
}

func writeWorkerMain(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "cmd", "worker", "main.go")
	data := struct {
		ModulePath string
	}{
		ModulePath: cfg.ModulePath,
	}
	return writeTemplate(path, workerMainTemplate, data)
}

func writeAppContainer(cfg Config, meta ProtoMeta) error {
	path := filepath.Join(cfg.OutDir, "internal", "app", "container.go")
	data := struct {
		ModulePath   string
		ServerPkg    string
		UsecasePkg   string
		UsecaseAlias string
		HandlerPkg   string
		Services     []serviceConstructor
		HasRPC       bool
	}{
		ModulePath:   cfg.ModulePath,
		ServerPkg:    grpcServerPackage(cfg.Arch),
		UsecasePkg:   usecasePackage(cfg.Arch),
		UsecaseAlias: usecaseAlias(cfg.Arch),
		HandlerPkg:   gatewayHandlerPackage(cfg.Arch),
		Services:     buildServiceConstructors(meta.Services),
		HasRPC:       len(meta.Services) > 0,
	}
	return writeTemplate(path, appContainerTemplate, data)
}

func writeAppRoutes(cfg Config, meta ProtoMeta) error {
	rootPath := filepath.Join(cfg.OutDir, "internal", "app", "routes.go")
	data := struct {
		ModulePath string
		HandlerPkg string
		Services   []serviceTemplate
	}{
		ModulePath: cfg.ModulePath,
		HandlerPkg: gatewayHandlerPackage(cfg.Arch),
		Services:   buildServiceTemplates(meta.Services),
	}
	if err := writeTemplate(rootPath, appRoutesTemplate, data); err != nil {
		return err
	}
	for _, svc := range data.Services {
		p := filepath.Join(cfg.OutDir, "internal", "app", "routes_"+fileSlug(svc.Name)+".go")
		fileData := struct {
			ServiceName string
		}{
			ServiceName: svc.Name,
		}
		if err := writeTemplate(p, appRoutesServiceTemplate, fileData); err != nil {
			return err
		}
	}
	return nil
}

func writeGatewayHandler(cfg Config, meta ProtoMeta) error {
	path := filepath.Join(cfg.OutDir, gatewayHandlerPath(cfg.Arch))
	methods, err := buildMethodTemplates(meta.Services, cfg.RoutePrefix, cfg.RouteMap, cfg.ServicePrefix)
	if err != nil {
		return err
	}
	data := struct {
		ModulePath   string
		HasRPC       bool
		MethodName   string
		RequestType  string
		ResponseType string
		RoutePath    string
		RoutePrefix  string
		Methods      []methodTemplate
		OpenAPI      bool
	}{
		ModulePath:   cfg.ModulePath,
		HasRPC:       meta.PrimaryRPC.Name != "",
		MethodName:   meta.PrimaryRPC.Name,
		RequestType:  trimProtoType(meta.PrimaryRPC.RequestType),
		ResponseType: trimProtoType(meta.PrimaryRPC.ResponseType),
		RoutePath:    strings.ToLower(meta.PrimaryRPC.Name),
		RoutePrefix:  cfg.RoutePrefix,
		Methods:      methods,
		OpenAPI:      cfg.OpenAPI,
	}
	if err := writeTemplate(path, gatewayHandlerTemplate, data); err != nil {
		return err
	}
	adapterPath := filepath.Join(cfg.OutDir, "internal", "adapter", "inbound", "httpfiber", "handler.go")
	return writeTemplate(adapterPath, gatewayHandlerTemplate, data)
}

func writeValidation(cfg Config, meta ProtoMeta) error {
	path := filepath.Join(cfg.OutDir, "pkg", "validation.go")
	data := struct {
		PackageName  string
		RequestTypes []string
	}{
		PackageName:  goPackageName(meta.GoPackage, "pkg"),
		RequestTypes: uniqueRequestTypes(meta.Services),
	}
	return writeTemplate(path, validationTemplate, data)
}

func writeRedocDocs(cfg Config) error {
	base := filepath.Join(cfg.OutDir, "docs")
	files := map[string]string{
		filepath.Join(base, "redocly.yaml"): redoclyTemplate,
		filepath.Join(base, "redoc.html"):   redocHTMLTemplate,
	}
	for path, tmpl := range files {
		if err := writeTemplate(path, tmpl, nil); err != nil {
			return err
		}
	}
	return nil
}

func writeGRPCClient(cfg Config, meta ProtoMeta) error {
	path := filepath.Join(cfg.OutDir, "internal", "repository", "grpcclient", "client.go")
	methods, err := buildMethodTemplates(meta.Services, cfg.RoutePrefix, cfg.RouteMap, cfg.ServicePrefix)
	if err != nil {
		return err
	}
	data := struct {
		ModulePath   string
		HasRPC       bool
		ServiceName  string
		MethodName   string
		RequestType  string
		ResponseType string
		Methods      []methodTemplate
	}{
		ModulePath:   cfg.ModulePath,
		HasRPC:       meta.PrimaryRPC.Name != "",
		ServiceName:  meta.PrimaryService,
		MethodName:   meta.PrimaryRPC.Name,
		RequestType:  trimProtoType(meta.PrimaryRPC.RequestType),
		ResponseType: trimProtoType(meta.PrimaryRPC.ResponseType),
		Methods:      methods,
	}
	if err := writeTemplate(path, grpcClientTemplate, data); err != nil {
		return err
	}
	adapterPath := filepath.Join(cfg.OutDir, "internal", "adapter", "outbound", "grpcclient", "client.go")
	return writeTemplate(adapterPath, grpcClientTemplate, data)
}

func writeGRPCServerHandler(cfg Config, meta ProtoMeta) error {
	baseDir := filepath.Join(cfg.OutDir, grpcServerHandlerDir(cfg.Arch))
	adapterBaseDir := filepath.Join(cfg.OutDir, "internal", "adapter", "inbound", "grpcserver")
	services := buildServiceTemplates(meta.Services)
	registerData := struct {
		ModulePath      string
		HasRPC          bool
		Services        []serviceTemplate
		UsecasePkg      string
		UsecasePkgAlias string
	}{
		ModulePath:      cfg.ModulePath,
		HasRPC:          len(meta.Services) > 0,
		Services:        services,
		UsecasePkg:      usecaseInterfacePackage(cfg.Arch),
		UsecasePkgAlias: usecaseInterfaceAlias(cfg.Arch),
	}
	if err := writeTemplate(filepath.Join(baseDir, "register.go"), grpcServerRegisterTemplate, registerData); err != nil {
		return err
	}
	if err := writeTemplate(filepath.Join(adapterBaseDir, "register.go"), grpcServerRegisterTemplate, registerData); err != nil {
		return err
	}
	for _, svc := range services {
		handlerData := struct {
			ModulePath      string
			ServiceName     string
			HandlerName     string
			InterfaceName   string
			UsecasePkg      string
			UsecasePkgAlias string
		}{
			ModulePath:      cfg.ModulePath,
			ServiceName:     svc.Name,
			HandlerName:     svc.HandlerName,
			InterfaceName:   svc.InterfaceName,
			UsecasePkg:      usecaseInterfacePackage(cfg.Arch),
			UsecasePkgAlias: usecaseInterfaceAlias(cfg.Arch),
		}
		handlerPath := filepath.Join(baseDir, fileSlug(svc.Name)+"_handler.go")
		if err := writeTemplate(handlerPath, grpcServerHandlerBaseTemplate, handlerData); err != nil {
			return err
		}
		adapterHandlerPath := filepath.Join(adapterBaseDir, fileSlug(svc.Name)+"_handler.go")
		if err := writeTemplate(adapterHandlerPath, grpcServerHandlerBaseTemplate, handlerData); err != nil {
			return err
		}
		for _, method := range svc.Methods {
			methodData := grpcMethodTemplate{
				ModulePath:   cfg.ModulePath,
				ServiceName:  svc.Name,
				HandlerName:  svc.HandlerName,
				MethodName:   method.Name,
				RequestType:  method.RequestType,
				ResponseType: method.ResponseType,
			}
			methodPath := filepath.Join(baseDir, fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go")
			if err := writeTemplate(methodPath, grpcServerHandlerMethodTemplate, methodData); err != nil {
				return err
			}
			adapterMethodPath := filepath.Join(adapterBaseDir, fileSlug(svc.Name)+"_"+fileSlug(method.Name)+".go")
			if err := writeTemplate(adapterMethodPath, grpcServerHandlerMethodTemplate, methodData); err != nil {
				return err
			}
		}
	}
	return nil
}

func writePortByService(cfg Config, meta ProtoMeta) error {
	for _, svc := range buildServiceTemplates(meta.Services) {
		inboundPath := filepath.Join(cfg.OutDir, "internal", "port", fileSlug(svc.Name), "inbound.go")
		outboundPath := filepath.Join(cfg.OutDir, "internal", "port", fileSlug(svc.Name), "outbound.go")
		inData := struct {
			ModulePath string
			Service    serviceTemplate
			HasMethods bool
		}{
			ModulePath: cfg.ModulePath,
			Service:    svc,
			HasMethods: len(svc.Methods) > 0,
		}
		if err := writeTemplate(inboundPath, portInboundByServiceTemplate, inData); err != nil {
			return err
		}
		if err := writeTemplate(outboundPath, portOutboundByServiceTemplate, inData); err != nil {
			return err
		}
	}
	return nil
}

func writeWorkerByService(cfg Config, meta ProtoMeta) error {
	for _, svc := range buildServiceTemplates(meta.Services) {
		workerPath := filepath.Join(cfg.OutDir, "internal", "worker", fileSlug(svc.Name), "processor.go")
		data := struct {
			ServiceName string
		}{
			ServiceName: svc.Name,
		}
		if err := writeTemplate(workerPath, workerProcessorTemplate, data); err != nil {
			return err
		}
	}
	return nil
}

func writeTools(cfg Config) error {
	base := filepath.Join(cfg.OutDir, "tools")
	files := map[string]string{
		filepath.Join(base, "buf.yaml"):      bufConfigTemplate,
		filepath.Join(base, "buf.gen.yaml"):  bufGenTemplate,
		filepath.Join(base, "generate.sh"):   bufGenerateScript,
		filepath.Join(base, "lint.sh"):       lintScript,
		filepath.Join(base, "lint-proto.sh"): lintProtoScript,
		filepath.Join(base, "format.sh"):     formatScript,
		filepath.Join(base, "ci.sh"):         ciScript,
		filepath.Join(base, "smoke.sh"):      smokeScript,
	}
	for path, tmpl := range files {
		if err := writeTemplate(path, tmpl, nil); err != nil {
			return err
		}
		if strings.HasSuffix(path, ".sh") {
			if err := os.Chmod(path, 0o755); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeRouteConfigTemplate(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "routes.yaml")
	return os.WriteFile(path, []byte(routesTemplate), 0o644)
}

func writeOpenAPI(cfg Config, meta ProtoMeta) error {
	base := filepath.Join(cfg.OutDir, "api", "openapi")
	methods, err := buildMethodTemplates(meta.Services, cfg.RoutePrefix, cfg.RouteMap, cfg.ServicePrefix)
	if err != nil {
		return err
	}
	data := struct {
		Title   string
		Version string
		Server  string
		Methods []methodTemplate
	}{
		Title:   openapiTitle(cfg, meta),
		Version: openapiVersion(cfg),
		Server:  cfg.OpenAPIServer,
		Methods: methods,
	}
	if err := writeTemplate(filepath.Join(base, "openapi.yaml"), openapiYAMLTemplate, data); err != nil {
		return err
	}
	return writeTemplate(filepath.Join(base, "openapi.json"), openapiJSONTemplate, data)
}

func writeDockerfiles(cfg Config) error {
	gatewayPath := filepath.Join(cfg.OutDir, "deployments", "docker", "Dockerfile.gateway")
	serverPath := filepath.Join(cfg.OutDir, "deployments", "docker", "Dockerfile.server")
	combinedPath := filepath.Join(cfg.OutDir, "deployments", "docker", "Dockerfile.combined")
	ignorePath := filepath.Join(cfg.OutDir, "deployments", "docker", ".dockerignore")

	if err := writeTemplate(gatewayPath, dockerGatewayTemplate, nil); err != nil {
		return err
	}
	if err := writeTemplate(serverPath, dockerServerTemplate, nil); err != nil {
		return err
	}
	if err := writeTemplate(combinedPath, dockerCombinedTemplate, nil); err != nil {
		return err
	}
	return os.WriteFile(ignorePath, []byte(dockerIgnoreContent), 0o644)
}

func writeK8s(cfg Config, name string) error {
	baseDir := filepath.Join(cfg.OutDir, "deployments", "k8s", "base")
	devDir := filepath.Join(cfg.OutDir, "deployments", "k8s", "overlays", "dev")
	prodDir := filepath.Join(cfg.OutDir, "deployments", "k8s", "overlays", "prod")

	data := struct {
		Name            string
		IncludeCombined bool
	}{
		Name:            name,
		IncludeCombined: cfg.K8sCombined,
	}

	files := map[string]string{
		filepath.Join(baseDir, "gateway-deploy.yaml"):  baseGatewayDeployTemplate,
		filepath.Join(baseDir, "gateway-svc.yaml"):     baseGatewayServiceTemplate,
		filepath.Join(baseDir, "server-deploy.yaml"):   baseServerDeployTemplate,
		filepath.Join(baseDir, "server-svc.yaml"):      baseServerServiceTemplate,
		filepath.Join(baseDir, "configmap.yaml"):       baseConfigMapTemplate,
		filepath.Join(baseDir, "secret.yaml"):          baseSecretTemplate,
		filepath.Join(baseDir, "kustomization.yaml"):   baseKustomizationTemplate,
		filepath.Join(devDir, "kustomization.yaml"):    overlayDevKustomizationTemplate,
		filepath.Join(devDir, "patch-env.yaml"):        overlayDevPatchTemplate,
		filepath.Join(prodDir, "kustomization.yaml"):   overlayProdKustomizationTemplate,
		filepath.Join(prodDir, "patch-resources.yaml"): overlayProdPatchTemplate,
	}
	if cfg.K8sCombined {
		files[filepath.Join(baseDir, "combined-deploy.yaml")] = baseCombinedDeployTemplate
		files[filepath.Join(baseDir, "combined-svc.yaml")] = baseCombinedServiceTemplate
	}

	for path, tmpl := range files {
		if err := writeTemplate(path, tmpl, data); err != nil {
			return err
		}
	}

	return nil
}

func writeCI(cfg Config) error {
	path := filepath.Join(cfg.OutDir, ".github", "workflows", "ci.yaml")
	return writeTemplate(path, ciWorkflowTemplate, nil)
}

func writeJenkinsfile(cfg Config) error {
	path := filepath.Join(cfg.OutDir, "Jenkinsfile")
	return writeTemplate(path, jenkinsfileTemplate, nil)
}

func writeTemplate(path string, tmpl string, data interface{}) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	if data == nil {
		_, err = file.WriteString(tmpl)
		return err
	}

	funcs := template.FuncMap{
		"sub1": func(input int) int {
			return input - 1
		},
	}
	t, err := template.New(filepath.Base(path)).Funcs(funcs).Parse(tmpl)
	if err != nil {
		return fmt.Errorf("parse template %s: %w", path, err)
	}
	if err := t.Execute(file, data); err != nil {
		return fmt.Errorf("execute template %s: %w", path, err)
	}
	return nil
}

func gatewayHandlerPackage(arch string) string {
	if arch == "clean" {
		return "internal/transport/controllers/httpfiber"
	}
	return "internal/transport/httpfiber"
}

func gatewayHandlerPath(arch string) string {
	if arch == "clean" {
		return filepath.Join("internal", "transport", "controllers", "httpfiber", "handler.go")
	}
	return filepath.Join("internal", "transport", "httpfiber", "handler.go")
}

func grpcServerPackage(arch string) string {
	if arch == "clean" {
		return "internal/transport/controllers/grpcserver"
	}
	return "internal/transport/grpcserver"
}

func grpcServerHandlerPath(arch string) string {
	if arch == "clean" {
		return filepath.Join("internal", "transport", "controllers", "grpcserver", "service.go")
	}
	return filepath.Join("internal", "transport", "grpcserver", "service.go")
}

func grpcServerHandlerDir(arch string) string {
	if arch == "clean" {
		return filepath.Join("internal", "transport", "controllers", "grpcserver")
	}
	return filepath.Join("internal", "transport", "grpcserver")
}

func usecasePackage(arch string) string {
	if arch == "clean" {
		return "internal/service/impl"
	}
	return "internal/service/usecase"
}

func usecaseInterfacePackage(arch string) string {
	if arch == "clean" {
		return "internal/service/interfaces"
	}
	return "internal/service/ports/inbound"
}

func usecaseAlias(arch string) string {
	if arch == "clean" {
		return "impl"
	}
	return "usecase"
}

func usecaseInterfaceAlias(arch string) string {
	if arch == "clean" {
		return "interfaces"
	}
	return "inbound"
}

func trimProtoType(input string) string {
	if input == "" {
		return input
	}
	parts := strings.Split(input, ".")
	return parts[len(parts)-1]
}

type methodTemplate struct {
	ServiceName  string
	Name         string
	RequestType  string
	ResponseType string
	Route        string
	FuncName     string
}

type serviceTemplate struct {
	Name          string
	InterfaceName string
	StructName    string
	HandlerName   string
	Methods       []methodTemplate
}

type serviceConstructor struct {
	Name       string
	FieldName  string
	StructName string
	VarName    string
}

type serviceBaseTemplate struct {
	ModulePath    string
	ServiceName   string
	StructName    string
	InterfaceName string
}

type serviceMethodTemplate struct {
	ModulePath   string
	ServiceName  string
	StructName   string
	MethodName   string
	RequestType  string
	ResponseType string
}

type serviceMethodTestTemplate struct {
	ModulePath   string
	ServiceName  string
	StructName   string
	MethodName   string
	RequestType  string
	ResponseType string
}

type grpcMethodTemplate struct {
	ModulePath   string
	ServiceName  string
	HandlerName  string
	MethodName   string
	RequestType  string
	ResponseType string
}

func uniqueRequestTypes(services []ServiceMeta) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, svc := range services {
		for _, method := range svc.Methods {
			name := method.RequestType
			if name == "" {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			out = append(out, name)
		}
	}
	return out
}

func goPackageName(goPackage string, fallback string) string {
	if goPackage == "" {
		return fallback
	}
	if idx := strings.LastIndex(goPackage, ";"); idx != -1 && idx < len(goPackage)-1 {
		return goPackage[idx+1:]
	}
	parts := strings.Split(strings.TrimRight(goPackage, "/"), "/")
	if len(parts) == 0 {
		return fallback
	}
	name := parts[len(parts)-1]
	if name == "" {
		return fallback
	}
	return name
}

func buildMethodTemplates(services []ServiceMeta, prefix string, routeMap map[string]string, servicePrefix map[string]string) ([]methodTemplate, error) {
	total := 0
	for _, svc := range services {
		total += len(svc.Methods)
	}
	out := make([]methodTemplate, 0, total)
	seen := map[string]struct{}{}
	var duplicates []string
	var reserved []string
	for _, svc := range services {
		for _, method := range svc.Methods {
			serviceKey := strings.ToLower(svc.Name)
			basePrefix := prefix
			if override, ok := servicePrefix[serviceKey]; ok {
				basePrefix = override
			}
			defaultRoute := basePrefix + "/" + strings.ToLower(svc.Name) + "/" + strings.ToLower(method.Name)
			route := resolveRouteOverride(routeMap, svc.Name, method.Name, defaultRoute)
			if route == "/healthz" || route == "/readyz" {
				reserved = append(reserved, route)
			}
			if _, ok := seen[route]; ok {
				duplicates = append(duplicates, route)
			}
			seen[route] = struct{}{}
			out = append(out, methodTemplate{
				ServiceName:  svc.Name,
				Name:         method.Name,
				RequestType:  trimProtoType(method.RequestType),
				ResponseType: trimProtoType(method.ResponseType),
				Route:        route,
				FuncName:     methodFuncName(svc.Name, method.Name),
			})
		}
	}
	if len(reserved) > 0 || len(duplicates) > 0 {
		parts := []string{}
		if len(reserved) > 0 {
			parts = append(parts, "reserved paths: "+strings.Join(reserved, ", "))
		}
		if len(duplicates) > 0 {
			parts = append(parts, "duplicate routes: "+strings.Join(duplicates, ", "))
		}
		return nil, fmt.Errorf("route conflicts: %s", strings.Join(parts, "; "))
	}
	return out, nil
}

func buildServiceTemplates(services []ServiceMeta) []serviceTemplate {
	out := make([]serviceTemplate, 0, len(services))
	for _, svc := range services {
		methods := make([]methodTemplate, 0, len(svc.Methods))
		for _, method := range svc.Methods {
			methods = append(methods, methodTemplate{
				ServiceName:  svc.Name,
				Name:         method.Name,
				RequestType:  trimProtoType(method.RequestType),
				ResponseType: trimProtoType(method.ResponseType),
			})
		}
		interfaceName := svc.Name + "Usecase"
		out = append(out, serviceTemplate{
			Name:          svc.Name,
			InterfaceName: interfaceName,
			StructName:    interfaceName,
			HandlerName:   svc.Name + "Handler",
			Methods:       methods,
		})
	}
	return out
}

func buildServiceConstructors(services []ServiceMeta) []serviceConstructor {
	out := make([]serviceConstructor, 0, len(services))
	for _, svc := range services {
		structName := svc.Name + "Usecase"
		out = append(out, serviceConstructor{
			Name:       svc.Name,
			FieldName:  svc.Name,
			StructName: structName,
			VarName:    lowerFirst(structName),
		})
	}
	return out
}

func lowerFirst(input string) string {
	if input == "" {
		return input
	}
	return strings.ToLower(input[:1]) + input[1:]
}

func fileSlug(input string) string {
	if input == "" {
		return "item"
	}
	var out []rune
	for i, r := range input {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := rune(input[i-1])
				if prev >= 'a' && prev <= 'z' {
					out = append(out, '_')
				}
			}
			out = append(out, r+('a'-'A'))
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out = append(out, r)
			continue
		}
		if r == '_' || r == '-' {
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "item"
	}
	return string(out)
}

func titleize(input string) string {
	if input == "" {
		return ""
	}
	parts := strings.Split(strings.ReplaceAll(input, "-", " "), " ")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}

func openapiTitle(cfg Config, meta ProtoMeta) string {
	if strings.TrimSpace(cfg.OpenAPITitle) != "" {
		return cfg.OpenAPITitle
	}
	return titleize(projectName(meta)) + " API"
}

func openapiVersion(cfg Config) string {
	if strings.TrimSpace(cfg.OpenAPIVersion) != "" {
		return cfg.OpenAPIVersion
	}
	return "0.1.0"
}

func resolveRouteOverride(routeMap map[string]string, service string, method string, fallback string) string {
	if len(routeMap) == 0 {
		return fallback
	}
	keys := []string{
		strings.ToLower(service) + "." + strings.ToLower(method),
		strings.ToLower(method),
	}
	for _, key := range keys {
		if value, ok := routeMap[key]; ok {
			return value
		}
	}
	return fallback
}

func methodFuncName(service string, method string) string {
	return service + method
}

const goModTemplate = `module {{.ModulePath}}

go 1.22

require (
	github.com/gofiber/fiber/v3 v3.0.0-rc.3
	github.com/gofiber/contrib/v3/monitor v1.0.0-rc.1
	github.com/gofiber/contrib/v3/zap v1.0.0-rc.1
	github.com/prometheus/client_golang v1.23.2
	github.com/stretchr/testify v1.9.0
	go.uber.org/zap v1.27.0
	gopkg.in/yaml.v3 v3.0.1
	go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc v0.49.0
	go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc v1.24.0
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc v1.24.0
	go.opentelemetry.io/otel v1.24.0
	go.opentelemetry.io/otel/metric v1.24.0
	go.opentelemetry.io/otel/sdk v1.24.0
	go.opentelemetry.io/otel/sdk/metric v1.24.0
	google.golang.org/grpc v1.64.1
	google.golang.org/protobuf v1.33.0
	modernc.org/sqlite v1.29.0
)
`

const gitignoreContent = `bin/
.DS_Store
coverage.out
*.log
*.tmp
`

const modelTemplate = `package model

// TODO: define domain models here.
`

const repositoryPersistenceTemplate = `package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

//go:generate go run github.com/vektra/mockery/v2@v2.43.2 --name Store --dir . --output ../../../mocks --outpkg mocks

// Store persists RPC request/response payloads.
type Store interface {
	SaveCall(ctx context.Context, service, method string, request, response any) error
	Ping(ctx context.Context) error
	Close() error
}

// NoopStore is a safe default when persistence is not needed.
type NoopStore struct{}

// NewNoopStore returns a no-op store.
func NewNoopStore() *NoopStore {
	return &NoopStore{}
}

func (n *NoopStore) SaveCall(ctx context.Context, service, method string, request, response any) error {
	_ = ctx
	_ = service
	_ = method
	_ = request
	_ = response
	return nil
}

func (n *NoopStore) Ping(ctx context.Context) error {
	_ = ctx
	return nil
}

func (n *NoopStore) Close() error {
	return nil
}

// Call captures a stored RPC call.
type Call struct {
	Service  string
	Method   string
	Request  any
	Response any
}

// MemoryStore keeps RPC calls in memory.
type MemoryStore struct {
	mu    sync.Mutex
	calls []Call
}

// NewMemoryStore returns an in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{}
}

func (m *MemoryStore) SaveCall(ctx context.Context, service, method string, request, response any) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, Call{
		Service:  service,
		Method:   method,
		Request:  request,
		Response: response,
	})
	return nil
}

func (m *MemoryStore) Ping(ctx context.Context) error {
	_ = ctx
	return nil
}

func (m *MemoryStore) Close() error {
	return nil
}

// Calls returns a snapshot of recorded calls.
func (m *MemoryStore) Calls() []Call {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Call, len(m.calls))
	copy(out, m.calls)
	return out
}

// SQLiteStore stores RPC calls in sqlite.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens a sqlite database and prepares the schema.
func NewSQLiteStore(dsn string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	store := &SQLiteStore{db: db}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

// Close releases the sqlite connection.
func (s *SQLiteStore) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Ping checks database connectivity.
func (s *SQLiteStore) Ping(ctx context.Context) error {
	if s.db == nil {
		return nil
	}
	return s.db.PingContext(ctx)
}

// SaveCall writes an RPC call to sqlite.
func (s *SQLiteStore) SaveCall(ctx context.Context, service, method string, request, response any) error {
	if s.db == nil {
		return nil
	}
	reqJSON, err := json.Marshal(request)
	if err != nil {
		return err
	}
	respJSON, err := json.Marshal(response)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(
		ctx,
		` + "`" + `INSERT INTO rpc_calls (service, method, request_json, response_json, created_at)
VALUES (?, ?, ?, ?, ?)` + "`" + `,
		service,
		method,
		string(reqJSON),
		string(respJSON),
		time.Now().UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLiteStore) migrate() error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.Exec(` + "`" + `CREATE TABLE IF NOT EXISTS rpc_calls (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  service TEXT NOT NULL,
  method TEXT NOT NULL,
  request_json TEXT NOT NULL,
  response_json TEXT NOT NULL,
  created_at TEXT NOT NULL
)` + "`" + `)
	return err
}
`

const persistenceMockTemplate = `// Code generated by mockery v2.43.2. DO NOT EDIT.

package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
)

// Store is an autogenerated mock type for the Store type.
type Store struct {
	mock.Mock
}

// NewStore creates a new mock Store.
func NewStore(t interface {
	mock.TestingT
	Cleanup(func())
}) *Store {
	store := &Store{}
	store.Mock.Test(t)
	t.Cleanup(func() { store.AssertExpectations(t) })
	return store
}

// SaveCall provides a mock function with given fields: ctx, service, method, request, response.
func (s *Store) SaveCall(ctx context.Context, service string, method string, request any, response any) error {
	args := s.Called(ctx, service, method, request, response)
	return args.Error(0)
}

// Ping provides a mock function with given fields: ctx.
func (s *Store) Ping(ctx context.Context) error {
	args := s.Called(ctx)
	return args.Error(0)
}

// Close provides a mock function.
func (s *Store) Close() error {
	args := s.Called()
	return args.Error(0)
}
`

const hexServiceInboundTemplate = `package inbound

{{- if .HasMethods}}
import (
	"context"

	pb "{{.ModulePath}}/pkg"
)
{{- end}}

{{- if .HasRPC}}
{{- range .Services}}
// {{.InterfaceName}} defines inbound use cases for {{.Name}}.
type {{.InterfaceName}} interface {
	{{- range .Methods}}
	{{.Name}}(ctx context.Context, req *pb.{{.RequestType}}) (*pb.{{.ResponseType}}, error)
	{{- end}}
}

{{- end}}
{{- else}}
// TODO: define inbound ports here.
{{- end}}
`

const hexServiceOutboundTemplate = `package outbound

// TODO: define outbound ports here.
`

const domainServiceTemplate = `package domain

// ServiceName identifies the bounded context.
const ServiceName = "{{.ServiceName}}"
`

const hexServiceUsecaseBaseTemplate = `package usecase

import (
	"{{.ModulePath}}/internal/repository/persistence"
	"{{.ModulePath}}/internal/service/ports/inbound"
)

// {{.StructName}} implements {{.InterfaceName}}.
type {{.StructName}} struct {
	store persistence.Store
}

// New{{.StructName}} creates a new {{.StructName}}.
func New{{.StructName}}(store persistence.Store) *{{.StructName}} {
	if store == nil {
		store = persistence.NewNoopStore()
	}
	return &{{.StructName}}{store: store}
}

var _ inbound.{{.InterfaceName}} = (*{{.StructName}})(nil)
`

const hexServiceUsecaseMethodTemplate = `package usecase

import (
	"context"

	pb "{{.ModulePath}}/pkg"
)

func (u *{{.StructName}}) {{.MethodName}}(ctx context.Context, req *pb.{{.RequestType}}) (*pb.{{.ResponseType}}, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.{{.ResponseType}}{}
	if err := u.store.SaveCall(ctx, "{{.ServiceName}}", "{{.MethodName}}", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
`

const hexServiceUsecaseTestTemplate = `package usecase

import (
	"context"
	"errors"
	"testing"

	mocks "{{.ModulePath}}/mocks"
	pb "{{.ModulePath}}/pkg"
	"github.com/stretchr/testify/mock"
)

func Test{{.StructName}}_{{.MethodName}}(t *testing.T) {
	tests := []struct {
		name    string
		saveErr error
		wantErr bool
	}{
		{name: "ok"},
		{name: "store error", saveErr: errors.New("store error"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := mocks.NewStore(t)
			usecase := New{{.StructName}}(store)
			req := &pb.{{.RequestType}}{}

			store.On("SaveCall", mock.Anything, "{{.ServiceName}}", "{{.MethodName}}", req, mock.Anything).
				Return(tt.saveErr).
				Once()

			resp, err := usecase.{{.MethodName}}(context.Background(), req)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response")
			}
		})
	}
}
`

const cleanServiceInterfacesTemplate = `package interfaces

{{- if .HasMethods}}
import (
	"context"

	pb "{{.ModulePath}}/pkg"
)
{{- end}}

{{- if .HasRPC}}
{{- range .Services}}
// {{.InterfaceName}} defines use cases for {{.Name}}.
type {{.InterfaceName}} interface {
	{{- range .Methods}}
	{{.Name}}(ctx context.Context, req *pb.{{.RequestType}}) (*pb.{{.ResponseType}}, error)
	{{- end}}
}

{{- end}}
{{- else}}
// TODO: define use case interfaces here.
{{- end}}
`

const cleanServiceImplBaseTemplate = `package impl

import (
	"{{.ModulePath}}/internal/repository/persistence"
	"{{.ModulePath}}/internal/service/interfaces"
)

// {{.StructName}} implements {{.InterfaceName}}.
type {{.StructName}} struct {
	store persistence.Store
}

// New{{.StructName}} creates a new {{.StructName}}.
func New{{.StructName}}(store persistence.Store) *{{.StructName}} {
	if store == nil {
		store = persistence.NewNoopStore()
	}
	return &{{.StructName}}{store: store}
}

var _ interfaces.{{.InterfaceName}} = (*{{.StructName}})(nil)
`

const cleanServiceImplMethodTemplate = `package impl

import (
	"context"

	pb "{{.ModulePath}}/pkg"
)

func (u *{{.StructName}}) {{.MethodName}}(ctx context.Context, req *pb.{{.RequestType}}) (*pb.{{.ResponseType}}, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// TODO: implement business logic.
	resp := &pb.{{.ResponseType}}{}
	if err := u.store.SaveCall(ctx, "{{.ServiceName}}", "{{.MethodName}}", req, resp); err != nil {
		return nil, err
	}
	return resp, nil
}
`

const cleanServiceImplTestTemplate = `package impl

import (
	"context"
	"errors"
	"testing"

	mocks "{{.ModulePath}}/mocks"
	pb "{{.ModulePath}}/pkg"
	"github.com/stretchr/testify/mock"
)

func Test{{.StructName}}_{{.MethodName}}(t *testing.T) {
	tests := []struct {
		name    string
		saveErr error
		wantErr bool
	}{
		{name: "ok"},
		{name: "store error", saveErr: errors.New("store error"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := mocks.NewStore(t)
			usecase := New{{.StructName}}(store)
			req := &pb.{{.RequestType}}{}

			store.On("SaveCall", mock.Anything, "{{.ServiceName}}", "{{.MethodName}}", req, mock.Anything).
				Return(tt.saveErr).
				Once()

			resp, err := usecase.{{.MethodName}}(context.Background(), req)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp == nil {
				t.Fatal("expected response")
			}
		})
	}
}
`

const validationTemplate = `package {{.PackageName}}

{{- if .RequestTypes}}
import "errors"

{{- range .RequestTypes}}
// Validate performs basic validation for {{.}}.
func (x *{{.}}) Validate() error {
	if x == nil {
		return errors.New("request is required")
	}
	// TODO: add field-level validation.
	return nil
}

{{- end}}
{{- else}}
// TODO: add request validators here.
{{- end}}
`

const redoclyTemplate = `apis:
  main:
    root: ../api/openapi/openapi.yaml
`

const redocHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <title>API Docs</title>
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <style>
      body {
        margin: 0;
        padding: 0;
      }
    </style>
  </head>
  <body>
    <redoc spec-url="/openapi.yaml"></redoc>
    <script src="https://cdn.redoc.ly/redoc/latest/bundles/redoc.standalone.js"></script>
  </body>
</html>
`

const projectMakefileTemplate = `BINARY_API ?= api
BINARY_GRPC ?= grpc
BINARY_WORKER ?= worker
BINARY_GATEWAY ?= gateway
BINARY_SERVER ?= server
BINARY_COMBINED ?= combined

.PHONY: build
build:
	go build -o bin/$(BINARY_API) ./cmd/api
	go build -o bin/$(BINARY_GRPC) ./cmd/grpc
	go build -o bin/$(BINARY_WORKER) ./cmd/worker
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
	go run ./cmd/api

.PHONY: dev-api
dev-api:
	go run ./cmd/api

.PHONY: dev-grpc
dev-grpc:
	go run ./cmd/grpc

.PHONY: dev-worker
dev-worker:
	go run ./cmd/worker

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
`

const configTemplate = `package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds runtime configuration values.
type Config struct {
	GatewayAddr string
	GRPCAddr    string
	LogLevel    string
	AppName     string
	AppVersion  string
	GRPCTimeout time.Duration
	GRPCRetryAttempts int
	GRPCRetryBackoff time.Duration
	Observability string
	SQLiteDSN   string
	CORSAllowOrigins string
	EnableCSRF bool
	CookieSecure bool
	CookieSameSite string
	RequestTimeoutSec int
	UploadsDir string
	AuthMode string
	AuthAPIKey string
	AuthJWTSecret string
	RateLimitRPS float64
	RateLimitBurst int
	RateLimitKeyOrder string
	AuthPublicPaths string
	AuthRequiredPaths string
	AuthPublicMethods string
	AuthRequiredMethods string
}

// Load returns default configuration values.
func Load() Config {
	cfg := Config{
		GatewayAddr: getEnv("GATEWAY_ADDR", ":8080"),
		GRPCAddr:    getEnv("GRPC_ADDR", ":50051"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		AppName:     getEnv("APP_NAME", "service"),
		AppVersion:  getEnv("APP_VERSION", "dev"),
		GRPCTimeout: getEnvDuration("GRPC_TIMEOUT", 3*time.Second),
		GRPCRetryAttempts: getEnvInt("GRPC_RETRY_ATTEMPTS", 2),
		GRPCRetryBackoff: getEnvDuration("GRPC_RETRY_BACKOFF", 200*time.Millisecond),
		Observability: getEnv("OBSERVABILITY", "otel"),
		SQLiteDSN:   getEnv("SQLITE_DSN", "file:data.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"),
		CORSAllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "*"),
		EnableCSRF: getEnvBool("ENABLE_CSRF", false),
		CookieSecure: getEnvBool("COOKIE_SECURE", true),
		CookieSameSite: getEnv("COOKIE_SAME_SITE", "Lax"),
		RequestTimeoutSec: getEnvInt("REQUEST_TIMEOUT_SEC", 0),
		UploadsDir: getEnv("UPLOADS_DIR", ""),
		AuthMode: getEnv("AUTH_MODE", "none"),
		AuthAPIKey: getEnv("AUTH_API_KEY", ""),
		AuthJWTSecret: getEnv("AUTH_JWT_SECRET", ""),
		RateLimitRPS: getEnvFloat("RATE_LIMIT_RPS", 0),
		RateLimitBurst: getEnvInt("RATE_LIMIT_BURST", 0),
		RateLimitKeyOrder: getEnv("RATE_LIMIT_KEY_ORDER", "x-api-key,authorization,ip"),
		AuthPublicPaths: getEnv("AUTH_PUBLIC_PATHS", "/healthz,/readyz,/openapi.json,/openapi.yaml"),
		AuthRequiredPaths: getEnv("AUTH_REQUIRED_PATHS", ""),
		AuthPublicMethods: getEnv("AUTH_PUBLIC_METHODS", ""),
		AuthRequiredMethods: getEnv("AUTH_REQUIRED_METHODS", ""),
	}
	if path := strings.TrimSpace(getEnv("CONFIG_FILE", "")); path != "" {
		if loaded, err := loadFromFile(path); err == nil {
			cfg = mergeConfig(cfg, loaded)
		}
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "1", "true", "yes", "y":
			return true
		case "0", "false", "no", "n":
			return false
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func loadFromFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var fc map[string]any
	if err := yaml.Unmarshal(data, &fc); err != nil {
		return Config{}, err
	}
	cfg := Config{
		GatewayAddr: getMapString(fc, "gateway_addr"),
		GRPCAddr:    getMapString(fc, "grpc_addr"),
		LogLevel:    getMapString(fc, "log_level"),
		AppName:     getMapString(fc, "app_name"),
		AppVersion:  getMapString(fc, "app_version"),
		Observability: getMapString(fc, "observability"),
		SQLiteDSN:   getMapString(fc, "sqlite_dsn"),
		CORSAllowOrigins: strings.Join(getMapStringSlice(fc, "cors_allow_origins"), ","),
		CookieSameSite: getMapString(fc, "cookie_same_site"),
		RequestTimeoutSec: getMapInt(fc, "request_timeout_sec"),
		UploadsDir: getMapString(fc, "uploads_dir"),
		AuthMode: getMapString(fc, "auth_mode"),
		AuthAPIKey: getMapString(fc, "auth_api_key"),
		AuthJWTSecret: getMapString(fc, "auth_jwt_secret"),
		RateLimitRPS: getMapFloat(fc, "rate_limit_rps"),
		RateLimitBurst: getMapInt(fc, "rate_limit_burst"),
		RateLimitKeyOrder: getMapString(fc, "rate_limit_key_order"),
		AuthPublicPaths: strings.Join(getMapStringSlice(fc, "auth_public_paths"), ","),
		AuthRequiredPaths: strings.Join(getMapStringSlice(fc, "auth_required_paths"), ","),
		AuthPublicMethods: strings.Join(getMapStringSlice(fc, "auth_public_methods"), ","),
		AuthRequiredMethods: strings.Join(getMapStringSlice(fc, "auth_required_methods"), ","),
	}
	if value, ok := getMapBool(fc, "enable_csrf"); ok {
		cfg.EnableCSRF = value
	}
	if value, ok := getMapBool(fc, "cookie_secure"); ok {
		cfg.CookieSecure = value
	}
	if value := getMapString(fc, "grpc_timeout"); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			cfg.GRPCTimeout = parsed
		}
	}
	if value := getMapString(fc, "grpc_retry_backoff"); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			cfg.GRPCRetryBackoff = parsed
		}
	}
	if value := getMapInt(fc, "grpc_retry_attempts"); value != 0 {
		cfg.GRPCRetryAttempts = value
	}
	return cfg, nil
}

func splitComma(input string) []string {
	var out []string
	for _, item := range strings.Split(input, ",") {
		value := strings.TrimSpace(item)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func getMapString(data map[string]any, key string) string {
	if value, ok := data[key]; ok {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

func getMapStringSlice(data map[string]any, key string) []string {
	value, ok := data[key]
	if !ok {
		return nil
	}
	switch typed := value.(type) {
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		return splitComma(typed)
	default:
		return nil
	}
}

func getMapInt(data map[string]any, key string) int {
	if value, ok := data[key]; ok {
		switch typed := value.(type) {
		case int:
			return typed
		case int64:
			return int(typed)
		case float64:
			return int(typed)
		}
	}
	return 0
}

func getMapFloat(data map[string]any, key string) float64 {
	if value, ok := data[key]; ok {
		switch typed := value.(type) {
		case float64:
			return typed
		case int:
			return float64(typed)
		case int64:
			return float64(typed)
		}
	}
	return 0
}

func getMapBool(data map[string]any, key string) (bool, bool) {
	if value, ok := data[key]; ok {
		if b, ok := value.(bool); ok {
			return b, true
		}
	}
	return false, false
}

func mergeConfig(base Config, override Config) Config {
	if override.GatewayAddr != "" {
		base.GatewayAddr = override.GatewayAddr
	}
	if override.GRPCAddr != "" {
		base.GRPCAddr = override.GRPCAddr
	}
	if override.LogLevel != "" {
		base.LogLevel = override.LogLevel
	}
	if override.AppName != "" {
		base.AppName = override.AppName
	}
	if override.AppVersion != "" {
		base.AppVersion = override.AppVersion
	}
	if override.GRPCTimeout != 0 {
		base.GRPCTimeout = override.GRPCTimeout
	}
	if override.GRPCRetryAttempts != 0 {
		base.GRPCRetryAttempts = override.GRPCRetryAttempts
	}
	if override.GRPCRetryBackoff != 0 {
		base.GRPCRetryBackoff = override.GRPCRetryBackoff
	}
	if override.Observability != "" {
		base.Observability = override.Observability
	}
	if override.SQLiteDSN != "" {
		base.SQLiteDSN = override.SQLiteDSN
	}
	if override.CORSAllowOrigins != "" {
		base.CORSAllowOrigins = override.CORSAllowOrigins
	}
	base.EnableCSRF = override.EnableCSRF
	base.CookieSecure = override.CookieSecure
	if override.CookieSameSite != "" {
		base.CookieSameSite = override.CookieSameSite
	}
	if override.RequestTimeoutSec != 0 {
		base.RequestTimeoutSec = override.RequestTimeoutSec
	}
	if override.UploadsDir != "" {
		base.UploadsDir = override.UploadsDir
	}
	if override.AuthMode != "" {
		base.AuthMode = override.AuthMode
	}
	if override.AuthAPIKey != "" {
		base.AuthAPIKey = override.AuthAPIKey
	}
	if override.AuthJWTSecret != "" {
		base.AuthJWTSecret = override.AuthJWTSecret
	}
	if override.RateLimitRPS != 0 {
		base.RateLimitRPS = override.RateLimitRPS
	}
	if override.RateLimitBurst != 0 {
		base.RateLimitBurst = override.RateLimitBurst
	}
	if override.RateLimitKeyOrder != "" {
		base.RateLimitKeyOrder = override.RateLimitKeyOrder
	}
	if override.AuthPublicPaths != "" {
		base.AuthPublicPaths = override.AuthPublicPaths
	}
	if override.AuthRequiredPaths != "" {
		base.AuthRequiredPaths = override.AuthRequiredPaths
	}
	if override.AuthPublicMethods != "" {
		base.AuthPublicMethods = override.AuthPublicMethods
	}
	if override.AuthRequiredMethods != "" {
		base.AuthRequiredMethods = override.AuthRequiredMethods
	}
	return base
}

// Validate ensures required config is consistent.
func (c Config) Validate() error {
	mode := strings.ToLower(strings.TrimSpace(c.AuthMode))
	switch mode {
	case "", "none":
		return nil
	case "apikey":
		if strings.TrimSpace(c.AuthAPIKey) == "" {
			return errors.New("AUTH_API_KEY is required for apikey auth")
		}
	case "jwt":
		if strings.TrimSpace(c.AuthJWTSecret) == "" {
			return errors.New("AUTH_JWT_SECRET is required for jwt auth")
		}
	default:
		return errors.New("AUTH_MODE must be none, apikey, or jwt")
	}
	return nil
}

func getEnvFloat(key string, fallback float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return fallback
}

// ObservabilityEnabled returns true when observability is enabled.
func (c Config) ObservabilityEnabled() bool {
	return c.Observability != "" && c.Observability != "none"
}
`

const configExampleTemplate = `# Example configuration values for runtime.
# Copy this file and adjust values as needed.

gateway_addr: ":8080"
grpc_addr: ":50051"
log_level: "info"
app_name: "service"
app_version: "dev"
grpc_timeout: "3s"
grpc_retry_attempts: 2
grpc_retry_backoff: "200ms"
observability: "otel"
sqlite_dsn: "file:data.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
cors_allow_origins: ["*"]
enable_csrf: false
cookie_secure: true
cookie_same_site: "Lax"
request_timeout_sec: 0
uploads_dir: ""
auth_mode: "none"
auth_api_key: ""
auth_jwt_secret: ""
rate_limit_rps: 0
rate_limit_burst: 0
rate_limit_key_order: "x-api-key,authorization,ip"
auth_public_paths: ["/healthz", "/readyz", "/openapi.json", "/openapi.yaml"]
auth_required_paths: []
auth_public_methods: []
auth_required_methods: []
`

const exampleEnvTemplate = `GATEWAY_ADDR=:8080
GRPC_ADDR=:50051
LOG_LEVEL=info
APP_NAME=service
APP_VERSION=dev
GRPC_TIMEOUT=3s
GRPC_RETRY_ATTEMPTS=2
GRPC_RETRY_BACKOFF=200ms
OBSERVABILITY=otel
OTEL_EXPORTER_OTLP_ENDPOINT=
OTEL_EXPORTER_OTLP_INSECURE=true
CONFIG_FILE=
SQLITE_DSN=file:data.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)
CORS_ALLOW_ORIGINS=*
ENABLE_CSRF=false
COOKIE_SECURE=true
COOKIE_SAME_SITE=Lax
REQUEST_TIMEOUT_SEC=0
UPLOADS_DIR=
AUTH_MODE={{.AuthMode}}
AUTH_API_KEY={{.AuthAPIKey}}
AUTH_JWT_SECRET={{.AuthJWTSecret}}
RATE_LIMIT_RPS={{.RateLimitRPS}}
RATE_LIMIT_BURST={{.RateLimitBurst}}
RATE_LIMIT_KEY_ORDER={{.RateLimitKeyOrder}}
AUTH_PUBLIC_PATHS={{.AuthPublicPaths}}
AUTH_REQUIRED_PATHS={{.AuthRequiredPaths}}
AUTH_PUBLIC_METHODS={{.AuthPublicMethods}}
AUTH_REQUIRED_METHODS={{.AuthRequiredMethods}}
`

const logoText = `  _____ ____ _    _  ____ _   _
 |  ___/ ___| | _| |/ ___| \ | |
 | |_ | |  _| |/ / | |  _|  \| |
 |  _|| |_| |   <| | |_| | |\  |
 |_|   \____|_|\_\_|\____|_| \_|
fiber-grpc-gateway generator (fgwgen)
`

const loggerTemplate = `package logger

import (
	"context"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type contextKey struct{}

// Init sets the global zap logger.
func Init(level string, app string, version string) (func(), error) {
	cfg := zap.NewProductionConfig()
	cfg.EncoderConfig.TimeKey = "ts"
	cfg.EncoderConfig.LevelKey = "level"
	cfg.EncoderConfig.MessageKey = "msg"
	cfg.EncoderConfig.CallerKey = "caller"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	if lvl := strings.ToLower(level); lvl != "" {
		if err := cfg.Level.UnmarshalText([]byte(lvl)); err != nil {
			cfg.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
		}
	}

	logger, err := cfg.Build()
	if err != nil {
		return nil, err
	}
	logger = logger.With(zap.String("app", app), zap.String("version", version))
	zap.ReplaceGlobals(logger)
	return func() {
		_ = logger.Sync()
	}, nil
}

// WithContext stores a logger on context.
func WithContext(ctx context.Context, logger *zap.Logger) context.Context {
	if ctx == nil || logger == nil {
		return ctx
	}
	return context.WithValue(ctx, contextKey{}, logger)
}

// FromContext returns the logger from context, or the global logger.
func FromContext(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return zap.L()
	}
	if value := ctx.Value(contextKey{}); value != nil {
		if logger, ok := value.(*zap.Logger); ok {
			return logger
		}
	}
	return zap.L()
}

// RequestFields holds metadata for request-scoped logs.
type RequestFields struct {
	RequestID string
	UserID    string
	Method    string
	TraceID   string
}

// WithRequest returns a logger enriched with request-scoped fields.
func WithRequest(ctx context.Context, fields RequestFields) *zap.Logger {
	logger := FromContext(ctx)
	if fields.RequestID != "" {
		logger = logger.With(zap.String("request_id", fields.RequestID))
	}
	if fields.UserID != "" {
		logger = logger.With(zap.String("user_id", fields.UserID))
	}
	if fields.Method != "" {
		logger = logger.With(zap.String("method", fields.Method))
	}
	if fields.TraceID != "" {
		logger = logger.With(zap.String("trace_id", fields.TraceID))
	}
	return logger
}
`

const errorsTemplate = `package errors

import (
	stderrors "errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Code represents a domain error code.
type Code string

const (
	CodeInvalidArgument   Code = "invalid_argument"
	CodeNotFound          Code = "not_found"
	CodeAlreadyExists     Code = "already_exists"
	CodePermissionDenied  Code = "permission_denied"
	CodeUnauthenticated   Code = "unauthenticated"
	CodeFailedPrecondition Code = "failed_precondition"
	CodeResourceExhausted Code = "resource_exhausted"
	CodeUnimplemented     Code = "unimplemented"
	CodeUnavailable       Code = "unavailable"
	CodeDeadlineExceeded  Code = "deadline_exceeded"
	CodeInternal          Code = "internal"
)

// Error is a typed domain error.
type Error struct {
	Code    Code
	Message string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

// New creates a new typed error.
func New(code Code, message string) error {
	return &Error{Code: code, Message: message}
}

// CodeOf extracts the domain code from an error.
func CodeOf(err error) Code {
	var typed *Error
	if stderrors.As(err, &typed) {
		return typed.Code
	}
	return CodeInternal
}

// MessageOf extracts the message from an error.
func MessageOf(err error) string {
	var typed *Error
	if stderrors.As(err, &typed) {
		return typed.Message
	}
	if err == nil {
		return ""
	}
	return err.Error()
}

// ToStatus converts domain errors to gRPC status errors.
func ToStatus(err error) error {
	if err == nil {
		return nil
	}
	code := CodeOf(err)
	message := MessageOf(err)
	switch code {
	case CodeInvalidArgument:
		return status.Error(codes.InvalidArgument, message)
	case CodeNotFound:
		return status.Error(codes.NotFound, message)
	case CodeAlreadyExists:
		return status.Error(codes.AlreadyExists, message)
	case CodePermissionDenied:
		return status.Error(codes.PermissionDenied, message)
	case CodeUnauthenticated:
		return status.Error(codes.Unauthenticated, message)
	case CodeFailedPrecondition:
		return status.Error(codes.FailedPrecondition, message)
	case CodeResourceExhausted:
		return status.Error(codes.ResourceExhausted, message)
	case CodeUnimplemented:
		return status.Error(codes.Unimplemented, message)
	case CodeUnavailable:
		return status.Error(codes.Unavailable, message)
	case CodeDeadlineExceeded:
		return status.Error(codes.DeadlineExceeded, message)
	default:
		return status.Error(codes.Internal, message)
	}
}
`

const runtimeWireTemplate = `package runtime

import (
	"{{.ModulePath}}/internal/repository/persistence"
	{{.UsecaseAlias}} "{{.ModulePath}}/{{.UsecasePkg}}"
	grpcserver "{{.ModulePath}}/{{.ServerPkg}}"
)

// BuildStore initializes the persistence store and returns a close function.
func BuildStore(dsn string) (persistence.Store, func() error, error) {
	store, err := persistence.NewSQLiteStore(dsn)
	if err != nil {
		return nil, nil, err
	}
	return store, store.Close, nil
}

// BuildGRPCDeps wires usecase dependencies for gRPC handlers.
func BuildGRPCDeps(store persistence.Store) grpcserver.Deps {
	if store == nil {
		store = persistence.NewNoopStore()
	}
	deps := grpcserver.Deps{}
	{{- range .Services}}
	deps.{{.Name}} = {{$.UsecaseAlias}}.New{{.StructName}}(store)
	{{- end}}
	return deps
}
`

const gatewayMainTemplate = `package main

import (
	"os"
	"os/signal"
	"syscall"

	"{{.ModulePath}}/internal/common/config"
	"{{.ModulePath}}/internal/common/logger"
	"{{.ModulePath}}/internal/common/observability"
	"{{.ModulePath}}/internal/transport/middleware"
	"{{.ModulePath}}/{{.HandlerPkg}}"
	"{{.ModulePath}}/internal/repository/grpcclient"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	logShutdown, err := logger.Init(cfg.LogLevel, cfg.AppName, cfg.AppVersion)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	defer logShutdown()
	if err := cfg.Validate(); err != nil {
		zap.L().Fatal("invalid config", zap.Error(err))
	}
	shutdown := observability.Init(cfg.ObservabilityEnabled())
	defer shutdown()

	app := fiber.New()
	middleware.RegisterMiddlewares(app, cfg, zap.L())
	handler, err := httpfiber.New(cfg.GRPCAddr, grpcclient.Options{
		Timeout:       cfg.GRPCTimeout,
		RetryAttempts: cfg.GRPCRetryAttempts,
		RetryBackoff:  cfg.GRPCRetryBackoff,
	})
	if err != nil {
		zap.L().Fatal("failed to init grpc client", zap.Error(err))
	}
	defer handler.Close()
	handler.Register(app)

	errCh := make(chan error, 1)
	go func() {
		zap.L().Info("gateway listening", zap.String("addr", cfg.GatewayAddr))
		errCh <- app.Listen(cfg.GatewayAddr)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			zap.L().Error("gateway error", zap.Error(err))
		}
	case <-sigCh:
		zap.L().Info("shutdown signal received")
	}

	if err := app.Shutdown(); err != nil {
		zap.L().Error("gateway shutdown error", zap.Error(err))
	}
}
`

const serverMainTemplate = `package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"{{.ModulePath}}/internal/common/config"
	"{{.ModulePath}}/internal/common/logger"
	"{{.ModulePath}}/internal/common/observability"
	{{- if .HasRPC}}
	"{{.ModulePath}}/internal/repository/persistence"
	{{.UsecaseAlias}} "{{.ModulePath}}/{{.UsecasePkg}}"
	{{- end}}
	"{{.ModulePath}}/internal/transport/middleware"
	"{{.ModulePath}}/{{.ServerPkg}}"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	cfg := config.Load()
	logShutdown, err := logger.Init(cfg.LogLevel, cfg.AppName, cfg.AppVersion)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	defer logShutdown()
	if err := cfg.Validate(); err != nil {
		zap.L().Fatal("invalid config", zap.Error(err))
	}
	shutdown := observability.Init(cfg.ObservabilityEnabled())
	defer shutdown()

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		zap.L().Fatal("failed to listen", zap.Error(err))
	}

srv := grpc.NewServer(
    grpc.StatsHandler(observability.ServerStatsHandler()),
    grpc.ChainUnaryInterceptor(
        middleware.UnaryServerRequestIDInterceptor(),
        middleware.UnaryServerLoggerInterceptor(),
        middleware.UnaryServerAuthInterceptor(cfg.AuthMode, cfg.AuthAPIKey, cfg.AuthJWTSecret, strings.Split(cfg.AuthPublicMethods, ","), strings.Split(cfg.AuthRequiredMethods, ",")),
        middleware.UnaryServerRateLimitInterceptor(cfg.RateLimitRPS, cfg.RateLimitBurst, cfg.RateLimitKeyOrder),
        observability.UnaryServerMetricsInterceptor(),
    ),
)
	healthpb.RegisterHealthServer(srv, health.NewServer())
	{{- if .HasRPC}}
	var store persistence.Store
	store, err = persistence.NewSQLiteStore(cfg.SQLiteDSN)
	if err != nil {
		zap.L().Fatal("failed to init sqlite store", zap.Error(err))
	}
	if err := store.Ping(context.Background()); err != nil {
		zap.L().Fatal("sqlite ping failed", zap.Error(err))
	}
	defer func() {
		if err := store.Close(); err != nil {
			zap.L().Error("sqlite close error", zap.Error(err))
		}
	}()
	{{- end}}
	deps := grpcserver.Deps{}
	{{- range .Services}}
	{{.VarName}} := {{$.UsecaseAlias}}.New{{.StructName}}(store)
	deps.{{.FieldName}} = {{.VarName}}
	{{- end}}
	grpcserver.Register(srv, deps)

	errCh := make(chan error, 1)
	go func() {
		zap.L().Info("grpc server listening", zap.String("addr", lis.Addr().String()))
		errCh <- srv.Serve(lis)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			zap.L().Error("grpc server error", zap.Error(err))
		}
	case <-sigCh:
		zap.L().Info("shutdown signal received")
	}

	srv.GracefulStop()
}
`

const combinedMainTemplate = `package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"{{.ModulePath}}/internal/common/config"
	"{{.ModulePath}}/internal/common/logger"
	"{{.ModulePath}}/internal/common/observability"
	{{- if .HasRPC}}
	"{{.ModulePath}}/internal/repository/persistence"
	{{.UsecaseAlias}} "{{.ModulePath}}/{{.UsecasePkg}}"
	{{- end}}
	"{{.ModulePath}}/internal/transport/middleware"
	"{{.ModulePath}}/{{.HandlerPkg}}"
	"{{.ModulePath}}/{{.ServerPkg}}"
	"{{.ModulePath}}/internal/repository/grpcclient"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	cfg := config.Load()
	logShutdown, err := logger.Init(cfg.LogLevel, cfg.AppName, cfg.AppVersion)
	if err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	defer logShutdown()
	if err := cfg.Validate(); err != nil {
		zap.L().Fatal("invalid config", zap.Error(err))
	}
	shutdown := observability.Init(cfg.ObservabilityEnabled())
	defer shutdown()

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		zap.L().Fatal("failed to listen", zap.Error(err))
	}

	grpcSrv := grpc.NewServer(
		grpc.StatsHandler(observability.ServerStatsHandler()),
		grpc.ChainUnaryInterceptor(
			middleware.UnaryServerRequestIDInterceptor(),
			middleware.UnaryServerLoggerInterceptor(),
			middleware.UnaryServerAuthInterceptor(cfg.AuthMode, cfg.AuthAPIKey, cfg.AuthJWTSecret, strings.Split(cfg.AuthPublicMethods, ","), strings.Split(cfg.AuthRequiredMethods, ",")),
			middleware.UnaryServerRateLimitInterceptor(cfg.RateLimitRPS, cfg.RateLimitBurst, cfg.RateLimitKeyOrder),
			observability.UnaryServerMetricsInterceptor(),
		),
	)
	healthpb.RegisterHealthServer(grpcSrv, health.NewServer())
	{{- if .HasRPC}}
	var store persistence.Store
	store, err = persistence.NewSQLiteStore(cfg.SQLiteDSN)
	if err != nil {
		zap.L().Fatal("failed to init sqlite store", zap.Error(err))
	}
	if err := store.Ping(context.Background()); err != nil {
		zap.L().Fatal("sqlite ping failed", zap.Error(err))
	}
	defer func() {
		if err := store.Close(); err != nil {
			zap.L().Error("sqlite close error", zap.Error(err))
		}
	}()
	{{- end}}
	deps := grpcserver.Deps{}
	{{- range .Services}}
	{{.VarName}} := {{$.UsecaseAlias}}.New{{.StructName}}(store)
	deps.{{.FieldName}} = {{.VarName}}
	{{- end}}
	grpcserver.Register(grpcSrv, deps)

	app := fiber.New()
	middleware.RegisterMiddlewares(app, cfg, zap.L())
	handler, err := httpfiber.New(cfg.GRPCAddr, grpcclient.Options{
		Timeout:       cfg.GRPCTimeout,
		RetryAttempts: cfg.GRPCRetryAttempts,
		RetryBackoff:  cfg.GRPCRetryBackoff,
	})
	if err != nil {
		zap.L().Fatal("failed to init grpc client", zap.Error(err))
	}
	defer handler.Close()
	handler.Register(app)

	errCh := make(chan error, 2)
	go func() {
		zap.L().Info("grpc server listening", zap.String("addr", lis.Addr().String()))
		errCh <- grpcSrv.Serve(lis)
	}()
	go func() {
		zap.L().Info("gateway listening", zap.String("addr", cfg.GatewayAddr))
		errCh <- app.Listen(cfg.GatewayAddr)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			zap.L().Error("server error", zap.Error(err))
		}
	case <-sigCh:
		zap.L().Info("shutdown signal received")
	}

	grpcSrv.GracefulStop()
	if err := app.Shutdown(); err != nil {
		zap.L().Error("gateway shutdown error", zap.Error(err))
	}
}
`

const gatewayHandlerTemplate = `package httpfiber

import (
	"context"
	"os"
	"strings"
	"time"
	{{if .HasRPC}}
	"fmt"
	"strconv"
	{{end}}

	"github.com/gofiber/fiber/v3"
	"{{.ModulePath}}/internal/common/logger"
	"{{.ModulePath}}/internal/repository/grpcclient"
	{{if .HasRPC}}
	pb "{{.ModulePath}}/pkg"
	{{end}}
	"go.uber.org/zap"
	{{if .HasRPC}}
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
	{{end}}
	"google.golang.org/grpc/metadata"
)

// Handler holds HTTP handlers for the gateway.
type Handler struct {
	client *grpcclient.Client
}

// New constructs the HTTP handler with a gRPC client.
func New(grpcAddr string, opts grpcclient.Options) (*Handler, error) {
	client, err := grpcclient.New(grpcAddr, opts)
	if err != nil {
		return nil, err
	}
	return &Handler{client: client}, nil
}

// Close releases underlying resources.
func (h *Handler) Close() error {
	return h.client.Close()
}

// Register wires routes to the Fiber app.
func (h *Handler) Register(app *fiber.App) {
	app.Get("/healthz", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})
	app.Get("/readyz", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := h.client.HealthCheck(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
				"error": "grpc not ready",
			})
		}
		return c.SendString("ready")
	})
	{{if .OpenAPI}}
	app.Get("/openapi.json", func(c fiber.Ctx) error {
		return serveOpenAPI(c, "api/openapi/openapi.json")
	})
	app.Get("/openapi.yaml", func(c fiber.Ctx) error {
		return serveOpenAPI(c, "api/openapi/openapi.yaml")
	})
	app.Get("/docs", func(c fiber.Ctx) error {
		return serveOpenAPI(c, "docs/redoc.html")
	})
	{{end}}
	{{if .HasRPC}}
	{{range $method := .Methods}}
	app.Post("{{$method.Route}}", func(c fiber.Ctx) error {
		ctx := contextWithLogger(c)
		if requestID := requestIDFromFiber(c); requestID != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "x-request-id", requestID)
		}
		if apiKey := c.Get("x-api-key"); apiKey != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "x-api-key", apiKey)
		}
		if auth := c.Get("authorization"); auth != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", auth)
		}
		if traceparent := c.Get("traceparent"); traceparent != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "traceparent", traceparent)
		}
		if tracestate := c.Get("tracestate"); tracestate != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "tracestate", tracestate)
		}
		if baggage := c.Get("baggage"); baggage != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "baggage", baggage)
		}
		req := &pb.{{$method.RequestType}}{}
		if body := c.Body(); len(body) > 0 {
			if err := protojson.Unmarshal(body, req); err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(errorResponse(c, "invalid_argument", "invalid json body", nil))
			}
		}
		applyParams(req, c)
		if err := validateRequest(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(errorResponse(c, "invalid_argument", err.Error(), nil))
		}
		response, err := h.client.{{$method.FuncName}}(ctx, req)
		if err != nil {
			statusCode, payload := grpcErrorToHTTP(c, err)
			return c.Status(statusCode).JSON(payload)
		}
		payload, err := protojson.MarshalOptions{EmitUnpopulated: true}.Marshal(response)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(errorResponse(c, "internal", "failed to encode response", nil))
		}
		return c.Type("json").Send(payload)
	})
	{{end}}
	{{else}}
	app.Get("{{.RoutePrefix}}/ping", func(c fiber.Ctx) error {
		ctx := contextWithLogger(c)
		if requestID := requestIDFromFiber(c); requestID != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "x-request-id", requestID)
		}
		if traceparent := c.Get("traceparent"); traceparent != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "traceparent", traceparent)
		}
		if tracestate := c.Get("tracestate"); tracestate != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "tracestate", tracestate)
		}
		if baggage := c.Get("baggage"); baggage != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "baggage", baggage)
		}
		response, err := h.client.Ping(ctx)
		if err != nil {
			return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.JSON(fiber.Map{"status": response})
	})
	{{end}}
}

func serveOpenAPI(c fiber.Ctx, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "openapi not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to read openapi",
		})
	}
	return c.Type(strings.TrimPrefix(filepathExt(path), ".")).Send(data)
}

func filepathExt(path string) string {
	if idx := strings.LastIndex(path, "."); idx != -1 {
		return path[idx:]
	}
	return ""
}

func contextWithLogger(c fiber.Ctx) context.Context {
	reqLogger := requestLogger(c)
	return logger.WithContext(context.Background(), reqLogger)
}

func requestLogger(c fiber.Ctx) *zap.Logger {
	if value := c.Locals("logger"); value != nil {
		if logger, ok := value.(*zap.Logger); ok {
			return logger
		}
	}
	requestID := requestIDFromFiber(c)
	if requestID == "" {
		return zap.L().With(
			zap.String("http.method", c.Method()),
			zap.String("http.path", c.Path()),
		)
	}
	return zap.L().With(
		zap.String("request_id", requestID),
		zap.String("http.method", c.Method()),
		zap.String("http.path", c.Path()),
	)
}

func requestIDFromFiber(c fiber.Ctx) string {
	return c.Get("x-request-id")
}

{{if .HasRPC}}
func validateRequest(req protoreflect.ProtoMessage) error {
	if req == nil {
		return fmt.Errorf("request is required")
	}
	ref := req.ProtoReflect()
	fields := ref.Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		if field.HasPresence() && !ref.Has(field) {
			return fmt.Errorf("missing field: %s", field.Name())
		}
	}
	return nil
}

func grpcErrorToHTTP(c fiber.Ctx, err error) (int, fiber.Map) {
	st, ok := status.FromError(err)
	if !ok {
		return fiber.StatusBadGateway, errorResponse(c, "bad_gateway", err.Error(), nil)
	}
	switch st.Code() {
	case codes.InvalidArgument:
		return fiber.StatusBadRequest, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.NotFound:
		return fiber.StatusNotFound, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.AlreadyExists:
		return fiber.StatusConflict, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.PermissionDenied:
		return fiber.StatusForbidden, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.Unauthenticated:
		return fiber.StatusUnauthorized, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.FailedPrecondition:
		return fiber.StatusPreconditionFailed, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.ResourceExhausted:
		return fiber.StatusTooManyRequests, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.Unimplemented:
		return fiber.StatusNotImplemented, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.Unavailable:
		return fiber.StatusServiceUnavailable, errorResponse(c, st.Code().String(), st.Message(), nil)
	case codes.DeadlineExceeded:
		return fiber.StatusGatewayTimeout, errorResponse(c, st.Code().String(), st.Message(), nil)
	default:
		return fiber.StatusBadGateway, errorResponse(c, st.Code().String(), st.Message(), nil)
	}
}

func errorResponse(c fiber.Ctx, code string, message string, details any) fiber.Map {
	requestID := c.Get("x-request-id")
	return fiber.Map{
		"error": fiber.Map{
			"code":       code,
			"message":    message,
			"details":    details,
			"request_id": requestID,
		},
	}
}

func applyParams(msg protoreflect.ProtoMessage, c fiber.Ctx) {
	params := map[string]string{}
	for key, value := range c.Queries() {
		params[normalizeKey(key)] = value
	}
	for _, name := range c.Route().Params {
		if value := c.Params(name); value != "" {
			params[normalizeKey(name)] = value
		}
	}
	if len(params) == 0 {
		return
	}

	ref := msg.ProtoReflect()
	fields := ref.Descriptor().Fields()
	for key, value := range params {
		field := fields.ByName(protoreflect.Name(key))
		if field == nil {
			field = findFieldByJSONName(fields, key)
		}
		if field == nil {
			continue
		}
		if field.IsList() {
			list := ref.Mutable(field).List()
			for _, item := range strings.Split(value, ",") {
				if parsed, ok := parseScalar(field.Kind(), field.Enum(), strings.TrimSpace(item)); ok {
					list.Append(parsed)
				}
			}
			continue
		}
		if parsed, ok := parseScalar(field.Kind(), field.Enum(), value); ok {
			ref.Set(field, parsed)
		}
	}
}

func findFieldByJSONName(fields protoreflect.FieldDescriptors, name string) protoreflect.FieldDescriptor {
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		if field.JSONName() == name {
			return field
		}
	}
	return nil
}

func normalizeKey(input string) string {
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, "-", "_")
	return input
}

func parseScalar(kind protoreflect.Kind, enum protoreflect.EnumDescriptor, value string) (protoreflect.Value, bool) {
	switch kind {
	case protoreflect.BoolKind:
		parsed, err := strconv.ParseBool(value)
		return protoreflect.ValueOfBool(parsed), err == nil
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind:
		parsed, err := strconv.ParseInt(value, 10, 32)
		return protoreflect.ValueOfInt32(int32(parsed)), err == nil
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind:
		parsed, err := strconv.ParseInt(value, 10, 64)
		return protoreflect.ValueOfInt64(parsed), err == nil
	case protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		parsed, err := strconv.ParseUint(value, 10, 32)
		return protoreflect.ValueOfUint32(uint32(parsed)), err == nil
	case protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		parsed, err := strconv.ParseUint(value, 10, 64)
		return protoreflect.ValueOfUint64(parsed), err == nil
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		parsed, err := strconv.ParseFloat(value, 64)
		return protoreflect.ValueOfFloat64(parsed), err == nil
	case protoreflect.StringKind:
		return protoreflect.ValueOfString(value), true
	case protoreflect.EnumKind:
		if enum == nil {
			return protoreflect.Value{}, false
		}
		if val := enum.Values().ByName(protoreflect.Name(value)); val != nil {
			return protoreflect.ValueOfEnum(val.Number()), true
		}
		if val := enum.Values().ByName(protoreflect.Name(strings.ToUpper(value))); val != nil {
			return protoreflect.ValueOfEnum(val.Number()), true
		}
		parsed, err := strconv.ParseInt(value, 10, 32)
		return protoreflect.ValueOfEnum(protoreflect.EnumNumber(parsed)), err == nil
	default:
		return protoreflect.Value{}, false
	}
}
{{end}}
`

const grpcClientTemplate = `package grpcclient

import (
	"context"
	"time"

	"{{.ModulePath}}/internal/common/logger"
	"{{.ModulePath}}/internal/common/observability"
	{{if .HasRPC}}
	pb "{{.ModulePath}}/pkg"
	{{end}}
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

// Options configures gRPC client behavior.
type Options struct {
	Timeout       time.Duration
	RetryAttempts int
	RetryBackoff  time.Duration
}

// Client wraps gRPC clients for the gateway.
type Client struct {
	addr string
	conn *grpc.ClientConn
	opts Options
}

// New creates a new gRPC client wrapper.
func New(addr string, opts Options) (*Client, error) {
	opts = normalizeOptions(opts)

	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(observability.ClientStatsHandler()),
		grpc.WithChainUnaryInterceptor(
			clientUnaryTimeout(opts.Timeout),
			clientUnaryLogger(),
			observability.UnaryClientMetricsInterceptor(),
		),
	)
	if err != nil {
		return nil, err
	}
	return &Client{addr: addr, conn: conn, opts: opts}, nil
}

// Addr returns the configured gRPC address.
func (c *Client) Addr() string {
	return c.addr
}

// Close releases the gRPC connection.
func (c *Client) Close() error {
	if c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

// HealthCheck checks gRPC health status.
func (c *Client) HealthCheck(ctx context.Context) error {
	_, err := withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (struct{}, error) {
		client := grpc_health_v1.NewHealthClient(c.conn)
		_, err := client.Check(ctx, &grpc_health_v1.HealthCheckRequest{})
		return struct{}{}, err
	})
	return err
}

{{if .HasRPC}}
{{range $method := .Methods}}
// {{$method.ServiceName}}/{{$method.Name}} calls the gRPC method.
func (c *Client) {{$method.FuncName}}(ctx context.Context, req *pb.{{$method.RequestType}}) (*pb.{{$method.ResponseType}}, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (*pb.{{$method.ResponseType}}, error) {
		client := pb.New{{$method.ServiceName}}Client(c.conn)
		return client.{{$method.Name}}(ctx, req)
	})
}
{{end}}
{{else}}
// Ping is a placeholder for a real gRPC client call.
func (c *Client) Ping(ctx context.Context) (string, error) {
	return withRetry(ctx, c.opts.RetryAttempts, c.opts.RetryBackoff, func(ctx context.Context) (string, error) {
		// TODO: replace with generated gRPC client call.
		_ = ctx
		return "pong", nil
	})
}
{{end}}

func withRetry[T any](ctx context.Context, attempts int, backoff time.Duration, fn func(context.Context) (T, error)) (T, error) {
	var lastErr error
	var zero T
	for i := 0; i < attempts; i++ {
		response, err := fn(ctx)
		if err == nil {
			return response, nil
		}
		lastErr = err
		time.Sleep(backoff)
		backoff = backoff * 2
	}
	return zero, lastErr
}

func normalizeOptions(opts Options) Options {
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Second
	}
	if opts.RetryAttempts <= 0 {
		opts.RetryAttempts = 2
	}
	if opts.RetryBackoff <= 0 {
		opts.RetryBackoff = 200 * time.Millisecond
	}
	return opts
}

func clientUnaryTimeout(timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		if timeout <= 0 {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		if _, ok := ctx.Deadline(); ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func clientUnaryLogger() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		requestID := ""
		if md, ok := metadata.FromOutgoingContext(ctx); ok {
			if values := md.Get("x-request-id"); len(values) > 0 {
				requestID = values[0]
			}
		}
		logger.FromContext(ctx).Info("grpc client request",
			zap.String("grpc.method", method),
			zap.Int64("grpc.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
			zap.Error(err),
		)
		return err
	}
}
`

const apiMainTemplate = `package main

import (
	"{{.ModulePath}}/internal/app"
)

func main() {
	app.RunAPI()
}
`

const grpcMainTemplate = `package main

import (
	"{{.ModulePath}}/internal/app"
)

func main() {
	app.RunGRPC()
}
`

const workerMainTemplate = `package main

import (
	"{{.ModulePath}}/internal/app"
)

func main() {
	app.RunWorker()
}
`

const appContainerTemplate = `package app

import (
	"context"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"{{.ModulePath}}/internal/common/config"
	"{{.ModulePath}}/internal/common/logger"
	"{{.ModulePath}}/internal/common/observability"
	"{{.ModulePath}}/internal/common/runtime"
	grpcclient "{{.ModulePath}}/internal/repository/grpcclient"
	{{.UsecaseAlias}} "{{.ModulePath}}/{{.UsecasePkg}}"
	"{{.ModulePath}}/{{.ServerPkg}}"
	"{{.ModulePath}}/internal/transport/middleware"
	"{{.ModulePath}}/{{.HandlerPkg}}"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type Container struct {
	Config config.Config
}

func NewContainer() (*Container, error) {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Container{Config: cfg}, nil
}

func RunAPI() {
	c, err := NewContainer()
	if err != nil {
		panic(err)
	}
	logShutdown, err := logger.Init(c.Config.LogLevel, c.Config.AppName, c.Config.AppVersion)
	if err != nil {
		panic(err)
	}
	defer logShutdown()
	obsShutdown := observability.Init(c.Config.ObservabilityEnabled())
	defer obsShutdown()

	store, closeStore, err := runtime.BuildStore(c.Config.SQLiteDSN)
	if err != nil {
		zap.L().Fatal("build store", zap.Error(err))
	}
	defer closeStore()
	deps := grpcserver.Deps{}
	{{- range .Services}}
	deps.{{.FieldName}} = {{$.UsecaseAlias}}.New{{.StructName}}(store)
	{{- end}}

	lis, err := net.Listen("tcp", c.Config.GRPCAddr)
	if err != nil {
		zap.L().Fatal("listen", zap.Error(err))
	}
	grpcSrv := grpc.NewServer(
		grpc.StatsHandler(observability.ServerStatsHandler()),
		grpc.ChainUnaryInterceptor(
			middleware.UnaryServerRequestIDInterceptor(),
			middleware.UnaryServerLoggerInterceptor(),
			middleware.UnaryServerAuthInterceptor(c.Config.AuthMode, c.Config.AuthAPIKey, c.Config.AuthJWTSecret, strings.Split(c.Config.AuthPublicMethods, ","), strings.Split(c.Config.AuthRequiredMethods, ",")),
			middleware.UnaryServerRateLimitInterceptor(c.Config.RateLimitRPS, c.Config.RateLimitBurst, c.Config.RateLimitKeyOrder),
			observability.UnaryServerMetricsInterceptor(),
		),
	)
	healthpb.RegisterHealthServer(grpcSrv, health.NewServer())
	grpcserver.Register(grpcSrv, deps)

	app := fiber.New()
	middleware.RegisterMiddlewares(app, c.Config, zap.L())
	handler, err := httpfiber.New(c.Config.GRPCAddr, grpcclient.Options{
		Timeout:       c.Config.GRPCTimeout,
		RetryAttempts: c.Config.GRPCRetryAttempts,
		RetryBackoff:  c.Config.GRPCRetryBackoff,
	})
	if err != nil {
		zap.L().Fatal("grpc client", zap.Error(err))
	}
	defer handler.Close()
	RegisterRoutes(app, handler)

	errCh := make(chan error, 2)
	go func() { errCh <- grpcSrv.Serve(lis) }()
	go func() { errCh <- app.Listen(c.Config.GatewayAddr) }()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil {
			zap.L().Error("server error", zap.Error(err))
		}
	case <-sigCh:
		zap.L().Info("shutdown signal")
	}
	grpcSrv.GracefulStop()
	_ = app.Shutdown()
}

func RunGRPC() {
	c, err := NewContainer()
	if err != nil {
		panic(err)
	}
	logShutdown, err := logger.Init(c.Config.LogLevel, c.Config.AppName, c.Config.AppVersion)
	if err != nil {
		panic(err)
	}
	defer logShutdown()
	obsShutdown := observability.Init(c.Config.ObservabilityEnabled())
	defer obsShutdown()

	store, closeStore, err := runtime.BuildStore(c.Config.SQLiteDSN)
	if err != nil {
		zap.L().Fatal("build store", zap.Error(err))
	}
	defer closeStore()
	deps := runtime.BuildGRPCDeps(store)

	lis, err := net.Listen("tcp", c.Config.GRPCAddr)
	if err != nil {
		zap.L().Fatal("listen", zap.Error(err))
	}
	srv := grpc.NewServer()
	grpcserver.Register(srv, deps)
	healthpb.RegisterHealthServer(srv, health.NewServer())

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(lis) }()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sigCh:
	case <-errCh:
	}
	srv.GracefulStop()
}

func RunWorker() {
	c, err := NewContainer()
	if err != nil {
		panic(err)
	}
	logShutdown, err := logger.Init(c.Config.LogLevel, c.Config.AppName, c.Config.AppVersion)
	if err != nil {
		panic(err)
	}
	defer logShutdown()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			zap.L().Info("worker tick")
		}
	}
}
`

const appRoutesTemplate = `package app

import (
	"github.com/gofiber/fiber/v3"
	httpfiber "{{.ModulePath}}/{{.HandlerPkg}}"
)

func RegisterRoutes(app *fiber.App, handler *httpfiber.Handler) {
	handler.Register(app)
}
`

const appRoutesServiceTemplate = `package app

// register{{.ServiceName}}Routes is generated per-service route registrar hook.
// Keep this file for service-focused route customization.
func register{{.ServiceName}}Routes() {}
`

const portInboundByServiceTemplate = `package port

{{- if .HasMethods}}
import (
	"context"
	pb "{{.ModulePath}}/pkg"
)
{{- end}}

// {{.Service.InterfaceName}} defines inbound contract for {{.Service.Name}}.
type {{.Service.InterfaceName}} interface {
{{- if .HasMethods}}
{{- range .Service.Methods}}
	{{.Name}}(ctx context.Context, req *pb.{{.RequestType}}) (*pb.{{.ResponseType}}, error)
{{- end}}
{{- else}}
	// TODO: define inbound methods.
{{- end}}
}
`

const portOutboundByServiceTemplate = `package port

import "context"

// Queue is a generic worker queue contract for {{.Service.Name}}.
type Queue interface {
	Enqueue(ctx context.Context, topic string, payload []byte) error
	Dequeue(ctx context.Context, topic string) ([]byte, error)
	Ack(ctx context.Context, topic string, payload []byte) error
	Nack(ctx context.Context, topic string, payload []byte) error
}
`

const workerProcessorTemplate = `package worker

import "context"

// Processor is a generated worker stub for {{.ServiceName}}.
type Processor struct{}

func New() *Processor { return &Processor{} }

func (p *Processor) Process(ctx context.Context) error {
	_ = ctx
	return nil
}
`

const grpcServerRegisterTemplate = `package grpcserver

{{- if .HasRPC}}
import (
	pb "{{.ModulePath}}/pkg"
	{{.UsecasePkgAlias}} "{{.ModulePath}}/{{.UsecasePkg}}"
	"google.golang.org/grpc"
)
{{- else}}
import "google.golang.org/grpc"
{{- end}}

// Deps groups gRPC server dependencies.
type Deps struct {
	{{- range .Services}}
	{{.Name}} {{$.UsecasePkgAlias}}.{{.InterfaceName}}
	{{- end}}
}

// Register registers gRPC services on the server.
func Register(server *grpc.Server, deps Deps) {
	{{- if .HasRPC}}
	{{- range .Services}}
	if deps.{{.Name}} != nil {
		pb.Register{{.Name}}Server(server, New{{.HandlerName}}(deps.{{.Name}}))
	}
	{{- end}}
	{{- else}}
	_ = deps
	{{- end}}
}
`

const grpcServerHandlerBaseTemplate = `package grpcserver

import (
	pb "{{.ModulePath}}/pkg"
	{{.UsecasePkgAlias}} "{{.ModulePath}}/{{.UsecasePkg}}"
)

// {{.HandlerName}} wires gRPC calls to usecases.
type {{.HandlerName}} struct {
	pb.Unimplemented{{.ServiceName}}Server
	usecase {{.UsecasePkgAlias}}.{{.InterfaceName}}
}

// New{{.HandlerName}} builds a gRPC handler with usecase dependencies.
func New{{.HandlerName}}(usecase {{.UsecasePkgAlias}}.{{.InterfaceName}}) *{{.HandlerName}} {
	return &{{.HandlerName}}{usecase: usecase}
}
`

const grpcServerHandlerMethodTemplate = `package grpcserver

import (
	"context"

	apperrors "{{.ModulePath}}/internal/common/errors"
	pb "{{.ModulePath}}/pkg"
)

func (s *{{.HandlerName}}) {{.MethodName}}(ctx context.Context, req *pb.{{.RequestType}}) (*pb.{{.ResponseType}}, error) {
	if err := req.Validate(); err != nil {
		return nil, apperrors.ToStatus(err)
	}
	resp, err := s.usecase.{{.MethodName}}(ctx, req)
	if err != nil {
		return nil, apperrors.ToStatus(err)
	}
	return resp, nil
}
`

const dockerGatewayTemplate = `# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/gateway ./cmd/gateway

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=builder /out/gateway /gateway
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/gateway"]
`

const dockerServerTemplate = `# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=builder /out/server /server
USER nonroot:nonroot
EXPOSE 50051
ENTRYPOINT ["/server"]
`

const dockerCombinedTemplate = `# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/combined ./cmd/combined

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=builder /out/combined /combined
USER nonroot:nonroot
EXPOSE 8080 50051
ENTRYPOINT ["/combined"]
`

const dockerIgnoreContent = `bin/
.git/
*.log
*.tmp
`

const bufConfigTemplate = `version: v1
name: buf.build/local/project
lint:
  use:
    - DEFAULT
breaking:
  use:
    - FILE
`

const bufGenTemplate = `version: v1
plugins:
  - plugin: go
    out: pkg
    opt: paths=source_relative
  - plugin: go-grpc
    out: pkg
    opt: paths=source_relative
`

const bufGenerateScript = `#!/usr/bin/env bash
set -euo pipefail

buf generate api/proto --template tools/buf.gen.yaml
`

const routesTemplate = `# Route overrides (Service.Method: /custom/path)
# CampaignService.Ping: /custom/ping
`

const openapiYAMLTemplate = `openapi: 3.0.3
info:
  title: {{.Title}}
  version: {{.Version}}
{{- if .Server}}
servers:
  - url: {{.Server}}
{{- end}}
components:
  schemas:
    Error:
      type: object
      properties:
        code:
          type: string
        message:
          type: string
        request_id:
          type: string
        details:
          type: object
paths:
{{- range .Methods}}
  {{.Route}}:
    post:
      operationId: {{.ServiceName}}_{{.Name}}
      summary: {{.ServiceName}} {{.Name}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
      responses:
        "200":
          description: OK
          content:
            application/json:
              schema:
                type: object
        "default":
          description: Error
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Error"
{{- end}}
`

const openapiJSONTemplate = `{
  "openapi": "3.0.3",
  "info": {
    "title": "{{.Title}}",
    "version": "{{.Version}}"
  }{{if .Server}},
  "servers": [
    {"url": "{{.Server}}"}
  ]{{end}},
  "components": {
    "schemas": {
      "Error": {
        "type": "object",
        "properties": {
          "code": {"type": "string"},
          "message": {"type": "string"},
          "request_id": {"type": "string"},
          "details": {"type": "object"}
        }
      }
    }
  },
  "paths": {
    {{- $total := len .Methods -}}
    {{- range $index, $method := .Methods}}
    "{{$method.Route}}": {
      "post": {
        "operationId": "{{$method.ServiceName}}_{{$method.Name}}",
        "summary": "{{$method.ServiceName}} {{$method.Name}}",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object"
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object"
                }
              }
            }
          }
        }
      }
    }{{if lt $index (sub1 $total)}},{{end}}
    {{- end}}
  }
}
`

const lintProtoScript = `#!/usr/bin/env bash
set -euo pipefail

buf lint api/proto
if [ -z "${BUF_BREAKING_REF:-}" ] && [ -d .git ]; then
  BUF_BREAKING_REF=".git#branch=main"
fi
if [ -n "${BUF_BREAKING_REF:-}" ]; then
  buf breaking api/proto --against "${BUF_BREAKING_REF}"
fi
`

const lintScript = `#!/usr/bin/env bash
set -euo pipefail

fmt_out=$(gofmt -l .)
if [ -n "$fmt_out" ]; then
  echo "gofmt issues:"
  echo "$fmt_out"
  exit 1
fi

go vet ./...
`

const formatScript = `#!/usr/bin/env bash
set -euo pipefail

gofmt -w .
`

const ciScript = `#!/usr/bin/env bash
set -euo pipefail

./tools/lint.sh
if command -v buf >/dev/null 2>&1; then
  ./tools/lint-proto.sh
fi
go test ./...
`

const smokeScript = `#!/usr/bin/env bash
set -euo pipefail

GATEWAY_URL="${GATEWAY_URL:-http://localhost:8080}"

echo "healthz..."
curl -fsS "${GATEWAY_URL}/healthz" >/dev/null

echo "readyz..."
curl -fsS "${GATEWAY_URL}/readyz" >/dev/null

if curl -fsS "${GATEWAY_URL}/openapi.json" >/dev/null 2>&1; then
  echo "openapi.json OK"
else
  echo "openapi.json not available (skipped)"
fi
`

const httpMiddlewareTemplate = `package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"{{.ModulePath}}/internal/common/config"
	"{{.ModulePath}}/internal/common/logger"
	"{{.ModulePath}}/internal/common/observability"
	monitorMiddleware "github.com/gofiber/contrib/v3/monitor"
	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/etag"
	fiberRecover "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/timeout"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

// Recover shields the server from panics.
func Recover() fiber.Handler {
	return func(c fiber.Ctx) error {
		defer func() {
			if rec := recover(); rec != nil {
				requestLogger(c).Error("panic recovered", zap.Any("recover", rec))
				_ = c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "internal server error",
				})
			}
		}()
		return c.Next()
	}
}

// RegisterMiddlewares wires common HTTP middleware in order.
func RegisterMiddlewares(app *fiber.App, cfg config.Config, zlog *zap.Logger) {
	// Ensure request ID exists.
	app.Use(requestid.New())
	// Fiber recover (panic safety).
	app.Use(fiberRecover.New())
	// Attach request-scoped logger + request ID.
	app.Use(RequestID())
	// JSON error recovery with logging.
	app.Use(Recover())

	skipStreaming := func(c fiber.Ctx) bool {
		path := c.Path()
		if path == "/metrics" || path == "/monitor" {
			return true
		}
		if strings.Contains(path, "/stream") || strings.Contains(path, "/login-stream") || strings.Contains(path, "/storage/upload") {
			return true
		}
		return false
	}

	// Response compression (skip streaming endpoints).
	app.Use(compress.New(compress.Config{
		Next: skipStreaming,
	}))
	// ETag for caching (skip streaming endpoints).
	app.Use(etag.New(etag.Config{
		Next: skipStreaming,
	}))
	if zlog != nil {
		// Zap HTTP logging (Fiber contrib).
		app.Use(zapMiddleware.New(zapMiddleware.Config{
			Logger: zlog,
		}))
	}

	allowedOrigins := splitComma(cfg.CORSAllowOrigins)
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"*"}
	}
	allowCredentials := !slices.Contains(allowedOrigins, "*")
	// CORS policy (from config).
	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-API-Key", "X-Support-Session", "Traceparent", "Tracestate", "Baggage"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowCredentials: allowCredentials,
	}))
	// Auth guard.
	app.Use(Auth(cfg.AuthMode, cfg.AuthAPIKey, cfg.AuthJWTSecret, splitComma(cfg.AuthPublicPaths), splitComma(cfg.AuthRequiredPaths)))
	// Rate limiting.
	app.Use(RateLimit(cfg.RateLimitRPS, cfg.RateLimitBurst, cfg.RateLimitKeyOrder))

	if cfg.EnableCSRF {
		trustedOrigins := allowedOrigins
		if len(trustedOrigins) == 1 && trustedOrigins[0] == "*" {
			trustedOrigins = nil
		}
		// CSRF protection for browser flows.
		app.Use(csrf.New(csrf.Config{
			Next: func(c fiber.Ctx) bool {
				if strings.TrimSpace(c.Get("Authorization")) != "" {
					return true
				}
				if strings.TrimSpace(c.Get("X-API-Key")) != "" {
					return true
				}
				if strings.TrimSpace(c.Query("access_token")) != "" {
					return true
				}
				if strings.Contains(c.Path(), "/stream") || strings.Contains(c.Path(), "/login-stream") {
					return true
				}
				return false
			},
			CookieSecure:   cfg.CookieSecure,
			CookieSameSite: cfg.CookieSameSite,
			CookieHTTPOnly: true,
			TrustedOrigins: trustedOrigins,
		}))
	}

	if cfg.ObservabilityEnabled() {
		// OpenTelemetry metrics/tracing middleware when enabled.
		app.Use(OpenTelemetry())
	}
	// Request logging with zap.
	app.Use(RequestLogger(zlog))
	// Response envelope stub for consistent responses.
	app.Use(ResponseEnvelope())
	// Prometheus metrics stub.
	app.Use(Prometheus())

	// Prometheus scrape endpoint.
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
	// Fiber monitor endpoint.
	app.Get("/monitor", monitorMiddleware.New())

	if cfg.RequestTimeoutSec > 0 {
		// Timeout guard for non-streaming routes.
		app.Use(timeout.New(func(c fiber.Ctx) error {
			return c.Next()
		}, timeout.Config{
			Timeout: time.Duration(cfg.RequestTimeoutSec) * time.Second,
			Next:    skipStreaming,
		}))
	}
}

// RequestID ensures every request has a request ID.
func RequestID() fiber.Handler {
	return func(c fiber.Ctx) error {
		requestID := c.Get("x-request-id")
		if requestID == "" {
			requestID = newRequestID()
			c.Set("x-request-id", requestID)
		}
		c.Locals("request_id", requestID)
		reqLogger := logger.WithRequest(c.Context(), logger.RequestFields{
			RequestID: requestID,
			UserID:    c.Get("x-user-id"),
			Method:    c.Method(),
			TraceID:   c.Get("traceparent"),
		})
		c.Locals("logger", reqLogger)
		return c.Next()
	}
}

// Logger logs basic request information.
func Logger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		requestID := requestIDFromLocals(c)
		reqLogger := requestLogger(c)
		status := c.Response().StatusCode()
		reqLogger.Info("http request",
			zap.String("http.method", c.Method()),
			zap.String("http.path", c.Path()),
			zap.Int("http.status_code", status),
			zap.Int64("http.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
		)
		return err
	}
}

// RequestLogger logs HTTP requests using the provided logger.
func RequestLogger(zlog *zap.Logger) fiber.Handler {
	if zlog == nil {
		return Logger()
	}
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		requestID := requestIDFromLocals(c)
		status := c.Response().StatusCode()
		zlog.Info("http request",
			zap.String("http.method", c.Method()),
			zap.String("http.path", c.Path()),
			zap.Int("http.status_code", status),
			zap.Int64("http.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
		)
		return err
	}
}

// ResponseEnvelope is a placeholder for response shaping.
func ResponseEnvelope() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// Prometheus is a placeholder for metrics middleware.
func Prometheus() fiber.Handler {
	return func(c fiber.Ctx) error {
		return c.Next()
	}
}

// OpenTelemetry wires the otel middleware when enabled by caller.
func OpenTelemetry() fiber.Handler {
	return observability.HTTPMetricsMiddleware()
}

// CORS applies a minimal CORS policy.
func CORS(allowedOrigins []string) fiber.Handler {
	allowed := normalizeOrigins(allowedOrigins)
	allowAll := len(allowed) == 0
	for _, origin := range allowed {
		if origin == "*" {
			allowAll = true
			break
		}
	}
	return func(c fiber.Ctx) error {
		origin := c.Get("Origin")
		if origin != "" {
			if allowAll || containsOrigin(allowed, origin) {
				c.Set("Access-Control-Allow-Origin", origin)
				c.Set("Vary", "Origin")
			}
			c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
			c.Set("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Request-Id,Traceparent,Tracestate,Baggage")
			c.Set("Access-Control-Allow-Credentials", "true")
		}
		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}

// RateLimit limits incoming HTTP requests.
func RateLimit(rps float64, burst int, keyOrder string) fiber.Handler {
	limiter := newKeyedLimiter(rps, burst)
	if limiter == nil {
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	}
	return func(c fiber.Ctx) error {
		key := rateLimitKey(c, keyOrder)
		if !limiter.allow(key) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded",
			})
		}
		return c.Next()
	}
}

// Auth enforces API key or JWT validation.
func Auth(mode, apiKey, jwtSecret string, publicPaths []string, requiredPaths []string) fiber.Handler {
	public := normalizeOrigins(publicPaths)
	required := normalizeOrigins(requiredPaths)
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "none":
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	case "apikey":
		return func(c fiber.Ctx) error {
			if !requiresAuthPath(public, required, c.Path()) {
				return c.Next()
			}
			if apiKey == "" {
				return unauthorized(c)
			}
			if c.Get("x-api-key") != apiKey {
				return unauthorized(c)
			}
			return c.Next()
		}
	case "jwt":
		return func(c fiber.Ctx) error {
			if !requiresAuthPath(public, required, c.Path()) {
				return c.Next()
			}
			token := strings.TrimSpace(c.Get("authorization"))
			token = strings.TrimPrefix(token, "Bearer ")
			token = strings.TrimPrefix(token, "bearer ")
			if token == "" || jwtSecret == "" || !validateJWT(token, jwtSecret) {
				return unauthorized(c)
			}
			return c.Next()
		}
	default:
		return func(c fiber.Ctx) error {
			return c.Next()
		}
	}
}

func normalizeOrigins(origins []string) []string {
	out := make([]string, 0, len(origins))
	for _, origin := range origins {
		value := strings.TrimSpace(origin)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func containsOrigin(origins []string, origin string) bool {
	for _, value := range origins {
		if value == origin {
			return true
		}
	}
	return false
}

func newRequestID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "req-" + time.Now().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(buf[:])
}

func unauthorized(c fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "unauthorized",
	})
}

func isPublicPath(paths []string, current string) bool {
	if current == "" {
		return false
	}
	for _, path := range paths {
		if path == current {
			return true
		}
	}
	return false
}

func requiresAuthPath(public []string, required []string, current string) bool {
	if len(required) > 0 {
		return isPublicPath(required, current)
	}
	return !isPublicPath(public, current)
}

func rateLimitKey(c fiber.Ctx, order string) string {
	keys := splitComma(order)
	if len(keys) == 0 {
		keys = []string{"x-api-key", "authorization", "ip"}
	}
	for _, key := range keys {
		switch strings.ToLower(key) {
		case "x-api-key", "api-key", "apikey":
			if apiKey := c.Get("x-api-key"); apiKey != "" {
				return "apikey:" + apiKey
			}
		case "authorization", "auth":
			if auth := c.Get("authorization"); auth != "" {
				return "auth:" + auth
			}
		case "ip":
			return "ip:" + c.IP()
		}
	}
	return "ip:" + c.IP()
}

func requestIDFromLocals(c fiber.Ctx) string {
	if value := c.Locals("request_id"); value != nil {
		if id, ok := value.(string); ok {
			return id
		}
	}
	return ""
}

func requestLogger(c fiber.Ctx) *zap.Logger {
	if value := c.Locals("logger"); value != nil {
		if logger, ok := value.(*zap.Logger); ok {
			return logger
		}
	}
	return zap.L()
}

func splitComma(input string) []string {
	var out []string
	for _, item := range strings.Split(input, ",") {
		value := strings.TrimSpace(item)
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}
`

const grpcMiddlewareTemplate = `package middleware

import (
	"context"
	"strings"
	"time"

	"{{.ModulePath}}/internal/common/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type requestIDKey struct{}

// UnaryServerRequestIDInterceptor ensures request IDs are available on context.
func UnaryServerRequestIDInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		requestID := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if values := md.Get("x-request-id"); len(values) > 0 {
				requestID = values[0]
			}
		}
		if requestID == "" {
			requestID = "grpc-" + time.Now().Format("20060102150405.000000000")
		}
		reqLogger := logger.WithRequest(ctx, logger.RequestFields{
			RequestID: requestID,
			UserID:    getMetadataValue(ctx, "x-user-id"),
			Method:    info.FullMethod,
			TraceID:   getMetadataValue(ctx, "traceparent"),
		}).With(zap.String("grpc.method", info.FullMethod))
		ctx = logger.WithContext(ctx, reqLogger)
		ctx = context.WithValue(ctx, requestIDKey{}, requestID)
		return handler(ctx, req)
	}
}

// UnaryServerLoggerInterceptor logs gRPC requests.
func UnaryServerLoggerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		code := status.Code(err)
		requestID := RequestIDFromContext(ctx)
		logger.FromContext(ctx).Info("grpc request",
			zap.String("grpc.method", info.FullMethod),
			zap.String("grpc.code", code.String()),
			zap.Int64("grpc.duration_ms", time.Since(start).Milliseconds()),
			zap.String("request_id", requestID),
			zap.Error(err),
		)
		return resp, err
	}
}

// UnaryServerAuthInterceptor enforces API key or JWT authentication.
func UnaryServerAuthInterceptor(mode, apiKey, jwtSecret string, publicMethods []string, requiredMethods []string) grpc.UnaryServerInterceptor {
	public := normalizeOrigins(publicMethods)
	required := normalizeOrigins(requiredMethods)
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "none":
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}
	case "apikey":
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			if !requiresAuthMethod(public, required, info.FullMethod) {
				return handler(ctx, req)
			}
			if apiKey == "" || getMetadataValue(ctx, "x-api-key") != apiKey {
				return nil, status.Error(codes.Unauthenticated, "unauthorized")
			}
			return handler(ctx, req)
		}
	case "jwt":
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			if !requiresAuthMethod(public, required, info.FullMethod) {
				return handler(ctx, req)
			}
			token := strings.TrimSpace(getMetadataValue(ctx, "authorization"))
			token = strings.TrimPrefix(token, "Bearer ")
			token = strings.TrimPrefix(token, "bearer ")
			if token == "" || jwtSecret == "" || !validateJWT(token, jwtSecret) {
				return nil, status.Error(codes.Unauthenticated, "unauthorized")
			}
			return handler(ctx, req)
		}
	default:
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}
	}
}

// UnaryServerRateLimitInterceptor limits gRPC requests.
func UnaryServerRateLimitInterceptor(rps float64, burst int, keyOrder string) grpc.UnaryServerInterceptor {
	limiter := newKeyedLimiter(rps, burst)
	if limiter == nil {
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}
	}
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if !limiter.allow(rateLimitKeyFromContext(ctx, keyOrder)) {
			return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
		}
		return handler(ctx, req)
	}
}

// RequestIDFromContext returns request ID from context.
func RequestIDFromContext(ctx context.Context) string {
	if value := ctx.Value(requestIDKey{}); value != nil {
		if id, ok := value.(string); ok {
			return id
		}
	}
	return ""
}

func getMetadataValue(ctx context.Context, key string) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get(key); len(values) > 0 {
			return values[0]
		}
	}
	return ""
}

func isPublicMethod(methods []string, current string) bool {
	if current == "" {
		return false
	}
	for _, method := range methods {
		if method == current {
			return true
		}
	}
	return false
}

func requiresAuthMethod(public []string, required []string, current string) bool {
	if len(required) > 0 {
		return isPublicMethod(required, current)
	}
	return !isPublicMethod(public, current)
}

func rateLimitKeyFromContext(ctx context.Context, order string) string {
	keys := splitComma(order)
	if len(keys) == 0 {
		keys = []string{"x-api-key", "authorization", "global"}
	}
	for _, key := range keys {
		switch strings.ToLower(key) {
		case "x-api-key", "api-key", "apikey":
			if apiKey := getMetadataValue(ctx, "x-api-key"); apiKey != "" {
				return "apikey:" + apiKey
			}
		case "authorization", "auth":
			if auth := getMetadataValue(ctx, "authorization"); auth != "" {
				return "auth:" + auth
			}
		case "global":
			return "global"
		}
	}
	return "global"
}
`

const middlewareCommonTemplate = `package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

type limiter struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func newLimiter(rate float64, burst int) *limiter {
	if rate <= 0 || burst <= 0 {
		return nil
	}
	return &limiter{
		rate:   rate,
		burst: float64(burst),
		tokens: float64(burst),
		last:   time.Now(),
	}
}

func (l *limiter) allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(l.last).Seconds()
	l.last = now
	l.tokens += elapsed * l.rate
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	if l.tokens < 1 {
		return false
	}
	l.tokens -= 1
	return true
}

type keyedLimiter struct {
	mu       sync.Mutex
	rate     float64
	burst    int
	entries  map[string]*limiter
	lastSeen map[string]time.Time
}

func newKeyedLimiter(rate float64, burst int) *keyedLimiter {
	if rate <= 0 || burst <= 0 {
		return nil
	}
	return &keyedLimiter{
		rate:     rate,
		burst:    burst,
		entries:  make(map[string]*limiter),
		lastSeen: make(map[string]time.Time),
	}
}

func (k *keyedLimiter) allow(key string) bool {
	if key == "" {
		key = "global"
	}
	now := time.Now()
	k.mu.Lock()
	lim := k.entries[key]
	if lim == nil {
		lim = newLimiter(k.rate, k.burst)
		k.entries[key] = lim
	}
	k.lastSeen[key] = now
	// Cleanup occasionally
	for kKey, seen := range k.lastSeen {
		if now.Sub(seen) > 10*time.Minute {
			delete(k.lastSeen, kKey)
			delete(k.entries, kKey)
		}
	}
	k.mu.Unlock()
	return lim.allow()
}

func validateJWT(token string, secret string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	var header map[string]any
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return false
	}
	if alg, ok := header["alg"].(string); ok && alg != "HS256" {
		return false
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expected := mac.Sum(nil)
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	if !hmac.Equal(sig, expected) {
		return false
	}
	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var payload map[string]any
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return false
	}
	if expRaw, ok := payload["exp"]; ok {
		switch value := expRaw.(type) {
		case float64:
			if time.Unix(int64(value), 0).Before(time.Now()) {
				return false
			}
		case json.Number:
			if exp, err := value.Int64(); err == nil {
				if time.Unix(exp, 0).Before(time.Now()) {
					return false
				}
			}
		}
	}
	return true
}
`

const ciWorkflowTemplate = `name: CI
on:
  push:
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
      - uses: bufbuild/buf-setup-action@v1
      - run: ./tools/ci.sh
`

const jenkinsfileTemplate = `pipeline {
  agent any
  stages {
    stage('Setup') {
      steps {
        sh 'go version'
      }
    }
    stage('Generate') {
      steps {
        sh 'if command -v buf >/dev/null 2>&1; then make generate; fi'
      }
    }
    stage('Lint') {
      steps {
        sh 'make lint'
      }
    }
    stage('Test') {
      steps {
        sh 'go test ./...'
      }
    }
  }
}
`

const observabilityTemplate = `package observability

import (
	"context"
	"os"
	"strings"

	"go.uber.org/zap"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
)

// Init initializes a tracer and meter provider. Returns a shutdown function.
func Init(enabled bool) func() {
	if !enabled {
		return func() {}
	}

	res := resource.Empty()
	tp := trace.NewTracerProvider(trace.WithResource(res))
	mp := metric.NewMeterProvider(metric.WithResource(res))

	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint != "" {
		ctx := context.Background()
		insecure := parseBoolEnv("OTEL_EXPORTER_OTLP_INSECURE", true)
		traceOpts := []otlptracegrpc.Option{otlptracegrpc.WithEndpoint(endpoint)}
		metricOpts := []otlpmetricgrpc.Option{otlpmetricgrpc.WithEndpoint(endpoint)}
		if insecure {
			traceOpts = append(traceOpts, otlptracegrpc.WithInsecure())
			metricOpts = append(metricOpts, otlpmetricgrpc.WithInsecure())
		}

		traceExp, err := otlptracegrpc.New(ctx, traceOpts...)
		if err != nil {
			zap.L().Error("otel trace exporter error", zap.Error(err))
		} else {
			tp = trace.NewTracerProvider(
				trace.WithResource(res),
				trace.WithBatcher(traceExp),
			)
		}

		metricExp, err := otlpmetricgrpc.New(ctx, metricOpts...)
		if err != nil {
			zap.L().Error("otel metric exporter error", zap.Error(err))
		} else {
			mp = metric.NewMeterProvider(
				metric.WithResource(res),
				metric.WithReader(metric.NewPeriodicReader(metricExp)),
			)
		}
	}

	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)

	return func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			zap.L().Error("otel shutdown error", zap.Error(err))
		}
		if err := mp.Shutdown(context.Background()); err != nil {
			zap.L().Error("otel metrics shutdown error", zap.Error(err))
		}
	}
}

func parseBoolEnv(key string, fallback bool) bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes" || value == "y"
}
`

const observabilityGRPCTemplate = `package observability

import (
	"google.golang.org/grpc/stats"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
)

// ClientStatsHandler returns an OpenTelemetry stats handler for gRPC clients.
func ClientStatsHandler() stats.Handler {
	return otelgrpc.NewClientHandler()
}

// ServerStatsHandler returns an OpenTelemetry stats handler for gRPC servers.
func ServerStatsHandler() stats.Handler {
	return otelgrpc.NewServerHandler()
}
`

const observabilityMetricsTemplate = `package observability

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var (
	meter             = otel.Meter("fiber-gateway")
	httpRequests      metric.Int64Counter
	httpLatencyMs     metric.Float64Histogram
	grpcClientCalls   metric.Int64Counter
	grpcClientLatency metric.Float64Histogram
	grpcServerCalls   metric.Int64Counter
	grpcServerLatency metric.Float64Histogram
)

func init() {
	var err error
	httpRequests, err = meter.Int64Counter("http.server.requests")
	if err != nil {
		return
	}
	httpLatencyMs, err = meter.Float64Histogram("http.server.latency_ms")
	if err != nil {
		return
	}
	grpcClientCalls, err = meter.Int64Counter("grpc.client.calls")
	if err != nil {
		return
	}
	grpcClientLatency, err = meter.Float64Histogram("grpc.client.latency_ms")
	if err != nil {
		return
	}
	grpcServerCalls, err = meter.Int64Counter("grpc.server.calls")
	if err != nil {
		return
	}
	grpcServerLatency, err = meter.Float64Histogram("grpc.server.latency_ms")
	if err != nil {
		return
	}
}

// HTTPMetricsMiddleware records basic HTTP metrics for Fiber handlers.
func HTTPMetricsMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		latency := time.Since(start).Seconds() * 1000
		attrs := []attribute.KeyValue{
			attribute.String("http.method", c.Method()),
			attribute.String("http.route", c.Path()),
			attribute.Int("http.status_code", c.Response().StatusCode()),
		}
		httpRequests.Add(c.Context(), 1, metric.WithAttributes(attrs...))
		httpLatencyMs.Record(c.Context(), latency, metric.WithAttributes(attrs...))
		return err
	}
}

// UnaryClientMetricsInterceptor records gRPC client metrics.
func UnaryClientMetricsInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		code := status.Code(err).String()
		latency := time.Since(start).Seconds() * 1000
		attrs := []attribute.KeyValue{
			attribute.String("grpc.method", method),
			attribute.String("grpc.code", code),
		}
		grpcClientCalls.Add(ctx, 1, metric.WithAttributes(attrs...))
		grpcClientLatency.Record(ctx, latency, metric.WithAttributes(attrs...))
		return err
	}
}

// UnaryServerMetricsInterceptor records gRPC server metrics.
func UnaryServerMetricsInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		code := status.Code(err).String()
		latency := time.Since(start).Seconds() * 1000
		attrs := []attribute.KeyValue{
			attribute.String("grpc.method", info.FullMethod),
			attribute.String("grpc.code", code),
		}
		grpcServerCalls.Add(ctx, 1, metric.WithAttributes(attrs...))
		grpcServerLatency.Record(ctx, latency, metric.WithAttributes(attrs...))
		return resp, err
	}
}
`

const baseGatewayDeployTemplate = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.Name}}-gateway
  labels:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: gateway
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: {{.Name}}
      app.kubernetes.io/component: gateway
  template:
    metadata:
      labels:
        app.kubernetes.io/name: {{.Name}}
        app.kubernetes.io/component: gateway
    spec:
      containers:
        - name: gateway
          image: {{.Name}}-gateway:latest
          ports:
            - containerPort: 8080
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "512Mi"
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
          readinessProbe:
            httpGet:
              path: /readyz
              port: 8080
          envFrom:
            - configMapRef:
                name: {{.Name}}-config
            - secretRef:
                name: {{.Name}}-secret
`

const baseGatewayServiceTemplate = `apiVersion: v1
kind: Service
metadata:
  name: {{.Name}}-gateway
  labels:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: gateway
spec:
  type: ClusterIP
  selector:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: gateway
  ports:
    - name: http
      port: 80
      targetPort: 8080
`

const baseServerDeployTemplate = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.Name}}-server
  labels:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: server
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: {{.Name}}
      app.kubernetes.io/component: server
  template:
    metadata:
      labels:
        app.kubernetes.io/name: {{.Name}}
        app.kubernetes.io/component: server
    spec:
      containers:
        - name: server
          image: {{.Name}}-server:latest
          ports:
            - containerPort: 50051
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "512Mi"
          livenessProbe:
            exec:
              command: ["/bin/grpc_health_probe", "-addr=:50051"]
          readinessProbe:
            exec:
              command: ["/bin/grpc_health_probe", "-addr=:50051"]
          envFrom:
            - configMapRef:
                name: {{.Name}}-config
            - secretRef:
                name: {{.Name}}-secret
`

const baseServerServiceTemplate = `apiVersion: v1
kind: Service
metadata:
  name: {{.Name}}-server
  labels:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: server
spec:
  type: ClusterIP
  selector:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: server
  ports:
    - name: grpc
      port: 50051
      targetPort: 50051
`

const baseCombinedDeployTemplate = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.Name}}-combined
  labels:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: combined
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/name: {{.Name}}
      app.kubernetes.io/component: combined
  template:
    metadata:
      labels:
        app.kubernetes.io/name: {{.Name}}
        app.kubernetes.io/component: combined
    spec:
      containers:
        - name: combined
          image: {{.Name}}-combined:latest
          ports:
            - containerPort: 8080
            - containerPort: 50051
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "512Mi"
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8080
          readinessProbe:
            httpGet:
              path: /readyz
              port: 8080
          envFrom:
            - configMapRef:
                name: {{.Name}}-config
            - secretRef:
                name: {{.Name}}-secret
`

const baseCombinedServiceTemplate = `apiVersion: v1
kind: Service
metadata:
  name: {{.Name}}-combined
  labels:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: combined
spec:
  type: ClusterIP
  selector:
    app.kubernetes.io/name: {{.Name}}
    app.kubernetes.io/component: combined
  ports:
    - name: http
      port: 80
      targetPort: 8080
    - name: grpc
      port: 50051
      targetPort: 50051
`

const baseConfigMapTemplate = `apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.Name}}-config
  labels:
    app.kubernetes.io/name: {{.Name}}

data:
  GATEWAY_ADDR: ":8080"
  GRPC_ADDR: ":50051"
`

const baseSecretTemplate = `apiVersion: v1
kind: Secret
metadata:
  name: {{.Name}}-secret
  labels:
    app.kubernetes.io/name: {{.Name}}
stringData:
  EXAMPLE_SECRET: "replace-me"
`

const baseKustomizationTemplate = `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - gateway-deploy.yaml
  - gateway-svc.yaml
  - server-deploy.yaml
  - server-svc.yaml
  {{- if .IncludeCombined}}
  - combined-deploy.yaml
  - combined-svc.yaml
  {{- end}}
  - configmap.yaml
  - secret.yaml
`

const overlayDevKustomizationTemplate = `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - ../../base
patchesStrategicMerge:
  - patch-env.yaml
`

const overlayDevPatchTemplate = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.Name}}-gateway
spec:
  selector:
    matchLabels:
      app: {{.Name}}-gateway
      component: gateway
  template:
    spec:
      containers:
        - name: gateway
          env:
            - name: LOG_LEVEL
              value: "debug"
`

const overlayProdKustomizationTemplate = `apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - ../../base
patchesStrategicMerge:
  - patch-resources.yaml
`

const overlayProdPatchTemplate = `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.Name}}-gateway
spec:
  selector:
    matchLabels:
      app: {{.Name}}-gateway
      component: gateway
  template:
    spec:
      containers:
        - name: gateway
          resources:
            requests:
              cpu: "100m"
              memory: "128Mi"
            limits:
              cpu: "500m"
              memory: "512Mi"
`
