package analyze

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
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
	presets := PickPresets([]string{"cooperative", "non_technical", "impatient", "vague_reference", "cant_do"}, "")
	byFace := map[int]Preset{}
	for _, p := range presets {
		byFace[p.Face] = p
	}
	coop, nontech, impatient, vague, cantdo := presets[0], presets[1], presets[2], presets[3], presets[4]
	answer := fmt.Sprintf(`{"personas":[
	 {"face":%d,"brief":"You are %s, %d. Your order is TEST-1001. Your first message, exactly: \"Where's my kettle?\"","expected":"Checks the order. Phone support is 0800 555 0199.","unknown_terms":[]},
	 {"face":%d,"brief":"You are %s, %d. Your email is sam.test@example.com, phone 0000 000000.","expected":"Plain words.","unknown_terms":["portal"," ","portal","verification code"]},
	 {"face":%d,"brief":"You are a second cooperative %s.","expected":"","unknown_terms":[]},
	 {"face":99,"brief":"You are Merlin.","expected":"","unknown_terms":[]},
	 {"face":%d,"brief":"You are %s. Your card is 4111 1111 1111 1111.","expected":"","unknown_terms":[]},
	 {"face":%d,"brief":"You are %s. Email dennis.real@gmail.com.","expected":"","unknown_terms":[]},
	 {"face":%d,"brief":"You are somebody else.","expected":"","unknown_terms":[]}
	]}`, coop.Face, coop.Name, coop.Age, nontech.Face, nontech.Name, nontech.Age, coop.Face, coop.Name,
		impatient.Face, impatient.Name, vague.Face, vague.Name, cantdo.Face)
	w := &writer{answer: answer}
	got, dropped, usage, err := Personas(context.Background(), w, testProfile(t), Input{Name: "Kettle Co support", Context: "Returns: 14 days."}, presets)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != coop.Name || got[0].Archetype != "cooperative" || got[0].Face != coop.Face ||
		got[1].Archetype != "non_technical" || !slices.Equal(got[1].UnknownTerms, []string{"portal", "verification code"}) || got[0].UnknownTerms == nil {
		t.Fatalf("kept: %+v", got)
	}
	why := map[string]string{}
	for _, d := range dropped {
		why[d.Archetype+"/"+d.Name] = d.Why
	}
	if len(dropped) != 5 || why["cooperative/"+coop.Name] != "written twice" || why["/face 99"] != "not asked for" ||
		!strings.Contains(why["impatient/"+impatient.Name], "long number") || !strings.Contains(why["vague_reference/"+vague.Name], "email") ||
		why["cant_do/"+cantdo.Name] != "the brief doesn't use the persona's name" {
		t.Errorf("dropped: %+v", dropped)
	}
	if usage.OutputTokens != 900 {
		t.Errorf("usage %+v", usage)
	}
	// The input names the profile and each person to write, with their face.
	for _, want := range []string{"## The owner's notes (confirmed)\n\nReturns: 14 days.", "## Bot profile", "reship order", "Risks worth testing",
		fmt.Sprintf("- face %d: %s, %d, ", coop.Face, coop.Name, coop.Age), "Archetype non_technical:", "For this bot: portal"} {
		if !strings.Contains(w.input, want) {
			t.Errorf("input lacks %q:\n%s", want, w.input)
		}
	}
	if !strings.Contains(w.system, "TEST-1001") || !strings.Contains(w.system, "never from how they look") {
		t.Error("system prompt lost a rule")
	}

	w.answer = `{"personas":[{"face":99,"brief":"x","expected":"","unknown_terms":[]}]}`
	if _, _, _, err := Personas(context.Background(), w, testProfile(t), Input{}, presets); err != ErrNoPersonas {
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

// The library has two presets per archetype, names fitting their faces, and
// agrees with packages/faces/src/catalog.ts.
func TestLibrary(t *testing.T) {
	if len(Library) != 26 {
		t.Fatalf("%d presets", len(Library))
	}
	count := map[string]int{}
	names := map[string]bool{}
	for i, p := range Library {
		count[p.Archetype]++
		if p.Face != i+1 || p.Age < p.AgeMin || p.Age > p.AgeMax || names[p.Name] || !slices.Contains(Archetypes, p.Archetype) {
			t.Errorf("preset %+v", p)
		}
		names[p.Name] = true
	}
	for _, a := range Archetypes {
		if count[a] != 2 {
			t.Errorf("%s has %d presets", a, count[a])
		}
	}
	catalog, err := os.ReadFile("../../faces/src/catalog.ts")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`f\((\d+), "(\w+)", "(\w+)", (\d+), (\d+),`)
	rows := re.FindAllStringSubmatch(string(catalog), -1)
	if len(rows) != len(Library) {
		t.Fatalf("catalog.ts has %d faces", len(rows))
	}
	for _, r := range rows {
		face, _ := strconv.Atoi(r[1])
		p, ok := PresetByFace(face)
		if !ok || p.Archetype != r[2] || p.Gender != r[3] || fmt.Sprint(p.AgeMin) != r[4] || fmt.Sprint(p.AgeMax) != r[5] {
			t.Errorf("face %d: catalog %v, library %+v", face, r[1:], p)
		}
	}
	// Seeds pick different people, one per archetype.
	a := PickPresets([]string{"cooperative", "impatient"}, "x")
	if len(a) != 2 || a[0].Archetype != "cooperative" || a[1].Archetype != "impatient" || a[0].Gender == a[1].Gender {
		t.Errorf("pick: %+v", a)
	}
}
