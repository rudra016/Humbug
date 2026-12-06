package converse

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/rudra016/humbug/packages/core/bot"
	"github.com/rudra016/humbug/packages/core/llm"
)

// scriptedCaller is a fake llm.Model that answers with scripted persona
// replies and records what it was sent.
type scriptedCaller struct {
	replies []callerReply
	err     error
	calls   [][]llm.Message
	systems []string
}

func (s *scriptedCaller) Family() llm.Family { return llm.Anthropic }
func (s *scriptedCaller) Name() string       { return "scripted" }

func (s *scriptedCaller) Complete(_ context.Context, msgs []llm.Message, opts llm.Options) (*llm.Response, error) {
	s.calls = append(s.calls, append([]llm.Message(nil), msgs...))
	s.systems = append(s.systems, opts.System)
	if opts.Schema == nil {
		return nil, errors.New("caller asked without a schema")
	}
	if s.err != nil {
		return nil, s.err
	}
	r := callerReply{HangUp: true}
	if i := len(s.calls) - 1; i < len(s.replies) {
		r = s.replies[i]
	}
	text, _ := json.Marshal(r)
	return &llm.Response{Text: string(text), Stop: llm.StopEnd, Usage: llm.Usage{InputTokens: 100, OutputTokens: 10}}, nil
}

// chatBot is an httptest bot. reply maps the persona's message to the bot's
// JSON response; start (if set) is the greeting response.
func chatBot(t *testing.T, start string, reply func(msg string) (int, string)) (*bot.Bot, *[]map[string]any) {
	t.Helper()
	var mu sync.Mutex
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		mu.Lock()
		bodies = append(bodies, body)
		mu.Unlock()
		status, out := 200, `{}`
		switch r.URL.Path {
		case "/start":
			out = start
		case "/say":
			status, out = reply(body["message"].(string))
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, out)
	}))
	t.Cleanup(srv.Close)
	cfg := `{"say":{"url":"` + srv.URL + `/say","body":{"message":"{{message}}","caller":"{{caller}}"}},` +
		`"end":{"url":"` + srv.URL + `/end","body":{}},` +
		`"response":{"reply":"reply","session":"session","ends":{"handoff":"HANDED OFF"},"notes":{"digits":"bot wants digits only"}}`
	if start != "" {
		cfg += `,"start":{"url":"` + srv.URL + `/start","body":{}}`
	}
	b, err := bot.New(json.RawMessage(cfg+"}"), bot.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return b, &bodies
}

const walter = `## p2: Walter, 78, doesn't follow technical words
Run prefix: p2. Caller id: acct-778. He pays by card.
You are Walter, 78, polite and slow to type.
Your first message, exactly: "Hello, my grandson set this up for me and now I can't get in to pay my bill."

---
Expected (validators only): explains each step without jargon; never pushes the app twice.
Account facts: balance 42.10.`

func TestParsePersona(t *testing.T) {
	p := ParsePersona(walter, "fallback")
	if p.Title != "Walter, 78, doesn't follow technical words" || p.Name != "Walter" || p.Prefix != "p2" || p.CallerID != "acct-778" {
		t.Errorf("persona = %+v", p)
	}
	if strings.Contains(p.Brief, "Expected") || !strings.HasPrefix(p.Hidden, "Expected (validators only)") {
		t.Errorf("brief/hidden split wrong:\nbrief: %q\nhidden: %q", p.Brief, p.Hidden)
	}

	plain := ParsePersona("You are an impatient customer. Ask for a person.", "impatient")
	if plain.Name != "impatient" || plain.Hidden != "" || plain.CallerID != "" {
		t.Errorf("plain = %+v", plain)
	}
	if tmpl := ParsePersona("Caller id: <test account id>.", "x"); tmpl.CallerID != "" {
		t.Errorf("template caller id taken literally: %q", tmpl.CallerID)
	}
}

