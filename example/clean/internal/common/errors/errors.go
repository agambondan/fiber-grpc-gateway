package errors

import (
	stderrors "errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Code represents a domain error code.
type Code string

const (
	CodeInvalidArgument    Code = "invalid_argument"
	CodeNotFound           Code = "not_found"
	CodeAlreadyExists      Code = "already_exists"
	CodePermissionDenied   Code = "permission_denied"
	CodeUnauthenticated    Code = "unauthenticated"
	CodeFailedPrecondition Code = "failed_precondition"
	CodeResourceExhausted  Code = "resource_exhausted"
	CodeUnimplemented      Code = "unimplemented"
	CodeUnavailable        Code = "unavailable"
	CodeDeadlineExceeded   Code = "deadline_exceeded"
	CodeInternal           Code = "internal"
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
