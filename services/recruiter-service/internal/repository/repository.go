package repository

import (
	"context"

	"github.com/skills-first/platform/services/recruiter-service/internal/domain"
)

// Repository defines the data access contract for the recruiter service.
type Repository interface {
	CreateCompany(ctx context.Context, c *domain.Company) (*domain.Company, error)
	GetCompany(ctx context.Context, id string) (*domain.Company, error)
	UpdateCompany(ctx context.Context, c *domain.Company) (*domain.Company, error)

	CreateJob(ctx context.Context, j *domain.Job) (*domain.Job, error)
	GetJob(ctx context.Context, id string) (*domain.Job, error)
	ListJobs(ctx context.Context, companyID string, status domain.JobStatus, offset, limit int) ([]*domain.Job, int, error)

	CreateShortlist(ctx context.Context, s *domain.Shortlist) error
	IsCandidateShortlisted(ctx context.Context, jobID, candidateID string) (bool, error)
}
