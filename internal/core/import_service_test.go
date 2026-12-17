package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImportService_ImportIntoEmptyDatabaseRoundTripsExport(t *testing.T) {
	source := importSourceDB(t)
	raw, expected := exportImportFixture(t, source)

	target := testutil.NewTestDB(t)
	summary, err := newTestImportService(target).Import(context.Background(), raw, ImportParams{})
	require.NoError(t, err)
	assert.Empty(t, summary.Warnings)
	assert.Equal(t, 2, summary.Counts["persons"].Inserted)
	assert.Equal(t, 1, summary.Counts["notes"].Inserted)
	assert.Equal(t, 1, summary.Counts["meeting_records"].Inserted)

	actual, err := NewExportAllService(db.NewExportRepository(target)).ExportAll(context.Background())
	require.NoError(t, err)
	assertFullExportEqual(t, expected, actual)
}

func TestImportService_SkipModeSkipsExistingRows(t *testing.T) {
	source := importSourceDB(t)
	raw, _ := exportImportFixture(t, source)

	target := testutil.NewTestDB(t)
	service := newTestImportService(target)

	_, err := service.Import(context.Background(), raw, ImportParams{})
	require.NoError(t, err)

	summary, err := service.Import(context.Background(), raw, ImportParams{ConflictMode: ImportConflictSkip})
	require.NoError(t, err)
	assert.Equal(t, 2, summary.Counts["persons"].Skipped)
	assert.Equal(t, 1, summary.Counts["notes"].Skipped)
	assert.Equal(t, 1, summary.Counts["goals"].Skipped)
	assert.Equal(t, 1, summary.Counts["meeting_records"].Skipped)
}

func TestImportService_OverwriteModeUpdatesRowsAndPreservesSingleSelf(t *testing.T) {
	source := importSourceDB(t)
	_, exported := exportImportFixture(t, source)
	for _, person := range exported.Persons {
		if person.Relationship == "self" {
			person.Name = "Taylor Import"
		}
	}
	exported.ActionItems[0].Description = "Updated backup runbook"
	exported.Goals[0].Title = "Updated export backup"

	raw, err := json.Marshal(exported)
	require.NoError(t, err)

	target := testutil.NewTestDB(t)
	insertImportPerson(t, target, "existing-self", "Old Self", "self", time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC))

	summary, err := newTestImportService(target).Import(context.Background(), raw, ImportParams{
		ConflictMode: ImportConflictOverwrite,
	})
	require.NoError(t, err)
	assert.Equal(t, 1, summary.Counts["persons"].Updated)
	assert.Equal(t, 1, summary.Counts["goals"].Inserted)
	assert.Equal(t, 1, summary.Counts["action_items"].Inserted)

	rows, err := db.NewExportRepository(target).ListAllPersons(context.Background())
	require.NoError(t, err)
	require.Len(t, rows, 2)
	selfRow := findImportPersonRow(t, rows, "existing-self")
	assert.Equal(t, "Taylor Import", selfRow.Name)
	assert.Equal(t, "self", selfRow.Relationship)

	actions, err := db.NewExportRepository(target).ListAllActions(context.Background())
	require.NoError(t, err)
	require.Len(t, actions, 1)
	require.NotNil(t, actions[0].OwnerPersonID)
	assert.Equal(t, "existing-self", *actions[0].OwnerPersonID)

	goals, err := db.NewExportRepository(target).ListAllGoals(context.Background())
	require.NoError(t, err)
	require.Len(t, goals, 1)
	assert.Equal(t, "Updated export backup", goals[0].Title)
}

func TestImportService_DryRunReportsCountsWithoutWriting(t *testing.T) {
	source := importSourceDB(t)
	raw, _ := exportImportFixture(t, source)

	target := testutil.NewTestDB(t)
	summary, err := newTestImportService(target).Import(context.Background(), raw, ImportParams{
		DryRun: true,
	})
	require.NoError(t, err)
	assert.Equal(t, 2, summary.Counts["persons"].Inserted)
	assert.Equal(t, 1, summary.Counts["notes"].Inserted)

	persons, err := db.NewExportRepository(target).ListAllPersons(context.Background())
	require.NoError(t, err)
	assert.Empty(t, persons)
}

