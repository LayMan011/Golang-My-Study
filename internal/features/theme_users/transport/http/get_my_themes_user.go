package themes_user_transport_http

import (
	"net/http"

	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	response "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response"
)

// GetMyCourses 	godoc
// @Summary 		Получить записи текущего пользователя на курсы
// @Description 	Возвращает записи пользователя из токена с актуальными итогами Lessons. Если записей нет, возвращает пустой массив. При временной недоступности Lessons возвращает сведения о записи, progress_status=unavailable и null в полях прогресса.
// @Tags 			themes_user
// @Produce 		json
// @Security 		BearerAuth
// @Success 		200 {object} GetThemesUserResponse
// @Failure 		401 {object} response.ErrorResponse
// @Failure 		403 {object} response.ErrorResponse
// @Failure 		409 {object} response.ErrorResponse
// @Failure 		500 {object} response.ErrorResponse
// @Router 			/themes_user/me [get]
func (h *ThemeUserHTTPHandler) GetMyCourses(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	res := response.NewHTTPResponseHandler(logger.FromContext(ctx), w)

	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		res.PublicErrorResponse(coreerrors.ErrUnauthenticated, "authentication required")
		return
	}

	rows, err := h.themeUserService.GetThemesUser(ctx, &userID, nil, nil, nil)
	if err != nil {
		res.PublicErrorResponse(err, "could not load course enrollments")
		return
	}

	result, err := h.courseResponses(ctx, rows)
	if err != nil {
		res.PublicErrorResponse(err, "could not load course progress")
		return
	}

	res.JSONResponse(result, http.StatusOK)
}
