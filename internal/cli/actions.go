package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

const (
	actionDescriptionWidth = 45
	actionShortIDWidth     = 10
	actionPersonWidth      = 15
	actionDateWidth        = 10
	actionSourceWidth      = 12
	actionViewLabelWidth   = 12
)

type actionAddFlags struct {
	description string
	ownerKind   string
	ownerPerson string
	due         string
}

type actionStatusFlags struct {
	status string
}

func newActionsCmd(app *App) *cobra.Command {
	var byPerson bool

	cmd := &cobra.Command{
		Use:   "actions [person]",
		Short: "Manage action items",
		Args:  cobra.MaximumNArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 && byPerson {
				return renderError(cmd, fmt.Errorf("--by-person cannot be used with a person argument"))
			}
			return runActionsList(cmd, app, args, byPerson)
		}),
	}
	cmd.Flags().BoolVar(&byPerson, "by-person", false, "Group cross-person actions by person")
	cmd.AddCommand(newActionsAddCmd(app))
	cmd.AddCommand(newActionsViewCmd(app))
	cmd.AddCommand(newActionsStatusCmd(app))
	return cmd
}

func newActionsAddCmd(app *App) *cobra.Command {
	var flags actionAddFlags

	cmd := &cobra.Command{
		Use:   "add <person>",
		Short: "Add an action item for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newActionService(app).CreateAction(cmd.Context(), core.CreateActionInput{
				PersonRef:      args[0],
				Description:    flags.description,
				OwnerKind:      flags.ownerKind,
				OwnerPersonRef: flags.ownerPerson,
				DueDate:        flags.due,
			})
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeActionJSON(cmd, result.Action, core.ActionUrgencyNoDueDate)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Action created: %q for %s",
				result.Action.Description,
				formatPersonName(renderer, result.Person.Name),
			)
		}),
	}

	cmd.Flags().StringVar(&flags.description, "description", "", "Action description (required)")
	cmd.Flags().StringVar(&flags.ownerKind, "owner-kind", "manager", "Owner kind: manager, report, self, other")
	cmd.Flags().StringVar(&flags.ownerPerson, "owner-person", "", "Optional owner person reference")
	cmd.Flags().StringVar(&flags.due, "due", "", "Due date in YYYY-MM-DD format")
	return cmd
}

func newActionsStatusCmd(app *App) *cobra.Command {
	var flags actionStatusFlags

	cmd := &cobra.Command{
		Use:   "status <action-id>",
		Short: "Update an action status",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newActionService(app).UpdateActionStatus(cmd.Context(), args[0], flags.status, time.Now().UTC())
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeActionJSON(cmd, view.Action, view.Urgency)
			}
			return renderSuccess(cmd, "%s", formatActionStatusMessage(view.Action))
		}),
	}

	cmd.Flags().StringVar(&flags.status, "status", "", "Action status: open, completed")
	return cmd
}

func newActionsViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <id>",
		Short: "View an action item",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			now := time.Now()
			view, err := newActionService(app).ViewAction(cmd.Context(), args[0], now)
			if err != nil {
				return renderActionViewError(cmd, err)
			}
			if app.JSONOutput {
				return writeActionJSON(cmd, view.Action, view.Urgency)
			}
			return writeActionViewHuman(cmd, view.Action, view.Urgency, rendererForCommand(cmd), now)
		}),
	}
}

func runActionsList(cmd *cobra.Command, app *App, args []string, byPerson bool) error {
	service := newActionService(app)
	now := time.Now()

	switch {
	case len(args) == 1:
		view, err := service.ListActionsByPerson(cmd.Context(), args[0], now)
		if err != nil {
			return renderPersonLifecycleError(cmd, err)
		}
		if app.JSONOutput {
			return writePersonActionListJSON(cmd, view)
		}
		return writePersonActionListHuman(cmd, view, now)
	case byPerson:
		view, err := service.ListOpenActionsByPerson(cmd.Context(), now)
		if err != nil {
			return renderError(cmd, err)
		}
		if app.JSONOutput {
			return writeActionByPersonDashboardJSON(cmd, view)
		}
		return writeActionByPersonDashboardHuman(cmd, view, now)
	default:
		view, err := service.ListOpenActions(cmd.Context(), now)
		if err != nil {
			return renderError(cmd, err)
		}
		if app.JSONOutput {
			return writeActionDashboardJSON(cmd, view)
		}
		return writeActionDashboardHuman(cmd, view, now)
	}
}

