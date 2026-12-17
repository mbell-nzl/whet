package cli

import (
	"bytes"
	"context"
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

var detailANSIRegex = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestWriteActionViewHuman_TintsWholeUrgentDetailBlock(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name     string
		dueDate  string
		urgency  core.ActionUrgency
		wantRole string
	}{
		{name: "overdue", dueDate: "2026-04-07", urgency: core.ActionUrgencyOverdue, wantRole: "overdue"},
		{name: "due soon", dueDate: "2026-04-11", urgency: core.ActionUrgencyDueSoon, wantRole: "approaching"},
		{name: "future", dueDate: "2026-05-10", urgency: core.ActionUrgencyNoDueDate},
		{name: "no due date", urgency: core.ActionUrgencyNoDueDate},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			renderer := detailTestRenderer(true)
			cmd, out := newDetailRenderCmd(renderer)
			action := &db.ActionItem{
				ID:              "a1b2c3d4-1111-2222-3333-444455556666",
				PersonName:      "Alex Chen",
				Description:     "Follow up on packet",
				Status:          "open",
				DueDate:         tc.dueDate,
				OwnerKind:       "report",
				OwnerPersonName: "Sam Torres",
				CreatedAt:       now,
				UpdatedAt:       now,
			}

			require.NoError(t, writeActionViewHuman(cmd, action, tc.urgency, renderer, now))
			assertDetailUrgencyTint(t, out.String(), renderer, tc.wantRole)

			plainRenderer := detailTestRenderer(false)
			plainCmd, plainOut := newDetailRenderCmd(plainRenderer)
			require.NoError(t, writeActionViewHuman(plainCmd, action, tc.urgency, plainRenderer, now))
			assert.NotRegexp(t, detailANSIRegex, plainOut.String())
		})
	}
}

func TestWriteGoalHuman_TintsWholeUrgentDetailBlock(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name     string
		dueDate  string
		dueState core.DueState
		wantRole string
	}{
		{name: "overdue", dueDate: "2026-04-07", dueState: core.DueStateOverdue, wantRole: "overdue"},
		{name: "due soon", dueDate: "2026-04-11", dueState: core.DueStateApproachingDue, wantRole: "approaching"},
		{name: "future", dueDate: "2026-05-10", dueState: core.DueStateNone},
		{name: "no due date", dueState: core.DueStateNone},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			renderer := detailTestRenderer(true)
			cmd, out := newDetailRenderCmd(renderer)
			goal := &db.Goal{
				ID:          "b2c3d4e5-1111-2222-3333-444455556666",
				PersonName:  "Alex Chen",
				Title:       "Own Q3 roadmap",
				Description: "Draft and align the roadmap",
				Status:      "open",
				DueDate:     tc.dueDate,
				CreatedAt:   now,
				UpdatedAt:   now,
			}

			require.NoError(t, writeGoalHuman(cmd, testGoalRecordView(goal), tc.dueState, renderer, now))
			assertDetailUrgencyTint(t, out.String(), renderer, tc.wantRole)

			plainRenderer := detailTestRenderer(false)
			plainCmd, plainOut := newDetailRenderCmd(plainRenderer)
			require.NoError(t, writeGoalHuman(plainCmd, testGoalRecordView(goal), tc.dueState, plainRenderer, now))
			assert.NotRegexp(t, detailANSIRegex, plainOut.String())
		})
	}
}

func TestDetailViewsWithoutBlockUrgencyDoNotEmitUrgencyEscapes(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	renderer := detailTestRenderer(true)
	cases := []struct {
		name   string
		render func(*cobra.Command) error
	}{
		{
			name: "meet view",
			render: func(cmd *cobra.Command) error {
				return writeMeetViewHuman(cmd, &core.MeetingView{Meeting: testMeetingHistoryEntry(&db.MeetingRecord{
					ID:           "c3d4e5f6-1111-2222-3333-444455556666",
					PersonName:   "Alex Chen",
					MeetingDate:  "2026-04-07",
					TemplateName: "default",
					CreatedAt:    now,
					UpdatedAt:    now,
				})})
			},
		},
		{
			name: "note view",
			render: func(cmd *cobra.Command) error {
				return writeNoteHuman(cmd, &db.Note{
					ID:         "d4e5f6a7-1111-2222-3333-444455556666",
					PersonName: "Alex Chen",
					Content:    "Captured useful context",
					Visibility: "private",
					Category:   "observation",
					CreatedAt:  now,
				}, renderer, now)
			},
		},
		{
			name: "growth view",
			render: func(cmd *cobra.Command) error {
				return writeGrowthProfileHuman(cmd, "Alex Chen", testGrowthProfileView(&db.GrowthProfile{}), nil)
			},
		},
		{
			name: "onboarding plan view",
			render: func(cmd *cobra.Command) error {
				return writeOnboardingPlanHuman(cmd, &core.OnboardingPlanView{
					Person: testPersonRecordView(&db.Person{Name: "Alex Chen"}),
					Plan: testOnboardingPlanRecordView(&db.OnboardingPlan{
						TemplateName: "Engineer onboarding",
						CreatedAt:    now,
					}),
				})
			},
		},
		{
			name: "initiative view",
			render: func(cmd *cobra.Command) error {
				return writeInitiativeDetailHuman(cmd, &core.InitiativeView{Initiative: testInitiativeRecordView(&db.Initiative{
					ID:        "e5f6a7b8-1111-2222-3333-444455556666",
					Title:     "Platform migration",
					Status:    "active",
					CreatedAt: now,
					UpdatedAt: now,
				})})
			},
		},
		{
			name: "template view",
			render: func(cmd *cobra.Command) error {
				return writeTemplateHuman(cmd, &db.MeetingTemplate{Name: "default"})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd, out := newDetailRenderCmd(renderer)
			require.NoError(t, tc.render(cmd))
			assert.NotContains(t, out.String(), renderer.ColorCode("overdue"))
			assert.NotContains(t, out.String(), renderer.ColorCode("approaching"))
		})
	}
}

