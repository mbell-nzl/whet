package db_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const exportSortableLayout = "2006-01-02T15:04:05.000000000Z07:00"

const meetingTemplateSnapshot = `[{"name":"Focus","description":"Key backup topics","sort_order":1}]`

func TestExportRepository_ListAllMethodsReturnEmptySlices(t *testing.T) {
	conn := testutil.NewTestDB(t)
	clearExportTables(t, conn)

	repo := db.NewExportRepository(conn)
	ctx := context.Background()

	persons, err := repo.ListAllPersons(ctx)
	require.NoError(t, err)
	assert.NotNil(t, persons)
	assert.Empty(t, persons)

	personHistory, err := repo.ListAllPersonHistory(ctx)
	require.NoError(t, err)
	assert.NotNil(t, personHistory)
	assert.Empty(t, personHistory)

	contextValues, err := repo.ListAllContextValues(ctx)
	require.NoError(t, err)
	assert.NotNil(t, contextValues)
	assert.Empty(t, contextValues)

	typedContext, err := repo.ListAllTypedContext(ctx)
	require.NoError(t, err)
	assert.NotNil(t, typedContext)
	assert.Empty(t, typedContext)

	notes, err := repo.ListAllNotes(ctx)
	require.NoError(t, err)
	assert.NotNil(t, notes)
	assert.Empty(t, notes)

	notePersons, err := repo.ListAllNotePersonLinks(ctx)
	require.NoError(t, err)
	assert.NotNil(t, notePersons)
	assert.Empty(t, notePersons)

	noteLabels, err := repo.ListAllNoteLabels(ctx)
	require.NoError(t, err)
	assert.NotNil(t, noteLabels)
	assert.Empty(t, noteLabels)

	noteReferences, err := repo.ListAllNoteReferences(ctx)
	require.NoError(t, err)
	assert.NotNil(t, noteReferences)
	assert.Empty(t, noteReferences)

	noteInitiatives, err := repo.ListAllNoteInitiativeLinks(ctx)
	require.NoError(t, err)
	assert.NotNil(t, noteInitiatives)
	assert.Empty(t, noteInitiatives)

	noteMeetings, err := repo.ListAllNoteMeetingLinks(ctx)
	require.NoError(t, err)
	assert.NotNil(t, noteMeetings)
	assert.Empty(t, noteMeetings)

	noteMilestones, err := repo.ListAllNoteMilestoneLinks(ctx)
	require.NoError(t, err)
	assert.NotNil(t, noteMilestones)
	assert.Empty(t, noteMilestones)

	goals, err := repo.ListAllGoals(ctx)
	require.NoError(t, err)
	assert.NotNil(t, goals)
	assert.Empty(t, goals)

	actions, err := repo.ListAllActions(ctx)
	require.NoError(t, err)
	assert.NotNil(t, actions)
	assert.Empty(t, actions)

	initiatives, err := repo.ListAllInitiatives(ctx)
	require.NoError(t, err)
	assert.NotNil(t, initiatives)
	assert.Empty(t, initiatives)

	initiativePersons, err := repo.ListAllInitiativePersonLinks(ctx)
	require.NoError(t, err)
	assert.NotNil(t, initiativePersons)
	assert.Empty(t, initiativePersons)

	agendaItems, err := repo.ListAllAgendaItems(ctx)
	require.NoError(t, err)
	assert.NotNil(t, agendaItems)
	assert.Empty(t, agendaItems)

	meetingTemplates, err := repo.ListAllMeetingTemplates(ctx)
	require.NoError(t, err)
	assert.NotNil(t, meetingTemplates)
	assert.Empty(t, meetingTemplates)

	meetingTemplateSections, err := repo.ListAllMeetingTemplateSections(ctx)
	require.NoError(t, err)
	assert.NotNil(t, meetingTemplateSections)
	assert.Empty(t, meetingTemplateSections)

	personTemplates, err := repo.ListAllPersonTemplateAssignments(ctx)
	require.NoError(t, err)
	assert.NotNil(t, personTemplates)
	assert.Empty(t, personTemplates)

	meetingRecords, err := repo.ListAllMeetingRecords(ctx)
	require.NoError(t, err)
	assert.NotNil(t, meetingRecords)
	assert.Empty(t, meetingRecords)

	meetingSections, err := repo.ListAllMeetingRecordSections(ctx)
	require.NoError(t, err)
	assert.NotNil(t, meetingSections)
	assert.Empty(t, meetingSections)

	growthDimensions, err := repo.ListAllGrowthDimensions(ctx)
	require.NoError(t, err)
	assert.NotNil(t, growthDimensions)
	assert.Empty(t, growthDimensions)

	growthLabels, err := repo.ListAllGrowthDimensionLabels(ctx)
	require.NoError(t, err)
	assert.NotNil(t, growthLabels)
	assert.Empty(t, growthLabels)

	growthAssessments, err := repo.ListAllGrowthAssessments(ctx)
	require.NoError(t, err)
	assert.NotNil(t, growthAssessments)
	assert.Empty(t, growthAssessments)

	onboardingTemplates, err := repo.ListAllOnboardingTemplates(ctx)
	require.NoError(t, err)
	assert.NotNil(t, onboardingTemplates)
	assert.Empty(t, onboardingTemplates)

	onboardingTemplateMilestones, err := repo.ListAllOnboardingTemplateMilestones(ctx)
	require.NoError(t, err)
	assert.NotNil(t, onboardingTemplateMilestones)
	assert.Empty(t, onboardingTemplateMilestones)

	onboardingPlans, err := repo.ListAllOnboardingPlans(ctx)
	require.NoError(t, err)
	assert.NotNil(t, onboardingPlans)
	assert.Empty(t, onboardingPlans)

	onboardingPlanMilestones, err := repo.ListAllOnboardingPlanMilestones(ctx)
	require.NoError(t, err)
	assert.NotNil(t, onboardingPlanMilestones)
	assert.Empty(t, onboardingPlanMilestones)
}

