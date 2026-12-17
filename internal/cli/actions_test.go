package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActionsCLI_AddAndStatusJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Sam Torres"))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"actions", "add", "alex",
		"--description", "Send promotion rubric",
		"--owner-kind", "report",
		"--owner-person", "sam",
		"--due", "2099-04-03",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	assert.Equal(t, "Alex Chen", created["person_name"])
	assert.Equal(t, "Send promotion rubric", created["description"])
	assert.Equal(t, "report", created["owner_kind"])
	assert.Equal(t, "Sam Torres", created["owner_person_name"])
	assert.Equal(t, "open", created["status"])
	assert.Equal(t, "standalone", created["source_type"])

	actionID, ok := created["id"].(string)
	require.True(t, ok)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"--json",
		"actions", "status", actionID,
		"--status", "completed",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var updated map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &updated))
	assert.Equal(t, "completed", updated["status"])
	assert.NotEmpty(t, updated["completed_at"])
}

func TestActionsCLI_ViewSupportsShortAndFullIDsAndPreservesJSONShape(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Sam Torres"))

	longDescription := strings.Join([]string{
		"Send the architecture doc links covering the auth subsystem,",
		"the event bus, and the ingest pipeline before the design session.",
	}, " ")
	addedJSON, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"actions", "add", "alex",
		"--description", longDescription,
		"--owner-kind", "report",
		"--owner-person", "sam",
		"--due", time.Now().AddDate(0, 0, 1).Format("2006-01-02"),
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(addedJSON), &created))
	actionID := created["id"].(string)
	shortID := actionID[:8]

	stdoutShort, stderr, err := runRootCmdWithOutput(dir, "actions", "view", shortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	require.Contains(t, stdoutShort, display.PadRight("ID:", 12)+" "+actionID)
	require.Contains(t, stdoutShort, display.PadRight("Person:", 12)+" Alex Chen")
	require.Contains(t, stdoutShort, display.PadRight("Description:", 12)+" "+longDescription)
	require.Contains(t, stdoutShort, display.PadRight("Status:", 12)+" open")
	expectedDueDate := time.Now().AddDate(0, 0, 1).Format("02 Jan 2006") + "  (tomorrow)"
	require.Contains(t, stdoutShort, display.PadRight("Due date:", 12)+" "+expectedDueDate)
	require.Contains(t, stdoutShort, display.PadRight("Source:", 12)+" standalone")
	require.Contains(t, stdoutShort, display.PadRight("Owner:", 12)+" report | Sam Torres")
	require.Contains(t, stdoutShort, display.PadRight("Created:", 12))
	require.Contains(t, stdoutShort, display.PadRight("Updated:", 12))

	stdoutFull, stderr, err := runRootCmdWithOutput(dir, "actions", "view", actionID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, stdoutShort, stdoutFull)
	assert.Contains(t, stdoutFull, actionID)
	assert.NotContains(t, stdoutFull, "["+shortID+"]")

	viewJSON, stderr, err := runRootCmdWithOutput(dir, "--json", "actions", "view", shortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var viewed map[string]any
	require.NoError(t, json.Unmarshal([]byte(viewJSON), &viewed))
	assert.Equal(t, created["id"], viewed["id"])
	assert.Equal(t, created["person_id"], viewed["person_id"])
	assert.Equal(t, created["person_name"], viewed["person_name"])
	assert.Equal(t, created["description"], viewed["description"])
	assert.Equal(t, created["owner_kind"], viewed["owner_kind"])
	assert.Equal(t, created["owner_person_name"], viewed["owner_person_name"])
	assert.Equal(t, created["due_date"], viewed["due_date"])
	assert.Equal(t, "due-soon", viewed["urgency"])
	assert.Equal(t, jsonKeys(created), jsonKeys(viewed))
}

func TestActionsAndGoalsCLI_NonUTCDueDatesUseLocalCalendar(t *testing.T) {
	runWithCLILocalClockLocation(t, "Pacific/Auckland", func() {
		dir := initPersonDataDir(t)
		writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
		require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
		dueTime := time.Now().AddDate(0, 0, -2)
		dueDate := dueTime.Format("2006-01-02")

		actionJSON, stderr, err := runRootCmdWithOutput(
			dir,
			"--json",
			"actions", "add", "alex",
			"--description", "Prepare overdue review",
			"--due", dueDate,
		)
		require.NoError(t, err)
		assert.Empty(t, stderr)

		var action map[string]any
		require.NoError(t, json.Unmarshal([]byte(actionJSON), &action))
		actionOut, stderr, err := runRootCmdWithOutput(dir, "actions", "view", action["id"].(string)[:8])
		require.NoError(t, err)
		assert.Empty(t, stderr)
		assert.Contains(t, actionOut, "Due date:    "+dueTime.Format("02 Jan 2006")+"  (2 days overdue)")

		goalJSON, stderr, err := runRootCmdWithOutput(
			dir,
			"--json",
			"goal", "add", "alex",
			"--title", "Close overdue goal",
			"--due", dueDate,
		)
		require.NoError(t, err)
		assert.Empty(t, stderr)

		goalID := decodeGoalID(t, goalJSON)
		goalOut, stderr, err := runRootCmdWithOutput(dir, "goal", "view", goalID[:8])
		require.NoError(t, err)
		assert.Empty(t, stderr)
		assert.Contains(t, goalOut, "Due date:    "+dueTime.Format("02 Jan 2006")+" [2 days ago]")
	})
}

func TestActionsCLI_ViewReportsLookupErrors(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Sam Torres"))

	conn, err := db.Open(filepath.Join(dir, "whet.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = conn.Close()
	})
	peopleRepo := db.NewPersonRepository(conn)
	people, err := peopleRepo.ListPersons(context.Background(), true)
	require.NoError(t, err)
	alexID := personIDByName(t, people, "Alex Chen")
	samID := personIDByName(t, people, "Sam Torres")
	repo := db.NewActionRepository(conn)
	now := time.Now().UTC()
	require.NoError(t, repo.InsertAction(context.Background(), &db.ActionItem{
		ID:          "550e8400-e29b-41d4-a716-446655440004",
		PersonID:    alexID,
		PersonName:  "Alex Chen",
		Description: "Send the architecture doc links",
		OwnerKind:   "manager",
		Status:      "open",
		CreatedAt:   now,
		UpdatedAt:   now,
	}))
	require.NoError(t, repo.InsertAction(context.Background(), &db.ActionItem{
		ID:          "550e8400-e29b-41d4-a716-446655440005",
		PersonID:    samID,
		PersonName:  "Sam Torres",
		Description: "Review the packet",
		OwnerKind:   "manager",
		Status:      "open",
		CreatedAt:   now,
		UpdatedAt:   now,
	}))
	require.NoError(t, repo.InsertAction(context.Background(), &db.ActionItem{
		ID:          "a50e8400-e29b-41d4-a716-446655440006",
		PersonID:    alexID,
		PersonName:  "Alex Chen",
		Description: "Unique short prefix",
		OwnerKind:   "manager",
		Status:      "open",
		CreatedAt:   now,
		UpdatedAt:   now,
	}))

	stdout, stderr, err := runRootCmdWithOutput(dir, "actions", "view", "a")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Unique short prefix")

	_, stderr, err = runRootCmdWithOutput(dir, "actions", "view", "deadbeef")
	require.Error(t, err)
	assert.Contains(t, stderr, "was not found")

	_, stderr, err = runRootCmdWithOutput(dir, "actions", "view", "550e84")
	require.Error(t, err)
	assert.Contains(t, stderr, "is ambiguous")
	assert.Contains(t, stderr, "Alex Chen")
	assert.Contains(t, stderr, "Sam Torres")
	assert.Contains(t, stderr, "Send the architecture doc links")
	assert.Contains(t, stderr, "Review the packet")
}

func TestActionsCLI_ViewRenderPaths(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})

	overdue := formatActionViewBlockTest(renderer, &db.ActionItem{
		ID:          "a1b2c3d4-1111-2222-3333-444455556666",
		PersonName:  "Alex Chen",
		Description: "Follow up on packet",
		Status:      "open",
		DueDate:     "2026-04-07",
		OwnerKind:   "manager",
		CreatedAt:   now,
		UpdatedAt:   now,
	}, core.ActionUrgencyOverdue, now)
	dueSoon := formatActionViewBlockTest(renderer, &db.ActionItem{
		ID:          "b2c3d4e5-1111-2222-3333-444455556666",
		PersonName:  "Alex Chen",
		Description: "Review onboarding goals",
		Status:      "open",
		DueDate:     "2026-04-11",
		SourceType:  "meeting",
		OwnerKind:   "self",
		CreatedAt:   now,
		UpdatedAt:   now,
	}, core.ActionUrgencyDueSoon, now)
	noDueDate := formatActionViewBlockTest(renderer, &db.ActionItem{
		ID:          "c3d4e5f6-1111-2222-3333-444455556666",
		PersonName:  "Alex Chen",
		Description: "Book offsite venue",
		Status:      "open",
		OwnerKind:   "self",
		CreatedAt:   now,
		UpdatedAt:   now,
	}, core.ActionUrgencyNoDueDate, now)

	overduePlain := stripANSI(overdue)
	dueSoonPlain := stripANSI(dueSoon)
	noDueDatePlain := stripANSI(noDueDate)

	assert.Contains(t, overduePlain, display.PadRight("Due date:", 12)+" 07 Apr 2026  (3 days overdue)")
	assert.Contains(t, dueSoonPlain, display.PadRight("Due date:", 12)+" 11 Apr 2026  (tomorrow)")
	assert.Contains(t, noDueDatePlain, display.PadRight("Status:", 12)+" open")
	assert.NotContains(t, noDueDatePlain, "Due date:")
	assert.Contains(t, overdue, renderer.ColorCode("overdue"))
	assert.Contains(t, dueSoon, renderer.ColorCode("approaching"))
	assert.NotContains(t, noDueDate, renderer.ColorCode("overdue"))
	assert.NotContains(t, noDueDate, renderer.ColorCode("approaching"))
}

