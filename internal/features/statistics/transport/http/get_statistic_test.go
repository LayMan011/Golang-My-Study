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
	redispool "github.com/LayMan011/Golang-My-Study/internal/core/repository/redis/pool"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
	service "github.com/LayMan011/Golang-My-Study/internal/features/statistics/service"
	"github.com/golang-jwt/jwt/v5"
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
	handler := NewStatisticsHTTPHandler(service.NewStatisticsService(statisticsRepositoryStub{}, unavailableLessonsStub{}), middleware.AuthMiddleware(nil))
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

type statisticsSessionStub struct {
	redispool.Pool
	token string
}

func (s statisticsSessionStub) HGetAll(_ context.Context, key string) (map[string]string, error) {
	if key == "token:stats-session" {
		return map[string]string{"access_token": s.token}, nil
	}
	return nil, nil
}

type recordingStatisticsService struct {
	calls  int
	userID *int
}

func (s *recordingStatisticsService) GetStatistics(_ context.Context, userID *int, _, _ *time.Time) (domain.Statistics, error) {
	s.calls++
	s.userID = userID
	return domain.NewStatistics(1, 0, nil, nil), nil
}

func TestStatisticsUserFilterRequiresMatchingToken(t *testing.T) {
	const secret = "statistics-test-secret"
	t.Setenv("SECTER_KEY_FOR_JWT", secret)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, domain.NewClaims("user11", "stats-session", 11, time.Hour)).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	stats := &recordingStatisticsService{}
	handler := NewStatisticsHTTPHandler(stats, middleware.AuthMiddleware(statisticsSessionStub{token: token}))
	router := server.NewAPIVersionRouter(server.ApiVersion1)
	router.RegisterRouters(handler.Routes()...)
	ctx := logger.ToContext(context.Background(), &logger.Logger{Logger: zap.NewNop()})

	for _, test := range []struct {
		name, query   string
		authenticated bool
		wantStatus    int
		wantUserID    int
	}{
		{"public aggregate", "", false, http.StatusOK, 0},
		{"missing token", "?user_id=11", false, http.StatusUnauthorized, 0},
		{"another user's filter", "?user_id=22", true, http.StatusForbidden, 0},
		{"duplicate filter", "?user_id=11&user_id=22", true, http.StatusBadRequest, 0},
		{"empty filter", "?user_id=", true, http.StatusBadRequest, 0},
		{"matching token", "?user_id=11", true, http.StatusOK, 11},
	} {
		t.Run(test.name, func(t *testing.T) {
			stats.calls = 0
			stats.userID = nil
			req := httptest.NewRequest(http.MethodGet, "/statistics"+test.query, nil).WithContext(ctx)
			if test.authenticated {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != test.wantStatus {
				t.Fatalf("got status %d, want %d: %s", rec.Code, test.wantStatus, rec.Body.String())
			}
			if test.wantStatus != http.StatusOK {
				if stats.calls != 0 {
					t.Fatalf("unexpected statistics calls: %d", stats.calls)
				}
				return
			}
			if stats.calls != 1 {
				t.Fatalf("got %d statistics calls, want 1", stats.calls)
			}
			if test.wantUserID == 0 && stats.userID != nil ||
				test.wantUserID != 0 && (stats.userID == nil || *stats.userID != test.wantUserID) {
				t.Fatalf("unexpected statistics user filter: %v", stats.userID)
			}
		})
	}
}
