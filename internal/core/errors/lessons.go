package core_errors

import "errors"

var (
	ErrLessonsUnavailable     = errors.New("lessons unavailable")
	ErrLessonsInvalidResponse = errors.New("invalid lessons response")
	ErrLessonsFailure         = errors.New("lessons request failed")
	ErrFailedPrecondition     = errors.New("failed precondition")
	ErrResourceExhausted      = errors.New("resource exhausted")
	ErrOutOfRange             = errors.New("out of range")
	ErrUnauthenticated        = errors.New("unauthenticated")
	ErrPermissionDenied       = errors.New("permission denied")
)
