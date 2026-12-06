package statistics_transport_http

import (
	"context"
	"net/http"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	core_http_server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
)

type StatisticsHTTPHandler struct {
	statisticsService StatisticsService
	auth              middleware.Middleware
}

type StatisticsService interface {
	GetStatistics(
		ctx context.Context,
		userID *int,
		from *time.Time,
		to *time.Time,
	) (domain.Statistics, error)
}

func NewStatisticsHTTPHandler(
	statisticsService StatisticsService,
	auth middleware.Middleware,
) *StatisticsHTTPHandler {
	return &StatisticsHTTPHandler{
		statisticsService: statisticsService,
		auth:              auth,
	}
}

func (h *StatisticsHTTPHandler) Routes() []core_http_server.Route {
	personal := h.auth(http.HandlerFunc(h.GetStatistics))
	return []core_http_server.Route{
		{
			Method: http.MethodGet,
			Path:   "/statistics",
			Handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has(userIDQueryParam) {
					personal.ServeHTTP(w, r)
					return
				}
				h.GetStatistics(w, r)
			},
		},
	}
}
