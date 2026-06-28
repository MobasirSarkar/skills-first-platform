package service_test

import (
	"context"
	"testing"

	commonv1 "github.com/skills-first/platform/gen/proto/go/common/v1"
	"github.com/skills-first/platform/services/candidate-service/internal/domain"
	"github.com/skills-first/platform/services/candidate-service/internal/repository"
	"github.com/skills-first/platform/services/candidate-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- in-memory fakes ---

type fakeCandidateRepo struct {
	byID    map[string]*domain.Candidate
	byEmail map[string]*domain.Candidate
}

func newFakeCandidateRepo() *fakeCandidateRepo {
	return &fakeCandidateRepo{
		byID:    map[string]*domain.Candidate{},
		byEmail: map[string]*domain.Candidate{},
	}
}

func (f *fakeCandidateRepo) Create(_ context.Context, c *domain.Candidate) (*domain.Candidate, error) {
	if _, ok := f.byEmail[c.Email]; ok {
		return nil, domain.ErrCandidateExists
	}
	out := *c
	f.byID[out.ID] = &out
	f.byEmail[out.Email] = &out
	return &out, nil
}

func (f *fakeCandidateRepo) GetByID(_ context.Context, id string) (*domain.Candidate, error) {
	c, ok := f.byID[id]
	if !ok {
		return nil, domain.ErrCandidateNotFound
	}
	return c, nil
}

func (f *fakeCandidateRepo) GetByEmail(_ context.Context, email string) (*domain.Candidate, error) {
	c, ok := f.byEmail[email]
	if !ok {
		return nil, domain.ErrCandidateNotFound
	}
	return c, nil
}

func (f *fakeCandidateRepo) Update(_ context.Context, c *domain.Candidate) (*domain.Candidate, error) {
	existing, ok := f.byID[c.ID]
	if !ok {
		return nil, domain.ErrCandidateNotFound
	}
	existing.Bio = c.Bio
	existing.Location = c.Location
	return existing, nil
}

type fakeCapabilityRepo struct {
	scores map[string]*domain.CapabilityScore
}

func newFakeCapabilityRepo() *fakeCapabilityRepo {
	return &fakeCapabilityRepo{scores: map[string]*domain.CapabilityScore{}}
}

func (f *fakeCapabilityRepo) Upsert(_ context.Context, s *domain.CapabilityScore) (*domain.CapabilityScore, error) {
	key := s.CandidateID + ":" + s.Dimension.String()
	if existing, ok := f.scores[key]; ok {
		existing.Score = s.Score
		existing.Confidence = s.Confidence
		existing.EvidenceCount++
		return existing, nil
	}
	out := *s
	out.ID = "score-" + key
	out.EvidenceCount = 1
	f.scores[key] = &out
	return &out, nil
}

func (f *fakeCapabilityRepo) ListByCandidate(_ context.Context, candidateID string) ([]*domain.CapabilityScore, error) {
	var out []*domain.CapabilityScore
	for _, s := range f.scores {
		if s.CandidateID == candidateID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (f *fakeCapabilityRepo) GetByDimension(_ context.Context, candidateID string, dim commonv1.CapabilityDimension) (*domain.CapabilityScore, error) {
	key := candidateID + ":" + dim.String()
	s, ok := f.scores[key]
	if !ok {
		return nil, domain.ErrCandidateNotFound
	}
	return s, nil
}

type fakeSubmissionSummaryRepo struct {
	summaries []*domain.SubmissionSummary
}

func newFakeSubmissionSummaryRepo() *fakeSubmissionSummaryRepo {
	return &fakeSubmissionSummaryRepo{}
}

func (f *fakeSubmissionSummaryRepo) Upsert(_ context.Context, s *domain.SubmissionSummary) error {
	f.summaries = append(f.summaries, s)
	return nil
}

func (f *fakeSubmissionSummaryRepo) ListByCandidate(_ context.Context, candidateID string, limit, offset int32) ([]*domain.SubmissionSummary, int32, error) {
	var out []*domain.SubmissionSummary
	for _, s := range f.summaries {
		if s.CandidateID == candidateID {
			out = append(out, s)
		}
	}
	total := int32(len(out))
	if int(offset) >= len(out) {
		return nil, total, nil
	}
	out = out[offset:]
	if int(limit) < len(out) {
		out = out[:limit]
	}
	return out, total, nil
}

// ensure repo interfaces are satisfied
var _ repository.CandidateRepo = (*fakeCandidateRepo)(nil)
var _ repository.CapabilityRepo = (*fakeCapabilityRepo)(nil)
var _ repository.SubmissionSummaryRepo = (*fakeSubmissionSummaryRepo)(nil)

func newTestSvc() *service.CandidateService {
	return service.NewCandidateService(
		newFakeCandidateRepo(),
		newFakeCapabilityRepo(),
		newFakeSubmissionSummaryRepo(),
		nil,
	)
}

// --- CreateCandidate ---

func TestCreateCandidate_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	c, err := svc.CreateCandidate(context.Background(), "user-1", "Alice", "alice@example.com")
	require.NoError(t, err)
	assert.Equal(t, "user-1", c.ID)
	assert.Equal(t, "Alice", c.FullName)
}

func TestCreateCandidate_DuplicateEmail(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.CreateCandidate(context.Background(), "user-1", "Alice", "alice@example.com")
	require.NoError(t, err)
	_, err = svc.CreateCandidate(context.Background(), "user-2", "Alice2", "alice@example.com")
	require.Error(t, err)
}

func TestCreateCandidate_MissingFields(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.CreateCandidate(context.Background(), "", "Alice", "alice@example.com")
	require.Error(t, err)
	_, err = svc.CreateCandidate(context.Background(), "user-1", "", "alice@example.com")
	require.Error(t, err)
	_, err = svc.CreateCandidate(context.Background(), "user-1", "Alice", "")
	require.Error(t, err)
}

// --- GetCandidate ---

func TestGetCandidate_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.CreateCandidate(context.Background(), "user-1", "Alice", "alice@example.com")
	require.NoError(t, err)
	c, err := svc.GetCandidate(context.Background(), "user-1")
	require.NoError(t, err)
	assert.Equal(t, "Alice", c.FullName)
}

func TestGetCandidate_NotFound(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.GetCandidate(context.Background(), "nonexistent")
	require.Error(t, err)
}

func TestGetCandidate_EmptyID(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.GetCandidate(context.Background(), "")
	require.Error(t, err)
}

// --- UpdateCandidate ---

func TestUpdateCandidate_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.CreateCandidate(context.Background(), "user-1", "Alice", "alice@example.com")
	require.NoError(t, err)
	updated, err := svc.UpdateCandidate(context.Background(), "user-1", "New bio", "London")
	require.NoError(t, err)
	assert.Equal(t, "New bio", updated.Bio)
	assert.Equal(t, "London", updated.Location)
}

