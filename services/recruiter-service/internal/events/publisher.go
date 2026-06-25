// Package events publishes recruiter domain events to NATS JetStream.
package events

import (
	pkgnats "github.com/skills-first/platform/pkg/nats"
)

// Publisher publishes recruiter domain events.
type Publisher struct {
	pub *pkgnats.Publisher
}

// NewPublisher creates a Publisher backed by a pkgnats.Publisher.
// Pass nil for a no-op publisher (useful in tests without NATS).
func NewPublisher(pub *pkgnats.Publisher) *Publisher {
	return &Publisher{pub: pub}
}
