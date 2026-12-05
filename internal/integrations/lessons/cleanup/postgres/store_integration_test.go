//go:build integration

package cleanup_postgres_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	coreerrors "github.com/LayMan011/Golang-My-Study/internal/core/errors"
	corepgx "github.com/LayMan011/Golang-My-Study/internal/core/repository/postgres/pool/pgx"
	enrollments "github.com/LayMan011/Golang-My-Study/internal/features/theme_users/repository/postgres"
	themes "github.com/LayMan011/Golang-My-Study/internal/features/themes/repository/postgres"
	users "github.com/LayMan011/Golang-My-Study/internal/features/users/repository/postgres"
	"github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/cleanup"
	storepg "github.com/LayMan011/Golang-My-Study/internal/integrations/lessons/cleanup/postgres"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

type cleanupSpy struct {
	courseID, enrollmentID int64
	courses, enrollments   int
	err                    error
}

func (s *cleanupSpy) DeleteCourseContent(_ context.Context, id int64) error {
	s.courses++
	s.courseID = id
	return s.err
}
func (s *cleanupSpy) DeleteEnrollmentProgress(_ context.Context, courseID, enrollmentID int64) error {
	s.enrollments++
	s.courseID = courseID
	s.enrollmentID = enrollmentID
	return s.err
}

