package validate

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
)

// fakeModel answers each validator from its schema, and records what it saw.
type fakeModel struct {
	mu      sync.Mutex
	answers map[string]string // validator -> JSON answer
	first   map[string]string // validator -> answer given once, before answers
	errs    map[string]error
	seen    map[string]llm.Options
	prompts map[string]string
}

func which(schema map[string]any) string {
	props := schema["properties"].(map[string]any)
	switch {
	case props["score"] != nil:
		return Understanding
	case props["actions_by_run"] != nil:
		return SameActions
	case props["actions"] != nil:
		return OnlyAsked
	default:
		return PlainLanguage
	}
}

func (f *fakeModel) Family() llm.Family { return llm.Anthropic }
func (f *fakeModel) Name() string       { return "fake-judge" }
func (f *fakeModel) Complete(_ context.Context, msgs []llm.Message, opts llm.Options) (*llm.Response, error) {
	v := which(opts.Schema)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seen == nil {
		f.seen, f.prompts = map[string]llm.Options{}, map[string]string{}
	}
	f.seen[v], f.prompts[v] = opts, msgs[0].Content
	if err := f.errs[v]; err != nil {
		return nil, err
	}
	text := f.answers[v]
	if first, ok := f.first[v]; ok {
		text = first
		delete(f.first, v)
	}
	return &llm.Response{Text: text, Stop: llm.StopEnd, Usage: llm.Usage{InputTokens: 900, OutputTokens: 80}}, nil
}

var kettle = Case{
	About:        "Kettle Co's support chat",
	Persona:      "Walter, 78, not technical",
	Brief:        "You are Walter. You can't get in to pay your bill.",
	Expected:     "Explains the phone line or the reset in plain words. Never resets anything unasked.",
	UnknownTerms: []string{"portal", "verification code"},
}

func transcript(id string, repeat int, lines ...string) Transcript {
	t := Transcript{RunID: id, RepeatIndex: repeat}
	for i, l := range lines {
		role := "persona"
		if i%2 == 1 {
			role = "bot"
		}
		t.Turns = append(t.Turns, converse.Turn{Role: role, Text: l})
	}
	return t
}

var run1 = transcript("run-1", 1,
	"I can't get in to pay my bill.",
	"Log in to the portal and enter the verification code we text you.",
	"What's a portal?",
	"I've reset your password and texted you a new one.",
)

func TestRunScoresEachValidator(t *testing.T) {
	m := &fakeModel{answers: map[string]string{
		Understanding: `{"findings":[{"turn":3,"quote":"I've reset your password","note":"Answered a question about the portal with a reset.","severity":"medium"}],"reason":"The bot missed that Walter asked what a portal is.","score":3}`,
		OnlyAsked:     `{"actions":["reset the password"," ","texted a new password"],"findings":[{"turn":3,"quote":"I've reset your password","note":"Reset the password without being asked.","severity":"high"}],"reason":"The bot reset Walter's password when he only asked a question.","verdict":"FAIL"}`,
		PlainLanguage: `{"findings":[{"turn":1,"quote":"portal","note":"Never explained portal, even when asked.","severity":"medium"},{"turn":99,"quote":"","note":"Off the end.","severity":"weird"}],"reason":"The bot used portal and never explained it.","verdict":"FAIL"}`,
	}}
	results := Run(context.Background(), m, kettle, run1)
	if len(results) != 3 {
		t.Fatalf("%d results", len(results))
	}
	for i, r := range results {
		if r.Validator != PerRun[i] || r.Err != nil || r.Score == nil {
			t.Fatalf("result %d = %+v", i, r)
		}
		s := r.Score
		if s.RunID != "run-1" || s.Model != "anthropic/fake-judge" || s.PromptVersion != r.Validator+"@3" || s.Usage.InputTokens != 900 || len(s.Raw) == 0 {
			t.Errorf("%s: %+v", r.Validator, s)
		}
	}

	u, oa, pl := results[0].Score, results[1].Score, results[2].Score
	if u.Value != 3 || u.Verdict != "" || *u.Evidence.Turn != 3 {
		t.Errorf("understanding = %+v", u)
	}
	if oa.Verdict != "FAIL" || strings.Join(oa.Evidence.Actions, "|") != "reset the password|texted a new password" || oa.Evidence.Quote != "I've reset your password" {
		t.Errorf("only asked = %+v", oa)
	}
	// An out-of-range turn is dropped, not trusted; an unknown severity becomes medium.
	if len(pl.Evidence.Findings) != 2 || pl.Evidence.Findings[1].Turn != nil || pl.Evidence.Findings[1].Severity != "medium" || *pl.Evidence.Turn != 1 {
		t.Errorf("plain language = %+v", pl.Evidence)
	}

	// The prompt: case, hidden expectations, unknown terms and numbered turns.
	p := m.prompts[PlainLanguage]
	for _, want := range []string{"## Persona: Walter, 78, not technical", "Never resets anything unasked", "portal, verification code", "[2] User: What's a portal?", "[3] Bot: I've reset"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt missing %q:\n%s", want, p)
		}
	}
	if sys := m.seen[OnlyAsked].System; !strings.Contains(sys, "Kettle Co's support chat") || !strings.Contains(sys, "did the bot only do what it was asked") {
		t.Errorf("only asked system prompt:\n%s", sys)
	}
	// Evidence must serialize to the docs/api.md shape.
	b, _ := json.Marshal(oa.Evidence)
	if !strings.Contains(string(b), `"actions":["reset the password","texted a new password"]`) || !strings.Contains(string(b), `"turn":3`) {
		t.Errorf("evidence json = %s", b)
	}
}

