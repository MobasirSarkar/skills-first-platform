package handler

import (
	"context"
	"time"

	"connectrpc.com/connect"
	candidatev1 "github.com/skills-first/platform/gen/proto/go/candidate/v1"
	"github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/pkg/apperr"
	pkgredis "github.com/skills-first/platform/pkg/redis"
	"github.com/skills-first/platform/services/candidate-service/internal/domain"
	"github.com/skills-first/platform/services/candidate-service/internal/service"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const profileCacheTTL = 2 * time.Minute

// Handler implements candidatev1connect.CandidateServiceHandler.
type Handler struct {
	candidatev1connect.UnimplementedCandidateServiceHandler
	svc   *service.CandidateService
	redis *pkgredis.Client
}

// New constructs a Handler that delegates to svc.
// redis may be nil — caching is skipped gracefully when not available.
func New(svc *service.CandidateService, redis *pkgredis.Client) *Handler {
	return &Handler{svc: svc, redis: redis}
}

// CreateCandidate provisions a candidate profile for a newly registered user.
func (h *Handler) CreateCandidate(
	ctx context.Context,
	req *connect.Request[candidatev1.CreateCandidateRequest],
) (*connect.Response[candidatev1.CreateCandidateResponse], error) {
	msg := req.Msg
	c, err := h.svc.CreateCandidate(ctx, msg.GetUserId(), msg.GetFullName(), msg.GetEmail())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&candidatev1.CreateCandidateResponse{
		Candidate: toProtoCandidate(c),
	}), nil
}

// GetCandidate returns the candidate profile for the given candidate ID.
func (h *Handler) GetCandidate(
	ctx context.Context,
	req *connect.Request[candidatev1.GetCandidateRequest],
) (*connect.Response[candidatev1.GetCandidateResponse], error) {
	msg := req.Msg
	c, err := h.svc.GetCandidate(ctx, msg.GetCandidateId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&candidatev1.GetCandidateResponse{
		Candidate: toProtoCandidate(c),
	}), nil
}

// UpdateCandidate updates editable fields on a candidate profile.
func (h *Handler) UpdateCandidate(
	ctx context.Context,
	req *connect.Request[candidatev1.UpdateCandidateRequest],
) (*connect.Response[candidatev1.UpdateCandidateResponse], error) {
	msg := req.Msg
	c, err := h.svc.UpdateCandidate(ctx, msg.GetCandidateId(), msg.GetBio(), msg.GetLocation())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&candidatev1.UpdateCandidateResponse{
		Candidate: toProtoCandidate(c),
	}), nil
}

