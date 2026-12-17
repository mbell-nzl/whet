package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImportRepository_WithTxCommitsImportedRows(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)

	err := repo.WithTx(ctx, func(txRepo db.ImportRepository) error {
		result, err := txRepo.ImportPerson(ctx, &db.PersonExportRow{
			ID: "person-self", Name: "Taylor Import", Relationship: "self", Status: "active", CreatedAt: now, UpdatedAt: now,
		}, "person-self", false, false)
		require.NoError(t, err)
		assert.Equal(t, db.ImportWriteInserted, result)
		return nil
	})
	require.NoError(t, err)

	actualID, found, err := repo.FindPersonIDByRelationship(ctx, "self")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "person-self", actualID)

	rows, err := db.NewExportRepository(conn).ListAllPersons(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "Taylor Import", rows[0].Name)
}

func TestImportRepository_ImportPersonSupportsDryRunAndOverwrite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)
	row := &db.PersonExportRow{
		ID: "person-self", Name: "Taylor Import", Relationship: "self", Status: "active", CreatedAt: now, UpdatedAt: now,
	}

	result, err := repo.ImportPerson(ctx, row, row.ID, false, true)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	persons, err := db.NewExportRepository(conn).ListAllPersons(ctx)
	require.NoError(t, err)
	assert.Empty(t, persons)

	result, err = repo.ImportPerson(ctx, row, row.ID, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	row.Name = "Taylor Updated"
	row.UpdatedAt = now.Add(time.Hour)
	result, err = repo.ImportPerson(ctx, row, row.ID, true, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteUpdated, result)

	persons, err = db.NewExportRepository(conn).ListAllPersons(ctx)
	require.NoError(t, err)
	require.Len(t, persons, 1)
	assert.Equal(t, "Taylor Updated", persons[0].Name)
}

func TestImportRepository_ImportsMeetingRowsAndExposesLookups(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)

	_, err := repo.ImportPerson(ctx, &db.PersonExportRow{
		ID: "person-report", Name: "Alex Chen", Relationship: "report", Status: "active", CreatedAt: now, UpdatedAt: now,
	}, "person-report", false, false)
	require.NoError(t, err)

	templateResult, err := repo.ImportMeetingTemplate(ctx, &db.MeetingTemplateExportRow{
		ID: "template-custom", Name: "backup-review", CreatedAt: now, UpdatedAt: now,
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, templateResult)

	recordResult, err := repo.ImportMeetingRecord(ctx, &db.MeetingRecordImportRow{
		ID:               "meeting-1",
		PersonID:         "person-report",
		TemplateName:     "backup-review",
		TemplateSnapshot: `[{"name":"Focus","sort_order":1}]`,
		MeetingDate:      "2026-04-12",
		CreatedAt:        now,
		UpdatedAt:        now,
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, recordResult)

	exists, err := repo.MeetingRecordExists(ctx, "meeting-1")
	require.NoError(t, err)
	assert.True(t, exists)

	records, err := db.NewExportRepository(conn).ListAllMeetingRecords(ctx)
	require.NoError(t, err)
	require.Len(t, records, 1)
	assert.Equal(t, "person-report", records[0].PersonID)
}

func TestImportRepository_ImportNoteSupportsOverwrite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	exportRepo := db.NewExportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)
	category := "observation"
	row := &db.NoteExportRow{
		ID:         "note-1",
		Content:    "Initial note",
		Category:   &category,
		Visibility: "shareable",
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	result, err := repo.ImportNote(ctx, row, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	updatedCategory := "feedback"
	row.Content = "Updated note"
	row.Category = &updatedCategory
	row.Visibility = "private"
	row.UpdatedAt = now.Add(time.Hour)
	result, err = repo.ImportNote(ctx, row, true, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteUpdated, result)

	notes, err := exportRepo.ListAllNotes(ctx)
	require.NoError(t, err)
	require.Len(t, notes, 1)
	assert.Equal(t, "Updated note", notes[0].Content)
	require.NotNil(t, notes[0].Category)
	assert.Equal(t, "feedback", *notes[0].Category)
	assert.Equal(t, "private", notes[0].Visibility)
	assert.Equal(t, row.UpdatedAt, notes[0].UpdatedAt)
}

func TestImportRepository_ImportGoalSupportsOverwrite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	exportRepo := db.NewExportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)

	importPersonForImportRepoTest(t, ctx, repo, now, "person-report", "Alex Chen")

	description := "Initial goal"
	dueDate := "2026-05-01"
	row := &db.GoalExportRow{
		ID:          "goal-1",
		PersonID:    "person-report",
		Title:       "Ship backup",
		Description: &description,
		Status:      "in_progress",
		DueDate:     &dueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	result, err := repo.ImportGoal(ctx, row, "person-report", false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	completedAt := now.Add(2 * time.Hour)
	updatedDescription := "Updated goal"
	row.Title = "Ship verified backup"
	row.Description = &updatedDescription
	row.Status = "completed"
	row.CompletedAt = &completedAt
	row.UpdatedAt = now.Add(time.Hour)
	result, err = repo.ImportGoal(ctx, row, "person-report", true, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteUpdated, result)

	goals, err := exportRepo.ListAllGoals(ctx)
	require.NoError(t, err)
	require.Len(t, goals, 1)
	assert.Equal(t, "Ship verified backup", goals[0].Title)
	require.NotNil(t, goals[0].Description)
	assert.Equal(t, "Updated goal", *goals[0].Description)
	assert.Equal(t, "completed", goals[0].Status)
	require.NotNil(t, goals[0].CompletedAt)
	assert.Equal(t, completedAt, *goals[0].CompletedAt)
}

func TestImportRepository_ImportPersonHistorySupportsOverwrite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	exportRepo := db.NewExportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)

	importPersonForImportRepoTest(t, ctx, repo, now, "person-report", "Alex Chen")

	oldValue := "IC3"
	row := &db.PersonHistoryExportRow{
		ID:        "history-1",
		PersonID:  "person-report",
		Field:     "level",
		OldValue:  &oldValue,
		NewValue:  "IC4",
		ChangedAt: now,
	}

	result, err := repo.ImportPersonHistory(ctx, row, "person-report", false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	row.Field = "role"
	row.NewValue = "Senior Engineer"
	row.ChangedAt = now.Add(time.Hour)
	result, err = repo.ImportPersonHistory(ctx, row, "person-report", true, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteUpdated, result)

	historyRows, err := exportRepo.ListAllPersonHistory(ctx)
	require.NoError(t, err)
	require.Len(t, historyRows, 1)
	assert.Equal(t, "role", historyRows[0].Field)
	assert.Equal(t, "Senior Engineer", historyRows[0].NewValue)
	assert.Equal(t, row.ChangedAt, historyRows[0].ChangedAt)
}

