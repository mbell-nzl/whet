package cli_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrepCLI_ReportSummary_HumanAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	birthdayValue := now.AddDate(0, 0, 3).Format("01-02")

	require.NoError(t, runRootCmd(
		dir,
		"person",
		"add",
		"--name",
		"Alex Chen",
		"--next-meeting",
		now.AddDate(0, 0, 1).Format("2006-01-02"),
	))
	require.NoError(
		t,
		runRootCmd(dir, "context", "add", "alex", "--key", "birthday", "--value", birthdayValue),
	)
	require.NoError(
		t,
		runRootCmd(dir, "context", "add", "alex", "--key", "hobby", "--value", "running"),
	)
	require.NoError(
		t,
		runRootCmd(
			dir,
			"goal",
			"add",
			"alex",
			"--title",
			"Ship roadmap",
			"--due",
			now.AddDate(0, 0, -1).Format("2006-01-02"),
		),
	)

	goalStdout, _, err := runRootCmdWithOutput(dir, "--json", "goal", "list", "alex")
	require.NoError(t, err)
	var goalPayload map[string]any
	require.NoError(t, json.Unmarshal([]byte(goalStdout), &goalPayload))
	goals, ok := goalPayload["goals"].([]any)
	require.True(t, ok)
	goalID := goals[0].(map[string]any)["id"].(string)
	require.NoError(t, runRootCmd(dir, "goal", "status", goalID[:8], "--status", "in-progress"))

	require.NoError(
		t,
		runRootCmd(
			dir,
			"actions",
			"add",
			"alex",
			"--description",
			"Send follow-up recap",
			"--due",
			now.AddDate(0, 0, -2).Format("2006-01-02"),
		),
	)
	require.NoError(t, runRootCmd(dir, "initiative", "add", "--title", "Payments migration", "--person", "alex"))
	require.NoError(t, runRootCmd(dir, "topic", "add", "alex", "Ask about roadmap priorities"))
	require.NoError(t, runRootCmd(dir, "meet", "create", "alex", "--date", "2026-04-01"))

	meetStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "list", "alex")
	require.NoError(t, err)
	var meetings []map[string]any
	require.NoError(t, json.Unmarshal([]byte(meetStdout), &meetings))
	require.Len(t, meetings, 1)
	meetingID := meetings[0]["id"].(string)
	require.NoError(t, runRootCmd(dir, "meet", "summary", meetingID[:8], "--text", "Aligned on roadmap"))
	require.NoError(
		t,
		runRootCmd(
			dir,
			"note",
			"add",
			"--person",
			"alex",
			"--category",
			"feedback",
			"--content",
			"Line one\nLine two\nLine three",
		),
	)
	reportNoteID := firstNoteIDForPerson(t, dir, "alex")

	growthStdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	var dimensions []map[string]any
	require.NoError(t, json.Unmarshal([]byte(growthStdout), &dimensions))
	require.NotEmpty(t, dimensions)
	require.NoError(
		t,
		runRootCmd(
			dir,
			"growth",
			"assess",
			"alex",
			"--dimension",
			dimensions[0]["id"].(string)[:8],
			"--rating",
			"4",
			"--note",
			"Stronger architecture framing",
		),
	)

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	require.NotEmpty(t, lines)
	assert.True(t, strings.HasPrefix(lines[0], "╭"))
	assert.Contains(t, lines[0], "prep: Alex Chen")
	assert.Contains(t, lines[0], "report · next: tomorrow")
	assert.True(t, strings.HasPrefix(lines[len(lines)-1], "╰"))
	assert.Regexp(t, regexp.MustCompile(`LAST MEETING\s+2026-04-01`), stdout)
	assert.Regexp(t, regexp.MustCompile(`RECENT NOTES\s+since 2026-04-01`), stdout)
	assert.Contains(t, stdout, "✗ Send follow-up recap")
	assert.Contains(t, stdout, "✗ Ship roadmap")
	assert.Contains(t, stdout, "Payments migration")
	assert.Contains(t, stdout, "[feedback]")
	assertPrepNoteLine(t, stdout, "feedback", reportNoteID, "private", "Line one")
	assert.Contains(t, stdout, "Line one")
	assert.Contains(t, stdout, "Line two...")
	assert.NotContains(t, stdout, "Line three")
	assert.Contains(t, stdout, "Birthday in 3 days")
	assert.Contains(t, stdout, "Hobby: running")
	assertPrepWrappedContinuationAligned(t, stdout, reportNoteID, "Line one", "Line two...")
	assertPrepSectionOrder(t, stdout,
		"LAST MEETING",
		"OPEN ACTIONS",
		"GOALS",
		"GROWTH DIMENSIONS",
		"RECENT NOTES",
		"INITIATIVES",
		"TOPICS TO RAISE",
		"PERSONAL",
	)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "prep", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "report", payload["relationship"])
	assert.Equal(t, "Alex Chen", payload["person_name"])
	assert.Nil(t, payload["onboarding"])
	require.NotNil(t, payload["birthday_reminder"])
	require.NotNil(t, payload["last_meeting"])
	require.NotNil(t, payload["growth"])
	require.NotNil(t, payload["goals"])
	require.NotNil(t, payload["actions"])
	require.NotNil(t, payload["initiatives"])
	require.NotNil(t, payload["topics"])
	require.NotNil(t, payload["recent_notes"])
}

