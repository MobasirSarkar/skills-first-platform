package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/recruiter-service/internal/domain"
)

type pgRepo struct {
	pool *pgxpool.Pool
}

// NewRepository creates a Postgres-backed Repository.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepo{pool: pool}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *pgRepo) CreateCompany(ctx context.Context, c *domain.Company) (*domain.Company, error) {
	const q = `
		INSERT INTO companies (recruiter_user_id, name, website, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, recruiter_user_id, name, website, description, created_at`
	out := &domain.Company{}
	err := r.pool.QueryRow(ctx, q, c.RecruiterUserID, c.Name, c.Website, c.Description).Scan(
		&out.ID, &out.RecruiterUserID, &out.Name, &out.Website, &out.Description, &out.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateCompany: %w", err)
	}
	return out, nil
}

func (r *pgRepo) GetCompany(ctx context.Context, id string) (*domain.Company, error) {
	const q = `
		SELECT id, recruiter_user_id, name, website, description, created_at
		FROM companies WHERE id = $1`
	out := &domain.Company{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&out.ID, &out.RecruiterUserID, &out.Name, &out.Website, &out.Description, &out.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCompanyNotFound
		}
		return nil, fmt.Errorf("GetCompany: %w", err)
	}
	return out, nil
}

func (r *pgRepo) UpdateCompany(ctx context.Context, c *domain.Company) (*domain.Company, error) {
	const q = `
		UPDATE companies
		SET name = $1, website = $2, description = $3
		WHERE id = $4
		RETURNING id, recruiter_user_id, name, website, description, created_at`
	out := &domain.Company{}
	err := r.pool.QueryRow(ctx, q, c.Name, c.Website, c.Description, c.ID).Scan(
		&out.ID, &out.RecruiterUserID, &out.Name, &out.Website, &out.Description, &out.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCompanyNotFound
		}
		return nil, fmt.Errorf("UpdateCompany: %w", err)
	}
	return out, nil
}

func (r *pgRepo) CreateJob(ctx context.Context, j *domain.Job) (*domain.Job, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("CreateJob begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Verify company exists
	var exists bool
	err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM companies WHERE id = $1)", j.CompanyID).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("CreateJob check company: %w", err)
	}
	if !exists {
		return nil, domain.ErrCompanyNotFound
	}

	const qJob = `
		INSERT INTO jobs (company_id, title, description, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, company_id, title, description, status, created_at`
	out := &domain.Job{}
	var status string
	err = tx.QueryRow(ctx, qJob, j.CompanyID, j.Title, j.Description, string(j.Status)).Scan(
		&out.ID, &out.CompanyID, &out.Title, &out.Description, &status, &out.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CreateJob insert job: %w", err)
	}
	out.Status = domain.JobStatus(status)

	// Insert requirements
	if len(j.Requirements) > 0 {
		out.Requirements = make([]domain.JobRequirement, 0, len(j.Requirements))
		const qReq = `
			INSERT INTO job_requirements (job_id, dimension, min_score, required)
			VALUES ($1, $2, $3, $4)
			RETURNING id, job_id, dimension, min_score, required`
		for _, req := range j.Requirements {
			var rOut domain.JobRequirement
			err = tx.QueryRow(ctx, qReq, out.ID, req.Dimension, req.MinScore, req.Required).Scan(
				&rOut.ID, &rOut.JobID, &rOut.Dimension, &rOut.MinScore, &rOut.Required,
			)
			if err != nil {
				return nil, fmt.Errorf("CreateJob insert requirement: %w", err)
			}
			out.Requirements = append(out.Requirements, rOut)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("CreateJob commit tx: %w", err)
	}

	return out, nil
}

func (r *pgRepo) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	const qJob = `
		SELECT id, company_id, title, description, status, created_at
		FROM jobs WHERE id = $1`
	out := &domain.Job{}
	var status string
	err := r.pool.QueryRow(ctx, qJob, id).Scan(
		&out.ID, &out.CompanyID, &out.Title, &out.Description, &status, &out.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrJobNotFound
		}
		return nil, fmt.Errorf("GetJob query job: %w", err)
	}
	out.Status = domain.JobStatus(status)

	// Get requirements
	const qReqs = `
		SELECT id, job_id, dimension, min_score, required
		FROM job_requirements WHERE job_id = $1`
	rows, err := r.pool.Query(ctx, qReqs, id)
	if err != nil {
		return nil, fmt.Errorf("GetJob query requirements: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var req domain.JobRequirement
		if err := rows.Scan(&req.ID, &req.JobID, &req.Dimension, &req.MinScore, &req.Required); err != nil {
			return nil, fmt.Errorf("GetJob scan requirement: %w", err)
		}
		out.Requirements = append(out.Requirements, req)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetJob rows error: %w", err)
	}

	return out, nil
}

