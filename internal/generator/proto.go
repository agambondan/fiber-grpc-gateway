package generator

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// ProtoMeta captures minimal metadata from proto files.
type ProtoMeta struct {
	Package        string
	Services       []ServiceMeta
	PrimaryService string
	PrimaryRPC     RPCMethod
	GoPackage      string
	RoutePrefix    string
	ServicePrefix  map[string]string
}

// ServiceMeta groups RPC methods by service.
type ServiceMeta struct {
	Name    string
	Methods []RPCMethod
}

// RPCMethod captures a gRPC method signature.
type RPCMethod struct {
	Name         string
	RequestType  string
	ResponseType string
}

var (
	packageRe       = regexp.MustCompile(`^\s*package\s+([a-zA-Z0-9_.]+)\s*;`)
	serviceRe       = regexp.MustCompile(`^\s*service\s+([a-zA-Z0-9_]+)\s*\{`)
	rpcRe           = regexp.MustCompile(`^\s*rpc\s+([a-zA-Z0-9_]+)\s*\(\s*([a-zA-Z0-9_.]+)\s*\)\s*returns\s*\(\s*([a-zA-Z0-9_.]+)\s*\)\s*;`)
	goPackageRe     = regexp.MustCompile(`^\s*option\s+go_package\s*=\s*"([^"]+)"\s*;`)
	routePrefixRe   = regexp.MustCompile(`^\s*option\s+gateway_route_prefix\s*=\s*"([^"]+)"\s*;`)
	servicePrefixRe = regexp.MustCompile(`^\s*option\s+gateway_service_prefix\s*=\s*"([^"]+)"\s*;`)
)

// ParseProtoFiles extracts package and service names from proto files.
func ParseProtoFiles(files []string) (ProtoMeta, error) {
	var meta ProtoMeta
	seenServices := map[string]struct{}{}

	for _, file := range files {
		if err := parseProtoFile(file, &meta, seenServices); err != nil {
			return ProtoMeta{}, err
		}
	}

	if meta.Package == "" {
		meta.Package = "service"
	}
	return meta, nil
}

func parseProtoFile(path string, meta *ProtoMeta, seenServices map[string]struct{}) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open proto: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	currentService := ""
	for scanner.Scan() {
		line := scanner.Text()
		if meta.Package == "" {
			if match := packageRe.FindStringSubmatch(line); len(match) == 2 {
				meta.Package = match[1]
				continue
			}
		}
		if meta.GoPackage == "" {
			if match := goPackageRe.FindStringSubmatch(line); len(match) == 2 {
				meta.GoPackage = match[1]
				continue
			}
		}
		if meta.RoutePrefix == "" {
			if match := routePrefixRe.FindStringSubmatch(line); len(match) == 2 {
				meta.RoutePrefix = match[1]
				continue
			}
		}
		if meta.ServicePrefix == nil {
			if match := servicePrefixRe.FindStringSubmatch(line); len(match) == 2 {
				meta.ServicePrefix = parseServicePrefixOption(match[1])
				continue
			}
		}
		if match := serviceRe.FindStringSubmatch(line); len(match) == 2 {
			name := match[1]
			currentService = name
			if _, ok := seenServices[name]; ok {
				continue
			}
			seenServices[name] = struct{}{}
			meta.Services = append(meta.Services, ServiceMeta{Name: name})
			if meta.PrimaryService == "" {
				meta.PrimaryService = name
			}
			continue
		}
		if currentService != "" {
			if match := rpcRe.FindStringSubmatch(line); len(match) == 4 {
				method := RPCMethod{
					Name:         match[1],
					RequestType:  normalizeRPCType(match[2]),
					ResponseType: normalizeRPCType(match[3]),
				}
				if meta.PrimaryRPC.Name == "" {
					meta.PrimaryRPC = method
				}
				for i := range meta.Services {
					if meta.Services[i].Name == currentService {
						meta.Services[i].Methods = append(meta.Services[i].Methods, method)
						break
					}
				}
			}
		}
		if strings.Contains(line, "}") {
			currentService = ""
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan proto: %w", err)
	}
	return nil
}

func normalizeRPCType(raw string) string {
	if raw == "" {
		return raw
	}
	parts := strings.Split(raw, ".")
	return parts[len(parts)-1]
}

func parseServicePrefixOption(value string) map[string]string {
	out := map[string]string{}
	parts := strings.Split(value, ",")
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		pair := strings.SplitN(item, "=", 2)
		if len(pair) != 2 {
			continue
		}
		service := strings.TrimSpace(pair[0])
		prefix := strings.TrimSpace(pair[1])
		if service == "" || prefix == "" {
			continue
		}
		out[service] = prefix
	}
	return out
}
