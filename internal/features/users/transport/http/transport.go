package users_transport_http

import (
	"context"
	"net/http"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	core_http_middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	core_http_server "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/server"
)

type UsersHTTPHandler struct {
	auth        core_http_middleware.Middleware
	userService UserService
}

type UserService interface {
	CreateUser(
		ctx context.Context,
		user domain.User,
	) (domain.User, error)

	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]domain.User, error)

	GetUser(
		ctx context.Context,
		id int,
	) (domain.User, error)

	GetUserByEmail(
		ctx context.Context,
		email string,
	) (domain.User, error)

	DeleteUser(
		ctx context.Context,
		actorID int,
		id int,
	) error

	PatchUser(
		ctx context.Context,
		id int,
		patch domain.UserPatch,
	) (domain.User, error)

	Login(
		ctx context.Context,
		pair *domain.TokenPair,
	) error

	GenerateTokenPair(
		ctx context.Context,
		login string,
		userID int,
	) (*domain.TokenPair, error)
}

func NewUsersHTTPHandler(
	userService UserService,
	auth core_http_middleware.Middleware,
) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		auth:        auth,
		userService: userService,
	}
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetUSers,
			// Middleware: []core_http_middleware.Middleware{
			// 	core_http_middleware.Dummy("get users middleware"),
			// },
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/{id}",
			Handler: h.GetUser,
		},
		{
			Method:     http.MethodDelete,
			Path:       "/users/{id}",
			Handler:    h.DeleteUser,
			Middleware: []core_http_middleware.Middleware{h.auth},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users/{id}",
			Handler: h.PatchUser,
		},
		{
			Method:  http.MethodPost,
			Path:    "/users/login",
			Handler: h.LoginUser,
		},
	}
}
