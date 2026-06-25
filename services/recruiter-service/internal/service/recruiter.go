package service

import (
	"context"
	"errors"
	"sort"

	"connectrpc.com/connect"
	candidatev1 "github.com/skills-first/platform/gen/proto/go/candidate/v1"
	"github.com/skills-first/platform/gen/proto/go/candidate/v1/candidatev1connect"
	"github.com/skills-first/platform/pkg/apperr"
	"github.com/skills-first/platform/pkg/logger"
	"github.com/skills-first/platform/services/recruiter-service/internal/domain"
	"github.com/skills-first/platform/services/recruiter-service/internal/events"
	"github.com/skills-first/platform/services/recruiter-service/internal/repository"
	"go.uber.org/zap"
)

// RecruiterService coordinates business operations on companies, jobs, and candidate discoverability.
type RecruiterService struct {
	repo            repository.Repository
	publisher       *events.Publisher
	candidateClient candidatev1connect.CandidateServiceClient
	getCandidateIDs func(ctx context.Context) ([]string, error)
}

// NewRecruiterService constructs a RecruiterService.
func NewRecruiterService(
	repo repository.Repository,
	publisher *events.Publisher,
	candidateClient candidatev1connect.CandidateServiceClient,
	getCandidateIDs func(ctx context.Context) ([]string, error),
) *RecruiterService {
	return &RecruiterService{
		repo:            repo,
		publisher:       publisher,
		candidateClient: candidateClient,
		getCandidateIDs: getCandidateIDs,
	}
}

// CreateCompany creates a company profile.
func (s *RecruiterService) CreateCompany(ctx context.Context, recruiterUserID, name, website, description string) (*domain.Company, error) {
	if recruiterUserID == "" || name == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "recruiter_user_id and name are required")
	}
	c, err := s.repo.CreateCompany(ctx, &domain.Company{
		RecruiterUserID: recruiterUserID,
		Name:            name,
		Website:         website,
		Description:     description,
	})
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to create company", err)
	}
	return c, nil
}

// GetCompany fetches a company profile by ID.
func (s *RecruiterService) GetCompany(ctx context.Context, id string) (*domain.Company, error) {
	if id == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "company_id is required")
	}
	c, err := s.repo.GetCompany(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrCompanyNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "company not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to get company", err)
	}
	return c, nil
}

// UpdateCompany updates a company profile.
func (s *RecruiterService) UpdateCompany(ctx context.Context, id, name, website, description string) (*domain.Company, error) {
	if id == "" || name == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "company_id and name are required")
	}
	c, err := s.repo.UpdateCompany(ctx, &domain.Company{
		ID:          id,
		Name:        name,
		Website:     website,
		Description: description,
	})
	if err != nil {
		if errors.Is(err, domain.ErrCompanyNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "company not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to update company", err)
	}
	return c, nil
}

// CreateJob posts a new job.
func (s *RecruiterService) CreateJob(ctx context.Context, companyID, title, description string, reqs []domain.JobRequirement) (*domain.Job, error) {
	if companyID == "" || title == "" || description == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "company_id, title, and description are required")
	}
	j, err := s.repo.CreateJob(ctx, &domain.Job{
		CompanyID:    companyID,
		Title:        title,
		Description:  description,
		Status:       domain.JobStatusDraft,
		Requirements: reqs,
	})
	if err != nil {
		if errors.Is(err, domain.ErrCompanyNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "company not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to create job", err)
	}
	return j, nil
}

// GetJob fetches a job.
func (s *RecruiterService) GetJob(ctx context.Context, id string) (*domain.Job, error) {
	if id == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "job_id is required")
	}
	j, err := s.repo.GetJob(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			return nil, apperr.New(apperr.CodeNotFound, "job not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to get job", err)
	}
	return j, nil
}

// ListJobs fetches jobs.
func (s *RecruiterService) ListJobs(ctx context.Context, companyID string, status domain.JobStatus, page, pageSize int) ([]*domain.Job, int, error) {
	if companyID == "" {
		return nil, 0, apperr.New(apperr.CodeInvalidArgument, "company_id is required")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	jobs, total, err := s.repo.ListJobs(ctx, companyID, status, offset, pageSize)
	if err != nil {
		return nil, 0, apperr.Wrap(apperr.CodeInternal, "failed to list jobs", err)
	}
	return jobs, total, nil
}

// ShortlistCandidate flags a candidate as shortlisted.
func (s *RecruiterService) ShortlistCandidate(ctx context.Context, jobID, candidateID string) (bool, error) {
	if jobID == "" || candidateID == "" {
		return false, apperr.New(apperr.CodeInvalidArgument, "job_id and candidate_id are required")
	}

	// Verify candidate profile exists in candidate-service
	_, err := s.candidateClient.GetCandidate(ctx, connect.NewRequest(&candidatev1.GetCandidateRequest{
		CandidateId: candidateID,
	}))
	if err != nil {
		var connectErr *connect.Error
		if errors.As(err, &connectErr) && connectErr.Code() == connect.CodeNotFound {
			return false, apperr.New(apperr.CodeNotFound, "candidate profile not found")
		}
		return false, apperr.Wrap(apperr.CodeInternal, "failed to verify candidate profile existence", err)
	}

	err = s.repo.CreateShortlist(ctx, &domain.Shortlist{
		JobID:       jobID,
		CandidateID: candidateID,
	})
	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			return false, apperr.New(apperr.CodeNotFound, "job not found")
		}
		if errors.Is(err, domain.ErrAlreadyShortlisted) {
			return false, apperr.New(apperr.CodeAlreadyExists, "candidate already shortlisted for this job")
		}
		return false, apperr.Wrap(apperr.CodeInternal, "failed to shortlist candidate", err)
	}

	return true, nil
}

