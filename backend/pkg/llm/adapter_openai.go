package llm

import (
	"context"
	"fmt"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

const defaultOpenAIMaxTokens = 4096

// openaiAdapter implements Provider for the OpenAI Chat Completions API.
// It also supports OpenAI-compatible endpoints (Groq, Together, Mistral, Ollama, etc.)
// by setting Config.BaseURL.
type openaiAdapter struct {
	client openai.Client
	model  string
}

func newOpenAIAdapter(cfg Config) (*openaiAdapter, error) {
	if cfg.APIKey == "" && cfg.BaseURL == "" {
		return nil, fmt.Errorf("openai adapter: API key or base URL required")
	}
	opts := []option.RequestOption{option.WithAPIKey(cfg.APIKey)}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	model := cfg.Model
	if model == "" {
		model = "gpt-4o"
	}
	return &openaiAdapter{client: openai.NewClient(opts...), model: model}, nil
}

// Complete sends req to the OpenAI Chat Completions API.
func (o *openaiAdapter) Complete(ctx context.Context, req Request) (Response, error) {
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultOpenAIMaxTokens
	}

	messages := make([]openai.ChatCompletionMessageParamUnion, 0, 2)
	if req.SystemPrompt != "" {
		messages = append(messages, openai.SystemMessage(req.SystemPrompt))
	}
	messages = append(messages, openai.UserMessage(req.UserPrompt))

	chat, err := o.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:     o.model,
		Messages:  messages,
		MaxTokens: openai.Int(int64(maxTokens)),
	})
	if err != nil {
		return Response{}, fmt.Errorf("openai.Complete: %w", err)
	}
	if len(chat.Choices) == 0 {
		return Response{}, fmt.Errorf("openai.Complete: empty response from API")
	}

	return Response{
		Content:  chat.Choices[0].Message.Content,
		Model:    o.model,
		Provider: "openai",
		Usage: TokenUsage{
			InputTokens:  int(chat.Usage.PromptTokens),
			OutputTokens: int(chat.Usage.CompletionTokens),
		},
	}, nil
}

// Name returns "openai".
func (o *openaiAdapter) Name() string { return "openai" }
