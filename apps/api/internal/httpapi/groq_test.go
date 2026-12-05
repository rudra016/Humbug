package httpapi

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/rudra016/humbug/apps/api/internal/auth"
	"github.com/rudra016/humbug/packages/core/llm"
)

func TestGroqKeysAndCheck(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	member := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "member"}

	if code, _ := e.do(admin, "POST", "/provider-keys/groq/check", nil); code != http.StatusNotFound {
		t.Errorf("check before a key: %d", code)
	}
	if code, k := e.do(admin, "PUT", "/provider-keys/groq", map[string]any{"key": "gsk_test_not_real_1234"}); code != http.StatusOK || k["provider"] != "groq" || k["last4"] != "1234" {
		t.Fatalf("put groq: %d %v", code, k)
	}
	if _, list := e.do(member, "GET", "/provider-keys", nil); len(list["keys"].([]any)) != 1 {
		t.Errorf("list: %v", list)
	}

	var gotKey string
	var gotFamily llm.Family
	answer := func(context.Context, llm.Family, string, string) ([]string, error) {
		return []string{"openai/gpt-oss-20b", "qwen/qwen3.8-27b"}, nil
	}
	e.s.listModels = func(ctx context.Context, f llm.Family, key, base string) ([]string, error) {
		gotKey, gotFamily = key, f
		return answer(ctx, f, key, base)
	}
	code, res := e.do(admin, "POST", "/provider-keys/groq/check", nil)
	if code != http.StatusOK || res["ok"] != true || len(res["models"].([]any)) != 2 || gotKey != "gsk_test_not_real_1234" || gotFamily != llm.Groq {
		t.Fatalf("check ok: %d %v (key %q family %s)", code, res, gotKey, gotFamily)
	}
	for want, err := range map[string]error{
		"Groq rejected this key": fmt.Errorf("%w: 401", llm.ErrKeyRejected),
		"out of quota":           fmt.Errorf("%w: 429", llm.ErrQuota),
		"Could not reach Groq":   errors.New("dial tcp: no route"),
	} {
		answer = func(context.Context, llm.Family, string, string) ([]string, error) { return nil, err }
		_, res := e.do(admin, "POST", "/provider-keys/groq/check", nil)
		if msg, _ := res["error"].(string); res["ok"] != false || !strings.Contains(msg, want) {
			t.Errorf("want %q: %v", want, res)
		}
	}
	if code, _ := e.do(member, "POST", "/provider-keys/groq/check", nil); code != http.StatusForbidden {
		t.Errorf("member check: %d", code)
	}
	if code, _ := e.do(admin, "POST", "/provider-keys/mistral/check", nil); code != http.StatusNotFound {
		t.Errorf("unknown provider: %d", code)
	}
	if code, _ := e.do(admin, "DELETE", "/provider-keys/groq", nil); code != http.StatusNoContent {
		t.Errorf("delete: %d", code)
	}
}

// Separation goes by who made the model: Groq's gpt-oss is OpenAI's, Qwen isn't.
// Groq is never picked on its own as a validator; it has to be asked for.
func TestGroqRoundsPickValidatorsByMaker(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	for _, p := range []string{"openai", "groq"} {
		if code, _ := e.do(admin, "PUT", "/provider-keys/"+p, map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
			t.Fatalf("put %s", p)
		}
	}
	slug := e.createProject(admin, "Kettle bot", httpBot)
	if code, _ := e.do(admin, "POST", "/projects/"+slug+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatal("starter")
	}
	base := "/projects/" + slug + "/rounds"
	model := func(m map[string]any, k string) string {
		v, _ := m[k].(map[string]any)
		return fmt.Sprintf("%v/%v", v["family"], v["model"])
	}

	// OpenAI-made callers have no automatic validator: gpt-4.1 is the same
	// maker and Groq is manual only.
	for _, c := range []map[string]any{{"family": "openai"}, {"family": "groq"}} {
		code, r := e.do(admin, "POST", base, map[string]any{"caller": c})
		if f, _ := r["fields"].(map[string]any); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(f["validator"]), "different model maker") {
			t.Errorf("%v caller: %d %v", c, code, r)
		}
	}
	code, r := e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "groq"}, "validator": map[string]any{"family": "groq"}})
	if code != http.StatusCreated || model(r, "caller") != "groq/openai/gpt-oss-20b" || model(r, "validator") != "groq/qwen/qwen3.8-27b" {
		t.Errorf("groq caller, groq validator: %d caller %s validator %s", code, model(r, "caller"), model(r, "validator"))
	}
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "groq", "model": "qwen/qwen3.8-27b"}})
	if code != http.StatusCreated || model(r, "validator") != "openai/gpt-4.1" {
		t.Errorf("groq qwen caller: %d validator %s", code, model(r, "validator"))
	}
	// Asking for groq picks its best model that isn't the caller's maker.
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "groq", "model": "qwen/qwen3.8-27b"}, "validator": map[string]any{"family": "groq"}})
	if code != http.StatusCreated || model(r, "validator") != "groq/openai/gpt-oss-120b" {
		t.Errorf("groq qwen caller, groq validator: %d validator %s", code, model(r, "validator"))
	}
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "openai"}, "validator": map[string]any{"family": "groq"}})
	if code != http.StatusCreated || model(r, "validator") != "groq/qwen/qwen3.8-27b" {
		t.Errorf("openai caller, groq validator: %d validator %s", code, model(r, "validator"))
	}
	code, r = e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "openai"}, "validator": map[string]any{"family": "groq", "model": "openai/gpt-oss-120b"}})
	if f, _ := r["fields"].(map[string]any); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(f["validator"]), "different model maker") {
		t.Errorf("gpt-oss judging gpt-4.1-mini: %d %v", code, r)
	}
}
