package domain

import (
	"time"
	"github.com/google/uuid"
)

type Lesson struct {
	ID        uuid.UUID
	CourseID  int64
	Position  int32
	Title     string
	Body      string
	VideoURL  *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type LessonResult struct {
	Lesson          Lesson
	ProgramRevision int64
}

// LessonPatch: nil оставляет поле прежним, пустая VideoURL удаляет ссылку.
type LessonPatch struct {
	Title    *string
	Body     *string
	VideoURL *string
}

type CreateLessonInput struct {
	CourseID         int64
	LessonID         uuid.UUID
	Title            string
	Body             string
	VideoURL         string
	ExpectedRevision int64
	SectionID        uuid.UUID
}

type UpdateLessonInput struct {
	CourseID         int64
	LessonID         uuid.UUID
	Patch            LessonPatch
	ExpectedRevision int64
}

type MoveLessonInput struct {
	CourseID         int64
	LessonID         uuid.UUID
	TargetSectionID  uuid.UUID
	TargetPosition   uint32
	ExpectedRevision int64
}
