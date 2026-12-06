package domain

import "github.com/google/uuid"

type ProgramState struct {
	CourseID int64
	Revision int64
	Deleted  bool
}

type EnrollmentState struct {
	EnrollmentID int64
	CourseID     int64
	Deleted      bool
}

type LessonSummary struct {
	ID        uuid.UUID
	SectionID uuid.UUID
	Title     string
	Position  int32
}

type SectionWithLessons struct {
	Section Section
	Lessons []LessonSummary
}

type Program struct {
	CourseID int64
	Revision int64
	Lessons  []LessonSummary
	Sections []SectionWithLessons
}
