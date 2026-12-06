package llm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Tests replay provider responses from testdata/ through httptest servers;
// nothing here reaches a real API.

func init() { retryBase = time.Millisecond }

type reply struct {
	status  int
	fixture string
	header  map[string]string
}

type recorded struct {
	path   string
	header http.Header
	body   map[string]any
}

// fixtureServer answers each request with the next reply (the last one
// repeats) and records what it received.
type fixtureServer struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []recorded
}

func serve(t *testing.T, replies ...reply) *fixtureServer {
	t.Helper()
	fs := &fixtureServer{}
	fs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		fs.mu.Lock()
		n := len(fs.reqs)
		fs.reqs = append(fs.reqs, recorded{path: r.URL.Path, header: r.Header.Clone(), body: body})
		fs.mu.Unlock()

		rep := replies[min(n, len(replies)-1)]
		data, err := os.ReadFile(filepath.Join("testdata", rep.fixture))
		if err != nil {
			t.Errorf("fixture: %v", err)
		}
		for k, v := range rep.header {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rep.status)
		_, _ = w.Write(data)
	}))
	t.Cleanup(fs.Close)
	return fs
}

func (fs *fixtureServer) requests() []recorded {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return append([]recorded(nil), fs.reqs...)
}

func newModel(t *testing.T, family Family, model, baseURL string) Model {
	t.Helper()
	m, err := New(Config{Family: family, Model: model, APIKey: "test-key", BaseURL: baseURL, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

var conversation = []Message{
	{Role: User, Content: "Hello, this is Kettle Co support. How can I help?"},
	{Role: Assistant, Content: "My kettle hasn't shipped."},
	{Role: User, Content: "Can you share your order number?"},
}

var verdictSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"verdict": map[string]any{"type": "string", "enum": []any{"pass", "fail"}},
		"reason":  map[string]any{"type": "string"},
	},
	"required":             []any{"verdict", "reason"},
	"additionalProperties": false,
}

type verdict struct {
	Verdict string `json:"verdict"`
	Reason  string `json:"reason"`
}

func TestAnthropicText(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "anthropic_text.json"})
	m := newModel(t, Anthropic, "", srv.URL)
	if m.Name() != DefaultAnthropicModel {
		t.Fatalf("default model = %q", m.Name())
	}

	resp, err := m.Complete(context.Background(), conversation, Options{System: "You are an impatient customer.", MaxTokens: 2000})
	if err != nil {
		t.Fatal(err)
	}
	if want := "Hi, I ordered a kettle last week and it still hasn't shipped. Can you check order 4471?"; resp.Text != want {
		t.Errorf("text = %q", resp.Text)
	}
	if resp.Stop != StopEnd || resp.Usage != (Usage{InputTokens: 412, OutputTokens: 96}) || resp.Model != "claude-sonnet-5-5" {
		t.Errorf("resp = %+v", resp)
	}

	req := srv.requests()[0]
	if req.path != "/v1/messages" || req.header.Get("Authorization") != "Bearer test-key" {
		t.Errorf("path %q, auth %q", req.path, req.header.Get("Authorization"))
	}
	b := req.body
	if b["model"] != "claude-sonnet-5-5" || b["max_tokens"] != float64(2000) {
		t.Errorf("model/max_tokens = %v/%v", b["model"], b["max_tokens"])
	}
	if _, ok := b["thinking"]; ok {
		t.Error("thinking must be left unset (on by default for Sonnet 5.5)")
	}
	if _, ok := b["output_config"]; ok {
		t.Error("output_config sent without a schema")
	}
	if sys := b["system"].([]any)[0].(map[string]any)["text"]; sys != "You are an impatient customer." {
		t.Errorf("system = %v", sys)
	}
	msgs := b["messages"].([]any)
	if len(msgs) != 3 || msgs[1].(map[string]any)["role"] != "assistant" {
		t.Errorf("messages = %v", msgs)
	}
}

