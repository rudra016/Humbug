package bot

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// sseBot answers every request with the given server-sent events, flushing
// each one, after an optional pause before the first.
func sseBot(t *testing.T, contentType string, pause time.Duration, events ...string) (*httptest.Server, *[]map[string]any) {
	t.Helper()
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies = append(bodies, body)
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		time.Sleep(pause)
		for _, e := range events {
			_, _ = io.WriteString(w, e+"\n\n")
			w.(http.Flusher).Flush()
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &bodies
}

func TestStreamShapes(t *testing.T) {
	cases := map[string]struct {
		events []string
		want   string
		ended  string
	}{
		"openai chat": {events: []string{
			`data: {"choices":[{"delta":{"role":"assistant"}}]}`,
			`data: {"choices":[{"delta":{"content":"Your kettle "}}]}`,
			`data: {"choices":[{"delta":{"content":"ships today."}}]}`,
			`data: [DONE]`,
		}, want: "Your kettle ships today."},
		"anthropic": {events: []string{
			"event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"content\":[]}}",
			"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"Hello\"}}",
			"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\" there\"}}",
			"event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"}}",
		}, want: "Hello there"},
		// The closing event repeats the answer in "text": not added twice.
		"responses api": {events: []string{
			"event: response.output_text.delta\ndata: {\"delta\":\"Two \"}",
			"event: response.output_text.delta\ndata: {\"delta\":\"parts\"}",
			"event: response.output_text.done\ndata: {\"text\":\"Two parts\"}",
		}, want: "Two parts"},
		"custom with handoff": {events: []string{
			`data: {"delta":"Connecting you to a person."}`,
			`data: {"handoff":true}`,
		}, want: "Connecting you to a person.", ended: "handed off"},
		"plain text data": {events: []string{"data: Hi", "data:  there", ": keep-alive", "data: [DONE]", "data: ignored"}, want: "Hi there"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			srv, _ := sseBot(t, "text/event-stream; charset=utf-8", 0, c.events...)
			b := mustNew(t, `{"url":"`+srv.URL+`","response":{"ends":{"handoff":"handed off"}}}`, Options{})
			conv, _, _ := b.Open(ctx, "r", "")
			reply, err := conv.Say(ctx, "hi")
			if err != nil {
				t.Fatal(err)
			}
			if reply.Text != c.want || reply.Ended != c.ended || reply.Events == 0 || reply.FirstLatency <= 0 || reply.FirstLatency > reply.Latency {
				t.Errorf("reply = %+v", reply)
			}
			if !strings.Contains(reply.Raw, "data:") {
				t.Errorf("raw = %q", reply.Raw)
			}
		})
	}
}