// TestPrepCLI_RelativeDateFixturesUseLocalClock pins the Task 3.6 regression:
// UTC-seeded date-only fixtures shifted relative labels in non-UTC zones.
func TestPrepCLI_RelativeDateFixturesUseLocalClock(t *testing.T) {
	testCases := []struct {
		zone string
	}{
		{zone: "Pacific/Auckland"},
	}
	for _, tc := range testCases {
		t.Run(tc.zone, func(t *testing.T) {
			runWithLocalClockLocation(t, tc.zone, func() {
				dir := initPersonDataDir(t)
				now := time.Now()

				require.NoError(t, runRootCmd(dir,
					"person", "add",
					"--name", "Alex Chen",
					"--relationship", "report",
					"--next-meeting", now.Format("2006-01-02"),
				))
				require.NoError(t, runRootCmd(dir,
					"context", "add", "alex",
					"--key", "birthday",
					"--value", now.AddDate(0, 0, 3).Format("01-02"),
				))

				stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "alex")
				require.NoError(t, err)
				assert.Empty(t, stderr)
				assert.Contains(t, stdout, "next: today")
				assert.Contains(t, stdout, "Birthday in 3 days")

				require.NoError(t, runRootCmd(dir,
					"person", "add",
					"--name", "Sam Torres",
					"--relationship", "peer",
					"--next-meeting", now.AddDate(0, 0, 1).Format("2006-01-02"),
				))
				stdout, stderr, err = runRootCmdWithOutput(dir, "prep", "sam")
				require.NoError(t, err)
				assert.Empty(t, stderr)
				assert.Contains(t, stdout, "next: tomorrow")

				require.NoError(t, runRootCmd(dir,
					"person", "add",
					"--name", "Jordan Lee",
					"--relationship", "manager",
					"--next-meeting", now.AddDate(0, 0, 2).Format("2006-01-02"),
				))
				stdout, stderr, err = runRootCmdWithOutput(dir, "prep", "jordan")
				require.NoError(t, err)
				assert.Empty(t, stderr)
				assert.Contains(t, stdout, "next: in 2 days")

				require.NoError(t, runRootCmd(dir,
					"goal", "add", "alex",
					"--title", "Recover hiring plan",
					"--due", now.AddDate(0, 0, -3).Format("2006-01-02"),
				))
				goalStdout, goalStderr, err := runRootCmdWithOutput(dir, "goal", "list", "alex")
				require.NoError(t, err)
				assert.Empty(t, goalStderr)
				assert.Contains(t, goalStdout, "3 days ago")
			})
		})
	}
}

