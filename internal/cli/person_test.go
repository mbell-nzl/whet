package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runPersonCmd is a helper that runs whet with the given args against a
// temp data dir that has already been initialised via whet init.
func runPersonCmd(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	dir := t.TempDir()

	// Initialise the data dir.
	initCmd := NewRootCmd()
	initCmd.SetOut(new(bytes.Buffer))
	initCmd.SetErr(new(bytes.Buffer))
	initCmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, initCmd.Execute())

	// Run the person command.
	cmd := NewRootCmd()
	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	cmd.SetOut(outBuf)
	cmd.SetErr(errBuf)
	cmd.SetArgs(append([]string{"--data-dir", dir}, args...))

	execErr := cmd.Execute()
	return outBuf.String(), errBuf.String(), execErr
}

// ---- person add tests ----

func TestPersonAdd_DefaultsToActiveReport(t *testing.T) {
	out, _, err := runPersonCmd(t, "person", "add", "--name", "Alex Chen")
	require.NoError(t, err)
	assert.Equal(t, "\u2713 Person added: Alex Chen (report)\n", out)
}

func TestPersonAdd_AcceptsOptionalFlags(t *testing.T) {
	out, _, err := runPersonCmd(t,
		"person", "add",
		"--name", "Sam Torres",
		"--role", "Senior Engineer",
		"--level", "IC4",
		"--relationship", "report",
		"--start-date", "2024-03-01",
		"--meeting-cadence", "fortnightly",
	)
	require.NoError(t, err)
	assert.Contains(t, out, "Sam Torres")
}

func TestPersonAdd_SkipLevelRelationship(t *testing.T) {
	out, _, err := runPersonCmd(t, "person", "add", "--name", "David Kim", "--relationship", "skip-level")
	require.NoError(t, err)
	assert.Contains(t, out, "David Kim")
}

func TestPersonAdd_SelfRelationshipReturnsError(t *testing.T) {
	_, stderr, err := runPersonCmd(t, "person", "add", "--name", "Me", "--relationship", "self")
	require.Error(t, err)
	assert.Contains(t, stderr, "whet init")
}

func TestPersonAdd_InvalidRelationshipReturnsError(t *testing.T) {
	_, stderr, err := runPersonCmd(t, "person", "add", "--name", "Bad Person", "--relationship", "enemy")
	require.Error(t, err)
	assert.Contains(t, stderr, "relationship")
}

func TestPersonAdd_DuplicateManagerReturnsError(t *testing.T) {
	dir := t.TempDir()

	initCmd := NewRootCmd()
	initCmd.SetOut(new(bytes.Buffer))
	initCmd.SetErr(new(bytes.Buffer))
	initCmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, initCmd.Execute())

	// Add first manager.
	cmd1 := NewRootCmd()
	cmd1.SetOut(new(bytes.Buffer))
	cmd1.SetErr(new(bytes.Buffer))
	cmd1.SetArgs([]string{"--data-dir", dir, "person", "add", "--name", "Jane Smith", "--relationship", "manager"})
	require.NoError(t, cmd1.Execute())

	// Try to add second manager.
	cmd2 := NewRootCmd()
	errBuf := new(bytes.Buffer)
	cmd2.SetOut(new(bytes.Buffer))
	cmd2.SetErr(errBuf)
	cmd2.SetArgs([]string{"--data-dir", dir, "person", "add", "--name", "Another Manager", "--relationship", "manager"})
	err := cmd2.Execute()
	require.Error(t, err)
	assert.Contains(t, errBuf.String(), "manager")
}

func TestPersonAdd_MissingNameReturnsError(t *testing.T) {
	_, _, err := runPersonCmd(t, "person", "add")
	require.Error(t, err)
}

func TestPersonAdd_JSONOutput(t *testing.T) {
	out, _, err := runPersonCmd(t, "--json", "person", "add", "--name", "JSON Person")
	require.NoError(t, err)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	assert.Equal(t, "JSON Person", result["name"])
	assert.Equal(t, "report", result["relationship"])
	assert.Equal(t, "active", result["status"])
}

func TestPersonAdd_JSONOutput_SkipLevel(t *testing.T) {
	out, _, err := runPersonCmd(t, "--json", "person", "add", "--name", "Skip Guy", "--relationship", "skip-level")
	require.NoError(t, err)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	// JSON output should use hyphenated form matching CLI convention
	assert.Equal(t, "skip-level", result["relationship"])
}

