package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMeetCLI_CreateViewListAndManageMeetingRecord(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
	now := time.Now()
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--meeting-cadence", "weekly",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"meet", "create", "alex",
		"--date", "2026-04-10",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	meetingID := created["id"].(string)
	shortID := meetingID[:8]
	assert.Equal(t, "default", created["template_name"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var personPayload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &personPayload))
	assert.Equal(t, "2026-04-17T00:00:00Z", personPayload["next_meeting_at"])
	recentMeetings, ok := personPayload["recent_meetings"].([]any)
	require.True(t, ok)
	require.Len(t, recentMeetings, 1)

	require.NoError(t, runRootCmd(dir,
		"meet", "section", shortID,
		"--name", "Catch-up / Personal",
		"--content", "Discussed roadmap risks",
	))
	require.NoError(t, runRootCmd(dir,
		"meet", "summary", shortID,
		"--text", "Aligned on Q2 priorities",
	))
	require.NoError(t, runRootCmd(dir,
		"meet", "action", shortID,
		"--description", "Send follow-up recap",
		"--due", "2026-04-15",
	))

	noteStdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"note", "add",
		"--person", "alex",
		"--content", "Delivery feedback note",
	)
	require.NoError(t, err)
	var note map[string]any
	require.NoError(t, json.Unmarshal([]byte(noteStdout), &note))
	require.NoError(t, runRootCmd(dir, "meet", "link-note", shortID, note["id"].(string)[:8]))

	stdout, stderr, err = runRootCmdWithOutput(dir, "meet", "view", shortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.True(t, strings.HasPrefix(stdout, display.PadRight("ID:", 12)+" "+meetingID+"\n"))
	assert.Contains(t, stdout, "Person:      Alex Chen")
	assert.Contains(t, stdout, "Date:        "+expectedMeetingViewDate(t, "2026-04-10", now))
	assert.Contains(t, stdout, "Template:    default")
	assert.Contains(t, stdout, "\n\nSummary:\nAligned on Q2 priorities\n")
	assert.Contains(t, stdout, "\nCATCH-UP / PERSONAL\n")
	assert.Contains(t, stdout, "Discussed roadmap risks")
	assert.Contains(t, stdout, "\nLINKED NOTES\n")
	assertMeetLineMatches(
		t,
		stdout,
		"Delivery feedback note",
		`^- \[[[:xdigit:]]{8}\]\s+today\s+\[private\]\s+Delivery feedback note$`,
	)
	assert.NotContains(t, stdout, "\nSections:\n")

	secondStdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"meet", "create", "alex",
		"--date", "2026-04-17",
	)
	require.NoError(t, err)
	var second map[string]any
	require.NoError(t, json.Unmarshal([]byte(secondStdout), &second))
	secondShortID := second["id"].(string)[:8]

	stdout, stderr, err = runRootCmdWithOutput(dir, "meet", "view", secondShortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Date:        "+expectedMeetingViewDate(t, "2026-04-17", now))
	assert.Contains(t, stdout, "\nCARRY-OVER ACTIONS\n")
	assertMeetLineMatches(
		t,
		stdout,
		"Send follow-up recap",
		`^\[!!\] Send follow-up recap\s+\[[[:xdigit:]]{8}\]\s+\S.*\s+\[meeting\]\s*$`,
	)
	assert.NotContains(t, stdout, "\nLINKED NOTES\n")
	assert.NotContains(t, stdout, "\nSUMMARY\n")

	stdout, stderr, err = runRootCmdWithOutput(dir, "meet", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Meetings for Alex Chen:")
	assertMeetLineMatches(
		t,
		stdout,
		secondShortID,
		`^- \[[[:xdigit:]]{8}\]\s+`+regexp.QuoteMeta(expectedMeetingListDate(t, "2026-04-17", now))+`\s+default$`,
	)
	firstMeetingDate := regexp.QuoteMeta(expectedMeetingListDate(t, "2026-04-10", now))
	assertMeetLineMatches(
		t,
		stdout,
		shortID,
		`^- \[[[:xdigit:]]{8}\]\s+`+firstMeetingDate+`\s+default\s+Aligned on Q2 priorities$`,
	)
	assert.Less(t, strings.Index(stdout, secondShortID), strings.Index(stdout, shortID))
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "meet", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	var listed []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &listed))
	require.Len(t, listed, 2)
}

