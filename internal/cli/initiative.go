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

type initiativeAddFlags struct {
	title       string
	description string
	startDate   string
	persons     []string
}

type initiativeStatusFlags struct {
	status  string
	endDate string
}

const initiativeViewLabelWidth = 11

func newInitiativeCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "initiative",
		Short: "Manage initiatives",
	}
	cmd.AddCommand(newInitiativeAddCmd(app))
	cmd.AddCommand(newInitiativeListCmd(app))
	cmd.AddCommand(newInitiativeViewCmd(app))
	cmd.AddCommand(newInitiativeStatusCmd(app))
	cmd.AddCommand(newInitiativeLinkCmd(app))
	return cmd
}

func newInitiativeAddCmd(app *App) *cobra.Command {
	var flags initiativeAddFlags

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new initiative",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newInitiativeService(app).CreateInitiative(cmd.Context(), core.CreateInitiativeInput{
				Title:       flags.title,
				Description: flags.description,
				StartDate:   flags.startDate,
				PersonRefs:  flags.persons,
			})
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeInitiativeViewJSON(cmd, result)
			}
			return renderSuccess(cmd, "Initiative created: %q (%s)", result.Initiative.Title, shortID(result.Initiative.ID))
		}),
	}

	cmd.Flags().StringVar(&flags.title, "title", "", "Initiative title (required)")
	cmd.Flags().StringVar(&flags.description, "description", "", "Initiative description")
	cmd.Flags().StringVar(&flags.startDate, "start-date", "", "Start date in YYYY-MM-DD format")
	cmd.Flags().StringArrayVar(&flags.persons, "person", nil, "Person reference (repeatable, required)")
	return cmd
}

func newInitiativeListCmd(app *App) *cobra.Command {
	var personRef string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List initiatives",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			svc := newInitiativeService(app)
			initiatives, err := svc.ListInitiatives(cmd.Context(), personRef)
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			grouped := core.GroupInitiativesByStatus(initiatives)
			if app.JSONOutput {
				return writeInitiativeListJSON(cmd, grouped)
			}
			return writeInitiativeListHuman(cmd, grouped)
		}),
	}

	cmd.Flags().StringVar(&personRef, "person", "", "Filter by person reference")
	return cmd
}

func newInitiativeStatusCmd(app *App) *cobra.Command {
	var flags initiativeStatusFlags

	cmd := &cobra.Command{
		Use:   "status <initiative-id>",
		Short: "Update initiative status",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newInitiativeService(app).UpdateStatus(cmd.Context(), args[0], flags.status, flags.endDate)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeInitiativeViewJSON(cmd, result)
			}
			return renderSuccess(
				cmd,
				"Initiative status updated: %s [%s]",
				shortID(result.Initiative.ID),
				result.Initiative.Status,
			)
		}),
	}

	cmd.Flags().StringVar(&flags.status, "status", "", "New status: active, completed, paused, abandoned (required)")
	cmd.Flags().StringVar(&flags.endDate, "end-date", "", "End date in YYYY-MM-DD format")
	return cmd
}

func newInitiativeViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <id>",
		Short: "View an initiative",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newInitiativeService(app).GetInitiativeView(cmd.Context(), args[0])
			if err != nil {
				return renderInitiativeViewError(cmd, err)
			}
			if app.JSONOutput {
				return writeInitiativeViewJSON(cmd, view)
			}
			return writeInitiativeDetailHuman(cmd, view)
		}),
	}
}

func newInitiativeLinkCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "link <initiative-id> <person>",
		Short: "Link a person to an initiative",
		Args:  cobra.ExactArgs(2),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newInitiativeService(app).LinkPerson(cmd.Context(), args[0], args[1])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeInitiativeViewJSON(cmd, result)
			}
			personName := resolveInitiativePersonName(result.Persons, args[1])
			renderer := rendererForCommand(cmd)
			return renderSuccess(cmd, "%s linked to %s", formatPersonName(renderer, personName), result.Initiative.Title)
		}),
	}
}

