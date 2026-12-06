package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rudra016/humbug/packages/core/llm"
)

type fakeShopModel struct{ system string }

func (f *fakeShopModel) Family() llm.Family { return llm.OpenAI }
func (f *fakeShopModel) Name() string       { return "fake" }
func (f *fakeShopModel) Complete(_ context.Context, msgs []llm.Message, o llm.Options) (*llm.Response, error) {
	f.system = o.System
	if strings.Contains(msgs[len(msgs)-1].Content, "human") {
		return &llm.Response{Stop: llm.StopEnd, Text: "A teammate will pick this up. " + handoffMarker}, nil
	}
	return &llm.Response{Stop: llm.StopEnd, Text: "Your bassinet is out for delivery."}, nil
}

func TestShopAuth(t *testing.T) {
	model := &fakeShopModel{}
	s := newShop(model, "id", "secret", 5*time.Minute)
	clock := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	mux := http.NewServeMux()
	s.routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	post := func(path, body string, h map[string]string, c *http.Cookie) (int, map[string]any, *http.Response) {
		t.Helper()
		req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range h {
			req.Header.Set(k, v)
		}
		if c != nil {
			req.AddCookie(c)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out, res
	}
	chat := `{"message":"Where is my order?","history":[{"role":"user","content":"Where is my order?"}]}`

	if code, out, _ := post("/auth/login", `{"client_id":"id","client_secret":"nope"}`, nil, nil); code != 401 || out["error"] != "invalid_client" {
		t.Errorf("wrong secret: %d %v", code, out)
	}
	code, out, res := post("/auth/login", `{"client_id":"id","client_secret":"secret"}`, nil, nil)
	token, _ := out["access_token"].(string)
	if code != 200 || !strings.HasPrefix(token, "bbb_") || out["token_type"] != "Bearer" || out["expires_in"] != float64(300) {
		t.Fatalf("login: %d %v", code, out)
	}
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == shopCookie && c.Value == token && c.HttpOnly {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatalf("no session cookie: %v", res.Cookies())
	}

	for name, h := range map[string]map[string]string{
		"no token":    nil,
		"wrong token": {"Authorization": "Bearer bbb_wrong"},
		"basic auth":  {"Authorization": "Basic aWQ6c2VjcmV0"},
	} {
		if code, out, res := post("/chat/ecommerce", chat, h, nil); code != 401 || out["error"] == nil || res.Header.Get("WWW-Authenticate") == "" {
			t.Errorf("%s: %d %v", name, code, out)
		}
	}
	bearer := map[string]string{"Authorization": "Bearer " + token}
	if code, out, _ := post("/chat/ecommerce", chat, bearer, nil); code != 200 || out["reply"] != "Your bassinet is out for delivery." || out["handoff"] != false {
		t.Errorf("bearer: %d %v", code, out)
	}
	if !strings.Contains(model.system, "BBB-10421") || !strings.Contains(model.system, "Jordan Lee") {
		t.Error("the signed-in customer's orders aren't in the model's context")
	}
	if code, out, _ := post("/chat/ecommerce", `{"message":"Can I talk to a human?"}`, nil, cookie); code != 200 || out["handoff"] != true ||
		strings.Contains(out["reply"].(string), handoffMarker) {
		t.Errorf("cookie and handoff: %d %v", code, out)
	}

	clock = clock.Add(5 * time.Minute) // expired
	if code, out, _ := post("/chat/ecommerce", chat, bearer, nil); code != 401 || out["error"] != "token_expired" {
		t.Errorf("expired: %d %v", code, out)
	}
	if code, out, _ := post("/chat/ecommerce", chat, nil, cookie); code != 401 || out["error"] != "token_expired" {
		t.Errorf("expired cookie: %d %v", code, out)
	}
}
