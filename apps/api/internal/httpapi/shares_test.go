package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

// public calls the no-sign-in routes.
func (e *projectsEnv) public(t *testing.T, path string) (int, map[string]any, string) {
	t.Helper()
	r := chi.NewRouter()
	e.s.publicRoutes(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return rec.Code, body, rec.Body.String()
}

func TestRoundShare(t *testing.T) {
	e, admin, slug, id, runs := scoredRound(t)
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	base := "/projects/" + slug + "/rounds/" + id
	walter, w1, w2 := personaOf(runs[0]), runs[0]["id"].(string), runs[1]["id"].(string)
	e.exec(t, `UPDATE runs SET status = 'done', transcript = '[{"role":"persona","text":"Where is my kettle?"},{"role":"bot","text":"On its way."}]' WHERE id = $1`, w1)
	e.exec(t, `UPDATE runs SET status = 'failed', error = 'POST https://bot.example.com/chat: HTTP 500', cost_microusd = 1234 WHERE id = $1`, w2)
	e.exec(t, `INSERT INTO scores (round_id, persona_id, run_id, validator, value, reason, evidence, model, prompt_version)
		VALUES ($1, $2, $3, 'understanding', 4, 'Understood.', '{"findings":[]}', 'openai/gpt-4.1', 'understanding@2')`, id, walter, w1)

	if _, r := e.do(admin, "GET", base, nil); r["share"] != nil {
		t.Errorf("share before sharing = %v", r["share"])
	}
	if code, _ := e.do(viewer, "POST", base+"/share", nil); code != http.StatusForbidden {
		t.Errorf("viewer share: %d", code)
	}
	code, sh := e.do(admin, "POST", base+"/share", nil)
	token, _ := sh["token"].(string)
	if code != http.StatusCreated || len(token) < 20 || sh["path"] != "/r/"+token {
		t.Fatalf("share: %d %v", code, sh)
	}
	if code, again := e.do(admin, "POST", base+"/share", nil); code != http.StatusOK || again["token"] != token {
		t.Errorf("share again keeps the link: %d %v", code, again)
	}
	if _, r := e.do(viewer, "GET", base, nil); r["share"].(map[string]any)["path"] != "/r/"+token {
		t.Errorf("round share = %v", r["share"])
	}

	code, rep, raw := e.public(t, "/public/reports/"+token)
	if code != http.StatusOK || rep["project"].(map[string]any)["name"] != "Kettle bot" || rep["round"].(map[string]any)["id"] != id ||
		len(rep["personas"].([]any)) != 3 || len(rep["runs"].([]any)) != 6 {
		t.Fatalf("public report: %d %v", code, rep)
	}
	for _, secret := range []string{"bot.example.com", slug, e.wsA, "cost_microusd", "bot_config"} {
		if strings.Contains(raw, secret) {
			t.Errorf("public report leaks %q", secret)
		}
	}
	code, run, raw := e.public(t, "/public/reports/"+token+"/runs/"+w1)
	if code != http.StatusOK || len(run["run"].(map[string]any)["transcript"].([]any)) != 2 || len(run["scores"].([]any)) != 1 {
		t.Errorf("public run: %d %v", code, run)
	}
	code, failed, raw2 := e.public(t, "/public/reports/"+token+"/runs/"+w2)
	if code != http.StatusOK || failed["run"].(map[string]any)["error"] != "This conversation didn't finish." {
		t.Errorf("public failed run: %d %v", code, failed)
	}
	for _, s := range []string{raw, raw2} {
		if strings.Contains(s, "bot.example.com") || strings.Contains(s, "cost_microusd") || strings.Contains(s, "input_tokens") {
			t.Errorf("public run leaks: %s", s)
		}
	}

	// A run of another round isn't reachable through this link.
	_, other := e.do(admin, "POST", "/projects/"+slug+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	_, od := e.do(admin, "GET", "/projects/"+slug+"/rounds/"+other["id"].(string), nil)
	otherRun := od["runs"].([]any)[0].(map[string]any)["id"].(string)
	if code, _, _ := e.public(t, "/public/reports/"+token+"/runs/"+otherRun); code != http.StatusNotFound {
		t.Errorf("other round's run: %d", code)
	}
	if code, _, _ := e.public(t, "/public/reports/not-a-token"); code != http.StatusNotFound {
		t.Errorf("unknown token: %d", code)
	}

	if code, _ := e.do(viewer, "DELETE", base+"/share", nil); code != http.StatusForbidden {
		t.Errorf("viewer unshare: %d", code)
	}
	if code, _ := e.do(admin, "DELETE", base+"/share", nil); code != http.StatusNoContent {
		t.Errorf("unshare: %d", code)
	}
	if code, _, _ := e.public(t, "/public/reports/"+token); code != http.StatusNotFound {
		t.Errorf("after unsharing: %d", code)
	}
	if _, r := e.do(admin, "GET", base, nil); r["share"] != nil {
		t.Errorf("share after unsharing = %v", r["share"])
	}
	if code, sh := e.do(admin, "POST", base+"/share", nil); code != http.StatusCreated || sh["token"] == token {
		t.Errorf("sharing again makes a new link: %d %v", code, sh)
	}
}
