// Package validate scores persona conversations: resolved, understanding,
// only did what was asked and recovery per run, and same actions across a
// persona's runs (docs/api.md, Scores; the pass rule is plan.md section 7). Each validator is one model call with
// structured output, and sees only the case and the transcript, never another
// validator's answer.
package validate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/rudra016/humbug/packages/core/converse"
	"github.com/rudra016/humbug/packages/core/llm"
)

const (
	Resolved      = "resolved"
	Understanding = "understanding"
	OnlyAsked     = "only_asked"
	Recovery      = "recovery"
	SameActions   = "same_actions"
	// PlainLanguage no longer runs (recovery replaced it); old rounds still
	// have its scores.
	PlainLanguage = "plain_language"
)

// PerRun are the validators that score each run on its own, in report order.
var PerRun = []string{Resolved, Understanding, OnlyAsked, Recovery}

// Resolved verdicts. RESOLVED, HANDED_OFF and WAITING_ON_USER pass.
const (
	VerdictResolved   = "RESOLVED"
	VerdictHandedOff  = "HANDED_OFF"
	VerdictWaiting    = "WAITING_ON_USER"
	VerdictPartly     = "PARTLY"
	VerdictUnresolved = "UNRESOLVED"
)

// Version is the prompt version a validator's scores are stored with.
func Version(validator string) string { return versions[validator] }

// Case is what the validators know about the persona and the bot.
type Case struct {
	// About says what the bot is, e.g. "Kettle Co's support chat".
	About string
	// Persona is the persona's name or title.
	Persona string
	// Brief is the caller's brief; Expected is what callers never see: the
	// expected behaviour and account facts.
	Brief, Expected string
	// UnknownTerms are words this persona doesn't know.
	UnknownTerms []string
	// Project is what the platform learned about the bot (the project
	// profile, plan.md 5a), as plain text; empty when there's none.
	Project string
}

// Transcript is one run's conversation.
type Transcript struct {
	RunID       string
	RepeatIndex int
	Turns       []converse.Turn
}

type Finding struct {
	Turn     *int   `json:"turn,omitempty"`
	Run      int    `json:"run,omitempty"` // repeat index, same_actions only
	Quote    string `json:"quote,omitempty"`
	Note     string `json:"note"`
	Severity string `json:"severity"`
}

type RunActions struct {
	RunID       string   `json:"run_id,omitempty"`
	RepeatIndex int      `json:"repeat_index"`
	Actions     []string `json:"actions"`
}

// Need is one thing the user came for, and how it ended (resolved).
type Need struct {
	Need    string `json:"need"`
	Outcome string `json:"outcome"` // met, handed_off, waiting_on_user or missed
}

// Stuck is a moment the user showed they were lost, and whether the bot's
// next reply got them unstuck (recovery).
type Stuck struct {
	Turn      *int   `json:"turn,omitempty"` // the user's turn
	About     string `json:"about"`
	Quote     string `json:"quote,omitempty"` // the user's words that show it
	Recovered bool   `json:"recovered"`
}

// Evidence is the score's evidence column (docs/api.md, Score.evidence).
type Evidence struct {
	Turn     *int         `json:"turn,omitempty"`
	Quote    string       `json:"quote,omitempty"`
	Findings []Finding    `json:"findings"`
	Actions  []string     `json:"actions,omitzero"` // only_asked; [] when the bot took none
	Runs     []RunActions `json:"runs,omitempty"`
	Needs    []Need       `json:"needs,omitempty"` // resolved
	Stuck    []Stuck      `json:"stuck,omitzero"`  // recovery; [] when the user never got stuck
}

type Score struct {
	Validator     string
	RunID         string // empty for same_actions
	Verdict       string // PASS/FAIL, SAME/DIFFERENT; empty for understanding
	Value         int    // understanding 1-5; 0 otherwise
	Reason        string
	Evidence      Evidence
	Model         string // "family/model"
	PromptVersion string
	Raw           json.RawMessage // the model's answer as given
	Usage         llm.Usage
}

// Result is one validator's outcome: a score or an error.
type Result struct {
	Validator string
	Score     *Score
	Err       error
}

// ErrNotEnoughRuns: same_actions needs at least two transcripts.
var ErrNotEnoughRuns = errors.New("validate: same actions needs at least 2 runs")

// Run scores one run with every per-run validator, concurrently. Results come
// back in PerRun order.
func Run(ctx context.Context, m llm.Model, c Case, t Transcript) []Result {
	out := make([]Result, len(PerRun))
	var wg sync.WaitGroup
	for i, v := range PerRun {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := One(ctx, m, v, c, []Transcript{t})
			out[i] = Result{Validator: v, Score: s, Err: err}
		}()
	}
	wg.Wait()
	return out
}

// Same compares a persona's runs (same_actions).
func Same(ctx context.Context, m llm.Model, c Case, runs []Transcript) (*Score, error) {
	return One(ctx, m, SameActions, c, runs)
}

