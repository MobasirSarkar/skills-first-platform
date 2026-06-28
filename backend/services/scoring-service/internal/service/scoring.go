package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	assessmentv1 "github.com/skills-first/platform/gen/proto/go/assessment/v1"
	assessmentv1connect "github.com/skills-first/platform/gen/proto/go/assessment/v1/assessmentv1connect"
	candidatev1 "github.com/skills-first/platform/gen/proto/go/candidate/v1"
	candidatev1connect "github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/pkg/llm"
	"github.com/skills-first/platform/pkg/logger"
	"github.com/skills-first/platform/services/scoring-service/internal/domain"
	"github.com/skills-first/platform/services/scoring-service/internal/repository"
	"go.uber.org/zap"
)

var dimMap = map[string]commonv1.CapabilityDimension{
	"problem_solving":         commonv1.CapabilityDimension_CAPABILITY_DIMENSION_PROBLEM_SOLVING,
	"debugging":               commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DEBUGGING,
	"api_design":              commonv1.CapabilityDimension_CAPABILITY_DIMENSION_API_DESIGN,
	"database_engineering":    commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DATABASE_ENGINEERING,
	"system_design":           commonv1.CapabilityDimension_CAPABILITY_DIMENSION_SYSTEM_DESIGN,
	"distributed_systems":     commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DISTRIBUTED_SYSTEMS,
	"reliability_engineering": commonv1.CapabilityDimension_CAPABILITY_DIMENSION_RELIABILITY_ENGINEERING,
	"security":                commonv1.CapabilityDimension_CAPABILITY_DIMENSION_SECURITY,
	"code_quality":            commonv1.CapabilityDimension_CAPABILITY_DIMENSION_CODE_QUALITY,
	"testing":                 commonv1.CapabilityDimension_CAPABILITY_DIMENSION_TESTING,
	"communication":           commonv1.CapabilityDimension_CAPABILITY_DIMENSION_COMMUNICATION,
	"delivery":                commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DELIVERY,
}

// Publisher defines the event publishing contract for scoring.
type Publisher interface {
	EvaluationCompleted(ctx context.Context, score *domain.SubmissionScore) error
}

// ScoringService manages AI evaluation and persistency of submission scores.
type ScoringService struct {
	repo             repository.ScoreRepo
	llmProvider      llm.Provider
	assessmentClient assessmentv1connect.AssessmentServiceClient
	candidateClient  candidatev1connect.CandidateServiceClient
	publisher        Publisher
	llmModel         string
}

// NewScoringService constructs a new ScoringService.
func NewScoringService(
	repo repository.ScoreRepo,
	llmProvider llm.Provider,
	assessmentClient assessmentv1connect.AssessmentServiceClient,
	candidateClient candidatev1connect.CandidateServiceClient,
	publisher Publisher,
	llmModel string,
) *ScoringService {
	return &ScoringService{
		repo:             repo,
		llmProvider:      llmProvider,
		assessmentClient: assessmentClient,
		candidateClient:  candidateClient,
		publisher:        publisher,
		llmModel:         llmModel,
	}
}

// GetSubmissionScore retrieves a submission's score from the repository.
func (s *ScoringService) GetSubmissionScore(ctx context.Context, submissionID string) (*domain.SubmissionScore, error) {
	if submissionID == "" {
		return nil, fmt.Errorf("submission_id is required")
	}
	return s.repo.GetScoreBySubmissionID(ctx, submissionID)
}

// GetCandidateScores retrieves a paginated list of candidate scores.
func (s *ScoringService) GetCandidateScores(ctx context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionScore, int32, error) {
	if candidateID == "" {
		return nil, 0, fmt.Errorf("candidate_id is required")
	}
	if limit <= 0 {
		limit = 20
	}
	return s.repo.GetScoresByCandidateID(ctx, candidateID, limit, offset)
}

// TriggerEvaluation starts an asynchronous evaluation process.
func (s *ScoringService) TriggerEvaluation(ctx context.Context, submissionID string, force bool) (string, domain.EvaluationStatus, error) {
	log := logger.FromContext(ctx)

	score, err := s.repo.GetScoreBySubmissionID(ctx, submissionID)
	if err != nil && !errors.Is(err, domain.ErrScoreNotFound) {
		return "", "", fmt.Errorf("check score existence: %w", err)
	}

	if err == nil {
		if score.Status == domain.StatusCompleted && !force {
			return score.ID, score.Status, domain.ErrAlreadyEvaluated
		}
		// If force or not completed, reset status to PENDING
		score.Status = domain.StatusPending
		if err := s.repo.UpdateScore(ctx, score); err != nil {
			return "", "", fmt.Errorf("reset score status: %w", err)
		}
	} else {
		// Fetch submission to get candidate_id
		resp, err := s.assessmentClient.GetSubmission(ctx, connect.NewRequest(&assessmentv1.GetSubmissionRequest{
			SubmissionId: submissionID,
		}))
		if err != nil {
			return "", "", fmt.Errorf("fetch submission for candidate: %w", err)
		}
		sub := resp.Msg.GetSubmission()
		if sub == nil {
			return "", "", fmt.Errorf("submission not found in response")
		}

		score = &domain.SubmissionScore{
			SubmissionID: submissionID,
			CandidateID:  sub.GetCandidateId(),
			Status:       domain.StatusPending,
			LlmProvider:  s.llmProvider.Name(),
			LlmModel:     s.llmModel,
		}
		score, err = s.repo.CreateScore(ctx, score)
		if err != nil {
			return "", "", fmt.Errorf("create initial score record: %w", err)
		}
	}

	// Trigger asynchronous evaluation
	bgCtx := logger.IntoContext(context.Background(), log)
	go func() {
		if err := s.EvaluateSubmission(bgCtx, submissionID); err != nil {
			log.Error("async evaluation failed", zap.String("submission_id", submissionID), zap.Error(err))
		}
	}()

	return score.ID, score.Status, nil
}

