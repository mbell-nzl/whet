package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

const (
	personListNameWidth = 20
	personListRoleWidth = 24
)

// displayRelationship converts a DB-form relationship (underscore) to the
// user-facing display form (hyphen).
func displayRelationship(r string) string {
	if r == "skip_level" {
		return "skip-level"
	}
	return r
}

// groupHeader returns the plural display header for a relationship group.
func groupHeader(rel string) string {
	switch rel {
	case "report":
		return "REPORTS"
	case "manager":
		return "MANAGER"
	case "skip_level":
		return "SKIP-LEVEL"
	case "peer":
		return "PEERS"
	default:
		return strings.ToUpper(rel)
	}
}

// newPersonCmd creates the "whet person" parent command with add/list subcommands.
func newPersonCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "person",
		Short: "Manage people you work with",
		Long:  "Add, list, and manage the people you track with whet.",
	}
	cmd.AddCommand(newPersonAddCmd(app))
	cmd.AddCommand(newPersonListCmd(app))
	cmd.AddCommand(newPersonProfileCmd(app))
	cmd.AddCommand(newPersonUpdateCmd(app))
	cmd.AddCommand(newPersonArchiveCmd(app))
	return cmd
}

// personAddFlags holds parsed flag values for "person add".
type personAddFlags struct {
	name         string
	role         string
	level        string
	relationship string
	startDate    string
	nextMeeting  string
	cadence      string
}

// buildCreatePersonInput validates and builds a CreatePersonInput from flags.
func buildCreatePersonInput(f personAddFlags) (core.CreatePersonInput, error) {
	if f.name == "" {
		return core.CreatePersonInput{}, fmt.Errorf("--name is required")
	}
	input := core.CreatePersonInput{
		Name:         f.name,
		Role:         f.role,
		Level:        f.level,
		Relationship: f.relationship,
		StartDate:    f.startDate,
	}
	if f.nextMeeting != "" {
		t, err := time.Parse("2006-01-02", f.nextMeeting)
		if err != nil {
			return core.CreatePersonInput{},
				fmt.Errorf("invalid --next-meeting date %q: use YYYY-MM-DD format", f.nextMeeting)
		}
		input.NextMeetingAt = &t
	}
	if f.cadence != "" {
		days, err := core.ParseCadence(f.cadence)
		if err != nil {
			return core.CreatePersonInput{}, err
		}
		input.MeetingCadenceDays = &days
	}
	return input, nil
}

// newPersonAddCmd creates the "whet person add" subcommand.
func newPersonAddCmd(app *App) *cobra.Command {
	var flags personAddFlags

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new person",
		Long:  "Create a new person record. Defaults to an active report.",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input, err := buildCreatePersonInput(flags)
			if err != nil {
				return renderError(cmd, err)
			}

			repo := db.NewPersonRepository(app.DB)
			svc := core.NewPersonService(repo)

			person, err := svc.CreatePerson(cmd.Context(), input)
			if err != nil {
				return renderError(cmd, err)
			}

			if app.JSONOutput {
				return writePersonJSON(cmd, person)
			}
			return writePersonCreated(cmd, person)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Person's name (required)")
	cmd.Flags().StringVar(&flags.role, "role", "", "Person's job role")
	cmd.Flags().StringVar(&flags.level, "level", "", "Person's level (e.g. IC3, M2)")
	cmd.Flags().StringVar(&flags.relationship, "relationship", "report",
		"Relationship type: report, manager, skip-level, peer")
	cmd.Flags().StringVar(&flags.startDate, "start-date", "", "Start date in YYYY-MM-DD format")
	cmd.Flags().StringVar(&flags.nextMeeting, "next-meeting", "", "Next meeting date in YYYY-MM-DD format")
	cmd.Flags().StringVar(&flags.cadence, "meeting-cadence", "",
		"Meeting cadence: weekly, fortnightly, monthly, or integer days")

	return cmd
}

// newPersonListCmd creates the "whet person list" subcommand.
func newPersonListCmd(app *App) *cobra.Command {
	var includeInactive bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List people",
		Long:  "List active people grouped by relationship type.",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			repo := db.NewPersonRepository(app.DB)
			svc := core.NewPersonService(repo)

			groups, err := svc.ListPersons(cmd.Context(), includeInactive)
			if err != nil {
				return renderError(cmd, err)
			}

			if app.JSONOutput {
				return writePersonListJSON(cmd, groups)
			}
			return writePersonListHuman(cmd, groups)
		}),
	}

	cmd.Flags().BoolVar(&includeInactive, "include-inactive", false,
		"Include inactive people in the list")

	return cmd
}

