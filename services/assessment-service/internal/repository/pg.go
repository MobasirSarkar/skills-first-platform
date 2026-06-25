package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/assessment-service/internal/domain"
)

type pgAssessmentRepo struct {
	pool *pgxpool.Pool
}

// NewAssessmentRepo creates a Postgres-backed AssessmentRepo.
func NewAssessmentRepo(pool *pgxpool.Pool) AssessmentRepo {
	return &pgAssessmentRepo{pool: pool}
}

func (r *pgAssessmentRepo) CreateAssessment(ctx context.Context, ast *domain.Assessment) (*domain.Assessment, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("CreateAssessment.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	const qAst = `
		INSERT INTO assessments (id, title, description, difficulty, duration_minutes, category, created_at)
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6, COALESCE($7, now()))
		RETURNING id, title, description, difficulty, duration_minutes, category, created_at`

	var dbID string
	var dbCreatedAt time.Time
	err = tx.QueryRow(ctx, qAst, ast.ID, ast.Title, ast.Description, ast.Difficulty, ast.DurationMinutes, ast.Category, ast.CreatedAt).Scan(
		&dbID, &ast.Title, &ast.Description, &ast.Difficulty, &ast.DurationMinutes, &ast.Category, &dbCreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert assessment: %w", err)
	}
	ast.ID = dbID
	ast.CreatedAt = dbCreatedAt

	if len(ast.Dimensions) > 0 {
		for _, dim := range ast.Dimensions {
			const qDim = `INSERT INTO assessment_dimensions (assessment_id, dimension) VALUES ($1, $2)`
			if _, err := tx.Exec(ctx, qDim, ast.ID, dim); err != nil {
				return nil, fmt.Errorf("insert dimension %s: %w", dim, err)
			}
		}
	}

	for _, t := range ast.Tasks {
		const qTask = `
			INSERT INTO tasks (id, assessment_id, description, "order", submission_type)
			VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5)
			RETURNING id`
		var tID string
		if err := tx.QueryRow(ctx, qTask, t.ID, ast.ID, t.Description, t.Order, t.SubmissionType).Scan(&tID); err != nil {
			return nil, fmt.Errorf("insert task: %w", err)
		}
		t.ID = tID
		t.AssessmentID = ast.ID
	}

	for _, res := range ast.Resources {
		const qRes = `
			INSERT INTO resources (id, assessment_id, name, type, content)
			VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5)
			RETURNING id`
		var rID string
		if err := tx.QueryRow(ctx, qRes, res.ID, ast.ID, res.Name, res.Type, res.Content).Scan(&rID); err != nil {
			return nil, fmt.Errorf("insert resource: %w", err)
		}
		res.ID = rID
		res.AssessmentID = ast.ID
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("CreateAssessment.Commit: %w", err)
	}
	return ast, nil
}

func (r *pgAssessmentRepo) GetAssessmentByID(ctx context.Context, id string) (*domain.Assessment, error) {
	const qAst = `
		SELECT id, title, description, difficulty, duration_minutes, category, created_at
		FROM assessments WHERE id = $1`

	ast := &domain.Assessment{}
	err := r.pool.QueryRow(ctx, qAst, id).Scan(
		&ast.ID, &ast.Title, &ast.Description, &ast.Difficulty, &ast.DurationMinutes, &ast.Category, &ast.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAssessmentNotFound
		}
		return nil, fmt.Errorf("GetAssessmentByID: %w", err)
	}

	const qDim = `SELECT dimension FROM assessment_dimensions WHERE assessment_id = $1`
	rowsDim, err := r.pool.Query(ctx, qDim, id)
	if err != nil {
		return nil, fmt.Errorf("query dimensions: %w", err)
	}
	defer rowsDim.Close()
	for rowsDim.Next() {
		var dim string
		if err := rowsDim.Scan(&dim); err != nil {
			return nil, fmt.Errorf("scan dimension: %w", err)
		}
		ast.Dimensions = append(ast.Dimensions, dim)
	}

	const qTask = `
		SELECT id, assessment_id, description, "order", submission_type
		FROM tasks WHERE assessment_id = $1 ORDER BY "order" ASC`
	rowsTask, err := r.pool.Query(ctx, qTask, id)
	if err != nil {
		return nil, fmt.Errorf("query tasks: %w", err)
	}
	defer rowsTask.Close()
	for rowsTask.Next() {
		t := &domain.Task{}
		if err := rowsTask.Scan(&t.ID, &t.AssessmentID, &t.Description, &t.Order, &t.SubmissionType); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		ast.Tasks = append(ast.Tasks, t)
	}

	const qRes = `
		SELECT id, assessment_id, name, type, content
		FROM resources WHERE assessment_id = $1`
	rowsRes, err := r.pool.Query(ctx, qRes, id)
	if err != nil {
		return nil, fmt.Errorf("query resources: %w", err)
	}
	defer rowsRes.Close()
	for rowsRes.Next() {
		res := &domain.Resource{}
		if err := rowsRes.Scan(&res.ID, &res.AssessmentID, &res.Name, &res.Type, &res.Content); err != nil {
			return nil, fmt.Errorf("scan resource: %w", err)
		}
		ast.Resources = append(ast.Resources, res)
	}

	return ast, nil
}

func (r *pgAssessmentRepo) ListAssessments(ctx context.Context, category string, minDiff, maxDiff int, limit, offset int) ([]*domain.Assessment, int64, error) {
	where := "WHERE 1=1"
	var args []any
	argIdx := 1

	if category != "" && category != "ASSESSMENT_CATEGORY_UNSPECIFIED" {
		where += fmt.Sprintf(" AND category = $%d", argIdx)
		args = append(args, category)
		argIdx++
	}
	if minDiff > 0 {
		where += fmt.Sprintf(" AND difficulty >= $%d", argIdx)
		args = append(args, minDiff)
		argIdx++
	}
	if maxDiff > 0 {
		where += fmt.Sprintf(" AND difficulty <= $%d", argIdx)
		args = append(args, maxDiff)
		argIdx++
	}

	countQuery := "SELECT COUNT(*) FROM assessments " + where
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count assessments: %w", err)
	}

	listQuery := fmt.Sprintf(`
		SELECT id, title, description, difficulty, duration_minutes, category, created_at
		FROM assessments
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, where, argIdx, argIdx+1)

	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list assessments: %w", err)
	}
	defer rows.Close()

	var out []*domain.Assessment
	for rows.Next() {
		ast := &domain.Assessment{}
		err := rows.Scan(&ast.ID, &ast.Title, &ast.Description, &ast.Difficulty, &ast.DurationMinutes, &ast.Category, &ast.CreatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("scan listed assessment: %w", err)
		}

		dimRows, err := r.pool.Query(ctx, "SELECT dimension FROM assessment_dimensions WHERE assessment_id = $1", ast.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("load dimensions for list: %w", err)
		}
		for dimRows.Next() {
			var dim string
			if err := dimRows.Scan(&dim); err != nil {
				dimRows.Close()
				return nil, 0, fmt.Errorf("scan dimension: %w", err)
			}
			ast.Dimensions = append(ast.Dimensions, dim)
		}
		dimRows.Close()

		out = append(out, ast)
	}

	return out, total, nil
}