func TestImportService_ImportValidatesJSONVersionAndWarnings(t *testing.T) {
	target := testutil.NewTestDB(t)
	service := newTestImportService(target)

	_, err := service.Import(context.Background(), []byte("not-json"), ImportParams{})
	require.Error(t, err)
	assert.ErrorContains(t, err, "parse import json")

	_, err = service.Import(context.Background(), []byte(`{"version":2}`), ImportParams{})
	require.Error(t, err)
	assert.ErrorContains(t, err, "unsupported import version")

	payload := &FullExportData{
		Version:    1,
		ExportedAt: time.Date(2026, 4, 11, 12, 0, 0, 0, time.UTC),
		Persons: []*db.PersonExportRow{{
			ID: "person-self", Name: "Taylor Import", Relationship: "self", Status: "active",
			CreatedAt: time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC),
			UpdatedAt: time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC),
		}},
		Notes: []*db.NoteExportRow{{
			ID: "note-1", Content: "Orphaned note", Visibility: "private",
			CreatedAt: time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC),
			UpdatedAt: time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC),
		}},
		NotePersons: []*db.NotePersonLink{{NoteID: "note-1", PersonID: "missing-person"}},
		MeetingTemplates: []*db.MeetingTemplateExportRow{{
			ID: "builtin-template", Name: "default", IsBuiltin: true,
			CreatedAt: time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC),
			UpdatedAt: time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC),
		}},
	}
	raw, err := json.Marshal(payload)
	require.NoError(t, err)

	summary, err := service.Import(context.Background(), raw, ImportParams{})
	require.NoError(t, err)
	assert.Len(t, summary.Warnings, 2)
	assert.Equal(t, 1, summary.Counts["notes"].Skipped)
	assert.Equal(t, 1, summary.Counts["meeting_templates"].Skipped)
}

func TestImportService_ImportRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 11, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name        string
		raw         []byte
		params      ImportParams
		wantErrText string
	}{
		{
			name:        "invalid conflict mode",
			raw:         []byte(`{"version":1}`),
			params:      ImportParams{ConflictMode: ImportConflictMode("replace")},
			wantErrText: `invalid --conflict "replace"`,
		},
		{
			name:        "missing import version",
			raw:         []byte(`{}`),
			wantErrText: "missing import version",
		},
		{
			name: "missing required person field",
			raw: mustImportJSON(t, &FullExportData{
				Version: 1,
				Persons: []*db.PersonExportRow{{
					ID: "person-self", Relationship: "self", Status: "active",
					CreatedAt: now, UpdatedAt: now,
				}},
			}),
			wantErrText: "persons[0]: missing required field",
		},
		{
			name: "missing row entry",
			raw: mustImportJSON(t, &FullExportData{
				Version: 1,
				Notes:   []*db.NoteExportRow{nil},
			}),
			wantErrText: "notes[0]: missing row",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			target := testutil.NewTestDB(t)
			_, err := newTestImportService(target).Import(context.Background(), tc.raw, tc.params)
			require.Error(t, err)
			assert.ErrorContains(t, err, tc.wantErrText)
		})
	}
}

