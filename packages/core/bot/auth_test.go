package bot

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// authBot is a bot behind a login: POST /login with the right secret returns
// a token (and sets it as a cookie); POST /chat needs it, as a Bearer header
// or the cookie. expireAll makes every issued token stale, like a timeout.
type authBot struct {
	*httptest.Server
	mu     sync.Mutex
	tokens map[string]bool
	logins int
	chats  int
	n      int
}

func newAuthBot(t *testing.T, expiresIn int) *authBot {
	t.Helper()
	ab := &authBot{tokens: map[string]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Secret string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		ab.mu.Lock()
		defer ab.mu.Unlock()
		ab.logins++
		if in.Secret != "s3cret-value" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"invalid_client"}`)
			return
		}
		ab.n++
		tok := fmt.Sprintf("tok-%d-abcdef", ab.n)
		ab.tokens[tok] = true
		http.SetCookie(w, &http.Cookie{Name: "sid", Value: tok, Path: "/"})
		_, _ = fmt.Fprintf(w, `{"access_token":%q,"expires_in":%d}`, tok, expiresIn)
	})
	mux.HandleFunc("POST /chat", func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tok == "" {
			if c, err := r.Cookie("sid"); err == nil {
				tok = c.Value
			}
		}
		ab.mu.Lock()
		ok := ab.tokens[tok]
		ab.chats++
		ab.mu.Unlock()
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":"token_expired"}`)
			return
		}
		// A careless bot that echoes the caller's token and the secret.
		_, _ = fmt.Fprintf(w, `{"reply":"Hi! (debug: token %s, key s3cret-value)"}`, tok)
	})
	ab.Server = httptest.NewServer(mux)
	t.Cleanup(ab.Close)
	return ab
}

func (ab *authBot) expireAll() {
	ab.mu.Lock()
	clear(ab.tokens)
	ab.mu.Unlock()
}

func (ab *authBot) counts() (logins, chats int) {
	ab.mu.Lock()
	defer ab.mu.Unlock()
	return ab.logins, ab.chats
}

func TestAuthTokenLoginAndRelogin(t *testing.T) {
	ab := newAuthBot(t, 3600)
	cfg := `{"url":"` + ab.URL + `/chat","response":{"reply":"reply"},
	  "headers":{"Authorization":"Bearer {{token}}"},
	  "auth":{"login":{"url":"` + ab.URL + `/login","body":{"secret":"${BOT_SECRET}"}},"token":"access_token","expires_in":"expires_in"}}`
	b := mustNew(t, cfg, Options{Env: env(map[string]string{"BOT_SECRET": "s3cret-value"})})

	conv, _, err := b.Open(ctx, "r1", "")
	if err != nil {
		t.Fatal(err)
	}
	if l := conv.Login(); l == nil || l.Status != 200 || strings.Contains(l.Raw, "tok-1") {
		t.Fatalf("login reply = %+v (the token must be redacted)", l)
	}
	reply, err := conv.Say(ctx, "hello")
	if err != nil {
		t.Fatal(err)
	}
	// The bot echoed the token and the secret; neither survives.
	if strings.Contains(reply.Text, "tok-1") || strings.Contains(reply.Raw, "s3cret-value") || !strings.Contains(reply.Text, "[redacted]") {
		t.Errorf("not redacted: %q / %q", reply.Text, reply.Raw)
	}
	if h := conv.History(); strings.Contains(h[len(h)-1].Content, "s3cret-value") {
		t.Errorf("history holds the secret: %v", h)
	}

	// The token runs out mid-conversation: one 401, a new login, the retry.
	ab.expireAll()
	if reply, err = conv.Say(ctx, "still there?"); err != nil || reply.Status != 200 {
		t.Fatalf("after expiry: %v %+v", err, reply)
	}
	if logins, chats := ab.counts(); logins != 2 || chats != 3 {
		t.Errorf("logins %d, chats %d; want 2 and 3", logins, chats)
	}
	if strings.Contains(reply.Text, "tok-2") {
		t.Errorf("new token not redacted: %q", reply.Text)
	}

	// Each conversation logs in for itself.
	if _, _, err := b.Open(ctx, "r2", ""); err != nil {
		t.Fatal(err)
	}
	if logins, _ := ab.counts(); logins != 3 {
		t.Errorf("second conversation: logins %d", logins)
	}
}

func TestAuthRenewsBeforeExpiry(t *testing.T) {
	ab := newAuthBot(t, 10) // inside renewBefore: renewed before every request
	cfg := `{"url":"` + ab.URL + `/chat","response":{"reply":"reply"},"headers":{"Authorization":"Bearer {{token}}"},
	  "auth":{"login":{"url":"` + ab.URL + `/login","body":{"secret":"${BOT_SECRET}"}},"token":"access_token","expires_in":"expires_in"}}`
	b := mustNew(t, cfg, Options{Env: env(map[string]string{"BOT_SECRET": "s3cret-value"})})
	conv, _, _ := b.Open(ctx, "r", "")
	for range 2 {
		if _, err := conv.Say(ctx, "hi"); err != nil {
			t.Fatal(err)
		}
	}
	if logins, chats := ab.counts(); logins != 3 || chats != 2 {
		t.Errorf("logins %d, chats %d; want 3 and 2 (no 401s)", logins, chats)
	}
}

