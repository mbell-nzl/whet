package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportAllService_ExportAll_FiltersBuiltinsAndDependentRows(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.April, 5, 12, 0, 0, 0, time.UTC)

	repo := &stubExportAllRepo{
		persons: []*db.PersonExportRow{{
			ID: "person-1", Name: "Alex Chen", Relationship: "report", Status: "active",
		}},
		notes: []*db.NoteExportRow{{
			ID: "note-1", Content: "Imported note", Visibility: "private", CreatedAt: now, UpdatedAt: now,
		}},
		notePersons: []*db.NotePersonLink{{
			NoteID: "note-1", PersonID: "person-1",
		}},
		initiatives: []*db.InitiativeExportRow{{
			ID: "initiative-1", Title: "Launch", Status: "active", CreatedAt: now, UpdatedAt: now,
		}},
		initiativePersons: []*db.InitiativePersonLink{{
			InitiativeID: "initiative-1", PersonID: "person-1",
		}},
		meetingTemplates: []*db.MeetingTemplateExportRow{
			{ID: "template-built-in", Name: "default", IsBuiltin: true, CreatedAt: now, UpdatedAt: now},
			{ID: "template-custom", Name: "custom", IsBuiltin: false, CreatedAt: now, UpdatedAt: now},
		},
		meetingTemplateSections: []*db.MeetingTemplateSectionExportRow{
			{ID: "section-built-in", TemplateID: "template-built-in", Name: "Intro", SortOrder: 1},
			{ID: "section-custom", TemplateID: "template-custom", Name: "Focus", SortOrder: 1},
		},
		personMeetingTemplate: []*db.PersonTemplateAssignment{
			{PersonID: "person-1", TemplateID: "template-built-in"},
			{PersonID: "person-1", TemplateID: "template-custom"},
		},
		meetingRecords: []*db.MeetingRecordExportRow{{
			ID:               "meeting-1",
			PersonID:         "person-1",
			TemplateName:     "custom",
			TemplateSnapshot: `[{"name":"Focus","sort_order":1}]`,
			MeetingDate:      "2026-04-05",
			CreatedAt:        now,
			UpdatedAt:        now,
		}},
		meetingRecordSections: []*db.MeetingRecordSectionExportRow{{
			ID: "meeting-section-1", MeetingID: "meeting-1", SectionName: "Focus", SortOrder: 1,
		}},
		growthDimensions: []*db.GrowthDimensionExportRow{
			{ID: "growth-built-in", Name: "Communication", IsBuiltin: true, ScaleMin: 1, ScaleMax: 5, CreatedAt: now},
			{ID: "growth-custom", Name: "Systems Thinking", IsBuiltin: false, ScaleMin: 1, ScaleMax: 5, CreatedAt: now},
		},
		growthDimensionLabels: []*db.GrowthDimensionLabelRow{
			{DimensionID: "growth-built-in", Level: 4, Label: "Builtin"},
			{DimensionID: "growth-custom", Level: 4, Label: "Custom"},
		},
		growthAssessments: []*db.GrowthAssessmentExportRow{
			{ID: "assessment-built-in", PersonID: "person-1", DimensionID: "growth-built-in", Rating: 4, AssessedAt: now},
			{ID: "assessment-custom", PersonID: "person-1", DimensionID: "growth-custom", Rating: 5, AssessedAt: now},
		},
		onboardingTemplates: []*db.OnboardingTemplateExportRow{
			{ID: "onboarding-built-in", Name: "new-grad", IsBuiltin: true, CreatedAt: now},
			{ID: "onboarding-custom", Name: "security-ramp", IsBuiltin: false, CreatedAt: now},
		},
		onboardingTemplateMilestones: []*db.OnboardingTemplateMilestoneExportRow{
			{ID: "otm-built-in", TemplateID: "onboarding-built-in", Title: "Built-in", DaysFromStart: 1, SortOrder: 1},
			{ID: "otm-custom", TemplateID: "onboarding-custom", Title: "Custom", DaysFromStart: 1, SortOrder: 1},
		},
		onboardingPlans: []*db.OnboardingPlanExportRow{
			{ID: "plan-ad-hoc", PersonID: "person-1", Status: "active", CreatedAt: now},
			{
				ID: "plan-custom", PersonID: "person-1", TemplateID: strPtr("onboarding-custom"),
				Status: "active", CreatedAt: now,
			},
			{
				ID: "plan-built-in", PersonID: "person-1", TemplateID: strPtr("onboarding-built-in"),
				Status: "active", CreatedAt: now,
			},
		},
		onboardingPlanMilestones: []*db.OnboardingMilestoneExportRow{
			{
				ID: "plan-mile-ad-hoc", PlanID: "plan-ad-hoc", Title: "Meet mentor",
				ExpectedDate: "2026-04-12", Status: "pending", SortOrder: 1,
			},
			{
				ID: "plan-mile-custom", PlanID: "plan-custom", Title: "Meet security",
				ExpectedDate: "2026-04-13", Status: "pending", SortOrder: 1,
			},
			{
				ID: "plan-mile-built-in", PlanID: "plan-built-in", Title: "Built-in",
				ExpectedDate: "2026-04-14", Status: "pending", SortOrder: 1,
			},
		},
	}

	service := NewExportAllService(repo)

	data, err := service.ExportAll(ctx)
	require.NoError(t, err)

	assert.Equal(t, 1, data.Version)
	assert.False(t, data.ExportedAt.IsZero())
	require.Len(t, data.MeetingTemplates, 1)
	assert.Equal(t, "template-custom", data.MeetingTemplates[0].ID)
	require.Len(t, data.MeetingTemplateSections, 1)
	assert.Equal(t, "section-custom", data.MeetingTemplateSections[0].ID)
	require.Len(t, data.PersonMeetingTemplate, 1)
	assert.Equal(t, "template-custom", data.PersonMeetingTemplate[0].TemplateID)
	require.Len(t, data.GrowthDimensions, 1)
	assert.Equal(t, "growth-custom", data.GrowthDimensions[0].ID)
	require.Len(t, data.GrowthDimensionLabels, 1)
	assert.Equal(t, "growth-custom", data.GrowthDimensionLabels[0].DimensionID)
	require.Len(t, data.GrowthAssessments, 1)
	assert.Equal(t, "growth-custom", data.GrowthAssessments[0].DimensionID)
	require.Len(t, data.OnboardingTemplates, 1)
	assert.Equal(t, "onboarding-custom", data.OnboardingTemplates[0].ID)
	require.Len(t, data.OnboardingTemplateMilestones, 1)
	assert.Equal(t, "onboarding-custom", data.OnboardingTemplateMilestones[0].TemplateID)
	require.Len(t, data.OnboardingPlans, 2)
	assert.ElementsMatch(t, []string{"plan-ad-hoc", "plan-custom"}, exportPlanIDs(data.OnboardingPlans))
	require.Len(t, data.OnboardingPlanMilestones, 2)
	assert.ElementsMatch(t, []string{"plan-ad-hoc", "plan-custom"}, exportMilestonePlanIDs(data.OnboardingPlanMilestones))
	require.Len(t, data.MeetingRecords, 1)
	assert.JSONEq(t, `[{"name":"Focus","sort_order":1}]`, string(data.MeetingRecords[0].TemplateSnapshot))
	require.Len(t, data.PersonHistory, 0)
	require.Len(t, data.PersonalContext, 0)
	require.Len(t, data.NoteLabels, 0)

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(raw, &payload))
	assert.IsType(t, []any{}, payload["person_history"])
	assert.IsType(t, []any{}, payload["personal_context"])
	assert.IsType(t, []any{}, payload["note_labels"])
	meetingRows, ok := payload["meeting_records"].([]any)
	require.True(t, ok)
	require.Len(t, meetingRows, 1)
	firstMeeting := meetingRows[0].(map[string]any)
	assert.IsType(t, []any{}, firstMeeting["template_snapshot"])
}