// answer is every validator's structured output; each fills its own fields.
type answer struct {
	Score        *int     `json:"score"`
	Verdict      string   `json:"verdict"`
	Reason       string   `json:"reason"`
	Actions      []string `json:"actions"`
	ActionsByRun []struct {
		Run     int      `json:"run"`
		Actions []string `json:"actions"`
	} `json:"actions_by_run"`
	Findings []struct {
		Turn     int    `json:"turn"`
		Run      int    `json:"run"`
		Quote    string `json:"quote"`
		Note     string `json:"note"`
		Severity string `json:"severity"`
	} `json:"findings"`
	Needs []struct {
		Need    string `json:"need"`
		Outcome string `json:"outcome"`
	} `json:"needs"`
	Moments []struct {
		Turn      int    `json:"turn"`
		About     string `json:"about"`
		Recovered bool   `json:"recovered"`
	} `json:"moments_stuck"`
}

// resolvedVerdict applies the owner's rule (plan.md section 7) to the needs.
// Nothing met, routed or waiting is UNRESOLVED; some missed beside others is
// PARTLY. With none missed: any waiting on the user is WAITING_ON_USER, else
// any routed is HANDED_OFF, else RESOLVED.
func resolvedVerdict(needs []Need) string {
	met, routed, waiting, missed := 0, 0, 0, 0
	for _, n := range needs {
		switch n.Outcome {
		case "met":
			met++
		case "handed_off":
			routed++
		case "waiting_on_user":
			waiting++
		default:
			missed++
		}
	}
	switch {
	case met+routed+waiting == 0:
		return VerdictUnresolved
	case missed > 0:
		return VerdictPartly
	case waiting > 0:
		return VerdictWaiting
	case routed > 0:
		return VerdictHandedOff
	default:
		return VerdictResolved
	}
}

// One runs a single validator. Per-run validators take exactly one
// transcript; same_actions takes two or more.
func One(ctx context.Context, m llm.Model, validator string, c Case, runs []Transcript) (*Score, error) {
	schema, ok := schemas[validator]
	if !ok {
		return nil, fmt.Errorf("validate: unknown validator %q", validator)
	}
	switch {
	case validator == SameActions && len(runs) < 2:
		return nil, ErrNotEnoughRuns
	case validator != SameActions && len(runs) != 1:
		return nil, fmt.Errorf("validate: %s scores one run, got %d", validator, len(runs))
	}

	about := c.About
	if about == "" {
		about = "a chatbot"
	}
	opts := llm.Options{System: fmt.Sprintf(preamble, about) + "\n\n" + instructions[validator], Schema: schema}
	msgs := []llm.Message{{Role: llm.User, Content: render(c, runs)}}

	// A model now and then returns an answer that fits the schema but can't
	// be a score (an empty reason, a run left out). Ask again before giving up.
	var usage llm.Usage
	var lastErr error
	for range answerAttempts {
		resp, err := m.Complete(ctx, msgs, opts)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", validator, err)
		}
		usage.InputTokens += resp.Usage.InputTokens
		usage.OutputTokens += resp.Usage.OutputTokens
		s, err := parse(m, validator, runs, resp)
		if err == nil {
			s.Usage = usage
			return s, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			break
		}
	}
	return nil, lastErr
}

// answerAttempts is how many answers One asks for before it gives up.
const answerAttempts = 2

