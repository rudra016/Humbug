package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Kettle Co, streamed (hb-118): POST /chat/stream takes the same request as
// /chat and answers as server-sent events, relaying the model's own token
// stream so the time to the first word is real:
//
//	data: {"delta":"Hi! "}
//	data: {"delta":"You can pay in the app."}
//	data: [DONE]
//
// A Humbug project needs only {"type":"http","url":".../chat/stream"}.

// streamer streams chat completions from an OpenAI-compatible API.
type streamer struct {
	baseURL, key, model string
	client              *http.Client
}

func (s *streamer) handle(w http.ResponseWriter, r *http.Request) {
	var in request
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		http.Error(w, "want JSON {message, history}", http.StatusBadRequest)
		return
	}
	msgs := []map[string]string{{"role": "system", "content": system}}
	for _, m := range conversation(in) {
		msgs = append(msgs, map[string]string{"role": string(m.Role), "content": m.Content})
	}
	start := time.Now()
	deltas, err := s.open(r.Context(), msgs)
	if err != nil {
		slog.Error("stream failed", "err", err)
		http.Error(w, "the assistant is unavailable right now", http.StatusBadGateway)
		return
	}
	defer deltas.Close()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher, _ := w.(http.Flusher)
	send := func(data string) {
		_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
		if flusher != nil {
			flusher.Flush()
		}
	}
	var first time.Duration
	events := 0
	sc := bufio.NewScanner(deltas)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		data, ok := strings.CutPrefix(sc.Text(), "data: ")
		if !ok || data == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil || len(chunk.Choices) == 0 || chunk.Choices[0].Delta.Content == "" {
			continue // role, reasoning and usage chunks
		}
		if first == 0 {
			first = time.Since(start)
		}
		out, _ := json.Marshal(map[string]string{"delta": chunk.Choices[0].Delta.Content})
		send(string(out))
		events++
	}
	if err := sc.Err(); err != nil {
		slog.Error("stream cut off", "err", err)
	}
	send("[DONE]")
	slog.Info("streamed reply", "turns", len(msgs)-1, "first_word_ms", first.Milliseconds(), "ms", time.Since(start).Milliseconds(), "events", events)
}

// open starts a streamed completion and returns its body; a non-2xx answer
// is an error carrying the start of the body.
func (s *streamer) open(ctx context.Context, msgs []map[string]string) (io.ReadCloser, error) {
	body, _ := json.Marshal(map[string]any{"model": s.model, "messages": msgs, "stream": true, "max_tokens": 1500})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.key)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		defer resp.Body.Close()
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, msg)
	}
	return resp.Body, nil
}