func TestPersonAdd_NextMeetingFlag(t *testing.T) {
	out, _, err := runPersonCmd(t, "person", "add", "--name", "Meeting Person", "--next-meeting", "2026-04-15")
	require.NoError(t, err)
	assert.Contains(t, out, "Meeting Person")
}

// ---- person list tests ----

func TestPersonList_Empty(t *testing.T) {
	out, _, err := runPersonCmd(t, "person", "list")
	require.NoError(t, err)
	assert.Equal(t, "● No people found. Add one: whet person add --name ...\n", out)
}

func TestPersonList_GroupedByRelationship(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")

	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	later := time.Now().AddDate(0, 0, 10)
	laterDate := later.Format("2006-01-02")
	laterLabel := "in 10 days"

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--role", "Software Engineer",
		"--relationship", "report",
		"--next-meeting", tomorrow,
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Sam Torres",
		"--role", "Senior Engineer",
		"--relationship", "report",
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Jane Smith",
		"--role", "Director of Eng",
		"--relationship", "manager",
		"--next-meeting", laterDate,
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "David Kim",
		"--role", "VP Engineering",
		"--relationship", "skip-level",
	))

	out, stderr, err := runRootCmdWithOutput(dir, "person", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, out, "REPORTS")
	assert.Contains(t, out, "MANAGER")
	assert.Contains(t, out, "SKIP-LEVEL")
	assert.Regexp(t, regexp.MustCompile(`Alex Chen\s+Software Engineer\s+◆ meeting tomorrow`), out)
	assert.Regexp(t, regexp.MustCompile(`Sam Torres\s+Senior Engineer\s+○ not scheduled`), out)
	assert.Regexp(t, regexp.MustCompile(`Jane Smith\s+Director of Eng\s+◆ meeting `+regexp.QuoteMeta(laterLabel)), out)
	assert.Regexp(t, regexp.MustCompile(`David Kim\s+VP Engineering\s+○ not scheduled`), out)
	assert.Contains(t, out, "2 reports · 1 manager · 1 skip-level")
}

func TestFormatPersonMeeting_AppliesUrgencyTint(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.April, 18, 12, 0, 0, 0, time.UTC)
	renderer := display.Renderer{Color: true, Unicode: true, DateFormat: "02 Jan 2006"}

	testCases := []struct {
		name string
		next *time.Time
		want string
	}{
		{
			name: "overdue uses warning symbol and overdue tint",
			next: timePtr(now.AddDate(0, 0, -1)),
			want: "\x1b[31m\u26a0 meeting yesterday\x1b[0m",
		},
		{
			name: "approaching tints the full scheduled cell",
			next: timePtr(now.AddDate(0, 0, 2)),
			want: "\x1b[33m\u25c6 meeting in 2 days\x1b[0m",
		},
		{
			name: "normal dims the full scheduled cell",
			next: timePtr(now.AddDate(0, 0, 10)),
			want: "\x1b[2m\u25c6 meeting in 10 days\x1b[0m",
		},
		{
			name: "not scheduled dims the full cell",
			next: nil,
			want: "\x1b[2m\u25cb not scheduled\x1b[0m",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, formatPersonMeeting(tc.next, renderer, now))
		})
	}
}

func TestPersonList_IncludeInactive_Flag(t *testing.T) {
	// With no --include-inactive, inactive people should be absent.
	// We can't set someone as inactive directly yet (no update command),
	// so we test that the flag is accepted without error.
	_, _, err := runPersonCmd(t, "person", "list", "--include-inactive")
	require.NoError(t, err)
}

func TestPersonList_JSONOutput(t *testing.T) {
	dir := t.TempDir()

	initCmd := NewRootCmd()
	initCmd.SetOut(new(bytes.Buffer))
	initCmd.SetErr(new(bytes.Buffer))
	initCmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, initCmd.Execute())

	addCmd := NewRootCmd()
	addCmd.SetOut(new(bytes.Buffer))
	addCmd.SetErr(new(bytes.Buffer))
	addCmd.SetArgs([]string{"--data-dir", dir, "person", "add", "--name", "Alex Chen"})
	require.NoError(t, addCmd.Execute())

	cmd := NewRootCmd()
	outBuf := new(bytes.Buffer)
	cmd.SetOut(outBuf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"--data-dir", dir, "--json", "person", "list"})
	require.NoError(t, cmd.Execute())

	out := strings.TrimSpace(outBuf.String())
	require.True(t, strings.HasPrefix(out, "[") || strings.HasPrefix(out, "{"),
		"expected JSON, got: %s", out)

	// Should parse as a JSON array.
	var result []any
	require.NoError(t, json.Unmarshal([]byte(out), &result))
}