func TestExportAllService_ExportAll_ProducesPortableSeededBackup(t *testing.T) {
	now := time.Date(2026, time.April, 11, 9, 0, 0, 0, time.UTC)
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	seedPortableExportTestData(t, conn, now)

	service := NewExportAllService(db.NewExportRepository(conn))

	data, err := service.ExportAll(context.Background())
	require.NoError(t, err)

	assert.NotContains(t, exportAssignmentTemplateIDs(data.PersonMeetingTemplate), seededMeetingTemplateID(t, conn))
	assert.NotContains(t, exportAssessmentDimensionIDs(data.GrowthAssessments), seededGrowthDimensionID(t, conn))
	assert.NotContains(t, exportPlanTemplateIDs(data.OnboardingPlans), seededOnboardingTemplateID(t, conn))
	assert.NotContains(t, exportMilestonePlanIDs(data.OnboardingPlanMilestones), "plan-built-in")
	assert.Contains(t, exportPlanIDs(data.OnboardingPlans), "plan-ad-hoc")
	assert.Contains(t, exportPlanIDs(data.OnboardingPlans), "plan-custom")
	assert.Contains(t, exportMeetingRecordNames(data.MeetingRecords), "default")
}

func TestExportAllService_ExportAll_ValidatesTemplateSnapshotJSON(t *testing.T) {
	service := NewExportAllService(&stubExportAllRepo{
		meetingRecords: []*db.MeetingRecordExportRow{{
			ID:               "meeting-1",
			TemplateSnapshot: `not-json`,
		}},
	})

	_, err := service.ExportAll(context.Background())
	require.Error(t, err)
	assert.ErrorContains(t, err, "meeting_records.template_snapshot")
}

