package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// wsBot serves a WebSocket bot whose behaviour per received frame is turn.
// greet, if set, is sent as soon as a connection opens.
type wsBot struct {
	*httptest.Server
	conns  atomic.Int32
	mu     sync.Mutex
	got    []string // frames received
	header http.Header
}

func newWSBot(t *testing.T, greet []string, turn func(n int, conn *websocket.Conn, msg string) bool) *wsBot {
	t.Helper()
	wb := &wsBot{}
	wb.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wb.mu.Lock()
		wb.header = r.Header.Clone()
		wb.mu.Unlock()
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		n := int(wb.conns.Add(1))
		defer conn.CloseNow()
		ctx := r.Context()
		for _, g := range greet {
			_ = conn.Write(ctx, websocket.MessageText, []byte(g))
		}
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			wb.mu.Lock()
			wb.got = append(wb.got, string(data))
			wb.mu.Unlock()
			if !turn(n, conn, string(data)) {
				return
			}
		}
	}))
	t.Cleanup(wb.Close)
	return wb
}

func (wb *wsBot) url() string { return "ws" + strings.TrimPrefix(wb.URL, "http") }

func send(conn *websocket.Conn, frames ...string) {
	for _, f := range frames {
		_ = conn.Write(context.Background(), websocket.MessageText, []byte(f))
	}
}

func wsConfig(url string, extra map[string]any) json.RawMessage {
	// A short quiet gap keeps greeting reads quick.
	cfg := map[string]any{"type": "websocket", "url": url, "timeout_s": 5, "response": map[string]any{"stream": map[string]any{"quiet_ms": 200}}}
	for k, v := range extra {
		cfg[k] = v
	}
	raw, _ := json.Marshal(cfg)
	return raw
}

