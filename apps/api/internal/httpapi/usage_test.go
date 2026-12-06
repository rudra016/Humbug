package httpapi

import (
	"context"
	"crypto/rand"
	"net/http"
	"strings"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/models"
)

// A workspace with no keys of its own runs on platform keys until its plan's
// allowance is used.
func TestPlatformKeysByPlan(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	cfg := *e.s.cfg
	cfg.PlatformKeys = map[string]string{"openai": "sk-platform-openai", "anthropic": "sk-platform-anthropic"}
	cfg.PlanTokenCaps = map[string]int64{"free": 1000}
	// A scheme whose free plan grades and analyses on Anthropic, so both
	// platform keys are in play.
	sonnet := models.Model{Family: "anthropic", Model: "claude-sonnet-5-5"}
	cfg.Models = models.Default(false)
	cfg.Models.Plans["free"] = models.Plan{
		Caller:    []models.Model{{Family: "openai", Model: "gpt-4.1-mini"}},
		Validator: []models.Model{sonnet, {Family: "openai", Model: "gpt-4.1"}},
		Analysis:  []models.Model{sonnet},
	}
	cfg.Models.Plans["pro"] = cfg.Models.Plans["free"]
	cfg.Models.Separation = models.SeparateMaker
	e.s.cfg = &cfg
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}

	// Creating the project analyzes it on a platform key.
	slug := e.createProject(admin, "Kettle bot", httpBot)
	if code, a := e.do(admin, "GET", "/projects/"+slug+"/analysis", nil); code != http.StatusOK || a["model"].(map[string]any)["family"] != "anthropic" {
		t.Fatalf("analysis: %d %v", code, a)
	}
	if code, body := e.do(admin, "POST", "/projects/"+slug+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatalf("starter: %d %v", code, body)
	}
	base := "/projects/" + slug

	code, round := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}})
	if code != http.StatusCreated || round["validator"].(map[string]any)["family"] != "anthropic" {
		t.Fatalf("round on platform keys: %d %v", code, round)
	}
	code, u := e.do(viewer, "GET", "/usage", nil)
	src := u["sources"].(map[string]any)
	if code != http.StatusOK || u["plan"] != "free" || u["allowance"].(map[string]any)["cap"] != float64(1000) ||
		src["openai"] != "platform" || src["anthropic"] != "platform" || src["gemini"] != nil || len(u["usage"].([]any)) != 0 {
		t.Fatalf("usage: %d %v", code, u)
	}

	// The allowance is used: platform keys stop, and the error says what to do.
	if _, err := e.s.pool.Exec(context.Background(), `INSERT INTO llm_usage (workspace_id, provider, model, role, key_source, input_tokens, output_tokens)
		VALUES ($1, 'openai', 'gpt-4.1-mini', 'caller', 'platform', 900, 100), ($1, 'openai', 'gpt-4.1-mini', 'caller', 'workspace', 5, 5)`, e.wsA); err != nil {
		t.Fatal(err)
	}
	code, body := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}})
	fields, _ := body["fields"].(map[string]any)
	if msg, _ := fields["caller"].(string); code != http.StatusBadRequest || !strings.Contains(msg, "free plan's allowance") {
		t.Fatalf("over the cap: %d %v", code, body)
	}
	_, u = e.do(viewer, "GET", "/usage", nil)
	if u["allowance"].(map[string]any)["used"] != float64(1000) || u["sources"].(map[string]any)["openai"] != nil || len(u["usage"].([]any)) != 2 {
		t.Errorf("usage over the cap: %v", u)
	}

	// The workspace's own key still works over the cap; the validator needs one too.
	if code, _ := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
		t.Fatal("put key")
	}
	code, body = e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "validator": map[string]any{"family": "anthropic"}})
	fields, _ = body["fields"].(map[string]any)
	if msg, _ := fields["validator"].(string); code != http.StatusBadRequest || fields["caller"] != nil || !strings.Contains(msg, "add your own anthropic key") {
		t.Fatalf("own caller key, capped validator: %d %v", code, body)
	}

	// A plan with more allowance lets platform keys work again.
	cfg.PlanTokenCaps["pro"] = 1_000_000
	if _, err := e.s.pool.Exec(context.Background(), `UPDATE workspaces SET plan = 'pro' WHERE id = $1`, e.wsA); err != nil {
		t.Fatal(err)
	}
	if code, body := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}}); code != http.StatusCreated {
		t.Errorf("pro plan: %d %v", code, body)
	}
}

func TestUsageWithoutPlatformKeys(t *testing.T) {
	e := newProjectsEnv(t)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	code, u := e.do(admin, "GET", "/usage", nil)
	if code != http.StatusOK || len(u["platform_providers"].([]any)) != 0 || u["sources"].(map[string]any)["openai"] != nil {
		t.Errorf("usage: %d %v", code, u)
	}
	// A project created without any key isn't analyzed.
	slug := e.createProject(admin, "Kettle bot", httpBot)
	if code, _ := e.do(admin, "GET", "/projects/"+slug+"/analysis", nil); code != http.StatusNotFound {
		t.Errorf("analysis without keys: %d", code)
	}
}
