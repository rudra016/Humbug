package models

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultScheme(t *testing.T) {
	s := Default(false)
	if err := s.validate(); err != nil {
		t.Fatal(err)
	}
	only := func(families ...string) func(string) bool {
		return func(f string) bool { return strings.Contains(strings.Join(families, ","), f) }
	}
	// The ladder (owner, 2026-12-08): Anthropic, then OpenAI, then Google,
	// then Groq gpt-oss-120b, for every role and every plan.
	for _, plan := range []string{"free", "pro", "premium", "enterprise"} {
		for _, c := range []struct {
			keys []string
			want map[Role]Model
		}{
			{[]string{"groq"}, map[Role]Model{Caller: groq120, Validator: groq120, Analysis: groq120}},
			{[]string{"gemini", "groq"}, map[Role]Model{Caller: geminiLite, Validator: geminiLite, Analysis: geminiLite}},
			{[]string{"openai", "groq"}, map[Role]Model{Caller: openaiMini, Validator: openai41, Analysis: openaiMini}},
			{[]string{"anthropic", "openai", "groq"}, map[Role]Model{Caller: sonnet, Validator: sonnet, Analysis: sonnet}},
		} {
			for r, want := range c.want {
				if m, ok := s.Pick(plan, r, only(c.keys...), nil); !ok || m != want {
					t.Errorf("%s %s with %v keys = %v, want %v", plan, r, c.keys, m, want)
				}
			}
		}
	}
	if _, ok := s.Pick("free", Analysis, only(), nil); ok {
		t.Error("picked a model without any key")
	}
	if _, problem := s.Find("free", Caller, "openai", "gpt-4.1"); !strings.Contains(problem, "free plan's caller models are anthropic/claude-sonnet-5-5, openai/gpt-4.1-mini") {
		t.Errorf("problem = %q", problem)
	}
}

func TestSeparation(t *testing.T) {
	s := Default(true)
	gptOSS := Model{Family: "groq", Model: "openai/gpt-oss-120b"}
	for sep, want := range map[string][3]bool{
		// same model, same maker (gpt-4.1-mini vs gpt-4.1), same maker on groq (gpt-4.1-mini vs gpt-oss)
		SeparateNone:  {true, true, true},
		SeparateModel: {false, true, true},
		SeparateMaker: {false, false, false},
	} {
		s.Separation = sep
		got := [3]bool{s.Apart(openai41, openai41) == nil, s.Apart(openaiMini, openai41) == nil, s.Apart(openaiMini, gptOSS) == nil}
		if got != want {
			t.Errorf("%s: %v, want %v", sep, got, want)
		}
	}
	if s.Apart(openaiMini, sonnet) != nil {
		t.Error("openai and anthropic are apart under maker")
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) string {
		p := filepath.Join(dir, "models.json")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	s, err := Load(write(`{"separation":"model","plans":{"premium":{
		"caller":[{"family":"openai","model":"gpt-4.1"}],
		"validator":[{"family":"anthropic","model":"claude-sonnet-5-5"}],
		"analysis":[{"family":"openai","model":"gpt-4.1"}]}}}`), false)
	if err != nil {
		t.Fatal(err)
	}
	if s.Separation != SeparateModel || s.Offered("premium", Validator)[0].Model != "claude-sonnet-5-5" || s.Offered("free", Validator)[0] != sonnet {
		t.Errorf("loaded: %+v", s)
	}
	for body, want := range map[string]string{
		`{"separation":"loose"}`:          "separation must be",
		`{"plans":{"pro":{"caller":[]}}}`: "no caller models",
		`{"plans":{"pro":{"caller":[{"family":"mistral","model":"m"}],"validator":[{"family":"openai","model":"x"}],"analysis":[{"family":"openai","model":"x"}]}}}`: "not a family/model",
		`{"plan":{}}`: "unknown field",
	} {
		if _, err := Load(write(body), false); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", body, err, want)
		}
	}
	if _, err := Load(filepath.Join(dir, "missing.json"), false); err == nil {
		t.Error("missing file loads")
	}
	if s, err := Load("", false); err != nil || s.Separation != SeparateNone {
		t.Errorf("no file: %v %v", s, err)
	}
}

func TestCostMicroUSD(t *testing.T) {
	s := Default(false)
	// 1M in and 0.5M out of gpt-4.1-mini: $0.40 + $0.80.
	if got := s.CostMicroUSD("openai", "gpt-4.1-mini", 1_000_000, 500_000); got != 1_200_000 {
		t.Errorf("mini = %d", got)
	}
	// Unpriced: the dearest listed price ($2 in, $10 out).
	if got := s.CostMicroUSD("gemini", "gemini-3.8-flash", 1000, 1000); got != 12_000 {
		t.Errorf("unpriced = %d", got)
	}
	if got := s.CostMicroUSD("openai", "gpt-4.1", 1, 0); got != 2 {
		t.Errorf("rounding = %d", got)
	}
}
