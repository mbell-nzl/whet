package cli

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

const (
	prepBoxWidth            = 78
	prepContentWidth        = prepBoxWidth - 4
	prepBarWidth            = 10
	prepLabelWidth          = 22
	prepNoteTagWidth        = 14
	prepNoteShortIDWidth    = 10
	prepNoteVisibilityWidth = 11
)

type prepSectionBlock struct {
	title      string
	annotation string
	lines      []string
}

func newPrepCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "prep <person>",
		Short: "Build a meeting-prep summary for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			summary, err := newPrepService(app).PrepPerson(cmd.Context(), args[0])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}

			dimMap, err := loadPrepDimensionMap(cmd, app)
			if err != nil {
				return err
			}

			if app.JSONOutput {
				return writePrepJSON(cmd, summary, dimMap)
			}
			return writePrepHuman(cmd, summary, dimMap)
		}),
	}
}

func newPrepService(app *App) *core.PrepService {
	return core.NewPrepServiceWithOnboarding(
		db.NewPersonRepository(app.DB),
		db.NewGoalRepository(app.DB),
		db.NewActionRepository(app.DB),
		db.NewInitiativeRepository(app.DB),
		newGrowthService(app),
		db.NewNoteRepository(app.DB),
		db.NewMeetingRepository(app.DB),
		db.NewAgendaRepository(app.DB),
		db.NewContextRepository(app.DB),
		db.NewOnboardingRepository(app.DB),
	)
}

func loadPrepDimensionMap(cmd *cobra.Command, app *App) (map[string]*db.GrowthDimension, error) {
	dims, err := newGrowthService(app).ListDimensions(cmd.Context())
	if err != nil {
		return nil, renderError(cmd, err)
	}
	return buildDimMap(dims), nil
}

func writePrepHuman(cmd *cobra.Command, summary *core.PrepSummary, dimMap map[string]*db.GrowthDimension) error {
	renderer := rendererForCommand(cmd)
	now := time.Now()
	if _, err := fmt.Fprintln(
		cmd.OutOrStdout(),
		renderer.TopBorder(prepHeaderTitle(summary, renderer), prepHeaderMeta(summary, renderer, now), prepBoxWidth),
	); err != nil {
		return err
	}
	wroteSection := false
	for _, section := range prepOrderedSections(summary) {
		block, err := writePrepSectionHuman(cmd, section, summary, dimMap, now)
		if err != nil {
			return err
		}
		if block == nil || len(block.lines) == 0 {
			continue
		}
		if wroteSection {
			if _, err := fmt.Fprintln(cmd.OutOrStdout()); err != nil {
				return err
			}
		}
		if err := renderPrepSectionBlock(cmd, renderer, block); err != nil {
			return err
		}
		wroteSection = true
	}
	if !wroteSection {
		if _, err := fmt.Fprintf(
			cmd.OutOrStdout(),
			"  %s\n",
			formatActionableHint(renderer, prepEmptyHintMessage(summary, renderer), prepEmptyHintCommand(summary)),
		); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.BottomBorder(prepBoxWidth))
	return err
}

func prepEmptyHintMessage(summary *core.PrepSummary, renderer display.Renderer) string {
	return formatPersonScopedText(renderer, "No prep context for ", summary.Person.Name, " yet. Add a note: ")
}

func prepEmptyHintCommand(summary *core.PrepSummary) string {
	return fmt.Sprintf("whet note %s \"...\"", quoteHintArg(summary.Person.Name))
}

