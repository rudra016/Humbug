package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/apps/api/internal/secrets"
	"github.com/rudra016/humbug/apps/api/internal/store"
)

func (e *projectsEnv) withMasterKey(k []byte) {
	cfg := *e.s.cfg
	cfg.EncryptionKey = k
	e.s.cfg = &cfg
}

func TestProviderKeys(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)

	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}
	otherWS := auth.Principal{UserID: e.user, WorkspaceID: e.wsB, Role: "owner"}
	const secret = "sk-proj-TESTONLY-abcd1234"

	code, body := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": "  " + secret + "\n"})
	if code != http.StatusOK || body["provider"] != "openai" || body["last4"] != "1234" {
		t.Fatalf("put: %d %v", code, body)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), "TESTONLY") {
		t.Fatal("response contains the key")
	}

	// Stored encrypted, and the worker helper gets it back.
	q := store.New(e.s.pool)
	row, err := q.GetProviderKey(context.Background(), store.GetProviderKeyParams{WorkspaceID: e.wsA, Provider: "openai"})
	if err != nil || bytes.Contains(row.Ciphertext, []byte("TESTONLY")) {
		t.Fatalf("row: %v", err)
	}
	if got, err := secrets.LoadProviderKey(context.Background(), q, master, e.wsA, "openai"); err != nil || got != secret {
		t.Fatalf("load = %q, %v", got, err)
	}

	// Replacing keeps one row per provider.
	if code, body := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": "sk-proj-second-key-9999"}); code != http.StatusOK || body["last4"] != "9999" {
		t.Fatalf("replace: %d %v", code, body)
	}
	code, body = e.do(member, "GET", "/provider-keys", nil)
	keys := body["keys"].([]any)
	if code != http.StatusOK || len(keys) != 1 || keys[0].(map[string]any)["last4"] != "9999" {
		t.Fatalf("list: %d %v", code, body)
	}
	if _, body := e.do(otherWS, "GET", "/provider-keys", nil); len(body["keys"].([]any)) != 0 {
		t.Errorf("other workspace sees keys: %v", body)
	}

	// Members can't change keys; bad input is refused.
	if code, _ := e.do(member, "PUT", "/provider-keys/openai", map[string]any{"key": secret}); code != http.StatusForbidden {
		t.Errorf("member put: %d", code)
	}
	if code, _ := e.do(member, "DELETE", "/provider-keys/openai", nil); code != http.StatusForbidden {
		t.Errorf("member delete: %d", code)
	}
	if code, _ := e.do(admin, "PUT", "/provider-keys/mistral", map[string]any{"key": secret}); code != http.StatusNotFound {
		t.Errorf("unknown provider: %d", code)
	}
	for _, bad := range []string{"short", "has a space in it"} {
		if code, _ := e.do(admin, "PUT", "/provider-keys/gemini", map[string]any{"key": bad}); code != http.StatusBadRequest {
			t.Errorf("key %q: %d, want 400", bad, code)
		}
	}

	if code, _ := e.do(admin, "DELETE", "/provider-keys/openai", nil); code != http.StatusNoContent {
		t.Errorf("delete: %d", code)
	}
	if code, _ := e.do(admin, "DELETE", "/provider-keys/openai", nil); code != http.StatusNotFound {
		t.Errorf("delete again: %d", code)
	}

	// Without a master key the API refuses to store keys.
	e.withMasterKey(nil)
	if code, _ := e.do(admin, "PUT", "/provider-keys/openai", map[string]any{"key": secret}); code != http.StatusServiceUnavailable {
		t.Errorf("no master key: %d, want 503", code)
	}
}