func TestPostgresCleanupLifecycle(t *testing.T) {
	dsn := os.Getenv("LESSONS_CLEANUP_TEST_DSN")
	if dsn == "" {
		t.Skip("set LESSONS_CLEANUP_TEST_DSN to an isolated PostgreSQL database")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(config.Database, "lessons_cleanup_test") {
		t.Fatal("integration tests require a dedicated database named lessons_cleanup_test...")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	if err := raw.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	db, err := corepgx.NewPool(ctx, corepgx.Config{Host: config.Host, Port: strconv.Itoa(int(config.Port)), User: config.User, Password: config.Password, Database: config.Database, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("cannot find migrations")
		}
		root = parent
	}
	migration, err := migrate.New("file://"+filepath.Join(root, "migrations"), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer migration.Close()
	if err := migration.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatal(err)
	}
	store := storepg.NewStore(db)
	if err := store.Check(ctx); err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := raw.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	reset := func() {
		exec(`TRUNCATE progress.lessons_cleanup_outbox,progress.themes_user,progress.themes,progress.users RESTART IDENTITY CASCADE`)
	}
	fixtures := func() (owner, member, course, enrollment int64) {
		t.Helper()
		insertUser := func(email string) int64 {
			var id int64
			if err := raw.QueryRow(ctx, `INSERT INTO progress.users(full_name,password,created_at,email) VALUES('Test User','test-hash',NOW(),$1) RETURNING id`, email).Scan(&id); err != nil {
				t.Fatal(err)
			}
			return id
		}
		owner = insertUser("owner@example.test")
		member = insertUser("member@example.test")
		if err := raw.QueryRow(ctx, `INSERT INTO progress.themes(title,created_at,subject,author_user_id) VALUES('Course',NOW(),'Go',$1) RETURNING id`, owner).Scan(&course); err != nil {
			t.Fatal(err)
		}
		if err := raw.QueryRow(ctx, `INSERT INTO progress.themes_user(addition_at,theme_id,user_id) VALUES(NOW(),$1,$2) RETURNING id`, course, member).Scan(&enrollment); err != nil {
			t.Fatal(err)
		}
		return
	}
	pending := func() int {
		t.Helper()
		var n int
		if err := raw.QueryRow(ctx, `SELECT COUNT(*) FROM progress.lessons_cleanup_outbox`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	t.Run("foreign deletes leave cleanup queue empty", func(t *testing.T) {
		reset()
		author, member, course, enrollment := fixtures()
		courses := themes.NewThemeRepository(db)
		records := enrollments.NewThemeUserRepository(db)
		if err := courses.DeleteTheme(ctx, int(member), int(course)); !errors.Is(err, coreerrors.ErrPermissionDenied) {
			t.Fatalf("delete another user's course: %v", err)
		}
		if err := records.DeleteThemeUser(ctx, int(author), int(enrollment)); !errors.Is(err, coreerrors.ErrPermissionDenied) {
			t.Fatalf("delete another user's enrollment: %v", err)
		}
		if n := pending(); n != 0 {
			t.Fatalf("denied deletes queued %d cleanup events", n)
		}
		if _, err := courses.GetTheme(ctx, int(course)); err != nil {
			t.Fatalf("get course after denied delete: %v", err)
		}
		if _, err := records.GetThemeUser(ctx, int(enrollment)); err != nil {
			t.Fatalf("get enrollment after denied delete: %v", err)
		}
	})

	t.Run("delete enrollment", func(t *testing.T) {
		reset()
		_, member, course, enrollment := fixtures()
		if err := enrollments.NewThemeUserRepository(db).DeleteThemeUser(ctx, int(member), int(enrollment)); err != nil {
			t.Fatal(err)
		}
		spy := &cleanupSpy{}
		found, err := cleanup.NewWorker(store, spy, zap.NewNop()).ProcessOne(ctx)
		if !found || err != nil || spy.enrollments != 1 || spy.courses != 0 || spy.courseID != course || spy.enrollmentID != enrollment || pending() != 0 {
			t.Fatalf("found=%v err=%v spy=%+v pending=%d", found, err, spy, pending())
		}
	})
	t.Run("delete course includes cascade", func(t *testing.T) {
		reset()
		author, _, course, _ := fixtures()
		if err := themes.NewThemeRepository(db).DeleteTheme(ctx, int(author), int(course)); err != nil {
			t.Fatal(err)
		}
		if pending() != 1 {
			t.Fatalf("expected one course event, got %d", pending())
		}
		spy := &cleanupSpy{}
		found, err := cleanup.NewWorker(store, spy, zap.NewNop()).ProcessOne(ctx)
		if !found || err != nil || spy.courses != 1 || spy.enrollments != 0 || spy.courseID != course || pending() != 0 {
			t.Fatalf("found=%v err=%v spy=%+v", found, err, spy)
		}
	})
	t.Run("user deletion captures enrollment cascade", func(t *testing.T) {
		reset()
		_, member, course, enrollment := fixtures()
		if err := users.NewUsersRepository(db).DeleteUser(ctx, int(member)); err != nil {
			t.Fatal(err)
		}
		spy := &cleanupSpy{}
		found, err := cleanup.NewWorker(store, spy, zap.NewNop()).ProcessOne(ctx)
		if !found || err != nil || spy.enrollments != 1 || spy.courseID != course || spy.enrollmentID != enrollment {
			t.Fatalf("found=%v err=%v spy=%+v", found, err, spy)
		}
	})
	t.Run("rollback and visibility before commit", func(t *testing.T) {
		reset()
		_, _, _, enrollment := fixtures()
		tx, err := raw.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `DELETE FROM progress.themes_user WHERE id=$1`, enrollment); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Claim(ctx, time.Minute); !errors.Is(err, cleanup.ErrNoEvent) {
			t.Fatalf("uncommitted event visible: %v", err)
		}
		if err := tx.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
		if pending() != 0 {
			t.Fatal("rollback left a cleanup event")
		}
		var present bool
		if err := raw.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM progress.themes_user WHERE id=$1)`, enrollment).Scan(&present); err != nil || !present {
			t.Fatalf("rollback removed enrollment: %v", err)
		}
	})
	t.Run("retry survives new worker", func(t *testing.T) {
		reset()
		_, member, _, enrollment := fixtures()
		if err := enrollments.NewThemeUserRepository(db).DeleteThemeUser(ctx, int(member), int(enrollment)); err != nil {
			t.Fatal(err)
		}
		failure := errors.New("Lessons temporarily unavailable")
		spy := &cleanupSpy{err: failure}
		found, err := cleanup.NewWorker(store, spy, zap.NewNop()).ProcessOne(ctx)
		if !found || !errors.Is(err, failure) || pending() != 1 {
			t.Fatalf("lost retry: found=%v err=%v", found, err)
		}
		var attempts int
		var lastError string
		var scheduled bool
		if err := raw.QueryRow(ctx, `SELECT attempts,last_error,next_attempt_at>NOW() FROM progress.lessons_cleanup_outbox`).Scan(&attempts, &lastError, &scheduled); err != nil {
			t.Fatal(err)
		}
		if attempts != 1 || lastError != failure.Error() || !scheduled {
			t.Fatal("retry metadata not persisted")
		}
		if _, err := store.Claim(ctx, time.Minute); !errors.Is(err, cleanup.ErrNoEvent) {
			t.Fatalf("retry ran too early: %v", err)
		}
		exec(`UPDATE progress.lessons_cleanup_outbox SET next_attempt_at=NOW()-INTERVAL '1 second'`)
		spy.err = nil
		found, err = cleanup.NewWorker(storepg.NewStore(db), spy, zap.NewNop()).ProcessOne(ctx)
		if !found || err != nil || pending() != 0 || spy.enrollments != 2 {
			t.Fatalf("retry failed: found=%v err=%v", found, err)
		}
	})
	t.Run("expired leases and stale acknowledgements", func(t *testing.T) {
		reset()
		author, _, course, _ := fixtures()
		if err := themes.NewThemeRepository(db).DeleteTheme(ctx, int(author), int(course)); err != nil {
			t.Fatal(err)
		}
		old, err := store.Claim(ctx, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Claim(ctx, time.Minute); !errors.Is(err, cleanup.ErrNoEvent) {
			t.Fatalf("leased event was claimed twice: %v", err)
		}
		exec(`UPDATE progress.lessons_cleanup_outbox SET locked_until=NOW()-INTERVAL '1 second'`)
		current, err := store.Claim(ctx, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if current.ClaimToken == old.ClaimToken || current.Attempts != 2 {
			t.Fatal("lease did not change")
		}
		if err := store.Complete(ctx, old); !errors.Is(err, coreerrors.ErrConflict) {
			t.Fatalf("stale completion accepted: %v", err)
		}
		if err := store.Retry(ctx, old, time.Second, "late"); !errors.Is(err, coreerrors.ErrConflict) {
			t.Fatalf("stale retry accepted: %v", err)
		}
		if err := store.Complete(ctx, current); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("concurrent claims are distinct", func(t *testing.T) {
		reset()
		const count = 8
		for i := 1; i <= count; i++ {
			exec(`INSERT INTO progress.lessons_cleanup_outbox(kind,course_id) VALUES('course',$1)`, i)
		}
		var wg sync.WaitGroup
		ids := make(chan int64, count)
		errs := make(chan error, count)
		for i := 0; i < count; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				event, err := store.Claim(ctx, time.Minute)
				if err != nil {
					errs <- err
					return
				}
				ids <- event.ID
			}()
		}
		wg.Wait()
		close(ids)
		close(errs)
		for err := range errs {
			t.Error(err)
		}
		seen := map[int64]bool{}
		for id := range ids {
			if seen[id] {
				t.Fatalf("duplicate claim: %d", id)
			}
			seen[id] = true
		}
		if len(seen) != count {
			t.Fatalf("got %d distinct claims", len(seen))
		}
	})
	t.Run("migration down and up", func(t *testing.T) {
		if err := migration.Migrate(7); err != nil {
			t.Fatal(err)
		}
		if err := store.Check(ctx); err == nil {
			t.Fatal("missing outbox was accepted")
		}
		if err := migration.Migrate(8); err != nil {
			t.Fatal(err)
		}
		if err := store.Check(ctx); err != nil {
			t.Fatal(err)
		}
		reset()
	})
}
