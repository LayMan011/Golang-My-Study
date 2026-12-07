package themes_user_transport_http

import (
	"context"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	logger "github.com/LayMan011/Golang-My-Study/internal/core/logger"
	middleware "github.com/LayMan011/Golang-My-Study/internal/core/transport/http/middleware"
	"github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/summary"
	"go.uber.org/zap"
)

type ThemeUserDTOResponse struct {
	ProgressStatus   string     `json:"progress_status" enums:"available,unavailable"`
	ID               int        `json:"id" example:"1"`
	Version          int        `json:"version" example:"2"`
	Completed        *bool      `json:"completed" example:"false" extensions:"x-nullable"`
	AdditionAt       time.Time  `json:"addition_at" example:"2026-02-26T10:30:00Z"`
	CompletedAt      *time.Time `json:"completed_at" example:"null" extensions:"x-nullable"`
	Percentages      *int       `json:"percentages" example:"0" extensions:"x-nullable"`
	TotalLessons     *int       `json:"total_lessons" example:"50" extensions:"x-nullable"`
	CompletedLessons *int       `json:"completed_lessons" example:"25" extensions:"x-nullable"`
	ThemeID          int        `json:"theme_id" example:"3"`
	UserID           int        `json:"user_id" example:"4"`
}

func themeUserDTOFromDomain(theme domain.ThemeUser, available bool) ThemeUserDTOResponse {
	result := ThemeUserDTOResponse{
		ProgressStatus: "unavailable",
		ID:             theme.ID,
		Version:        theme.Version,
		AdditionAt:     theme.AdditionAt,
		ThemeID:        theme.ThemeID,
		UserID:         theme.UserID,
	}
	if available {
		result.ProgressStatus = "available"
		result.Completed = &theme.Completed
		result.CompletedAt = theme.CompletedAt
		result.Percentages = &theme.Percentages
		result.TotalLessons = &theme.TotalLessons
		result.CompletedLessons = &theme.CompletedLessons
	}
	return result
}

func (h *ThemeUserHTTPHandler) courseResponses(ctx context.Context, rows []domain.ThemeUser) ([]ThemeUserDTOResponse, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, coreerrors.ErrUnauthenticated
	}
	for _, row := range rows {
		if row.UserID != userID {
			return nil, coreerrors.ErrPermissionDenied
		}
	}

	enriched, err := summary.Enrich(ctx, h.lessons, rows)
	if err == nil {
		return themesUserDTOsFromDomains(enriched, true), nil
	}

	if ctx.Err() != nil || !summary.IsUnavailable(err) {
		return nil, err
	}

	logger.FromContext(ctx).Warn("course progress temporarily unavailable", zap.Error(err))
	return themesUserDTOsFromDomains(rows, false), nil
}

func themesUserDTOsFromDomains(themes []domain.ThemeUser, available bool) []ThemeUserDTOResponse {
	dtos := make([]ThemeUserDTOResponse, len(themes))
	for i, theme := range themes {
		dtos[i] = themeUserDTOFromDomain(theme, available)
	}

	return dtos
}
