package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"connectrpc.com/connect"
	assessmentv1 "github.com/skills-first/platform/gen/proto/go/assessment/v1"
	candidatev1 "github.com/skills-first/platform/gen/proto/go/candidate/v1"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/pkg/llm"
	"github.com/skills-first/platform/pkg/logger"
	"github.com/skills-first/platform/services/scoring-service/internal/domain"
	"github.com/skills-first/platform/services/scoring-service/internal/repository"
)

// mockPublisher implements service.Publisher for testing.
type mockPublisher struct {
	err error
}

func (m *mockPublisher) EvaluationCompleted(ctx context.Context, score *domain.SubmissionScore) error {
	return m.err
}

// mockScoreRepo is an in-memory implementation of ScoreRepo.
type mockScoreRepo struct {
	scores map[string]*domain.SubmissionScore
}

func newMockScoreRepo() *mockScoreRepo {
	return &mockScoreRepo{scores: make(map[string]*domain.SubmissionScore)}
}

func (m *mockScoreRepo) CreateScore(ctx context.Context, s *domain.SubmissionScore) (*domain.SubmissionScore, error) {
	if _, ok := m.scores[s.SubmissionID]; ok {
		return nil, domain.ErrAlreadyEvaluated
	}
	if s.ID == "" {
		s.ID = "mock-score-uuid"
	}
	m.scores[s.SubmissionID] = s
	return s, nil
}

func (m *mockScoreRepo) GetScoreBySubmissionID(ctx context.Context, submissionID string) (*domain.SubmissionScore, error) {
	s, ok := m.scores[submissionID]
	if !ok {
		return nil, domain.ErrScoreNotFound
	}
	return s, nil
}

func (m *mockScoreRepo) UpdateScore(ctx context.Context, s *domain.SubmissionScore) error {
	if _, ok := m.scores[s.SubmissionID]; !ok {
		return domain.ErrScoreNotFound
	}
	m.scores[s.SubmissionID] = s
	return nil
}

func (m *mockScoreRepo) GetScoresByCandidateID(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionScore, int32, error) {
	var out []*domain.SubmissionScore
	for _, s := range m.scores {
		if s.CandidateID == candidateID {
			out = append(out, s)
		}
	}
	return out, int32(len(out)), nil
}

// mockAssessmentClient mocks AssessmentServiceClient.
type mockAssessmentClient struct {
	submission *assessmentv1.Submission
	assessment *assessmentv1.Assessment
	err        error
}

func (m *mockAssessmentClient) GetSubmission(ctx context.Context, req *connect.Request[assessmentv1.GetSubmissionRequest]) (*connect.Response[assessmentv1.GetSubmissionResponse], error) {
	if m.err != nil {
		return nil, m.err
	}
	return connect.NewResponse(&assessmentv1.GetSubmissionResponse{
		Submission: m.submission,
	}), nil
}

func (m *mockAssessmentClient) GetAssessment(ctx context.Context, req *connect.Request[assessmentv1.GetAssessmentRequest]) (*connect.Response[assessmentv1.GetAssessmentResponse], error) {
	if m.err != nil {
		return nil, m.err
	}
	return connect.NewResponse(&assessmentv1.GetAssessmentResponse{
		Assessment: m.assessment,
	}), nil
}

func (m *mockAssessmentClient) ListAssessments(context.Context, *connect.Request[assessmentv1.ListAssessmentsRequest]) (*connect.Response[assessmentv1.ListAssessmentsResponse], error) {
	return nil, errors.New("unimplemented")
}

func (m *mockAssessmentClient) StartAssessment(context.Context, *connect.Request[assessmentv1.StartAssessmentRequest]) (*connect.Response[assessmentv1.StartAssessmentResponse], error) {
	return nil, errors.New("unimplemented")
}

func (m *mockAssessmentClient) SubmitAssessment(context.Context, *connect.Request[assessmentv1.SubmitAssessmentRequest]) (*connect.Response[assessmentv1.SubmitAssessmentResponse], error) {
	return nil, errors.New("unimplemented")
}

func (m *mockAssessmentClient) ListMySubmissions(context.Context, *connect.Request[assessmentv1.ListMySubmissionsRequest]) (*connect.Response[assessmentv1.ListMySubmissionsResponse], error) {
	return nil, errors.New("unimplemented")
}

// mockCandidateClient mocks CandidateServiceClient.
type mockCandidateClient struct {
	req *candidatev1.UpdateCapabilityScoresRequest
	err error
}

func (m *mockCandidateClient) UpdateCapabilityScores(ctx context.Context, req *connect.Request[candidatev1.UpdateCapabilityScoresRequest]) (*connect.Response[candidatev1.UpdateCapabilityScoresResponse], error) {
	if m.err != nil {
		return nil, m.err
	}
	m.req = req.Msg
	return connect.NewResponse(&candidatev1.UpdateCapabilityScoresResponse{}), nil
}