func TestMeetCLI_ShorthandAuthoringCreatesMeetingFromEditedMarkdown(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	editor := mockEditorCommand(t, `---
person: Alex Chen
date: 2026-05-01
template: performance
---

## Strengths & Recent Wins

Handled the launch review well.

## Action Items

- Share the retro notes
`)
	t.Setenv("EDITOR", editor)

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"meet", "alex",
		"--template", "performance",
		"--date", "2026-05-01",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Meeting recorded:")
	assert.Contains(t, stdout, "Alex Chen")
	assert.Contains(t, stdout, "2 sections")

	listStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "list", "alex")
	require.NoError(t, err)

	var meetings []map[string]any
	require.NoError(t, json.Unmarshal([]byte(listStdout), &meetings))
	require.Len(t, meetings, 1)
	assert.Equal(t, "performance", meetings[0]["template_name"])
	assert.Equal(t, "2026-05-01", meetings[0]["meeting_date"])
	meetingID := meetings[0]["id"].(string)

	viewStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "view", meetingID[:8])
	require.NoError(t, err)

	var meeting map[string]any
	require.NoError(t, json.Unmarshal([]byte(viewStdout), &meeting))
	sections, ok := meeting["sections"].([]any)
	require.True(t, ok)
	require.Len(t, sections, 6)
	assert.Contains(t, viewStdout, "Handled the launch review well.")
	assert.Contains(t, viewStdout, "Share the retro notes")
}

func TestMeetCLI_ShorthandAuthoringParseFailureSavesRawContentAsNote(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	rawMarkdown := `---
person: Alex Chen
date: 2026-05-01
template: default
---

This draft has no matching section headings.
`
	t.Setenv("EDITOR", mockEditorCommand(t, rawMarkdown))

	stdout, stderr, err := runRootCmdWithOutput(dir, "meet", "alex", "--date", "2026-05-01")
	require.NoError(t, err)
	assert.Contains(t, stderr, "\u26a0 Warning:")
	assert.Contains(t, stderr, "could not parse meeting markdown")
	assert.Contains(t, stderr, "saved as note")
	assert.Contains(t, stderr, "Alex Chen")
	assert.Empty(t, stdout)

	meetingStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "list", "alex")
	require.NoError(t, err)
	var meetings []map[string]any
	require.NoError(t, json.Unmarshal([]byte(meetingStdout), &meetings))
	require.Len(t, meetings, 0)

	noteStdout, _, err := runRootCmdWithOutput(dir, "--json", "note", "list", "--person", "alex")
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(noteStdout), &payload))
	notes, ok := payload["notes"].([]any)
	require.True(t, ok)
	require.Len(t, notes, 1)

	note, ok := notes[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "observation", note["category"])
	assert.Equal(t, strings.TrimSpace(rawMarkdown), note["content"])
	labels, ok := note["labels"].([]any)
	require.True(t, ok)
	assert.Contains(t, labels, "meeting-import")
}

func TestMeetCLI_ShorthandAuthoringParseFailureJSONKeepsPayloadOnStdout(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	rawMarkdown := `---
person: Alex Chen
date: 2026-05-01
template: default
---

This draft has no matching section headings.
`
	t.Setenv("EDITOR", mockEditorCommand(t, rawMarkdown))

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"--json",
		"meet",
		"alex",
		"--date",
		"2026-05-01",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	warning, ok := payload["warning"].(string)
	require.True(t, ok)
	assert.Contains(t, warning, "Warning: could not parse meeting markdown")
	assert.Contains(t, warning, "Raw content was saved as note")

	note, ok := payload["note"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "observation", note["category"])
	assert.Equal(t, strings.TrimSpace(rawMarkdown), note["content"])
}

func TestMeetCLI_ShorthandAuthoringFromPrep_SeedsDefaultTemplateDraft(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(
		dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--start-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir, "topic", "add", "alex", "Ask about onboarding support"))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "alex", "--template", "new-grad"))

	markdown := `---
person: Alex Chen
date: 2026-05-01
template: default
---

> Prep Snapshot for Alex Chen
> Draft-only context. Copy anything useful into the meeting sections below.
> Topics to Raise:
> - Ask about onboarding support
> Onboarding:
> - Template: new-grad

## Catch-up / Personal

Reviewed onboarding progress.

## Action Items

- Pair with mentor on the first fix
`
	t.Setenv("EDITOR", mockEditorVerifyAndReplaceCommand(t, []string{
		"> Prep Snapshot for Alex Chen",
		"> Topics to Raise:",
		"> Onboarding:",
		"## Catch-up / Personal",
	}, markdown))

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"meet", "alex",
		"--from-prep",
		"--date", "2026-05-01",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Meeting recorded:")
	assert.Contains(t, stdout, "2 sections")

	listStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "list", "alex")
	require.NoError(t, err)

	var meetings []map[string]any
	require.NoError(t, json.Unmarshal([]byte(listStdout), &meetings))
	require.Len(t, meetings, 1)
	assert.Equal(t, "default", meetings[0]["template_name"])

	viewStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "view", meetings[0]["id"].(string)[:8])
	require.NoError(t, err)
	assert.Contains(t, viewStdout, "Reviewed onboarding progress.")
	assert.Contains(t, viewStdout, "Pair with mentor on the first fix")
	assert.NotContains(t, viewStdout, "Prep Snapshot")
	assert.NotContains(t, viewStdout, "Ask about onboarding support")
	assert.NotContains(t, viewStdout, "new-grad")
}

