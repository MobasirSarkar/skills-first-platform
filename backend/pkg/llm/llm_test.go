package llm_test

import (
	"context"
	"errors"
	"testing"

	"github.com/skills-first/platform/pkg/llm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- New / factory ----

func TestNew_UnknownProvider(t *testing.T) {
	t.Parallel()
	_, err := llm.New(llm.Config{Provider: "banana"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "banana")
}

func TestNew_MockProvider(t *testing.T) {
	t.Parallel()
	p, err := llm.New(llm.Config{Provider: "mock"})
	require.NoError(t, err)
	assert.Equal(t, "mock", p.Name())
}

func TestNew_AnthropicMissingKey(t *testing.T) {
	t.Parallel()
	_, err := llm.New(llm.Config{Provider: "anthropic"})
	require.Error(t, err)
}

func TestNew_OpenAIMissingKeyAndBaseURL(t *testing.T) {
	t.Parallel()
	_, err := llm.New(llm.Config{Provider: "openai"})
	require.Error(t, err)
}

func TestNew_OpenAICompatibleWithBaseURL(t *testing.T) {
	t.Parallel()
	// key is empty but base URL is set — should succeed construction.
	p, err := llm.New(llm.Config{Provider: "openai-compatible", BaseURL: "http://localhost:11434"})
	require.NoError(t, err)
	assert.Equal(t, "openai", p.Name())
}

func TestDefaultConfig(t *testing.T) {
	t.Parallel()
	cfg := llm.DefaultConfig()
	assert.Equal(t, "anthropic", cfg.Provider)
	assert.Equal(t, "claude-sonnet-4-6", cfg.Model)
}

// ---- Mock adapter ----

func TestMock_CompleteHappyPath(t *testing.T) {
	t.Parallel()
	p := llm.NewMock(nil)

	resp, err := p.Complete(context.Background(), llm.Request{
		SystemPrompt: "evaluate",
		UserPrompt:   "some code",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, resp.Content)
	assert.Equal(t, "mock", resp.Provider)
	assert.Equal(t, "mock", resp.Model)
	assert.Greater(t, resp.Usage.InputTokens, 0)
	assert.Greater(t, resp.Usage.OutputTokens, 0)
}

func TestMock_CompleteCustomResponse(t *testing.T) {
	t.Parallel()
	custom := `{"score":99}`
	p := llm.NewMock(&custom)

	resp, err := p.Complete(context.Background(), llm.Request{UserPrompt: "x"})
	require.NoError(t, err)
	assert.Equal(t, `{"score":99}`, resp.Content)
}

func TestMock_CompleteAlwaysReturnsError(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("llm unavailable")
	p := llm.NewMockWithError(sentinel)

	_, err := p.Complete(context.Background(), llm.Request{UserPrompt: "x"})
	require.Error(t, err)
	assert.ErrorIs(t, err, sentinel)
}

func TestMock_Name(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "mock", llm.NewMock(nil).Name())
}

func TestMockWithError_Name(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "mock", llm.NewMockWithError(errors.New("x")).Name())
}

func TestMock_ContextCancellation(t *testing.T) {
	t.Parallel()
	p := llm.NewMock(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // pre-cancel; mock ignores ctx but the call must not panic.
	_, err := p.Complete(ctx, llm.Request{UserPrompt: "x"})
	require.NoError(t, err) // mock doesn't inspect ctx — no network call.
}

func TestMock_ZeroValueRequest(t *testing.T) {
	t.Parallel()
	p := llm.NewMock(nil)
	resp, err := p.Complete(context.Background(), llm.Request{})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.Content)
}

func TestMock_NilResponsePointer(t *testing.T) {
	t.Parallel()
	// nil pointer → should use the default stub content, not panic.
	p := llm.NewMock(nil)
	resp, err := p.Complete(context.Background(), llm.Request{UserPrompt: "test"})
	require.NoError(t, err)
	assert.Contains(t, resp.Content, "reasoning") // default stub JSON contains "reasoning"
}

func TestMock_EmptyStringResponse(t *testing.T) {
	t.Parallel()
	// explicit empty string override.
	empty := ""
	p := llm.NewMock(&empty)
	resp, err := p.Complete(context.Background(), llm.Request{UserPrompt: "test"})
	require.NoError(t, err)
	assert.Empty(t, resp.Content)
}
