package core

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGrowService_BuildDocument_IncludesSharedPromptsAndLiveData(t *testing.T) {
	now := time.Date(2026, 4, 4, 12, 0, 0, 0, time.UTC)
	svc := newGrowServiceForTest(now)

	doc, err := svc.BuildDocument(context.Background(), "alex")
	require.NoError(t, err)
	require.NotNil(t, doc)
	assert.Equal(t, "Alex Chen", doc.Person.Name)
	require.Len(t, doc.Sections, 4)
	assert.Equal(t, GrowSectionGoal, doc.Sections[0].Key)
	assert.Equal(t, GrowSectionReality, doc.Sections[1].Key)
	assert.Equal(t, GrowSectionOptions, doc.Sections[2].Key)
	assert.Equal(t, GrowSectionWill, doc.Sections[3].Key)

	goal := doc.Sections[0]
	assert.Equal(t, "Goal — What do you want to achieve?", goal.Title)
	assert.Contains(t, goal.Prompt, "What do you want to achieve?")
	require.NotNil(t, goal.Goal)
	require.Len(t, goal.Goal.Goals, 1)
	assert.Equal(t, "Own roadmap planning", goal.Goal.Goals[0].Goal.Title)
	require.Len(t, goal.Goal.GrowthAssessments, 2)
	assert.Equal(t, "dim-technical", goal.Goal.GrowthAssessments[0].DimensionID)

	reality := doc.Sections[1]
	assert.Equal(t, "Reality — Where are you now?", reality.Title)
	assert.Contains(t, reality.Prompt, "Where are you now in relation to this goal?")
	require.NotNil(t, reality.Reality)
	require.Len(t, reality.Reality.RecentNotes, 1)
	assert.Equal(t, "Captured launch feedback", reality.Reality.RecentNotes[0].Content)
	require.Len(t, reality.Reality.Initiatives, 1)
	assert.Equal(t, "Payments migration", reality.Reality.Initiatives[0].Title)
	require.Len(t, reality.Reality.OverdueActions, 1)
	assert.Equal(t, "Send promotion packet", reality.Reality.OverdueActions[0].Action.Description)
	require.NotNil(t, reality.Reality.Onboarding)
	assert.Equal(t, "new-grad", reality.Reality.Onboarding.TemplateName)
	assert.Len(t, reality.Reality.Onboarding.Overdue, 1)
	assert.Len(t, reality.Reality.Onboarding.Current, 1)
	assert.Len(t, reality.Reality.Onboarding.Upcoming, 1)

	assert.Nil(t, doc.Sections[2].Goal)
	assert.Nil(t, doc.Sections[2].Reality)
	assert.Contains(t, doc.Sections[2].Prompt, "What could you do?")
	assert.Nil(t, doc.Sections[3].Goal)
	assert.Nil(t, doc.Sections[3].Reality)
	assert.Contains(t, doc.Sections[3].Prompt, "What will you commit to doing?")
	require.NotNil(t, doc.Sections[3].Will)
	require.Len(t, doc.Sections[3].Will.OpenActions, 2)
	assert.Equal(t, "Send promotion packet", doc.Sections[3].Will.OpenActions[0].Action.Description)
	assert.Equal(t, "Book follow-up session", doc.Sections[3].Will.OpenActions[1].Action.Description)
	require.NotNil(t, doc.Sections[3].Will.Onboarding)
	assert.Equal(t, "new-grad", doc.Sections[3].Will.Onboarding.TemplateName)
}

func TestGrowService_BuildDocument_HandlesMissingOptionalData(t *testing.T) {
	now := time.Date(2026, 4, 4, 12, 0, 0, 0, time.UTC)
	svc := newGrowServiceForTest(now)

	doc, err := svc.BuildDocument(context.Background(), "sam")
	require.NoError(t, err)
	require.NotNil(t, doc)
	require.Len(t, doc.Sections, 4)
	require.NotNil(t, doc.Sections[0].Goal)
	assert.Empty(t, doc.Sections[0].Goal.Goals)
	assert.Empty(t, doc.Sections[0].Goal.GrowthAssessments)
	require.NotNil(t, doc.Sections[1].Reality)
	assert.Empty(t, doc.Sections[1].Reality.RecentNotes)
	assert.Empty(t, doc.Sections[1].Reality.Initiatives)
	assert.Empty(t, doc.Sections[1].Reality.OverdueActions)
	assert.Nil(t, doc.Sections[1].Reality.Onboarding)
	require.NotNil(t, doc.Sections[3].Will)
	assert.Empty(t, doc.Sections[3].Will.OpenActions)
	assert.Nil(t, doc.Sections[3].Will.Onboarding)
}

