package lessonsgrpc

import (
	"context"
	"errors"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/LayMan011/Golang-My-Study/internal/core/domain"
	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	lessonsv1 "github.com/diekinari/lessons/api/lessonspb/lessons/v1"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func testClient(t *testing.T, handler func(context.Context, any, *grpc.UnaryServerInfo) (any, error)) *Client {
	t.Helper()
	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, _ grpc.UnaryHandler) (any, error) {
		return handler(ctx, req, info)
	}))
	lessonsv1.RegisterLessonsServiceServer(server, &lessonsv1.UnimplementedLessonsServiceServer{})
	go func() { _ = server.Serve(listener) }()
	conn, err := grpc.NewClient("passthrough:///lessons-test", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		server.Stop()
		_ = listener.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(); server.Stop(); _ = listener.Close() })
	return &Client{conn: conn, api: lessonsv1.NewLessonsServiceClient(conn), timeout: defaultTimeout}
}

func ptr[T any](value T) *T { return &value }

func TestRPCContract(t *testing.T) {
	id := uuid.MustParse("2409a750-a793-44da-a33c-65868b535572")
	sectionID := uuid.MustParse("75059680-48ab-4e22-af34-3299c2913b16")
	at := time.Date(2026, 12, 2, 12, 0, 0, 123, time.UTC)
	stamp := timestamppb.New(at)
	lesson := &lessonsv1.Lesson{Id: id.String(), CourseId: 7, Position: 1, Title: "Title", Body: "Body", CreatedAt: stamp, UpdatedAt: stamp}
	section := &lessonsv1.Section{SectionId: sectionID.String(), CourseId: 7, Position: 1, Title: "Section", CreatedAt: stamp, UpdatedAt: stamp}
	summary := &lessonsv1.LessonSummary{Id: id.String(), Position: 1, Title: "Title"}
	lessonResult := domain.LessonResult{Lesson: domain.Lesson{ID: id, CourseID: 7, Position: 1, Title: "Title", Body: "Body", CreatedAt: at, UpdatedAt: at}, ProgramRevision: 9}
	domainSection := domain.Section{SectionID: sectionID, CourseID: 7, Position: 1, Title: "Section", CreatedAt: at, UpdatedAt: at}
	domainSummary := domain.LessonSummary{ID: id, SectionID: sectionID, Position: 1, Title: "Title"}
	tests := []struct {
		name     string
		request  proto.Message
		response proto.Message
		call     func(*Client) (any, error)
		want     any
	}{
		{"CreateLesson", &lessonsv1.CreateLessonRequest{CourseId: 7, LessonId: id.String(), Title: "Title", Body: "Body", SectionId: sectionID.String(), ExpectedRevision: ptr(int64(0))},
			&lessonsv1.CreateLessonResponse{Lesson: lesson, ProgramRevision: 9},
			func(c *Client) (any, error) {
				return c.CreateLesson(context.Background(), domain.CreateLessonInput{CourseID: 7, LessonID: id, SectionID: sectionID, Title: "Title", Body: "Body"})
			}, lessonResult},
		{"GetLesson", &lessonsv1.GetLessonRequest{CourseId: 7, LessonId: id.String()}, &lessonsv1.GetLessonResponse{Lesson: lesson, ProgramRevision: 9},
			func(c *Client) (any, error) { return c.GetLesson(context.Background(), 7, id) }, lessonResult},
		{"GetCourseProgram", &lessonsv1.GetCourseProgramRequest{CourseId: 7},
			&lessonsv1.GetCourseProgramResponse{CourseId: 7, ProgramRevision: 9, Lessons: []*lessonsv1.LessonSummary{summary}, Sections: []*lessonsv1.SectionWithLessons{{Section: section, Lessons: []*lessonsv1.LessonSummary{summary}}}},
			func(c *Client) (any, error) { return c.GetCourseProgram(context.Background(), 7) },
			domain.Program{CourseID: 7, Revision: 9, Lessons: []domain.LessonSummary{domainSummary}, Sections: []domain.SectionWithLessons{{Section: domainSection, Lessons: []domain.LessonSummary{domainSummary}}}}},
		// An empty string clears the URL; absent title/body must not enter the mask.
		{"UpdateLesson", &lessonsv1.UpdateLessonRequest{CourseId: 7, LessonId: id.String(), ExpectedRevision: ptr(int64(8)), UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"video_url"}}},
			&lessonsv1.UpdateLessonResponse{Lesson: lesson, ProgramRevision: 9},
			func(c *Client) (any, error) {
				return c.UpdateLesson(context.Background(), domain.UpdateLessonInput{CourseID: 7, LessonID: id, ExpectedRevision: 8, Patch: domain.LessonPatch{VideoURL: ptr("")}})
			}, lessonResult},
		{"DeleteLesson", &lessonsv1.DeleteLessonRequest{CourseId: 7, LessonId: id.String(), ExpectedRevision: ptr(int64(8))}, &lessonsv1.DeleteLessonResponse{ProgramRevision: 9},
			func(c *Client) (any, error) { return c.DeleteLesson(context.Background(), 7, id, 8) }, int64(9)},
		{"ReorderLessons", &lessonsv1.ReorderLessonsRequest{CourseId: 7, SectionId: sectionID.String(), LessonIds: []string{id.String()}, ExpectedRevision: ptr(int64(8))}, &lessonsv1.ReorderLessonsResponse{ProgramRevision: 9},
			func(c *Client) (any, error) {
				return c.ReorderLessons(context.Background(), 7, sectionID, []uuid.UUID{id}, 8)
			}, int64(9)},
		{"CompleteLesson", &lessonsv1.CompleteLessonRequest{CourseId: 7, EnrollmentId: 19, LessonId: id.String()}, &lessonsv1.CompleteLessonResponse{LessonId: id.String(), CompletedAt: stamp},
			func(c *Client) (any, error) { return c.CompleteLesson(context.Background(), 7, 19, id) }, domain.Completion{LessonID: id, CompletedAt: at}},
		{"GetProgress", &lessonsv1.GetProgressRequest{CourseId: 7, EnrollmentId: 19},
			&lessonsv1.GetProgressResponse{CourseId: 7, EnrollmentId: 19, ProgramRevision: 9, TotalLessons: 2, CompletedLessons: 1, Percentage: 50,
				Lessons:  []*lessonsv1.LessonProgress{{LessonId: id.String()}},
				Sections: []*lessonsv1.SectionProgress{{SectionId: sectionID.String(), Title: "Section", Position: 1, TotalLessons: 2, CompletedLessons: 1, Percentage: 50, Lessons: []*lessonsv1.LessonProgress{{LessonId: id.String()}}}}},
			func(c *Client) (any, error) { return c.GetProgress(context.Background(), 7, 19) },
			domain.Progress{CourseID: 7, EnrollmentID: 19, Revision: 9, TotalLessons: 2, CompletedLessons: 1, Percentage: 50,
				Lessons: []domain.LessonProgress{{LessonID: id}}, Sections: []domain.SectionProgress{{SectionID: sectionID, Title: "Section", Position: 1, TotalLessons: 2, CompletedLessons: 1, Percentage: 50, Lessons: []domain.LessonProgress{{LessonID: id}}}}}},
		{"GetProgressSummaries", &lessonsv1.GetProgressSummariesRequest{Enrollments: []*lessonsv1.EnrollmentProgressKey{{CourseId: 7, EnrollmentId: 19}}},
			&lessonsv1.GetProgressSummariesResponse{Summaries: []*lessonsv1.ProgressSummary{{CourseId: 7, EnrollmentId: 19, TotalLessons: 1, CompletedLessons: 1, Percentage: 100, Completed: true, CompletedAt: stamp}}},
			func(c *Client) (any, error) {
				return c.GetProgressSummaries(context.Background(), []domain.EnrollmentProgressKey{{CourseID: 7, EnrollmentID: 19}})
			},
			[]domain.ProgressSummary{{CourseID: 7, EnrollmentID: 19, TotalLessons: 1, CompletedLessons: 1, Percentage: 100, Completed: true, CompletedAt: &at}}},
		{"DeleteCourseContent", &lessonsv1.DeleteCourseContentRequest{CourseId: 7}, &lessonsv1.DeleteCourseContentResponse{},
			func(c *Client) (any, error) { return nil, c.DeleteCourseContent(context.Background(), 7) }, nil},
		{"DeleteEnrollmentProgress", &lessonsv1.DeleteEnrollmentProgressRequest{CourseId: 7, EnrollmentId: 19}, &lessonsv1.DeleteEnrollmentProgressResponse{},
			func(c *Client) (any, error) { return nil, c.DeleteEnrollmentProgress(context.Background(), 7, 19) }, nil},
		{"CreateSection", &lessonsv1.CreateSectionRequest{CourseId: 7, SectionId: sectionID.String(), Title: "Section", ExpectedRevision: ptr(int64(0))}, &lessonsv1.CreateSectionResponse{Section: section, ProgramRevision: 9},
			func(c *Client) (any, error) {
				return c.CreateSection(context.Background(), domain.CreateSectionInput{CourseID: 7, SectionID: sectionID, Title: "Section"})
			}, domain.SectionResult{Section: domainSection, ProgramRevision: 9}},
		{"RenameSection", &lessonsv1.RenameSectionRequest{CourseId: 7, SectionId: sectionID.String(), Title: "New", ExpectedRevision: ptr(int64(8))}, &lessonsv1.RenameSectionResponse{ProgramRevision: 9},
			func(c *Client) (any, error) {
				return c.RenameSection(context.Background(), domain.RenameSectionInput{CourseID: 7, SectionID: sectionID, ExpectedRevision: 8, Patch: domain.SectionPatch{Title: ptr("New")}})
			}, int64(9)},
		{"ReorderSections", &lessonsv1.ReorderSectionsRequest{CourseId: 7, SectionId: []string{sectionID.String()}, ExpectedRevision: ptr(int64(8))}, &lessonsv1.ReorderSectionsResponse{ProgramRevision: 9},
			func(c *Client) (any, error) {
				return c.ReorderSections(context.Background(), domain.ReorderSectionInput{CourseID: 7, SectionID: []uuid.UUID{sectionID}, ExpectedRevision: 8})
			}, int64(9)},
		{"DeleteSection", &lessonsv1.DeleteSectionRequest{CourseId: 7, SectionId: sectionID.String(), ExpectedRevision: ptr(int64(8))}, &lessonsv1.DeleteSectionResponse{ProgramRevision: 9},
			func(c *Client) (any, error) { return c.DeleteSection(context.Background(), sectionID, 7, 8) }, int64(9)},
		{"MoveLesson", &lessonsv1.MoveLessonRequest{CourseId: 7, LessonId: id.String(), TargetSectionId: sectionID.String(), TargetPosition: 2, ExpectedRevision: ptr(int64(8))}, &lessonsv1.MoveLessonResponse{ProgramRevision: 9},
			func(c *Client) (any, error) {
				return c.MoveLesson(context.Background(), domain.MoveLessonInput{CourseID: 7, LessonID: id, TargetSectionID: sectionID, TargetPosition: 2, ExpectedRevision: 8})
			}, int64(9)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testClient(t, func(ctx context.Context, req any, info *grpc.UnaryServerInfo) (any, error) {
				if info.FullMethod != "/lessons.v1.LessonsService/"+tt.name {
					t.Errorf("unexpected method: %s", info.FullMethod)
				}
				if !proto.Equal(req.(proto.Message), tt.request) {
					t.Errorf("request: got %v, want %v", req, tt.request)
				}
				if _, ok := ctx.Deadline(); !ok {
					t.Error("RPC is missing a deadline")
				}
				return tt.response, nil
			})
			got, err := tt.call(c)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("result: got %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestTransportErrors(t *testing.T) {
	tests := []struct {
		code codes.Code
		want error
	}{
		{codes.NotFound, coreerrors.ErrNotFound}, {codes.InvalidArgument, coreerrors.ErrInvalidArgument},
		{codes.AlreadyExists, coreerrors.ErrConflict}, {codes.Aborted, coreerrors.ErrConflict},
		{codes.FailedPrecondition, coreerrors.ErrFailedPrecondition}, {codes.Unavailable, coreerrors.ErrLessonsUnavailable},
		{codes.ResourceExhausted, coreerrors.ErrResourceExhausted}, {codes.OutOfRange, coreerrors.ErrOutOfRange},
		{codes.Unauthenticated, coreerrors.ErrUnauthenticated}, {codes.PermissionDenied, coreerrors.ErrPermissionDenied},
		{codes.DeadlineExceeded, context.DeadlineExceeded}, {codes.Canceled, context.Canceled},
		{codes.Internal, coreerrors.ErrLessonsFailure},
	}
	for _, tt := range tests {
		t.Run(tt.code.String(), func(t *testing.T) {
			c := testClient(t, func(context.Context, any, *grpc.UnaryServerInfo) (any, error) {
				return nil, status.Error(tt.code, "remote error")
			})
			err := c.DeleteCourseContent(context.Background(), 7)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if _, ok := status.FromError(err); ok {
				t.Fatalf("transport error escaped adapter: %v", err)
			}
		})
	}
}

func TestMalformedResponse(t *testing.T) {
	c := testClient(t, func(context.Context, any, *grpc.UnaryServerInfo) (any, error) {
		return &lessonsv1.GetLessonResponse{Lesson: &lessonsv1.Lesson{Id: "bad-id"}}, nil
	})
	_, err := c.GetLesson(context.Background(), 7, uuid.New())
	if !errors.Is(err, coreerrors.ErrLessonsInvalidResponse) {
		t.Fatal(err)
	}
}

func TestEmptyPatchesDoNotCallRPC(t *testing.T) {
	c := &Client{} // Any RPC here would panic; empty patches must be rejected first.
	_, err := c.UpdateLesson(context.Background(), domain.UpdateLessonInput{})
	if !errors.Is(err, coreerrors.ErrInvalidArgument) {
		t.Fatal(err)
	}
	_, err = c.RenameSection(context.Background(), domain.RenameSectionInput{})
	if !errors.Is(err, coreerrors.ErrInvalidArgument) {
		t.Fatal(err)
	}
}

func TestProgressSummaryBatches(t *testing.T) {
	keys := make([]domain.EnrollmentProgressKey, 205)
	for i := range keys {
		keys[i] = domain.EnrollmentProgressKey{CourseID: 7, EnrollmentID: int64(i + 1)}
	}
	calls := 0
	c := testClient(t, func(_ context.Context, request any, _ *grpc.UnaryServerInfo) (any, error) {
		req := request.(*lessonsv1.GetProgressSummariesRequest)
		if len(req.Enrollments) > 100 {
			t.Error("API batch limit exceeded")
		}
		calls++
		resp := &lessonsv1.GetProgressSummariesResponse{}
		for _, key := range req.Enrollments {
			resp.Summaries = append(resp.Summaries, &lessonsv1.ProgressSummary{CourseId: key.CourseId, EnrollmentId: key.EnrollmentId})
		}
		return resp, nil
	})
	result, err := c.GetProgressSummaries(context.Background(), keys)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 3 || len(result) != len(keys) {
		t.Fatalf("calls=%d, results=%d", calls, len(result))
	}
	for i, value := range result {
		if value.EnrollmentID != keys[i].EnrollmentID {
			t.Fatal("batch order changed")
		}
	}
}

func TestCancellation(t *testing.T) {
	c := testClient(t, func(ctx context.Context, _ any, _ *grpc.UnaryServerInfo) (any, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.DeleteCourseContent(ctx, 7); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if err := c.DeleteCourseContent(ctx, 7); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

// A missing section must be rejected locally, before creating an RPC request.
func TestCreateLessonRequiresSection(t *testing.T) {
	c := &Client{} // An RPC would panic because there is no transport.
	_, err := c.CreateLesson(context.Background(), domain.CreateLessonInput{
		CourseID: 7,
		LessonID: uuid.New(),
		Title:    "Title",
		Body:     "Body",
	})
	if !errors.Is(err, coreerrors.ErrInvalidArgument) {
		t.Fatalf("got %v, want invalid argument", err)
	}
}
