package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func MapDomainError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}

	switch {
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	case errors.Is(err, shared.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, shared.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, shared.ErrForbidden), errors.Is(err, shared.ErrUserDisabled), errors.Is(err, shared.ErrAccessDeniedRequestable):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, shared.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, shared.ErrConflict):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, shared.ErrInvalidTransition),
		errors.Is(err, shared.ErrFileTrashed),
		errors.Is(err, shared.ErrHierarchyCycle),
		errors.Is(err, shared.ErrFileLocked):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, shared.ErrQuotaExceeded),
		errors.Is(err, shared.ErrRateLimited),
		errors.Is(err, shared.ErrCooldownActive):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, shared.ErrStorageUnavailable):
		return status.Error(codes.Unavailable, err.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
