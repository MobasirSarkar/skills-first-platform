// Package handler implements the ConnectRPC RecruiterService handler.
package handler

import (
	"context"

	"connectrpc.com/connect"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	recruiterv1 "github.com/skills-first/platform/gen/proto/go/recruiter/v1"
	"github.com/skills-first/platform/gen/proto/go/recruiter/v1/recruiterv1connect"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/services/recruiter-service/internal/domain"
	"github.com/skills-first/platform/services/recruiter-service/internal/service"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Handler implements recruiterv1connect.RecruiterServiceHandler.
type Handler struct {
	recruiterv1connect.UnimplementedRecruiterServiceHandler
	svc *service.RecruiterService
}

// New constructs a Handler.
func New(svc *service.RecruiterService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateCompany(
	ctx context.Context,
	req *connect.Request[recruiterv1.CreateCompanyRequest],
) (*connect.Response[recruiterv1.CreateCompanyResponse], error) {
	msg := req.Msg
	c, err := h.svc.CreateCompany(ctx, msg.GetRecruiterUserId(), msg.GetName(), msg.GetWebsite(), msg.GetDescription())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&recruiterv1.CreateCompanyResponse{
		Company: toProtoCompany(c),
	}), nil
}

func (h *Handler) GetCompany(
	ctx context.Context,
	req *connect.Request[recruiterv1.GetCompanyRequest],
) (*connect.Response[recruiterv1.GetCompanyResponse], error) {
	c, err := h.svc.GetCompany(ctx, req.Msg.GetCompanyId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&recruiterv1.GetCompanyResponse{
		Company: toProtoCompany(c),
	}), nil
}

func (h *Handler) UpdateCompany(
	ctx context.Context,
	req *connect.Request[recruiterv1.UpdateCompanyRequest],
) (*connect.Response[recruiterv1.UpdateCompanyResponse], error) {
	msg := req.Msg
	c, err := h.svc.UpdateCompany(ctx, msg.GetCompanyId(), msg.GetName(), msg.GetWebsite(), msg.GetDescription())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&recruiterv1.UpdateCompanyResponse{
		Company: toProtoCompany(c),
	}), nil
}

func (h *Handler) CreateJob(
	ctx context.Context,
	req *connect.Request[recruiterv1.CreateJobRequest],
) (*connect.Response[recruiterv1.CreateJobResponse], error) {
	msg := req.Msg
	reqs := make([]domain.JobRequirement, len(msg.GetRequirements()))
	for i, r := range msg.GetRequirements() {
		reqs[i] = domain.JobRequirement{
			Dimension: r.GetDimension().String(),
			MinScore:  int(r.GetMinScore()),
			Required:  r.GetRequired(),
		}
	}

	j, err := h.svc.CreateJob(ctx, msg.GetCompanyId(), msg.GetTitle(), msg.GetDescription(), reqs)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&recruiterv1.CreateJobResponse{
		Job: toProtoJob(j),
	}), nil
}

func (h *Handler) GetJob(
	ctx context.Context,
	req *connect.Request[recruiterv1.GetJobRequest],
) (*connect.Response[recruiterv1.GetJobResponse], error) {
	j, err := h.svc.GetJob(ctx, req.Msg.GetJobId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&recruiterv1.GetJobResponse{
		Job: toProtoJob(j),
	}), nil
}

func (h *Handler) ListJobs(
	ctx context.Context,
	req *connect.Request[recruiterv1.ListJobsRequest],
) (*connect.Response[recruiterv1.ListJobsResponse], error) {
	msg := req.Msg
	page := int(msg.GetPage().GetPage())
	pageSize := int(msg.GetPage().GetPageSize())

	jobs, total, err := h.svc.ListJobs(ctx, msg.GetCompanyId(), toDomainJobStatus(msg.GetStatus()), page, pageSize)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	protoJobs := make([]*recruiterv1.Job, len(jobs))
	for i, j := range jobs {
		protoJobs[i] = toProtoJob(j)
	}

	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	return connect.NewResponse(&recruiterv1.ListJobsResponse{
		Jobs: protoJobs,
		Page: &commonv1.PageResponse{
			Total:      int64(total),
			Page:       int32(page),
			PageSize:   int32(pageSize),
			TotalPages: int32(totalPages),
		},
	}), nil
}

func (h *Handler) SearchCandidates(
	ctx context.Context,
	req *connect.Request[recruiterv1.SearchCandidatesRequest],
) (*connect.Response[recruiterv1.SearchCandidatesResponse], error) {
	msg := req.Msg
	page := int(msg.GetPage().GetPage())
	pageSize := int(msg.GetPage().GetPageSize())

	results, total, err := h.svc.SearchCandidates(
		ctx,
		msg.GetJobId(),
		int(msg.GetMinOverallScore()),
		page,
		pageSize,
		msg.GetSortByScore(),
	)
	if err != nil {
		return nil, apperr.ToConnect(err)
	}

	protoCandidates := make([]*recruiterv1.BlindedCandidateProfile, len(results))
	for i, r := range results {
		protoCandidates[i] = toProtoBlindedCandidateProfile(r)
	}

	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	return connect.NewResponse(&recruiterv1.SearchCandidatesResponse{
		Candidates: protoCandidates,
		Page: &commonv1.PageResponse{
			Total:      int64(total),
			Page:       int32(page),
			PageSize:   int32(pageSize),
			TotalPages: int32(totalPages),
		},
	}), nil
}

