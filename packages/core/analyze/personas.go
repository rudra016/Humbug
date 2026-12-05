package analyze

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/rudra016/humbug/packages/core/llm"
)

// Persona is a generated persona: who the simulated user is (Brief, which
// the caller model plays), what a good bot does for them (Expected, which
// only the validators see) and the words they don't know.
type Persona struct {
	Face         int      `json:"face"` // the preset's face (Library)
	Archetype    string   `json:"archetype"`
	Name         string   `json:"name"`
	Brief        string   `json:"brief"`
	Expected     string   `json:"expected"`
	UnknownTerms []string `json:"unknown_terms"`
}

// Look is how a persona's face reads (its gender and age range), so the
// generated name, age and pronouns fit the face it will be shown with.
type Look struct {
	Gender         string // "female", "male" or "neutral"
	AgeMin, AgeMax int
}

// who says how the face reads, for the generator.
func (l Look) who() string {
	switch l.Gender {
	case "male":
		return "a man (he/him)"
	case "female":
		return "a woman (she/her)"
	}
	return "gender not shown (they/them)"
}

// Limits a generated persona must fit (the persona API's own limits).
const (
	maxPersonaName = 60
	maxBriefRunes  = 8000
	maxTerms       = 50
	maxTermRunes   = 60
)

// ErrNoPersonas: the generator returned nothing usable.
var ErrNoPersonas = errors.New("analyze: no usable personas came back")

// Dropped is a generated persona that was thrown away, and why.
type Dropped struct {
	Archetype, Name, Why string
}

// Personas writes the brief, the expected behaviour and the unknown terms for
// each preset, for this bot. The preset fixes the name, age, gender and face
// (pick them with PickPresets(PersonaArchetypes(prof), projectID)). Personas that fail the safety check
// are dropped and reported, not repaired.
func Personas(ctx context.Context, m llm.Model, prof *Profile, in Input, presets []Preset) ([]Persona, []Dropped, llm.Usage, error) {
	var usage llm.Usage
	if prof == nil {
		return nil, nil, usage, errors.New("analyze: personas need a profile")
	}
	if len(presets) == 0 {
		return nil, nil, usage, errors.New("analyze: no presets to write")
	}
	resp, err := m.Complete(ctx, []llm.Message{{Role: llm.User, Content: personasInput(prof, in, presets)}},
		llm.Options{System: personasSystem, Schema: personasSchema(presets)})
	if err != nil {
		return nil, nil, usage, fmt.Errorf("analyze: %w", err)
	}
	usage = resp.Usage
	var out struct {
		Personas []Persona `json:"personas"`
	}
	if err := resp.JSON(&out); err != nil {
		return nil, nil, usage, fmt.Errorf("analyze: %w", err)
	}

	known := knownText(prof, in)
	var kept []Persona
	var dropped []Dropped
	seen := map[int]bool{}
	for _, p := range out.Personas {
		i := slices.IndexFunc(presets, func(pr Preset) bool { return pr.Face == p.Face })
		why := ""
		if i < 0 {
			dropped = append(dropped, Dropped{Name: fmt.Sprintf("face %d", p.Face), Why: "not asked for"})
			continue
		}
		pr := presets[i]
		p.Archetype, p.Name = pr.Archetype, pr.Name
		p = cleanPersona(p)
		switch {
		case seen[p.Face]:
			why = "written twice"
		case p.Brief == "":
			why = "no brief"
		case !strings.Contains(p.Brief, strings.Fields(pr.Name)[0]):
			why = "the brief doesn't use the persona's name"
		default:
			why = unsafeText(p.Brief+"\n"+p.Expected, known)
		}
		if why != "" {
			dropped = append(dropped, Dropped{Archetype: p.Archetype, Name: p.Name, Why: why})
			continue
		}
		seen[p.Face] = true
		kept = append(kept, p)
	}
	if len(kept) == 0 {
		return nil, dropped, usage, ErrNoPersonas
	}
	return kept, dropped, usage, nil
}

// PersonaArchetypes is the profile's archetypes, cooperative and
// non_technical always among them, at most 8.
func PersonaArchetypes(prof *Profile) []string {
	var out []string
	for _, a := range prof.Archetypes {
		if slices.Contains(Archetypes, a.Archetype) && !slices.Contains(out, a.Archetype) {
			out = append(out, a.Archetype)
		}
	}
	for _, must := range []string{"non_technical", "cooperative"} {
		if !slices.Contains(out, must) {
			out = append([]string{must}, out...)
		}
	}
	if len(out) < 5 {
		for _, a := range []string{"impatient", "vague_reference", "cant_do", "adversarial"} {
			if len(out) < 5 && !slices.Contains(out, a) {
				out = append(out, a)
			}
		}
	}
	if len(out) > 8 {
		out = out[:8]
	}
	return out
}

func cleanPersona(p Persona) Persona {
	p.Archetype = strings.TrimSpace(p.Archetype)
	p.Name = cut(strings.TrimSpace(p.Name), maxPersonaName)
	p.Brief = cut(strings.TrimSpace(p.Brief), maxBriefRunes)
	p.Expected = cut(strings.TrimSpace(p.Expected), maxBriefRunes)
	var terms []string
	for _, t := range p.UnknownTerms {
		t = strings.TrimSpace(t)
		if t == "" || utf8.RuneCountInString(t) > maxTermRunes || slices.Contains(terms, t) {
			continue
		}
		terms = append(terms, t)
	}
	if len(terms) > maxTerms {
		terms = terms[:maxTerms]
	}
	if terms == nil {
		terms = []string{}
	}
	p.UnknownTerms = terms
	return p
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

var (
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+\.)+[A-Za-z]{2,}`)
	// Nine or more digits, allowing spaces, dots and dashes between them:
	// phone, card and account numbers.
	longNumberRe = regexp.MustCompile(`\d(?:[ .-]?\d){8,}`)
	testEmail    = regexp.MustCompile(`(?i)@(?:[a-z0-9-]+\.)*(?:example\.(?:com|org|net)|test|invalid)$`)
)

// knownText is what the bot or its owner already published: the profile and
// the owner's notes. Its numbers and addresses (a support line, a help
// address) may appear in briefs.
func knownText(prof *Profile, in Input) string {
	parts := []string{in.Context, prof.Summary, prof.Purpose, prof.Handoff}
	parts = append(parts, prof.Facts...)
	parts = append(parts, prof.Limits...)
	for _, a := range prof.Actions {
		parts = append(parts, a.Description)
	}
	return strings.Join(parts, "\n")
}

func digitsOf(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

// unsafeText is the generated-brief safety check (plan.md 6): no real-looking
// email addresses or long numbers. Test data uses example.com addresses and
// numbers with a TEST- prefix, or all zeros; the bot's own published ones
// (in known) are allowed.
func unsafeText(s, known string) string {
	knownDigits := map[string]bool{}
	for _, n := range longNumberRe.FindAllString(known, -1) {
		knownDigits[digitsOf(n)] = true
	}
	lowerKnown := strings.ToLower(known)
	for _, e := range emailRe.FindAllString(s, -1) {
		if !testEmail.MatchString(e) && !strings.Contains(lowerKnown, strings.ToLower(e)) {
			return fmt.Sprintf("contains an email address that isn't test data (%s)", e)
		}
	}
	for _, n := range longNumberRe.FindAllString(s, -1) {
		if digits := digitsOf(n); strings.Trim(digits, "0") != "" && !knownDigits[digits] {
			return fmt.Sprintf("contains a long number that could be real (%s)", n)
		}
	}
	return ""
}
