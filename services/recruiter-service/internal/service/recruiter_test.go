package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"connectrpc.com/connect"
	candidatev1 "github.com/skills-first/platform/gen/proto/go/candidate/v1"
	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/services/recruiter-service/internal/domain"
	"github.com/skills-first/platform/services/recruiter-service/internal/events"
	"github.com/skills-first/platform/services/recruiter-service/internal/repository"
	"github.com/skills-first/platform/services/recruiter-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- in-memory fakes ----

type fakeRepository struct {
	companies     map[string]*domain.Company
	jobs          map[string]*domain.Job
	shortlists    []*domain.Shortlist
	nextCompanyID int
	nextJobID     int
	nextShortlist int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		companies: map[string]*domain.Company{},
		jobs:      map[string]*domain.Job{},
	}
}

func (f *fakeRepository) CreateCompany(_ context.Context, c *domain.Company) (*domain.Company, error) {
	f.nextCompanyID++
	out := *c
	out.ID = fmt.Sprintf("company-%d", f.nextCompanyID)
	out.CreatedAt = time.Now()
	f.companies[out.ID] = &out
	return &out, nil
}

func (f *fakeRepository) GetCompany(_ context.Context, id string) (*domain.Company, error) {
	c, ok := f.companies[id]
	if !ok {
		return nil, domain.ErrCompanyNotFound
	}
	return c, nil
}

func (f *fakeRepository) UpdateCompany(_ context.Context, c *domain.Company) (*domain.Company, error) {
	existing, ok := f.companies[c.ID]
	if !ok {
		return nil, domain.ErrCompanyNotFound
	}
	existing.Name = c.Name
	existing.Website = c.Website
	existing.Description = c.Description
	return existing, nil
}

func (f *fakeRepository) CreateJob(_ context.Context, j *domain.Job) (*domain.Job, error) {
	if _, exists := f.companies[j.CompanyID]; !exists {
		return nil, domain.ErrCompanyNotFound
	}
	f.nextJobID++
	out := *j
	out.ID = fmt.Sprintf("job-%d", f.nextJobID)
	out.CreatedAt = time.Now()

	out.Requirements = make([]domain.JobRequirement, len(j.Requirements))
	for i, r := range j.Requirements {
		out.Requirements[i] = domain.JobRequirement{
			ID:        fmt.Sprintf("req-%d-%d", f.nextJobID, i),
			JobID:     out.ID,
			Dimension: r.Dimension,
			MinScore:  r.MinScore,
			Required:  r.Required,
		}
	}

	f.jobs[out.ID] = &out
	return &out, nil
}

func (f *fakeRepository) GetJob(_ context.Context, id string) (*domain.Job, error) {
	j, ok := f.jobs[id]
	if !ok {
		return nil, domain.ErrJobNotFound
	}
	return j, nil
}