func TestImportRepository_ImportMeetingTemplateSectionSupportsOverwrite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	exportRepo := db.NewExportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)
	templateDescription := "Template description"

	_, err := repo.ImportMeetingTemplate(ctx, &db.MeetingTemplateExportRow{
		ID:          "template-custom",
		Name:        "backup-review",
		Description: &templateDescription,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, false, false)
	require.NoError(t, err)

	description := "Initial section"
	row := &db.MeetingTemplateSectionExportRow{
		ID:          "section-1",
		TemplateID:  "template-custom",
		Name:        "Focus",
		Description: &description,
		SortOrder:   1,
	}

	result, err := repo.ImportMeetingTemplateSection(ctx, row, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	updatedDescription := "Updated section"
	row.Name = "Risks"
	row.Description = &updatedDescription
	row.SortOrder = 2
	result, err = repo.ImportMeetingTemplateSection(ctx, row, true, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteUpdated, result)

	sections, err := exportRepo.ListAllMeetingTemplateSections(ctx)
	require.NoError(t, err)
	section := findMeetingTemplateSectionRow(t, sections, "section-1")
	assert.Equal(t, "Risks", section.Name)
	require.NotNil(t, section.Description)
	assert.Equal(t, "Updated section", *section.Description)
	assert.Equal(t, 2, section.SortOrder)
}

func TestImportRepository_ImportGrowthDimensionSupportsOverwrite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	exportRepo := db.NewExportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)
	groupName := "Execution"
	description := "Initial description"
	row := &db.GrowthDimensionExportRow{
		ID:          "growth-custom",
		Name:        "Systems Thinking",
		GroupName:   &groupName,
		Description: &description,
		ScaleMin:    1,
		ScaleMax:    5,
		SortOrder:   3,
		CreatedAt:   now,
	}

	result, err := repo.ImportGrowthDimension(ctx, row, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	updatedGroupName := "Leadership"
	updatedDescription := "Updated description"
	row.Name = "Systems Leadership"
	row.GroupName = &updatedGroupName
	row.Description = &updatedDescription
	row.ScaleMax = 6
	row.SortOrder = 4
	result, err = repo.ImportGrowthDimension(ctx, row, true, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteUpdated, result)

	dimensions, err := exportRepo.ListAllGrowthDimensions(ctx)
	require.NoError(t, err)
	dimension := findGrowthDimensionByID(t, dimensions, "growth-custom")
	assert.Equal(t, "Systems Leadership", dimension.Name)
	require.NotNil(t, dimension.GroupName)
	assert.Equal(t, "Leadership", *dimension.GroupName)
	require.NotNil(t, dimension.Description)
	assert.Equal(t, "Updated description", *dimension.Description)
	assert.Equal(t, 6, dimension.ScaleMax)
	assert.Equal(t, 4, dimension.SortOrder)
	assert.False(t, dimension.IsBuiltin)
}

