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

const recentNoteLimit = 5
const noteViewLabelWidth = 12

type noteAddFlags struct {
	person     string
	initiative string
	content    string
	category   string
	visibility string
	labels     string
	refs       []string
}

type noteSearchFlags struct {
	person     string
	label      string
	category   string
	visibility string
	from       string
	to         string
}

func newNoteCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "note",
		Short: "Capture and view notes",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if len(args) != 2 {
				return renderError(cmd, fmt.Errorf("shorthand note requires <person> and <content>"))
			}
			return runNoteAdd(cmd, app, noteAddFlags{person: args[0], content: args[1]})
		}),
	}

	cmd.AddCommand(newNoteAddCmd(app))
	cmd.AddCommand(newNoteListCmd(app))
	cmd.AddCommand(newNoteSearchCmd(app))
	cmd.AddCommand(newNoteViewCmd(app))
	return cmd
}

func newNoteAddCmd(app *App) *cobra.Command {
	var flags noteAddFlags

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a note for a person",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			return runNoteAdd(cmd, app, flags)
		}),
	}

	cmd.Flags().StringVar(&flags.person, "person", "", "Person reference")
	cmd.Flags().StringVar(&flags.initiative, "initiative", "", "Initiative ID to link the note to")
	cmd.Flags().StringVar(&flags.content, "content", "", "Note content (required)")
	cmd.Flags().StringVar(&flags.category, "category", "", "Note category: observation, win, concern, feedback, follow-up")
	cmd.Flags().StringVar(&flags.visibility, "visibility", "", "Note visibility: private or shareable")
	cmd.Flags().StringVar(&flags.labels, "labels", "", "Comma-separated labels")
	cmd.Flags().StringArrayVar(&flags.refs, "ref", nil, "Reference URL (repeatable)")
	return cmd
}

func newNoteListCmd(app *App) *cobra.Command {
	var person string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List notes for a person",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(person) == "" {
				return renderError(cmd, fmt.Errorf("--person is required"))
			}

			view, err := newNoteService(app).LoadPersonNotesView(cmd.Context(), person)
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeNoteListJSON(cmd, view)
			}
			return writeNoteListHuman(cmd, view, rendererForCommand(cmd), time.Now())
		}),
	}

	cmd.Flags().StringVar(&person, "person", "", "Person reference (required)")
	return cmd
}

func newNoteViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <note-id>",
		Short: "View a note",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newNoteService(app).ViewNote(cmd.Context(), args[0])
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				note := *view.Note
				note.PersonID = ""
				note.PersonName = ""
				return writeNoteJSON(cmd, &note, "")
			}
			return writeNoteHuman(cmd, view.Note, rendererForCommand(cmd), time.Now())
		}),
	}
}

func newNoteSearchCmd(app *App) *cobra.Command {
	var flags noteSearchFlags

	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Search notes by text and filters",
		Args:  cobra.MaximumNArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input, err := buildNoteSearchInput(args, flags)
			if err != nil {
				return renderError(cmd, err)
			}
			result, err := newNoteService(app).SearchNotes(cmd.Context(), input)
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeNoteSearchJSON(cmd, result)
			}
			return writeNoteSearchHuman(cmd, result, rendererForCommand(cmd), time.Now())
		}),
	}

	cmd.Flags().StringVar(&flags.person, "person", "", "Person reference")
	cmd.Flags().StringVar(&flags.label, "label", "", "Filter by label")
	cmd.Flags().StringVar(&flags.category, "category", "", "Filter by category")
	cmd.Flags().StringVar(&flags.visibility, "visibility", "", "Filter by visibility")
	cmd.Flags().StringVar(&flags.from, "from", "", "Filter from date in YYYY-MM-DD format")
	cmd.Flags().StringVar(&flags.to, "to", "", "Filter to date in YYYY-MM-DD format")
	return cmd
}

func runNoteAdd(cmd *cobra.Command, app *App, flags noteAddFlags) error {
	input := core.AddNoteInput{
		PersonRef:     flags.person,
		InitiativeRef: flags.initiative,
		Content:       flags.content,
		Category:      flags.category,
		Visibility:    flags.visibility,
		Labels:        splitLabels(flags.labels),
		References:    flags.refs,
	}
	result, err := newNoteService(app).AddNote(cmd.Context(), input)
	if err != nil {
		return renderPersonLifecycleError(cmd, err)
	}
	if app.JSONOutput {
		personName := ""
		if result.Person != nil {
			personName = result.Person.Name
		}
		return writeNoteJSON(cmd, result.Note, personName)
	}
	return renderSuccess(cmd, "%s", formatNoteAddedMessage(result, rendererForCommand(cmd)))
}

