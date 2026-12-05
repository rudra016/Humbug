package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

// allowPrivate lets this env's server reach httptest bots on 127.0.0.1.
func (e *projectsEnv) allowPrivate(allow bool) {
	cfg := *e.s.cfg
	cfg.AllowPrivateBotURLs = allow
	e.s.cfg = &cfg
}

func (e *projectsEnv) createProject(p auth.Principal, name string, cfg any) string {
	e.t.Helper()
	code, body := e.do(p, "POST", "/projects", map[string]any{"name": name, "bot_config": cfg})
	if code != http.StatusCreated {
		e.t.Fatalf("create %s: %d %v", name, code, body)
	}
	return body["slug"].(string)
}

func TestCreateAcceptsSkillConfigs(t *testing.T) {
	e := newProjectsEnv(t)
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}

	// The skill's bot.json: no type, url only inside the steps, a ${SECRET} header.
	skill := map[string]any{
		"headers":  map[string]any{"authorization": "Bearer ${BOT_API_KEY}"},
		"start":    map[string]any{"url": "https://bot.example.com/api/chat", "body": map[string]any{"message": "conversation started"}},
		"say":      map[string]any{"url": "https://bot.example.com/api/chat", "body": map[string]any{"message": "{{message}}"}},
		"response": map[string]any{"reply": "messages[].text", "session": "sessionId"},
	}
	slug := e.createProject(member, "Skill bot", skill)
	_, body := e.do(member, "GET", "/projects/"+slug, nil)
	if h := body["bot_config"].(map[string]any)["headers"].(map[string]any)["authorization"]; h != "Bearer ${BOT_API_KEY}" {
		t.Errorf("secret reference not stored as written: %v", h)
	}

	e.createProject(member, "Command bot", map[string]any{"adapter": "command", "command": []any{"node", "bot-turn.js"}})
	e.createProject(member, "Chat bot", map[string]any{"type": "chat_completions", "url": "https://llm.example.com/v1", "model": "support"})

	for name, cfg := range map[string]any{
		"say step without url":    map[string]any{"say": map[string]any{"body": map[string]any{}}},
		"empty command list":      map[string]any{"type": "command", "command": []any{}},
		"chat_completions no url": map[string]any{"type": "chat_completions"},
	} {
		code, body := e.do(member, "POST", "/projects", map[string]any{"name": "X", "bot_config": cfg})
		if fields, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || fields["bot_config"] == nil {
			t.Errorf("%s: %d %v, want 400 on bot_config", name, code, body)
		}
	}
}

func TestCheckEndpoint(t *testing.T) {
	e := newProjectsEnv(t)
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	viewer := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "viewer"}

	var lastMessage string
	botSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		lastMessage, _ = body["message"].(string)
		_, _ = io.WriteString(w, `{"reply":"I can help with billing."}`)
	}))
	defer botSrv.Close()

	good := e.createProject(member, "Local bot", map[string]any{"type": "http", "url": botSrv.URL, "response": map[string]any{"reply": "reply"}})

	// Private addresses are refused unless the dev flag allows them.
	e.allowPrivate(false)
	code, body := e.do(member, "POST", "/projects/"+good+"/check", nil)
	if code != http.StatusOK || body["ok"] != false || !strings.Contains(body["problem"].(string), "not public") {
		t.Fatalf("private bot, flag off: %d %v", code, body)
	}

	e.allowPrivate(true)
	code, body = e.do(member, "POST", "/projects/"+good+"/check", map[string]any{"message": "Do you do refunds?"})
	if code != http.StatusOK || body["ok"] != true {
		t.Fatalf("check: %d %v", code, body)
	}
	steps := body["steps"].([]any)
	if say := steps[0].(map[string]any); len(steps) != 1 || say["event"] != "say" || say["reply"] != "I can help with billing." || say["status"] != float64(200) {
		t.Errorf("steps = %v", steps)
	}
	if lastMessage != "Do you do refunds?" {
		t.Errorf("bot got %q", lastMessage)
	}

	if code, _ := e.do(viewer, "POST", "/projects/"+good+"/check", nil); code != http.StatusForbidden {
		t.Errorf("viewer: %d, want 403", code)
	}
	if code, _ := e.do(member, "POST", "/projects/nope/check", nil); code != http.StatusNotFound {
		t.Errorf("unknown project: %d, want 404", code)
	}
	if code, _ := e.do(member, "POST", "/projects/"+good+"/check", map[string]any{"message": strings.Repeat("x", 2001)}); code != http.StatusBadRequest {
		t.Errorf("long message: %d, want 400", code)
	}

	secret := e.createProject(member, "Secret bot", map[string]any{"url": botSrv.URL, "headers": map[string]any{"x-key": "${BOT_KEY}", "x-other": "${BOT_KEY}"}})
	_, body = e.do(member, "POST", "/projects/"+secret+"/check", nil)
	if p, _ := body["problem"].(string); body["ok"] != false || !strings.Contains(p, "${BOT_KEY},") || strings.Count(p, "${BOT_KEY}") != 1 {
		t.Errorf("secret bot: %v", body)
	}

	command := e.createProject(member, "Command bot", map[string]any{"type": "command", "command": "node bot.js"})
	_, body = e.do(member, "POST", "/projects/"+command+"/check", nil)
	if p, _ := body["problem"].(string); body["ok"] != false || !strings.Contains(p, "humbug CLI") {
		t.Errorf("command bot: %v", body)
	}
}
