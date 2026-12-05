package cleanup

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Kind string

const (
	Course       Kind = "course"
	Enrollment   Kind = "enrollment"
	claimLease        = 30 * time.Second
	pollInterval      = time.Second
)

var ErrNoEvent = errors.New("no pending lessons cleanup")

type Event struct {
	ID           int64
	Kind         Kind
	CourseID     int64
	EnrollmentID int64
	Attempts     int
	ClaimToken   uuid.UUID
}

type Store interface {
	Claim(context.Context, time.Duration) (Event, error)
	Complete(context.Context, Event) error
	Retry(context.Context, Event, time.Duration, string) error
}

type LessonsClient interface {
	DeleteCourseContent(context.Context, int64) error
	DeleteEnrollmentProgress(context.Context, int64, int64) error
}

type Worker struct {
	store   Store
	lessons LessonsClient
	log     *zap.Logger
}

func NewWorker(store Store, lessons LessonsClient, log *zap.Logger) *Worker {
	return &Worker{store: store, lessons: lessons, log: log}
}

// Run processes the queue until cancellation; transient failures remain durable.
func (w *Worker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		found, err := w.ProcessOne(ctx)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			w.log.Warn("lessons cleanup deferred", zap.Error(err))
		}
		if found && err == nil {
			continue
		}
		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

// ProcessOne claims a leased event. A restart or failed acknowledgement may
// redeliver it; both cleanup RPCs are idempotent and safe to repeat.
func (w *Worker) ProcessOne(ctx context.Context) (bool, error) {
	event, err := w.store.Claim(ctx, claimLease)
	if errors.Is(err, ErrNoEvent) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("claim cleanup: %w", err)
	}
	switch event.Kind {
	case Course:
		err = w.lessons.DeleteCourseContent(ctx, event.CourseID)
	case Enrollment:
		err = w.lessons.DeleteEnrollmentProgress(ctx, event.CourseID, event.EnrollmentID)
	default:
		err = fmt.Errorf("unknown cleanup kind %q", event.Kind)
	}
	if err != nil {
		message := []rune(err.Error())
		if len(message) > 2048 {
			message = message[:2048]
		}
		retryErr := w.store.Retry(ctx, event, retryDelay(event.Attempts), string(message))
		if retryErr != nil {
			err = errors.Join(err, fmt.Errorf("persist retry: %w", retryErr))
		}
		return true, fmt.Errorf("cleanup event %d (%s, course %d, enrollment %d): %w", event.ID, event.Kind, event.CourseID, event.EnrollmentID, err)
	}
	if err := w.store.Complete(ctx, event); err != nil {
		return true, fmt.Errorf("ack cleanup event %d: %w", event.ID, err)
	}
	return true, nil
}

func retryDelay(attempts int) time.Duration {
	delay := time.Second
	for i := 1; i < attempts && delay < 5*time.Minute; i++ {
		delay *= 2
	}
	if delay > 5*time.Minute {
		delay = 5 * time.Minute
	}
	return delay
}
