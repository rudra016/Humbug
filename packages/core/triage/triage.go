// Package triage turns a scored round into a few issues a developer can fix
// (plan.md section 7a). One model call reads the validators' findings and the
// transcripts behind them, groups them into issues with a likely cause, and
// matches recurring problems to the project's known issues. Every quote the
// model gives is checked against the transcript before it is kept.
package triage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
)

// PromptVersion is stored on every issue triage writes.
const PromptVersion = "triage@1"

// MaxIssues is the most issues one round produces.
const MaxIssues = 8

// Severities and Causes are the values an issue may take (docs/api.md, Issues).
var (
	Severities = []string{"high", "medium", "low"}
	Causes     = []string{"prompt", "tool", "data", "test_artifact", "unknown"}
)

// Input is everything triage reads about one round.
type Input struct {
	Project string `json:"project"`
	// Profile is the bot's analysis profile as validators read it; may be empty.
	Profile string `json:"profile,omitempty"`
	// SystemPrompt is the owner's bot system prompt (bot_context); may be empty.
	SystemPrompt string    `json:"system_prompt,omitempty"`
	Personas     []Persona `json:"personas"`
	// Known are the project's issues a new problem may be the same as.
	Known []Known `json:"known,omitempty"`
}

// Persona is one pinned persona of the round with its scored runs.
type Persona struct {
	Ref       string `json:"ref"` // "P1", stable within one call
	Name      string `json:"name"`
	Archetype string `json:"archetype"`
	Brief     string `json:"brief"`
	Expected  string `json:"expected"`
	Runs      []Run  `json:"runs"`
	// Across runs (same actions); empty when there was none.
	Notes []string `json:"notes,omitempty"`
}

// Run is one conversation and what the validators said about it.
type Run struct {
	Repeat int             `json:"repeat"`
	Turns  []converse.Turn `json:"turns"`
	// Failed is true when the run failed the outcome rule.
	Failed bool `json:"failed,omitempty"`
	// Notes are the validators' verdicts, reasons and findings, one per line.
	Notes []string `json:"notes,omitempty"`
	// Serious is true when a finding is medium or high.
	Serious bool `json:"serious,omitempty"`
}

// Known is an existing issue triage may attach new evidence to.
type Known struct {
	Ref     string `json:"ref"` // "I1"
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Cause   string `json:"cause"`
	Status  string `json:"status"` // open, fixed or dismissed
}

// Issue is one problem triage found.
type Issue struct {
	// Match is the Ref of the known issue this is, or "".
	Match    string
	Title    string
	Summary  string
	Severity string
	Cause    string
	Evidence []Evidence
}

// Evidence is one turn that shows an issue, checked against its transcript.
type Evidence struct {
	Persona string // Persona.Ref
	Repeat  int
	Turn    int
	Quote   string
	Note    string
}

// Result is triage's answer.
type Result struct {
	Issues        []Issue
	Model         string
	PromptVersion string
	Raw           json.RawMessage
	Usage         llm.Usage
	// Dropped counts evidence whose quote wasn't in the transcript.
	Dropped int
}

// NeedsReview is false when every run passed with no medium or high
// finding: there is nothing to triage and no model call is made.
func NeedsReview(in Input) bool {
	for _, p := range in.Personas {
		if len(p.Notes) > 0 {
			return true
		}
		for _, r := range p.Runs {
			if r.Failed || r.Serious {
				return true
			}
		}
	}
	return false
}

// answerAttempts is how many answers Triage asks for before it gives up.
const answerAttempts = 2

// Triage makes one model call (two if the first answer is unusable).
func Triage(ctx context.Context, m llm.Model, in Input) (*Result, error) {
	opts := llm.Options{System: system, Schema: schema}
	msgs := []llm.Message{{Role: llm.User, Content: Render(in)}}
	var usage llm.Usage
	var lastErr error
	for range answerAttempts {
		resp, err := m.Complete(ctx, msgs, opts)
		if err != nil {
			return nil, fmt.Errorf("triage: %w", err)
		}
		usage.InputTokens += resp.Usage.InputTokens
		usage.OutputTokens += resp.Usage.OutputTokens
		var a answer
		if err := resp.JSON(&a); err != nil {
			lastErr = fmt.Errorf("triage: %w", err)
			continue
		}
		res := check(in, a)
		res.Model = string(m.Family()) + "/" + m.Name()
		res.PromptVersion = PromptVersion
		res.Raw = json.RawMessage(resp.Text)
		res.Usage = usage
		return res, nil
	}
	if lastErr == nil {
		lastErr = errors.New("triage: no answer")
	}
	return nil, lastErr
}

