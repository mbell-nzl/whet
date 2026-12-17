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
	onboardingPlanLabelWidth        = 9
	onboardingMilestoneTitleWidth   = 42
	onboardingMilestoneStatusWidth  = 10
	onboardingMilestoneShortIDWidth = 10
	onboardingApproachingDays       = 3
	onboardingDateLayout            = "2006-01-02"
)

type onboardingTemplateAddFlags struct {
	name        string
	description string
}

type onboardingTemplateUpdateFlags struct {
	name        string
	description string
}

type onboardingMilestoneFlags struct {
	title       string
	description string
	category    string
	days        int
	sortOrder   int
}

type onboardingAssignFlags struct {
	template string
}

type onboardingCompleteFlags struct {
	noteIDs []string
}

func newOnboardingCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "onboarding",
		Short: "Manage onboarding templates and plans",
	}
	cmd.AddCommand(newOnboardingAssignCmd(app))
	cmd.AddCommand(newOnboardingViewCmd(app))
	cmd.AddCommand(newOnboardingCompleteCmd(app))
	cmd.AddCommand(newOnboardingTemplateCmd(app))
	return cmd
}

func newOnboardingAssignCmd(app *App) *cobra.Command {
	var flags onboardingAssignFlags

	cmd := &cobra.Command{
		Use:   "assign <person>",
		Short: "Assign an onboarding template to a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newOnboardingService(app).AssignPlan(cmd.Context(), args[0], flags.template)
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingPlanJSON(cmd, view)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Onboarding plan assigned: %s -> %s",
				formatPersonName(renderer, view.Person.Name),
				view.Plan.TemplateName,
			)
		}),
	}

	cmd.Flags().StringVar(&flags.template, "template", "", "Onboarding template name")
	return cmd
}

func newOnboardingViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <person>",
		Short: "View an active onboarding plan",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newOnboardingService(app).ViewPlan(cmd.Context(), args[0])
			if err != nil {
				if !app.JSONOutput {
					if personName, ok := missingOnboardingPlanPerson(err); ok {
						return renderActionableHint(
							cmd,
							"No onboarding plan. Start one: ",
							fmt.Sprintf("whet onboarding assign %s --template ...", quoteHintArg(personName)),
						)
					}
				}
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingPlanJSON(cmd, view)
			}
			return writeOnboardingPlanHuman(cmd, view)
		}),
	}
}

func newOnboardingCompleteCmd(app *App) *cobra.Command {
	var flags onboardingCompleteFlags

	cmd := &cobra.Command{
		Use:   "complete <person> <milestone-id>",
		Short: "Complete an onboarding milestone",
		Args:  cobra.ExactArgs(2),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newOnboardingService(app).CompleteMilestone(cmd.Context(), core.CompleteOnboardingMilestoneInput{
				PersonRef:     args[0],
				MilestoneID:   args[1],
				LinkedNoteIDs: flags.noteIDs,
			})
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingPlanJSON(cmd, result.View)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Onboarding milestone completed: %s -> %s",
				formatPersonName(renderer, result.View.Person.Name),
				result.Milestone.Title,
			)
		}),
	}

	cmd.Flags().StringArrayVar(&flags.noteIDs, "note-id", nil, "Existing note ID to link (repeatable)")
	return cmd
}

func newOnboardingTemplateCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "template",
		Short: "Manage onboarding templates",
	}
	cmd.AddCommand(newOnboardingTemplateListCmd(app))
	cmd.AddCommand(newOnboardingTemplateViewCmd(app))
	cmd.AddCommand(newOnboardingTemplateAddCmd(app))
	cmd.AddCommand(newOnboardingTemplateDuplicateCmd(app))
	cmd.AddCommand(newOnboardingTemplateUpdateCmd(app))
	cmd.AddCommand(newOnboardingTemplateMilestoneCmd(app))
	return cmd
}

func newOnboardingTemplateListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List onboarding templates",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			templates, err := newOnboardingService(app).ListTemplates(cmd.Context())
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateListJSON(cmd, templates)
			}
			return writeOnboardingTemplateListHuman(cmd, templates)
		}),
	}
}

func newOnboardingTemplateViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <name>",
		Short: "View an onboarding template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newOnboardingService(app).GetTemplate(cmd.Context(), args[0])
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateJSON(cmd, tmpl)
			}
			return writeOnboardingTemplateHuman(cmd, tmpl)
		}),
	}
}

