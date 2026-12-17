package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusCLI_DefaultView_HumanAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	nowLocal := time.Now()
	birthdayValue := nowLocal.AddDate(0, 0, 4).Format("01-02")

	require.NoError(t, runRootCmd(dir,
		"goal", "add", "self",
		"--title", "Finish self review",
		"--due", nowLocal.AddDate(0, 0, 8).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"goal", "add", "self",
		"--title", "Plan conference talk",
		"--due", nowLocal.AddDate(0, 0, -1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "self",
		"--description", "Prepare self notes",
		"--owner-kind", "self",
		"--due", nowLocal.AddDate(0, 0, -2).Format("2006-01-02"),
	))

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--next-meeting", nowLocal.AddDate(0, 0, 1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"context", "add", "alex", "--key", "birthday", "--value", birthdayValue,
	))
	require.NoError(t, runRootCmd(dir,
		"goal", "add", "alex",
		"--title", "Ship roadmap",
		"--due", nowLocal.AddDate(0, 0, -1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Send follow-up",
		"--due", nowLocal.AddDate(0, 0, -3).Format("2006-01-02"),
	))

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Morgan Lee",
		"--relationship", "manager",
		"--next-meeting", nowLocal.AddDate(0, 0, 4).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "morgan",
		"--description", "Send career packet",
		"--owner-kind", "self",
		"--due", nowLocal.AddDate(0, 0, -2).Format("2006-01-02"),
	))

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Dana Wu",
		"--relationship", "skip-level",
		"--next-meeting", nowLocal.AddDate(0, 0, 7).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Priya Shah",
		"--relationship", "peer",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	require.NotEmpty(t, lines)
	assert.Equal(t, 70, utf8.RuneCountInString(lines[0]))
	assert.Equal(t, 70, utf8.RuneCountInString(lines[len(lines)-1]))
	assert.Contains(t, lines[0], "whet status")
	assert.Contains(t, lines[0], nowLocal.Format("2006-01-02"))
	assert.True(t, strings.HasPrefix(lines[0], "╭"))
	assert.True(t, strings.HasPrefix(lines[len(lines)-1], "╰"))

	assert.Contains(t, stdout, "SELF")
	assert.Contains(t, stdout, "● 2 open goals")
	assert.Contains(t, stdout, "⚠ Finish self review")
	assert.Contains(t, stdout, "due in 8 days")
	assert.Contains(t, stdout, "✗ Plan conference talk")
	assert.Contains(t, stdout, "1 day overdue")
	assert.Contains(t, stdout, "● 1 overdue action")
	assert.Contains(t, stdout, "✗ Prepare self notes")
	assert.Contains(t, stdout, "2 days overdue")

	assert.Contains(t, stdout, "REPORTS")
	assert.Contains(t, stdout, "Alex Chen")
	assert.Contains(t, stdout, "◆ meeting tomorrow")
	assert.Contains(t, stdout, "✗ 1 overdue goal")
	assert.Contains(t, stdout, "✗ 1 overdue action")
	assert.Contains(t, stdout, "🎂 Birthday in 4 days")
	assert.Contains(t, stdout, "MANAGER")
	assert.Contains(t, stdout, "Morgan Lee")
	assert.Contains(t, stdout, "in 4 days")
	assert.Contains(t, stdout, "SKIP-LEVEL")
	assert.Contains(t, stdout, "Dana Wu")
	assert.Contains(t, stdout, "in 7 days")
	assert.Contains(t, stdout, "PEERS")
	assert.Contains(t, stdout, "Priya Shah")
	assert.Contains(t, stdout, "○ not scheduled")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "relationship", payload["view"])
	require.NotNil(t, payload["self"])
	groups, ok := payload["groups"].([]any)
	require.True(t, ok)
	require.Len(t, groups, 4)
}

func TestStatusCLI_UrgencyView_KeepsSelfFirst(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()

	require.NoError(t, runRootCmd(dir,
		"goal", "add", "self",
		"--title", "Finish self review",
		"--due", now.AddDate(0, 0, -1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, 2).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Send follow-up",
		"--due", now.AddDate(0, 0, -2).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Jordan Kim",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, 5).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Priya Shah",
		"--relationship", "peer",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "status", "--by-urgency")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "SELF")
	assert.Contains(t, stdout, "NEEDS ATTENTION")
	assert.Contains(t, stdout, "UPCOMING")
	assert.Contains(t, stdout, "NOT SCHEDULED")
	assert.Contains(t, stdout, "Alex Chen")
	assert.Contains(t, stdout, "(report)")
	assert.Contains(t, stdout, "Jordan Kim")
	assert.Contains(t, stdout, "Priya Shah")
	assert.Less(t, strings.Index(stdout, "SELF"), strings.Index(stdout, "NEEDS ATTENTION"))

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "status", "--by-urgency")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "urgency", payload["view"])
	require.NotNil(t, payload["self"])
	groups, ok := payload["groups"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, groups)
}

