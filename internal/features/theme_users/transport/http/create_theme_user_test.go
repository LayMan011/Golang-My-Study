package themes_user_transport_http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	"go.uber.org/zap"
)

type createThemeUserStub struct {
	ThemeUserService
	create func(domain.ThemeUser) domain.ThemeUser
}

func (s createThemeUserStub) CreateThemeUser(_ context.Context, row domain.ThemeUser) (domain.ThemeUser, error) {
	return s.create(row), nil
}

func TestCreateThemeUserReturnsEnrollmentWithoutProgress(t *testing.T) {
	additionAt := time.Date(2026, 2, 26, 10, 30, 0, 0, time.UTC)
	repo := createThemeUserStub{create: func(row domain.ThemeUser) domain.ThemeUser {
		if row.UserID != 11 || row.ThemeID != 7 {
			t.Fatalf("unexpected enrollment: %+v", row)
		}
		row.ID = 101
		row.Version = 1
		row.AdditionAt = additionAt
		return row
	}}
	client := progressSummaryStub(func(context.Context, []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
		t.Fatal("creating an enrollment must not call Lessons")
		return nil, nil
	})
	handler := NewThemeUserHTTPHandler(repo, nil, client)
	ctx := logger.ToContext(context.Background(), &logger.Logger{Logger: zap.NewNop()})
	req := httptest.NewRequest(http.MethodPost, "/themes_user", strings.NewReader("{\"theme_id\":7,\"user_id\":11}")).WithContext(ctx)
	rec := httptest.NewRecorder()
	handler.CreateThemeUser(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &fields); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"id": "101", "version": "1", "addition_at": "\"2026-02-26T10:30:00Z\"", "theme_id": "7", "user_id": "11",
	} {
		if string(fields[key]) != want {
			t.Errorf("%s = %s, want %s", key, fields[key], want)
		}
	}
	if len(fields) != 5 {
		t.Errorf("expected enrollment fields only: %s", rec.Body.String())
	}
}
