package lessons_transport_http

import (
	"net/http"

	_ "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response"
)

// GetCourseProgram godoc
// @Summary Получить программу курса
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Success 200 {object} ProgramResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/program [get]
func (h *LessonsHTTPHandler) GetCourseProgram(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	result, err := h.service.GetCourseProgram(s.ctx, s.userID, s.courseID)
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(programDTO(result), http.StatusOK)
}

// GetProgress godoc
// @Summary Получить прогресс текущего участника
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Success 200 {object} ProgressResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/progress/me [get]
func (h *LessonsHTTPHandler) GetProgress(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	result, err := h.service.GetProgress(s.ctx, s.userID, s.courseID)
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(progressDTO(result), http.StatusOK)
}
