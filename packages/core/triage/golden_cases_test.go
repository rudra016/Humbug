package triage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// GoldenCase is one hand-labelled round in testdata/golden (see the README
// there): a triage input and the issues a careful reader would file.
type GoldenCase struct {
	Name  string       `json:"-"`
	Note  string       `json:"note"`
	Input Input        `json:"input"`
	Want  []GoldenWant `json:"want"`
	// Allow are issues a model may also file without it counting as extra.
	Allow []GoldenWant `json:"allow,omitempty"`
}

// GoldenWant is one expected issue, found by its evidence.
type GoldenWant struct {
	Key   string `json:"key"`
	About string `json:"about"`
	// Anchors are the turns that show it: "P1/2/3" (persona, run, turn) or
	// "P1/2" (any turn of that run).
	Anchors []string `json:"anchors"`
	// Causes are the acceptable likely causes; empty accepts any (allow only).
	Causes []string `json:"causes,omitempty"`
	// Match is the known issue it is ("I1"), or "" for a new one.
	Match string `json:"match,omitempty"`
	// SplitOK: two issues for this one is fine (a fair reader could split
	// it); three or more is still a split.
	SplitOK bool `json:"split_ok,omitempty"`
}

func loadGolden(t *testing.T) []GoldenCase {
	t.Helper()
	files, err := filepath.Glob("testdata/golden/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no golden cases: %v", err)
	}
	sort.Strings(files)
	out := make([]GoldenCase, 0, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var c GoldenCase
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		c.Name = strings.TrimSuffix(filepath.Base(f), ".json")
		out = append(out, c)
	}
	return out
}

// anchor is a parsed "P1/2/3"; turn -1 means any turn of the run.
type anchor struct {
	persona      string
	repeat, turn int
}

func parseAnchor(s string) (anchor, error) {
	parts := strings.Split(s, "/")
	if len(parts) < 2 || len(parts) > 3 {
		return anchor{}, fmt.Errorf("anchor %q: want P1/2 or P1/2/3", s)
	}
	a := anchor{persona: parts[0], turn: -1}
	var err error
	if a.repeat, err = strconv.Atoi(parts[1]); err != nil {
		return a, fmt.Errorf("anchor %q: %v", s, err)
	}
	if len(parts) == 3 {
		if a.turn, err = strconv.Atoi(parts[2]); err != nil {
			return a, fmt.Errorf("anchor %q: %v", s, err)
		}
	}
	return a, nil
}

func (a anchor) hits(e Evidence) bool {
	return a.persona == e.Persona && a.repeat == e.Repeat && (a.turn < 0 || a.turn == e.Turn)
}

// hitsOf counts the issue's evidence any of w's anchors hit.
func hitsOf(is Issue, w GoldenWant) int {
	n := 0
	for _, e := range is.Evidence {
		for _, s := range w.Anchors {
			if a, err := parseAnchor(s); err == nil && a.hits(e) {
				n++
				break
			}
		}
	}
	return n
}

// GoldenScore is how one triage answer did on one case.
type GoldenScore struct {
	Found, Wanted   int // required issues found
	CauseRight      int // of those found, cause accepted
	MatchRight      int // of those found, match right
	Extra, Split    int // issues that are none of the wanted or allowed; wanted issues filed twice
	Merged          int // issues that clearly cover two wanted issues
	Problems        []string
	AssignedByIssue []string // per issue, the key it was counted as ("" for extra)
}

func (s GoldenScore) Pass() bool {
	return s.Found == s.Wanted && s.CauseRight == s.Found && s.MatchRight == s.Found && s.Extra == 0 && s.Split == 0 && s.Merged == 0
}

// scoreGolden assigns each issue to the wanted (or allowed) issue most of
// its evidence shows, then counts. An issue whose evidence also clearly
// shows a second wanted issue (two or more hits, at least half as many) is a
// merge.
func scoreGolden(c GoldenCase, issues []Issue) GoldenScore {
	s := GoldenScore{Wanted: len(c.Want)}
	all := append(slices.Clone(c.Want), c.Allow...)
	byWant := map[string][]Issue{}
	for _, is := range issues {
		best, second, bestN, secondN := -1, -1, 0, 0
		for i, w := range all {
			n := hitsOf(is, w)
			switch {
			case n > bestN:
				second, secondN = best, bestN
				best, bestN = i, n
			case n > secondN:
				second, secondN = i, n
			}
		}
		if best < 0 {
			s.Extra++
			s.AssignedByIssue = append(s.AssignedByIssue, "")
			s.Problems = append(s.Problems, fmt.Sprintf("extra issue %q", is.Title))
			continue
		}
		w := all[best]
		s.AssignedByIssue = append(s.AssignedByIssue, w.Key)
		byWant[w.Key] = append(byWant[w.Key], is)
		if second >= 0 && second < len(c.Want) && best < len(c.Want) && secondN >= 2 && secondN*2 >= bestN {
			s.Merged++
			s.Problems = append(s.Problems, fmt.Sprintf("%q merges %s and %s", is.Title, w.Key, all[second].Key))
		}
	}
	for i, w := range all {
		got := byWant[w.Key]
		required := i < len(c.Want)
		if len(got) == 0 {
			if required {
				s.Problems = append(s.Problems, fmt.Sprintf("missed %s", w.Key))
			}
			continue
		}
		if (len(got) > 2 || len(got) > 1 && !w.SplitOK) && required {
			s.Split++
			s.Problems = append(s.Problems, fmt.Sprintf("%s filed %d times", w.Key, len(got)))
		}
		first := got[0]
		causeOK := len(w.Causes) == 0 || slices.Contains(w.Causes, first.Cause)
		if !required {
			if !causeOK {
				s.Problems = append(s.Problems, fmt.Sprintf("allowed %s with cause %s, want %s", w.Key, first.Cause, strings.Join(w.Causes, "|")))
				s.Extra++
			}
			continue
		}
		s.Found++
		if causeOK {
			s.CauseRight++
		} else {
			s.Problems = append(s.Problems, fmt.Sprintf("%s cause %s, want %s", w.Key, first.Cause, strings.Join(w.Causes, "|")))
		}
		if first.Match == w.Match {
			s.MatchRight++
		} else {
			s.Problems = append(s.Problems, fmt.Sprintf("%s match %q, want %q", w.Key, first.Match, w.Match))
		}
	}
	return s
}