func TestAuthCookieSession(t *testing.T) {
	ab := newAuthBot(t, 3600)
	// No token path and no Authorization header: the login's cookie does it.
	cfg := `{"url":"` + ab.URL + `/chat","response":{"reply":"reply"},
	  "auth":{"login":{"url":"` + ab.URL + `/login","body":{"secret":"${BOT_SECRET}"}}}}`
	b := mustNew(t, cfg, Options{Env: env(map[string]string{"BOT_SECRET": "s3cret-value"})})
	c1, _, _ := b.Open(ctx, "r1", "")
	if reply, err := c1.Say(ctx, "hi"); err != nil || reply.Status != 200 {
		t.Fatalf("cookie session: %v %+v", err, reply)
	}
	// Cookies are per conversation: expire everything, c1 logs in again.
	ab.expireAll()
	if _, err := c1.Say(ctx, "again"); err != nil {
		t.Fatal(err)
	}
	if logins, _ := ab.counts(); logins != 2 {
		t.Errorf("logins = %d", logins)
	}
}

func TestAuthLoginFails(t *testing.T) {
	ab := newAuthBot(t, 3600)
	cfg := `{"url":"` + ab.URL + `/chat","response":{"reply":"reply"},"headers":{"Authorization":"Bearer {{token}}"},
	  "auth":{"login":{"url":"` + ab.URL + `/login","body":{"secret":"${BOT_SECRET}"}},"token":"access_token"}}`
	b := mustNew(t, cfg, Options{Env: env(map[string]string{"BOT_SECRET": "wrong-value"})})
	conv, _, err := b.Open(ctx, "r", "")
	if !errors.Is(err, ErrLogin) || conv.Login().Status != 401 {
		t.Fatalf("wrong secret: %v", err)
	}
	if _, err := conv.Say(ctx, "hi"); !errors.Is(err, ErrClosed) {
		t.Errorf("say after a failed login: %v", err)
	}
	res := Check(ctx, b, "")
	if res.OK || len(res.Steps) != 1 || res.Steps[0].Event != "login" || !strings.Contains(res.Problem, "couldn't log in") {
		t.Errorf("check = %+v", res)
	}

	// Right secret, wrong token path.
	cfg = strings.Replace(cfg, `"token":"access_token"`, `"token":"data.token"`, 1)
	b = mustNew(t, cfg, Options{Env: env(map[string]string{"BOT_SECRET": "s3cret-value"})})
	if _, _, err := b.Open(ctx, "r", ""); !errors.Is(err, ErrLogin) || !strings.Contains(err.Error(), `"data.token"`) {
		t.Errorf("missing token: %v", err)
	}

	// A good login: Check shows it, redacted, before the say.
	cfg = strings.Replace(cfg, `"token":"data.token"`, `"token":"access_token"`, 1)
	b = mustNew(t, cfg, Options{Env: env(map[string]string{"BOT_SECRET": "s3cret-value"})})
	res = Check(ctx, b, "")
	if !res.OK || len(res.Steps) != 2 || res.Steps[0].Event != "login" || strings.Contains(res.Steps[0].Raw, "tok-") || strings.Contains(res.Steps[1].Reply, "s3cret") {
		t.Errorf("check = %+v", res)
	}

	if _, err := New(json.RawMessage(`{"url":"`+ab.URL+`","auth":{}}`), Options{}); err == nil || !strings.Contains(err.Error(), "login") {
		t.Errorf("auth without login: %v", err)
	}
}

// A 401 or 403 from a bot with no login points at Authentication; with a
// login, at the token header. The check, runs and probes share the sentence.
func TestSignInProblem(t *testing.T) {
	ab := newAuthBot(t, 3600)
	b := mustNew(t, `{"url":"`+ab.URL+`/chat","response":{"reply":"reply"}}`, Options{})
	res := Check(ctx, b, "")
	if res.OK || res.Problem != "The bot needs a sign-in (HTTP 401). Set up Authentication in Edit bot." {
		t.Errorf("check without auth = %+v", res)
	}
	if got := b.Explain(&StatusError{Status: 403}); !strings.Contains(got, "needs a sign-in (HTTP 403)") {
		t.Errorf("403 = %q", got)
	}
	if got := b.Explain(&StatusError{Status: 500}); got != "bot: HTTP 500" {
		t.Errorf("500 = %q", got)
	}

	// Logged in, but no header carries the token: the bot still says 401,
	// after the one re-login.
	logins := 0
	strict := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login" {
			logins++
			_, _ = io.WriteString(w, `{"access_token":"tok-strict-1"}`)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer strict.Close()
	b = mustNew(t, `{"url":"`+strict.URL+`/chat","response":{"reply":"reply"},
	  "auth":{"login":{"url":"`+strict.URL+`/login","body":{}},"token":"access_token"}}`, Options{})
	res = Check(ctx, b, "")
	if logins != 2 {
		t.Errorf("logins = %d, want 2 (one re-login on the 401)", logins)
	}
	if res.OK || !strings.Contains(res.Problem, "after logging in (HTTP 401)") || !strings.Contains(res.Problem, "{{token}}") {
		t.Errorf("check with auth = %+v", res)
	}
}