func writePrepSectionHuman(
	cmd *cobra.Command,
	section core.PrepSection,
	summary *core.PrepSummary,
	dimMap map[string]*db.GrowthDimension,
	now time.Time,
) (*prepSectionBlock, error) {
	switch section {
	case core.PrepSectionPersonalContext:
		return writePrepPersonalContextHuman(cmd, summary)
	case core.PrepSectionTopics:
		return writePrepTopicsHuman(cmd, summary)
	case core.PrepSectionLastMeeting:
		return writePrepLastMeetingHuman(cmd, summary)
	case core.PrepSectionCommitments:
		return writePrepCommitmentsHuman(cmd, summary, now)
	case core.PrepSectionGoals:
		return writePrepGoalsHuman(cmd, summary, now)
	case core.PrepSectionMyGoals:
		return writePrepMyGoalsHuman(cmd, summary, now)
	case core.PrepSectionGrowth:
		return writePrepGrowthHuman(cmd, summary, dimMap)
	case core.PrepSectionOnboarding:
		return writePrepOnboardingHuman(cmd, summary, now)
	case core.PrepSectionActions:
		return writePrepActionsHuman(cmd, summary, now)
	case core.PrepSectionInitiatives:
		return writePrepInitiativesHuman(cmd, summary)
	case core.PrepSectionMyNotes:
		return writePrepMyNotesHuman(cmd, summary)
	case core.PrepSectionRecentNotes:
		return writePrepRecentNotesHuman(cmd, summary)
	case core.PrepSectionNoteGap:
		return writePrepNoteGapHuman(cmd, summary)
	default:
		return nil, nil
	}
}

func writePrepJSON(cmd *cobra.Command, summary *core.PrepSummary, dimMap map[string]*db.GrowthDimension) error {
	payload := map[string]any{
		"person_id":    summary.Person.ID,
		"person_name":  summary.Person.Name,
		"relationship": displayRelationship(summary.Relationship),
		"sections":     prepSectionNames(summary),
	}
	addPrepSectionPayloads(payload, summary, dimMap)
	return writeJSON(cmd, payload)
}

func writePrepPersonalContextHuman(
	cmd *cobra.Command,
	summary *core.PrepSummary,
) (*prepSectionBlock, error) {
	lines := make([]string, 0, 1)
	if summary.BirthdayReminder != nil {
		renderer := rendererForCommand(cmd)
		lines = append(lines, statusLine(
			renderer,
			"approaching",
			"birthday",
			fmt.Sprintf(
				"%s (%02d-%02d)",
				formatStatusBirthday(summary.BirthdayReminder),
				summary.BirthdayReminder.Month,
				summary.BirthdayReminder.Day,
			),
		))
	}
	if summary.PersonalContext != nil {
		for _, entry := range summary.PersonalContext.Entries {
			if entry.Key == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("%s: %s", prepContextTitle(entry.Key), strings.Join(entry.Values, ", ")))
		}
	}
	if len(lines) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{title: "PERSONAL", lines: lines}, nil
}

func writePrepTopicsHuman(cmd *cobra.Command, summary *core.PrepSummary) (*prepSectionBlock, error) {
	if len(summary.Topics) == 0 {
		if !prepShowsEmptyTopicHint(summary.Relationship) {
			return nil, nil
		}
		return &prepSectionBlock{
			title: "TOPICS TO RAISE",
			lines: []string{formatActionableHint(
				rendererForCommand(cmd),
				"(no open topics - add with: ",
				prepTopicHintCommand(summary),
			) + ")"},
		}, nil
	}
	return &prepSectionBlock{
		title: "TOPICS TO RAISE",
		lines: prepTopicLines(summary.Topics, rendererForCommand(cmd)),
	}, nil
}

func writePrepLastMeetingHuman(
	cmd *cobra.Command,
	summary *core.PrepSummary,
) (*prepSectionBlock, error) {
	if summary.LastMeeting == nil {
		return nil, nil
	}
	return &prepSectionBlock{
		title:      "LAST MEETING",
		annotation: formatPrepDate(summary.LastMeeting.Date, rendererForCommand(cmd)),
		lines:      prepLastMeetingLines(summary.LastMeeting.Summary),
	}, nil
}

func writePrepGoalsHuman(cmd *cobra.Command, summary *core.PrepSummary, now time.Time) (*prepSectionBlock, error) {
	if len(summary.Goals) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title: "GOALS",
		lines: prepGoalLines(summary.Goals, rendererForCommand(cmd), now),
	}, nil
}

