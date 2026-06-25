// Package repository defines the persistence contract for the assessment service.
package repository

import (
	"context"

	"github.com/skills-first/platform/services/assessment-service/internal/domain"
)

// AssessmentRepo is the persistence interface for assessments.
type AssessmentRepo interface {
	CreateAssessment(ctx context.Context, ast *domain.Assessment) (*domain.Assessment, error)
	GetAssessmentByID(ctx context.Context, id string) (*domain.Assessment, error)
	ListAssessments(ctx context.Context, category string, minDiff, maxDiff int, limit, offset int) ([]*domain.Assessment, int64, error)
}

// SubmissionRepo is the persistence interface for submissions.
type SubmissionRepo interface {
	CreateSubmission(ctx context.Context, sub *domain.Submission) (*domain.Submission, error)
	GetSubmissionByID(ctx context.Context, id string) (*domain.Submission, error)
	ListSubmissionsByCandidateID(ctx context.Context, candidateID string, limit, offset int) ([]*domain.Submission, int64, error)
	UpdateSubmission(ctx context.Context, sub *domain.Submission) (*domain.Submission, error)
}
