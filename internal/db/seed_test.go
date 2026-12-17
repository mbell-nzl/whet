package db_test

import (
	"database/sql"
	"testing"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// queryCount is a helper that runs a COUNT query and returns the result.
func queryCount(t *testing.T, conn *sql.DB, query string, args ...any) int {
	t.Helper()
	var count int
	row := conn.QueryRow(query, args...)
	require.NoError(t, row.Scan(&count))
	return count
}

// TestSeed_MeetingTemplates verifies all 5 built-in meeting templates are inserted.
func TestSeed_MeetingTemplates(t *testing.T) {
	conn := testutil.NewTestDB(t)

	require.NoError(t, db.Seed(conn))

	tests := []struct {
		name         string
		sectionCount int
	}{
		{"default", 5},
		{"career", 7},
		{"first-1:1", 8},
		{"performance", 6},
		{"upward", 7},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Template exists with is_builtin = 1
			var isBuiltin int
			var tmplID string
			row := conn.QueryRow(
				"SELECT id, is_builtin FROM meeting_templates WHERE name = ?",
				tc.name,
			)
			require.NoError(t, row.Scan(&tmplID, &isBuiltin), "template %q should exist", tc.name)
			assert.Equal(t, 1, isBuiltin, "template %q should be builtin", tc.name)

			// Correct number of sections
			count := queryCount(t, conn,
				"SELECT COUNT(*) FROM meeting_template_sections WHERE template_id = ?",
				tmplID,
			)
			assert.Equal(t, tc.sectionCount, count, "template %q section count", tc.name)
		})
	}
}

// TestSeed_MeetingTemplateSortOrder verifies sections have correct 1-based sort_order.
func TestSeed_MeetingTemplateSortOrder(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	templateNames := []string{"default", "career", "first-1:1", "performance", "upward"}

	for _, name := range templateNames {
		t.Run(name, func(t *testing.T) {
			rows, err := conn.Query(`
				SELECT mts.sort_order
				FROM meeting_template_sections mts
				JOIN meeting_templates mt ON mt.id = mts.template_id
				WHERE mt.name = ?
				ORDER BY mts.sort_order
			`, name)
			require.NoError(t, err)
			defer func() { _ = rows.Close() }()

			expected := 1
			for rows.Next() {
				var order int
				require.NoError(t, rows.Scan(&order))
				assert.Equal(t, expected, order, "template %q sort_order", name)
				expected++
			}
			require.NoError(t, rows.Err())
			assert.Greater(t, expected, 1, "template %q should have sections", name)
		})
	}
}

// TestSeed_DefaultTemplateSections verifies the exact section names for the default template.
func TestSeed_DefaultTemplateSections(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	rows, err := conn.Query(`
		SELECT mts.name FROM meeting_template_sections mts
		JOIN meeting_templates mt ON mt.id = mts.template_id
		WHERE mt.name = 'default'
		ORDER BY mts.sort_order
	`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	var sections []string
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		sections = append(sections, name)
	}
	require.NoError(t, rows.Err())

	expected := []string{
		"Catch-up / Personal",
		"Their Topics",
		"My Topics",
		"Growth & Development",
		"Action Items",
	}
	assert.Equal(t, expected, sections)
}

// TestSeed_CareerTemplateSections verifies the career template sections.
func TestSeed_CareerTemplateSections(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	rows, err := conn.Query(`
		SELECT mts.name FROM meeting_template_sections mts
		JOIN meeting_templates mt ON mt.id = mts.template_id
		WHERE mt.name = 'career'
		ORDER BY mts.sort_order
	`)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	var sections []string
	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		sections = append(sections, name)
	}
	require.NoError(t, rows.Err())

	expected := []string{
		"Career Aspirations Check-in",
		"Goal \u2014 What do you want to achieve?",
		"Reality \u2014 Where are you now?",
		"Options \u2014 What could you do?",
		"Will \u2014 What will you commit to?",
		"Growth Dimensions Review",
		"Action Items & Commitments",
	}
	assert.Equal(t, expected, sections)
}

// TestSeed_CareerGROWDescriptions verifies GROW sections have question prompts in their descriptions.
func TestSeed_CareerGROWDescriptions(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	tests := []struct {
		sectionName  string
		expectInDesc string
	}{
		{"Goal \u2014 What do you want to achieve?", "What do you want to achieve?"},
		{"Reality \u2014 Where are you now?", "Where are you now in relation to this goal?"},
		{"Options \u2014 What could you do?", "What could you do?"},
		{"Will \u2014 What will you commit to?", "What will you commit to doing?"},
	}

	for _, tc := range tests {
		t.Run(tc.sectionName, func(t *testing.T) {
			var description sql.NullString
			row := conn.QueryRow(`
				SELECT mts.description
				FROM meeting_template_sections mts
				JOIN meeting_templates mt ON mt.id = mts.template_id
				WHERE mt.name = 'career' AND mts.name = ?
			`, tc.sectionName)
			require.NoError(t, row.Scan(&description))
			assert.True(t, description.Valid, "description should not be null")
			assert.Contains(t, description.String, tc.expectInDesc)
		})
	}
}