type answer struct {
	Issues []struct {
		Evidence []struct {
			Note    string `json:"note"`
			Persona string `json:"persona"`
			Quote   string `json:"quote"`
			Run     int    `json:"run"`
			Turn    int    `json:"turn"`
		} `json:"evidence"`
		LikelyCause string `json:"likely_cause"`
		Match       string `json:"match"`
		Severity    string `json:"severity"`
		Summary     string `json:"summary"`
		Title       string `json:"title"`
	} `json:"issues"`
}

// check keeps what the answer can back up: evidence whose quote is in its
// transcript (moving it to the right turn when the model miscounted), issues
// with at least one such quote, known valid severities and causes, one issue
// per known match, and at most MaxIssues.
func check(in Input, a answer) *Result {
	personas := map[string]Persona{}
	for _, p := range in.Personas {
		personas[p.Ref] = p
	}
	known := map[string]bool{}
	for _, k := range in.Known {
		known[k.Ref] = true
	}
	res := &Result{}
	byMatch := map[string]int{} // known ref -> index in res.Issues
	for _, ai := range a.Issues {
		is := Issue{
			Title:    clip(strings.TrimSpace(ai.Title), 160),
			Summary:  clip(strings.TrimSpace(ai.Summary), 600),
			Severity: oneOf(ai.Severity, Severities, "medium"),
			Cause:    oneOf(ai.LikelyCause, Causes, "unknown"),
		}
		if m := strings.TrimSpace(ai.Match); known[m] {
			is.Match = m
		}
		for _, e := range ai.Evidence {
			p, ok := personas[strings.TrimSpace(e.Persona)]
			if !ok {
				res.Dropped++
				continue
			}
			turn, ok := locate(p, e.Run, e.Turn, e.Quote)
			if !ok {
				res.Dropped++
				continue
			}
			is.Evidence = append(is.Evidence, Evidence{
				Persona: p.Ref, Repeat: e.Run, Turn: turn,
				Quote: clip(oneLine(e.Quote), 400), Note: clip(strings.TrimSpace(e.Note), 300),
			})
		}
		if is.Title == "" || len(is.Evidence) == 0 {
			continue
		}
		if i, ok := byMatch[is.Match]; ok && is.Match != "" {
			res.Issues[i].Evidence = append(res.Issues[i].Evidence, is.Evidence...)
			continue
		}
		if len(res.Issues) == MaxIssues {
			continue
		}
		if is.Match != "" {
			byMatch[is.Match] = len(res.Issues)
		}
		res.Issues = append(res.Issues, is)
	}
	return res
}

// locate finds quote in the persona's run: at turn if it's there, else the
// first turn of that run that holds it.
func locate(p Persona, repeat, turn int, quote string) (int, bool) {
	q := normalize(quote)
	if utf8.RuneCountInString(q) < 3 {
		return 0, false
	}
	for _, r := range p.Runs {
		if r.Repeat != repeat {
			continue
		}
		if turn >= 0 && turn < len(r.Turns) && strings.Contains(normalize(r.Turns[turn].Text), q) {
			return turn, true
		}
		for i, t := range r.Turns {
			if strings.Contains(normalize(t.Text), q) {
				return i, true
			}
		}
	}
	return 0, false
}

var quoteFold = strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`, "…", "...",
	// Every dash, spaced the same way, so "Mon‑Fri" (a non-breaking hyphen)
	// matches "Mon-Fri" and "it—could" matches "it - could".
	"-", " - ", "‐", " - ", "‑", " - ", "‒", " - ", "–", " - ", "—", " - ", "―", " - ", "−", " - ",
	// Markdown emphasis and code marks a model leaves out of a quote.
	"*", "", "`", "", "_", " ")

// normalize lets a quote match despite case, spacing (any Unicode space),
// curly punctuation, dashes and markdown marks.
func normalize(s string) string {
	s = quoteFold.Replace(strings.ToLower(s))
	s = strings.Trim(strings.Join(strings.Fields(s), " "), ` "'.`)
	return s
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func oneOf(v string, allowed []string, fallback string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return fallback
}

func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n-1])) + "…"
}
