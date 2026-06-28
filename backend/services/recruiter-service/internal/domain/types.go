package domain

import (
	"errors"
	"time"
)

// Company represents a company profile.
type Company struct {
	ID              string
	RecruiterUserID string
	Name            string
	Website         string
	Description     string
	CreatedAt       time.Time
}

// JobStatus represents the state of a job.
type JobStatus string

const (
	JobStatusUnspecified JobStatus = "JOB_STATUS_UNSPECIFIED"
	JobStatusDraft       JobStatus = "JOB_STATUS_DRAFT"
	JobStatusOpen        JobStatus = "JOB_STATUS_OPEN"
	JobStatusPaused      JobStatus = "JOB_STATUS_PAUSED"
	JobStatusClosed      JobStatus = "JOB_STATUS_CLOSED"
)

// Job represents a job posting.
type Job struct {
	ID           string
	CompanyID    string
	Title        string
	Description  string
	Status       JobStatus
	CreatedAt    time.Time
	Requirements []JobRequirement
}

// JobRequirement represents a capability requirement for a job.
type JobRequirement struct {
	ID        string
	JobID     string
	Dimension string
	MinScore  int
	Required  bool
}

// Shortlist represents a shortlisted candidate for a job.
type Shortlist struct {
	ID          string
	JobID       string
	CandidateID string
	CreatedAt   time.Time
}

// DimensionScoreSummary represents a summary of a capability dimension score.
type DimensionScoreSummary struct {
	Dimension  string
	Score      int
	Confidence string
}

// BlindedCandidateProfile represents a candidate's profile with personal details blinded.
type BlindedCandidateProfile struct {
	CandidateID       string
	OverallScore      int
	OverallConfidence string
	DimensionScores   []DimensionScoreSummary
	AssessmentCount   int
}

// Domain errors.
var (
	ErrCompanyNotFound    = errors.New("company not found")
	ErrJobNotFound        = errors.New("job not found")
	ErrAlreadyShortlisted = errors.New("candidate already shortlisted")
)
