package e2e

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type actor struct {
	id    int
	token string
}

type course struct {
	stack    *stack
	author   actor
	id       int
	path     string
	title    string
	revision int
}

func (s *stack) register(name string) actor {
	s.t.Helper()
	email := strings.ReplaceAll(strings.ToLower(name), " ", "-") + "-" + uuid.NewString() + "@example.com"
	password := uuid.NewString()
	account := s.post("/users", actor{}, object{"email": email, "password": password, "full_name": name}, http.StatusCreated)
	login := s.post("/users/login", actor{}, object{"email": email, "password": password}, http.StatusOK)
	token, ok := login["access_token"].(string)
	if !ok || token == "" {
		s.t.Fatal("login did not return an access token")
	}
	return actor{id: idOf(s.t, account), token: token}
}

func idOf(t *testing.T, response object) int {
	t.Helper()
	id, ok := response["id"].(float64)
	if !ok || id <= 0 || id != float64(int(id)) {
		t.Fatalf("invalid integer ID: %v", response["id"])
	}
	return int(id)
}

func newCourse(s *stack, author actor, title string) *course {
	s.t.Helper()
	created := s.post("/themes", author, object{
		"title": title, "subject": "Go", "price": 1, "level": "beginner",
		"duration": "1 hour", "format": "text", "author_user_id": author.id,
	}, http.StatusCreated)
	id := idOf(s.t, created)
	return &course{stack: s, author: author, id: id, path: fmt.Sprintf("/themes/%d", id), title: title}
}

func (c *course) enroll(user actor) int {
	c.stack.t.Helper()
	enrollment := c.stack.post("/themes_user", user, object{"theme_id": c.id, "user_id": user.id}, http.StatusCreated)
	fields(c.stack.t, enrollment, object{"theme_id": c.id, "user_id": user.id})
	return idOf(c.stack.t, enrollment)
}

func (c *course) edit(path string, payload object, status int) object {
	c.stack.t.Helper()
	payload["expected_revision"] = c.revision
	response := c.stack.post(c.path+path, c.author, payload, status)
	c.revision++
	fields(c.stack.t, response, object{"program_revision": c.revision})
	return response
}

func (c *course) section(title string) string {
	c.stack.t.Helper()
	id := uuid.NewString()
	response := c.edit("/sections", object{"section_id": id, "title": title}, http.StatusCreated)
	fields(c.stack.t, response["section"].(object), object{"section_id": id, "title": title})
	return id
}

func (c *course) lesson(section, title string) string {
	c.stack.t.Helper()
	id := uuid.NewString()
	response := c.edit("/lessons", object{
		"lesson_id": id, "section_id": section, "title": title, "body": "Content for " + title,
	}, http.StatusCreated)
	fields(c.stack.t, response["lesson"].(object), object{"id": id, "title": title})
	return id
}

func (c *course) complete(user actor, lesson string) string {
	c.stack.t.Helper()
	response := c.stack.post(c.path+"/lessons/"+lesson+"/complete", user, nil, http.StatusOK)
	fields(c.stack.t, response, object{"lesson_id": lesson})
	timestamp, ok := response["completed_at"].(string)
	if !ok || timestamp == "" {
		c.stack.t.Fatal("completion timestamp is missing")
	}
	return timestamp
}

func (c *course) progress(user actor, enrollment, completed, total int) object {
	c.stack.t.Helper()
	response := c.stack.get(c.path+"/progress/me", user)
	fields(c.stack.t, response, object{"course_id": c.id, "enrollment_id": enrollment, "program_revision": c.revision})
	progressFields(c.stack.t, response, completed, total)
	return response
}

func (c *course) delete() {
	c.stack.t.Helper()
	c.stack.request(http.MethodDelete, c.path, c.author, nil, http.StatusNoContent)
	c.stack.request(http.MethodGet, c.path+"/program", c.author, nil, http.StatusNotFound)
}

func progressFields(t *testing.T, response object, completed, total int) {
	t.Helper()
	fields(t, response, object{
		"completed_lessons": completed, "total_lessons": total,
		"percentage": completed * 100 / total, "completed": completed == total,
	})
}

func sectionProgress(t *testing.T, response object, sectionID string) object {
	t.Helper()
	for _, entry := range response["sections"].([]any) {
		section := entry.(object)
		if section["section_id"] == sectionID {
			return section
		}
	}
	t.Fatalf("section %s is missing from progress", sectionID)
	return nil
}

func expectLessons(t *testing.T, response object, idKey string, want ...string) {
	t.Helper()
	var ids []string
	for _, item := range response["lessons"].([]any) {
		ids = append(ids, item.(object)[idKey].(string))
	}
	if !slices.Equal(ids, want) {
		t.Fatalf("lesson IDs: got %v, want %v", ids, want)
	}
}

func (s *stack) summary(user actor, enrollment, completed, total int) {
	s.t.Helper()
	summary := s.get(fmt.Sprintf("/themes_user/%d", enrollment), user)
	fields(s.t, summary, object{
		"id": enrollment, "progress_status": "available", "completed_lessons": completed,
		"total_lessons": total, "percentages": completed * 100 / total, "completed": completed == total,
	})
	timestamp, exists := summary["completed_at"]
	if !exists || (timestamp != nil) != (completed == total) {
		s.t.Fatalf("wrong course completion timestamp: %v", timestamp)
	}
}

