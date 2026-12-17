package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

type contextFlags struct {
	key   string
	value string
}

func newContextCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "context",
		Short: "Manage personal context for tracked people",
	}
	cmd.AddCommand(newContextAddCmd(app))
	cmd.AddCommand(newContextRemoveCmd(app))
	cmd.AddCommand(newContextListCmd(app))
	return cmd
}

func newContextAddCmd(app *App) *cobra.Command {
	var flags contextFlags

	cmd := &cobra.Command{
		Use:   "add <person>",
		Short: "Add personal context for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if err := validateContextFlags(flags); err != nil {
				return renderError(cmd, err)
			}
			svc := newContextService(app)
			person, err := svc.AddContext(cmd.Context(), args[0], flags.key, flags.value)
			if err != nil {
				return renderContextError(cmd, err)
			}
			if app.JSONOutput {
				view, err := svc.ViewContext(cmd.Context(), args[0])
				if err != nil {
					return renderContextError(cmd, err)
				}
				return writeContextJSON(cmd, person, view.PersonalContext)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Context added: %s %s = %s",
				formatPersonName(renderer, person.Name),
				strings.ToLower(strings.TrimSpace(flags.key)),
				strings.TrimSpace(flags.value),
			)
		}),
	}

	cmd.Flags().StringVar(&flags.key, "key", "", "Context key (required)")
	cmd.Flags().StringVar(&flags.value, "value", "", "Context value (required)")
	return cmd
}

func newContextRemoveCmd(app *App) *cobra.Command {
	var flags contextFlags

	cmd := &cobra.Command{
		Use:   "remove <person>",
		Short: "Remove personal context for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if err := validateContextFlags(flags); err != nil {
				return renderError(cmd, err)
			}
			svc := newContextService(app)
			person, err := svc.RemoveContext(cmd.Context(), args[0], flags.key, flags.value)
			if err != nil {
				return renderContextError(cmd, err)
			}
			if app.JSONOutput {
				view, err := svc.ViewContext(cmd.Context(), args[0])
				if err != nil {
					return renderContextError(cmd, err)
				}
				return writeContextJSON(cmd, person, view.PersonalContext)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Context removed: %s %s = %s",
				formatPersonName(renderer, person.Name),
				strings.ToLower(strings.TrimSpace(flags.key)),
				strings.TrimSpace(flags.value),
			)
		}),
	}

	cmd.Flags().StringVar(&flags.key, "key", "", "Context key (required)")
	cmd.Flags().StringVar(&flags.value, "value", "", "Context value (required)")
	return cmd
}

func newContextListCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <person>",
		Short: "List personal context for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			svc := newContextService(app)
			view, err := svc.ViewContext(cmd.Context(), args[0])
			if err != nil {
				return renderContextError(cmd, err)
			}
			if app.JSONOutput {
				return writeContextJSON(cmd, view.Person, view.PersonalContext)
			}
			return writeContextHuman(cmd, view.Person, view.PersonalContext)
		}),
	}
	return cmd
}

func newContextService(app *App) *core.ContextService {
	return core.NewContextService(
		db.NewPersonRepository(app.DB),
		db.NewContextRepository(app.DB),
	)
}

func validateContextFlags(flags contextFlags) error {
	if strings.TrimSpace(flags.key) == "" {
		return fmt.Errorf("--key is required")
	}
	if strings.TrimSpace(flags.value) == "" {
		return fmt.Errorf("--value is required")
	}
	return nil
}

func renderContextError(cmd *cobra.Command, err error) error {
	return renderPersonLifecycleError(cmd, err)
}

func writeContextHuman(cmd *cobra.Command, person any, profile *core.PersonalContextProfile) error {
	view, ok := personLikeFromAny(person)
	if !ok {
		return fmt.Errorf("unsupported person view type %T", person)
	}
	renderer := rendererForCommand(cmd)
	header := renderer.Colorize("header", "Personal Context for ") + formatPersonName(renderer, view.Name) + ":"
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), header); err != nil {
		return err
	}
	if profile == nil || profile.IsEmpty() {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No context recorded for ", view.Name, ". Add some: "),
			fmt.Sprintf("whet context add %s --key ... --value ...", quoteHintArg(view.Name)),
		)
	}
	return writePersonalContextSection(cmd, profile, renderer)
}

func writeContextJSON(cmd *cobra.Command, person any, profile *core.PersonalContextProfile) error {
	view, ok := personLikeFromAny(person)
	if !ok {
		return fmt.Errorf("unsupported person view type %T", person)
	}
	out := map[string]any{
		"id":               view.ID,
		"name":             view.Name,
		"relationship":     displayRelationship(view.Relationship),
		"personal_context": personalContextToMap(profile),
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func writePersonalContextSection(
	cmd *cobra.Command, profile *core.PersonalContextProfile, renderer display.Renderer,
) error {
	if profile.Birthday != nil {
		birthday := formatBirthdayForDisplay(profile.Birthday, renderer)
		label := renderer.Colorize("label", "Birthday:")
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s\n", label, birthday); err != nil {
			return err
		}
	}
	for _, entry := range profile.Entries {
		label := renderer.Colorize("label", entry.Key+":")
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s\n", label); err != nil {
			return err
		}
		for _, value := range entry.Values {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "- %s\n", value); err != nil {
				return err
			}
		}
	}
	return nil
}

func formatBirthdayForDisplay(birthday any, renderer display.Renderer) string {
	view, ok := birthdayLikeFromAny(birthday)
	if !ok {
		return ""
	}
	if view.Year != nil {
		t := time.Date(*view.Year, time.Month(view.Month), view.Day, 0, 0, 0, 0, time.UTC)
		return renderer.FormatDate(t)
	}
	return fmt.Sprintf("%02d-%02d", view.Month, view.Day)
}

type personLike struct {
	ID           string
	Name         string
	Relationship string
}

func personLikeFromAny(person any) (personLike, bool) {
	switch v := person.(type) {
	case *db.Person:
		if v == nil {
			return personLike{}, false
		}
		return personLike{ID: v.ID, Name: v.Name, Relationship: v.Relationship}, true
	case *core.PersonRecordView:
		if v == nil {
			return personLike{}, false
		}
		return personLike{ID: v.ID, Name: v.Name, Relationship: v.Relationship}, true
	default:
		return personLike{}, false
	}
}

type birthdayLike struct {
	Month int
	Day   int
	Year  *int
}

func birthdayLikeFromAny(value any) (birthdayLike, bool) {
	switch v := value.(type) {
	case *db.Birthday:
		if v == nil {
			return birthdayLike{}, false
		}
		return birthdayLike{Month: v.Month, Day: v.Day, Year: v.Year}, true
	case *core.BirthdayView:
		if v == nil {
			return birthdayLike{}, false
		}
		return birthdayLike{Month: v.Month, Day: v.Day, Year: v.Year}, true
	default:
		return birthdayLike{}, false
	}
}
