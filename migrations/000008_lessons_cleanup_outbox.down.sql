DROP TRIGGER lessons_enrollment_cleanup_after_delete ON progress.themes_user;
DROP TRIGGER lessons_course_cleanup_after_delete ON progress.themes;
DROP FUNCTION progress.enqueue_lessons_enrollment_cleanup();
DROP FUNCTION progress.enqueue_lessons_course_cleanup();
DROP TABLE progress.lessons_cleanup_outbox;
