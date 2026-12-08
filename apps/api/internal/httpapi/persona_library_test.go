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

func TestPersonaLibraryEndpoints(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}

	code, lib := e.do(viewer, "GET", "/persona-library", nil)
	presets, _ := lib["presets"].([]any)
	if code != http.StatusOK || len(presets) != 26 {
		t.Fatalf("library: %d %d presets", code, len(presets))
	}
	if p := presets[8].(map[string]any); p["face"] != float64(9) || p["name"] != "Priya" || p["gender"] != "female" || p["age"] != float64(31) {
		t.Errorf("preset 9 = %v", p)
	}

	slug := e.createProject(admin, "Kettle bot", httpBot)
	base := "/projects/" + slug + "/personas"
	field := func(body map[string]any, k string) string {
		f, _ := body["fields"].(map[string]any)
		return fmt.Sprint(f[k])
	}
	// No profile yet.
	if code, body := e.do(admin, "POST", base+"/library", map[string]any{"faces": []int{9}}); code != http.StatusBadRequest || !strings.Contains(field(body, "profile"), "analyze the bot first") {
		t.Errorf("no profile: %d %v", code, body)
	}
	if _, err := e.s.pool.Exec(context.Background(), `UPDATE projects SET bot_profile = '{"summary":"x"}' WHERE slug = $1 AND workspace_id = $2`, slug, e.wsA); err != nil {
		t.Fatal(err)
	}
	// No key for the analysis model.
	if code, body := e.do(admin, "POST", base+"/library", map[string]any{"faces": []int{9}}); code != http.StatusBadRequest || !strings.Contains(field(body, "model"), "no model provider key") {
		t.Errorf("no key: %d %v", code, body)
	}
	if code, _ := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
		t.Fatal("put key")
	}
	if code, _ := e.do(admin, "POST", base+"/starter", nil); code != http.StatusCreated { // faces 2, 6, 8, 12
		t.Fatal("starter")
	}
	for name, tc := range map[string]struct {
		faces []int
		want  string
	}{
		"none":      {[]int{}, "at least one"},
		"not drawn": {[]int{27}, "not in the library: 27"},
		"twice":     {[]int{9, 9}, "listed twice: 9"},
		"in use":    {[]int{9, 6}, "already in this project: 6"},
	} {
		if code, body := e.do(admin, "POST", base+"/library", map[string]any{"faces": tc.faces}); code != http.StatusBadRequest || !strings.Contains(field(body, "faces"), tc.want) {
			t.Errorf("%s: %d %v", name, code, body)
		}
	}
	if code, _ := e.do(viewer, "POST", base+"/library", map[string]any{"faces": []int{9}}); code != http.StatusForbidden {
		t.Errorf("viewer: %d", code)
	}
	if code, body := e.do(admin, "POST", base+"/library", map[string]any{"faces": []int{9, 23}}); code != http.StatusAccepted || body["queued"] != true {
		t.Errorf("add: %d %v", code, body)
	}
	if code, body := e.do(admin, "POST", base+"/rewrite", nil); code != http.StatusAccepted || body["rewrite"] != true {
		t.Errorf("rewrite: %d %v", code, body)
	}
	var jobs int
	if err := e.s.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM river_job WHERE kind = 'write_personas' AND queue = $1 AND args->>'project_id' = (SELECT id::text FROM projects WHERE slug = $2 AND workspace_id = $3)`,
		testQueue, slug, e.wsA).Scan(&jobs); err != nil || jobs != 2 {
		t.Errorf("jobs = %d (%v)", jobs, err)
	}

	empty := e.createProject(admin, "No personas", httpBot)
	if code, body := e.do(admin, "POST", "/projects/"+empty+"/personas/rewrite", nil); code != http.StatusBadRequest || field(body, "personas") == "<nil>" {
		t.Errorf("rewrite with none: %d %v", code, body)
	}
}
