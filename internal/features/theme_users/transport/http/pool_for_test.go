package themes_user_transport_http

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	redispool "github.com/LayMan011/Golang-My-Study/internal/core/repository/redis/pool"
	"github.com/golang-jwt/jwt/v5"
)

type getThemesUserServiceStub struct {
	themes    []domain.ThemeUser
	gotUserID *int
	gotLimit  *int
	gotOffset *int
}

func (s *getThemesUserServiceStub) GetThemesUser(
	_ context.Context,
	userID *int,
	_ *int,
	limit *int,
	offset *int,
) ([]domain.ThemeUser, error) {
	s.gotUserID = userID
	s.gotLimit = limit
	s.gotOffset = offset

	start, end := 0, len(s.themes)
	if offset != nil {
		start = *offset
	}

	if limit != nil {
		end = start + *limit
	}

	if start >= len(s.themes) {
		return []domain.ThemeUser{}, nil
	}

	if end > len(s.themes) {
		end = len(s.themes)
	}

	return s.themes[start:end], nil
}

func (s *getThemesUserServiceStub) CreateThemeUser(
	ctx context.Context,
	themeUser domain.ThemeUser,
) (domain.ThemeUser, error) {
	return domain.ThemeUser{}, nil
}

func (s *getThemesUserServiceStub) GetThemeUser(
	ctx context.Context,
	id int,
) (domain.ThemeUser, error) {
	for _, row := range s.themes {
		if row.ID == id {
			return row, nil
		}
	}
	return domain.ThemeUser{}, coreerrors.ErrNotFound
}

func (s *getThemesUserServiceStub) DeleteThemeUser(
	ctx context.Context,
	actorID int,
	themeUserID int,
) error {
	return nil
}

type authSessionsStub struct {
	redispool.Pool
	tokens map[string]string
}

func (s authSessionsStub) HGetAll(_ context.Context, key string) (map[string]string, error) {
	if token, ok := s.tokens[key]; ok {
		return map[string]string{"access_token": token}, nil
	}
	return nil, nil
}

func testAuthSessions(t *testing.T, userIDs ...int) (authSessionsStub, map[int]string) {
	t.Helper()
	const secret = "theme-user-test-secret"
	t.Setenv("SECTER_KEY_FOR_JWT", secret)
	sessions := authSessionsStub{tokens: make(map[string]string)}
	tokens := make(map[int]string)
	for _, id := range userIDs {
		jti := fmt.Sprintf("session-%d", id)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256,
			domain.NewClaims(fmt.Sprintf("user%d", id), jti, id, time.Hour)).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		sessions.tokens["token:"+jti] = token
		tokens[id] = token
	}
	return sessions, tokens
}