func TestAnthropicStructured(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "anthropic_json.json"})
	m := newModel(t, Anthropic, "claude-sonnet-5-5", srv.URL)

	resp, err := m.Complete(context.Background(), conversation, Options{Schema: verdictSchema})
	if err != nil {
		t.Fatal(err)
	}
	var v verdict
	if err := resp.JSON(&v); err != nil || v.Verdict != "fail" {
		t.Fatalf("verdict = %+v, err %v", v, err)
	}
	b := srv.requests()[0].body
	if b["model"] != "claude-sonnet-5-5" || b["max_tokens"] != float64(defaultMaxTokens) {
		t.Errorf("model/max_tokens = %v/%v", b["model"], b["max_tokens"])
	}
	format := b["output_config"].(map[string]any)["format"].(map[string]any)
	if format["type"] != "json_schema" || format["schema"].(map[string]any)["additionalProperties"] != false {
		t.Errorf("format = %v", format)
	}
}

func TestAnthropicRefusal(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "anthropic_refusal.json"})
	_, err := newModel(t, Anthropic, "", srv.URL).Complete(context.Background(), conversation, Options{})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
}

func TestAnthropicTruncatedStructured(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "anthropic_truncated.json"})
	resp, err := newModel(t, Anthropic, "", srv.URL).Complete(context.Background(), conversation, Options{Schema: verdictSchema})
	if !errors.Is(err, ErrTruncated) || resp.Stop != StopMaxTokens {
		t.Fatalf("err = %v, stop %v", err, resp.Stop)
	}
}

func TestAnthropicRetriesOverloaded(t *testing.T) {
	srv := serve(t,
		reply{status: 529, fixture: "anthropic_overloaded.json", header: map[string]string{"Retry-After-Ms": "1"}},
		reply{status: 200, fixture: "anthropic_text.json"},
	)
	resp, err := newModel(t, Anthropic, "", srv.URL).Complete(context.Background(), conversation, Options{})
	if err != nil || resp.Text == "" {
		t.Fatalf("err = %v", err)
	}
	if n := len(srv.requests()); n != 2 {
		t.Errorf("requests = %d, want 2", n)
	}
}

func TestAnthropicClientErrorNotRetried(t *testing.T) {
	srv := serve(t, reply{status: 400, fixture: "anthropic_invalid.json"})
	_, err := newModel(t, Anthropic, "", srv.URL).Complete(context.Background(), conversation, Options{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 400 || apiErr.Message != "max_tokens: Field required" || apiErr.Retryable() {
		t.Fatalf("err = %#v", err)
	}
	if n := len(srv.requests()); n != 1 {
		t.Errorf("requests = %d, want 1", n)
	}
}

func TestOpenAIText(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "openai_text.json"})
	m := newModel(t, OpenAI, "gpt-test", srv.URL)

	resp, err := m.Complete(context.Background(), conversation, Options{System: "You are an impatient customer.", MaxTokens: 500})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Stop != StopEnd || resp.Usage != (Usage{InputTokens: 388, OutputTokens: 17}) || resp.Model != "gpt-test-2026-01-01" {
		t.Errorf("resp = %+v", resp)
	}
	req := srv.requests()[0]
	if req.path != "/chat/completions" || req.header.Get("Authorization") != "Bearer test-key" {
		t.Errorf("path %q, auth %q", req.path, req.header.Get("Authorization"))
	}
	msgs := req.body["messages"].([]any)
	if len(msgs) != 4 || msgs[0].(map[string]any)["role"] != "system" || msgs[2].(map[string]any)["role"] != "assistant" {
		t.Errorf("messages = %v", msgs)
	}
	if req.body["max_completion_tokens"] != float64(500) {
		t.Errorf("max_completion_tokens = %v", req.body["max_completion_tokens"])
	}
	if _, ok := req.body["response_format"]; ok {
		t.Error("response_format sent without a schema")
	}
}

