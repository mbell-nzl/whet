package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnboardingTemplateCLI_ListViewAddDuplicateAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir, "onboarding", "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "new-grad")
	assert.Contains(t, stdout, "experienced-hire")
	assert.Contains(t, stdout, "[built-in]")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "onboarding", "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var listed []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &listed))
	require.NotEmpty(t, listed)
	assert.Equal(t, "experienced-hire", listed[0]["name"])
	assert.Equal(t, float64(12), listed[0]["milestone_count"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "onboarding", "template", "view", "new-grad")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Onboarding template: new-grad")
	assert.Contains(t, stdout, "Meet all immediate team members")
	assert.Contains(t, stdout, "Relationships")
	assert.Contains(t, stdout, "day 5")

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"--json",
		"onboarding", "template", "add",
		"--name", "manager-ramp",
		"--description", "Ramp plan for line managers",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	assert.Equal(t, "manager-ramp", created["name"])
	assert.Equal(t, float64(0), created["milestone_count"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "onboarding", "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "manager-ramp")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "onboarding", "template", "view", "new-grad")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var viewed map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &viewed))
	assert.Equal(t, "new-grad", viewed["name"])
	viewMilestones, ok := viewed["milestones"].([]any)
	require.True(t, ok)
	require.Len(t, viewMilestones, 12)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"--json",
		"onboarding", "template", "duplicate", "new-grad",
		"--name", "new-grad-copy",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var duplicated map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &duplicated))
	assert.Equal(t, "new-grad-copy", duplicated["name"])
	milestones, ok := duplicated["milestones"].([]any)
	require.True(t, ok)
	require.Len(t, milestones, 12)

	_, stderr, err = runRootCmdWithOutput(dir,
		"onboarding", "template", "add",
		"--name", "NEW-GRAD",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "already exists")

	_, stderr, err = runRootCmdWithOutput(dir, "onboarding", "template", "add")
	require.Error(t, err)
	assert.Contains(t, stderr, "template name is required")
}

func TestOnboardingTemplateCLI_UpdateAndMilestoneCommands(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"onboarding", "template", "update", "new-grad",
		"--name", "grad-ramp",
		"--description", "Graduate ramp plan",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Onboarding template updated: grad-ramp\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "template", "milestone", "add", "grad-ramp",
		"--title", "Meet buddy",
		"--description", "Pair with onboarding buddy",
		"--category", "Relationships",
		"--days", "1",
		"--sort-order", "1",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Onboarding milestone added to grad-ramp: Meet buddy\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "onboarding", "template", "view", "grad-ramp")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Onboarding template: grad-ramp")
	assert.Contains(t, stdout, "Meet buddy")
	assert.Contains(t, stdout, "Relationships")
	assert.Regexp(t, regexp.MustCompile(`[0-9a-f]{8}`), stdout)

	milestoneID := firstOnboardingMilestoneShortID(t, stdout)

	stdout, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "template", "milestone", "update", milestoneID,
		"--title", "Meet onboarding buddy",
		"--description", "Schedule the intro in week one",
		"--category", "People",
		"--days", "2",
		"--sort-order", "2",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Onboarding milestone updated")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "onboarding", "template", "view", "grad-ramp")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var viewed map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &viewed))
	assert.Equal(t, "grad-ramp", viewed["name"])
	milestones, ok := viewed["milestones"].([]any)
	require.True(t, ok)
	require.GreaterOrEqual(t, len(milestones), 2)
	firstMilestone, ok := milestones[0].(map[string]any)
	require.True(t, ok)
	secondMilestone, ok := milestones[1].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Meet all immediate team members", firstMilestone["title"])
	assert.Equal(t, "Meet onboarding buddy", secondMilestone["title"])

	stdout, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "template", "milestone", "remove", milestoneID,
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Onboarding milestone removed")

	stdout, stderr, err = runRootCmdWithOutput(dir, "onboarding", "template", "view", "grad-ramp")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.NotContains(t, stdout, "Meet onboarding buddy")

	_, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "template", "milestone", "add", "grad-ramp",
		"--title", "   ",
		"--category", "People",
		"--days", "1",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "milestone title is required")

	_, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "template", "milestone", "update", "missing",
		"--days", "-1",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "not found")

	_, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "template", "milestone", "remove", "missing",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "not found")
}

