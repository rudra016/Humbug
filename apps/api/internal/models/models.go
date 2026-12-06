// Package models is the model scheme (plan.md 5a): for each plan, which
// models play the personas (caller), grade the bot (validator) and analyse
// it (analysis), best first. The defaults live here; MODELS_FILE can replace
// them without a code change (restart the API to apply).
package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/rudra016/humbug/packages/core/llm"
)

// Role is what a model is used for.
type Role string

const (
	Caller    Role = "caller"
	Validator Role = "validator"
	Analysis  Role = "analysis"
)

// Roles in the order the API lists them.
var Roles = []Role{Caller, Validator, Analysis}

// Model is one offered model. Local models (Groq) are offered only in local
// development, for testing and the demo bot.
type Model struct {
	Family string `json:"family"`
	Model  string `json:"model"`
	Local  bool   `json:"local,omitempty"`
}

func (m Model) String() string { return m.Family + "/" + m.Model }

// Plan is the models a plan offers per role, best first. The first one the
// workspace has a key for is the default.
type Plan struct {
	Caller    []Model `json:"caller"`
	Validator []Model `json:"validator"`
	Analysis  []Model `json:"analysis"`
}

func (p Plan) role(r Role) []Model {
	switch r {
	case Caller:
		return p.Caller
	case Validator:
		return p.Validator
	case Analysis:
		return p.Analysis
	}
	return nil
}

// Separation is how far apart a round's caller and validator must be.
const (
	SeparateNone  = "none"  // anything goes (2026-12-05, until release)
	SeparateModel = "model" // never the same model (the release setting)
	SeparateMaker = "maker" // different model makers (llm.CheckSeparation)
)

// Price is a model's list price in US dollars per million tokens.
type Price struct {
	Input  float64 `json:"input"`
	Output float64 `json:"output"`
}

// Scheme is the whole model policy.
type Scheme struct {
	Separation string          `json:"separation"`
	Plans      map[string]Plan `json:"plans"`
	// Prices by "family/model", for the agent spending cap. A model without
	// one is costed at the dearest listed price.
	Prices map[string]Price `json:"prices,omitempty"`
	// local offers Local models (set by Load from ALLOW_PRIVATE_BOT_URLS).
	local bool
}

var (
	openaiMini = Model{Family: "openai", Model: "gpt-4.1-mini"}
	openai41   = Model{Family: "openai", Model: "gpt-4.1"}
	sonnet     = Model{Family: "anthropic", Model: "claude-sonnet-5-5"}
	geminiLite = Model{Family: "gemini", Model: "gemini-3.5-flash-lite"}
	// Groq, local only. gpt-oss-120b scored 60/61 on the golden set (2026-12-05; Opus, no longer used, 61/61).
	groqCaller = Model{Family: "groq", Model: "openai/gpt-oss-20b", Local: true}
	groqJudge  = Model{Family: "groq", Model: "openai/gpt-oss-120b", Local: true}
	groqQwen   = Model{Family: "groq", Model: "qwen/qwen3.8-27b", Local: true}
)

// Default is the built-in scheme (owner, 2026-12-05): validators are strong
// models (OpenAI gpt-4.1; Premium grades on Claude Sonnet 5.5 when it has an
// Anthropic key), callers run on gpt-4.1-mini, analysis on gpt-4.1-mini
// (gpt-4.1 on Premium). A workspace on a plan the scheme doesn't name gets
// the free plan's models.
func Default(local bool) *Scheme {
	standard := Plan{
		Caller:    []Model{openaiMini, geminiLite, groqCaller},
		Validator: []Model{openai41, groqJudge, groqQwen},
		Analysis:  []Model{openaiMini, groqJudge},
	}
	return &Scheme{
		Separation: SeparateNone,
		Plans: map[string]Plan{
			"free": standard,
			"pro":  standard,
			"premium": {
				Caller:    []Model{openaiMini, openai41, geminiLite, groqCaller},
				Validator: []Model{sonnet, openai41, groqJudge, groqQwen},
				Analysis:  []Model{openai41, openaiMini, groqJudge},
			},
		},
		Prices: defaultPrices(),
		local:  local,
	}
}

// defaultPrices are list prices (USD per million tokens) as published on
// 2026-12-06; MODELS_FILE can replace any of them.
func defaultPrices() map[string]Price {
	return map[string]Price{
		"openai/gpt-4.1-mini":          {Input: 0.40, Output: 1.60},
		"openai/gpt-4.1":               {Input: 2.00, Output: 8.00},
		"anthropic/claude-sonnet-5-5":  {Input: 2.00, Output: 10.00},
		"gemini/gemini-3.5-flash-lite": {Input: 0.30, Output: 2.50},
		"groq/openai/gpt-oss-120b":     {Input: 0.15, Output: 0.60},
		"groq/openai/gpt-oss-20b":      {Input: 0.075, Output: 0.30},
		"groq/qwen/qwen3.8-27b":        {Input: 0.80, Output: 4.00},
	}
}