type pgSubmissionRepo struct {
	pool *pgxpool.Pool
}

// NewSubmissionRepo creates a Postgres-backed SubmissionRepo.
func NewSubmissionRepo(pool *pgxpool.Pool) SubmissionRepo {
	return &pgSubmissionRepo{pool: pool}
}

func (r *pgSubmissionRepo) CreateSubmission(ctx context.Context, sub *domain.Submission) (*domain.Submission, error) {
	const q = `
		INSERT INTO submissions (id, assessment_id, candidate_id, status, started_at, submitted_at)
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()), $2, $3, $4, $5, $6)
		RETURNING id, started_at`

	var dbID string
	var dbStartedAt time.Time
	err := r.pool.QueryRow(ctx, q, sub.ID, sub.AssessmentID, sub.CandidateID, sub.Status, sub.StartedAt, sub.SubmittedAt).Scan(
		&dbID, &dbStartedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateSubmission: %w", err)
	}
	sub.ID = dbID
	sub.StartedAt = dbStartedAt
	return sub, nil
}

func (r *pgSubmissionRepo) GetSubmissionByID(ctx context.Context, id string) (*domain.Submission, error) {
	const q = `
		SELECT id, assessment_id, candidate_id, status, started_at, submitted_at
		FROM submissions WHERE id = $1`

	sub := &domain.Submission{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&sub.ID, &sub.AssessmentID, &sub.CandidateID, &sub.Status, &sub.StartedAt, &sub.SubmittedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSubmissionNotFound
		}
		return nil, fmt.Errorf("GetSubmissionByID: %w", err)
	}

	const qTS = `
		SELECT id, submission_id, task_id, content, submission_type
		FROM task_submissions WHERE submission_id = $1`

	rows, err := r.pool.Query(ctx, qTS, id)
	if err != nil {
		return nil, fmt.Errorf("query task submissions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		ts := &domain.TaskSubmission{}
		if err := rows.Scan(&ts.ID, &ts.SubmissionID, &ts.TaskID, &ts.Content, &ts.SubmissionType); err != nil {
			return nil, fmt.Errorf("scan task submission: %w", err)
		}
		sub.TaskSubmissions = append(sub.TaskSubmissions, ts)
	}

	return sub, nil
}