func TestImportRepository_ImportOnboardingTemplateSupportsOverwrite(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	exportRepo := db.NewExportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)
	description := "Initial onboarding template"
	row := &db.OnboardingTemplateExportRow{
		ID:          "onboarding-template-1",
		Name:        "security-ramp",
		Description: &description,
		CreatedAt:   now,
	}

	result, err := repo.ImportOnboardingTemplate(ctx, row, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	updatedDescription := "Updated onboarding template"
	row.Name = "security-ramp-v2"
	row.Description = &updatedDescription
	row.CreatedAt = now.Add(time.Hour)
	result, err = repo.ImportOnboardingTemplate(ctx, row, true, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteUpdated, result)

	templates, err := exportRepo.ListAllOnboardingTemplates(ctx)
	require.NoError(t, err)
	template := findExportOnboardingTemplateByID(t, templates, "onboarding-template-1")
	assert.Equal(t, "security-ramp-v2", template.Name)
	require.NotNil(t, template.Description)
	assert.Equal(t, "Updated onboarding template", *template.Description)
	assert.Equal(t, row.CreatedAt, template.CreatedAt)
	assert.False(t, template.IsBuiltin)
}

func TestImportRepository_ImportRelatedRowsPersistsExpectedLinks(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	conn := testutil.NewTestDB(t)
	repo := db.NewImportRepository(conn)
	exportRepo := db.NewExportRepository(conn)
	now := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)
	templateDescription := "Template description"
	noteCategory := "observation"
	sectionDescription := "Initial section"
	label := "career"
	noteTitle := "Reference"
	growthGroup := "Execution"
	growthDescription := "Systems view"
	onboardingDescription := "Template description"
	milestoneDescription := "Meet the team"
	milestoneCategory := "Relationships"

	importPersonForImportRepoTest(t, ctx, repo, now, "person-report", "Alex Chen")

	_, err := repo.ImportNote(ctx, &db.NoteExportRow{
		ID:         "note-1",
		Content:    "Historical note",
		Category:   &noteCategory,
		Visibility: "shareable",
		CreatedAt:  now,
		UpdatedAt:  now,
	}, false, false)
	require.NoError(t, err)

	_, err = repo.ImportMeetingTemplate(ctx, &db.MeetingTemplateExportRow{
		ID:          "template-custom",
		Name:        "backup-review",
		Description: &templateDescription,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, false, false)
	require.NoError(t, err)

	_, err = repo.ImportMeetingRecord(ctx, &db.MeetingRecordImportRow{
		ID:               "meeting-1",
		PersonID:         "person-report",
		TemplateName:     "backup-review",
		TemplateSnapshot: `[{"name":"Focus","sort_order":1}]`,
		MeetingDate:      "2026-04-12",
		CreatedAt:        now,
		UpdatedAt:        now,
	}, false, false)
	require.NoError(t, err)

	_, err = repo.ImportGrowthDimension(ctx, &db.GrowthDimensionExportRow{
		ID:          "growth-custom",
		Name:        "Systems Thinking",
		GroupName:   &growthGroup,
		Description: &growthDescription,
		ScaleMin:    1,
		ScaleMax:    5,
		SortOrder:   1,
		CreatedAt:   now,
	}, false, false)
	require.NoError(t, err)

	_, err = repo.ImportOnboardingTemplate(ctx, &db.OnboardingTemplateExportRow{
		ID:          "onboarding-template-1",
		Name:        "security-ramp",
		Description: &onboardingDescription,
		CreatedAt:   now,
	}, false, false)
	require.NoError(t, err)

	result, err := repo.ImportNotePerson(ctx, &db.NotePersonLink{
		NoteID:   "note-1",
		PersonID: "person-report",
	}, "person-report", false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	result, err = repo.ImportNoteLabel(ctx, &db.NoteLabelRow{
		NoteID: "note-1",
		Label:  label,
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	result, err = repo.ImportNoteReference(ctx, &db.NoteReferenceRow{
		NoteID: "note-1",
		URL:    "https://example.com/note",
	}, noteTitle, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	result, err = repo.ImportMeetingTemplateSection(ctx, &db.MeetingTemplateSectionExportRow{
		ID:          "section-1",
		TemplateID:  "template-custom",
		Name:        "Focus",
		Description: &sectionDescription,
		SortOrder:   1,
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	sectionContent := "Discussed export coverage"
	result, err = repo.ImportMeetingRecordSection(ctx, &db.MeetingRecordSectionExportRow{
		ID:          "meeting-section-1",
		MeetingID:   "meeting-1",
		SectionName: "Focus",
		Content:     &sectionContent,
		SortOrder:   1,
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	result, err = repo.ImportNoteMeeting(ctx, &db.NoteMeetingLink{
		NoteID:    "note-1",
		MeetingID: "meeting-1",
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	result, err = repo.ImportGrowthDimensionLabel(ctx, &db.GrowthDimensionLabelRow{
		DimensionID: "growth-custom",
		Level:       4,
		Label:       "Influences across teams",
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	result, err = repo.ImportPersonMeetingTemplate(ctx, &db.PersonTemplateAssignment{
		PersonID:   "person-report",
		TemplateID: "template-custom",
	}, "person-report", false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	result, err = repo.ImportOnboardingTemplateMilestone(ctx, &db.OnboardingTemplateMilestoneExportRow{
		ID:            "template-mile-1",
		TemplateID:    "onboarding-template-1",
		Title:         "Meet security partner",
		Description:   &milestoneDescription,
		Category:      &milestoneCategory,
		DaysFromStart: 7,
		SortOrder:     1,
	}, false, false)
	require.NoError(t, err)
	assert.Equal(t, db.ImportWriteInserted, result)

	notePersons, err := exportRepo.ListAllNotePersonLinks(ctx)
	require.NoError(t, err)
	require.Len(t, notePersons, 1)
	assert.Equal(t, "person-report", notePersons[0].PersonID)

	noteLabels, err := exportRepo.ListAllNoteLabels(ctx)
	require.NoError(t, err)
	require.Len(t, noteLabels, 1)
	assert.Equal(t, "career", noteLabels[0].Label)

	noteReferences, err := exportRepo.ListAllNoteReferences(ctx)
	require.NoError(t, err)
	require.Len(t, noteReferences, 1)
	assert.Equal(t, "https://example.com/note", noteReferences[0].URL)

	meetingSections, err := exportRepo.ListAllMeetingRecordSections(ctx)
	require.NoError(t, err)
	require.Len(t, meetingSections, 1)
	require.NotNil(t, meetingSections[0].Content)
	assert.Equal(t, "Discussed export coverage", *meetingSections[0].Content)

	noteMeetings, err := exportRepo.ListAllNoteMeetingLinks(ctx)
	require.NoError(t, err)
	require.Len(t, noteMeetings, 1)
	assert.Equal(t, "meeting-1", noteMeetings[0].MeetingID)

	growthLabels, err := exportRepo.ListAllGrowthDimensionLabels(ctx)
	require.NoError(t, err)
	customLabel := findGrowthLabel(t, growthLabels, "growth-custom", 4)
	assert.Equal(t, "Influences across teams", customLabel.Label)

	assignments, err := exportRepo.ListAllPersonTemplateAssignments(ctx)
	require.NoError(t, err)
	require.Len(t, assignments, 1)
	assert.Equal(t, "template-custom", assignments[0].TemplateID)

	templateMilestones, err := exportRepo.ListAllOnboardingTemplateMilestones(ctx)
	require.NoError(t, err)
	templateMilestone := findExportOnboardingTemplateMilestoneByID(t, templateMilestones, "template-mile-1")
	assert.Equal(t, "Meet security partner", templateMilestone.Title)
	require.NotNil(t, templateMilestone.Description)
	assert.Equal(t, "Meet the team", *templateMilestone.Description)
}

func importPersonForImportRepoTest(
	t *testing.T,
	ctx context.Context,
	repo db.ImportRepository,
	now time.Time,
	personID string,
	name string,
) {
	t.Helper()

	_, err := repo.ImportPerson(ctx, &db.PersonExportRow{
		ID:           personID,
		Name:         name,
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}, personID, false, false)
	require.NoError(t, err)
}
