package llm

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestListModels(t *testing.T) {
	var gotPath, gotAuth string
	status, body := 200, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization") + r.Header.Get("x-goog-api-key") + r.Header.Get("X-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()
	ctx := context.Background()

	body = `{"data":[{"id":"qwen/qwen3.8-27b"},{"id":"openai/gpt-oss-20b"}]}`
	ids, err := ListModels(ctx, Groq, "gsk-x", srv.URL)
	if err != nil || !slices.Equal(ids, []string{"openai/gpt-oss-20b", "qwen/qwen3.8-27b"}) || gotPath != "/models" || gotAuth != "Bearer gsk-x" {
		t.Errorf("groq: %v %v path %s auth %s", ids, err, gotPath, gotAuth)
	}

	body = `{"models":[{"name":"models/gemini-3.5-flash-lite"}]}`
	if ids, err := ListModels(ctx, Gemini, "g-key", srv.URL); err != nil || !slices.Equal(ids, []string{"gemini-3.5-flash-lite"}) || gotAuth != "g-key" {
		t.Errorf("gemini: %v %v auth %s", ids, err, gotAuth)
	}

	body = `{"data":[{"id":"claude-sonnet-5-5","type":"model","display_name":"Claude Sonnet 5.5","created_at":"2026-01-01T00:00:00Z"}],"has_more":false}`
	if ids, err := ListModels(ctx, Anthropic, "sk-ant", srv.URL); err != nil || !slices.Equal(ids, []string{"claude-sonnet-5-5"}) || !strings.Contains(gotAuth, "sk-ant") {
		t.Errorf("anthropic: %v %v auth %s", ids, err, gotAuth)
	}

	status, body = 401, `{"error":{"message":"Invalid API Key","code":"invalid_api_key"}}`
	if _, err := ListModels(ctx, OpenAI, "bad", srv.URL); !errors.Is(err, ErrKeyRejected) {
		t.Errorf("rejected: %v", err)
	}
	if _, err := ListModels(ctx, Anthropic, "bad", srv.URL); !errors.Is(err, ErrKeyRejected) {
		t.Errorf("anthropic rejected: %v", err)
	}
	status, body = 429, `{"error":{"message":"You exceeded your current quota","code":"insufficient_quota"}}`
	if _, err := ListModels(ctx, OpenAI, "k", srv.URL); !errors.Is(err, ErrQuota) {
		t.Errorf("quota: %v", err)
	}
	srv.Close()
	if _, err := ListModels(ctx, Groq, "k", srv.URL); err == nil || errors.Is(err, ErrKeyRejected) {
		t.Errorf("unreachable: %v", err)
	}
}