func writePrepCommitmentsHuman(
	cmd *cobra.Command,
	summary *core.PrepSummary,
	now time.Time,
) (*prepSectionBlock, error) {
	if len(summary.Commitments) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title: "MY COMMITMENTS",
		lines: prepActionLines(summary.Commitments, rendererForCommand(cmd), now),
	}, nil
}

func writePrepMyGoalsHuman(cmd *cobra.Command, summary *core.PrepSummary, now time.Time) (*prepSectionBlock, error) {
	if len(summary.MyGoals) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title: "MY GOALS",
		lines: prepGoalLines(summary.MyGoals, rendererForCommand(cmd), now),
	}, nil
}

func writePrepGrowthHuman(
	cmd *cobra.Command,
	summary *core.PrepSummary,
	dimMap map[string]*db.GrowthDimension,
) (*prepSectionBlock, error) {
	if summary.Growth == nil || len(summary.Growth.Latest) == 0 {
		return nil, nil
	}
	lines := make([]string, 0, len(summary.Growth.Latest))
	for _, assessment := range summary.Growth.Latest {
		lines = append(lines, prepGrowthLine(assessment, dimMap, rendererForCommand(cmd)))
	}
	return &prepSectionBlock{
		title:      "GROWTH DIMENSIONS",
		annotation: prepGrowthAnnotation(summary.Growth, rendererForCommand(cmd)),
		lines:      lines,
	}, nil
}

func writePrepOnboardingHuman(
	cmd *cobra.Command,
	summary *core.PrepSummary,
	now time.Time,
) (*prepSectionBlock, error) {
	return writePrepOnboardingSummaryHuman(cmd, summary.Onboarding, now)
}

func writePrepActionsHuman(cmd *cobra.Command, summary *core.PrepSummary, now time.Time) (*prepSectionBlock, error) {
	if len(summary.Actions) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title: "OPEN ACTIONS",
		lines: prepActionLines(summary.Actions, rendererForCommand(cmd), now),
	}, nil
}

func writePrepInitiativesHuman(
	cmd *cobra.Command,
	summary *core.PrepSummary,
) (*prepSectionBlock, error) {
	if len(summary.Initiatives) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title: "INITIATIVES",
		lines: prepInitiativeLines(summary.Initiatives, rendererForCommand(cmd)),
	}, nil
}

func writePrepRecentNotesHuman(
	cmd *cobra.Command,
	summary *core.PrepSummary,
) (*prepSectionBlock, error) {
	if len(summary.RecentNotes) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title:      prepRecentNotesTitle(summary),
		annotation: prepRecentNotesAnnotation(summary, rendererForCommand(cmd)),
		lines:      prepNoteLines(summary.RecentNotes, rendererForCommand(cmd)),
	}, nil
}

func writePrepMyNotesHuman(cmd *cobra.Command, summary *core.PrepSummary) (*prepSectionBlock, error) {
	if len(summary.MyRecentNotes) == 0 {
		return nil, nil
	}
	return &prepSectionBlock{
		title: "RECENT SELF-NOTES",
		lines: prepNoteLines(summary.MyRecentNotes, rendererForCommand(cmd)),
	}, nil
}

func writePrepNoteGapHuman(cmd *cobra.Command, summary *core.PrepSummary) (*prepSectionBlock, error) {
	return nil, nil
}

