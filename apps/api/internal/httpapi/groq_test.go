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
	"github.com/rudra016/humbug/apps/api/internal/models"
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

// The open-source ladder (hb-132) on production settings (no private bot
// URLs, no platform keys): a workspace with only a Groq key analyses and runs
// rounds on gpt-oss-120b, a better key takes over when it's added, and with
// no key the message names every provider that would do. Separation by maker
// counts the model's maker: Groq's gpt-oss is OpenAI's, Qwen isn't.
func TestModelLadder(t *testing.T) {
	e := newProjectsEnv(t)
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	e.withMasterKey(master)
	e.s.cfg.PlatformKeys = map[string]string{}
	admin := auth.Principal{UserID: e.user, WorkspaceID: e.wsA, Role: "admin"}
	slug := e.createProject(admin, "Kettle bot", httpBot)
	if code, _ := e.do(admin, "POST", "/projects/"+slug+"/personas/starter", nil); code != http.StatusCreated {
		t.Fatal("starter")
	}
	base := "/projects/" + slug + "/rounds"
	model := func(m map[string]any, k string) string {
		v, _ := m[k].(map[string]any)
		return fmt.Sprintf("%v/%v", v["family"], v["model"])
	}
	defaults := func() map[string]string {
		_, m := e.do(admin, "GET", "/models", nil)
		out := map[string]string{}
		for _, role := range []string{"caller", "validator", "analysis"} {
			list, _ := m[role].([]any)
			for _, o := range list {
				if o := o.(map[string]any); o["default"] == true {
					out[role] = fmt.Sprintf("%v/%v", o["family"], o["model"])
				}
			}
		}
		return out
	}
	put := func(provider string) {
		t.Helper()
		if code, _ := e.do(admin, "PUT", "/provider-keys/"+provider, map[string]any{"key": "sk-test-not-real-0000"}); code != http.StatusOK {
			t.Fatalf("put %s", provider)
		}
	}

	code, body := e.do(admin, "POST", "/projects/"+slug+"/analyze", nil)
	if f, _ := body["fields"].(map[string]any); code != http.StatusBadRequest ||
		!strings.Contains(fmt.Sprint(f["model"]), "add an Anthropic, OpenAI, Google or Groq key in settings (a free Groq key is enough to try Humbug)") {
		t.Errorf("no key: %d %v", code, body)
	}

	put("groq")
	gptOSS := "groq/openai/gpt-oss-120b"
	if d := defaults(); d["caller"] != gptOSS || d["validator"] != gptOSS || d["analysis"] != gptOSS {
		t.Errorf("groq only: defaults %v", d)
	}
	if code, a := e.do(admin, "POST", "/projects/"+slug+"/analyze", nil); code != http.StatusAccepted || model(a, "model") != gptOSS {
		t.Errorf("groq only: analysis %d %v", code, a)
	}
	if code, r := e.do(admin, "POST", base, map[string]any{}); code != http.StatusCreated || model(r, "caller") != gptOSS || model(r, "validator") != gptOSS {
		t.Errorf("groq only: round %d %v", code, r)
	}

	put("openai")
	if d := defaults(); d["caller"] != "openai/gpt-4.1-mini" || d["validator"] != "openai/gpt-4.1" || d["analysis"] != "openai/gpt-4.1-mini" {
		t.Errorf("openai and groq: defaults %v", d)
	}
	put("anthropic")
	if d := defaults(); d["caller"] != "anthropic/claude-sonnet-5-5" || d["validator"] != "anthropic/claude-sonnet-5-5" || d["analysis"] != "anthropic/claude-sonnet-5-5" {
		t.Errorf("anthropic too: defaults %v", d)
	}

	e.s.cfg.Models.Separation = models.SeparateMaker
	groq := map[string]any{"caller": map[string]any{"family": "groq"}, "validator": map[string]any{"family": "groq"}}
	if code, r := e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "qroq"}}); code != http.StatusBadRequest {
		t.Errorf("unknown family: %d %v", code, r)
	}
	if code, r := e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "groq", "model": "qwen/qwen3.8-27b"}}); code != http.StatusBadRequest {
		t.Errorf("qwen isn't a caller model: %d %v", code, r)
	}
	if code, r := e.do(admin, "POST", base, groq); code != http.StatusCreated || model(r, "caller") != gptOSS || model(r, "validator") != "groq/qwen/qwen3.8-27b" {
		t.Errorf("groq caller, groq validator: %d caller %s validator %s", code, model(r, "caller"), model(r, "validator"))
	}
	code, r := e.do(admin, "POST", base, map[string]any{"caller": map[string]any{"family": "groq"}, "validator": map[string]any{"family": "groq", "model": "openai/gpt-oss-120b"}})
	if f, _ := r["fields"].(map[string]any); code != http.StatusBadRequest || !strings.Contains(fmt.Sprint(f["validator"]), "both are made by openai") {
		t.Errorf("gpt-oss judging gpt-oss: %d %v", code, r)
	}
}
