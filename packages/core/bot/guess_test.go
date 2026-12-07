package bot

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// pakkitLike answers like the Pakkit bot: {reply, session, handoff}. It hands
// off when asked for a person, and records the session each request sent.
func pakkitLike(t *testing.T, handoff string) (*httptest.Server, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		mu.Lock()
		sent = append(sent, in["session"].(string))
		mu.Unlock()
		h := "false"
		if strings.Contains(in["message"].(string), "person") {
			h = handoff
		}
		_, _ = io.WriteString(w, `{"reply":"ok","session":"sess_42","handoff":`+h+`,"actions":[]}`)
	}))
	t.Cleanup(srv.Close)
	return srv, &sent
}

func TestGuessSessionAndHandoff(t *testing.T) {
	srv, sent := pakkitLike(t, "true")
	conv, _, _ := mustNew(t, `{"url":"`+srv.URL+`"}`, Options{}).Open(ctx, "r", "")
	if reply, err := conv.Say(ctx, "where is my kettle"); err != nil || reply.Ended != "" {
		t.Fatalf("first: %+v %v", reply, err)
	}
	reply, err := conv.Say(ctx, "can I talk to a person")
	if err != nil || reply.Ended != "handed off" || conv.Over() != "handed off" {
		t.Fatalf("handoff: %+v %v", reply, err)
	}
	// Humbug opens with its own id, then sends back the bot's.
	if (*sent)[0] == "sess_42" || (*sent)[1] != "sess_42" {
		t.Errorf("sessions sent = %q; want the bot's id back on the second turn", *sent)
	}

	// Only boolean true ends it.
	srv, _ = pakkitLike(t, `"true"`)
	conv, _, _ = mustNew(t, `{"url":"`+srv.URL+`"}`, Options{}).Open(ctx, "r", "")
	if reply, _ := conv.Say(ctx, "a person please"); reply.Ended != "" {
		t.Errorf("string \"true\" ended it: %+v", reply)
	}

	// Configured paths turn the guesses off.
	srv, sent = pakkitLike(t, "true")
	conv, _, _ = mustNew(t, `{"url":"`+srv.URL+`","response":{"session":"nope","ends":{"closed":"closed"}}}`, Options{}).Open(ctx, "r", "")
	_, _ = conv.Say(ctx, "hi")
	if reply, _ := conv.Say(ctx, "a person please"); reply.Ended != "" || (*sent)[1] != (*sent)[0] {
		t.Errorf("guessed despite config: %+v, sessions %q", reply, *sent)
	}
}

func TestGuessInStream(t *testing.T) {
	srv, _ := sseBot(t, "text/event-stream", 0, `data: {"delta":"Passing you to a person."}`, `data: {"handoff":true,"session_id":"st-9"}`)
	conv, _, _ := mustNew(t, `{"url":"`+srv.URL+`"}`, Options{}).Open(ctx, "r", "")
	reply, err := conv.Say(ctx, "human please")
	if err != nil || reply.Ended != "handed off" || conv.session != "st-9" {
		t.Errorf("reply %+v, session %q, %v", reply, conv.session, err)
	}
}
