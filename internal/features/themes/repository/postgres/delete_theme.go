package themes_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
)

func (r *ThemeRepository) DeleteTheme(
	ctx context.Context,
	userID int,
	id int,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	WITH deleted AS (
		DELETE FROM progress.themes
		WHERE id = $1 AND author_user_id = $2
		RETURNING id
	)
	SELECT EXISTS (SELECT 1 FROM deleted),
	       EXISTS (SELECT 1 FROM progress.themes WHERE id = $1);
	`

	var deleted, exists bool
	if err := r.pool.QueryRow(ctx, query, id, userID).Scan(&deleted, &exists); err != nil {
		return fmt.Errorf("delete themes: %w", err)
	}
	if deleted {
		return nil
	}
	if exists {
		return core_errors.ErrPermissionDenied
	}
	return core_errors.ErrNotFound
}