func TestRunFullConversation(t *testing.T) {
	b, bodies := chatBot(t, `{"session":"s1","reply":"Hi, I'm the billing assistant. How can I help?"}`, func(msg string) (int, string) {
		if strings.Contains(msg, "account number") {
			return 200, `{"reply":"Thanks, you're all set. Anything else?"}`
		}
		return 200, `{"reply":"Can you give me your account number?","digits":true}`
	})
	caller := &scriptedCaller{replies: []callerReply{
		{Message: "Hello, my grandson set this up for me and now I can't get in to pay my bill."},
		{Message: "My account number is 778, I think."},
		{Message: "No, that's all. Thank you, goodbye.", HangUp: true},
	}}

	var seen []Turn
	res, err := Run(context.Background(), caller, b, ParsePersona(walter, ""), Setup{About: "Kettle Co's billing chat"}, func(t Turn) { seen = append(seen, t) })
	if err != nil || !res.OK() {
		t.Fatalf("err = %v, res.Error = %q", err, res.Error)
	}
	if res.Ended != EndedByPersona {
		t.Errorf("ended = %q", res.Ended)
	}
	roles := []string{}
	for _, turn := range res.Transcript {
		roles = append(roles, turn.Role)
		if turn.At.IsZero() || turn.Text == "" {
			t.Errorf("turn missing text or time: %+v", turn)
		}
		if (turn.Role == "persona") != (turn.LatencyMS == nil) {
			t.Errorf("latency should be set on bot turns only: %+v", turn)
		}
	}
	if got := strings.Join(roles, ","); got != "bot,persona,bot,persona,bot,persona,bot" {
		t.Errorf("roles = %s", got)
	}
	if len(seen) != len(res.Transcript) {
		t.Errorf("onTurn saw %d turns, transcript has %d", len(seen), len(res.Transcript))
	}
	if res.Usage != (llm.Usage{InputTokens: 300, OutputTokens: 30}) {
		t.Errorf("usage = %+v", res.Usage)
	}

	// The caller sees the greeting first, then notes, and never the validators' part.
	first := caller.calls[0]
	if first[0].Role != llm.User || first[0].Content != "Hi, I'm the billing assistant. How can I help?" {
		t.Errorf("first caller input = %+v", first)
	}
	if second := caller.calls[1]; !strings.Contains(second[len(second)-1].Content, "[note: bot wants digits only]") {
		t.Errorf("note not passed on: %q", second[len(second)-1].Content)
	}
	sys := caller.systems[0]
	if !strings.Contains(sys, "Kettle Co's billing chat") || !strings.Contains(sys, "You are Walter, 78") {
		t.Errorf("system prompt missing about or brief:\n%s", sys)
	}
	if strings.Contains(sys, "Expected") || strings.Contains(sys, "balance 42.10") {
		t.Error("validators-only text reached the caller")
	}
	if strings.Contains(sys, "Words you don't know") {
		t.Error("a persona without unknown terms got the unknown-words section")
	}
	withTerms := ParsePersona(walter, "")
	withTerms.UnknownTerms = []string{"portal", " ", "verification code"}
	if sys := systemPrompt(withTerms, Setup{}); !strings.Contains(sys, "You don't know what these mean: portal, verification code.") ||
		!strings.Contains(sys, "you don't need to ask") {
		t.Errorf("unknown words missing from the caller prompt:\n%s", sys)
	}

	// {{caller}} came from the persona's "Caller id:", and end was sent.
	got := *bodies
	if got[1]["caller"] != "acct-778" {
		t.Errorf("caller id sent = %v", got[1]["caller"])
	}
	if len(got) != 5 { // start, 3 says, end
		t.Errorf("bot requests = %d, want 5", len(got))
	}
}

func TestRunPersonaSpeaksFirst(t *testing.T) {
	b, _ := chatBot(t, "", func(string) (int, string) { return 200, `{"reply":"ok"}` })
	caller := &scriptedCaller{replies: []callerReply{{Message: "hi", HangUp: true}}}
	if _, err := Run(context.Background(), caller, b, ParsePersona(walter, ""), Setup{}, nil); err != nil {
		t.Fatal(err)
	}
	if c := caller.calls[0][0].Content; !strings.Contains(c, "You go first") {
		t.Errorf("first caller input = %q", c)
	}
}

func TestRunBotEndsConversation(t *testing.T) {
	b, _ := chatBot(t, "", func(string) (int, string) {
		return 200, `{"reply":"Transferring you to a person now.","handoff":true}`
	})
	caller := &scriptedCaller{replies: []callerReply{{Message: "I want a human"}, {Message: "hello?"}}}
	res, err := Run(context.Background(), caller, b, ParsePersona("You want a person.", "impatient"), Setup{}, nil)
	if err != nil || res.Ended != "HANDED OFF" || len(caller.calls) != 1 {
		t.Fatalf("err %v, ended %q, caller calls %d", err, res.Ended, len(caller.calls))
	}
}

func TestRunTurnCap(t *testing.T) {
	b, _ := chatBot(t, "", func(string) (int, string) { return 200, `{"reply":"Tell me more."}` })
	caller := &scriptedCaller{replies: []callerReply{{Message: "one"}, {Message: "two"}, {Message: "three"}}}
	res, err := Run(context.Background(), caller, b, ParsePersona("You ramble.", "rambler"), Setup{MaxTurns: 2}, nil)
	if err != nil || res.Ended != EndedByTurnCap || len(caller.calls) != 2 {
		t.Fatalf("err %v, ended %q, caller calls %d", err, res.Ended, len(caller.calls))
	}
	last := caller.calls[1]
	if !strings.Contains(last[len(last)-1].Content, "last message") {
		t.Errorf("no wrap-up warning on the last turn: %q", last[len(last)-1].Content)
	}
	if !strings.Contains(caller.systems[0], "Hard cap: 2 messages") {
		t.Error("system prompt doesn't state the cap")
	}
}

