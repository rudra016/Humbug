package bot

import (
	"context"
	"errors"
	"fmt"
)

// DefaultCheckMessage is what Check says when no message is given.
const DefaultCheckMessage = "Hi, what can you help me with?"

// CheckStep is one request of a connection check.
type CheckStep struct {
	Event     string `json:"event"` // login, start, say or end
	Status    int    `json:"status"`
	LatencyMS int64  `json:"latency_ms"`
	// Streamed replies: when the first word came, and how many events.
	FirstWordMS *int64 `json:"first_word_ms,omitempty"`
	Events      int    `json:"events,omitempty"`
	// ReplyPath is where Humbug found the reply when the config sets none.
	ReplyPath string   `json:"reply_path,omitempty"`
	Reply     string   `json:"reply"`
	Ended     string   `json:"ended,omitempty"`
	Notes     []string `json:"notes,omitempty"`
	Error     string   `json:"error,omitempty"`
	Raw       string   `json:"raw,omitempty"`
}

// CheckResult is what the project settings page shows after "Test connection".
type CheckResult struct {
	OK bool `json:"ok"`
	// Problem is the first thing that went wrong, as a sentence for the user.
	Problem string      `json:"problem,omitempty"`
	Steps   []CheckStep `json:"steps"`
	// SuggestedBody is a say.body the bot answered after turning down the
	// default one (request.go); nil otherwise.
	SuggestedBody *BodySuggestion `json:"suggested_body,omitempty"`
}

// Check runs one short conversation (start if configured, one say, end if
// configured) and reports whether the bot answered and the reply path found
// the answer. It never returns an error: problems go in the result.
func Check(ctx context.Context, b *Bot, message string) *CheckResult {
	if message == "" {
		message = DefaultCheckMessage
	}
	res := &CheckResult{}
	fail := func(problem string) {
		if res.Problem == "" {
			res.Problem = problem
		}
	}
	record := func(event string, reply *Reply, err error) {
		step := CheckStep{Event: event}
		if reply != nil {
			step.Status = reply.Status
			step.LatencyMS = reply.Latency.Milliseconds()
			step.FirstWordMS = reply.FirstWordMS()
			step.Events = reply.Events
			step.ReplyPath = reply.ReplyPath
			step.Reply = reply.Text
			step.Ended = reply.Ended
			step.Notes = reply.Notes
			step.Raw = reply.Raw
		}
		if err != nil {
			step.Error = err.Error()
			if p := b.Problem(err); p != "" {
				fail(p)
			} else {
				fail(fmt.Sprintf("The %s request failed: %s.", event, err))
			}
		}
		res.Steps = append(res.Steps, step)
	}

	conv, reply, err := b.Open(ctx, "connection-check", "humbug-check")
	if b.auth != nil {
		var loginErr error
		if errors.Is(err, ErrLogin) {
			loginErr = err
		}
		record("login", conv.Login(), loginErr)
	}
	switch {
	case errors.Is(err, ErrLogin):
	case b.typ == "websocket":
		// Opening the connection, and the greeting if the bot sent one.
		if reply != nil || err != nil {
			record("start", reply, err)
		}
	case b.start != nil:
		record("start", reply, err)
	}
	if err == nil {
		reply, err = conv.Say(ctx, message)
		record("say", reply, err)
		if status, rejected := bodyRejected(err); rejected && b.sayDefault {
			if s := b.findBody(ctx, message); s != nil {
				res.SuggestedBody = s
				res.Problem = fmt.Sprintf("The bot turned down Humbug's default request (HTTP %d), but answered when the message was sent as %s. Use that request body.",
					status, shapeLabel(s.Body))
			}
		}
		if err == nil && reply.Text == "" && reply.Ended == "" {
			where := "the whole response"
			if b.resp.Reply != "" {
				where = fmt.Sprintf("%q", b.resp.Reply)
			}
			fail(fmt.Sprintf("The bot answered, but no reply was found at %s. Check the reply path against the raw response.", where))
		}
	}
	if reply, err := conv.close(ctx); reply != nil || err != nil {
		record("end", reply, err)
	}
	res.OK = res.Problem == ""
	return res
}
