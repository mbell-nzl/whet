package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportService_GetProfileData_AggregatesProfileSections(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.April, 10, 9, 0, 0, 0, time.UTC)

	person := &db.Person{
		ID:           "person-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Role:         "Engineer",
		Level:        "IC4",
		StartDate:    "2026-04-01",
		Status:       "active",
	}

	recentNotes := make([]*db.Note, 0, 21)
	for i := 0; i < 21; i++ {
		recentNotes = append(recentNotes, &db.Note{
			ID:         "note-" + time.Date(2026, time.April, 30-i, 0, 0, 0, 0, time.UTC).Format("20060102"),
			Content:    "note content",
			Visibility: "private",
			CreatedAt:  time.Date(2026, time.April, 30-i, 12, 0, 0, 0, time.UTC),
			UpdatedAt:  time.Date(2026, time.April, 30-i, 12, 0, 0, 0, time.UTC),
		})
	}

	service := NewExportService(
		&stubExportPeopleRepo{
			self: &db.Person{ID: "self-1", Name: "Test User", Relationship: "self", Status: "active"},
			persons: []*db.Person{
				person,
				{ID: "person-2", Name: "Morgan Lee", Relationship: "peer", Status: "active"},
			},
		},
		&stubExportContextRepo{
			entries: []*db.PersonalContextEntry{
				{PersonID: "person-1", Key: "hobby", Value: "bouldering"},
				{PersonID: "person-1", Key: "focus", Value: "mentoring"},
			},
			birthday: &db.Birthday{Month: 4, Day: 15},
		},
		&stubExportGrowthRepo{
			dimensions: []*db.GrowthDimension{
				{ID: "dim-1", Name: "Communication"},
				{ID: "dim-2", Name: "Execution"},
			},
			assessments: []*db.GrowthAssessment{
				{
					ID:          "assessment-1",
					PersonID:    "person-1",
					DimensionID: "dim-1",
					Rating:      4,
					Note:        "Stronger stakeholder updates",
					AssessedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:          "assessment-2",
					PersonID:    "person-1",
					DimensionID: "dim-2",
					Rating:      5,
					AssessedAt:  time.Date(2026, time.April, 4, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		&stubExportGoalRepo{
			goals: []*db.Goal{
				{
					ID:         "goal-1",
					PersonID:   "person-1",
					PersonName: "Alex Chen",
					Title:      "Ship onboarding checklist",
					Status:     "open",
					DueDate:    "2026-04-12",
				},
				{
					ID:         "goal-2",
					PersonID:   "person-1",
					PersonName: "Alex Chen",
					Title:      "Archived goal",
					Status:     "completed",
				},
			},
		},
		&stubExportInitiativeRepo{
			initiatives: []*db.Initiative{
				{ID: "initiative-1", Title: "Platform redesign", Status: "active"},
				{ID: "initiative-2", Title: "Paused project", Status: "paused"},
			},
		},
		&stubExportOnboardingRepo{
			plan: &db.OnboardingPlan{
				ID:           "plan-1",
				PersonID:     "person-1",
				PersonName:   "Alex Chen",
				TemplateID:   "template-1",
				TemplateName: "new-grad",
				Status:       "active",
			},
			milestones: []*db.OnboardingMilestone{
				{ID: "milestone-1", PlanID: "plan-1", Title: "Meet mentor", ExpectedDate: "2026-04-08", Status: "pending"},
				{ID: "milestone-2", PlanID: "plan-1", Title: "Ship first fix", ExpectedDate: "2026-04-12", Status: "pending"},
				{ID: "milestone-3", PlanID: "plan-1", Title: "Present intro", ExpectedDate: "2026-04-20", Status: "pending"},
				{ID: "milestone-4", PlanID: "plan-1", Title: "Done item", ExpectedDate: "2026-04-05", Status: "completed"},
			},
		},
		&stubExportNoteRepo{notes: recentNotes},
	)

	data, err := service.GetProfileData(ctx, "alex", now)
	require.NoError(t, err)

	require.NotNil(t, data.Person)
	assert.Equal(t, "Alex Chen", data.Person.Name)

	require.NotNil(t, data.PersonalContext)
	assert.Len(t, data.PersonalContext.Entries, 2)
	require.NotNil(t, data.PersonalContext.Birthday)
	assert.Equal(t, 4, data.PersonalContext.Birthday.Month)

	require.Len(t, data.GrowthAssessments, 2)
	assert.Equal(t, "Communication", data.GrowthAssessments[0].DimensionName)
	assert.Equal(t, "Execution", data.GrowthAssessments[1].DimensionName)

	require.Len(t, data.Goals, 1)
	assert.Equal(t, "Ship onboarding checklist", data.Goals[0].Goal.Title)
	assert.Equal(t, DueStateApproachingDue, data.Goals[0].DueState)

	require.Len(t, data.Initiatives, 1)
	assert.Equal(t, "Platform redesign", data.Initiatives[0].Title)

	require.NotNil(t, data.Onboarding)
	assert.Equal(t, "new-grad", data.Onboarding.TemplateName)
	assert.Equal(t, 1, data.Onboarding.CompletedMilestones)
	assert.Equal(t, 3, data.Onboarding.PendingMilestones)
	assert.Len(t, data.Onboarding.Overdue, 1)
	assert.Len(t, data.Onboarding.Current, 1)
	assert.Len(t, data.Onboarding.Upcoming, 1)

	require.Len(t, data.RecentNotes, 20)
	assert.Equal(t, recentNotes[0].ID, data.RecentNotes[0].ID)
	assert.Equal(t, recentNotes[19].ID, data.RecentNotes[19].ID)
}

func TestExportService_GetProfileData_ReturnsResolutionErrors(t *testing.T) {
	service := NewExportService(
		&stubExportPeopleRepo{
			self: &db.Person{ID: "self-1", Name: "Test User", Relationship: "self", Status: "active"},
		},
		&stubExportContextRepo{},
		&stubExportGrowthRepo{},
		&stubExportGoalRepo{},
		&stubExportInitiativeRepo{},
		&stubExportOnboardingRepo{},
		&stubExportNoteRepo{},
	)

	_, err := service.GetProfileData(context.Background(), "alex", time.Time{})
	require.Error(t, err)

	var resolutionErr *PersonResolutionError
	require.ErrorAs(t, err, &resolutionErr)
	assert.Equal(t, PersonResolutionNotFound, resolutionErr.Kind)
}

func TestExportService_GetProfileData_WrapsRepositoryFailures(t *testing.T) {
	service := NewExportService(
		&stubExportPeopleRepo{
			self: &db.Person{ID: "self-1", Name: "Test User", Relationship: "self", Status: "active"},
			persons: []*db.Person{
				{ID: "person-1", Name: "Alex Chen", Relationship: "report", Status: "active"},
			},
		},
		&stubExportContextRepo{err: errors.New("boom")},
		&stubExportGrowthRepo{},
		&stubExportGoalRepo{},
		&stubExportInitiativeRepo{},
		&stubExportOnboardingRepo{},
		&stubExportNoteRepo{},
	)

	_, err := service.GetProfileData(context.Background(), "alex", time.Time{})
	require.Error(t, err)
	assert.ErrorContains(t, err, "load profile context")
}

func TestExportService_GetProfileData_HandlesMissingOptionalData(t *testing.T) {
	service := NewExportService(
		&stubExportPeopleRepo{
			self: &db.Person{ID: "self-1", Name: "Test User", Relationship: "self", Status: "active"},
			persons: []*db.Person{
				{ID: "person-1", Name: "Alex Chen", Relationship: "report", Status: "active"},
			},
		},
		&stubExportContextRepo{},
		&stubExportGrowthRepo{
			assessments: []*db.GrowthAssessment{
				{
					ID:          "assessment-1",
					PersonID:    "person-1",
					DimensionID: "dim-missing",
					Rating:      3,
					AssessedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		&stubExportGoalRepo{},
		&stubExportInitiativeRepo{},
		&stubExportOnboardingRepo{},
		&stubExportNoteRepo{
			notes: []*db.Note{
				{
					ID:         "note-1",
					Content:    "only note",
					Visibility: "private",
					CreatedAt:  time.Date(2026, time.April, 6, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 6, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	)

	data, err := service.GetProfileData(context.Background(), "alex", time.Time{})
	require.NoError(t, err)
	require.Len(t, data.GrowthAssessments, 1)
	assert.Equal(t, "dim-missing", data.GrowthAssessments[0].DimensionName)
	assert.Nil(t, data.Onboarding)
	require.Len(t, data.RecentNotes, 1)
	assert.Equal(t, "note-1", data.RecentNotes[0].ID)
}

func TestExportService_GetHandoverData_FiltersShareableNotesAndBuildsTrajectory(t *testing.T) {
	ctx := context.Background()

	service := NewExportService(
		&stubExportPeopleRepo{
			self: &db.Person{ID: "self-1", Name: "Test User", Relationship: "self", Status: "active"},
			persons: []*db.Person{
				{ID: "person-1", Name: "Alex Chen", Relationship: "report", Status: "active"},
			},
		},
		&stubExportContextRepo{
			entries: []*db.PersonalContextEntry{
				{PersonID: "person-1", Key: "working-style", Value: "Prefers written follow-ups"},
				{PersonID: "person-1", Key: "hobby", Value: "bouldering"},
			},
		},
		&stubExportGrowthRepo{
			dimensions: []*db.GrowthDimension{
				{ID: "dim-1", Name: "Communication"},
				{ID: "dim-2", Name: "Execution"},
			},
			assessments: []*db.GrowthAssessment{
				{
					ID:          "assessment-1",
					PersonID:    "person-1",
					DimensionID: "dim-1",
					Rating:      4,
					Note:        "Sharper updates",
					AssessedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:          "assessment-2",
					PersonID:    "person-1",
					DimensionID: "dim-1",
					Rating:      3,
					Note:        "Earlier baseline",
					AssessedAt:  time.Date(2026, time.March, 5, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:          "assessment-3",
					PersonID:    "person-1",
					DimensionID: "dim-2",
					Rating:      5,
					AssessedAt:  time.Date(2026, time.April, 2, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		&stubExportGoalRepo{
			goals: []*db.Goal{
				{ID: "goal-1", PersonID: "person-1", PersonName: "Alex Chen", Title: "Ship roadmap", Status: "open"},
				{ID: "goal-2", PersonID: "person-1", PersonName: "Alex Chen", Title: "Closed goal", Status: "completed"},
			},
		},
		&stubExportInitiativeRepo{},
		&stubExportOnboardingRepo{},
		&stubExportNoteRepo{
			notes: []*db.Note{
				{
					ID:         "note-1",
					PersonID:   "person-1",
					Content:    "Strong cross-team facilitation",
					Category:   "feedback",
					Visibility: "shareable",
					CreatedAt:  time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:         "note-2",
					PersonID:   "person-1",
					Content:    "Private calibration note",
					Category:   "concern",
					Visibility: "private",
					CreatedAt:  time.Date(2026, time.April, 7, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 7, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	)

	data, err := service.GetHandoverData(ctx, "alex", time.Date(2026, time.April, 10, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	require.NotNil(t, data.Person)
	assert.Equal(t, "Alex Chen", data.Person.Name)
	require.Len(t, data.ActiveGoals, 1)
	assert.Equal(t, "Ship roadmap", data.ActiveGoals[0].Goal.Title)
	require.Len(t, data.ShareableNotes, 1)
	assert.Equal(t, "note-1", data.ShareableNotes[0].ID)
	assert.Equal(t, []string{"Strong cross-team facilitation"}, data.FeedbackThemes)
	assert.Equal(t, []string{"Prefers written follow-ups"}, data.WorkingStylePreferences)
	require.Len(t, data.GrowthTrajectory, 2)
	assert.Equal(t, "Communication", data.GrowthTrajectory[0].DimensionName)
	require.Len(t, data.GrowthTrajectory[0].Assessments, 2)
	assert.Equal(t, "Execution", data.GrowthTrajectory[1].DimensionName)
}

func TestExportService_GetReviewData_GroupsNotesGoalsAndEvidence(t *testing.T) {
	ctx := context.Background()

	completedAt := time.Date(2026, time.April, 3, 10, 0, 0, 0, time.UTC)
	service := NewExportService(
		&stubExportPeopleRepo{
			self: &db.Person{ID: "self-1", Name: "Test User", Relationship: "self", Status: "active"},
			persons: []*db.Person{
				{ID: "person-1", Name: "Alex Chen", Relationship: "report", Status: "active"},
			},
		},
		&stubExportContextRepo{},
		&stubExportGrowthRepo{
			dimensions: []*db.GrowthDimension{{ID: "dim-1", Name: "Communication"}},
			assessments: []*db.GrowthAssessment{
				{
					ID:          "assessment-1",
					PersonID:    "person-1",
					DimensionID: "dim-1",
					Rating:      4,
					AssessedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		&stubExportGoalRepo{
			goals: []*db.Goal{
				{
					ID:          "goal-1",
					PersonID:    "person-1",
					PersonName:  "Alex Chen",
					Title:       "Completed goal",
					Status:      "completed",
					CompletedAt: &completedAt,
				},
				{ID: "goal-2", PersonID: "person-1", PersonName: "Alex Chen", Title: "Active goal", Status: "in_progress"},
				{ID: "goal-3", PersonID: "person-1", PersonName: "Alex Chen", Title: "Open goal", Status: "open"},
				{ID: "goal-4", PersonID: "person-1", PersonName: "Alex Chen", Title: "Abandoned goal", Status: "abandoned"},
			},
		},
		&stubExportInitiativeRepo{
			initiatives: []*db.Initiative{
				{ID: "initiative-1", Title: "Launch project", Status: "completed", EndDate: "2026-04-02"},
				{ID: "initiative-2", Title: "Current stream", Status: "active"},
			},
		},
		&stubExportOnboardingRepo{},
		&stubExportNoteRepo{
			notes: []*db.Note{
				{
					ID:         "note-1",
					PersonID:   "person-1",
					Content:    "Won the customer demo",
					Category:   "win",
					Visibility: "shareable",
					References: []string{"https://example.com/demo"},
					CreatedAt:  time.Date(2026, time.April, 9, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 9, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:         "note-2",
					PersonID:   "person-1",
					Content:    "Needs clearer stakeholder framing",
					Category:   "feedback",
					Visibility: "private",
					CreatedAt:  time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:         "note-3",
					PersonID:   "person-1",
					Content:    "Concern about delivery risk",
					Category:   "concern",
					Visibility: "private",
					CreatedAt:  time.Date(2026, time.April, 7, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 7, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:         "note-4",
					PersonID:   "person-1",
					Content:    "Observed strong pairing session",
					Category:   "observation",
					Visibility: "private",
					CreatedAt:  time.Date(2026, time.April, 6, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 6, 0, 0, 0, 0, time.UTC),
				},
				{
					ID:         "note-5",
					PersonID:   "person-1",
					Content:    "Follow up on roadmap draft",
					Category:   "follow_up",
					Visibility: "private",
					References: []string{"https://example.com/roadmap"},
					CreatedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
					UpdatedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	)

	data, err := service.GetReviewData(ctx, "alex")
	require.NoError(t, err)

	require.NotNil(t, data.Person)
	assert.Equal(t, "Alex Chen", data.Person.Name)
	require.Len(t, data.NoteGroups, 5)
	assert.Equal(t, "win", data.NoteGroups[0].Category)
	assert.Equal(t, "feedback", data.NoteGroups[1].Category)
	assert.Equal(t, "concern", data.NoteGroups[2].Category)
	assert.Equal(t, "observation", data.NoteGroups[3].Category)
	assert.Equal(t, "follow_up", data.NoteGroups[4].Category)
	require.Len(t, data.NoteGroups[0].Notes, 1)
	assert.Equal(t, "Won the customer demo", data.NoteGroups[0].Notes[0].Content)

	require.Len(t, data.GoalHistory, 4)
	assert.Equal(t, "completed", data.GoalHistory[0].Status)
	assert.Equal(t, "in_progress", data.GoalHistory[1].Status)
	assert.Equal(t, "not_started", data.GoalHistory[2].Status)
	assert.Equal(t, "abandoned", data.GoalHistory[3].Status)
	require.Len(t, data.EvidenceNotes, 2)
	assert.Equal(t, "note-5", data.EvidenceNotes[0].ID)
	assert.Equal(t, "note-1", data.EvidenceNotes[1].ID)
	require.Len(t, data.InitiativeOutcomes, 2)
	assert.Equal(t, "completed", data.InitiativeOutcomes[0].Status)
	require.Len(t, data.GrowthTrajectory, 1)
	assert.Equal(t, "Communication", data.GrowthTrajectory[0].DimensionName)
}

type stubExportPeopleRepo struct {
	self    *db.Person
	persons []*db.Person
	err     error
}

func (r *stubExportPeopleRepo) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	if r.err != nil {
		return nil, r.err
	}
	if relationship == "self" {
		return r.self, nil
	}
	return nil, nil
}

func (r *stubExportPeopleRepo) ListPersons(_ context.Context, _ bool) ([]*db.Person, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.persons, nil
}

type stubExportContextRepo struct {
	entries  []*db.PersonalContextEntry
	birthday *db.Birthday
	err      error
}

func (r *stubExportContextRepo) ListContextValues(_ context.Context, _ string) ([]*db.PersonalContextEntry, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.entries, nil
}

func (r *stubExportContextRepo) GetBirthday(_ context.Context, _ string) (*db.Birthday, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.birthday, nil
}

type stubExportGrowthRepo struct {
	dimensions    []*db.GrowthDimension
	assessments   []*db.GrowthAssessment
	dimensionsErr error
	assessErr     error
}

func (r *stubExportGrowthRepo) ListDimensions(_ context.Context) ([]*db.GrowthDimension, error) {
	if r.dimensionsErr != nil {
		return nil, r.dimensionsErr
	}
	return r.dimensions, nil
}

func (r *stubExportGrowthRepo) ListAssessmentsForPerson(_ context.Context, _ string) ([]*db.GrowthAssessment, error) {
	if r.assessErr != nil {
		return nil, r.assessErr
	}
	return r.assessments, nil
}

type stubExportGoalRepo struct {
	goals []*db.Goal
	err   error
}

func (r *stubExportGoalRepo) ListGoalsByPerson(_ context.Context, _ string) ([]*db.Goal, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.goals, nil
}

type stubExportInitiativeRepo struct {
	initiatives []*db.Initiative
	err         error
}

func (r *stubExportInitiativeRepo) ListInitiativesForPerson(_ context.Context, _ string) ([]*db.Initiative, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.initiatives, nil
}

type stubExportOnboardingRepo struct {
	plan       *db.OnboardingPlan
	milestones []*db.OnboardingMilestone
	planErr    error
	listErr    error
}

func (r *stubExportOnboardingRepo) GetActivePlanByPerson(_ context.Context, _ string) (*db.OnboardingPlan, error) {
	if r.planErr != nil {
		return nil, r.planErr
	}
	return r.plan, nil
}

func (r *stubExportOnboardingRepo) ListPlanMilestones(_ context.Context, _ string) ([]*db.OnboardingMilestone, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	return r.milestones, nil
}

type stubExportNoteRepo struct {
	notes []*db.Note
	err   error
}

func (r *stubExportNoteRepo) ListNotesByPerson(_ context.Context, _ string) ([]*db.Note, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.notes, nil
}