func (m *mockCandidateClient) CreateCandidate(context.Context, *connect.Request[candidatev1.CreateCandidateRequest]) (*connect.Response[candidatev1.CreateCandidateResponse], error) {
	return nil, errors.New("unimplemented")
}

func (m *mockCandidateClient) GetCandidate(context.Context, *connect.Request[candidatev1.GetCandidateRequest]) (*connect.Response[candidatev1.GetCandidateResponse], error) {
	return nil, errors.New("unimplemented")
}

func (m *mockCandidateClient) UpdateCandidate(context.Context, *connect.Request[candidatev1.UpdateCandidateRequest]) (*connect.Response[candidatev1.UpdateCandidateResponse], error) {
	return nil, errors.New("unimplemented")
}

func (m *mockCandidateClient) GetCapabilityProfile(context.Context, *connect.Request[candidatev1.GetCapabilityProfileRequest]) (*connect.Response[candidatev1.GetCapabilityProfileResponse], error) {
	return nil, errors.New("unimplemented")
}

func (m *mockCandidateClient) ListSubmissionHistory(context.Context, *connect.Request[candidatev1.ListSubmissionHistoryRequest]) (*connect.Response[candidatev1.ListSubmissionHistoryResponse], error) {
	return nil, errors.New("unimplemented")
}

func TestEvaluateSubmission(t *testing.T) {
	// Sane logger for tests
	log, _ := logger.New(logger.Config{Level: logger.InfoLevel, Development: true, ServiceName: "test"})
	ctx := logger.IntoContext(context.Background(), log)

	submissionID := "sub-123"
	candidateID := "cand-456"
	assessmentID := "assess-789"

	stubSub := &assessmentv1.Submission{
		Id:           submissionID,
		CandidateId:  candidateID,
		AssessmentId: assessmentID,
		TaskSubmissions: []*assessmentv1.TaskSubmission{
			{
				TaskId:  "task-1",
				Content: "func Debug() { fmt.Println(\"fixing bug\") }",
			},
		},
	}

	stubAssess := &assessmentv1.Assessment{
		Id:    assessmentID,
		Title: "Go Assessment",
		Tasks: []*assessmentv1.Task{
			{
				Id:          "task-1",
				Description: "Fix the bug in the main loop.",
			},
		},
	}

	tests := []struct {
		name          string
		setupRepo     func(r repository.ScoreRepo)
		llmProvider   llm.Provider
		assessClient  *mockAssessmentClient
		candClient    *mockCandidateClient
		expectError   bool
		expectedError error
		expectStatus  domain.EvaluationStatus
	}{
		{
			name: "Happy Path - Evaluates and updates status to COMPLETED",
			setupRepo: func(r repository.ScoreRepo) {
				// empty repo
			},
			llmProvider: llm.NewMock(nil), // returns: {"debugging":88,"database_engineering":82,"communication":90,"reasoning":"stub evaluation"}
			assessClient: &mockAssessmentClient{
				submission: stubSub,
				assessment: stubAssess,
			},
			candClient:   &mockCandidateClient{},
			expectError:  false,
			expectStatus: domain.StatusCompleted,
		},
		{
			name: "Error - Already Evaluated (COMPLETED)",
			setupRepo: func(r repository.ScoreRepo) {
				_, _ = r.CreateScore(ctx, &domain.SubmissionScore{
					SubmissionID: submissionID,
					CandidateID:  candidateID,
					Status:       domain.StatusCompleted,
				})
			},
			llmProvider: llm.NewMock(nil),
			assessClient: &mockAssessmentClient{
				submission: stubSub,
				assessment: stubAssess,
			},
			candClient:    &mockCandidateClient{},
			expectError:   true,
			expectedError: domain.ErrAlreadyEvaluated,
			expectStatus:  domain.StatusCompleted,
		},
		{
			name: "Error - LLM Fails - Updates status to FAILED",
			setupRepo: func(r repository.ScoreRepo) {
				// empty repo
			},
			llmProvider: llm.NewMockWithError(errors.New("LLM error")),
			assessClient: &mockAssessmentClient{
				submission: stubSub,
				assessment: stubAssess,
			},
			candClient:   &mockCandidateClient{},
			expectError:  true,
			expectStatus: domain.StatusFailed,
		},
		{
			name: "Error - Assessment Fails - Updates status to FAILED",
			setupRepo: func(r repository.ScoreRepo) {
				_, _ = r.CreateScore(ctx, &domain.SubmissionScore{
					SubmissionID: submissionID,
					CandidateID:  candidateID,
					Status:       domain.StatusPending,
				})
			},
			llmProvider: llm.NewMock(nil),
			assessClient: &mockAssessmentClient{
				err: errors.New("gRPC error"),
			},
			candClient:   &mockCandidateClient{},
			expectError:  true,
			expectStatus: domain.StatusFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockScoreRepo()
			if tt.setupRepo != nil {
				tt.setupRepo(repo)
			}

			// No-op publisher
			pub := &mockPublisher{}

			s := NewScoringService(
				repo,
				tt.llmProvider,
				tt.assessClient,
				tt.candClient,
				pub,
				"mock-model",
			)

			err := s.EvaluateSubmission(ctx, submissionID)

			if tt.expectError {
				if err == nil {
					t.Fatalf("expected error but got nil")
				}
				if tt.expectedError != nil {
					var appErr *apperr.Error
					if errors.As(err, &appErr) && errors.As(tt.expectedError, &appErr) {
						if appErr.Code != tt.expectedError.(*apperr.Error).Code {
							t.Fatalf("expected error code %v, got %v", tt.expectedError.(*apperr.Error).Code, appErr.Code)
						}
					}
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}

			// Verify score status in DB
			score, dbErr := repo.GetScoreBySubmissionID(ctx, submissionID)
			if dbErr != nil {
				t.Fatalf("failed to retrieve score from DB: %v", dbErr)
			}
			if score.Status != tt.expectStatus {
				t.Fatalf("expected score status to be %v, got %v", tt.expectStatus, score.Status)
			}

			// For happy path, verify capability updates called
			if !tt.expectError && tt.name == "Happy Path - Evaluates and updates status to COMPLETED" {
				if tt.candClient.req == nil {
					t.Fatalf("expected candidate client to be called but was not")
				}
				if tt.candClient.req.CandidateId != candidateID {
					t.Fatalf("expected candidate ID %s, got %s", candidateID, tt.candClient.req.CandidateId)
				}
				if len(tt.candClient.req.Scores) == 0 {
					t.Fatalf("expected candidate scores to be updated")
				}
			}
		})
	}
}

