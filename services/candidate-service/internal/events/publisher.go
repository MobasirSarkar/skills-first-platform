package events

import (
	"context"
	"fmt"
	"time"

	candidatev1 "github.com/skills-first/platform/gen/proto/go/candidate/v1"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	SubjectCandidateCreated   = "candidate.created"
	SubjectCapabilityUpdated = "candidate.capability_updated"
)

// Publisher publishes candidate domain events to NATS JetStream.
type Publisher struct {
	pub *pkgnats.Publisher
}

// NewPublisher creates a Publisher backed by a pkgnats.Publisher.
// Pass nil for a no-op publisher (useful in tests).
func NewPublisher(pub *pkgnats.Publisher) *Publisher {
	return &Publisher{pub: pub}
}

// CandidateCreated publishes a candidate.created event to NATS.
func (p *Publisher) CandidateCreated(ctx context.Context, candidateID string, createdAt time.Time) error {
	if p.pub == nil {
		return nil
	}
	evt := &candidatev1.CandidateCreatedEvent{
		CandidateId: candidateID,
		OccurredAt:  timestamppb.New(createdAt),
	}
	if err := p.pub.Publish(ctx, SubjectCandidateCreated, evt); err != nil {
		return fmt.Errorf("events.CandidateCreated: %w", err)
	}
	return nil
}

// CapabilityUpdated publishes a candidate.capability_updated event to NATS.
func (p *Publisher) CapabilityUpdated(ctx context.Context, candidateID string, overallScore int32, occurredAt time.Time) error {
	if p.pub == nil {
		return nil
	}
	evt := &candidatev1.CapabilityUpdatedEvent{
		CandidateId:  candidateID,
		OverallScore: overallScore,
		OccurredAt:   timestamppb.New(occurredAt),
	}
	if err := p.pub.Publish(ctx, SubjectCapabilityUpdated, evt); err != nil {
		return fmt.Errorf("events.CapabilityUpdated: %w", err)
	}
	return nil
}