func renderPrepSectionBlock(
	cmd *cobra.Command,
	renderer display.Renderer,
	block *prepSectionBlock,
) error {
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), prepSectionHeader(renderer, block.title, block.annotation)); err != nil {
		return err
	}
	for _, line := range block.lines {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func prepSectionHeader(renderer display.Renderer, title string, annotation string) string {
	left := strings.ToUpper(title)
	if annotation == "" {
		return "  " + renderer.Colorize("header", left)
	}
	fillWidth := prepContentWidth - len([]rune(left)) - len([]rune(annotation))
	if fillWidth < 1 {
		fillWidth = 1
	}
	return "  " + renderer.Colorize("header", left) +
		strings.Repeat(" ", fillWidth) +
		renderer.Colorize("date", annotation)
}

func prepHeaderTitle(summary *core.PrepSummary, renderer display.Renderer) string {
	if summary.Relationship == "self" {
		return "prep: self"
	}
	return "prep: " + formatPersonName(renderer, summary.Person.Name)
}

func prepHeaderMeta(summary *core.PrepSummary, renderer display.Renderer, now time.Time) string {
	if summary.Relationship == "self" {
		return renderer.FormatDate(now)
	}
	meta := displayRelationship(summary.Relationship)
	if summary.Person.NextMeetingAt == nil {
		return meta + prepHeaderSeparator(renderer) + "next: not scheduled"
	}
	return meta +
		prepHeaderSeparator(renderer) +
		"next: " +
		renderer.RelativeDate(*summary.Person.NextMeetingAt, now)
}

func prepHeaderSeparator(renderer display.Renderer) string {
	if renderer.Unicode {
		return " · "
	}
	return " | "
}

func prepOrderedSections(summary *core.PrepSummary) []core.PrepSection {
	order := prepSectionOrder(summary.Relationship)
	available := make(map[core.PrepSection]struct{}, len(summary.Sections))
	for _, section := range summary.Sections {
		available[section] = struct{}{}
	}
	ordered := make([]core.PrepSection, 0, len(summary.Sections))
	for _, section := range order {
		if _, ok := available[section]; ok {
			ordered = append(ordered, section)
		}
	}
	for _, section := range summary.Sections {
		if !slices.Contains(ordered, section) {
			ordered = append(ordered, section)
		}
	}
	return ordered
}

func prepSectionOrder(relationship string) []core.PrepSection {
	switch relationship {
	case "report":
		return []core.PrepSection{
			core.PrepSectionLastMeeting,
			core.PrepSectionActions,
			core.PrepSectionGoals,
			core.PrepSectionGrowth,
			core.PrepSectionRecentNotes,
			core.PrepSectionInitiatives,
			core.PrepSectionOnboarding,
			core.PrepSectionTopics,
			core.PrepSectionPersonalContext,
		}
	case "manager", "skip_level":
		return []core.PrepSection{
			core.PrepSectionLastMeeting,
			core.PrepSectionCommitments,
			core.PrepSectionMyGoals,
			core.PrepSectionMyNotes,
			core.PrepSectionRecentNotes,
			core.PrepSectionGrowth,
			core.PrepSectionOnboarding,
			core.PrepSectionTopics,
		}
	case "peer":
		return []core.PrepSection{
			core.PrepSectionLastMeeting,
			core.PrepSectionActions,
			core.PrepSectionRecentNotes,
			core.PrepSectionOnboarding,
			core.PrepSectionTopics,
		}
	case "self":
		return []core.PrepSection{
			core.PrepSectionGoals,
			core.PrepSectionRecentNotes,
			core.PrepSectionGrowth,
			core.PrepSectionActions,
		}
	default:
		return summaryDefaultPrepSections()
	}
}

func summaryDefaultPrepSections() []core.PrepSection {
	return []core.PrepSection{
		core.PrepSectionLastMeeting,
		core.PrepSectionActions,
		core.PrepSectionGoals,
		core.PrepSectionRecentNotes,
	}
}

func prepLastMeetingLines(summary string) []string {
	text := strings.TrimSpace(summary)
	if text == "" {
		return []string{"Summary: No summary recorded."}
	}
	lines := []string{"Summary: " + prepWrapText(text, prepContentWidth-len("Summary: "))}
	return strings.Split(display.Truncate(strings.Join(lines, "\n"), 3), "\n")
}

func prepGoalLines(entries []core.GoalEntry, renderer display.Renderer, now time.Time) []string {
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		lines = append(lines, prepGoalLine(entry, renderer, now))
	}
	return lines
}

func prepGoalLine(entry core.GoalEntry, renderer display.Renderer, now time.Time) string {
	role, symbolName := statusGoalStyle(entry.DueState)
	text := entry.Goal.Title
	if due := formatPrepDue(entry.Goal.DueDate, now, renderer); due != "" {
		text = fmt.Sprintf("%s  %s", display.PadRight(text, 40), due)
	}
	return statusLine(renderer, role, symbolName, text)
}