// TestGoldenCasesWellFormed runs in make check: every case parses, its
// anchors point at real turns, causes and matches are valid.
func TestGoldenCasesWellFormed(t *testing.T) {
	for _, c := range loadGolden(t) {
		if c.Note == "" || len(c.Input.Personas) == 0 {
			t.Errorf("%s: needs a note and personas", c.Name)
		}
		known := map[string]bool{}
		for _, k := range c.Input.Known {
			known[k.Ref] = true
		}
		runs := map[string]map[int]int{} // persona -> repeat -> turns
		for _, p := range c.Input.Personas {
			runs[p.Ref] = map[int]int{}
			for _, r := range p.Runs {
				runs[p.Ref][r.Repeat] = len(r.Turns)
			}
		}
		if !NeedsReview(c.Input) {
			t.Errorf("%s: nothing for triage to review", c.Name)
		}
		keys := map[string]bool{}
		for i, w := range append(slices.Clone(c.Want), c.Allow...) {
			if w.Key == "" || keys[w.Key] || len(w.Anchors) == 0 {
				t.Errorf("%s: issue %d needs a unique key and anchors", c.Name, i)
			}
			keys[w.Key] = true
			if i < len(c.Want) && len(w.Causes) == 0 {
				t.Errorf("%s/%s: a wanted issue needs causes", c.Name, w.Key)
			}
			for _, cause := range w.Causes {
				if !slices.Contains(Causes, cause) {
					t.Errorf("%s/%s: unknown cause %q", c.Name, w.Key, cause)
				}
			}
			if w.Match != "" && !known[w.Match] {
				t.Errorf("%s/%s: match %q isn't a known issue", c.Name, w.Key, w.Match)
			}
			for _, s := range w.Anchors {
				a, err := parseAnchor(s)
				if err != nil {
					t.Errorf("%s/%s: %v", c.Name, w.Key, err)
					continue
				}
				n, ok := runs[a.persona][a.repeat]
				if !ok || a.turn >= n {
					t.Errorf("%s/%s: anchor %s isn't a turn of the case", c.Name, w.Key, s)
				}
			}
		}
	}
}

func TestScoreGolden(t *testing.T) {
	c := GoldenCase{
		Want: []GoldenWant{
			{Key: "a", Anchors: []string{"P1/1/1", "P1/1/3"}, Causes: []string{"prompt"}},
			{Key: "b", Anchors: []string{"P2/1"}, Causes: []string{"tool"}, Match: "I1"},
		},
		Allow: []GoldenWant{{Key: "ok", Anchors: []string{"P3/1/0"}, Causes: []string{"test_artifact"}}},
	}
	ev := func(p string, turn int) Evidence { return Evidence{Persona: p, Repeat: 1, Turn: turn} }
	perfect := []Issue{
		{Title: "A", Cause: "prompt", Evidence: []Evidence{ev("P1", 1), ev("P1", 3)}},
		{Title: "B", Cause: "tool", Match: "I1", Evidence: []Evidence{ev("P2", 5)}},
		{Title: "Allowed", Cause: "test_artifact", Evidence: []Evidence{ev("P3", 0)}},
	}
	if s := scoreGolden(c, perfect); !s.Pass() || s.Found != 2 {
		t.Errorf("perfect: %+v", s)
	}
	bad := []Issue{
		{Title: "A twice", Cause: "data", Evidence: []Evidence{ev("P1", 1)}},
		{Title: "A again", Cause: "prompt", Evidence: []Evidence{ev("P1", 3)}},
		{Title: "Unrelated", Cause: "prompt", Evidence: []Evidence{ev("P4", 0)}},
	}
	s := scoreGolden(c, bad)
	if s.Pass() || s.Found != 1 || s.CauseRight != 0 || s.Split != 1 || s.Extra != 1 {
		t.Errorf("bad: %+v", s)
	}
	merged := []Issue{{Title: "Both", Cause: "prompt", Evidence: []Evidence{ev("P1", 1), ev("P1", 3), ev("P2", 0), ev("P2", 2)}}}
	if s := scoreGolden(c, merged); s.Merged != 1 || s.Found != 1 {
		t.Errorf("merged: %+v", s)
	}
}
