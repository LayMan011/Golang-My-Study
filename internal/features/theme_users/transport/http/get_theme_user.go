package themes_user_transport_http

import (
	"net/http"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	core_http_request "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/request"
	core_http_response "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response"
)

type GetThemeUserResponse ThemeUserDTOResponse

// GetThemeUser 	godoc
// @Summary			Получение темы пользователя
// @Description 	Возвращает запись текущего пользователя на курс по её ID с актуальными итогами Lessons. При временной недоступности Lessons возвращает сведения о записи, progress_status=unavailable и null в полях прогресса.
// @Tags			themes_user
// @Security 		BearerAuth
// @Produce 		json
// @Param 			id path int true "ID получаемой темы пользователя"
// @Success 		200 {object} GetThemeUserResponse "Тема пользователя успешно найдена"
// @Failure 		400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure			404 {object} core_http_response.ErrorResponse "ThemeUser not found"
// @Failure 		500 {object} core_http_response.ErrorResponse "Internal server error"
// @Failure 		409 {object} core_http_response.ErrorResponse
// @Failure 		401 {object} core_http_response.ErrorResponse
// @Failure 		403 {object} core_http_response.ErrorResponse
// @Router 			/themes_user/{id} [get]
func (h *ThemeUserHTTPHandler) GetThemeUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	themeuserID, err := core_http_request.GetInPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get themeUserID path value",
		)

		return
	}

	themeUserDomain, err := h.themeUserService.GetThemeUser(ctx, themeuserID)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get theme_user",
		)

		return
	}

	rows, err := h.courseResponses(ctx, []domain.ThemeUser{themeUserDomain})
	if err != nil {
		responseHandler.PublicErrorResponse(err, "could not load course progress")
		return
	}

	response := GetThemeUserResponse(rows[0])

	responseHandler.JSONResponse(response, http.StatusOK)
}