func newGrowServiceForTest(now time.Time) *GrowService {
	people := &stubGrowPeople{
		self: &db.Person{
			ID:           "person-self",
			Name:         "Taylor User",
			Relationship: "self",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		persons: []*db.Person{
			{
				ID:           "person-alex",
				Name:         "Alex Chen",
				Relationship: "report",
				Status:       "active",
				CreatedAt:    now,
				UpdatedAt:    now,
			},
			{
				ID:           "person-sam",
				Name:         "Sam Torres",
				Relationship: "report",
				Status:       "active",
				CreatedAt:    now,
				UpdatedAt:    now,
			},
		},
	}
	return newGrowServiceWithClock(
		people,
		&stubGrowTemplates{template: careerGrowTemplateFixture()},
		&stubGrowGoals{
			goalsByPerson: map[string][]*db.Goal{
				"person-alex": {
					{
						ID:         "goal-open",
						PersonID:   "person-alex",
						PersonName: "Alex Chen",
						Title:      "Own roadmap planning",
						Status:     "open",
						DueDate:    "2026-04-20",
						CreatedAt:  now,
						UpdatedAt:  now,
					},
					{
						ID:         "goal-done",
						PersonID:   "person-alex",
						PersonName: "Alex Chen",
						Title:      "Close Q1 retrospective",
						Status:     "completed",
						CreatedAt:  now,
						UpdatedAt:  now,
					},
				},
			},
		},
		&stubGrowActions{
			actionsByPerson: map[string][]*db.ActionItem{
				"person-alex": {
					{
						ID:          "action-overdue",
						PersonID:    "person-alex",
						PersonName:  "Alex Chen",
						Description: "Send promotion packet",
						Status:      "open",
						DueDate:     "2026-04-01",
						CreatedAt:   now,
						UpdatedAt:   now,
					},
					{
						ID:          "action-soon",
						PersonID:    "person-alex",
						PersonName:  "Alex Chen",
						Description: "Book follow-up session",
						Status:      "open",
						DueDate:     "2026-04-10",
						CreatedAt:   now,
						UpdatedAt:   now,
					},
				},
			},
		},
		&stubGrowInitiatives{
			initiativesByPerson: map[string][]*db.Initiative{
				"person-alex": {
					{ID: "initiative-1", Title: "Payments migration", Status: "active", CreatedAt: now, UpdatedAt: now},
					{ID: "initiative-2", Title: "Dormant pilot", Status: "paused", CreatedAt: now, UpdatedAt: now},
				},
			},
		},
		&stubGrowGrowth{
			profilesByPerson: map[string]*GrowthProfileView{
				"person-alex": {
					PersonID: "person-alex",
					Latest: []*GrowthAssessmentView{
						{
							ID:          "ga-1",
							PersonID:    "person-alex",
							DimensionID: "dim-technical",
							Rating:      4,
							Note:        "Stronger architecture framing",
							AssessedAt:  now.Add(-24 * time.Hour),
						},
						{
							ID:          "ga-2",
							PersonID:    "person-alex",
							DimensionID: "dim-communication",
							Rating:      3,
							AssessedAt:  now.Add(-48 * time.Hour),
						},
					},
				},
			},
		},
		&stubGrowNotes{
			notesByPerson: map[string][]*db.Note{
				"person-alex": {
					{ID: "note-recent", Content: "Captured launch feedback", CreatedAt: now.AddDate(0, 0, -5), UpdatedAt: now},
					{ID: "note-old", Content: "Old planning note", CreatedAt: now.AddDate(0, 0, -45), UpdatedAt: now},
				},
			},
		},
		&stubGrowOnboarding{
			progressByPerson: map[string]*OnboardingProgressView{
				"person-alex": {
					TemplateName:        "new-grad",
					CompletedMilestones: 1,
					PendingMilestones:   3,
					Overdue: []*OnboardingMilestoneView{
						{ID: "milestone-overdue", Title: "Meet mentor", ExpectedDate: "2026-04-01", Status: "pending"},
					},
					Current: []*OnboardingMilestoneView{
						{ID: "milestone-current", Title: "Shadow support", ExpectedDate: "2026-04-06", Status: "pending"},
					},
					Upcoming: []*OnboardingMilestoneView{
						{ID: "milestone-upcoming", Title: "Ship first change", ExpectedDate: "2026-04-15", Status: "pending"},
					},
				},
			},
		},
		func() time.Time { return now },
	)
}

type stubGrowPeople struct {
	self    *db.Person
	persons []*db.Person
}

func (r *stubGrowPeople) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	if r.self != nil && r.self.Relationship == relationship {
		copy := *r.self
		return &copy, nil
	}
	return nil, nil
}

func (r *stubGrowPeople) ListPersons(_ context.Context, _ bool) ([]*db.Person, error) {
	out := make([]*db.Person, 0, len(r.persons))
	for _, person := range r.persons {
		copy := *person
		out = append(out, &copy)
	}
	return out, nil
}

type stubGrowTemplates struct {
	template *db.MeetingTemplate
}

func (r *stubGrowTemplates) GetTemplateByName(_ context.Context, _ string) (*db.MeetingTemplate, error) {
	if r.template == nil {
		return nil, nil
	}
	copy := *r.template
	copy.Sections = cloneGrowSections(r.template.Sections)
	return &copy, nil
}

type stubGrowGoals struct {
	goalsByPerson map[string][]*db.Goal
}