// Kettle Co's shape: typing, the answer in two frames, then done with a
// handoff flag. The turn ends on the done frame, not after the quiet gap.
func TestWebSocketTurn(t *testing.T) {
	wb := newWSBot(t, []string{`{"type":"message","text":"Hi, I'm Kettle Co's assistant."}`, `{"type":"done"}`},
		func(_ int, conn *websocket.Conn, msg string) bool {
			var in struct{ Message string }
			_ = json.Unmarshal([]byte(msg), &in)
			send(conn, `{"type":"typing"}`)
			time.Sleep(50 * time.Millisecond)
			send(conn, `{"type":"message","text":"Sorry about the kettle."}`, `{"type":"message","text":"I've opened a claim."}`,
				`{"type":"done","handoff":`+map[bool]string{true: "true", false: "false"}[in.Message == "a person please"]+`}`)
			return true
		})
	b, err := New(wsConfig(wb.url(), map[string]any{"response": map[string]any{"stream": map[string]any{"quiet_ms": 3000}}}), Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conv, greeting, err := b.Open(ctx, "r1", "")
	if err != nil || greeting == nil || greeting.Text != "Hi, I'm Kettle Co's assistant." || greeting.FirstLatency <= 0 || greeting.Latency < greeting.FirstLatency {
		t.Fatalf("greeting = %+v, %v", greeting, err)
	}
	start := time.Now()
	r, err := conv.Say(ctx, "my kettle never came")
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > time.Second {
		t.Errorf("waited %s: the done frame should end the turn", time.Since(start))
	}
	if r.Text != "Sorry about the kettle. I've opened a claim." || len(r.Lines) != 2 || r.Events != 4 || r.Ended != "" {
		t.Errorf("reply = %+v", r)
	}
	if fw := r.FirstWordMS(); fw == nil || *fw < 50 || r.FirstLatency > r.Latency {
		t.Errorf("first word %v, latency %s", fw, r.Latency)
	}
	if r, err := conv.Say(ctx, "a person please"); err != nil || r.Ended != "handed off" || conv.Over() == "" {
		t.Errorf("handoff: %+v %v", r, err)
	}
	if err := conv.End(ctx); err != nil {
		t.Fatal(err)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(wb.got[0]), &sent)
	if sent["message"] != "my kettle never came" || sent["session"] == "" || wb.conns.Load() != 1 {
		t.Errorf("frame = %v, conns %d", sent, wb.conns.Load())
	}
}

// Without a done frame the turn ends after quiet_ms of silence once the bot
// has said something; a typing frame alone doesn't start that clock. A
// configured done marker ("path=value") ends it at once. Delta frames join.
func TestWebSocketQuietAndDone(t *testing.T) {
	wb := newWSBot(t, nil, func(_ int, conn *websocket.Conn, msg string) bool {
		switch {
		case strings.Contains(msg, "slow"):
			send(conn, `{"type":"typing"}`)
			time.Sleep(400 * time.Millisecond) // longer than quiet_ms, before any text
			send(conn, `{"text":"Here you go."}`)
		case strings.Contains(msg, "deltas"):
			send(conn, `{"delta":"Hel"}`, `{"delta":"lo there"}`, `{"type":"end_turn"}`)
		default:
			send(conn, "plain text frame")
		}
		return true
	})
	b, err := New(wsConfig(wb.url(), map[string]any{
		"say":      map[string]any{"body": "{{message}}"},
		"response": map[string]any{"stream": map[string]any{"quiet_ms": 150, "done": "type=end_turn"}},
	}), Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conv, greeting, err := b.Open(ctx, "r1", "")
	if err != nil || greeting != nil {
		t.Fatalf("no greeting expected: %+v %v", greeting, err)
	}
	r, err := conv.Say(ctx, "slow one")
	if err != nil || r.Text != "Here you go." {
		t.Fatalf("slow: %+v %v", r, err)
	}
	if r.Latency < 400*time.Millisecond || r.Latency > 550*time.Millisecond {
		t.Errorf("latency %s should run to the last frame, not include the quiet gap", r.Latency)
	}
	if r, err := conv.Say(ctx, "deltas"); err != nil || r.Text != "Hello there" || len(r.Lines) != 1 {
		t.Errorf("deltas: %+v %v", r, err)
	}
	if r, err := conv.Say(ctx, "hi"); err != nil || r.Text != "plain text frame" {
		t.Errorf("plain: %+v %v", r, err)
	}
	if wb.got[0] != "slow one" {
		t.Errorf("a string body is sent as text: %q", wb.got[0])
	}
	_ = conv.End(ctx)
}

// The login token and secrets go on the handshake; a 401 handshake logs in
// again once and re-dials.
func TestWebSocketAuth(t *testing.T) {
	var logins atomic.Int32
	login := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := logins.Add(1)
		_, _ = w.Write([]byte(`{"access_token":"tok-` + string(rune('0'+n)) + `"}`))
	}))
	t.Cleanup(login.Close)
	var refused atomic.Int32
	wb := newWSBot(t, nil, func(_ int, conn *websocket.Conn, _ string) bool {
		send(conn, `{"text":"signed in"}`, `{"type":"done"}`)
		return true
	})
	gate := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok-2" || r.Header.Get("X-Shop") != "shop-secret-1" {
			refused.Add(1)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		wb.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(gate.Close)
	cfg := wsConfig("ws"+strings.TrimPrefix(gate.URL, "http"), map[string]any{
		"headers": map[string]any{"Authorization": "Bearer {{token}}", "X-Shop": "${SHOP}"},
		"auth":    map[string]any{"login": map[string]any{"url": login.URL}, "token": "access_token"},
	})
	b, err := New(cfg, Options{Env: func(string) (string, bool) { return "shop-secret-1", true }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conv, _, err := b.Open(ctx, "r1", "")
	if err != nil {
		t.Fatal(err)
	}
	if r, err := conv.Say(ctx, "hi"); err != nil || r.Text != "signed in" || logins.Load() != 2 || refused.Load() != 1 {
		t.Errorf("reply %+v %v; logins %d refused %d", r, err, logins.Load(), refused.Load())
	}
	_ = conv.End(ctx)

	// Without auth, a 401 handshake is the sign-in problem.
	nb, _ := New(wsConfig("ws"+strings.TrimPrefix(gate.URL, "http"), nil), Options{})
	_, _, err = nb.Open(ctx, "r2", "")
	if p := nb.Problem(err); !strings.Contains(p, "needs a sign-in (HTTP 401)") {
		t.Errorf("problem = %q (%v)", p, err)
	}
}

// A socket that drops before the bot answers is re-dialled once and the frame
// sent again; dropping again fails the turn with the close code.
func TestWebSocketRedial(t *testing.T) {
	var drop atomic.Bool
	drop.Store(true)
	wb := newWSBot(t, nil, func(n int, conn *websocket.Conn, _ string) bool {
		if n == 1 || drop.Load() && n > 2 {
			_ = conn.Close(websocket.StatusInternalError, "boom")
			return false
		}
		send(conn, `{"text":"back again"}`, `{"type":"done"}`)
		return true
	})
	b, _ := New(wsConfig(wb.url(), nil), Options{})
	ctx := context.Background()
	conv, _, _ := b.Open(ctx, "r1", "")
	r, err := conv.Say(ctx, "hello?")
	if err != nil || r.Text != "back again" || wb.conns.Load() != 2 {
		t.Fatalf("redial: %+v %v, conns %d", r, err, wb.conns.Load())
	}
	_ = conv.End(ctx)

	conv, _, _ = b.Open(ctx, "r2", "") // conn 3 drops, and so does conn 4
	_, err = conv.Say(ctx, "hello?")
	if !errors.Is(err, errWSClosed) || !strings.Contains(err.Error(), "the bot's WebSocket closed (code 1011)") {
		t.Errorf("second drop: %v", err)
	}
	_ = conv.End(ctx)
}

func TestWebSocketConfigAndHandshake(t *testing.T) {
	if _, err := New(wsConfig("https://bot.example.com/ws", nil), Options{}); err == nil || !strings.Contains(err.Error(), "ws or wss") {
		t.Errorf("https url: %v", err)
	}
	notWS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("hello"))
	}))
	t.Cleanup(notWS.Close)
	base := "ws" + strings.TrimPrefix(notWS.URL, "http")
	ctx := context.Background()

	b, _ := New(wsConfig(base+"/missing", nil), Options{})
	_, _, err := b.Open(ctx, "r", "")
	if p := b.Problem(err); !strings.Contains(p, "Nothing answers at /missing") {
		t.Errorf("404: %q (%v)", p, err)
	}
	b, _ = New(wsConfig(base+"/chat", nil), Options{})
	if _, _, err := b.Open(ctx, "r", ""); err == nil || !strings.Contains(err.Error(), "instead of opening a WebSocket") {
		t.Errorf("plain http: %v", err)
	}
	b, _ = New(wsConfig(base+"/chat", nil), Options{DenyPrivateNetworks: true})
	if _, _, err := b.Open(ctx, "r", ""); !errors.Is(err, ErrPrivateAddress) {
		t.Errorf("private: %v", err)
	}

	// Test connection: the greeting step, then the turn.
	wb := newWSBot(t, nil, func(_ int, conn *websocket.Conn, _ string) bool {
		send(conn, `{"type":"typing"}`, `{"type":"message","text":"I can help with orders."}`, `{"type":"done"}`)
		return true
	})
	b, _ = New(wsConfig(wb.url(), nil), Options{})
	res := Check(ctx, b, "")
	if !res.OK || len(res.Steps) != 1 || res.Steps[0].Event != "say" || res.Steps[0].Reply != "I can help with orders." || res.Steps[0].Events != 3 {
		t.Errorf("check = %+v", res)
	}
}