func prepActionLines(entries []core.ActionEntry, renderer display.Renderer, now time.Time) []string {
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		lines = append(lines, prepActionLine(entry, renderer, now))
	}
	return lines
}

func prepActionLine(entry core.ActionEntry, renderer display.Renderer, now time.Time) string {
	role, symbolName := prepActionStyle(entry.Urgency)
	text := entry.Action.Description
	if due := formatPrepDue(entry.Action.DueDate, now, renderer); due != "" {
		text = fmt.Sprintf("%s  %s", display.PadRight(text, 40), due)
	}
	return statusLine(renderer, role, symbolName, text)
}

func prepActionStyle(urgency core.ActionUrgency) (string, string) {
	switch urgency {
	case core.ActionUrgencyOverdue:
		return "overdue", "error"
	case core.ActionUrgencyDueSoon:
		return "approaching", "warning"
	default:
		return "normal", "info"
	}
}

func formatPrepDue(dueDate string, now time.Time, renderer display.Renderer) string {
	due, err := time.Parse("2006-01-02", strings.TrimSpace(dueDate))
	if err != nil {
		if strings.TrimSpace(dueDate) == "" {
			return ""
		}
		return "due " + dueDate
	}
	days := statusDayDiff(due, now)
	switch {
	case days < 0:
		return fmt.Sprintf("%d day%s overdue", -days, plural(-days))
	case days == 0:
		return "due today"
	case days == 1:
		return "due tomorrow"
	case days <= 14:
		return fmt.Sprintf("due in %d days", days)
	default:
		return "due " + renderer.FormatDate(due)
	}
}

func prepGrowthAnnotation(profile *core.GrowthProfileView, renderer display.Renderer) string {
	if profile == nil || len(profile.Latest) == 0 {
		return ""
	}
	latest := profile.Latest[0].AssessedAt
	for _, assessment := range profile.Latest[1:] {
		if assessment.AssessedAt.After(latest) {
			latest = assessment.AssessedAt
		}
	}
	return "last assessed: " + renderer.FormatDate(latest)
}

func prepGrowthLine(
	assessment *core.GrowthAssessmentView,
	dimMap map[string]*db.GrowthDimension,
	renderer display.Renderer,
) string {
	dim := dimMap[assessment.DimensionID]
	label := assessment.DimensionID
	scaleMax := assessment.Rating
	if dim != nil {
		label = dim.Name
		scaleMax = dim.ScaleMax
	}
	bar := renderer.ProgressBar(assessment.Rating, scaleMax, prepBarWidth)
	ratingLabel := prepDimensionLabel(dim, assessment.Rating)
	if ratingLabel == "" {
		return fmt.Sprintf("%s  %s", display.PadRight(label, prepLabelWidth), bar)
	}
	return fmt.Sprintf("%s  %s  %s", display.PadRight(label, prepLabelWidth), bar, ratingLabel)
}

func prepDimensionLabel(dim *db.GrowthDimension, rating int) string {
	if dim == nil {
		return ""
	}
	for _, label := range dim.Labels {
		if label.Level == rating {
			return label.Label
		}
	}
	return ""
}

func prepInitiativeLines(initiatives []*core.InitiativeRecordView, renderer display.Renderer) []string {
	lines := make([]string, 0, len(initiatives))
	for _, initiative := range initiatives {
		lines = append(lines, statusLine(
			renderer,
			"normal",
			"info",
			fmt.Sprintf("%s  %s", display.PadRight(initiative.Title, 28), initiative.Status),
		))
	}
	return lines
}

func prepTopicLines(items []*core.AgendaItemView, renderer display.Renderer) []string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		lines = append(lines, statusLine(renderer, "normal", "info", item.Content))
	}
	return lines
}

func prepRecentNotesTitle(summary *core.PrepSummary) string {
	if summary.Relationship == "self" {
		return "RECENT SELF-NOTES"
	}
	return "RECENT NOTES"
}

