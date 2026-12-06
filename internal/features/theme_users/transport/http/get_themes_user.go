package themes_user_transport_http

import (
	"fmt"
	"net/http"

	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	core_http_request "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/request"
	core_http_response "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response"
)

type GetThemesUserResponse []ThemeUserDTOResponse

// GetThemes	godoc
// @Summary		Список тем пользователя
// @Description Возвращает список записей текущего пользователя на курсы с актуальными итогами Lessons и опциональной пагинацией. При временной недоступности Lessons возвращает сведения о записи, progress_status=unavailable и null в полях прогресса.
// @Tags		themes_user
// @Security 	BearerAuth
// @Produce 	json
// @Param		user_id query int false "ID текущего пользователя из токена"
// @Param		theme_id query int false "Фильтрация задач по ID темы"
// @Param 		limit query int false "Размер страницы с темами пользователя"
// @Param 		offset query int false "Смещение страницы с темами пользователя"
// @Success 	200 {object} GetThemesUserResponse "Успешное получение списка тем пользователя"
// @Failure 	401 {object} core_http_response.ErrorResponse
// @Failure 	403 {object} core_http_response.ErrorResponse
// @Failure 	400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure 	500 {object} core_http_response.ErrorResponse "Internal server error"
// @Failure 	409 {object} core_http_response.ErrorResponse
// @Router 		/themes_user [get]
func (h *ThemeUserHTTPHandler) GetThemesUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	actorID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		responseHandler.PublicErrorResponse(coreerrors.ErrUnauthenticated, "authentication required")
		return
	}

	userID, themeID, limit, offset, err := getUserIDThemeIDLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get userId/themeID/limit/offset query params",
		)

		return
	}

	if userID != nil && *userID != actorID {
		responseHandler.PublicErrorResponse(coreerrors.ErrPermissionDenied, "course enrollments belong to another user")
		return
	}

	themesUserDomain, err := h.themeUserService.GetThemesUser(ctx, &actorID, themeID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get themes_user",
		)

		return
	}

	rows, err := h.courseResponses(ctx, themesUserDomain)
	if err != nil {
		responseHandler.PublicErrorResponse(err, "could not load course progress")
		return
	}

	response := GetThemesUserResponse(rows)

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getUserIDThemeIDLimitOffsetQueryParams(r *http.Request) (*int, *int, *int, *int, error) {
	const (
		userIDQueryParamKey  = "user_id"
		themeIDQueryParamKey = "theme_id"
		limitQueryParamKey   = "limit"
		offsetQueryParamKey  = "offset"
	)

	userID, err := core_http_request.GetIntQueryParam(r, userIDQueryParamKey)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("get 'user_id' query param: %w", err)
	}

	themeID, err := core_http_request.GetIntQueryParam(r, themeIDQueryParamKey)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("get 'user_id' query param: %w", err)
	}

	first, err := core_http_request.GetIntQueryParam(r, limitQueryParamKey)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	last, err := core_http_request.GetIntQueryParam(r, offsetQueryParamKey)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return userID, themeID, first, last, nil
}
