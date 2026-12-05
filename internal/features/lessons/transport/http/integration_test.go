package lessons_transport_http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	redispool "github.com/LayMan011/Golang-My-Study/internal/core/repository/redis/pool"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
	service "github.com/LayMan011/Golang-My-Study/internal/features/lessons/service"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

var lessonID = uuid.MustParse("2409a750-a793-44da-a33c-65868b535572")
var sectionID = uuid.MustParse("75059680-48ab-4e22-af34-3299c2913b16")

type fakeThemes struct{ err error }

func (f fakeThemes) GetTheme(_ context.Context, id int) (domain.Theme, error) {
	if f.err != nil {
		return domain.Theme{}, f.err
	}
	if id != 7 {
		return domain.Theme{}, coreerrors.ErrNotFound
	}
	return domain.Theme{ID: 7, AuthorUserID: 11}, nil
}

type fakeEnrollments struct {
	rows []domain.ThemeUser
	err  error
}

func (f fakeEnrollments) GetThemesUser(_ context.Context, userID, courseID, limit, offset *int) ([]domain.ThemeUser, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.rows != nil {
		return f.rows, nil
	}
	if userID == nil || courseID == nil || *userID != 22 || *courseID != 7 {
		return nil, nil
	}
	return []domain.ThemeUser{{ID: 101, ThemeID: 7, UserID: 22}}, nil
}

type fakeSessions struct {
	redispool.Pool
	tokens map[string]string
}

func (f fakeSessions) HGetAll(_ context.Context, key string) (map[string]string, error) {
	if token, ok := f.tokens[key]; ok {
		return map[string]string{"access_token": token}, nil
	}
	return map[string]string{}, nil
}

type fakeClient struct {
	service.LessonsClient
	calls      []string
	course     int64
	enrollment int64
	revision   int64
	section    uuid.UUID
	patch      domain.LessonPatch
	err        error
}

func (f *fakeClient) called(name string, courseID int64) error {
	f.calls = append(f.calls, name)
	f.course = courseID
	return f.err
}

func (f *fakeClient) CreateLesson(_ context.Context, in domain.CreateLessonInput) (domain.LessonResult, error) {
	f.section = in.SectionID
	f.revision = in.ExpectedRevision
	err := f.called("CreateLesson", in.CourseID)
	return domain.LessonResult{}, err
}

func (f *fakeClient) UpdateLesson(_ context.Context, in domain.UpdateLessonInput) (domain.LessonResult, error) {
	f.patch = in.Patch
	f.revision = in.ExpectedRevision
	err := f.called("UpdateLesson", in.CourseID)
	return domain.LessonResult{}, err
}

func (f *fakeClient) MoveLesson(_ context.Context, in domain.MoveLessonInput) (int64, error) {
	f.section = in.TargetSectionID
	f.revision = in.ExpectedRevision
	err := f.called("MoveLesson", in.CourseID)
	return int64(9), err
}

func (f *fakeClient) CreateSection(_ context.Context, in domain.CreateSectionInput) (domain.SectionResult, error) {
	f.section = in.SectionID
	f.revision = in.ExpectedRevision
	err := f.called("CreateSection", in.CourseID)
	return domain.SectionResult{}, err
}

func (f *fakeClient) RenameSection(_ context.Context, in domain.RenameSectionInput) (int64, error) {
	f.section = in.SectionID
	f.revision = in.ExpectedRevision
	err := f.called("RenameSection", in.CourseID)
	return int64(9), err
}

func (f *fakeClient) ReorderSections(_ context.Context, in domain.ReorderSectionInput) (int64, error) {
	f.revision = in.ExpectedRevision
	err := f.called("ReorderSections", in.CourseID)
	return int64(9), err
}

func (f *fakeClient) GetLesson(_ context.Context, courseID int64, id uuid.UUID) (domain.LessonResult, error) {

	err := f.called("GetLesson", courseID)
	return domain.LessonResult{Lesson: domain.Lesson{ID: id, CourseID: courseID}, ProgramRevision: 9}, err
}