func prepRecentNotesAnnotation(summary *core.PrepSummary, renderer display.Renderer) string {
	if summary.Relationship == "self" {
		return ""
	}
	if summary.LastMeeting == nil {
		return "last 14 days"
	}
	if summary.RecentNotesSince.IsZero() {
		return "since " + formatPrepDate(summary.LastMeeting.Date, renderer)
	}
	return "since " + renderer.FormatDate(summary.RecentNotesSince)
}

func prepShowsEmptyTopicHint(relationship string) bool {
	return relationship == "manager" || relationship == "skip_level"
}

func prepTopicHintCommand(summary *core.PrepSummary) string {
	return fmt.Sprintf("whet topic add %s \"...\"", quoteHintArg(summary.Person.Name))
}

func prepContextTitle(key string) string {
	if key == "" {
		return ""
	}
	return strings.ToUpper(key[:1]) + key[1:]
}

func prepNoteLines(notes []*core.NoteRecordView, renderer display.Renderer) []string {
	lines := make([]string, 0, len(notes)*2)
	for _, note := range notes {
		lines = append(lines, prepNoteBlock(note, renderer)...)
	}
	return lines
}

func prepNoteBlock(note *core.NoteRecordView, renderer display.Renderer) []string {
	formattedDate := renderer.FormatDate(note.CreatedAt)
	date := renderer.Colorize("date", formattedDate)
	tag := renderer.Colorize("label", display.PadRight(prepNoteTag(note), prepNoteTagWidth))
	short := renderer.Colorize("label", display.PadRight(prepNoteShortID(note), prepNoteShortIDWidth))
	visibility := renderer.Colorize("label", display.PadRight(prepNoteVisibilityLabel(note), prepNoteVisibilityWidth))
	prefix := date + "  " + tag + "  " + short + "  " + visibility + "  "
	prefixWidth := len([]rune(formattedDate)) +
		2 + prepNoteTagWidth +
		2 + prepNoteShortIDWidth +
		2 + prepNoteVisibilityWidth +
		2
	contentWidth := prepContentWidth - prefixWidth
	if contentWidth < 8 {
		contentWidth = 8
	}
	content := display.Truncate(prepWrapText(strings.TrimSpace(note.Content), contentWidth), 2)
	wrapped := strings.Split(content, "\n")
	lines := make([]string, 0, len(wrapped))
	for i, line := range wrapped {
		if i == 0 {
			lines = append(lines, prefix+line)
			continue
		}
		lines = append(lines, strings.Repeat(" ", prefixWidth)+line)
	}
	return lines
}

func prepNoteTag(note *core.NoteRecordView) string {
	if note.Category == "" {
		return "[note]"
	}
	return "[" + displayNoteCategory(note.Category) + "]"
}

func prepNoteShortID(note *core.NoteRecordView) string {
	return "[" + shortID(note.ID) + "]"
}

func prepNoteVisibilityLabel(note *core.NoteRecordView) string {
	visibility := strings.TrimSpace(note.Visibility)
	if visibility == "" {
		visibility = "private"
	}
	return "[" + visibility + "]"
}