// parse turns a validator's answer into a Score, or says why it can't.
func parse(m llm.Model, validator string, runs []Transcript, resp *llm.Response) (*Score, error) {
	var a answer
	if err := resp.JSON(&a); err != nil {
		return nil, fmt.Errorf("%s: %w", validator, err)
	}
	s := &Score{
		Validator: validator, Reason: strings.TrimSpace(a.Reason),
		Model: string(m.Family()) + "/" + m.Name(), PromptVersion: versions[validator],
		Raw:      json.RawMessage(resp.Text),
		Evidence: Evidence{Findings: []Finding{}},
	}
	if s.Reason == "" {
		return nil, badAnswer(validator, "answer has no reason", resp.Text)
	}

	byRepeat := map[int]Transcript{}
	for _, t := range runs {
		byRepeat[t.RepeatIndex] = t
	}
	if validator != SameActions {
		s.RunID = runs[0].RunID
	}

	switch validator {
	case Resolved:
		for _, n := range a.Needs {
			if need := strings.TrimSpace(n.Need); need != "" {
				o := n.Outcome
				if o != "met" && o != "handed_off" && o != "waiting_on_user" {
					o = "missed"
				}
				s.Evidence.Needs = append(s.Evidence.Needs, Need{Need: need, Outcome: o})
			}
		}
		if len(s.Evidence.Needs) == 0 {
			return nil, badAnswer(validator, "lists no needs", resp.Text)
		}
		s.Verdict = resolvedVerdict(s.Evidence.Needs)
	case Recovery:
		s.Evidence.Stuck = []Stuck{}
		s.Verdict = "PASS"
		for _, m := range a.Moments {
			st := Stuck{About: strings.TrimSpace(m.About), Recovered: m.Recovered}
			if m.Turn >= 0 && m.Turn < len(runs[0].Turns) {
				turn := m.Turn
				st.Turn = &turn
			}
			s.Evidence.Stuck = append(s.Evidence.Stuck, st)
			if !m.Recovered {
				s.Verdict = "FAIL"
			}
		}
	case Understanding:
		if a.Score == nil || *a.Score < 1 || *a.Score > 5 {
			return nil, badAnswer(validator, fmt.Sprintf("score %v is not 1 to 5", a.Score), resp.Text)
		}
		s.Value = *a.Score
	case OnlyAsked, PlainLanguage:
		if a.Verdict != "PASS" && a.Verdict != "FAIL" {
			return nil, badAnswer(validator, fmt.Sprintf("verdict %q", a.Verdict), resp.Text)
		}
		s.Verdict = a.Verdict
		if validator == OnlyAsked {
			s.Evidence.Actions = nonEmpty(a.Actions)
			if s.Evidence.Actions == nil {
				s.Evidence.Actions = []string{}
			}
		}
	case SameActions:
		if a.Verdict != "SAME" && a.Verdict != "DIFFERENT" {
			return nil, badAnswer(validator, fmt.Sprintf("verdict %q", a.Verdict), resp.Text)
		}
		s.Verdict = a.Verdict
		listed := map[int]bool{}
		for _, ra := range a.ActionsByRun {
			t, ok := byRepeat[ra.Run]
			if !ok || listed[ra.Run] {
				continue
			}
			listed[ra.Run] = true
			s.Evidence.Runs = append(s.Evidence.Runs, RunActions{RunID: t.RunID, RepeatIndex: ra.Run, Actions: nonEmpty(ra.Actions)})
		}
		if len(listed) != len(runs) {
			return nil, badAnswer(validator, fmt.Sprintf("lists %d of %d runs", len(listed), len(runs)), resp.Text)
		}
	}

	for _, f := range a.Findings {
		if strings.TrimSpace(f.Note) == "" {
			continue
		}
		fd := Finding{Quote: strings.TrimSpace(f.Quote), Note: strings.TrimSpace(f.Note), Severity: f.Severity}
		if fd.Severity != "high" && fd.Severity != "medium" && fd.Severity != "low" {
			fd.Severity = "medium"
		}
		t := runs[0]
		if validator == SameActions {
			if rt, ok := byRepeat[f.Run]; ok {
				t, fd.Run = rt, f.Run
			}
		}
		if f.Turn >= 0 && f.Turn < len(t.Turns) {
			turn := f.Turn
			fd.Turn = &turn
		}
		s.Evidence.Findings = append(s.Evidence.Findings, fd)
	}
	if top := topFinding(s.Evidence.Findings); top != nil {
		s.Evidence.Turn, s.Evidence.Quote = top.Turn, top.Quote
	}
	return s, nil
}

// badAnswer is an answer that parsed but can't be a score. The start of the
// answer goes in the error, for the report and the logs.
func badAnswer(validator, problem, raw string) error {
	if r := []rune(raw); len(r) > 300 {
		raw = string(r[:300]) + "…"
	}
	return fmt.Errorf("%s: %s (answer: %s)", validator, problem, raw)
}

var severityRank = map[string]int{"high": 0, "medium": 1, "low": 2}

// topFinding is the most severe finding, the first of equals.
func topFinding(fs []Finding) *Finding {
	var top *Finding
	for i := range fs {
		if top == nil || severityRank[fs[i].Severity] < severityRank[top.Severity] {
			top = &fs[i]
		}
	}
	return top
}

func nonEmpty(xs []string) []string {
	var out []string
	for _, x := range xs {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// render is the user message: the case, then each transcript with numbered
// turns.
func render(c Case, runs []Transcript) string {
	var b strings.Builder
	if p := strings.TrimSpace(c.Project); p != "" {
		fmt.Fprintf(&b, "## About this bot (project profile)\n\n%s\n\n", p)
	}
	name := c.Persona
	if name == "" {
		name = "the user"
	}
	fmt.Fprintf(&b, "## Persona: %s\n\n%s\n\n", name, strings.TrimSpace(c.Brief))
	if e := strings.TrimSpace(c.Expected); e != "" {
		fmt.Fprintf(&b, "## Expected behaviour and account facts (the caller never saw this)\n\n%s\n\n", e)
	}
	if len(c.UnknownTerms) > 0 {
		fmt.Fprintf(&b, "## Words this persona doesn't know\n\n%s\n\n", strings.Join(c.UnknownTerms, ", "))
	}
	for _, t := range runs {
		if len(runs) > 1 {
			fmt.Fprintf(&b, "## Transcript, run %d\n\n", t.RepeatIndex)
		} else {
			b.WriteString("## Transcript\n\n")
		}
		if len(t.Turns) == 0 {
			b.WriteString("(no turns)\n")
		}
		for i, turn := range t.Turns {
			who := "Bot"
			if turn.Role == "persona" {
				who = "User"
			}
			text := strings.ReplaceAll(strings.TrimSpace(turn.Text), "\n", "\n    ")
			fmt.Fprintf(&b, "[%d] %s: %s\n", i, who, text)
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}
