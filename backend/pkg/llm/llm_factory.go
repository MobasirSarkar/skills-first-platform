package llm

// NewMock returns a mock Provider for tests — no API calls, no tokens consumed.
// If response is non-nil it overrides the default stub JSON string.
func NewMock(response *string) Provider {
	return newMockAdapter(response, nil)
}

// NewMockWithError returns a mock Provider that always returns err from Complete.
func NewMockWithError(err error) Provider {
	return newMockAdapter(nil, err)
}
