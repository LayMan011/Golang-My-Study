package cleanup

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type memoryStore struct {
	event      *Event
	completed  bool
	retried    bool
	delay      time.Duration
	message    string
	ackError   error
	retryError error
}

func (s *memoryStore) Claim(context.Context, time.Duration) (Event, error) {
	if s.event == nil {
		return Event{}, ErrNoEvent
	}
	event := *s.event
	event.Attempts++
	*s.event = event
	return event, nil
}
func (s *memoryStore) Complete(_ context.Context, event Event) error {
	if s.ackError != nil {
		return s.ackError
	}
	s.completed = true
	s.event = nil
	return nil
}
func (s *memoryStore) Retry(_ context.Context, event Event, delay time.Duration, message string) error {
	s.retried = true
	s.delay = delay
	s.message = message
	return s.retryError
}

type fakeLessons struct {
	courseCalls     int
	enrollmentCalls int
	courseID        int64
	enrollmentID    int64
	err             error
}

func (c *fakeLessons) DeleteCourseContent(_ context.Context, id int64) error {
	c.courseCalls++
	c.courseID = id
	return c.err
}
func (c *fakeLessons) DeleteEnrollmentProgress(_ context.Context, courseID, enrollmentID int64) error {
	c.enrollmentCalls++
	c.courseID = courseID
	c.enrollmentID = enrollmentID
	return c.err
}

func TestDispatchCleanup(t *testing.T) {
	for _, kind := range []Kind{Course, Enrollment} {
		t.Run(string(kind), func(t *testing.T) {
			event := Event{ID: 1, Kind: kind, CourseID: 7, EnrollmentID: 19, ClaimToken: uuid.New()}
			store := &memoryStore{event: &event}
			client := &fakeLessons{}
			found, err := NewWorker(store, client, zap.NewNop()).ProcessOne(context.Background())
			if !found || err != nil {
				t.Fatalf("found=%v err=%v", found, err)
			}
			if !store.completed || store.retried {
				t.Fatal("successful cleanup was not acknowledged")
			}
			if client.courseID != 7 {
				t.Fatal("wrong course")
			}
			if kind == Course && (client.courseCalls != 1 || client.enrollmentCalls != 0) {
				t.Fatal("wrong RPC")
			}
			if kind == Enrollment && (client.enrollmentCalls != 1 || client.courseCalls != 0 || client.enrollmentID != 19) {
				t.Fatal("wrong enrollment RPC")
			}
		})
	}
}

func TestFailedRPCRemainsPending(t *testing.T) {
	event := Event{ID: 1, Kind: Enrollment, CourseID: 7, EnrollmentID: 19}
	store := &memoryStore{event: &event}
	failure := errors.New("Lessons unavailable")
	client := &fakeLessons{err: failure}
	found, err := NewWorker(store, client, zap.NewNop()).ProcessOne(context.Background())
	if !found || !errors.Is(err, failure) {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if store.completed || !store.retried || store.event == nil || store.delay != time.Second || store.message != failure.Error() {
		t.Fatal("failed cleanup was dropped")
	}
}

func TestLostAcknowledgementCanBeRedelivered(t *testing.T) {
	event := Event{ID: 1, Kind: Course, CourseID: 7}
	store := &memoryStore{event: &event, ackError: errors.New("DB disconnected")}
	client := &fakeLessons{}
	worker := NewWorker(store, client, zap.NewNop())
	if _, err := worker.ProcessOne(context.Background()); err == nil {
		t.Fatal("expected acknowledgement failure")
	}
	if store.event == nil {
		t.Fatal("event lost after acknowledgement failure")
	}
	store.ackError = nil
	if _, err := worker.ProcessOne(context.Background()); err != nil {
		t.Fatal(err)
	}
	if client.courseCalls != 2 || store.event != nil {
		t.Fatal("cleanup was not safely redelivered")
	}
}

func TestRetryPersistenceFailureIsReported(t *testing.T) {
	event := Event{ID: 1, Kind: Course, CourseID: 7}
	failure := errors.New("RPC failed")
	persistFailure := errors.New("retry write failed")
	store := &memoryStore{event: &event, retryError: persistFailure}
	_, err := NewWorker(store, &fakeLessons{err: failure}, zap.NewNop()).ProcessOne(context.Background())
	if !errors.Is(err, failure) || !errors.Is(err, persistFailure) || store.event == nil {
		t.Fatalf("event or error lost: %v", err)
	}
}

func TestRetryBackoffAndDiagnosticLimit(t *testing.T) {
	for _, tt := range []struct {
		attempts int
		delay    time.Duration
	}{{1, time.Second}, {2, 2 * time.Second}, {10, 5 * time.Minute}, {100, 5 * time.Minute}} {
		event := Event{ID: 1, Kind: Course, CourseID: 7, Attempts: tt.attempts - 1}
		store := &memoryStore{event: &event}
		_, _ = NewWorker(store, &fakeLessons{err: errors.New(strings.Repeat("я", 3000))}, zap.NewNop()).ProcessOne(context.Background())
		if store.delay != tt.delay || len([]rune(store.message)) != 2048 {
			t.Fatalf("delay=%v message=%d runes", store.delay, len([]rune(store.message)))
		}
	}
}

func TestRunStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() { NewWorker(&memoryStore{}, &fakeLessons{}, zap.NewNop()).Run(ctx); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}