func TestActionsCLI_ListSupportsUrgencyGroupingByPersonAndSelf(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Sam Torres"))

	overdue := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	dueSoon := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Follow up on packet",
		"--due", overdue,
	))
	meetingJSON, _, err := runRootCmdWithOutput(dir,
		"--json",
		"meet", "create", "alex",
		"--date", time.Now().Format("2006-01-02"),
	)
	require.NoError(t, err)
	var meeting map[string]any
	require.NoError(t, json.Unmarshal([]byte(meetingJSON), &meeting))
	meetingID, ok := meeting["id"].(string)
	require.True(t, ok)

	require.NoError(t, runRootCmd(dir,
		"meet", "action", meetingID[:8],
		"--description", "Review onboarding goals",
		"--due", dueSoon,
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "self",
		"--description", "Book offsite venue",
		"--owner-kind", "self",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "actions")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "OVERDUE")
	assert.Contains(t, stdout, "DUE SOON")
	assert.Contains(t, stdout, "NO DUE DATE")
	standaloneColumn := sourceTagColumn(t, findLineContaining(t, stdout, "Follow up on packet"), "[standalone]")
	meetingColumn := sourceTagColumn(t, findLineContaining(t, stdout, "Review onboarding goals"), "[meeting]")
	selfColumn := sourceTagColumn(t, findLineContaining(t, stdout, "Book offsite venue"), "[standalone]")
	assert.Equal(t, standaloneColumn, meetingColumn)
	assert.Equal(t, standaloneColumn, selfColumn)
	assertLineMatches(
		t,
		stdout,
		"Follow up on packet",
		`Follow up on packet\s+\[[[:xdigit:]]{8}\]\s+Alex Chen\s+2 days\s+\[standalone\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Review onboarding goals",
		`Review onboarding goals\s+\[[[:xdigit:]]{8}\]\s+Alex Chen\s+tomorrow\s+\[meeting\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Book offsite venue",
		`Book offsite venue\s+\[[[:xdigit:]]{8}\]\s+Test User\s+\[standalone\]\s*$`,
	)
	assert.Contains(t, stdout, "1 overdue")
	assert.Contains(t, stdout, "1 due soon")
	assert.Contains(t, stdout, "1 no due date")
	assert.Contains(t, stdout, "3 total open")

	stdout, stderr, err = runRootCmdWithOutput(dir, "actions", "--by-person")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Alex Chen")
	assert.Contains(t, stdout, "Test User")
	standaloneColumn = sourceTagColumn(t, findLineContaining(t, stdout, "Follow up on packet"), "[standalone]")
	meetingColumn = sourceTagColumn(t, findLineContaining(t, stdout, "Review onboarding goals"), "[meeting]")
	selfColumn = sourceTagColumn(t, findLineContaining(t, stdout, "Book offsite venue"), "[standalone]")
	assert.Equal(t, standaloneColumn, meetingColumn)
	assert.Equal(t, standaloneColumn, selfColumn)
	assertLineMatches(
		t,
		stdout,
		"Follow up on packet",
		`Follow up on packet\s+\[[[:xdigit:]]{8}\]\s+2 days\s+\[standalone\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Review onboarding goals",
		`Review onboarding goals\s+\[[[:xdigit:]]{8}\]\s+tomorrow\s+\[meeting\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Book offsite venue",
		`Book offsite venue\s+\[[[:xdigit:]]{8}\]\s+\[standalone\]\s*$`,
	)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "actions", "self")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Test User", payload["person_name"])
	actions, ok := payload["actions"].([]any)
	require.True(t, ok)
	require.Len(t, actions, 1)
}

