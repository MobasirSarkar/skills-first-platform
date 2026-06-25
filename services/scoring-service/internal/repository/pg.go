package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/scoring-service/internal/domain"
)

type pgScoreRepo struct {
	pool *pgxpool.Pool
}

// NewScoreRepo constructs a Postgres-backed ScoreRepo.
func NewScoreRepo(pool *pgxpool.Pool) ScoreRepo {
	return &pgScoreRepo{pool: pool}
}

// CreateScore inserts a new submission score record.
func (r *pgScoreRepo) CreateScore(ctx context.Context, s *domain.SubmissionScore) (*domain.SubmissionScore, error) {
	const q = `
		INSERT INTO submission_scores (submission_id, candidate_id, overall_score, status, llm_provider, llm_model, evaluated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, submission_id, candidate_id, overall_score, status, llm_provider, llm_model, evaluated_at`

	row := r.pool.QueryRow(ctx, q,
		s.SubmissionID, s.CandidateID, s.OverallScore, string(s.Status), s.LlmProvider, s.LlmModel, s.EvaluatedAt,
	)
	out := &domain.SubmissionScore{}
	var statusStr string
	if err := row.Scan(
		&out.ID, &out.SubmissionID, &out.CandidateID, &out.OverallScore,
		&statusStr, &out.LlmProvider, &out.LlmModel, &out.EvaluatedAt,
	); err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrAlreadyEvaluated
		}
		return nil, fmt.Errorf("CreateScore: %w", err)
	}
	out.Status = domain.EvaluationStatus(statusStr)
	return out, nil
}

// GetScoreBySubmissionID retrieves a score record by the submission UUID, including dimension scores.
func (r *pgScoreRepo) GetScoreBySubmissionID(ctx context.Context, submissionID string) (*domain.SubmissionScore, error) {
	const qScore = `
		SELECT id, submission_id, candidate_id, overall_score, status, llm_provider, llm_model, evaluated_at
		FROM submission_scores WHERE submission_id = $1`

	out := &domain.SubmissionScore{}
	var statusStr string
	err := r.pool.QueryRow(ctx, qScore, submissionID).Scan(
		&out.ID, &out.SubmissionID, &out.CandidateID, &out.OverallScore,
		&statusStr, &out.LlmProvider, &out.LlmModel, &out.EvaluatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrScoreNotFound
		}
		return nil, fmt.Errorf("GetScoreBySubmissionID score: %w", err)
	}
	out.Status = domain.EvaluationStatus(statusStr)

	// Fetch dimension scores
	const qDimensions = `
		SELECT id, score_id, dimension, score, weight, reasoning
		FROM dimension_scores WHERE score_id = $1`

	rows, err := r.pool.Query(ctx, qDimensions, out.ID)
	if err != nil {
		return nil, fmt.Errorf("GetScoreBySubmissionID dimensions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d domain.DimensionScore
		if err := rows.Scan(&d.ID, &d.ScoreID, &d.Dimension, &d.Score, &d.Weight, &d.Reasoning); err != nil {
			return nil, fmt.Errorf("scan dimension score: %w", err)
		}
		out.DimensionScores = append(out.DimensionScores, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows dimension scores: %w", err)
	}

	return out, nil
}

// UpdateScore updates an existing score record and replaces its dimension scores.
func (r *pgScoreRepo) UpdateScore(ctx context.Context, s *domain.SubmissionScore) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("UpdateScore begin tx: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	const qUpdateScore = `
		UPDATE submission_scores
		SET overall_score = $1, status = $2, llm_provider = $3, llm_model = $4, evaluated_at = $5
		WHERE id = $6`

	res, err := tx.Exec(ctx, qUpdateScore,
		s.OverallScore, string(s.Status), s.LlmProvider, s.LlmModel, s.EvaluatedAt, s.ID,
	)
	if err != nil {
		return fmt.Errorf("update submission score: %w", err)
	}
	if res.RowsAffected() == 0 {
		err = domain.ErrScoreNotFound
		return err
	}

	// Delete old dimension scores (if any)
	const qDeleteDims = `DELETE FROM dimension_scores WHERE score_id = $1`
	if _, err = tx.Exec(ctx, qDeleteDims, s.ID); err != nil {
		return fmt.Errorf("delete old dimension scores: %w", err)
	}

	// Insert new dimension scores
	if len(s.DimensionScores) > 0 {
		const qInsertDim = `
			INSERT INTO dimension_scores (score_id, dimension, score, weight, reasoning)
			VALUES ($1, $2, $3, $4, $5)`
		
		for _, d := range s.DimensionScores {
			if _, err = tx.Exec(ctx, qInsertDim, s.ID, d.Dimension, d.Score, d.Weight, d.Reasoning); err != nil {
				return fmt.Errorf("insert dimension score: %w", err)
			}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("UpdateScore commit tx: %w", err)
	}
	return nil
}

// GetScoresByCandidateID retrieves a paginated list of scores for a candidate.
func (r *pgScoreRepo) GetScoresByCandidateID(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionScore, int32, error) {
	// First get total count
	const qCount = `SELECT COUNT(*) FROM submission_scores WHERE candidate_id = $1`
	var total int32
	if err := r.pool.QueryRow(ctx, qCount, candidateID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("GetScoresByCandidateID count: %w", err)
	}

	if total == 0 {
		return nil, 0, nil
	}

	// Fetch scores
	const qScores = `
		SELECT id, submission_id, candidate_id, overall_score, status, llm_provider, llm_model, evaluated_at
		FROM submission_scores
		WHERE candidate_id = $1
		ORDER BY evaluated_at DESC NULLS LAST, id DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, qScores, candidateID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("GetScoresByCandidateID query: %w", err)
	}
	defer rows.Close()

	var scores []*domain.SubmissionScore
	for rows.Next() {
		out := &domain.SubmissionScore{}
		var statusStr string
		if err := rows.Scan(
			&out.ID, &out.SubmissionID, &out.CandidateID, &out.OverallScore,
			&statusStr, &out.LlmProvider, &out.LlmModel, &out.EvaluatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("GetScoresByCandidateID scan: %w", err)
		}
		out.Status = domain.EvaluationStatus(statusStr)
		scores = append(scores, out)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("GetScoresByCandidateID rows: %w", err)
	}

	// For each score, load its dimension scores
	for _, s := range scores {
		const qDimensions = `
			SELECT id, score_id, dimension, score, weight, reasoning
			FROM dimension_scores WHERE score_id = $1`

		dimRows, err := r.pool.Query(ctx, qDimensions, s.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("GetScoresByCandidateID dims query for %s: %w", s.ID, err)
		}

		for dimRows.Next() {
			var d domain.DimensionScore
			if err := dimRows.Scan(&d.ID, &d.ScoreID, &d.Dimension, &d.Score, &d.Weight, &d.Reasoning); err != nil {
				dimRows.Close()
				return nil, 0, fmt.Errorf("scan dimension score: %w", err)
			}
			s.DimensionScores = append(s.DimensionScores, d)
		}
		dimRows.Close()
	}

	return scores, total, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