func TestImportService_ImportWarnsAndSkipsOnboardingPlansWithMissingTemplate(t *testing.T) {
	t.Parallel()

	target := testutil.NewTestDB(t)
	now := time.Date(2026, 4, 11, 12, 0, 0, 0, time.UTC)
	raw := mustImportJSON(t, &FullExportData{
		Version: 1,
		Persons: []*db.PersonExportRow{{
			ID: "person-self", Name: "Taylor Import", Relationship: "self", Status: "active",
			CreatedAt: now, UpdatedAt: now,
		}},
		OnboardingPlans: []*db.OnboardingPlanExportRow{{
			ID: "plan-1", PersonID: "person-self", TemplateID: strPtr("missing-template"),
			Status: "active", CreatedAt: now,
		}},
		OnboardingPlanMilestones: []*db.OnboardingMilestoneExportRow{{
			ID: "milestone-1", PlanID: "plan-1", Title: "Meet the team", ExpectedDate: "2026-04-20",
			Status: "pending", SortOrder: 1,
		}},
	})

	summary, err := newTestImportService(target).Import(context.Background(), raw, ImportParams{})
	require.NoError(t, err)
	require.Len(t, summary.Warnings, 2)
	assert.Contains(t, summary.Warnings[0], "onboarding_plans plan-1 skipped: missing parent")
	assert.Contains(t, summary.Warnings[1], "onboarding_plan_milestones milestone-1 skipped: missing plan plan-1")
	assert.Equal(t, 1, summary.Counts["persons"].Inserted)
	assert.Equal(t, 1, summary.Counts["onboarding_plans"].Skipped)
	assert.Equal(t, 1, summary.Counts["onboarding_plan_milestones"].Skipped)

	plans, err := db.NewExportRepository(target).ListAllOnboardingPlans(context.Background())
	require.NoError(t, err)
	assert.Empty(t, plans)
}

