// Package llm provides a universal LLM provider abstraction.
// Services depend only on the Provider interface — the concrete adapter
// (Anthropic, OpenAI, openai-compatible, or mock) is selected by Config.Provider.
package llm

import (
	"context"
	"fmt"
)

// Request is the input to a single LLM completion call.
type Request struct {
	// SystemPrompt sets the system/context prompt. Empty string omits it.
	SystemPrompt string
	// UserPrompt is the user-role message to the model.
	UserPrompt string
	// MaxTokens is the maximum response length. If 0, the adapter uses its default.
	MaxTokens int
	// Temperature controls output randomness (0.0–1.0). If 0, the adapter uses its default.
	Temperature float64
}

// TokenUsage reports the number of tokens consumed by a completion.
type TokenUsage struct {
	// InputTokens is the number of prompt tokens consumed.
	InputTokens int
	// OutputTokens is the number of completion tokens generated.
	OutputTokens int
}

// Response is the output of a single LLM completion call.
type Response struct {
	// Content is the model's text response.
	Content string
	// Model is the specific model identifier used.
	Model string
	// Provider is the name of the adapter used (e.g. "anthropic", "openai").
	Provider string
	// Usage reports token consumption.
	Usage TokenUsage
}

// Provider is the interface all LLM adapters must implement.
// Services depend only on this interface; adapters are wired in at startup.
type Provider interface {
	// Complete sends req to the LLM and returns the response.
	// ctx carries the request-scoped logger and trace; cancellation propagates through.
	Complete(ctx context.Context, req Request) (Response, error)
	// Name returns the provider identifier (e.g. "anthropic", "openai", "mock").
	Name() string
}

// Config selects and configures the LLM provider.
type Config struct {
	// Provider selects the adapter: "anthropic" | "openai" | "openai-compatible" | "mock".
	Provider string
	// APIKey is the provider's API key.
	APIKey string
	// Model is the model identifier (e.g. "claude-sonnet-4-6", "gpt-4o").
	Model string
	// BaseURL overrides the provider's default endpoint.
	// Required for "openai-compatible"; useful for routing to Groq, Together, etc.
	BaseURL string
}

// DefaultConfig returns sane defaults for the Anthropic adapter.
func DefaultConfig() Config {
	return Config{
		Provider: "anthropic",
		Model:    "claude-sonnet-4-6",
	}
}

// New constructs a Provider from cfg.
// Returns an error if the provider name is unknown or required fields are missing.
func New(cfg Config) (Provider, error) {
	switch cfg.Provider {
	case "anthropic":
		return newAnthropicAdapter(cfg)
	case "openai", "openai-compatible":
		return newOpenAIAdapter(cfg)
	case "mock":
		return NewMock(nil), nil
	default:
		return nil, fmt.Errorf("llm.New: unknown provider %q (valid: anthropic, openai, openai-compatible, mock)", cfg.Provider)
	}
}