func TestStatusCLI_OverdueNextMeeting_ShowsNeedsAttentionAndOverdueLabel(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	overdueDate := now.AddDate(0, 0, -1).Format("2006-01-02")

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--next-meeting", overdueDate,
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Jordan Kim",
		"--relationship", "manager",
		"--next-meeting", now.AddDate(0, 0, 4).Format("2006-01-02"),
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Alex Chen")
	assert.Contains(t, stdout, "⚠ meeting yesterday")
	assert.Contains(t, stdout, "Next meeting overdue since yesterday")

	stdout, stderr, err = runRootCmdWithOutput(dir, "status", "--by-urgency")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "NEEDS ATTENTION")
	assert.Contains(t, stdout, "Alex Chen")
	assert.Contains(t, stdout, "Next meeting overdue since yesterday")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "relationship", payload["view"])
	assert.Equal(t, "needs-attention", findStatusPerson(t, payload["groups"], "Alex Chen")["urgency"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "status", "--by-urgency")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "urgency", payload["view"])
	assert.Equal(t, "needs-attention", findStatusPerson(t, payload["groups"], "Alex Chen")["urgency"])
}

func TestStatusCLI_OverdueOnboardingMilestone_ShowsNeedsAttention(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--start-date", "2026-03-01",
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "template", "add", "--name", "mini-ramp"))
	require.NoError(t, runRootCmd(dir,
		"onboarding", "template", "milestone", "add", "mini-ramp",
		"--title", "Meet mentor",
		"--category", "Relationships",
		"--days", "1",
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "alex", "--template", "mini-ramp"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Alex Chen")
	assert.Contains(t, stdout, "✗ 1 overdue onboarding milestone")

	stdout, stderr, err = runRootCmdWithOutput(dir, "status", "--by-urgency")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "NEEDS ATTENTION")
	assert.Contains(t, stdout, "✗ 1 overdue onboarding milestone")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	person := findStatusPerson(t, payload["groups"], "Alex Chen")
	assert.Equal(t, "needs-attention", person["urgency"])
	assert.Equal(t, float64(1), person["overdue_onboarding_milestones"])
}

func TestStatusCLI_ASCIIFallback_UsesASCIIBordersAndSymbols(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, 1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Priya Shah",
		"--relationship", "peer",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	lines := strings.Split(strings.TrimRight(stdout, "\n"), "\n")
	require.NotEmpty(t, lines)
	assert.True(t, strings.HasPrefix(lines[0], "+"))
	assert.True(t, strings.HasPrefix(lines[len(lines)-1], "+"))
	assert.Contains(t, stdout, "[>] meeting tomorrow")
	assert.Contains(t, stdout, "[ ] not scheduled")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestStatusCLI_LongNamesClipWithoutShiftingMeetingColumn(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, 1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alexandria Catherine",
		"--relationship", "report",
		"--next-meeting", now.AddDate(0, 0, 1).Format("2006-01-02"),
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	shortLine := findStatusOutputLine(t, stdout, "Alex Chen")
	longLine := findStatusOutputLine(t, stdout, "Alexandria")

	assert.NotContains(t, stdout, "Alexandria Catherine")
	assert.Equal(t, strings.Index(shortLine, "[>] meeting"), strings.Index(longLine, "[>] meeting"))
}

func TestStatusAndPersonListCLI_NonUTCMeetingCellsMatch(t *testing.T) {
	runWithLocalClockLocation(t, "Pacific/Auckland", func() {
		dir := initPersonDataDir(t)
		writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
		now := time.Now()

		for _, tc := range []struct {
			name         string
			relationship string
			meetingDate  string
		}{
			{name: "Over Due", relationship: "report", meetingDate: now.AddDate(0, 0, -1).Format("2006-01-02")},
			{name: "Today Case", relationship: "report", meetingDate: now.Format("2006-01-02")},
			{name: "Soon Case", relationship: "manager", meetingDate: now.AddDate(0, 0, 2).Format("2006-01-02")},
			{name: "No Schedule", relationship: "peer"},
		} {
			args := []string{
				"person", "add",
				"--name", tc.name,
				"--relationship", tc.relationship,
				"--role", "Engineer",
			}
			if tc.meetingDate != "" {
				args = append(args, "--next-meeting", tc.meetingDate)
			}
			require.NoError(t, runRootCmd(dir, args...))
		}

		statusOut, statusErr, err := runRootCmdWithOutput(dir, "status")
		require.NoError(t, err)
		assert.Empty(t, statusErr)
		personOut, personErr, err := runRootCmdWithOutput(dir, "person", "list")
		require.NoError(t, err)
		assert.Empty(t, personErr)

		for _, name := range []string{"Over Due", "Today Case", "Soon Case", "No Schedule"} {
			assert.Equal(t, meetingCellForPerson(t, statusOut, name), meetingCellForPerson(t, personOut, name), name)
		}
	})
}

func TestStatusCLI_EmptyDashboard_ShowsAddPersonHintAndJSONRemainsUnchanged(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir, "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "whet status")
	assert.Contains(t, stdout, "● No people tracked yet. Add one: whet person add --name ...")
	assert.NotContains(t, stdout, "SELF")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "relationship", payload["view"])
	groups, ok := payload["groups"].([]any)
	require.True(t, ok)
	assert.Empty(t, groups)
}

