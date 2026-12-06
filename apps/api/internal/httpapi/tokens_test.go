package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

// asToken calls the API the way an agent does: through auth.Require with
// the token in the Authorization header.
func (e *projectsEnv) asToken(secret, method, path string, body any) (int, map[string]any) {
	e.t.Helper()
	r := chi.NewRouter()
	r.Route("/v1", func(r chi.Router) {
		r.Use(auth.New("", nil, e.s.q).Require)
		e.s.v1Routes(r)
	})
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, "/v1"+path, &buf)
	req.Header.Set("Authorization", "Bearer "+secret)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestAgentTokensAndCap(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	ctx := context.Background()
	base := "/projects/" + slug

	// A done round where persona A failed with an open issue.
	_, src := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	srcID := src["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+srcID, nil)
	runs := detail["runs"].([]any)
	e.exec(t, `UPDATE runs SET status = 'done' WHERE round_id = $1`, srcID)
	e.exec(t, `UPDATE rounds SET status = 'done' WHERE id = $1`, srcID)
	for i, raw := range runs {
		r := raw.(map[string]any)
		verdict := "RESOLVED"
		if i == 0 {
			verdict = "UNRESOLVED"
		}
		e.exec(t, `INSERT INTO scores (round_id, persona_id, run_id, validator, verdict, reason, evidence, model, prompt_version)
			VALUES ($1, $2, $3, 'resolved', $4, 'r', '{"findings":[]}', 'm', 'resolved@2')`, srcID, personaOf(r), r["id"], verdict)
	}
	e.exec(t, `WITH i AS (INSERT INTO issues (project_id, title, summary, severity, cause, first_round_id, last_round_id, model, prompt_version)
			SELECT project_id, 'Never helps', '.', 'high', 'prompt', id, id, 'm', 'triage@1' FROM rounds WHERE id = $1 RETURNING id)
		INSERT INTO issue_evidence (issue_id, round_id, run_id, persona_id, quote, note) SELECT i.id, $1, $2, $3, 'q', 'n' FROM i`,
		srcID, runs[0].(map[string]any)["id"], personaOf(runs[0].(map[string]any)))

	// Owners and admins make tokens; the secret is shown once.
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	if code, _ := e.do(member, "POST", base+"/tokens", map[string]any{"name": "x"}); code != http.StatusForbidden {
		t.Errorf("member made a token: %d", code)
	}
	if code, body := e.do(admin, "POST", base+"/tokens", map[string]any{"name": " "}); code != http.StatusBadRequest || body["fields"] == nil {
		t.Errorf("blank name: %d %v", code, body)
	}
	code, made := e.do(admin, "POST", base+"/tokens", map[string]any{"name": "Claude Code on my laptop"})
	if code != http.StatusCreated {
		t.Fatalf("create token: %d %v", code, made)
	}
	secret := made["secret"].(string)
	tok := made["token"].(map[string]any)
	if !strings.HasPrefix(secret, "hb_") || !strings.HasPrefix(secret, tok["prefix"].(string)) || len(secret) < 40 {
		t.Fatalf("token = %v / %s", tok, secret)
	}
	code, list := e.do(admin, "GET", base+"/tokens", nil)
	if toks := list["tokens"].([]any); code != http.StatusOK || len(toks) != 1 || toks[0].(map[string]any)["name"] != "Claude Code on my laptop" ||
		list["cap"].(map[string]any)["daily_usd"] != float64(2) || list["cap"].(map[string]any)["spent_today_usd"] != float64(0) {
		t.Fatalf("list = %d %v", code, list)
	}
	if strings.Contains(mustJSON(list), secret) {
		t.Error("the secret is listed")
	}

	// What a token may and may not do.
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{"GET", base + "/brief", http.StatusOK},
		{"GET", base + "/issues", http.StatusOK},
		{"GET", base + "/rounds/" + srcID + "/report", http.StatusOK},
		{"GET", base + "/agent-cap", http.StatusOK},
		{"GET", "/me", http.StatusForbidden},
		{"GET", "/projects", http.StatusForbidden},
		{"POST", base + "/rounds", http.StatusForbidden},
		{"PATCH", base, http.StatusForbidden},
		{"GET", base + "/tokens", http.StatusForbidden},
		{"PUT", base + "/agent-cap", http.StatusForbidden},
		{"POST", base + "/rounds/" + srcID + "/rescore", http.StatusForbidden},
	} {
		if code, body := e.asToken(secret, c.method, c.path, map[string]any{}); code != c.want {
			t.Errorf("%s %s: %d %v, want %d", c.method, c.path, code, body, c.want)
		}
	}
	other := e.createProject(admin, "Other bot", httpBot)
	if code, _ := e.asToken(secret, "GET", "/projects/"+other+"/issues", nil); code != http.StatusNotFound {
		t.Errorf("another project: %d", code)
	}
	if code, _ := e.asToken("hb_not-a-real-token", "GET", base+"/issues", nil); code != http.StatusUnauthorized {
		t.Errorf("bad token: %d", code)
	}

	// A recheck: no usage recorded for the source round, so the fallback
	// estimate ($0.05 a run) for A plus a baseline.
	code, rc := e.asToken(secret, "POST", base+"/rounds/"+srcID+"/recheck", nil)
	if code != http.StatusCreated || rc["recheck_of"] != srcID {
		t.Fatalf("token recheck: %d %v", code, rc)
	}
	var byToken string
	var estimate int64
	if err := e.s.pool.QueryRow(ctx, `SELECT started_by_token::text, agent_estimate_microusd FROM rounds WHERE id = $1`, rc["id"]).Scan(&byToken, &estimate); err != nil ||
		byToken != tok["id"] || estimate != 100_000 {
		t.Fatalf("recheck round: token %s estimate %d, %v", byToken, estimate, err)
	}

	// Usage on the source round: 1M gpt-4.1 input tokens ($2) over 3 runs.
	e.exec(t, `INSERT INTO llm_usage (workspace_id, provider, model, role, key_source, input_tokens, output_tokens, round_id)
		VALUES ($1, 'openai', 'gpt-4.1', 'validator', 'workspace', 1000000, 0, $2)`, e.wsA, srcID)
	// $0.67 a run x 2 runs: 0.10 + 1.34 fits under $2.
	if code, body := e.asToken(secret, "POST", base+"/rounds/"+srcID+"/recheck", nil); code != http.StatusCreated {
		t.Fatalf("second recheck: %d %v", code, body)
	}
	// A third would pass the cap while the others still run.
	code, refused := e.asToken(secret, "POST", base+"/rounds/"+srcID+"/recheck", nil)
	capJSON, _ := refused["cap"].(map[string]any)
	if code != http.StatusTooManyRequests || capJSON["spent_today_usd"] != 1.43 || capJSON["estimate_usd"] != 1.33 ||
		!strings.Contains(refused["error"].(string), "$2.00 daily cap") {
		t.Fatalf("over the cap: %d %v", code, refused)
	}
	// Rounds people start never count or get blocked.
	if code, _ := e.do(admin, "POST", base+"/rounds/"+srcID+"/recheck", nil); code != http.StatusCreated {
		t.Errorf("admin recheck blocked: %d", code)
	}

	// An owner raises the cap; the token can go on.
	if code, body := e.do(admin, "PUT", base+"/agent-cap", map[string]any{"daily_usd": -1}); code != http.StatusBadRequest || body["fields"] == nil {
		t.Errorf("negative cap: %d %v", code, body)
	}
	if code, body := e.do(admin, "PUT", base+"/agent-cap", map[string]any{"daily_usd": 5}); code != http.StatusOK || body["cap"].(map[string]any)["daily_usd"] != float64(5) {
		t.Fatalf("raise cap: %d %v", code, body)
	}
	if code, _ := e.asToken(secret, "POST", base+"/rounds/"+srcID+"/recheck", nil); code != http.StatusCreated {
		t.Errorf("recheck after raising: %d", code)
	}

	// last used is set; a revoked token stops working.
	var used bool
	if err := e.s.pool.QueryRow(ctx, `SELECT last_used_at IS NOT NULL FROM project_tokens WHERE id = $1`, tok["id"]).Scan(&used); err != nil || !used {
		t.Errorf("last used not set: %v", err)
	}
	if code, _ := e.do(admin, "DELETE", base+"/tokens/"+tok["id"].(string), nil); code != http.StatusNoContent {
		t.Fatalf("revoke: %d", code)
	}
	if code, _ := e.asToken(secret, "GET", base+"/issues", nil); code != http.StatusUnauthorized {
		t.Errorf("revoked token: %d", code)
	}
	if code, _ := e.do(admin, "DELETE", base+"/tokens/"+tok["id"].(string), nil); code != http.StatusNotFound {
		t.Errorf("revoke twice: %d", code)
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