func TestActionsCLI_PersonScopedHumanOutputUsesRetrofitLayout(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Manager follows up",
		"--due", time.Now().AddDate(0, 0, -1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Capture mentoring ideas",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "actions", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Open actions for Alex Chen:")
	assertLineMatches(
		t,
		stdout,
		"Manager follows up",
		`Manager follows up\s+\[[[:xdigit:]]{8}\]\s+1 day\s+\[standalone\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Capture mentoring ideas",
		`Capture mentoring ideas\s+\[[[:xdigit:]]{8}\]\s+\[standalone\]\s*$`,
	)
	assert.NotContains(t, stdout, "Alex Chen    ")
}

func TestActionsCLI_HumanOutputIncludesShortIDAndShortIDStatusStillWorks(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"actions", "add", "alex",
		"--description", "Send promotion rubric",
	)
	require.NoError(t, err)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	actionID := created["id"].(string)
	shortID := actionID[:8]

	stdout, stderr, err := runRootCmdWithOutput(dir, "actions")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "["+shortID+"]")

	stdout, stderr, err = runRootCmdWithOutput(dir, "actions", "status", shortID, "--status", "completed")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Action item completed: \"Send promotion rubric\"\n", stdout)
}

func TestActionsCLI_ASCIIFallback_UsesASCIISymbolsAndNoANSI(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Follow up on packet",
		"--due", time.Now().AddDate(0, 0, -2).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "self",
		"--description", "Book offsite venue",
		"--owner-kind", "self",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "actions")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assertLineMatches(
		t,
		stdout,
		"Follow up on packet",
		`^\[!!\] Follow up on packet\s+\[[[:xdigit:]]{8}\]\s+Alex Chen\s+2 days\s+\[standalone\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Book offsite venue",
		`^\[-\] Book offsite venue\s+\[[[:xdigit:]]{8}\]\s+Test User\s+\[standalone\]\s*$`,
	)
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestFormatActionLine_LongPersonNamesClipWithoutShiftingLaterColumns(t *testing.T) {
	t.Parallel()

	renderer := display.NewRenderer(config.Config{
		Color:      false,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)

	shortLine := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "a1b2c3d4-1111-2222-3333-444455556666",
			Description: "Follow up on packet",
			PersonName:  "Alex Chen",
			DueDate:     "2026-04-08",
			SourceType:  "standalone",
		}),
		Urgency: core.ActionUrgencyOverdue,
	}, true, renderer, now)
	longLine := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "b2c3d4e5-1111-2222-3333-444455556666",
			Description: "Review onboarding goals",
			PersonName:  "Alexandria Catherine",
			DueDate:     "2026-04-08",
			SourceType:  "standalone",
		}),
		Urgency: core.ActionUrgencyOverdue,
	}, true, renderer, now)

	assert.Contains(t, longLine, "Alexandria Cat…")
	assert.NotContains(t, longLine, "Alexandria Catherine")
	shortDueColumn := len([]rune(shortLine[:strings.Index(shortLine, "2 days")]))
	longDueColumn := len([]rune(longLine[:strings.Index(longLine, "2 days")]))
	assert.Equal(t, shortDueColumn, longDueColumn)
	shortSourceColumn := len([]rune(shortLine[:strings.Index(shortLine, "[standalone]")]))
	longSourceColumn := len([]rune(longLine[:strings.Index(longLine, "[standalone]")]))
	assert.Equal(t, shortSourceColumn, longSourceColumn)
}