func prepWrapText(text string, width int) string {
	if width <= 0 || strings.TrimSpace(text) == "" {
		return strings.TrimSpace(text)
	}
	paragraphs := strings.Split(text, "\n")
	lines := make([]string, 0, len(paragraphs))
	for _, paragraph := range paragraphs {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		line := words[0]
		for _, word := range words[1:] {
			if len([]rune(line))+1+len([]rune(word)) > width {
				lines = append(lines, line)
				line = word
				continue
			}
			line += " " + word
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func formatPrepDate(value string, renderer display.Renderer) string {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return value
	}
	return renderer.FormatDate(parsed)
}

func prepSectionNames(summary *core.PrepSummary) []string {
	sections := make([]string, 0, len(summary.Sections))
	for _, section := range summary.Sections {
		sections = append(sections, string(section))
	}
	return sections
}

func prepGoalMaps(entries []core.GoalEntry) []map[string]any {
	goalMaps := make([]map[string]any, 0, len(entries))
	for _, goal := range entries {
		goalMaps = append(goalMaps, goalToMap(goal.Goal, goal.DueState))
	}
	return goalMaps
}

func prepActionMaps(entries []core.ActionEntry) []map[string]any {
	actionMaps := make([]map[string]any, 0, len(entries))
	for _, action := range entries {
		actionMaps = append(actionMaps, actionToMap(action.Action, action.Urgency))
	}
	return actionMaps
}

func prepInitiativeMaps(initiatives []*core.InitiativeRecordView) []map[string]any {
	initiativeMaps := make([]map[string]any, 0, len(initiatives))
	for _, initiative := range initiatives {
		initiativeMaps = append(initiativeMaps, initiativeToMap(initiative))
	}
	return initiativeMaps
}

func prepTopicMaps(topics []*core.AgendaItemView) []map[string]any {
	topicMaps := make([]map[string]any, 0, len(topics))
	for _, topic := range topics {
		topicMaps = append(topicMaps, topicToMap(topic))
	}
	return topicMaps
}

func prepNoteMaps(notes []*core.NoteRecordView, personName string) []map[string]any {
	noteMaps := make([]map[string]any, 0, len(notes))
	for _, note := range notes {
		noteMaps = append(noteMaps, noteToMap(note, personName))
	}
	return noteMaps
}

func prepBirthdayReminderMap(summary *core.PrepSummary) map[string]any {
	if summary.BirthdayReminder == nil {
		return nil
	}
	return map[string]any{
		"month":      summary.BirthdayReminder.Month,
		"day":        summary.BirthdayReminder.Day,
		"days_until": summary.BirthdayReminder.DaysUntil,
	}
}

func prepLastMeetingMap(summary *core.PrepSummary) map[string]any {
	if summary.LastMeeting == nil {
		return nil
	}
	return map[string]any{
		"date":    summary.LastMeeting.Date,
		"summary": summary.LastMeeting.Summary,
	}
}

func prepNoteGapMap(summary *core.PrepSummary) map[string]any {
	if summary.NoteGap == nil {
		return nil
	}
	noteGap := map[string]any{
		"has_notes": summary.NoteGap.HasNotes,
	}
	if summary.NoteGap.HasNotes {
		noteGap["days_since_last_note"] = summary.NoteGap.DaysSinceLastNote
	}
	return noteGap
}

func addPrepSectionPayloads(
	payload map[string]any,
	summary *core.PrepSummary,
	dimMap map[string]*db.GrowthDimension,
) {
	for _, section := range summary.Sections {
		switch section {
		case core.PrepSectionPersonalContext:
			payload["birthday_reminder"] = prepBirthdayReminderMap(summary)
		case core.PrepSectionTopics:
			payload["topics"] = prepTopicMaps(summary.Topics)
		case core.PrepSectionLastMeeting:
			payload["last_meeting"] = prepLastMeetingMap(summary)
		case core.PrepSectionCommitments:
			payload["commitments"] = prepActionMaps(summary.Commitments)
		case core.PrepSectionGoals:
			payload["goals"] = prepGoalMaps(summary.Goals)
		case core.PrepSectionMyGoals:
			payload["my_goals"] = prepGoalMaps(summary.MyGoals)
		case core.PrepSectionGrowth:
			payload["growth"] = growthProfileToMap(summary.Growth, dimMap)
		case core.PrepSectionOnboarding:
			payload["onboarding"] = prepOnboardingToMap(summary.Onboarding)
		case core.PrepSectionActions:
			payload["actions"] = prepActionMaps(summary.Actions)
		case core.PrepSectionInitiatives:
			payload["initiatives"] = prepInitiativeMaps(summary.Initiatives)
		case core.PrepSectionMyNotes:
			payload["my_recent_notes"] = prepNoteMaps(summary.MyRecentNotes, "")
		case core.PrepSectionRecentNotes:
			payload["recent_notes"] = prepNoteMaps(summary.RecentNotes, summary.Person.Name)
			payload["recent_notes_since"] = summary.RecentNotesSince.UTC().Format(time.RFC3339)
		case core.PrepSectionNoteGap:
			payload["note_gap"] = prepNoteGapMap(summary)
		}
	}
}