func TestOnboardingCLI_AssignAndViewPlan(t *testing.T) {
	dir := initPersonDataDir(t)

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--start-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Jordan Kim",
		"--relationship", "report",
	))

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"onboarding", "assign", "alex",
		"--template", "new-grad",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Onboarding plan assigned: Alex Chen -> new-grad\n", stdout)

	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
	stdout, stderr, err = runRootCmdWithOutput(dir, "onboarding", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Onboarding plan: Alex Chen")
	assert.Contains(t, stdout, "Template: new-grad")
	assert.Contains(t, stdout, "Progress: 0/12 completed")
	assert.Contains(t, stdout, "Created:")
	assert.Contains(t, stdout, "MILESTONES")
	assert.NotContains(t, stdout, "2026-04-06")
	assertLineMatches(
		t,
		stdout,
		"Meet all immediate team members",
		`^\[!!\] \[[[:xdigit:]]{8}\]\s+Meet all immediate team members\s+pending\s+06 Apr 2026\s+\([0-9]+ days overdue\)$`,
	)
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "onboarding", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	person, ok := payload["person"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Alex Chen", person["name"])
	plan, ok := payload["plan"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "new-grad", plan["template_name"])
	assert.Equal(t, float64(12), plan["milestone_count"])
	assert.Equal(t, float64(0), plan["completed_count"])

	_, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "assign", "alex",
		"--template", "new-grad",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "already has an active onboarding plan")

	_, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "assign", "jordan",
		"--template", "new-grad",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "has no start date")

	_, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "assign", "self",
		"--template", "new-grad",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "self cannot have an onboarding plan")
}

func TestOnboardingCLI_ViewPlanDashboard_CompletedAndUrgencyStyling(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	now := time.Now()
	completedAt := now.Add(-2 * time.Hour)
	output := renderOnboardingPlanForTest(t, renderer, &core.OnboardingPlanView{
		Person: testPersonRecordView(&db.Person{Name: "Alex Chen"}),
		Plan: testOnboardingPlanRecordView(&db.OnboardingPlan{
			ID:           "plan-1",
			TemplateName: "mini-ramp",
			Status:       "active",
			CreatedAt:    time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
			Milestones: []*db.OnboardingMilestone{
				{
					ID:            "aaaaaaaa-1111-2222-3333-444455556666",
					Title:         "Complete setup",
					ExpectedDate:  now.AddDate(0, 0, -3).Format("2006-01-02"),
					Status:        "completed",
					CompletedAt:   &completedAt,
					LinkedNoteIDs: []string{"note-1"},
					SortOrder:     1,
				},
				{
					ID:           "bbbbbbbb-1111-2222-3333-444455556666",
					Title:        "Overdue setup",
					ExpectedDate: now.AddDate(0, 0, -1).Format("2006-01-02"),
					Status:       "pending",
					SortOrder:    2,
				},
				{
					ID:           "cccccccc-1111-2222-3333-444455556666",
					Title:        "Soon setup",
					ExpectedDate: now.AddDate(0, 0, 2).Format("2006-01-02"),
					Status:       "pending",
					SortOrder:    3,
				},
			},
		}),
		CompletedMilestones: 1,
		PendingMilestones:   2,
	})

	assert.Contains(t, output, renderer.Colorize("header", "Onboarding plan: "))
	assert.Contains(t, output, renderer.Colorize("person-name", "Alex Chen"))
	assert.Contains(t, output, renderer.Colorize("header", "MILESTONES"))
	completedLine := findLineContaining(t, output, "Complete setup")
	overdueLine := findLineContaining(t, output, "Overdue setup")
	approachingLine := findLineContaining(t, output, "Soon setup")

	assert.True(t, strings.HasPrefix(completedLine, renderer.Colorize("completed", renderer.Symbol("success"))))
	assert.False(t, strings.HasPrefix(completedLine, renderer.ColorCode("overdue")))
	assert.False(t, strings.HasPrefix(completedLine, renderer.ColorCode("approaching")))
	assert.Contains(t, completedLine, "[aaaaaaaa]")
	assert.Contains(t, completedLine, "completed")
	assert.Contains(t, completedLine, "1 linked note")
	assert.NotContains(t, completedLine, "2026-")

	assert.True(t, strings.HasPrefix(overdueLine, renderer.ColorCode("overdue")))
	assert.Contains(t, stripANSI(overdueLine), "[bbbbbbbb]")
	assert.Contains(t, stripANSI(overdueLine), "1 day overdue")

	assert.True(t, strings.HasPrefix(approachingLine, renderer.ColorCode("approaching")))
	assert.Contains(t, stripANSI(approachingLine), "[cccccccc]")
	assert.Contains(t, stripANSI(approachingLine), "in 2 days")
}

