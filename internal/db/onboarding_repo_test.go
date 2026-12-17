package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnboardingRepo_ListInsertAndReplaceMilestones(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewOnboardingRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)

	templates, err := repo.ListTemplates(ctx)
	require.NoError(t, err)
	require.Len(t, templates, 2)

	newGrad := findOnboardingTemplateByName(t, templates, "new-grad")
	assert.True(t, newGrad.IsBuiltin)
	assert.Equal(t, 12, newGrad.MilestoneCount)

	milestones, err := repo.ListTemplateMilestones(ctx, newGrad.ID)
	require.NoError(t, err)
	require.Len(t, milestones, 12)
	assert.Equal(t, "Meet all immediate team members", milestones[0].Title)
	assert.Equal(t, "Relationships", milestones[0].Category)
	assert.Equal(t, 5, milestones[0].DaysFromStart)
	assert.Equal(t, 1, milestones[0].SortOrder)

	custom := &db.OnboardingTemplate{
		ID:          uuid.NewString(),
		Name:        "manager-ramp",
		Description: "For new managers joining the org",
		IsBuiltin:   false,
		CreatedAt:   now,
	}
	require.NoError(t, repo.InsertTemplate(ctx, custom))

	require.NoError(t, repo.ReplaceTemplateMilestones(ctx, custom.ID, []*db.OnboardingTemplateMilestone{
		{
			ID:            uuid.NewString(),
			TemplateID:    custom.ID,
			Title:         "Meet direct reports",
			Description:   "Build the initial relationship map.",
			Category:      "Relationships",
			DaysFromStart: 3,
			SortOrder:     1,
		},
		{
			ID:            uuid.NewString(),
			TemplateID:    custom.ID,
			Title:         "Review team roadmap",
			Description:   "Understand quarter commitments.",
			Category:      "Process",
			DaysFromStart: 7,
			SortOrder:     2,
		},
	}))

	templates, err = repo.ListTemplates(ctx)
	require.NoError(t, err)
	require.Len(t, templates, 3)

	custom = findOnboardingTemplateByName(t, templates, "manager-ramp")
	assert.False(t, custom.IsBuiltin)
	assert.Equal(t, 2, custom.MilestoneCount)

	milestones, err = repo.ListTemplateMilestones(ctx, custom.ID)
	require.NoError(t, err)
	require.Len(t, milestones, 2)
	assert.Equal(t, "Meet direct reports", milestones[0].Title)
	assert.Equal(t, "Relationships", milestones[0].Category)
	assert.Equal(t, "Review team roadmap", milestones[1].Title)
	assert.Equal(t, 2, milestones[1].SortOrder)
}

