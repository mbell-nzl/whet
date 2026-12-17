package markdown

import (
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderReview_GroupsNotesGoalsAndEvidence(t *testing.T) {
	out, err := RenderReview(&core.ReviewExportData{
		Person: &db.Person{
			ID:           "person-1",
			Name:         "Alex Chen",
			Relationship: "report",
			Status:       "active",
		},
		GoalHistory: []core.ExportGoalGroup{
			{Status: "completed", Goals: []*db.Goal{{ID: "goal-1", Title: "Delivered migration", Status: "completed"}}},
			{Status: "in_progress", Goals: []*db.Goal{{ID: "goal-2", Title: "Lead roadmap", Status: "in_progress"}}},
			{Status: "not_started", Goals: []*db.Goal{{ID: "goal-3", Title: "Mentor new hire", Status: "open"}}},
			{Status: "abandoned", Goals: []*db.Goal{{ID: "goal-4", Title: "Old stream", Status: "abandoned"}}},
		},
		GrowthTrajectory: []core.GrowthTrajectoryExport{
			{
				DimensionName: "Communication",
				Assessments: []*db.GrowthAssessment{
					{
						ID:         "assessment-1",
						Rating:     4,
						AssessedAt: time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
					},
				},
			},
		},
		InitiativeOutcomes: []core.InitiativeGroup{
			{
				Status: "completed",
				Initiatives: []*core.InitiativeRecordView{
					{ID: "initiative-1", Title: "Launch program", Status: "completed"},
				},
			},
		},
		NoteGroups: []core.ExportNoteGroup{
			{
				Category: "win",
				Notes: []*db.Note{
					{
						ID:        "note-1",
						Content:   "Won the customer demo",
						Category:  "win",
						CreatedAt: time.Date(2026, time.April, 9, 0, 0, 0, 0, time.UTC),
					},
				},
			},
			{
				Category: "feedback",
				Notes: []*db.Note{
					{
						ID:        "note-2",
						Content:   "Needs clearer stakeholder framing",
						Category:  "feedback",
						CreatedAt: time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC),
					},
				},
			},
			{
				Category: "concern",
				Notes: []*db.Note{
					{
						ID:        "note-3",
						Content:   "Concern about delivery risk",
						Category:  "concern",
						CreatedAt: time.Date(2026, time.April, 7, 0, 0, 0, 0, time.UTC),
					},
				},
			},
			{
				Category: "observation",
				Notes: []*db.Note{
					{
						ID:        "note-4",
						Content:   "Observed strong pairing session",
						Category:  "observation",
						CreatedAt: time.Date(2026, time.April, 6, 0, 0, 0, 0, time.UTC),
					},
				},
			},
			{
				Category: "follow_up",
				Notes: []*db.Note{
					{
						ID:        "note-5",
						Content:   "Follow up on roadmap draft",
						Category:  "follow_up",
						CreatedAt: time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
					},
				},
			},
		},
		EvidenceNotes: []*db.Note{
			{
				ID:         "note-5",
				Content:    "Follow up on roadmap draft",
				References: []string{"https://example.com/roadmap"},
				CreatedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
			},
			{
				ID:         "note-1",
				Content:    "Won the customer demo",
				References: []string{"https://example.com/demo"},
				CreatedAt:  time.Date(2026, time.April, 9, 0, 0, 0, 0, time.UTC),
			},
		},
	}, ProfileRenderOptions{DateFormat: "02 Jan 2006"})
	require.NoError(t, err)

	assert.Contains(t, out, "# Review Preparation: Alex Chen")
	assert.Contains(t, out, "## Notes by Category")
	assert.Contains(t, out, "## Goal Completion History")
	assert.Contains(t, out, "## Growth Trajectory")
	assert.Contains(t, out, "## Initiative Outcomes")
	assert.Contains(t, out, "## Evidence")
	assert.Less(t, strings.Index(out, "### Wins"), strings.Index(out, "### Feedback"))
	assert.Less(t, strings.Index(out, "### Feedback"), strings.Index(out, "### Concerns"))
	assert.Less(t, strings.Index(out, "### Concerns"), strings.Index(out, "### Observations"))
	assert.Less(t, strings.Index(out, "### Observations"), strings.Index(out, "### Follow-ups"))
	assert.Contains(t, out, "https://example.com/roadmap")
}

func TestRenderReview_EmptySectionsShowNone(t *testing.T) {
	out, err := RenderReview(&core.ReviewExportData{
		Person: &db.Person{
			ID:           "person-1",
			Name:         "Alex Chen",
			Relationship: "report",
			Status:       "active",
		},
		GoalHistory: []core.ExportGoalGroup{
			{Status: "completed"},
			{Status: "in_progress"},
			{Status: "not_started"},
			{Status: "abandoned"},
		},
		NoteGroups: []core.ExportNoteGroup{
			{Category: "win"},
			{Category: "feedback"},
			{Category: "concern"},
			{Category: "observation"},
			{Category: "follow_up"},
		},
	}, ProfileRenderOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "### Wins")
	assert.Contains(t, out, "### Completed")
	assert.Contains(t, out, "## Evidence")
	assert.Contains(t, out, "None.")
}