func TestExportRepository_ListAllMethodsReturnSeededAndInsertedRows(t *testing.T) {
	conn := testutil.NewTestDB(t)
	seedExportDataset(t, conn)

	repo := db.NewExportRepository(conn)
	ctx := context.Background()

	persons, err := repo.ListAllPersons(ctx)
	require.NoError(t, err)
	require.Len(t, persons, 2)
	report := findPersonRow(t, persons, "person-report")
	assert.Equal(t, "Alex Chen", report.Name)
	require.NotNil(t, report.Role)
	assert.Equal(t, "Engineer", *report.Role)

	personHistory, err := repo.ListAllPersonHistory(ctx)
	require.NoError(t, err)
	require.Len(t, personHistory, 1)
	assert.Equal(t, "Engineer II", personHistory[0].NewValue)

	contextValues, err := repo.ListAllContextValues(ctx)
	require.NoError(t, err)
	require.Len(t, contextValues, 1)
	assert.Equal(t, "hobby", contextValues[0].Key)

	typedContext, err := repo.ListAllTypedContext(ctx)
	require.NoError(t, err)
	require.Len(t, typedContext, 1)
	require.NotNil(t, typedContext[0].BirthdayMonth)
	assert.Equal(t, 7, *typedContext[0].BirthdayMonth)
	assert.Equal(t, 1995, *typedContext[0].BirthdayYear)

	notes, err := repo.ListAllNotes(ctx)
	require.NoError(t, err)
	require.Len(t, notes, 1)
	assert.Equal(t, "Captured historical note", notes[0].Content)

	notePersons, err := repo.ListAllNotePersonLinks(ctx)
	require.NoError(t, err)
	require.Len(t, notePersons, 1)
	assert.Equal(t, "person-report", notePersons[0].PersonID)

	noteLabels, err := repo.ListAllNoteLabels(ctx)
	require.NoError(t, err)
	require.Len(t, noteLabels, 1)
	assert.Equal(t, "career", noteLabels[0].Label)

	noteReferences, err := repo.ListAllNoteReferences(ctx)
	require.NoError(t, err)
	require.Len(t, noteReferences, 1)
	assert.Equal(t, "https://example.com/note", noteReferences[0].URL)

	noteInitiatives, err := repo.ListAllNoteInitiativeLinks(ctx)
	require.NoError(t, err)
	require.Len(t, noteInitiatives, 1)
	assert.Equal(t, "initiative-1", noteInitiatives[0].InitiativeID)

	noteMeetings, err := repo.ListAllNoteMeetingLinks(ctx)
	require.NoError(t, err)
	require.Len(t, noteMeetings, 1)
	assert.Equal(t, "meeting-1", noteMeetings[0].MeetingID)

	noteMilestones, err := repo.ListAllNoteMilestoneLinks(ctx)
	require.NoError(t, err)
	require.Len(t, noteMilestones, 1)
	assert.Equal(t, "plan-mile-1", noteMilestones[0].MilestoneID)

	goals, err := repo.ListAllGoals(ctx)
	require.NoError(t, err)
	require.Len(t, goals, 1)
	assert.Equal(t, "Ship export backup", goals[0].Title)

	actions, err := repo.ListAllActions(ctx)
	require.NoError(t, err)
	require.Len(t, actions, 1)
	assert.Equal(t, "Draft backup runbook", actions[0].Description)

	initiatives, err := repo.ListAllInitiatives(ctx)
	require.NoError(t, err)
	require.Len(t, initiatives, 1)
	assert.Equal(t, "Export Fidelity", initiatives[0].Title)

	initiativePersons, err := repo.ListAllInitiativePersonLinks(ctx)
	require.NoError(t, err)
	require.Len(t, initiativePersons, 1)
	assert.Equal(t, "person-report", initiativePersons[0].PersonID)

	agendaItems, err := repo.ListAllAgendaItems(ctx)
	require.NoError(t, err)
	require.Len(t, agendaItems, 1)
	assert.Equal(t, "Review backup scope", agendaItems[0].Content)

	meetingTemplates, err := repo.ListAllMeetingTemplates(ctx)
	require.NoError(t, err)
	customTemplate := findMeetingTemplateRow(t, meetingTemplates, "template-custom")
	assert.False(t, customTemplate.IsBuiltin)
	builtinTemplate := findMeetingTemplateByName(t, meetingTemplates, "default")
	assert.True(t, builtinTemplate.IsBuiltin)

	meetingTemplateSections, err := repo.ListAllMeetingTemplateSections(ctx)
	require.NoError(t, err)
	customSection := findMeetingTemplateSectionRow(t, meetingTemplateSections, "template-section-1")
	assert.Equal(t, "Focus", customSection.Name)

	personTemplates, err := repo.ListAllPersonTemplateAssignments(ctx)
	require.NoError(t, err)
	require.Len(t, personTemplates, 1)
	assert.Equal(t, "template-custom", personTemplates[0].TemplateID)

	meetingRecords, err := repo.ListAllMeetingRecords(ctx)
	require.NoError(t, err)
	require.Len(t, meetingRecords, 1)
	assert.Equal(
		t,
		meetingTemplateSnapshot,
		meetingRecords[0].TemplateSnapshot,
	)

	meetingSections, err := repo.ListAllMeetingRecordSections(ctx)
	require.NoError(t, err)
	require.Len(t, meetingSections, 1)
	assert.Equal(t, "Focus", meetingSections[0].SectionName)

	growthDimensions, err := repo.ListAllGrowthDimensions(ctx)
	require.NoError(t, err)
	customDimension := findGrowthDimensionByID(t, growthDimensions, "growth-custom")
	assert.False(t, customDimension.IsBuiltin)
	builtinDimension := findGrowthDimensionByName(t, growthDimensions, "Communication")
	assert.True(t, builtinDimension.IsBuiltin)

	growthLabels, err := repo.ListAllGrowthDimensionLabels(ctx)
	require.NoError(t, err)
	customGrowthLabel := findGrowthLabel(t, growthLabels, "growth-custom", 4)
	assert.Equal(t, "Influences across teams", customGrowthLabel.Label)

	growthAssessments, err := repo.ListAllGrowthAssessments(ctx)
	require.NoError(t, err)
	require.Len(t, growthAssessments, 1)
	assert.Equal(t, 4, growthAssessments[0].Rating)

	onboardingTemplates, err := repo.ListAllOnboardingTemplates(ctx)
	require.NoError(t, err)
	customOnboardingTemplate := findExportOnboardingTemplateByID(
		t,
		onboardingTemplates,
		"onboarding-template-custom",
	)
	assert.False(t, customOnboardingTemplate.IsBuiltin)
	builtinOnboardingTemplate := findExportOnboardingTemplateByName(
		t,
		onboardingTemplates,
		"new-grad",
	)
	assert.True(t, builtinOnboardingTemplate.IsBuiltin)

	onboardingTemplateMilestones, err := repo.ListAllOnboardingTemplateMilestones(ctx)
	require.NoError(t, err)
	customTemplateMilestone := findExportOnboardingTemplateMilestoneByID(
		t,
		onboardingTemplateMilestones,
		"onboarding-template-mile-1",
	)
	assert.Equal(t, "Meet security partner", customTemplateMilestone.Title)

	onboardingPlans, err := repo.ListAllOnboardingPlans(ctx)
	require.NoError(t, err)
	require.Len(t, onboardingPlans, 1)
	assert.Equal(t, "person-report", onboardingPlans[0].PersonID)

	onboardingPlanMilestones, err := repo.ListAllOnboardingPlanMilestones(ctx)
	require.NoError(t, err)
	require.Len(t, onboardingPlanMilestones, 1)
	assert.Equal(t, "Meet security partner", onboardingPlanMilestones[0].Title)
}