// TestSeed_GrowthDimensions verifies all 5 default growth dimensions are inserted.
func TestSeed_GrowthDimensions(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	expected := []string{
		"Technical Depth",
		"Communication",
		"Ownership & Delivery",
		"Collaboration",
		"Leadership & Influence",
	}

	for i, name := range expected {
		t.Run(name, func(t *testing.T) {
			var dimID string
			var scaleMin, scaleMax, sortOrder int
			row := conn.QueryRow(
				"SELECT id, scale_min, scale_max, sort_order FROM growth_dimensions WHERE name = ?",
				name,
			)
			require.NoError(t, row.Scan(&dimID, &scaleMin, &scaleMax, &sortOrder), "dimension %q should exist", name)
			assert.Equal(t, 1, scaleMin)
			assert.Equal(t, 5, scaleMax)
			assert.Equal(t, i+1, sortOrder)

			// Verify 5 labels
			count := queryCount(t, conn,
				"SELECT COUNT(*) FROM growth_dimension_labels WHERE dimension_id = ?",
				dimID,
			)
			assert.Equal(t, 5, count, "dimension %q label count", name)
		})
	}
}

// TestSeed_GrowthDimensionLabels verifies the label text for each level.
func TestSeed_GrowthDimensionLabels(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	expectedLabels := map[int]string{
		1: "Developing",
		2: "Building",
		3: "Proficient",
		4: "Advanced",
		5: "Leading",
	}

	// Use Technical Depth as representative
	var dimID string
	row := conn.QueryRow("SELECT id FROM growth_dimensions WHERE name = 'Technical Depth'")
	require.NoError(t, row.Scan(&dimID))

	rows, err := conn.Query(
		"SELECT level, label FROM growth_dimension_labels WHERE dimension_id = ? ORDER BY level",
		dimID,
	)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var level int
		var label string
		require.NoError(t, rows.Scan(&level, &label))
		assert.Equal(t, expectedLabels[level], label, "level %d label", level)
	}
	require.NoError(t, rows.Err())
}

// TestSeed_OnboardingTemplates verifies both onboarding templates are inserted.
func TestSeed_OnboardingTemplates(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	templates := []string{"new-grad", "experienced-hire"}
	for _, name := range templates {
		t.Run(name, func(t *testing.T) {
			var tmplID string
			row := conn.QueryRow(
				"SELECT id FROM onboarding_templates WHERE name = ?", name,
			)
			require.NoError(t, row.Scan(&tmplID), "template %q should exist", name)

			// Each template should have 12 milestones
			count := queryCount(t, conn,
				"SELECT COUNT(*) FROM onboarding_template_milestones WHERE template_id = ?",
				tmplID,
			)
			assert.Equal(t, 12, count, "template %q milestone count", name)
		})
	}
}

// TestSeed_OnboardingMilestoneSortOrder verifies milestones have correct 1-based sort_order.
func TestSeed_OnboardingMilestoneSortOrder(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	templates := []string{"new-grad", "experienced-hire"}
	for _, name := range templates {
		t.Run(name, func(t *testing.T) {
			rows, err := conn.Query(`
				SELECT sort_order
				FROM onboarding_template_milestones otm
				JOIN onboarding_templates ot ON ot.id = otm.template_id
				WHERE ot.name = ?
				ORDER BY sort_order
			`, name)
			require.NoError(t, err)
			defer func() { _ = rows.Close() }()

			expected := 1
			for rows.Next() {
				var order int
				require.NoError(t, rows.Scan(&order))
				assert.Equal(t, expected, order)
				expected++
			}
			require.NoError(t, rows.Err())
			assert.Equal(t, 13, expected, "template %q should have 12 milestones", name)
		})
	}
}

