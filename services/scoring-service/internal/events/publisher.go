package events

import (
	"context"
	"fmt"
	"time"

	scoringv1 "github.com/skills-first/platform/gen/proto/go/scoring/v1"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/services/scoring-service/internal/domain"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// SubjectEvaluationCompleted is the NATS subject for completed evaluations.
	SubjectEvaluationCompleted = "evaluation.completed"
)

// Publisher publishes scoring domain events.
type Publisher struct {
	pub *pkgnats.Publisher
}

// NewPublisher constructs a Publisher backed by a pkgnats.Publisher.
// Pass nil for a no-op publisher (useful in tests).
func NewPublisher(pub *pkgnats.Publisher) *Publisher {
	return &Publisher{pub: pub}
}

// EvaluationCompleted publishes the evaluation.completed event.
func (p *Publisher) EvaluationCompleted(ctx context.Context, score *domain.SubmissionScore) error {
	if p.pub == nil {
		return nil
	}

	occurredAt := time.Now()
	if score.EvaluatedAt != nil {
		occurredAt = *score.EvaluatedAt
	}

	evt := &scoringv1.EvaluationCompletedEvent{
		ScoreId:      score.ID,
		SubmissionId: score.SubmissionID,
		CandidateId:  score.CandidateID,
		OverallScore: int32(score.OverallScore),
		OccurredAt:   timestamppb.New(occurredAt),
	}

	if err := p.pub.Publish(ctx, SubjectEvaluationCompleted, evt); err != nil {
		return fmt.Errorf("events.EvaluationCompleted: %w", err)
	}
	return nil
}
