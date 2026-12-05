package themes_user_service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	core_errors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	"go.uber.org/zap"
)

var (
	ErrRedisUnavailable       = errors.New("redis unavailable")
	ErrRedisConnectionRefused = errors.New("connection refused")
	ErrNotGoToCache           = errors.New("no cache")
)

func generate_themes_user() []domain.ThemeUser {
	return []domain.ThemeUser{
		domain.NewThemeUserUnitialized(1, 1),
		domain.NewThemeUserUnitialized(1, 1),
		domain.NewThemeUserUnitialized(1, 1),
		domain.ThemeUser{
			ID:               1,
			Version:          2,
			Completed:        false,
			AdditionAt:       time.Now(),
			CompletedAt:      nil,
			Percentages:      100,
			TotalLessons:     0,
			CompletedLessons: 0,
			ThemeID:          10,
			UserID:           2,
		},

		domain.ThemeUser{
			ID:               2,
			Version:          2,
			Completed:        false,
			AdditionAt:       time.Now(),
			CompletedAt:      nil,
			Percentages:      100,
			TotalLessons:     0,
			CompletedLessons: 0,
			ThemeID:          10,
			UserID:           2,
		},
	}
}

func Begin(redisErr error) (context.Context, *ThemeUserService, domain.ThemeUser) {
	ctx := core_logger.ToContext(
		context.Background(),
		&core_logger.Logger{Logger: zap.NewNop()},
	)

	inputTheme := domain.ThemeUser{
		ID:               6,
		Version:          2,
		Completed:        false,
		AdditionAt:       time.Now(),
		CompletedAt:      nil,
		Percentages:      100,
		TotalLessons:     0,
		CompletedLessons: 0,
		ThemeID:          10,
		UserID:           3,
	}

	state := &stubState{}

	postgres := &postgresRepoStub{
		themes_user: []domain.ThemeUser{},
		state:       state,

		getThemesUserCalls:    0,
		createThemesUserCalls: 0,
	}

	redis := &redisRepoStub{
		err:   redisErr,
		state: state,

		themeUserCache:  make(map[string]domain.ThemeUser),
		themesUserCache: make(map[string][]domain.ThemeUser),
		listVersion:     0,
	}

	service := &ThemeUserService{
		themeUserRepositoryPostgres: postgres,
		themeUserRepositoryRedis:    redis,
	}

	return ctx, service, inputTheme
}

func TestThemeUserService_CreateThemeUser(t *testing.T) {
	type testCase struct {
		name     string
		cacheErr error
	}

	tests := []testCase{
		testCase{
			name:     "cache miss",
			cacheErr: core_errors.ErrNotFound,
		},
		testCase{
			name:     "redis error",
			cacheErr: ErrRedisConnectionRefused,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, service, inputThemeUser := Begin(test.cacheErr)

			created, err := service.CreateThemeUser(ctx, inputThemeUser)
			if err != nil {
				t.Fatalf("CreateThemeUser() returned unexpected error: %v", err)
			}

			if !reflect.DeepEqual(created, inputThemeUser) {
				t.Errorf("CreateThemeUser() = %v, want %v", created, inputThemeUser)
			}
		})
	}
}

func TestThemeUserService_DeleteThemeUser(t *testing.T) {
	type testCase struct {
		name     string
		cacheErr error
	}

	tests := []testCase{
		testCase{
			name:     "cache miss",
			cacheErr: core_errors.ErrNotFound,
		},
		testCase{
			name:     "redis error",
			cacheErr: ErrRedisConnectionRefused,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, service, inputThemeUser := Begin(test.cacheErr)

			created, err := service.CreateThemeUser(ctx, inputThemeUser)
			if err != nil {
				t.Fatalf("CreateThemeUser() returned unexpected error: %v", err)
			}

			if err := service.DeleteThemeUser(ctx, created.UserID, created.ID); err != nil {
				t.Fatalf("DeleteThemeUser() returned unexpected error: %v", err)
			}
		})
	}
}

