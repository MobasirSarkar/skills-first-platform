package service

import (
	"context"
	"fmt"
	"time"

	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/pkg/logger"
	"github.com/skills-first/platform/services/candidate-service/internal/domain"
	"github.com/skills-first/platform/services/candidate-service/internal/events"
	"github.com/skills-first/platform/services/candidate-service/internal/repository"
	"go.uber.org/zap"
)

type CandidateService struct {
	candidates   repository.CandidateRepo
	capabilities repository.CapabilityRepo
	summaries    repository.SubmissionSummaryRepo
	publisher    *events.Publisher
}

func NewCandidateService(
	candidates repository.CandidateRepo,
	capabilities repository.CapabilityRepo,
	summaries repository.SubmissionSummaryRepo,
	publisher *events.Publisher,
) *CandidateService {
	return &CandidateService{
		candidates:   candidates,
		capabilities: capabilities,
		summaries:    summaries,
		publisher:    publisher,
	}
}

func (s *CandidateService) CreateCandidate(ctx context.Context, userID, fullName, email string) (*domain.Candidate, error) {
	if userID == "" || fullName == "" || email == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "user_id, full_name, and email are required")
	}
	c, err := s.candidates.Create(ctx, &domain.Candidate{
		ID:       userID,
		FullName: fullName,
		Email:    email,
	})
	if err != nil {
		if err == domain.ErrCandidateExists {
			return nil, apperr.New(apperr.CodeAlreadyExists, "candidate profile already exists")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to create candidate", err)
	}
	logger.FromContext(ctx).Info("candidate created", zap.String("candidate_id", c.ID))

	if s.publisher != nil {
		go func() {
			_ = s.publisher.CandidateCreated(context.Background(), c.ID, c.CreatedAt)
		}()
	}

	return c, nil
}

func (s *CandidateService) GetCandidate(ctx context.Context, candidateID string) (*domain.Candidate, error) {
	if candidateID == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "candidate_id is required")
	}
	c, err := s.candidates.GetByID(ctx, candidateID)
	if err != nil {
		if err == domain.ErrCandidateNotFound {
			return nil, apperr.New(apperr.CodeNotFound, "candidate not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to get candidate", err)
	}
	return c, nil
}

func (s *CandidateService) UpdateCandidate(ctx context.Context, candidateID, bio, location string) (*domain.Candidate, error) {
	if candidateID == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "candidate_id is required")
	}
	c, err := s.candidates.Update(ctx, &domain.Candidate{ID: candidateID, Bio: bio, Location: location})
	if err != nil {
		if err == domain.ErrCandidateNotFound {
			return nil, apperr.New(apperr.CodeNotFound, "candidate not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to update candidate", err)
	}
	return c, nil
}

func (s *CandidateService) GetCapabilityProfile(ctx context.Context, candidateID string) ([]*domain.CapabilityScore, error) {
	if candidateID == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "candidate_id is required")
	}
	scores, err := s.capabilities.ListByCandidate(ctx, candidateID)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to get capability profile", err)
	}
	return scores, nil
}

func (s *CandidateService) ListSubmissionHistory(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionSummary, int32, error) {
	if candidateID == "" {
		return nil, 0, apperr.New(apperr.CodeInvalidArgument, "candidate_id is required")
	}
	if limit <= 0 {
		limit = 20
	}
	return s.summaries.ListByCandidate(ctx, candidateID, limit, offset)
}

type ScoreUpdate struct {
	Dimension  commonv1.CapabilityDimension
	Score      int32
	Confidence commonv1.CapabilityConfidence
}

func (s *CandidateService) UpdateCapabilityScores(ctx context.Context, candidateID, submissionID string, updates []ScoreUpdate) ([]*domain.CapabilityScore, error) {
	if candidateID == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "candidate_id is required")
	}
	now := time.Now()
	var out []*domain.CapabilityScore
	for _, u := range updates {
		score, err := s.capabilities.Upsert(ctx, &domain.CapabilityScore{
			CandidateID:     candidateID,
			Dimension:       u.Dimension,
			Score:           int(u.Score),
			Confidence:      u.Confidence,
			LastEvaluatedAt: now,
		})
		if err != nil {
			return nil, apperr.Wrap(apperr.CodeInternal, fmt.Sprintf("failed to update score for dimension %s", u.Dimension), err)
		}
		out = append(out, score)
	}
	logger.FromContext(ctx).Info("capability scores updated",
		zap.String("candidate_id", candidateID),
		zap.String("submission_id", submissionID),
		zap.Int("dimensions", len(updates)),
	)

	if s.publisher != nil {
		var overallScore int32
		if len(out) > 0 {
			var total int
			for _, o := range out {
				total += o.Score
			}
			overallScore = int32(total / len(out))
		}
		go func() {
			_ = s.publisher.CapabilityUpdated(context.Background(), candidateID, overallScore, now)
		}()
	}

	return out, nil
}
