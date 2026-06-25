package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/services/candidate-service/internal/domain"
)

// --- CandidateRepo ---

type pgCandidateRepo struct{ pool *pgxpool.Pool }

func NewCandidateRepo(pool *pgxpool.Pool) CandidateRepo { return &pgCandidateRepo{pool: pool} }

func (r *pgCandidateRepo) Create(ctx context.Context, c *domain.Candidate) (*domain.Candidate, error) {
	const q = `
		INSERT INTO candidates (id, full_name, email, bio, location)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, full_name, email, bio, location, created_at, updated_at`
	out := &domain.Candidate{}
	err := r.pool.QueryRow(ctx, q, c.ID, c.FullName, c.Email, c.Bio, c.Location).Scan(
		&out.ID, &out.FullName, &out.Email, &out.Bio, &out.Location, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrCandidateExists
		}
		return nil, fmt.Errorf("Create candidate: %w", err)
	}
	return out, nil
}

func (r *pgCandidateRepo) GetByID(ctx context.Context, id string) (*domain.Candidate, error) {
	const q = `SELECT id, full_name, email, bio, location, created_at, updated_at FROM candidates WHERE id = $1`
	return r.scanCandidate(r.pool.QueryRow(ctx, q, id))
}

func (r *pgCandidateRepo) GetByEmail(ctx context.Context, email string) (*domain.Candidate, error) {
	const q = `SELECT id, full_name, email, bio, location, created_at, updated_at FROM candidates WHERE email = $1`
	return r.scanCandidate(r.pool.QueryRow(ctx, q, email))
}

func (r *pgCandidateRepo) Update(ctx context.Context, c *domain.Candidate) (*domain.Candidate, error) {
	const q = `
		UPDATE candidates SET bio = $2, location = $3, updated_at = now()
		WHERE id = $1
		RETURNING id, full_name, email, bio, location, created_at, updated_at`
	return r.scanCandidate(r.pool.QueryRow(ctx, q, c.ID, c.Bio, c.Location))
}

func (r *pgCandidateRepo) scanCandidate(row pgx.Row) (*domain.Candidate, error) {
	out := &domain.Candidate{}
	if err := row.Scan(&out.ID, &out.FullName, &out.Email, &out.Bio, &out.Location, &out.CreatedAt, &out.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCandidateNotFound
		}
		return nil, fmt.Errorf("scan candidate: %w", err)
	}
	return out, nil
}

// --- CapabilityRepo ---

type pgCapabilityRepo struct{ pool *pgxpool.Pool }

func NewCapabilityRepo(pool *pgxpool.Pool) CapabilityRepo { return &pgCapabilityRepo{pool: pool} }

func (r *pgCapabilityRepo) Upsert(ctx context.Context, s *domain.CapabilityScore) (*domain.CapabilityScore, error) {
	const q = `
		INSERT INTO capability_scores (candidate_id, dimension, score, confidence, evidence_count, last_evaluated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (candidate_id, dimension) DO UPDATE
		  SET score = EXCLUDED.score,
		      confidence = EXCLUDED.confidence,
		      evidence_count = capability_scores.evidence_count + 1,
		      last_evaluated_at = EXCLUDED.last_evaluated_at
		RETURNING id, candidate_id, dimension, score, confidence, evidence_count, last_evaluated_at`
	out := &domain.CapabilityScore{}
	var dim, conf string
	err := r.pool.QueryRow(ctx, q,
		s.CandidateID, s.Dimension.String(), s.Score, s.Confidence.String(), s.EvidenceCount, s.LastEvaluatedAt,
	).Scan(&out.ID, &out.CandidateID, &dim, &out.Score, &conf, &out.EvidenceCount, &out.LastEvaluatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert capability score: %w", err)
	}
	out.Dimension = commonv1.CapabilityDimension(commonv1.CapabilityDimension_value[dim])
	out.Confidence = commonv1.CapabilityConfidence(commonv1.CapabilityConfidence_value[conf])
	return out, nil
}

