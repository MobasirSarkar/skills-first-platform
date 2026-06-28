package handler

import (
	"context"

	"connectrpc.com/connect"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	scoringv1 "github.com/skills-first/platform/gen/proto/go/scoring/v1"
	"github.com/skills-first/platform/gen/proto/go/scoring/v1/scoringv1connect"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/services/scoring-service/internal/domain"
	"github.com/skills-first/platform/services/scoring-service/internal/service"
	"google.golang.org/protobuf/types/known/timestamppb"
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

// Handler implements scoringv1connect.ScoringServiceHandler.
type Handler struct {
	scoringv1connect.UnimplementedScoringServiceHandler
	svc *service.ScoringService
}

// New constructs a new Handler delegating to svc.
func New(svc *service.ScoringService) *Handler {
	return &Handler{svc: svc}
}

// GetSubmissionScore returns the score for a specific submission.
func (h *Handler) GetSubmissionScore(
	ctx context.Context,
	req *connect.Request[scoringv1.GetSubmissionScoreRequest],
) (*connect.Response[scoringv1.GetSubmissionScoreResponse], error) {
	score, err := h.svc.GetSubmissionScore(ctx, req.Msg.GetSubmissionId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&scoringv1.GetSubmissionScoreResponse{
		Score: toProtoSubmissionScore(score),
	}), nil
}

// GetCandidateScores returns paginated scores for a candidate.
func (h *Handler) GetCandidateScores(
	ctx context.Context,
	req *connect.Request[scoringv1.GetCandidateScoresRequest],
) (*connect.Response[scoringv1.GetCandidateScoresResponse], error) {
	pageReq := req.Msg.GetPage()
	var limit, offset int32 = 20, 0
	if pageReq != nil {
		if pageReq.GetPage() > 1 {
			offset = (pageReq.GetPage() - 1) * pageReq.GetPageSize()
		}
		if pageReq.GetPageSize() > 0 {
			limit = pageReq.GetPageSize()
		}
	}

	scores, total, err := h.svc.GetCandidateScores(ctx, req.Msg.GetCandidateId(), limit, offset)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	var protoScores []*scoringv1.SubmissionScore
	for _, s := range scores {
		protoScores = append(protoScores, toProtoSubmissionScore(s))
	}

	var pageResp *commonv1.PageResponse
	if pageReq != nil {
		pageSize := limit
		totalPages := (total + pageSize - 1) / pageSize
		pageResp = &commonv1.PageResponse{
			Total:      int64(total),
			Page:       pageReq.GetPage(),
			PageSize:   pageSize,
			TotalPages: totalPages,
		}
	} else {
		pageResp = &commonv1.PageResponse{
			Total:      int64(total),
			Page:       1,
			PageSize:   limit,
			TotalPages: (total + limit - 1) / limit,
		}
	}

	return connect.NewResponse(&scoringv1.GetCandidateScoresResponse{
		Scores: protoScores,
		Page:   pageResp,
	}), nil
}

// TriggerEvaluation requests immediate AI evaluation of a submission.
func (h *Handler) TriggerEvaluation(
	ctx context.Context,
	req *connect.Request[scoringv1.TriggerEvaluationRequest],
) (*connect.Response[scoringv1.TriggerEvaluationResponse], error) {
	scoreID, status, err := h.svc.TriggerEvaluation(ctx, req.Msg.GetSubmissionId(), req.Msg.GetForce())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	var protoStatus scoringv1.EvaluationStatus
	switch status {
	case domain.StatusPending:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_PENDING
	case domain.StatusEvaluating:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_EVALUATING
	case domain.StatusCompleted:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_COMPLETED
	case domain.StatusFailed:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_FAILED
	default:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_UNSPECIFIED
	}

	return connect.NewResponse(&scoringv1.TriggerEvaluationResponse{
		ScoreId: scoreID,
		Status:  protoStatus,
	}), nil
}

func toProtoSubmissionScore(s *domain.SubmissionScore) *scoringv1.SubmissionScore {
	if s == nil {
		return nil
	}

	var evaluatedAtProto *timestamppb.Timestamp
	if s.EvaluatedAt != nil {
		evaluatedAtProto = timestamppb.New(*s.EvaluatedAt)
	}

	var protoStatus scoringv1.EvaluationStatus
	switch s.Status {
	case domain.StatusPending:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_PENDING
	case domain.StatusEvaluating:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_EVALUATING
	case domain.StatusCompleted:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_COMPLETED
	case domain.StatusFailed:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_FAILED
	default:
		protoStatus = scoringv1.EvaluationStatus_EVALUATION_STATUS_UNSPECIFIED
	}

	var dimScores []*scoringv1.DimensionScore
	for _, ds := range s.DimensionScores {
		dim, ok := dimMap[ds.Dimension]
		if !ok {
			dim = commonv1.CapabilityDimension_CAPABILITY_DIMENSION_UNSPECIFIED
		}
		dimScores = append(dimScores, &scoringv1.DimensionScore{
			Dimension: dim,
			Score:     int32(ds.Score),
			Weight:    ds.Weight,
			Reasoning: ds.Reasoning,
		})
	}

	return &scoringv1.SubmissionScore{
		Id:              s.ID,
		SubmissionId:    s.SubmissionID,
		CandidateId:     s.CandidateID,
		OverallScore:    int32(s.OverallScore),
		DimensionScores: dimScores,
		Status:          protoStatus,
		LlmProvider:      s.LlmProvider,
		LlmModel:         s.LlmModel,
		EvaluatedAt:     evaluatedAtProto,
	}
}
