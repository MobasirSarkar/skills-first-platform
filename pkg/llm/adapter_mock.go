package llm

import "context"

// mockAdapter is a deterministic LLM adapter for tests — zero token cost.
type mockAdapter struct {
	response string
	err      error
}

func newMockAdapter(response *string, err error) *mockAdapter {
	r := `{"debugging":88,"database_engineering":82,"communication":90,"reasoning":"stub evaluation"}`
	if response != nil {
		r = *response
	}
	return &mockAdapter{response: r, err: err}
}

// Complete returns the pre-configured response or error without any network call.
func (m *mockAdapter) Complete(_ context.Context, _ Request) (Response, error) {
	if m.err != nil {
		return Response{}, m.err
	}
	return Response{
		Content:  m.response,
		Model:    "mock",
		Provider: "mock",
		Usage:    TokenUsage{InputTokens: 100, OutputTokens: 50},
	}, nil
}

// Name returns "mock".
func (m *mockAdapter) Name() string { return "mock" }
