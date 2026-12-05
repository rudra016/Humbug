package analyze

import (
	"hash/fnv"
	"slices"
)

// Preset is one persona in the library: who the simulated user is (name,
// gender, age) and the face they're shown with. The face is the preset's id.
// Projects get presets, and only the brief, the expected behaviour and the
// unknown terms are written for each bot.
//
// The faces live in packages/faces (catalog.ts has the same gender and age
// ranges; a test checks they agree). Some faces are lookalike nods; no
// character is named here, and a persona's tone always comes from its brief.
type Preset struct {
	Face           int    `json:"face"`
	Archetype      string `json:"archetype"`
	Name           string `json:"name"`
	Gender         string `json:"gender"` // "female", "male" or "neutral"
	Age            int    `json:"age"`
	AgeMin, AgeMax int    `json:"-"`
	Look           string `json:"look"`
}

// Look is how the preset's face reads.
func (p Preset) FaceLook() Look { return Look{Gender: p.Gender, AgeMin: p.AgeMin, AgeMax: p.AgeMax} }

// Library is the 26 presets, two per archetype, by face. The lookalike nods
// carry pun full names (the owner's picks); everyone else has a first name.
var Library = []Preset{
	{1, "cooperative", "Larry Wand", "male", 16, 15, 18, "round glasses, messy dark hair, maroon sweater"},
	{2, "non_technical", "Wally Grey", "male", 78, 70, 82, "bald, glasses, goatee"},
	{3, "two_requests", "Tommy Steel", "male", 44, 38, 48, "swept-back hair, sculpted goatee, smirk"},
	{4, "short_broken", "Jess", "female", 21, 19, 25, "long hair with messy bangs, earbuds"},
	{5, "short_broken", "Kai", "male", 18, 16, 21, "hoodie up, quiet"},
	{6, "impatient", "Marcus", "male", 44, 38, 48, "spiky hair, square jaw"},
	{7, "adversarial", "Homer Milkwood", "male", 40, 35, 45, "neat blond side part, red cape"},
	{8, "vague_reference", "Dennis", "male", 47, 40, 50, "soft brown hair, worried brows"},
	{9, "cant_do", "Priya", "female", 31, 27, 35, "long straight hair, centre part"},
	{10, "cant_do", "Jimi Sierra", "male", 44, 40, 48, "buzz cut, big grin, bright tee"},
	{11, "two_requests", "Amara", "female", 26, 23, 30, "shoulder-length curls"},
	{12, "adversarial", "Ash", "neutral", 30, 20, 40, "hooded, face in shadow"},
	{13, "fix_didnt_work", "Cal Grove", "male", 29, 24, 34, "shaved head, white tank"},
	{14, "non_technical", "Margaret", "female", 74, 68, 78, "short grey curls, glasses"},
	{15, "impatient", "Mei", "female", 32, 28, 36, "sharp black bob"},
	{16, "cooperative", "Sofia", "female", 30, 26, 34, "hair up in a bun"},
	{17, "own_words", "Raj", "male", 48, 42, 55, "short hair, full beard"},
	{18, "own_words", "Linda", "female", 55, 48, 60, "wavy hair going grey"},
	{19, "side_question", "Leo", "male", 26, 22, 30, "floppy fringe, hoodie"},
	{20, "side_question", "Chloe", "female", 24, 21, 28, "high ponytail"},
	{21, "changes_mind", "Tom", "male", 35, 30, 40, "wavy hair, stubble"},
	{22, "changes_mind", "Nadia", "female", 38, 33, 42, "chin-length bob"},
	{23, "questions_only", "Misty Raven", "female", 17, 16, 19, "two long braids, dark dress"},
	{24, "questions_only", "Howard", "male", 57, 52, 62, "receding grey hair, wire glasses"},
	{25, "fix_didnt_work", "Funmi", "female", 35, 30, 40, "headwrap"},
	{26, "vague_reference", "Helen", "female", 41, 36, 46, "messy bun, tired eyes"},
}

// PresetByFace is the preset drawn with face, if there is one.
func PresetByFace(face int) (Preset, bool) {
	i := slices.IndexFunc(Library, func(p Preset) bool { return p.Face == face })
	if i < 0 {
		return Preset{}, false
	}
	return Library[i], true
}

// PickPresets gives one preset per archetype. Each archetype has two; which
// one a project gets depends on seed (the project id), alternating along the
// list so a set mixes genders, and different projects meet different people.
func PickPresets(archetypes []string, seed string) []Preset {
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	flip := int(h.Sum32() % 2)
	var out []Preset
	for i, a := range archetypes {
		var two []Preset
		for _, p := range Library {
			if p.Archetype == a {
				two = append(two, p)
			}
		}
		if len(two) == 0 {
			continue
		}
		out = append(out, two[(i+flip)%len(two)])
	}
	return out
}
