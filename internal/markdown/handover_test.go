package markdown

import (
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderHandover_IncludesShareableSections(t *testing.T) {
	out, err := RenderHandover(&core.HandoverExportData{
		Person: &db.Person{
			ID:           "person-1",
			Name:         "Alex Chen",
			Relationship: "report",
			Status:       "active",
			Role:         "Engineer",
		},
		PersonalContext: &core.PersonalContextProfile{
			Entries: []core.PersonalContextGroup{
				{Key: "hobby", Values: []string{"bouldering"}},
			},
		},
		ActiveGoals: []core.GoalEntry{
			{Goal: &core.GoalRecordView{ID: "goal-1", Title: "Ship roadmap", Status: "open", DueDate: "2026-04-12"}},
		},
		GrowthTrajectory: []core.GrowthTrajectoryExport{
			{
				DimensionName: "Communication",
				Assessments: []*db.GrowthAssessment{
					{
						ID:         "assessment-1",
						Rating:     4,
						Note:       "Sharper updates",
						AssessedAt: time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
					},
				},
			},
		},
		FeedbackThemes:          []string{"Strong cross-team facilitation"},
		WorkingStylePreferences: []string{"Prefers written follow-ups"},
		ShareableNotes: []*db.Note{
			{
				ID:         "note-1",
				Content:    "Shareable summary",
				Category:   "feedback",
				Visibility: "shareable",
				CreatedAt:  time.Date(2026, time.April, 8, 0, 0, 0, 0, time.UTC),
			},
		},
	}, ProfileRenderOptions{DateFormat: "02 Jan 2006"})
	require.NoError(t, err)

	assert.Contains(t, out, "# Manager Handover: Alex Chen")
	assert.Contains(t, out, "## Personal Context")
	assert.Contains(t, out, "## Active Goals")
	assert.Contains(t, out, "## Growth Trajectory")
	assert.Contains(t, out, "## Feedback Themes")
	assert.Contains(t, out, "Strong cross-team facilitation")
	assert.Contains(t, out, "## Working Style Preferences")
	assert.Contains(t, out, "Prefers written follow-ups")
	assert.Contains(t, out, "## Shareable Notes")
	assert.Contains(t, out, "Shareable summary")
}

func TestRenderHandover_EmptySectionsShowNone(t *testing.T) {
	out, err := RenderHandover(&core.HandoverExportData{
		Person: &db.Person{
			ID:           "person-1",
			Name:         "Alex Chen",
			Relationship: "report",
			Status:       "active",
		},
		PersonalContext: &core.PersonalContextProfile{},
	}, ProfileRenderOptions{})
	require.NoError(t, err)

	assert.Contains(t, out, "## Feedback Themes")
	assert.Contains(t, out, "## Working Style Preferences")
	assert.Contains(t, out, "## Shareable Notes")
	assert.Contains(t, out, "None.")
}
