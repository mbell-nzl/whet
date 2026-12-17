package cli

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestGoalCLI_AddViewAndStatusJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"goal", "add", "alex",
		"--title", "Own Q3 roadmap",
		"--description", "Draft and align the roadmap",
		"--due", "2099-04-10",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	assert.Equal(t, "Alex Chen", created["person_name"])
	assert.Equal(t, "Own Q3 roadmap", created["title"])
	assert.Equal(t, "Draft and align the roadmap", created["description"])
	assert.Equal(t, "open", created["status"])
	assert.Equal(t, "2099-04-10", created["due_date"])
	assert.NotEmpty(t, created["created_at"])

	goalID, ok := created["id"].(string)
	require.True(t, ok)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "goal", "view", goalID)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var viewed map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &viewed))
	assert.Equal(t, goalID, viewed["id"])
	assert.Equal(t, "Alex Chen", viewed["person_name"])
	assert.Equal(t, "Own Q3 roadmap", viewed["title"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "goal", "status", goalID, "--status", "in-progress")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var updated map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &updated))
	assert.Equal(t, "in-progress", updated["status"])
	_, hasCompletedAt := updated["completed_at"]
	assert.False(t, hasCompletedAt)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "goal", "status", goalID, "--status", "completed")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	require.NoError(t, json.Unmarshal([]byte(stdout), &updated))
	assert.Equal(t, "completed", updated["status"])
	assert.NotEmpty(t, updated["completed_at"])
}

func TestGoalCLI_ListShowsGroupedPolishedRowsAndSupportsSelf(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	dueSoon := time.Now().AddDate(0, 0, 5).Format("2006-01-02")
	overdue := time.Now().AddDate(0, 0, -3).Format("2006-01-02")
	farFuture := time.Now().AddDate(0, 0, 21).Format("2006-01-02")

	openJSON, _, err := runRootCmdWithOutput(dir,
		"--json",
		"goal", "add", "alex",
		"--title", "Roadmap draft",
		"--due", dueSoon,
	)
	require.NoError(t, err)

	inProgressJSON, _, err := runRootCmdWithOutput(dir,
		"--json",
		"goal", "add", "alex",
		"--title", "Review packet",
		"--due", overdue,
	)
	require.NoError(t, err)

	completedJSON, _, err := runRootCmdWithOutput(dir,
		"--json",
		"goal", "add", "alex",
		"--title", "Complete certification",
		"--due", farFuture,
	)
	require.NoError(t, err)

	require.NoError(t, runRootCmd(dir, "goal", "add", "self", "--title", "Ship self-review"))

	inProgressID := decodeGoalID(t, inProgressJSON)
	completedID := decodeGoalID(t, completedJSON)
	require.NoError(t, runRootCmd(dir, "goal", "status", inProgressID[:8], "--status", "in-progress"))
	require.NoError(t, runRootCmd(dir, "goal", "status", completedID[:8], "--status", "completed"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "goal", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Goals for Alex Chen:")
	assert.Contains(t, stdout, "OPEN")
	assert.Contains(t, stdout, "IN PROGRESS")
	assert.Contains(t, stdout, "COMPLETED")
	assert.NotContains(t, stdout, "approaching-due")
	assert.NotContains(t, stdout, "overdue")

	assertLineMatches(
		t,
		stdout,
		"Roadmap draft",
		`^- \[[[:xdigit:]]{8}\]\s+Roadmap draft\s+in 5 days$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Review packet",
		`^- \[[[:xdigit:]]{8}\]\s+Review packet\s+3 days ago$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Complete certification",
		`^- \[[[:xdigit:]]{8}\]\s+Complete certification\s+\d{2} [A-Z][a-z]{2} \d{4}$`,
	)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "goal", "list", "self")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Test User", payload["person_name"])
	goals, ok := payload["goals"].([]any)
	require.True(t, ok)
	require.Len(t, goals, 1)

	assert.NotEmpty(t, decodeGoalID(t, openJSON))
}

func TestGoalCLI_HumanOutputUsesShortIDsInListsAndFullUUIDInView(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"goal", "add", "alex",
		"--title", "Own Q3 roadmap",
		"--due", time.Now().AddDate(0, 0, 1).Format("2006-01-02"),
	)
	require.NoError(t, err)

	goalID := decodeGoalID(t, stdout)
	shortID := goalID[:8]

	stdout, stderr, err := runRootCmdWithOutput(dir, "goal", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "["+shortID+"]")

	stdout, stderr, err = runRootCmdWithOutput(dir, "goal", "view", shortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.True(t, strings.HasPrefix(stdout, display.PadRight("ID:", 12)+" "+goalID+"\n"))
	assert.Contains(t, stdout, "Person:      Alex Chen")
	assert.Contains(t, stdout, "Title:       Own Q3 roadmap")
	assert.Contains(t, stdout, "Status:      open")
	assert.Contains(t, stdout, "Due date:    ")
	assert.Contains(t, stdout, "[tomorrow]")
	assert.Contains(t, stdout, "Created:     ")
	assert.Contains(t, stdout, "Updated:     ")
	assert.NotContains(t, stdout, "Description:")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "goal", "status", shortID, "--status", "completed")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "[OK] Goal status updated: \"Own Q3 roadmap\" [completed]\n", stdout)
}

func TestGoalCLI_ListEmpty_ShowsActionableHint(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "goal", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(
		t,
		"Goals for Alex Chen:\n[-] No goals for Alex Chen. Add one: whet goal add \"Alex Chen\" --title \"...\"\n",
		stdout,
	)
}

