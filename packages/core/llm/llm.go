// Package llm is Humbug's model layer: one small interface over Anthropic,
// OpenAI and Gemini. Personas (the "caller") and validators both talk to
// models through it. It is shared by the API worker and the runner CLI, so it
// reads no environment variables: callers pass keys in Config.
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Family is a model provider. Caller and validator must come from different
// families so a model never grades its own kind of output (plan.md, scoring).
type Family string

const (
	Anthropic Family = "anthropic"
	OpenAI    Family = "openai"
	Gemini    Family = "gemini"
	// Groq hosts other makers' open models behind an OpenAI-compatible API.
	Groq Family = "groq"
)

const groqBaseURL = "https://api.groq.com/openai/v1"

// DefaultAnthropicModel is used when Config.Model is empty for Anthropic.
// OpenAI, Gemini and Groq have no default: name the model explicitly.
const DefaultAnthropicModel = "claude-sonnet-5-5"

const (
	defaultTimeout    = 2 * time.Minute
	defaultMaxRetries = 2
	defaultMaxTokens  = 16000
)

type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
)

// Message is one turn of plain text. The system prompt goes in Options.
type Message struct {
	Role    Role
	Content string
}

// Options shape one completion.
type Options struct {
	System string
	// MaxTokens caps output, including any model reasoning. 0 means 16000.
	MaxTokens int
	// Schema, when set, asks for JSON matching this JSON Schema (structured
	// output, used by validators). Every object needs
	// "additionalProperties": false and all its properties listed in
	// "required"; numeric bounds (minimum/maximum) are not supported by every
	// provider. Read the result with Response.JSON.
	Schema map[string]any
}

// Stop says why the model stopped.
type Stop string

const (
	StopEnd       Stop = "end"        // finished normally
	StopMaxTokens Stop = "max_tokens" // cut off by Options.MaxTokens
	StopOther     Stop = "other"
)

type Usage struct {
	InputTokens  int64
	OutputTokens int64
}

type Response struct {
	Text  string
	Stop  Stop
	Usage Usage
	// Model is the model that answered, as the provider reports it.
	Model string
}

// JSON decodes a structured-output response into v.
func (r *Response) JSON(v any) error {
	if err := json.Unmarshal([]byte(r.Text), v); err != nil {
		return fmt.Errorf("llm: response is not valid JSON: %w", err)
	}
	return nil
}

// Model is a configured model from one provider.
type Model interface {
	Family() Family
	Name() string
	Complete(ctx context.Context, messages []Message, opts Options) (*Response, error)
}

// Config picks and configures a model.
type Config struct {
	Family Family
	Model  string
	APIKey string
	// BaseURL overrides the provider endpoint (proxies, tests).
	BaseURL string
	// Timeout bounds each HTTP attempt. 0 means 2 minutes.
	Timeout time.Duration
	// MaxRetries is how often 408/429/5xx responses and network errors are
	// retried. 0 means 2; use a negative number to disable retries.
	MaxRetries int
}

// New returns the model described by cfg.
func New(cfg Config) (Model, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, fmt.Errorf("llm: %s API key is required", cfg.Family)
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	switch {
	case cfg.MaxRetries == 0:
		cfg.MaxRetries = defaultMaxRetries
	case cfg.MaxRetries < 0:
		cfg.MaxRetries = 0
	}
	switch cfg.Family {
	case Anthropic:
		if cfg.Model == "" {
			cfg.Model = DefaultAnthropicModel
		}
		return newAnthropic(cfg), nil
	case OpenAI:
		if cfg.Model == "" {
			return nil, errors.New("llm: openai model is required")
		}
		return newOpenAI(cfg), nil
	case Gemini:
		if cfg.Model == "" {
			return nil, errors.New("llm: gemini model is required")
		}
		return newGemini(cfg), nil
	case Groq:
		if cfg.Model == "" {
			return nil, errors.New("llm: groq model is required")
		}
		if cfg.BaseURL == "" {
			cfg.BaseURL = groqBaseURL
		}
		return newOpenAI(cfg), nil
	default:
		return nil, fmt.Errorf("llm: unknown family %q (anthropic, openai, gemini, groq)", cfg.Family)
	}
}