// TestSeed_OnboardingMilestoneCategoryAndDays verifies milestone categories and days.
func TestSeed_OnboardingMilestoneCategoryAndDays(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))

	type milestoneCheck struct {
		title    string
		category string
		days     int
	}

	expected := []milestoneCheck{
		{"Meet all immediate team members", "Relationships", 5},
		{"Development environment fully set up", "Technical", 5},
		{"Complete first code review", "Technical", 10},
		{"Understand team's current sprint/priorities", "Process", 7},
		{"Meet key cross-functional stakeholders", "Relationships", 14},
		{"First small contribution merged", "Technical", 14},
		{"Understand deployment pipeline and on-call", "Process", 21},
		{"Present work to team (demo or tech talk)", "Technical", 30},
		{"Independently deliver a medium-scoped task", "Technical", 45},
		{"Own a feature or workstream end-to-end", "Technical", 60},
		{"Contribute to roadmap or technical planning", "Process", 75},
		{"Comfortable operating independently in role", "Technical", 90},
	}

	// Verify against new-grad template (both templates have same milestones)
	var tmplID string
	row := conn.QueryRow("SELECT id FROM onboarding_templates WHERE name = 'new-grad'")
	require.NoError(t, row.Scan(&tmplID))

	for _, check := range expected {
		t.Run(check.title, func(t *testing.T) {
			var category sql.NullString
			var days int
			row := conn.QueryRow(`
				SELECT category, days_from_start
				FROM onboarding_template_milestones
				WHERE template_id = ? AND title = ?
			`, tmplID, check.title)
			require.NoError(t, row.Scan(&category, &days))
			assert.True(t, category.Valid)
			assert.Equal(t, check.category, category.String)
			assert.Equal(t, check.days, days)
		})
	}
}

// TestSeed_Idempotent verifies that calling Seed twice does not create duplicates or error.
func TestSeed_Idempotent(t *testing.T) {
	conn := testutil.NewTestDB(t)

	require.NoError(t, db.Seed(conn))
	require.NoError(t, db.Seed(conn), "second Seed call should not error")

	// Counts should remain the same
	assert.Equal(t, 5, queryCount(t, conn, "SELECT COUNT(*) FROM meeting_templates"))
	assert.Equal(t, 5, queryCount(t, conn, "SELECT COUNT(*) FROM growth_dimensions"))
	assert.Equal(t, 2, queryCount(t, conn, "SELECT COUNT(*) FROM onboarding_templates"))
}

// TestSeedMeetingTemplates_Direct exercises SeedMeetingTemplates as a public function.
func TestSeedMeetingTemplates_Direct(t *testing.T) {
	conn := testutil.NewTestDB(t)

	require.NoError(t, db.SeedMeetingTemplates(conn))

	count := queryCount(t, conn, "SELECT COUNT(*) FROM meeting_templates")
	assert.Equal(t, 5, count)
}

// TestSeedGrowthDimensions_Direct exercises SeedGrowthDimensions as a public function.
func TestSeedGrowthDimensions_Direct(t *testing.T) {
	conn := testutil.NewTestDB(t)

	require.NoError(t, db.SeedGrowthDimensions(conn))

	count := queryCount(t, conn, "SELECT COUNT(*) FROM growth_dimensions")
	assert.Equal(t, 5, count)
}

// TestSeedOnboardingTemplates_Direct exercises SeedOnboardingTemplates as a public function.
func TestSeedOnboardingTemplates_Direct(t *testing.T) {
	conn := testutil.NewTestDB(t)

	require.NoError(t, db.SeedOnboardingTemplates(conn))

	count := queryCount(t, conn, "SELECT COUNT(*) FROM onboarding_templates")
	assert.Equal(t, 2, count)
}

// openAndClose opens a test DB then immediately closes it, returning the closed connection.
func openAndClose(t *testing.T) *sql.DB {
	t.Helper()
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	require.NoError(t, conn.Close())
	return conn
}

// TestSeed_ClosedDB verifies Seed returns an error when the database is closed.
func TestSeed_ClosedDB(t *testing.T) {
	conn := openAndClose(t)

	err := db.Seed(conn)
	assert.Error(t, err, "Seed on closed DB should return error")
}

// TestSeedMeetingTemplates_ClosedDB verifies SeedMeetingTemplates errors on closed DB.
func TestSeedMeetingTemplates_ClosedDB(t *testing.T) {
	conn := openAndClose(t)

	err := db.SeedMeetingTemplates(conn)
	assert.Error(t, err)
}

// TestSeedGrowthDimensions_ClosedDB verifies SeedGrowthDimensions errors on closed DB.
func TestSeedGrowthDimensions_ClosedDB(t *testing.T) {
	conn := openAndClose(t)

	err := db.SeedGrowthDimensions(conn)
	assert.Error(t, err)
}

// TestSeedOnboardingTemplates_ClosedDB verifies SeedOnboardingTemplates errors on closed DB.
func TestSeedOnboardingTemplates_ClosedDB(t *testing.T) {
	conn := openAndClose(t)

	err := db.SeedOnboardingTemplates(conn)
	assert.Error(t, err)
}