func formatNoteAddedMessage(result *core.NoteCreateResult, renderer display.Renderer) string {
	message := "Note added"
	if result.Person != nil {
		message += " for " + formatPersonName(renderer, result.Person.Name)
	}
	if result.Note.Category != "" {
		message += fmt.Sprintf(" [%s]", displayNoteCategory(result.Note.Category))
	}
	return message
}

func buildNoteSearchInput(args []string, flags noteSearchFlags) (core.SearchNotesInput, error) {
	input := core.SearchNotesInput{
		PersonRef:  flags.person,
		Label:      strings.TrimSpace(flags.label),
		Category:   flags.category,
		Visibility: flags.visibility,
	}
	if len(args) == 1 {
		input.Query = args[0]
	}
	from, err := parseSearchDateFlag("from", flags.from, false)
	if err != nil {
		return core.SearchNotesInput{}, err
	}
	to, err := parseSearchDateFlag("to", flags.to, true)
	if err != nil {
		return core.SearchNotesInput{}, err
	}
	input.From = from
	input.To = to
	return input, nil
}

func newNoteService(app *App) *core.NoteService {
	return core.NewNoteService(
		db.NewPersonRepository(app.DB),
		db.NewNoteRepository(app.DB),
		core.NewInitiativeService(db.NewPersonRepository(app.DB), db.NewInitiativeRepository(app.DB)),
	)
}

func splitLabels(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

func parseSearchDateFlag(name string, raw string, endOfDay bool) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid --%s date %q: use YYYY-MM-DD format", name, raw)
	}
	if endOfDay {
		parsed = parsed.Add(24*time.Hour - time.Nanosecond)
	}
	return &parsed, nil
}

func writeNoteListHuman(
	cmd *cobra.Command,
	view *core.PersonNotesView,
	renderer display.Renderer,
	now time.Time,
) error {
	if _, err := fmt.Fprintln(
		cmd.OutOrStdout(),
		formatPersonScopedHeader(renderer, "Notes for ", view.Person.Name, ":"),
	); err != nil {
		return err
	}
	if len(view.Notes) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No notes for ", view.Person.Name, ". Add one: "),
			fmt.Sprintf("whet note add %s ...", quoteHintArg(view.Person.Name)),
		)
	}
	for _, note := range view.Notes {
		if err := writeNoteSummaryWithRenderer(cmd, note, renderer, now); err != nil {
			return err
		}
	}
	return nil
}

func writeNoteSummary(cmd *cobra.Command, note *core.NoteRecordView) error {
	return writeNoteSummaryWithRenderer(cmd, note, rendererForCommand(cmd), time.Now())
}

func writeNoteSummaryWithRenderer(
	cmd *cobra.Command,
	note *core.NoteRecordView,
	renderer display.Renderer,
	now time.Time,
) error {
	_, err := fmt.Fprintln(cmd.OutOrStdout(), formatNoteSummaryLine(note, renderer, now))
	return err
}

func writeNoteListJSON(cmd *cobra.Command, view *core.PersonNotesView) error {
	notes := make([]map[string]any, 0, len(view.Notes))
	for _, note := range view.Notes {
		notes = append(notes, noteToMap(note, ""))
	}
	out := map[string]any{
		"person_id":   view.Person.ID,
		"person_name": view.Person.Name,
		"notes":       notes,
	}
	return writeJSON(cmd, out)
}

func writeNoteSearchHuman(
	cmd *cobra.Command,
	result *core.NoteSearchResult,
	renderer display.Renderer,
	now time.Time,
) error {
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("date", "Search filters:")); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(
		cmd.OutOrStdout(),
		"%s\n",
		formatNoteSearchFiltersHuman(result.Filters, renderer),
	); err != nil {
		return err
	}
	if len(result.Notes) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No notes matched.")
		return err
	}
	for _, note := range result.Notes {
		if err := writeSearchNoteSummary(cmd, note, renderer, now); err != nil {
			return err
		}
	}
	return nil
}

