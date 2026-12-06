package lessons_transport_http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	request "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/request"
	response "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

var validate = validator.New()

type requestScope struct {
	ctx      context.Context
	userID   int
	courseID int
	response *response.HTTPResponseHandler
}

func (s *requestScope) fail(err error) { s.response.PublicErrorResponse(err, "lessons request failed") }

func (h *LessonsHTTPHandler) scope(w http.ResponseWriter, r *http.Request) (*requestScope, bool) {
	ctx := r.Context()
	result := response.NewHTTPResponseHandler(logger.FromContext(ctx), w)
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		result.PublicErrorResponse(coreerrors.ErrUnauthenticated, "authentication required")
		return nil, false
	}
	courseID, err := request.GetInPathValue(r, "course_id")
	if err != nil || courseID <= 0 {
		result.PublicErrorResponse(coreerrors.ErrInvalidArgument, "invalid course ID")
		return nil, false
	}
	return &requestScope{ctx: ctx, userID: userID, courseID: courseID, response: result}, true
}

func decodeRequest(w http.ResponseWriter, r *http.Request, dest any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return fmt.Errorf("decode request: %v: %w", err, coreerrors.ErrInvalidArgument)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fmt.Errorf("expected one JSON object: %w", coreerrors.ErrInvalidArgument)
	}
	if err := validate.Struct(dest); err != nil {
		return fmt.Errorf("validate request: %v: %w", err, coreerrors.ErrInvalidArgument)
	}
	return nil
}

func parseID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, coreerrors.ErrInvalidArgument
	}
	return id, nil
}

func parseIDs(values []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, len(values))
	for i, value := range values {
		id, err := parseID(value)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

// DELETE takes the revision in the query, so no request body is required.
func deleteRevision(r *http.Request) (int64, error) {
	values := r.URL.Query()["expected_revision"]
	if len(values) != 1 || values[0] == "" {
		return 0, coreerrors.ErrInvalidArgument
	}
	value, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil || value < 0 {
		return 0, coreerrors.ErrInvalidArgument
	}
	return value, nil
}
