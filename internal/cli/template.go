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

type templateAddFlags struct {
	name        string
	description string
	sections    []string
}

type templateUpdateFlags struct {
	name        string
	description string
}

type templateAddSectionFlags struct {
	name        string
	description string
	after       string
}

type templateRenameSectionFlags struct {
	oldName string
	newName string
}

type templateMoveSectionFlags struct {
	name     string
	position int
}

func newTemplateCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "template",
		Short: "Manage meeting templates",
	}
	cmd.AddCommand(newTemplateListCmd(app))
	cmd.AddCommand(newTemplateViewCmd(app))
	cmd.AddCommand(newTemplateAddCmd(app))
	cmd.AddCommand(newTemplateDuplicateCmd(app))
	cmd.AddCommand(newTemplateUpdateCmd(app))
	cmd.AddCommand(newTemplateAddSectionCmd(app))
	cmd.AddCommand(newTemplateRemoveSectionCmd(app))
	cmd.AddCommand(newTemplateRenameSectionCmd(app))
	cmd.AddCommand(newTemplateMoveSectionCmd(app))
	cmd.AddCommand(newTemplateDeleteCmd(app))
	cmd.AddCommand(newTemplateAssignCmd(app))
	return cmd
}

func newTemplateListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List meeting templates",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			templates, err := newTemplateService(app).ListTemplates(cmd.Context())
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateListJSON(cmd, templates)
			}
			return writeTemplateListHuman(cmd, templates)
		}),
	}
}

func newTemplateViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <name>",
		Short: "View a meeting template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newTemplateService(app).GetTemplate(cmd.Context(), args[0])
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return writeTemplateHuman(cmd, tmpl)
		}),
	}
}

func newTemplateAddCmd(app *App) *cobra.Command {
	var flags templateAddFlags

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Create a meeting template",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newTemplateService(app).CreateTemplate(cmd.Context(), core.CreateTemplateInput{
				Name:        flags.name,
				Description: flags.description,
				Sections:    stringSectionsToInputs(flags.sections),
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Template created: %s", tmpl.Name)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Template name")
	cmd.Flags().StringVar(&flags.description, "description", "", "Template description")
	cmd.Flags().StringArrayVar(&flags.sections, "section", nil, "Template section name (repeatable)")
	return cmd
}

func newTemplateDuplicateCmd(app *App) *cobra.Command {
	var newName string

	cmd := &cobra.Command{
		Use:   "duplicate <source>",
		Short: "Duplicate a meeting template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newTemplateService(app).DuplicateTemplate(cmd.Context(), args[0], newName)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Template duplicated: %s", tmpl.Name)
		}),
	}

	cmd.Flags().StringVar(&newName, "name", "", "New template name")
	return cmd
}

func newTemplateUpdateCmd(app *App) *cobra.Command {
	var flags templateUpdateFlags

	cmd := &cobra.Command{
		Use:   "update <name>",
		Short: "Update template metadata",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input := core.UpdateTemplateInput{}
			if cmd.Flags().Changed("name") {
				input.Name = &flags.name
			}
			if cmd.Flags().Changed("description") {
				input.Description = &flags.description
			}

			tmpl, err := newTemplateService(app).UpdateTemplate(cmd.Context(), args[0], input)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Template updated: %s", tmpl.Name)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Updated template name")
	cmd.Flags().StringVar(&flags.description, "description", "", "Updated template description")
	return cmd
}

func newTemplateAddSectionCmd(app *App) *cobra.Command {
	var flags templateAddSectionFlags

	cmd := &cobra.Command{
		Use:   "add-section <template>",
		Short: "Add a section to a template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newTemplateService(app).AddSection(cmd.Context(), core.AddTemplateSectionInput{
				TemplateName: args[0],
				Name:         flags.name,
				Description:  flags.description,
				After:        flags.after,
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Section added to %s: %s", tmpl.Name, flags.name)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Section name")
	cmd.Flags().StringVar(&flags.description, "description", "", "Section description")
	cmd.Flags().StringVar(&flags.after, "after", "", "Insert after this existing section")
	return cmd
}

func newTemplateRemoveSectionCmd(app *App) *cobra.Command {
	var sectionName string

	cmd := &cobra.Command{
		Use:   "remove-section <template>",
		Short: "Remove a section from a template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newTemplateService(app).RemoveSection(cmd.Context(), args[0], sectionName)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Section removed from %s: %s", tmpl.Name, sectionName)
		}),
	}

	cmd.Flags().StringVar(&sectionName, "name", "", "Section name")
	return cmd
}

func newTemplateRenameSectionCmd(app *App) *cobra.Command {
	var flags templateRenameSectionFlags

	cmd := &cobra.Command{
		Use:   "rename-section <template>",
		Short: "Rename a template section",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newTemplateService(app).RenameSection(cmd.Context(), core.RenameTemplateSectionInput{
				TemplateName: args[0],
				OldName:      flags.oldName,
				NewName:      flags.newName,
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Section renamed on %s: %s -> %s", tmpl.Name, flags.oldName, flags.newName)
		}),
	}

	cmd.Flags().StringVar(&flags.oldName, "old", "", "Existing section name")
	cmd.Flags().StringVar(&flags.newName, "new", "", "New section name")
	return cmd
}