func TestFormatActionLine_ColorOutput_WrapsWholeUrgentRowAndPreservesColumns(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)

	standalone := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "a1b2c3d4-1111-2222-3333-444455556666",
			Description: "Follow up on packet",
			PersonName:  "Alex Chen",
			DueDate:     "2026-04-08",
			SourceType:  "standalone",
		}),
		Urgency: core.ActionUrgencyOverdue,
	}, true, renderer, now)
	meeting := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "b2c3d4e5-1111-2222-3333-444455556666",
			Description: "Review onboarding goals",
			PersonName:  "Alex Chen",
			DueDate:     "2026-04-11",
			SourceType:  "meeting",
		}),
		Urgency: core.ActionUrgencyDueSoon,
	}, true, renderer, now)

	assert.True(t, strings.HasPrefix(standalone, renderer.ColorCode("overdue")))
	assert.True(t, strings.HasPrefix(meeting, renderer.ColorCode("approaching")))

	standalonePlain := stripANSI(standalone)
	meetingPlain := stripANSI(meeting)
	standaloneColumn := sourceTagColumn(t, standalonePlain, "[standalone]")
	meetingColumn := sourceTagColumn(t, meetingPlain, "[meeting]")
	assert.Equal(t, standaloneColumn, meetingColumn)
	assert.Equal(t, len(standalonePlain), len(meetingPlain))
	assert.Regexp(
		t,
		regexp.MustCompile(`Follow up on packet\s+\[a1b2c3d4\]\s+Alex Chen\s+2 days\s+\[standalone\]$`),
		standalonePlain,
	)
	assert.True(
		t,
		strings.HasSuffix(meetingPlain, "[meeting]   "),
		"expected preserved source-column padding: %q",
		meetingPlain,
	)
}