func TestPrepCLI_ReportSummary_EmptySectionsShowTopLevelHint(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "prep: Alex Chen")
	assert.Contains(t, stdout, "● No prep context for Alex Chen yet. Add a note: whet note \"Alex Chen\" \"...\"")
	assert.NotContains(t, stdout, "LAST MEETING")
	assert.NotContains(t, stdout, "OPEN ACTIONS")
	assert.NotContains(t, stdout, "GOALS")
	assert.NotContains(t, stdout, "RECENT NOTES")
	assert.NotContains(t, stdout, "PERSONAL")
	assert.NotContains(t, stdout, "None.")
	assert.NotContains(t, stdout, "No previous meetings.")
}

func TestPrepCLI_ReportRecentNotesAnnotation_UsesMeetingDateOrFallback(t *testing.T) {
	t.Run("uses last meeting date when available", func(t *testing.T) {
		dir := initPersonDataDir(t)
		writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"2006-01-02\"\n")
		require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
		require.NoError(t, runRootCmd(dir, "meet", "create", "alex", "--date", "2026-04-01"))
		require.NoError(t, runRootCmd(dir, "note", "add", "--person", "alex", "--content", "Recent note"))

		stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "alex")
		require.NoError(t, err)
		assert.Empty(t, stderr)
		assert.Regexp(t, regexp.MustCompile(`RECENT NOTES\s+since 2026-04-01`), stdout)
	})

	t.Run("falls back to last fourteen days without a meeting", func(t *testing.T) {
		dir := initPersonDataDir(t)
		writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"2006-01-02\"\n")
		require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
		require.NoError(t, runRootCmd(dir, "note", "add", "--person", "alex", "--content", "Recent note"))

		stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "alex")
		require.NoError(t, err)
		assert.Empty(t, stderr)
		assert.Regexp(t, regexp.MustCompile(`RECENT NOTES\s+last 14 days`), stdout)
	})
}

func TestPrepCLI_ReportSummary_IncludesOnboardingProgressWhenPlanExists(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	startDate := now.AddDate(0, 0, -15).Format("2006-01-02")
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--start-date", startDate,
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "template", "add", "--name", "prep-ramp"))
	require.NoError(t, runRootCmd(dir,
		"onboarding", "template", "milestone", "add", "prep-ramp",
		"--title", "Meet mentor",
		"--category", "Relationships",
		"--days", "1",
	))
	require.NoError(t, runRootCmd(dir,
		"onboarding", "template", "milestone", "add", "prep-ramp",
		"--title", "Ship starter fix",
		"--category", "Technical",
		"--days", "20",
	))
	require.NoError(t, runRootCmd(dir,
		"onboarding", "template", "milestone", "add", "prep-ramp",
		"--title", "Present team intro",
		"--category", "Communication",
		"--days", "30",
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "alex", "--template", "prep-ramp"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "ONBOARDING")
	assert.Contains(t, stdout, "Template: prep-ramp")
	assert.Contains(t, stdout, "Overdue")
	assert.Contains(t, stdout, "Current")
	assert.Contains(t, stdout, "Upcoming")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "prep", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	onboarding, ok := payload["onboarding"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "prep-ramp", onboarding["template_name"])
	assert.Equal(t, float64(0), onboarding["completed_count"])
	assert.NotNil(t, onboarding["overdue"])
	assert.NotNil(t, onboarding["current"])
	assert.NotNil(t, onboarding["upcoming"])
}

