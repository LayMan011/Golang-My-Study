package statistics_transport_http

import (
	"fmt"
	"net/http"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	core_http_request "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/request"
	core_http_response "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/response"
)

const userIDQueryParam = "user_id"

type GetstatisticsResponse struct {
	ProgressStatus              string   `json:"progress_status" enums:"available,unavailable"`
	ThemesCreated               int      `json:"themes_created" example:"1"`
	ThemesCompleted             *int     `json:"themes_completed" example:"1" extensions:"x-nullable"`
	ThemesCompletedRate         *float64 `json:"themes_completed_rate" example:"100" extensions:"x-nullable"`
	ThemesAverageCompletionTime *string  `json:"themes_average_completion_time" example:"1m37.110886s" extensions:"x-nullable"`
}

func toDTOFromDomain(statistics domain.Statistics) GetstatisticsResponse {
	if !statistics.ProgressAvailable {
		return GetstatisticsResponse{ThemesCreated: statistics.ThemesCreated, ProgressStatus: "unavailable"}
	}
	var avgTime *string
	if statistics.ThemesAverageCompletionTime != nil {
		duration := statistics.ThemesAverageCompletionTime.String()
		avgTime = &duration
	}

	return GetstatisticsResponse{
		ProgressStatus:              "available",
		ThemesCreated:               statistics.ThemesCreated,
		ThemesCompleted:             &statistics.ThemesCompleted,
		ThemesCompletedRate:         statistics.ThemesCompletedRate,
		ThemesAverageCompletionTime: avgTime,
	}
}

// GetStatistics 	godoc
// @Summary 		Получить статистику
// @Description 	Возвращает статистику по записям на курсы. Завершение курса и дата завершения берутся из Lessons. Период фильтрует дату записи: from включительно, to исключительно. При временной недоступности Lessons возвращает themes_created и progress_status=unavailable. Поля завершения равны null. При передаче user_id нужен Bearer-токен этого пользователя. Без user_id возвращает общую статистику.
// @Tags 			statistics
// @Produce 		json
// @Param 			user_id query int false "ID пользователя из Bearer-токена"
// @Param 			from query string false "Начальная дата периода в формате YYYY-MM-DD"
// @Param 			to query string false "Конечная дата периода в формате YYYY-MM-DD"
// @Success 		200 {object} GetstatisticsResponse "Статистика успешно получена"
// @Failure 		400 {object} core_http_response.ErrorResponse "Bad request"
// @Failure 		401 {object} core_http_response.ErrorResponse
// @Failure 		403 {object} core_http_response.ErrorResponse
// @Failure 		500 {object} core_http_response.ErrorResponse "Internal server error"
// @Failure 		409 {object} core_http_response.ErrorResponse
// @Router 			/statistics [get]
func (h *StatisticsHTTPHandler) GetStatistics(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, from, to, err := getUserIDFromToQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get userID/from/to query params",
		)

		return
	}

	if userID != nil {
		actorID, ok := middleware.UserIDFromContext(ctx)
		if !ok {
			responseHandler.PublicErrorResponse(coreerrors.ErrUnauthenticated, "authentication required")
			return
		}

		if *userID != actorID {
			responseHandler.PublicErrorResponse(coreerrors.ErrPermissionDenied, "statistics belong to another user")
			return
		}
		userID = &actorID
	}

	statistics, err := h.statisticsService.GetStatistics(ctx, userID, from, to)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get statistics",
		)

		return
	}

	response := toDTOFromDomain(statistics)

	responseHandler.JSONResponse(response, http.StatusOK)
}

func getUserIDFromToQueryParams(r *http.Request) (*int, *time.Time, *time.Time, error) {
	const (
		fromQueryParamKey = "from"
		toQueryParamKey   = "to"
	)

	userIDValues := r.URL.Query()[userIDQueryParam]
	if len(userIDValues) > 1 || (len(userIDValues) == 1 && userIDValues[0] == "") {
		return nil, nil, nil, fmt.Errorf("user_id must be a single non-empty value: %w", coreerrors.ErrInvalidArgument)
	}
	
	userID, err := core_http_request.GetIntQueryParam(r, userIDQueryParam)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'user_id' query param: %w", err)
	}

	from, err := core_http_request.GetDateQueryParam(r, fromQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'from' query param: %w", err)
	}

	to, err := core_http_request.GetDateQueryParam(r, toQueryParamKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("get 'to' query param: %w", err)
	}

	return userID, from, to, nil
}
