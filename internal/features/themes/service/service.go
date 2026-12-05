package themes_service

import (
	"context"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
)

type ThemeService struct {
	themeRepositoryPostgres ThemeRepositoryPostgres
	themeRepositoryRedis    ThemeRepositoryRedis
	themeUserCachePostgres  ThemeUserCachePostgres
	themeUserCacheRedis     ThemeUserCacheRedis
}

type ThemeUserCachePostgres interface {
	GetIDsByThemeID(
		ctx context.Context,
		themeID int,
	) ([]int, error)
}

type ThemeUserCacheRedis interface {
	InvalidateByIDs(
		ctx context.Context,
		ids []int,
	) error
}

type ThemeRepositoryRedis interface {
	SaveTheme(
		ctx context.Context,
		key string,
		value domain.Theme,
	) error

	GetTheme(
		ctx context.Context,
		key string,
	) (domain.Theme, error)

	DeleteTheme(
		ctx context.Context,
		key string,
	) error

	SaveThemes(
		ctx context.Context,
		key string,
		themes []domain.Theme,
	) error

	GetThemes(
		ctx context.Context,
		key string,
	) ([]domain.Theme, error)

	PatchTheme(
		ctx context.Context,
		id int,
		patch domain.ThemePatch,
	) error

	GetThemesListVersion(
		ctx context.Context,
	) (int64, error)

	BumpThemesListVersion(
		ctx context.Context,
	) error
}

type ThemeRepositoryPostgres interface {
	CreateTheme(
		ctx context.Context,
		theme domain.Theme,
	) (domain.Theme, error)

	GetThemes(
		ctx context.Context,
		userID *int,
		limit *int,
		offset *int,
	) ([]domain.Theme, error)

	GetTheme(
		ctx context.Context,
		id int,
	) (domain.Theme, error)

	DeleteTheme(
		ctx context.Context,
		userID int,
		id int,
	) error

	PatchTheme(
		ctx context.Context,
		id int,
		theme domain.Theme,
	) (domain.Theme, error)
}

func NewThemeService(
	themeRepositoryPostgres ThemeRepositoryPostgres,
	themeRepositoryRedis ThemeRepositoryRedis,
	themeUserCachePostgres ThemeUserCachePostgres,
	themeUserCacheRedis ThemeUserCacheRedis,
) *ThemeService {
	return &ThemeService{
		themeRepositoryPostgres: themeRepositoryPostgres,
		themeRepositoryRedis:    themeRepositoryRedis,
		themeUserCachePostgres:  themeUserCachePostgres,
		themeUserCacheRedis:     themeUserCacheRedis,
	}
}
