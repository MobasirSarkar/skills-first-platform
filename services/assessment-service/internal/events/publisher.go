// Package events publishes assessment domain events to NATS JetStream.
package events

import (
	"context"
	"fmt"
	"time"

	assessmentv1 "github.com/skills-first/platform/gen/proto/go/assessment/v1"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	SubjectAssessmentStarted   = "assessment.started"
	SubjectAssessmentSubmitted = "assessment.submitted"
)

// Publisher publishes assessment domain events.
type Publisher struct {
	pub *pkgnats.Publisher
}

// NewPublisher creates a Publisher backed by a pkgnats.Publisher.
// Pass nil for a no-op publisher (useful in tests without NATS).
func NewPublisher(pub *pkgnats.Publisher) *Publisher {
	return &Publisher{pub: pub}
}

// AssessmentStarted publishes an assessment.started event to NATS.
func (p *Publisher) AssessmentStarted(ctx context.Context, submissionID, candidateID, assessmentID string, startedAt time.Time) error {
	if p.pub == nil {
		return nil
	}
	evt := &assessmentv1.AssessmentStartedEvent{
		SubmissionId: submissionID,
		CandidateId:  candidateID,
		AssessmentId: assessmentID,
		OccurredAt:   timestamppb.New(startedAt),
	}
	if err := p.pub.Publish(ctx, SubjectAssessmentStarted, evt); err != nil {
		return fmt.Errorf("events.AssessmentStarted: %w", err)
	}
	return nil
}

// AssessmentSubmitted publishes an assessment.submitted event to NATS.
func (p *Publisher) AssessmentSubmitted(ctx context.Context, submissionID, candidateID, assessmentID string, submittedAt time.Time) error {
	if p.pub == nil {
		return nil
	}
	evt := &assessmentv1.AssessmentSubmittedEvent{
		SubmissionId: submissionID,
		CandidateId:  candidateID,
		AssessmentId: assessmentID,
		OccurredAt:   timestamppb.New(submittedAt),
	}
	if err := p.pub.Publish(ctx, SubjectAssessmentSubmitted, evt); err != nil {
		return fmt.Errorf("events.AssessmentSubmitted: %w", err)
	}
	return nil
}
