package lessonsgrpc

import (
	"math"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	lessonsv1 "github.com/diekinari/lessons/api/lessonspb/lessons/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func parseUUID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, invalidResponse("invalid UUID in Lessons response")
	}
	return id, nil
}

func requiredTime(value *timestamppb.Timestamp) (time.Time, error) {
	if value == nil {
		return time.Time{}, invalidResponse("missing timestamp in Lessons response")
	}
	if err := value.CheckValid(); err != nil {
		return time.Time{}, invalidResponse("invalid timestamp in Lessons response")
	}
	return value.AsTime(), nil
}

func optionalTime(value *timestamppb.Timestamp) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	at, err := requiredTime(value)
	if err != nil {
		return nil, err
	}
	return &at, nil
}

func lessonPosition(value uint32) (int32, error) {
	if value > math.MaxInt32 {
		return 0, invalidResponse("lesson position overflows int32")
	}
	return int32(value), nil
}

func toLessonResult(value *lessonsv1.Lesson, revision int64) (domain.LessonResult, error) {
	if value == nil {
		return domain.LessonResult{}, invalidResponse("missing lesson")
	}
	id, err := parseUUID(value.Id)
	if err != nil {
		return domain.LessonResult{}, err
	}
	position, err := lessonPosition(value.Position)
	if err != nil {
		return domain.LessonResult{}, err
	}
	created, err := requiredTime(value.CreatedAt)
	if err != nil {
		return domain.LessonResult{}, err
	}
	updated, err := requiredTime(value.UpdatedAt)
	if err != nil {
		return domain.LessonResult{}, err
	}
	var videoURL *string
	if value.VideoUrl != "" {
		url := value.VideoUrl
		videoURL = &url
	}
	return domain.LessonResult{
		Lesson: domain.Lesson{ID: id, CourseID: value.CourseId, Position: position,
			Title: value.Title, Body: value.Body, VideoURL: videoURL, CreatedAt: created, UpdatedAt: updated},
		ProgramRevision: revision,
	}, nil
}

func toSection(value *lessonsv1.Section) (domain.Section, error) {
	if value == nil {
		return domain.Section{}, invalidResponse("missing section")
	}
	id, err := parseUUID(value.SectionId)
	if err != nil {
		return domain.Section{}, err
	}
	created, err := requiredTime(value.CreatedAt)
	if err != nil {
		return domain.Section{}, err
	}
	updated, err := requiredTime(value.UpdatedAt)
	if err != nil {
		return domain.Section{}, err
	}
	return domain.Section{SectionID: id, CourseID: value.CourseId, Position: value.Position,
		Title: value.Title, CreatedAt: created, UpdatedAt: updated}, nil
}

func toLessonSummary(value *lessonsv1.LessonSummary, sectionID uuid.UUID) (domain.LessonSummary, error) {
	if value == nil {
		return domain.LessonSummary{}, invalidResponse("missing lesson summary")
	}
	id, err := parseUUID(value.Id)
	if err != nil {
		return domain.LessonSummary{}, err
	}
	position, err := lessonPosition(value.Position)
	if err != nil {
		return domain.LessonSummary{}, err
	}
	return domain.LessonSummary{ID: id, SectionID: sectionID, Title: value.Title, Position: position}, nil
}

func toProgram(value *lessonsv1.GetCourseProgramResponse) (domain.Program, error) {
	if value == nil {
		return domain.Program{}, invalidResponse("missing course program")
	}
	out := domain.Program{CourseID: value.CourseId, Revision: value.ProgramRevision,
		Lessons:  make([]domain.LessonSummary, 0, len(value.Lessons)),
		Sections: make([]domain.SectionWithLessons, 0, len(value.Sections))}
	// The flat protobuf list has no section IDs; recover them from nested groups.
	sectionsByLesson := make(map[uuid.UUID]uuid.UUID)
	for _, group := range value.Sections {
		if group == nil {
			return domain.Program{}, invalidResponse("missing section group")
		}
		section, err := toSection(group.Section)
		if err != nil {
			return domain.Program{}, err
		}
		item := domain.SectionWithLessons{Section: section, Lessons: make([]domain.LessonSummary, 0, len(group.Lessons))}
		for _, value := range group.Lessons {
			lesson, err := toLessonSummary(value, section.SectionID)
			if err != nil {
				return domain.Program{}, err
			}
			item.Lessons = append(item.Lessons, lesson)
			sectionsByLesson[lesson.ID] = section.SectionID
		}
		out.Sections = append(out.Sections, item)
	}
	for _, value := range value.Lessons {
		lesson, err := toLessonSummary(value, uuid.Nil)
		if err != nil {
			return domain.Program{}, err
		}
		lesson.SectionID = sectionsByLesson[lesson.ID]
		out.Lessons = append(out.Lessons, lesson)
	}
	return out, nil
}

func toLessonProgress(values []*lessonsv1.LessonProgress) ([]domain.LessonProgress, error) {
	out := make([]domain.LessonProgress, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, invalidResponse("missing lesson progress")
		}
		id, err := parseUUID(value.LessonId)
		if err != nil {
			return nil, err
		}
		at, err := optionalTime(value.CompletedAt)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.LessonProgress{LessonID: id, Completed: value.Completed, CompletedAt: at})
	}
	return out, nil
}

func toProgress(value *lessonsv1.GetProgressResponse) (domain.Progress, error) {
	if value == nil {
		return domain.Progress{}, invalidResponse("missing progress")
	}
	lessons, err := toLessonProgress(value.Lessons)
	if err != nil {
		return domain.Progress{}, err
	}
	out := domain.Progress{CourseID: value.CourseId, EnrollmentID: value.EnrollmentId, Revision: value.ProgramRevision,
		TotalLessons: int64(value.TotalLessons), CompletedLessons: int64(value.CompletedLessons),
		Percentage: value.Percentage, Completed: value.Completed, Lessons: lessons,
		Sections: make([]domain.SectionProgress, 0, len(value.Sections))}
	for _, value := range value.Sections {
		if value == nil {
			return domain.Progress{}, invalidResponse("missing section progress")
		}
		id, err := parseUUID(value.SectionId)
		if err != nil {
			return domain.Progress{}, err
		}
		lessons, err := toLessonProgress(value.Lessons)
		if err != nil {
			return domain.Progress{}, err
		}
		out.Sections = append(out.Sections, domain.SectionProgress{SectionID: id, Title: value.Title, Position: value.Position,
			TotalLessons: int64(value.TotalLessons), CompletedLessons: int64(value.CompletedLessons),
			Percentage: value.Percentage, Completed: value.Completed, Lessons: lessons})
	}
	return out, nil
}

func toProgressSummary(value *lessonsv1.ProgressSummary) (domain.ProgressSummary, error) {
	if value == nil {
		return domain.ProgressSummary{}, invalidResponse("missing progress summary")
	}
	at, err := optionalTime(value.CompletedAt)
	if err != nil {
		return domain.ProgressSummary{}, err
	}
	return domain.ProgressSummary{CourseID: value.CourseId, EnrollmentID: value.EnrollmentId,
		TotalLessons: int64(value.TotalLessons), CompletedLessons: int64(value.CompletedLessons),
		Percentage: value.Percentage, Completed: value.Completed, CompletedAt: at}, nil
}