// EvaluateSubmission fetches the submission, runs AI evaluation, persists scores and publishes events.
func (s *ScoringService) EvaluateSubmission(ctx context.Context, submissionID string) (err error) {
	log := logger.FromContext(ctx)
	log.Info("evaluating submission", zap.String("submission_id", submissionID))

	// Fetch score from DB
	score, err := s.repo.GetScoreBySubmissionID(ctx, submissionID)
	if err != nil && !errors.Is(err, domain.ErrScoreNotFound) {
		return fmt.Errorf("get score record: %w", err)
	}

	// If score does not exist yet, we fetch the submission to get CandidateID and create it
	var sub *assessmentv1.Submission
	if err != nil {
		// Fetch submission from assessment-service
		resp, err := s.assessmentClient.GetSubmission(ctx, connect.NewRequest(&assessmentv1.GetSubmissionRequest{
			SubmissionId: submissionID,
		}))
		if err != nil {
			return fmt.Errorf("fetch submission: %w", err)
		}
		sub = resp.Msg.GetSubmission()
		if sub == nil {
			return fmt.Errorf("submission not found in response")
		}

		// Create score record in db
		score = &domain.SubmissionScore{
			SubmissionID: submissionID,
			CandidateID:  sub.GetCandidateId(),
			Status:       domain.StatusEvaluating,
			LlmProvider:  s.llmProvider.Name(),
			LlmModel:     s.llmModel,
		}
		score, err = s.repo.CreateScore(ctx, score)
		if err != nil {
			return fmt.Errorf("create score record: %w", err)
		}
	} else {
		if score.Status == domain.StatusCompleted {
			return domain.ErrAlreadyEvaluated
		}
		// Update status to EVALUATING
		score.Status = domain.StatusEvaluating
		if err := s.repo.UpdateScore(ctx, score); err != nil {
			return fmt.Errorf("update status to EVALUATING: %w", err)
		}
	}

	// Setup deferred recovery to set status to FAILED on failure
	defer func() {
		if err != nil {
			log.Error("evaluation failed, marking status as FAILED", zap.Error(err))
			score.Status = domain.StatusFailed
			_ = s.repo.UpdateScore(ctx, score)
		}
	}()

	// If submission hasn't been fetched yet, fetch it now
	if sub == nil {
		resp, err := s.assessmentClient.GetSubmission(ctx, connect.NewRequest(&assessmentv1.GetSubmissionRequest{
			SubmissionId: submissionID,
		}))
		if err != nil {
			return fmt.Errorf("fetch submission: %w", err)
		}
		sub = resp.Msg.GetSubmission()
		if sub == nil {
			return fmt.Errorf("submission not found in response")
		}
	}

	// Fetch assessment details
	assessResp, err := s.assessmentClient.GetAssessment(ctx, connect.NewRequest(&assessmentv1.GetAssessmentRequest{
		AssessmentId: sub.GetAssessmentId(),
	}))
	if err != nil {
		return fmt.Errorf("fetch assessment: %w", err)
	}
	assessment := assessResp.Msg.GetAssessment()
	if assessment == nil {
		return fmt.Errorf("assessment not found in response")
	}

	// Map task IDs to tasks
	tasksMap := make(map[string]*assessmentv1.Task, len(assessment.GetTasks()))
	for _, t := range assessment.GetTasks() {
		tasksMap[t.GetId()] = t
	}

	// Build LLM prompt
	var promptBuilder strings.Builder
	promptBuilder.WriteString(fmt.Sprintf("Assessment Title: %s\n", assessment.GetTitle()))
	promptBuilder.WriteString(fmt.Sprintf("Assessment Description: %s\n\n", assessment.GetDescription()))
	promptBuilder.WriteString("You are an expert AI code evaluator. Below are the tasks and the candidate's answers for this assessment.\n")
	promptBuilder.WriteString("Evaluate the candidate's answers and return a JSON object with scores between 0 and 100 for each evaluated capability dimension. Also provide a reasoning explanation for each capability dimension.\n\n")

	for i, ts := range sub.GetTaskSubmissions() {
		task, ok := tasksMap[ts.GetTaskId()]
		var taskDesc string
		if ok {
			taskDesc = task.GetDescription()
		} else {
			taskDesc = "Unknown task"
		}
		promptBuilder.WriteString(fmt.Sprintf("--- Task %d ---\n", i+1))
		promptBuilder.WriteString(fmt.Sprintf("Task Description: %s\n", taskDesc))
		promptBuilder.WriteString(fmt.Sprintf("Candidate Answer: %s\n\n", ts.GetContent()))
	}

	promptBuilder.WriteString("Return a JSON response matching this schema:\n")
	promptBuilder.WriteString(`{
  "debugging": <score 0-100>,
  "database_engineering": <score 0-100>,
  "communication": <score 0-100>,
  "reasoning": "<explanation for the overall evaluation>"
}
Note: Output only the JSON response, nothing else. The response MUST be valid JSON.
`)

	// Call LLM
	llmReq := llm.Request{
		SystemPrompt: "You are a professional software engineering evaluator. You evaluate assessments and return JSON structured scores.",
		UserPrompt:   promptBuilder.String(),
	}
	llmResp, err := s.llmProvider.Complete(ctx, llmReq)
	if err != nil {
		return fmt.Errorf("llm complete: %w", err)
	}

	// Parse JSON
	var llmResult map[string]interface{}
	cleanJSON := llmResp.Content
	// Simple trim in case model outputs markdown code block
	if idx := strings.Index(cleanJSON, "{"); idx >= 0 {
		if endIdx := strings.LastIndex(cleanJSON, "}"); endIdx >= 0 {
			cleanJSON = cleanJSON[idx : endIdx+1]
		}
	}
	if err := json.Unmarshal([]byte(cleanJSON), &llmResult); err != nil {
		return fmt.Errorf("unmarshal LLM content: %w (content was: %q)", err, llmResp.Content)
	}

	reasoning := ""
	if rVal, ok := llmResult["reasoning"]; ok {
		if rStr, ok := rVal.(string); ok {
			reasoning = rStr
		}
	}

	var dimensionScores []domain.DimensionScore
	var sumScores int
	var countScores int

	for key, val := range llmResult {
		if key == "reasoning" {
			continue
		}
		_, ok := dimMap[key]
		if !ok {
			continue
		}
		// Parse the score
		var scoreVal float64
		switch v := val.(type) {
		case float64:
			scoreVal = v
		case int:
			scoreVal = float64(v)
		case int32:
			scoreVal = float64(v)
		default:
			continue
		}

		scoreInt := int(scoreVal)
		if scoreInt < 0 || scoreInt > 100 {
			return fmt.Errorf("invalid score for dimension %s: %d (must be 0-100)", key, scoreInt)
		}

		dimensionScores = append(dimensionScores, domain.DimensionScore{
			Dimension: key,
			Score:     scoreInt,
			Reasoning: reasoning,
		})

		sumScores += scoreInt
		countScores++
	}

	if countScores == 0 {
		return fmt.Errorf("no valid dimension scores found in LLM response")
	}

	weight := 1.0 / float64(countScores)
	for i := range dimensionScores {
		dimensionScores[i].Weight = weight
	}

	// Calculate overall score (average of dimensions)
	overallScore := sumScores / countScores
	now := time.Now()

	score.OverallScore = overallScore
	score.Status = domain.StatusCompleted
	score.LlmProvider = s.llmProvider.Name()
	score.LlmModel = s.llmModel
	score.EvaluatedAt = &now
	score.DimensionScores = dimensionScores

	// Persist to DB
	if err := s.repo.UpdateScore(ctx, score); err != nil {
		return fmt.Errorf("update final score in DB: %w", err)
	}

	// Publish evaluation.completed event
	if err := s.publisher.EvaluationCompleted(ctx, score); err != nil {
		log.Warn("failed to publish evaluation.completed event", zap.Error(err))
	}

	// Call candidate-service to update capability scores
	var scoreUpdates []*candidatev1.DimensionScoreUpdate
	for _, ds := range dimensionScores {
		dim, ok := dimMap[ds.Dimension]
		if !ok {
			continue
		}
		scoreUpdates = append(scoreUpdates, &candidatev1.DimensionScoreUpdate{
			Dimension:  dim,
			Score:      int32(ds.Score),
			Confidence: commonv1.CapabilityConfidence_CAPABILITY_CONFIDENCE_MEDIUM,
		})
	}

	_, err = s.candidateClient.UpdateCapabilityScores(ctx, connect.NewRequest(&candidatev1.UpdateCapabilityScoresRequest{
		CandidateId:  score.CandidateID,
		SubmissionId: score.SubmissionID,
		Scores:       scoreUpdates,
	}))
	if err != nil {
		return fmt.Errorf("update capability scores in candidate-service: %w", err)
	}

	log.Info("submission evaluated successfully", zap.String("submission_id", submissionID), zap.Int("overall_score", overallScore))
	return nil
}