func (f *fakeClient) GetCourseProgram(_ context.Context, courseID int64) (domain.Program, error) {

	err := f.called("GetCourseProgram", courseID)
	return domain.Program{CourseID: courseID, Revision: 9}, err
}

func (f *fakeClient) DeleteLesson(_ context.Context, courseID int64, id uuid.UUID, revision int64) (int64, error) {
	f.revision = revision
	err := f.called("DeleteLesson", courseID)
	return int64(9), err
}

func (f *fakeClient) DeleteSection(_ context.Context, id uuid.UUID, courseID int64, revision int64) (int64, error) {
	f.section = id
	f.revision = revision
	err := f.called("DeleteSection", courseID)
	return int64(9), err
}

func (f *fakeClient) ReorderLessons(_ context.Context, courseID int64, section uuid.UUID, ids []uuid.UUID, revision int64) (int64, error) {
	f.section = section
	f.revision = revision
	err := f.called("ReorderLessons", courseID)
	return int64(9), err
}

func (f *fakeClient) CompleteLesson(_ context.Context, courseID, enrollmentID int64, id uuid.UUID) (domain.Completion, error) {
	f.enrollment = enrollmentID
	err := f.called("CompleteLesson", courseID)
	return domain.Completion{LessonID: id, CompletedAt: time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)}, err
}

func (f *fakeClient) GetProgress(_ context.Context, courseID, enrollmentID int64) (domain.Progress, error) {
	f.enrollment = enrollmentID
	err := f.called("GetProgress", courseID)
	return domain.Progress{CourseID: courseID, EnrollmentID: enrollmentID, Revision: 9, Percentage: 50}, err
}

func gateway(t *testing.T, client *fakeClient, enrollments fakeEnrollments) (http.Handler, map[int]string) {
	t.Helper()
	const secret = "lessons-test-secret"
	t.Setenv("SECTER_KEY_FOR_JWT", secret)
	tokens := make(map[int]string)
	sessions := fakeSessions{tokens: make(map[string]string)}
	for _, id := range []int{11, 22, 33} {
		jti := fmt.Sprintf("session-%d", id)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, domain.NewClaims(fmt.Sprintf("user%d", id), jti, id, time.Hour)).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		tokens[id] = token
		sessions.tokens["token:"+jti] = token
	}
	feature := service.NewLessonsService(client, fakeThemes{}, enrollments)
	transport := NewLessonsHTTPHandler(feature, middleware.AuthMiddleware(sessions))
	router := server.NewAPIVersionRouter(server.ApiVersion1)
	router.RegisterRouters(transport.Routes()...)
	log := &logger.Logger{Logger: zap.NewNop()}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := logger.ToContext(r.Context(), log)
		router.ServeHTTP(w, r.WithContext(ctx))
	}), tokens
}

