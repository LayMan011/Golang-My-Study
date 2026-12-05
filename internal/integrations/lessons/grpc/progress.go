package lessonsgrpc

import (
	"context"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	lessonsv1 "github.com/diekinari/lessons/api/lessonspb/lessons/v1"
	"github.com/google/uuid"
)

func (c *Client) CompleteLesson(ctx context.Context, courseID, enrollmentID int64, lessonID uuid.UUID) (domain.Completion, error) {
	resp, err := invoke(c, ctx, "CompleteLesson", func(ctx context.Context) (*lessonsv1.CompleteLessonResponse, error) {
		return c.api.CompleteLesson(ctx, &lessonsv1.CompleteLessonRequest{CourseId: courseID, EnrollmentId: enrollmentID, LessonId: lessonID.String()})
	})
	if err != nil {
		return domain.Completion{}, err
	}
	if resp == nil {
		return domain.Completion{}, invalidResponse("missing CompleteLesson response")
	}
	id, err := parseUUID(resp.LessonId)
	if err != nil {
		return domain.Completion{}, err
	}
	at, err := requiredTime(resp.CompletedAt)
	if err != nil {
		return domain.Completion{}, err
	}
	return domain.Completion{LessonID: id, CompletedAt: at}, nil
}

func (c *Client) GetProgress(ctx context.Context, courseID, enrollmentID int64) (domain.Progress, error) {
	resp, err := invoke(c, ctx, "GetProgress", func(ctx context.Context) (*lessonsv1.GetProgressResponse, error) {
		return c.api.GetProgress(ctx, &lessonsv1.GetProgressRequest{CourseId: courseID, EnrollmentId: enrollmentID})
	})
	if err != nil {
		return domain.Progress{}, err
	}
	return toProgress(resp)
}

// GetProgressSummaries splits requests to respect the API limit of 100 enrollments.
// A failed batch returns an error rather than a partial result.
func (c *Client) GetProgressSummaries(ctx context.Context, enrollments []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error) {
	const batchSize = 100
	out := make([]domain.ProgressSummary, 0, len(enrollments))
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	for start := 0; start < len(enrollments); start += batchSize {
		end := start + batchSize
		if end > len(enrollments) {
			end = len(enrollments)
		}
		req := &lessonsv1.GetProgressSummariesRequest{Enrollments: make([]*lessonsv1.EnrollmentProgressKey, 0, end-start)}
		for _, key := range enrollments[start:end] {
			req.Enrollments = append(req.Enrollments, &lessonsv1.EnrollmentProgressKey{CourseId: key.CourseID, EnrollmentId: key.EnrollmentID})
		}
		resp, err := invoke(c, ctx, "GetProgressSummaries", func(ctx context.Context) (*lessonsv1.GetProgressSummariesResponse, error) {
			return c.api.GetProgressSummaries(ctx, req)
		})
		if err != nil {
			return nil, err
		}
		if resp == nil {
			return nil, invalidResponse("missing GetProgressSummaries response")
		}
		for _, item := range resp.Summaries {
			summary, err := toProgressSummary(item)
			if err != nil {
				return nil, err
			}
			out = append(out, summary)
		}
	}
	return out, nil
}

func (c *Client) DeleteEnrollmentProgress(ctx context.Context, courseID, enrollmentID int64) error {
	_, err := invoke(c, ctx, "DeleteEnrollmentProgress", func(ctx context.Context) (*lessonsv1.DeleteEnrollmentProgressResponse, error) {
		return c.api.DeleteEnrollmentProgress(ctx, &lessonsv1.DeleteEnrollmentProgressRequest{CourseId: courseID, EnrollmentId: enrollmentID})
	})
	return err
}