func newInitiativeService(app *App) *core.InitiativeService {
	return core.NewInitiativeService(
		db.NewPersonRepository(app.DB),
		db.NewInitiativeRepository(app.DB),
	)
}

func writeInitiativeViewJSON(cmd *cobra.Command, view *core.InitiativeView) error {
	return writeJSON(cmd, initiativeViewToMap(view))
}

func writeInitiativeDetailHuman(cmd *cobra.Command, view *core.InitiativeView) error {
	renderer := rendererForCommand(cmd)
	initiative := view.Initiative
	lines := []string{formatInitiativeViewLine(renderer, "ID:", initiative.ID)}
	lines = append(lines,
		formatInitiativeViewLine(renderer, "Title:", initiative.Title),
		formatInitiativeViewLine(renderer, "Status:", renderer.Colorize("label", "["+initiative.Status+"]")),
	)
	if start := formatInitiativeViewDate(initiative.StartDate, renderer); start != "" {
		lines = append(lines, formatInitiativeViewLine(renderer, "Start:", start))
	}
	if end := formatInitiativeViewDate(initiative.EndDate, renderer); end != "" {
		lines = append(lines, formatInitiativeViewLine(renderer, "End:", end))
	}
	if persons := formatInitiativeViewPersons(view.Persons, renderer); persons != "" {
		lines = append(lines, formatInitiativeViewLine(renderer, "Persons:", persons))
	}
	lines = append(lines,
		formatInitiativeViewLine(renderer, "Created:", renderer.FormatDate(initiative.CreatedAt.UTC())),
		formatInitiativeViewLine(renderer, "Updated:", renderer.FormatDate(initiative.UpdatedAt.UTC())),
	)
	output := strings.Join(lines, "\n")
	if strings.TrimSpace(initiative.Description) != "" {
		output += "\n\n" + initiative.Description
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), output)
	return err
}

func formatInitiativeViewLine(renderer display.Renderer, label string, value string) string {
	return renderer.Colorize("label", display.PadRight(label, initiativeViewLabelWidth)) + " " + value
}

func formatInitiativeViewDate(raw string, renderer display.Renderer) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return trimmed
	}
	return renderer.FormatDate(parsed)
}

func formatInitiativeViewPersons(persons []*core.PersonRecordView, renderer display.Renderer) string {
	if len(persons) == 0 {
		return ""
	}
	names := make([]string, 0, len(persons))
	for _, person := range persons {
		names = append(names, renderer.Colorize("person-name", person.Name))
	}
	return strings.Join(names, ", ")
}

func renderInitiativeViewError(cmd *cobra.Command, err error) error {
	var lookupErr *core.InitiativeLookupError
	if !errors.As(err, &lookupErr) {
		return renderError(cmd, err)
	}

	switch lookupErr.Kind {
	case core.InitiativeLookupAmbiguous:
		return renderError(cmd, fmt.Errorf(
			"%s:\n%s",
			lookupErr.Error(),
			formatInitiativeLookupCandidates(lookupErr.Candidates),
		))
	case core.InitiativeLookupNotFound:
		return renderError(cmd, fmt.Errorf("%s. Try `whet initiative list`", lookupErr.Error()))
	default:
		return renderError(cmd, err)
	}
}

func formatInitiativeLookupCandidates(candidates []core.InitiativeLookupCandidate) string {
	lines := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		lines = append(lines, fmt.Sprintf(
			"  - [%s] %s (%s)",
			shortID(candidate.ID),
			candidate.Title,
			candidate.Status,
		))
	}
	return strings.Join(lines, "\n")
}

func initiativeViewToMap(view *core.InitiativeView) map[string]any {
	out := initiativeToMap(view.Initiative)
	persons := make([]map[string]any, 0, len(view.Persons))
	for _, p := range view.Persons {
		persons = append(persons, personRecordViewToMap(p))
	}
	out["persons"] = persons
	return out
}

