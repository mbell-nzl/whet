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
	goalListTitleWidth = 28
	goalViewLabelWidth = 12
)

type goalAddFlags struct {
	title       string
	description string
	due         string
}

type goalStatusFlags struct {
	status string
}

func newGoalCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "goal",
		Short: "Create and track goals",
	}
	cmd.AddCommand(newGoalAddCmd(app))
	cmd.AddCommand(newGoalListCmd(app))
	cmd.AddCommand(newGoalViewCmd(app))
	cmd.AddCommand(newGoalStatusCmd(app))
	return cmd
}

func newGoalAddCmd(app *App) *cobra.Command {
	var flags goalAddFlags

	cmd := &cobra.Command{
		Use:   "add <person>",
		Short: "Add a goal for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newGoalService(app).CreateGoal(cmd.Context(), core.CreateGoalInput{
				PersonRef:   args[0],
				Title:       flags.title,
				Description: flags.description,
				DueDate:     flags.due,
			})
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeGoalJSON(cmd, result.Goal, core.DueStateNone)
			}
			return renderSuccess(cmd, "%s", formatGoalCreatedMessage(result))
		}),
	}

	cmd.Flags().StringVar(&flags.title, "title", "", "Goal title (required)")
	cmd.Flags().StringVar(&flags.description, "description", "", "Goal description")
	cmd.Flags().StringVar(&flags.due, "due", "", "Due date in YYYY-MM-DD format")
	return cmd
}

func newGoalListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list <person>",
		Short: "List goals for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			now := time.Now()
			view, err := newGoalService(app).ListGoals(cmd.Context(), args[0], now)
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeGoalListJSON(cmd, view)
			}
			return writeGoalListHuman(cmd, view, rendererForCommand(cmd), now)
		}),
	}
}

func newGoalViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <goal-id>",
		Short: "View a goal",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			now := time.Now()
			view, err := newGoalService(app).ViewGoal(cmd.Context(), args[0], now)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeGoalJSON(cmd, view.Goal, view.DueState)
			}
			return writeGoalHuman(cmd, view.Goal, view.DueState, rendererForCommand(cmd), now)
		}),
	}
}

func newGoalStatusCmd(app *App) *cobra.Command {
	var flags goalStatusFlags

	cmd := &cobra.Command{
		Use:   "status <goal-id>",
		Short: "Update a goal status",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newGoalService(app).UpdateGoalStatus(cmd.Context(), args[0], flags.status, time.Now().UTC())
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeGoalJSON(cmd, view.Goal, view.DueState)
			}
			return renderSuccess(cmd, "Goal status updated: %q [%s]", view.Goal.Title, displayGoalStatus(view.Goal.Status))
		}),
	}

	cmd.Flags().StringVar(&flags.status, "status", "", "Goal status: open, in-progress, completed, abandoned")
	return cmd
}

func newGoalService(app *App) *core.GoalService {
	return core.NewGoalService(
		db.NewPersonRepository(app.DB),
		db.NewGoalRepository(app.DB),
	)
}

func writeGoalListHuman(
	cmd *cobra.Command,
	view *core.GoalListView,
	renderer display.Renderer,
	now time.Time,
) error {
	if _, err := fmt.Fprintln(
		cmd.OutOrStdout(),
		formatPersonScopedText(renderer, "Goals for ", view.Person.Name, ":"),
	); err != nil {
		return err
	}
	if len(view.Goals) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No goals for ", view.Person.Name, ". Add one: "),
			fmt.Sprintf("whet goal add %s --title \"...\"", quoteHintArg(view.Person.Name)),
		)
	}
	return writeGoalEntriesHumanWithRenderer(cmd, view.Goals, renderer, now)
}

func formatGoalCreatedMessage(result *core.GoalCreateResult) string {
	message := fmt.Sprintf("Goal created: %q", result.Goal.Title)
	if result.Goal.DueDate != "" {
		message += fmt.Sprintf(" (due %s)", result.Goal.DueDate)
	}
	return message
}

