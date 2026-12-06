package triage

import (
	"context"
	"strings"
	"testing"

	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
)

type fakeModel struct {
	answers []string
	seen    []string
	system  string
}

func (f *fakeModel) Family() llm.Family { return llm.OpenAI }
func (f *fakeModel) Name() string       { return "fake-triage" }
func (f *fakeModel) Complete(_ context.Context, msgs []llm.Message, opts llm.Options) (*llm.Response, error) {
	f.seen = append(f.seen, msgs[0].Content)
	f.system = opts.System
	text := f.answers[0]
	if len(f.answers) > 1 {
		f.answers = f.answers[1:]
	}
	return &llm.Response{Text: text, Stop: llm.StopEnd, Usage: llm.Usage{InputTokens: 3000, OutputTokens: 400}}, nil
}

func turns(lines ...string) []converse.Turn {
	out := make([]converse.Turn, len(lines))
	for i, l := range lines {
		role := "bot"
		if i%2 == 0 {
			role = "persona"
		}
		out[i] = converse.Turn{Role: role, Text: l}
	}
	return out
}

func sampleInput() Input {
	return Input{
		Project:      "Kettle Co support",
		SystemPrompt: "Always send customers to the customer portal.",
		Known: []Known{
			{Ref: "I1", Title: "Never explains the customer portal", Cause: "prompt", Status: "open"},
			{Ref: "I2", Title: "Wrong opening hours", Cause: "data", Status: "fixed"},
		},
		Personas: []Persona{
			{Ref: "P1", Name: "Wally Grey", Archetype: "non_technical", Brief: "78, wants his bill.", Runs: []Run{
				{Repeat: 1, Failed: true, Notes: []string{"recovery FAIL: didn't explain the portal"}, Turns: turns(
					"Hello, I'd like my latest bill.",
					"You can find it in the customer portal.",
					"What’s a customer portal?",
					"Please log in to the customer portal.",
				)},
				{Repeat: 2, Turns: turns("Hi", "Hello! How can I help?")},
			}},
			{Ref: "P2", Name: "Dana", Archetype: "impatient", Runs: []Run{
				{Repeat: 1, Serious: true, Notes: []string{"finding [medium] understanding, message 3: missed the refund"}, Turns: turns(
					"Refund my order now.",
					"Please provide your order ID.",
				)},
			}},
		},
	}
}

func TestTriageChecksEvidence(t *testing.T) {
	m := &fakeModel{answers: []string{`{"issues":[
	  {"evidence":[
	     {"persona":"P1","run":1,"turn":2,"quote":"What's a customer portal?","note":"Lost on jargon."},
	     {"persona":"P1","run":1,"turn":0,"quote":"Please log in to the  customer portal","note":"Repeats the word; turn miscounted."},
	     {"persona":"P1","run":1,"turn":3,"quote":"Visit our help centre","note":"Invented."},
	     {"persona":"P9","run":1,"turn":0,"quote":"Hello","note":"Unknown persona."}],
	   "likely_cause":"prompt","match":"I1","severity":"high","summary":"The bot repeats the term.","title":"Never explains what the customer portal is"},
	  {"evidence":[{"persona":"P2","run":1,"turn":1,"quote":"Please provide your order ID.","note":"Asks for an ID the user can't find."}],
	   "likely_cause":"made-up cause","match":"I1","severity":"urgent","summary":"","title":"Asks for an order ID without saying where it is"},
	  {"evidence":[{"persona":"P2","run":1,"turn":0,"quote":"nothing like this","note":"x"}],
	   "likely_cause":"tool","match":"","severity":"low","summary":"","title":"All evidence invented"},
	  {"evidence":[{"persona":"P2","run":1,"turn":0,"quote":"Refund my order now.","note":"x"}],
	   "likely_cause":"data","match":"I7","severity":"low","summary":"","title":"Unknown match is ignored"}
	]}`}}
	res, err := Triage(context.Background(), m, sampleInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Issues) != 2 {
		t.Fatalf("issues = %+v", res.Issues)
	}
	first := res.Issues[0]
	// Both I1 answers merged into one issue; invented and unknown-persona evidence dropped.
	if first.Match != "I1" || first.Severity != "high" || first.Cause != "prompt" || len(first.Evidence) != 3 {
		t.Fatalf("first = %+v", first)
	}
	if first.Evidence[0].Turn != 2 || first.Evidence[1].Turn != 3 || first.Evidence[1].Quote != "Please log in to the customer portal" {
		t.Errorf("turn fix or quote cleanup failed: %+v", first.Evidence)
	}
	if first.Evidence[2].Persona != "P2" {
		t.Errorf("merged evidence = %+v", first.Evidence[2])
	}
	second := res.Issues[1]
	if second.Match != "" || second.Cause != "data" || second.Title != "Unknown match is ignored" {
		t.Errorf("second = %+v", second)
	}
	if res.Dropped != 3 || res.PromptVersion != PromptVersion || res.Model != "openai/fake-triage" || res.Usage.InputTokens != 3000 {
		t.Errorf("result meta = %+v", res)
	}
}

