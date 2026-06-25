// Package service contains the assessment service business logic.
package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/pkg/logger"
	"github.com/skills-first/platform/services/assessment-service/internal/domain"
	"github.com/skills-first/platform/services/assessment-service/internal/events"
	"github.com/skills-first/platform/services/assessment-service/internal/repository"
	"go.uber.org/zap"
)

// AssessmentService implements the core business logic.
type AssessmentService struct {
	astRepo   repository.AssessmentRepo
	subRepo   repository.SubmissionRepo
	publisher *events.Publisher
}

// NewAssessmentService constructs the service with its dependencies.
func NewAssessmentService(
	astRepo repository.AssessmentRepo,
	subRepo repository.SubmissionRepo,
	publisher *events.Publisher,
) *AssessmentService {
	return &AssessmentService{
		astRepo:   astRepo,
		subRepo:   subRepo,
		publisher: publisher,
	}
}

// ListAssessments returns available assessments, optionally filtered and paginated.
func (s *AssessmentService) ListAssessments(
	ctx context.Context,
	category string,
	minDiff, maxDiff int,
	page, pageSize int,
) ([]*domain.Assessment, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	asts, total, err := s.astRepo.ListAssessments(ctx, category, minDiff, maxDiff, pageSize, offset)
	if err != nil {
		return nil, 0, apperr.Wrap(apperr.CodeInternal, "failed to list assessments", err)
	}

	return asts, total, nil
}

// GetAssessment returns a single assessment by ID.
func (s *AssessmentService) GetAssessment(ctx context.Context, id string) (*domain.Assessment, error) {
	ast, err := s.astRepo.GetAssessmentByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrAssessmentNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "assessment not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to get assessment", err)
	}
	return ast, nil
}

// StartAssessment begins a candidate's attempt on an assessment (idempotent).
func (s *AssessmentService) StartAssessment(
	ctx context.Context,
	assessmentID string,
	candidateID string,
) (*domain.Submission, error) {
	log := logger.FromContext(ctx)

	// Validate assessment exists
	_, err := s.astRepo.GetAssessmentByID(ctx, assessmentID)
	if err != nil {
		if errors.Is(err, domain.ErrAssessmentNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "assessment not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to validate assessment", err)
	}

	// Check if an in-progress or submitted attempt already exists
	subs, _, err := s.subRepo.ListSubmissionsByCandidateID(ctx, candidateID, 100, 0)
	if err == nil {
		for _, sub := range subs {
			if sub.AssessmentID == assessmentID {
				if sub.Status == "SUBMISSION_STATUS_SUBMITTED" ||
					sub.Status == "SUBMISSION_STATUS_EVALUATING" ||
					sub.Status == "SUBMISSION_STATUS_EVALUATED" {
					return nil, apperr.New(apperr.CodeAlreadyExists, "submission already finalized")
				}
				// Return existing in-progress submission
				return sub, nil
			}
		}
	}

	sub := &domain.Submission{
		AssessmentID: assessmentID,
		CandidateID:  candidateID,
		Status:       "SUBMISSION_STATUS_IN_PROGRESS",
		StartedAt:    time.Now(),
	}

	created, err := s.subRepo.CreateSubmission(ctx, sub)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to start assessment", err)
	}

	log.Info("assessment started", zap.String("submission_id", created.ID), zap.String("candidate_id", candidateID))

	go func() {
		_ = s.publisher.AssessmentStarted(context.Background(), created.ID, candidateID, assessmentID, created.StartedAt)
	}()

	return created, nil
}

// SubmitAssessment finalises a candidate's submission.
func (s *AssessmentService) SubmitAssessment(
	ctx context.Context,
	submissionID string,
	candidateID string,
	taskSubs []*domain.TaskSubmission,
) (*domain.Submission, error) {
	log := logger.FromContext(ctx)

	sub, err := s.subRepo.GetSubmissionByID(ctx, submissionID)
	if err != nil {
		if errors.Is(err, domain.ErrSubmissionNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "submission not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to fetch submission", err)
	}

	if sub.CandidateID != candidateID {
		return nil, apperr.New(apperr.CodePermissionDenied, "submission not owned by candidate")
	}

	if sub.Status == "SUBMISSION_STATUS_SUBMITTED" ||
		sub.Status == "SUBMISSION_STATUS_EVALUATING" ||
		sub.Status == "SUBMISSION_STATUS_EVALUATED" {
		return nil, apperr.New(apperr.CodeAlreadyExists, "submission already finalized")
	}

	sub.Status = "SUBMISSION_STATUS_SUBMITTED"
	now := time.Now()
	sub.SubmittedAt = &now
	sub.TaskSubmissions = taskSubs

	updated, err := s.subRepo.UpdateSubmission(ctx, sub)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to finalize submission", err)
	}

	log.Info("assessment submitted", zap.String("submission_id", updated.ID), zap.String("candidate_id", candidateID))

	go func() {
		_ = s.publisher.AssessmentSubmitted(context.Background(), updated.ID, candidateID, updated.AssessmentID, *updated.SubmittedAt)
	}()

	return updated, nil
}

