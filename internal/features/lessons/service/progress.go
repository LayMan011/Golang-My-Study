package lessons_service

import (
	"context"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	"github.com/google/uuid"
)

func (s *LessonsService) CompleteLesson(ctx context.Context, actorID, courseID int, lessonID uuid.UUID) (domain.Completion, error) {
	enrollment, err := s.requireEnrollment(ctx, actorID, courseID)
	if err != nil {
		return domain.Completion{}, err
	}
	return s.lessonsClient.CompleteLesson(ctx, int64(courseID), int64(enrollment.ID), lessonID)
}

func (s *LessonsService) GetProgress(ctx context.Context, actorID, courseID int) (domain.Progress, error) {
	enrollment, err := s.requireEnrollment(ctx, actorID, courseID)
	if err != nil {
		return domain.Progress{}, err
	}
	return s.lessonsClient.GetProgress(ctx, int64(courseID), int64(enrollment.ID))
}

func (s *LessonsService) GetCourseProgram(ctx context.Context, actorID, courseID int) (domain.Program, error) {
	if err := s.requireReader(ctx, actorID, courseID); err != nil {
		return domain.Program{}, err
	}
	return s.lessonsClient.GetCourseProgram(ctx, int64(courseID))
}