func (r *stubGrowGoals) ListGoalsByPerson(_ context.Context, personID string) ([]*db.Goal, error) {
	return cloneGrowGoals(r.goalsByPerson[personID]), nil
}

type stubGrowActions struct {
	actionsByPerson map[string][]*db.ActionItem
}

func (r *stubGrowActions) ListOpenActionsByPerson(_ context.Context, personID string) ([]*db.ActionItem, error) {
	return cloneGrowActions(r.actionsByPerson[personID]), nil
}

type stubGrowInitiatives struct {
	initiativesByPerson map[string][]*db.Initiative
}

func (r *stubGrowInitiatives) ListInitiativesForPerson(_ context.Context, personID string) ([]*db.Initiative, error) {
	return cloneGrowInitiatives(r.initiativesByPerson[personID]), nil
}

type stubGrowGrowth struct {
	profilesByPerson map[string]*GrowthProfileView
}

func (r *stubGrowGrowth) GetGrowthProfile(_ context.Context, personID string) (*GrowthProfileView, error) {
	profile := r.profilesByPerson[personID]
	if profile == nil {
		return nil, nil
	}
	return cloneGrowProfile(profile), nil
}

type stubGrowNotes struct {
	notesByPerson map[string][]*db.Note
}

func (r *stubGrowNotes) ListNotesByPerson(_ context.Context, personID string) ([]*db.Note, error) {
	return cloneGrowNotes(r.notesByPerson[personID]), nil
}

type stubGrowOnboarding struct {
	progressByPerson map[string]*OnboardingProgressView
}

func (r *stubGrowOnboarding) GetActivePlanProgress(
	_ context.Context,
	personID string,
	_ time.Time,
) (*OnboardingProgressView, error) {
	progress := r.progressByPerson[personID]
	if progress == nil {
		return nil, nil
	}
	copy := *progress
	copy.Overdue = cloneGrowPlanMilestones(progress.Overdue)
	copy.Current = cloneGrowPlanMilestones(progress.Current)
	copy.Upcoming = cloneGrowPlanMilestones(progress.Upcoming)
	return &copy, nil
}

func careerGrowTemplateFixture() *db.MeetingTemplate {
	return &db.MeetingTemplate{
		ID:   "career-template",
		Name: "career",
		Sections: []*db.MeetingTemplateSection{
			{Name: "Career Aspirations Check-in"},
			{
				Name:        "Goal — What do you want to achieve?",
				Description: "What do you want to achieve? What would success look like?",
			},
			{
				Name:        "Reality — Where are you now?",
				Description: "Where are you now in relation to this goal? What's working well?",
			},
			{
				Name:        "Options — What could you do?",
				Description: "What could you do? What else?",
			},
			{
				Name:        "Will — What will you commit to?",
				Description: "What will you commit to doing? When will you do it?",
			},
			{Name: "Growth Dimensions Review"},
			{Name: "Action Items & Commitments"},
		},
	}
}

func cloneGrowSections(in []*db.MeetingTemplateSection) []*db.MeetingTemplateSection {
	out := make([]*db.MeetingTemplateSection, 0, len(in))
	for _, section := range in {
		copy := *section
		out = append(out, &copy)
	}
	return out
}

func cloneGrowGoals(in []*db.Goal) []*db.Goal {
	out := make([]*db.Goal, 0, len(in))
	for _, goal := range in {
		copy := *goal
		out = append(out, &copy)
	}
	return out
}

func cloneGrowActions(in []*db.ActionItem) []*db.ActionItem {
	out := make([]*db.ActionItem, 0, len(in))
	for _, action := range in {
		copy := *action
		out = append(out, &copy)
	}
	return out
}

func cloneGrowInitiatives(in []*db.Initiative) []*db.Initiative {
	out := make([]*db.Initiative, 0, len(in))
	for _, initiative := range in {
		copy := *initiative
		out = append(out, &copy)
	}
	return out
}

func cloneGrowProfile(in *GrowthProfileView) *GrowthProfileView {
	out := &GrowthProfileView{PersonID: in.PersonID}
	for _, assessment := range in.Latest {
		copy := *assessment
		out.Latest = append(out.Latest, &copy)
	}
	for _, history := range in.History {
		entry := GrowthDimensionHistoryView{DimensionID: history.DimensionID}
		for _, assessment := range history.Assessments {
			copy := *assessment
			entry.Assessments = append(entry.Assessments, &copy)
		}
		out.History = append(out.History, entry)
	}
	return out
}

func cloneGrowNotes(in []*db.Note) []*db.Note {
	out := make([]*db.Note, 0, len(in))
	for _, note := range in {
		copy := *note
		out = append(out, &copy)
	}
	return out
}

func cloneGrowPlanMilestones(in []*OnboardingMilestoneView) []*OnboardingMilestoneView {
	out := make([]*OnboardingMilestoneView, 0, len(in))
	for _, milestone := range in {
		copy := *milestone
		out = append(out, &copy)
	}
	return out
}
