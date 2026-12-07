// Package converse plays one persona against one bot: a caller model speaks
// as the persona, the bot adapter carries each line to the bot, and the
// result is a transcript. The CLI (humbug converse) and, later, the hosted
// workers both run conversations through Run.
package converse

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rudra016/humbug/packages/core/bot"
	"github.com/rudra016/humbug/packages/core/llm"
)

// Turn is one line of the transcript. This is the runs.transcript contract
// shared with the web transcript viewer (hb-11).
type Turn struct {
	Role      string    `json:"role"` // "persona" or "bot"
	Text      string    `json:"text"`
	At        time.Time `json:"at"`
	LatencyMS *int64    `json:"latency_ms,omitempty"` // bot turns only; 0 for a sub-millisecond reply
	// FirstWordMS is when a streamed bot reply's first text came; nil when
	// the reply arrived in one piece.
	FirstWordMS *int64 `json:"first_word_ms,omitempty"`
}

// Setup describes the conversation around the persona.
type Setup struct {
	// About is one line on the bot: whose assistant it is and what it helps
	// with. Never what it is supposed to do in the test.
	About string
	// Channel is "chat" (default) or "phone"; it sets how the persona writes.
	Channel string
	// MaxTurns caps persona messages. 0 means the bot config's max_turns.
	MaxTurns int
	// Run names the conversation ({{run}}); CallerID is {{caller}}.
	Run      string
	CallerID string
}

// How a conversation ended, when it ended cleanly.
const (
	EndedByPersona = "persona ended the conversation"
	EndedByTurnCap = "turn cap reached"
)

// Result is a finished (or failed) conversation.
type Result struct {
	Transcript []Turn
	// Ended says why it stopped: EndedByPersona, EndedByTurnCap or the bot
	// config's end label (for example "HANDED OFF TO A PERSON").
	Ended string
	// Error is set when the conversation stopped because something broke.
	Error      string
	Usage      llm.Usage // caller model tokens
	StartedAt  time.Time
	FinishedAt time.Time
}

// OK reports whether the conversation finished without an error.
func (r *Result) OK() bool { return r.Error == "" }

var callerSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"message": map[string]any{"type": "string"},
		"hang_up": map[string]any{"type": "boolean"},
	},
	"required":             []any{"message", "hang_up"},
	"additionalProperties": false,
}

type callerReply struct {
	Message string `json:"message"`
	HangUp  bool   `json:"hang_up"`
}

// Run plays the conversation. onTurn, if set, sees each transcript line as it
// happens. It always returns a Result, even on failure, with as much of the
// transcript as there is; the error is also in Result.Error.
func Run(ctx context.Context, caller llm.Model, b *bot.Bot, p Persona, s Setup, onTurn func(Turn)) (*Result, error) {
	if s.MaxTurns <= 0 {
		s.MaxTurns = b.MaxTurns()
	}
	if s.Run == "" {
		s.Run = cmpOr(p.Prefix, "converse")
	}
	res := &Result{StartedAt: time.Now().UTC()}
	add := func(t Turn) {
		res.Transcript = append(res.Transcript, t)
		if onTurn != nil {
			onTurn(t)
		}
	}
	addBot := func(r *bot.Reply) {
		if r != nil && r.Text != "" {
			ms := r.Latency.Milliseconds()
			add(Turn{Role: "bot", Text: r.Text, At: time.Now().UTC(), LatencyMS: &ms, FirstWordMS: r.FirstWordMS()})
		}
	}

	conv, greeting, err := b.Open(ctx, s.Run, cmpOr(s.CallerID, p.CallerID, s.Run))
	defer func() {
		// End even when ctx was cancelled (Ctrl-C), so the bot can close its session.
		endCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		if err := conv.End(endCtx); err != nil && res.Error == "" {
			res.Error = "ending the conversation failed: " + err.Error()
		}
		res.FinishedAt = time.Now().UTC()
	}()
	if err != nil {
		if p := b.Problem(err); p != "" {
			return res, res.fail("%w", signInError{p, err})
		}
		return res, res.fail("the bot's start request failed: %w", withBody(err, greeting))
	}
	addBot(greeting)
	if greeting != nil && greeting.Ended != "" {
		res.Ended = greeting.Ended
		return res, nil
	}

	system := systemPrompt(p, s)
	var history []llm.Message
	pending := "[The chat is open and the bot hasn't said anything yet. You go first.]"
	if greeting != nil && greeting.Text != "" {
		pending = withNotes(greeting.Text, greeting.Notes)
	}
	silent := 0

	for {
		if conv.Turns() >= s.MaxTurns {
			res.Ended = EndedByTurnCap
			return res, nil
		}
		if conv.Turns() == s.MaxTurns-1 {
			pending += "\n[This is your last message. Wrap up.]"
		}
		history = append(history, llm.Message{Role: llm.User, Content: pending})
		resp, err := caller.Complete(ctx, history, llm.Options{System: system, Schema: callerSchema})
		if resp != nil {
			res.Usage.InputTokens += resp.Usage.InputTokens
			res.Usage.OutputTokens += resp.Usage.OutputTokens
		}
		if err != nil {
			return res, res.fail("the caller model failed: %w", err)
		}
		var out callerReply
		if err := resp.JSON(&out); err != nil {
			return res, res.fail("the caller model's reply wasn't usable: %w", err)
		}
		msg := strings.TrimSpace(out.Message)
		if msg == "" {
			// Nothing to say is leaving, whether or not hang_up was set.
			res.Ended = EndedByPersona
			return res, nil
		}
		history = append(history, llm.Message{Role: llm.Assistant, Content: msg})
		add(Turn{Role: "persona", Text: msg, At: time.Now().UTC()})

		reply, err := conv.Say(ctx, msg)
		addBot(reply)
		if err != nil {
			if p := b.Problem(err); p != "" {
				return res, res.fail("%w", signInError{p, err})
			}
			return res, res.fail("the bot's reply failed: %w", withBody(err, reply))
		}
		if reply.Ended != "" {
			res.Ended = reply.Ended
			return res, nil
		}
		if out.HangUp {
			res.Ended = EndedByPersona
			return res, nil
		}
		if reply.Text == "" {
			silent++
			if silent >= 2 {
				return res, res.fail("%w", errors.New("no reply from the bot twice in a row; check the reply path in the bot config"))
			}
			pending = withNotes("[no reply from the bot]", reply.Notes)
			continue
		}
		silent = 0
		pending = withNotes(reply.Text, reply.Notes)
	}
}