func TestPersonList_StableGroupOrder(t *testing.T) {
	dir := t.TempDir()

	initCmd := NewRootCmd()
	initCmd.SetOut(new(bytes.Buffer))
	initCmd.SetErr(new(bytes.Buffer))
	initCmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, initCmd.Execute())

	addPerson := func(name, rel string) {
		t.Helper()
		cmd := NewRootCmd()
		cmd.SetOut(new(bytes.Buffer))
		cmd.SetErr(new(bytes.Buffer))
		cmd.SetArgs([]string{"--data-dir", dir, "person", "add", "--name", name, "--relationship", rel})
		require.NoError(t, cmd.Execute())
	}
	addPerson("Skip Guy", "skip-level")
	addPerson("Report Guy", "report")
	addPerson("Manager Guy", "manager")
	addPerson("Peer Guy", "peer")

	cmd := NewRootCmd()
	outBuf := new(bytes.Buffer)
	cmd.SetOut(outBuf)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"--data-dir", dir, "person", "list"})
	require.NoError(t, cmd.Execute())

	out := outBuf.String()
	// Verify stable order: REPORTS before MANAGER before SKIP-LEVEL before PEERS.
	reportIdx := strings.Index(out, "REPORTS")
	managerIdx := strings.Index(out, "MANAGER")
	skipIdx := strings.Index(out, "SKIP-LEVEL")
	peerIdx := strings.Index(out, "PEERS")

	assert.Greater(t, reportIdx, -1, "REPORTS section missing")
	assert.Greater(t, managerIdx, -1, "MANAGER section missing")
	assert.Greater(t, skipIdx, -1, "SKIP-LEVEL section missing")
	assert.Greater(t, peerIdx, -1, "PEERS section missing")

	assert.Less(t, reportIdx, managerIdx, "REPORTS should appear before MANAGER")
	assert.Less(t, managerIdx, skipIdx, "MANAGER should appear before SKIP-LEVEL")
	assert.Less(t, skipIdx, peerIdx, "SKIP-LEVEL should appear before PEERS")
}

func TestPersonList_ASCIIFallback_UsesASCIISymbols(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--role", "Software Engineer",
		"--relationship", "report",
		"--next-meeting", time.Now().AddDate(0, 0, 1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Sam Torres",
		"--role", "Senior Engineer",
		"--relationship", "report",
	))

	out, stderr, err := runRootCmdWithOutput(dir, "person", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, out, "[>] meeting tomorrow")
	assert.Contains(t, out, "[ ] not scheduled")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), out)
}

func TestPersonList_ASCIIFallback_HandlesUrgencyAndRelativeWindow(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")

	now := time.Now()
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Pat Overdue",
		"--role", "Software Engineer",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, -1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--role", "Software Engineer",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, 2).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Jordan Park",
		"--role", "Software Engineer",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, 10).Format("2006-01-02"),
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	testCases := []struct {
		name         string
		line         string
		wantContains string
	}{
		{
			name:         "overdue row uses warning symbol",
			line:         findPersonListLine(t, stdout, "Pat Overdue"),
			wantContains: "[!] meeting yesterday",
		},
		{
			name:         "approaching row keeps scheduled symbol",
			line:         findPersonListLine(t, stdout, "Alex Chen"),
			wantContains: "[>] meeting in 2 days",
		},
		{
			name:         "normal row stays relative within fourteen days",
			line:         findPersonListLine(t, stdout, "Jordan Park"),
			wantContains: "[>] meeting in 10 days",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			assert.Contains(t, tc.line, tc.wantContains)
		})
	}
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestPersonList_LongNamesClipWithoutShiftingMeetingColumn(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--role", "Software Engineer",
		"--relationship", "report",
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alexandria Catherine Lopez",
		"--role", "Software Engineer",
		"--relationship", "report",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	shortLine := findPersonListLine(t, stdout, "Alex Chen")
	longLine := findPersonListLine(t, stdout, "Alexandria")

	assert.NotContains(t, stdout, "Alexandria Catherine")
	shortMeetingColumn := len([]rune(shortLine[:strings.Index(shortLine, "not scheduled")]))
	longMeetingColumn := len([]rune(longLine[:strings.Index(longLine, "not scheduled")]))
	assert.Equal(t, shortMeetingColumn, longMeetingColumn)
}

