package bot

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// shapeBot answers only bodies that accept says yes to; anything else gets
// reject's status (or, when reject is 200, an error object).
func shapeBot(t *testing.T, reject int, accept func(map[string]any) bool) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		if !accept(body) {
			w.WriteHeader(reject)
			_, _ = io.WriteString(w, `{"error":"missing field"}`)
			return
		}
		_, _ = io.WriteString(w, `{"answer":"Hi, I can help with orders."}`)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

func only(keys ...string) func(map[string]any) bool {
	return func(b map[string]any) bool {
		if len(b) != len(keys) {
			return false
		}
		for _, k := range keys {
			if _, ok := b[k]; !ok {
				return false
			}
		}
		return true
	}
}

func checkBot(t *testing.T, cfg map[string]any) *CheckResult {
	t.Helper()
	raw, _ := json.Marshal(cfg)
	b, err := New(raw, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return Check(context.Background(), b, "")
}

func TestCheckSuggestsRequestBody(t *testing.T) {
	for name, c := range map[string]struct {
		reject int
		accept func(map[string]any) bool
		want   string // the suggested body, as JSON
		label  string
	}{
		"input, FastAPI 422":           {422, only("input"), `{"input":"{{message}}"}`, `{"input": "…"}`},
		"message only, strict":         {400, only("message"), `{"message":"{{message}}"}`, `{"message": "…"}`},
		"OpenAI messages":              {400, func(b map[string]any) bool { m, ok := b["messages"].([]any); return ok && len(m) == 1 }, `{"messages":"{{history}}"}`, `{"messages": [the conversation]}`},
		"query; 200 errors for others": {200, only("query"), `{"query":"{{message}}"}`, `{"query": "…"}`},
	} {
		t.Run(name, func(t *testing.T) {
			// The default body is always refused: 422 for the 200-error bot.
			reject := c.reject
			srv, _ := shapeBot(t, reject, c.accept)
			url := srv.URL
			if reject == 200 {
				def := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					raw, _ := io.ReadAll(r.Body)
					if strings.Contains(string(raw), `"history"`) && strings.Contains(string(raw), `"session"`) {
						w.WriteHeader(422)
						return
					}
					req, _ := http.NewRequest(r.Method, srv.URL, strings.NewReader(string(raw)))
					resp, err := http.DefaultClient.Do(req)
					if err != nil {
						t.Error(err)
						return
					}
					defer resp.Body.Close()
					w.WriteHeader(resp.StatusCode)
					_, _ = io.Copy(w, resp.Body)
				}))
				t.Cleanup(def.Close)
				url = def.URL
			}
			res := checkBot(t, map[string]any{"type": "http", "url": url})
			if res.OK || res.SuggestedBody == nil {
				t.Fatalf("no suggestion: %+v", res)
			}
			got, _ := json.Marshal(res.SuggestedBody.Body)
			if string(got) != c.want || res.SuggestedBody.Reply != "Hi, I can help with orders." || res.SuggestedBody.Status != 200 {
				t.Errorf("suggestion = %s %+v", got, res.SuggestedBody)
			}
			if !strings.Contains(res.Problem, "answered when the message was sent as "+c.label) {
				t.Errorf("problem = %q", res.Problem)
			}
		})
	}
}

func TestCheckRequestBodyNoProbe(t *testing.T) {
	// Every shape refused: the usual problem, one try each.
	srv, n := shapeBot(t, 500, func(map[string]any) bool { return false })
	res := checkBot(t, map[string]any{"type": "http", "url": srv.URL})
	if res.SuggestedBody != nil || !strings.Contains(res.Problem, "HTTP 500") || n.Load() != int32(1+len(bodyShapes)) {
		t.Errorf("all refused: %+v (%d requests)", res, n.Load())
	}

	// A body set in the config is the owner's choice: no probing.
	srv, n = shapeBot(t, 422, only("input"))
	res = checkBot(t, map[string]any{"type": "http", "url": srv.URL, "say": map[string]any{"body": map[string]any{"q": "{{message}}"}}})
	if res.SuggestedBody != nil || n.Load() != 1 {
		t.Errorf("custom body probed: %+v (%d requests)", res, n.Load())
	}

	// The default works: nothing to suggest.
	srv, n = shapeBot(t, 422, func(map[string]any) bool { return true })
	res = checkBot(t, map[string]any{"type": "http", "url": srv.URL})
	if !res.OK || res.SuggestedBody != nil || n.Load() != 1 {
		t.Errorf("default works: %+v (%d requests)", res, n.Load())
	}

	// Not a body problem (401): no probing.
	srv, n = shapeBot(t, 401, func(map[string]any) bool { return false })
	res = checkBot(t, map[string]any{"type": "http", "url": srv.URL})
	if res.SuggestedBody != nil || n.Load() != 1 {
		t.Errorf("401 probed: %+v (%d requests)", res, n.Load())
	}
}
