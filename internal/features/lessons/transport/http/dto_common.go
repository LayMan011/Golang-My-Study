package lessons_transport_http

import (
	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	"github.com/google/uuid"
	"time"
)

type LessonResponse struct {
	ID        uuid.UUID `json:"id"`
	CourseID  int64     `json:"course_id"`
	Position  int32     `json:"position"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	VideoURL  *string   `json:"video_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LessonResultResponse struct {
	Lesson          LessonResponse `json:"lesson"`
	ProgramRevision int64          `json:"program_revision"`
}

type RevisionResponse struct {
	ProgramRevision int64 `json:"program_revision"`
}

type SectionResponse struct {
	SectionID uuid.UUID `json:"section_id"`
	CourseID  int64     `json:"course_id"`
	Position  uint32    `json:"position"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SectionResultResponse struct {
	Section         SectionResponse `json:"section"`
	ProgramRevision int64           `json:"program_revision"`
}

type LessonSummaryResponse struct {
	ID        uuid.UUID `json:"id"`
	SectionID uuid.UUID `json:"section_id"`
	Title     string    `json:"title"`
	Position  int32     `json:"position"`
}

type SectionWithLessonsResponse struct {
	Section SectionResponse         `json:"section"`
	Lessons []LessonSummaryResponse `json:"lessons"`
}

type ProgramResponse struct {
	CourseID        int64                        `json:"course_id"`
	ProgramRevision int64                        `json:"program_revision"`
	Lessons         []LessonSummaryResponse      `json:"lessons"`
	Sections        []SectionWithLessonsResponse `json:"sections"`
}

type CompletionResponse struct {
	LessonID    uuid.UUID `json:"lesson_id"`
	CompletedAt time.Time `json:"completed_at"`
}

type LessonProgressResponse struct {
	LessonID    uuid.UUID  `json:"lesson_id"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at"`
}

type SectionProgressResponse struct {
	SectionID        uuid.UUID                `json:"section_id"`
	Title            string                   `json:"title"`
	Position         uint32                   `json:"position"`
	TotalLessons     int64                    `json:"total_lessons"`
	CompletedLessons int64                    `json:"completed_lessons"`
	Percentage       uint32                   `json:"percentage"`
	Completed        bool                     `json:"completed"`
	Lessons          []LessonProgressResponse `json:"lessons"`
}

type ProgressResponse struct {
	CourseID         int64                     `json:"course_id"`
	EnrollmentID     int64                     `json:"enrollment_id"`
	ProgramRevision  int64                     `json:"program_revision"`
	TotalLessons     int64                     `json:"total_lessons"`
	CompletedLessons int64                     `json:"completed_lessons"`
	Percentage       uint32                    `json:"percentage"`
	Completed        bool                      `json:"completed"`
	Lessons          []LessonProgressResponse  `json:"lessons"`
	Sections         []SectionProgressResponse `json:"sections"`
}

func lessonResultDTO(value domain.LessonResult) LessonResultResponse {
	v := value.Lesson
	return LessonResultResponse{Lesson: LessonResponse{ID: v.ID, CourseID: v.CourseID, Position: v.Position,
		Title: v.Title, Body: v.Body, VideoURL: v.VideoURL, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}, ProgramRevision: value.ProgramRevision}
}

func sectionDTO(v domain.Section) SectionResponse {
	return SectionResponse{SectionID: v.SectionID, CourseID: v.CourseID, Position: v.Position, Title: v.Title, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt}
}

func lessonSummariesDTO(values []domain.LessonSummary) []LessonSummaryResponse {
	out := make([]LessonSummaryResponse, 0, len(values))
	for _, v := range values {
		out = append(out, LessonSummaryResponse{ID: v.ID, SectionID: v.SectionID, Title: v.Title, Position: v.Position})
	}
	return out
}

func programDTO(v domain.Program) ProgramResponse {
	out := ProgramResponse{CourseID: v.CourseID, ProgramRevision: v.Revision, Lessons: lessonSummariesDTO(v.Lessons), Sections: make([]SectionWithLessonsResponse, 0, len(v.Sections))}
	for _, group := range v.Sections {
		out.Sections = append(out.Sections, SectionWithLessonsResponse{Section: sectionDTO(group.Section), Lessons: lessonSummariesDTO(group.Lessons)})
	}
	return out
}

func lessonProgressDTO(values []domain.LessonProgress) []LessonProgressResponse {
	out := make([]LessonProgressResponse, 0, len(values))
	for _, v := range values {
		out = append(out, LessonProgressResponse{LessonID: v.LessonID, Completed: v.Completed, CompletedAt: v.CompletedAt})
	}
	return out
}

func progressDTO(v domain.Progress) ProgressResponse {
	out := ProgressResponse{CourseID: v.CourseID, EnrollmentID: v.EnrollmentID, ProgramRevision: v.Revision,
		TotalLessons: v.TotalLessons, CompletedLessons: v.CompletedLessons, Percentage: v.Percentage, Completed: v.Completed,
		Lessons: lessonProgressDTO(v.Lessons), Sections: make([]SectionProgressResponse, 0, len(v.Sections))}
	for _, item := range v.Sections {
		out.Sections = append(out.Sections, SectionProgressResponse{SectionID: item.SectionID, Title: item.Title,
			Position: item.Position, TotalLessons: item.TotalLessons, CompletedLessons: item.CompletedLessons, Percentage: item.Percentage,
			Completed: item.Completed, Lessons: lessonProgressDTO(item.Lessons)})
	}
	return out
}