func TestOnboardingRepo_UpdateTemplateAndResolveMilestoneID(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewOnboardingRepository(conn)
	ctx := context.Background()

	templates, err := repo.ListTemplates(ctx)
	require.NoError(t, err)

	newGrad := findOnboardingTemplateByName(t, templates, "new-grad")
	newGrad.Name = "grad-ramp"
	newGrad.Description = "Updated graduate onboarding"
	require.NoError(t, repo.UpdateTemplate(ctx, newGrad))

	templates, err = repo.ListTemplates(ctx)
	require.NoError(t, err)
	updated := findOnboardingTemplateByName(t, templates, "grad-ramp")
	assert.Equal(t, "Updated graduate onboarding", updated.Description)

	milestones, err := repo.ListTemplateMilestones(ctx, updated.ID)
	require.NoError(t, err)
	require.NotEmpty(t, milestones)

	resolvedID, err := repo.ResolveTemplateMilestoneID(ctx, milestones[0].ID[:8])
	require.NoError(t, err)
	assert.Equal(t, milestones[0].ID, resolvedID)

	resolved, err := repo.GetTemplateMilestone(ctx, resolvedID)
	require.NoError(t, err)
	assert.Equal(t, milestones[0].Title, resolved.Title)

	milestones[0].SortOrder = 2
	milestones[1].SortOrder = 1
	require.NoError(t, repo.ReplaceTemplateMilestones(ctx, updated.ID, milestones[:2]))

	reordered, err := repo.ListTemplateMilestones(ctx, updated.ID)
	require.NoError(t, err)
	require.Len(t, reordered, 2)
	assert.Equal(t, milestones[1].ID, reordered[0].ID)
	assert.Equal(t, 1, reordered[0].SortOrder)

	_, err = repo.ResolveTemplateMilestoneID(ctx, "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestOnboardingRepo_CreateAndLoadActivePlan(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	repo := db.NewOnboardingRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)

	alex := &db.Person{
		ID:           uuid.NewString(),
		Name:         "Alex Chen",
		Relationship: "report",
		StartDate:    "2026-04-01",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, personRepo.InsertPerson(ctx, alex))

	templates, err := repo.ListTemplates(ctx)
	require.NoError(t, err)
	newGrad := findOnboardingTemplateByName(t, templates, "new-grad")
	templateMilestones, err := repo.ListTemplateMilestones(ctx, newGrad.ID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(templateMilestones), 2)

	plan := &db.OnboardingPlan{
		ID:           uuid.NewString(),
		PersonID:     alex.ID,
		TemplateID:   newGrad.ID,
		TemplateName: newGrad.Name,
		Status:       "active",
		CreatedAt:    now,
	}
	milestones := []*db.OnboardingMilestone{
		{
			ID:           uuid.NewString(),
			PlanID:       plan.ID,
			Title:        templateMilestones[0].Title,
			Description:  templateMilestones[0].Description,
			Category:     templateMilestones[0].Category,
			ExpectedDate: "2026-04-06",
			Status:       "pending",
			SortOrder:    1,
		},
		{
			ID:           uuid.NewString(),
			PlanID:       plan.ID,
			Title:        templateMilestones[1].Title,
			Description:  templateMilestones[1].Description,
			Category:     templateMilestones[1].Category,
			ExpectedDate: "2026-04-06",
			Status:       "completed",
			CompletedAt:  timePtr(time.Date(2026, 4, 7, 12, 0, 0, 0, time.UTC)),
			SortOrder:    2,
		},
	}
	require.NoError(t, repo.CreatePlan(ctx, plan, milestones))

	active, err := repo.GetActivePlanByPerson(ctx, alex.ID)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, alex.ID, active.PersonID)
	assert.Equal(t, "Alex Chen", active.PersonName)
	assert.Equal(t, newGrad.ID, active.TemplateID)
	assert.Equal(t, "new-grad", active.TemplateName)
	assert.Equal(t, "active", active.Status)

	loadedMilestones, err := repo.ListPlanMilestones(ctx, active.ID)
	require.NoError(t, err)
	require.Len(t, loadedMilestones, 2)
	assert.Equal(t, "2026-04-06", loadedMilestones[0].ExpectedDate)
	assert.Equal(t, "pending", loadedMilestones[0].Status)
	assert.Equal(t, 1, loadedMilestones[0].SortOrder)
	require.NotNil(t, loadedMilestones[1].CompletedAt)
	assert.Equal(t, "completed", loadedMilestones[1].Status)

	_, err = repo.GetTemplateMilestone(ctx, "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	_, err = conn.ExecContext(ctx, `UPDATE onboarding_plans SET status = 'completed' WHERE id = ?`, active.ID)
	require.NoError(t, err)

	active, err = repo.GetActivePlanByPerson(ctx, alex.ID)
	require.NoError(t, err)
	assert.Nil(t, active)
}

func TestOnboardingRepo_CompleteMilestoneAndLoadLatestPlan(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	noteRepo := db.NewNoteRepository(conn)
	repo := db.NewOnboardingRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)

	alex := &db.Person{
		ID:           uuid.NewString(),
		Name:         "Alex Chen",
		Relationship: "report",
		StartDate:    "2026-04-01",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, personRepo.InsertPerson(ctx, alex))

	noteOne := &db.Note{
		ID:         uuid.NewString(),
		Content:    "Mentor intro captured",
		Visibility: "private",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	noteTwo := &db.Note{
		ID:         uuid.NewString(),
		Content:    "Buddy notes recorded",
		Visibility: "private",
		CreatedAt:  now.Add(time.Minute),
		UpdatedAt:  now.Add(time.Minute),
	}
	require.NoError(t, noteRepo.InsertPersonNote(ctx, noteOne, alex.ID))
	require.NoError(t, noteRepo.InsertPersonNote(ctx, noteTwo, alex.ID))

	templates, err := repo.ListTemplates(ctx)
	require.NoError(t, err)
	newGrad := findOnboardingTemplateByName(t, templates, "new-grad")
	templateMilestones, err := repo.ListTemplateMilestones(ctx, newGrad.ID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(templateMilestones), 2)

	plan := &db.OnboardingPlan{
		ID:           uuid.NewString(),
		PersonID:     alex.ID,
		TemplateID:   newGrad.ID,
		TemplateName: newGrad.Name,
		Status:       "active",
		CreatedAt:    now,
	}
	milestones := []*db.OnboardingMilestone{
		{
			ID:           uuid.NewString(),
			PlanID:       plan.ID,
			Title:        templateMilestones[0].Title,
			Description:  templateMilestones[0].Description,
			Category:     templateMilestones[0].Category,
			ExpectedDate: "2026-04-06",
			Status:       "pending",
			SortOrder:    1,
		},
		{
			ID:           uuid.NewString(),
			PlanID:       plan.ID,
			Title:        templateMilestones[1].Title,
			Description:  templateMilestones[1].Description,
			Category:     templateMilestones[1].Category,
			ExpectedDate: "2026-04-15",
			Status:       "pending",
			SortOrder:    2,
		},
	}
	require.NoError(t, repo.CreatePlan(ctx, plan, milestones))

	firstCompletedAt := time.Date(2026, 4, 7, 12, 0, 0, 0, time.UTC)
	require.NoError(t, repo.CompletePlanMilestone(
		ctx,
		plan.ID,
		milestones[0].ID,
		firstCompletedAt,
		[]string{noteOne.ID, noteTwo.ID},
		false,
	))

	active, err := repo.GetActivePlanByPerson(ctx, alex.ID)
	require.NoError(t, err)
	require.NotNil(t, active)
	loadedMilestones, err := repo.ListPlanMilestones(ctx, active.ID)
	require.NoError(t, err)
	require.Len(t, loadedMilestones, 2)
	assert.Equal(t, "completed", loadedMilestones[0].Status)
	require.NotNil(t, loadedMilestones[0].CompletedAt)
	assert.Equal(t, firstCompletedAt, loadedMilestones[0].CompletedAt.UTC())
	assert.Equal(t, []string{noteOne.ID, noteTwo.ID}, loadedMilestones[0].LinkedNoteIDs)
	assert.Equal(t, "pending", loadedMilestones[1].Status)
	assert.Empty(t, loadedMilestones[1].LinkedNoteIDs)

	secondCompletedAt := time.Date(2026, 4, 8, 12, 0, 0, 0, time.UTC)
	require.NoError(t, repo.CompletePlanMilestone(
		ctx,
		plan.ID,
		milestones[1].ID,
		secondCompletedAt,
		nil,
		true,
	))

	active, err = repo.GetActivePlanByPerson(ctx, alex.ID)
	require.NoError(t, err)
	assert.Nil(t, active)

	latest, err := repo.GetLatestPlanByPerson(ctx, alex.ID)
	require.NoError(t, err)
	require.NotNil(t, latest)
	assert.Equal(t, "completed", latest.Status)
}

func TestOnboardingRepo_ListActivePlansAndMilestonesByPeople(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	repo := db.NewOnboardingRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)

	alex := &db.Person{
		ID:           uuid.NewString(),
		Name:         "Alex Chen",
		Relationship: "report",
		StartDate:    "2026-04-01",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	jordan := &db.Person{
		ID:           uuid.NewString(),
		Name:         "Jordan Kim",
		Relationship: "manager",
		StartDate:    "2026-04-01",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, personRepo.InsertPerson(ctx, alex))
	require.NoError(t, personRepo.InsertPerson(ctx, jordan))

	templates, err := repo.ListTemplates(ctx)
	require.NoError(t, err)
	newGrad := findOnboardingTemplateByName(t, templates, "new-grad")
	templateMilestones, err := repo.ListTemplateMilestones(ctx, newGrad.ID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(templateMilestones), 2)

	alexPlan := &db.OnboardingPlan{
		ID:           uuid.NewString(),
		PersonID:     alex.ID,
		TemplateID:   newGrad.ID,
		TemplateName: newGrad.Name,
		Status:       "active",
		CreatedAt:    now,
	}
	jordanPlan := &db.OnboardingPlan{
		ID:           uuid.NewString(),
		PersonID:     jordan.ID,
		TemplateID:   newGrad.ID,
		TemplateName: newGrad.Name,
		Status:       "active",
		CreatedAt:    now.Add(time.Minute),
	}
	require.NoError(t, repo.CreatePlan(ctx, alexPlan, []*db.OnboardingMilestone{
		{
			ID:           uuid.NewString(),
			PlanID:       alexPlan.ID,
			Title:        templateMilestones[0].Title,
			Description:  templateMilestones[0].Description,
			Category:     templateMilestones[0].Category,
			ExpectedDate: "2026-04-06",
			Status:       "pending",
			SortOrder:    1,
		},
	}))
	require.NoError(t, repo.CreatePlan(ctx, jordanPlan, []*db.OnboardingMilestone{
		{
			ID:           uuid.NewString(),
			PlanID:       jordanPlan.ID,
			Title:        templateMilestones[1].Title,
			Description:  templateMilestones[1].Description,
			Category:     templateMilestones[1].Category,
			ExpectedDate: "2026-04-15",
			Status:       "pending",
			SortOrder:    1,
		},
	}))

	plans, err := repo.ListActivePlansByPeople(ctx, []string{alex.ID, jordan.ID, "missing"})
	require.NoError(t, err)
	require.Len(t, plans, 2)
	assert.Equal(t, alexPlan.ID, plans[alex.ID].ID)
	assert.Equal(t, jordanPlan.ID, plans[jordan.ID].ID)

	milestonesByPlan, err := repo.ListPlanMilestonesByPlans(ctx, []string{alexPlan.ID, jordanPlan.ID})
	require.NoError(t, err)
	require.Len(t, milestonesByPlan, 2)
	require.Len(t, milestonesByPlan[alexPlan.ID], 1)
	require.Len(t, milestonesByPlan[jordanPlan.ID], 1)
	assert.Equal(t, "2026-04-06", milestonesByPlan[alexPlan.ID][0].ExpectedDate)
	assert.Equal(t, "2026-04-15", milestonesByPlan[jordanPlan.ID][0].ExpectedDate)
}

func TestOnboardingRepo_ListPlanMilestonesByPlans_IncludesLinkedNotes(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	noteRepo := db.NewNoteRepository(conn)
	repo := db.NewOnboardingRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)

	alex := &db.Person{
		ID:           uuid.NewString(),
		Name:         "Alex Chen",
		Relationship: "report",
		StartDate:    "2026-04-01",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	jordan := &db.Person{
		ID:           uuid.NewString(),
		Name:         "Jordan Kim",
		Relationship: "manager",
		StartDate:    "2026-04-01",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, personRepo.InsertPerson(ctx, alex))
	require.NoError(t, personRepo.InsertPerson(ctx, jordan))

	noteOne := &db.Note{
		ID:         uuid.NewString(),
		Content:    "Mentor intro captured",
		Visibility: "private",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	noteTwo := &db.Note{
		ID:         uuid.NewString(),
		Content:    "Team intro follow-up",
		Visibility: "private",
		CreatedAt:  now.Add(time.Minute),
		UpdatedAt:  now.Add(time.Minute),
	}
	require.NoError(t, noteRepo.InsertPersonNote(ctx, noteOne, alex.ID))
	require.NoError(t, noteRepo.InsertPersonNote(ctx, noteTwo, alex.ID))

	templates, err := repo.ListTemplates(ctx)
	require.NoError(t, err)
	newGrad := findOnboardingTemplateByName(t, templates, "new-grad")
	templateMilestones, err := repo.ListTemplateMilestones(ctx, newGrad.ID)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(templateMilestones), 2)

	alexPlan := &db.OnboardingPlan{
		ID:           uuid.NewString(),
		PersonID:     alex.ID,
		TemplateID:   newGrad.ID,
		TemplateName: newGrad.Name,
		Status:       "active",
		CreatedAt:    now,
	}
	jordanPlan := &db.OnboardingPlan{
		ID:           uuid.NewString(),
		PersonID:     jordan.ID,
		TemplateID:   newGrad.ID,
		TemplateName: newGrad.Name,
		Status:       "active",
		CreatedAt:    now.Add(time.Minute),
	}

	alexMilestones := []*db.OnboardingMilestone{
		{
			ID:           uuid.NewString(),
			PlanID:       alexPlan.ID,
			Title:        templateMilestones[0].Title,
			Description:  templateMilestones[0].Description,
			Category:     templateMilestones[0].Category,
			ExpectedDate: "2026-04-06",
			Status:       "pending",
			SortOrder:    1,
		},
	}
	jordanMilestones := []*db.OnboardingMilestone{
		{
			ID:           uuid.NewString(),
			PlanID:       jordanPlan.ID,
			Title:        templateMilestones[1].Title,
			Description:  templateMilestones[1].Description,
			Category:     templateMilestones[1].Category,
			ExpectedDate: "2026-04-15",
			Status:       "pending",
			SortOrder:    1,
		},
	}

	require.NoError(t, repo.CreatePlan(ctx, alexPlan, alexMilestones))
	require.NoError(t, repo.CreatePlan(ctx, jordanPlan, jordanMilestones))
	require.NoError(t, repo.CompletePlanMilestone(
		ctx,
		alexPlan.ID,
		alexMilestones[0].ID,
		now.Add(2*time.Hour),
		[]string{noteOne.ID, noteTwo.ID},
		false,
	))

	milestonesByPlan, err := repo.ListPlanMilestonesByPlans(ctx, []string{"", alexPlan.ID, jordanPlan.ID, alexPlan.ID})
	require.NoError(t, err)
	require.Len(t, milestonesByPlan, 2)
	require.Len(t, milestonesByPlan[alexPlan.ID], 1)
	require.Len(t, milestonesByPlan[jordanPlan.ID], 1)
	assert.Equal(t, []string{noteOne.ID, noteTwo.ID}, milestonesByPlan[alexPlan.ID][0].LinkedNoteIDs)
	assert.Empty(t, milestonesByPlan[jordanPlan.ID][0].LinkedNoteIDs)

	emptyMilestones, err := repo.ListPlanMilestonesByPlans(ctx, []string{"", " ", alexPlan.ID, alexPlan.ID})
	require.NoError(t, err)
	require.Len(t, emptyMilestones, 1)
	assert.Equal(t, []string{noteOne.ID, noteTwo.ID}, emptyMilestones[alexPlan.ID][0].LinkedNoteIDs)

	noPlans, err := repo.ListActivePlansByPeople(ctx, []string{"", " ", alex.ID, alex.ID})
	require.NoError(t, err)
	require.Len(t, noPlans, 1)
	assert.Equal(t, alexPlan.ID, noPlans[alex.ID].ID)
}

func TestOnboardingRepo_ResolveTemplateMilestoneID_ValidatesPrefixAndAmbiguity(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewOnboardingRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 4, 9, 0, 0, 0, time.UTC)

	_, err := repo.ResolveTemplateMilestoneID(ctx, "   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "milestone id is required")

	custom := &db.OnboardingTemplate{
		ID:          uuid.NewString(),
		Name:        "ambiguity-ramp",
		Description: "Template for ambiguity coverage",
		CreatedAt:   now,
	}
	require.NoError(t, repo.InsertTemplate(ctx, custom))
	require.NoError(t, repo.ReplaceTemplateMilestones(ctx, custom.ID, []*db.OnboardingTemplateMilestone{
		{
			ID:            "deadbeef-0000-0000-0000-000000000001",
			TemplateID:    custom.ID,
			Title:         "Meet mentor",
			Description:   "Build the relationship.",
			Category:      "Relationships",
			DaysFromStart: 1,
			SortOrder:     1,
		},
		{
			ID:            "deadbeef-0000-0000-0000-000000000002",
			TemplateID:    custom.ID,
			Title:         "Review starter docs",
			Description:   "Read the documents.",
			Category:      "Process",
			DaysFromStart: 2,
			SortOrder:     2,
		},
	}))

	_, err = repo.ResolveTemplateMilestoneID(ctx, "deadbeef")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "is ambiguous")
	assert.Contains(t, err.Error(), "deadbeef-0000-0000-0000-000000000001")
	assert.Contains(t, err.Error(), "deadbeef-0000-0000-0000-000000000002")
}

func findOnboardingTemplateByName(
	t *testing.T,
	templates []*db.OnboardingTemplate,
	name string,
) *db.OnboardingTemplate {
	t.Helper()
	for _, tmpl := range templates {
		if tmpl.Name == name {
			return tmpl
		}
	}
	t.Fatalf("onboarding template %q not found", name)
	return nil
}

func timePtr(value time.Time) *time.Time {
	return &value
}