func TestMeetCLI_ShorthandAuthoringFromPrep_HonorsExplicitTemplate(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "topic", "add", "alex", "Ask about staffing changes"))

	markdown := `---
person: Alex Chen
date: 2026-05-08
template: performance
---

> Prep Snapshot for Alex Chen
> Topics to Raise:
> - Ask about staffing changes

## Strengths & Recent Wins

Handled the handoff well.

## Action Items

- Share the rollout notes
`
	t.Setenv("EDITOR", mockEditorVerifyAndReplaceCommand(t, []string{
		"template: performance",
		"> Prep Snapshot for Alex Chen",
		"## Strengths & Recent Wins",
	}, markdown))

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"meet", "alex",
		"--from-prep",
		"--template", "performance",
		"--date", "2026-05-08",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Meeting recorded:")

	listStdout, _, err := runRootCmdWithOutput(dir, "--json", "meet", "list", "alex")
	require.NoError(t, err)

	var meetings []map[string]any
	require.NoError(t, json.Unmarshal([]byte(listStdout), &meetings))
	require.Len(t, meetings, 1)
	assert.Equal(t, "performance", meetings[0]["template_name"])
}

func TestMeetCLI_ShorthandAuthoringFromPrep_PrepFailureDoesNotLaunchEditor(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(
		dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--start-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "alex", "--template", "new-grad"))

	conn, err := db.Open(filepath.Join(dir, "whet.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	_, err = conn.Exec(
		"UPDATE onboarding_milestones " +
			"SET expected_date = 'not-a-date' " +
			"WHERE plan_id IN (" +
			"SELECT id FROM onboarding_plans " +
			"WHERE person_id = (" +
			"SELECT id FROM persons WHERE lower(name) = 'alex chen'" +
			"))",
	)
	require.NoError(t, err)

	sentinel := filepath.Join(t.TempDir(), "editor-invoked")
	t.Setenv("EDITOR", mockEditorTouchCommand(t, sentinel))

	_, stderr, err := runRootCmdWithOutput(dir, "meet", "alex", "--from-prep")
	require.Error(t, err)
	assert.Contains(t, stderr, "build meeting prep snapshot")
	assert.NoFileExists(t, sentinel)
}

func TestMeetCLI_ListEmpty_ShowsActionableHint(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "meet", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Meetings for Alex Chen:")
	assert.Contains(t, stdout, "● No meetings recorded for Alex Chen. Start one: whet meet \"Alex Chen\"")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "meet", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.JSONEq(t, "[]", stdout)
}

func TestMeetCLI_ListEmpty_ASCIIFallbackUsesPlainSymbol(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "meet", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Meetings for Alex Chen:")
	assert.Contains(t, stdout, "[-] No meetings recorded for Alex Chen. Start one: whet meet \"Alex Chen\"")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestMeetCLI_ViewOmitsEmptySectionsAndUsesColorHeaders(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = true\nunicode = true\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"meet", "create", "alex",
		"--date", time.Now().AddDate(0, 0, 1).Format("2006-01-02"),
	)
	require.NoError(t, err)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	meetingID := created["id"].(string)
	shortID := meetingID[:8]

	require.NoError(t, runRootCmd(dir,
		"meet", "section", shortID,
		"--name", "Action Items",
		"--content", "Capture next steps",
	))
	require.NoError(t, runRootCmd(dir,
		"meet", "summary", shortID,
		"--text", "Manager sync",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "meet", "view", shortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.True(t, strings.HasPrefix(stdout, display.PadRight("ID:", 12)+" "+meetingID+"\n"))
	assert.Contains(t, stdout, "Person:      Alex Chen")
	assert.Contains(t, stdout, "Date:        ")
	assert.Contains(t, stdout, "Capture next steps")
	assert.Contains(t, stdout, "[tomorrow]")
	assert.Contains(t, stdout, "\nACTION ITEMS\n")
	assert.NotContains(t, stdout, "CATCH-UP / PERSONAL")
	assert.NotContains(t, stdout, "THEIR TOPICS")
	assert.NotContains(t, stdout, "MY TOPICS")
	assert.NotContains(t, stdout, "DECISIONS")
}

func assertMeetLineMatches(t *testing.T, output, needle, pattern string) {
	t.Helper()

	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if strings.Contains(line, needle) {
			assert.Regexp(t, regexp.MustCompile(pattern), line)
			return
		}
	}

	t.Fatalf("line containing %q not found", needle)
}

func expectedMeetingListDate(t *testing.T, meetingDate string, now time.Time) string {
	t.Helper()

	parsed, err := time.Parse("2006-01-02", meetingDate)
	require.NoError(t, err)

	if relative := expectedMeetingRelativeDate(parsed, now); relative != "" {
		return relative
	}
	return parsed.Format("02 Jan 2006")
}

func expectedMeetingViewDate(t *testing.T, meetingDate string, now time.Time) string {
	t.Helper()

	parsed, err := time.Parse("2006-01-02", meetingDate)
	require.NoError(t, err)

	absolute := parsed.Format("02 Jan 2006")
	if relative := expectedMeetingRelativeDate(parsed, now); relative != "" {
		return absolute + " [" + relative + "]"
	}
	return absolute
}

func expectedMeetingRelativeDate(value, now time.Time) string {
	days := meetingCalendarDayDiff(value, now)
	switch {
	case days == 0:
		return "today"
	case days == 1:
		return "tomorrow"
	case days == -1:
		return "yesterday"
	case days > 1 && days <= 14:
		return "in " + strconv.Itoa(days) + " days"
	case days < -1 && days >= -14:
		return strconv.Itoa(-days) + " days ago"
	default:
		return ""
	}
}

func meetingCalendarDayDiff(value, now time.Time) int {
	location := now.Location()
	valueDay := time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, location)
	nowLocal := now.In(location)
	nowDay := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, location)
	return int(valueDay.Sub(nowDay).Hours() / 24)
}