func TestFormatActionLine_ColorOff_PreservesTaggedSourceColumnAndTrimsUntaggedRows(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      false,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)

	standalone := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "a1b2c3d4-1111-2222-3333-444455556666",
			Description: "Follow up on packet",
			PersonName:  "Alex Chen",
			DueDate:     "2026-04-08",
			SourceType:  "standalone",
		}),
		Urgency: core.ActionUrgencyOverdue,
	}, true, renderer, now)
	meeting := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "b2c3d4e5-1111-2222-3333-444455556666",
			Description: "Review onboarding goals",
			PersonName:  "Alex Chen",
			DueDate:     "2026-04-11",
			SourceType:  "meeting",
		}),
		Urgency: core.ActionUrgencyDueSoon,
	}, true, renderer, now)
	untagged := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "c3d4e5f6-1111-2222-3333-444455556666",
			Description: "Book offsite venue",
			PersonName:  "Alex Chen",
		}),
		Urgency: core.ActionUrgencyNoDueDate,
	}, true, renderer, now)

	assert.Equal(t, len(standalone), len(meeting))
	assert.Equal(t, sourceTagColumn(t, standalone, "[standalone]"), sourceTagColumn(t, meeting, "[meeting]"))
	assert.Contains(t, standalone, "[a1b2c3d4]")
	assert.Contains(t, meeting, "[b2c3d4e5]")
	assert.Contains(t, untagged, "[c3d4e5f6]")
	assert.True(
		t,
		strings.HasSuffix(meeting, "[meeting]   "),
		"expected preserved source-column padding: %q",
		meeting,
	)
	assert.Equal(t, strings.TrimRight(untagged, " "), untagged)
}

func TestActionsCLI_EmptyStates_ShowActionableHints(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "actions")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u25cf No open actions. Create one: whet actions add <person> --description ...\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "actions", "--by-person")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u25cf No open actions. Create one: whet actions add <person> --description ...\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "actions", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Open actions for Alex Chen:")
	assert.Contains(
		t,
		stdout,
		"\u25cf No open actions for Alex Chen. Create one: whet actions add \"Alex Chen\" --description ...",
	)
}

func TestActionsCLI_RejectsInvalidOwnerConfiguration(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	_, stderr, err := runRootCmdWithOutput(dir,
		"actions", "add", "alex",
		"--description", "Send rubric",
		"--owner-kind", "report",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "owner person")

	_, stderr, err = runRootCmdWithOutput(dir,
		"actions", "add", "alex",
		"--description", "Send rubric",
		"--owner-kind", "manager",
		"--owner-person", "self",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "owner person")
}