func TestDetailViewIDLinesUseLabelRole(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name       string
		id         string
		labelWidth int
		render     func(*cobra.Command, display.Renderer) error
	}{
		{
			name:       "action view",
			id:         "a1b2c3d4-1111-2222-3333-444455556666",
			labelWidth: actionViewLabelWidth,
			render: func(cmd *cobra.Command, renderer display.Renderer) error {
				return writeActionViewHuman(cmd, &db.ActionItem{
					ID:          "a1b2c3d4-1111-2222-3333-444455556666",
					PersonName:  "Alex Chen",
					Description: "Follow up on packet",
					Status:      "open",
					CreatedAt:   now,
					UpdatedAt:   now,
				}, core.ActionUrgencyNoDueDate, renderer, now)
			},
		},
		{
			name:       "goal view",
			id:         "b2c3d4e5-1111-2222-3333-444455556666",
			labelWidth: goalViewLabelWidth,
			render: func(cmd *cobra.Command, renderer display.Renderer) error {
				return writeGoalHuman(cmd, testGoalRecordView(&db.Goal{
					ID:         "b2c3d4e5-1111-2222-3333-444455556666",
					PersonName: "Alex Chen",
					Title:      "Own Q3 roadmap",
					Status:     "open",
					CreatedAt:  now,
					UpdatedAt:  now,
				}), core.DueStateNone, renderer, now)
			},
		},
		{
			name:       "meet view",
			id:         "c3d4e5f6-1111-2222-3333-444455556666",
			labelWidth: noteViewLabelWidth,
			render: func(cmd *cobra.Command, renderer display.Renderer) error {
				return writeMeetViewHuman(cmd, &core.MeetingView{Meeting: testMeetingHistoryEntry(&db.MeetingRecord{
					ID:           "c3d4e5f6-1111-2222-3333-444455556666",
					PersonName:   "Alex Chen",
					MeetingDate:  "2026-04-07",
					TemplateName: "default",
					CreatedAt:    now,
					UpdatedAt:    now,
				})})
			},
		},
		{
			name:       "note view",
			id:         "d4e5f6a7-1111-2222-3333-444455556666",
			labelWidth: noteViewLabelWidth,
			render: func(cmd *cobra.Command, renderer display.Renderer) error {
				return writeNoteHuman(cmd, &db.Note{
					ID:         "d4e5f6a7-1111-2222-3333-444455556666",
					PersonName: "Alex Chen",
					Content:    "Captured useful context",
					Visibility: "private",
					Category:   "observation",
					CreatedAt:  now,
				}, renderer, now)
			},
		},
		{
			name:       "initiative view",
			id:         "e5f6a7b8-1111-2222-3333-444455556666",
			labelWidth: initiativeViewLabelWidth,
			render: func(cmd *cobra.Command, renderer display.Renderer) error {
				return writeInitiativeDetailHuman(cmd, &core.InitiativeView{Initiative: testInitiativeRecordView(&db.Initiative{
					ID:        "e5f6a7b8-1111-2222-3333-444455556666",
					Title:     "Platform migration",
					Status:    "active",
					CreatedAt: now,
					UpdatedAt: now,
				})})
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			renderer := detailTestRenderer(true)
			cmd, out := newDetailRenderCmd(renderer)
			require.NoError(t, tc.render(cmd, renderer))
			firstLine := strings.SplitN(strings.TrimRight(out.String(), "\n"), "\n", 2)[0]
			want := renderer.Colorize("label", display.PadRight("ID:", tc.labelWidth)) + " " + tc.id
			assert.Equal(t, want, firstLine)

			plainRenderer := detailTestRenderer(false)
			plainCmd, plainOut := newDetailRenderCmd(plainRenderer)
			require.NoError(t, tc.render(plainCmd, plainRenderer))
			plainFirstLine := strings.SplitN(strings.TrimRight(plainOut.String(), "\n"), "\n", 2)[0]
			assert.NotRegexp(t, detailANSIRegex, plainFirstLine)
			assert.Equal(t, display.PadRight("ID:", tc.labelWidth)+" "+tc.id, plainFirstLine)
		})
	}
}

func assertDetailUrgencyTint(t *testing.T, output string, renderer display.Renderer, role string) {
	t.Helper()

	assert.Contains(t, stripANSI(output), "Person:")
	if role == "" {
		assert.NotContains(t, output, renderer.ColorCode("overdue"))
		assert.NotContains(t, output, renderer.ColorCode("approaching"))
		return
	}

	code := renderer.ColorCode(role)
	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if line == "" {
			continue
		}
		assert.True(t, strings.HasPrefix(line, code), "line should start with %s tint: %q", role, line)
		assert.True(t, strings.HasSuffix(line, "\033[0m"), "line should reset %s tint: %q", role, line)
	}
}

func detailTestRenderer(color bool) display.Renderer {
	return display.NewRenderer(config.Config{
		Color:      color,
		Unicode:    true,
		DateFormat: "2006-01-02",
	})
}

func newDetailRenderCmd(renderer display.Renderer) (*cobra.Command, *bytes.Buffer) {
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