func newActionService(app *App) *core.ActionService {
	return core.NewActionService(
		db.NewPersonRepository(app.DB),
		db.NewActionRepository(app.DB),
	)
}

func writeActionDashboardHuman(cmd *cobra.Command, view *core.ActionDashboard, now time.Time) error {
	if view.Total == 0 {
		return renderActionableHint(
			cmd,
			"No open actions. Create one: ",
			"whet actions add <person> --description ...",
		)
	}
	if err := writeActionUrgencyGroups(cmd, view.Groups, true, now); err != nil {
		return err
	}
	return writeActionSummary(cmd, view.Groups)
}

func writeActionByPersonDashboardHuman(cmd *cobra.Command, view *core.ActionByPersonDashboard, now time.Time) error {
	renderer := rendererForCommand(cmd)
	if view.Total == 0 {
		return renderActionableHint(
			cmd,
			"No open actions. Create one: ",
			"whet actions add <person> --description ...",
		)
	}
	for i, group := range view.Groups {
		if i > 0 {
			if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("person-name", group.PersonName)); err != nil {
			return err
		}
		if err := writeActionEntriesHuman(cmd, group.Actions, false, now); err != nil {
			return err
		}
	}
	return nil
}

func writePersonActionListHuman(cmd *cobra.Command, view *core.PersonActionList, now time.Time) error {
	renderer := rendererForCommand(cmd)
	header := formatPersonScopedText(renderer, "Open actions for ", view.Person.Name, ":")
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), header); err != nil {
		return err
	}
	if len(view.Actions) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No open actions for ", view.Person.Name, ". Create one: "),
			fmt.Sprintf("whet actions add %s --description ...", quoteHintArg(view.Person.Name)),
		)
	}
	return writeActionEntriesHuman(cmd, view.Actions, false, now)
}

func writeActionUrgencyGroups(
	cmd *cobra.Command,
	groups []core.ActionUrgencyGroup,
	showPerson bool,
	now time.Time,
) error {
	renderer := rendererForCommand(cmd)
	for i, group := range groups {
		if i > 0 {
			if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
				return err
			}
		}
		header := renderer.Colorize("header", displayActionUrgencyHeader(group.Urgency))
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), header); err != nil {
			return err
		}
		if err := writeActionEntriesHuman(cmd, group.Actions, showPerson, now); err != nil {
			return err
		}
	}
	return nil
}

func writeActionEntriesHuman(cmd *cobra.Command, entries []core.ActionEntry, showPerson bool, now time.Time) error {
	renderer := rendererForCommand(cmd)
	for _, entry := range entries {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), formatActionLine(entry, showPerson, renderer, now)); err != nil {
			return err
		}
	}
	return nil
}

func formatActionLine(
	entry core.ActionEntry,
	showPerson bool,
	renderer display.Renderer,
	now time.Time,
) string {
	tintRole := actionUrgencyTintRole(entry.Urgency)
	colorizeLabels := tintRole == ""
	parts := []string{display.PadRight(entry.Action.Description, actionDescriptionWidth)}
	shortToken := "[" + shortID(entry.Action.ID) + "]"
	parts = append(
		parts,
		formatActionLabelColumn(shortToken, actionShortIDWidth, renderer, colorizeLabels),
	)
	if showPerson {
		parts = append(parts, formatPersonNamePadded(renderer, entry.Action.PersonName, actionPersonWidth))
	}
	due := formatActionDue(entry.Action.DueDate, entry.Urgency, renderer, now)
	parts = append(parts, display.PadRight(due, actionDateWidth))
	hasSourceTag := false
	if tag := formatActionSourceTag(entry.Action.SourceType); tag != "" {
		hasSourceTag = true
		parts = append(parts, formatActionLabelColumn(tag, actionSourceWidth, renderer, colorizeLabels))
	}
	line := strings.Join(parts, "  ")
	if !hasSourceTag {
		line = strings.TrimRight(line, " ")
	}
	line = fmt.Sprintf("%s %s", formatActionSymbol(entry.Urgency, renderer), line)
	if tintRole != "" {
		return renderer.Colorize(tintRole, line)
	}
	return line
}