func (h *Handler) GetBlindedCandidateProfile(
	ctx context.Context,
	req *connect.Request[recruiterv1.GetBlindedCandidateProfileRequest],
) (*connect.Response[recruiterv1.GetBlindedCandidateProfileResponse], error) {
	p, err := h.svc.GetBlindedCandidateProfile(ctx, req.Msg.GetCandidateId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&recruiterv1.GetBlindedCandidateProfileResponse{
		Profile: toProtoBlindedCandidateProfile(p),
	}), nil
}

func (h *Handler) ShortlistCandidate(
	ctx context.Context,
	req *connect.Request[recruiterv1.ShortlistCandidateRequest],
) (*connect.Response[recruiterv1.ShortlistCandidateResponse], error) {
	msg := req.Msg
	ok, err := h.svc.ShortlistCandidate(ctx, msg.GetJobId(), msg.GetCandidateId())
	if err != nil {
		return nil, apperr.ToConnect(err)
	}
	return connect.NewResponse(&recruiterv1.ShortlistCandidateResponse{
		Shortlisted: ok,
	}), nil
}

// ---- mappers ----

func toProtoJobStatus(s domain.JobStatus) recruiterv1.JobStatus {
	switch s {
	case domain.JobStatusDraft:
		return recruiterv1.JobStatus_JOB_STATUS_DRAFT
	case domain.JobStatusOpen:
		return recruiterv1.JobStatus_JOB_STATUS_OPEN
	case domain.JobStatusPaused:
		return recruiterv1.JobStatus_JOB_STATUS_PAUSED
	case domain.JobStatusClosed:
		return recruiterv1.JobStatus_JOB_STATUS_CLOSED
	default:
		return recruiterv1.JobStatus_JOB_STATUS_UNSPECIFIED
	}
}

func toDomainJobStatus(s recruiterv1.JobStatus) domain.JobStatus {
	switch s {
	case recruiterv1.JobStatus_JOB_STATUS_DRAFT:
		return domain.JobStatusDraft
	case recruiterv1.JobStatus_JOB_STATUS_OPEN:
		return domain.JobStatusOpen
	case recruiterv1.JobStatus_JOB_STATUS_PAUSED:
		return domain.JobStatusPaused
	case recruiterv1.JobStatus_JOB_STATUS_CLOSED:
		return domain.JobStatusClosed
	default:
		return domain.JobStatusUnspecified
	}
}

func toProtoCompany(c *domain.Company) *recruiterv1.Company {
	if c == nil {
		return nil
	}
	return &recruiterv1.Company{
		Id:          c.ID,
		Name:        c.Name,
		Website:     c.Website,
		Description: c.Description,
		CreatedAt:   timestamppb.New(c.CreatedAt),
	}
}

func toProtoJob(j *domain.Job) *recruiterv1.Job {
	if j == nil {
		return nil
	}
	reqs := make([]*recruiterv1.JobRequirement, len(j.Requirements))
	for i, r := range j.Requirements {
		dim := commonv1.CapabilityDimension(commonv1.CapabilityDimension_value[r.Dimension])
		reqs[i] = &recruiterv1.JobRequirement{
			Dimension: dim,
			MinScore:  int32(r.MinScore),
			Required:  r.Required,
		}
	}
	return &recruiterv1.Job{
		Id:           j.ID,
		CompanyId:    j.CompanyID,
		Title:        j.Title,
		Description:  j.Description,
		Requirements: reqs,
		Status:       toProtoJobStatus(j.Status),
		CreatedAt:    timestamppb.New(j.CreatedAt),
	}
}

func toProtoBlindedCandidateProfile(p *domain.BlindedCandidateProfile) *recruiterv1.BlindedCandidateProfile {
	if p == nil {
		return nil
	}
	scores := make([]*recruiterv1.DimensionScoreSummary, len(p.DimensionScores))
	for i, ds := range p.DimensionScores {
		dim := commonv1.CapabilityDimension(commonv1.CapabilityDimension_value[ds.Dimension])
		conf := commonv1.CapabilityConfidence(commonv1.CapabilityConfidence_value[ds.Confidence])
		scores[i] = &recruiterv1.DimensionScoreSummary{
			Dimension:  dim,
			Score:      int32(ds.Score),
			Confidence: conf,
		}
	}
	conf := commonv1.CapabilityConfidence(commonv1.CapabilityConfidence_value[p.OverallConfidence])
	return &recruiterv1.BlindedCandidateProfile{
		CandidateId:       p.CandidateID,
		OverallScore:      int32(p.OverallScore),
		OverallConfidence: conf,
		DimensionScores:   scores,
		AssessmentCount:   int32(p.AssessmentCount),
	}
}
