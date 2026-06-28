// Package events publishes identity domain events to NATS JetStream.
package events

import (
	"context"
	"fmt"
	"time"

	authv1 "github.com/skills-first/platform/gen/proto/go/auth/v1"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	SubjectUserRegistered = "identity.user.registered"
)

// Publisher publishes identity domain events.
type Publisher struct {
	pub *pkgnats.Publisher
}

// NewPublisher creates a Publisher backed by a pkgnats.Publisher.
// Pass nil for a no-op publisher (useful in tests without NATS).
func NewPublisher(pub *pkgnats.Publisher) *Publisher {
	return &Publisher{pub: pub}
}

// UserRegistered publishes an identity.user.registered event to NATS.
func (p *Publisher) UserRegistered(ctx context.Context, userID string, role authv1.UserRole, registeredAt time.Time) error {
	if p.pub == nil {
		return nil
	}
	evt := &authv1.UserRegisteredEvent{
		UserId:     userID,
		Role:       role,
		OccurredAt: timestamppb.New(registeredAt),
	}
	if err := p.pub.Publish(ctx, SubjectUserRegistered, evt); err != nil {
		return fmt.Errorf("events.UserRegistered: %w", err)
	}
	return nil
}