func perform(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestAllRoutesAccess(t *testing.T) {
	lessonPath := "/themes/7/lessons/" + lessonID.String()
	sectionPath := "/themes/7/sections/" + sectionID.String()
	cases := []struct {
		name, method, path, body string
		reader, participantOnly  bool
		success                  int
	}{
		{"CreateLesson", "POST", "/themes/7/lessons", fmt.Sprintf(`{"lesson_id":%q,"section_id":%q,"title":"Title","body":"Body","expected_revision":0}`, lessonID, sectionID), false, false, 201},
		{"GetLesson", "GET", lessonPath, "", true, false, 200},
		{"GetCourseProgram", "GET", "/themes/7/program", "", true, false, 200},
		{"UpdateLesson", "PATCH", lessonPath, `{"video_url":"","expected_revision":0}`, false, false, 200},
		{"DeleteLesson", "DELETE", lessonPath + "?expected_revision=0", "", false, false, 200},
		{"ReorderLessons", "POST", sectionPath + "/lessons/reorder", fmt.Sprintf(`{"lesson_ids":[%q],"expected_revision":0}`, lessonID), false, false, 200},
		{"MoveLesson", "POST", lessonPath + "/move", fmt.Sprintf(`{"target_section_id":%q,"target_position":1,"expected_revision":0}`, sectionID), false, false, 200},
		{"CompleteLesson", "POST", lessonPath + "/complete", "", false, true, 200},
		{"GetProgress", "GET", "/themes/7/progress/me", "", false, true, 200},
		{"CreateSection", "POST", "/themes/7/sections", fmt.Sprintf(`{"section_id":%q,"title":"Section","expected_revision":0}`, sectionID), false, false, 201},
		{"RenameSection", "PATCH", sectionPath, `{"title":"New","expected_revision":0}`, false, false, 200},
		{"DeleteSection", "DELETE", sectionPath + "?expected_revision=0", "", false, false, 200},
		{"ReorderSections", "POST", "/themes/7/sections/reorder", fmt.Sprintf(`{"section_ids":[%q],"expected_revision":0}`, sectionID), false, false, 200},
	}
	for _, tt := range cases {
		for _, actor := range []int{0, 11, 22, 33} {
			t.Run(fmt.Sprintf("%s/actor%d", tt.name, actor), func(t *testing.T) {
				client := &fakeClient{}
				h, tokens := gateway(t, client, fakeEnrollments{})
				want := http.StatusForbidden
				if actor == 0 {
					want = http.StatusUnauthorized
				} else if (actor == 11 && !tt.participantOnly) || (actor == 22 && (tt.reader || tt.participantOnly)) {
					want = tt.success
				}
				w := perform(h, tt.method, tt.path, tt.body, tokens[actor])
				if w.Code != want {
					t.Fatalf("status=%d, want=%d, body=%s", w.Code, want, w.Body.String())
				}
				if want >= 400 {
					if len(client.calls) != 0 {
						t.Fatalf("unauthorized RPCs: %v", client.calls)
					}
					return
				}
				if len(client.calls) != 1 || client.calls[0] != tt.name || client.course != 7 {
					t.Fatalf("wrong RPC: %+v", client)
				}
				if tt.participantOnly && client.enrollment != 101 {
					t.Fatalf("wrong enrollment: %d", client.enrollment)
				}
				if w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
					t.Fatalf("wrong content type: %s", w.Header().Get("Content-Type"))
				}
				var result map[string]any
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if tt.name == "UpdateLesson" && (client.patch.VideoURL == nil || *client.patch.VideoURL != "" || client.patch.Title != nil) {
					t.Fatal("patch lost empty URL or changed absent title")
				}
			})
		}
	}
}

func TestInputValidation(t *testing.T) {
	create := fmt.Sprintf(`{"lesson_id":%q,"section_id":%q,"title":"Title","body":"Body"}`, lessonID, sectionID)
	cases := []struct{ name, method, path, body string }{
		{"missing revision", "POST", "/themes/7/lessons", create},
		{"negative revision", "DELETE", "/themes/7/lessons/" + lessonID.String() + "?expected_revision=-1", ""},
		{"duplicate revision", "DELETE", "/themes/7/lessons/" + lessonID.String() + "?expected_revision=0&expected_revision=1", ""},
		{"missing delete revision", "DELETE", "/themes/7/lessons/" + lessonID.String(), ""},
		{"invalid course", "GET", "/themes/no/program", ""},
		{"invalid lesson", "GET", "/themes/7/lessons/bad", ""},
		{"zero lesson", "GET", "/themes/7/lessons/" + uuid.Nil.String(), ""},
		{"missing section", "POST", "/themes/7/lessons", fmt.Sprintf(`{"lesson_id":%q,"title":"Title","expected_revision":0}`, lessonID)},
		{"zero section", "POST", "/themes/7/lessons", fmt.Sprintf(`{"lesson_id":%q,"section_id":%q,"title":"Title","expected_revision":0}`, lessonID, uuid.Nil)},
		{"actor injection", "POST", "/themes/7/sections", fmt.Sprintf(`{"section_id":%q,"title":"Section","expected_revision":0,"user_id":11}`, sectionID)},
		{"multiple objects", "POST", "/themes/7/sections", fmt.Sprintf(`{"section_id":%q,"title":"Section","expected_revision":0} {}`, sectionID)},
		{"enrollment injection", "POST", "/themes/7/lessons/" + lessonID.String() + "/complete", `{"enrollment_id":999}`},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeClient{}
			h, tokens := gateway(t, client, fakeEnrollments{})
			actor := 11
			if tt.name == "enrollment injection" {
				actor = 22
			}
			w := perform(h, tt.method, tt.path, tt.body, tokens[actor])
			if w.Code != 400 {
				t.Fatalf("status=%d, body=%s", w.Code, w.Body.String())
			}
			if len(client.calls) != 0 {
				t.Fatalf("invalid request reached RPC: %v", client.calls)
			}
		})
	}
}

