package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/rudra016/humbug/packages/core/llm"
)

// Kettle Co over a WebSocket (hb-119): GET /chat/ws opens one connection per
// conversation, and the bot keeps the history itself. It greets on connect,
// and answers each message frame ({"message": "..."} or plain text) with
//
//	{"type":"typing"}
//	{"type":"message","text":"..."}     (two frames when the answer is long)
//	{"type":"done","handoff":false}
//
// A Humbug project needs only {"type":"websocket","url":"ws://.../chat/ws"}:
// the typing frame says nothing, and the done frame ends the turn.

const greeting = "Hi, I'm Kettle Co's assistant. How can I help?"

// wsChat serves Kettle Co over WebSockets with model.
type wsChat struct {
	model llm.Model
}

func (k *wsChat) handle(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept has answered
	}
	defer conn.CloseNow()
	ctx := r.Context()
	send := func(v any) bool {
		data, _ := json.Marshal(v)
		wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return conn.Write(wctx, websocket.MessageText, data) == nil
	}
	if !send(map[string]string{"type": "message", "text": greeting}) || !send(map[string]any{"type": "done", "handoff": false}) {
		return
	}
	history := []llm.Message{{Role: llm.Assistant, Content: greeting}}
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return // closed by the caller
		}
		text := strings.TrimSpace(string(data))
		var in struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(data, &in) == nil {
			text = strings.TrimSpace(in.Message)
		}
		if text == "" {
			continue
		}
		history = append(history, llm.Message{Role: llm.User, Content: text})
		send(map[string]string{"type": "typing"})
		start := time.Now()
		resp, err := k.model.Complete(ctx, history, llm.Options{System: system, MaxTokens: 1500})
		if err != nil {
			slog.Error("ws reply failed", "err", err)
			_ = conn.Close(websocket.StatusInternalError, "the assistant is unavailable right now")
			return
		}
		answer := strings.TrimSpace(resp.Text)
		history = append(history, llm.Message{Role: llm.Assistant, Content: answer})
		for _, part := range splitAnswer(answer) {
			send(map[string]string{"type": "message", "text": part})
		}
		send(map[string]any{"type": "done", "handoff": false})
		slog.Info("ws reply", "turns", len(history), "ms", time.Since(start).Milliseconds())
	}
}

// splitAnswer cuts a long answer in two at the sentence end nearest its
// middle, as chat widgets that send a message per paragraph do.
func splitAnswer(s string) []string {
	if len(s) < 160 {
		return []string{s}
	}
	best := -1
	for i := 0; i < len(s)-1; i++ {
		if (s[i] == '.' || s[i] == '!' || s[i] == '?') && s[i+1] == ' ' {
			if best < 0 || abs(i-len(s)/2) < abs(best-len(s)/2) {
				best = i
			}
		}
	}
	if best < 0 {
		return []string{s}
	}
	return []string{strings.TrimSpace(s[:best+1]), strings.TrimSpace(s[best+1:])}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