func (r *pgRepo) ListJobs(ctx context.Context, companyID string, status domain.JobStatus, offset, limit int) ([]*domain.Job, int, error) {
	var qJobs string
	var qCount string
	var args []any
	var countArgs []any

	if status != "" && status != domain.JobStatusUnspecified {
		qJobs = `
			SELECT id, company_id, title, description, status, created_at
			FROM jobs
			WHERE company_id = $1 AND status = $2
			ORDER BY created_at DESC
			LIMIT $3 OFFSET $4`
		qCount = `
			SELECT COUNT(*) FROM jobs WHERE company_id = $1 AND status = $2`
		args = []any{companyID, string(status), limit, offset}
		countArgs = []any{companyID, string(status)}
	} else {
		qJobs = `
			SELECT id, company_id, title, description, status, created_at
			FROM jobs
			WHERE company_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3`
		qCount = `
			SELECT COUNT(*) FROM jobs WHERE company_id = $1`
		args = []any{companyID, limit, offset}
		countArgs = []any{companyID}
	}

	var total int
	err := r.pool.QueryRow(ctx, qCount, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("ListJobs count: %w", err)
	}

	rows, err := r.pool.Query(ctx, qJobs, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("ListJobs query: %w", err)
	}
	defer rows.Close()

	var jobs []*domain.Job
	for rows.Next() {
		j := &domain.Job{}
		var stat string
		err := rows.Scan(&j.ID, &j.CompanyID, &j.Title, &j.Description, &stat, &j.CreatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("ListJobs scan: %w", err)
		}
		j.Status = domain.JobStatus(stat)
		jobs = append(jobs, j)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("ListJobs rows error: %w", err)
	}

	// Now populate requirements for each job
	for _, j := range jobs {
		const qReqs = `
			SELECT id, job_id, dimension, min_score, required
			FROM job_requirements WHERE job_id = $1`
		rRows, err := r.pool.Query(ctx, qReqs, j.ID)
		if err != nil {
			return nil, 0, fmt.Errorf("ListJobs query requirements for job %s: %w", j.ID, err)
		}
		defer rRows.Close()

		for rRows.Next() {
			var req domain.JobRequirement
			if err := rRows.Scan(&req.ID, &req.JobID, &req.Dimension, &req.MinScore, &req.Required); err != nil {
				rRows.Close()
				return nil, 0, fmt.Errorf("ListJobs scan requirement for job %s: %w", j.ID, err)
			}
			j.Requirements = append(j.Requirements, req)
		}
		if err := rRows.Err(); err != nil {
			return nil, 0, fmt.Errorf("ListJobs requirements rows error for job %s: %w", j.ID, err)
		}
	}

	return jobs, total, nil
}

func (r *pgRepo) CreateShortlist(ctx context.Context, s *domain.Shortlist) error {
	// First, check if job exists
	var exists bool
	err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM jobs WHERE id = $1)", s.JobID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("CreateShortlist check job: %w", err)
	}
	if !exists {
		return domain.ErrJobNotFound
	}

	const q = `
		INSERT INTO shortlists (job_id, candidate_id)
		VALUES ($1, $2)
		RETURNING id, created_at`
	err = r.pool.QueryRow(ctx, q, s.JobID, s.CandidateID).Scan(&s.ID, &s.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrAlreadyShortlisted
		}
		return fmt.Errorf("CreateShortlist: %w", err)
	}
	return nil
}

func (r *pgRepo) IsCandidateShortlisted(ctx context.Context, jobID, candidateID string) (bool, error) {
	const q = `SELECT EXISTS(SELECT 1 FROM shortlists WHERE job_id = $1 AND candidate_id = $2)`
	var exists bool
	err := r.pool.QueryRow(ctx, q, jobID, candidateID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("IsCandidateShortlisted: %w", err)
	}
	return exists, nil
}
