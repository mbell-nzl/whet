package cli

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

type meetCreateFlags struct {
	template string
	date     string
	fromPrep bool
}

type meetSectionFlags struct {
	name    string
	content string
}

type meetSummaryFlags struct {
	text string
}

type meetActionFlags struct {
	description string
	ownerKind   string
	ownerPerson string
	due         string
}

type meetDraftSession struct {
	person  *db.Person
	date    string
	tmpl    *db.MeetingTemplate
	content string
	path    string
}

func newMeetCmd(app *App) *cobra.Command {
	var flags meetCreateFlags

	cmd := &cobra.Command{
		Use:   "meet [person]",
		Short: "Manage meeting records",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if len(args) != 1 {
				return renderError(cmd, fmt.Errorf("shorthand meet requires exactly one <person> argument"))
			}
			return runMeetDraft(cmd, app, args[0], flags)
		}),
	}
	cmd.Flags().StringVar(&flags.template, "template", "", "Override template name")
	cmd.Flags().StringVar(&flags.date, "date", "", "Meeting date in YYYY-MM-DD format")
	cmd.Flags().BoolVar(&flags.fromPrep, "from-prep", false, "Seed the draft with a prep snapshot")
	cmd.AddCommand(newMeetCreateCmd(app))
	cmd.AddCommand(newMeetListCmd(app))
	cmd.AddCommand(newMeetViewCmd(app))
	cmd.AddCommand(newMeetSectionCmd(app))
	cmd.AddCommand(newMeetSummaryCmd(app))
	cmd.AddCommand(newMeetActionCmd(app))
	cmd.AddCommand(newMeetLinkNoteCmd(app))
	return cmd
}

func newMeetCreateCmd(app *App) *cobra.Command {
	var flags meetCreateFlags

	cmd := &cobra.Command{
		Use:   "create <person>",
		Short: "Create a meeting record",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newMeetingService(app).CreateMeeting(cmd.Context(), core.CreateMeetingInput{
				PersonRef:    args[0],
				TemplateName: flags.template,
				Date:         flags.date,
			})
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeMeetJSON(cmd, result.Meeting)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Meeting recorded: %s for %s on %s using %s",
				shortID(result.Meeting.ID),
				formatPersonName(renderer, result.Person.Name),
				result.Meeting.MeetingDate,
				result.Meeting.TemplateName,
			)
		}),
	}

	cmd.Flags().StringVar(&flags.template, "template", "", "Override template name")
	cmd.Flags().StringVar(&flags.date, "date", "", "Meeting date in YYYY-MM-DD format")
	return cmd
}

func newMeetListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list <person>",
		Short: "List meetings for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newMeetingService(app).ListMeetings(cmd.Context(), args[0])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}
			if app.JSONOutput {
				return writeMeetListJSON(cmd, view.Meetings)
			}
			return writeMeetListHuman(cmd, view)
		}),
	}
}

func newMeetViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <meeting-id>",
		Short: "View a meeting record",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newMeetingService(app).ViewMeeting(cmd.Context(), args[0])
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeMeetViewJSON(cmd, view)
			}
			return writeMeetViewHuman(cmd, view)
		}),
	}
}

func newMeetSectionCmd(app *App) *cobra.Command {
	var flags meetSectionFlags

	cmd := &cobra.Command{
		Use:   "section <meeting-id>",
		Short: "Update meeting section content",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			section, err := newMeetingService(app).UpdateMeetingSection(cmd.Context(), core.UpdateMeetingSectionInput{
				MeetingID: args[0],
				Name:      flags.name,
				Content:   flags.content,
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeJSON(cmd, meetingSectionToMap(section))
			}
			return renderSuccess(cmd, "Meeting section updated: %s", section.SectionName)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Section name")
	cmd.Flags().StringVar(&flags.content, "content", "", "Section content")
	return cmd
}

func newMeetSummaryCmd(app *App) *cobra.Command {
	var flags meetSummaryFlags

	cmd := &cobra.Command{
		Use:   "summary <meeting-id>",
		Short: "Update meeting summary",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, err := newMeetingService(app).UpdateMeetingSummary(cmd.Context(), args[0], flags.text)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeMeetViewJSON(cmd, view)
			}
			return renderSuccess(cmd, "Meeting summary updated: %s", shortID(view.Meeting.ID))
		}),
	}

	cmd.Flags().StringVar(&flags.text, "text", "", "Summary text")
	return cmd
}