func TestPersonView_IncludesGrowthSection(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	// Get a dimension ID
	stdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	var dims []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dims))
	require.NotEmpty(t, dims)
	dimID, _ := dims[0]["id"].(string)

	require.NoError(t, runRootCmd(dir,
		"growth", "assess", "alex",
		"--dimension", dimID, "--rating", "4", "--note", "Great progress",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Growth:")
	assert.Contains(t, stdout, "4")
	assert.Contains(t, stdout, "Great progress")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	growth, ok := payload["growth"].(map[string]any)
	require.True(t, ok)
	latest, ok := growth["latest"].([]any)
	require.True(t, ok)
	require.Len(t, latest, 1)
}

func TestPersonView_IncludesGoalsSection(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	approaching := time.Now().AddDate(0, 0, 5).Format("2006-01-02")
	overdue := time.Now().AddDate(0, 0, -2).Format("2006-01-02")

	require.NoError(t, runRootCmd(dir,
		"goal", "add", "alex",
		"--title", "Roadmap draft",
		"--due", approaching,
	))
	require.NoError(t, runRootCmd(dir,
		"goal", "add", "alex",
		"--title", "Review packet",
		"--due", overdue,
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Goals:")
	assert.Contains(t, stdout, "Roadmap draft")
	assert.Contains(t, stdout, "approaching-due")
	assert.Contains(t, stdout, "Review packet")
	assert.Contains(t, stdout, "overdue")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	goals, ok := payload["goals"].([]any)
	require.True(t, ok)
	require.Len(t, goals, 2)
}

func TestPersonView_ShowsShortIDsForGoalsAndInitiatives(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	goalStdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"goal", "add", "alex",
		"--title", "Roadmap draft",
	)
	require.NoError(t, err)
	var goal map[string]any
	require.NoError(t, json.Unmarshal([]byte(goalStdout), &goal))
	goalShortID := goal["id"].(string)[:8]

	initStdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"initiative", "add",
		"--title", "Active Plan",
		"--person", "alex",
	)
	require.NoError(t, err)
	var initiative map[string]any
	require.NoError(t, json.Unmarshal([]byte(initStdout), &initiative))
	initShortID := initiative["id"].(string)[:8]

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, goalShortID)
	assert.Contains(t, stdout, initShortID)
}

func TestPersonView_IncludesTopicsToRaiseSection(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	topicStdout, _, err := runRootCmdWithOutput(dir, "--json", "topic", "add", "alex", "Ask about growth plan")
	require.NoError(t, err)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(topicStdout), &created))
	topicShortID := created["id"].(string)[:8]

	require.NoError(t, runRootCmd(dir, "topic", "add", "alex", "Follow up on staffing"))
	require.NoError(t, runRootCmd(dir, "topic", "defer", topicShortID))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Topics to raise:")
	assert.Contains(t, stdout, topicShortID)
	assert.Contains(t, stdout, "Ask about growth plan")
	assert.Contains(t, stdout, "[deferred]")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	topics, ok := payload["topics_to_raise"].([]any)
	require.True(t, ok)
	require.Len(t, topics, 2)
}

func TestPersonView_IncludesRecentMeetingsSection(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--meeting-cadence", "weekly",
	))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"meet", "create", "alex",
		"--date", "2026-04-10",
	)
	require.NoError(t, err)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	meetingShortID := created["id"].(string)[:8]

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Recent Meetings:")
	assert.Contains(t, stdout, meetingShortID)
	assert.Contains(t, stdout, "default")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	meetings, ok := payload["recent_meetings"].([]any)
	require.True(t, ok)
	require.Len(t, meetings, 1)
}

