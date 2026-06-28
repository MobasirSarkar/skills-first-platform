package repository

import (
	"context"

	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/services/candidate-service/internal/domain"
)

type CandidateRepo interface {
	Create(ctx context.Context, c *domain.Candidate) (*domain.Candidate, error)
	GetByID(ctx context.Context, id string) (*domain.Candidate, error)
	GetByEmail(ctx context.Context, email string) (*domain.Candidate, error)
	Update(ctx context.Context, c *domain.Candidate) (*domain.Candidate, error)
}

type CapabilityRepo interface {
	Upsert(ctx context.Context, score *domain.CapabilityScore) (*domain.CapabilityScore, error)
	ListByCandidate(ctx context.Context, candidateID string) ([]*domain.CapabilityScore, error)
	GetByDimension(ctx context.Context, candidateID string, dim commonv1.CapabilityDimension) (*domain.CapabilityScore, error)
}

type SubmissionSummaryRepo interface {
	Upsert(ctx context.Context, s *domain.SubmissionSummary) error
	ListByCandidate(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionSummary, int32, error)
}
