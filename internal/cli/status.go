package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

const (
	statusBoxWidth            = 70
	statusNameWidth           = 18
	statusSummaryIndent       = "  "
	statusSummarySeparator    = "  "
	statusSummaryMeetingWidth = statusBoxWidth - statusNameWidth - len(statusSummaryIndent) - len(statusSummarySeparator)
)

func newStatusCmd(app *App) *cobra.Command {
	var byUrgency bool

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show the cross-person status dashboard",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newStatusService(app).BuildStatus(cmd.Context())
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeStatusJSON(cmd, view, byUrgency)
			}
			return writeStatusHuman(cmd, view, byUrgency)
		}),
	}
	cmd.Flags().BoolVar(&byUrgency, "by-urgency", false, "Group the dashboard by urgency bucket")
	return cmd
}

func newStatusService(app *App) *core.StatusService {
	return core.NewStatusServiceWithOnboarding(
		db.NewPersonRepository(app.DB),
		db.NewGoalRepository(app.DB),
		db.NewActionRepository(app.DB),
		db.NewNoteRepository(app.DB),
		db.NewContextRepository(app.DB),
		db.NewOnboardingRepository(app.DB),
	)
}

func writeStatusHuman(cmd *cobra.Command, view *core.StatusView, byUrgency bool) error {
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(
		cmd.OutOrStdout(),
		renderer.TopBorder("whet status", renderer.FormatDate(view.GeneratedAt), statusBoxWidth),
	); err != nil {
		return err
	}
	if statusHasNoHumanData(view, byUrgency) {
		if _, err := fmt.Fprintf(
			cmd.OutOrStdout(),
			"\n  %s\n",
			formatActionableHint(renderer, "No people tracked yet. Add one: ", "whet person add --name ..."),
		); err != nil {
			return err
		}
		_, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.BottomBorder(statusBoxWidth))
		return err
	}
	if err := writeStatusSelfHuman(cmd, view.Self, view.GeneratedAt); err != nil {
		return err
	}
	if byUrgency {
		if err := writeStatusUrgencyGroupsHuman(cmd, view.UrgencyGroups, view.GeneratedAt); err != nil {
			return err
		}
	} else if err := writeStatusRelationshipGroupsHuman(cmd, view.RelationshipGroups, view.GeneratedAt); err != nil {
		return err
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.BottomBorder(statusBoxWidth))
	return err
}

func statusHasNoHumanData(view *core.StatusView, byUrgency bool) bool {
	if len(view.Self.Goals) > 0 || len(view.Self.OverdueActions) > 0 {
		return false
	}
	if byUrgency {
		for _, group := range view.UrgencyGroups {
			if len(group.People) > 0 {
				return false
			}
		}
		return true
	}
	for _, group := range view.RelationshipGroups {
		if len(group.People) > 0 {
			return false
		}
	}
	return true
}