func TestOpenAIStructured(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "openai_json.json"})
	resp, err := newModel(t, OpenAI, "gpt-test", srv.URL).Complete(context.Background(), conversation, Options{Schema: verdictSchema})
	if err != nil {
		t.Fatal(err)
	}
	var v verdict
	if err := resp.JSON(&v); err != nil || v.Verdict != "pass" {
		t.Fatalf("verdict = %+v, err %v", v, err)
	}
	rf := srv.requests()[0].body["response_format"].(map[string]any)
	js := rf["json_schema"].(map[string]any)
	if rf["type"] != "json_schema" || js["strict"] != true || js["schema"] == nil {
		t.Errorf("response_format = %v", rf)
	}
}

func TestOpenAIRefusal(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "openai_refusal.json"})
	_, err := newModel(t, OpenAI, "gpt-test", srv.URL).Complete(context.Background(), conversation, Options{})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
}

func TestOpenAIRetries429(t *testing.T) {
	srv := serve(t,
		reply{status: 429, fixture: "openai_rate_limited.json", header: map[string]string{"Retry-After": "0"}},
		reply{status: 200, fixture: "openai_text.json"},
	)
	if _, err := newModel(t, OpenAI, "gpt-test", srv.URL).Complete(context.Background(), conversation, Options{}); err != nil {
		t.Fatal(err)
	}
	if n := len(srv.requests()); n != 2 {
		t.Errorf("requests = %d, want 2", n)
	}
}

func TestOpenAIGivesUpAfterRetries(t *testing.T) {
	srv := serve(t, reply{status: 429, fixture: "openai_rate_limited.json"})
	m, _ := New(Config{Family: OpenAI, Model: "gpt-test", APIKey: "k", BaseURL: srv.URL, MaxRetries: 3})
	_, err := m.Complete(context.Background(), conversation, Options{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.Message != "Rate limit reached for requests" {
		t.Fatalf("err = %v", err)
	}
	if n := len(srv.requests()); n != 4 {
		t.Errorf("requests = %d, want 4 (1 + 3 retries)", n)
	}
}

func TestGeminiText(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "gemini_text.json"})
	m := newModel(t, Gemini, "models/gemini-test", srv.URL)

	resp, err := m.Complete(context.Background(), conversation, Options{System: "You are an impatient customer."})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "Hi, I ordered a kettle last week and it still hasn't shipped." {
		t.Errorf("text = %q (thought parts must be dropped)", resp.Text)
	}
	if resp.Usage != (Usage{InputTokens: 402, OutputTokens: 135}) || resp.Stop != StopEnd {
		t.Errorf("resp = %+v", resp)
	}
	req := srv.requests()[0]
	if req.path != "/models/gemini-test:generateContent" || req.header.Get("X-Goog-Api-Key") != "test-key" {
		t.Errorf("path %q, key %q", req.path, req.header.Get("X-Goog-Api-Key"))
	}
	contents := req.body["contents"].([]any)
	if len(contents) != 3 || contents[1].(map[string]any)["role"] != "model" {
		t.Errorf("contents = %v", contents)
	}
	if req.body["systemInstruction"] == nil {
		t.Error("systemInstruction missing")
	}
}

func TestGeminiStructured(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "gemini_json.json"})
	resp, err := newModel(t, Gemini, "gemini-test", srv.URL).Complete(context.Background(), conversation, Options{Schema: verdictSchema})
	if err != nil {
		t.Fatal(err)
	}
	var v verdict
	if err := resp.JSON(&v); err != nil || v.Verdict != "fail" {
		t.Fatalf("verdict = %+v, err %v", v, err)
	}
	gc := srv.requests()[0].body["generationConfig"].(map[string]any)
	if gc["responseMimeType"] != "application/json" || gc["responseJsonSchema"] == nil {
		t.Errorf("generationConfig = %v", gc)
	}
}

func TestGeminiSafetyIsRefusal(t *testing.T) {
	srv := serve(t, reply{status: 200, fixture: "gemini_safety.json"})
	_, err := newModel(t, Gemini, "gemini-test", srv.URL).Complete(context.Background(), conversation, Options{})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
}

