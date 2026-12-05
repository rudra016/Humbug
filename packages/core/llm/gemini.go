package llm

import (
	"context"
	"net/url"
	"strings"
)

const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

// geminiModel calls the Gemini API's generateContent over plain HTTP.
type geminiModel struct {
	c       *jsonClient
	model   string
	baseURL string
	apiKey  string
}

func newGemini(cfg Config) *geminiModel {
	base := cfg.BaseURL
	if base == "" {
		base = geminiBaseURL
	}
	return &geminiModel{
		c:       newJSONClient(cfg),
		model:   strings.TrimPrefix(cfg.Model, "models/"),
		baseURL: strings.TrimRight(base, "/"),
		apiKey:  cfg.APIKey,
	}
}

func (m *geminiModel) Family() Family { return Gemini }
func (m *geminiModel) Name() string   { return m.model }

type geminiPart struct {
	Text    string `json:"text"`
	Thought bool   `json:"thought,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiGenerationConfig struct {
	MaxOutputTokens    int            `json:"maxOutputTokens"`
	ResponseMimeType   string         `json:"responseMimeType,omitempty"`
	ResponseJSONSchema map[string]any `json:"responseJsonSchema,omitempty"`
}

type geminiRequest struct {
	SystemInstruction *geminiContent         `json:"systemInstruction,omitempty"`
	Contents          []geminiContent        `json:"contents"`
	GenerationConfig  geminiGenerationConfig `json:"generationConfig"`
}

type geminiResponse struct {
	Candidates []struct {
		Content      geminiContent `json:"content"`
		FinishReason string        `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	UsageMetadata struct {
		PromptTokenCount     int64 `json:"promptTokenCount"`
		CandidatesTokenCount int64 `json:"candidatesTokenCount"`
		ThoughtsTokenCount   int64 `json:"thoughtsTokenCount"`
	} `json:"usageMetadata"`
	ModelVersion string `json:"modelVersion"`
}

func (m *geminiModel) Complete(ctx context.Context, messages []Message, opts Options) (*Response, error) {
	req := geminiRequest{GenerationConfig: geminiGenerationConfig{MaxOutputTokens: maxTokens(opts)}}
	if opts.System != "" {
		req.SystemInstruction = &geminiContent{Parts: []geminiPart{{Text: opts.System}}}
	}
	for _, msg := range messages {
		role := "user"
		if msg.Role == Assistant {
			role = "model"
		}
		req.Contents = append(req.Contents, geminiContent{Role: role, Parts: []geminiPart{{Text: msg.Content}}})
	}
	if opts.Schema != nil {
		req.GenerationConfig.ResponseMimeType = "application/json"
		req.GenerationConfig.ResponseJSONSchema = opts.Schema
	}

	var out geminiResponse
	endpoint := m.baseURL + "/models/" + url.PathEscape(m.model) + ":generateContent"
	headers := map[string]string{"x-goog-api-key": m.apiKey}
	if err := m.c.post(ctx, endpoint, headers, req, &out, bodyMessage); err != nil {
		return nil, err
	}
	if out.PromptFeedback.BlockReason != "" {
		return nil, refused(Gemini, "prompt blocked: "+out.PromptFeedback.BlockReason)
	}
	if len(out.Candidates) == 0 {
		return nil, &APIError{Family: Gemini, StatusCode: 200, Message: "response has no candidates"}
	}
	cand := out.Candidates[0]
	if geminiBlocked[cand.FinishReason] {
		return nil, refused(Gemini, strings.ToLower(cand.FinishReason))
	}
	var text strings.Builder
	for _, p := range cand.Content.Parts {
		if !p.Thought {
			text.WriteString(p.Text)
		}
	}
	u := out.UsageMetadata
	resp := &Response{
		Text:  text.String(),
		Stop:  geminiStop(cand.FinishReason),
		Usage: Usage{InputTokens: u.PromptTokenCount, OutputTokens: u.CandidatesTokenCount + u.ThoughtsTokenCount},
		Model: out.ModelVersion,
	}
	return finish(resp, opts)
}

var geminiBlocked = map[string]bool{
	"SAFETY": true, "RECITATION": true, "BLOCKLIST": true, "PROHIBITED_CONTENT": true, "SPII": true,
}

func geminiStop(reason string) Stop {
	switch reason {
	case "STOP":
		return StopEnd
	case "MAX_TOKENS":
		return StopMaxTokens
	default:
		return StopOther
	}
}