func newMeetActionCmd(app *App) *cobra.Command {
	var flags meetActionFlags

	cmd := &cobra.Command{
		Use:   "action <meeting-id>",
		Short: "Create an action item from a meeting",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newMeetingService(app).CreateMeetingAction(cmd.Context(), core.CreateMeetingActionInput{
				MeetingID:      args[0],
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
				"Meeting action created: %s for %s",
				shortID(result.Action.ID),
				formatPersonName(renderer, result.Person.Name),
			)
		}),
	}

	cmd.Flags().StringVar(&flags.description, "description", "", "Action description")
	cmd.Flags().StringVar(&flags.ownerKind, "owner-kind", "manager", "Owner kind: manager, report, self, other")
	cmd.Flags().StringVar(&flags.ownerPerson, "owner-person", "", "Optional owner person reference")
	cmd.Flags().StringVar(&flags.due, "due", "", "Due date in YYYY-MM-DD format")
	return cmd
}

func newMeetLinkNoteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "link-note <meeting-id> <note-id>",
		Short: "Link an existing note to a meeting",
		Args:  cobra.ExactArgs(2),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			result, err := newMeetingService(app).LinkNote(cmd.Context(), args[0], args[1])
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeJSON(cmd, map[string]any{
					"meeting_id": result.Meeting.ID,
					"note_id":    result.Note.ID,
				})
			}
			return renderSuccess(cmd, "Note linked: %s -> %s", shortID(result.Note.ID), shortID(result.Meeting.ID))
		}),
	}
}

func newMeetingService(app *App) *core.MeetingService {
	return core.NewMeetingServiceWithPrep(
		db.NewPersonRepository(app.DB),
		db.NewMeetingRepository(app.DB),
		newTemplateService(app),
		db.NewActionRepository(app.DB),
		db.NewNoteRepository(app.DB),
		newPrepService(app),
	)
}

func runMeetDraft(cmd *cobra.Command, app *App, personRef string, flags meetCreateFlags) error {
	session, err := prepareMeetDraft(cmd, app, personRef, flags)
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(session.path) }()

	if err := core.OpenEditor(
		cmd.Context(),
		core.ResolveEditorCommand(app.Cfg.EditorCommand, os.Getenv),
		session.path,
		cmd.InOrStdin(),
		cmd.OutOrStdout(),
		cmd.ErrOrStderr(),
	); err != nil {
		return renderError(cmd, err)
	}

	rawContent, err := os.ReadFile(session.path)
	if err != nil {
		return renderError(cmd, fmt.Errorf("read meeting draft: %w", err))
	}
	parsed, err := core.ParseMeetingMarkdown(string(rawContent), session.tmpl)
	if err != nil {
		return saveDraftAsNote(cmd, app, session.person.Name, string(rawContent), err)
	}
	return createDraftMeeting(cmd, app, personRef, flags, session, parsed)
}

func prepareMeetDraft(
	cmd *cobra.Command,
	app *App,
	personRef string,
	flags meetCreateFlags,
) (*meetDraftSession, error) {
	draft, err := newMeetingService(app).GenerateDraft(cmd.Context(), core.MeetingDraftInput{
		PersonRef:    personRef,
		TemplateName: flags.template,
		Date:         flags.date,
		FromPrep:     flags.fromPrep,
	})
	if err != nil {
		return nil, renderError(cmd, err)
	}
	path, err := writeMeetingDraftFile(draft.Person.Name, draft.Date, draft.Content)
	if err != nil {
		return nil, renderError(cmd, err)
	}
	return &meetDraftSession{
		person:  draft.Person,
		date:    draft.Date,
		tmpl:    draft.Template,
		content: draft.Content,
		path:    path,
	}, nil
}

func writeMeetingDraftFile(personName string, meetingDate string, content string) (string, error) {
	pattern := strings.TrimSuffix(core.MeetingDraftFilename(personName, meetingDate), ".md") + "-*.md"
	file, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", fmt.Errorf("create meeting draft: %w", err)
	}
	path := file.Name()
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close meeting draft: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		return "", fmt.Errorf("write meeting draft: %w", err)
	}
	return path, nil
}

func createDraftMeeting(
	cmd *cobra.Command,
	app *App,
	personRef string,
	flags meetCreateFlags,
	session *meetDraftSession,
	parsed *core.ParsedMeetingMarkdown,
) error {
	result, err := newMeetingService(app).CreateMeeting(cmd.Context(), core.CreateMeetingInput{
		PersonRef:    personRef,
		TemplateName: flags.template,
		Date:         flags.date,
	})
	if err != nil {
		return renderPersonLifecycleError(cmd, err)
	}
	if err := applyDraftSections(cmd, app, result.Meeting.ID, parsed); err != nil {
		return err
	}
	if len(parsed.Extras) > 0 {
		_ = renderWarning(cmd, "ignored unrecognized headings: %s", draftExtraHeadings(parsed.Extras))
	}
	view, err := newMeetingService(app).ViewMeeting(cmd.Context(), result.Meeting.ID)
	if err != nil {
		return renderError(cmd, err)
	}
	if app.JSONOutput {
		return writeMeetViewJSON(cmd, view)
	}
	renderer := rendererForCommand(cmd)
	return renderSuccess(
		cmd,
		"Meeting recorded: %s for %s with %d sections",
		shortID(view.Meeting.ID),
		formatPersonName(renderer, session.person.Name),
		len(parsed.Sections),
	)
}

