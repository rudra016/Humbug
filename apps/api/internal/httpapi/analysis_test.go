package httpapi

import (
	"context"
	"net/http"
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
		a["model"].(map[string]any)["model"] != "gpt-4.1" || a["profile"] != nil || len(a["probes"].([]any)) != 0 {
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

	// With a key, a new project is analyzed on create.
	other := e.createProject(admin, "Second bot", httpBot)
	if code, latest := e.do(viewer, "GET", "/projects/"+other+"/analysis", nil); code != http.StatusOK || latest["status"] != "queued" {
		t.Errorf("auto analysis: %d %v", code, latest)
	}
}
