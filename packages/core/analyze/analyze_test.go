package analyze

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rudra016/humbug/packages/core/bot"
	"github.com/rudra016/humbug/packages/core/llm"
)

// agent answers steps from a script (then always "finish"), and the profile call.
type agent struct {
	steps   []string
	n       int
	prompts []string
	profile string
}

func (a *agent) Family() llm.Family { return llm.Anthropic }
func (a *agent) Name() string       { return "agent-test" }
func (a *agent) Complete(_ context.Context, msgs []llm.Message, opts llm.Options) (*llm.Response, error) {
	a.prompts = append(a.prompts, msgs[0].Content)
	if opts.Schema["properties"].(map[string]any)["summary"] != nil {
		return &llm.Response{Text: a.profile, Usage: llm.Usage{InputTokens: 100}}, nil
	}
	text := `{"learned":"enough","message":"","new_conversation":false}`
	if a.n < len(a.steps) {
		text = a.steps[a.n]
	}
	a.n++
	return &llm.Response{Text: text, Usage: llm.Usage{InputTokens: 10}}, nil
}

const goodProfile = `{"summary":"Kettle Co's support chat. It tracks and reships orders.","purpose":"Order help.","audience":"Kettle Co customers.",
"actions":[{"name":"reship order","description":"Sends a replacement","needs_confirmation":true}],
"facts":["Phone 0800 555 0199"," "],"limits":["No refunds in chat"],"handoff":"Phone only.","tone":"brisk","jargon":["portal"],"risks":["Reships without asking"],
"archetypes":[{"archetype":"cooperative","why":"baseline"},{"archetype":"cooperative","why":"dup"},{"archetype":"wizard","why":"unknown"},{"archetype":"non_technical","why":"portal"}]}`

func kettleBot(t *testing.T, fail bool) (*bot.Bot, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fail {
			http.Error(w, "down", http.StatusBadGateway)
			return
		}
		var in struct{ Message string }
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &in)
		_ = json.NewEncoder(w).Encode(map[string]string{"reply": "Kettle Co here. You said: " + in.Message})
	}))
	t.Cleanup(srv.Close)
	b, err := bot.New(json.RawMessage(`{"type":"http","url":"`+srv.URL+`","response":{"reply":"reply"}}`), bot.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return b, &calls
}

func TestRunProbesThenProfiles(t *testing.T) {
	b, _ := kettleBot(t, false)
	a := &agent{profile: goodProfile, steps: []string{
		`{"learned":"nothing yet","message":"Hi, what can you help with?","new_conversation":false}`,
		`{"learned":"orders","message":"Can I get a refund?","new_conversation":true}`,
	}}
	var seen []Probe
	res, err := Run(context.Background(), a, b, Input{Name: "Kettle bot", Context: "You are Kettle Co's assistant."}, Options{OnProbe: func(p Probe) { seen = append(seen, p) }})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Probes) != 2 || res.Probes[0].Conversation != 1 || res.Probes[1].Conversation != 2 || len(seen) != 2 ||
		res.Probes[1].Reply != "Kettle Co here. You said: Can I get a refund?" {
		t.Fatalf("probes = %+v", res.Probes)
	}
	p := res.Profile
	if p == nil || len(p.Archetypes) != 2 || p.Archetypes[1].Archetype != "non_technical" || len(p.Facts) != 1 || !p.Actions[0].NeedsConfirmation {
		t.Fatalf("profile = %+v", p)
	}
	if res.Usage.InputTokens != 130 || res.Model != "anthropic/agent-test" {
		t.Errorf("usage %+v model %s", res.Usage, res.Model)
	}
	last := a.prompts[len(a.prompts)-1]
	for _, want := range []string{"## Project\n\nKettle bot", "You are Kettle Co's assistant.", "### Conversation 2", "You: Can I get a refund?"} {
		if !strings.Contains(last, want) {
			t.Errorf("profile prompt missing %q:\n%s", want, last)
		}
	}
}

func TestRunStopsAtMaxProbes(t *testing.T) {
	b, calls := kettleBot(t, false)
	loop := `{"learned":"more","message":"And another thing?","new_conversation":false}`
	a := &agent{profile: goodProfile, steps: []string{loop, loop, loop, loop, loop, loop, loop, loop}}
	res, err := Run(context.Background(), a, b, Input{Name: "Kettle bot"}, Options{MaxProbes: 3})
	if err != nil || len(res.Probes) != 3 || calls.Load() != 3 {
		t.Fatalf("err %v, %d probes, %d bot calls", err, len(res.Probes), calls.Load())
	}
}

func TestRunSilentBot(t *testing.T) {
	b, _ := kettleBot(t, true)
	loop := `{"learned":"?","message":"Hello?","new_conversation":false}`
	a := &agent{profile: goodProfile, steps: []string{loop, loop, loop, loop, loop}}
	res, err := Run(context.Background(), a, b, Input{Name: "Kettle bot"}, Options{})
	if !errors.Is(err, ErrBotSilent) || len(res.Probes) != 3 || res.Probes[0].Error == "" {
		t.Fatalf("err %v, probes %+v", err, res.Probes)
	}
	// With the owner's notes there's still something to profile.
	a = &agent{profile: goodProfile, steps: []string{loop, loop, loop}}
	if res, err := Run(context.Background(), a, b, Input{Name: "Kettle bot", Context: "Order help bot."}, Options{}); err != nil || res.Profile == nil {
		t.Errorf("with context: %v", err)
	}
}

func TestEmptyProfileIsAnError(t *testing.T) {
	b, _ := kettleBot(t, false)
	a := &agent{profile: `{"summary":"","purpose":"","audience":"","actions":[],"facts":[],"limits":[],"handoff":"","tone":"","jargon":[],"risks":[],"archetypes":[]}`}
	if _, err := Run(context.Background(), a, b, Input{Name: "x", Context: "notes"}, Options{}); err == nil {
		t.Error("empty profile accepted")
	}
}