func applyDraftSections(
	cmd *cobra.Command,
	app *App,
	meetingID string,
	parsed *core.ParsedMeetingMarkdown,
) error {
	sectionNames := make([]string, 0, len(parsed.Sections))
	for name := range parsed.Sections {
		sectionNames = append(sectionNames, name)
	}
	slices.Sort(sectionNames)
	for _, name := range sectionNames {
		if _, err := newMeetingService(app).UpdateMeetingSection(cmd.Context(), core.UpdateMeetingSectionInput{
			MeetingID: meetingID,
			Name:      name,
			Content:   parsed.Sections[name],
		}); err != nil {
			return renderError(cmd, err)
		}
	}
	return nil
}

func saveDraftAsNote(
	cmd *cobra.Command,
	app *App,
	personName string,
	rawContent string,
	parseErr error,
) error {
	result, err := newNoteService(app).AddNote(cmd.Context(), core.AddNoteInput{
		PersonRef: personName,
		Content:   rawContent,
		Category:  "observation",
		Labels:    []string{"meeting-import"},
	})
	if err != nil {
		return renderPersonLifecycleError(cmd, err)
	}
	warning := fmt.Sprintf(
		"Warning: could not parse meeting markdown (%v). Raw content was saved as note %s.\n",
		parseErr,
		shortID(result.Note.ID),
	)
	if app.JSONOutput {
		return writeJSON(cmd, map[string]any{
			"warning": warning,
			"note":    noteToMap(result.Note, personName),
		})
	}
	return renderWarning(
		cmd,
		"could not parse meeting markdown (%v). Raw content saved as note %s for %s.",
		parseErr,
		shortID(result.Note.ID),
		formatPersonName(stderrRendererForCommand(cmd), personName),
	)
}

func draftExtraHeadings(extras []core.ParsedMarkdownExtra) string {
	names := make([]string, 0, len(extras))
	for _, extra := range extras {
		names = append(names, extra.Heading)
	}
	return strings.Join(names, ", ")
}

func writeMeetListHuman(cmd *cobra.Command, view *core.MeetingListView) error {
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(
		cmd.OutOrStdout(),
		formatPersonScopedText(renderer, "Meetings for ", view.Person.Name, ":"),
	); err != nil {
		return err
	}
	if len(view.Meetings) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No meetings recorded for ", view.Person.Name, ". Start one: "),
			fmt.Sprintf("whet meet %s", quoteHintArg(view.Person.Name)),
		)
	}
	return writeMeetingListEntriesHumanWithRenderer(cmd, view.Meetings, renderer, time.Now())
}

func writeMeetingListEntriesHuman(cmd *cobra.Command, meetings any) error {
	return writeMeetingListEntriesHumanWithRenderer(
		cmd,
		meetings,
		rendererForCommand(cmd),
		time.Now(),
	)
}

func writeMeetingListEntriesHumanWithRenderer(
	cmd *cobra.Command,
	meetings any,
	renderer display.Renderer,
	now time.Time,
) error {
	switch list := meetings.(type) {
	case []*db.MeetingRecord:
		for _, meeting := range list {
			line := strings.Join(meetingListParts(meeting, renderer, now), "  ")
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
				return err
			}
		}
		return nil
	case []*core.MeetingHistoryEntry:
		for _, meeting := range list {
			line := strings.Join(meetingListParts(meeting, renderer, now), "  ")
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported meeting list type %T", meetings)
	}
}