func (r *pgSubmissionRepo) ListSubmissionsByCandidateID(ctx context.Context, candidateID string, limit, offset int) ([]*domain.Submission, int64, error) {
	const qCount = `SELECT COUNT(*) FROM submissions WHERE candidate_id = $1`
	var total int64
	if err := r.pool.QueryRow(ctx, qCount, candidateID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count submissions: %w", err)
	}

	const qList = `
		SELECT id, assessment_id, candidate_id, status, started_at, submitted_at
		FROM submissions
		WHERE candidate_id = $1
		ORDER BY started_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, qList, candidateID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list submissions: %w", err)
	}
	defer rows.Close()

	var out []*domain.Submission
	for rows.Next() {
		sub := &domain.Submission{}
		err := rows.Scan(&sub.ID, &sub.AssessmentID, &sub.CandidateID, &sub.Status, &sub.StartedAt, &sub.SubmittedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("scan submission: %w", err)
		}

		tsRows, err := r.pool.Query(ctx, `
			SELECT id, submission_id, task_id, content, submission_type
			FROM task_submissions WHERE submission_id = $1`, sub.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("load task submissions for list: %w", err)
		}
		for tsRows.Next() {
			ts := &domain.TaskSubmission{}
			if err := tsRows.Scan(&ts.ID, &ts.SubmissionID, &ts.TaskID, &ts.Content, &ts.SubmissionType); err != nil {
				tsRows.Close()
				return nil, 0, fmt.Errorf("scan task submission: %w", err)
			}
			sub.TaskSubmissions = append(sub.TaskSubmissions, ts)
		}
		tsRows.Close()

		out = append(out, sub)
	}

	return out, total, nil
}

func (r *pgSubmissionRepo) UpdateSubmission(ctx context.Context, sub *domain.Submission) (*domain.Submission, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("UpdateSubmission.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	const qSub = `
		UPDATE submissions
		SET status = $1, submitted_at = $2
		WHERE id = $3`

	if _, err := tx.Exec(ctx, qSub, sub.Status, sub.SubmittedAt, sub.ID); err != nil {
		return nil, fmt.Errorf("update submission row: %w", err)
	}

	for _, ts := range sub.TaskSubmissions {
		const qTS = `
			INSERT INTO task_submissions (submission_id, task_id, content, submission_type)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (submission_id, task_id)
			DO UPDATE SET content = EXCLUDED.content, submission_type = EXCLUDED.submission_type
			RETURNING id`
		var dbID string
		err := tx.QueryRow(ctx, qTS, sub.ID, ts.TaskID, ts.Content, ts.SubmissionType).Scan(&dbID)
		if err != nil {
			return nil, fmt.Errorf("upsert task submission (task_id: %s): %w", ts.TaskID, err)
		}
		ts.ID = dbID
		ts.SubmissionID = sub.ID
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("UpdateSubmission.Commit: %w", err)
	}

	return sub, nil
}
