-- Cleanup events survive deletion of their source rows, so there are no FKs here.
CREATE TABLE progress.lessons_cleanup_outbox (
    id BIGSERIAL PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('course', 'enrollment')),
    course_id BIGINT NOT NULL CHECK (course_id > 0),
    enrollment_id BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    locked_until TIMESTAMPTZ NOT NULL DEFAULT '-infinity',
    claim_token UUID,
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT NOT NULL DEFAULT '',
    CHECK ((kind = 'course' AND enrollment_id = 0)
        OR (kind = 'enrollment' AND enrollment_id > 0)),
    UNIQUE (kind, course_id, enrollment_id)
);

CREATE INDEX lessons_cleanup_outbox_due_idx
    ON progress.lessons_cleanup_outbox (next_attempt_at, id);

CREATE FUNCTION progress.enqueue_lessons_course_cleanup() RETURNS TRIGGER
LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO progress.lessons_cleanup_outbox (kind, course_id)
    VALUES ('course', OLD.id)
    ON CONFLICT (kind, course_id, enrollment_id) DO NOTHING;
    RETURN OLD;
END;
$$;

CREATE FUNCTION progress.enqueue_lessons_enrollment_cleanup() RETURNS TRIGGER
LANGUAGE plpgsql AS $$
BEGIN
    -- Deleting a course queues one course-wide cleanup, covering its enrollments.
    -- Other deletions (including cascading user deletion) queue enrollment cleanup.
    INSERT INTO progress.lessons_cleanup_outbox (kind, course_id, enrollment_id)
    SELECT 'enrollment', OLD.theme_id, OLD.id
    WHERE EXISTS (SELECT 1 FROM progress.themes WHERE id = OLD.theme_id)
    ON CONFLICT (kind, course_id, enrollment_id) DO NOTHING;
    RETURN OLD;
END;
$$;

CREATE TRIGGER lessons_course_cleanup_after_delete
    AFTER DELETE ON progress.themes
    FOR EACH ROW EXECUTE FUNCTION progress.enqueue_lessons_course_cleanup();

CREATE TRIGGER lessons_enrollment_cleanup_after_delete
    AFTER DELETE ON progress.themes_user
    FOR EACH ROW EXECUTE FUNCTION progress.enqueue_lessons_enrollment_cleanup();
