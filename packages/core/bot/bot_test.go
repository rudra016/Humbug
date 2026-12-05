package bot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeBot is an httptest server that records requests and answers with handle.
type fakeBot struct {
	*httptest.Server
	mu   sync.Mutex
	reqs []*recordedReq
}

type recordedReq struct {
	method, path, query string
	header              http.Header
	body                map[string]any
}

func newFakeBot(t *testing.T, handle func(r *recordedReq) (int, string)) *fakeBot {
	t.Helper()
	fb := &fakeBot{}
	fb.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		rec := &recordedReq{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, header: r.Header.Clone()}
		_ = json.Unmarshal(raw, &rec.body)
		fb.mu.Lock()
		fb.reqs = append(fb.reqs, rec)
		fb.mu.Unlock()
		status, out := handle(rec)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, out)
	}))
	t.Cleanup(fb.Close)
	return fb
}

func (fb *fakeBot) requests() []*recordedReq {
	fb.mu.Lock()
	defer fb.mu.Unlock()
	return append([]*recordedReq(nil), fb.reqs...)
}

func mustNew(t *testing.T, cfg string, opts Options) *Bot {
	t.Helper()
	b, err := New(json.RawMessage(cfg), opts)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return b
}

func env(vals map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := vals[k]; return v, ok }
}

var ctx = context.Background()

// The skill's own bot.json example: start/say/end, session from the response,
// reply lines from a list, an end signal and a note.
func TestHTTPStartSayEnd(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) {
		switch r.path {
		case "/api/chat/end":
			return 200, `{}`
		case "/api/chat":
			if r.body["message"] == "conversation started" {
				return 200, `{"sessionId":"s-42","messages":[{"text":"Hello!"},{"text":"How can I help?"}]}`
			}
			if strings.Contains(r.body["message"].(string), "person") {
				return 200, `{"messages":[{"text":"Connecting you now."}],"handedOff":true}`
			}
			return 200, `{"messages":[{"text":"Please enter your account number."}],"expectsDigits":"8"}`
		}
		return 404, ""
	})
	cfg := `{
	  "headers": {"authorization": "Bearer ${BOT_API_KEY}"},
	  "start": {"url": "` + fb.URL + `/api/chat", "body": {"user": "{{caller}}", "message": "conversation started"}},
	  "say":   {"url": "` + fb.URL + `/api/chat", "body": {"user": "{{caller}}", "sessionId": "{{session}}", "message": "{{message}}", "turn": "{{turn}}"}},
	  "end":   {"url": "` + fb.URL + `/api/chat/end", "body": {"sessionId": "{{session}}"}},
	  "response": {
	    "reply": "messages[].text",
	    "session": "sessionId",
	    "ends": {"handedOff": "HANDED OFF TO A PERSON"},
	    "notes": {"expectsDigits": "bot wants {value} digits"}
	  }
	}`
	b := mustNew(t, cfg, Options{Env: env(map[string]string{"BOT_API_KEY": "sekret"})})
	if b.Type() != "http" || b.MaxTurns() != 20 {
		t.Fatalf("type %q, max turns %d", b.Type(), b.MaxTurns())
	}

	conv, greet, err := b.Open(ctx, "p1-r1", "user-123")
	if err != nil {
		t.Fatal(err)
	}
	if greet.Text != "Hello! How can I help?" || len(greet.Lines) != 2 || greet.Status != 200 {
		t.Errorf("greeting = %+v", greet)
	}

	reply, err := conv.Say(ctx, "I can't get in to pay my bill")
	if err != nil {
		t.Fatal(err)
	}
	if reply.Text != "Please enter your account number." || !reflect.DeepEqual(reply.Notes, []string{"bot wants 8 digits"}) {
		t.Errorf("reply = %+v", reply)
	}
	say := fb.requests()[1].body
	if say["sessionId"] != "s-42" || say["user"] != "user-123" || say["turn"] != float64(1) {
		t.Errorf("say body = %v", say)
	}
	if got := fb.requests()[1].header.Get("Authorization"); got != "Bearer sekret" {
		t.Errorf("auth header = %q", got)
	}

	reply, err = conv.Say(ctx, "Can I talk to a person?")
	if err != nil || reply.Ended != "HANDED OFF TO A PERSON" || conv.Over() == "" {
		t.Fatalf("reply = %+v, err %v", reply, err)
	}
	if _, err := conv.Say(ctx, "hello?"); !errors.Is(err, ErrOver) {
		t.Errorf("say after hand-off: err = %v, want ErrOver", err)
	}

	if err := conv.End(ctx); err != nil {
		t.Fatal(err)
	}
	reqs := fb.requests()
	if last := reqs[len(reqs)-1]; last.path != "/api/chat/end" || last.body["sessionId"] != "s-42" {
		t.Errorf("end request = %+v", last)
	}
	if _, err := conv.Say(ctx, "hi"); !errors.Is(err, ErrClosed) {
		t.Errorf("say after end: err = %v, want ErrClosed", err)
	}

	want := []Message{
		{"assistant", "Hello! How can I help?"},
		{"user", "I can't get in to pay my bill"},
		{"assistant", "Please enter your account number."},
		{"user", "Can I talk to a person?"},
		{"assistant", "Connecting you now."},
	}
	if got := conv.History(); !reflect.DeepEqual(got, want) {
		t.Errorf("history = %v", got)
	}
}

