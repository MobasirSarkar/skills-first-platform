package events

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
	candidatev1 "github.com/skills-first/platform/gen/proto/go/candidate/v1"
	scoringv1 "github.com/skills-first/platform/gen/proto/go/scoring/v1"
	"github.com/skills-first/platform/pkg/logger"
	pkgnats "github.com/skills-first/platform/pkg/nats"
	"github.com/skills-first/platform/services/notification-service/internal/service"
	"go.uber.org/zap"
)

// Subscriber listens to NATS domain events and dispatches notifications.
type Subscriber struct {
	js  jetstream.JetStream
	svc *service.NotificationService
}

// NewSubscriber creates a new NATS events subscriber.
func NewSubscriber(js jetstream.JetStream, svc *service.NotificationService) *Subscriber {
	return &Subscriber{
		js:  js,
		svc: svc,
	}
}

// Start spawns goroutines to listen to evaluation and candidate events.
func (s *Subscriber) Start(ctx context.Context) error {
	log := logger.FromContext(ctx)

	// Subscribe to evaluation.completed
	go func() {
		log.Info("Starting NATS subscription for evaluation.completed")
		err := pkgnats.Consume[*scoringv1.EvaluationCompletedEvent](
			ctx,
			s.js,
			"SCORING",
			"notification-service-evaluation",
			"evaluation.completed",
			func() *scoringv1.EvaluationCompletedEvent { return &scoringv1.EvaluationCompletedEvent{} },
			func(ctx context.Context, msg *scoringv1.EvaluationCompletedEvent) error {
				log.Info("Received evaluation.completed event", zap.String("candidate_id", msg.GetCandidateId()))
				_, err := s.svc.SendNotification(
					ctx,
					msg.GetCandidateId(),
					"NOTIFICATION_TYPE_EVALUATION_COMPLETED",
					"Your assessment was scored",
					fmt.Sprintf("Your assessment has been scored. Overall score: %d.", msg.GetOverallScore()),
				)
				return err
			},
		)
		if err != nil && ctx.Err() == nil {
			log.Error("evaluation.completed subscriber failed", zap.Error(err))
		}
	}()

	// Subscribe to candidate.capability_updated
	go func() {
		log.Info("Starting NATS subscription for candidate.capability_updated")
		err := pkgnats.Consume[*candidatev1.CapabilityUpdatedEvent](
			ctx,
			s.js,
			"CANDIDATE",
			"notification-service-capability",
			"candidate.capability_updated",
			func() *candidatev1.CapabilityUpdatedEvent { return &candidatev1.CapabilityUpdatedEvent{} },
			func(ctx context.Context, msg *candidatev1.CapabilityUpdatedEvent) error {
				log.Info("Received candidate.capability_updated event", zap.String("candidate_id", msg.GetCandidateId()))
				_, err := s.svc.SendNotification(
					ctx,
					msg.GetCandidateId(),
					"NOTIFICATION_TYPE_CAPABILITY_UPDATED",
					"Your capability profile updated",
					fmt.Sprintf("Your capability profile updated. Overall score: %d.", msg.GetOverallScore()),
				)
				return err
			},
		)
		if err != nil && ctx.Err() == nil {
			log.Error("candidate.capability_updated subscriber failed", zap.Error(err))
		}
	}()

	return nil
}