func TestExportAllService_ExportAll_WrapsRepositoryErrors(t *testing.T) {
	service := NewExportAllService(&stubExportAllRepo{err: errors.New("boom")})

	_, err := service.ExportAll(context.Background())
	require.Error(t, err)
	assert.ErrorContains(t, err, "load persons")
}

func seedPortableExportTestData(t *testing.T, conn *sql.DB, now time.Time) {
	t.Helper()

	mustExecCoreExport(t, conn, `INSERT INTO persons
		(id, name, relationship, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"person-1", "Alex Chen", "report", "active", now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO persons
		(id, name, relationship, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"person-2", "Taylor Lee", "report", "active", now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO meeting_templates
		(id, name, description, is_builtin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"template-custom", "custom-export", "Custom", 0, now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO person_meeting_template (person_id, template_id) VALUES (?, ?)`,
		"person-1", seededMeetingTemplateID(t, conn),
	)
	mustExecCoreExport(t, conn, `INSERT INTO person_meeting_template (person_id, template_id) VALUES (?, ?)`,
		"person-2", "template-custom",
	)
	mustExecCoreExport(t, conn, `INSERT INTO meeting_records
		(id, person_id, template_name, template_snapshot, summary, meeting_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"meeting-1", "person-1", "default", `[{"name":"Focus","sort_order":1}]`, "Portable",
		"2026-04-11", now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO growth_dimensions
		(id, name, group_name, description, scale_min, scale_max, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"growth-custom", "Systems Thinking", "Execution", "Custom", 1, 5, 10, now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO growth_assessments
		(id, person_id, dimension_id, rating, note, assessed_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"assessment-built-in", "person-1", seededGrowthDimensionID(t, conn), 3, "Built-in", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO growth_assessments
		(id, person_id, dimension_id, rating, note, assessed_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"assessment-custom", "person-1", "growth-custom", 4, "Custom", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_templates
		(id, name, description, created_at)
		VALUES (?, ?, ?, ?)`,
		"onboarding-custom", "security-ramp", "Custom", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_plans
		(id, person_id, template_id, status, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"plan-ad-hoc", "person-1", nil, "active", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_plans
		(id, person_id, template_id, status, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"plan-custom", "person-1", "onboarding-custom", "active", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_plans
		(id, person_id, template_id, status, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"plan-built-in", "person-1", seededOnboardingTemplateID(t, conn), "active", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_milestones
		(id, plan_id, title, description, category, expected_date, status, completed_at, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"mile-ad-hoc", "plan-ad-hoc", "Ad hoc", "Ad hoc", "General", "2026-04-12", "pending", nil, 1,
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_milestones
		(id, plan_id, title, description, category, expected_date, status, completed_at, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"mile-custom", "plan-custom", "Custom", "Custom", "General", "2026-04-13", "pending", nil, 1,
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_milestones
		(id, plan_id, title, description, category, expected_date, status, completed_at, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"mile-built-in", "plan-built-in", "Built-in", "Built-in", "General", "2026-04-14", "pending", nil, 1,
	)
}

func mustExecCoreExport(t *testing.T, conn *sql.DB, query string, args ...any) {
	t.Helper()
	_, err := conn.Exec(query, args...)
	require.NoError(t, err)
}

func seededMeetingTemplateID(t *testing.T, conn *sql.DB) string {
	t.Helper()
	return exportLookupID(t, conn, `SELECT id FROM meeting_templates WHERE name = ?`, "default")
}

func seededGrowthDimensionID(t *testing.T, conn *sql.DB) string {
	t.Helper()
	return exportLookupID(t, conn, `SELECT id FROM growth_dimensions WHERE name = ?`, "Communication")
}

func seededOnboardingTemplateID(t *testing.T, conn *sql.DB) string {
	t.Helper()
	return exportLookupID(t, conn, `SELECT id FROM onboarding_templates WHERE name = ?`, "new-grad")
}

func exportLookupID(t *testing.T, conn *sql.DB, query string, arg string) string {
	t.Helper()
	var id string
	require.NoError(t, conn.QueryRow(query, arg).Scan(&id))
	return id
}

func exportAssignmentTemplateIDs(rows []*db.PersonTemplateAssignment) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.TemplateID)
	}
	return ids
}

func exportAssessmentDimensionIDs(rows []*db.GrowthAssessmentExportRow) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.DimensionID)
	}
	return ids
}

