package lessons_service

import (
	"context"
	"fmt"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
)

func (s *LessonsService) course(ctx context.Context, userID, courseID int) (domain.Theme, error) {
	if userID <= 0 {
		return domain.Theme{}, coreerrors.ErrUnauthenticated
	}
	if courseID <= 0 {
		return domain.Theme{}, coreerrors.ErrInvalidArgument
	}
	theme, err := s.themes.GetTheme(ctx, courseID)
	if err != nil {
		return domain.Theme{}, fmt.Errorf("get course: %w", err)
	}
	return theme, nil
}

func (s *LessonsService) requireAuthor(ctx context.Context, authorID, courseID int) error {
	theme, err := s.course(ctx, authorID, courseID)
	if err != nil {
		return err
	}
	if theme.AuthorUserID != authorID {
		return coreerrors.ErrPermissionDenied
	}
	return nil
}

func (s *LessonsService) enrollment(ctx context.Context, userID, courseID int) (domain.ThemeUser, error) {
	limit := 2
	records, err := s.enrollments.GetThemesUser(ctx, &userID, &courseID, &limit, nil)
	if err != nil {
		return domain.ThemeUser{}, fmt.Errorf("get current enrollment: %w", err)
	}
	if len(records) == 0 {
		return domain.ThemeUser{}, coreerrors.ErrPermissionDenied
	}
	if len(records) != 1 {
		return domain.ThemeUser{}, fmt.Errorf("ambiguous enrollment: %w", coreerrors.ErrConflict)
	}
	record := records[0]
	if record.ID <= 0 || record.UserID != userID || record.ThemeID != courseID {
		return domain.ThemeUser{}, coreerrors.ErrPermissionDenied
	}
	return record, nil
}

func (s *LessonsService) requireReader(ctx context.Context, actorID, courseID int) error {
	theme, err := s.course(ctx, actorID, courseID)
	if err != nil {
		return err
	}
	if theme.AuthorUserID == actorID {
		return nil
	}
	_, err = s.enrollment(ctx, actorID, courseID)
	return err
}

func (s *LessonsService) requireEnrollment(ctx context.Context, actorID, courseID int) (domain.ThemeUser, error) {
	if _, err := s.course(ctx, actorID, courseID); err != nil {
		return domain.ThemeUser{}, err
	}
	return s.enrollment(ctx, actorID, courseID)
}