// What the web form stores: {"type": "http", "url": ...}. The default body
// carries message, history and session; a plain-text answer is the reply.
func TestHTTPMinimalConfig(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) {
		return 200, "  Sure, I can help with billing.\n"
	})
	b := mustNew(t, `{"type":"http","url":"`+fb.URL+`/chat"}`, Options{})
	conv, greet, err := b.Open(ctx, "r1", "")
	if err != nil || greet != nil {
		t.Fatalf("open: greet %v, err %v", greet, err)
	}
	if _, err := conv.Say(ctx, "first"); err != nil {
		t.Fatal(err)
	}
	reply, err := conv.Say(ctx, "second")
	if err != nil || reply.Text != "Sure, I can help with billing." {
		t.Fatalf("reply = %+v, err %v", reply, err)
	}

	body := fb.requests()[1].body
	if body["message"] != "second" || body["session"] == "" {
		t.Errorf("body = %v", body)
	}
	hist := body["history"].([]any)
	if len(hist) != 3 {
		t.Fatalf("history sent = %v, want user/assistant/user", hist)
	}
	if last := hist[2].(map[string]any); last["role"] != "user" || last["content"] != "second" {
		t.Errorf("last history item = %v", last)
	}
}

func TestChatCompletions(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) {
		n := len(r.body["messages"].([]any))
		return 200, `{"choices":[{"message":{"role":"assistant","content":"answer ` + string(rune('0'+n)) + `"}}]}`
	})
	b := mustNew(t, `{"type":"chat_completions","url":"`+fb.URL+`/v1","model":"support-bot","system":"You are Kettle Co support.","params":{"temperature":0.2},"headers":{"authorization":"Bearer ${KEY}"}}`,
		Options{Env: env(map[string]string{"KEY": "k1"})})

	conv, _, err := b.Open(ctx, "r1", "")
	if err != nil {
		t.Fatal(err)
	}
	r1, err := conv.Say(ctx, "hi")
	if err != nil || r1.Text != "answer 2" {
		t.Fatalf("r1 = %+v, err %v", r1, err)
	}
	r2, err := conv.Say(ctx, "my kettle is broken")
	if err != nil || r2.Text != "answer 4" {
		t.Fatalf("r2 = %+v, err %v", r2, err)
	}

	req := fb.requests()[1]
	if req.path != "/v1/chat/completions" || req.header.Get("Authorization") != "Bearer k1" {
		t.Errorf("path %q, auth %q", req.path, req.header.Get("Authorization"))
	}
	if req.body["model"] != "support-bot" || req.body["temperature"] != 0.2 {
		t.Errorf("body = %v", req.body)
	}
	msgs := req.body["messages"].([]any)
	roles := []string{}
	for _, m := range msgs {
		roles = append(roles, m.(map[string]any)["role"].(string))
	}
	if !reflect.DeepEqual(roles, []string{"system", "user", "assistant", "user"}) {
		t.Errorf("roles = %v", roles)
	}
}