// GetBlindedCandidateProfile fetches capability scores without PII.
func (s *RecruiterService) GetBlindedCandidateProfile(ctx context.Context, candidateID string) (*domain.BlindedCandidateProfile, error) {
	if candidateID == "" {
		return nil, apperr.New(apperr.CodeInvalidArgument, "candidate_id is required")
	}

	res, err := s.candidateClient.GetCapabilityProfile(ctx, connect.NewRequest(&candidatev1.GetCapabilityProfileRequest{
		CandidateId: candidateID,
	}))
	if err != nil {
		var connectErr *connect.Error
		if errors.As(err, &connectErr) && connectErr.Code() == connect.CodeNotFound {
			return nil, apperr.New(apperr.CodeNotFound, "candidate capability profile not found")
		}
		return nil, apperr.Wrap(apperr.CodeInternal, "failed to fetch capability profile", err)
	}

	profile := res.Msg.Profile
	if profile == nil {
		return nil, apperr.New(apperr.CodeNotFound, "candidate capability profile is empty")
	}

	blinded := &domain.BlindedCandidateProfile{
		CandidateID:       profile.CandidateId,
		OverallScore:      int(profile.OverallScore),
		OverallConfidence: profile.OverallConfidence.String(),
		AssessmentCount:   0,
	}

	maxCount := 0
	for _, sc := range profile.Scores {
		if int(sc.EvidenceCount) > maxCount {
			maxCount = int(sc.EvidenceCount)
		}
		blinded.DimensionScores = append(blinded.DimensionScores, domain.DimensionScoreSummary{
			Dimension:  sc.Dimension.String(),
			Score:      int(sc.Score),
			Confidence: sc.Confidence.String(),
		})
	}
	blinded.AssessmentCount = maxCount

	return blinded, nil
}

// SearchCandidates searches blinded profiles matching a job's requirements.
func (s *RecruiterService) SearchCandidates(ctx context.Context, jobID string, minOverallScore int, page, pageSize int, sortByScore bool) ([]*domain.BlindedCandidateProfile, int, error) {
	log := logger.FromContext(ctx)

	if jobID == "" {
		return nil, 0, apperr.New(apperr.CodeInvalidArgument, "job_id is required")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	} else if pageSize > 100 {
		pageSize = 100
	}

	// 1. Get job requirements
	job, err := s.repo.GetJob(ctx, jobID)
	if err != nil {
		if errors.Is(err, domain.ErrJobNotFound) {
			return nil, 0, apperr.New(apperr.CodeNotFound, "job not found")
		}
		return nil, 0, apperr.Wrap(apperr.CodeInternal, "failed to get job for search", err)
	}

	// 2. Get candidate IDs
	candidateIDs, err := s.getCandidateIDs(ctx)
	if err != nil {
		return nil, 0, apperr.Wrap(apperr.CodeInternal, "failed to get candidate list", err)
	}

	// 3. Match profiles
	var matches []*domain.BlindedCandidateProfile
	for _, cID := range candidateIDs {
		res, err := s.candidateClient.GetCapabilityProfile(ctx, connect.NewRequest(&candidatev1.GetCapabilityProfileRequest{
			CandidateId: cID,
		}))
		if err != nil {
			log.Warn("failed to fetch capability profile for candidate", zap.String("candidate_id", cID), zap.Error(err))
			continue
		}
		profile := res.Msg.Profile
		if profile == nil {
			continue
		}

		if minOverallScore > 0 && int(profile.OverallScore) < minOverallScore {
			continue
		}

		meetsRequirements := true
		for _, req := range job.Requirements {
			if !req.Required {
				continue
			}

			var candidateScore int32 = 0
			found := false
			for _, cs := range profile.Scores {
				if cs.Dimension.String() == req.Dimension {
					candidateScore = cs.Score
					found = true
					break
				}
			}

			if !found || int(candidateScore) < req.MinScore {
				meetsRequirements = false
				break
			}
		}

		if !meetsRequirements {
			continue
		}

		blinded := &domain.BlindedCandidateProfile{
			CandidateID:       profile.CandidateId,
			OverallScore:      int(profile.OverallScore),
			OverallConfidence: profile.OverallConfidence.String(),
		}
		maxCount := 0
		for _, sc := range profile.Scores {
			if int(sc.EvidenceCount) > maxCount {
				maxCount = int(sc.EvidenceCount)
			}
			blinded.DimensionScores = append(blinded.DimensionScores, domain.DimensionScoreSummary{
				Dimension:  sc.Dimension.String(),
				Score:      int(sc.Score),
				Confidence: sc.Confidence.String(),
			})
		}
		blinded.AssessmentCount = maxCount

		matches = append(matches, blinded)
	}

	// 4. Sort
	if sortByScore {
		sort.Slice(matches, func(i, j int) bool {
			return matches[i].OverallScore > matches[j].OverallScore
		})
	}

	// 5. Paginate
	total := len(matches)
	offset := (page - 1) * pageSize
	if offset >= total {
		return []*domain.BlindedCandidateProfile{}, total, nil
	}

	end := offset + pageSize
	if end > total {
		end = total
	}

	return matches[offset:end], total, nil
}