func exportPlanIDs(rows []*db.OnboardingPlanExportRow) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids
}

func exportPlanTemplateIDs(rows []*db.OnboardingPlanExportRow) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.TemplateID != nil {
			ids = append(ids, *row.TemplateID)
		}
	}
	return ids
}

func exportMilestonePlanIDs(rows []*db.OnboardingMilestoneExportRow) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.PlanID)
	}
	return ids
}

func exportMeetingRecordNames(rows []*fullMeetingRecordExportRow) []string {
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.TemplateName)
	}
	return names
}

func strPtr(value string) *string {
	return &value
}

type stubExportAllRepo struct {
	err                          error
	persons                      []*db.PersonExportRow
	personHistory                []*db.PersonHistoryExportRow
	personalContext              []*db.PersonalContextExportRow
	personalContextTyped         []*db.PersonalContextTypedRow
	notes                        []*db.NoteExportRow
	notePersons                  []*db.NotePersonLink
	noteLabels                   []*db.NoteLabelRow
	noteReferences               []*db.NoteReferenceRow
	noteInitiatives              []*db.NoteInitiativeLink
	noteMeetings                 []*db.NoteMeetingLink
	noteMilestones               []*db.NoteMilestoneLink
	goals                        []*db.GoalExportRow
	actions                      []*db.ActionItemExportRow
	initiatives                  []*db.InitiativeExportRow
	initiativePersons            []*db.InitiativePersonLink
	agendaItems                  []*db.AgendaItemExportRow
	meetingTemplates             []*db.MeetingTemplateExportRow
	meetingTemplateSections      []*db.MeetingTemplateSectionExportRow
	personMeetingTemplate        []*db.PersonTemplateAssignment
	meetingRecords               []*db.MeetingRecordExportRow
	meetingRecordSections        []*db.MeetingRecordSectionExportRow
	growthDimensions             []*db.GrowthDimensionExportRow
	growthDimensionLabels        []*db.GrowthDimensionLabelRow
	growthAssessments            []*db.GrowthAssessmentExportRow
	onboardingTemplates          []*db.OnboardingTemplateExportRow
	onboardingTemplateMilestones []*db.OnboardingTemplateMilestoneExportRow
	onboardingPlans              []*db.OnboardingPlanExportRow
	onboardingPlanMilestones     []*db.OnboardingMilestoneExportRow
}