func TestOnboardingCLI_ViewPlanDashboard_ProgressColorization(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name      string
		color     bool
		completed int
		total     int
		want      string
	}{
		{
			name:      "complete plan wraps full progress string",
			color:     true,
			completed: 1,
			total:     1,
			want:      "1/1 completed",
		},
		{
			name:      "partial plan leaves progress uncolored",
			color:     true,
			completed: 1,
			total:     2,
			want:      "1/2 completed",
		},
		{
			name:      "empty plan leaves progress uncolored",
			color:     true,
			completed: 0,
			total:     0,
			want:      "0/0 completed",
		},
		{
			name:      "color disabled keeps plain progress",
			color:     false,
			completed: 1,
			total:     1,
			want:      "1/1 completed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			renderer := display.NewRenderer(config.Config{
				Color:      tc.color,
				Unicode:    true,
				DateFormat: "02 Jan 2006",
			})
			output := renderOnboardingPlanForTest(t, renderer, onboardingPlanViewForProgressTest(now, tc.completed, tc.total))
			progressLine := findLineContaining(t, output, "Progress:")

			assert.Contains(t, stripANSI(progressLine), "Progress: "+tc.want)
			if tc.color && tc.completed == tc.total && tc.total > 0 {
				assert.Contains(
					t,
					progressLine,
					renderer.Colorize("label", "Progress:")+" "+renderer.Colorize("completed", tc.want),
				)
				return
			}
			if tc.color {
				assert.NotContains(t, progressLine, renderer.ColorCode("completed"))
			} else {
				assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), progressLine)
			}
		})
	}
}

func TestOnboardingCLI_CompleteMilestoneWithLinkedNotes(t *testing.T) {
	dir := initPersonDataDir(t)
	today := time.Now().Format("2006-01-02")

	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--start-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Mentor intro captured",
	))
	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "note", "list", "--person", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var noteList map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &noteList))
	notes, ok := noteList["notes"].([]any)
	require.True(t, ok)
	require.Len(t, notes, 1)
	noteItem, ok := notes[0].(map[string]any)
	require.True(t, ok)
	noteID, ok := noteItem["id"].(string)
	require.True(t, ok)

	require.NoError(t, runRootCmd(dir, "onboarding", "template", "add", "--name", "mini-ramp"))
	require.NoError(t, runRootCmd(dir,
		"onboarding", "template", "milestone", "add", "mini-ramp",
		"--title", "Meet buddy",
		"--category", "Relationships",
		"--days", "1",
	))
	require.NoError(t, runRootCmd(dir,
		"onboarding", "template", "milestone", "add", "mini-ramp",
		"--title", "Ship tiny fix",
		"--category", "Technical",
		"--days", "2",
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "alex", "--template", "mini-ramp"))

	stdout, stderr, err = runRootCmdWithOutput(dir, "onboarding", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	milestoneID := firstOnboardingMilestoneShortID(t, stdout)

	stdout, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "complete", "alex", milestoneID,
		"--note-id", noteID[:8],
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "\u2713 Onboarding milestone completed: Alex Chen -> Meet buddy")

	stdout, stderr, err = runRootCmdWithOutput(dir, "onboarding", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "completed "+today)
	assert.Contains(t, stdout, "1 linked note")
	assertLineMatches(t, stdout, "Meet buddy", `^✓ \[[[:xdigit:]]{8}\]\s+Meet buddy\s+completed\s+completed `+today)

	_, stderr, err = runRootCmdWithOutput(
		dir,
		"onboarding", "complete", "alex", milestoneID,
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "already completed")

	secondMilestoneID := lastOnboardingMilestoneShortID(t, stdout)
	require.NotEqual(t, milestoneID, secondMilestoneID)
	require.NoError(t, runRootCmd(dir, "onboarding", "complete", "alex", secondMilestoneID))

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "onboarding", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	plan, ok := payload["plan"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "completed", plan["status"])
	assert.Equal(t, float64(2), plan["completed_count"])
	assert.Equal(t, float64(0), plan["pending_count"])
	milestones, ok := plan["milestones"].([]any)
	require.True(t, ok)
	require.Len(t, milestones, 2)
	firstMilestone, ok := milestones[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "completed", firstMilestone["status"])
	assert.Equal(t, []any{noteID}, firstMilestone["linked_note_ids"])
}

