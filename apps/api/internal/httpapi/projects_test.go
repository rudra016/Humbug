package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/config"
	"github.com/rudra016/humbug/apps/api/internal/db"
	"github.com/rudra016/humbug/apps/api/internal/models"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

// testQueue holds jobs that handler tests enqueue. No worker listens on it.
const testQueue = "humbug_test"

// projectsEnv seeds two workspaces and one user against the local database
// and returns a request helper that acts as a given principal.
type projectsEnv struct {
	t        *testing.T
	s        *server
	user     string
	wsA, wsB string
}

func newProjectsEnv(t *testing.T) *projectsEnv {
	t.Helper()
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		t.Skip("no config:", err)
	}
	cfg.PlatformKeys = map[string]string{} // tests that want them set their own
	cfg.Models = models.Default(false)     // the built-in scheme, whatever MODELS_FILE says
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Skip("no database:", err)
	}
	t.Cleanup(pool.Close)

	q := store.New(pool)
	suffix := fmt.Sprint(time.Now().UnixNano())
	jobsClient, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	e := &projectsEnv{t: t, s: &server{pool: pool, q: q, cfg: cfg, jobs: jobsClient, jobQueue: testQueue},
		user: "user_p" + suffix, wsA: "org_a" + suffix, wsB: "org_b" + suffix}

	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(q.UpsertUser(ctx, store.UpsertUserParams{ID: e.user}))
	must(q.UpsertWorkspace(ctx, store.UpsertWorkspaceParams{ID: e.wsA, Name: "A"}))
	must(q.UpsertWorkspace(ctx, store.UpsertWorkspaceParams{ID: e.wsB, Name: "B"}))
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM river_job WHERE queue = $1", testQueue)
		_ = q.DeleteWorkspace(ctx, e.wsA) // cascades to projects
		_ = q.DeleteWorkspace(ctx, e.wsB)
		_ = q.DeleteUser(ctx, e.user)
	})
	return e
}

func (e *projectsEnv) do(p auth.Principal, method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, req.WithContext(auth.WithPrincipal(req.Context(), p)))
		})
	})
	e.s.v1Routes(r)

	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(method, path, &buf))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

var httpBot = map[string]any{"type": "http", "url": "https://bot.example.com/chat"}

func TestProjectsCreateListGet(t *testing.T) {
	e := newProjectsEnv(t)
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}

	code, body := e.do(member, "POST", "/projects", map[string]any{"name": "Support Bot (EU)", "bot_config": httpBot})
	if code != http.StatusCreated || body["slug"] != "support-bot-eu" {
		t.Fatalf("create: %d %v", code, body)
	}
	if cfg, _ := body["bot_config"].(map[string]any); cfg["url"] != httpBot["url"] {
		t.Fatalf("bot_config not stored: %v", body["bot_config"])
	}

	// Same name again gets a suffixed slug.
	code, body = e.do(member, "POST", "/projects", map[string]any{"name": "Support Bot (EU)", "bot_config": httpBot})
	if code != http.StatusCreated || body["slug"] != "support-bot-eu-2" {
		t.Fatalf("second create: %d %v", code, body)
	}

	code, body = e.do(member, "GET", "/projects", nil)
	if list, _ := body["projects"].([]any); code != http.StatusOK || len(list) != 2 {
		t.Fatalf("list: %d %v", code, body)
	}

	code, body = e.do(member, "GET", "/projects/support-bot-eu", nil)
	if code != http.StatusOK || body["name"] != "Support Bot (EU)" {
		t.Fatalf("get: %d %v", code, body)
	}
}

func TestProjectsWorkspaceIsolation(t *testing.T) {
	e := newProjectsEnv(t)
	inA := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	inB := auth.Principal{UserID: e.user, WorkspaceID: e.wsB, Role: "admin"}

	if code, body := e.do(inA, "POST", "/projects", map[string]any{"name": "Private", "bot_config": httpBot}); code != http.StatusCreated {
		t.Fatalf("create in A: %d %v", code, body)
	}
	if code, _ := e.do(inB, "GET", "/projects/private", nil); code != http.StatusNotFound {
		t.Fatalf("get A's project from B: %d, want 404", code)
	}
	if _, body := e.do(inB, "GET", "/projects", nil); len(body["projects"].([]any)) != 0 {
		t.Fatalf("B lists A's projects: %v", body)
	}
}

func TestProjectsPermissionsAndValidation(t *testing.T) {
	e := newProjectsEnv(t)
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	noWorkspace := auth.Principal{UserID: e.user}

	if code, _ := e.do(viewer, "POST", "/projects", map[string]any{"name": "X", "bot_config": httpBot}); code != http.StatusForbidden {
		t.Errorf("viewer create: %d, want 403", code)
	}
	if code, _ := e.do(viewer, "GET", "/projects", nil); code != http.StatusOK {
		t.Errorf("viewer list: %d, want 200", code)
	}
	if code, _ := e.do(noWorkspace, "GET", "/projects", nil); code != http.StatusConflict {
		t.Errorf("no workspace: %d, want 409", code)
	}

	bad := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"missing name", map[string]any{"bot_config": httpBot}, "name"},
		{"missing config", map[string]any{"name": "X"}, "bot_config"},
		{"unknown adapter", map[string]any{"name": "X", "bot_config": map[string]any{"type": "carrier-pigeon"}}, "bot_config"},
		{"relative url", map[string]any{"name": "X", "bot_config": map[string]any{"type": "http", "url": "/chat"}}, "bot_config"},
		{"command without command", map[string]any{"name": "X", "bot_config": map[string]any{"type": "command"}}, "bot_config"},
	}
	for _, tc := range bad {
		code, body := e.do(member, "POST", "/projects", tc.body)
		fields, _ := body["fields"].(map[string]any)
		if code != http.StatusBadRequest || fields[tc.field] == nil {
			t.Errorf("%s: %d %v, want 400 with field %q", tc.name, code, body, tc.field)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Support Bot (EU)":   "support-bot-eu",
		"  --Hello__World--": "hello-world",
		"🤖🤖":                 "project",
	} {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}
