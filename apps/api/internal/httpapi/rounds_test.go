package httpapi

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/models"
)

// planScheme is a scheme whose plans differ (free: OpenAI, Google and,
// locally, Groq; premium adds gpt-4.1 callers and grades on Sonnet), as a
// MODELS_FILE could set while pricing is on. The built-in scheme gives every
// plan the same ladder (hb-132), so the plan logic is tested with this one.
func planScheme(t *testing.T) *models.Scheme {
	t.Helper()
	p := filepath.Join(t.TempDir(), "models.json")
	body := `{"plans":{
	"free":{"caller":[{"family":"openai","model":"gpt-4.1-mini"},{"family":"gemini","model":"gemini-3.5-flash-lite"},{"family":"groq","model":"openai/gpt-oss-20b","local":true}],
		"validator":[{"family":"openai","model":"gpt-4.1"},{"family":"groq","model":"openai/gpt-oss-120b","local":true}],
		"analysis":[{"family":"openai","model":"gpt-4.1-mini"}]},
	"premium":{"caller":[{"family":"openai","model":"gpt-4.1-mini"},{"family":"openai","model":"gpt-4.1"}],
		"validator":[{"family":"anthropic","model":"claude-sonnet-5-5"},{"family":"openai","model":"gpt-4.1"}],
		"analysis":[{"family":"openai","model":"gpt-4.1"},{"family":"openai","model":"gpt-4.1-mini"}]}}}`
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := models.Load(p, false)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// roundsEnv is a project with the starter personas (3 enabled), and OpenAI
// and Anthropic keys (caller and validator).
func roundsEnv(t *testing.T) (*projectsEnv, auth.Principal, string) {
	t.Helper()
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	for _, provider := range []string{"openai", "anthropic"} {
		if code, body := e.do(admin, "PUT", "/provider-keys/"+provider, map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
			t.Fatalf("put %s key: %d %v", provider, code, body)
		}
	}
	slug := e.createProject(admin, "Kettle bot", httpBot)
	if code, body := e.do(admin, "POST", "/projects/"+slug+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatalf("starter: %d %v", code, body)
	}
	return e, admin, slug
}

func TestRoundsCreateGetCancelRetry(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	base := "/projects/" + slug

	code, round := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 2})
	if code != http.StatusCreated {
		t.Fatalf("create: %d %v", code, round)
	}
	caller := round["caller"].(map[string]any)
	counts := round["counts"].(map[string]any)
	if round["label"] != "Round 1" || round["status"] != "pending" || round["total"] != float64(6) || counts["queued"] != float64(6) ||
		caller["model"] != "gpt-4.1-mini" || round["max_turns"] != float64(16) || round["repeats"] != float64(2) ||
		round["validator"].(map[string]any)["model"] != "claude-sonnet-5-5" {
		t.Fatalf("round = %v", round)
	}
	id := round["id"].(string)

	// One converse job per run, inserted with the round.
	var jobs int
	if err := e.s.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM river_job j JOIN runs r ON r.id::text = j.args->>'run_id' WHERE j.kind = 'converse' AND r.round_id = $1`, id,
	).Scan(&jobs); err != nil || jobs != 6 {
		t.Fatalf("jobs = %d, err %v", jobs, err)
	}

	if _, body := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}}); body["label"] != "Round 2" {
		t.Errorf("second round label = %v", body["label"])
	}
	if _, body := e.do(admin, "GET", base+"/rounds", nil); len(body["rounds"].([]any)) != 2 {
		t.Errorf("list = %v", body)
	}

	code, detail := e.do(admin, "GET", base+"/rounds/"+id, nil)
	runs, _ := detail["runs"].([]any)
	if code != http.StatusOK || len(runs) != 6 {
		t.Fatalf("get: %d %v", code, detail)
	}
	first := runs[0].(map[string]any)
	persona := first["persona"].(map[string]any)
	if persona["face"] != float64(2) || persona["name"] != "Wally Grey" || first["repeat_index"] != float64(1) || first["turns"] != float64(0) {
		t.Errorf("first run = %v", first)
	}
	if runs[1].(map[string]any)["repeat_index"] != float64(2) {
		t.Errorf("runs not ordered by persona then repeat: %v", runs[1])
	}
	runID := first["id"].(string)

	code, view := e.do(admin, "GET", base+"/runs/"+runID, nil)
	run, _ := view["run"].(map[string]any)
	if code != http.StatusOK || run["status"] != "queued" || len(run["transcript"].([]any)) != 0 || len(view["scores"].([]any)) != 0 {
		t.Fatalf("run view: %d %v", code, view)
	}

	if code, _ := e.do(admin, "POST", base+"/runs/"+runID+"/retry", nil); code != http.StatusConflict {
		t.Errorf("retry queued run: %d, want 409", code)
	}

	code, cancelled := e.do(admin, "POST", base+"/rounds/"+id+"/cancel", nil)
	if code != http.StatusOK || cancelled["status"] != "cancelled" || cancelled["counts"].(map[string]any)["cancelled"] != float64(6) {
		t.Fatalf("cancel: %d %v", code, cancelled)
	}

	code, retried := e.do(admin, "POST", base+"/runs/"+runID+"/retry", nil)
	if code != http.StatusOK || retried["status"] != "queued" {
		t.Fatalf("retry: %d %v", code, retried)
	}
	if _, after := e.do(admin, "GET", base+"/rounds/"+id, nil); after["status"] != "running" || after["counts"].(map[string]any)["queued"] != float64(1) {
		t.Errorf("round after retry = %v", after)
	}
}

func TestRoundsValidation(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	e.s.cfg.Models = planScheme(t)
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	base := "/projects/" + slug + "/rounds"

	for name, tc := range map[string]struct {
		body  map[string]any
		field string
	}{
		"no key for family":      {map[string]any{"caller": map[string]any{"family": "gemini", "model": "g"}}, "caller"},
		"caller not on the plan": {map[string]any{"caller": map[string]any{"family": "openai", "model": "gpt-4.1"}}, "caller"},
		"validator not on plan":  {map[string]any{"caller": map[string]any{"family": "openai"}, "validator": map[string]any{"family": "anthropic"}}, "validator"},
		"validator without key":  {map[string]any{"caller": map[string]any{"family": "openai"}, "validator": map[string]any{"family": "gemini", "model": "g"}}, "validator"},
		"unknown family":         {map[string]any{"caller": map[string]any{"family": "mistral"}}, "caller"},
		"repeats too high":       {map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 11}, "repeats"},
		"turns too low":          {map[string]any{"caller": map[string]any{"family": "openai"}, "max_turns": 1}, "max_turns"},
	} {
		code, body := e.do(admin, "POST", base, tc.body)
		if fields, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || fields[tc.field] == nil {
			t.Errorf("%s: %d %v, want 400 on %s", name, code, body, tc.field)
		}
	}

	empty := e.createProject(admin, "No personas", httpBot)
	code, body := e.do(admin, "POST", "/projects/"+empty+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}})
	if fields, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || fields["personas"] == nil {
		t.Errorf("no personas: %d %v", code, body)
	}
	if _, body := e.do(admin, "GET", "/projects/"+empty+"/rounds", nil); len(body["rounds"].([]any)) != 0 {
		t.Errorf("failed create left a round behind: %v", body)
	}

	if code, _ := e.do(viewer, "POST", base, map[string]any{"caller": map[string]any{"family": "openai"}}); code != http.StatusForbidden {
		t.Errorf("viewer: %d", code)
	}
	if code, _ := e.do(admin, "GET", base+"/not-a-uuid", nil); code != http.StatusNotFound {
		t.Errorf("bad round id: %d", code)
	}
}

func TestRoundModelChoice(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	e.s.cfg.Models = planScheme(t)
	base := "/projects/" + slug + "/rounds"
	model := func(m map[string]any, k string) string {
		v, _ := m[k].(map[string]any)
		return fmt.Sprintf("%v/%v", v["family"], v["model"])
	}
	field := func(body map[string]any, k string) string {
		f, _ := body["fields"].(map[string]any)
		return fmt.Sprint(f[k])
	}

	// Free plan: the plan's defaults, and only its models.
	code, r := e.do(admin, "POST", base, map[string]any{})
	if code != http.StatusCreated || model(r, "caller") != "openai/gpt-4.1-mini" || model(r, "validator") != "openai/gpt-4.1" {
		t.Errorf("free defaults: %d %v", code, r)
	}
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "anthropic"}})
	if code != http.StatusBadRequest || !strings.Contains(field(r, "caller"), "free plan's caller models are openai/gpt-4.1-mini") {
		t.Errorf("anthropic caller on free: %d %v", code, r)
	}

	// Premium grades on Sonnet 5.5 when it has an Anthropic key, and may ask for gpt-4.1.
	if _, err := e.s.pool.Exec(context.Background(), `UPDATE workspaces SET plan = 'premium' WHERE id = $1`, e.wsA); err != nil {
		t.Fatal(err)
	}
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "openai"}})
	if code != http.StatusCreated || model(r, "validator") != "anthropic/claude-sonnet-5-5" {
		t.Errorf("premium default validator: %d %v", code, r)
	}
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "openai", "model": "gpt-4.1"}, "validator": map[string]any{"family": "openai"}})
	if code != http.StatusCreated || model(r, "caller") != "openai/gpt-4.1" || model(r, "validator") != "openai/gpt-4.1" {
		t.Errorf("premium, same model allowed while separation is none: %d %v", code, r)
	}

	// Separation "model" (the release setting): never the same model.
	e.s.cfg.Models.Separation = models.SeparateModel
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "openai", "model": "gpt-4.1"}, "validator": map[string]any{"family": "openai"}})
	if code != http.StatusBadRequest || !strings.Contains(field(r, "validator"), "same model as the caller") {
		t.Errorf("same model under separation model: %d %v", code, r)
	}
	// Separation "maker": without the Anthropic key, an OpenAI caller has no validator.
	e.s.cfg.Models.Separation = models.SeparateMaker
	if code, _ := e.do(admin, "DELETE", "/provider-keys/anthropic", nil); code != http.StatusNoContent && code != http.StatusOK {
		t.Fatalf("delete key: %d", code)
	}
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "openai"}})
	if code != http.StatusBadRequest || !strings.Contains(field(r, "validator"), "both are made by openai") {
		t.Errorf("one maker under separation maker: %d %v", code, r)
	}
	// No key at all for the plan's models: the providers that would do.
	if code, _ := e.do(admin, "DELETE", "/provider-keys/openai", nil); code != http.StatusNoContent && code != http.StatusOK {
		t.Fatalf("delete key: %d", code)
	}
	code, r = e.do(admin, "POST", base, map[string]any{})
	if code != http.StatusBadRequest || !strings.Contains(field(r, "caller"), "no model provider key: add an OpenAI key in settings") {
		t.Errorf("no keys: %d %v", code, r)
	}
}

// Scores show on the run view; retrying a run clears its persona's scores and
// reopens the round.
func TestRunScoresAndRetryAfterScoring(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	base := "/projects/" + slug
	_, round := e.do(admin, "POST", base+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 2})
	id := round["id"].(string)
	_, detail := e.do(admin, "GET", base+"/rounds/"+id, nil)
	runs := detail["runs"].([]any)
	first := runs[0].(map[string]any)
	runID, personaID := first["id"].(string), first["persona"].(map[string]any)["id"].(string)

	ctx := context.Background()
	for _, st := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE runs SET status = 'failed', error = 'bot down' WHERE round_id = $1`, []any{id}},
		{`UPDATE runs SET status = 'done' WHERE id = $1`, []any{runID}},
		{`UPDATE rounds SET status = 'done' WHERE id = $1`, []any{id}},
		{`UPDATE round_personas SET scored_at = now() WHERE round_id = $1`, []any{id}},
		{`INSERT INTO scores (round_id, persona_id, run_id, validator, value, reason, evidence, model, prompt_version)
		 VALUES ($1, $3, $2, 'understanding', 4, 'Mostly understood.', '{"findings":[]}', 'anthropic/claude-sonnet-5-5', 'understanding@2')`, []any{id, runID, personaID}},
		{`INSERT INTO scores (round_id, persona_id, validator, verdict, reason, model, prompt_version)
		 VALUES ($1, $2, 'same_actions', 'SAME', 'Same actions.', 'anthropic/claude-sonnet-5-5', 'same_actions@2')`, []any{id, personaID}},
	} {
		if _, err := e.s.pool.Exec(ctx, st.sql, st.args...); err != nil {
			t.Fatal(err)
		}
	}

	_, view := e.do(admin, "GET", base+"/runs/"+runID, nil)
	scores := view["scores"].([]any)
	if len(scores) != 2 {
		t.Fatalf("scores = %v", scores)
	}
	u, sa := scores[0].(map[string]any), scores[1].(map[string]any)
	if u["validator"] != "understanding" || u["value"] != float64(4) || u["run_id"] != runID || u["verdict"] != nil ||
		u["prompt_version"] != "understanding@2" || u["evidence"].(map[string]any)["findings"] == nil {
		t.Errorf("understanding = %v", u)
	}
	if sa["validator"] != "same_actions" || sa["run_id"] != nil || sa["verdict"] != "SAME" {
		t.Errorf("same_actions = %v", sa)
	}

	failed := runs[1].(map[string]any)["id"].(string) // same persona, repeat 2
	if code, _ := e.do(admin, "POST", base+"/runs/"+failed+"/retry", nil); code != http.StatusOK {
		t.Fatalf("retry: %d", code)
	}
	var left, gen int
	var scored *time.Time
	if err := e.s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM scores WHERE round_id = $1 AND persona_id = $2),
		scored_at, score_gen FROM round_personas WHERE round_id = $1 AND persona_id = $2`, id, personaID).Scan(&left, &scored, &gen); err != nil {
		t.Fatal(err)
	}
	if left != 0 || scored != nil || gen != 1 {
		t.Errorf("after retry: %d scores, scored_at %v, gen %d", left, scored, gen)
	}
	if _, after := e.do(admin, "GET", base+"/rounds/"+id, nil); after["status"] != "running" {
		t.Errorf("round after retry = %v", after["status"])
	}
}

// GET /models is the plan's models per role, which can run, and the defaults.
func TestModelsEndpoint(t *testing.T) {
	e, admin, _ := roundsEnv(t)
	e.s.cfg.Models = planScheme(t)
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	code, m := e.do(viewer, "GET", "/models", nil)
	if code != http.StatusOK || m["plan"] != "free" || m["separation"] != "none" {
		t.Fatalf("models: %d %v", code, m)
	}
	pick := func(m map[string]any, role string) (def string, n int) {
		for _, x := range m[role].([]any) {
			o := x.(map[string]any)
			n++
			if o["default"] == true {
				def = fmt.Sprintf("%v/%v key=%v", o["family"], o["model"], o["key"])
			}
		}
		return def, n
	}
	if def, n := pick(m, "caller"); def != "openai/gpt-4.1-mini key=true" || n != 2 {
		t.Errorf("caller: %s (%d offered)", def, n)
	}
	if def, n := pick(m, "validator"); def != "openai/gpt-4.1 key=true" || n != 1 {
		t.Errorf("validator: %s (%d offered; groq is local only)", def, n)
	}
	if def, _ := pick(m, "analysis"); def != "openai/gpt-4.1-mini key=true" {
		t.Errorf("analysis: %s", def)
	}
	if _, err := e.s.pool.Exec(context.Background(), `UPDATE workspaces SET plan = 'premium' WHERE id = $1`, e.wsA); err != nil {
		t.Fatal(err)
	}
	if _, m = e.do(admin, "GET", "/models", nil); m["plan"] != "premium" {
		t.Fatalf("premium: %v", m)
	}
	if def, _ := pick(m, "validator"); def != "anthropic/claude-sonnet-5-5 key=true" {
		t.Errorf("premium validator: %s", def)
	}
}
