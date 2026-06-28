package domain

import (
	"time"

	"github.com/skills-first/platform/pkg/apperr"
)

// EvaluationStatus represents the lifecycle state of a scoring run.
type EvaluationStatus string

const (
	StatusPending    EvaluationStatus = "PENDING"
	StatusEvaluating EvaluationStatus = "EVALUATING"
	StatusCompleted  EvaluationStatus = "COMPLETED"
	StatusFailed     EvaluationStatus = "FAILED"
)

// SubmissionScore is the domain entity for a submission's overall evaluation.
type SubmissionScore struct {
	ID              string
	SubmissionID    string
	CandidateID     string
	OverallScore    int
	Status          EvaluationStatus
	LlmProvider     string
	LlmModel        string
	EvaluatedAt     *time.Time
	DimensionScores []DimensionScore
}

// DimensionScore is the domain entity for a specific capability dimension evaluation.
type DimensionScore struct {
	ID        string
	ScoreID   string
	Dimension string
	Score     int
	Weight    float64
	Reasoning string
}

// Domain errors mapped to apperr codes.
var (
	ErrScoreNotFound    = apperr.New(apperr.CodeNotFound, "score not found")
	ErrAlreadyEvaluated = apperr.New(apperr.CodeAlreadyExists, "submission already evaluated")
	ErrEvaluationFailed = apperr.New(apperr.CodeInternal, "evaluation failed")
)