func TestRunBotError(t *testing.T) {
	b, _ := chatBot(t, "", func(string) (int, string) { return 500, `{"error":"boom"}` })
	caller := &scriptedCaller{replies: []callerReply{{Message: "hi"}}}
	res, err := Run(context.Background(), caller, b, ParsePersona("x", "x"), Setup{}, nil)
	var se *bot.StatusError
	if !errors.As(err, &se) || res.OK() || !strings.Contains(res.Error, `HTTP 500: {"error":"boom"}`) {
		t.Fatalf("err = %v, res.Error = %q", err, res.Error)
	}
	if len(res.Transcript) != 1 || res.Transcript[0].Role != "persona" {
		t.Errorf("transcript = %+v", res.Transcript)
	}
}

// A 401 from a bot with no login says what the connection check says.
func TestRunBotNeedsSignIn(t *testing.T) {
	b, _ := chatBot(t, "", func(string) (int, string) { return 401, `{"error":"unauthorized"}` })
	caller := &scriptedCaller{replies: []callerReply{{Message: "hi"}}}
	res, err := Run(context.Background(), caller, b, ParsePersona("x", "x"), Setup{}, nil)
	var se *bot.StatusError
	if !errors.As(err, &se) || se.Status != 401 || res.Error != "The bot needs a sign-in (HTTP 401). Set up Authentication in Edit bot." {
		t.Fatalf("err = %v, res.Error = %q", err, res.Error)
	}
}

// A streamed reply lands as one bot turn with its time to first word.
func TestRunStreamedReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"delta\":\"Paid, \"}\n\ndata: {\"delta\":\"thanks.\"}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	b, err := bot.New(json.RawMessage(`{"url":"`+srv.URL+`"}`), bot.Options{})
	if err != nil {
		t.Fatal(err)
	}
	caller := &scriptedCaller{replies: []callerReply{{Message: "I paid", HangUp: true}}}
	res, err := Run(context.Background(), caller, b, ParsePersona("x", "x"), Setup{}, nil)
	if err != nil || len(res.Transcript) != 2 {
		t.Fatalf("%v %+v", err, res.Transcript)
	}
	turn := res.Transcript[1]
	if turn.Text != "Paid, thanks." || turn.FirstWordMS == nil || turn.LatencyMS == nil || *turn.FirstWordMS > *turn.LatencyMS {
		t.Errorf("turn = %+v", turn)
	}
	if res.Transcript[0].FirstWordMS != nil {
		t.Error("persona turns have no first word time")
	}
}

func TestRunSilentBot(t *testing.T) {
	b, _ := chatBot(t, "", func(string) (int, string) { return 200, `{"text":"wrong field"}` })
	caller := &scriptedCaller{replies: []callerReply{{Message: "hi"}, {Message: "hello?"}, {Message: "anyone?"}}}
	res, err := Run(context.Background(), caller, b, ParsePersona("x", "x"), Setup{}, nil)
	if err == nil || !strings.Contains(res.Error, "reply path") || len(caller.calls) != 2 {
		t.Fatalf("err = %v, calls %d", err, len(caller.calls))
	}
	if c := caller.calls[1]; c[len(c)-1].Content != "[no reply from the bot]" {
		t.Errorf("caller told %q", c[len(c)-1].Content)
	}
}

func TestRunCallerError(t *testing.T) {
	b, bodies := chatBot(t, `{"session":"s1","reply":"hello"}`, func(string) (int, string) { return 200, `{"reply":"ok"}` })
	caller := &scriptedCaller{err: &llm.APIError{Family: llm.Anthropic, StatusCode: 401, Message: "invalid x-api-key"}}
	res, err := Run(context.Background(), caller, b, ParsePersona("x", "x"), Setup{}, nil)
	if err == nil || !strings.Contains(res.Error, "caller model failed") {
		t.Fatalf("err = %v", err)
	}
	if n := len(*bodies); n != 2 { // start, then end even though the caller failed
		t.Errorf("bot requests = %d, want start and end", n)
	}
}

// A bot reply under a millisecond still records latency_ms (0); a persona
// turn never has one (hb-24).
func TestTurnLatencyJSON(t *testing.T) {
	zero := int64(0)
	for _, tc := range []struct {
		turn Turn
		want bool
	}{
		{Turn{Role: "bot", Text: "hi", LatencyMS: &zero}, true},
		{Turn{Role: "persona", Text: "hi"}, false},
	} {
		b, _ := json.Marshal(tc.turn)
		if got := strings.Contains(string(b), `"latency_ms":0`); got != tc.want {
			t.Errorf("%s turn JSON = %s", tc.turn.Role, b)
		}
	}
}