func writeMeetViewHuman(cmd *cobra.Command, view *core.MeetingView) error {
	renderer := rendererForCommand(cmd)
	now := time.Now()
	lines := []string{
		formatMeetViewLine(renderer, "ID:", view.Meeting.ID),
		formatMeetViewLine(renderer, "Person:", formatPersonName(renderer, view.Meeting.PersonName)),
		formatMeetViewLine(renderer, "Date:", formatMeetingViewDate(view.Meeting.MeetingDate, renderer, now)),
		formatMeetViewLine(renderer, "Template:", view.Meeting.TemplateName),
	}
	if summary := strings.TrimSpace(view.Meeting.Summary); summary != "" {
		lines = append(lines, "", "Summary:", summary)
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), strings.Join(lines, "\n")); err != nil {
		return err
	}

	for _, section := range view.Sections {
		if strings.TrimSpace(section.Content) == "" {
			continue
		}
		if err := writeMeetViewSection(cmd, section.SectionName, strings.TrimSpace(section.Content), renderer); err != nil {
			return err
		}
	}

	if len(view.CarryOverActions) > 0 {
		if err := writeMeetViewHeader(cmd, "Carry-Over Actions", renderer); err != nil {
			return err
		}
		for _, action := range view.CarryOverActions {
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), formatActionLine(action, false, renderer, now)); err != nil {
				return err
			}
		}
	}
	if len(view.LinkedNotes) > 0 {
		if err := writeMeetViewHeader(cmd, "Linked Notes", renderer); err != nil {
			return err
		}
		for _, note := range view.LinkedNotes {
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), formatNoteSummaryLine(note, renderer, now)); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeMeetJSON(cmd *cobra.Command, meeting any) error {
	return writeJSON(cmd, meetingToMap(meeting))
}

func writeMeetListJSON(cmd *cobra.Command, meetings any) error {
	out := make([]map[string]any, 0)
	switch list := meetings.(type) {
	case []*db.MeetingRecord:
		for _, meeting := range list {
			out = append(out, meetingToMap(meeting))
		}
	case []*core.MeetingHistoryEntry:
		for _, meeting := range list {
			out = append(out, meetingToMap(meeting))
		}
	default:
		return fmt.Errorf("unsupported meeting list type %T", meetings)
	}
	return writeJSON(cmd, out)
}

func writeMeetViewJSON(cmd *cobra.Command, view *core.MeetingView) error {
	out := meetingToMap(view.Meeting)
	sections := make([]map[string]any, 0, len(view.Sections))
	for _, section := range view.Sections {
		sections = append(sections, meetingSectionToMap(section))
	}
	linkedNotes := make([]map[string]any, 0, len(view.LinkedNotes))
	for _, note := range view.LinkedNotes {
		linkedNotes = append(linkedNotes, noteToMap(note, ""))
	}
	carryOver := make([]map[string]any, 0, len(view.CarryOverActions))
	for _, action := range view.CarryOverActions {
		carryOver = append(carryOver, actionToMap(action, core.ActionUrgencyNoDueDate))
	}
	out["sections"] = sections
	out["linked_notes"] = linkedNotes
	out["carry_over_actions"] = carryOver
	return writeJSON(cmd, out)
}

func meetingToMap(meeting any) map[string]any {
	view, ok := meetingLikeFromAny(meeting)
	if !ok {
		return map[string]any{}
	}
	out := map[string]any{
		"id":            view.ID,
		"person_id":     view.PersonID,
		"person_name":   view.PersonName,
		"template_name": view.TemplateName,
		"summary":       view.Summary,
		"meeting_date":  view.MeetingDate,
		"created_at":    view.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":    view.UpdatedAt.UTC().Format(time.RFC3339),
		"has_summary":   view.HasSummary,
	}
	snapshot := make([]map[string]any, 0, len(view.TemplateSnapshot))
	for _, section := range view.TemplateSnapshot {
		snapshot = append(snapshot, map[string]any{
			"name":        section.Name,
			"description": section.Description,
			"sort_order":  section.SortOrder,
		})
	}
	out["template_snapshot"] = snapshot
	return out
}

func meetingSectionToMap(section any) map[string]any {
	view, ok := meetingSectionLikeFromAny(section)
	if !ok {
		return map[string]any{}
	}
	return map[string]any{
		"id":           view.ID,
		"meeting_id":   view.MeetingID,
		"section_name": view.SectionName,
		"content":      view.Content,
		"sort_order":   view.SortOrder,
	}
}

func meetingListParts(meeting any, renderer display.Renderer, now time.Time) []string {
	view, ok := meetingLikeFromAny(meeting)
	if !ok {
		return nil
	}
	parts := []string{
		"- " + formatLabelToken(renderer, shortID(view.ID)),
		formatMeetingListDate(view.MeetingDate, renderer, now),
		view.TemplateName,
	}
	if summary := formatMeetingSummaryHead(view.Summary); summary != "" {
		parts = append(parts, summary)
	}
	return parts
}

func formatMeetingListDate(meetingDate string, renderer display.Renderer, now time.Time) string {
	return formatMeetingHumanDate(meetingDate, renderer, now, false)
}