func formatActionLabelColumn(value string, width int, renderer display.Renderer, colorize bool) string {
	padded := display.PadRight(value, width)
	if !colorize || value == "" {
		return padded
	}

	padding := strings.TrimPrefix(padded, value)
	return renderer.Colorize("label", value) + padding
}

func formatActionStatusMessage(action any) string {
	view, ok := actionLikeFromAny(action)
	if !ok {
		return ""
	}
	if view.Status == "completed" {
		return fmt.Sprintf("Action item completed: %q", view.Description)
	}
	return fmt.Sprintf("Action status updated: %q [%s]", view.Description, displayActionStatus(view.Status))
}

func writeActionSummary(cmd *cobra.Command, groups []core.ActionUrgencyGroup) error {
	counts := map[core.ActionUrgency]int{
		core.ActionUrgencyOverdue:   0,
		core.ActionUrgencyDueSoon:   0,
		core.ActionUrgencyNoDueDate: 0,
	}
	total := 0
	for _, group := range groups {
		counts[group.Urgency] = len(group.Actions)
		total += len(group.Actions)
	}
	summary := []string{
		fmt.Sprintf("%d overdue", counts[core.ActionUrgencyOverdue]),
		fmt.Sprintf("%d due soon", counts[core.ActionUrgencyDueSoon]),
		fmt.Sprintf("%d no due date", counts[core.ActionUrgencyNoDueDate]),
		fmt.Sprintf("%d total open", total),
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "\n%s\n", strings.Join(summary, displaySeparator(rendererForCommand(cmd))))
	return err
}

func formatActionSymbol(urgency core.ActionUrgency, renderer display.Renderer) string {
	switch urgency {
	case core.ActionUrgencyOverdue:
		return renderer.Symbol("error")
	default:
		return renderer.Symbol("info")
	}
}

func formatActionDue(
	dueDate string,
	urgency core.ActionUrgency,
	renderer display.Renderer,
	now time.Time,
) string {
	trimmed := strings.TrimSpace(dueDate)
	if trimmed == "" {
		return ""
	}

	due, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return trimmed
	}

	days := statusDayDiff(due, now)
	switch urgency {
	case core.ActionUrgencyOverdue:
		if days < 0 && days >= -7 {
			return fmt.Sprintf("%d day%s", -days, plural(-days))
		}
	case core.ActionUrgencyDueSoon:
		if days >= 0 && days <= 7 {
			return renderer.RelativeDate(due, now)
		}
	}
	return renderer.FormatDate(due)
}

func formatActionSourceTag(sourceType string) string {
	trimmed := strings.TrimSpace(sourceType)
	if trimmed == "" {
		return ""
	}
	return "[" + displayActionSourceType(trimmed) + "]"
}

func actionUrgencyTintRole(urgency core.ActionUrgency) string {
	switch urgency {
	case core.ActionUrgencyOverdue:
		return "overdue"
	case core.ActionUrgencyDueSoon:
		return "approaching"
	default:
		return ""
	}
}

func writeActionJSON(cmd *cobra.Command, action any, urgency core.ActionUrgency) error {
	return writeJSON(cmd, actionToMap(action, urgency))
}

func writeActionViewHuman(
	cmd *cobra.Command,
	action any,
	urgency core.ActionUrgency,
	renderer display.Renderer,
	now time.Time,
) error {
	view, ok := actionLikeFromAny(action)
	if !ok {
		return fmt.Errorf("unsupported action view type %T", action)
	}
	lines := []string{
		formatActionViewLine(renderer, "ID:", view.ID),
		formatActionViewLine(renderer, "Person:", formatPersonName(renderer, view.PersonName)),
		formatActionViewLine(renderer, "Description:", view.Description),
		formatActionViewLine(renderer, "Status:", displayActionStatus(view.Status)),
	}
	if due := formatActionViewDueDate(view.DueDate, urgency, renderer, now); due != "" {
		lines = append(lines, formatActionViewLine(renderer, "Due date:", due))
	}
	if source := formatActionViewSource(view.SourceType); source != "" {
		lines = append(lines, formatActionViewLine(renderer, "Source:", source))
	}
	if owner := formatActionViewOwner(action, renderer); owner != "" {
		lines = append(lines, formatActionViewLine(renderer, "Owner:", owner))
	}
	lines = append(lines, formatActionViewLine(renderer, "Created:", renderer.FormatDate(view.CreatedAt.UTC())))
	lines = append(lines, formatActionViewLine(renderer, "Updated:", renderer.FormatDate(view.UpdatedAt.UTC())))
	output := colorizeDetailBlock(renderer, actionUrgencyTintRole(urgency), strings.Join(lines, "\n"))
	_, err := fmt.Fprintln(cmd.OutOrStdout(), output)
	return err
}

