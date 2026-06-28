package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/skills-first/platform/services/recruiter-service/gen"
	"github.com/skills-first/platform/services/recruiter-service/internal/domain"
)

type pgRepo struct {
	pool *pgxpool.Pool
	q    *gen.Queries
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgRepo{pool: pool, q: gen.New(pool)}
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *pgRepo) CreateCompany(ctx context.Context, c *domain.Company) (*domain.Company, error) {
	row, err := r.q.CreateCompany(ctx, gen.CreateCompanyParams{
		RecruiterUserID: c.RecruiterUserID,
		Name:            c.Name,
		Website:         c.Website,
		Description:     c.Description,
	})
	if err != nil {
		return nil, fmt.Errorf("CreateCompany: %w", err)
	}
	return toDomainCompany(row), nil
}

func (r *pgRepo) GetCompany(ctx context.Context, id string) (*domain.Company, error) {
	row, err := r.q.GetCompany(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCompanyNotFound
		}
		return nil, fmt.Errorf("GetCompany: %w", err)
	}
	return toDomainCompany(row), nil
}

func (r *pgRepo) UpdateCompany(ctx context.Context, c *domain.Company) (*domain.Company, error) {
	row, err := r.q.UpdateCompany(ctx, gen.UpdateCompanyParams{
		Name:        c.Name,
		Website:     c.Website,
		Description: c.Description,
		ID:          c.ID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrCompanyNotFound
		}
		return nil, fmt.Errorf("UpdateCompany: %w", err)
	}
	return toDomainCompany(row), nil
}

func (r *pgRepo) CreateJob(ctx context.Context, j *domain.Job) (*domain.Job, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("CreateJob.Begin: %w", err)
	}
	defer tx.Rollback(ctx)

	q := r.q.WithTx(tx)

	exists, err := q.CompanyExists(ctx, j.CompanyID)
	if err != nil {
		return nil, fmt.Errorf("CreateJob check company: %w", err)
	}
	if !exists {
		return nil, domain.ErrCompanyNotFound
	}

	jobRow, err := q.CreateJob(ctx, gen.CreateJobParams{
		CompanyID:   j.CompanyID,
		Title:       j.Title,
		Description: j.Description,
		Status:      string(j.Status),
	})
	if err != nil {
		return nil, fmt.Errorf("CreateJob insert: %w", err)
	}
	out := toDomainJob(jobRow)

	if len(j.Requirements) > 0 {
		out.Requirements = make([]domain.JobRequirement, 0, len(j.Requirements))
		for _, req := range j.Requirements {
			reqRow, err := q.CreateJobRequirement(ctx, gen.CreateJobRequirementParams{
				JobID:     out.ID,
				Dimension: req.Dimension,
				MinScore:  int32(req.MinScore),
				Required:  req.Required,
			})
			if err != nil {
				return nil, fmt.Errorf("CreateJob insert requirement: %w", err)
			}
			out.Requirements = append(out.Requirements, toDomainJobRequirement(reqRow))
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("CreateJob.Commit: %w", err)
	}
	return out, nil
}

func (r *pgRepo) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	row, err := r.q.GetJob(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrJobNotFound
		}
		return nil, fmt.Errorf("GetJob: %w", err)
	}
	out := toDomainJob(row)

	reqRows, err := r.q.ListJobRequirementsByJob(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("GetJob requirements: %w", err)
	}
	out.Requirements = make([]domain.JobRequirement, 0, len(reqRows))
	for _, req := range reqRows {
		out.Requirements = append(out.Requirements, toDomainJobRequirement(req))
	}

	return out, nil
}

func (r *pgRepo) ListJobs(ctx context.Context, companyID string, status domain.JobStatus, offset, limit int) ([]*domain.Job, int, error) {
	statusFilter := string(status)
	if status == domain.JobStatusUnspecified {
		statusFilter = ""
	}

	total, err := r.q.CountJobs(ctx, gen.CountJobsParams{
		CompanyID: companyID,
		Column2:   statusFilter,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ListJobs count: %w", err)
	}

	rows, err := r.q.ListJobs(ctx, gen.ListJobsParams{
		CompanyID: companyID,
		Column2:   statusFilter,
		Limit:     int32(limit),
		Offset:    int32(offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("ListJobs query: %w", err)
	}

	out := make([]*domain.Job, 0, len(rows))
	for _, row := range rows {
		out = append(out, toDomainJob(row))
	}

	if len(out) > 0 {
		jobIDs := make([]string, len(out))
		for i, j := range out {
			jobIDs[i] = j.ID
		}
		reqRows, err := r.q.BatchListJobRequirements(ctx, jobIDs)
		if err != nil {
			return nil, 0, fmt.Errorf("ListJobs batch requirements: %w", err)
		}
		reqMap := make(map[string][]domain.JobRequirement, len(out))
		for _, req := range reqRows {
			reqMap[req.JobID] = append(reqMap[req.JobID], toDomainJobRequirement(req))
		}
		for _, j := range out {
			j.Requirements = reqMap[j.ID]
		}
	}

	return out, int(total), nil
}

func (r *pgRepo) CreateShortlist(ctx context.Context, s *domain.Shortlist) error {
	exists, err := r.q.JobExists(ctx, s.JobID)
	if err != nil {
		return fmt.Errorf("CreateShortlist check job: %w", err)
	}
	if !exists {
		return domain.ErrJobNotFound
	}

	row, err := r.q.CreateShortlist(ctx, gen.CreateShortlistParams{
		JobID:       s.JobID,
		CandidateID: s.CandidateID,
	})
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrAlreadyShortlisted
		}
		return fmt.Errorf("CreateShortlist: %w", err)
	}
	s.ID = row.ID
	s.CreatedAt = row.CreatedAt.Time
	return nil
}

func (r *pgRepo) IsCandidateShortlisted(ctx context.Context, jobID, candidateID string) (bool, error) {
	exists, err := r.q.IsCandidateShortlisted(ctx, gen.IsCandidateShortlistedParams{
		JobID:       jobID,
		CandidateID: candidateID,
	})
	if err != nil {
		return false, fmt.Errorf("IsCandidateShortlisted: %w", err)
	}
	return exists, nil
}

func toDomainCompany(r gen.Company) *domain.Company {
	return &domain.Company{
		ID:              r.ID,
		RecruiterUserID: r.RecruiterUserID,
		Name:            r.Name,
		Website:         r.Website,
		Description:     r.Description,
		CreatedAt:       r.CreatedAt.Time,
	}
}

func toDomainJob(r gen.Job) *domain.Job {
	return &domain.Job{
		ID:          r.ID,
		CompanyID:   r.CompanyID,
		Title:       r.Title,
		Description: r.Description,
		Status:      domain.JobStatus(r.Status),
		CreatedAt:   r.CreatedAt.Time,
	}
}

func toDomainJobRequirement(r gen.JobRequirement) domain.JobRequirement {
	return domain.JobRequirement{
		ID:        r.ID,
		JobID:     r.JobID,
		Dimension: r.Dimension,
		MinScore:  int(r.MinScore),
		Required:  r.Required,
	}
}