func TestCourseLifecycle(t *testing.T) {
	s := startStack(t)
	t.Log("1–2. Create a course, two sections, three lessons and two enrollments")
	author := s.register("Author")
	first := s.register("First Student")
	second := s.register("Second Student")
	c := newCourse(s, author, "Compose E2E")
	intro, practice := c.section("Introduction"), c.section("Practice")
	moved := c.lesson(intro, "First lesson")
	firstRemaining := c.lesson(intro, "Second lesson")
	secondRemaining := c.lesson(practice, "Third lesson")
	firstEnrollment, secondEnrollment := c.enroll(first), c.enroll(second)

	t.Log("3–4. Check independent progress and repeat a completion")
	timestamp := c.complete(first, moved)
	beforeMove := c.progress(first, firstEnrollment, 1, 3)
	progressFields(t, sectionProgress(t, beforeMove, intro), 1, 2)
	progressFields(t, sectionProgress(t, beforeMove, practice), 0, 1)
	c.progress(second, secondEnrollment, 0, 3)
	if c.complete(first, moved) != timestamp {
		t.Fatal("repeat changed the completion timestamp")
	}
	c.progress(first, firstEnrollment, 1, 3)

	t.Log("5. Move a completed lesson and check both section totals")
	c.edit("/lessons/"+moved+"/move", object{"target_section_id": practice, "target_position": 2}, http.StatusOK)
	afterMove := c.progress(first, firstEnrollment, 1, 3)
	source, target := sectionProgress(t, afterMove, intro), sectionProgress(t, afterMove, practice)
	progressFields(t, source, 0, 1)
	progressFields(t, target, 1, 2)
	expectLessons(t, source, "lesson_id", firstRemaining)
	expectLessons(t, target, "lesson_id", secondRemaining, moved)
	fields(t, target["lessons"].([]any)[1].(object), object{"completed": true, "completed_at": timestamp})

	t.Log("6–7. Complete the course and reopen it by adding a lesson")
	c.complete(first, firstRemaining)
	c.complete(first, secondRemaining)
	c.progress(first, firstEnrollment, 3, 3)
	s.summary(first, firstEnrollment, 3, 3)
	added := c.lesson(intro, "New lesson")
	c.progress(first, firstEnrollment, 3, 4)
	s.summary(first, firstEnrollment, 3, 4)
	c.progress(second, secondEnrollment, 0, 4)

	t.Log("8. Stop Lessons and check unavailable and independent routes")
	c.testOutage(first, firstEnrollment, added)

	t.Log("9. Restore Lessons and verify persistence after a full down and up")
	s.up("lessons")
	program := s.get(c.path+"/program", first)
	expectLessons(t, program, "id", firstRemaining, added, secondRemaining, moved)
	c.progress(first, firstEnrollment, 3, 4)
	c.complete(first, added)
	beforeRestart := c.progress(first, firstEnrollment, 4, 4)
	s.compose("down")
	s.up()
	if actual := s.get(c.path+"/program", first); !reflect.DeepEqual(actual, program) {
		t.Fatalf("program changed after restart: got %v, want %v", actual, program)
	}
	if actual := c.progress(first, firstEnrollment, 4, 4); !reflect.DeepEqual(actual, beforeRestart) {
		t.Fatalf("progress changed after restart: got %v, want %v", actual, beforeRestart)
	}
	c.progress(second, secondEnrollment, 0, 4)
	s.summary(first, firstEnrollment, 4, 4)

	t.Log("10. Delete enrollment, re-enroll with zero progress and clean up the course")
	c.testDeletion(first, firstEnrollment, added)
}

func (c *course) testOutage(first actor, enrollment int, lesson string) {
	s := c.stack
	s.t.Helper()
	s.compose("stop", "lessons")
	const unavailable = "lessons request failed"
	for _, suffix := range []string{"/program", "/lessons/" + lesson, "/progress/me"} {
		raw := s.request(http.MethodGet, c.path+suffix, first, nil, http.StatusServiceUnavailable, http.StatusGatewayTimeout)
		fields(s.t, decode[object](s.t, raw), object{"message": unavailable})
	}

	raw := s.request(http.MethodPost, c.path+"/lessons/"+lesson+"/complete", first, nil,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout)
	fields(s.t, decode[object](s.t, raw), object{"message": unavailable})
	fields(s.t, s.get(c.path, first), object{"id": c.id, "title": c.title, "author_user_id": c.author.id})
	card := s.get(fmt.Sprintf("/themes_user/%d", enrollment), first)
	fields(s.t, card, object{
		"id": enrollment, "theme_id": c.id, "user_id": first.id, "progress_status": "unavailable",
		"total_lessons": nil, "completed_lessons": nil, "percentages": nil, "completed": nil, "completed_at": nil,
	})

	cards := decode[[]object](s.t, s.request(http.MethodGet, "/themes_user/me", first, nil, http.StatusOK))
	if !reflect.DeepEqual(cards, []object{card}) {
		s.t.Fatalf("enrollment list differs from the available enrollment: %v", cards)
	}

	stats := s.get(fmt.Sprintf("/statistics?user_id=%d", first.id), first)
	fields(s.t, stats, object{
		"themes_created": 1, "progress_status": "unavailable", "themes_completed": nil,
		"themes_completed_rate": nil, "themes_average_completion_time": nil,
	})
}