func TestStreamDetectedWithoutContentType(t *testing.T) {
	srv, _ := sseBot(t, "text/plain", 0, `data: {"delta":"ok"}`)
	b := mustNew(t, `{"url":"`+srv.URL+`"}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	if reply, err := conv.Say(ctx, "hi"); err != nil || reply.Text != "ok" || reply.Events != 1 {
		t.Errorf("reply = %+v, %v", reply, err)
	}
	// A plain-text answer that merely mentions data: isn't a stream.
	srv, _ = sseBot(t, "text/plain", 0, "Your data: safe.")
	b = mustNew(t, `{"url":"`+srv.URL+`"}`, Options{})
	conv, _, _ = b.Open(ctx, "r", "")
	if reply, _ := conv.Say(ctx, "hi"); reply.Text != "Your data: safe." || reply.Events != 0 {
		t.Errorf("plain = %+v", reply)
	}
}

func TestStreamOverrides(t *testing.T) {
	srv, _ := sseBot(t, "text/event-stream", 0,
		"event: status\ndata: {\"msg\":\"typing\"}",
		"event: answer\ndata: {\"msg\":\"Paid in full.\",\"session\":\"s-1\"}",
		"event: answer\ndata: {\"final\":true}",
		"event: answer\ndata: {\"msg\":\"never read\"}",
	)
	b := mustNew(t, `{"url":"`+srv.URL+`","response":{"session":"session","notes":{"msg":"said {value}"},
	  "stream":{"text":"msg","event":"answer","done":"final"}}}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	reply, err := conv.Say(ctx, "hi")
	if err != nil || reply.Text != "Paid in full." || reply.Events != 3 {
		t.Fatalf("reply = %+v, %v", reply, err)
	}
	// Notes and the session come from every event, typing included.
	if fmt.Sprint(reply.Notes) != "[said typing said Paid in full.]" || conv.session != "s-1" {
		t.Errorf("notes %v, session %q", reply.Notes, conv.session)
	}
}

func TestStreamIdle(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"delta\":\"Let me check\"}\n\n")
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	}))
	defer srv.Close()
	b := mustNew(t, `{"url":"`+srv.URL+`","response":{"stream":{"idle_ms":200}}}`, Options{})
	conv, _, _ := b.Open(ctx, "r", "")
	start := time.Now()
	reply, err := conv.Say(ctx, "hi")
	if err == nil || !strings.Contains(err.Error(), "the bot's stream went quiet for 200ms") || time.Since(start) > 2*time.Second {
		t.Fatalf("err = %v after %s", err, time.Since(start))
	}
	if !strings.Contains(reply.Raw, "Let me check") {
		t.Errorf("raw = %q", reply.Raw)
	}
}

func TestStreamChatCompletions(t *testing.T) {
	srv, bodies := sseBot(t, "text/event-stream", 20*time.Millisecond,
		`data: {"choices":[{"delta":{"content":"Hi Sam, key `+`sk-live-9z"}}]}`, `data: [DONE]`)
	b := mustNew(t, `{"type":"chat_completions","url":"`+srv.URL+`","model":"m","headers":{"X-Key":"${KEY}"}}`,
		Options{Env: env(map[string]string{"KEY": "sk-live-9z"})})
	conv, _, _ := b.Open(ctx, "r", "")
	reply, err := conv.Say(ctx, "hi")
	if err != nil || reply.Text != "Hi Sam, key [redacted]" || reply.FirstLatency < 20*time.Millisecond {
		t.Fatalf("reply = %+v, %v", reply, err)
	}
	if (*bodies)[0]["stream"] != true {
		t.Errorf("body = %v", (*bodies)[0])
	}

	// A server that ignores stream:true and answers in one piece still works;
	// params can turn streaming off.
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":"stream=%v"}}]}`, body["stream"])
	}))
	defer plain.Close()
	for cfg, want := range map[string]string{
		`{"type":"chat_completions","url":"` + plain.URL + `"}`:                           "stream=true",
		`{"type":"chat_completions","url":"` + plain.URL + `","params":{"stream":false}}`: "stream=false",
	} {
		conv, _, _ := mustNew(t, cfg, Options{}).Open(ctx, "r", "")
		if reply, err := conv.Say(ctx, "hi"); err != nil || reply.Text != want || reply.Events != 0 {
			t.Errorf("%s: %+v, %v", cfg, reply, err)
		}
	}
}

func TestStreamCheck(t *testing.T) {
	srv, _ := sseBot(t, "text/event-stream", 10*time.Millisecond, `data: {"delta":"Hi, "}`, `data: {"delta":"how can I help?"}`, `data: [DONE]`)
	res := Check(ctx, mustNew(t, `{"url":"`+srv.URL+`"}`, Options{}), "")
	if !res.OK || len(res.Steps) != 1 {
		t.Fatalf("check = %+v", res)
	}
	s := res.Steps[0]
	if s.Reply != "Hi, how can I help?" || s.Events != 2 || s.FirstWordMS == nil || *s.FirstWordMS < 10 || *s.FirstWordMS > s.LatencyMS {
		t.Errorf("step = %+v (first word %v)", s, s.FirstWordMS)
	}
}
