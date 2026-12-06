package domain

import (
	"time"

	"github.com/google/uuid"
)

type Completion struct {
	LessonID    uuid.UUID
	CompletedAt time.Time
}

type LessonProgress struct {
	LessonID    uuid.UUID
	Completed   bool
	CompletedAt *time.Time
}

type Progress struct {
	CourseID         int64
	EnrollmentID     int64
	Revision         int64
	TotalLessons     int64
	CompletedLessons int64
	Percentage       uint32
	Completed        bool
	Lessons          []LessonProgress
	Sections         []SectionProgress
}

type SectionProgress struct {
	SectionID        uuid.UUID
	Title            string
	Position         uint32
	TotalLessons     int64
	CompletedLessons int64
	Percentage       uint32
	Completed        bool
	Lessons          []LessonProgress
}

const MaxProgressSummaries = 100

type EnrollmentProgressKey struct {
	CourseID     int64
	EnrollmentID int64
}

type ProgressSummary struct {
	CourseID         int64
	EnrollmentID     int64
	TotalLessons     int64
	CompletedLessons int64
	Percentage       uint32
	Completed        bool
	CompletedAt      *time.Time
}