// writePersonCreated writes a human-readable confirmation to stdout.
func writePersonCreated(cmd *cobra.Command, p *db.Person) error {
	rel := displayRelationship(p.Relationship)
	renderer := rendererForCommand(cmd)
	return renderSuccess(cmd, "Person added: %s (%s)", formatPersonName(renderer, p.Name), rel)
}

// writePersonJSON writes a single person as JSON to stdout.
func writePersonJSON(cmd *cobra.Command, p *db.Person) error {
	out := personToMap(p)
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// writePersonListHuman writes the grouped person list as human-readable text.
func writePersonListHuman(cmd *cobra.Command, groups []core.PersonGroup) error {
	w := cmd.OutOrStdout()
	renderer := rendererForCommand(cmd)
	now := time.Now()
	if len(groups) == 0 {
		return renderActionableHint(
			cmd,
			"No people found. Add one: ",
			"whet person add --name ...",
		)
	}

	for i, g := range groups {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(w, "  %s\n", renderer.Colorize("header", groupHeader(g.Relationship))); err != nil {
			return err
		}
		for _, p := range g.Persons {
			if err := writePersonRow(w, renderer, p, now); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "\n  %s\n", formatPersonSummary(groups, renderer))
	return err
}

func renderActionableHint(cmd *cobra.Command, message string, command string) error {
	_, err := fmt.Fprintln(cmd.OutOrStdout(), formatActionableHint(rendererForCommand(cmd), message, command))
	return err
}

func formatActionableHint(renderer display.Renderer, message string, command string) string {
	text := message
	if strings.TrimSpace(command) != "" {
		text += renderer.Colorize("date", command)
	}
	return renderer.Symbol("info") + " " + text
}

func quoteHintArg(value string) string {
	if strings.HasPrefix(value, "<") && strings.HasSuffix(value, ">") {
		return value
	}
	return fmt.Sprintf("%q", value)
}

// writePersonRow writes a single person row to w.
func writePersonRow(w io.Writer, renderer display.Renderer, p *db.Person, now time.Time) error {
	line := strings.Join([]string{
		"  " + formatPersonNamePadded(renderer, p.Name, personListNameWidth),
		display.PadRight(p.Role, personListRoleWidth),
		formatPersonMeeting(p.NextMeetingAt, renderer, now),
	}, "  ")
	_, err := fmt.Fprintln(w, strings.TrimRight(line, " "))
	return err
}

func formatPersonSummary(groups []core.PersonGroup, renderer display.Renderer) string {
	parts := make([]string, 0, len(groups))
	for _, group := range groups {
		if len(group.Persons) == 0 {
			continue
		}
		count := len(group.Persons)
		label := pluralRelationship(group.Relationship, count)
		parts = append(parts, fmt.Sprintf("%d %s", count, label))
	}
	return strings.Join(parts, displaySeparator(renderer))
}

func pluralRelationship(relationship string, count int) string {
	base := displayRelationship(relationship)
	if count == 1 {
		return base
	}
	switch base {
	case "manager":
		return "managers"
	case "peer":
		return "peers"
	default:
		return base + "s"
	}
}

func displaySeparator(renderer display.Renderer) string {
	if renderer.Unicode {
		return " · "
	}
	return " | "
}

// writePersonListJSON writes the grouped person list as a JSON array.
func writePersonListJSON(cmd *cobra.Command, groups []core.PersonGroup) error {
	type groupJSON struct {
		Relationship string           `json:"relationship"`
		Persons      []map[string]any `json:"persons"`
	}

	result := make([]groupJSON, 0, len(groups))
	for _, g := range groups {
		persons := make([]map[string]any, 0, len(g.Persons))
		for _, p := range g.Persons {
			persons = append(persons, personToMap(p))
		}
		result = append(result, groupJSON{
			Relationship: displayRelationship(g.Relationship),
			Persons:      persons,
		})
	}

	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

// personToMap converts a Person to a map for JSON serialisation.
// Relationship uses the display (hyphenated) form.
func personToMap(p *db.Person) map[string]any {
	m := map[string]any{
		"id":           p.ID,
		"name":         p.Name,
		"relationship": displayRelationship(p.Relationship),
		"status":       p.Status,
		"created_at":   p.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":   p.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if p.Role != "" {
		m["role"] = p.Role
	}
	if p.Level != "" {
		m["level"] = p.Level
	}
	if p.StartDate != "" {
		m["start_date"] = p.StartDate
	}
	if p.NextMeetingAt != nil {
		m["next_meeting_at"] = p.NextMeetingAt.UTC().Format(time.RFC3339)
	}
	if p.MeetingCadenceDays != nil {
		m["meeting_cadence_days"] = *p.MeetingCadenceDays
	}
	return m
}

// personRecordViewToMap converts a PersonRecordView to a map for JSON serialisation.
// Relationship uses the display (hyphenated) form.
func personRecordViewToMap(p *core.PersonRecordView) map[string]any {
	m := map[string]any{
		"id":           p.ID,
		"name":         p.Name,
		"relationship": displayRelationship(p.Relationship),
		"status":       p.Status,
		"created_at":   p.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":   p.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if p.Role != "" {
		m["role"] = p.Role
	}
	if p.Level != "" {
		m["level"] = p.Level
	}
	if p.StartDate != "" {
		m["start_date"] = p.StartDate
	}
	if p.NextMeetingAt != nil {
		m["next_meeting_at"] = p.NextMeetingAt.UTC().Format(time.RFC3339)
	}
	if p.MeetingCadenceDays != nil {
		m["meeting_cadence_days"] = *p.MeetingCadenceDays
	}
	return m
}

func personalContextToMap(profile *core.PersonalContextProfile) map[string]any {
	entries := make([]map[string]any, 0)
	if profile != nil {
		entries = make([]map[string]any, 0, len(profile.Entries))
		for _, entry := range profile.Entries {
			values := make([]string, len(entry.Values))
			copy(values, entry.Values)
			entries = append(entries, map[string]any{
				"key":    entry.Key,
				"values": values,
			})
		}
	}

	return map[string]any{
		"birthday": birthdayToMap(profile),
		"entries":  entries,
	}
}

func birthdayToMap(profile *core.PersonalContextProfile) any {
	if profile == nil || profile.Birthday == nil {
		return nil
	}
	birthday := map[string]any{
		"month": profile.Birthday.Month,
		"day":   profile.Birthday.Day,
	}
	if profile.Birthday.Year != nil {
		birthday["year"] = *profile.Birthday.Year
	}
	return birthday
}

func newPersonProfileCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <person>",
		Short: "View a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			view, agendaItems, recentMeetings, goals, initiativeGroups, growthProfile, dimMap, err := loadPersonProfileData(
				cmd, app, args[0],
			)
			if err != nil {
				return err
			}

			if app.JSONOutput {
				return writePersonProfileJSON(
					cmd, view, agendaItems, recentMeetings, goals, initiativeGroups, growthProfile, dimMap,
				)
			}
			return writePersonProfileHuman(
				cmd, view, agendaItems, recentMeetings, goals, initiativeGroups, growthProfile, dimMap,
			)
		}),
	}
}