func TestGetSubmissionScore(t *testing.T) {
	log, _ := logger.New(logger.Config{Level: logger.InfoLevel, Development: true, ServiceName: "test"})
	ctx := logger.IntoContext(context.Background(), log)

	repo := newMockScoreRepo()
	s := NewScoringService(repo, nil, nil, nil, nil, "")

	// 1. Not found
	_, err := s.GetSubmissionScore(ctx, "non-existent")
	if !errors.Is(err, domain.ErrScoreNotFound) {
		t.Fatalf("expected ErrScoreNotFound, got %v", err)
	}

	// 2. Found
	subID := "sub-1"
	_, _ = repo.CreateScore(ctx, &domain.SubmissionScore{
		SubmissionID: subID,
		Status:       domain.StatusCompleted,
	})

	score, err := s.GetSubmissionScore(ctx, subID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score.Status != domain.StatusCompleted {
		t.Fatalf("expected status completed, got %v", score.Status)
	}
}

func TestGetCandidateScores(t *testing.T) {
	log, _ := logger.New(logger.Config{Level: logger.InfoLevel, Development: true, ServiceName: "test"})
	ctx := logger.IntoContext(context.Background(), log)

	repo := newMockScoreRepo()
	s := NewScoringService(repo, nil, nil, nil, nil, "")

	candID := "cand-1"
	_, _ = repo.CreateScore(ctx, &domain.SubmissionScore{
		SubmissionID: "sub-1",
		CandidateID:  candID,
		Status:       domain.StatusCompleted,
	})
	_, _ = repo.CreateScore(ctx, &domain.SubmissionScore{
		SubmissionID: "sub-2",
		CandidateID:  candID,
		Status:       domain.StatusCompleted,
	})

	scores, total, err := s.GetCandidateScores(ctx, candID, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2 {
		t.Fatalf("expected total 2, got %d", total)
	}
	if len(scores) != 2 {
		t.Fatalf("expected 2 scores returned, got %d", len(scores))
	}
}

func TestTriggerEvaluation(t *testing.T) {
	log, _ := logger.New(logger.Config{Level: logger.InfoLevel, Development: true, ServiceName: "test"})
	ctx := logger.IntoContext(context.Background(), log)

	repo := newMockScoreRepo()
	assess := &mockAssessmentClient{
		submission: &assessmentv1.Submission{
			Id:           "sub-1",
			CandidateId:  "cand-1",
			AssessmentId: "assess-1",
		},
		assessment: &assessmentv1.Assessment{
			Id:    "assess-1",
			Title: "Test Assessment",
		},
	}
	cand := &mockCandidateClient{}
	s := NewScoringService(repo, llm.NewMock(nil), assess, cand, &mockPublisher{}, "")

	scoreID, status, err := s.TriggerEvaluation(ctx, "sub-1", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if scoreID == "" {
		t.Fatalf("expected scoreID to be returned")
	}
	if status != domain.StatusPending {
		t.Fatalf("expected status pending, got %v", status)
	}

	// Wait briefly for the background goroutine to execute
	time.Sleep(50 * time.Millisecond)

	score, err := repo.GetScoreBySubmissionID(ctx, "sub-1")
	if err != nil {
		t.Fatalf("failed to retrieve score: %v", err)
	}
	if score.Status != domain.StatusCompleted {
		t.Fatalf("expected background evaluation to complete, but status was %v", score.Status)
	}
}