func TestThemeUserService_GetThemeUser(t *testing.T) {
	type testCase struct {
		name     string
		cacheErr error
	}

	tests := []testCase{
		testCase{
			name:     "cache miss",
			cacheErr: core_errors.ErrNotFound,
		},
		testCase{
			name:     "redis error",
			cacheErr: ErrRedisConnectionRefused,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, service, inputThemeUser := Begin(test.cacheErr)

			created, err := service.CreateThemeUser(ctx, inputThemeUser)
			if err != nil {
				t.Fatalf("CreateThemeUser() returned unexpected error: %v", err)
			}

			got, err := service.GetThemeUser(ctx, inputThemeUser.ID)
			if err != nil {
				t.Fatalf("GetThemeUser() returned unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, created) {
				t.Errorf("GetThemeUser() = %v, want %v", got, created)
			}
		})
	}
}

func TestThemeUserService_GetThemesUser(t *testing.T) {
	type testCase struct {
		name     string
		cacheErr error
	}

	tests := []testCase{
		testCase{
			name:     "cache miss",
			cacheErr: core_errors.ErrNotFound,
		},
		testCase{
			name:     "redis error",
			cacheErr: ErrRedisConnectionRefused,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, service, _ := Begin(test.cacheErr)
			themesUser := generate_themes_user()

			for _, themeUser := range themesUser {
				if _, err := service.CreateThemeUser(ctx, themeUser); err != nil {
					t.Fatalf("CreateThemeUser() returned unexpected error: %v", err)
				}
			}

			got, err := service.GetThemesUser(ctx, nil, nil, nil, nil)
			if err != nil {
				t.Fatalf("GetThemesUser() returned unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, themesUser) {
				t.Errorf("GetThemesUser() = %v, want %v", got, themesUser)
			}
		})
	}
}

func TestThemeUserService_PatchThemeUser(t *testing.T) {
	type testCase struct {
		name     string
		cacheErr error
	}

	tests := []testCase{
		testCase{
			name:     "cache miss",
			cacheErr: core_errors.ErrNotFound,
		},
		testCase{
			name:     "redis error",
			cacheErr: ErrRedisConnectionRefused,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, service, inputThemeUser := Begin(test.cacheErr)

			created, err := service.CreateThemeUser(ctx, inputThemeUser)
			if err != nil {
				t.Fatalf("CreateThemeUser() returned unexpected error: %v", err)
			}

			completed := false
			patch := domain.ThemeUserPatch{
				Completed: domain.Nullable[bool]{
					Set:   true,
					Value: &completed,
				},
			}

			got, err := service.PatchThemeUser(ctx, created.ID, patch)
			if err != nil {
				t.Fatalf("PatchThemeUser() returned unexpected error: %v", err)
			}

			if got.Completed != completed {
				t.Errorf("PatchThemeUser() Completed = %t, want %t", got.Completed, completed)
			}
		})
	}
}

func TestPatchThemeUser_TwiceInRow(t *testing.T) {
	ctx, service, theme_user := Begin(ErrNotGoToCache)

	created, err := service.CreateThemeUser(ctx, theme_user)
	if err != nil {
		t.Fatalf("CreateThemeUser() returned unexpected error: %v", err)
	}

	completed := false
	patch := domain.ThemeUserPatch{
		Completed: domain.Nullable[bool]{
			Set:   true,
			Value: &completed,
		},
	}

	theme_user_patch, err := service.PatchThemeUser(ctx, created.ID, patch)
	if err != nil {
		t.Fatalf("PatchThemeUser() returned unexpected error: %v", err)
	}

	if theme_user_patch.Completed != completed {
		t.Errorf("PatchThemeUser() Completed = %t, want %t", theme_user_patch.Completed, completed)
	}

	completed = true
	patch = domain.ThemeUserPatch{
		Completed: domain.Nullable[bool]{
			Set:   true,
			Value: &completed,
		},
	}

	theme_user_patch, err = service.PatchThemeUser(ctx, created.ID, patch)
	if err != nil {
		t.Fatalf("PatchThemeUser() returned unexpected error: %v", err)
	}

	if theme_user_patch.Completed != completed {
		t.Errorf("PatchThemeUser() Completed = %t, want %t", theme_user_patch.Completed, completed)
	}
}