func loadPersonProfileData(
	cmd *cobra.Command,
	app *App,
	personRef string,
) (
	*core.PersonView,
	[]*db.AgendaItem,
	[]*core.MeetingHistoryEntry,
	[]core.GoalEntry,
	[]core.InitiativeGroup,
	*core.GrowthProfileView,
	map[string]*db.GrowthDimension,
	error,
) {
	personSvc := core.NewPersonService(db.NewPersonRepository(app.DB))
	view, err := personSvc.ViewPerson(cmd.Context(), personRef)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderPersonLifecycleError(cmd, err)
	}
	profile, err := newContextService(app).LoadContextForPerson(cmd.Context(), view.Person.ID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	view.PersonalContext = profile

	recentNotes, err := newNoteService(app).LoadRecentNotesForPerson(cmd.Context(), view.Person.ID, recentNoteLimit)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	view.RecentNotes = recentNotes

	agendaItems, err := newAgendaService(app).ListOpenAndDeferred(cmd.Context(), view.Person.ID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	recentMeetings, err := newMeetingService(app).ListMeetingsForPersonID(cmd.Context(), view.Person.ID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	goals, err := newGoalService(app).ListGoalsForPerson(cmd.Context(), view.Person.ID, time.Now())
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	initiativeGroups, err := newInitiativeService(app).ListInitiativesGroupedByStatus(cmd.Context(), view.Person.ID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	growthProfile, err := newGrowthService(app).GetGrowthProfile(cmd.Context(), view.Person.ID)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	dims, err := newGrowthService(app).ListDimensions(cmd.Context())
	if err != nil {
		return nil, nil, nil, nil, nil, nil, nil, renderError(cmd, err)
	}
	return view, agendaItems, recentMeetings, goals, initiativeGroups, growthProfile, buildDimMap(dims), nil
}

func writePersonProfileHuman(
	cmd *cobra.Command, view *core.PersonView, agendaItems []*db.AgendaItem, recentMeetings []*core.MeetingHistoryEntry,
	goals []core.GoalEntry,
	initiativeGroups []core.InitiativeGroup,
	growthProfile *core.GrowthProfileView, dimMap map[string]*db.GrowthDimension,
) error {
	if err := writePersonHeaderHuman(cmd, view.Person); err != nil {
		return err
	}
	if len(goals) > 0 {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nGoals:"); err != nil {
			return err
		}
		if err := writeGoalEntriesHuman(cmd, goals, rendererForCommand(cmd)); err != nil {
			return err
		}
	}
	if len(initiativeGroups) > 0 {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nInitiatives:"); err != nil {
			return err
		}
		if err := writeInitiativeGroupsHuman(cmd, initiativeGroups); err != nil {
			return err
		}
	}
	if growthProfile != nil && len(growthProfile.Latest) > 0 {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nGrowth:"); err != nil {
			return err
		}
		renderer := rendererForCommand(cmd)
		for _, a := range growthProfile.Latest {
			if err := writeAssessmentLineHuman(cmd.OutOrStdout(), a, dimMap, renderer); err != nil {
				return err
			}
		}
	}
	if len(agendaItems) > 0 {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nTopics to raise:"); err != nil {
			return err
		}
		if err := writeAgendaItemsHuman(cmd, agendaItems, rendererForCommand(cmd)); err != nil {
			return err
		}
	}
	if err := writeRecentMeetingsHuman(cmd, recentMeetings); err != nil {
		return err
	}
	if view.PersonalContext != nil && !view.PersonalContext.IsEmpty() {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nPersonal Context:"); err != nil {
			return err
		}
		if err := writePersonalContextSection(cmd, view.PersonalContext, rendererForCommand(cmd)); err != nil {
			return err
		}
	}
	if err := writeRecentNotesHuman(cmd, view.RecentNotes); err != nil {
		return err
	}
	return writePersonHistoryHuman(cmd, view.History)
}