func newOnboardingTemplateAddCmd(app *App) *cobra.Command {
	var flags onboardingTemplateAddFlags

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Create an empty onboarding template",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newOnboardingService(app).CreateTemplate(cmd.Context(), core.CreateOnboardingTemplateInput{
				Name:        flags.name,
				Description: flags.description,
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Onboarding template created: %s", tmpl.Name)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Template name")
	cmd.Flags().StringVar(&flags.description, "description", "", "Template description")
	return cmd
}

func newOnboardingTemplateDuplicateCmd(app *App) *cobra.Command {
	var newName string

	cmd := &cobra.Command{
		Use:   "duplicate <source>",
		Short: "Duplicate an onboarding template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newOnboardingService(app).DuplicateTemplate(cmd.Context(), args[0], newName)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Onboarding template duplicated: %s", tmpl.Name)
		}),
	}

	cmd.Flags().StringVar(&newName, "name", "", "New template name")
	return cmd
}

func newOnboardingTemplateUpdateCmd(app *App) *cobra.Command {
	var flags onboardingTemplateUpdateFlags

	cmd := &cobra.Command{
		Use:   "update <name>",
		Short: "Update onboarding template metadata",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input := core.UpdateOnboardingTemplateInput{}
			if cmd.Flags().Changed("name") {
				input.Name = &flags.name
			}
			if cmd.Flags().Changed("description") {
				input.Description = &flags.description
			}
			tmpl, err := newOnboardingService(app).UpdateTemplate(cmd.Context(), args[0], input)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Onboarding template updated: %s", tmpl.Name)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Updated template name")
	cmd.Flags().StringVar(&flags.description, "description", "", "Updated template description")
	return cmd
}

func newOnboardingTemplateMilestoneCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "milestone",
		Short: "Manage onboarding template milestones",
	}
	cmd.AddCommand(newOnboardingTemplateMilestoneAddCmd(app))
	cmd.AddCommand(newOnboardingTemplateMilestoneUpdateCmd(app))
	cmd.AddCommand(newOnboardingTemplateMilestoneRemoveCmd(app))
	return cmd
}

func newOnboardingTemplateMilestoneAddCmd(app *App) *cobra.Command {
	var flags onboardingMilestoneFlags

	cmd := &cobra.Command{
		Use:   "add <template>",
		Short: "Add a milestone to an onboarding template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input := core.AddOnboardingMilestoneInput{
				TemplateName:  args[0],
				Title:         flags.title,
				Description:   flags.description,
				Category:      flags.category,
				DaysFromStart: flags.days,
			}
			if cmd.Flags().Changed("sort-order") {
				input.SortOrder = &flags.sortOrder
			}
			tmpl, err := newOnboardingService(app).AddMilestone(cmd.Context(), input)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Onboarding milestone added to %s: %s", tmpl.Name, flags.title)
		}),
	}

	configureOnboardingMilestoneFlags(cmd, &flags)
	return cmd
}

func newOnboardingTemplateMilestoneUpdateCmd(app *App) *cobra.Command {
	var flags onboardingMilestoneFlags

	cmd := &cobra.Command{
		Use:   "update <milestone-id>",
		Short: "Update an onboarding template milestone",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input := core.UpdateOnboardingMilestoneInput{MilestoneID: args[0]}
			if cmd.Flags().Changed("title") {
				input.Title = &flags.title
			}
			if cmd.Flags().Changed("description") {
				input.Description = &flags.description
			}
			if cmd.Flags().Changed("category") {
				input.Category = &flags.category
			}
			if cmd.Flags().Changed("days") {
				input.DaysFromStart = &flags.days
			}
			if cmd.Flags().Changed("sort-order") {
				input.SortOrder = &flags.sortOrder
			}
			tmpl, err := newOnboardingService(app).UpdateMilestone(cmd.Context(), input)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Onboarding milestone updated: %s", shortID(args[0]))
		}),
	}

	configureOnboardingMilestoneFlags(cmd, &flags)
	return cmd
}

func newOnboardingTemplateMilestoneRemoveCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <milestone-id>",
		Short: "Remove an onboarding template milestone",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newOnboardingService(app).RemoveMilestone(cmd.Context(), args[0])
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeOnboardingTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Onboarding milestone removed: %s", shortID(args[0]))
		}),
	}
}