func TestPersonView_UsesRendererDatesForHistoryAndRelatedSections(t *testing.T) {
	runWithCLILocalClockLocation(t, "Pacific/Auckland", func() {
		dir := initPersonDataDir(t)
		writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
		require.NoError(t, runRootCmd(dir,
			"person", "add",
			"--name", "Alex Chen",
			"--start-date", "2026-04-01",
			"--next-meeting", "2026-04-15",
		))
		require.NoError(t, runRootCmd(dir,
			"goal", "add", "alex",
			"--title", "Grow technical depth",
			"--due", "2026-04-25",
		))

		conn, err := db.Open(filepath.Join(dir, "whet.db"))
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = conn.Close()
		})
		person, err := core.NewPersonService(db.NewPersonRepository(conn)).
			ResolvePerson(context.Background(), "alex")
		require.NoError(t, err)
		dims, err := core.NewGrowthService(db.NewGrowthRepository(conn)).
			ListDimensions(context.Background())
		require.NoError(t, err)
		require.NotEmpty(t, dims)
		_, err = core.NewGrowthService(db.NewGrowthRepository(conn)).
			RecordAssessment(context.Background(), core.RecordAssessmentInput{
				PersonID:    person.ID,
				DimensionID: dims[0].ID,
				Rating:      4,
				Note:        "Great progress",
				Date:        time.Date(2026, time.April, 10, 9, 0, 0, 0, time.UTC),
			})
		require.NoError(t, err)
		require.NoError(t, runRootCmd(dir, "person", "update", "alex", "--role", "Senior Engineer"))

		jsonStdout, jsonStderr, err := runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
		require.NoError(t, err)
		assert.Empty(t, jsonStderr)

		var payload map[string]any
		require.NoError(t, json.Unmarshal([]byte(jsonStdout), &payload))
		assert.Equal(t, "2026-04-01", payload["start_date"])
		goals, ok := payload["goals"].([]any)
		require.True(t, ok)
		require.Len(t, goals, 1)
		goalEntry, ok := goals[0].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "2026-04-25", goalEntry["due_date"])
		history, ok := payload["history"].([]any)
		require.True(t, ok)
		require.Len(t, history, 1)

		entry, ok := history[0].(map[string]any)
		require.True(t, ok)
		changedAtRaw, ok := entry["changed_at"].(string)
		require.True(t, ok)
		changedAt, err := time.Parse(time.RFC3339, changedAtRaw)
		require.NoError(t, err)
		growth, ok := payload["growth"].(map[string]any)
		require.True(t, ok)
		latest, ok := growth["latest"].([]any)
		require.True(t, ok)
		require.Len(t, latest, 1)
		latestAssessment, ok := latest[0].(map[string]any)
		require.True(t, ok)
		assessedAtRaw, ok := latestAssessment["assessed_at"].(string)
		require.True(t, ok)
		assessedAt, err := time.Parse(time.RFC3339, assessedAtRaw)
		require.NoError(t, err)

		stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
		require.NoError(t, err)
		assert.Empty(t, stderr)

		assert.Contains(t, stdout, "Next meeting: 15 Apr 2026")
		assert.NotContains(t, stdout, "Next meeting: 2026-04-15")
		assert.Contains(t, stdout, "Start date: 01 Apr 2026")
		assert.NotContains(t, stdout, "Start date: 2026-04-01")
		assert.Contains(t, stdout, "(due 25 Apr 2026)")
		assert.NotContains(t, stdout, "(due 2026-04-25)")
		assert.Contains(t, stdout, assessedAt.Format("02 Jan 2006"))
		assert.NotContains(t, stdout, assessedAt.Format("2006-01-02"))

		historyLine := findOutputLine(t, stdout, "role:")
		expectedTimestamp := changedAt.In(time.Local).Format("02 Jan 2006 15:04")
		assert.Contains(t, historyLine, expectedTimestamp)
		assert.NotContains(t, historyLine, "T")
		assert.NotContains(t, historyLine, changedAt.UTC().Format(time.RFC3339))
	})
}

func TestPersonView_LongNamesRemainUnclipped(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alexandria Catherine Lopez",
		"--role", "Software Engineer",
		"--relationship", "report",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Name: Alexandria Catherine Lopez")
}

func findPersonListLine(t *testing.T, output string, name string) string {
	t.Helper()
	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if strings.Contains(line, name) {
			return line
		}
	}
	t.Fatalf("line containing %q not found", name)
	return ""
}

func findOutputLine(t *testing.T, output string, needle string) string {
	t.Helper()
	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	t.Fatalf("line containing %q not found", needle)
	return ""
}

func timePtr(value time.Time) *time.Time {
	return &value
}