func formatMeetingViewDate(meetingDate string, renderer display.Renderer, now time.Time) string {
	return formatMeetingHumanDate(meetingDate, renderer, now, true)
}

func formatMeetingHumanDate(
	meetingDate string,
	renderer display.Renderer,
	now time.Time,
	includeRelative bool,
) string {
	trimmed := strings.TrimSpace(meetingDate)
	if trimmed == "" {
		return ""
	}

	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return trimmed
	}

	absolute := renderer.FormatDate(parsed)
	if !includeRelative {
		if relative := relativeNoteDateLabel(parsed, renderer, now); relative != "" {
			return relative
		}
		return absolute
	}
	if relative := relativeNoteDateLabel(parsed, renderer, now); relative != "" {
		return fmt.Sprintf("%s [%s]", absolute, relative)
	}
	return absolute
}

func formatMeetingSummaryHead(summary string) string {
	trimmed := strings.Join(strings.Fields(strings.TrimSpace(summary)), " ")
	if trimmed == "" {
		return ""
	}
	return notePreview(trimmed)
}

func formatMeetViewLine(renderer display.Renderer, label string, value string) string {
	return renderer.Colorize("label", display.PadRight(label, noteViewLabelWidth)) + " " + value
}

func writeMeetViewSection(
	cmd *cobra.Command,
	title string,
	content string,
	renderer display.Renderer,
) error {
	if err := writeMeetViewHeader(cmd, title, renderer); err != nil {
		return err
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), content)
	return err
}

func writeMeetViewHeader(cmd *cobra.Command, title string, renderer display.Renderer) error {
	_, err := fmt.Fprintf(
		cmd.OutOrStdout(),
		"\n%s\n",
		renderer.Colorize("header", strings.ToUpper(strings.TrimSpace(title))),
	)
	return err
}

type meetingLike struct {
	ID               string
	PersonID         string
	PersonName       string
	TemplateName     string
	Summary          string
	MeetingDate      string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	HasSummary       bool
	TemplateSnapshot []core.MeetingTemplateSnapshotSectionView
}

func meetingLikeFromAny(meeting any) (meetingLike, bool) {
	switch v := meeting.(type) {
	case *db.MeetingRecord:
		if v == nil {
			return meetingLike{}, false
		}
		snapshot := make([]core.MeetingTemplateSnapshotSectionView, 0, len(v.TemplateSnapshot))
		for _, section := range v.TemplateSnapshot {
			snapshot = append(snapshot, core.MeetingTemplateSnapshotSectionView{
				Name:        section.Name,
				Description: section.Description,
				SortOrder:   section.SortOrder,
			})
		}
		return meetingLike{
			ID:               v.ID,
			PersonID:         v.PersonID,
			PersonName:       v.PersonName,
			TemplateName:     v.TemplateName,
			Summary:          v.Summary,
			MeetingDate:      v.MeetingDate,
			CreatedAt:        v.CreatedAt,
			UpdatedAt:        v.UpdatedAt,
			HasSummary:       strings.TrimSpace(v.Summary) != "",
			TemplateSnapshot: snapshot,
		}, true
	case *core.MeetingHistoryEntry:
		if v == nil {
			return meetingLike{}, false
		}
		return meetingLike{
			ID:               v.ID,
			PersonID:         v.PersonID,
			PersonName:       v.PersonName,
			TemplateName:     v.TemplateName,
			Summary:          v.Summary,
			MeetingDate:      v.MeetingDate,
			CreatedAt:        v.CreatedAt,
			UpdatedAt:        v.UpdatedAt,
			HasSummary:       v.HasSummary,
			TemplateSnapshot: v.TemplateSnapshot,
		}, true
	default:
		return meetingLike{}, false
	}
}

type meetingSectionLike struct {
	ID          string
	MeetingID   string
	SectionName string
	Content     string
	SortOrder   int
}

func meetingSectionLikeFromAny(section any) (meetingSectionLike, bool) {
	switch v := section.(type) {
	case *db.MeetingRecordSection:
		if v == nil {
			return meetingSectionLike{}, false
		}
		return meetingSectionLike{
			ID:          v.ID,
			MeetingID:   v.MeetingID,
			SectionName: v.SectionName,
			Content:     v.Content,
			SortOrder:   v.SortOrder,
		}, true
	case *core.MeetingSectionView:
		if v == nil {
			return meetingSectionLike{}, false
		}
		return meetingSectionLike{
			ID:          v.ID,
			MeetingID:   v.MeetingID,
			SectionName: v.SectionName,
			Content:     v.Content,
			SortOrder:   v.SortOrder,
		}, true
	default:
		return meetingSectionLike{}, false
	}
}
