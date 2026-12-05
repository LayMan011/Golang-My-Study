package core_http_response

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	core_errors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

func NewHTTPResponseHandler(
	log *core_logger.Logger,
	rw http.ResponseWriter,
) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		rw:  rw,
	}
}

func (h *HTTPResponseHandler) JSONResponse(
	reponseBody any,
	statusCode int,
) {
	h.rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(reponseBody); err != nil {
		h.log.Error("write HTTP respoonse", zap.Error(err))
	}
}

func (h *HTTPResponseHandler) NoContentResponse() {
	h.rw.WriteHeader(http.StatusNoContent)
}

func (h *HTTPResponseHandler) ErrorResponse(err error, msg string) {
	statusCode := h.logError(err, msg)
	h.errorResponse(statusCode, err.Error(), msg)
}

// PublicErrorResponse logs the full error and sends standard HTTP status text.
func (h *HTTPResponseHandler) PublicErrorResponse(err error, msg string) {
	statusCode := h.logError(err, msg)
	h.errorResponse(statusCode, http.StatusText(statusCode), msg)
}

func (h *HTTPResponseHandler) logError(err error, msg string) int {
	var (
		statusCode int
		logFunc    func(string, ...zap.Field)
	)

	switch {
	case errors.Is(err, core_errors.ErrUnauthenticated):
		statusCode = http.StatusUnauthorized
		logFunc = h.log.Warn
	case errors.Is(err, core_errors.ErrPermissionDenied):
		statusCode = http.StatusForbidden
		logFunc = h.log.Warn
	case errors.Is(err, core_errors.ErrFailedPrecondition):
		statusCode = http.StatusConflict
		logFunc = h.log.Warn
	case errors.Is(err, core_errors.ErrResourceExhausted):
		statusCode = http.StatusTooManyRequests
		logFunc = h.log.Warn
	case errors.Is(err, core_errors.ErrOutOfRange):
		statusCode = http.StatusBadRequest
		logFunc = h.log.Warn
	case errors.Is(err, core_errors.ErrLessonsUnavailable):
		statusCode = http.StatusServiceUnavailable
		logFunc = h.log.Error
	case errors.Is(err, context.DeadlineExceeded):
		statusCode = http.StatusGatewayTimeout
		logFunc = h.log.Warn
	case errors.Is(err, core_errors.ErrLessonsInvalidResponse), errors.Is(err, core_errors.ErrLessonsFailure):
		statusCode = http.StatusBadGateway
		logFunc = h.log.Error
	case errors.Is(err, core_errors.ErrInvalidArgument):
		statusCode = http.StatusBadRequest
		logFunc = h.log.Warn

	case errors.Is(err, core_errors.ErrNotFound):
		statusCode = http.StatusNotFound
		logFunc = h.log.Debug

	case errors.Is(err, core_errors.ErrConflict):
		statusCode = http.StatusConflict
		logFunc = h.log.Warn

	default:
		statusCode = http.StatusInternalServerError
		logFunc = h.log.Error
	}

	logFunc(msg, zap.Error(err))
	return statusCode
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))

	h.errorResponse(statusCode, err.Error(), msg)
}

func (h *HTTPResponseHandler) errorResponse(
	statusCode int,
	errorText string,
	msg string,
) {
	response := ErrorResponse{
		Error:   errorText,
		Message: msg,
	}

	h.JSONResponse(
		response,
		statusCode,
	)
}
