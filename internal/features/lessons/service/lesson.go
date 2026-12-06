package lessons_service

import (
	"context"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	"github.com/google/uuid"
)

func (s *LessonsService) CreateLesson(ctx context.Context, actorID int, input domain.CreateLessonInput) (domain.LessonResult, error) {
	if err := s.requireAuthor(ctx, actorID, int(input.CourseID)); err != nil {
		return domain.LessonResult{}, err
	}
	return s.lessonsClient.CreateLesson(ctx, input)
}

func (s *LessonsService) GetLesson(ctx context.Context, actorID, courseID int, lessonID uuid.UUID) (domain.LessonResult, error) {
	if err := s.requireReader(ctx, actorID, courseID); err != nil {
		return domain.LessonResult{}, err
	}
	return s.lessonsClient.GetLesson(ctx, int64(courseID), lessonID)
}

func (s *LessonsService) UpdateLesson(ctx context.Context, actorID int, input domain.UpdateLessonInput) (domain.LessonResult, error) {
	if err := s.requireAuthor(ctx, actorID, int(input.CourseID)); err != nil {
		return domain.LessonResult{}, err
	}
	return s.lessonsClient.UpdateLesson(ctx, input)
}

func (s *LessonsService) DeleteLesson(ctx context.Context, actorID, courseID int, lessonID uuid.UUID, revision int64) (int64, error) {
	if err := s.requireAuthor(ctx, actorID, courseID); err != nil {
		return 0, err
	}
	return s.lessonsClient.DeleteLesson(ctx, int64(courseID), lessonID, revision)
}

func (s *LessonsService) MoveLesson(ctx context.Context, actorID int, input domain.MoveLessonInput) (int64, error) {
	if err := s.requireAuthor(ctx, actorID, int(input.CourseID)); err != nil {
		return 0, err
	}
	return s.lessonsClient.MoveLesson(ctx, input)
}

func (s *LessonsService) ReorderLessons(ctx context.Context, actorID, courseID int, sectionID uuid.UUID, lessonIDs []uuid.UUID, revision int64) (int64, error) {
	if err := s.requireAuthor(ctx, actorID, courseID); err != nil {
		return 0, err
	}
	return s.lessonsClient.ReorderLessons(ctx, int64(courseID), sectionID, lessonIDs, revision)
}