// GetSubmission returns a single submission by ID.
func (s *AssessmentService) GetSubmission(ctx context.Context, id string) (*domain.Submission, error) {
	sub, err := s.subRepo.GetSubmissionByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrSubmissionNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "submission not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to get submission", err)
	}
	return sub, nil
}

// ListMySubmissions returns a candidate's own paginated submissions.
func (s *AssessmentService) ListMySubmissions(
	ctx context.Context,
	candidateID string,
	page, pageSize int,
) ([]*domain.Submission, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	subs, total, err := s.subRepo.ListSubmissionsByCandidateID(ctx, candidateID, pageSize, offset)
	if err != nil {
		return nil, 0, apperr.Wrap(apperr.CodeInternal, "failed to list candidate submissions", err)
	}

	return subs, total, nil
}

// SeedData seeds initial assessments into the database.
func (s *AssessmentService) SeedData(ctx context.Context) error {
	asts, _, err := s.astRepo.ListAssessments(ctx, "", 0, 0, 10, 0)
	if err == nil && len(asts) > 0 {
		// Already seeded
		return nil
	}

	seed1 := &domain.Assessment{
		ID:              "a0000000-0000-0000-0000-000000000001",
		Title:           "Incident Simulation - API Gateway Outage",
		Description:     "A sudden spike in 5xx errors is causing failure across downstream services. Analyze the logs and propose a mitigation plan.",
		Difficulty:      6,
		DurationMinutes: 60,
		Category:        "ASSESSMENT_CATEGORY_INCIDENT_SIMULATION",
		Dimensions: []string{
			"CAPABILITY_DIMENSION_PROBLEM_SOLVING",
			"CAPABILITY_DIMENSION_DEBUGGING",
			"CAPABILITY_DIMENSION_RELIABILITY_ENGINEERING",
		},
		Tasks: []*domain.Task{
			{
				ID:             "t0000000-0000-0000-0000-000000000011",
				Description:    "Analyze the provided log stream and trace details. What is the root cause of the sudden spike in 5xx errors?",
				Order:          1,
				SubmissionType: "SUBMISSION_TYPE_TEXT",
			},
			{
				ID:             "t0000000-0000-0000-0000-000000000012",
				Description:    "Propose a mitigation strategy to restore service immediately without restarting the gateway.",
				Order:          2,
				SubmissionType: "SUBMISSION_TYPE_MARKDOWN",
			},
		},
		Resources: []*domain.Resource{
			{
				ID:   "r0000000-0000-0000-0000-000000000011",
				Name: "Gateway Access Logs",
				Type: "RESOURCE_TYPE_LOGS",
				Content: `2026-06-24T17:38:00Z HTTP 502 GET /api/v1/users (upstream_connect_timeout)
2026-06-24T17:38:01Z HTTP 502 GET /api/v1/users (upstream_connect_timeout)
2026-06-24T17:38:02Z HTTP 502 GET /api/v1/billing (upstream_connect_timeout)`,
			},
			{
				ID:      "r0000000-0000-0000-0000-000000000012",
				Name:    "Service Dashboard Link",
				Type:    "RESOURCE_TYPE_METRICS",
				Content: "Upstream CPU utilization at 100% due to thread pool exhaustion.",
			},
		},
	}

	seed2 := &domain.Assessment{
		ID:              "a0000000-0000-0000-0000-000000000002",
		Title:           "Database Optimization - Slow User Query",
		Description:     "A core query searching for user orders by status and date has slowed down significantly under heavy load. Optimize the database schema and query.",
		Difficulty:      4,
		DurationMinutes: 45,
		Category:        "ASSESSMENT_CATEGORY_DATABASE_OPTIMIZATION",
		Dimensions: []string{
			"CAPABILITY_DIMENSION_DATABASE_ENGINEERING",
			"CAPABILITY_DIMENSION_PROBLEM_SOLVING",
		},
		Tasks: []*domain.Task{
			{
				ID:             "t0000000-0000-0000-0000-000000000021",
				Description:    "Examine the query execution plan and explain why the sequential scan is occurring.",
				Order:          1,
				SubmissionType: "SUBMISSION_TYPE_TEXT",
			},
			{
				ID:             "t0000000-0000-0000-0000-000000000022",
				Description:    "Write the SQL DDL statements to optimize the query performance.",
				Order:          2,
				SubmissionType: "SUBMISSION_TYPE_SQL",
			},
		},
		Resources: []*domain.Resource{
			{
				ID:   "r0000000-0000-0000-0000-000000000021",
				Name: "Database Schema & Query",
				Type: "RESOURCE_TYPE_DATABASE_SCHEMA",
				Content: `CREATE TABLE orders (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL,
  status TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  total_amount NUMERIC
);

SELECT * FROM orders WHERE status = 'PENDING' AND created_at > '2026-06-01' ORDER BY created_at DESC;`,
			},
		},
	}

	if _, err := s.astRepo.CreateAssessment(ctx, seed1); err != nil {
		return fmt.Errorf("seeding assessment 1: %w", err)
	}
	if _, err := s.astRepo.CreateAssessment(ctx, seed2); err != nil {
		return fmt.Errorf("seeding assessment 2: %w", err)
	}

	return nil
}