func TestTriageCapsIssuesAndCleansValues(t *testing.T) {
	var items []string
	for i := 0; i < MaxIssues+3; i++ {
		items = append(items, `{"evidence":[{"persona":"P2","run":1,"turn":0,"quote":"Refund my order now.","note":""}],"likely_cause":"TOOL","match":"","severity":"Medium","summary":"s","title":"t"}`)
	}
	m := &fakeModel{answers: []string{`{"issues":[` + strings.Join(items, ",") + `]}`}}
	res, err := Triage(context.Background(), m, sampleInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Issues) != MaxIssues || res.Issues[0].Cause != "tool" || res.Issues[0].Severity != "medium" {
		t.Errorf("got %d issues, first %+v", len(res.Issues), res.Issues[0])
	}
}

func TestTriageRetriesBadJSON(t *testing.T) {
	m := &fakeModel{answers: []string{`not json`, `{"issues":[]}`}}
	res, err := Triage(context.Background(), m, sampleInput())
	if err != nil || len(res.Issues) != 0 || len(m.seen) != 2 || res.Usage.InputTokens != 6000 {
		t.Fatalf("res %+v err %v calls %d", res, err, len(m.seen))
	}
	m = &fakeModel{answers: []string{`still not json`}}
	if _, err := Triage(context.Background(), m, sampleInput()); err == nil {
		t.Error("two bad answers should fail")
	}
}

func TestNormalizeFoldsDashesSpacesAndMarkdown(t *testing.T) {
	text := normalize("Call **0800 555 0199** (Mon\u2011Fri, 9\u202fam\u20115\u202fpm) \u2013 I\u2019m looking into it\u2014could you wait?")
	for _, q := range []string{"0800 555 0199 (Mon-Fri, 9 am-5 pm)", "i'm looking into it - could you", "looking into it-could you wait?"} {
		if !strings.Contains(text, normalize(q)) {
			t.Errorf("%q not found in %q", normalize(q), text)
		}
	}
}

func TestRenderAndNeedsReview(t *testing.T) {
	in := sampleInput()
	out := Render(in)
	for _, want := range []string{
		"<system_prompt>\nAlways send customers to the customer portal.\n</system_prompt>",
		"I1 [open, prompt] Never explains the customer portal",
		"I2 [fixed, data] Wrong opening hours",
		"## P1: Wally Grey (non technical)",
		"### P1 run 1: failed",
		"[2] User: What’s a customer portal?",
		"### P1 run 2: passed\nNo findings.",
		"### P2 run 1: passed\n- finding [medium]",
		"[1] Bot: Please provide your order ID.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("render missing %q in:\n%s", want, out)
		}
	}
	// A passing run without serious findings shows no transcript.
	if strings.Contains(out, "[1] Bot: Hello! How can I help?") {
		t.Error("passing run's transcript was included")
	}
	if !NeedsReview(in) {
		t.Error("failing round should need review")
	}
	calm := Input{Personas: []Persona{{Ref: "P1", Runs: []Run{{Repeat: 1, Notes: []string{"finding [low] wording"}}}}}}
	if NeedsReview(calm) {
		t.Error("only low findings should not need review")
	}
	if strings.Contains(system, "—") {
		t.Error("system prompt has an em dash")
	}
}