func writeGoalEntriesHuman(cmd *cobra.Command, goals []core.GoalEntry, renderer display.Renderer) error {
	for _, entry := range goals {
		shortToken := formatLabelToken(renderer, shortID(entry.Goal.ID))
		line := fmt.Sprintf("- %s [%s] %s", shortToken, displayGoalStatus(entry.Goal.Status), entry.Goal.Title)
		if entry.DueState != core.DueStateNone {
			line += fmt.Sprintf(" [%s]", displayDueState(entry.DueState))
		}
		if entry.Goal.DueDate != "" {
			line += fmt.Sprintf(" (due %s)", formatGoalEmbeddedDue(entry.Goal.DueDate, renderer))
		}
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func writeGoalEntriesHumanWithRenderer(
	cmd *cobra.Command,
	goals []core.GoalEntry,
	renderer display.Renderer,
	now time.Time,
) error {
	for _, status := range orderedGoalStatuses() {
		group := filterGoalsByStatus(goals, status)
		if len(group) == 0 {
			continue
		}

		if _, err := fmt.Fprintln(
			cmd.OutOrStdout(),
			renderer.Colorize("header", displayGoalStatusHeader(status)),
		); err != nil {
			return err
		}
		for _, entry := range group {
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), formatGoalLine(entry, renderer, now)); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeGoalHuman(
	cmd *cobra.Command,
	goal *core.GoalRecordView,
	dueState core.DueState,
	renderer display.Renderer,
	now time.Time,
) error {
	lines := []string{
		formatGoalViewLine(renderer, "ID:", goal.ID),
		formatGoalViewLine(renderer, "Person:", formatPersonName(renderer, goal.PersonName)),
		formatGoalViewLine(renderer, "Title:", goal.Title),
		formatGoalViewLine(renderer, "Status:", displayGoalStatus(goal.Status)),
		formatGoalViewLine(renderer, "Created:", renderer.FormatDate(goal.CreatedAt.UTC())),
		formatGoalViewLine(renderer, "Updated:", renderer.FormatDate(goal.UpdatedAt.UTC())),
	}
	if due := formatGoalViewDueDate(goal.DueDate, renderer, now); due != "" {
		line := formatGoalViewLine(renderer, "Due date:", due)
		lines = append(lines[:4], append([]string{line}, lines[4:]...)...)
	}
	output := strings.Join(lines, "\n")
	if strings.TrimSpace(goal.Description) != "" {
		output += "\n\n" + goal.Description
	}
	output = colorizeDetailBlock(renderer, goalUrgencyTintRole(dueState), output)
	_, err := fmt.Fprintln(cmd.OutOrStdout(), output)
	return err
}

func orderedGoalStatuses() []string {
	return []string{"open", "in_progress", "completed", "abandoned"}
}

func filterGoalsByStatus(goals []core.GoalEntry, status string) []core.GoalEntry {
	filtered := make([]core.GoalEntry, 0, len(goals))
	for _, entry := range goals {
		if entry.Goal.Status == status {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}

func formatGoalLine(entry core.GoalEntry, renderer display.Renderer, now time.Time) string {
	parts := []string{
		"- " + formatLabelToken(renderer, shortID(entry.Goal.ID)),
		display.PadRight(entry.Goal.Title, goalListTitleWidth),
	}
	if due := formatGoalDue(entry.Goal.DueDate, renderer, now); due != "" {
		parts = append(parts, due)
	}
	line := strings.TrimRight(strings.Join(parts, "  "), " ")
	if tint := goalUrgencyTintRole(entry.DueState); tint != "" {
		return renderer.Colorize(tint, line)
	}
	return line
}

func formatGoalDue(dueDate string, renderer display.Renderer, now time.Time) string {
	trimmed := strings.TrimSpace(dueDate)
	if trimmed == "" {
		return ""
	}

	due, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return trimmed
	}

	if days := statusDayDiff(due, now); days >= -14 && days <= 14 {
		return renderer.RelativeDate(due, now)
	}
	return renderer.FormatDate(due)
}

func formatGoalEmbeddedDue(dueDate string, renderer display.Renderer) string {
	trimmed := strings.TrimSpace(dueDate)
	if trimmed == "" {
		return ""
	}

	due, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return trimmed
	}
	return renderer.FormatDate(due)
}

func formatGoalViewLine(renderer display.Renderer, label string, value string) string {
	return renderer.Colorize("label", display.PadRight(label, goalViewLabelWidth)) + " " + value
}

func formatGoalViewDueDate(dueDate string, renderer display.Renderer, now time.Time) string {
	formatted := formatGoalDue(dueDate, renderer, now)
	if formatted == "" {
		return ""
	}

	due, err := time.Parse("2006-01-02", strings.TrimSpace(dueDate))
	if err != nil {
		return formatted
	}

	absolute := renderer.FormatDate(due)
	relative := renderer.RelativeDate(due, now)
	if relative == absolute {
		return absolute
	}
	return fmt.Sprintf("%s [%s]", absolute, relative)
}

func displayGoalStatusHeader(status string) string {
	header := strings.ReplaceAll(displayGoalStatus(status), "-", " ")
	return strings.ToUpper(header)
}

func goalUrgencyTintRole(state core.DueState) string {
	switch state {
	case core.DueStateOverdue:
		return "overdue"
	case core.DueStateApproachingDue:
		return "approaching"
	default:
		return ""
	}
}

func writeGoalJSON(cmd *cobra.Command, goal any, dueState core.DueState) error {
	return writeJSON(cmd, goalToMap(goal, dueState))
}

func writeGoalListJSON(cmd *cobra.Command, view *core.GoalListView) error {
	goals := make([]map[string]any, 0, len(view.Goals))
	for _, entry := range view.Goals {
		goals = append(goals, goalToMap(entry.Goal, entry.DueState))
	}
	return writeJSON(cmd, map[string]any{
		"person_id":   view.Person.ID,
		"person_name": view.Person.Name,
		"goals":       goals,
	})
}

func goalToMap(goal any, dueState core.DueState) map[string]any {
	view, ok := goalLikeFromAny(goal)
	if !ok {
		return map[string]any{}
	}
	out := map[string]any{
		"id":          view.ID,
		"person_id":   view.PersonID,
		"person_name": view.PersonName,
		"title":       view.Title,
		"status":      displayGoalStatus(view.Status),
		"created_at":  view.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":  view.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if view.Description != "" {
		out["description"] = view.Description
	}
	if view.DueDate != "" {
		out["due_date"] = view.DueDate
	}
	if dueState != core.DueStateNone {
		out["due_state"] = displayDueState(dueState)
	}
	if view.CompletedAt != nil {
		out["completed_at"] = view.CompletedAt.UTC().Format(time.RFC3339)
	}
	return out
}

type goalLike struct {
	ID          string
	PersonID    string
	PersonName  string
	Title       string
	Description string
	Status      string
	DueDate     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
}

func goalLikeFromAny(goal any) (goalLike, bool) {
	switch v := goal.(type) {
	case *db.Goal:
		if v == nil {
			return goalLike{}, false
		}
		return goalLike{
			ID:          v.ID,
			PersonID:    v.PersonID,
			PersonName:  v.PersonName,
			Title:       v.Title,
			Description: v.Description,
			Status:      v.Status,
			DueDate:     v.DueDate,
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
			CompletedAt: v.CompletedAt,
		}, true
	case *core.GoalRecordView:
		if v == nil {
			return goalLike{}, false
		}
		return goalLike{
			ID:          v.ID,
			PersonID:    v.PersonID,
			PersonName:  v.PersonName,
			Title:       v.Title,
			Description: v.Description,
			Status:      v.Status,
			DueDate:     v.DueDate,
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
			CompletedAt: v.CompletedAt,
		}, true
	default:
		return goalLike{}, false
	}
}

func displayGoalStatus(status string) string {
	return strings.ReplaceAll(status, "_", "-")
}

func displayDueState(state core.DueState) string {
	return strings.ReplaceAll(string(state), "_", "-")
}
