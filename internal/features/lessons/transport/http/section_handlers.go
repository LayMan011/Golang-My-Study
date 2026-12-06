package lessons_transport_http

import (
	_ "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response" // Swagger error schema.
	"net/http"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
)

type CreateSectionRequest struct {
	SectionID        string `json:"section_id" validate:"required,uuid"`
	Title            string `json:"title" validate:"required,max=200"`
	ExpectedRevision *int64 `json:"expected_revision" validate:"required,gte=0"`
}

// CreateSection godoc
// @Summary Создать раздел
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Accept json
// @Param request body CreateSectionRequest true "Параметры операции"
// @Success 201 {object} SectionResultResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/sections [post]
func (h *LessonsHTTPHandler) CreateSection(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var input CreateSectionRequest
	if err := decodeRequest(w, r, &input); err != nil {
		s.fail(err)
		return
	}
	id, err := parseID(input.SectionID)
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.CreateSection(s.ctx, s.userID, domain.CreateSectionInput{CourseID: int64(s.courseID), SectionID: id, Title: input.Title, ExpectedRevision: *input.ExpectedRevision})
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(SectionResultResponse{Section: sectionDTO(result.Section), ProgramRevision: result.ProgramRevision}, http.StatusCreated)
}

type RenameSectionRequest struct {
	Title            string `json:"title" validate:"required,max=200"`
	ExpectedRevision *int64 `json:"expected_revision" validate:"required,gte=0"`
}

// RenameSection godoc
// @Summary Переименовать раздел
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param section_id path string true "UUID раздела"
// @Accept json
// @Param request body RenameSectionRequest true "Параметры операции"
// @Success 200 {object} RevisionResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/sections/{section_id} [patch]
func (h *LessonsHTTPHandler) RenameSection(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	sectionID, err := parseID(r.PathValue("section_id"))
	if err != nil {
		s.fail(err)
		return
	}
	var input RenameSectionRequest
	if err := decodeRequest(w, r, &input); err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.RenameSection(s.ctx, s.userID, domain.RenameSectionInput{CourseID: int64(s.courseID), SectionID: sectionID, Patch: domain.SectionPatch{Title: &input.Title}, ExpectedRevision: *input.ExpectedRevision})
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(RevisionResponse{ProgramRevision: result}, http.StatusOK)
}

type ReorderSectionsRequest struct {
	SectionIDs       []string `json:"section_ids" validate:"required,max=1000,dive,uuid"`
	ExpectedRevision *int64   `json:"expected_revision" validate:"required,gte=0"`
}

// ReorderSections godoc
// @Summary Изменить порядок разделов
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Accept json
// @Param request body ReorderSectionsRequest true "Параметры операции"
// @Success 200 {object} RevisionResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/sections/reorder [post]
func (h *LessonsHTTPHandler) ReorderSections(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var input ReorderSectionsRequest
	if err := decodeRequest(w, r, &input); err != nil {
		s.fail(err)
		return
	}
	ids, err := parseIDs(input.SectionIDs)
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.ReorderSections(s.ctx, s.userID, domain.ReorderSectionInput{CourseID: int64(s.courseID), SectionID: ids, ExpectedRevision: *input.ExpectedRevision})
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(RevisionResponse{ProgramRevision: result}, http.StatusOK)
}

// DeleteSection godoc
// @Summary Удалить пустой раздел
// @Tags lessons
// @Produce json
// @Security BearerAuth
// @Param course_id path int true "ID курса"
// @Param section_id path string true "UUID раздела"
// @Param expected_revision query int true "Ожидаемая ревизия программы, включая 0"
// @Success 200 {object} RevisionResponse
// @Failure 400 {object} core_http_response.ErrorResponse
// @Failure 401 {object} core_http_response.ErrorResponse
// @Failure 403 {object} core_http_response.ErrorResponse
// @Failure 404 {object} core_http_response.ErrorResponse
// @Failure 409 {object} core_http_response.ErrorResponse
// @Failure 503 {object} core_http_response.ErrorResponse
// @Router /themes/{course_id}/sections/{section_id} [delete]
func (h *LessonsHTTPHandler) DeleteSection(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	sectionID, err := parseID(r.PathValue("section_id"))
	if err != nil {
		s.fail(err)
		return
	}
	revision, err := deleteRevision(r)
	if err != nil {
		s.fail(err)
		return
	}
	result, err := h.service.DeleteSection(s.ctx, s.userID, s.courseID, sectionID, revision)
	if err != nil {
		s.fail(err)
		return
	}
	s.response.JSONResponse(RevisionResponse{ProgramRevision: result}, http.StatusOK)
}
