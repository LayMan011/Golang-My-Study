package domain

import (
	"time"

	"github.com/google/uuid"
)

type Section struct {
	SectionID uuid.UUID
	CourseID  int64
	Position  uint32
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type SectionResult struct {
	Section         Section
	ProgramRevision int64
}

type SectionPatch struct {
	Title *string
}

type CreateSectionInput struct {
	SectionID        uuid.UUID
	CourseID         int64
	Title            string
	ExpectedRevision int64
}

type RenameSectionInput struct {
	CourseID         int64
	SectionID        uuid.UUID
	Patch            SectionPatch
	ExpectedRevision int64
}

type ReorderSectionInput struct {
	CourseID         int64
	SectionID        []uuid.UUID
	ExpectedRevision int64
}
