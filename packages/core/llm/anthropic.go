package llm

import (
	"context"
	"errors"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// anthropicModel uses the official SDK, which retries 408/409/429/5xx itself.
// Thinking is left unset: on Claude Sonnet 5.5 it is on by default (adaptive),
// and disabling it is a 400 (Humbug never sends between_tools either).
type anthropicModel struct {
	client anthropic.Client
	model  string
}

func newAnthropic(cfg Config) *anthropicModel {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
		option.WithRequestTimeout(cfg.Timeout),
		option.WithMaxRetries(cfg.MaxRetries),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &anthropicModel{client: anthropic.NewClient(opts...), model: cfg.Model}
}

func (m *anthropicModel) Family() Family { return Anthropic }
func (m *anthropicModel) Name() string   { return m.model }

func (m *anthropicModel) Complete(ctx context.Context, messages []Message, opts Options) (*Response, error) {
	params := anthropic.MessageNewParams{
		Model:     m.model,
		MaxTokens: int64(maxTokens(opts)),
		Messages:  make([]anthropic.MessageParam, 0, len(messages)),
	}
	if opts.System != "" {
		params.System = []anthropic.TextBlockParam{{Text: opts.System}}
	}
	for _, msg := range messages {
		block := anthropic.NewTextBlock(msg.Content)
		if msg.Role == Assistant {
			params.Messages = append(params.Messages, anthropic.NewAssistantMessage(block))
		} else {
			params.Messages = append(params.Messages, anthropic.NewUserMessage(block))
		}
	}
	if opts.Schema != nil {
		params.OutputConfig = anthropic.OutputConfigParam{
			Format: anthropic.JSONOutputFormatParam{Schema: opts.Schema},
		}
	}

	msg, err := m.client.Messages.New(ctx, params)
	if err != nil {
		var apiErr *anthropic.Error
		if errors.As(err, &apiErr) {
			return nil, &APIError{Family: Anthropic, StatusCode: apiErr.StatusCode, Message: anthropicMessage(apiErr)}
		}
		return nil, err
	}

	if msg.StopReason == anthropic.StopReasonRefusal {
		return nil, refused(Anthropic, msg.StopDetails.Explanation)
	}
	var text strings.Builder
	for _, block := range msg.Content {
		if b, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(b.Text)
		}
	}
	resp := &Response{
		Text:  text.String(),
		Stop:  anthropicStop(msg.StopReason),
		Usage: Usage{InputTokens: msg.Usage.InputTokens, OutputTokens: msg.Usage.OutputTokens},
		Model: string(msg.Model),
	}
	return finish(resp, opts)
}

func anthropicStop(r anthropic.StopReason) Stop {
	switch r {
	case anthropic.StopReasonEndTurn, anthropic.StopReasonStopSequence:
		return StopEnd
	case anthropic.StopReasonMaxTokens, anthropic.StopReasonModelContextWindowExceeded:
		return StopMaxTokens
	default:
		return StopOther
	}
}

// anthropicMessage pulls error.message out of the raw body; the SDK's Error()
// string includes the method and URL, which we don't need to repeat.
func anthropicMessage(e *anthropic.Error) string {
	if msg := bodyMessage([]byte(e.RawJSON())); msg != "" {
		return msg
	}
	return e.Error()
}