func TestGeminiRetries5xx(t *testing.T) {
	srv := serve(t,
		reply{status: 503, fixture: "gemini_unavailable.json"},
		reply{status: 200, fixture: "gemini_text.json"},
	)
	if _, err := newModel(t, Gemini, "gemini-test", srv.URL).Complete(context.Background(), conversation, Options{}); err != nil {
		t.Fatal(err)
	}
	if n := len(srv.requests()); n != 2 {
		t.Errorf("requests = %d, want 2", n)
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-release }))
	defer slow.Close()
	defer close(release)
	m, _ := New(Config{Family: OpenAI, Model: "gpt-test", APIKey: "k", BaseURL: slow.URL, Timeout: 50 * time.Millisecond, MaxRetries: -1})
	start := time.Now()
	if _, err := m.Complete(context.Background(), conversation, Options{}); err == nil {
		t.Fatal("want timeout error")
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("took %v, timeout not applied", d)
	}
}

func TestCheckSeparation(t *testing.T) {
	for _, c := range []struct {
		cf     Family
		cm     string
		vf     Family
		vm     string
		apart  bool
		reason string
	}{
		{Anthropic, "claude-sonnet-5-5", Anthropic, "claude-sonnet-5-5", false, "same family"},
		{Anthropic, "", OpenAI, "gpt-4.1", true, "different families"},
		{OpenAI, "gpt-4.1-mini", Groq, "openai/gpt-oss-120b", false, "gpt-oss on groq is openai's"},
		{OpenAI, "gpt-4.1-mini", Groq, "qwen/qwen3.8-27b", true, "qwen on groq"},
		{Groq, "openai/gpt-oss-20b", Groq, "qwen/qwen3.8-27b", true, "two makers on groq"},
		{Gemini, "gemini-3.5-flash-lite", Groq, "google/gemma-3-27b", false, "gemma is google's"},
		{Groq, "llama-3.3-70b-versatile", Groq, "meta-llama/llama-4-scout", false, "both meta"},
		{Groq, "allam-2-7b", Groq, "something-else", true, "unknown makers differ"},
	} {
		err := CheckSeparation(c.cf, c.cm, c.vf, c.vm)
		if (err == nil) != c.apart || (err != nil && !errors.Is(err, ErrSameFamily)) {
			t.Errorf("%s: err = %v", c.reason, err)
		}
	}
}

func TestGroqUsesTheOpenAIAPI(t *testing.T) {
	var path, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.URL.Path, r.Header.Get("Authorization")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":{"message":"Invalid API Key","type":"invalid_request_error","code":"invalid_api_key"}}`)
	}))
	defer srv.Close()
	m, err := New(Config{Family: Groq, Model: "openai/gpt-oss-20b", APIKey: "gsk-test", BaseURL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if m.Family() != Groq || m.Name() != "openai/gpt-oss-20b" {
		t.Errorf("family %s name %s", m.Family(), m.Name())
	}
	_, err = m.Complete(context.Background(), []Message{{Role: User, Content: "hi"}}, Options{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Family != Groq || apiErr.StatusCode != 401 || !strings.Contains(err.Error(), "groq") {
		t.Errorf("err = %v", err)
	}
	if path != "/chat/completions" || auth != "Bearer gsk-test" {
		t.Errorf("path %q auth %q", path, auth)
	}
	if _, err := New(Config{Family: Groq, APIKey: "k"}); err == nil {
		t.Error("groq without a model should fail")
	}
}

func TestNewValidation(t *testing.T) {
	cases := []Config{
		{Family: Anthropic},                          // no key
		{Family: OpenAI, APIKey: "k"},                // no model
		{Family: Gemini, APIKey: "k"},                // no model
		{Family: "mistral", APIKey: "k", Model: "m"}, // unknown family
	}
	for _, c := range cases {
		if _, err := New(c); err == nil {
			t.Errorf("New(%+v) succeeded, want error", c)
		}
	}
}
