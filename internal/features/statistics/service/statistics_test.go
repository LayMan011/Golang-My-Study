package statistics_service

import (
	"context"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
)

func TestCalcStatistics(t *testing.T) {
	type testCase struct {
		name        string
		themes_user []domain.ThemeUser

		wantCreated   int
		wantCompleted int
		wantRate      *float64
		wantAvgTime   *time.Duration
	}

	start := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
	startAdd24 := start.Add(24 * time.Hour)
	startAdd72 := start.Add(72 * time.Hour)

	tests := []testCase{
		testCase{
			name:        "empty set",
			themes_user: nil,

			wantCreated:   0,
			wantCompleted: 0,
			wantRate:      nil,
			wantAvgTime:   nil,
		},
		testCase{
			name: "no completed themes_user",
			themes_user: []domain.ThemeUser{
				{AdditionAt: start},
				{AdditionAt: startAdd24},
			},

			wantCreated:   2,
			wantCompleted: 0,
			wantRate:      float64Ptr(0),
			wantAvgTime:   nil,
		},
		testCase{
			name: "all themes_user completed",
			themes_user: []domain.ThemeUser{
				{
					AdditionAt:  start,
					Completed:   true,
					CompletedAt: &startAdd24,
				},
				{
					AdditionAt:  start,
					Completed:   true,
					CompletedAt: &startAdd72,
				},
			},

			wantCreated:   2,
			wantCompleted: 2,
			wantRate:      float64Ptr(100),
			wantAvgTime:   durationPtr(48 * time.Hour),
		},
		testCase{
			name: "mixed completed and incomplete themes",
			themes_user: []domain.ThemeUser{
				domain.ThemeUser{
					AdditionAt:  start,
					Completed:   true,
					CompletedAt: &startAdd24,
				},
				domain.ThemeUser{AdditionAt: start},
				domain.ThemeUser{
					AdditionAt:  start,
					Completed:   true,
					CompletedAt: &startAdd72,
				},
				domain.ThemeUser{AdditionAt: start},
			},

			wantCreated:   4,
			wantCompleted: 2,
			wantRate:      float64Ptr(50),
			wantAvgTime:   durationPtr(48 * time.Hour),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := calcStatistics(test.themes_user)

			if got.ThemesCreated != test.wantCreated {
				t.Errorf("ThemesCreated = %d, want %d", got.ThemesCreated, test.wantCreated)
			}

			if got.ThemesCompleted != test.wantCompleted {
				t.Errorf("ThemesCompleted = %d, want %d", got.ThemesCompleted, test.wantCompleted)
			}

			if !equalFloat64Ptr(got.ThemesCompletedRate, test.wantRate) {
				t.Errorf("ThemesCompletedRate = %v, want %v", got.ThemesCompletedRate, test.wantRate)
			}

			if !equalDurationPtr(got.ThemesAverageCompletionTime, test.wantAvgTime) {
				t.Errorf("ThemesAverageCompletionTime = %v, want %v", got.ThemesAverageCompletionTime, test.wantAvgTime)
			}
		})
	}
}

func TestGetStatisticsRefreshesCompletionAfterLessonAdded(t *testing.T) {
	const courseID, enrollmentID, userID = 7, 101, 11
	additionAt := time.Date(2026, 2, 26, 10, 0, 0, 0, time.UTC)
	storedCompletedAt := additionAt.Add(24 * time.Hour)
	lessonCompletedAt := additionAt.Add(time.Hour)
	repository := statisticsRepositoryStub{{
		ID: enrollmentID, ThemeID: courseID, UserID: userID, AdditionAt: additionAt,
		Completed: true, CompletedAt: &storedCompletedAt, TotalLessons: 1, CompletedLessons: 1, Percentages: 100,
	}}

	progress := domain.ProgressSummary{
		CourseID: courseID, EnrollmentID: enrollmentID, TotalLessons: 1,
		CompletedLessons: 1, Percentage: 100, Completed: true, CompletedAt: &lessonCompletedAt,
	}
	calls := 0
	lessons := statisticsLessonsStub(func(_ context.Context, keys []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
		calls++
		if len(keys) != 1 || keys[0] != (domain.EnrollmentProgressKey{CourseID: courseID, EnrollmentID: enrollmentID}) {
			t.Fatalf("unexpected summary keys: %v", keys)
		}
		return []domain.ProgressSummary{progress}, nil
	})
	service := NewStatisticsService(repository, lessons)
	ownerID := userID

	before, err := service.GetStatistics(t.Context(), &ownerID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !before.ProgressAvailable || before.ThemesCreated != 1 || before.ThemesCompleted != 1 ||
		!equalDurationPtr(before.ThemesAverageCompletionTime, durationPtr(time.Hour)) {
		t.Fatalf("expected one completed enrollment with one hour from Lessons, got %+v", before)
	}

	progress.TotalLessons = 2
	progress.Percentage = 50
	progress.Completed = false
	progress.CompletedAt = nil

	after, err := service.GetStatistics(t.Context(), &ownerID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ProgressAvailable || after.ThemesCreated != before.ThemesCreated || after.ThemesCompleted != 0 ||
		!equalFloat64Ptr(after.ThemesCompletedRate, float64Ptr(0)) || after.ThemesAverageCompletionTime != nil {
		t.Fatalf("expected the same enrollment count, zero completions and no average time, got %+v", after)
	}
	if calls != 2 {
		t.Fatalf("expected fresh Lessons summaries for both requests, got %d calls", calls)
	}
	if stored := repository[0]; !stored.Completed || stored.CompletedAt == nil || !stored.CompletedAt.Equal(storedCompletedAt) {
		t.Fatalf("expected repository enrollment to remain completed, got %+v", stored)
	}
}

type statisticsRepositoryStub []domain.ThemeUser

func (r statisticsRepositoryStub) GetThemeUsers(context.Context, *int, *time.Time, *time.Time) ([]domain.ThemeUser, error) {
	return r, nil
}

type statisticsLessonsStub func(context.Context, []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error)

func (stub statisticsLessonsStub) GetProgressSummaries(ctx context.Context, keys []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
	return stub(ctx, keys)
}

func float64Ptr(value float64) *float64 {
	return &value
}

func durationPtr(value time.Duration) *time.Duration {
	return &value
}

func equalFloat64Ptr(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

func equalDurationPtr(a, b *time.Duration) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}
