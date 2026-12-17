package cli

import (
	"bytes"
	"context"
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

func TestPersonNameRoleFormatsColorAndPlainText(t *testing.T) {
	testCases := []struct {
		name     string
		renderer display.Renderer
		want     string
	}{
		{
			name:     "color enabled",
			renderer: display.Renderer{Color: true},
			want:     "\033[1;36mAlex Chen\033[0m",
		},
		{
			name:     "color disabled",
			renderer: display.Renderer{Color: false},
			want:     "Alex Chen",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, formatPersonName(tc.renderer, "Alex Chen"))
		})
	}
}

func TestFormatPersonNamePadded_ClipsLongNamesWithinColumnBudget(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		input    string
		renderer display.Renderer
		width    int
		want     string
	}{
		{
			name:     "unicode fallback uses single-rune ellipsis",
			input:    "Alexandria Catherine",
			renderer: display.Renderer{Color: false, Unicode: true},
			width:    10,
			want:     "Alexandri…",
		},
		{
			name:     "ascii fallback uses three dots",
			input:    "Alexandria Catherine",
			renderer: display.Renderer{Color: false, Unicode: false},
			width:    10,
			want:     "Alexand...",
		},
		{
			name:     "short names stay padded",
			input:    "Alex Chen",
			renderer: display.Renderer{Color: false, Unicode: true},
			width:    10,
			want:     "Alex Chen ",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := formatPersonNamePadded(tc.renderer, tc.input, tc.width)

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestFormatPersonNamePadded_PreservesSingleColorSpanWhenClipped(t *testing.T) {
	t.Parallel()

	renderer := display.Renderer{Color: true, Unicode: true}
	got := formatPersonNamePadded(renderer, "Alexandria Catherine", 10)

	assert.Equal(t, "\033[1;36mAlexandri…\033[0m", got)
	assert.Equal(t, "Alexandri…", stripANSI(got))
	assert.Equal(t, 1, strings.Count(got, renderer.ColorCode("person-name")))
	assert.Equal(t, 1, strings.Count(got, "\033[0m"))
}

func TestPersonNameRoleAppliesAcrossCLIRenderSurfaces(t *testing.T) {
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    false,
		DateFormat: "2006-01-02",
	})
	person := &db.Person{
		ID:           "person-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	testCases := []struct {
		name   string
		render func(t *testing.T, cmd *cobra.Command) string
	}{
		{
			name: "actions person list header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				view := &core.PersonActionList{Person: testPersonRecordView(person)}
				require.NoError(t, writePersonActionListHuman(cmd, view, now))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "actions list person column",
			render: func(t *testing.T, cmd *cobra.Command) string {
				entry := core.ActionEntry{Action: testActionRecordView(&db.ActionItem{
					ID:          "a1b2c3d4-1111-2222-3333-444455556666",
					Description: "Send packet",
					PersonName:  "Alex Chen",
					Status:      "open",
				})}
				return formatActionLine(entry, true, rendererForCommand(cmd), now)
			},
		},
		{
			name: "actions detail person value",
			render: func(t *testing.T, cmd *cobra.Command) string {
				action := &db.ActionItem{
					ID:          "a1b2c3d4-1111-2222-3333-444455556666",
					PersonName:  "Alex Chen",
					Description: "Send packet",
					Status:      "open",
					CreatedAt:   now,
					UpdatedAt:   now,
				}
				require.NoError(t, writeActionViewHuman(
					cmd,
					action,
					core.ActionUrgencyNoDueDate,
					rendererForCommand(cmd),
					now,
				))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "goal list header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				view := &core.GoalListView{Person: testPersonRecordView(person)}
				require.NoError(t, writeGoalListHuman(cmd, view, rendererForCommand(cmd), now))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "goal detail person value",
			render: func(t *testing.T, cmd *cobra.Command) string {
				goal := &db.Goal{
					ID:         "goal-1",
					PersonName: "Alex Chen",
					Title:      "Roadmap",
					Status:     "open",
					CreatedAt:  now,
					UpdatedAt:  now,
				}
				require.NoError(t, writeGoalHuman(cmd, testGoalRecordView(goal), core.DueStateNone, rendererForCommand(cmd), now))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "note list header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				view := &core.PersonNotesView{Person: testPersonRecordView(person)}
				require.NoError(t, writeNoteListHuman(cmd, view, rendererForCommand(cmd), now))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "note detail person value",
			render: func(t *testing.T, cmd *cobra.Command) string {
				note := &db.Note{ID: "note-1", PersonName: "Alex Chen", Visibility: "private", CreatedAt: now}
				require.NoError(t, writeNoteHuman(cmd, note, rendererForCommand(cmd), now))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "meeting list header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				view := &core.MeetingListView{Person: testPersonRecordView(person)}
				require.NoError(t, writeMeetListHuman(cmd, view))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "meeting detail person value",
			render: func(t *testing.T, cmd *cobra.Command) string {
				view := &core.MeetingView{Meeting: testMeetingHistoryEntry(&db.MeetingRecord{
					ID:           "meet-1",
					PersonName:   "Alex Chen",
					MeetingDate:  "2026-04-19",
					TemplateName: "weekly",
				})}
				require.NoError(t, writeMeetViewHuman(cmd, view))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "growth profile header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				profile := testGrowthProfileView(&db.GrowthProfile{})
				require.NoError(t, writeGrowthProfileHuman(cmd, "Alex Chen", profile, nil))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "grow header and prompt copy",
			render: func(t *testing.T, cmd *cobra.Command) string {
				doc := &core.GrowDocument{
					Person: testPersonRecordView(person),
					Sections: []core.GrowSection{{
						Key:    core.GrowSectionGoal,
						Title:  "Goal",
						Prompt: "What is Alex Chen working toward this quarter?",
					}},
				}
				require.NoError(t, writeGrowHuman(cmd, doc, nil))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "context header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				require.NoError(t, writeContextHuman(cmd, person, nil))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "onboarding plan header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				view := &core.OnboardingPlanView{
					Person: testPersonRecordView(person),
					Plan:   testOnboardingPlanRecordView(&db.OnboardingPlan{TemplateName: "new-grad", CreatedAt: now}),
				}
				require.NoError(t, writeOnboardingPlanHuman(cmd, view))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "person detail name value",
			render: func(t *testing.T, cmd *cobra.Command) string {
				require.NoError(t, writePersonHeaderHuman(cmd, person))
				return commandStdout(t, cmd)
			},
		},
		{
			name: "prep top border title",
			render: func(t *testing.T, cmd *cobra.Command) string {
				return prepHeaderTitle(&core.PrepSummary{
					Person:       testPersonRecordView(person),
					Relationship: "report",
				}, rendererForCommand(cmd))
			},
		},
		{
			name: "topic list header",
			render: func(t *testing.T, cmd *cobra.Command) string {
				view := &core.AgendaListView{Person: person}
				require.NoError(t, writeTopicListHuman(cmd, view))
				return commandStdout(t, cmd)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, _ := newRoleRenderCmd(renderer)
			output := tc.render(t, cmd)
			assertPersonNameRole(t, output, "Alex Chen")
			assert.Contains(t, stripANSI(output), "Alex Chen")

			plainRenderer := renderer
			plainRenderer.Color = false
			plainCmd, _ := newRoleRenderCmd(plainRenderer)
			plainOutput := tc.render(t, plainCmd)
			assert.NotContains(t, plainOutput, "\033[")
			assert.Contains(t, plainOutput, "Alex Chen")
		})
	}
}

func TestPersonNameRoleAppliesToHumanSuccessMessages(t *testing.T) {
	renderer := display.Renderer{Color: true, Unicode: false, DateFormat: "2006-01-02"}
	cmd, _ := newRoleRenderCmd(renderer)

	require.NoError(t, renderSuccess(cmd, "Initialized whet for %s.", formatPersonName(renderer, "Alex Chen")))
	output := commandStdout(t, cmd)

	assertPersonNameRole(t, output, "Alex Chen")
	assert.Contains(t, stripANSI(output), "[OK] Initialized whet for Alex Chen.")
}

func newRoleRenderCmd(renderer display.Renderer) (*cobra.Command, *bytes.Buffer) {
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

func commandStdout(t *testing.T, cmd *cobra.Command) string {
	t.Helper()

	buf, ok := cmd.OutOrStdout().(*bytes.Buffer)
	require.True(t, ok)
	return buf.String()
}

func assertPersonNameRole(t *testing.T, output string, name string) {
	t.Helper()

	assert.Contains(t, output, "\033[1;36m"+name+"\033[0m")
	for _, segment := range strings.Split(output, "\033[1;36m"+name+"\033[0m") {
		assert.NotContains(t, segment, "\033[1;36m")
	}
}
