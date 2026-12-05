package lessonsgrpc

import (
	"context"
	"fmt"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	lessonsv1 "github.com/diekinari/lessons/api/lessonspb/lessons/v1"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func (c *Client) CreateLesson(ctx context.Context, input domain.CreateLessonInput) (domain.LessonResult, error) {
	if input.SectionID == uuid.Nil {
		return domain.LessonResult{}, fmt.Errorf("section_id is required: %w", coreerrors.ErrInvalidArgument)
	}
	req := &lessonsv1.CreateLessonRequest{
		CourseId: input.CourseID, LessonId: input.LessonID.String(), Title: input.Title, Body: input.Body,
		VideoUrl: input.VideoURL, ExpectedRevision: &input.ExpectedRevision, SectionId: input.SectionID.String()}
	resp, err := invoke(c, ctx, "CreateLesson", func(ctx context.Context) (*lessonsv1.CreateLessonResponse, error) {
		return c.api.CreateLesson(ctx, req)
	})
	if err != nil {
		return domain.LessonResult{}, err
	}
	if resp == nil {
		return domain.LessonResult{}, invalidResponse("missing CreateLesson response")
	}
	return toLessonResult(resp.Lesson, resp.ProgramRevision)
}

func (c *Client) GetLesson(ctx context.Context, courseID int64, lessonID uuid.UUID) (domain.LessonResult, error) {
	resp, err := invoke(c, ctx, "GetLesson", func(ctx context.Context) (*lessonsv1.GetLessonResponse, error) {
		return c.api.GetLesson(ctx, &lessonsv1.GetLessonRequest{CourseId: courseID, LessonId: lessonID.String()})
	})
	if err != nil {
		return domain.LessonResult{}, err
	}
	if resp == nil {
		return domain.LessonResult{}, invalidResponse("missing GetLesson response")
	}
	return toLessonResult(resp.Lesson, resp.ProgramRevision)
}

func (c *Client) GetCourseProgram(ctx context.Context, courseID int64) (domain.Program, error) {
	resp, err := invoke(c, ctx, "GetCourseProgram", func(ctx context.Context) (*lessonsv1.GetCourseProgramResponse, error) {
		return c.api.GetCourseProgram(ctx, &lessonsv1.GetCourseProgramRequest{CourseId: courseID})
	})
	if err != nil {
		return domain.Program{}, err
	}
	return toProgram(resp)
}

func (c *Client) UpdateLesson(ctx context.Context, input domain.UpdateLessonInput) (domain.LessonResult, error) {
	req := &lessonsv1.UpdateLessonRequest{CourseId: input.CourseID, LessonId: input.LessonID.String(),
		ExpectedRevision: &input.ExpectedRevision, UpdateMask: &fieldmaskpb.FieldMask{}}
	if input.Patch.Title != nil {
		req.Title = *input.Patch.Title
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "title")
	}
	if input.Patch.Body != nil {
		req.Body = *input.Patch.Body
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "body")
	}
	if input.Patch.VideoURL != nil {
		req.VideoUrl = *input.Patch.VideoURL
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "video_url")
	}
	if len(req.UpdateMask.Paths) == 0 {
		return domain.LessonResult{}, coreerrors.ErrInvalidArgument
	}
	resp, err := invoke(c, ctx, "UpdateLesson", func(ctx context.Context) (*lessonsv1.UpdateLessonResponse, error) {
		return c.api.UpdateLesson(ctx, req)
	})
	if err != nil {
		return domain.LessonResult{}, err
	}
	if resp == nil {
		return domain.LessonResult{}, invalidResponse("missing UpdateLesson response")
	}
	return toLessonResult(resp.Lesson, resp.ProgramRevision)
}

func (c *Client) DeleteLesson(ctx context.Context, courseID int64, lessonID uuid.UUID, revision int64) (int64, error) {
	resp, err := invoke(c, ctx, "DeleteLesson", func(ctx context.Context) (*lessonsv1.DeleteLessonResponse, error) {
		return c.api.DeleteLesson(ctx, &lessonsv1.DeleteLessonRequest{CourseId: courseID, LessonId: lessonID.String(), ExpectedRevision: &revision})
	})
	if err != nil {
		return 0, err
	}
	if resp == nil {
		return 0, invalidResponse("missing DeleteLesson response")
	}
	return resp.ProgramRevision, nil
}

func (c *Client) ReorderLessons(ctx context.Context, courseID int64, sectionID uuid.UUID, lessonIDs []uuid.UUID, revision int64) (int64, error) {
	if sectionID == uuid.Nil {
		return 0, fmt.Errorf("section_id is required: %w", coreerrors.ErrInvalidArgument)
	}
	req := &lessonsv1.ReorderLessonsRequest{CourseId: courseID, SectionId: sectionID.String(), LessonIds: uuidStrings(lessonIDs), ExpectedRevision: &revision}
	resp, err := invoke(c, ctx, "ReorderLessons", func(ctx context.Context) (*lessonsv1.ReorderLessonsResponse, error) {
		return c.api.ReorderLessons(ctx, req)
	})
	if err != nil {
		return 0, err
	}
	if resp == nil {
		return 0, invalidResponse("missing ReorderLessons response")
	}
	return resp.ProgramRevision, nil
}

func (c *Client) MoveLesson(ctx context.Context, input domain.MoveLessonInput) (int64, error) {
	resp, err := invoke(c, ctx, "MoveLesson", func(ctx context.Context) (*lessonsv1.MoveLessonResponse, error) {
		return c.api.MoveLesson(ctx, &lessonsv1.MoveLessonRequest{CourseId: input.CourseID, LessonId: input.LessonID.String(),
			TargetSectionId: input.TargetSectionID.String(), TargetPosition: input.TargetPosition, ExpectedRevision: &input.ExpectedRevision})
	})
	if err != nil {
		return 0, err
	}
	if resp == nil {
		return 0, invalidResponse("missing MoveLesson response")
	}
	return resp.ProgramRevision, nil
}

func (c *Client) DeleteCourseContent(ctx context.Context, courseID int64) error {
	_, err := invoke(c, ctx, "DeleteCourseContent", func(ctx context.Context) (*lessonsv1.DeleteCourseContentResponse, error) {
		return c.api.DeleteCourseContent(ctx, &lessonsv1.DeleteCourseContentRequest{CourseId: courseID})
	})
	return err
}

func uuidStrings(ids []uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}