// CostMicroUSD is what in input and out output tokens of family/model cost,
// in millionths of a dollar, rounded up. An unpriced model gets the dearest
// listed price, so a cap errs on the safe side.
func (s *Scheme) CostMicroUSD(family, model string, in, out int64) int64 {
	p, ok := s.Prices[family+"/"+model]
	if !ok {
		for _, q := range s.Prices {
			p.Input, p.Output = max(p.Input, q.Input), max(p.Output, q.Output)
		}
	}
	// $ per million tokens is micro-dollars per token.
	return int64(math.Ceil(float64(in)*p.Input + float64(out)*p.Output))
}

// Load reads the scheme from path, or returns Default when path is empty.
// The file has the same shape as Scheme; plans it names replace the
// defaults, the others stay.
func Load(path string, local bool) (*Scheme, error) {
	s := Default(local)
	if strings.TrimSpace(path) == "" {
		return s, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("models file: %w", err)
	}
	var file Scheme
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("models file %s: %w", path, err)
	}
	if file.Separation != "" {
		s.Separation = file.Separation
	}
	for name, p := range file.Plans {
		s.Plans[name] = p
	}
	for name, p := range file.Prices {
		if p.Input < 0 || p.Output < 0 {
			return nil, fmt.Errorf("models file %s: price for %s is negative", path, name)
		}
		s.Prices[name] = p
	}
	if err := s.validate(); err != nil {
		return nil, fmt.Errorf("models file %s: %w", path, err)
	}
	return s, nil
}

// Families a scheme may name (the provider keys the API stores).
var Families = []string{"anthropic", "openai", "gemini", "groq"}

func (s *Scheme) validate() error {
	if !slices.Contains([]string{SeparateNone, SeparateModel, SeparateMaker}, s.Separation) {
		return fmt.Errorf("separation must be %s, %s or %s", SeparateNone, SeparateModel, SeparateMaker)
	}
	if _, ok := s.Plans["free"]; !ok {
		return errors.New(`a "free" plan is required (unknown plans fall back to it)`)
	}
	for name, p := range s.Plans {
		for _, r := range Roles {
			ms := p.role(r)
			if len(ms) == 0 {
				return fmt.Errorf("plan %s: no %s models", name, r)
			}
			for _, m := range ms {
				if !slices.Contains(Families, m.Family) || strings.TrimSpace(m.Model) == "" {
					return fmt.Errorf("plan %s %s: %q is not a family/model this API knows", name, r, m.String())
				}
			}
		}
	}
	return nil
}

// Local reports whether local-only models are offered.
func (s *Scheme) Local() bool { return s.local }

// PlanName is the scheme plan a workspace plan uses.
func (s *Scheme) PlanName(plan string) string {
	if _, ok := s.Plans[plan]; ok {
		return plan
	}
	return "free"
}

// Offered is the plan's models for role, best first, without local-only
// models outside local development.
func (s *Scheme) Offered(plan string, r Role) []Model {
	var out []Model
	for _, m := range s.Plans[s.PlanName(plan)].role(r) {
		if !m.Local || s.local {
			out = append(out, m)
		}
	}
	return out
}

// Find resolves a requested family and model for role: the model itself
// when the plan offers it, or the plan's best model in that family when
// model is empty. problem is a plain message when the plan doesn't offer it.
func (s *Scheme) Find(plan string, r Role, family, model string) (m Model, problem string) {
	offered := s.Offered(plan, r)
	for _, o := range offered {
		if o.Family == family && (model == "" || o.Model == model) {
			return o, ""
		}
	}
	return Model{Family: family, Model: model}, fmt.Sprintf("the %s plan's %s models are %s", s.PlanName(plan), r, list(offered))
}

// Pick is the plan's first model for role whose family has a key (hasKey)
// and that ok accepts (nil accepts all).
func (s *Scheme) Pick(plan string, r Role, hasKey func(family string) bool, ok func(Model) bool) (Model, bool) {
	for _, m := range s.Offered(plan, r) {
		if hasKey(m.Family) && (ok == nil || ok(m)) {
			return m, true
		}
	}
	return Model{}, false
}

// Apart checks the scheme's caller/validator separation; nil means fine.
func (s *Scheme) Apart(caller, validator Model) error {
	switch s.Separation {
	case SeparateModel:
		if caller.Family == validator.Family && caller.Model == validator.Model {
			return errors.New("the validator can't be the same model as the caller")
		}
	case SeparateMaker:
		if llm.CheckSeparation(llm.Family(caller.Family), caller.Model, llm.Family(validator.Family), validator.Model) != nil {
			return fmt.Errorf("the validator must come from a different model maker than the caller (both are made by %s)",
				llm.Maker(llm.Family(caller.Family), caller.Model))
		}
	}
	return nil
}

func list(ms []Model) string {
	if len(ms) == 0 {
		return "none"
	}
	names := make([]string, len(ms))
	for i, m := range ms {
		names[i] = m.String()
	}
	return strings.Join(names, ", ")
}
