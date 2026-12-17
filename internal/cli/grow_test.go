package cli

import (
	"encoding/json"
	"regexp"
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

func TestGrowCLI_HumanOutput_UsesOptionBPlusLayout(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--start-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir,
		"goal", "add", "alex",
		"--title", "Own roadmap planning",
		"--due", time.Now().AddDate(0, 0, 1).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Captured launch feedback",
		"--category", "feedback",
	))
	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Payments migration",
		"--person", "alex",
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Send promotion packet",
		"--due", time.Now().AddDate(0, 0, -2).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Schedule mentoring sync",
		"--due", time.Now().AddDate(0, 0, 4).Format("2006-01-02"),
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Draft long-term plan",
	))
	require.NoError(t, runRootCmd(dir,
		"actions", "add", "alex",
		"--description", "Archive old task",
	))
	completedID := growActionIDByDescription(t, dir, "Archive old task")
	require.NoError(t, runRootCmd(dir, "actions", "status", completedID, "--status", "completed"))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "alex", "--template", "new-grad"))
	require.NoError(t, runRootCmd(dir,
		"growth", "assess", "alex",
		"--dimension", growFirstDimensionID(t, dir),
		"--rating", "4",
		"--note", "Stronger architecture framing",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "grow", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "GROW Coaching View: Alex Chen")
	assert.True(t, strings.Index(stdout, "\nGOAL\n") < strings.Index(stdout, "\nREALITY\n"))
	assert.True(t, strings.Index(stdout, "\nREALITY\n") < strings.Index(stdout, "\nOPTIONS\n"))
	assert.True(t, strings.Index(stdout, "\nOPTIONS\n") < strings.Index(stdout, "\nWILL\n"))
	assert.Contains(t, stdout, "\nGOAL\n\n- What do you want to achieve?\n")
	assert.Contains(t, stdout, "- What would success look like?")
	assert.Contains(t, stdout, "- How will you know when you've reached it?")
	assert.Contains(t, stdout, "\nREALITY\n\n- Where are you now in relation to this goal?\n")
	assert.Contains(t, stdout, "\nOPTIONS\n\n- What could you do?\n")
	assert.Contains(t, stdout, "\nWILL\n\n- What will you commit to doing?\n")
	assert.Contains(t, stdout, "\n\nGoals:\nOPEN\n")
	assert.Contains(t, stdout, "\n\nGrowth Assessments:\n")
	assert.Contains(t, stdout, "\nRecent Notes (last 30 days):\n")
	assert.Contains(t, stdout, "\n\nActive Initiatives:\n")
	assert.Contains(t, stdout, "\nOpen Actions:\n")
	assert.Contains(t, stdout, "\n\nOnboarding Progress:\n")
	assertLineMatches(
		t,
		stdout,
		"Own roadmap planning",
		`^- \[[[:xdigit:]]{8}\]\s+Own roadmap planning\s+tomorrow$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Technical Depth",
		`^Technical Depth\s+########--  4/5\s+Advanced\s+\d{4}-\d{2}-\d{2}\s+"Stronger architecture framing"$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Captured launch",
		`^\d{4}-\d{2}-\d{2}\s+\[feedback\]\s+\[[[:xdigit:]]{8}\]\s+\[private\]\s+Captured launch$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Payments migration",
		`^- Payments migration\s+\[[[:xdigit:]]{8}\]$`,
	)
	assert.True(t, strings.Index(stdout, "\nWILL\n") < strings.Index(stdout, "\nOpen Actions:\n"))
	assertLineMatches(
		t,
		stdout,
		"Send promotion packet",
		`^\[!!\] Send promotion packet\s+\[[[:xdigit:]]{8}\]\s+2 days\s+\[standalone\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Schedule mentoring sync",
		`^\[-\] Schedule mentoring sync\s+\[[[:xdigit:]]{8}\]\s+in 4 days\s+\[standalone\]\s*$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Draft long-term plan",
		`^\[-\] Draft long-term plan\s+\[[[:xdigit:]]{8}\]\s+\[standalone\]\s*$`,
	)
	assert.NotContains(t, stdout, "Archive old task")
	assert.Contains(t, stdout, "Onboarding Progress")
	assert.NotContains(t, stdout, "Goal — What do you want to achieve?")
	assert.NotContains(t, stdout, "Prompt:")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestGrowCLI_JSONOutput_ReturnsStructuredSections(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "grow", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Alex Chen", payload["person_name"])

	sections, ok := payload["sections"].([]any)
	require.True(t, ok)
	require.Len(t, sections, 4)
	first, ok := sections[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "goal", first["key"])
	assert.NotEmpty(t, first["prompt"])
	second, ok := sections[1].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "reality", second["key"])
	third, ok := sections[2].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "options", third["key"])
	fourth, ok := sections[3].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "will", fourth["key"])
}

func TestGrowCLI_EmptyHumanOutput_ShowsActionableHints(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "grow", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "\nGOAL\n\n- What do you want to achieve?")
	assert.Contains(t, stdout, "\nREALITY\n\n- Where are you now in relation to this goal?")
	assert.Contains(t, stdout, "\nOPTIONS\n\n- What could you do?")
	assert.Contains(t, stdout, "\nWILL\n\n- What will you commit to doing?")
	assert.Contains(t, stdout, "[-] No active goals. Add one: whet goal add \"Alex Chen\" --title \"...\"")
	assert.Contains(
		t,
		stdout,
		"[-] No growth assessments for Alex Chen. Record one: whet growth assess \"Alex Chen\" --dimension ... --rating ...",
	)
	assert.Contains(t, stdout, "[-] No recent notes for Alex Chen. Add one: whet note \"Alex Chen\" \"...\"")
	assert.Contains(
		t,
		stdout,
		"[-] No active initiatives. Create one: whet initiative add --title \"...\" --person \"Alex Chen\"",
	)
	assert.Contains(t, stdout, "[-] No open actions. Create one: whet actions add \"Alex Chen\" --description ...")
	assert.Contains(t, stdout, "[-] No onboarding plan. Start one: whet onboarding assign \"Alex Chen\" --template ...")
	assert.NotContains(t, stdout, "- None.")
	assert.NotContains(t, stdout, "Prompt:")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestWriteGrowHuman_ColorizesDocumentAndSectionHeaders(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	cmd, out := newGoalRenderCmd(renderer)
	doc := &core.GrowDocument{
		Person: testPersonRecordView(&db.Person{Name: "Alex Chen"}),
		Sections: []core.GrowSection{
			{
				Key:    core.GrowSectionOptions,
				Title:  "Options — What could you do?",
				Prompt: "What could you do?",
			},
		},
	}

	require.NoError(t, writeGrowHuman(cmd, doc, nil))
	output := out.String()
	plain := stripANSI(output)

	assert.Contains(t, output, renderer.Colorize("header", "GROW Coaching View: "))
	assert.Contains(t, output, renderer.Colorize("person-name", "Alex Chen"))
	assert.Contains(t, output, renderer.Colorize("header", "OPTIONS"))
	assert.Contains(t, plain, "\n\nOPTIONS\n\n- What could you do?\n")
	assert.NotContains(t, plain, "Options — What could you do?")
}

func TestWriteGrowMilestoneBucket_UsesRendererDates(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      false,
		Unicode:    false,
		DateFormat: "02 Jan 2006",
	})
	cmd, out := newGoalRenderCmd(renderer)

	require.NoError(t, writeGrowMilestoneBucket(cmd, "Upcoming", []*core.OnboardingMilestoneView{
		{
			Title:        "First week check-in",
			ExpectedDate: "2026-05-10",
		},
	}))

	output := out.String()
	assert.Contains(t, output, "Upcoming:\n")
	assert.Contains(t, output, "- First week check-in (10 May 2026)\n")
	assert.NotContains(t, output, "(2026-05-10)")
}

func growActionIDByDescription(t *testing.T, dir string, description string) string {
	t.Helper()

	stdout, _, err := runRootCmdWithOutput(dir, "--json", "actions", "alex")
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	actions, ok := payload["actions"].([]any)
	require.True(t, ok)
	for _, item := range actions {
		action, ok := item.(map[string]any)
		require.True(t, ok)
		if action["description"] == description {
			id, ok := action["id"].(string)
			require.True(t, ok)
			return id
		}
	}
	require.Failf(t, "missing action", "no action with description %q", description)
	return ""
}

func growFirstDimensionID(t *testing.T, dir string) string {
	t.Helper()

	stdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	var dims []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dims))
	require.NotEmpty(t, dims)
	id, ok := dims[0]["id"].(string)
	require.True(t, ok)
	return id
}
