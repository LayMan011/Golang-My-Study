package themes_user_transport_http

import (
	"context"
	"net/http"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	core_http_middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	core_http_server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
	"github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/summary"
)

type ThemeUserHTTPHandler struct {
	auth             core_http_middleware.Middleware
	themeUserService ThemeUserService
	lessons          summary.Client
}

type ThemeUserService interface {
	CreateThemeUser(
		ctx context.Context,
		themeUser domain.ThemeUser,
	) (domain.ThemeUser, error)

	GetThemesUser(
		ctx context.Context,
		userID *int,
		themeID *int,
		first *int,
		last *int,
	) ([]domain.ThemeUser, error)

	GetThemeUser(
		ctx context.Context,
		id int,
	) (domain.ThemeUser, error)

	DeleteThemeUser(
		ctx context.Context,
		userID int,
		themeUserID int,
	) error
}

func NewThemeUserHTTPHandler(
	service ThemeUserService,
	auth core_http_middleware.Middleware,
	lessons summary.Client,
) *ThemeUserHTTPHandler {
	return &ThemeUserHTTPHandler{
		auth:             auth,
		themeUserService: service,
		lessons:          lessons,
	}
}

func (h *ThemeUserHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/themes_user",
			Handler: h.CreateThemeUser,
		},
		{
			Method:     http.MethodGet,
			Path:       "/themes_user",
			Handler:    h.GetThemesUser,
			Middleware: []core_http_middleware.Middleware{h.auth},
		},
		{
			Method:     http.MethodDelete,
			Path:       "/themes_user/{id}",
			Handler:    h.DeleteThemeUser,
			Middleware: []core_http_middleware.Middleware{h.auth},
		},
		{
			Method:     http.MethodGet,
			Path:       "/themes_user/{id}",
			Handler:    h.GetThemeUser,
			Middleware: []core_http_middleware.Middleware{h.auth},
		},
		{
			Method:     http.MethodGet,
			Path:       "/themes_user/me",
			Handler:    h.GetMyCourses,
			Middleware: []core_http_middleware.Middleware{h.auth},
		},
	}
}
