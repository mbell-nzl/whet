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

type personUpdateFlags struct {
	role         string
	level        string
	relationship string
	nextMeeting  string
	cadence      string
}

func newPersonUpdateCmd(app *App) *cobra.Command {
	var flags personUpdateFlags

	cmd := &cobra.Command{
		Use:   "update <person>",
		Short: "Update a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input, err := buildUpdatePersonInput(flags)
			if err != nil {
				return renderError(cmd, err)
			}

			svc := core.NewPersonService(db.NewPersonRepository(app.DB))
			person, err := svc.UpdatePerson(cmd.Context(), args[0], input)
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writePersonJSON(cmd, person)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(cmd, "Person updated: %s", formatPersonName(renderer, person.Name))
		}),
	}

	cmd.Flags().StringVar(&flags.role, "role", "", "Updated job role")
	cmd.Flags().StringVar(&flags.level, "level", "", "Updated level (e.g. IC4, M2)")
	cmd.Flags().StringVar(&flags.relationship, "relationship", "",
		"Updated relationship: report, manager, skip-level, peer")
	cmd.Flags().StringVar(&flags.nextMeeting, "next-meeting", "", "Updated next meeting date in YYYY-MM-DD format")
	cmd.Flags().StringVar(&flags.cadence, "meeting-cadence", "",
		"Updated meeting cadence: weekly, fortnightly, monthly, or integer days")

	return cmd
}

func newPersonArchiveCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "archive <person>",
		Short: "Archive a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			svc := core.NewPersonService(db.NewPersonRepository(app.DB))
			person, err := svc.ArchivePerson(cmd.Context(), args[0])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writePersonJSON(cmd, person)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(cmd, "Person archived: %s", formatPersonName(renderer, person.Name))
		}),
	}
}

func buildUpdatePersonInput(flags personUpdateFlags) (core.UpdatePersonInput, error) {
	input := core.UpdatePersonInput{}
	if flags.role != "" {
		input.Role = &flags.role
	}
	if flags.level != "" {
		input.Level = &flags.level
	}
	if flags.relationship != "" {
		input.Relationship = &flags.relationship
	}
	if flags.nextMeeting != "" {
		nextMeeting, err := time.Parse("2006-01-02", flags.nextMeeting)
		if err != nil {
			return core.UpdatePersonInput{},
				fmt.Errorf("invalid --next-meeting date %q: use YYYY-MM-DD format", flags.nextMeeting)
		}
		input.NextMeetingAt = &nextMeeting
	}
	if flags.cadence != "" {
		days, err := core.ParseCadence(flags.cadence)
		if err != nil {
			return core.UpdatePersonInput{}, err
		}
		input.MeetingCadenceDays = &days
	}
	if input == (core.UpdatePersonInput{}) {
		return core.UpdatePersonInput{}, fmt.Errorf("at least one update flag is required")
	}
	return input, nil
}

func renderPersonLifecycleError(cmd *cobra.Command, err error) error {
	var resolutionErr *core.PersonResolutionError
	if errors.As(err, &resolutionErr) {
		return renderMessageError(cmd, formatPersonResolutionError(resolutionErr))
	}
	return renderError(cmd, err)
}

func formatPersonResolutionError(err *core.PersonResolutionError) string {
	switch err.Kind {
	case core.PersonResolutionAmbiguous:
		return fmt.Sprintf("Ambiguous person reference %q. Matches:\n- %s",
			err.Query, strings.Join(err.Candidates, "\n- "))
	case core.PersonResolutionNotFound:
		if len(err.Suggestions) > 0 {
			return fmt.Sprintf("No person matched %q. Did you mean:\n- %s",
				err.Query, strings.Join(err.Suggestions, "\n- "))
		}
		return fmt.Sprintf("No person matched %q. Use 'whet person add --name \"%s\"' to create a person.",
			err.Query, err.Query)
	default:
		return err.Error()
	}
}

func writeRecentNotesHuman(cmd *cobra.Command, notes []*core.NoteRecordView) error {
	if len(notes) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nRecent Notes:"); err != nil {
		return err
	}
	for _, note := range notes {
		if err := writeNoteSummary(cmd, note); err != nil {
			return err
		}
	}
	return nil
}

func writePersonHistoryHuman(cmd *cobra.Command, history any) error {
	entries, ok := personHistoryEntriesFromAny(history)
	if !ok {
		return fmt.Errorf("unsupported person history type %T", history)
	}
	if len(entries) == 0 {
		return nil
	}
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nHistory:"); err != nil {
		return err
	}
	for _, entry := range entries {
		line := fmt.Sprintf("- %s %s: %s -> %s",
			formatHistoryTimestamp(entry.ChangedAt, renderer), entry.Field, entry.OldValue, entry.NewValue)
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func formatHistoryTimestamp(value time.Time, renderer display.Renderer) string {
	localValue := value.Local()
	return fmt.Sprintf("%s %s", renderer.FormatDate(localValue), localValue.Format("15:04"))
}

type personHistoryEntryLike struct {
	Field     string
	OldValue  string
	NewValue  string
	ChangedAt time.Time
}

func personHistoryEntriesFromAny(history any) ([]personHistoryEntryLike, bool) {
	switch list := history.(type) {
	case []*db.PersonHistory:
		entries := make([]personHistoryEntryLike, 0, len(list))
		for _, entry := range list {
			if entry == nil {
				continue
			}
			entries = append(entries, personHistoryEntryLike{
				Field:     entry.Field,
				OldValue:  entry.OldValue,
				NewValue:  entry.NewValue,
				ChangedAt: entry.ChangedAt,
			})
		}
		return entries, true
	case []*core.PersonHistoryEntry:
		entries := make([]personHistoryEntryLike, 0, len(list))
		for _, entry := range list {
			if entry == nil {
				continue
			}
			entries = append(entries, personHistoryEntryLike{
				Field:     entry.Field,
				OldValue:  entry.OldValue,
				NewValue:  entry.NewValue,
				ChangedAt: entry.ChangedAt,
			})
		}
		return entries, true
	default:
		return nil, false
	}
}