func TestStatusCLI_DefaultView_RightAlignsMeetingCellsWithinCard(t *testing.T) {
	dir := initPersonDataDir(t)
	now := time.Now()
	writeStatusConfig(t, dir, "[display]\ncolor = true\nunicode = false\ndate_format = \"02 Jan 2006\"\n")

	for _, person := range []struct {
		name         string
		match        string
		relationship string
		nextMeeting  string
	}{
		{
			name:         "Alex Chen",
			match:        "Alex Chen",
			relationship: "report",
			nextMeeting:  now.AddDate(0, 0, 1).Format("2006-01-02"),
		},
		{
			name:         "Jordan Kim",
			match:        "Jordan Kim",
			relationship: "manager",
			nextMeeting:  now.AddDate(0, 0, -1).Format("2006-01-02"),
		},
		{
			name:         "Alexandria Carver-Long",
			match:        "Alexandria",
			relationship: "skip-level",
			nextMeeting:  now.AddDate(0, 0, 10).Format("2006-01-02"),
		},
		{
			name:         "Li",
			match:        "Li",
			relationship: "peer",
		},
	} {
		args := []string{
			"person", "add",
			"--name", person.name,
			"--relationship", person.relationship,
		}
		if person.nextMeeting != "" {
			args = append(args, "--next-meeting", person.nextMeeting)
		}
		require.NoError(t, runRootCmd(dir, args...))
	}

	stdout, stderr, err := runRootCmdWithOutput(dir, "status")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	cases := []struct {
		name          string
		match         string
		wantCell      string
		wantNameExact string
	}{
		{
			name:          "Alex Chen",
			match:         "Alex Chen",
			wantCell:      "[>] meeting tomorrow",
			wantNameExact: "Alex Chen",
		},
		{
			name:          "Jordan Kim",
			match:         "Jordan Kim",
			wantCell:      "[!] meeting yesterday",
			wantNameExact: "Jordan Kim",
		},
		{
			name:          "Alexandria Carver-Long",
			match:         "Alexandria",
			wantCell:      "[>] meeting in 10 days",
			wantNameExact: "Alexandria Carv...",
		},
		{
			name:          "Li",
			match:         "Li",
			wantCell:      "[ ] not scheduled",
			wantNameExact: "Li",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			line := findStatusOutputLine(t, stdout, tc.match)
			plain := stripStatusANSI(line)

			assert.Len(t, []rune(plain), 70)
			assert.True(t, strings.HasSuffix(plain, tc.wantCell), plain)
			assert.Contains(t, plain, tc.wantNameExact)
		})
	}
}

func writeStatusConfig(t *testing.T, dir string, body string) {
	t.Helper()
	configPath := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(configPath, []byte(body), 0o600))
}

func findStatusPerson(t *testing.T, rawGroups any, name string) map[string]any {
	t.Helper()
	groups, ok := rawGroups.([]any)
	require.True(t, ok)
	for _, rawGroup := range groups {
		group, ok := rawGroup.(map[string]any)
		require.True(t, ok)
		people, ok := group["people"].([]any)
		require.True(t, ok)
		for _, rawPerson := range people {
			person, ok := rawPerson.(map[string]any)
			require.True(t, ok)
			if person["person_name"] == name {
				return person
			}
		}
	}
	t.Fatalf("person %q not found in status groups", name)
	return nil
}

func meetingCellForPerson(t *testing.T, output string, name string) string {
	t.Helper()
	line := findStatusOutputLine(t, output, name)
	for _, marker := range []string{"[!] meeting", "[>] meeting", "[ ] not scheduled"} {
		if idx := strings.Index(line, marker); idx >= 0 {
			return strings.TrimSpace(line[idx:])
		}
	}
	t.Fatalf("meeting cell for %q not found in line %q", name, line)
	return ""
}

func findStatusOutputLine(t *testing.T, output string, needle string) string {
	t.Helper()
	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}
	t.Fatalf("line containing %q not found", needle)
	return ""
}

func stripStatusANSI(value string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(value, "")
}
