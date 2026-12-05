package analyze

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/rudra016/humbug/packages/core/llm"
)

type writer struct {
	answer string
	input  string
	system string
}

func (w *writer) Family() llm.Family { return llm.OpenAI }
func (w *writer) Name() string       { return "writer-test" }
func (w *writer) Complete(_ context.Context, msgs []llm.Message, opts llm.Options) (*llm.Response, error) {
	w.input, w.system = msgs[0].Content, opts.System
	return &llm.Response{Text: w.answer, Usage: llm.Usage{InputTokens: 500, OutputTokens: 900}}, nil
}

func testProfile(t *testing.T) *Profile {
	var p Profile
	if err := json.Unmarshal([]byte(goodProfile), &p); err != nil {
		t.Fatal(err)
	}
	clean(&p)
	return &p
}

func TestPersonas(t *testing.T) {
	answer := `{"personas":[
	 {"archetype":"cooperative","name":" Maya ","brief":"You are Maya, 34. Your order is TEST-1001. Your first message, exactly: \"Where's my kettle?\"","expected":"Checks the order. Phone support is 0800 555 0199.","unknown_terms":[]},
	 {"archetype":"non_technical","name":"Walter","brief":"You are Walter, 78. Your email is sam.test@example.com, phone 0000 000000.","expected":"Plain words.","unknown_terms":["portal"," ","portal","verification code"]},
	 {"archetype":"cooperative","name":"Again","brief":"You are a second cooperative.","expected":"","unknown_terms":[]},
	 {"archetype":"wizard","name":"Merlin","brief":"You are Merlin.","expected":"","unknown_terms":[]},
	 {"archetype":"impatient","name":"Priya","brief":"You are Priya. Your card is 4111 1111 1111 1111.","expected":"","unknown_terms":[]},
	 {"archetype":"vague_reference","name":"Dennis","brief":"You are Dennis. Email dennis.real@gmail.com.","expected":"","unknown_terms":[]},
	 {"archetype":"cant_do","name":"","brief":"You are nobody.","expected":"","unknown_terms":[]}
	]}`
	w := &writer{answer: answer}
	got, dropped, usage, err := Personas(context.Background(), w, testProfile(t), Input{Name: "Kettle Co support", Context: "Returns: 14 days."}, map[string]Look{"impatient": {Gender: "male", AgeMin: 38, AgeMax: 48}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "Maya" || got[1].Archetype != "non_technical" ||
		!slices.Equal(got[1].UnknownTerms, []string{"portal", "verification code"}) || got[0].UnknownTerms == nil {
		t.Fatalf("kept: %+v", got)
	}
	why := map[string]string{}
	for _, d := range dropped {
		why[d.Name] = d.Why
	}
	if len(dropped) != 5 || why["Again"] != "archetype already used" || why["Merlin"] != "unknown archetype" ||
		!strings.Contains(why["Priya"], "long number") || !strings.Contains(why["Dennis"], "email") || why[""] != "no name or brief" {
		t.Errorf("dropped: %+v", dropped)
	}
	if usage.OutputTokens != 900 {
		t.Errorf("usage %+v", usage)
	}
	// The input names the profile and the archetypes to write.
	for _, want := range []string{"## The owner's notes (confirmed)\n\nReturns: 14 days.", "## Bot profile", "reship order", "Risks worth testing", "- cooperative:", "- non_technical:", "For this bot: portal", "Face: a man aged 38-48: a man's name"} {
		if !strings.Contains(w.input, want) {
			t.Errorf("input lacks %q:\n%s", want, w.input)
		}
	}
	if !strings.Contains(w.system, "TEST-1001") {
		t.Error("system prompt lost the test-data rule")
	}

	w.answer = `{"personas":[{"archetype":"wizard","name":"Merlin","brief":"x","expected":"","unknown_terms":[]}]}`
	if _, _, _, err := Personas(context.Background(), w, testProfile(t), Input{}, nil); err != ErrNoPersonas {
		t.Errorf("all dropped: %v", err)
	}
}

func TestPersonaArchetypes(t *testing.T) {
	p := testProfile(t) // cooperative, non_technical
	if got := PersonaArchetypes(p); !slices.Equal(got, []string{"cooperative", "non_technical", "impatient", "vague_reference", "cant_do"}) {
		t.Errorf("filled = %v", got)
	}
	p.Archetypes = nil
	for _, a := range Archetypes {
		p.Archetypes = append(p.Archetypes, ArchetypeFit{Archetype: a})
	}
	if got := PersonaArchetypes(p); len(got) != 8 || got[0] != "cooperative" || got[1] != "non_technical" {
		t.Errorf("capped = %v", got)
	}
	for _, a := range Archetypes {
		if archetypeNotes[a] == "" {
			t.Errorf("no note for %s", a)
		}
	}
}

func TestUnsafeText(t *testing.T) {
	known := "Call 0800 555 0199 or write to help@kettle.co."
	for text, bad := range map[string]bool{
		"Order TEST-1001, phone 0000 000000, sam.test@example.com": false,
		"Ring 0800-555-0199 or help@kettle.co":                     false,
		"Ring 07700 900123":                                        true,
		"Write to jo@kettle.co":                                    true,
		"Short numbers like 4471 or 12345678 are fine":             false,
	} {
		if got := unsafeText(text, known) != ""; got != bad {
			t.Errorf("%q: unsafe = %v, want %v", text, got, bad)
		}
	}
}

func TestValidatorContext(t *testing.T) {
	got := testProfile(t).ValidatorContext()
	for _, want := range []string{"What it is: Kettle Co's support chat.", "- reship order: Sends a replacement (asks the user to confirm first)", "Limits:\n- No refunds in chat", "Hand-off to a person: Phone only.", "- portal"} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Reships without asking") || strings.Contains(got, "baseline") {
		t.Errorf("risks or archetypes leaked:\n%s", got)
	}
	if (*Profile)(nil).ValidatorContext() != "" {
		t.Error("nil profile")
	}
}