func TestImportService_ImportWarnsAcrossMissingParents(t *testing.T) {
	t.Parallel()

	target := testutil.NewTestDB(t)
	now := time.Date(2026, 4, 11, 12, 0, 0, 0, time.UTC)
	raw := mustImportJSON(t, &FullExportData{
		Version: 1,
		Persons: []*db.PersonExportRow{{
			ID: "person-self", Name: "Taylor Import", Relationship: "self", Status: "active",
			CreatedAt: now, UpdatedAt: now,
		}},
		PersonHistory: []*db.PersonHistoryExportRow{{
			ID: "history-1", PersonID: "missing-person", Field: "role", NewValue: "Staff", ChangedAt: now,
		}},
		PersonalContext: []*db.PersonalContextExportRow{{
			ID: "context-1", PersonID: "missing-person", Key: "hobby", Value: "climbing", CreatedAt: now,
		}},
		PersonalContextTyped: []*db.PersonalContextTypedRow{{
			PersonID: "missing-person",
		}},
		Notes: []*db.NoteExportRow{{
			ID: "note-1", Content: "Missing linked person", Visibility: "private", CreatedAt: now, UpdatedAt: now,
		}},
		NotePersons: []*db.NotePersonLink{{NoteID: "note-1", PersonID: "missing-person"}},
		Goals: []*db.GoalExportRow{{
			ID: "goal-1", PersonID: "missing-person", Title: "Ship backup", Status: "open", CreatedAt: now, UpdatedAt: now,
		}},
		ActionItems: []*db.ActionItemExportRow{{
			ID: "action-1", PersonID: "missing-person", Description: "Review backup", OwnerKind: "manager",
			Status: "open", CreatedAt: now, UpdatedAt: now,
		}},
		InitiativePersons: []*db.InitiativePersonLink{{InitiativeID: "missing-initiative", PersonID: "person-self"}},
		AgendaItems: []*db.AgendaItemExportRow{{
			ID: "agenda-1", PersonID: "missing-person", Content: "Talk about backups",
			Status: "open", CreatedAt: now, UpdatedAt: now,
		}},
		MeetingTemplates: []*db.MeetingTemplateExportRow{{
			ID: "builtin-template", Name: "default", IsBuiltin: true, CreatedAt: now, UpdatedAt: now,
		}},
		MeetingRecords: []*fullMeetingRecordExportRow{{
			ID: "meeting-1", PersonID: "missing-person", TemplateName: "default", TemplateSnapshot: []byte(`[]`),
			MeetingDate: "2026-04-12", CreatedAt: now, UpdatedAt: now,
		}},
		GrowthDimensions: []*db.GrowthDimensionExportRow{{
			ID: "growth-builtin", Name: "Technical Depth", ScaleMin: 1, ScaleMax: 5, IsBuiltin: true, CreatedAt: now,
		}},
		GrowthDimensionLabels: []*db.GrowthDimensionLabelRow{{
			DimensionID: "missing-dimension", Level: 4, Label: "Systems thinker",
		}},
		GrowthAssessments: []*db.GrowthAssessmentExportRow{{
			ID: "assessment-1", PersonID: "person-self", DimensionID: "missing-dimension", Rating: 4, AssessedAt: now,
		}},
		OnboardingTemplates: []*db.OnboardingTemplateExportRow{{
			ID: "builtin-onboarding", Name: "new-hire", IsBuiltin: true, CreatedAt: now,
		}},
		OnboardingPlans: []*db.OnboardingPlanExportRow{{
			ID: "plan-1", PersonID: "person-self", TemplateID: strPtr("missing-template"), Status: "active", CreatedAt: now,
		}},
		OnboardingPlanMilestones: []*db.OnboardingMilestoneExportRow{{
			ID: "milestone-1", PlanID: "plan-1", Title: "Meet the team", ExpectedDate: "2026-04-20",
			Status: "pending", SortOrder: 1,
		}},
	})

	summary, err := newTestImportService(target).Import(context.Background(), raw, ImportParams{})
	require.NoError(t, err)
	assert.Equal(t, 1, summary.Counts["persons"].Inserted)
	assert.Equal(t, 1, summary.Counts["person_history"].Skipped)
	assert.Equal(t, 1, summary.Counts["personal_context"].Skipped)
	assert.Equal(t, 1, summary.Counts["personal_context_typed"].Skipped)
	assert.Equal(t, 1, summary.Counts["notes"].Skipped)
	assert.Equal(t, 1, summary.Counts["goals"].Skipped)
	assert.Equal(t, 1, summary.Counts["action_items"].Skipped)
	assert.Equal(t, 1, summary.Counts["initiative_persons"].Skipped)
	assert.Equal(t, 1, summary.Counts["agenda_items"].Skipped)
	assert.Equal(t, 1, summary.Counts["meeting_templates"].Skipped)
	assert.Equal(t, 1, summary.Counts["meeting_records"].Skipped)
	assert.Equal(t, 1, summary.Counts["growth_dimensions"].Skipped)
	assert.Equal(t, 1, summary.Counts["growth_dimension_labels"].Skipped)
	assert.Equal(t, 1, summary.Counts["growth_assessments"].Skipped)
	assert.Equal(t, 1, summary.Counts["onboarding_templates"].Skipped)
	assert.Equal(t, 1, summary.Counts["onboarding_plans"].Skipped)
	assert.Equal(t, 1, summary.Counts["onboarding_plan_milestones"].Skipped)

	warnings := strings.Join(summary.Warnings, "\n")
	assert.Contains(t, warnings, "person_history history-1 skipped: missing person missing-person")
	assert.Contains(t, warnings, "personal_context context-1 skipped: missing person missing-person")
	assert.Contains(t, warnings, "notes note-1 skipped: missing linked person")
	assert.Contains(t, warnings, "meeting_templates builtin-template skipped: built-in rows are skipped")
	assert.Contains(t, warnings, "growth_dimensions growth-builtin skipped: built-in rows are skipped")
	assert.Contains(t, warnings, "onboarding_templates builtin-onboarding skipped: built-in rows are skipped")

	records, err := db.NewExportRepository(target).ListAllMeetingRecords(context.Background())
	require.NoError(t, err)
	assert.Empty(t, records)
}

func TestImportService_ImportSurfacesLookupErrors(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 11, 12, 0, 0, 0, time.UTC)
	raw := mustImportJSON(t, &FullExportData{
		Version: 1,
		Notes: []*db.NoteExportRow{{
			ID: "note-1", Content: "Lookup must fail loudly", Visibility: "private", CreatedAt: now, UpdatedAt: now,
		}},
		NotePersons: []*db.NotePersonLink{{NoteID: "note-1", PersonID: "missing-person"}},
	})

	target := testutil.NewTestDB(t)
	repo := personLookupErrorImportRepository{
		ImportRepository: db.NewImportRepository(target),
		err:              errors.New("person lookup exploded"),
	}

	_, err := NewImportService(repo).Import(context.Background(), raw, ImportParams{DryRun: true})
	require.Error(t, err)
	assert.ErrorContains(t, err, "import notes")
	assert.ErrorContains(t, err, "lookup person missing-person")
	assert.ErrorContains(t, err, "person lookup exploded")
}

