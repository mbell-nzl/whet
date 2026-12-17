package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	md "github.com/mbell-nzl/whet/internal/markdown"
	"github.com/spf13/cobra"
)

type importNotesFlags struct {
	from   string
	dryRun bool
}

type importFlags struct {
	from     string
	conflict string
	dryRun   bool
}

type notesImportSummary struct {
	Person   *db.Person
	From     string
	DryRun   bool
	Notes    []md.ImportedNote
	Created  []*db.Note
	Warnings []string
}

func newImportCmd(app *App) *cobra.Command {
	var flags importFlags

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import historical notes or backup data",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(flags.from) != "" {
				return runImportBackup(cmd, app, flags)
			}
			return cmd.Help()
		}),
	}

	cmd.Flags().StringVar(&flags.from, "from", "", "Path to the import file")
	cmd.Flags().StringVar(&flags.conflict, "conflict", string(core.ImportConflictSkip), "Conflict mode: skip or overwrite")
	cmd.Flags().BoolVar(&flags.dryRun, "dry-run", false, "Validate and preview the import without writing")
	cmd.AddCommand(newImportNotesCmd(app))
	return cmd
}

func newImportNotesCmd(app *App) *cobra.Command {
	var flags importNotesFlags

	cmd := &cobra.Command{
		Use:   "notes <person>",
		Short: "Import historical notes from markdown",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			summary, err := runImportNotes(cmd, app, args[0], flags)
			if err != nil {
				return err
			}
			writeImportWarnings(cmd, summary.Warnings)
			if app.JSONOutput {
				return writeJSON(cmd, notesImportSummaryToMap(summary))
			}
			return writeImportSummaryHuman(cmd, summary)
		}),
	}

	cmd.Flags().StringVar(&flags.from, "from", "", "Path to the markdown file to import")
	cmd.Flags().BoolVar(&flags.dryRun, "dry-run", false, "Parse and preview notes without creating them")
	return cmd
}

func runImportNotes(
	cmd *cobra.Command, app *App, personRef string, flags importNotesFlags,
) (*notesImportSummary, error) {
	if strings.TrimSpace(flags.from) == "" {
		return nil, renderError(cmd, fmt.Errorf("--from is required"))
	}
	parsed, err := parseImportSource(flags.from)
	if err != nil {
		return nil, renderError(cmd, err)
	}
	person, err := newPersonService(app).ResolvePerson(cmd.Context(), personRef)
	if err != nil {
		return nil, renderPersonLifecycleError(cmd, err)
	}
	summary := &notesImportSummary{
		Person:   person,
		From:     flags.from,
		DryRun:   flags.dryRun,
		Notes:    parsed.Notes,
		Warnings: parsed.Warnings,
	}
	if flags.dryRun {
		return summary, nil
	}
	created, err := importNotes(cmd, app, personRef, parsed.Notes)
	if err != nil {
		return nil, renderPersonLifecycleError(cmd, err)
	}
	summary.Created = created
	return summary, nil
}

func parseImportSource(path string) (*md.NotesImportResult, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("read import file: %w", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read import file: %w", err)
	}
	parsed, err := md.ParseNotesImport(string(raw), info.ModTime().UTC())
	if err != nil {
		return nil, fmt.Errorf("parse import file: %w", err)
	}
	return parsed, nil
}

func importNotes(cmd *cobra.Command, app *App, personRef string, items []md.ImportedNote) ([]*db.Note, error) {
	service := newNoteService(app)
	created := make([]*db.Note, 0, len(items))
	for _, item := range items {
		note, err := service.AddNote(cmd.Context(), core.AddNoteInput{
			PersonRef:  personRef,
			Content:    item.Content,
			Category:   "observation",
			Visibility: "private",
			CreatedAt:  &item.Date,
		})
		if err != nil {
			return nil, err
		}
		created = append(created, note.Note)
	}
	return created, nil
}

func runImportBackup(cmd *cobra.Command, app *App, flags importFlags) error {
	raw, err := os.ReadFile(flags.from)
	if err != nil {
		return renderError(cmd, fmt.Errorf("read import file: %w", err))
	}
	summary, err := core.NewImportService(db.NewImportRepository(app.DB)).Import(cmd.Context(), raw, core.ImportParams{
		ConflictMode: core.ImportConflictMode(flags.conflict),
		DryRun:       flags.dryRun,
	})
	if err != nil {
		return renderError(cmd, err)
	}
	writeImportWarnings(cmd, summary.Warnings)
	if app.JSONOutput {
		return writeJSON(cmd, importSummaryToMap(flags.from, summary))
	}
	return writeImportBackupHuman(cmd, flags.from, summary)
}