func TestEnrollmentCannotBeSubstituted(t *testing.T) {
	for _, row := range []domain.ThemeUser{
		{ID: 999, ThemeID: 7, UserID: 33},
		{ID: 999, ThemeID: 8, UserID: 22},
	} {
		client := &fakeClient{}
		h, tokens := gateway(t, client, fakeEnrollments{rows: []domain.ThemeUser{row}})
		w := perform(h, "POST", "/themes/7/lessons/"+lessonID.String()+"/complete", "", tokens[22])
		if w.Code != 403 || len(client.calls) != 0 {
			t.Fatalf("unscoped enrollment accepted: %d %v", w.Code, client.calls)
		}
	}
}

func TestApplicationErrors(t *testing.T) {
	cases := []struct {
		err    error
		status int
	}{
		{coreerrors.ErrNotFound, 404}, {coreerrors.ErrConflict, 409}, {coreerrors.ErrFailedPrecondition, 409},
		{fmt.Errorf("rpc error: dial tcp 10.0.0.42:50051: connect: connection refused: %w", coreerrors.ErrLessonsUnavailable), 503}, {context.DeadlineExceeded, 504}, {coreerrors.ErrLessonsInvalidResponse, 502},
		{coreerrors.ErrLessonsFailure, 502}, {coreerrors.ErrInvalidArgument, 400}, {coreerrors.ErrResourceExhausted, 429},
		{coreerrors.ErrOutOfRange, 400}, {errors.New("database failure"), 500},
	}
	for _, tt := range cases {
		t.Run(tt.err.Error(), func(t *testing.T) {
			client := &fakeClient{err: tt.err}
			h, tokens := gateway(t, client, fakeEnrollments{})
			w := perform(h, "GET", "/themes/7/program", "", tokens[11])
			if w.Code != tt.status {
				t.Fatalf("status=%d want=%d body=%s", w.Code, tt.status, w.Body.String())
			}
			wantBody := fmt.Sprintf(`{"error":%q,"message":"lessons request failed"}`+"\n", http.StatusText(tt.status))
			if got := w.Body.String(); got != wantBody {
				t.Errorf("body=%q want=%q", got, wantBody)
			}
		})
	}
}

func TestServiceRequiresCourseAndUniqueEnrollment(t *testing.T) {
	for _, tt := range []struct {
		name        string
		themes      fakeThemes
		enrollments fakeEnrollments
		want        error
	}{
		{name: "missing course", themes: fakeThemes{err: coreerrors.ErrNotFound}, want: coreerrors.ErrNotFound},
		{name: "repository error", enrollments: fakeEnrollments{err: errors.New("DB down")}},
		{name: "duplicate enrollment", enrollments: fakeEnrollments{rows: []domain.ThemeUser{{ID: 101, ThemeID: 7, UserID: 22}, {ID: 102, ThemeID: 7, UserID: 22}}}, want: coreerrors.ErrConflict},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeClient{}
			feature := service.NewLessonsService(client, tt.themes, tt.enrollments)
			_, err := feature.CompleteLesson(context.Background(), 22, 7, lessonID)
			if err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(client.calls) != 0 {
				t.Fatal("failed access check called RPC")
			}
		})
	}
}
