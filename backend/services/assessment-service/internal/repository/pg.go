package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/assessment-service/gen"
	"github.com/skills-first/platform/services/assessment-service/internal/domain"
)

// --- AssessmentRepo ---

type pgAssessmentRepo struct {
	pool *pgxpool.Pool
	q    *gen.Queries
}

func NewAssessmentRepo(pool *pgxpool.Pool) AssessmentRepo {
	return &pgAssessmentRepo{pool: pool, q: gen.New(pool)}
}

func (r *pgAssessmentRepo) CreateAssessment(ctx context.Context, ast *domain.Assessment) (*domain.Assessment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("CreateAssessment.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	createdAt := pgtype.Timestamptz{}
	if !ast.CreatedAt.IsZero() {
		createdAt = pgtype.Timestamptz{Time: ast.CreatedAt, Valid: true}
	}

	row, err := q.CreateAssessmentRow(ctx, gen.CreateAssessmentRowParams{
		Column1:         ast.ID,
		Title:           ast.Title,
		Description:     ast.Description,
		Difficulty:      int32(ast.Difficulty),
		DurationMinutes: int32(ast.DurationMinutes),
		Category:        ast.Category,
		Column7:         createdAt,
	})
	if err != nil {
		return nil, fmt.Errorf("insert assessment: %w", err)
	}
	ast.ID = row.ID
	ast.CreatedAt = row.CreatedAt.Time

	for _, dim := range ast.Dimensions {
		if err := q.InsertAssessmentDimension(ctx, gen.InsertAssessmentDimensionParams{
			AssessmentID: ast.ID,
			Dimension:    dim,
		}); err != nil {
			return nil, fmt.Errorf("insert dimension %s: %w", dim, err)
		}
	}

	for _, t := range ast.Tasks {
		taskRow, err := q.CreateTask(ctx, gen.CreateTaskParams{
			Column1:        t.ID,
			AssessmentID:   ast.ID,
			Description:    t.Description,
			Order:          int32(t.Order),
			SubmissionType: t.SubmissionType,
		})
		if err != nil {
			return nil, fmt.Errorf("insert task: %w", err)
		}
		t.ID = taskRow.ID
		t.AssessmentID = ast.ID
	}

	for _, res := range ast.Resources {
		resRow, err := q.CreateResource(ctx, gen.CreateResourceParams{
			Column1:      res.ID,
			AssessmentID: ast.ID,
			Name:         res.Name,
			Type:         res.Type,
			Content:      res.Content,
		})
		if err != nil {
			return nil, fmt.Errorf("insert resource: %w", err)
		}
		res.ID = resRow.ID
		res.AssessmentID = ast.ID
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("CreateAssessment.Commit: %w", err)
	}
	return ast, nil
}

func (r *pgAssessmentRepo) GetAssessmentByID(ctx context.Context, id string) (*domain.Assessment, error) {
	row, err := r.q.GetAssessmentByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAssessmentNotFound
		}
		return nil, fmt.Errorf("GetAssessmentByID: %w", err)
	}
	ast := toDomainAssessment(row)

	dims, err := r.q.ListDimensionsByAssessment(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("query dimensions: %w", err)
	}
	ast.Dimensions = dims

	taskRows, err := r.q.ListTasksByAssessment(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	ast.Tasks = make([]*domain.Task, 0, len(taskRows))
	for _, t := range taskRows {
		ast.Tasks = append(ast.Tasks, toDomainTask(t))
	}

	resRows, err := r.q.ListResourcesByAssessment(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("query resources: %w", err)
	}
	ast.Resources = make([]*domain.Resource, 0, len(resRows))
	for _, res := range resRows {
		ast.Resources = append(ast.Resources, toDomainResource(res))
	}

	return ast, nil
}

func (r *pgAssessmentRepo) ListAssessments(ctx context.Context, category string, minDiff, maxDiff int, limit, offset int) ([]*domain.Assessment, int64, error) {
	total, err := r.q.CountAssessments(ctx, gen.CountAssessmentsParams{
		Column1: category,
		Column2: int32(minDiff),
		Column3: int32(maxDiff),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count assessments: %w", err)
	}

	rows, err := r.q.ListAssessments(ctx, gen.ListAssessmentsParams{
		Column1: category,
		Column2: int32(minDiff),
		Column3: int32(maxDiff),
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list assessments: %w", err)
	}

	out := make([]*domain.Assessment, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainAssessment(row))
	}

	if len(out) > 0 {
		ids := make([]string, len(out))
		for i, ast := range out {
			ids[i] = ast.ID
		}
		dimRows, err := r.q.BatchListDimensionsByAssessments(ctx, ids)
		if err != nil {
			return nil, 0, fmt.Errorf("batch load dimensions: %w", err)
		}
		dimMap := make(map[string][]string, len(out))
		for _, d := range dimRows {
			dimMap[d.AssessmentID] = append(dimMap[d.AssessmentID], d.Dimension)
		}
		for _, ast := range out {
			ast.Dimensions = dimMap[ast.ID]
		}
	}

	return out, total, nil
}

// --- SubmissionRepo ---

type pgSubmissionRepo struct {
	pool *pgxpool.Pool
	q    *gen.Queries
}

func NewSubmissionRepo(pool *pgxpool.Pool) SubmissionRepo {
	return &pgSubmissionRepo{pool: pool, q: gen.New(pool)}
}

func (r *pgSubmissionRepo) CreateSubmission(ctx context.Context, sub *domain.Submission) (*domain.Submission, error) {
	startedAt := sub.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}
	row, err := r.q.CreateSubmission(ctx, gen.CreateSubmissionParams{
		Column1:      sub.ID,
		AssessmentID: sub.AssessmentID,
		CandidateID:  sub.CandidateID,
		Status:       sub.Status,
		StartedAt:    pgtype.Timestamptz{Time: startedAt, Valid: true},
		SubmittedAt:  pgtype.Timestamptz{},
	})
	if err != nil {
		return nil, fmt.Errorf("CreateSubmission: %w", err)
	}
	sub.ID = row.ID
	sub.StartedAt = row.StartedAt.Time
	return sub, nil
}