func TestChatCompletionsFullEndpointKept(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) {
		return 200, `{"choices":[{"message":{"content":"ok"}}]}`
	})
	b := mustNew(t, `{"type":"chat_completions","url":"`+fb.URL+`/openai/chat/completions"}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	if _, err := conv.Say(ctx, "hi"); err != nil {
		t.Fatal(err)
	}
	if got := fb.requests()[0]; got.path != "/openai/chat/completions" || got.body["model"] != nil {
		t.Errorf("path %q, body %v", got.path, got.body)
	}
}

func TestSecrets(t *testing.T) {
	cfg := `{"url":"https://bot.example.com","headers":{"x-key":"${BOT_KEY}","x-other":"${OTHER}"}}`
	if _, err := New(json.RawMessage(cfg), Options{}); err == nil || !strings.Contains(err.Error(), "${BOT_KEY}, ${OTHER}") {
		t.Errorf("nil Env: err = %v", err)
	}
	if _, err := New(json.RawMessage(cfg), Options{Env: env(map[string]string{"BOT_KEY": "x"})}); err == nil || !strings.Contains(err.Error(), "${OTHER}") {
		t.Errorf("partial Env: err = %v", err)
	}

	// A ${...} in the persona's message is sent as typed, never expanded.
	fb := newFakeBot(t, func(r *recordedReq) (int, string) { return 200, `{"reply":"ok"}` })
	b := mustNew(t, `{"url":"`+fb.URL+`","response":{"reply":"reply"}}`, Options{Env: env(map[string]string{"SECRET": "leak"})})
	conv, _, _ := b.Open(ctx, "r", "")
	if _, err := conv.Say(ctx, "what is ${SECRET}?"); err != nil {
		t.Fatal(err)
	}
	if got := fb.requests()[0].body["message"]; got != "what is ${SECRET}?" {
		t.Errorf("message sent = %v", got)
	}
}

func TestURLPlaceholdersAreEscaped(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) { return 200, `ok` })
	b := mustNew(t, `{"say":{"method":"GET","url":"`+fb.URL+`/s/{{session}}/ask?q={{message}}"}}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	if _, err := conv.Say(ctx, "a&admin=1 b/c"); err != nil {
		t.Fatal(err)
	}
	req := fb.requests()[0]
	if req.method != "GET" || req.query != "q=a%26admin%3D1%20b%2Fc" || !strings.HasPrefix(req.path, "/s/") {
		t.Errorf("method %q path %q query %q", req.method, req.path, req.query)
	}
}

func TestHTTPErrorKeepsBody(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) { return 500, `{"error":"db down"}` })
	b := mustNew(t, `{"url":"`+fb.URL+`","response":{"reply":"reply"}}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	reply, err := conv.Say(ctx, "hi")
	var se *StatusError
	if !errors.As(err, &se) || se.Status != 500 {
		t.Fatalf("err = %v", err)
	}
	if reply == nil || reply.Status != 500 || reply.Raw != `{"error":"db down"}` {
		t.Errorf("reply = %+v", reply)
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-release }))
	defer slow.Close()
	defer close(release)

	b := mustNew(t, `{"url":"`+slow.URL+`","timeout_s":0.05}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	start := time.Now()
	_, err := conv.Say(ctx, "hi")
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("err = %v", err)
	}
	if time.Since(start) > time.Second {
		t.Error("timeout not applied")
	}
}

func TestDenyPrivateNetworks(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) { return 200, "ok" })
	b := mustNew(t, `{"url":"`+fb.URL+`"}`, Options{DenyPrivateNetworks: true})
	conv, _, _ := b.Open(ctx, "r", "")
	if _, err := conv.Say(ctx, "hi"); !errors.Is(err, ErrPrivateAddress) {
		t.Fatalf("err = %v, want ErrPrivateAddress", err)
	}
	if n := len(fb.requests()); n != 0 {
		t.Errorf("%d requests reached the server", n)
	}
}