func (c *course) testDeletion(first actor, oldID int, lesson string) {
	s := c.stack
	s.t.Helper()
	s.request(http.MethodDelete, fmt.Sprintf("/themes_user/%d", oldID), first, nil, http.StatusNoContent)
	s.request(http.MethodGet, c.path+"/progress/me", first, nil, http.StatusForbidden)

	where := fmt.Sprintf("kind = 'enrollment' AND course_id = %d AND enrollment_id = %d", c.id, oldID)
	until(s.t, "acknowledgement of enrollment cleanup", func() bool { return s.outboxEmpty(where) })
	if s.sql("lessons-postgres", fmt.Sprintf(`
		SELECT EXISTS (SELECT 1 FROM enrollment_states WHERE course_id = %[1]d AND enrollment_id = %[2]d AND deleted)
		   AND NOT EXISTS (SELECT 1 FROM completions WHERE course_id = %[1]d AND enrollment_id = %[2]d);`, c.id, oldID)) != "t" {
		s.t.Fatal("old enrollment completions were not removed")
	}

	newID := c.enroll(first)
	if newID == oldID {
		s.t.Fatal("the old enrollment ID was reused")
	}
	c.progress(first, newID, 0, 4)
	c.complete(first, lesson)
	c.delete()
	until(s.t, "deletion of course data in Lessons", c.cleaned)
	until(s.t, "acknowledgement of course cleanup", func() bool { return s.outboxEmpty(fmt.Sprintf("course_id = %d", c.id)) })
}

func TestCleanupRetry(t *testing.T) {
	s := startStack(t)
	c := newCourse(s, s.register("Cleanup Author"), "Cleanup E2E")
	student := s.register("Cleanup Student")
	lesson := c.lesson(c.section("Cleanup section"), "Cleanup lesson")
	enrollment := c.enroll(student)
	c.complete(student, lesson)

	t.Log("Record a failed cleanup RPC with Lessons offline")
	s.compose("stop", "lessons")
	c.delete()
	where := fmt.Sprintf("kind = 'course' AND course_id = %d AND enrollment_id = 0", c.id)
	until(t, "outbox records the failed RPC", func() bool {
		return s.sql("project-postgres", fmt.Sprintf(`
			UPDATE progress.lessons_cleanup_outbox SET next_attempt_at = NOW() + INTERVAL '5 minutes'
			WHERE %s AND attempts > 0 AND last_error <> '' AND claim_token IS NULL AND locked_until <= NOW()
			RETURNING id;`, where)) != ""
	})

	if s.sql("lessons-postgres", fmt.Sprintf(`
		SELECT EXISTS (SELECT 1 FROM completions WHERE course_id = %d AND enrollment_id = %d);`, c.id, enrollment)) != "t" {
		t.Fatal("completion disappeared before Lessons recovered")
	}

	t.Log("Restore Lessons and manually make the pending job due")
	s.up("lessons")
	event := s.sql("project-postgres", fmt.Sprintf(`
		UPDATE progress.lessons_cleanup_outbox SET next_attempt_at = NOW()
		WHERE %s AND attempts > 0 AND last_error <> '' AND claim_token IS NULL AND locked_until <= NOW()
		  AND next_attempt_at > NOW()
		RETURNING id;`, where))
	if _, err := strconv.ParseInt(event, 10, 64); err != nil {
		t.Fatalf("failed event was not rescheduled manually: %q", event)
	}
	
	until(t, "manual retry removes course data in Lessons", c.cleaned)
	until(t, "manual retry is acknowledged", func() bool { return s.outboxEmpty(where) })
}

func (s *stack) outboxEmpty(where string) bool {
	s.t.Helper()
	return s.sql("project-postgres", "SELECT NOT EXISTS (SELECT 1 FROM progress.lessons_cleanup_outbox WHERE "+where+");") == "t"
}

func (c *course) cleaned() bool {
	c.stack.t.Helper()
	return c.stack.sql("lessons-postgres", fmt.Sprintf(`
		SELECT EXISTS (SELECT 1 FROM program_states WHERE course_id = %[1]d AND deleted)
		   AND NOT EXISTS (SELECT 1 FROM lessons WHERE course_id = %[1]d)
		   AND NOT EXISTS (SELECT 1 FROM sections WHERE course_id = %[1]d)
		   AND NOT EXISTS (SELECT 1 FROM enrollment_states WHERE course_id = %[1]d)
		   AND NOT EXISTS (SELECT 1 FROM completions WHERE course_id = %[1]d);`, c.id)) == "t"
}