// ErrSameFamily is returned by CheckSeparation.
var ErrSameFamily = errors.New("llm: caller and validator must use different model families")

// Maker is who made a model, which is what separation is about: Groq hosts
// other makers' models ("openai/gpt-oss-20b" is OpenAI's, "qwen/..." Alibaba's).
// Gemini and Gemma are both Google's.
func Maker(f Family, model string) string {
	switch f {
	case Anthropic, OpenAI:
		return string(f)
	case Gemini:
		return "google"
	}
	m := strings.ToLower(strings.TrimSpace(model))
	prefix, rest, hasPrefix := strings.Cut(m, "/")
	if !hasPrefix {
		rest = m
	}
	switch prefix {
	case "openai":
		return "openai"
	case "google":
		return "google"
	case "meta-llama", "meta":
		return "meta"
	case "qwen", "alibaba":
		return "qwen"
	case "moonshotai":
		return "moonshot"
	}
	for _, guess := range []struct{ part, maker string }{
		{"gpt-oss", "openai"}, {"llama", "meta"}, {"gemma", "google"}, {"qwen", "qwen"}, {"kimi", "moonshot"}, {"mistral", "mistral"}, {"deepseek", "deepseek"},
	} {
		if strings.Contains(rest, guess.part) {
			return guess.maker
		}
	}
	return string(f) + "/" + m // unknown: its own maker
}

// CheckSeparation fails when the persona (caller) and the validator would
// use models from the same maker. Run it wherever a round's models are chosen.
func CheckSeparation(callerFamily Family, callerModel string, validatorFamily Family, validatorModel string) error {
	if a, b := Maker(callerFamily, callerModel), Maker(validatorFamily, validatorModel); a == b {
		return fmt.Errorf("%w (both are made by %s)", ErrSameFamily, a)
	}
	return nil
}

// ErrRefused means the provider declined to answer (safety stop or block).
// The wrapped message carries the provider's reason when it gives one.
var ErrRefused = errors.New("llm: model refused")

// ErrTruncated means structured output hit MaxTokens, so the JSON is incomplete.
var ErrTruncated = errors.New("llm: structured output cut off by max tokens")

// APIError is a failed provider request, after retries.
type APIError struct {
	Family     Family
	StatusCode int
	Message    string
	// Quota: the key is out of quota for a long while (a daily limit,
	// billing), not just rate limited. Retrying soon won't help.
	Quota bool
	// Transient: retry despite the status (a model that failed to produce
	// valid JSON this time).
	Transient bool
}

// ErrQuota matches an APIError whose key is out of quota.
var ErrQuota = errors.New("llm: provider quota exhausted")

func (e *APIError) Error() string {
	if e.Quota {
		return fmt.Sprintf("llm: the %s key is out of quota (check its plan and billing, or use another model): %s", e.Family, e.Message)
	}
	return fmt.Sprintf("llm: %s returned HTTP %d: %s", e.Family, e.StatusCode, e.Message)
}

func (e *APIError) Is(target error) bool { return target == ErrQuota && e.Quota }

// Retryable reports whether the status is worth retrying later.
func (e *APIError) Retryable() bool {
	return !e.Quota && (e.Transient || retryableStatus(e.StatusCode))
}

func retryableStatus(code int) bool {
	return code == 408 || code == 429 || code >= 500
}

func refused(family Family, reason string) error {
	if reason == "" {
		return fmt.Errorf("%w (%s)", ErrRefused, family)
	}
	return fmt.Errorf("%w (%s): %s", ErrRefused, family, reason)
}

// finish applies the shared checks once a provider has produced a response.
func finish(resp *Response, opts Options) (*Response, error) {
	if opts.Schema != nil && resp.Stop == StopMaxTokens {
		return resp, ErrTruncated
	}
	return resp, nil
}

func maxTokens(opts Options) int {
	if opts.MaxTokens > 0 {
		return opts.MaxTokens
	}
	return defaultMaxTokens
}
