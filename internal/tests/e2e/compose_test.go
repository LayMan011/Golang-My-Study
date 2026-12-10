package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const composeOverride = `services:
  progress:
    pull_policy: never
    ports: !override ["127.0.0.1::5050"]
  lessons:
    pull_policy: never
  lessons-migrate:
    pull_policy: never
`

type object = map[string]any

type stack struct {
	t        *testing.T
	root     string
	project  string
	override string
	apiURL   string
	client   *http.Client
}

func startStack(t *testing.T) *stack {
	t.Helper()
	if testing.Short() {
		t.Skip("requires Docker Compose")
	}

	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}

	override := filepath.Join(t.TempDir(), "compose.yaml")
	if err := os.WriteFile(override, []byte(composeOverride), 0600); err != nil {
		t.Fatal(err)
	}
	s := &stack{
		t: t, root: root, project: "study-joint-e2e-" + uuid.NewString(), override: override,
		client: &http.Client{Timeout: 10 * time.Second},
	}

	t.Cleanup(func() {
		if t.Failed() {
			status, err := s.runCompose("", "ps", "-a", "--format", "table {{.Service}}\t{{.Status}}")
			t.Logf("Compose status: %v\n%s", err, status)
		}
		if _, err := s.runCompose("", "down", "--volumes", "--rmi", "local"); err != nil {
			t.Errorf("remove test project: %v", err)
		}
		s.client.CloseIdleConnections()
	})

	s.build()
	s.up()
	return s
}

func (s *stack) build() {
	s.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(ctx, "make", "joint-build")
	cmd.Dir = s.root
	// Compose uses the same project name for image tags during build and up.
	cmd.Env = append(os.Environ(), "COMPOSE_PROJECT_NAME="+s.project)
	out, err := cmd.CombinedOutput()
	if err != nil {
		s.t.Fatalf("build images for %s: %v\n%s", s.project, errors.Join(err, ctx.Err()), out)
	}
}

func (s *stack) runCompose(input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	base := []string{"compose", "--env-file", ".env", "-p", s.project,
		"-f", "docker-compose.joint.yaml", "-f", s.override}

	cmd := exec.CommandContext(ctx, "docker", append(base, args...)...)
	cmd.Dir = s.root
	cmd.Stdin = strings.NewReader(input)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return string(out), fmt.Errorf("docker compose %s: %w\n%s", strings.Join(args, " "), errors.Join(err, ctx.Err()), stderr.String())
	}
	return strings.TrimSpace(string(out)), nil
}

func (s *stack) compose(args ...string) string {
	s.t.Helper()
	out, err := s.runCompose("", args...)
	if err != nil {
		s.t.Fatal(err)
	}
	return out
}

func (s *stack) up(services ...string) {
	s.t.Helper()
	s.compose(append([]string{"up", "-d", "--no-build", "--wait", "--wait-timeout", "60"}, services...)...)
	if len(services) == 0 {
		s.apiURL = "http://" + s.compose("port", "progress", "5050") + "/api/v1"
	}
}

func (s *stack) sql(service, statement string) string {
	s.t.Helper()
	out, err := s.runCompose(statement, "exec", "-T", service, "sh", "-ec",
		`exec psql -X -qAt -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"`)
	if err != nil {
		s.t.Fatal(err)
	}
	return out
}

func (s *stack) request(method, path string, user actor, payload object, codes ...int) []byte {
	s.t.Helper()
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			s.t.Fatal(err)
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequest(method, s.apiURL+path, body)
	if err != nil {
		s.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if user.token != "" {
		req.Header.Set("Authorization", "Bearer "+user.token)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		s.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	if !slices.Contains(codes, resp.StatusCode) {
		s.t.Fatalf("%s %s: expected HTTP %v, got %d", method, path, codes, resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return data
}

func (s *stack) get(path string, user actor) object {
	s.t.Helper()
	return decode[object](s.t, s.request(http.MethodGet, path, user, nil, http.StatusOK))
}

func (s *stack) post(path string, user actor, body object, status int) object {
	s.t.Helper()
	return decode[object](s.t, s.request(http.MethodPost, path, user, body, status))
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode HTTP response: %v", err)
	}
	return result
}

func fields(t *testing.T, response, expected object) {
	t.Helper()
	for key, want := range expected {
		if number, ok := want.(int); ok {
			want = float64(number)
		}

		actual, exists := response[key]
		if !exists || !reflect.DeepEqual(actual, want) {
			t.Fatalf("%s: expected %#v, got %#v (present: %t)", key, want, actual, exists)
		}
	}
}

func until(t *testing.T, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", description)
}
