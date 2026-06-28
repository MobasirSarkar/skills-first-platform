package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/scoring-service/gen"
	"github.com/skills-first/platform/services/scoring-service/internal/domain"
)

type pgScoreRepo struct {
	pool *pgxpool.Pool
	q    *gen.Queries
}

func NewScoreRepo(pool *pgxpool.Pool) ScoreRepo {
	return &pgScoreRepo{pool: pool, q: gen.New(pool)}
}

func (r *pgScoreRepo) CreateScore(ctx context.Context, s *domain.SubmissionScore) (*domain.SubmissionScore, error) {
	var evaluatedAt pgtype.Timestamptz
	if s.EvaluatedAt != nil {
		evaluatedAt = pgtype.Timestamptz{Time: *s.EvaluatedAt, Valid: true}
	}
	row, err := r.q.CreateScore(ctx, gen.CreateScoreParams{
		SubmissionID: s.SubmissionID,
		CandidateID:  s.CandidateID,
		OverallScore: int32(s.OverallScore),
		Status:       string(s.Status),
		LlmProvider:  s.LlmProvider,
		LlmModel:     s.LlmModel,
		EvaluatedAt:  evaluatedAt,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, domain.ErrAlreadyEvaluated
		}
		return nil, fmt.Errorf("CreateScore: %w", err)
	}
	return toDomainScore(row), nil
}

func (r *pgScoreRepo) GetScoreBySubmissionID(ctx context.Context, submissionID string) (*domain.SubmissionScore, error) {
	row, err := r.q.GetScoreBySubmissionID(ctx, submissionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrScoreNotFound
		}
		return nil, fmt.Errorf("GetScoreBySubmissionID: %w", err)
	}
	out := toDomainScore(row)

	dimRows, err := r.q.ListDimensionScoresByScoreID(ctx, out.ID)
	if err != nil {
		return nil, fmt.Errorf("GetScoreBySubmissionID dimensions: %w", err)
	}
	out.DimensionScores = make([]domain.DimensionScore, 0, len(dimRows))
	for _, d := range dimRows {
		out.DimensionScores = append(out.DimensionScores, toDomainDimensionScore(d))
	}

	return out, nil
}

func (r *pgScoreRepo) UpdateScore(ctx context.Context, s *domain.SubmissionScore) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("UpdateScore.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	var evaluatedAt pgtype.Timestamptz
	if s.EvaluatedAt != nil {
		evaluatedAt = pgtype.Timestamptz{Time: *s.EvaluatedAt, Valid: true}
	}

	if err := q.UpdateScore(ctx, gen.UpdateScoreParams{
		OverallScore: int32(s.OverallScore),
		Status:       string(s.Status),
		LlmProvider:  s.LlmProvider,
		LlmModel:     s.LlmModel,
		EvaluatedAt:  evaluatedAt,
		ID:           s.ID,
	}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrScoreNotFound
		}
		return fmt.Errorf("update submission score: %w", err)
	}

	if err := q.DeleteDimensionScoresByScoreID(ctx, s.ID); err != nil {
		return fmt.Errorf("delete old dimension scores: %w", err)
	}

	for _, d := range s.DimensionScores {
		if err := q.InsertDimensionScore(ctx, gen.InsertDimensionScoreParams{
			ScoreID:   s.ID,
			Dimension: d.Dimension,
			Score:     int32(d.Score),
			Weight:    d.Weight,
			Reasoning: d.Reasoning,
		}); err != nil {
			return fmt.Errorf("insert dimension score: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("UpdateScore.Commit: %w", err)
	}
	return nil
}

func (r *pgScoreRepo) GetScoresByCandidateID(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionScore, int32, error) {
	total, err := r.q.CountScoresByCandidateID(ctx, candidateID)
	if err != nil {
		return nil, 0, fmt.Errorf("GetScoresByCandidateID count: %w", err)
	}
	if total == 0 {
		return nil, 0, nil
	}

	rows, err := r.q.ListScoresByCandidateID(ctx, gen.ListScoresByCandidateIDParams{
		CandidateID: candidateID,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("GetScoresByCandidateID list: %w", err)
	}

	out := make([]*domain.SubmissionScore, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainScore(row))
	}

	if len(out) > 0 {
		scoreIDs := make([]string, len(out))
		for i, s := range out {
			scoreIDs[i] = s.ID
		}
		dimRows, err := r.q.BatchListDimensionScoresByScoreIDs(ctx, scoreIDs)
		if err != nil {
			return nil, 0, fmt.Errorf("GetScoresByCandidateID batch dims: %w", err)
		}
		dimMap := make(map[string][]domain.DimensionScore, len(out))
		for _, d := range dimRows {
			dimMap[d.ScoreID] = append(dimMap[d.ScoreID], toDomainDimensionScore(d))
		}
		for _, s := range out {
			s.DimensionScores = dimMap[s.ID]
		}
	}

	return out, int32(total), nil
}

func toDomainScore(r gen.SubmissionScore) *domain.SubmissionScore {
	out := &domain.SubmissionScore{
		ID:           r.ID,
		SubmissionID: r.SubmissionID,
		CandidateID:  r.CandidateID,
		OverallScore: int(r.OverallScore),
		Status:       domain.EvaluationStatus(r.Status),
		LlmProvider:  r.LlmProvider,
		LlmModel:     r.LlmModel,
	}
	if r.EvaluatedAt.Valid {
		out.EvaluatedAt = &r.EvaluatedAt.Time
	}
	return out
}

func toDomainDimensionScore(r gen.DimensionScore) domain.DimensionScore {
	return domain.DimensionScore{
		ID:        r.ID,
		ScoreID:   r.ScoreID,
		Dimension: r.Dimension,
		Score:     int(r.Score),
		Weight:    r.Weight,
		Reasoning: r.Reasoning,
	}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
