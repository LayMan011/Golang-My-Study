package lessonsgrpc

import (
	"context"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	lessonsv1 "github.com/diekinari/lessons/api/lessonspb/lessons/v1"
	"github.com/google/uuid"
)

func (c *Client) CreateSection(ctx context.Context, input domain.CreateSectionInput) (domain.SectionResult, error) {
	resp, err := invoke(c, ctx, "CreateSection", func(ctx context.Context) (*lessonsv1.CreateSectionResponse, error) {
		return c.api.CreateSection(ctx, &lessonsv1.CreateSectionRequest{SectionId: input.SectionID.String(), CourseId: input.CourseID,
			Title: input.Title, ExpectedRevision: &input.ExpectedRevision})
	})
	if err != nil {
		return domain.SectionResult{}, err
	}
	if resp == nil {
		return domain.SectionResult{}, invalidResponse("missing CreateSection response")
	}
	section, err := toSection(resp.Section)
	if err != nil {
		return domain.SectionResult{}, err
	}
	return domain.SectionResult{Section: section, ProgramRevision: resp.ProgramRevision}, nil
}

func (c *Client) RenameSection(ctx context.Context, input domain.RenameSectionInput) (int64, error) {
	if input.Patch.Title == nil {
		return 0, coreerrors.ErrInvalidArgument
	}
	resp, err := invoke(c, ctx, "RenameSection", func(ctx context.Context) (*lessonsv1.RenameSectionResponse, error) {
		return c.api.RenameSection(ctx, &lessonsv1.RenameSectionRequest{SectionId: input.SectionID.String(), CourseId: input.CourseID,
			Title: *input.Patch.Title, ExpectedRevision: &input.ExpectedRevision})
	})
	if err != nil {
		return 0, err
	}
	if resp == nil {
		return 0, invalidResponse("missing RenameSection response")
	}
	return resp.ProgramRevision, nil
}

func (c *Client) ReorderSections(ctx context.Context, input domain.ReorderSectionInput) (int64, error) {
	resp, err := invoke(c, ctx, "ReorderSections", func(ctx context.Context) (*lessonsv1.ReorderSectionsResponse, error) {
		return c.api.ReorderSections(ctx, &lessonsv1.ReorderSectionsRequest{CourseId: input.CourseID,
			SectionId: uuidStrings(input.SectionID), ExpectedRevision: &input.ExpectedRevision})
	})
	if err != nil {
		return 0, err
	}
	if resp == nil {
		return 0, invalidResponse("missing ReorderSections response")
	}
	return resp.ProgramRevision, nil
}

func (c *Client) DeleteSection(ctx context.Context, sectionID uuid.UUID, courseID, revision int64) (int64, error) {
	resp, err := invoke(c, ctx, "DeleteSection", func(ctx context.Context) (*lessonsv1.DeleteSectionResponse, error) {
		return c.api.DeleteSection(ctx, &lessonsv1.DeleteSectionRequest{SectionId: sectionID.String(), CourseId: courseID, ExpectedRevision: &revision})
	})
	if err != nil {
		return 0, err
	}
	if resp == nil {
		return 0, invalidResponse("missing DeleteSection response")
	}
	return resp.ProgramRevision, nil
}