func mockEditorCommand(t *testing.T, markdown string) string {
	t.Helper()

	dir := t.TempDir()
	fixturePath := filepath.Join(dir, "fixture.md")
	require.NoError(t, os.WriteFile(fixturePath, []byte(markdown), 0600))

	if runtime.GOOS == "windows" {
		scriptPath := filepath.Join(dir, "editor.cmd")
		script := "@echo off\r\ncopy /Y \"" + fixturePath + "\" \"%~1\" >NUL\r\n"
		require.NoError(t, os.WriteFile(scriptPath, []byte(script), 0600))
		return scriptPath
	}

	scriptPath := filepath.Join(dir, "editor.sh")
	script := "#!/bin/sh\ncp \"" + fixturePath + "\" \"$1\"\n"
	require.NoError(t, os.WriteFile(scriptPath, []byte(script), 0755))
	require.NoError(t, os.Chmod(scriptPath, 0755))
	return scriptPath
}

func mockEditorVerifyAndReplaceCommand(t *testing.T, checks []string, markdown string) string {
	t.Helper()

	dir := t.TempDir()
	fixturePath := filepath.Join(dir, "fixture.md")
	require.NoError(t, os.WriteFile(fixturePath, []byte(markdown), 0600))

	if runtime.GOOS == "windows" {
		scriptPath := filepath.Join(dir, "editor.cmd")
		var script strings.Builder
		script.WriteString("@echo off\r\n")
		for _, check := range checks {
			script.WriteString("findstr /C:\"")
			script.WriteString(strings.ReplaceAll(check, "\"", "\"\""))
			script.WriteString("\" \"%~1\" >NUL || exit /b 1\r\n")
		}
		script.WriteString("copy /Y \"")
		script.WriteString(fixturePath)
		script.WriteString("\" \"%~1\" >NUL\r\n")
		require.NoError(t, os.WriteFile(scriptPath, []byte(script.String()), 0600))
		return scriptPath
	}

	scriptPath := filepath.Join(dir, "editor.sh")
	var script strings.Builder
	script.WriteString("#!/bin/sh\n")
	for _, check := range checks {
		script.WriteString("grep -F -- '")
		script.WriteString(strings.ReplaceAll(check, "'", "'\"'\"'"))
		script.WriteString("' \"$1\" >/dev/null || exit 1\n")
	}
	script.WriteString("cp \"")
	script.WriteString(fixturePath)
	script.WriteString("\" \"$1\"\n")
	require.NoError(t, os.WriteFile(scriptPath, []byte(script.String()), 0755))
	require.NoError(t, os.Chmod(scriptPath, 0755))
	return scriptPath
}

func mockEditorTouchCommand(t *testing.T, sentinelPath string) string {
	t.Helper()

	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		scriptPath := filepath.Join(dir, "editor.cmd")
		script := "@echo off\r\necho invoked>\"" + sentinelPath + "\"\r\n"
		require.NoError(t, os.WriteFile(scriptPath, []byte(script), 0600))
		return scriptPath
	}

	scriptPath := filepath.Join(dir, "editor.sh")
	script := "#!/bin/sh\ntouch \"" + sentinelPath + "\"\n"
	require.NoError(t, os.WriteFile(scriptPath, []byte(script), 0755))
	require.NoError(t, os.Chmod(scriptPath, 0755))
	return scriptPath
}
