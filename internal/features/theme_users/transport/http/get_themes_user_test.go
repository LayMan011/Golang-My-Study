package themes_user_transport_http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	redisclient "github.com/LayMan011/Golang-My-Study/internal/core/repository/redis/pool/goredis"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
	redisrepo "github.com/LayMan011/Golang-My-Study/internal/features/theme_users/repository/redis"
	themeservice "github.com/LayMan011/Golang-My-Study/internal/features/theme_users/service"
	"github.com/alicebob/miniredis/v2"
	"go.uber.org/zap"
)

func TestGetThemesUser_LimitOffset(t *testing.T) {
	service := &getThemesUserServiceStub{
		themes: []domain.ThemeUser{
			{ID: 1, ThemeID: 7, UserID: 11, TotalLessons: 99, CompletedLessons: 99, Percentages: 100, Completed: true},
			{ID: 2, ThemeID: 7, UserID: 11, TotalLessons: 99, CompletedLessons: 99, Percentages: 100, Completed: true},
			{ID: 3, ThemeID: 7, UserID: 11, TotalLessons: 99, CompletedLessons: 99, Percentages: 100, Completed: true},
			{ID: 4, ThemeID: 7, UserID: 11, TotalLessons: 99, CompletedLessons: 99, Percentages: 100, Completed: true},
		},
	}

	handler := &ThemeUserHTTPHandler{
		themeUserService: service,
		lessons: progressSummaryStub(func(_ context.Context, keys []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
			if len(keys) != 2 || keys[0] != (domain.EnrollmentProgressKey{CourseID: 7, EnrollmentID: 2}) ||
				keys[1] != (domain.EnrollmentProgressKey{CourseID: 7, EnrollmentID: 3}) {
				t.Fatalf("unexpected summary keys: %v", keys)
			}
			return []domain.ProgressSummary{
				{CourseID: 7, EnrollmentID: 3, TotalLessons: 3, CompletedLessons: 1, Percentage: 33},
				{CourseID: 7, EnrollmentID: 2, TotalLessons: 2},
			}, nil
		}),
	}

	ctx := core_logger.ToContext(
		context.Background(),
		&core_logger.Logger{Logger: zap.NewNop()},
	)

	req := httptest.NewRequest(
		"GET",
		"/api/v1/themes_user?limit=2&offset=1",
		nil,
	).WithContext(ctx)
	sessions, tokens := testAuthSessions(t, 11)
	req.Header.Set("Authorization", "Bearer "+tokens[11])
	serve := middleware.AuthMiddleware(sessions)(http.HandlerFunc(handler.GetThemesUser))
	rec := httptest.NewRecorder()

	serve.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected HTTP status 200, got %d; body: %s", rec.Code, rec.Body.String())
	}

	if service.gotUserID == nil || *service.gotUserID != 11 {
		t.Fatalf("expected list to be scoped to token user, got %v", service.gotUserID)
	}

	if service.gotLimit == nil || *service.gotLimit != 2 {
		t.Fatalf("expected service to receive limit=2, got %v", service.gotLimit)
	}

	if service.gotOffset == nil || *service.gotOffset != 1 {
		t.Fatalf("expected service to receive offset=1, got %v", service.gotOffset)
	}

	var response GetThemesUserResponse

	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v; body: %s", err, rec.Body.String())
	}

	if len(response) != 2 {
		t.Fatalf("expected 2 theme_user records in response, got %d", len(response))
	}

	if response[0].ID != 2 || response[1].ID != 3 {
		t.Fatalf("expected response IDs [2 3], got [%d %d]", response[0].ID, response[1].ID)
	}

	for i, want := range []struct{ total, completed, percentage int }{{2, 0, 0}, {3, 1, 33}} {
		row := response[i]
		if row.ProgressStatus != "available" || row.TotalLessons == nil || *row.TotalLessons != want.total ||
			row.CompletedLessons == nil || *row.CompletedLessons != want.completed ||
			row.Percentages == nil || *row.Percentages != want.percentage || row.Completed == nil || *row.Completed {
			t.Fatalf("expected Lessons progress for both records; got %s", rec.Body.String())
		}
	}

	handler.lessons = progressSummaryStub(func(context.Context, []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
		return nil, coreerrors.ErrLessonsUnavailable
	})
	rec = httptest.NewRecorder()
	serve.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with enrollment metadata; got %d: %s", rec.Code, rec.Body.String())
	}
	var unavailable GetThemesUserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &unavailable); err != nil {
		t.Fatal(err)
	}
	if len(unavailable) != 2 || unavailable[0].ID != 2 || unavailable[1].ID != 3 {
		t.Fatalf("expected the same enrollments, got %s", rec.Body.String())
	}
	for _, row := range unavailable {
		if row.ProgressStatus != "unavailable" || row.Completed != nil || row.CompletedAt != nil ||
			row.TotalLessons != nil || row.CompletedLessons != nil || row.Percentages != nil {
			t.Fatalf("expected unknown progress, got %s", rec.Body.String())
		}
	}
}

