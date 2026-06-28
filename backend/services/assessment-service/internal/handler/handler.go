// Package handler implements the ConnectRPC AssessmentService handler.
package handler

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect"
	assessmentv1 "github.com/skills-first/platform/gen/proto/go/assessment/v1"
	"github.com/skills-first/platform/gen/proto/go/assessment/v1/assessmentv1connect"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/pkg/interceptor"
	pkgredis "github.com/skills-first/platform/pkg/redis"
	"github.com/skills-first/platform/services/assessment-service/internal/domain"
	"github.com/skills-first/platform/services/assessment-service/internal/service"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	assessmentCacheTTL = 10 * time.Minute
	catalogCacheTTL    = 10 * time.Minute
)

// Handler implements assessmentv1connect.AssessmentServiceHandler.
type Handler struct {
	assessmentv1connect.UnimplementedAssessmentServiceHandler
	svc   *service.AssessmentService
	redis *pkgredis.Client
}

// New constructs a Handler that delegates to svc.
// redis may be nil — caching is skipped gracefully when not available.
func New(svc *service.AssessmentService, redis *pkgredis.Client) *Handler {
	return &Handler{svc: svc, redis: redis}
}

// ListAssessments returns available assessments, optionally filtered.
// Results are cached per unique filter combination for catalogCacheTTL.
func (h *Handler) ListAssessments(
	ctx context.Context,
	req *connect.Request[assessmentv1.ListAssessmentsRequest],
) (*connect.Response[assessmentv1.ListAssessmentsResponse], error) {
	msg := req.Msg

	var category string
	if msg.Category != assessmentv1.AssessmentCategory_ASSESSMENT_CATEGORY_UNSPECIFIED {
		category = msg.Category.String()
	}

	var page, pageSize int
	if msg.Page != nil {
		page = int(msg.Page.Page)
		pageSize = int(msg.Page.PageSize)
	}

	cacheKey := fmt.Sprintf("assessments:%d:%d:%s:%d:%d", page, pageSize, category, msg.MinDifficulty, msg.MaxDifficulty)

	if h.redis != nil {
		if cached, err := h.redis.Get(ctx, cacheKey); err == nil {
			var resp assessmentv1.ListAssessmentsResponse
			if umErr := protojson.Unmarshal([]byte(cached), &resp); umErr == nil {
				return connect.NewResponse(&resp), nil
			}
		}
	}

	asts, total, err := h.svc.ListAssessments(ctx, category, int(msg.MinDifficulty), int(msg.MaxDifficulty), page, pageSize)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	protoAsts := make([]*assessmentv1.Assessment, 0, len(asts))
	for _, ast := range asts {
		protoAsts = append(protoAsts, toProtoAssessment(ast))
	}

	var totalPages int32
	if pageSize > 0 {
		totalPages = int32((total + int64(pageSize) - 1) / int64(pageSize))
	}

	result := &assessmentv1.ListAssessmentsResponse{
		Assessments: protoAsts,
		Page: &commonv1.PageResponse{
			Total:      total,
			Page:       int32(page),
			PageSize:   int32(pageSize),
			TotalPages: totalPages,
		},
	}

	if h.redis != nil {
		if data, mErr := protojson.Marshal(result); mErr == nil {
			_ = h.redis.Set(ctx, cacheKey, string(data), catalogCacheTTL)
		}
	}

	return connect.NewResponse(result), nil
}

