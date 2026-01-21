package httpfiber

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"example.com/hexagonal/calculator/internal/common/logger"
	"example.com/hexagonal/calculator/internal/repository/grpcclient"
	pb "example.com/hexagonal/calculator/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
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
	app.Get("/openapi.json", func(c fiber.Ctx) error {
		return serveOpenAPI(c, "api/openapi/openapi.json")
	})
	app.Get("/openapi.yaml", func(c fiber.Ctx) error {
		return serveOpenAPI(c, "api/openapi/openapi.yaml")
	})
	app.Get("/docs", func(c fiber.Ctx) error {
		return serveOpenAPI(c, "docs/redoc.html")
	})
	app.Post("/v1/calculatorservice/calculate", func(c fiber.Ctx) error {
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
		req := &pb.CalculateRequest{}
		if body := c.Body(); len(body) > 0 {
			if err := protojson.Unmarshal(body, req); err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(errorResponse(c, "invalid_argument", "invalid json body", nil))
			}
		}
		applyParams(req, c)
		if err := validateRequest(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(errorResponse(c, "invalid_argument", err.Error(), nil))
		}
		response, err := h.client.CalculatorServiceCalculate(ctx, req)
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

