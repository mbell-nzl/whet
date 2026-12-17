package core

import (
	"strings"

	"github.com/mbell-nzl/whet/internal/db"
)

const profileRecentNoteLimit = 20

var reviewNoteCategoryOrder = []string{"win", "feedback", "concern", "observation", "follow_up"}
var reviewGoalStatusOrder = []string{"completed", "in_progress", "not_started", "abandoned"}
var reviewInitiativeStatusOrder = []string{"completed", "active", "paused", "abandoned"}

// GrowthAssessmentExport is one growth assessment annotated with its dimension name.
type GrowthAssessmentExport struct {
	Assessment    *db.GrowthAssessment
	DimensionName string
}

// GrowthTrajectoryExport groups a dimension's assessment history for exports.
type GrowthTrajectoryExport struct {
	DimensionID   string
	DimensionName string
	Assessments   []*db.GrowthAssessment
}

// ExportGoalGroup groups review goals by display status.
type ExportGoalGroup struct {
	Status string
	Goals  []*db.Goal
}

// ExportNoteGroup groups review notes by category in display order.
type ExportNoteGroup struct {
	Category string
	Notes    []*db.Note
}

func dimensionNameMap(dimensions []*db.GrowthDimension) map[string]string {
	names := make(map[string]string, len(dimensions))
	for _, dim := range dimensions {
		names[dim.ID] = dim.Name
	}
	return names
}

func filterNotesByVisibility(notes []*db.Note, visibility string) []*db.Note {
	out := make([]*db.Note, 0, len(notes))
	for _, note := range notes {
		if note.Visibility == visibility {
			out = append(out, note)
		}
	}
	return out
}

func extractFeedbackThemes(notes []*db.Note) []string {
	out := make([]string, 0, len(notes))
	for _, note := range notes {
		if note.Category == "feedback" {
			out = append(out, note.Content)
		}
	}
	return out
}

func contextValuesForKeys(profile *PersonalContextProfile, keys ...string) []string {
	if profile == nil {
		return nil
	}
	want := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		want[normalizeExportContextKey(key)] = struct{}{}
	}
	out := make([]string, 0)
	for _, entry := range profile.Entries {
		if _, ok := want[normalizeExportContextKey(entry.Key)]; ok {
			out = append(out, entry.Values...)
		}
	}
	return out
}

func normalizeExportContextKey(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	normalized = strings.ReplaceAll(normalized, " ", "_")
	return normalized
}

func groupGoalsForReview(goals []*db.Goal) []ExportGoalGroup {
	grouped := make(map[string][]*db.Goal)
	for _, goal := range goals {
		status := reviewGoalStatus(goal.Status)
		grouped[status] = append(grouped[status], goal)
	}
	out := make([]ExportGoalGroup, 0, len(reviewGoalStatusOrder))
	for _, status := range reviewGoalStatusOrder {
		out = append(out, ExportGoalGroup{Status: status, Goals: grouped[status]})
	}
	return out
}

func reviewGoalStatus(status string) string {
	if status == "open" {
		return "not_started"
	}
	return status
}

func groupNotesForReview(notes []*db.Note) []ExportNoteGroup {
	grouped := make(map[string][]*db.Note)
	for _, note := range notes {
		category := reviewNoteCategory(note.Category)
		grouped[category] = append(grouped[category], note)
	}
	out := make([]ExportNoteGroup, 0, len(reviewNoteCategoryOrder))
	for _, category := range reviewNoteCategoryOrder {
		out = append(out, ExportNoteGroup{Category: category, Notes: grouped[category]})
	}
	return out
}

func reviewNoteCategory(category string) string {
	for _, candidate := range reviewNoteCategoryOrder {
		if category == candidate {
			return category
		}
	}
	return "observation"
}

func chronologicalEvidenceNotes(notes []*db.Note) []*db.Note {
	out := make([]*db.Note, 0)
	for i := len(notes) - 1; i >= 0; i-- {
		if len(notes[i].References) > 0 {
			out = append(out, notes[i])
		}
	}
	return out
}

func groupInitiativesForReview(initiatives []*db.Initiative) []InitiativeGroup {
	out := make([]InitiativeGroup, 0, len(reviewInitiativeStatusOrder))
	for _, status := range reviewInitiativeStatusOrder {
		filtered := make([]*db.Initiative, 0)
		for _, initiative := range initiatives {
			if initiative.Status == status {
				filtered = append(filtered, initiative)
			}
		}
		if len(filtered) > 0 {
			out = append(out, initiativeGroupFromDB(status, filtered))
		}
	}
	return out
}

func exportDimensionName(names map[string]string, dimensionID string) string {
	if name := names[dimensionID]; strings.TrimSpace(name) != "" {
		return name
	}
	return dimensionID
}