func formatActionViewLine(renderer display.Renderer, label string, value string) string {
	return renderer.Colorize("label", display.PadRight(label, actionViewLabelWidth)) + " " + value
}

func renderActionViewError(cmd *cobra.Command, err error) error {
	var lookupErr *core.ActionLookupError
	if !errors.As(err, &lookupErr) {
		return renderError(cmd, err)
	}

	switch lookupErr.Kind {
	case core.ActionLookupAmbiguous:
		return renderError(cmd, fmt.Errorf("%s:\n%s", lookupErr.Error(), formatActionLookupCandidates(lookupErr.Candidates)))
	case core.ActionLookupNotFound:
		return renderError(cmd, fmt.Errorf("%s try `whet actions` or `whet actions <person>`", lookupErr.Error()))
	default:
		return renderError(cmd, err)
	}
}

func formatActionViewDueDate(
	dueDate string,
	urgency core.ActionUrgency,
	renderer display.Renderer,
	now time.Time,
) string {
	trimmed := strings.TrimSpace(dueDate)
	if trimmed == "" {
		return ""
	}

	due, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return trimmed
	}

	days := statusDayDiff(due, now)
	switch urgency {
	case core.ActionUrgencyOverdue:
		if days < 0 && days >= -7 {
			return fmt.Sprintf("%s  (%d day%s overdue)", renderer.FormatDate(due), -days, plural(-days))
		}
	case core.ActionUrgencyDueSoon:
		if days >= 0 && days <= 7 {
			return fmt.Sprintf("%s  (%s)", renderer.FormatDate(due), renderer.RelativeDate(due, now))
		}
	}
	return renderer.FormatDate(due)
}

func formatActionViewSource(sourceType string) string {
	return strings.TrimSpace(displayActionSourceType(strings.TrimSpace(sourceType)))
}

func formatActionViewOwner(action any, renderer display.Renderer) string {
	view, ok := actionLikeFromAny(action)
	if !ok {
		return ""
	}
	switch view.OwnerKind {
	case "manager", "self":
		return view.OwnerKind
	case "report", "other":
		if strings.TrimSpace(view.OwnerPersonName) != "" {
			return view.OwnerKind + displaySeparator(renderer) + formatPersonName(renderer, view.OwnerPersonName)
		}
		return view.OwnerKind
	default:
		return strings.TrimSpace(view.OwnerKind)
	}
}

func formatActionLookupCandidates(candidates []core.ActionLookupCandidate) string {
	lines := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		lines = append(lines, fmt.Sprintf(
			"  - %s  %s  %s",
			candidate.ID,
			candidate.PersonName,
			truncateActionLookupDescription(candidate.Description),
		))
	}
	return strings.Join(lines, "\n")
}

func truncateActionLookupDescription(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return trimmed
	}
	runes := []rune(trimmed)
	if len(runes) <= 60 {
		return trimmed
	}
	return string(runes[:57]) + "..."
}

func writeActionDashboardJSON(cmd *cobra.Command, view *core.ActionDashboard) error {
	groups := make([]map[string]any, 0, len(view.Groups))
	for _, group := range view.Groups {
		groups = append(groups, map[string]any{
			"urgency": displayActionUrgency(group.Urgency),
			"actions": actionEntriesToMaps(group.Actions),
		})
	}
	return writeJSON(cmd, map[string]any{
		"group_by":   "urgency",
		"groups":     groups,
		"total_open": view.Total,
	})
}

func writeActionByPersonDashboardJSON(cmd *cobra.Command, view *core.ActionByPersonDashboard) error {
	groups := make([]map[string]any, 0, len(view.Groups))
	for _, group := range view.Groups {
		groups = append(groups, map[string]any{
			"person_id":   group.PersonID,
			"person_name": group.PersonName,
			"actions":     actionEntriesToMaps(group.Actions),
		})
	}
	return writeJSON(cmd, map[string]any{
		"group_by":   "person",
		"groups":     groups,
		"total_open": view.Total,
	})
}

