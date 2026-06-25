package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/skills-first/platform/services/assessment-service/internal/domain"
	"github.com/skills-first/platform/services/assessment-service/internal/events"
	"github.com/skills-first/platform/services/assessment-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---- in-memory fakes ----

type fakeAssessmentRepo struct {
	assessments map[string]*domain.Assessment
	nextID      int
}

func newFakeAssessmentRepo() *fakeAssessmentRepo {
	return &fakeAssessmentRepo{assessments: make(map[string]*domain.Assessment)}
}

func (f *fakeAssessmentRepo) CreateAssessment(_ context.Context, ast *domain.Assessment) (*domain.Assessment, error) {
	out := *ast
	if out.ID == "" {
		f.nextID++
		out.ID = fmt.Sprintf("ast-%d", f.nextID)
	}
	out.CreatedAt = time.Now()
	out.Tasks = append([]*domain.Task(nil), ast.Tasks...)
	out.Resources = append([]*domain.Resource(nil), ast.Resources...)
	f.assessments[out.ID] = &out
	return &out, nil
}

func (f *fakeAssessmentRepo) GetAssessmentByID(_ context.Context, id string) (*domain.Assessment, error) {
	ast, ok := f.assessments[id]
	if !ok {
		return nil, domain.ErrAssessmentNotFound
	}
	return ast, nil
}

