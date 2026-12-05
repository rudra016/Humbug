package httpapi

import (
	"context"
	"net/http"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

func TestUpdateProject(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}
	path := "/projects/" + slug

	code, p := e.do(admin, "PATCH", path, map[string]any{"name": "  Kettle bot v2 ", "bot_context": "You are Kettle Co's assistant."})
	if code != http.StatusOK || p["name"] != "Kettle bot v2" || p["slug"] != slug || p["bot_context"] != "You are Kettle Co's assistant." {
		t.Fatalf("rename: %d %v", code, p)
	}
	newBot := map[string]any{"type": "http", "url": "https://bot.example.com/chat", "response": map[string]any{"reply": "answer"}}
	if code, p = e.do(admin, "PATCH", path, map[string]any{"bot_config": newBot}); code != http.StatusOK || p["name"] != "Kettle bot v2" ||
		p["bot_config"].(map[string]any)["url"] != "https://bot.example.com/chat" {
		t.Fatalf("bot config: %d %v", code, p)
	}
	if code, p = e.do(admin, "PATCH", path, map[string]any{"bot_context": ""}); code != http.StatusOK || p["bot_context"] != nil {
		t.Errorf("clear context: %d %v", code, p["bot_context"])
	}

	for name, body := range map[string]map[string]any{
		"empty name": {"name": " "},
		"bad bot":    {"bot_config": map[string]any{"type": "http"}},
	} {
		code, resp := e.do(admin, "PATCH", path, body)
		if fields, _ := resp["fields"].(map[string]any); code != http.StatusBadRequest || len(fields) == 0 {
			t.Errorf("%s: %d %v", name, code, resp)
		}
	}
	if code, _ := e.do(viewer, "PATCH", path, map[string]any{"name": "x"}); code != http.StatusForbidden {
		t.Errorf("viewer: %d", code)
	}
	if code, _ := e.do(admin, "PATCH", "/projects/nope", map[string]any{"name": "x"}); code != http.StatusNotFound {
		t.Errorf("missing project: %d", code)
	}
}

func TestDeleteProject(t *testing.T) {
	e, admin, slug := roundsEnv(t)
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	path := "/projects/" + slug

	_, round := e.do(admin, "POST", path+"/rounds", map[string]any{"caller": map[string]any{"family": "openai"}, "repeats": 1})
	if code, _ := e.do(member, "DELETE", path, nil); code != http.StatusForbidden {
		t.Errorf("member delete: %d", code)
	}
	if code, body := e.do(admin, "DELETE", path, nil); code != http.StatusConflict {
		t.Errorf("delete with a pending round: %d %v", code, body)
	}
	if code, _ := e.do(admin, "POST", path+"/rounds/"+round["id"].(string)+"/cancel", nil); code != http.StatusOK {
		t.Fatalf("cancel: %d", code)
	}
	if code, _ := e.do(admin, "DELETE", path, nil); code != http.StatusNoContent {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := e.do(admin, "GET", path, nil); code != http.StatusNotFound {
		t.Errorf("get after delete: %d", code)
	}
	var left int
	if err := e.s.pool.QueryRow(context.Background(), `SELECT count(*) FROM rounds WHERE id = $1`, round["id"]).Scan(&left); err != nil || left != 0 {
		t.Errorf("round left behind: %d (%v)", left, err)
	}
}