func clearExportTables(t *testing.T, conn *sql.DB) {
	t.Helper()

	for _, query := range []string{
		"DELETE FROM note_milestones",
		"DELETE FROM note_meetings",
		"DELETE FROM note_initiatives",
		"DELETE FROM note_goals",
		"DELETE FROM note_references",
		"DELETE FROM note_labels",
		"DELETE FROM note_persons",
		"DELETE FROM meeting_record_sections",
		"DELETE FROM person_meeting_template",
		"DELETE FROM meeting_template_sections",
		"DELETE FROM initiative_persons",
		"DELETE FROM growth_assessments",
		"DELETE FROM growth_dimension_labels",
		"DELETE FROM onboarding_milestones",
		"DELETE FROM onboarding_plans",
		"DELETE FROM onboarding_template_milestones",
		"DELETE FROM agenda_items",
		"DELETE FROM action_items",
		"DELETE FROM goals",
		"DELETE FROM meeting_records",
		"DELETE FROM meeting_templates",
		"DELETE FROM initiatives",
		"DELETE FROM personal_context_typed",
		"DELETE FROM personal_context",
		"DELETE FROM person_history",
		"DELETE FROM onboarding_templates",
		"DELETE FROM growth_dimensions",
		"DELETE FROM notes",
		"DELETE FROM persons",
	} {
		_, err := conn.Exec(query)
		require.NoError(t, err, query)
	}
}