func (s *stubExportAllRepo) ListAllPersons(context.Context) ([]*db.PersonExportRow, error) {
	return s.persons, s.err
}
func (s *stubExportAllRepo) ListAllPersonHistory(context.Context) ([]*db.PersonHistoryExportRow, error) {
	return s.personHistory, s.err
}
func (s *stubExportAllRepo) ListAllContextValues(context.Context) ([]*db.PersonalContextExportRow, error) {
	return s.personalContext, s.err
}
func (s *stubExportAllRepo) ListAllTypedContext(context.Context) ([]*db.PersonalContextTypedRow, error) {
	return s.personalContextTyped, s.err
}
func (s *stubExportAllRepo) ListAllNotes(context.Context) ([]*db.NoteExportRow, error) {
	return s.notes, s.err
}
func (s *stubExportAllRepo) ListAllNotePersonLinks(context.Context) ([]*db.NotePersonLink, error) {
	return s.notePersons, s.err
}
func (s *stubExportAllRepo) ListAllNoteLabels(context.Context) ([]*db.NoteLabelRow, error) {
	return s.noteLabels, s.err
}
func (s *stubExportAllRepo) ListAllNoteReferences(context.Context) ([]*db.NoteReferenceRow, error) {
	return s.noteReferences, s.err
}
func (s *stubExportAllRepo) ListAllNoteInitiativeLinks(context.Context) ([]*db.NoteInitiativeLink, error) {
	return s.noteInitiatives, s.err
}
func (s *stubExportAllRepo) ListAllNoteMeetingLinks(context.Context) ([]*db.NoteMeetingLink, error) {
	return s.noteMeetings, s.err
}
func (s *stubExportAllRepo) ListAllNoteMilestoneLinks(context.Context) ([]*db.NoteMilestoneLink, error) {
	return s.noteMilestones, s.err
}
func (s *stubExportAllRepo) ListAllGoals(context.Context) ([]*db.GoalExportRow, error) {
	return s.goals, s.err
}
func (s *stubExportAllRepo) ListAllActions(context.Context) ([]*db.ActionItemExportRow, error) {
	return s.actions, s.err
}
func (s *stubExportAllRepo) ListAllInitiatives(context.Context) ([]*db.InitiativeExportRow, error) {
	return s.initiatives, s.err
}
func (s *stubExportAllRepo) ListAllInitiativePersonLinks(context.Context) ([]*db.InitiativePersonLink, error) {
	return s.initiativePersons, s.err
}
func (s *stubExportAllRepo) ListAllAgendaItems(context.Context) ([]*db.AgendaItemExportRow, error) {
	return s.agendaItems, s.err
}
func (s *stubExportAllRepo) ListAllMeetingTemplates(context.Context) ([]*db.MeetingTemplateExportRow, error) {
	return s.meetingTemplates, s.err
}
func (s *stubExportAllRepo) ListAllMeetingTemplateSections(
	context.Context,
) ([]*db.MeetingTemplateSectionExportRow, error) {
	return s.meetingTemplateSections, s.err
}
func (s *stubExportAllRepo) ListAllPersonTemplateAssignments(context.Context) ([]*db.PersonTemplateAssignment, error) {
	return s.personMeetingTemplate, s.err
}
func (s *stubExportAllRepo) ListAllMeetingRecords(context.Context) ([]*db.MeetingRecordExportRow, error) {
	return s.meetingRecords, s.err
}
func (s *stubExportAllRepo) ListAllMeetingRecordSections(context.Context) ([]*db.MeetingRecordSectionExportRow, error) {
	return s.meetingRecordSections, s.err
}
func (s *stubExportAllRepo) ListAllGrowthDimensions(context.Context) ([]*db.GrowthDimensionExportRow, error) {
	return s.growthDimensions, s.err
}
func (s *stubExportAllRepo) ListAllGrowthDimensionLabels(context.Context) ([]*db.GrowthDimensionLabelRow, error) {
	return s.growthDimensionLabels, s.err
}
func (s *stubExportAllRepo) ListAllGrowthAssessments(context.Context) ([]*db.GrowthAssessmentExportRow, error) {
	return s.growthAssessments, s.err
}
func (s *stubExportAllRepo) ListAllOnboardingTemplates(context.Context) ([]*db.OnboardingTemplateExportRow, error) {
	return s.onboardingTemplates, s.err
}
func (s *stubExportAllRepo) ListAllOnboardingTemplateMilestones(
	context.Context,
) ([]*db.OnboardingTemplateMilestoneExportRow, error) {
	return s.onboardingTemplateMilestones, s.err
}
func (s *stubExportAllRepo) ListAllOnboardingPlans(context.Context) ([]*db.OnboardingPlanExportRow, error) {
	return s.onboardingPlans, s.err
}
func (s *stubExportAllRepo) ListAllOnboardingPlanMilestones(
	context.Context,
) ([]*db.OnboardingMilestoneExportRow, error) {
	return s.onboardingPlanMilestones, s.err
}
