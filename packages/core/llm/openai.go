package llm

import (
	"context"
	"strings"
)

const openAIBaseURL = "https://api.openai.com/v1"

// openAIModel calls the Chat Completions API over plain HTTP: OpenAI's, or
// an OpenAI-compatible one such as Groq's (family says which).
type openAIModel struct {
	family  Family
	c       *jsonClient
	model   string
	baseURL string
	apiKey  string
}

func newOpenAI(cfg Config) *openAIModel {
	base := cfg.BaseURL
	if base == "" {
		base = openAIBaseURL
	}
	return &openAIModel{family: cfg.Family, c: newJSONClient(cfg), model: cfg.Model, baseURL: strings.TrimRight(base, "/"), apiKey: cfg.APIKey}
}

func (m *openAIModel) Family() Family { return m.family }
func (m *openAIModel) Name() string   { return m.model }

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIRequest struct {
	Model               string          `json:"model"`
	Messages            []openAIMessage `json:"messages"`
	MaxCompletionTokens int             `json:"max_completion_tokens"`
	ResponseFormat      any             `json:"response_format,omitempty"`
}

type openAIResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Content *string `json:"content"`
			Refusal *string `json:"refusal"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
	} `json:"usage"`
}

func (m *openAIModel) Complete(ctx context.Context, messages []Message, opts Options) (*Response, error) {
	req := openAIRequest{Model: m.model, MaxCompletionTokens: maxTokens(opts)}
	if opts.System != "" {
		req.Messages = append(req.Messages, openAIMessage{Role: "system", Content: opts.System})
	}
	for _, msg := range messages {
		req.Messages = append(req.Messages, openAIMessage{Role: string(msg.Role), Content: msg.Content})
	}
	if opts.Schema != nil {
		req.ResponseFormat = map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   "output",
				"schema": opts.Schema,
				"strict": true,
			},
		}
	}

	var out openAIResponse
	headers := map[string]string{"Authorization": "Bearer " + m.apiKey}
	if err := m.c.post(ctx, m.baseURL+"/chat/completions", headers, req, &out); err != nil {
		return nil, err
	}
	if len(out.Choices) == 0 {
		return nil, &APIError{Family: m.family, StatusCode: 200, Message: "response has no choices"}
	}
	choice := out.Choices[0]
	if choice.Message.Refusal != nil && *choice.Message.Refusal != "" {
		return nil, refused(m.family, *choice.Message.Refusal)
	}
	if choice.FinishReason == "content_filter" {
		return nil, refused(m.family, "content filter")
	}
	resp := &Response{
		Stop:  openAIStop(choice.FinishReason),
		Usage: Usage{InputTokens: out.Usage.PromptTokens, OutputTokens: out.Usage.CompletionTokens},
		Model: out.Model,
	}
	if choice.Message.Content != nil {
		resp.Text = *choice.Message.Content
	}
	return finish(resp, opts)
}

func openAIStop(reason string) Stop {
	switch reason {
	case "stop":
		return StopEnd
	case "length":
		return StopMaxTokens
	default:
		return StopOther
	}
}
