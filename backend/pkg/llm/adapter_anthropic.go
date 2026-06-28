package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

const defaultAnthropicMaxTokens = 4096

// anthropicAdapter implements Provider for the Anthropic Messages API.
type anthropicAdapter struct {
	client anthropic.Client
	model  string
}

func newAnthropicAdapter(cfg Config) (*anthropicAdapter, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("anthropic adapter: API key required")
	}
	opts := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	model := cfg.Model
	if model == "" {
		model = "claude-sonnet-4-6"
	}
	return &anthropicAdapter{client: anthropic.NewClient(opts...), model: model}, nil
}

// Complete sends req to the Anthropic Messages API.
func (a *anthropicAdapter) Complete(ctx context.Context, req Request) (Response, error) {
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultAnthropicMaxTokens
	}

	params := anthropic.MessageNewParams{
		Model:     a.model,
		MaxTokens: int64(maxTokens),
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(req.UserPrompt))},
	}
	if req.SystemPrompt != "" {
		params.System = []anthropic.TextBlockParam{{Text: req.SystemPrompt}}
	}

	msg, err := a.client.Messages.New(ctx, params)
	if err != nil {
		return Response{}, fmt.Errorf("anthropic.Complete: %w", err)
	}

	var sb strings.Builder
	for i := range msg.Content {
		if msg.Content[i].Type == "text" {
			sb.WriteString(msg.Content[i].Text)
		}
	}
	content := sb.String()

	return Response{
		Content:  content,
		Model:    a.model,
		Provider: "anthropic",
		Usage: TokenUsage{
			InputTokens:  int(msg.Usage.InputTokens),
			OutputTokens: int(msg.Usage.OutputTokens),
		},
	}, nil
}

// Name returns "anthropic".
func (a *anthropicAdapter) Name() string { return "anthropic" }
