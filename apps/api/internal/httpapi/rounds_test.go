package httpapi

import (
	"context"
	"crypto/rand"
	"net/http"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

// roundsEnv is a project with the starter personas (3 enabled) and an OpenAI key.
func roundsEnv(t *testing.T) (*projectsEnv, auth.Principal, string) {
	t.Helper()
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	if code, body := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
		t.Fatalf("put key: %d %v", code, body)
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
		caller["model"] != "gpt-4.1-mini" || round["max_turns"] != float64(16) || round["repeats"] != float64(2) {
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
	if persona["face"] != float64(2) || persona["name"] != "Walter" || first["repeat_index"] != float64(1) || first["turns"] != float64(0) {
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
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	base := "/projects/" + slug + "/rounds"

	for name, tc := range map[string]struct {
		body  map[string]any
		field string
	}{
		"no key for family":    {map[string]any{"caller": map[string]any{"family": "anthropic"}}, "caller"},
		"gemini without model": {map[string]any{"caller": map[string]any{"family": "gemini"}}, "caller"},
		"unknown family":       {map[string]any{"caller": map[string]any{"family": "mistral"}}, "caller"},
		"repeats too high":     {map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 11}, "repeats"},
		"turns too low":        {map[string]any{"caller": map[string]any{"family": "openai"}, "max_turns": 1}, "max_turns"},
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
