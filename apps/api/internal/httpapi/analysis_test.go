package httpapi

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

func TestAnalysisEndpoints(t *testing.T) {
	e := newProjectsEnv(t)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}

	// No key: creating the project doesn't analyze, and asking for one says why.
	slug := e.createProject(admin, "Kettle bot", httpBot)
	if code, _ := e.do(admin, "GET", "/projects/"+slug+"/analysis", nil); code != http.StatusNotFound {
		t.Errorf("before any analysis: %d", code)
	}
	code, body := e.do(admin, "POST", "/projects/"+slug+"/analyze", nil)
	if fields, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || fields["model"] == nil {
		t.Fatalf("no key: %d %v", code, body)
	}

	master := make([]byte, 32)
	e.withMasterKey(master)
	if code, _ := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
		t.Fatal("put key")
	}
	code, a := e.do(admin, "POST", "/projects/"+slug+"/analyze", nil)
	if code != http.StatusAccepted || a["status"] != "queued" || a["version"] != float64(1) ||
		a["model"].(map[string]any)["model"] != "gpt-4.1-mini" || a["profile"] != nil || len(a["probes"].([]any)) != 0 {
		t.Fatalf("start: %d %v", code, a)
	}
	if code, _ := e.do(admin, "POST", "/projects/"+slug+"/analyze", nil); code != http.StatusConflict {
		t.Errorf("second while queued: %d", code)
	}
	if code, _ := e.do(viewer, "POST", "/projects/"+slug+"/analyze", nil); code != http.StatusForbidden {
		t.Errorf("viewer: %d", code)
	}
	var jobs int
	if err := e.s.pool.QueryRow(context.Background(), `SELECT count(*) FROM river_job WHERE kind = 'analyze' AND args->>'analysis_id' = $1`, a["id"]).Scan(&jobs); err != nil || jobs != 1 {
		t.Errorf("jobs = %d (%v)", jobs, err)
	}

	// An analysis stuck past staleAnalysis (its job was lost) is failed and
	// no longer blocks a new one.
	if _, err := e.s.pool.Exec(context.Background(), `UPDATE project_analyses SET created_at = now() - interval '16 minutes' WHERE id = $1`, a["id"]); err != nil {
		t.Fatal(err)
	}
	if code, stale := e.do(viewer, "GET", "/projects/"+slug+"/analysis", nil); code != http.StatusOK || stale["status"] != "failed" || stale["error"] == nil {
		t.Errorf("stale analysis: %d %v", code, stale)
	}
	if code, next := e.do(admin, "POST", "/projects/"+slug+"/analyze", nil); code != http.StatusAccepted || next["version"] != float64(2) {
		t.Errorf("after a stale one: %d %v", code, next)
	}

	// With a key, a new project is analyzed on create.
	other := e.createProject(admin, "Second bot", httpBot)
	if code, latest := e.do(viewer, "GET", "/projects/"+other+"/analysis", nil); code != http.StatusOK || latest["status"] != "queued" {
		t.Errorf("auto analysis: %d %v", code, latest)
	}

	// A bot that signs in waits for the owner: its secrets come after the
	// project, and its login wants a passing Test connection first.
	for name, cfg := range map[string]map[string]any{
		"login": {"type": "http", "url": "https://bot.example.com/chat", "auth": map[string]any{
			"login": map[string]any{"url": "https://bot.example.com/login", "body": map[string]any{"user": "humbug"}}, "token": "token"}},
		"api key": {"type": "http", "url": "https://bot.example.com/chat", "headers": map[string]any{"X-Api-Key": "${BOT_KEY}"}},
	} {
		slug := e.createProject(admin, "Signed-in bot", cfg)
		if code, _ := e.do(viewer, "GET", "/projects/"+slug+"/analysis", nil); code != http.StatusNotFound {
			t.Errorf("%s: auto analysis on create: %d", name, code)
		}
	}
}

// POST /analyze may name a model from the plan's analysis models.
func TestAnalysisModelChoice(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	e.s.cfg.Models = planScheme(t)
	slug := e.createProject(admin, "Kettle bot", httpBot) // no key yet: not analyzed
	if code, _ := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
		t.Fatal("put key")
	}
	path := "/projects/" + slug + "/analyze"
	for name, tc := range map[string]struct {
		body map[string]any
		want string
	}{
		"not on the free plan": {map[string]any{"model": map[string]any{"family": "openai", "model": "gpt-4.1"}}, "free plan's analysis models are openai/gpt-4.1-mini"},
		"family not offered":   {map[string]any{"model": map[string]any{"family": "anthropic"}}, "free plan's analysis models"},
	} {
		code, body := e.do(admin, "POST", path, tc.body)
		if f, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(f["model"]), tc.want) {
			t.Errorf("%s: %d %v", name, code, body)
		}
	}
	if code, _ := e.do(admin, "POST", path, map[string]any{"modle": "x"}); code != http.StatusBadRequest {
		t.Errorf("unknown field: %d", code)
	}
	code, a := e.do(admin, "POST", path, map[string]any{"model": map[string]any{"family": "openai"}})
	if code != http.StatusAccepted || a["model"].(map[string]any)["model"] != "gpt-4.1-mini" {
		t.Errorf("openai: %d %v", code, a)
	}
}