func formatNoteSearchFiltersHuman(filters core.NoteSearchFilters, renderer display.Renderer) string {
	parts := []string{}
	if filters.Query != "" {
		parts = append(parts, fmt.Sprintf("query=%q", filters.Query))
	}
	if filters.PersonName != "" {
		parts = append(parts, fmt.Sprintf("person=%s", formatPersonName(renderer, filters.PersonName)))
	}
	if filters.Label != "" {
		parts = append(parts, fmt.Sprintf("label=%s", filters.Label))
	}
	if filters.Category != "" {
		parts = append(parts, fmt.Sprintf("category=%s", displayNoteCategory(filters.Category)))
	}
	if filters.Visibility != "" {
		parts = append(parts, fmt.Sprintf("visibility=%s", filters.Visibility))
	}
	if filters.From != nil {
		parts = append(parts, fmt.Sprintf("from=%s", renderer.FormatDate(*filters.From)))
	}
	if filters.To != nil {
		parts = append(parts, fmt.Sprintf("to=%s", renderer.FormatDate(*filters.To)))
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func writeSearchNoteSummary(cmd *cobra.Command, note any, renderer display.Renderer, now time.Time) error {
	_, err := fmt.Fprintln(cmd.OutOrStdout(), formatNoteSummaryLine(note, renderer, now))
	return err
}

func writeNoteHuman(cmd *cobra.Command, note any, renderer display.Renderer, now time.Time) error {
	view, ok := noteLikeFromAny(note)
	if !ok {
		return fmt.Errorf("unsupported note view type %T", note)
	}
	lines := []string{
		formatNoteViewLine(renderer, "ID:", view.ID),
	}
	if strings.TrimSpace(view.PersonName) != "" {
		lines = append(lines, formatNoteViewLine(renderer, "Person:", formatPersonName(renderer, view.PersonName)))
	}
	lines = append(lines,
		formatNoteViewLine(renderer, "Created:", formatNoteViewCreatedAt(view.CreatedAt, renderer, now)),
		formatNoteViewLine(renderer, "Visibility:", view.Visibility),
	)
	if view.Category != "" {
		lines = append(lines, formatNoteViewLine(renderer, "Category:", displayNoteCategory(view.Category)))
	}
	if len(view.Labels) > 0 {
		lines = append(lines, formatNoteViewLine(renderer, "Labels:", strings.Join(view.Labels, ", ")))
	}
	if len(view.References) > 0 {
		lines = append(lines, formatNoteViewReferenceLines(renderer, view.References)...)
	}
	output := strings.Join(lines, "\n")
	if strings.TrimSpace(view.Content) != "" {
		output += "\n\n" + view.Content
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), output)
	return err
}

func formatNoteSummaryLine(note any, renderer display.Renderer, now time.Time) string {
	v, ok := noteLikeFromAny(note)
	if !ok {
		return ""
	}
	parts := []string{
		"- " + formatNoteToken(renderer, shortID(v.ID)),
		formatHumanNoteDate(v.CreatedAt, renderer, now),
		formatNoteToken(renderer, v.Visibility),
	}
	if v.Category != "" {
		parts = append(parts, formatNoteToken(renderer, displayNoteCategory(v.Category)))
	}
	if preview := notePreview(v.Content); preview != "" {
		parts = append(parts, preview)
	}
	return strings.TrimRight(strings.Join(parts, "  "), " ")
}

func formatNoteToken(renderer display.Renderer, value string) string {
	return formatLabelToken(renderer, value)
}

func formatHumanNoteDate(value time.Time, renderer display.Renderer, now time.Time) string {
	relative := relativeNoteDateLabel(value, renderer, now)
	if relative != "" {
		return relative
	}
	return renderer.FormatDate(value.UTC())
}

func relativeNoteDateLabel(value time.Time, renderer display.Renderer, now time.Time) string {
	localValue := value.In(now.Location())
	days := statusDayDiff(localValue, now)
	switch {
	case days >= -14 && days <= 14:
		relative := renderer.RelativeDate(localValue, now)
		if relative != renderer.FormatDate(value.UTC()) {
			return relative
		}
		if days > 7 {
			return fmt.Sprintf("in %d days", days)
		}
		if days < -7 {
			return fmt.Sprintf("%d day%s ago", -days, plural(-days))
		}
	}
	return ""
}

func formatNoteViewCreatedAt(value time.Time, renderer display.Renderer, now time.Time) string {
	absolute := renderer.FormatDate(value.UTC())
	relative := relativeNoteDateLabel(value, renderer, now)
	if relative == "" {
		return absolute
	}
	return fmt.Sprintf("%s [%s]", absolute, relative)
}

func formatNoteViewLine(renderer display.Renderer, label string, value string) string {
	return renderer.Colorize("label", display.PadRight(label, noteViewLabelWidth)) + " " + value
}

func formatNoteViewReferenceLines(renderer display.Renderer, refs []string) []string {
	if len(refs) == 0 {
		return nil
	}
	lines := []string{formatNoteViewLine(renderer, "References:", refs[0])}
	for _, ref := range refs[1:] {
		lines = append(lines, formatNoteViewLine(renderer, "", ref))
	}
	return lines
}

func writeNoteJSON(cmd *cobra.Command, note any, personName string) error {
	return writeJSON(cmd, noteToMap(note, personName))
}

func writeNoteSearchJSON(cmd *cobra.Command, result *core.NoteSearchResult) error {
	notes := make([]map[string]any, 0, len(result.Notes))
	for _, note := range result.Notes {
		notes = append(notes, noteToMap(note, note.PersonName))
	}
	return writeJSON(cmd, map[string]any{
		"filters": noteSearchFiltersToMap(result.Filters),
		"notes":   notes,
	})
}

func noteToMap(note any, personName string) map[string]any {
	view, ok := noteLikeFromAny(note)
	if !ok {
		return map[string]any{}
	}
	out := map[string]any{
		"id":         view.ID,
		"content":    view.Content,
		"visibility": view.Visibility,
		"labels":     view.Labels,
		"references": view.References,
		"created_at": view.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at": view.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if view.Category != "" {
		out["category"] = displayNoteCategory(view.Category)
	}
	if personName != "" {
		out["person_name"] = personName
	}
	if view.PersonID != "" {
		out["person_id"] = view.PersonID
	}
	return out
}

type noteLike struct {
	ID         string
	PersonID   string
	PersonName string
	Content    string
	Category   string
	Visibility string
	Labels     []string
	References []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func noteLikeFromAny(note any) (noteLike, bool) {
	switch v := note.(type) {
	case *db.Note:
		if v == nil {
			return noteLike{}, false
		}
		return noteLike{
			ID:         v.ID,
			PersonID:   v.PersonID,
			PersonName: v.PersonName,
			Content:    v.Content,
			Category:   v.Category,
			Visibility: v.Visibility,
			Labels:     v.Labels,
			References: v.References,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}, true
	case *core.NoteRecordView:
		if v == nil {
			return noteLike{}, false
		}
		return noteLike{
			ID:         v.ID,
			PersonID:   v.PersonID,
			PersonName: v.PersonName,
			Content:    v.Content,
			Category:   v.Category,
			Visibility: v.Visibility,
			Labels:     v.Labels,
			References: v.References,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		}, true
	default:
		return noteLike{}, false
	}
}

func noteSearchFiltersToMap(filters core.NoteSearchFilters) map[string]any {
	out := map[string]any{}
	if filters.Query != "" {
		out["query"] = filters.Query
	}
	if filters.PersonID != "" {
		out["person_id"] = filters.PersonID
	}
	if filters.PersonName != "" {
		out["person_name"] = filters.PersonName
	}
	if filters.Label != "" {
		out["label"] = filters.Label
	}
	if filters.Category != "" {
		out["category"] = displayNoteCategory(filters.Category)
	}
	if filters.Visibility != "" {
		out["visibility"] = filters.Visibility
	}
	if filters.From != nil {
		out["from"] = filters.From.UTC().Format("2006-01-02")
	}
	if filters.To != nil {
		out["to"] = filters.To.UTC().Format("2006-01-02")
	}
	return out
}

func writeJSON(cmd *cobra.Command, payload any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

func displayNoteCategory(category string) string {
	return strings.ReplaceAll(category, "_", "-")
}

func notePreview(content string) string {
	trimmed := strings.TrimSpace(content)
	if len(trimmed) <= 80 {
		return trimmed
	}
	return trimmed[:77] + "..."
}