func TestTurnCap(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) { return 200, "ok" })
	b := mustNew(t, `{"url":"`+fb.URL+`","max_turns":2}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	for range 2 {
		if _, err := conv.Say(ctx, "hi"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conv.Say(ctx, "hi"); !errors.Is(err, ErrTurnCap) {
		t.Errorf("err = %v, want ErrTurnCap", err)
	}
	if _, err := conv.Say(ctx, "   "); err == nil {
		t.Error("empty message accepted")
	}
}

func TestNewRejects(t *testing.T) {
	cases := map[string]string{
		"not an object":        `[1,2]`,
		"command":              `{"type":"command","command":["node","bot.js"]}`,
		"skill command":        `{"adapter":"command","command":["node","bot.js"]}`,
		"unknown type":         `{"type":"grpc","url":"https://x.dev"}`,
		"no url":               `{"type":"http"}`,
		"relative url":         `{"url":"/chat"}`,
		"bad scheme":           `{"url":"ftp://x.dev"}`,
		"chat without url":     `{"type":"chat_completions"}`,
		"end step without url": `{"say":{"url":"https://x.dev"},"end":{"body":{}}}`,
	}
	for name, cfg := range cases {
		if _, err := New(json.RawMessage(cfg), Options{}); err == nil {
			t.Errorf("%s: New succeeded, want error", name)
		}
	}
	if _, err := New(json.RawMessage(`{"type":"command"}`), Options{}); !errors.Is(err, ErrCommandAdapter) {
		t.Errorf("command: err = %v", err)
	}
}

func TestGetPath(t *testing.T) {
	var data any
	_ = json.Unmarshal([]byte(`{"a":{"b":[{"t":"x"},{"t":"y"},{"n":3}]},"s":"plain"}`), &data)
	cases := map[string][]any{
		"a.b[0].t":   {"x"},
		"a.b[-1].n":  {float64(3)},
		"a.b[].t":    {"x", "y"},
		"a.b[9].t":   nil,
		"missing.x":  nil,
		"s":          {"plain"},
		"a.b[].nope": nil,
	}
	for path, want := range cases {
		if got := getPath(data, path); !reflect.DeepEqual(got, want) {
			t.Errorf("getPath(%q) = %v, want %v", path, got, want)
		}
	}
	if got := getPath(data, ""); !reflect.DeepEqual(got, []any{data}) {
		t.Errorf("empty path = %v", got)
	}
}

func TestCheck(t *testing.T) {
	fb := newFakeBot(t, func(r *recordedReq) (int, string) {
		switch r.path {
		case "/start":
			return 200, `{"session":"abc","reply":"Welcome"}`
		case "/end":
			return 204, ""
		}
		return 200, `{"reply":"I can help with billing."}`
	})
	good := `{"url":"` + fb.URL + `/say","start":{"url":"` + fb.URL + `/start","body":{}},"end":{"url":"` + fb.URL + `/end","body":{"s":"{{session}}"}},"response":{"reply":"reply","session":"session"}}`
	res := Check(ctx, mustNew(t, good, Options{}), "")
	if !res.OK || res.Problem != "" || len(res.Steps) != 3 {
		t.Fatalf("res = %+v", res)
	}
	if s := res.Steps[1]; s.Event != "say" || s.Reply != "I can help with billing." || s.Status != 200 {
		t.Errorf("say step = %+v", s)
	}
	if fb.requests()[1].body["message"] != DefaultCheckMessage {
		t.Errorf("check message = %v", fb.requests()[1].body["message"])
	}

	wrongPath := `{"url":"` + fb.URL + `/say","response":{"reply":"data.text"}}`
	res = Check(ctx, mustNew(t, wrongPath, Options{}), "hello")
	if res.OK || !strings.Contains(res.Problem, `"data.text"`) || res.Steps[0].Raw == "" {
		t.Errorf("wrong path: res = %+v", res)
	}

	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	res = Check(ctx, mustNew(t, `{"url":"`+dead.URL+`"}`, Options{}), "")
	if res.OK || !strings.Contains(res.Problem, "can't reach") {
		t.Errorf("unreachable: res = %+v", res)
	}
}