func TestPrepCLI_ManagerStyleSummary_UsesStableRecentNotesDate_ShowsEmptyTopicHint_AndKeepsEightDayGoalsRelative(
	t *testing.T,
) {
	testCases := []struct {
		name         string
		personName   string
		relationship string
		header       string
	}{
		{
			name:         "manager",
			personName:   "Morgan Lee",
			relationship: "manager",
			header:       "manager",
		},
		{
			name:         "skip-level",
			personName:   "Dana Wu",
			relationship: "skip-level",
			header:       "skip-level",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			dir := initPersonDataDir(t)
			now := time.Now()
			personRef := strings.ToLower(strings.Split(tc.personName, " ")[0])
			writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"2006-01-02\"\n")

			require.NoError(t, runRootCmd(
				dir,
				"person",
				"add",
				"--name",
				tc.personName,
				"--relationship",
				tc.relationship,
				"--next-meeting",
				now.AddDate(0, 0, 2).Format("2006-01-02"),
			))
			require.NoError(t, runRootCmd(
				dir,
				"goal",
				"add",
				"self",
				"--title",
				"Career plan",
				"--due",
				now.AddDate(0, 0, 8).Format("2006-01-02"),
			))
			require.NoError(t, runRootCmd(
				dir,
				"note",
				"add",
				"--person",
				personRef,
				"--content",
				"Relationship note",
			))
			noteID := firstNoteIDForPerson(t, dir, personRef)
			require.NoError(t, runRootCmd(
				dir,
				"meet",
				"create",
				personRef,
				"--date",
				"2026-04-01",
			))

			meetStdout, _, err := runRootCmdWithOutput(
				dir,
				"--json",
				"meet",
				"list",
				personRef,
			)
			require.NoError(t, err)

			var meetings []map[string]any
			require.NoError(t, json.Unmarshal([]byte(meetStdout), &meetings))
			require.Len(t, meetings, 1)
			require.NoError(t, runRootCmd(
				dir,
				"meet",
				"summary",
				meetings[0]["id"].(string)[:8],
				"--text",
				"Reviewed priorities",
			))

			stdout, stderr, err := runRootCmdWithOutput(
				dir,
				"prep",
				personRef,
			)
			require.NoError(t, err)
			assert.Empty(t, stderr)
			assert.Contains(t, stdout, "prep: "+tc.personName)
			assert.Contains(t, stdout, tc.header+" · next: in 2 days")
			assert.Contains(t, stdout, "MY GOALS")
			assert.Contains(t, stdout, "Career plan")
			assert.Contains(t, stdout, "due in 8 days")
			assert.Regexp(t, regexp.MustCompile(`RECENT NOTES\s+since 2026-04-01`), stdout)
			assertPrepNoteLine(t, stdout, "note", noteID, "private", "Relationship note")
			assert.Contains(t, stdout, "TOPICS TO RAISE")
			assert.Contains(
				t,
				stdout,
				fmt.Sprintf("(no open topics - add with: whet topic add %q \"...\")", tc.personName),
			)
		})
	}
}

func TestPrepCLI_ManagerSummary_HumanAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	require.NoError(t, runRootCmd(
		dir,
		"person",
		"add",
		"--name",
		"Morgan Lee",
		"--relationship",
		"manager",
		"--next-meeting",
		now.AddDate(0, 0, 2).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir, "goal", "add", "self", "--title", "Career plan"))
	require.NoError(t, runRootCmd(dir, "note", "add", "--person", "self", "--content", "Remember promotion packet"))
	selfNoteID := firstNoteIDForPerson(t, dir, "self")
	require.NoError(t, runRootCmd(dir, "note", "add", "--person", "morgan", "--content", "Manager note"))
	managerNoteID := firstNoteIDForPerson(t, dir, "morgan")
	require.NoError(t, runRootCmd(dir, "topic", "add", "morgan", "Ask about priorities"))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "morgan",
		"--description", "Send follow-up",
		"--owner-kind", "self",
	))
	require.NoError(t, runRootCmd(dir, "meet", "create", "morgan", "--date", "2026-04-01"))

	meetStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "list", "morgan")
	require.NoError(t, err)
	var meetings []map[string]any
	require.NoError(t, json.Unmarshal([]byte(meetStdout), &meetings))
	require.Len(t, meetings, 1)
	require.NoError(t, runRootCmd(dir, "meet", "summary", meetings[0]["id"].(string)[:8], "--text", "Reviewed priorities"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "morgan")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "prep: Morgan Lee")
	assert.Contains(t, stdout, "manager · next: in 2 days")
	assert.Contains(t, stdout, "MY COMMITMENTS")
	assert.Contains(t, stdout, "MY GOALS")
	assert.Contains(t, stdout, "RECENT SELF-NOTES")
	assert.Contains(t, stdout, "RECENT NOTES")
	assertPrepNoteLine(t, stdout, "note", selfNoteID, "private", "Remember promotion")
	assertPrepNoteLine(t, stdout, "note", managerNoteID, "private", "Manager note")
	assert.Contains(t, stdout, "TOPICS TO RAISE")
	assert.NotContains(t, stdout, "INITIATIVES")
	assert.NotContains(t, stdout, "PERSONAL")
	assertPrepSectionOrder(t, stdout,
		"LAST MEETING",
		"MY COMMITMENTS",
		"MY GOALS",
		"RECENT SELF-NOTES",
		"RECENT NOTES",
		"TOPICS TO RAISE",
	)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "prep", "morgan")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "manager", payload["relationship"])
	assert.NotNil(t, payload["commitments"])
	assert.NotNil(t, payload["my_goals"])
	assert.NotNil(t, payload["my_recent_notes"])
	assert.NotNil(t, payload["recent_notes"])
	assert.Nil(t, payload["onboarding"])
	assert.Nil(t, payload["initiatives"])
}

