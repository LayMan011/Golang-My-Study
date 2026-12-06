package cleanup_postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	pool "github.com/LayMan011/Golang-My-Study/internal/core/repository/postgres/pool"
	"github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/cleanup"
	"github.com/google/uuid"
)

type Store struct{ pool pool.Pool }

func NewStore(db pool.Pool) *Store { return &Store{pool: db} }

// Check reports missing migrations at startup rather than silently losing cleanup.
func (s *Store) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.pool.OpTimeout())
	defer cancel()
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT to_regclass('progress.lessons_cleanup_outbox') IS NOT NULL`).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("lessons cleanup outbox is missing; apply migrations with make migrate-up")
	}
	return nil
}

func (s *Store) Claim(ctx context.Context, lease time.Duration) (cleanup.Event, error) {
	ctx, cancel := context.WithTimeout(ctx, s.pool.OpTimeout())
	defer cancel()
	token := uuid.New()
	const query = `
 WITH picked AS (
  SELECT id FROM progress.lessons_cleanup_outbox
  WHERE next_attempt_at <= NOW() AND locked_until <= NOW()
  ORDER BY next_attempt_at, id
  FOR UPDATE SKIP LOCKED
  LIMIT 1
 )
 UPDATE progress.lessons_cleanup_outbox AS event
 SET locked_until=NOW()+($2 * INTERVAL '1 second'), claim_token=$1, attempts=event.attempts+1
 FROM picked WHERE event.id=picked.id
 RETURNING event.id,event.kind,event.course_id,event.enrollment_id,event.attempts`
	event := cleanup.Event{ClaimToken: token}
	var kind string
	err := s.pool.QueryRow(ctx, query, token, lease.Seconds()).Scan(&event.ID, &kind, &event.CourseID, &event.EnrollmentID, &event.Attempts)
	if errors.Is(err, pool.ErrNoRows) {
		return cleanup.Event{}, cleanup.ErrNoEvent
	}
	if err != nil {
		return cleanup.Event{}, err
	}
	event.Kind = cleanup.Kind(kind)
	return event, nil
}

func (s *Store) Complete(ctx context.Context, event cleanup.Event) error {
	ctx, cancel := context.WithTimeout(ctx, s.pool.OpTimeout())
	defer cancel()
	tag, err := s.pool.Exec(ctx, `DELETE FROM progress.lessons_cleanup_outbox WHERE id=$1 AND claim_token=$2`, event.ID, event.ClaimToken)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("cleanup lease changed: %w", coreerrors.ErrConflict)
	}
	return nil
}

func (s *Store) Retry(ctx context.Context, event cleanup.Event, delay time.Duration, message string) error {
	ctx, cancel := context.WithTimeout(ctx, s.pool.OpTimeout())
	defer cancel()
	const query = `UPDATE progress.lessons_cleanup_outbox
 SET next_attempt_at=NOW()+($3 * INTERVAL '1 second'),locked_until='-infinity',claim_token=NULL,last_error=$4
 WHERE id=$1 AND claim_token=$2`
	tag, err := s.pool.Exec(ctx, query, event.ID, event.ClaimToken, delay.Seconds(), message)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("cleanup lease changed: %w", coreerrors.ErrConflict)
	}
	return nil
}
