package domain

import (
	"errors"
	"time"

	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
)

// Candidate represents a job-seeker's profile on the platform.
type Candidate struct {
	ID        string
	FullName  string
	Email     string
	Bio       string
	Location  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CapabilityScore holds the score and evidence for a single capability dimension.
type CapabilityScore struct {
	ID              string
	CandidateID     string
	Dimension       commonv1.CapabilityDimension
	Score           int
	Confidence      commonv1.CapabilityConfidence
	EvidenceCount   int
	LastEvaluatedAt time.Time
}

// SubmissionSummary is a lightweight view of a past assessment submission.
type SubmissionSummary struct {
	ID              string
	CandidateID     string
	AssessmentID    string
	AssessmentTitle string
	OverallScore    int
	SubmittedAt     time.Time
}

// Domain errors.
var (
	ErrCandidateNotFound       = errors.New("candidate not found")
	ErrCandidateExists         = errors.New("candidate already exists")
	ErrEmailTaken              = errors.New("email already registered")
	ErrCapabilityScoreNotFound = errors.New("capability score not found")
)