func (f *fakeAssessmentRepo) ListAssessments(_ context.Context, category string, minDiff, maxDiff int, limit, offset int) ([]*domain.Assessment, int64, error) {
	var filtered []*domain.Assessment
	for _, ast := range f.assessments {
		if category != "" && category != "ASSESSMENT_CATEGORY_UNSPECIFIED" && ast.Category != category {
			continue
		}
		if minDiff > 0 && ast.Difficulty < minDiff {
			continue
		}
		if maxDiff > 0 && ast.Difficulty > maxDiff {
			continue
		}
		filtered = append(filtered, ast)
	}

	total := int64(len(filtered))

	if offset >= len(filtered) {
		return nil, total, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

type fakeSubmissionRepo struct {
	submissions map[string]*domain.Submission
	nextID      int
}

func newFakeSubmissionRepo() *fakeSubmissionRepo {
	return &fakeSubmissionRepo{submissions: make(map[string]*domain.Submission)}
}

func (f *fakeSubmissionRepo) CreateSubmission(_ context.Context, sub *domain.Submission) (*domain.Submission, error) {
	out := *sub
	if out.ID == "" {
		f.nextID++
		out.ID = fmt.Sprintf("sub-%d", f.nextID)
	}
	out.StartedAt = time.Now()
	f.submissions[out.ID] = &out
	return &out, nil
}

func (f *fakeSubmissionRepo) GetSubmissionByID(_ context.Context, id string) (*domain.Submission, error) {
	sub, ok := f.submissions[id]
	if !ok {
		return nil, domain.ErrSubmissionNotFound
	}
	return sub, nil
}

func (f *fakeSubmissionRepo) ListSubmissionsByCandidateID(_ context.Context, candidateID string, limit, offset int) ([]*domain.Submission, int64, error) {
	var filtered []*domain.Submission
	for _, sub := range f.submissions {
		if sub.CandidateID == candidateID {
			filtered = append(filtered, sub)
		}
	}
	total := int64(len(filtered))
	if offset >= len(filtered) {
		return nil, total, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

func (f *fakeSubmissionRepo) UpdateSubmission(_ context.Context, sub *domain.Submission) (*domain.Submission, error) {
	if _, ok := f.submissions[sub.ID]; !ok {
		return nil, domain.ErrSubmissionNotFound
	}
	copied := *sub
	copied.TaskSubmissions = append([]*domain.TaskSubmission(nil), sub.TaskSubmissions...)
	f.submissions[sub.ID] = &copied
	return &copied, nil
}

func newTestSvc() (*service.AssessmentService, *fakeAssessmentRepo, *fakeSubmissionRepo) {
	aRepo := newFakeAssessmentRepo()
	sRepo := newFakeSubmissionRepo()
	svc := service.NewAssessmentService(aRepo, sRepo, events.NewPublisher(nil))
	return svc, aRepo, sRepo
}

// ---- Tests ----

func TestListAssessments_HappyPath(t *testing.T) {
	t.Parallel()
	svc, aRepo, _ := newTestSvc()
	ctx := context.Background()

	_, err := aRepo.CreateAssessment(ctx, &domain.Assessment{
		Title:      "Ast 1",
		Category:   "CAT1",
		Difficulty: 3,
	})
	require.NoError(t, err)

	_, err = aRepo.CreateAssessment(ctx, &domain.Assessment{
		Title:      "Ast 2",
		Category:   "CAT2",
		Difficulty: 5,
	})
	require.NoError(t, err)

	tests := []struct {
		name       string
		category   string
		minDiff    int
		maxDiff    int
		wantLength int
		wantTotal  int64
	}{
		{
			name:       "all",
			category:   "",
			wantLength: 2,
			wantTotal:  2,
		},
		{
			name:       "filter category",
			category:   "CAT1",
			wantLength: 1,
			wantTotal:  1,
		},
		{
			name:       "filter difficulty min",
			category:   "",
			minDiff:    4,
			wantLength: 1,
			wantTotal:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			asts, total, err := svc.ListAssessments(ctx, tt.category, tt.minDiff, tt.maxDiff, 1, 10)
			require.NoError(t, err)
			assert.Equal(t, tt.wantTotal, total)
			assert.Len(t, asts, tt.wantLength)
		})
	}
}

func TestGetAssessment_HappyPath(t *testing.T) {
	t.Parallel()
	svc, aRepo, _ := newTestSvc()
	ctx := context.Background()

	created, err := aRepo.CreateAssessment(ctx, &domain.Assessment{
		Title: "Ast 1",
	})
	require.NoError(t, err)

	ast, err := svc.GetAssessment(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.Title, ast.Title)
}

func TestGetAssessment_NotFound(t *testing.T) {
	t.Parallel()
	svc, _, _ := newTestSvc()
	ctx := context.Background()

	_, err := svc.GetAssessment(ctx, "nonexistent")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "NOT_FOUND")
}

func TestStartAssessment_HappyPath(t *testing.T) {
	t.Parallel()
	svc, aRepo, _ := newTestSvc()
	ctx := context.Background()

	created, err := aRepo.CreateAssessment(ctx, &domain.Assessment{
		Title: "Ast 1",
	})
	require.NoError(t, err)

	sub, err := svc.StartAssessment(ctx, created.ID, "candidate-1")
	require.NoError(t, err)
	assert.Equal(t, created.ID, sub.AssessmentID)
	assert.Equal(t, "candidate-1", sub.CandidateID)
	assert.Equal(t, "SUBMISSION_STATUS_IN_PROGRESS", sub.Status)
}

func TestStartAssessment_Idempotent(t *testing.T) {
	t.Parallel()
	svc, aRepo, _ := newTestSvc()
	ctx := context.Background()

	created, err := aRepo.CreateAssessment(ctx, &domain.Assessment{
		Title: "Ast 1",
	})
	require.NoError(t, err)

	sub1, err := svc.StartAssessment(ctx, created.ID, "candidate-1")
	require.NoError(t, err)

	sub2, err := svc.StartAssessment(ctx, created.ID, "candidate-1")
	require.NoError(t, err)
	assert.Equal(t, sub1.ID, sub2.ID)
}

func TestSubmitAssessment_HappyPath(t *testing.T) {
	t.Parallel()
	svc, aRepo, _ := newTestSvc()
	ctx := context.Background()

	created, err := aRepo.CreateAssessment(ctx, &domain.Assessment{
		Title: "Ast 1",
	})
	require.NoError(t, err)

	sub, err := svc.StartAssessment(ctx, created.ID, "candidate-1")
	require.NoError(t, err)

	taskSubs := []*domain.TaskSubmission{
		{
			TaskID:         "task-1",
			Content:        "Answer 1",
			SubmissionType: "SUBMISSION_TYPE_TEXT",
		},
	}

	submitted, err := svc.SubmitAssessment(ctx, sub.ID, "candidate-1", taskSubs)
	require.NoError(t, err)
	assert.Equal(t, "SUBMISSION_STATUS_SUBMITTED", submitted.Status)
	assert.NotNil(t, submitted.SubmittedAt)
	assert.Len(t, submitted.TaskSubmissions, 1)
}

func TestSubmitAssessment_NotOwned(t *testing.T) {
	t.Parallel()
	svc, aRepo, _ := newTestSvc()
	ctx := context.Background()

	created, err := aRepo.CreateAssessment(ctx, &domain.Assessment{
		Title: "Ast 1",
	})
	require.NoError(t, err)

	sub, err := svc.StartAssessment(ctx, created.ID, "candidate-1")
	require.NoError(t, err)

	_, err = svc.SubmitAssessment(ctx, sub.ID, "attacker-2", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "PERMISSION_DENIED")
}