func initiativeToMap(value any) map[string]any {
	i, ok := initiativeLikeFromAny(value)
	if !ok {
		return map[string]any{}
	}
	out := map[string]any{
		"id":         i.ID,
		"title":      i.Title,
		"status":     i.Status,
		"created_at": i.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at": i.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if i.Description != "" {
		out["description"] = i.Description
	}
	if i.StartDate != "" {
		out["start_date"] = i.StartDate
	}
	if i.EndDate != "" {
		out["end_date"] = i.EndDate
	}
	return out
}

type initiativeLike struct {
	ID          string
	Title       string
	Description string
	Status      string
	StartDate   string
	EndDate     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func initiativeLikeFromAny(value any) (initiativeLike, bool) {
	switch v := value.(type) {
	case *db.Initiative:
		if v == nil {
			return initiativeLike{}, false
		}
		return initiativeLike{
			ID:          v.ID,
			Title:       v.Title,
			Description: v.Description,
			Status:      v.Status,
			StartDate:   v.StartDate,
			EndDate:     v.EndDate,
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
		}, true
	case *core.InitiativeRecordView:
		if v == nil {
			return initiativeLike{}, false
		}
		return initiativeLike{
			ID:          v.ID,
			Title:       v.Title,
			Description: v.Description,
			Status:      v.Status,
			StartDate:   v.StartDate,
			EndDate:     v.EndDate,
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
		}, true
	default:
		return initiativeLike{}, false
	}
}

func writeInitiativeListJSON(cmd *cobra.Command, groups []core.InitiativeGroup) error {
	groupMaps := make([]map[string]any, 0, len(groups))
	for _, g := range groups {
		items := make([]map[string]any, 0, len(g.Initiatives))
		for _, i := range g.Initiatives {
			items = append(items, initiativeToMap(i))
		}
		groupMaps = append(groupMaps, map[string]any{
			"status":      g.Status,
			"initiatives": items,
		})
	}
	return writeJSON(cmd, map[string]any{"groups": groupMaps})
}

func writeInitiativeListHuman(cmd *cobra.Command, groups []core.InitiativeGroup) error {
	if len(groups) == 0 {
		return renderActionableHint(
			cmd,
			"No initiatives. Create one: ",
			"whet initiative add --title \"...\" --person <person>",
		)
	}
	renderer := rendererForCommand(cmd)
	for _, g := range groups {
		header := renderer.Colorize("header", strings.ToUpper(g.Status))
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "\n%s\n", header); err != nil {
			return err
		}
		for _, i := range g.Initiatives {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "- %s\n", formatInitiativeHumanLine(i, renderer)); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeInitiativeGroupsHuman(cmd *cobra.Command, groups []core.InitiativeGroup) error {
	renderer := rendererForCommand(cmd)
	for _, g := range groups {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  [%s]\n", strings.ToUpper(g.Status)); err != nil {
			return err
		}
		for _, i := range g.Initiatives {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", formatInitiativeHumanLine(i, renderer)); err != nil {
				return err
			}
		}
	}
	return nil
}

func formatInitiativeHumanLine(initiative *core.InitiativeRecordView, renderer display.Renderer) string {
	line := fmt.Sprintf("%s  %s", formatLabelToken(renderer, shortID(initiative.ID)), initiative.Title)
	if initiative.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", strings.TrimSpace(initiative.EndDate))
		if err != nil {
			line += fmt.Sprintf("  ended %s", initiative.EndDate)
		} else {
			line += fmt.Sprintf("  ended %s", renderer.FormatDate(endDate))
		}
	}
	return line
}

func resolveInitiativePersonName(persons []*core.PersonRecordView, ref string) string {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return ref
	}
	if strings.EqualFold(trimmed, "self") {
		for _, person := range persons {
			if person.Relationship == "self" {
				return person.Name
			}
		}
	}
	for _, person := range persons {
		if strings.EqualFold(person.Name, trimmed) {
			return person.Name
		}
	}
	lower := strings.ToLower(trimmed)
	for _, person := range persons {
		if strings.HasPrefix(strings.ToLower(person.Name), lower) {
			return person.Name
		}
	}
	return trimmed
}