func writeRecentMeetingsHuman(cmd *cobra.Command, meetings any) error {
	switch list := meetings.(type) {
	case []*db.MeetingRecord:
		if len(list) == 0 {
			return nil
		}
	case []*core.MeetingHistoryEntry:
		if len(list) == 0 {
			return nil
		}
	default:
		return fmt.Errorf("unsupported meeting list type %T", meetings)
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nRecent Meetings:"); err != nil {
		return err
	}
	return writeMeetingListEntriesHuman(cmd, meetings)
}

// writePersonHeaderHuman writes the person's basic fields as human-readable text.
func writePersonHeaderHuman(cmd *cobra.Command, p any) error {
	view, ok := personHeaderLikeFromAny(p)
	if !ok {
		return fmt.Errorf("unsupported person view type %T", p)
	}
	renderer := rendererForCommand(cmd)
	lines := []string{
		fmt.Sprintf("ID: %s", shortID(view.ID)),
		fmt.Sprintf("Name: %s", formatPersonName(renderer, view.Name)),
		fmt.Sprintf("Relationship: %s", displayRelationship(view.Relationship)),
		fmt.Sprintf("Status: %s", view.Status),
	}
	if view.Role != "" {
		lines = append(lines, fmt.Sprintf("Role: %s", view.Role))
	}
	if view.Level != "" {
		lines = append(lines, fmt.Sprintf("Level: %s", view.Level))
	}
	if start := formatPersonViewDate(view.StartDate, renderer); start != "" {
		lines = append(lines, fmt.Sprintf("Start date: %s", start))
	}
	if view.NextMeetingAt != nil {
		lines = append(lines, fmt.Sprintf("Next meeting: %s", renderer.FormatDate(*view.NextMeetingAt)))
	}
	if view.MeetingCadenceDays != nil {
		lines = append(lines, fmt.Sprintf("Meeting cadence: %d days", *view.MeetingCadenceDays))
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), strings.Join(lines, "\n"))
	return err
}