// GetAssessment returns a single assessment with its tasks and resources.
// Results are cached per assessmentId for assessmentCacheTTL.
func (h *Handler) GetAssessment(
	ctx context.Context,
	req *connect.Request[assessmentv1.GetAssessmentRequest],
) (*connect.Response[assessmentv1.GetAssessmentResponse], error) {
	cacheKey := "assessment:" + req.Msg.GetAssessmentId()

	if h.redis != nil {
		if cached, err := h.redis.Get(ctx, cacheKey); err == nil {
			var resp assessmentv1.GetAssessmentResponse
			if umErr := protojson.Unmarshal([]byte(cached), &resp); umErr == nil {
				return connect.NewResponse(&resp), nil
			}
		}
	}

	ast, err := h.svc.GetAssessment(ctx, req.Msg.GetAssessmentId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	result := &assessmentv1.GetAssessmentResponse{
		Assessment: toProtoAssessment(ast),
	}

	if h.redis != nil {
		if data, mErr := protojson.Marshal(result); mErr == nil {
			_ = h.redis.Set(ctx, cacheKey, string(data), assessmentCacheTTL)
		}
	}

	return connect.NewResponse(result), nil
}

// StartAssessment begins a candidate's attempt on an assessment.
func (h *Handler) StartAssessment(
	ctx context.Context,
	req *connect.Request[assessmentv1.StartAssessmentRequest],
) (*connect.Response[assessmentv1.StartAssessmentResponse], error) {
	msg := req.Msg

	authedUserID := interceptor.UserIDFromContext(ctx)
	if authedUserID != "" && msg.GetCandidateId() != authedUserID {
		return nil, apperr.ToConnect(apperr.ErrForbidden)
	}

	sub, err := h.svc.StartAssessment(ctx, msg.GetAssessmentId(), msg.GetCandidateId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	return connect.NewResponse(&assessmentv1.StartAssessmentResponse{
		Submission: toProtoSubmission(sub),
	}), nil
}

// SubmitAssessment finalises a candidate's submission.
func (h *Handler) SubmitAssessment(
	ctx context.Context,
	req *connect.Request[assessmentv1.SubmitAssessmentRequest],
) (*connect.Response[assessmentv1.SubmitAssessmentResponse], error) {
	msg := req.Msg

	authedUserID := interceptor.UserIDFromContext(ctx)
	if authedUserID != "" && msg.GetCandidateId() != authedUserID {
		return nil, apperr.ToConnect(apperr.ErrForbidden)
	}

	taskSubs := make([]*domain.TaskSubmission, 0, len(msg.GetTaskSubmissions()))
	for _, ts := range msg.GetTaskSubmissions() {
		taskSubs = append(taskSubs, &domain.TaskSubmission{
			TaskID:         ts.TaskId,
			Content:        ts.Content,
			SubmissionType: ts.SubmissionType.String(),
		})
	}

	sub, err := h.svc.SubmitAssessment(ctx, msg.GetSubmissionId(), msg.GetCandidateId(), taskSubs)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	return connect.NewResponse(&assessmentv1.SubmitAssessmentResponse{
		Submission: toProtoSubmission(sub),
	}), nil
}

// GetSubmission returns a single submission by ID.
func (h *Handler) GetSubmission(
	ctx context.Context,
	req *connect.Request[assessmentv1.GetSubmissionRequest],
) (*connect.Response[assessmentv1.GetSubmissionResponse], error) {
	sub, err := h.svc.GetSubmission(ctx, req.Msg.GetSubmissionId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	authedUserID := interceptor.UserIDFromContext(ctx)
	authedRole := interceptor.UserRoleFromContext(ctx)
	if authedUserID != "" && authedRole == "USER_ROLE_CANDIDATE" && sub.CandidateID != authedUserID {
		return nil, apperr.ToConnect(apperr.ErrForbidden)
	}

	return connect.NewResponse(&assessmentv1.GetSubmissionResponse{
		Submission: toProtoSubmission(sub),
	}), nil
}

// ListMySubmissions returns a candidate's own paginated submissions.
func (h *Handler) ListMySubmissions(
	ctx context.Context,
	req *connect.Request[assessmentv1.ListMySubmissionsRequest],
) (*connect.Response[assessmentv1.ListMySubmissionsResponse], error) {
	msg := req.Msg

	authedUserID := interceptor.UserIDFromContext(ctx)
	if authedUserID != "" && msg.GetCandidateId() != authedUserID {
		return nil, apperr.ToConnect(apperr.ErrForbidden)
	}

	var page, pageSize int
	if msg.Page != nil {
		page = int(msg.Page.Page)
		pageSize = int(msg.Page.PageSize)
	}

	subs, total, err := h.svc.ListMySubmissions(ctx, msg.GetCandidateId(), page, pageSize)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	protoSubs := make([]*assessmentv1.Submission, 0, len(subs))
	for _, sub := range subs {
		protoSubs = append(protoSubs, toProtoSubmission(sub))
	}

	var totalPages int32
	if pageSize > 0 {
		totalPages = int32((total + int64(pageSize) - 1) / int64(pageSize))
	}

	return connect.NewResponse(&assessmentv1.ListMySubmissionsResponse{
		Submissions: protoSubs,
		Page: &commonv1.PageResponse{
			Total:      total,
			Page:       int32(page),
			PageSize:   int32(pageSize),
			TotalPages: totalPages,
		},
	}), nil
}

// ---- mappers ----

func mapCategoryToProto(c string) assessmentv1.AssessmentCategory {
	val, ok := assessmentv1.AssessmentCategory_value[c]
	if !ok {
		return assessmentv1.AssessmentCategory_ASSESSMENT_CATEGORY_UNSPECIFIED
	}
	return assessmentv1.AssessmentCategory(val)
}

func mapDimensionsToProto(dims []string) []commonv1.CapabilityDimension {
	out := make([]commonv1.CapabilityDimension, 0, len(dims))
	for _, d := range dims {
		val, ok := commonv1.CapabilityDimension_value[d]
		if ok {
			out = append(out, commonv1.CapabilityDimension(val))
		}
	}
	return out
}

func mapSubmissionTypeToProto(t string) assessmentv1.SubmissionType {
	val, ok := assessmentv1.SubmissionType_value[t]
	if !ok {
		return assessmentv1.SubmissionType_SUBMISSION_TYPE_UNSPECIFIED
	}
	return assessmentv1.SubmissionType(val)
}

func mapResourceTypeToProto(t string) assessmentv1.ResourceType {
	val, ok := assessmentv1.ResourceType_value[t]
	if !ok {
		return assessmentv1.ResourceType_RESOURCE_TYPE_UNSPECIFIED
	}
	return assessmentv1.ResourceType(val)
}

func mapSubmissionStatusToProto(s string) assessmentv1.SubmissionStatus {
	val, ok := assessmentv1.SubmissionStatus_value[s]
	if !ok {
		return assessmentv1.SubmissionStatus_SUBMISSION_STATUS_UNSPECIFIED
	}
	return assessmentv1.SubmissionStatus(val)
}

func toProtoAssessment(ast *domain.Assessment) *assessmentv1.Assessment {
	if ast == nil {
		return nil
	}

	tasks := make([]*assessmentv1.Task, 0, len(ast.Tasks))
	for _, t := range ast.Tasks {
		tasks = append(tasks, toProtoTask(t))
	}

	resources := make([]*assessmentv1.Resource, 0, len(ast.Resources))
	for _, r := range ast.Resources {
		resources = append(resources, toProtoResource(r))
	}

	return &assessmentv1.Assessment{
		Id:                   ast.ID,
		Title:                ast.Title,
		Description:          ast.Description,
		Difficulty:           int32(ast.Difficulty),
		DurationMinutes:      int32(ast.DurationMinutes),
		Category:             mapCategoryToProto(ast.Category),
		CapabilityDimensions: mapDimensionsToProto(ast.Dimensions),
		Tasks:                tasks,
		Resources:            resources,
		CreatedAt:            timestamppb.New(ast.CreatedAt),
	}
}

func toProtoTask(t *domain.Task) *assessmentv1.Task {
	if t == nil {
		return nil
	}
	return &assessmentv1.Task{
		Id:             t.ID,
		AssessmentId:   t.AssessmentID,
		Description:    t.Description,
		Order:          int32(t.Order),
		SubmissionType: mapSubmissionTypeToProto(t.SubmissionType),
	}
}

func toProtoResource(r *domain.Resource) *assessmentv1.Resource {
	if r == nil {
		return nil
	}
	return &assessmentv1.Resource{
		Id:           r.ID,
		AssessmentId: r.AssessmentID,
		Name:         r.Name,
		Type:         mapResourceTypeToProto(r.Type),
		Content:      r.Content,
	}
}

func toProtoSubmission(s *domain.Submission) *assessmentv1.Submission {
	if s == nil {
		return nil
	}

	taskSubs := make([]*assessmentv1.TaskSubmission, 0, len(s.TaskSubmissions))
	for _, ts := range s.TaskSubmissions {
		taskSubs = append(taskSubs, toProtoTaskSubmission(ts))
	}

	var submittedAt *timestamppb.Timestamp
	if s.SubmittedAt != nil {
		submittedAt = timestamppb.New(*s.SubmittedAt)
	}

	return &assessmentv1.Submission{
		Id:              s.ID,
		AssessmentId:    s.AssessmentID,
		CandidateId:     s.CandidateID,
		Status:          mapSubmissionStatusToProto(s.Status),
		TaskSubmissions: taskSubs,
		StartedAt:       timestamppb.New(s.StartedAt),
		SubmittedAt:     submittedAt,
	}
}

func toProtoTaskSubmission(ts *domain.TaskSubmission) *assessmentv1.TaskSubmission {
	if ts == nil {
		return nil
	}
	return &assessmentv1.TaskSubmission{
		TaskId:         ts.TaskID,
		Content:        ts.Content,
		SubmissionType: mapSubmissionTypeToProto(ts.SubmissionType),
	}
}