func TestUpdateCandidate_NotFound(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.UpdateCandidate(context.Background(), "nonexistent", "bio", "loc")
	require.Error(t, err)
}

// --- UpdateCapabilityScores ---

func TestUpdateCapabilityScores_HappyPath(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.CreateCandidate(context.Background(), "user-1", "Alice", "alice@example.com")
	require.NoError(t, err)
	scores, err := svc.UpdateCapabilityScores(context.Background(), "user-1", "sub-1", []service.ScoreUpdate{
		{Dimension: commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DEBUGGING, Score: 75, Confidence: commonv1.CapabilityConfidence_CAPABILITY_CONFIDENCE_MEDIUM},
	})
	require.NoError(t, err)
	require.Len(t, scores, 1)
	assert.Equal(t, 75, scores[0].Score)
}

func TestUpdateCapabilityScores_EmptyCandidate(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.UpdateCapabilityScores(context.Background(), "", "sub-1", nil)
	require.Error(t, err)
}

func TestUpdateCapabilityScores_MultipleUpserts(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.CreateCandidate(context.Background(), "user-1", "Alice", "alice@example.com")
	require.NoError(t, err)
	_, err = svc.UpdateCapabilityScores(context.Background(), "user-1", "sub-1", []service.ScoreUpdate{
		{Dimension: commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DEBUGGING, Score: 70},
	})
	require.NoError(t, err)
	scores, err := svc.UpdateCapabilityScores(context.Background(), "user-1", "sub-2", []service.ScoreUpdate{
		{Dimension: commonv1.CapabilityDimension_CAPABILITY_DIMENSION_DEBUGGING, Score: 80},
	})
	require.NoError(t, err)
	assert.Equal(t, 80, scores[0].Score)
	assert.Equal(t, 2, scores[0].EvidenceCount)
}

// --- GetCapabilityProfile ---

func TestGetCapabilityProfile_Empty(t *testing.T) {
	t.Parallel()
	svc := newTestSvc()
	_, err := svc.CreateCandidate(context.Background(), "user-1", "Alice", "alice@example.com")
	require.NoError(t, err)
	scores, err := svc.GetCapabilityProfile(context.Background(), "user-1")
	require.NoError(t, err)
	assert.Empty(t, scores)
}
