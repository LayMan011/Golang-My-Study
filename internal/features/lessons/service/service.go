package lessons_service

import (
	"context"
	"github.com/google/uuid"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
)

type LessonsClient interface {
	CreateLesson(context.Context, domain.CreateLessonInput) (domain.LessonResult, error)
	GetLesson(context.Context, int64, uuid.UUID) (domain.LessonResult, error)
	GetCourseProgram(context.Context, int64) (domain.Program, error)
	UpdateLesson(context.Context, domain.UpdateLessonInput) (domain.LessonResult, error)
	DeleteLesson(context.Context, int64, uuid.UUID, int64) (int64, error)
	ReorderLessons(context.Context, int64, uuid.UUID, []uuid.UUID, int64) (int64, error)
	CompleteLesson(context.Context, int64, int64, uuid.UUID) (domain.Completion, error)
	GetProgress(context.Context, int64, int64) (domain.Progress, error)
	GetProgressSummaries(context.Context, []domain.EnrollmentProgressKey) ([]domain.ProgressSummary, error)
	DeleteCourseContent(context.Context, int64) error
	DeleteEnrollmentProgress(context.Context, int64, int64) error

	CreateSection(context.Context, domain.CreateSectionInput) (domain.SectionResult, error)
	RenameSection(context.Context, domain.RenameSectionInput) (int64, error)
	ReorderSections(context.Context, domain.ReorderSectionInput) (int64, error)
	DeleteSection(context.Context, uuid.UUID, int64, int64) (int64, error)
	MoveLesson(context.Context, domain.MoveLessonInput) (int64, error)
}

// ThemeReader and EnrollmentReader use authoritative records for access checks.
type ThemeReader interface {
	GetTheme(context.Context, int) (domain.Theme, error)
}

type EnrollmentReader interface {
	GetThemesUser(context.Context, *int, *int, *int, *int) ([]domain.ThemeUser, error)
}

type LessonsService struct {
	lessonsClient LessonsClient
	themes        ThemeReader
	enrollments   EnrollmentReader
}

func NewLessonsService(client LessonsClient, themes ThemeReader, enrollments EnrollmentReader) *LessonsService {
	return &LessonsService{lessonsClient: client, themes: themes, enrollments: enrollments}
}