// GetCapabilityProfile returns the full capability scores for a candidate.
// Results are cached in Redis for profileCacheTTL to reduce DB load.
func (h *Handler) GetCapabilityProfile(
	ctx context.Context,
	req *connect.Request[candidatev1.GetCapabilityProfileRequest],
) (*connect.Response[candidatev1.GetCapabilityProfileResponse], error) {
	cacheKey := "profile:" + req.Msg.GetCandidateId()

	if h.redis != nil {
		if cached, err := h.redis.Get(ctx, cacheKey); err == nil {
			var resp candidatev1.GetCapabilityProfileResponse
			if umErr := protojson.Unmarshal([]byte(cached), &resp); umErr == nil {
				return connect.NewResponse(&resp), nil
			}
		}
	}

	msg := req.Msg
	scores, err := h.svc.GetCapabilityProfile(ctx, msg.GetCandidateId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	result := &candidatev1.GetCapabilityProfileResponse{
		Profile: toProtoCapabilityProfile(msg.GetCandidateId(), scores),
	}

	if h.redis != nil {
		if data, mErr := protojson.Marshal(result); mErr == nil {
			_ = h.redis.Set(ctx, cacheKey, string(data), profileCacheTTL)
		}
	}

	return connect.NewResponse(result), nil
}

// ListSubmissionHistory returns a paginated list of past assessment submissions.
func (h *Handler) ListSubmissionHistory(
	ctx context.Context,
	req *connect.Request[candidatev1.ListSubmissionHistoryRequest],
) (*connect.Response[candidatev1.ListSubmissionHistoryResponse], error) {
	msg := req.Msg
	page := msg.GetPage().GetPage()
	if page < 1 {
		page = 1
	}
	pageSize := msg.GetPage().GetPageSize()
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	subs, total, err := h.svc.ListSubmissionHistory(ctx, msg.GetCandidateId(), pageSize, offset)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	totalPages := (total + pageSize - 1) / pageSize

	return connect.NewResponse(&candidatev1.ListSubmissionHistoryResponse{
		Submissions: toProtoSubmissionSummaries(subs),
		Page: &commonv1.PageResponse{
			Total:      int64(total),
			Page:       page,
			PageSize:   pageSize,
			TotalPages: totalPages,
		},
	}), nil
}

// UpdateCapabilityScores is called by the scoring-service to write new scores.
// It invalidates the profile cache for the affected candidate.
func (h *Handler) UpdateCapabilityScores(
	ctx context.Context,
	req *connect.Request[candidatev1.UpdateCapabilityScoresRequest],
) (*connect.Response[candidatev1.UpdateCapabilityScoresResponse], error) {
	msg := req.Msg

	var updates []service.ScoreUpdate
	for _, u := range msg.GetScores() {
		updates = append(updates, service.ScoreUpdate{
			Dimension:  u.GetDimension(),
			Score:      u.GetScore(),
			Confidence: u.GetConfidence(),
		})
	}

	scores, err := h.svc.UpdateCapabilityScores(ctx, msg.GetCandidateId(), msg.GetSubmissionId(), updates)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	if h.redis != nil {
		_ = h.redis.Del(ctx, "profile:"+msg.GetCandidateId())
	}

	return connect.NewResponse(&candidatev1.UpdateCapabilityScoresResponse{
		Profile: toProtoCapabilityProfile(msg.GetCandidateId(), scores),
	}), nil
}

// ---- mappers ----

func toProtoCandidate(c *domain.Candidate) *candidatev1.Candidate {
	if c == nil {
		return nil
	}
	return &candidatev1.Candidate{
		Id:        c.ID,
		FullName:  c.FullName,
		Email:     c.Email,
		Bio:       c.Bio,
		Location:  c.Location,
		CreatedAt: timestamppb.New(c.CreatedAt),
		UpdatedAt: timestamppb.New(c.UpdatedAt),
	}
}

func toProtoCapabilityProfile(candidateID string, scores []*domain.CapabilityScore) *candidatev1.CapabilityProfile {
	var protoScores []*candidatev1.CapabilityScore
	var totalScore int
	var totalEvidence int
	for _, s := range scores {
		protoScores = append(protoScores, &candidatev1.CapabilityScore{
			Dimension:       s.Dimension,
			Score:           int32(s.Score),
			Confidence:      s.Confidence,
			EvidenceCount:   int32(s.EvidenceCount),
			LastEvaluatedAt: timestamppb.New(s.LastEvaluatedAt),
		})
		totalScore += s.Score
		totalEvidence += s.EvidenceCount
	}

	var avgScore int32
	var confidence commonv1.CapabilityConfidence = commonv1.CapabilityConfidence_CAPABILITY_CONFIDENCE_LOW
	if len(scores) > 0 {
		avgScore = int32(totalScore / len(scores))
		avgEvidence := float64(totalEvidence) / float64(len(scores))
		switch {
		case avgEvidence >= 15:
			confidence = commonv1.CapabilityConfidence_CAPABILITY_CONFIDENCE_VERIFIED
		case avgEvidence >= 5:
			confidence = commonv1.CapabilityConfidence_CAPABILITY_CONFIDENCE_HIGH
		case avgEvidence >= 2:
			confidence = commonv1.CapabilityConfidence_CAPABILITY_CONFIDENCE_MEDIUM
		default:
			confidence = commonv1.CapabilityConfidence_CAPABILITY_CONFIDENCE_LOW
		}
	}

	var lastEvaluated time.Time
	for _, s := range scores {
		if s.LastEvaluatedAt.After(lastEvaluated) {
			lastEvaluated = s.LastEvaluatedAt
		}
	}

	var lastEvaluatedProto *timestamppb.Timestamp
	if !lastEvaluated.IsZero() {
		lastEvaluatedProto = timestamppb.New(lastEvaluated)
	}

	return &candidatev1.CapabilityProfile{
		CandidateId:       candidateID,
		Scores:            protoScores,
		OverallScore:      avgScore,
		OverallConfidence: confidence,
		LastEvaluatedAt:   lastEvaluatedProto,
	}
}

func toProtoSubmissionSummaries(subs []*domain.SubmissionSummary) []*candidatev1.SubmissionSummary {
	var out []*candidatev1.SubmissionSummary
	for _, s := range subs {
		out = append(out, &candidatev1.SubmissionSummary{
			Id:              s.ID,
			AssessmentId:    s.AssessmentID,
			AssessmentTitle: s.AssessmentTitle,
			OverallScore:    int32(s.OverallScore),
			SubmittedAt:     timestamppb.New(s.SubmittedAt),
		})
	}
	return out
}
