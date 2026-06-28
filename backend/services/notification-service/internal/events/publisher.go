// Package events publishes notification domain events if any, and serves as a stub.
package events

import (
	pkgnats "github.com/skills-first/platform/pkg/nats"
)

// Publisher publishes notification domain events.
type Publisher struct {
	pub *pkgnats.Publisher
}

// NewPublisher creates a Publisher backed by a pkgnats.Publisher.
// Pass nil for a no-op publisher (useful in tests without NATS).
func NewPublisher(pub *pkgnats.Publisher) *Publisher {
	return &Publisher{pub: pub}
}
