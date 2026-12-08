package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Finding the request body a bot wants (hb-153). Humbug sends HTTP bots
// {message, history, session} unless say.body says otherwise. When a bot
// turns that down, the connection check tries the shapes chat APIs commonly
// expect and suggests the first one the bot answers.

// bodyShapes are tried in order. A bare {"message"} comes first for bots
// that refuse unknown fields.
var bodyShapes = []map[string]any{
	{"message": "{{message}}"},
	{"input": "{{message}}"},
	{"query": "{{message}}"},
	{"prompt": "{{message}}"},
	{"question": "{{message}}"},
	{"text": "{{message}}"},
	{"content": "{{message}}"},
	{"messages": "{{history}}"},
}

// rejectedStatuses are how servers usually answer a body they can't read:
// bad request, unsupported, unprocessable (FastAPI, Zod) or a crash on a
// missing field.
var rejectedStatuses = []int{400, 415, 422, 500}

// probeBudget caps the time spent trying shapes, within the check's own limit.
const probeBudget = 45 * time.Second

// BodySuggestion is a say.body the bot answered when the default was refused.
type BodySuggestion struct {
	// Body is the template to save as say.body.
	Body   any    `json:"body"`
	Reply  string `json:"reply"`
	Status int    `json:"status"`
}

// bodyRejected reports whether err is the bot turning the request body down.
func bodyRejected(err error) (int, bool) {
	se, ok := errors.AsType[*StatusError](err)
	if !ok || !slices.Contains(rejectedStatuses, se.Status) {
		return 0, false
	}
	return se.Status, true
}

// findBody tries bodyShapes, one fresh conversation each, and returns the
// first the bot answers with a reply, or nil.
func (b *Bot) findBody(ctx context.Context, message string) *BodySuggestion {
	ctx, cancel := context.WithTimeout(ctx, probeBudget)
	defer cancel()
	for _, shape := range bodyShapes {
		if ctx.Err() != nil {
			return nil
		}
		alt := *b
		alt.say = &Step{URL: b.say.URL, Method: b.say.Method, Headers: b.say.Headers, Body: shape}
		alt.sayDefault = false
		conv, _, err := alt.Open(ctx, "connection-check", "humbug-check")
		if errors.Is(err, ErrLogin) {
			return nil // the login is the problem, not the body
		}
		var reply *Reply
		if err == nil {
			reply, err = conv.Say(ctx, message)
		}
		_, _ = conv.close(ctx)
		if err == nil && alt.answered(reply) {
			return &BodySuggestion{Body: shape, Reply: reply.Text, Status: reply.Status}
		}
	}
	return nil
}

// answered reports whether a reply carries an answer rather than an error
// object: text found at a reply path, a stream, or a plain-text body.
func (b *Bot) answered(r *Reply) bool {
	if r == nil || strings.TrimSpace(r.Text) == "" {
		return false
	}
	if b.resp.Reply != "" || r.ReplyPath != "" || r.Events > 0 {
		return true
	}
	return !strings.HasPrefix(strings.TrimSpace(r.Raw), "{")
}

// shapeLabel shows a body template briefly, e.g. {"input": "…"}.
func shapeLabel(body any) string {
	m, ok := body.(map[string]any)
	if !ok || len(m) != 1 {
		raw, _ := json.Marshal(body)
		return string(raw)
	}
	for k, v := range m {
		if v == "{{history}}" {
			return fmt.Sprintf(`{"%s": [the conversation]}`, k)
		}
		return fmt.Sprintf(`{"%s": "…"}`, k)
	}
	return ""
}