func newTemplateMoveSectionCmd(app *App) *cobra.Command {
	var flags templateMoveSectionFlags

	cmd := &cobra.Command{
		Use:   "move-section <template>",
		Short: "Move a template section",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			tmpl, err := newTemplateService(app).MoveSection(cmd.Context(), core.MoveTemplateSectionInput{
				TemplateName: args[0],
				Name:         flags.name,
				Position:     flags.position,
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateJSON(cmd, tmpl)
			}
			return renderSuccess(cmd, "Section moved on %s: %s -> %d", tmpl.Name, flags.name, flags.position)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Section name")
	cmd.Flags().IntVar(&flags.position, "position", 0, "1-based position")
	return cmd
}

func newTemplateDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <name>",
		Short: "Delete a meeting template",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if err := newTemplateService(app).DeleteTemplate(cmd.Context(), args[0]); err != nil {
				return renderError(cmd, err)
			}
			return renderSuccess(cmd, "Template deleted: %s", args[0])
		}),
	}
}

func newTemplateAssignCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "assign <person> <template>",
		Short: "Assign a default template to a person",
		Args:  cobra.ExactArgs(2),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newTemplateService(app).AssignTemplate(cmd.Context(), args[0], args[1])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeTemplateAssignmentJSON(cmd, result)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Template assigned: %s -> %s",
				formatPersonName(renderer, result.Person.Name),
				result.Template.Name,
			)
		}),
	}
}

func newTemplateService(app *App) *core.TemplateService {
	return core.NewTemplateService(
		db.NewPersonRepository(app.DB),
		db.NewTemplateRepository(app.DB),
	)
}

func writeTemplateListHuman(cmd *cobra.Command, templates []*db.MeetingTemplate) error {
	if len(templates) == 0 {
		return renderActionableHint(
			cmd,
			"No templates found. Create one: ",
			"whet template add --name <name>",
		)
	}
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("header", "TEMPLATES")); err != nil {
		return err
	}
	for _, tmpl := range templates {
		line := writeTemplateSummaryLine(tmpl, renderer)
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func writeTemplateSummaryLine(tmpl *db.MeetingTemplate, renderer display.Renderer) string {
	label := renderer.Colorize("label", "["+tmpl.Name+"]")
	line := fmt.Sprintf("- %s", label)
	if tmpl.IsBuiltin {
		line += " [built-in]"
	}
	line += fmt.Sprintf(" (%d sections)", tmpl.SectionCount)
	if tmpl.Description != "" {
		line += ": " + truncateTemplateDescription(tmpl.Description)
	}
	return line
}

func writeTemplateHuman(cmd *cobra.Command, tmpl *db.MeetingTemplate) error {
	renderer := rendererForCommand(cmd)
	header := renderer.Colorize("header", "Template: "+tmpl.Name)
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
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("label", "Sections:")); err != nil {
		return err
	}
	for _, section := range tmpl.Sections {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%d. %s\n", section.SortOrder, section.Name); err != nil {
			return err
		}
		if section.Description != "" {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "   %s\n", section.Description); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeTemplateListJSON(cmd *cobra.Command, templates []*db.MeetingTemplate) error {
	out := make([]map[string]any, 0, len(templates))
	for _, tmpl := range templates {
		out = append(out, templateToMap(tmpl, false))
	}
	return writeJSON(cmd, out)
}

func writeTemplateJSON(cmd *cobra.Command, tmpl *db.MeetingTemplate) error {
	return writeJSON(cmd, templateToMap(tmpl, true))
}

func writeTemplateAssignmentJSON(cmd *cobra.Command, result *core.TemplateAssignmentResult) error {
	return writeJSON(cmd, map[string]any{
		"person":   personToMap(result.Person),
		"template": templateToMap(result.Template, true),
	})
}

func templateToMap(tmpl *db.MeetingTemplate, includeSections bool) map[string]any {
	out := map[string]any{
		"id":            tmpl.ID,
		"name":          tmpl.Name,
		"description":   tmpl.Description,
		"is_builtin":    tmpl.IsBuiltin,
		"section_count": tmpl.SectionCount,
		"created_at":    tmpl.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":    tmpl.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if includeSections {
		sections := make([]map[string]any, 0, len(tmpl.Sections))
		for _, section := range tmpl.Sections {
			sections = append(sections, map[string]any{
				"id":          section.ID,
				"template_id": section.TemplateID,
				"name":        section.Name,
				"description": section.Description,
				"sort_order":  section.SortOrder,
			})
		}
		out["sections"] = sections
	}
	return out
}

func stringSectionsToInputs(sections []string) []core.TemplateSectionInput {
	out := make([]core.TemplateSectionInput, 0, len(sections))
	for _, section := range sections {
		out = append(out, core.TemplateSectionInput{Name: section})
	}
	return out
}

func truncateTemplateDescription(description string) string {
	trimmed := strings.TrimSpace(description)
	if len(trimmed) <= 60 {
		return trimmed
	}
	return trimmed[:57] + "..."
}
