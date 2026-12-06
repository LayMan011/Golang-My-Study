package lessons_transport_http

import (
	_ "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response" // Swagger error schema.
	"net/http"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
)

type CreateLessonRequest struct {
	LessonID         string `json:"lesson_id" validate:"required,uuid"`
	SectionID        string `json:"section_id" validate:"required,uuid"`
	Title            string `json:"title" validate:"required,max=200"`
	Body             string `json:"body"`
	VideoURL         string `json:"video_url"`
	ExpectedRevision *int64 `json:"expected_revision" validate:"required,gte=0"`
}

// CreateLesson godoc
// @Summary Создать урок
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Accept json
// @Param request body CreateLessonRequest true "Параметры операции"
// @Success 201 {object} LessonResultResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/lessons [post]
func (h *LessonsHTTPHandler) CreateLesson(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var input CreateLessonRequest
	if err := decodeRequest(w, r, &input); err != nil {
		s.fail(err)
		return
	}
	lessonID, err := parseID(input.LessonID)
	if err != nil {
		s.fail(err)
		return
	}
	sectionID, err := parseID(input.SectionID)
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.CreateLesson(s.ctx, s.userID, domain.CreateLessonInput{CourseID: int64(s.courseID), LessonID: lessonID, SectionID: sectionID, Title: input.Title, Body: input.Body, VideoURL: input.VideoURL, ExpectedRevision: *input.ExpectedRevision})
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(lessonResultDTO(result), http.StatusCreated)
}

// GetLesson godoc
// @Summary Получить урок
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param lesson_id path string true "UUID урока"
// @Success 200 {object} LessonResultResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/lessons/{lesson_id} [get]
func (h *LessonsHTTPHandler) GetLesson(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	lessonID, err := parseID(r.PathValue("lesson_id"))
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.GetLesson(s.ctx, s.userID, s.courseID, lessonID)
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(lessonResultDTO(result), http.StatusOK)
}

type UpdateLessonRequest struct {
	Title            *string `json:"title" validate:"omitempty,min=1,max=200"`
	Body             *string `json:"body"`
	VideoURL         *string `json:"video_url"`
	ExpectedRevision *int64  `json:"expected_revision" validate:"required,gte=0"`
}

// UpdateLesson godoc
// @Summary Изменить урок
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param lesson_id path string true "UUID урока"
// @Accept json
// @Param request body UpdateLessonRequest true "Параметры операции"
// @Success 200 {object} LessonResultResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/lessons/{lesson_id} [patch]
func (h *LessonsHTTPHandler) UpdateLesson(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	lessonID, err := parseID(r.PathValue("lesson_id"))
	if err != nil {
		s.fail(err)
		return
	}
	var input UpdateLessonRequest
	if err := decodeRequest(w, r, &input); err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.UpdateLesson(s.ctx, s.userID, domain.UpdateLessonInput{CourseID: int64(s.courseID), LessonID: lessonID, ExpectedRevision: *input.ExpectedRevision, Patch: domain.LessonPatch{Title: input.Title, Body: input.Body, VideoURL: input.VideoURL}})
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(lessonResultDTO(result), http.StatusOK)
}

// DeleteLesson godoc
// @Summary Удалить урок
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param lesson_id path string true "UUID урока"
// @Param expected_revision query int true "Ожидаемая ревизия программы, включая 0"
// @Success 200 {object} RevisionResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/lessons/{lesson_id} [delete]
func (h *LessonsHTTPHandler) DeleteLesson(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	lessonID, err := parseID(r.PathValue("lesson_id"))
	if err != nil {
		s.fail(err)
		return
	}
	revision, err := deleteRevision(r)
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.DeleteLesson(s.ctx, s.userID, s.courseID, lessonID, revision)
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(RevisionResponse{ProgramRevision: result}, http.StatusOK)
}

type ReorderLessonsRequest struct {
	LessonIDs        []string `json:"lesson_ids" validate:"required,max=1000,dive,uuid"`
	ExpectedRevision *int64   `json:"expected_revision" validate:"required,gte=0"`
}

// ReorderLessons godoc
// @Summary Изменить порядок уроков раздела
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param section_id path string true "UUID раздела"
// @Accept json
// @Param request body ReorderLessonsRequest true "Параметры операции"
// @Success 200 {object} RevisionResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/sections/{section_id}/lessons/reorder [post]
func (h *LessonsHTTPHandler) ReorderLessons(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	sectionID, err := parseID(r.PathValue("section_id"))
	if err != nil {
		s.fail(err)
		return
	}
	var input ReorderLessonsRequest
	if err := decodeRequest(w, r, &input); err != nil {
		s.fail(err)
		return
	}
	ids, err := parseIDs(input.LessonIDs)
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.ReorderLessons(s.ctx, s.userID, s.courseID, sectionID, ids, *input.ExpectedRevision)
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(RevisionResponse{ProgramRevision: result}, http.StatusOK)
}

type MoveLessonRequest struct {
	TargetSectionID  string `json:"target_section_id" validate:"required,uuid"`
	TargetPosition   uint32 `json:"target_position" validate:"gte=1"`
	ExpectedRevision *int64 `json:"expected_revision" validate:"required,gte=0"`
}

// MoveLesson godoc
// @Summary Переместить урок
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param lesson_id path string true "UUID урока"
// @Accept json
// @Param request body MoveLessonRequest true "Параметры операции"
// @Success 200 {object} RevisionResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/lessons/{lesson_id}/move [post]
func (h *LessonsHTTPHandler) MoveLesson(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	lessonID, err := parseID(r.PathValue("lesson_id"))
	if err != nil {
		s.fail(err)
		return
	}
	var input MoveLessonRequest
	if err := decodeRequest(w, r, &input); err != nil {
		s.fail(err)
		return
	}
	sectionID, err := parseID(input.TargetSectionID)
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.MoveLesson(s.ctx, s.userID, domain.MoveLessonInput{CourseID: int64(s.courseID), LessonID: lessonID, TargetSectionID: sectionID, TargetPosition: input.TargetPosition, ExpectedRevision: *input.ExpectedRevision})
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(RevisionResponse{ProgramRevision: result}, http.StatusOK)
}

// CompleteLesson godoc
// @Summary Отметить урок пройденным текущим участником
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param lesson_id path string true "UUID урока"
// @Success 200 {object} CompletionResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/lessons/{lesson_id}/complete [post]
func (h *LessonsHTTPHandler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	lessonID, err := parseID(r.PathValue("lesson_id"))
	if err != nil {
		s.fail(err)
		return
	}
	// This endpoint has no body: identity and enrollment are server-side values.
	if r.Body != nil && r.ContentLength != 0 {
		s.fail(coreerrors.ErrInvalidArgument)
		return
	}
	result, err := h.service.CompleteLesson(s.ctx, s.userID, s.courseID, lessonID)
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(CompletionResponse{LessonID: result.LessonID, CompletedAt: result.CompletedAt}, http.StatusOK)
}
