package themes_user_service

import (
	"context"
	"fmt"

	core_errors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	core_logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	"go.uber.org/zap"
)

func (s *ThemeUserService) DeleteThemeUser(
	ctx context.Context,
	userID int,
	themeUserID int,
) error {
	if userID <= 0 {
		return core_errors.ErrUnauthenticated
	}

	if err := s.themeUserRepositoryPostgres.DeleteThemeUser(ctx, userID, themeUserID); err != nil {
		return fmt.Errorf("delete themeUser from repository: %w", err)
	}

	if err := s.themeUserRepositoryRedis.BumpThemesUserListVersion(ctx); err != nil {
		log := core_logger.FromContext(ctx)
		log.Warn("failed to invalidate themes_user list cache", zap.Error(err))
	}

	key := fmt.Sprintf("theme_user:%d", themeUserID)

	if err := s.themeUserRepositoryRedis.DeleteThemeUser(ctx, key); err != nil {
		log := core_logger.FromContext(ctx)
		log.Warn("failed to delete theme_user from cache", zap.Error(err))
	}

	return nil
}