func (f *fakeRepository) ListJobs(_ context.Context, companyID string, status domain.JobStatus, offset, limit int) ([]*domain.Job, int, error) {
	var matches []*domain.Job
	for _, j := range f.jobs {
		if j.CompanyID == companyID {
			if status == "" || status == domain.JobStatusUnspecified || j.Status == status {
				matches = append(matches, j)
			}
		}
	}
	total := len(matches)
	if offset >= total {
		return []*domain.Job{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return matches[offset:end], total, nil
}

func (f *fakeRepository) CreateShortlist(_ context.Context, s *domain.Shortlist) error {
	if _, exists := f.jobs[s.JobID]; !exists {
		return domain.ErrJobNotFound
	}
	for _, existing := range f.shortlists {
		if existing.JobID == s.JobID && existing.CandidateID == s.CandidateID {
			return domain.ErrAlreadyShortlisted
		}
	}
	f.nextShortlist++
	out := *s
	out.ID = fmt.Sprintf("sh-%d", f.nextShortlist)
	out.CreatedAt = time.Now()
	f.shortlists = append(f.shortlists, &out)
	*s = out
	return nil
}

func (f *fakeRepository) IsCandidateShortlisted(_ context.Context, jobID, candidateID string) (bool, error) {
	for _, existing := range f.shortlists {
		if existing.JobID == jobID && existing.CandidateID == candidateID {
			return true, nil
		}
	}
	return false, nil
}

var _ repository.Repository = (*fakeRepository)(nil)

type fakeCandidateClient struct {
	candidates map[string]*candidatev1.Candidate
	profiles   map[string]*candidatev1.CapabilityProfile
}

func newFakeCandidateClient() *fakeCandidateClient {
	return &fakeCandidateClient{
		candidates: map[string]*candidatev1.Candidate{},
		profiles:   map[string]*candidatev1.CapabilityProfile{},
	}
}

func (f *fakeCandidateClient) CreateCandidate(_ context.Context, _ *connect.Request[candidatev1.CreateCandidateRequest]) (*connect.Response[candidatev1.CreateCandidateResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unimplemented"))
}

func (f *fakeCandidateClient) GetCandidate(_ context.Context, req *connect.Request[candidatev1.GetCandidateRequest]) (*connect.Response[candidatev1.GetCandidateResponse], error) {
	c, ok := f.candidates[req.Msg.CandidateId]
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("candidate not found"))
	}
	return connect.NewResponse(&candidatev1.GetCandidateResponse{Candidate: c}), nil
}

func (f *fakeCandidateClient) UpdateCandidate(_ context.Context, _ *connect.Request[candidatev1.UpdateCandidateRequest]) (*connect.Response[candidatev1.UpdateCandidateResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unimplemented"))
}

func (f *fakeCandidateClient) GetCapabilityProfile(_ context.Context, req *connect.Request[candidatev1.GetCapabilityProfileRequest]) (*connect.Response[candidatev1.GetCapabilityProfileResponse], error) {
	p, ok := f.profiles[req.Msg.CandidateId]
	if !ok {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("profile not found"))
	}
	return connect.NewResponse(&candidatev1.GetCapabilityProfileResponse{Profile: p}), nil
}

func (f *fakeCandidateClient) ListSubmissionHistory(_ context.Context, _ *connect.Request[candidatev1.ListSubmissionHistoryRequest]) (*connect.Response[candidatev1.ListSubmissionHistoryResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unimplemented"))
}

func (f *fakeCandidateClient) UpdateCapabilityScores(_ context.Context, _ *connect.Request[candidatev1.UpdateCapabilityScoresRequest]) (*connect.Response[candidatev1.UpdateCapabilityScoresResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errors.New("unimplemented"))
}

// ---- Test suite ----

func setupTest() (*fakeRepository, *fakeCandidateClient, *service.RecruiterService) {
	repo := newFakeRepository()
	client := newFakeCandidateClient()
	getCandIDs := func(ctx context.Context) ([]string, error) {
		var ids []string
		for id := range client.candidates {
			ids = append(ids, id)
		}
		return ids, nil
	}
	svc := service.NewRecruiterService(repo, events.NewPublisher(nil), client, getCandIDs)
	return repo, client, svc
}

func TestCompanyCRUD(t *testing.T) {
	t.Parallel()
	_, _, svc := setupTest()

	t.Run("CreateCompany_HappyPath", func(t *testing.T) {
		c, err := svc.CreateCompany(context.Background(), "user-rec", "Acme Corp", "https://acme.com", "Acme Inc")
		require.NoError(t, err)
		assert.NotEmpty(t, c.ID)
		assert.Equal(t, "Acme Corp", c.Name)
	})

	t.Run("CreateCompany_MissingFields", func(t *testing.T) {
		_, err := svc.CreateCompany(context.Background(), "", "Acme Corp", "", "")
		assert.Error(t, err)
	})

	t.Run("GetCompany_NotFound", func(t *testing.T) {
		_, err := svc.GetCompany(context.Background(), "nonexistent")
		assert.Error(t, err)
	})

	t.Run("UpdateCompany_HappyPath", func(t *testing.T) {
		c, err := svc.CreateCompany(context.Background(), "user-rec", "Acme", "", "")
		require.NoError(t, err)

		updated, err := svc.UpdateCompany(context.Background(), c.ID, "New Acme", "https://newacme.com", "Updated")
		require.NoError(t, err)
		assert.Equal(t, "New Acme", updated.Name)
		assert.Equal(t, "https://newacme.com", updated.Website)
	})
}

func TestJobCRUD(t *testing.T) {
	t.Parallel()
	_, _, svc := setupTest()

	// Seed company
	c, err := svc.CreateCompany(context.Background(), "user-rec", "Acme Corp", "", "")
	require.NoError(t, err)

	t.Run("CreateJob_HappyPath", func(t *testing.T) {
		reqs := []domain.JobRequirement{
			{Dimension: "CAPABILITY_DIMENSION_DEBUGGING", MinScore: 70, Required: true},
		}
		j, err := svc.CreateJob(context.Background(), c.ID, "Software Engineer", "Description", reqs)
		require.NoError(t, err)
		assert.NotEmpty(t, j.ID)
		assert.Len(t, j.Requirements, 1)
		assert.Equal(t, "CAPABILITY_DIMENSION_DEBUGGING", j.Requirements[0].Dimension)
	})

	t.Run("CreateJob_CompanyNotFound", func(t *testing.T) {
		_, err := svc.CreateJob(context.Background(), "nonexistent-comp", "Title", "Desc", nil)
		assert.Error(t, err)
	})

	t.Run("GetJob_HappyPath", func(t *testing.T) {
		j, err := svc.CreateJob(context.Background(), c.ID, "title", "desc", nil)
		require.NoError(t, err)

		fetched, err := svc.GetJob(context.Background(), j.ID)
		require.NoError(t, err)
		assert.Equal(t, j.ID, fetched.ID)
	})
}

func TestShortlistCandidate(t *testing.T) {
	t.Parallel()
	_, client, svc := setupTest()

	// Seed company + job
	c, err := svc.CreateCompany(context.Background(), "user-rec", "Acme Corp", "", "")
	require.NoError(t, err)
	j, err := svc.CreateJob(context.Background(), c.ID, "title", "desc", nil)
	require.NoError(t, err)

	// Seed candidate in candidate-service client
	client.candidates["cand-1"] = &candidatev1.Candidate{
		Id:       "cand-1",
		FullName: "Alice",
		Email:    "alice@example.com",
	}

	t.Run("Shortlist_HappyPath", func(t *testing.T) {
		success, err := svc.ShortlistCandidate(context.Background(), j.ID, "cand-1")
		require.NoError(t, err)
		assert.True(t, success)
	})

	t.Run("Shortlist_CandidateNotFound", func(t *testing.T) {
		_, err := svc.ShortlistCandidate(context.Background(), j.ID, "nonexistent-cand")
		assert.Error(t, err)
	})

	t.Run("Shortlist_AlreadyShortlisted", func(t *testing.T) {
		_, err := svc.ShortlistCandidate(context.Background(), j.ID, "cand-1")
		assert.Error(t, err)
	})
}

func TestSearchCandidates(t *testing.T) {
	t.Parallel()
	_, client, svc := setupTest()

	// Seed company + job with debugging requirement >= 75
	c, err := svc.CreateCompany(context.Background(), "user-rec", "Acme Corp", "", "")
	require.NoError(t, err)

	reqs := []domain.JobRequirement{
		{Dimension: "CAPABILITY_DIMENSION_DEBUGGING", MinScore: 75, Required: true},
	}
	j, err := svc.CreateJob(context.Background(), c.ID, "Job title", "desc", reqs)
	require.NoError(t, err)

	// Seed candidates in candidate-service client
	client.candidates["cand-1"] = &candidatev1.Candidate{Id: "cand-1"}
	client.profiles["cand-1"] = &candidatev1.CapabilityProfile{
		CandidateId:  "cand-1",
		OverallScore: 80,
		Scores: []*candidatev1.CapabilityScore{
			{Dimension: commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DEBUGGING, Score: 80, EvidenceCount: 3},
		},
	}

	// cand-2 fails min score requirement
	client.candidates["cand-2"] = &candidatev1.Candidate{Id: "cand-2"}
	client.profiles["cand-2"] = &candidatev1.CapabilityProfile{
		CandidateId:  "cand-2",
		OverallScore: 90,
		Scores: []*candidatev1.CapabilityScore{
			{Dimension: commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DEBUGGING, Score: 60, EvidenceCount: 1},
		},
	}

	// cand-3 does not have debugging score
	client.candidates["cand-3"] = &candidatev1.Candidate{Id: "cand-3"}
	client.profiles["cand-3"] = &candidatev1.CapabilityProfile{
		CandidateId:  "cand-3",
		OverallScore: 85,
		Scores: []*candidatev1.CapabilityScore{
			{Dimension: commonv1.CapabilityDimension_CAPABILITY_DIMENSION_PROBLEM_SOLVING, Score: 90, EvidenceCount: 2},
		},
	}

	t.Run("Search_FiltersCorrectly", func(t *testing.T) {
		results, total, err := svc.SearchCandidates(context.Background(), j.ID, 0, 1, 10, true)
		require.NoError(t, err)
		assert.Equal(t, 1, total)
		require.Len(t, results, 1)
		assert.Equal(t, "cand-1", results[0].CandidateID)
		assert.Equal(t, 80, results[0].OverallScore)
	})
}