func TestPrepCLI_PeerSummary_HumanAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	require.NoError(t, runRootCmd(
		dir,
		"person",
		"add",
		"--name",
		"Priya Shah",
		"--relationship",
		"peer",
		"--next-meeting",
		now.AddDate(0, 0, 3).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir, "note", "add", "--person", "priya", "--content", "Peer note"))
	peerNoteID := firstNoteIDForPerson(t, dir, "priya")
	require.NoError(t, runRootCmd(dir, "topic", "add", "priya", "Discuss launch sequencing"))
	require.NoError(t, runRootCmd(dir, "actions", "add", "priya", "--description", "Share design draft"))
	require.NoError(t, runRootCmd(dir, "meet", "create", "priya", "--date", "2026-04-02"))

	meetStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "list", "priya")
	require.NoError(t, err)
	var meetings []map[string]any
	require.NoError(t, json.Unmarshal([]byte(meetStdout), &meetings))
	require.Len(t, meetings, 1)
	require.NoError(t, runRootCmd(dir,
		"meet", "summary", meetings[0]["id"].(string)[:8],
		"--text", "Aligned on launch plan",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "priya")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "prep: Priya Shah")
	assert.Contains(t, stdout, "peer · next: in 3 days")
	assert.Contains(t, stdout, "LAST MEETING")
	assert.Contains(t, stdout, "OPEN ACTIONS")
	assert.Contains(t, stdout, "RECENT NOTES")
	assertPrepNoteLine(t, stdout, "note", peerNoteID, "private", "Peer note")
	assert.Contains(t, stdout, "TOPICS TO RAISE")
	assert.NotContains(t, stdout, "MY GOALS")
	assert.NotContains(t, stdout, "GROWTH DIMENSIONS")
	assert.NotContains(t, stdout, "ONBOARDING")
	assert.NotContains(t, stdout, "INITIATIVES")
	assertPrepSectionOrder(t, stdout,
		"LAST MEETING",
		"OPEN ACTIONS",
		"RECENT NOTES",
		"TOPICS TO RAISE",
	)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "prep", "priya")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "peer", payload["relationship"])
	assert.NotNil(t, payload["actions"])
	assert.NotNil(t, payload["topics"])
	assert.NotNil(t, payload["recent_notes"])
	assert.Nil(t, payload["my_goals"])
	assert.Nil(t, payload["growth"])
}

func TestPrepCLI_PeerSummary_IncludesOnboardingWhenPlanExists(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Priya Shah",
		"--relationship", "peer",
		"--start-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "priya", "--template", "new-grad"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "priya")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "ONBOARDING")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "prep", "priya")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.NotNil(t, payload["onboarding"])
}