func seedExportDataset(t *testing.T, conn *sql.DB) {
	t.Helper()

	clearExportTables(t, conn)
	require.NoError(t, db.Seed(conn))

	now := time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC)
	ctx := context.Background()

	mustExec(t, conn, `INSERT INTO persons
		(id, name, role, level, relationship, start_date, status,
		 next_meeting_at, meeting_cadence_days, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"person-self", "Taylor Manager", nil, nil, "self", nil, "active", nil, nil,
		now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExec(t, conn, `INSERT INTO persons
		(id, name, role, level, relationship, start_date, status,
		 next_meeting_at, meeting_cadence_days, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"person-report", "Alex Chen", "Engineer", "IC4", "report", "2025-01-20", "active",
		now.Add(24*time.Hour).Format(time.RFC3339), 14, now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExec(t, conn, `INSERT INTO person_history (id, person_id, field, old_value, new_value, changed_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"history-1", "person-report", "level", "IC3", "Engineer II", now.Format(time.RFC3339),
	)
	mustExec(t, conn, `INSERT INTO personal_context (id, person_id, key, value, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"context-1", "person-report", "hobby", "climbing", now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO personal_context_typed (person_id, birthday_month, birthday_day, birthday_year)
		VALUES (?, ?, ?, ?)`,
		"person-report", 7, 15, 1995,
	)
	mustExec(t, conn, `INSERT INTO initiatives
		(id, title, description, status, start_date, end_date,
		 created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"initiative-1", "Export Fidelity", "Ensure backups are complete", "active", "2026-04-01", nil,
		now.Format(exportSortableLayout), now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO initiative_persons (initiative_id, person_id) VALUES (?, ?)`,
		"initiative-1", "person-report",
	)
	mustExec(t, conn, `INSERT INTO notes (id, content, category, visibility, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"note-1", "Captured historical note", "observation", "shareable",
		now.Format(exportSortableLayout), now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO note_persons (note_id, person_id) VALUES (?, ?)`, "note-1", "person-report")
	mustExec(t, conn, `INSERT INTO note_labels (note_id, label) VALUES (?, ?)`, "note-1", "career")
	mustExec(t, conn, `INSERT INTO note_references (id, note_id, url, title) VALUES (?, ?, ?, ?)`,
		"note-ref-1", "note-1", "https://example.com/note", "Reference",
	)
	mustExec(t, conn, `INSERT INTO note_initiatives (note_id, initiative_id) VALUES (?, ?)`, "note-1", "initiative-1")
	mustExec(t, conn, `INSERT INTO goals
		(id, person_id, title, description, status, due_date,
		 completed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"goal-1", "person-report", "Ship export backup", "Portable backup", "in_progress", "2026-05-01", nil,
		now.Format(exportSortableLayout), now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO action_items
		(id, person_id, description, owner_kind, owner_person_id, status,
		 due_date, source_type, source_id, completed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"action-1", "person-report", "Draft backup runbook", "manager", "person-self", "open", "2026-04-20",
		"standalone", "initiative-1", nil, now.Format(exportSortableLayout), now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO agenda_items (id, person_id, content, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"agenda-1", "person-report", "Review backup scope", "open",
		now.Format(exportSortableLayout), now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO meeting_templates (id, name, description, is_builtin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"template-custom", "backup-review", "Backup export review", 0,
		now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExec(t, conn, `INSERT INTO meeting_template_sections (id, template_id, name, description, sort_order)
		VALUES (?, ?, ?, ?, ?)`,
		"template-section-1", "template-custom", "Focus", "Key backup topics", 1,
	)
	mustExec(t, conn, `INSERT INTO person_meeting_template (person_id, template_id) VALUES (?, ?)`,
		"person-report", "template-custom",
	)
	mustExec(t, conn, `INSERT INTO meeting_records
		(id, person_id, template_name, template_snapshot, summary, meeting_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"meeting-1", "person-report", "backup-review",
		meetingTemplateSnapshot,
		"Walked through export coverage", "2026-04-05",
		now.Format(exportSortableLayout), now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO meeting_record_sections (id, meeting_id, section_name, content, sort_order)
		VALUES (?, ?, ?, ?, ?)`,
		"meeting-section-1", "meeting-1", "Focus", "Discussed JSON completeness", 1,
	)
	mustExec(t, conn, `INSERT INTO note_meetings (note_id, meeting_id) VALUES (?, ?)`, "note-1", "meeting-1")
	mustExec(t, conn, `INSERT INTO growth_dimensions
		(id, name, group_name, description, scale_min, scale_max, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"growth-custom", "Systems Thinking", "Execution", "Sees the whole system", 1, 5, 99,
		now.Format(time.RFC3339),
	)
	mustExec(t, conn, `INSERT INTO growth_dimension_labels (dimension_id, level, label) VALUES (?, ?, ?)`,
		"growth-custom", 4, "Influences across teams",
	)
	mustExec(t, conn, `INSERT INTO growth_assessments (id, person_id, dimension_id, rating, note, assessed_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"assessment-1", "person-report", "growth-custom", 4, "Strong system context", now.Format(time.RFC3339),
	)
	mustExec(t, conn, `INSERT INTO onboarding_templates (id, name, description, created_at)
		VALUES (?, ?, ?, ?)`,
		"onboarding-template-custom", "security-ramp", "Ramp for security work", now.Format(time.RFC3339),
	)
	mustExec(t, conn, `INSERT INTO onboarding_template_milestones
		(id, template_id, title, description, category, days_from_start, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"onboarding-template-mile-1", "onboarding-template-custom", "Meet security partner",
		"Understand review path", "Relationships", 7, 1,
	)
	mustExec(t, conn, `INSERT INTO onboarding_plans (id, person_id, template_id, status, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"onboarding-plan-1", "person-report", "onboarding-template-custom", "active", now.Format(exportSortableLayout),
	)
	mustExec(t, conn, `INSERT INTO onboarding_milestones
		(id, plan_id, title, description, category, expected_date, status, completed_at, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"plan-mile-1", "onboarding-plan-1", "Meet security partner", "Understand review path",
		"Relationships", "2026-04-12", "pending", nil, 1,
	)
	mustExec(t, conn, `INSERT INTO note_milestones (note_id, milestone_id) VALUES (?, ?)`, "note-1", "plan-mile-1")

	var count int
	require.NoError(
		t,
		conn.QueryRowContext(
			ctx,
			`SELECT COUNT(*) FROM meeting_templates`,
		).Scan(&count),
	)
	require.Equal(t, 6, count)
}

func mustExec(t *testing.T, conn *sql.DB, query string, args ...any) {
	t.Helper()
	_, err := conn.Exec(query, args...)
	require.NoError(t, err)
}

func findPersonRow(
	t *testing.T,
	rows []*db.PersonExportRow,
	id string,
) *db.PersonExportRow {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("person %q not found", id)
	return nil
}

func findMeetingTemplateRow(
	t *testing.T,
	rows []*db.MeetingTemplateExportRow,
	id string,
) *db.MeetingTemplateExportRow {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("meeting template %q not found", id)
	return nil
}

func findMeetingTemplateByName(
	t *testing.T,
	rows []*db.MeetingTemplateExportRow,
	name string,
) *db.MeetingTemplateExportRow {
	t.Helper()
	for _, row := range rows {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("meeting template %q not found", name)
	return nil
}

func findMeetingTemplateSectionRow(
	t *testing.T,
	rows []*db.MeetingTemplateSectionExportRow,
	id string,
) *db.MeetingTemplateSectionExportRow {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("meeting template section %q not found", id)
	return nil
}

func findGrowthDimensionByID(
	t *testing.T,
	rows []*db.GrowthDimensionExportRow,
	id string,
) *db.GrowthDimensionExportRow {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("growth dimension %q not found", id)
	return nil
}

func findGrowthDimensionByName(
	t *testing.T,
	rows []*db.GrowthDimensionExportRow,
	name string,
) *db.GrowthDimensionExportRow {
	t.Helper()
	for _, row := range rows {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("growth dimension %q not found", name)
	return nil
}

func findGrowthLabel(
	t *testing.T,
	rows []*db.GrowthDimensionLabelRow,
	dimensionID string,
	level int,
) *db.GrowthDimensionLabelRow {
	t.Helper()
	for _, row := range rows {
		if row.DimensionID == dimensionID && row.Level == level {
			return row
		}
	}
	t.Fatalf("growth label %q/%d not found", dimensionID, level)
	return nil
}

func findExportOnboardingTemplateByID(
	t *testing.T,
	rows []*db.OnboardingTemplateExportRow,
	id string,
) *db.OnboardingTemplateExportRow {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("onboarding template %q not found", id)
	return nil
}

func findExportOnboardingTemplateByName(
	t *testing.T,
	rows []*db.OnboardingTemplateExportRow,
	name string,
) *db.OnboardingTemplateExportRow {
	t.Helper()
	for _, row := range rows {
		if row.Name == name {
			return row
		}
	}
	t.Fatalf("onboarding template %q not found", name)
	return nil
}

func findExportOnboardingTemplateMilestoneByID(
	t *testing.T,
	rows []*db.OnboardingTemplateMilestoneExportRow,
	id string,
) *db.OnboardingTemplateMilestoneExportRow {
	t.Helper()
	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("onboarding template milestone %q not found", id)
	return nil
}
