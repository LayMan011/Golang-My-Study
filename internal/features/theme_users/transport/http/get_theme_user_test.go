package themes_user_transport_http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
	"go.uber.org/zap"
)

func TestPersonalCourseProgressAccess(t *testing.T) {
	sessions, tokens := testAuthSessions(t, 11, 22)
	repo := &getThemesUserServiceStub{themes: []domain.ThemeUser{
		{ID: 101, ThemeID: 7, UserID: 11},
		{ID: 102, ThemeID: 7, UserID: 22},
	}}
	calls := 0
	client := progressSummaryStub(func(_ context.Context, keys []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
		calls++
		if len(keys) != 1 || keys[0] != (domain.EnrollmentProgressKey{CourseID: 7, EnrollmentID: 101}) {
			t.Fatalf("unexpected summary keys: %v", keys)
		}
		return []domain.ProgressSummary{{CourseID: 7, EnrollmentID: 101, TotalLessons: 2, CompletedLessons: 1, Percentage: 50}}, nil
	})
	handler := NewThemeUserHTTPHandler(repo, middleware.AuthMiddleware(sessions), client)
	router := server.NewAPIVersionRouter(server.ApiVersion1)
	router.RegisterRouters(handler.Routes()...)
	ctx := logger.ToContext(context.Background(), &logger.Logger{Logger: zap.NewNop()})

	for _, tc := range []struct {
		name, path, token string
		status            int
		summaryCalls      int
	}{
		{"card without token", "/themes_user/101", "", http.StatusUnauthorized, 0},
		{"card with another participant's token", "/themes_user/101", tokens[22], http.StatusForbidden, 0},
		{"list without token", "/themes_user", "", http.StatusUnauthorized, 0},
		{"list with another participant's filter", "/themes_user?user_id=11", tokens[22], http.StatusForbidden, 0},
		{"list refuses foreign rows from repository", "/themes_user", tokens[22], http.StatusForbidden, 0},
		{"profile refuses foreign rows from repository", "/themes_user/me", tokens[22], http.StatusForbidden, 0},
		{"card with owner's token", "/themes_user/101", tokens[11], http.StatusOK, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls = 0
			req := httptest.NewRequest(http.MethodGet, tc.path, nil).WithContext(ctx)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.status || calls != tc.summaryCalls {
				t.Fatalf("status=%d, summary calls=%d, body=%s; want %d and %d calls",
					rec.Code, calls, rec.Body.String(), tc.status, tc.summaryCalls)
			}
			if tc.status == http.StatusOK {
				var card GetThemeUserResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil {
					t.Fatal(err)
				}
				if card.ID != 101 || card.UserID != 11 || card.Percentages == nil || *card.Percentages != 50 {
					t.Fatalf("unexpected personal progress: %s", rec.Body.String())
				}
			}
		})
	}
}