func TestPrepCLI_SelfSummary_HumanAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	today := time.Now().Format("2006-01-02")
	require.NoError(t, runRootCmd(dir, "goal", "add", "self", "--title", "Finish self review"))
	require.NoError(t, runRootCmd(dir, "note", "add", "--person", "self", "--content", "Self reflection"))
	selfNoteID := firstNoteIDForPerson(t, dir, "self")
	require.NoError(t, runRootCmd(dir, "actions", "add", "self", "--description", "Prepare growth notes"))

	growthStdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	var dimensions []map[string]any
	require.NoError(t, json.Unmarshal([]byte(growthStdout), &dimensions))
	require.NotEmpty(t, dimensions)
	require.NoError(
		t,
		runRootCmd(
			dir,
			"growth",
			"assess",
			"self",
			"--dimension",
			dimensions[0]["id"].(string)[:8],
			"--rating",
			"4",
			"--note",
			"Improving facilitation",
		),
	)

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "self")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "prep: self")
	assert.Contains(t, stdout, today)
	assert.Contains(t, stdout, "GOALS")
	assert.Contains(t, stdout, "RECENT SELF-NOTES")
	assertPrepNoteLine(t, stdout, "note", selfNoteID, "private", "Self reflection")
	assert.Contains(t, stdout, "GROWTH DIMENSIONS")
	assert.Contains(t, stdout, "OPEN ACTIONS")
	assert.NotContains(t, stdout, "TOPICS TO RAISE")
	assert.NotContains(t, stdout, "LAST MEETING")
	assert.Regexp(t, regexp.MustCompile(`█+░+\s+4/5`), stdout)
	assert.Contains(t, stdout, "Advanced")
	assertPrepSectionOrder(t, stdout,
		"GOALS",
		"RECENT SELF-NOTES",
		"GROWTH DIMENSIONS",
		"OPEN ACTIONS",
	)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "prep", "self")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "self", payload["relationship"])
	assert.NotNil(t, payload["goals"])
	assert.NotNil(t, payload["actions"])
	assert.NotNil(t, payload["recent_notes"])
	assert.NotNil(t, payload["growth"])
	assert.Nil(t, payload["topics"])
	assert.Nil(t, payload["last_meeting"])
}

func TestPrepCLI_NoteLines_ShowVisibilityLabels_ForPrivateAndShareableNotes(t *testing.T) {
	testCases := []struct {
		name         string
		personName   string
		personRef    string
		relationship string
		prepRef      string
		visibility   string
	}{
		{
			name:         "report-private",
			personName:   "Alex Chen",
			personRef:    "alex",
			relationship: "report",
			prepRef:      "alex",
			visibility:   "private",
		},
		{
			name:         "report-shareable",
			personName:   "Alex Chen",
			personRef:    "alex",
			relationship: "report",
			prepRef:      "alex",
			visibility:   "shareable",
		},
		{
			name:         "manager-private",
			personName:   "Morgan Lee",
			personRef:    "morgan",
			relationship: "manager",
			prepRef:      "morgan",
			visibility:   "private",
		},
		{
			name:         "manager-shareable",
			personName:   "Morgan Lee",
			personRef:    "morgan",
			relationship: "manager",
			prepRef:      "morgan",
			visibility:   "shareable",
		},
		{
			name:       "self-private",
			personRef:  "self",
			prepRef:    "self",
			visibility: "private",
		},
		{
			name:       "self-shareable",
			personRef:  "self",
			prepRef:    "self",
			visibility: "shareable",
		},
		{
			name:         "peer-private",
			personName:   "Priya Shah",
			personRef:    "priya",
			relationship: "peer",
			prepRef:      "priya",
			visibility:   "private",
		},
		{
			name:         "peer-shareable",
			personName:   "Priya Shah",
			personRef:    "priya",
			relationship: "peer",
			prepRef:      "priya",
			visibility:   "shareable",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			dir := initPersonDataDir(t)
			writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
			if tc.personRef != "self" {
				require.NoError(t, runRootCmd(
					dir,
					"person",
					"add",
					"--name",
					tc.personName,
					"--relationship",
					tc.relationship,
				))
			}
			require.NoError(t, runRootCmd(
				dir,
				"note",
				"add",
				"--person",
				tc.personRef,
				"--category",
				"feedback",
				"--visibility",
				tc.visibility,
				"--content",
				"Visibility ok",
			))
			noteID := firstNoteIDForPerson(t, dir, tc.personRef)

			stdout, stderr, err := runRootCmdWithOutput(dir, "prep", tc.prepRef)
			require.NoError(t, err)
			assert.Empty(t, stderr)
			assertPrepNoteLine(t, stdout, "feedback", noteID, tc.visibility, "Visibility ok")
		})
	}
}

