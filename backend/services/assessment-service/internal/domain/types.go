package domain

import (
	"errors"
	"time"
)

// Assessment is the root entity for an engineering simulation.
type Assessment struct {
	ID              string
	Title           string
	Description     string
	Difficulty      int
	DurationMinutes int
	Category        string
	Dimensions      []string
	Tasks           []*Task
	Resources       []*Resource
	CreatedAt       time.Time
}

// Task is a single step within an assessment that the candidate must respond to.
type Task struct {
	ID             string
	AssessmentID   string
	Description    string
	Order          int
	SubmissionType string
}

// Resource is reference material attached to an assessment.
type Resource struct {
	ID           string
	AssessmentID string
	Name         string
	Type         string
	Content      string
}

// Submission represents a candidate's attempt at an assessment.
type Submission struct {
	ID              string
	AssessmentID    string
	CandidateID     string
	Status          string
	TaskSubmissions []*TaskSubmission
	StartedAt       time.Time
	SubmittedAt     *time.Time
}

// TaskSubmission is the candidate's response to a single task.
type TaskSubmission struct {
	ID             string
	SubmissionID   string
	TaskID         string
	Content        string
	SubmissionType string
}

// Domain errors.
var (
	ErrAssessmentNotFound = errors.New("assessment not found")
	ErrSubmissionNotFound = errors.New("submission not found")
	ErrAlreadySubmitted   = errors.New("submission already finalized")
	ErrSubmissionNotOwned  = errors.New("submission not owned by candidate")
)
