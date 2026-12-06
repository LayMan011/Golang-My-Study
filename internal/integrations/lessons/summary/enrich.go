package summary

import (
	"context"
	"errors"
	"fmt"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
)

type Client interface {
	GetProgressSummaries(
		context.Context,
		[]domain.EnrollmentProgressKey,
	) ([]domain.ProgressSummary, error)
}

// IsUnavailable reports an upstream failure for which callers can serve enrollment metadata.
func IsUnavailable(err error) bool {
	return errors.Is(err, coreerrors.ErrLessonsUnavailable) ||
		errors.Is(err, coreerrors.ErrLessonsInvalidResponse) ||
		errors.Is(err, coreerrors.ErrLessonsFailure) ||
		errors.Is(err, coreerrors.ErrResourceExhausted) ||
		errors.Is(err, context.DeadlineExceeded)
}

func Enrich(ctx context.Context, client Client, rows []domain.ThemeUser) ([]domain.ThemeUser, error) {
	out := make([]domain.ThemeUser, len(rows))
	copy(out, rows)
	if len(out) == 0 {
		return out, nil
	}

	keys := make([]domain.EnrollmentProgressKey, 0, len(rows))
	byKey := make(map[domain.EnrollmentProgressKey]domain.ProgressSummary, len(rows))
	for _, row := range rows {
		key := enrollmentKey(row)
		if _, exists := byKey[key]; !exists {
			keys = append(keys, key)
			byKey[key] = domain.ProgressSummary{}
		}
	}

	summaries, err := client.GetProgressSummaries(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("get Lessons progress summaries: %w", err)
	}

	for _, item := range summaries {
		key := domain.EnrollmentProgressKey{CourseID: item.CourseID, EnrollmentID: item.EnrollmentID}
		current, expected := byKey[key]
		if !expected || current.EnrollmentID != 0 {
			return nil, fmt.Errorf("unexpected or duplicate summary for %v: %w", key, coreerrors.ErrLessonsInvalidResponse)
		}
		byKey[key] = item
	}

	for i := range out {
		row := &out[i]
		key := enrollmentKey(*row)
		item := byKey[key]
		if item.EnrollmentID == 0 {
			return nil, fmt.Errorf("missing summary for %v: %w", key, coreerrors.ErrLessonsInvalidResponse)
		}
		row.TotalLessons = int(item.TotalLessons)
		row.CompletedLessons = int(item.CompletedLessons)
		row.Percentages = int(item.Percentage)
		row.Completed = item.Completed
		row.CompletedAt = item.CompletedAt
	}
	return out, nil
}

func enrollmentKey(row domain.ThemeUser) domain.EnrollmentProgressKey {
	return domain.EnrollmentProgressKey{CourseID: int64(row.ThemeID), EnrollmentID: int64(row.ID)}
}
