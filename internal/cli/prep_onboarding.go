package cli

import (
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

func writePrepOnboardingSummaryHuman(
	cmd *cobra.Command,
	summary *core.PrepOnboardingSummary,
	now time.Time,
) (*prepSectionBlock, error) {
	if summary == nil {
		return nil, nil
	}
	lines := []string{
		fmt.Sprintf("Template: %s", summary.TemplateName),
		fmt.Sprintf(
			"Progress: %d/%d completed",
			summary.CompletedMilestones,
			summary.CompletedMilestones+summary.PendingMilestones,
		),
	}
	lines = append(lines, writePrepOnboardingBucket(cmd, "Overdue", summary.Overdue, now)...)
	lines = append(lines, writePrepOnboardingBucket(cmd, "Current", summary.Current, now)...)
	lines = append(lines, writePrepOnboardingBucket(cmd, "Upcoming", summary.Upcoming, now)...)
	if len(lines) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title: "ONBOARDING",
		lines: lines,
	}, nil
}

func writePrepOnboardingBucket(
	cmd *cobra.Command,
	label string,
	milestones []*core.OnboardingMilestoneView,
	now time.Time,
) []string {
	if len(milestones) == 0 {
		return nil
	}
	lines := []string{label}
	for _, milestone := range milestones {
		lines = append(lines, prepOnboardingMilestoneLine(milestone, rendererForCommand(cmd), now))
	}
	return lines
}

func prepOnboardingMilestoneLine(
	milestone *core.OnboardingMilestoneView,
	renderer display.Renderer,
	now time.Time,
) string {
	urgency := prepOnboardingUrgency(milestone, now)
	role, symbolName := prepActionStyle(urgency)
	text := milestone.Title
	if due := formatPrepDue(milestone.ExpectedDate, now, renderer); due != "" {
		text = fmt.Sprintf("%s  %s", display.PadRight(text, 40), due)
	}
	if milestone.Category != "" {
		text += fmt.Sprintf(" (%s)", milestone.Category)
	}
	return statusLine(renderer, role, symbolName, text)
}

func prepOnboardingUrgency(
	milestone *core.OnboardingMilestoneView,
	now time.Time,
) core.ActionUrgency {
	due, err := time.Parse("2006-01-02", milestone.ExpectedDate)
	if err != nil {
		return core.ActionUrgencyNoDueDate
	}
	switch days := statusDayDiff(due, now); {
	case days < 0:
		return core.ActionUrgencyOverdue
	case days <= 7:
		return core.ActionUrgencyDueSoon
	default:
		return core.ActionUrgencyNoDueDate
	}
}

func prepOnboardingToMap(summary *core.PrepOnboardingSummary) map[string]any {
	if summary == nil {
		return nil
	}
	return map[string]any{
		"template_name":   summary.TemplateName,
		"completed_count": summary.CompletedMilestones,
		"pending_count":   summary.PendingMilestones,
		"overdue_count":   len(summary.Overdue),
		"current_count":   len(summary.Current),
		"upcoming_count":  len(summary.Upcoming),
		"overdue":         prepOnboardingMilestonesToMaps(summary.Overdue),
		"current":         prepOnboardingMilestonesToMaps(summary.Current),
		"upcoming":        prepOnboardingMilestonesToMaps(summary.Upcoming),
	}
}

func prepOnboardingMilestonesToMaps(milestones []*core.OnboardingMilestoneView) []map[string]any {
	items := make([]map[string]any, 0, len(milestones))
	for _, milestone := range milestones {
		item := map[string]any{
			"id":            milestone.ID,
			"plan_id":       milestone.PlanID,
			"title":         milestone.Title,
			"description":   milestone.Description,
			"category":      milestone.Category,
			"expected_date": milestone.ExpectedDate,
			"status":        milestone.Status,
			"sort_order":    milestone.SortOrder,
		}
		items = append(items, item)
	}
	return items
}