func exportImportFixture(t *testing.T, conn *sql.DB) ([]byte, *FullExportData) {
	t.Helper()

	data, err := NewExportAllService(db.NewExportRepository(conn)).ExportAll(context.Background())
	require.NoError(t, err)

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	return raw, data
}

func importSourceDB(t *testing.T) *sql.DB {
	t.Helper()

	conn := testutil.NewTestDB(t)
	seedImportDataset(t, conn)
	return conn
}

func seedImportDataset(t *testing.T, conn *sql.DB) {
	t.Helper()

	now := time.Date(2026, 4, 5, 9, 30, 0, 0, time.UTC)
	require.NoError(t, db.Seed(conn))

	insertImportPerson(t, conn, "person-self", "Taylor Manager", "self", now)
	mustExecCoreExport(t, conn, `INSERT INTO persons
		(id, name, role, level, relationship, start_date, status,
		 next_meeting_at, meeting_cadence_days, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"person-report", "Alex Chen", "Engineer", "IC4", "report", "2025-01-20", "active",
		now.Add(24*time.Hour).Format(time.RFC3339), 14, now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO person_history (id, person_id, field, old_value, new_value, changed_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"history-1", "person-report", "level", "IC3", "Engineer II", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO personal_context (id, person_id, key, value, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"context-1", "person-report", "hobby", "climbing", now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO personal_context_typed
		(person_id, birthday_month, birthday_day, birthday_year)
		VALUES (?, ?, ?, ?)`,
		"person-report", 7, 15, 1995,
	)
	mustExecCoreExport(t, conn, `INSERT INTO initiatives
		(id, title, description, status, start_date, end_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"initiative-1", "Export Fidelity", "Ensure backups are complete", "active", "2026-04-01", nil,
		now.Format(importSortableLayout), now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO initiative_persons (initiative_id, person_id) VALUES (?, ?)`,
		"initiative-1", "person-report",
	)
	mustExecCoreExport(t, conn, `INSERT INTO notes (id, content, category, visibility, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"note-1", "Captured historical note", "observation", "shareable",
		now.Format(importSortableLayout), now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO note_persons (note_id, person_id) VALUES (?, ?)`, "note-1", "person-report")
	mustExecCoreExport(t, conn, `INSERT INTO note_labels (note_id, label) VALUES (?, ?)`, "note-1", "career")
	mustExecCoreExport(t, conn, `INSERT INTO note_references (id, note_id, url, title) VALUES (?, ?, ?, ?)`,
		"note-ref-1", "note-1", "https://example.com/note", "Reference",
	)
	mustExecCoreExport(t, conn, `INSERT INTO note_initiatives (note_id, initiative_id) VALUES (?, ?)`,
		"note-1", "initiative-1",
	)
	mustExecCoreExport(t, conn, `INSERT INTO goals
		(id, person_id, title, description, status, due_date, completed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"goal-1", "person-report", "Ship export backup", "Portable backup", "in_progress", "2026-05-01", nil,
		now.Format(importSortableLayout), now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO action_items
		(id, person_id, description, owner_kind, owner_person_id, status, due_date,
		 source_type, source_id, completed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"action-1", "person-report", "Draft backup runbook", "manager", "person-self", "open", "2026-04-20",
		"standalone", "initiative-1", nil, now.Format(importSortableLayout), now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO agenda_items (id, person_id, content, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"agenda-1", "person-report", "Review backup scope", "open",
		now.Format(importSortableLayout), now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO meeting_templates (id, name, description, is_builtin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"template-custom", "backup-review", "Backup export review", 0,
		now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO meeting_template_sections (id, template_id, name, description, sort_order)
		VALUES (?, ?, ?, ?, ?)`,
		"template-section-1", "template-custom", "Focus", "Key backup topics", 1,
	)
	mustExecCoreExport(t, conn, `INSERT INTO person_meeting_template (person_id, template_id) VALUES (?, ?)`,
		"person-report", "template-custom",
	)
	mustExecCoreExport(t, conn, `INSERT INTO meeting_records
		(id, person_id, template_name, template_snapshot, summary, meeting_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"meeting-1", "person-report", "backup-review",
		`[{"name":"Focus","description":"Key backup topics","sort_order":1}]`,
		"Walked through export coverage", "2026-04-05",
		now.Format(importSortableLayout), now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO meeting_record_sections (id, meeting_id, section_name, content, sort_order)
		VALUES (?, ?, ?, ?, ?)`,
		"meeting-section-1", "meeting-1", "Focus", "Discussed JSON completeness", 1,
	)
	mustExecCoreExport(t, conn, `INSERT INTO note_meetings (note_id, meeting_id) VALUES (?, ?)`, "note-1", "meeting-1")
	mustExecCoreExport(t, conn, `INSERT INTO growth_dimensions
		(id, name, group_name, description, scale_min, scale_max, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"growth-custom", "Systems Thinking", "Execution", "Sees the whole system", 1, 5, 99,
		now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO growth_dimension_labels (dimension_id, level, label) VALUES (?, ?, ?)`,
		"growth-custom", 4, "Influences across teams",
	)
	mustExecCoreExport(t, conn, `INSERT INTO growth_assessments (id, person_id, dimension_id, rating, note, assessed_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		"assessment-1", "person-report", "growth-custom", 4, "Strong system context", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_templates (id, name, description, created_at)
		VALUES (?, ?, ?, ?)`,
		"onboarding-template-custom", "security-ramp", "Ramp for security work", now.Format(time.RFC3339),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_template_milestones
		(id, template_id, title, description, category, days_from_start, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"onboarding-template-mile-1", "onboarding-template-custom", "Meet security partner",
		"Understand review path", "Relationships", 7, 1,
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_plans (id, person_id, template_id, status, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		"onboarding-plan-1", "person-report", "onboarding-template-custom", "active", now.Format(importSortableLayout),
	)
	mustExecCoreExport(t, conn, `INSERT INTO onboarding_milestones
		(id, plan_id, title, description, category, expected_date, status, completed_at, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"plan-mile-1", "onboarding-plan-1", "Meet security partner", "Understand review path",
		"Relationships", "2026-04-12", "pending", nil, 1,
	)
	mustExecCoreExport(t, conn, `INSERT INTO note_milestones (note_id, milestone_id) VALUES (?, ?)`,
		"note-1", "plan-mile-1",
	)
}

func insertImportPerson(t *testing.T, conn *sql.DB, id, name, relationship string, now time.Time) {
	t.Helper()

	mustExecCoreExport(t, conn, `INSERT INTO persons
		(id, name, role, level, relationship, start_date, status,
		 next_meeting_at, meeting_cadence_days, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, name, nil, nil, relationship, nil, "active", nil, nil,
		now.Format(time.RFC3339), now.Format(time.RFC3339),
	)
}

func assertFullExportEqual(t *testing.T, expected, actual *FullExportData) {
	t.Helper()

	expected.ExportedAt = time.Time{}
	actual.ExportedAt = time.Time{}
	assert.Equal(t, expected, actual)
}

func findImportPersonRow(t *testing.T, rows []*db.PersonExportRow, id string) *db.PersonExportRow {
	t.Helper()

	for _, row := range rows {
		if row.ID == id {
			return row
		}
	}
	t.Fatalf("person %q not found", id)
	return nil
}

func mustImportJSON(t *testing.T, data *FullExportData) []byte {
	t.Helper()

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	return raw
}

func newTestImportService(conn *sql.DB) *ImportService {
	return NewImportService(db.NewImportRepository(conn))
}

type personLookupErrorImportRepository struct {
	db.ImportRepository
	err error
}

func (r personLookupErrorImportRepository) PersonExists(context.Context, string) (bool, error) {
	return false, r.err
}