func TestGoalCLI_RejectsInvalidStatusAndDueDate(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	_, stderr, err := runRootCmdWithOutput(dir,
		"goal", "add", "alex",
		"--title", "Own Q3 roadmap",
		"--due", "04/10/2026",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "due date")

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"goal", "add", "alex",
		"--title", "Valid Goal",
	)
	require.NoError(t, err)

	goalID := decodeGoalID(t, stdout)

	_, stderr, err = runRootCmdWithOutput(dir, "goal", "status", goalID, "--status", "done")
	require.Error(t, err)
	assert.Contains(t, stderr, "status")
}

func TestWriteGoalListHuman_RenderPaths(t *testing.T) {
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	cmd, out := newGoalRenderCmd(renderer)
	view := &core.GoalListView{
		Person: testPersonRecordView(&db.Person{Name: "Alex Chen"}),
		Goals: []core.GoalEntry{
			{
				Goal: testGoalRecordView(&db.Goal{
					ID:         "a1b2c3d4-1111-2222-3333-444455556666",
					Title:      "Fix launch checklist",
					Status:     "open",
					DueDate:    "2026-04-21",
					CreatedAt:  now,
					UpdatedAt:  now,
					PersonName: "Alex Chen",
				}),
				DueState: core.DueStateApproachingDue,
			},
			{
				Goal: testGoalRecordView(&db.Goal{
					ID:         "b2c3d4e5-1111-2222-3333-444455556666",
					Title:      "Recover hiring plan",
					Status:     "in_progress",
					DueDate:    "2026-04-16",
					CreatedAt:  now,
					UpdatedAt:  now,
					PersonName: "Alex Chen",
				}),
				DueState: core.DueStateOverdue,
			},
			{
				Goal: testGoalRecordView(&db.Goal{
					ID:         "c3d4e5f6-1111-2222-3333-444455556666",
					Title:      "Archive old objective",
					Status:     "completed",
					DueDate:    "2026-05-20",
					CreatedAt:  now,
					UpdatedAt:  now,
					PersonName: "Alex Chen",
				}),
				DueState: core.DueStateNone,
			},
		},
	}

	require.NoError(t, writeGoalListHuman(cmd, view, renderer, now))
	output := out.String()
	plain := stripANSI(output)

	assert.Contains(t, output, renderer.ColorCode("header"))
	assert.Contains(t, plain, "Goals for Alex Chen:")
	assert.Contains(t, plain, "OPEN")
	assert.Contains(t, plain, "IN PROGRESS")
	assert.Contains(t, plain, "COMPLETED")
	assertLineMatches(
		t,
		plain,
		"Fix launch checklist",
		`^- \[[[:xdigit:]]{8}\]\s+Fix launch checklist\s+in 2 days$`,
	)
	assertLineMatches(
		t,
		plain,
		"Recover hiring plan",
		`^- \[[[:xdigit:]]{8}\]\s+Recover hiring plan\s+3 days ago$`,
	)
	assert.True(t, strings.Contains(output, renderer.ColorCode("approaching")))
	assert.True(t, strings.Contains(output, renderer.ColorCode("overdue")))
}

func TestWriteGoalEntriesHuman_UsesLabelRole(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	cmd, out := newGoalRenderCmd(renderer)

	require.NoError(t, writeGoalEntriesHuman(cmd, []core.GoalEntry{
		{
			Goal: testGoalRecordView(&db.Goal{
				ID:     "a1b2c3d4-1111-2222-3333-444455556666",
				Title:  "Roadmap draft",
				Status: "open",
			}),
		},
	}, renderer))

	output := out.String()
	plain := stripANSI(output)

	assert.Contains(t, output, renderer.Colorize("label", "[a1b2c3d4]"))
	assert.Contains(t, plain, "- [a1b2c3d4] [open] Roadmap draft")
}

func TestWriteGoalHuman_UsesDetailViewLayoutAndOmitsEmptyDescription(t *testing.T) {
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    false,
		DateFormat: "2006-01-02",
	})
	cmd, out := newGoalRenderCmd(renderer)
	goal := &db.Goal{
		ID:         "a1b2c3d4-1111-2222-3333-444455556666",
		PersonName: "Alex Chen",
		Title:      "Own Q3 roadmap",
		Status:     "open",
		DueDate:    "2026-04-20",
		CreatedAt:  now.Add(-48 * time.Hour),
		UpdatedAt:  now,
	}

	require.NoError(t, writeGoalHuman(cmd, testGoalRecordView(goal), core.DueStateApproachingDue, renderer, now))
	output := out.String()
	plain := stripANSI(output)

	assert.True(t, strings.HasPrefix(plain, display.PadRight("ID:", 12)+" "+goal.ID+"\n"))
	assert.Contains(t, plain, "Person:      Alex Chen")
	assert.Contains(t, plain, "Title:       Own Q3 roadmap")
	assert.Contains(t, plain, "Status:      open")
	assert.Contains(t, plain, "Due date:    2026-04-20 [tomorrow]")
	assert.Contains(t, plain, "Created:     2026-04-17")
	assert.Contains(t, plain, "Updated:     2026-04-19")
	assert.NotContains(t, plain, "Description:")
	assert.Contains(t, output, renderer.ColorCode("approaching"))
}

func decodeGoalID(t *testing.T, raw string) string {
	t.Helper()

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &payload))
	goalID, ok := payload["id"].(string)
	require.True(t, ok)
	return goalID
}

func newGoalRenderCmd(renderer display.Renderer) (*cobra.Command, *bytes.Buffer) {
	out := new(bytes.Buffer)
	cmd := &cobra.Command{}
	cmd.SetOut(out)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetContext(context.WithValue(
		context.Background(),
		displayContextKey{},
		&commandRenderers{stdout: renderer, stderr: renderer},
	))
	return cmd, out
}
