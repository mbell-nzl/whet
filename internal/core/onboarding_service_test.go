package core

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnboardingService_ListGetDuplicateAndCreateTemplate(t *testing.T) {
	svc, repo := newOnboardingServiceForTest()

	templates, err := svc.ListTemplates(context.Background())
	require.NoError(t, err)
	require.Len(t, templates, 2)
	assert.Equal(t, "experienced-hire", templates[0].Name)
	assert.Equal(t, "new-grad", templates[1].Name)

	view, err := svc.GetTemplate(context.Background(), "new-grad")
	require.NoError(t, err)
	require.Len(t, view.Milestones, 2)
	assert.True(t, view.IsBuiltin)
	assert.Equal(t, "Meet mentor", view.Milestones[0].Title)

	duplicate, err := svc.DuplicateTemplate(context.Background(), "new-grad", "new-grad-copy")
	require.NoError(t, err)
	assert.Equal(t, "new-grad-copy", duplicate.Name)
	assert.False(t, duplicate.IsBuiltin)
	require.Len(t, duplicate.Milestones, 2)
	assert.Equal(t, "Meet mentor", duplicate.Milestones[0].Title)
	assert.Equal(t, "Relationships", duplicate.Milestones[0].Category)
	assert.Equal(t, 14, duplicate.Milestones[1].DaysFromStart)

	created, err := svc.CreateTemplate(context.Background(), CreateOnboardingTemplateInput{
		Name:        "manager-ramp",
		Description: "Ramp plan for new line managers",
	})
	require.NoError(t, err)
	assert.Equal(t, "manager-ramp", created.Name)
	assert.False(t, created.IsBuiltin)
	assert.Empty(t, created.Milestones)

	_, err = svc.CreateTemplate(context.Background(), CreateOnboardingTemplateInput{Name: "  "})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "template name is required")

	_, err = svc.CreateTemplate(context.Background(), CreateOnboardingTemplateInput{Name: "NEW-GRAD"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")

	_, err = svc.GetTemplate(context.Background(), "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Available templates")

	require.Len(t, repo.templates, 4)
}

func TestOnboardingService_UpdateTemplateAndManageMilestones(t *testing.T) {
	svc, repo := newOnboardingServiceForTest()
	ctx := context.Background()

	updated, err := svc.UpdateTemplate(ctx, "new-grad", UpdateOnboardingTemplateInput{
		Name:        stringPtr("grad-ramp"),
		Description: stringPtr("Graduate ramp plan"),
	})
	require.NoError(t, err)
	assert.Equal(t, "grad-ramp", updated.Name)
	assert.Equal(t, "Graduate ramp plan", updated.Description)

	added, err := svc.AddMilestone(ctx, AddOnboardingMilestoneInput{
		TemplateName:  "grad-ramp",
		Title:         "Meet buddy",
		Description:   "Pair with onboarding buddy",
		Category:      "Relationships",
		DaysFromStart: 1,
		SortOrder:     intPtr(1),
	})
	require.NoError(t, err)
	require.Len(t, added.Milestones, 3)
	assert.Equal(t, "Meet buddy", added.Milestones[0].Title)
	assert.Equal(t, 1, added.Milestones[0].SortOrder)
	assert.Equal(t, 2, added.Milestones[1].SortOrder)

	updatedMilestone, err := svc.UpdateMilestone(ctx, UpdateOnboardingMilestoneInput{
		MilestoneID:   added.Milestones[0].ID[:8],
		Title:         stringPtr("Meet onboarding buddy"),
		Category:      stringPtr("People"),
		DaysFromStart: intPtr(2),
		SortOrder:     intPtr(3),
		Description:   stringPtr("Schedule the intro in week one"),
	})
	require.NoError(t, err)
	require.Len(t, updatedMilestone.Milestones, 3)
	assert.Equal(t, "Meet onboarding buddy", updatedMilestone.Milestones[2].Title)
	assert.Equal(t, "People", updatedMilestone.Milestones[2].Category)
	assert.Equal(t, 2, updatedMilestone.Milestones[2].DaysFromStart)
	assert.Equal(t, 3, updatedMilestone.Milestones[2].SortOrder)

	removed, err := svc.RemoveMilestone(ctx, updatedMilestone.Milestones[2].ID[:8])
	require.NoError(t, err)
	require.Len(t, removed.Milestones, 2)
	assert.Equal(t, 1, removed.Milestones[0].SortOrder)
	assert.Equal(t, 2, removed.Milestones[1].SortOrder)

	_, err = svc.UpdateTemplate(ctx, "grad-ramp", UpdateOnboardingTemplateInput{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least one update flag is required")

	_, err = svc.AddMilestone(ctx, AddOnboardingMilestoneInput{
		TemplateName:  "grad-ramp",
		Title:         "   ",
		Category:      "People",
		DaysFromStart: 1,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "milestone title is required")

	_, err = svc.AddMilestone(ctx, AddOnboardingMilestoneInput{
		TemplateName:  "grad-ramp",
		Title:         "Negative",
		Category:      "People",
		DaysFromStart: -1,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "days from start cannot be negative")

	_, err = svc.UpdateMilestone(ctx, UpdateOnboardingMilestoneInput{
		MilestoneID: "missing",
		Title:       stringPtr("Updated"),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	_, err = svc.RemoveMilestone(ctx, "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	require.NotNil(t, repo.updatedTemplate)
}

func TestOnboardingService_AssignAndViewPlan(t *testing.T) {
	svc, _ := newOnboardingServiceForTest()
	ctx := context.Background()

	assigned, err := svc.AssignPlan(ctx, "alex", "new-grad")
	require.NoError(t, err)
	require.NotNil(t, assigned)
	assert.Equal(t, "Alex Chen", assigned.Person.Name)
	assert.Equal(t, "new-grad", assigned.Plan.TemplateName)
	assert.Equal(t, "active", assigned.Plan.Status)
	assert.Equal(t, 2, assigned.CompletedMilestones+assigned.PendingMilestones)
	require.Len(t, assigned.Plan.Milestones, 2)
	assert.Equal(t, "2026-04-04", assigned.Plan.Milestones[0].ExpectedDate)
	assert.Equal(t, "pending", assigned.Plan.Milestones[0].Status)
	assert.Equal(t, "2026-04-15", assigned.Plan.Milestones[1].ExpectedDate)

	view, err := svc.ViewPlan(ctx, "Alex")
	require.NoError(t, err)
	assert.Equal(t, assigned.Plan.ID, view.Plan.ID)
	assert.Equal(t, 0, view.CompletedMilestones)
	assert.Equal(t, 2, view.PendingMilestones)

	_, err = svc.AddMilestone(ctx, AddOnboardingMilestoneInput{
		TemplateName:  "new-grad",
		Title:         "Meet buddy",
		Category:      "Relationships",
		DaysFromStart: 1,
	})
	require.NoError(t, err)

	view, err = svc.ViewPlan(ctx, "alex")
	require.NoError(t, err)
	require.Len(t, view.Plan.Milestones, 2)
	assert.Equal(t, "Meet mentor", view.Plan.Milestones[0].Title)

	_, err = svc.AssignPlan(ctx, "alex", "new-grad")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already has an active onboarding plan")

	_, err = svc.AssignPlan(ctx, "jordan", "new-grad")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "has no start date")

	_, err = svc.AssignPlan(ctx, "self", "new-grad")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "self cannot have an onboarding plan")
}

func TestOnboardingService_CompleteMilestoneAndViewCompletedPlan(t *testing.T) {
	svc, repo := newOnboardingServiceForTest()
	ctx := context.Background()

	assigned, err := svc.AssignPlan(ctx, "alex", "new-grad")
	require.NoError(t, err)
	require.Len(t, assigned.Plan.Milestones, 2)

	completed, err := svc.CompleteMilestone(ctx, CompleteOnboardingMilestoneInput{
		PersonRef:     "alex",
		MilestoneID:   assigned.Plan.Milestones[0].ID[:8],
		LinkedNoteIDs: []string{noteFixtureIDOne[:8], noteFixtureIDTwo[:8]},
	})
	require.NoError(t, err)
	assert.Equal(t, "Alex Chen", completed.View.Person.Name)
	assert.Equal(t, "active", completed.View.Plan.Status)
	assert.Equal(t, "completed", completed.Milestone.Status)
	require.NotNil(t, completed.Milestone.CompletedAt)
	assert.Equal(t, []string{noteFixtureIDOne, noteFixtureIDTwo}, completed.Milestone.LinkedNoteIDs)
	assert.Equal(t, 1, completed.View.CompletedMilestones)
	assert.Equal(t, 1, completed.View.PendingMilestones)

	view, err := svc.ViewPlan(ctx, "alex")
	require.NoError(t, err)
	assert.Equal(t, "active", view.Plan.Status)
	require.NotNil(t, view.Plan.Milestones[0].CompletedAt)
	assert.Equal(t, []string{noteFixtureIDOne, noteFixtureIDTwo}, view.Plan.Milestones[0].LinkedNoteIDs)

	_, err = svc.CompleteMilestone(ctx, CompleteOnboardingMilestoneInput{
		PersonRef:   "alex",
		MilestoneID: "missing",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	_, err = svc.CompleteMilestone(ctx, CompleteOnboardingMilestoneInput{
		PersonRef:   "alex",
		MilestoneID: assigned.Plan.Milestones[0].ID[:8],
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already completed")

	finalResult, err := svc.CompleteMilestone(ctx, CompleteOnboardingMilestoneInput{
		PersonRef:   "alex",
		MilestoneID: assigned.Plan.Milestones[1].ID[:8],
	})
	require.NoError(t, err)
	assert.Equal(t, "completed", finalResult.View.Plan.Status)
	assert.Equal(t, 2, finalResult.View.CompletedMilestones)
	assert.Equal(t, 0, finalResult.View.PendingMilestones)

	view, err = svc.ViewPlan(ctx, "alex")
	require.NoError(t, err)
	assert.Equal(t, "completed", view.Plan.Status)
	assert.Equal(t, 2, view.CompletedMilestones)
	assert.Equal(t, 0, view.PendingMilestones)

	require.Equal(t, 2, len(repo.completedMilestones))
}

func TestOnboardingService_GetActivePlanProgress(t *testing.T) {
	svc, repo := newOnboardingServiceForTest()
	ctx := context.Background()

	view, err := svc.AssignPlan(ctx, "alex", "new-grad")
	require.NoError(t, err)
	repo.planMilestones[view.Plan.ID][0].ExpectedDate = "2026-04-01"
	repo.planMilestones[view.Plan.ID][1].ExpectedDate = "2026-04-08"
	repo.planMilestones[view.Plan.ID] = append(repo.planMilestones[view.Plan.ID],
		newOnboardingPlanMilestoneFixture(
			"milestone-3", view.Plan.ID, "Future milestone", "Technical", "2026-04-20", "pending", 3,
		),
	)

	progress, err := svc.GetActivePlanProgress(ctx, "person-alex", time.Date(2026, 4, 4, 10, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.NotNil(t, progress)
	assert.Equal(t, "new-grad", progress.TemplateName)
	assert.Equal(t, 0, progress.CompletedMilestones)
	assert.Equal(t, 3, progress.PendingMilestones)
	assert.Len(t, progress.Overdue, 1)
	assert.Len(t, progress.Current, 1)
	assert.Len(t, progress.Upcoming, 1)

	missing, err := svc.GetActivePlanProgress(ctx, "person-jordan", time.Date(2026, 4, 4, 10, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Nil(t, missing)
}

func newOnboardingServiceForTest() (*OnboardingService, *stubOnboardingRepo) {
	repo := &stubOnboardingRepo{
		self: &db.Person{
			ID:           "person-self",
			Name:         "Taylor User",
			Relationship: "self",
			Status:       "active",
			CreatedAt:    time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
			UpdatedAt:    time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
		},
		persons: []*db.Person{
			{
				ID:           "person-alex",
				Name:         "Alex Chen",
				Relationship: "report",
				StartDate:    "2026-04-01",
				Status:       "active",
				CreatedAt:    time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
			},
			{
				ID:           "person-jordan",
				Name:         "Jordan Kim",
				Relationship: "report",
				Status:       "active",
				CreatedAt:    time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
				UpdatedAt:    time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
			},
		},
		templates: []*db.OnboardingTemplate{
			newOnboardingTemplateFixture("template-1", "new-grad", "For new graduates", true),
			newOnboardingTemplateFixture("template-2", "experienced-hire", "For experienced hires", true),
		},
		milestones: map[string][]*db.OnboardingTemplateMilestone{
			"template-1": {
				newOnboardingMilestoneFixture("milestone-1", "template-1", "Meet mentor", "Relationships", 3, 1),
				newOnboardingMilestoneFixture("milestone-2", "template-1", "Ship first change", "Technical", 14, 2),
			},
			"template-2": {
				newOnboardingMilestoneFixture("milestone-3", "template-2", "Meet stakeholders", "Relationships", 5, 1),
			},
		},
		plans:          map[string]*db.OnboardingPlan{},
		planMilestones: map[string][]*db.OnboardingMilestone{},
		notes: map[string]*db.Note{
			noteFixtureIDOne: {
				ID:         noteFixtureIDOne,
				Content:    "Mentor intro captured",
				Visibility: "private",
				CreatedAt:  time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
				UpdatedAt:  time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
			},
			noteFixtureIDTwo: {
				ID:         noteFixtureIDTwo,
				Content:    "Buddy notes recorded",
				Visibility: "private",
				CreatedAt:  time.Date(2026, 4, 4, 9, 1, 0, 0, time.UTC),
				UpdatedAt:  time.Date(2026, 4, 4, 9, 1, 0, 0, time.UTC),
			},
		},
	}
	svc := NewOnboardingService(repo, repo, repo)
	svc.now = func() time.Time {
		return time.Date(2026, 4, 4, 10, 0, 0, 0, time.UTC)
	}
	return svc, repo
}

const (
	noteFixtureIDOne = "550e8400-e29b-41d4-a716-446655440000"
	noteFixtureIDTwo = "660e8400-e29b-41d4-a716-446655440001"
)

type stubOnboardingRepo struct {
	templates           []*db.OnboardingTemplate
	milestones          map[string][]*db.OnboardingTemplateMilestone
	updatedTemplate     *db.OnboardingTemplate
	self                *db.Person
	persons             []*db.Person
	plans               map[string]*db.OnboardingPlan
	planMilestones      map[string][]*db.OnboardingMilestone
	notes               map[string]*db.Note
	completedMilestones []string
	batchPlanLoads      int
	batchMilestoneLoads int
}

func (r *stubOnboardingRepo) ListTemplates(_ context.Context) ([]*db.OnboardingTemplate, error) {
	out := make([]*db.OnboardingTemplate, 0, len(r.templates))
	for _, tmpl := range r.templates {
		copy := *tmpl
		out = append(out, &copy)
	}
	return out, nil
}

func (r *stubOnboardingRepo) ListTemplateMilestones(
	_ context.Context,
	templateID string,
) ([]*db.OnboardingTemplateMilestone, error) {
	items := r.milestones[templateID]
	out := make([]*db.OnboardingTemplateMilestone, 0, len(items))
	for _, item := range items {
		copy := *item
		out = append(out, &copy)
	}
	return out, nil
}

func (r *stubOnboardingRepo) InsertTemplate(_ context.Context, tmpl *db.OnboardingTemplate) error {
	copy := *tmpl
	r.templates = append(r.templates, &copy)
	return nil
}

func (r *stubOnboardingRepo) UpdateTemplate(_ context.Context, tmpl *db.OnboardingTemplate) error {
	copy := *tmpl
	r.updatedTemplate = &copy
	for i, existing := range r.templates {
		if existing.ID == tmpl.ID {
			r.templates[i] = &copy
			return nil
		}
	}
	return fmt.Errorf("template %s not found", tmpl.ID)
}

func (r *stubOnboardingRepo) ReplaceTemplateMilestones(
	_ context.Context,
	templateID string,
	milestones []*db.OnboardingTemplateMilestone,
) error {
	out := make([]*db.OnboardingTemplateMilestone, 0, len(milestones))
	for _, item := range milestones {
		copy := *item
		out = append(out, &copy)
	}
	r.milestones[templateID] = out
	for _, tmpl := range r.templates {
		if tmpl.ID == templateID {
			tmpl.MilestoneCount = len(out)
			return nil
		}
	}
	return fmt.Errorf("template %s not found", templateID)
}

func (r *stubOnboardingRepo) ResolveTemplateMilestoneID(
	_ context.Context,
	prefix string,
) (string, error) {
	matches := make([]string, 0, 2)
	for _, milestones := range r.milestones {
		for _, milestone := range milestones {
			if len(milestone.ID) >= len(prefix) && milestone.ID[:len(prefix)] == prefix {
				matches = append(matches, milestone.ID)
			}
		}
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("onboarding milestone id prefix %q not found", prefix)
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf("onboarding milestone id prefix %q is ambiguous", prefix)
	}
}

func (r *stubOnboardingRepo) GetTemplateMilestone(
	_ context.Context,
	milestoneID string,
) (*db.OnboardingTemplateMilestone, error) {
	for _, milestones := range r.milestones {
		for _, milestone := range milestones {
			if milestone.ID == milestoneID {
				copy := *milestone
				return &copy, nil
			}
		}
	}
	return nil, fmt.Errorf("milestone %s not found", milestoneID)
}

func (r *stubOnboardingRepo) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	if r.self != nil && r.self.Relationship == relationship {
		copy := *r.self
		return &copy, nil
	}
	for _, person := range r.persons {
		if person.Relationship == relationship {
			copy := *person
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *stubOnboardingRepo) ListPersons(_ context.Context, _ bool) ([]*db.Person, error) {
	out := make([]*db.Person, 0, len(r.persons))
	for _, person := range r.persons {
		copy := *person
		out = append(out, &copy)
	}
	return out, nil
}

func (r *stubOnboardingRepo) CreatePlan(
	_ context.Context,
	plan *db.OnboardingPlan,
	milestones []*db.OnboardingMilestone,
) error {
	planCopy := *plan
	r.plans[plan.PersonID] = &planCopy
	cloned := make([]*db.OnboardingMilestone, 0, len(milestones))
	for _, milestone := range milestones {
		copy := *milestone
		cloned = append(cloned, &copy)
	}
	r.planMilestones[plan.ID] = cloned
	return nil
}

func (r *stubOnboardingRepo) GetActivePlanByPerson(
	_ context.Context,
	personID string,
) (*db.OnboardingPlan, error) {
	plan := r.plans[personID]
	if plan == nil || plan.Status != "active" {
		return nil, nil
	}
	copy := *plan
	return &copy, nil
}

func (r *stubOnboardingRepo) GetLatestPlanByPerson(
	_ context.Context,
	personID string,
) (*db.OnboardingPlan, error) {
	plan := r.plans[personID]
	if plan == nil {
		return nil, nil
	}
	copy := *plan
	return &copy, nil
}

func (r *stubOnboardingRepo) ListActivePlansByPeople(
	_ context.Context,
	personIDs []string,
) (map[string]*db.OnboardingPlan, error) {
	r.batchPlanLoads++
	out := make(map[string]*db.OnboardingPlan)
	for _, personID := range personIDs {
		plan := r.plans[personID]
		if plan == nil || plan.Status != "active" {
			continue
		}
		copy := *plan
		out[personID] = &copy
	}
	return out, nil
}

func (r *stubOnboardingRepo) ListPlanMilestones(
	_ context.Context,
	planID string,
) ([]*db.OnboardingMilestone, error) {
	items := r.planMilestones[planID]
	out := make([]*db.OnboardingMilestone, 0, len(items))
	for _, item := range items {
		copy := *item
		out = append(out, &copy)
	}
	return out, nil
}

func (r *stubOnboardingRepo) ListPlanMilestonesByPlans(
	_ context.Context,
	planIDs []string,
) (map[string][]*db.OnboardingMilestone, error) {
	r.batchMilestoneLoads++
	out := make(map[string][]*db.OnboardingMilestone)
	for _, planID := range planIDs {
		items := r.planMilestones[planID]
		cloned := make([]*db.OnboardingMilestone, 0, len(items))
		for _, item := range items {
			copy := *item
			cloned = append(cloned, &copy)
		}
		out[planID] = cloned
	}
	return out, nil
}

func (r *stubOnboardingRepo) CompletePlanMilestone(
	_ context.Context,
	planID string,
	milestoneID string,
	completedAt time.Time,
	noteIDs []string,
	completePlan bool,
) error {
	for personID, plan := range r.plans {
		if plan.ID != planID {
			continue
		}
		for _, milestone := range r.planMilestones[planID] {
			if milestone.ID != milestoneID {
				continue
			}
			timestamp := completedAt
			milestone.Status = "completed"
			milestone.CompletedAt = &timestamp
			milestone.LinkedNoteIDs = append([]string(nil), noteIDs...)
			r.completedMilestones = append(r.completedMilestones, milestoneID)
			if completePlan {
				plan.Status = "completed"
				r.plans[personID] = plan
			}
			return nil
		}
	}
	return fmt.Errorf("plan milestone %s not found", milestoneID)
}

func (r *stubOnboardingRepo) ResolveNoteID(_ context.Context, prefix string) (string, error) {
	for id := range r.notes {
		if len(id) >= len(prefix) && id[:len(prefix)] == prefix {
			return id, nil
		}
	}
	return "", fmt.Errorf("note id prefix %q not found", prefix)
}

func (r *stubOnboardingRepo) GetNote(_ context.Context, noteID string) (*db.Note, error) {
	note := r.notes[noteID]
	if note == nil {
		return nil, nil
	}
	copy := *note
	return &copy, nil
}

func newOnboardingTemplateFixture(
	id string,
	name string,
	description string,
	isBuiltin bool,
) *db.OnboardingTemplate {
	return &db.OnboardingTemplate{
		ID:             id,
		Name:           name,
		Description:    description,
		IsBuiltin:      isBuiltin,
		MilestoneCount: 0,
		CreatedAt:      time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC),
	}
}

func newOnboardingMilestoneFixture(
	id string,
	templateID string,
	title string,
	category string,
	days int,
	sortOrder int,
) *db.OnboardingTemplateMilestone {
	return &db.OnboardingTemplateMilestone{
		ID:            id,
		TemplateID:    templateID,
		Title:         title,
		Category:      category,
		DaysFromStart: days,
		SortOrder:     sortOrder,
	}
}

func newOnboardingPlanMilestoneFixture(
	id string,
	planID string,
	title string,
	category string,
	expectedDate string,
	status string,
	sortOrder int,
) *db.OnboardingMilestone {
	return &db.OnboardingMilestone{
		ID:           id,
		PlanID:       planID,
		Title:        title,
		Category:     category,
		ExpectedDate: expectedDate,
		Status:       status,
		SortOrder:    sortOrder,
	}
}