func TestGetThemesUserRefreshesProgressForCachedEnrollment(t *testing.T) {
	const userID, courseID, enrollmentID = 11, 7, 101
	ctx := core_logger.ToContext(t.Context(), &core_logger.Logger{Logger: zap.NewNop()})
	redis := miniredis.RunT(t)
	pool := redisclient.CreateRedisClientMust(redisclient.RedisConfig{ADDR: redis.Addr(), Timeout: time.Second})
	t.Cleanup(func() { _ = pool.Close() })

	completedAt := time.Date(2026, 2, 26, 10, 30, 0, 0, time.UTC)
	old := domain.ThemeUser{
		ID: enrollmentID, ThemeID: courseID, UserID: userID, Version: 1,
		AdditionAt: completedAt.Add(-time.Hour), CompletedAt: &completedAt,
		TotalLessons: 1, CompletedLessons: 1, Percentages: 100, Completed: true,
	}
	postgres := &getThemesUserServiceStub{themes: []domain.ThemeUser{old}}
	feature := themeservice.NewThemeUserService(postgres, redisrepo.NewThemesUserRepository(pool))
	ownerID := userID
	if _, err := feature.GetThemesUser(ctx, &ownerID, nil, nil, nil); err != nil {
		t.Fatalf("seed enrollment cache: %v", err)
	}
	postgres.themes = nil

	progress := domain.ProgressSummary{
		CourseID: courseID, EnrollmentID: enrollmentID, TotalLessons: 1,
		CompletedLessons: 1, Percentage: 100, Completed: true, CompletedAt: &completedAt,
	}
	calls := 0
	lessons := progressSummaryStub(func(_ context.Context, keys []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
		calls++
		if len(keys) != 1 || keys[0] != (domain.EnrollmentProgressKey{CourseID: courseID, EnrollmentID: enrollmentID}) {
			t.Fatalf("unexpected summary keys: %v", keys)
		}
		return []domain.ProgressSummary{progress}, nil
	})
	sessions, tokens := testAuthSessions(t, userID)
	handler := NewThemeUserHTTPHandler(feature, middleware.AuthMiddleware(sessions), lessons)
	router := server.NewAPIVersionRouter(server.ApiVersion1)
	router.RegisterRouters(handler.Routes()...)

	readProgress := func(total, percentage int, completed bool, wantCompletedAt *time.Time) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/themes_user", nil).WithContext(ctx)
		req.Header.Set("Authorization", "Bearer "+tokens[userID])
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		var rows GetThemesUserResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 || rows[0].ID != enrollmentID {
			t.Fatalf("expected the cached enrollment, got %s", rec.Body.String())
		}
		row := rows[0]
		if row.ProgressStatus != "available" || row.TotalLessons == nil || *row.TotalLessons != total ||
			row.CompletedLessons == nil || *row.CompletedLessons != 1 ||
			row.Percentages == nil || *row.Percentages != percentage ||
			row.Completed == nil || *row.Completed != completed || !reflect.DeepEqual(row.CompletedAt, wantCompletedAt) {
			t.Fatalf("expected 1 of %d lessons, %d%%, completed=%t, got %s", total, percentage, completed, rec.Body.String())
		}
	}

	readProgress(1, 100, true, &completedAt)

	progress.TotalLessons = 2
	progress.Percentage = 50
	progress.Completed = false
	progress.CompletedAt = nil
	readProgress(2, 50, false, nil)

	if calls != 2 {
		t.Fatalf("expected a Lessons call on each request, got %d", calls)
	}
	cached, err := feature.GetThemesUser(ctx, &ownerID, nil, nil, nil)
	if err != nil || !reflect.DeepEqual(cached, []domain.ThemeUser{old}) {
		t.Fatalf("expected unchanged cached enrollment, got %+v, error: %v", cached, err)
	}
}

type progressSummaryStub func(context.Context, []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error)

func (stub progressSummaryStub) GetProgressSummaries(ctx context.Context, keys []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
	return stub(ctx, keys)
}