func TestOnboardingCLI_ViewWithoutPlan_ShowsHumanHintAndKeepsJSONError(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--relationship", "report",
		"--start-date", "2026-04-01",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "onboarding", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "● No onboarding plan. Start one: whet onboarding assign \"Alex Chen\" --template ...\n", stdout)

	_, stderr, err = runRootCmdWithOutput(dir, "--json", "onboarding", "view", "alex")
	require.Error(t, err)
	assert.Contains(t, stderr, "Alex Chen has no onboarding plan")
}

func TestOnboardingTemplateList_PolishedHeader(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")

	stdout, stderr, err := runRootCmdWithOutput(dir, "onboarding", "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Header must be uppercase (§3.1), not bare "Onboarding templates:"
	assert.Contains(t, stdout, "ONBOARDING TEMPLATES")
	assert.NotContains(t, stdout, "Onboarding templates:")
	assert.Contains(t, stdout, "new-grad")
}

func TestOnboardingTemplateList_Empty_ShowsActionableHint(t *testing.T) {
	// Empty state only reachable via direct function call; built-in templates
	// always exist.  Use direct call approach.
	out := new(bytes.Buffer)
	cmd := &cobra.Command{Use: "test"}
	cmd.SetOut(out)
	err := writeOnboardingTemplateListHuman(cmd, nil)
	require.NoError(t, err)

	// Must use renderActionableHint, not "No onboarding templates found."
	assert.NotContains(t, out.String(), "No onboarding templates found.")
	assert.Contains(t, out.String(), "whet onboarding template add")
}

func TestOnboardingTemplateView_PolishedDetail(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir, "onboarding", "template", "view", "new-grad")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// §3.2: full template name prominently on first line
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	assert.True(t, strings.Contains(lines[0], "new-grad"), "first line should contain template name: %s", lines[0])
}

func firstOnboardingMilestoneShortID(t *testing.T, output string) string {
	t.Helper()
	match := regexp.MustCompile(`[0-9a-f]{8}`).FindString(output)
	require.NotEmpty(t, match)
	return match
}

func lastOnboardingMilestoneShortID(t *testing.T, output string) string {
	t.Helper()
	matches := regexp.MustCompile(`[0-9a-f]{8}`).FindAllString(output, -1)
	require.GreaterOrEqual(t, len(matches), 2)
	return matches[len(matches)-1]
}

func renderOnboardingPlanForTest(
	t *testing.T,
	renderer display.Renderer,
	view *core.OnboardingPlanView,
) string {
	t.Helper()

	out := new(bytes.Buffer)
	cmd := &cobra.Command{Use: "test"}
	cmd.SetOut(out)
	cmd.SetContext(context.WithValue(context.Background(), displayContextKey{}, &renderer))
	require.NoError(t, writeOnboardingPlanHuman(cmd, view))

	return out.String()
}

func onboardingPlanViewForProgressTest(
	now time.Time,
	completedCount int,
	totalCount int,
) *core.OnboardingPlanView {
	milestones := make([]*db.OnboardingMilestone, 0, totalCount)
	for index := range totalCount {
		status := "pending"
		var completedAt *time.Time
		if index < completedCount {
			status = "completed"
			completedAt = &now
		}
		milestones = append(milestones, &db.OnboardingMilestone{
			ID:           fmt.Sprintf("%08d-1111-2222-3333-444455556666", index+1),
			Title:        fmt.Sprintf("Milestone %d", index+1),
			ExpectedDate: now.Format("2006-01-02"),
			Status:       status,
			CompletedAt:  completedAt,
			SortOrder:    index + 1,
		})
	}
	return &core.OnboardingPlanView{
		Person: testPersonRecordView(&db.Person{Name: "Alex Chen"}),
		Plan: testOnboardingPlanRecordView(&db.OnboardingPlan{
			ID:           "plan-1",
			TemplateName: "mini-ramp",
			Status:       "active",
			CreatedAt:    time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
			Milestones:   milestones,
		}),
		CompletedMilestones: completedCount,
		PendingMilestones:   totalCount - completedCount,
	}
}
