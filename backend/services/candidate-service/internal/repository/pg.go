package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/services/candidate-service/gen"
	"github.com/skills-first/platform/services/candidate-service/internal/domain"
)

// --- CandidateRepo ---

type pgCandidateRepo struct{ q *gen.Queries }

func NewCandidateRepo(pool *pgxpool.Pool) CandidateRepo { return &pgCandidateRepo{q: gen.New(pool)} }

func (r *pgCandidateRepo) Create(ctx context.Context, c *domain.Candidate) (*domain.Candidate, error) {
	row, err := r.q.CreateCandidate(ctx, gen.CreateCandidateParams{
		ID:       c.ID,
		FullName: c.FullName,
		Email:    c.Email,
		Bio:      c.Bio,
		Location: c.Location,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrCandidateExists
		}
		return nil, fmt.Errorf("Create candidate: %w", err)
	}
	return toDomainCandidate(row), nil
}

func (r *pgCandidateRepo) GetByID(ctx context.Context, id string) (*domain.Candidate, error) {
	row, err := r.q.GetCandidateByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCandidateNotFound
		}
		return nil, fmt.Errorf("GetByID: %w", err)
	}
	return toDomainCandidate(row), nil
}

func (r *pgCandidateRepo) GetByEmail(ctx context.Context, email string) (*domain.Candidate, error) {
	row, err := r.q.GetCandidateByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCandidateNotFound
		}
		return nil, fmt.Errorf("GetByEmail: %w", err)
	}
	return toDomainCandidate(row), nil
}

func (r *pgCandidateRepo) Update(ctx context.Context, c *domain.Candidate) (*domain.Candidate, error) {
	row, err := r.q.UpdateCandidate(ctx, gen.UpdateCandidateParams{
		ID:       c.ID,
		Bio:      c.Bio,
		Location: c.Location,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCandidateNotFound
		}
		return nil, fmt.Errorf("Update candidate: %w", err)
	}
	return toDomainCandidate(row), nil
}

// --- CapabilityRepo ---

type pgCapabilityRepo struct{ q *gen.Queries }

func NewCapabilityRepo(pool *pgxpool.Pool) CapabilityRepo {
	return &pgCapabilityRepo{q: gen.New(pool)}
}

func (r *pgCapabilityRepo) Upsert(ctx context.Context, s *domain.CapabilityScore) (*domain.CapabilityScore, error) {
	row, err := r.q.UpsertCapabilityScore(ctx, gen.UpsertCapabilityScoreParams{
		CandidateID:     s.CandidateID,
		Dimension:       s.Dimension.String(),
		Score:           int32(s.Score),
		Confidence:      s.Confidence.String(),
		EvidenceCount:   int32(s.EvidenceCount),
		LastEvaluatedAt: pgtype.Timestamptz{Time: s.LastEvaluatedAt, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("upsert capability score: %w", err)
	}
	return toDomainCapabilityScore(row), nil
}

func (r *pgCapabilityRepo) ListByCandidate(ctx context.Context, candidateID string) ([]*domain.CapabilityScore, error) {
	rows, err := r.q.ListCapabilityScoresByCandidate(ctx, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list capability scores: %w", err)
	}
	out := make([]*domain.CapabilityScore, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainCapabilityScore(row))
	}
	return out, nil
}

func (r *pgCapabilityRepo) GetByDimension(ctx context.Context, candidateID string, dim commonv1.CapabilityDimension) (*domain.CapabilityScore, error) {
	row, err := r.q.GetCapabilityScoreByDimension(ctx, gen.GetCapabilityScoreByDimensionParams{
		CandidateID: candidateID,
		Dimension:   dim.String(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("score not found")
		}
		return nil, fmt.Errorf("get capability score by dimension: %w", err)
	}
	return toDomainCapabilityScore(row), nil
}

// --- SubmissionSummaryRepo ---

type pgSubmissionSummaryRepo struct{ q *gen.Queries }

func NewSubmissionSummaryRepo(pool *pgxpool.Pool) SubmissionSummaryRepo {
	return &pgSubmissionSummaryRepo{q: gen.New(pool)}
}

func (r *pgSubmissionSummaryRepo) Upsert(ctx context.Context, s *domain.SubmissionSummary) error {
	if err := r.q.UpsertSubmissionSummary(ctx, gen.UpsertSubmissionSummaryParams{
		ID:              s.ID,
		CandidateID:     s.CandidateID,
		AssessmentID:    s.AssessmentID,
		AssessmentTitle: s.AssessmentTitle,
		OverallScore:    int32(s.OverallScore),
		SubmittedAt:     pgtype.Timestamptz{Time: s.SubmittedAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("upsert submission summary: %w", err)
	}
	return nil
}

func (r *pgSubmissionSummaryRepo) ListByCandidate(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionSummary, int32, error) {
	total, err := r.q.CountSubmissionSummariesByCandidate(ctx, candidateID)
	if err != nil {
		return nil, 0, fmt.Errorf("count submission summaries: %w", err)
	}
	rows, err := r.q.ListSubmissionSummariesByCandidate(ctx, gen.ListSubmissionSummariesByCandidateParams{
		CandidateID: candidateID,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list submission summaries: %w", err)
	}
	out := make([]*domain.SubmissionSummary, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainSubmissionSummary(row))
	}
	return out, int32(total), nil
}

// --- domain mappers ---

func toDomainCandidate(r gen.Candidate) *domain.Candidate {
	return &domain.Candidate{
		ID:        r.ID,
		FullName:  r.FullName,
		Email:     r.Email,
		Bio:       r.Bio,
		Location:  r.Location,
		CreatedAt: r.CreatedAt.Time,
		UpdatedAt: r.UpdatedAt.Time,
	}
}

func toDomainCapabilityScore(r gen.CapabilityScore) *domain.CapabilityScore {
	return &domain.CapabilityScore{
		ID:              r.ID,
		CandidateID:     r.CandidateID,
		Dimension:       commonv1.CapabilityDimension(commonv1.CapabilityDimension_value[r.Dimension]),
		Score:           int(r.Score),
		Confidence:      commonv1.CapabilityConfidence(commonv1.CapabilityConfidence_value[r.Confidence]),
		EvidenceCount:   int(r.EvidenceCount),
		LastEvaluatedAt: r.LastEvaluatedAt.Time,
	}
}

func toDomainSubmissionSummary(r gen.SubmissionSummary) *domain.SubmissionSummary {
	return &domain.SubmissionSummary{
		ID:              r.ID,
		CandidateID:     r.CandidateID,
		AssessmentID:    r.AssessmentID,
		AssessmentTitle: r.AssessmentTitle,
		OverallScore:    int(r.OverallScore),
		SubmittedAt:     r.SubmittedAt.Time,
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
