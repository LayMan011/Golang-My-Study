package lessonsgrpc

import (
	"context"
	"errors"
	"fmt"

	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapError(operation string, err error) error {
	if err == nil {
		return nil
	}
	var kind error
	switch {
	case errors.Is(err, context.Canceled):
		kind = context.Canceled
	case errors.Is(err, context.DeadlineExceeded):
		kind = context.DeadlineExceeded
	default:
		switch status.Code(err) {
		case codes.NotFound:
			kind = coreerrors.ErrNotFound
		case codes.InvalidArgument:
			kind = coreerrors.ErrInvalidArgument
		case codes.AlreadyExists, codes.Aborted:
			kind = coreerrors.ErrConflict
		case codes.FailedPrecondition:
			kind = coreerrors.ErrFailedPrecondition
		case codes.ResourceExhausted:
			kind = coreerrors.ErrResourceExhausted
		case codes.OutOfRange:
			kind = coreerrors.ErrOutOfRange
		case codes.Unavailable:
			kind = coreerrors.ErrLessonsUnavailable
		case codes.Canceled:
			kind = context.Canceled
		case codes.DeadlineExceeded:
			kind = context.DeadlineExceeded
		case codes.Unauthenticated:
			kind = coreerrors.ErrUnauthenticated
		case codes.PermissionDenied:
			kind = coreerrors.ErrPermissionDenied
		default:
			kind = coreerrors.ErrLessonsFailure
		}
	}
	return fmt.Errorf("lessons %s: %v: %w", operation, err, kind)
}

func invalidResponse(reason string) error {
	return fmt.Errorf("%s: %w", reason, coreerrors.ErrLessonsInvalidResponse)
}
