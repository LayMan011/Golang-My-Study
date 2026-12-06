package statistics_transport_http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	service "github.com/LayMan011/Golang-My-Study/internal/features/statistics/service"
	"go.uber.org/zap"
)

type statisticsRepositoryStub struct{}

func (statisticsRepositoryStub) GetThemeUsers(context.Context, *int, *time.Time, *time.Time) ([]domain.ThemeUser, error) {
	return []domain.ThemeUser{{ID: 11, ThemeID: 7, Completed: true, Percentages: 100}}, nil
}

type unavailableLessonsStub struct{}

func (unavailableLessonsStub) GetProgressSummaries(context.Context, []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
	return nil, coreerrors.ErrLessonsUnavailable
}

func TestGetStatisticsPreservesEnrollmentCountWhenLessonsIsUnavailable(t *testing.T) {
	handler := NewStatisticsHTTPHandler(service.NewStatisticsService(statisticsRepositoryStub{}, unavailableLessonsStub{}))
	ctx := logger.ToContext(context.Background(), &logger.Logger{Logger: zap.NewNop()})
	rec := httptest.NewRecorder()
	handler.GetStatistics(rec, httptest.NewRequest(http.MethodGet, "/statistics", nil).WithContext(ctx))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var got GetstatisticsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ThemesCreated != 1 || got.ProgressStatus != "unavailable" || got.ThemesCompleted != nil ||
		got.ThemesCompletedRate != nil || got.ThemesAverageCompletionTime != nil {
		t.Fatalf("expected enrollment count and unknown completion metrics, got %s", rec.Body.String())
	}
}