func (r *pgCapabilityRepo) ListByCandidate(ctx context.Context, candidateID string) ([]*domain.CapabilityScore, error) {
	const q = `SELECT id, candidate_id, dimension, score, confidence, evidence_count, last_evaluated_at FROM capability_scores WHERE candidate_id = $1`
	rows, err := r.pool.Query(ctx, q, candidateID)
	if err != nil {
		return nil, fmt.Errorf("list capability scores: %w", err)
	}
	defer rows.Close()
	var out []*domain.CapabilityScore
	for rows.Next() {
		s := &domain.CapabilityScore{}
		var dim, conf string
		if err := rows.Scan(&s.ID, &s.CandidateID, &dim, &s.Score, &conf, &s.EvidenceCount, &s.LastEvaluatedAt); err != nil {
			return nil, fmt.Errorf("scan capability score: %w", err)
		}
		s.Dimension = commonv1.CapabilityDimension(commonv1.CapabilityDimension_value[dim])
		s.Confidence = commonv1.CapabilityConfidence(commonv1.CapabilityConfidence_value[conf])
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *pgCapabilityRepo) GetByDimension(ctx context.Context, candidateID string, dim commonv1.CapabilityDimension) (*domain.CapabilityScore, error) {
	const q = `SELECT id, candidate_id, dimension, score, confidence, evidence_count, last_evaluated_at FROM capability_scores WHERE candidate_id = $1 AND dimension = $2`
	s := &domain.CapabilityScore{}
	var dimStr, confStr string
	err := r.pool.QueryRow(ctx, q, candidateID, dim.String()).Scan(
		&s.ID, &s.CandidateID, &dimStr, &s.Score, &confStr, &s.EvidenceCount, &s.LastEvaluatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("score not found")
		}
		return nil, fmt.Errorf("get capability score by dimension: %w", err)
	}
	s.Dimension = commonv1.CapabilityDimension(commonv1.CapabilityDimension_value[dimStr])
	s.Confidence = commonv1.CapabilityConfidence(commonv1.CapabilityConfidence_value[confStr])
	return s, nil
}

// --- SubmissionSummaryRepo ---

type pgSubmissionSummaryRepo struct{ pool *pgxpool.Pool }

func NewSubmissionSummaryRepo(pool *pgxpool.Pool) SubmissionSummaryRepo {
	return &pgSubmissionSummaryRepo{pool: pool}
}

func (r *pgSubmissionSummaryRepo) Upsert(ctx context.Context, s *domain.SubmissionSummary) error {
	const q = `
		INSERT INTO submission_summaries (id, candidate_id, assessment_id, assessment_title, overall_score, submitted_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE
		  SET overall_score = EXCLUDED.overall_score`
	if _, err := r.pool.Exec(ctx, q, s.ID, s.CandidateID, s.AssessmentID, s.AssessmentTitle, s.OverallScore, s.SubmittedAt); err != nil {
		return fmt.Errorf("upsert submission summary: %w", err)
	}
	return nil
}

func (r *pgSubmissionSummaryRepo) ListByCandidate(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionSummary, int32, error) {
	const countQ = `SELECT COUNT(*) FROM submission_summaries WHERE candidate_id = $1`
	var total int32
	if err := r.pool.QueryRow(ctx, countQ, candidateID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count submission summaries: %w", err)
	}
	const q = `
		SELECT id, candidate_id, assessment_id, assessment_title, overall_score, submitted_at
		FROM submission_summaries WHERE candidate_id = $1
		ORDER BY submitted_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, q, candidateID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list submission summaries: %w", err)
	}
	defer rows.Close()
	var out []*domain.SubmissionSummary
	for rows.Next() {
		s := &domain.SubmissionSummary{}
		if err := rows.Scan(&s.ID, &s.CandidateID, &s.AssessmentID, &s.AssessmentTitle, &s.OverallScore, &s.SubmittedAt); err != nil {
			return nil, 0, fmt.Errorf("scan submission summary: %w", err)
		}
		out = append(out, s)
	}
	return out, total, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// ensure time is available for imports
var _ = time.Now