func newPersonService(app *App) *core.PersonService {
	return core.NewPersonService(db.NewPersonRepository(app.DB))
}

func writeImportWarnings(cmd *cobra.Command, warnings []string) {
	for _, warning := range warnings {
		_ = renderWarning(cmd, "%s", warning)
	}
}

func writeImportSummaryHuman(cmd *cobra.Command, summary *notesImportSummary) error {
	renderer := rendererForCommand(cmd)
	if summary.DryRun {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(),
			"Would import %d notes for %s from %s\n",
			len(summary.Notes),
			formatPersonName(renderer, summary.Person.Name),
			summary.From,
		); err != nil {
			return err
		}
		for _, note := range summary.Notes {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "- %s %s\n",
				renderer.FormatDate(note.Date), note.Content); err != nil {
				return err
			}
		}
		return nil
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(),
		"Imported %d notes for %s from %s\n",
		len(summary.Created),
		formatPersonName(renderer, summary.Person.Name),
		summary.From,
	)
	return err
}

func notesImportSummaryToMap(summary *notesImportSummary) map[string]any {
	out := map[string]any{
		"person_id":   summary.Person.ID,
		"person_name": summary.Person.Name,
		"from":        summary.From,
		"dry_run":     summary.DryRun,
		"note_count":  len(summary.Notes),
		"warnings":    summary.Warnings,
	}
	if summary.DryRun {
		out["notes"] = plannedImportedNotesToMaps(summary.Notes)
		return out
	}
	out["notes"] = createdImportedNotesToMaps(summary.Created)
	out["note_count"] = len(summary.Created)
	return out
}

func plannedImportedNotesToMaps(items []md.ImportedNote) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		entry := map[string]any{
			"content":    item.Content,
			"category":   "observation",
			"visibility": "private",
			"created_at": item.Date.UTC().Format(timeLayoutRFC3339),
		}
		if item.SourceHeading != "" {
			entry["source_heading"] = item.SourceHeading
		}
		out = append(out, entry)
	}
	return out
}

func createdImportedNotesToMaps(notes []*db.Note) []map[string]any {
	out := make([]map[string]any, 0, len(notes))
	for _, note := range notes {
		out = append(out, noteToMap(note, ""))
	}
	return out
}

func importSummaryToMap(path string, summary *core.ImportSummary) map[string]any {
	return map[string]any{
		"from":     path,
		"dry_run":  summary.DryRun,
		"conflict": summary.ConflictMode,
		"version":  summary.Version,
		"counts":   summary.Counts,
		"warnings": summary.Warnings,
	}
}

func writeImportBackupHuman(cmd *cobra.Command, path string, summary *core.ImportSummary) error {
	if _, err := fmt.Fprintf(cmd.OutOrStdout(),
		"Import complete from %s (conflict=%s, dry-run=%t)\n",
		path, summary.ConflictMode, summary.DryRun,
	); err != nil {
		return err
	}
	for _, entity := range orderedImportEntities(summary.Counts) {
		count := summary.Counts[entity]
		if count.Inserted == 0 && count.Skipped == 0 && count.Updated == 0 {
			continue
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(),
			"%s: inserted=%d skipped=%d updated=%d\n",
			entity, count.Inserted, count.Skipped, count.Updated,
		); err != nil {
			return err
		}
	}
	return nil
}

func orderedImportEntities(counts map[string]core.EntityImportCount) []string {
	order := []string{
		"persons", "person_history", "personal_context", "personal_context_typed",
		"notes", "note_persons", "note_labels", "note_references", "goals", "action_items",
		"initiatives", "initiative_persons", "note_initiatives", "agenda_items",
		"meeting_templates", "meeting_template_sections", "person_meeting_template",
		"meeting_records", "meeting_record_sections", "note_meetings", "growth_dimensions",
		"growth_dimension_labels", "growth_assessments", "onboarding_templates",
		"onboarding_template_milestones", "onboarding_plans", "onboarding_plan_milestones",
		"note_milestones",
	}
	out := make([]string, 0, len(order))
	for _, entity := range order {
		if _, ok := counts[entity]; ok {
			out = append(out, entity)
		}
	}
	return out
}

const timeLayoutRFC3339 = "2006-01-02T15:04:05Z07:00"
