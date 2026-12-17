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

func TestRenderProfile_IncludesSectionsAndConfiguredDates(t *testing.T) {
	nextMeeting := time.Date(2026, time.April, 18, 15, 0, 0, 0, time.UTC)

	out, err := RenderProfile(&core.PersonExportData{
		Person: &db.Person{
			ID:            "person-1",
			Name:          "Alex Chen",
			Role:          "Engineer",
			Level:         "IC4",
			Relationship:  "report",
			StartDate:     "2026-04-01",
			Status:        "active",
			NextMeetingAt: &nextMeeting,
		},
		PersonalContext: &core.PersonalContextProfile{
			Birthday: &core.BirthdayView{Month: 4, Day: 15},
			Entries: []core.PersonalContextGroup{
				{Key: "hobby", Values: []string{"bouldering"}},
			},
		},
		GrowthAssessments: []core.GrowthAssessmentExport{
			{
				Assessment: &db.GrowthAssessment{
					ID:          "assessment-1",
					DimensionID: "dim-1",
					Rating:      4,
					Note:        "Sharper stakeholder updates",
					AssessedAt:  time.Date(2026, time.April, 5, 0, 0, 0, 0, time.UTC),
				},
				DimensionName: "Communication",
			},
		},
		Goals: []core.GoalEntry{
			{
				Goal: &core.GoalRecordView{
					ID:      "goal-1",
					Title:   "Ship onboarding checklist",
					Status:  "open",
					DueDate: "2026-04-12",
				},
				DueState: core.DueStateApproachingDue,
			},
		},
		Initiatives: []*db.Initiative{
			{ID: "initiative-1", Title: "Platform redesign", Status: "active"},
		},
		Onboarding: &core.OnboardingProgressView{
			TemplateName:        "new-grad",
			CompletedMilestones: 1,
			PendingMilestones:   2,
			Overdue: []*core.OnboardingMilestoneView{
				{ID: "milestone-1", Title: "Meet mentor", ExpectedDate: "2026-04-08"},
			},
			Current: []*core.OnboardingMilestoneView{
				{ID: "milestone-2", Title: "Ship first fix", ExpectedDate: "2026-04-12"},
			},
		},
		RecentNotes: []*db.Note{
			{
				ID:         "note-1",
				Content:    "Captured launch feedback",
				Category:   "feedback",
				Visibility: "private",
				CreatedAt:  time.Date(2026, time.April, 9, 14, 0, 0, 0, time.UTC),
			},
		},
	}, ProfileRenderOptions{DateFormat: "02 Jan 2006"})
	require.NoError(t, err)

	assert.Contains(t, out, "# Person Profile: Alex Chen")
	assert.Contains(t, out, "## Details")
	assert.Contains(t, out, "Relationship: report")
	assert.Contains(t, out, "Next meeting: 18 Apr 2026")
	assert.Contains(t, out, "## Personal Context")
	assert.Contains(t, out, "Birthday: 15 Apr")
	assert.Contains(t, out, "## Growth Assessments")
	assert.Contains(t, out, "Communication")
	assert.Contains(t, out, "05 Apr 2026")
	assert.Contains(t, out, "## Goals")
	assert.Contains(t, out, "Ship onboarding checklist")
	assert.Contains(t, out, "approaching-due")
	assert.Contains(t, out, "## Initiatives")
	assert.Contains(t, out, "Platform redesign")
	assert.Contains(t, out, "## Onboarding")
	assert.Contains(t, out, "Template: new-grad")
	assert.Contains(t, out, "### Overdue")
	assert.Contains(t, out, "Meet mentor")
	assert.Contains(t, out, "## Recent Notes")
	assert.Contains(t, out, "Captured launch feedback")
}

func TestRenderProfile_EmptySectionsShowNone(t *testing.T) {
	out, err := RenderProfile(&core.PersonExportData{
		Person: &db.Person{
			ID:           "person-1",
			Name:         "Alex Chen",
			Relationship: "report",
			Status:       "active",
		},
		PersonalContext:   &core.PersonalContextProfile{},
		GrowthAssessments: nil,
		Goals:             nil,
		Initiatives:       nil,
		RecentNotes:       nil,
	}, ProfileRenderOptions{})
	require.NoError(t, err)

	for _, heading := range []string{
		"## Personal Context",
		"## Growth Assessments",
		"## Goals",
		"## Initiatives",
		"## Onboarding",
		"## Recent Notes",
	} {
		assert.Contains(t, out, heading)
	}
	assert.GreaterOrEqual(t, strings.Count(out, "None."), 5)
}
