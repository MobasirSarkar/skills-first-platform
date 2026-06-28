package repository

import (
	"context"

	"github.com/skills-first/platform/services/scoring-service/internal/domain"
)

// ScoreRepo defines the interface for persisting submission and dimension scores.
type ScoreRepo interface {
	// CreateScore inserts a new submission score record, typically in PENDING state.
	CreateScore(ctx context.Context, s *domain.SubmissionScore) (*domain.SubmissionScore, error)

	// GetScoreBySubmissionID retrieves a score record by the submission UUID, including dimension scores.
	GetScoreBySubmissionID(ctx context.Context, submissionID string) (*domain.SubmissionScore, error)

	// UpdateScore updates an existing score record (e.g. state, overall score, evaluated_at) and upserts/re-inserts dimension scores.
	UpdateScore(ctx context.Context, s *domain.SubmissionScore) error

	// GetScoresByCandidateID retrieves a paginated list of scores for a candidate, plus the total count.
	GetScoresByCandidateID(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionScore, int32, error)
}
