package httpapi

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rudra016/humbug/packages/core/analyze"
)

// Each starter persona is its face's library preset: the same name, an age
// in the face's range, and pronouns that fit.
func TestStarterPersonasFitTheirFaces(t *testing.T) {
	age := regexp.MustCompile(`^You are \w+, (\d+),`)
	pronouns := map[string]*regexp.Regexp{
		"male":   regexp.MustCompile(`\b(she|her|hers)\b`),
		"female": regexp.MustCompile(`\b(he|him|his)\b`),
	}
	for _, p := range starterPersonas {
		look, ok := analyze.PresetByFace(p.face)
		if !ok || look.Name != p.name || look.Archetype != p.archetype {
			t.Errorf("%s: face %d is preset %+v", p.name, p.face, look)
			continue
		}
		if m := age.FindStringSubmatch(p.brief); m != nil {
			if n, _ := strconv.Atoi(m[1]); n < look.AgeMin || n > look.AgeMax {
				t.Errorf("%s is %d; face %d reads %d-%d", p.name, n, p.face, look.AgeMin, look.AgeMax)
			}
		}
		if re := pronouns[look.Gender]; re != nil && re.MatchString(strings.ToLower(p.expected)) {
			t.Errorf("%s: expected behaviour's pronouns don't fit a %s face: %q", p.name, look.Gender, p.expected)
		}
	}
}
