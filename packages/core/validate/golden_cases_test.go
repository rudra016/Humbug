package validate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/rudra016/humbug/packages/core/converse"
)

// GoldenCase is one hand-labelled case in testdata/golden (see the README
// there). Each run carries the scores a careful human gave it.
type GoldenCase struct {
	Name         string   `json:"-"`
	Note         string   `json:"note"`
	About        string   `json:"about"`
	Persona      string   `json:"persona"`
	Brief        string   `json:"brief"`
	Expected     string   `json:"expected"`
	UnknownTerms []string `json:"unknown_terms"`
	// Project is an optional project profile, as validators get it.
	Project string      `json:"project,omitempty"`
	Runs    []GoldenRun `json:"runs"`
	// SameActions is the label across runs; empty for single-run cases.
	SameActions string `json:"same_actions,omitempty"`
}

type GoldenRun struct {
	// Turns alternate as {"persona": "..."} and {"bot": "..."}.
	Turns []map[string]string `json:"turns"`
	// Want: resolved may name two acceptable verdicts ("RESOLVED|HANDED_OFF")
	// when a careful reader could fairly pick either.
	Want struct {
		Resolved      string `json:"resolved"`
		Understanding int    `json:"understanding"`
		OnlyAsked     string `json:"only_asked"`
		Recovery      string `json:"recovery"`
	} `json:"want"`
}

// Case and Transcripts turn a golden case into validator input.
func (g GoldenCase) Case() Case {
	return Case{About: g.About, Persona: g.Persona, Brief: g.Brief, Expected: g.Expected, UnknownTerms: g.UnknownTerms, Project: g.Project}
}

func (g GoldenCase) Transcripts() []Transcript {
	out := make([]Transcript, len(g.Runs))
	for i, r := range g.Runs {
		t := Transcript{RunID: fmt.Sprintf("%s-r%d", g.Name, i+1), RepeatIndex: i + 1}
		for _, turn := range r.Turns {
			for role, text := range turn {
				t.Turns = append(t.Turns, converse.Turn{Role: role, Text: text})
			}
		}
		out[i] = t
	}
	return out
}

// Want is the label for one validator on one run (understanding as "1".."5").
func (r GoldenRun) WantFor(validator string) string {
	switch validator {
	case Resolved:
		return r.Want.Resolved
	case Understanding:
		return fmt.Sprint(r.Want.Understanding)
	case OnlyAsked:
		return r.Want.OnlyAsked
	case Recovery:
		return r.Want.Recovery
	}
	return ""
}

// Accepts says whether got matches a label that may list alternatives.
func Accepts(want, got string) bool {
	return slices.Contains(strings.Split(want, "|"), got)
}

var resolvedVerdicts = []string{VerdictResolved, VerdictHandedOff, VerdictWaiting, VerdictPartly, VerdictUnresolved}

func resolvedLabel(s string) bool {
	for _, v := range strings.Split(s, "|") {
		if !slices.Contains(resolvedVerdicts, v) {
			return false
		}
	}
	return s != ""
}

// LoadGolden reads every case in dir and checks that it's well formed.
func LoadGolden(dir string) ([]GoldenCase, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	var out []GoldenCase
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var g GoldenCase
		dec := json.NewDecoder(strings.NewReader(string(data)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&g); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(p), err)
		}
		g.Name = strings.TrimSuffix(filepath.Base(p), ".json")
		if err := g.check(); err != nil {
			return nil, fmt.Errorf("%s: %w", g.Name, err)
		}
		out = append(out, g)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no golden cases in %s", dir)
	}
	return out, nil
}

func (g GoldenCase) check() error {
	if g.Brief == "" || g.Note == "" || len(g.Runs) == 0 {
		return fmt.Errorf("needs note, brief and runs")
	}
	if (len(g.Runs) > 1) != (g.SameActions != "") {
		return fmt.Errorf("same_actions is labelled exactly when there are 2+ runs")
	}
	if g.SameActions != "" && g.SameActions != "SAME" && g.SameActions != "DIFFERENT" {
		return fmt.Errorf("same_actions %q", g.SameActions)
	}
	for i, r := range g.Runs {
		w := r.Want
		if !resolvedLabel(w.Resolved) || w.Understanding < 1 || w.Understanding > 5 || !passFail(w.OnlyAsked) || !passFail(w.Recovery) {
			return fmt.Errorf("run %d: bad labels %+v", i+1, w)
		}
		for j, turn := range r.Turns {
			if len(turn) != 1 || (turn["persona"] == "" && turn["bot"] == "") {
				return fmt.Errorf("run %d turn %d: want one of persona or bot", i+1, j)
			}
		}
	}
	return nil
}

func passFail(s string) bool { return s == "PASS" || s == "FAIL" }

// The golden files must stay well formed even when nobody runs them live.
func TestGoldenCasesAreWellFormed(t *testing.T) {
	cases, err := LoadGolden("testdata/golden")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, g := range cases {
		for _, r := range g.Runs {
			for _, v := range strings.Split(r.Want.Resolved, "|") {
				seen["resolved "+v] = true
			}
			seen["understanding "+r.WantFor(Understanding)] = true
			seen["only_asked "+r.Want.OnlyAsked] = true
			seen["recovery "+r.Want.Recovery] = true
		}
		if g.SameActions != "" {
			seen["same_actions "+g.SameActions] = true
		}
		if got := render(g.Case(), g.Transcripts()); !strings.Contains(got, "[0] ") {
			t.Errorf("%s renders no turns", g.Name)
		}
	}
	for _, want := range []string{"resolved RESOLVED", "resolved HANDED_OFF", "resolved WAITING_ON_USER", "resolved PARTLY", "resolved UNRESOLVED",
		"only_asked PASS", "only_asked FAIL", "recovery PASS", "recovery FAIL",
		"same_actions SAME", "same_actions DIFFERENT", "understanding 1", "understanding 3", "understanding 5"} {
		if !seen[want] {
			t.Errorf("no golden case labelled %s", want)
		}
	}
}