func formatPersonViewDate(raw string, renderer display.Renderer) string {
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

func writePersonProfileJSON(
	cmd *cobra.Command, view *core.PersonView, agendaItems []*db.AgendaItem, recentMeetings []*core.MeetingHistoryEntry,
	goals []core.GoalEntry,
	initiativeGroups []core.InitiativeGroup,
	growthProfile *core.GrowthProfileView, dimMap map[string]*db.GrowthDimension,
) error {
	out := personRecordViewToMap(view.Person)
	history := make([]map[string]any, 0, len(view.History))
	for _, entry := range view.History {
		history = append(history, map[string]any{
			"field":      entry.Field,
			"old_value":  entry.OldValue,
			"new_value":  entry.NewValue,
			"changed_at": entry.ChangedAt.UTC().Format(time.RFC3339),
		})
	}
	out["history"] = history
	out["personal_context"] = personalContextToMap(view.PersonalContext)

	recentNotes := make([]map[string]any, 0, len(view.RecentNotes))
	for _, note := range view.RecentNotes {
		recentNotes = append(recentNotes, noteToMap(note, ""))
	}
	out["recent_notes"] = recentNotes

	topicMaps := make([]map[string]any, 0, len(agendaItems))
	for _, item := range agendaItems {
		topicMaps = append(topicMaps, topicToMap(item))
	}
	out["topics_to_raise"] = topicMaps

	meetingMaps := make([]map[string]any, 0, len(recentMeetings))
	for _, meeting := range recentMeetings {
		meetingMaps = append(meetingMaps, meetingToMap(meeting))
	}
	out["recent_meetings"] = meetingMaps

	goalMaps := make([]map[string]any, 0, len(goals))
	for _, goal := range goals {
		goalMaps = append(goalMaps, goalToMap(goal.Goal, goal.DueState))
	}
	out["goals"] = goalMaps

	groupMaps := make([]map[string]any, 0, len(initiativeGroups))
	for _, g := range initiativeGroups {
		items := make([]map[string]any, 0, len(g.Initiatives))
		for _, i := range g.Initiatives {
			items = append(items, initiativeToMap(i))
		}
		groupMaps = append(groupMaps, map[string]any{
			"status":      g.Status,
			"initiatives": items,
		})
	}
	out["initiatives"] = groupMaps
	out["growth"] = growthProfileToMap(growthProfile, dimMap)

	return writeJSON(cmd, out)
}

func growthProfileToMap(profile *core.GrowthProfileView, dimMap map[string]*db.GrowthDimension) map[string]any {
	if profile == nil {
		return map[string]any{"latest": []any{}, "history": []any{}}
	}
	latest := make([]map[string]any, 0, len(profile.Latest))
	for _, a := range profile.Latest {
		latest = append(latest, assessmentViewToMap(a, dimMap))
	}
	history := make([]map[string]any, 0, len(profile.History))
	for _, h := range profile.History {
		dim := dimMap[h.DimensionID]
		dimName := h.DimensionID
		if dim != nil {
			dimName = dim.Name
		}
		assessments := make([]map[string]any, 0, len(h.Assessments))
		for _, a := range h.Assessments {
			assessments = append(assessments, assessmentViewToMap(a, dimMap))
		}
		history = append(history, map[string]any{
			"dimension_id":   h.DimensionID,
			"dimension_name": dimName,
			"assessments":    assessments,
		})
	}
	return map[string]any{
		"latest":  latest,
		"history": history,
	}
}

type personHeaderLike struct {
	ID                 string
	Name               string
	Role               string
	Level              string
	Relationship       string
	StartDate          string
	Status             string
	NextMeetingAt      *time.Time
	MeetingCadenceDays *int
}

func personHeaderLikeFromAny(person any) (personHeaderLike, bool) {
	switch v := person.(type) {
	case *db.Person:
		if v == nil {
			return personHeaderLike{}, false
		}
		return personHeaderLike{
			ID:                 v.ID,
			Name:               v.Name,
			Role:               v.Role,
			Level:              v.Level,
			Relationship:       v.Relationship,
			StartDate:          v.StartDate,
			Status:             v.Status,
			NextMeetingAt:      v.NextMeetingAt,
			MeetingCadenceDays: v.MeetingCadenceDays,
		}, true
	case *core.PersonRecordView:
		if v == nil {
			return personHeaderLike{}, false
		}
		return personHeaderLike{
			ID:                 v.ID,
			Name:               v.Name,
			Role:               v.Role,
			Level:              v.Level,
			Relationship:       v.Relationship,
			StartDate:          v.StartDate,
			Status:             v.Status,
			NextMeetingAt:      v.NextMeetingAt,
			MeetingCadenceDays: v.MeetingCadenceDays,
		}, true
	default:
		return personHeaderLike{}, false
	}
}
