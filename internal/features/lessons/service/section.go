package lessons_service

import (
	"context"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	"github.com/google/uuid"
)

func (s *LessonsService) CreateSection(ctx context.Context, actorID int, input domain.CreateSectionInput) (domain.SectionResult, error) {
	if err := s.requireAuthor(ctx, actorID, int(input.CourseID)); err != nil {
		return domain.SectionResult{}, err
	}
	return s.lessonsClient.CreateSection(ctx, input)
}

func (s *LessonsService) RenameSection(ctx context.Context, actorID int, input domain.RenameSectionInput) (int64, error) {
	if err := s.requireAuthor(ctx, actorID, int(input.CourseID)); err != nil {
		return 0, err
	}
	return s.lessonsClient.RenameSection(ctx, input)
}

func (s *LessonsService) ReorderSections(ctx context.Context, actorID int, input domain.ReorderSectionInput) (int64, error) {
	if err := s.requireAuthor(ctx, actorID, int(input.CourseID)); err != nil {
		return 0, err
	}
	return s.lessonsClient.ReorderSections(ctx, input)
}

func (s *LessonsService) DeleteSection(ctx context.Context, actorID, courseID int, sectionID uuid.UUID, revision int64) (int64, error) {
	if err := s.requireAuthor(ctx, actorID, courseID); err != nil {
		return 0, err
	}
	return s.lessonsClient.DeleteSection(ctx, sectionID, int64(courseID), revision)
}