func writeStatusSelfHuman(cmd *cobra.Command, self *core.StatusSelfSummary, now time.Time) error {
	renderer := rendererForCommand(cmd)
	goalCountLine := statusLine(
		renderer,
		"normal",
		"info",
		fmt.Sprintf("%d open goal%s", len(self.Goals), plural(len(self.Goals))),
	)
	actionCountLine := statusLine(
		renderer,
		"normal",
		"info",
		fmt.Sprintf("%d overdue action%s", len(self.OverdueActions), plural(len(self.OverdueActions))),
	)

	if err := writeStatusSectionHeader(cmd, "SELF"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", goalCountLine); err != nil {
		return err
	}
	for _, goal := range self.Goals {
		line := formatStatusGoalLine(goal, now, renderer)
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "    %s\n", line); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", actionCountLine); err != nil {
		return err
	}
	for _, action := range self.OverdueActions {
		line := formatStatusActionLine(action, now, renderer)
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "    %s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func writeStatusRelationshipGroupsHuman(
	cmd *cobra.Command,
	groups []core.StatusRelationshipGroup,
	now time.Time,
) error {
	for _, group := range groups {
		if err := writeStatusSectionHeader(cmd, groupHeader(group.Relationship)); err != nil {
			return err
		}
		for _, person := range group.People {
			if err := writeStatusPersonSummaryHuman(cmd, person, false, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeStatusUrgencyGroupsHuman(
	cmd *cobra.Command,
	groups []core.StatusUrgencyGroup,
	now time.Time,
) error {
	for _, group := range groups {
		if err := writeStatusSectionHeader(cmd, displayStatusUrgencyHeader(group.Bucket)); err != nil {
			return err
		}
		for _, person := range group.People {
			if err := writeStatusPersonSummaryHuman(cmd, person, true, now); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeStatusSectionHeader(cmd *cobra.Command, title string) error {
	_, err := fmt.Fprintf(
		cmd.OutOrStdout(),
		"\n  %s\n",
		rendererForCommand(cmd).Colorize("header", strings.ToUpper(title)),
	)
	return err
}

func writeStatusPersonSummaryHuman(
	cmd *cobra.Command,
	summary core.StatusPersonSummary,
	showRelationship bool,
	now time.Time,
) error {
	renderer := rendererForCommand(cmd)
	line := formatStatusSummaryLine(summary, showRelationship, now, renderer)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
		return err
	}
	for _, line := range formatStatusCounts(summary, now, renderer) {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "    %s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func formatStatusSummaryLine(
	summary core.StatusPersonSummary,
	showRelationship bool,
	now time.Time,
	renderer display.Renderer,
) string {
	meetingCell := formatStatusMeetingCell(summary.Person.NextMeetingAt, renderer, now)
	if !showRelationship {
		meetingCell = formatStatusRightAlignedMeetingCell(summary.Person.NextMeetingAt, renderer, now)
	}
	parts := []string{
		statusSummaryIndent + formatPersonNamePadded(renderer, summary.Person.Name, statusNameWidth),
		meetingCell,
	}
	if showRelationship {
		parts = append(parts, fmt.Sprintf("(%s)", displayRelationship(summary.Relationship)))
	}
	return strings.Join(parts, statusSummarySeparator)
}

func formatStatusRightAlignedMeetingCell(nextMeetingAt *time.Time, renderer display.Renderer, now time.Time) string {
	role, cell := personMeetingCellParts(nextMeetingAt, renderer, now)
	return renderer.Colorize(role, statusPadLeft(cell, statusSummaryMeetingWidth))
}

func statusPadLeft(value string, width int) string {
	paddingWidth := width - len([]rune(value))
	if paddingWidth <= 0 {
		return value
	}
	return strings.Repeat(" ", paddingWidth) + value
}

func formatStatusCounts(
	summary core.StatusPersonSummary,
	now time.Time,
	renderer display.Renderer,
) []string {
	parts := statusOverdueLines(summary, now, renderer)
	parts = append(parts, statusUpcomingLines(summary, renderer)...)
	parts = append(parts, statusReminderLines(summary, renderer)...)
	return parts
}

func statusOverdueLines(
	summary core.StatusPersonSummary,
	now time.Time,
	renderer display.Renderer,
) []string {
	parts := make([]string, 0, 5)
	if summary.OverdueNextMeeting && summary.Person.NextMeetingAt != nil {
		parts = append(parts, statusLine(
			renderer,
			"overdue",
			"error",
			fmt.Sprintf("Next meeting overdue since %s", renderer.RelativeDate(*summary.Person.NextMeetingAt, now)),
		))
	}
	if summary.OverdueOnboardingMilestones > 0 {
		parts = append(parts, statusLine(
			renderer,
			"overdue",
			"error",
			fmt.Sprintf(
				"%d overdue onboarding milestone%s",
				summary.OverdueOnboardingMilestones,
				plural(summary.OverdueOnboardingMilestones),
			),
		))
	}
	if summary.OverdueGoals > 0 {
		parts = append(parts, statusLine(
			renderer,
			"overdue",
			"error",
			fmt.Sprintf("%d overdue goal%s", summary.OverdueGoals, plural(summary.OverdueGoals)),
		))
	}
	if summary.OverdueActions > 0 {
		parts = append(parts, statusLine(
			renderer,
			"overdue",
			"error",
			fmt.Sprintf("%d overdue action%s", summary.OverdueActions, plural(summary.OverdueActions)),
		))
	}
	if summary.OverdueCommitments > 0 {
		parts = append(parts, statusLine(
			renderer,
			"overdue",
			"error",
			fmt.Sprintf("%d overdue commitment%s", summary.OverdueCommitments, plural(summary.OverdueCommitments)),
		))
	}
	return parts
}

func statusUpcomingLines(summary core.StatusPersonSummary, renderer display.Renderer) []string {
	parts := make([]string, 0, 3)
	if summary.ApproachingGoals > 0 {
		parts = append(parts, statusLine(
			renderer,
			"approaching",
			"warning",
			fmt.Sprintf("%d goal%s due soon", summary.ApproachingGoals, plural(summary.ApproachingGoals)),
		))
	}
	if summary.ApproachingActions > 0 {
		parts = append(parts, statusLine(
			renderer,
			"approaching",
			"warning",
			fmt.Sprintf("%d action%s due soon", summary.ApproachingActions, plural(summary.ApproachingActions)),
		))
	}
	if summary.ApproachingCommitments > 0 {
		parts = append(parts, statusLine(
			renderer,
			"approaching",
			"warning",
			fmt.Sprintf("%d commitment%s due soon", summary.ApproachingCommitments, plural(summary.ApproachingCommitments)),
		))
	}
	return parts
}

func statusReminderLines(summary core.StatusPersonSummary, renderer display.Renderer) []string {
	parts := make([]string, 0, 2)
	if summary.BirthdayReminder != nil {
		parts = append(parts, statusLine(renderer, "approaching", "birthday", formatStatusBirthday(summary.BirthdayReminder)))
	}
	if summary.NoteGap != nil {
		parts = append(parts, statusLine(
			renderer,
			"approaching",
			"warning",
			fmt.Sprintf("No notes in %d days", summary.NoteGap.DaysSinceLastNote),
		))
	}
	return parts
}

func formatStatusGoalLine(entry core.GoalEntry, now time.Time, renderer display.Renderer) string {
	role, symbolName := statusGoalStyle(entry.DueState)
	text := entry.Goal.Title
	if due := formatStatusDue(entry.Goal.DueDate, now, renderer); due != "" {
		text = fmt.Sprintf("%s  %s", text, due)
	}
	return statusLine(renderer, role, symbolName, text)
}

func formatStatusActionLine(entry core.ActionEntry, now time.Time, renderer display.Renderer) string {
	text := entry.Action.Description
	if due := formatStatusDue(entry.Action.DueDate, now, renderer); due != "" {
		text = fmt.Sprintf("%s  %s", text, due)
	}
	return statusLine(renderer, "overdue", "error", text)
}

func statusGoalStyle(state core.DueState) (string, string) {
	switch state {
	case core.DueStateOverdue:
		return "overdue", "error"
	case core.DueStateApproachingDue:
		return "approaching", "warning"
	default:
		return "normal", "info"
	}
}

func formatStatusDue(dueDate string, now time.Time, renderer display.Renderer) string {
	due, err := time.Parse("2006-01-02", strings.TrimSpace(dueDate))
	if err != nil {
		if strings.TrimSpace(dueDate) == "" {
			return ""
		}
		return "due " + dueDate
	}
	days := statusDayDiff(due, now)
	switch {
	case days < 0:
		return fmt.Sprintf("%d day%s overdue", -days, plural(-days))
	case days == 0:
		return "due today"
	case days == 1:
		return "due tomorrow"
	case days <= 14:
		return fmt.Sprintf("due in %d days", days)
	default:
		return "due " + renderer.FormatDate(due)
	}
}

func statusDayDiff(value, now time.Time) int {
	location := now.Location()
	valueDay := time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, location)
	nowLocal := now.In(location)
	nowDay := time.Date(nowLocal.Year(), nowLocal.Month(), nowLocal.Day(), 0, 0, 0, 0, location)
	return int(valueDay.Sub(nowDay).Hours() / 24)
}

func formatStatusBirthday(reminder *core.BirthdayReminder) string {
	if reminder == nil {
		return ""
	}
	switch reminder.DaysUntil {
	case 0:
		return "Birthday today"
	case 1:
		return "Birthday tomorrow"
	default:
		return fmt.Sprintf("Birthday in %d days", reminder.DaysUntil)
	}
}

func statusLine(renderer display.Renderer, role, symbolName, text string) string {
	symbol := renderer.Symbol(symbolName)
	if role == "normal" {
		return fmt.Sprintf("%s %s", symbol, text)
	}
	return fmt.Sprintf("%s %s", renderer.Colorize(role, symbol), renderer.Colorize(role, text))
}

func writeStatusJSON(cmd *cobra.Command, view *core.StatusView, byUrgency bool) error {
	payload := map[string]any{
		"generated_at": view.GeneratedAt.UTC().Format(time.RFC3339),
		"self":         statusSelfToMap(view.Self),
	}
	if byUrgency {
		payload["view"] = "urgency"
		payload["groups"] = statusUrgencyGroupsToMaps(view.UrgencyGroups)
		return writeJSON(cmd, payload)
	}
	payload["view"] = "relationship"
	payload["groups"] = statusRelationshipGroupsToMaps(view.RelationshipGroups)
	return writeJSON(cmd, payload)
}

func statusSelfToMap(self *core.StatusSelfSummary) map[string]any {
	return map[string]any{
		"person_id":       self.Person.ID,
		"person_name":     self.Person.Name,
		"relationship":    displayRelationship(self.Person.Relationship),
		"urgency":         displayStatusUrgency(self.Urgency),
		"goals":           prepGoalMaps(self.Goals),
		"overdue_actions": prepActionMaps(self.OverdueActions),
	}
}

func statusRelationshipGroupsToMaps(groups []core.StatusRelationshipGroup) []map[string]any {
	out := make([]map[string]any, 0, len(groups))
	for _, group := range groups {
		out = append(out, map[string]any{
			"relationship": displayRelationship(group.Relationship),
			"people":       statusPeopleToMaps(group.People),
		})
	}
	return out
}

func statusUrgencyGroupsToMaps(groups []core.StatusUrgencyGroup) []map[string]any {
	out := make([]map[string]any, 0, len(groups))
	for _, group := range groups {
		out = append(out, map[string]any{
			"bucket": displayStatusUrgency(group.Bucket),
			"people": statusPeopleToMaps(group.People),
		})
	}
	return out
}

func statusPeopleToMaps(people []core.StatusPersonSummary) []map[string]any {
	out := make([]map[string]any, 0, len(people))
	for _, person := range people {
		out = append(out, statusPersonToMap(person))
	}
	return out
}

func statusPersonToMap(summary core.StatusPersonSummary) map[string]any {
	out := map[string]any{
		"person_id":                     summary.Person.ID,
		"person_name":                   summary.Person.Name,
		"relationship":                  displayRelationship(summary.Relationship),
		"urgency":                       displayStatusUrgency(summary.Urgency),
		"overdue_onboarding_milestones": summary.OverdueOnboardingMilestones,
		"overdue_goals":                 summary.OverdueGoals,
		"approaching_goals":             summary.ApproachingGoals,
		"overdue_actions":               summary.OverdueActions,
		"approaching_actions":           summary.ApproachingActions,
		"overdue_commitments":           summary.OverdueCommitments,
		"approaching_commitments":       summary.ApproachingCommitments,
	}
	if summary.Person.NextMeetingAt != nil {
		out["next_meeting_at"] = summary.Person.NextMeetingAt.UTC().Format("2006-01-02")
	}
	if summary.BirthdayReminder != nil {
		out["birthday_reminder"] = map[string]any{
			"month":      summary.BirthdayReminder.Month,
			"day":        summary.BirthdayReminder.Day,
			"days_until": summary.BirthdayReminder.DaysUntil,
		}
	}
	if summary.NoteGap != nil {
		out["note_gap"] = map[string]any{
			"days_since_last_note": summary.NoteGap.DaysSinceLastNote,
		}
	}
	return out
}

func displayStatusUrgencyHeader(urgency core.StatusUrgency) string {
	return strings.ToUpper(strings.ReplaceAll(displayStatusUrgency(urgency), "-", " "))
}

func displayStatusUrgency(urgency core.StatusUrgency) string {
	return strings.ReplaceAll(string(urgency), "_", "-")
}