func writePersonActionListJSON(cmd *cobra.Command, view *core.PersonActionList) error {
	return writeJSON(cmd, map[string]any{
		"person_id":   view.Person.ID,
		"person_name": view.Person.Name,
		"actions":     actionEntriesToMaps(view.Actions),
	})
}

func actionEntriesToMaps(entries []core.ActionEntry) []map[string]any {
	items := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		items = append(items, actionToMap(entry.Action, entry.Urgency))
	}
	return items
}

func actionToMap(action any, urgency core.ActionUrgency) map[string]any {
	view, ok := actionLikeFromAny(action)
	if !ok {
		return map[string]any{}
	}
	out := map[string]any{
		"id":          view.ID,
		"person_id":   view.PersonID,
		"person_name": view.PersonName,
		"description": view.Description,
		"owner_kind":  view.OwnerKind,
		"status":      displayActionStatus(view.Status),
		"created_at":  view.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":  view.UpdatedAt.UTC().Format(time.RFC3339),
		"urgency":     displayActionUrgency(urgency),
	}
	if view.OwnerPersonID != "" {
		out["owner_person_id"] = view.OwnerPersonID
	}
	if view.OwnerPersonName != "" {
		out["owner_person_name"] = view.OwnerPersonName
	}
	if view.DueDate != "" {
		out["due_date"] = view.DueDate
	}
	if view.SourceType != "" {
		out["source_type"] = displayActionSourceType(view.SourceType)
	}
	if view.SourceID != "" {
		out["source_id"] = view.SourceID
	}
	if view.CompletedAt != nil {
		out["completed_at"] = view.CompletedAt.UTC().Format(time.RFC3339)
	}
	return out
}

type actionLike struct {
	ID              string
	PersonID        string
	PersonName      string
	Description     string
	OwnerKind       string
	OwnerPersonID   string
	OwnerPersonName string
	Status          string
	DueDate         string
	SourceType      string
	SourceID        string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	CompletedAt     *time.Time
}

func actionLikeFromAny(action any) (actionLike, bool) {
	switch v := action.(type) {
	case *db.ActionItem:
		if v == nil {
			return actionLike{}, false
		}
		return actionLike{
			ID:              v.ID,
			PersonID:        v.PersonID,
			PersonName:      v.PersonName,
			Description:     v.Description,
			OwnerKind:       v.OwnerKind,
			OwnerPersonID:   v.OwnerPersonID,
			OwnerPersonName: v.OwnerPersonName,
			Status:          v.Status,
			DueDate:         v.DueDate,
			SourceType:      v.SourceType,
			SourceID:        v.SourceID,
			CreatedAt:       v.CreatedAt,
			UpdatedAt:       v.UpdatedAt,
			CompletedAt:     v.CompletedAt,
		}, true
	case *core.ActionRecordView:
		if v == nil {
			return actionLike{}, false
		}
		return actionLike{
			ID:              v.ID,
			PersonID:        v.PersonID,
			PersonName:      v.PersonName,
			Description:     v.Description,
			OwnerKind:       v.OwnerKind,
			OwnerPersonID:   v.OwnerPersonID,
			OwnerPersonName: v.OwnerPersonName,
			Status:          v.Status,
			DueDate:         v.DueDate,
			SourceType:      v.SourceType,
			SourceID:        v.SourceID,
			CreatedAt:       v.CreatedAt,
			UpdatedAt:       v.UpdatedAt,
			CompletedAt:     v.CompletedAt,
		}, true
	default:
		return actionLike{}, false
	}
}

func displayActionUrgencyHeader(urgency core.ActionUrgency) string {
	switch urgency {
	case core.ActionUrgencyOverdue:
		return "OVERDUE"
	case core.ActionUrgencyDueSoon:
		return "DUE SOON"
	default:
		return "NO DUE DATE"
	}
}

func displayActionUrgency(urgency core.ActionUrgency) string {
	return strings.ReplaceAll(string(urgency), "_", "-")
}

func displayActionSourceType(sourceType string) string {
	return strings.ReplaceAll(sourceType, "_", "-")
}

func displayActionStatus(status string) string {
	return strings.ReplaceAll(status, "_", "-")
}