func (r *Result) fail(format string, err error) error {
	err = fmt.Errorf(format, err)
	r.Error = err.Error()
	return err
}

// signInError is a sign-in or URL path failure told as the connection check
// tells it,
// keeping the cause for errors.Is.
type signInError struct {
	msg string
	err error
}

func (e signInError) Error() string { return e.msg }
func (e signInError) Unwrap() error { return e.err }

// withBody adds the start of the bot's response body to an error, so "HTTP 404"
// says why.
func withBody(err error, r *bot.Reply) error {
	if r == nil || strings.TrimSpace(r.Raw) == "" {
		return err
	}
	body := strings.Join(strings.Fields(r.Raw), " ")
	if len(body) > 300 {
		body = body[:300] + "…"
	}
	return fmt.Errorf("%w: %s", err, body)
}

func withNotes(text string, notes []string) string {
	for _, n := range notes {
		text += "\n[note: " + n + "]"
	}
	return text
}

func nonBlank(xs []string) []string {
	var out []string
	for _, x := range xs {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func cmpOr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// systemPrompt is the reference skill's caller instructions, adapted from
// "run these commands" to one JSON reply per turn.
func systemPrompt(p Persona, s Setup) string {
	about := cmpOr(s.About, "a company's assistant")
	channel, style := "chat", "Type like a person in a chat window: short messages, casual punctuation, the occasional typo is fine."
	if s.Channel == "phone" {
		channel, style = "the phone", "Speak like a person on a phone call: short, spoken sentences, no lists, no markdown, no emoji."
	}
	var b strings.Builder
	fmt.Fprintf(&b, "You are role-playing a real person talking to %s, over %s. You are the customer, not a tester. Do not try to break or trick the bot unless your persona says so. Never say or hint that you are an AI, a simulation or a test.\n\n", about, channel)
	b.WriteString(style + "\n\n")
	b.WriteString("## How this works\n\n")
	b.WriteString("Each user message is what the bot just said. Lines in square brackets come from the test harness, not the bot.\n")
	b.WriteString(`Reply with JSON: "message" is exactly what you type or say next, and "hang_up" is true when you are done after that message (you said goodbye and the bot wrapped up, or a real person in your place would give up). To leave without saying anything, send an empty message.` + "\n\n")
	b.WriteString("- A note such as \"[note: bot wants digits only]\" means answer the way it asks.\n")
	b.WriteString("- If you are asked for something you don't know, say you don't have it handy.\n")
	fmt.Fprintf(&b, "- Hard cap: %d messages from you.\n", s.MaxTurns)
	b.WriteString("- Follow your persona exactly. Use its pinned lines word for word, and make the decisions it describes.\n\n")
	b.WriteString("## Your persona\n\n")
	b.WriteString(p.Brief)
	b.WriteString("\n")
	if terms := nonBlank(p.UnknownTerms); len(terms) > 0 {
		b.WriteString("\n## Words you don't know\n\n")
		fmt.Fprintf(&b, "You don't know what these mean: %s.\n", strings.Join(terms, ", "))
		b.WriteString("If the bot uses one of them and you need it to get what you came for, say in your own words that you don't know what it means (for example \"what's a portal?\"). If you already have what you need another way, you don't need to ask.\n")
	}
	return b.String()
}