func (r *pgSubmissionRepo) GetSubmissionByID(ctx context.Context, id string) (*domain.Submission, error) {
	row, err := r.q.GetSubmissionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSubmissionNotFound
		}
		return nil, fmt.Errorf("GetSubmissionByID: %w", err)
	}
	sub := toDomainSubmission(row)

	tsRows, err := r.q.ListTaskSubmissionsBySubmission(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("query task submissions: %w", err)
	}
	sub.TaskSubmissions = make([]*domain.TaskSubmission, 0, len(tsRows))
	for _, ts := range tsRows {
		sub.TaskSubmissions = append(sub.TaskSubmissions, toDomainTaskSubmission(ts))
	}

	return sub, nil
}

func (r *pgSubmissionRepo) ListSubmissionsByCandidateID(ctx context.Context, candidateID string, limit, offset int) ([]*domain.Submission, int64, error) {
	total, err := r.q.CountSubmissionsByCandidateID(ctx, candidateID)
	if err != nil {
		return nil, 0, fmt.Errorf("count submissions: %w", err)
	}

	rows, err := r.q.ListSubmissionsByCandidateID(ctx, gen.ListSubmissionsByCandidateIDParams{
		CandidateID: candidateID,
		Limit:       int32(limit),
		Offset:      int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list submissions: %w", err)
	}

	out := make([]*domain.Submission, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainSubmission(row))
	}

	if len(out) > 0 {
		subIDs := make([]string, len(out))
		for i, sub := range out {
			subIDs[i] = sub.ID
		}
		tsRows, err := r.q.BatchListTaskSubmissionsBySubmissions(ctx, subIDs)
		if err != nil {
			return nil, 0, fmt.Errorf("batch load task submissions: %w", err)
		}
		tsMap := make(map[string][]*domain.TaskSubmission, len(out))
		for _, ts := range tsRows {
			tsMap[ts.SubmissionID] = append(tsMap[ts.SubmissionID], toDomainTaskSubmission(ts))
		}
		for _, sub := range out {
			sub.TaskSubmissions = tsMap[sub.ID]
		}
	}

	return out, total, nil
}

func (r *pgSubmissionRepo) UpdateSubmission(ctx context.Context, sub *domain.Submission) (*domain.Submission, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("UpdateSubmission.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	var submittedAt pgtype.Timestamptz
	if sub.SubmittedAt != nil {
		submittedAt = pgtype.Timestamptz{Time: *sub.SubmittedAt, Valid: true}
	}

	if err := q.UpdateSubmissionStatus(ctx, gen.UpdateSubmissionStatusParams{
		Status:      sub.Status,
		SubmittedAt: submittedAt,
		ID:          sub.ID,
	}); err != nil {
		return nil, fmt.Errorf("update submission row: %w", err)
	}

	for _, ts := range sub.TaskSubmissions {
		tsID, err := q.UpsertTaskSubmission(ctx, gen.UpsertTaskSubmissionParams{
			SubmissionID:   sub.ID,
			TaskID:         ts.TaskID,
			Content:        ts.Content,
			SubmissionType: ts.SubmissionType,
		})
		if err != nil {
			return nil, fmt.Errorf("upsert task submission (task_id: %s): %w", ts.TaskID, err)
		}
		ts.ID = tsID
		ts.SubmissionID = sub.ID
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("UpdateSubmission.Commit: %w", err)
	}
	return sub, nil
}

// --- domain mappers ---

func toDomainAssessment(r gen.Assessment) *domain.Assessment {
	return &domain.Assessment{
		ID:              r.ID,
		Title:           r.Title,
		Description:     r.Description,
		Difficulty:      int(r.Difficulty),
		DurationMinutes: int(r.DurationMinutes),
		Category:        r.Category,
		CreatedAt:       r.CreatedAt.Time,
	}
}

func toDomainTask(r gen.Task) *domain.Task {
	return &domain.Task{
		ID:             r.ID,
		AssessmentID:   r.AssessmentID,
		Description:    r.Description,
		Order:          int(r.Order),
		SubmissionType: r.SubmissionType,
	}
}

func toDomainResource(r gen.Resource) *domain.Resource {
	return &domain.Resource{
		ID:           r.ID,
		AssessmentID: r.AssessmentID,
		Name:         r.Name,
		Type:         r.Type,
		Content:      r.Content,
	}
}

func toDomainSubmission(r gen.Submission) *domain.Submission {
	sub := &domain.Submission{
		ID:          r.ID,
		AssessmentID: r.AssessmentID,
		CandidateID: r.CandidateID,
		Status:      r.Status,
		StartedAt:   r.StartedAt.Time,
	}
	if r.SubmittedAt.Valid {
		sub.SubmittedAt = &r.SubmittedAt.Time
	}
	return sub
}

func toDomainTaskSubmission(r gen.TaskSubmission) *domain.TaskSubmission {
	return &domain.TaskSubmission{
		ID:             r.ID,
		SubmissionID:   r.SubmissionID,
		TaskID:         r.TaskID,
		Content:        r.Content,
		SubmissionType: r.SubmissionType,
	}
}