func TestPrepCLI_ASCIIFallback_UsesASCIIBordersAndSymbols(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")

	require.NoError(t, runRootCmd(
		dir,
		"person",
		"add",
		"--name",
		"Alex Chen",
		"--next-meeting",
		now.AddDate(0, 0, 1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(
		dir,
		"context",
		"add",
		"alex",
		"--key",
		"birthday",
		"--value",
		now.AddDate(0, 0, 2).Format("01-02"),
	))
	require.NoError(t, runRootCmd(
		dir,
		"context",
		"add",
		"alex",
		"--key",
		"hobby",
		"--value",
		"running",
	))
	require.NoError(t, runRootCmd(
		dir,
		"actions",
		"add",
		"alex",
		"--description",
		"Send follow-up recap",
		"--due",
		now.AddDate(0, 0, -1).Format("2006-01-02"),
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "prep", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	require.NotEmpty(t, lines)
	assert.True(t, strings.HasPrefix(lines[0], "+"))
	assert.True(t, strings.HasPrefix(lines[len(lines)-1], "+"))
	assert.Contains(t, stdout, "report | next: tomorrow")
	assert.Contains(t, stdout, "[!!] Send follow-up recap")
	assert.Contains(t, stdout, "[BD] Birthday in 2 days")
	assert.Contains(t, stdout, "Hobby: running")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func assertPrepSectionOrder(t *testing.T, output string, headers ...string) {
	t.Helper()

	last := -1
	for _, header := range headers {
		index := strings.Index(output, header)
		require.NotEqualf(t, -1, index, "header %q not found", header)
		require.Greaterf(t, index, last, "header %q out of order", header)
		last = index
	}
}

func firstNoteIDForPerson(t *testing.T, dir string, person string) string {
	t.Helper()

	stdout, _, err := runRootCmdWithOutput(dir, "--json", "note", "list", "--person", person)
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	notes, ok := payload["notes"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, notes)

	note, ok := notes[0].(map[string]any)
	require.True(t, ok)
	id, ok := note["id"].(string)
	require.True(t, ok)
	require.NotEmpty(t, id)
	return id
}

func assertPrepNoteLine(
	t *testing.T,
	output string,
	category string,
	noteID string,
	visibility string,
	content string,
) {
	t.Helper()

	pattern := fmt.Sprintf(
		`(?m)^  .*?\[%s\]\s+\[%s\]\s+\[%s\]\s+%s$`,
		regexp.QuoteMeta(category),
		regexp.QuoteMeta(prepShortID(noteID)),
		regexp.QuoteMeta(visibility),
		regexp.QuoteMeta(content),
	)
	assert.Regexp(t, regexp.MustCompile(pattern), output)
}

func runWithLocalClockLocation(t *testing.T, name string, fn func()) {
	t.Helper()

	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	t.Setenv("TZ", name)
	priorLocal := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = priorLocal })
	fn()
}

func assertPrepWrappedContinuationAligned(
	t *testing.T,
	output string,
	noteID string,
	firstLine string,
	continuation string,
) {
	t.Helper()

	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	short := "[" + prepShortID(noteID) + "]"
	for i := range lines[:len(lines)-1] {
		if !strings.Contains(lines[i], short) || !strings.Contains(lines[i], firstLine) {
			continue
		}
		contentStart := strings.Index(lines[i], firstLine)
		require.NotEqual(t, -1, contentStart)
		assert.Equal(t, strings.Repeat(" ", contentStart)+continuation, lines[i+1])
		return
	}
	t.Fatalf("note line containing %s and %q not found", short, firstLine)
}

func prepShortID(id string) string {
	if len(id) <= 8 {
		return id
	}
	return id[:8]
}