func newOnboardingService(app *App) *core.OnboardingService {
	return core.NewOnboardingService(
		db.NewPersonRepository(app.DB),
		db.NewOnboardingRepository(app.DB),
		db.NewNoteRepository(app.DB),
	)
}

func writeOnboardingTemplateListHuman(cmd *cobra.Command, templates []*db.OnboardingTemplate) error {
	if len(templates) == 0 {
		return renderActionableHint(
			cmd,
			"No onboarding templates. Create one: ",
			"whet onboarding template add --name <name>",
		)
	}
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("header", "ONBOARDING TEMPLATES")); err != nil {
		return err
	}
	for _, tmpl := range templates {
		line := writeOnboardingTemplateSummaryLine(tmpl, renderer)
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func writeOnboardingTemplateSummaryLine(tmpl *db.OnboardingTemplate, renderer display.Renderer) string {
	label := renderer.Colorize("label", "["+tmpl.Name+"]")
	line := fmt.Sprintf("- %s", label)
	if tmpl.IsBuiltin {
		line += " [built-in]"
	}
	line += fmt.Sprintf(" (%d milestones)", tmpl.MilestoneCount)
	if tmpl.Description != "" {
		line += ": " + truncateOnboardingDescription(tmpl.Description)
	}
	return line
}

func writeOnboardingTemplateHuman(cmd *cobra.Command, tmpl *db.OnboardingTemplate) error {
	renderer := rendererForCommand(cmd)
	header := renderer.Colorize("header", "Onboarding template: "+tmpl.Name)
	if tmpl.IsBuiltin {
		header += " [built-in]"
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), header); err != nil {
		return err
	}
	if tmpl.Description != "" {
		if _, err := fmt.Fprintf(
			cmd.OutOrStdout(),
			"%s %s\n",
			renderer.Colorize("label", "Description:"),
			tmpl.Description,
		); err != nil {
			return err
		}
	}
	if len(tmpl.Milestones) == 0 {
		return renderActionableHint(
			cmd,
			fmt.Sprintf("No milestones in %q. Add one: ", tmpl.Name),
			fmt.Sprintf("whet onboarding template milestone add %s --title ...", quoteHintArg(tmpl.Name)),
		)
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("label", "Milestones:")); err != nil {
		return err
	}
	for _, milestone := range tmpl.Milestones {
		line := fmt.Sprintf(
			"%d. %s [%s | %s | day %d]",
			milestone.SortOrder,
			milestone.Title,
			shortID(milestone.ID),
			onboardingMilestoneCategory(milestone.Category),
			milestone.DaysFromStart,
		)
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
		if milestone.Description != "" {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "   %s\n", milestone.Description); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeOnboardingTemplateListJSON(cmd *cobra.Command, templates []*db.OnboardingTemplate) error {
	out := make([]map[string]any, 0, len(templates))
	for _, tmpl := range templates {
		out = append(out, onboardingTemplateToMap(tmpl, false))
	}
	return writeJSON(cmd, out)
}

func writeOnboardingTemplateJSON(cmd *cobra.Command, tmpl *db.OnboardingTemplate) error {
	return writeJSON(cmd, onboardingTemplateToMap(tmpl, true))
}

func writeOnboardingPlanHuman(cmd *cobra.Command, view *core.OnboardingPlanView) error {
	renderer := rendererForCommand(cmd)
	lines := []string{
		renderer.Colorize("header", "Onboarding plan: ") + formatPersonName(renderer, view.Person.Name),
		formatOnboardingPlanLine(renderer, "Template:", view.Plan.TemplateName),
		formatOnboardingPlanLine(renderer, "Progress:", formatOnboardingProgress(view, renderer)),
		formatOnboardingPlanLine(renderer, "Created:", renderer.FormatDate(view.Plan.CreatedAt.UTC())),
		"",
		renderer.Colorize("header", "MILESTONES"),
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), strings.Join(lines, "\n")); err != nil {
		return err
	}
	if len(view.Plan.Milestones) == 0 {
		return renderActionableHint(
			cmd,
			"No milestones in this onboarding plan. Add one: ",
			"whet onboarding milestone add ...",
		)
	}
	return writeOnboardingMilestoneRows(cmd, view.Plan.Milestones, renderer, time.Now())
}

func formatOnboardingPlanLine(renderer display.Renderer, label string, value string) string {
	return renderer.Colorize("label", display.PadRight(label, onboardingPlanLabelWidth)) + " " + value
}

func formatOnboardingProgress(view *core.OnboardingPlanView, renderer display.Renderer) string {
	total := len(view.Plan.Milestones)
	progress := fmt.Sprintf("%d/%d completed", view.CompletedMilestones, total)
	if total > 0 && view.CompletedMilestones == total {
		return renderer.Colorize("completed", progress)
	}
	return progress
}

func writeOnboardingMilestoneRows(
	cmd *cobra.Command,
	milestones []*core.OnboardingMilestoneView,
	renderer display.Renderer,
	now time.Time,
) error {
	for _, milestone := range milestones {
		line := formatOnboardingMilestoneRow(milestone, renderer, now)
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func formatOnboardingMilestoneRow(
	milestone *core.OnboardingMilestoneView,
	renderer display.Renderer,
	now time.Time,
) string {
	urgency := onboardingMilestoneUrgency(milestone, now)
	rowTint := actionUrgencyTintRole(urgency)
	colorizeLabels := rowTint == ""
	parts := []string{
		formatOnboardingMilestoneLabel("["+shortID(milestone.ID)+"]", renderer, colorizeLabels),
		display.PadRight(milestone.Title, onboardingMilestoneTitleWidth),
		display.PadRight(milestone.Status, onboardingMilestoneStatusWidth),
		onboardingMilestoneDateCell(milestone, renderer, now),
	}
	line := strings.TrimRight(strings.Join(parts, "  "), " ")
	line = onboardingMilestoneSymbol(milestone, urgency, renderer) + " " + line
	if rowTint != "" {
		return renderer.Colorize(rowTint, line)
	}
	return line
}

func formatOnboardingMilestoneLabel(value string, renderer display.Renderer, colorize bool) string {
	padded := display.PadRight(value, onboardingMilestoneShortIDWidth)
	if !colorize {
		return padded
	}
	padding := strings.TrimPrefix(padded, value)
	return renderer.Colorize("label", value) + padding
}

func onboardingMilestoneSymbol(
	milestone *core.OnboardingMilestoneView,
	urgency core.ActionUrgency,
	renderer display.Renderer,
) string {
	if milestone.Status == "completed" {
		return renderer.Colorize("completed", renderer.Symbol("success"))
	}
	return formatActionSymbol(urgency, renderer)
}

func onboardingMilestoneUrgency(milestone *core.OnboardingMilestoneView, now time.Time) core.ActionUrgency {
	if milestone.Status == "completed" {
		return core.ActionUrgencyNoDueDate
	}
	expected, ok := parseOnboardingExpectedDate(milestone.ExpectedDate)
	if !ok {
		return core.ActionUrgencyNoDueDate
	}
	days := statusDayDiff(expected, now)
	switch {
	case days < 0:
		return core.ActionUrgencyOverdue
	case days <= onboardingApproachingDays:
		return core.ActionUrgencyDueSoon
	default:
		return core.ActionUrgencyNoDueDate
	}
}

func onboardingMilestoneDateCell(
	milestone *core.OnboardingMilestoneView,
	renderer display.Renderer,
	now time.Time,
) string {
	if milestone.Status == "completed" {
		return onboardingCompletedMilestoneDateCell(milestone, renderer)
	}
	expected, ok := parseOnboardingExpectedDate(milestone.ExpectedDate)
	if !ok {
		return strings.TrimSpace(milestone.ExpectedDate)
	}
	formatted := renderer.FormatDate(expected)
	days := statusDayDiff(expected, now)
	switch {
	case days < 0:
		return fmt.Sprintf("%s  (%d day%s overdue)", formatted, -days, plural(-days))
	case days <= onboardingApproachingDays:
		return fmt.Sprintf("%s  (%s)", formatted, renderer.RelativeDate(expected, now))
	default:
		return formatted
	}
}

func onboardingCompletedMilestoneDateCell(
	milestone *core.OnboardingMilestoneView,
	renderer display.Renderer,
) string {
	if milestone.CompletedAt == nil {
		return ""
	}
	cell := "completed " + renderer.FormatDate(milestone.CompletedAt.Local())
	if len(milestone.LinkedNoteIDs) > 0 {
		cell += fmt.Sprintf(" (%d linked note%s)", len(milestone.LinkedNoteIDs), plural(len(milestone.LinkedNoteIDs)))
	}
	return cell
}

func parseOnboardingExpectedDate(value string) (time.Time, bool) {
	expected, err := time.Parse(onboardingDateLayout, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, false
	}
	return expected, true
}

func writeOnboardingPlanJSON(cmd *cobra.Command, view *core.OnboardingPlanView) error {
	return writeJSON(cmd, map[string]any{
		"person": personRecordViewToMap(view.Person),
		"plan":   onboardingPlanToMap(view.Plan, view.CompletedMilestones, view.PendingMilestones),
	})
}

func onboardingTemplateToMap(tmpl *db.OnboardingTemplate, includeMilestones bool) map[string]any {
	out := map[string]any{
		"id":              tmpl.ID,
		"name":            tmpl.Name,
		"description":     tmpl.Description,
		"is_builtin":      tmpl.IsBuiltin,
		"milestone_count": tmpl.MilestoneCount,
		"created_at":      tmpl.CreatedAt.UTC().Format(time.RFC3339),
	}
	if includeMilestones {
		milestones := make([]map[string]any, 0, len(tmpl.Milestones))
		for _, milestone := range tmpl.Milestones {
			milestones = append(milestones, map[string]any{
				"id":              milestone.ID,
				"template_id":     milestone.TemplateID,
				"title":           milestone.Title,
				"description":     milestone.Description,
				"category":        milestone.Category,
				"days_from_start": milestone.DaysFromStart,
				"sort_order":      milestone.SortOrder,
			})
		}
		out["milestones"] = milestones
	}
	return out
}

func onboardingPlanToMap(
	plan *core.OnboardingPlanRecordView,
	completedMilestones int,
	pendingMilestones int,
) map[string]any {
	out := map[string]any{
		"id":              plan.ID,
		"person_id":       plan.PersonID,
		"template_id":     plan.TemplateID,
		"template_name":   plan.TemplateName,
		"status":          plan.Status,
		"created_at":      plan.CreatedAt.UTC().Format(time.RFC3339),
		"milestone_count": len(plan.Milestones),
		"completed_count": completedMilestones,
		"pending_count":   pendingMilestones,
	}
	milestones := make([]map[string]any, 0, len(plan.Milestones))
	for _, milestone := range plan.Milestones {
		item := map[string]any{
			"id":              milestone.ID,
			"plan_id":         milestone.PlanID,
			"title":           milestone.Title,
			"description":     milestone.Description,
			"category":        milestone.Category,
			"expected_date":   milestone.ExpectedDate,
			"status":          milestone.Status,
			"linked_note_ids": milestone.LinkedNoteIDs,
			"sort_order":      milestone.SortOrder,
		}
		if milestone.CompletedAt != nil {
			item["completed_at"] = milestone.CompletedAt.UTC().Format(time.RFC3339)
		}
		milestones = append(milestones, item)
	}
	out["milestones"] = milestones
	return out
}

func onboardingMilestoneCategory(category string) string {
	trimmed := strings.TrimSpace(category)
	if trimmed == "" {
		return "General"
	}
	return trimmed
}

func truncateOnboardingDescription(description string) string {
	trimmed := strings.TrimSpace(description)
	if len(trimmed) <= 60 {
		return trimmed
	}
	return trimmed[:57] + "..."
}

func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

func configureOnboardingMilestoneFlags(cmd *cobra.Command, flags *onboardingMilestoneFlags) {
	cmd.Flags().StringVar(&flags.title, "title", "", "Milestone title")
	cmd.Flags().StringVar(&flags.description, "description", "", "Milestone description")
	cmd.Flags().StringVar(&flags.category, "category", "", "Milestone category")
	cmd.Flags().IntVar(&flags.days, "days", 0, "Expected days from start")
	cmd.Flags().IntVar(&flags.sortOrder, "sort-order", 0, "1-based sort order")
}

func missingOnboardingPlanPerson(err error) (string, bool) {
	message := err.Error()
	const suffix = " has no onboarding plan"
	if !strings.HasSuffix(message, suffix) {
		return "", false
	}
	return strings.TrimSuffix(message, suffix), true
}
