package lessons_transport_http

import (
	"context"
	"net/http"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
	"github.com/google/uuid"
)

type LessonsService interface {
	CreateLesson(context.Context, int, domain.CreateLessonInput) (domain.LessonResult, error)
	GetLesson(context.Context, int, int, uuid.UUID) (domain.LessonResult, error)
	GetCourseProgram(context.Context, int, int) (domain.Program, error)
	UpdateLesson(context.Context, int, domain.UpdateLessonInput) (domain.LessonResult, error)
	DeleteLesson(context.Context, int, int, uuid.UUID, int64) (int64, error)
	ReorderLessons(context.Context, int, int, uuid.UUID, []uuid.UUID, int64) (int64, error)
	CompleteLesson(context.Context, int, int, uuid.UUID) (domain.Completion, error)
	GetProgress(context.Context, int, int) (domain.Progress, error)
	CreateSection(context.Context, int, domain.CreateSectionInput) (domain.SectionResult, error)
	RenameSection(context.Context, int, domain.RenameSectionInput) (int64, error)
	ReorderSections(context.Context, int, domain.ReorderSectionInput) (int64, error)
	DeleteSection(context.Context, int, int, uuid.UUID, int64) (int64, error)
	MoveLesson(context.Context, int, domain.MoveLessonInput) (int64, error)
}

type LessonsHTTPHandler struct {
	service LessonsService
	auth    middleware.Middleware
}

func NewLessonsHTTPHandler(service LessonsService, auth middleware.Middleware) *LessonsHTTPHandler {
	return &LessonsHTTPHandler{service: service, auth: auth}
}

func (h *LessonsHTTPHandler) Routes() []server.Route {
	routes := []server.Route{
		{Method: http.MethodGet, Path: "/themes/{course_id}/program", Handler: h.GetCourseProgram},
		{Method: http.MethodPost, Path: "/themes/{course_id}/lessons", Handler: h.CreateLesson},
		{Method: http.MethodGet, Path: "/themes/{course_id}/lessons/{lesson_id}", Handler: h.GetLesson},
		{Method: http.MethodPatch, Path: "/themes/{course_id}/lessons/{lesson_id}", Handler: h.UpdateLesson},
		{Method: http.MethodDelete, Path: "/themes/{course_id}/lessons/{lesson_id}", Handler: h.DeleteLesson},
		{Method: http.MethodPost, Path: "/themes/{course_id}/sections/{section_id}/lessons/reorder", Handler: h.ReorderLessons},
		{Method: http.MethodPost, Path: "/themes/{course_id}/lessons/{lesson_id}/move", Handler: h.MoveLesson},
		{Method: http.MethodPost, Path: "/themes/{course_id}/lessons/{lesson_id}/complete", Handler: h.CompleteLesson},
		{Method: http.MethodGet, Path: "/themes/{course_id}/progress/me", Handler: h.GetProgress},
		{Method: http.MethodPost, Path: "/themes/{course_id}/sections", Handler: h.CreateSection},
		{Method: http.MethodPatch, Path: "/themes/{course_id}/sections/{section_id}", Handler: h.RenameSection},
		{Method: http.MethodDelete, Path: "/themes/{course_id}/sections/{section_id}", Handler: h.DeleteSection},
		{Method: http.MethodPost, Path: "/themes/{course_id}/sections/reorder", Handler: h.ReorderSections},
	}
	for i := range routes {
		routes[i].Middleware = []middleware.Middleware{h.auth}
	}
	return routes
}