func jsonKeys(value map[string]any) []string {
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func personIDByName(t *testing.T, people []*db.Person, name string) string {
	t.Helper()

	for _, person := range people {
		if person.Name == name {
			return person.ID
		}
	}

	t.Fatalf("person %q not found", name)
	return ""
}

func formatActionViewBlockTest(
	renderer display.Renderer,
	action *db.ActionItem,
	urgency core.ActionUrgency,
	now time.Time,
) string {
	lines := []string{
		formatActionViewLineTest(renderer, "ID:", action.ID),
		formatActionViewLineTest(renderer, "Person:", action.PersonName),
		formatActionViewLineTest(renderer, "Description:", action.Description),
		formatActionViewLineTest(renderer, "Status:", displayActionStatus(action.Status)),
	}
	if action.DueDate != "" {
		dueLine := formatActionViewLineTest(
			renderer,
			"Due date:",
			formatActionViewDueDateTest(action.DueDate, urgency, renderer, now),
		)
		if tintRole := actionUrgencyTintRole(urgency); tintRole != "" {
			dueLine = renderer.Colorize(tintRole, dueLine)
		}
		lines = append(lines, dueLine)
	}
	if action.SourceType != "" {
		lines = append(lines, formatActionViewLineTest(renderer, "Source:", formatActionViewSourceTest(action.SourceType)))
	}
	lines = append(lines, formatActionViewLineTest(renderer, "Owner:", formatActionViewOwnerText(action, renderer)))
	lines = append(lines, formatActionViewLineTest(renderer, "Created:", renderer.FormatDate(action.CreatedAt)))
	lines = append(lines, formatActionViewLineTest(renderer, "Updated:", renderer.FormatDate(action.UpdatedAt)))
	return strings.Join(lines, "\n")
}

func formatActionViewDueDateTest(
	dueDate string,
	urgency core.ActionUrgency,
	renderer display.Renderer,
	now time.Time,
) string {
	parsed, _ := time.Parse("2006-01-02", dueDate)
	return renderer.FormatDate(parsed) + "  (" + formatActionViewRelativeDueDateTest(parsed, urgency, renderer, now) + ")"
}

func formatActionViewRelativeDueDateTest(
	due time.Time,
	urgency core.ActionUrgency,
	renderer display.Renderer,
	now time.Time,
) string {
	switch urgency {
	case core.ActionUrgencyOverdue:
		days := int(now.UTC().Sub(due.UTC()).Hours() / 24)
		if days > 0 && days <= 7 {
			return fmt.Sprintf("%d day%s overdue", days, plural(days))
		}
	case core.ActionUrgencyDueSoon:
		return renderer.RelativeDate(due, now)
	}
	return renderer.FormatDate(due)
}

func formatActionViewSourceTest(sourceType string) string {
	return strings.TrimSpace(displayActionSourceType(strings.TrimSpace(sourceType)))
}

func formatActionViewLineTest(renderer display.Renderer, label string, value string) string {
	return renderer.Colorize("label", display.PadRight(label, 12)) + " " + value
}

func formatActionViewOwnerText(action *db.ActionItem, renderer display.Renderer) string {
	switch action.OwnerKind {
	case "self", "manager":
		return action.OwnerKind
	case "report", "other":
		if action.OwnerPersonName != "" {
			return action.OwnerKind + displaySeparator(renderer) + action.OwnerPersonName
		}
		return action.OwnerKind
	default:
		return action.OwnerKind
	}
}

func findLineContaining(t *testing.T, output string, needle string) string {
	t.Helper()

	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}

	t.Fatalf("line containing %q not found", needle)
	return ""
}

func assertLineMatches(t *testing.T, output, needle, pattern string) {
	t.Helper()

	line := findLineContaining(t, output, needle)
	assert.Regexp(t, regexp.MustCompile(pattern), line)
}

func sourceTagColumn(t *testing.T, line string, tag string) int {
	t.Helper()

	index := strings.Index(line, tag)
	require.NotEqualf(t, -1, index, "tag %q not found in line %q", tag, line)
	return index
}

func stripANSI(value string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(value, "")
}

func initPersonDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	cmd := NewRootCmd()
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, cmd.Execute())

	return dir
}

func runRootCmd(dir string, args ...string) error {
	_, _, err := runRootCmdWithOutput(dir, args...)
	return err
}

func runRootCmdWithOutput(dir string, args ...string) (string, string, error) {
	cmd := NewRootCmd()
	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	cmd.SetOut(outBuf)
	cmd.SetErr(errBuf)
	cmd.SetArgs(append([]string{"--data-dir", dir}, args...))

	err := cmd.Execute()
	return outBuf.String(), errBuf.String(), err
}

func writeStatusConfig(t *testing.T, dir string, body string) {
	t.Helper()
	configPath := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(configPath, []byte(body), 0o600))
}

func runWithCLILocalClockLocation(t *testing.T, name string, fn func()) {
	t.Helper()

	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	t.Setenv("TZ", name)
	priorLocal := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = priorLocal })
	fn()
}
