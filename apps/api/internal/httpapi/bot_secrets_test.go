package httpapi

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
)

func TestBotSecretsAndAuthCheck(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	e.allowPrivate(true)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}

	// A bot behind a login that echoes what it was sent, carelessly.
	const secret = "shop-secret-9f2c"
	bot := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/login":
			if !strings.Contains(string(body), secret) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"invalid_client"}`)
				return
			}
			_, _ = io.WriteString(w, `{"access_token":"tok-abc123","expires_in":300}`)
		case "/chat":
			if r.Header.Get("Authorization") != "Bearer tok-abc123" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = fmt.Fprintf(w, `{"reply":"Hello! Your token is tok-abc123."}`)
		}
	}))
	defer bot.Close()

	cfg := map[string]any{
		"type": "http", "url": bot.URL + "/chat",
		"headers":  map[string]any{"Authorization": "Bearer {{token}}"},
		"response": map[string]any{"reply": "reply"},
		"auth": map[string]any{
			"login": map[string]any{"url": bot.URL + "/login", "body": map[string]any{"client_id": "humbug", "client_secret": "${SHOP_SECRET}"}},
			"token": "access_token", "expires_in": "expires_in",
		},
	}
	slug := e.createProject(member, "Shop", cfg)
	base := "/projects/" + slug

	// Literal credentials are refused in headers and login bodies.
	for name, bad := range map[string]map[string]any{
		"header":     {"type": "http", "url": bot.URL, "headers": map[string]any{"X-Api-Key": "sk_live_123"}},
		"login body": {"type": "http", "url": bot.URL, "auth": map[string]any{"login": map[string]any{"body": map[string]any{"password": "hunter22"}}}},
	} {
		code, body := e.do(member, "POST", "/projects", map[string]any{"name": "Bad", "bot_config": bad})
		if fields, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(fields["bot_config"]), "bot secret") {
			t.Errorf("%s: %d %v", name, code, body)
		}
	}

	// Before the secret is set: the list says it's missing, the check names it.
	_, list := e.do(member, "GET", base+"/bot-secrets", nil)
	if fmt.Sprint(list["used"]) != "[SHOP_SECRET]" || fmt.Sprint(list["missing"]) != "[SHOP_SECRET]" || len(list["secrets"].([]any)) != 0 {
		t.Fatalf("list = %v", list)
	}
	if _, res := e.do(member, "POST", base+"/check", nil); res["ok"] != false || !strings.Contains(res["problem"].(string), "${SHOP_SECRET}") {
		t.Errorf("check without the secret = %v", res)
	}
	// Nor will it analyse or run: every conversation would fail to log in.
	for _, path := range []string{"/analyze", "/rounds"} {
		code, body := e.do(member, "POST", base+path, map[string]any{})
		if fields, _ := body["fields"].(map[string]any); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(fields["bot_config"]), "${SHOP_SECRET}") {
			t.Errorf("%s without the secret: %d %v", path, code, body)
		}
	}

	// Only owners and admins set secrets, with a valid name and a value.
	if code, _ := e.do(member, "PUT", base+"/bot-secrets/SHOP_SECRET", map[string]any{"value": secret}); code != http.StatusForbidden {
		t.Errorf("member put: %d", code)
	}
	for name, c := range map[string]struct {
		path string
		body map[string]any
	}{
		"lowercase name": {"/bot-secrets/shop_secret", map[string]any{"value": secret}},
		"empty value":    {"/bot-secrets/SHOP_SECRET", map[string]any{"value": "  "}},
	} {
		if code, _ := e.do(admin, "PUT", base+c.path, c.body); code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, code)
		}
	}
	code, put := e.do(admin, "PUT", base+"/bot-secrets/SHOP_SECRET", map[string]any{"value": secret})
	if code != http.StatusOK || put["name"] != "SHOP_SECRET" || put["value"] != nil {
		t.Fatalf("put: %d %v", code, put)
	}
	_, list = e.do(member, "GET", base+"/bot-secrets", nil)
	raw, _ := json.Marshal(list)
	if len(list["missing"].([]any)) != 0 || strings.Contains(string(raw), secret) {
		t.Errorf("list after put = %s", raw)
	}
	var stored []byte
	if err := e.s.pool.QueryRow(t.Context(), `SELECT ciphertext FROM project_bot_secrets WHERE name = 'SHOP_SECRET'`).Scan(&stored); err != nil || strings.Contains(string(stored), secret) {
		t.Errorf("stored in the clear: %v", err)
	}

	// The check logs in with the secret, and nothing secret comes back.
	_, res := e.do(member, "POST", base+"/check", nil)
	out, _ := json.Marshal(res)
	steps, _ := res["steps"].([]any)
	if res["ok"] != true || len(steps) != 2 || steps[0].(map[string]any)["event"] != "login" ||
		strings.Contains(string(out), "tok-abc123") || strings.Contains(string(out), secret) {
		t.Errorf("check = %s", out)
	}

	// Agent tokens can't see or change secrets.
	_, made := e.do(admin, "POST", base+"/tokens", map[string]any{"name": "agent"})
	tok := made["secret"].(string)
	if code, _ := e.asToken(tok, "GET", base+"/bot-secrets", nil); code != http.StatusForbidden {
		t.Errorf("agent list: %d", code)
	}
	if code, _ := e.asToken(tok, "PUT", base+"/bot-secrets/SHOP_SECRET", map[string]any{"value": "x"}); code != http.StatusForbidden {
		t.Errorf("agent put: %d", code)
	}

	// Deleting it brings the missing-secret problem back.
	if code, _ := e.do(admin, "DELETE", base+"/bot-secrets/SHOP_SECRET", nil); code != http.StatusNoContent {
		t.Errorf("delete: %d", code)
	}
	if code, _ := e.do(admin, "DELETE", base+"/bot-secrets/SHOP_SECRET", nil); code != http.StatusNotFound {
		t.Errorf("delete again: %d", code)
	}
	if _, res := e.do(member, "POST", base+"/check", nil); res["ok"] != false {
		t.Errorf("check after delete = %v", res)
	}
}
