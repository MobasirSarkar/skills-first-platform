package events

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
	assessmentv1 "github.com/skills-first/platform/gen/proto/go/assessment/v1"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/services/scoring-service/internal/service"
)

const (
	// StreamAssessment is the name of the NATS JetStream for assessments.
	StreamAssessment = "ASSESSMENT"
	// ConsumerScoring is the durable consumer name for this service.
	ConsumerScoring = "scoring-service"
	// SubjectAssessmentSubmitted is the subject we filter on.
	SubjectAssessmentSubmitted = "assessment.submitted"
)

// Consumer listens to assessment submission events and evaluates them.
type Consumer struct {
	js  jetstream.JetStream
	svc *service.ScoringService
}

// NewConsumer constructs a new NATS consumer.
func NewConsumer(js jetstream.JetStream, svc *service.ScoringService) *Consumer {
	return &Consumer{js: js, svc: svc}
}

// Start runs the consumer loop blocking until ctx is cancelled.
func (c *Consumer) Start(ctx context.Context) error {
	newEvt := func() *assessmentv1.AssessmentSubmittedEvent {
		return &assessmentv1.AssessmentSubmittedEvent{}
	}

	handler := func(ctx context.Context, evt *assessmentv1.AssessmentSubmittedEvent) error {
		return c.svc.EvaluateSubmission(ctx, evt.GetSubmissionId())
	}

	err := pkgnats.Consume(
		ctx,
		c.js,
		StreamAssessment,
		ConsumerScoring,
		SubjectAssessmentSubmitted,
		newEvt,
		handler,
	)
	if err != nil {
		return fmt.Errorf("consumer.Start: %w", err)
	}
	return nil
}
