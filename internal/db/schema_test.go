package db_test

import (
	"testing"

	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// allExpectedTables lists every table that must exist after 001_initial.sql.
var allExpectedTables = []string{
	"persons",
	"person_history",
	"personal_context",
	"personal_context_typed",
	"notes",
	"note_persons",
	"note_labels",
	"note_references",
	"note_initiatives",
	"note_meetings",
	"note_goals",
	"note_milestones",
	"goals",
	"action_items",
	"growth_dimensions",
	"growth_dimension_labels",
	"growth_assessments",
	"initiatives",
	"initiative_persons",
	"onboarding_templates",
	"onboarding_template_milestones",
	"onboarding_plans",
	"onboarding_milestones",
	"meeting_templates",
	"meeting_template_sections",
	"person_meeting_template",
	"meeting_records",
	"meeting_record_sections",
	"config",
	"agenda_items",
}

// TestSchema_AllTablesExist verifies that every expected table is created by
// the initial migration.
func TestSchema_AllTablesExist(t *testing.T) {
	conn := testutil.NewTestDB(t)

	for _, tableName := range allExpectedTables {
		t.Run(tableName, func(t *testing.T) {
			var name string
			row := conn.QueryRow(
				"SELECT name FROM sqlite_master WHERE type='table' AND name=?",
				tableName,
			)
			err := row.Scan(&name)
			require.NoError(t, err, "table %q should exist", tableName)
			assert.Equal(t, tableName, name)
		})
	}
}

// TestSchema_MigrationAppliesCleanly verifies that the migration runs without
// error on a fresh in-memory database.
func TestSchema_MigrationAppliesCleanly(t *testing.T) {
	// testutil.NewTestDB calls db.Open which runs migrations; if we get a
	// valid DB back without error, the migration applied cleanly.
	conn := testutil.NewTestDB(t)
	require.NotNil(t, conn)
}

// TestSchema_CascadePersonToPersonalContext verifies that deleting a person
// cascades to personal_context rows.
func TestSchema_CascadePersonToPersonalContext(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p1', 'Alice', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO personal_context (id, person_id, key, value, created_at)
		VALUES ('pc1', 'p1', 'hobby', 'cycling', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM persons WHERE id = 'p1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM personal_context WHERE person_id = 'p1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "personal_context rows should be cascaded on person delete")
}

// TestSchema_CascadePersonToNotePerson verifies that deleting a person cascades
// to note_persons join rows.
func TestSchema_CascadePersonToNotePerson(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p2', 'Bob', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO notes (id, content, visibility, created_at, updated_at)
		VALUES ('n1', 'some note', 'private', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO note_persons (note_id, person_id) VALUES ('n1', 'p2')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM persons WHERE id = 'p2'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM note_persons WHERE person_id = 'p2'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "note_persons rows should be cascaded on person delete")
}

// TestSchema_CascadeNoteToNoteLabels verifies that deleting a note cascades to
// note_labels rows.
func TestSchema_CascadeNoteToNoteLabels(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO notes (id, content, visibility, created_at, updated_at)
		VALUES ('n2', 'label test', 'private', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO note_labels (note_id, label) VALUES ('n2', 'coaching')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM notes WHERE id = 'n2'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM note_labels WHERE note_id = 'n2'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "note_labels rows should be cascaded on note delete")
}

// TestSchema_CascadeMeetingToMeetingRecordSections verifies that deleting a
// meeting record cascades to its sections.
func TestSchema_CascadeMeetingToMeetingRecordSections(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p3', 'Carol', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO meeting_records
		(id, person_id, template_name, template_snapshot, meeting_date, created_at, updated_at)
		VALUES ('mr1', 'p3', 'default', '[]', '2024-01-15', '2024-01-15T10:00:00Z', '2024-01-15T10:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO meeting_record_sections
		(id, meeting_id, section_name, sort_order)
		VALUES ('mrs1', 'mr1', 'Wins', 1)`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM meeting_records WHERE id = 'mr1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM meeting_record_sections WHERE meeting_id = 'mr1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "meeting_record_sections should cascade on meeting_record delete")
}

// TestSchema_CascadeMeetingTemplateToSections verifies that deleting a meeting
// template cascades to its sections.
func TestSchema_CascadeMeetingTemplateToSections(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO meeting_templates (id, name, is_builtin, created_at, updated_at)
		VALUES ('mt1', 'custom-template', 0, '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO meeting_template_sections (id, template_id, name, sort_order)
		VALUES ('mts1', 'mt1', 'Intro', 1)`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM meeting_templates WHERE id = 'mt1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM meeting_template_sections WHERE template_id = 'mt1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "meeting_template_sections should cascade on meeting_template delete")
}

// TestSchema_CascadeGrowthDimensionToLabels verifies that deleting a growth
// dimension cascades to its labels.
func TestSchema_CascadeGrowthDimensionToLabels(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO growth_dimensions (id, name, scale_min, scale_max, sort_order, created_at)
		VALUES ('gd1', 'Test Dimension', 1, 5, 0, '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO growth_dimension_labels (dimension_id, level, label)
		VALUES ('gd1', 3, 'Proficient')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM growth_dimensions WHERE id = 'gd1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM growth_dimension_labels WHERE dimension_id = 'gd1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "growth_dimension_labels should cascade on growth_dimension delete")
}

// TestSchema_CascadeOnboardingTemplateMilestones verifies that deleting an
// onboarding template cascades to its milestones.
func TestSchema_CascadeOnboardingTemplateMilestones(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO onboarding_templates (id, name, created_at)
		VALUES ('ot1', 'test-template', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO onboarding_template_milestones
		(id, template_id, title, days_from_start, sort_order)
		VALUES ('otm1', 'ot1', 'Week 1 check-in', 7, 1)`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM onboarding_templates WHERE id = 'ot1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM onboarding_template_milestones WHERE template_id = 'ot1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "onboarding_template_milestones should cascade on onboarding_template delete")
}

// TestSchema_CascadeOnboardingPlanMilestones verifies that deleting an
// onboarding plan cascades to its milestones.
func TestSchema_CascadeOnboardingPlanMilestones(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p4', 'Dave', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO onboarding_plans (id, person_id, status, created_at)
		VALUES ('op1', 'p4', 'active', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO onboarding_milestones
		(id, plan_id, title, expected_date, status, sort_order)
		VALUES ('om1', 'op1', 'First PR merged', '2024-01-15', 'pending', 1)`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM onboarding_plans WHERE id = 'op1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM onboarding_milestones WHERE plan_id = 'op1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "onboarding_milestones should cascade on onboarding_plan delete")
}

// TestSchema_CascadeInitiativePersons verifies that deleting an initiative
// cascades to initiative_persons join rows.
func TestSchema_CascadeInitiativePersons(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p5', 'Eve', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO initiatives (id, title, status, created_at, updated_at)
		VALUES ('i1', 'Project X', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO initiative_persons (initiative_id, person_id) VALUES ('i1', 'p5')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM initiatives WHERE id = 'i1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM initiative_persons WHERE initiative_id = 'i1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "initiative_persons should cascade on initiative delete")
}

// TestSchema_CascadePersonToPersonHistory verifies that deleting a person
// cascades to person_history rows.
func TestSchema_CascadePersonToPersonHistory(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('ph_p1', 'Zara', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO person_history (id, person_id, field, new_value, changed_at)
		VALUES ('ph1', 'ph_p1', 'name', 'Zara', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM persons WHERE id = 'ph_p1'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM person_history WHERE person_id = 'ph_p1'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "person_history rows should be cascaded on person delete")
}

// TestSchema_CascadePersonMeetingTemplate verifies that deleting a person
// cascades to person_meeting_template rows.
func TestSchema_CascadePersonMeetingTemplate(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p6', 'Frank', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO meeting_templates (id, name, is_builtin, created_at, updated_at)
		VALUES ('mt2', 'weekly', 0, '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO person_meeting_template (person_id, template_id) VALUES ('p6', 'mt2')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM persons WHERE id = 'p6'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM person_meeting_template WHERE person_id = 'p6'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "person_meeting_template should cascade on person delete")
}

// TestSchema_RestrictGoalsOnPersonDelete verifies that deleting a person with
// goals is blocked (RESTRICT FK).
func TestSchema_RestrictGoalsOnPersonDelete(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p7', 'Grace', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO goals (id, person_id, title, status, created_at, updated_at)
		VALUES ('g1', 'p7', 'Learn Go', 'open', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM persons WHERE id = 'p7'`)
	require.Error(t, err, "deleting a person with goals should be restricted by FK")
}

// TestSchema_RestrictActionItemsOnPersonDelete verifies that deleting a person
// with action items is blocked (RESTRICT FK).
func TestSchema_RestrictActionItemsOnPersonDelete(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p8', 'Henry', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO action_items
		(id, person_id, description, owner_kind, status, created_at, updated_at)
		VALUES ('ai1', 'p8', 'Do something', 'manager', 'open', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM persons WHERE id = 'p8'`)
	require.Error(t, err, "deleting a person with action items should be restricted by FK")
}

// TestSchema_RestrictGrowthAssessmentsOnPersonDelete verifies that deleting a
// person with growth assessments is blocked (RESTRICT FK).
func TestSchema_RestrictGrowthAssessmentsOnPersonDelete(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('p9', 'Iris', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO growth_dimensions (id, name, scale_min, scale_max, sort_order, created_at)
		VALUES ('gd2', 'Ownership', 1, 5, 0, '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO growth_assessments (id, person_id, dimension_id, rating, assessed_at)
		VALUES ('ga1', 'p9', 'gd2', 4, '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM persons WHERE id = 'p9'`)
	require.Error(t, err, "deleting a person with growth assessments should be restricted by FK")
}

// TestSchema_IndexesExist verifies that all required indexes are created by the
// initial migration.
func TestSchema_IndexesExist(t *testing.T) {
	conn := testutil.NewTestDB(t)

	expectedIndexes := []string{
		"idx_persons_relationship",
		"idx_persons_status",
		"idx_notes_created_at",
		"idx_note_persons_person_id",
		"idx_note_labels_label",
		"idx_goals_person_id",
		"idx_goals_status",
		"idx_goals_due_date",
		"idx_action_items_person_id",
		"idx_action_items_status",
		"idx_action_items_due_date",
		"idx_agenda_items_person_id",
		"idx_agenda_items_status",
		"idx_growth_assessments_person_id",
		"idx_meeting_records_person_id",
		"idx_meeting_records_meeting_date",
		"idx_onboarding_milestones_plan_id",
		"idx_onboarding_milestones_status",
		"idx_initiative_persons_person_id",
		"idx_person_history_person_id_changed_at",
	}

	for _, indexName := range expectedIndexes {
		t.Run(indexName, func(t *testing.T) {
			var name string
			row := conn.QueryRow(
				"SELECT name FROM sqlite_master WHERE type='index' AND name=?",
				indexName,
			)
			err := row.Scan(&name)
			require.NoError(t, err, "index %q should exist", indexName)
			assert.Equal(t, indexName, name)
		})
	}
}

// ---------------------------------------------------------------------------
// Task 4: CHECK constraints, uniqueness triggers, FTS5, and DELETE trigger
// ---------------------------------------------------------------------------

// TestSchema_CheckConstraint_PersonsRelationship verifies that inserting a
// person with an invalid relationship value is rejected.
func TestSchema_CheckConstraint_PersonsRelationship(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_p1', 'Test', 'invalid', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting a person with relationship='invalid' should fail")
}

// TestSchema_CheckConstraint_PersonsStatus verifies that inserting a person
// with an invalid status is rejected.
func TestSchema_CheckConstraint_PersonsStatus(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_p2', 'Test', 'report', 'unknown', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting a person with status='unknown' should fail")
}

// TestSchema_CheckConstraint_NotesCategory verifies that inserting a note with
// an invalid category is rejected (NULL is allowed).
func TestSchema_CheckConstraint_NotesCategory(t *testing.T) {
	conn := testutil.NewTestDB(t)

	// NULL category should be allowed.
	_, err := conn.Exec(`INSERT INTO notes (id, content, visibility, created_at, updated_at)
		VALUES ('chk_n1', 'content', 'private', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err, "inserting a note with NULL category should succeed")

	// Invalid category should be rejected.
	_, err = conn.Exec(`INSERT INTO notes (id, content, category, visibility, created_at, updated_at)
		VALUES ('chk_n2', 'content', 'invalid', 'private', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting a note with category='invalid' should fail")
}

// TestSchema_CheckConstraint_NotesVisibility verifies that inserting a note
// with an invalid visibility value is rejected.
func TestSchema_CheckConstraint_NotesVisibility(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO notes (id, content, visibility, created_at, updated_at)
		VALUES ('chk_n3', 'content', 'public', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting a note with visibility='public' should fail")
}

// TestSchema_CheckConstraint_GoalsStatus verifies that inserting a goal with
// an invalid status is rejected.
func TestSchema_CheckConstraint_GoalsStatus(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_gp1', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO goals (id, person_id, title, status, created_at, updated_at)
		VALUES ('chk_g1', 'chk_gp1', 'A goal', 'deleted', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting a goal with status='deleted' should fail")
}

// TestSchema_CheckConstraint_ActionItemsStatus verifies that inserting an
// action item with an invalid status is rejected.
func TestSchema_CheckConstraint_ActionItemsStatus(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_aip1', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO action_items (id, person_id, description, owner_kind, status, created_at, updated_at)
		VALUES ('chk_ai1', 'chk_aip1', 'Do it', 'manager', 'pending', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting an action item with status='pending' should fail")
}

// TestSchema_CheckConstraint_ActionItemsOwnerKind verifies that inserting an
// action item with an invalid owner_kind is rejected.
func TestSchema_CheckConstraint_ActionItemsOwnerKind(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_aip2', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO action_items (id, person_id, description, owner_kind, status, created_at, updated_at)
		VALUES ('chk_ai2', 'chk_aip2', 'Do it', 'unknown', 'open', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting an action item with owner_kind='unknown' should fail")
}

// TestSchema_CheckConstraint_ActionItemsSourceType verifies that inserting an
// action item with an invalid source_type is rejected (NULL is allowed).
func TestSchema_CheckConstraint_ActionItemsSourceType(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_aip3', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	// NULL source_type should be allowed.
	_, err = conn.Exec(`INSERT INTO action_items (id, person_id, description, owner_kind, status, created_at, updated_at)
		VALUES ('chk_ai3', 'chk_aip3', 'Do it', 'manager', 'open', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err, "inserting an action item with NULL source_type should succeed")

	// Invalid source_type should be rejected.
	_, err = conn.Exec(`INSERT INTO action_items
		(id, person_id, description, owner_kind, status, source_type, created_at, updated_at)
		VALUES ('chk_ai4', 'chk_aip3', 'Do it', 'manager', 'open', 'invalid',
		        '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting an action item with source_type='invalid' should fail")
}

// TestSchema_CheckConstraint_InitiativesStatus verifies that inserting an
// initiative with an invalid status is rejected.
func TestSchema_CheckConstraint_InitiativesStatus(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO initiatives (id, title, status, created_at, updated_at)
		VALUES ('chk_i1', 'Init', 'deleted', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting an initiative with status='deleted' should fail")
}

// TestSchema_CheckConstraint_OnboardingPlansStatus verifies that inserting an
// onboarding plan with an invalid status is rejected.
func TestSchema_CheckConstraint_OnboardingPlansStatus(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_opp1', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO onboarding_plans (id, person_id, status, created_at)
		VALUES ('chk_op1', 'chk_opp1', 'pending', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting an onboarding plan with status='pending' should fail")
}

// TestSchema_CheckConstraint_OnboardingMilestonesStatus verifies that
// inserting an onboarding milestone with an invalid status is rejected.
func TestSchema_CheckConstraint_OnboardingMilestonesStatus(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_omp1', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO onboarding_plans (id, person_id, status, created_at)
		VALUES ('chk_op2', 'chk_omp1', 'active', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO onboarding_milestones (id, plan_id, title, expected_date, status, sort_order)
		VALUES ('chk_om1', 'chk_op2', 'Milestone', '2024-01-15', 'invalid', 1)`)
	require.Error(t, err, "inserting an onboarding milestone with status='invalid' should fail")
}

// TestSchema_CheckConstraint_AgendaItemsStatus verifies that inserting an
// agenda item with an invalid status is rejected.
func TestSchema_CheckConstraint_AgendaItemsStatus(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('chk_aip4', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO agenda_items (id, person_id, content, status, created_at, updated_at)
		VALUES ('chk_agi1', 'chk_aip4', 'Discuss X', 'invalid', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "inserting an agenda item with status='invalid' should fail")
}

// TestSchema_TriggerEnforceSingleSelf verifies that only one person with
// relationship='self' may exist at a time.
func TestSchema_TriggerEnforceSingleSelf(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('self1', 'Me', 'self', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err, "first self insert should succeed")

	_, err = conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('self2', 'Also Me', 'self', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "second self insert should be rejected by trigger")
}

// TestSchema_TriggerEnforceSingleSelfUpdate verifies that updating a person's
// relationship to 'self' when a self already exists is rejected.
func TestSchema_TriggerEnforceSingleSelfUpdate(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('self_u1', 'Me', 'self', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('self_u2', 'Bob', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`UPDATE persons SET relationship = 'self' WHERE id = 'self_u2'`)
	require.Error(t, err, "updating relationship to self when one already exists should fail")
}

// TestSchema_TriggerEnforceSingleManager verifies that only one person with
// relationship='manager' may exist at a time.
func TestSchema_TriggerEnforceSingleManager(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('mgr1', 'Boss', 'manager', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err, "first manager insert should succeed")

	_, err = conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('mgr2', 'Also Boss', 'manager', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.Error(t, err, "second manager insert should be rejected by trigger")
}

// TestSchema_TriggerEnforceSingleManagerUpdate verifies that updating a
// person's relationship to 'manager' when one already exists is rejected.
func TestSchema_TriggerEnforceSingleManagerUpdate(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('mgr_u1', 'Boss', 'manager', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('mgr_u2', 'Alice', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`UPDATE persons SET relationship = 'manager' WHERE id = 'mgr_u2'`)
	require.Error(t, err, "updating relationship to manager when one already exists should fail")
}

// TestSchema_TriggerMeetingRecordDeleteNullsSourceID verifies that deleting a
// meeting record sets action_items.source_id to NULL for linked action items.
func TestSchema_TriggerMeetingRecordDeleteNullsSourceID(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO persons (id, name, relationship, status, created_at, updated_at)
		VALUES ('mr_p1', 'Test', 'report', 'active', '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO meeting_records
		(id, person_id, template_name, template_snapshot, meeting_date, created_at, updated_at)
		VALUES ('mr_del1', 'mr_p1', 'default', '[]', '2024-01-15', '2024-01-15T10:00:00Z', '2024-01-15T10:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`INSERT INTO action_items
		(id, person_id, description, owner_kind, status, source_type, source_id, created_at, updated_at)
		VALUES ('mr_ai1', 'mr_p1', 'Follow up', 'manager', 'open', 'meeting', 'mr_del1',
		        '2024-01-15T10:00:00Z', '2024-01-15T10:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM meeting_records WHERE id = 'mr_del1'`)
	require.NoError(t, err)

	var sourceID *string
	row := conn.QueryRow(`SELECT source_id FROM action_items WHERE id = 'mr_ai1'`)
	require.NoError(t, row.Scan(&sourceID))
	assert.Nil(t, sourceID, "action_items.source_id should be NULL after meeting_record delete")
}

// TestSchema_FTS5TableExists verifies that the notes_fts virtual table exists.
func TestSchema_FTS5TableExists(t *testing.T) {
	conn := testutil.NewTestDB(t)

	var name string
	row := conn.QueryRow(
		"SELECT name FROM sqlite_master WHERE type='table' AND name='notes_fts'",
	)
	err := row.Scan(&name)
	require.NoError(t, err, "notes_fts virtual table should exist")
	assert.Equal(t, "notes_fts", name)
}

// TestSchema_FTS5SyncOnInsert verifies that inserting a note populates notes_fts.
func TestSchema_FTS5SyncOnInsert(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO notes (id, content, visibility, created_at, updated_at)
		VALUES ('fts_n1', 'hello world unique phrase', 'private',
		        '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM notes_fts WHERE notes_fts MATCH 'unique'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 1, count, "notes_fts should contain the inserted note")
}

// TestSchema_FTS5SyncOnUpdate verifies that updating a note's content updates
// the notes_fts index.
func TestSchema_FTS5SyncOnUpdate(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO notes (id, content, visibility, created_at, updated_at)
		VALUES ('fts_n2', 'original content', 'private',
		        '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`UPDATE notes SET content = 'updated searchable content' WHERE id = 'fts_n2'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM notes_fts WHERE notes_fts MATCH 'searchable'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 1, count, "notes_fts should reflect updated content")

	row = conn.QueryRow(`SELECT COUNT(*) FROM notes_fts WHERE notes_fts MATCH 'original'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "notes_fts should not contain old content after update")
}

// TestSchema_FTS5SyncOnDelete verifies that deleting a note removes it from
// the notes_fts index.
func TestSchema_FTS5SyncOnDelete(t *testing.T) {
	conn := testutil.NewTestDB(t)

	_, err := conn.Exec(`INSERT INTO notes (id, content, visibility, created_at, updated_at)
		VALUES ('fts_n3', 'deletable content phrase', 'private',
		        '2024-01-01T00:00:00Z', '2024-01-01T00:00:00Z')`)
	require.NoError(t, err)

	_, err = conn.Exec(`DELETE FROM notes WHERE id = 'fts_n3'`)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow(`SELECT COUNT(*) FROM notes_fts WHERE notes_fts MATCH 'deletable'`)
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 0, count, "notes_fts should not contain deleted note")
}

// TestSchema_BothMigrationsApplyCleanly verifies that both 001 and 002
// migrations apply cleanly in sequence on a fresh database.
func TestSchema_BothMigrationsApplyCleanly(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NotNil(t, conn)

	// Verify schema_migrations has both entries.
	rows, err := conn.Query("SELECT version FROM schema_migrations ORDER BY version")
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	var versions []string
	for rows.Next() {
		var v string
		require.NoError(t, rows.Scan(&v))
		versions = append(versions, v)
	}
	require.NoError(t, rows.Err())

	assert.Contains(t, versions, "001_initial.sql")
	assert.Contains(t, versions, "002_constraints.sql")
}