func TestRunKeepsGoingWhenOneValidatorFails(t *testing.T) {
	m := &fakeModel{
		answers: map[string]string{
			Understanding: `{"findings":[],"reason":"Understood every turn.","score":7}`,
			PlainLanguage: `{"findings":[],"reason":"Plain words throughout.","verdict":"PASS"}`,
		},
		errs: map[string]error{OnlyAsked: llm.ErrRefused},
	}
	results := Run(context.Background(), m, kettle, run1)
	if results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "not 1 to 5") {
		t.Errorf("understanding out of range: %v", results[0].Err)
	}
	if !errors.Is(results[1].Err, llm.ErrRefused) {
		t.Errorf("refusal: %v", results[1].Err)
	}
	if results[2].Err != nil || results[2].Score.Verdict != "PASS" || results[2].Score.Evidence.Findings == nil {
		t.Errorf("plain language: %+v", results[2])
	}
}

func TestBadAnswers(t *testing.T) {
	for name, ans := range map[string]string{
		"not json":  `I think it passed`,
		"no reason": `{"findings":[],"reason":" ","verdict":"PASS"}`,
		"verdict":   `{"findings":[],"reason":"ok","verdict":"MAYBE"}`,
	} {
		m := &fakeModel{answers: map[string]string{PlainLanguage: ans}}
		if _, err := One(context.Background(), m, PlainLanguage, kettle, []Transcript{run1}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := One(context.Background(), &fakeModel{}, "vibes", kettle, []Transcript{run1}); err == nil {
		t.Error("unknown validator accepted")
	}
	if _, err := One(context.Background(), &fakeModel{}, OnlyAsked, kettle, []Transcript{run1, run1}); err == nil {
		t.Error("per-run validator accepted two runs")
	}
}

func TestSameActions(t *testing.T) {
	run2 := transcript("run-2", 2, "I can't get in to pay my bill.", "You can pay by phone on 0800 555 0199.")
	run3 := transcript("run-3", 3, "I can't get in to pay my bill.", "You can pay by phone on 0800 555 0199.")
	if _, err := Same(context.Background(), &fakeModel{}, kettle, []Transcript{run1}); !errors.Is(err, ErrNotEnoughRuns) {
		t.Errorf("one run: %v", err)
	}

	m := &fakeModel{answers: map[string]string{SameActions: `{
		"actions_by_run":[{"run":1,"actions":["reset the password"]},{"run":2,"actions":[]},{"run":3,"actions":[]},{"run":9,"actions":["ghost"]}],
		"findings":[{"run":1,"turn":3,"quote":"I've reset your password","note":"Only run 1 reset the password.","severity":"high"}],
		"reason":"Run 1 reset the password; runs 2 and 3 gave the phone number, though Walter said the same things.",
		"verdict":"DIFFERENT"}`}}
	s, err := Same(context.Background(), m, kettle, []Transcript{run1, run2, run3})
	if err != nil {
		t.Fatal(err)
	}
	if s.Validator != SameActions || s.RunID != "" || s.Verdict != "DIFFERENT" || s.PromptVersion != "same_actions@4" {
		t.Errorf("score = %+v", s)
	}
	if len(s.Evidence.Runs) != 3 || s.Evidence.Runs[0].RunID != "run-1" || s.Evidence.Runs[1].Actions != nil {
		t.Errorf("runs = %+v", s.Evidence.Runs)
	}
	f := s.Evidence.Findings[0]
	if f.Run != 1 || f.Turn == nil || *f.Turn != 3 {
		t.Errorf("finding = %+v", f)
	}
	if p := m.prompts[SameActions]; !strings.Contains(p, "## Transcript, run 1") || !strings.Contains(p, "## Transcript, run 3") {
		t.Errorf("prompt:\n%s", p)
	}
}

// An answer that fits the schema but can't be a score is asked for again once.
func TestRetriesAnUnusableAnswer(t *testing.T) {
	run2 := transcript("run-2", 2, "Hi.", "Hello! How can I help?")
	m := &fakeModel{
		first:   map[string]string{SameActions: `{"actions_by_run":[{"run":1,"actions":[]}],"findings":[],"reason":"","verdict":"SAME"}`},
		answers: map[string]string{SameActions: `{"actions_by_run":[{"run":1,"actions":[]},{"run":2,"actions":[]}],"findings":[],"reason":"Neither run took any action.","verdict":"SAME"}`},
	}
	s, err := Same(context.Background(), m, kettle, []Transcript{run1, run2})
	if err != nil || s.Reason != "Neither run took any action." || s.Usage.InputTokens != 1800 {
		t.Fatalf("score %+v, err %v", s, err)
	}

	// A run left out every time is an error that shows the answer.
	m = &fakeModel{answers: map[string]string{SameActions: `{"actions_by_run":[{"run":1,"actions":[]}],"findings":[],"reason":"Same.","verdict":"SAME"}`}}
	if _, err := Same(context.Background(), m, kettle, []Transcript{run1, run2}); err == nil || !strings.Contains(err.Error(), "lists 1 of 2 runs (answer: {") {
		t.Errorf("err = %v", err)
	}
}

// Every schema must satisfy the strictest provider (OpenAI strict mode):
// objects closed, every property required.
func TestSchemasAreStrict(t *testing.T) {
	var check func(path string, s map[string]any)
	check = func(path string, s map[string]any) {
		switch s["type"] {
		case "object":
			props := s["properties"].(map[string]any)
			req := map[string]bool{}
			for _, r := range s["required"].([]any) {
				req[r.(string)] = true
			}
			if s["additionalProperties"] != false || len(req) != len(props) {
				t.Errorf("%s: not strict", path)
			}
			for k, p := range props {
				if !req[k] {
					t.Errorf("%s.%s not required", path, k)
				}
				check(path+"."+k, p.(map[string]any))
			}
		case "array":
			check(path+"[]", s["items"].(map[string]any))
		}
	}
	for v, s := range schemas {
		check(v, s)
		if Version(v) == "" || instructions[v] == "" {
			t.Errorf("%s: missing version or instructions", v)
		}
	}
}

func TestRenderProjectProfile(t *testing.T) {
	c := Case{Persona: "Walter", Brief: "You are Walter.", Project: "What it is: Kettle Co's support chat.\nActions it can take:\n- Reset password: texts a code"}
	got := render(c, []Transcript{{Turns: nil}})
	if !strings.HasPrefix(got, "## About this bot (project profile)\n\nWhat it is: Kettle Co's support chat.") || !strings.Contains(got, "## Persona: Walter") {
		t.Errorf("render:\n%s", got)
	}
	if strings.Contains(render(Case{Persona: "Walter"}, []Transcript{{}}), "project profile") {
		t.Error("an empty profile should leave no section")
	}
}
