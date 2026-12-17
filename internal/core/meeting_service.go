package core

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

// CreateMeetingInput holds meeting creation fields.
type CreateMeetingInput struct {
	PersonRef    string
	TemplateName string
	Date         string
}

// MeetingDraftInput holds meeting draft generation fields.
type MeetingDraftInput struct {
	PersonRef    string
	TemplateName string
	Date         string
	FromPrep     bool
}

// UpdateMeetingSectionInput holds meeting section update fields.
type UpdateMeetingSectionInput struct {
	MeetingID string
	Name      string
	Content   string
}

// CreateMeetingActionInput holds action creation fields from a meeting context.
type CreateMeetingActionInput struct {
	MeetingID      string
	Description    string
	OwnerKind      string
	OwnerPersonRef string
	DueDate        string
}

// MeetingCreateResult returns the created meeting plus its resolved person.
type MeetingCreateResult struct {
	Person  *db.Person
	Meeting *db.MeetingRecord
}

// MeetingDraft returns the generated draft content and resolved metadata.
type MeetingDraft struct {
	Person   *db.Person
	Template *db.MeetingTemplate
	Date     string
	Content  string
}

// MeetingActionResult returns the created meeting-linked action.
type MeetingActionResult struct {
	Person  *db.Person
	Meeting *db.MeetingRecord
	Action  *db.ActionItem
}

// MeetingNoteLinkResult returns the linked note and meeting.
type MeetingNoteLinkResult struct {
	Meeting *db.MeetingRecord
	Note    *db.Note
}

type meetingPersonRepository interface {
	personResolverRepo
	UpdatePerson(ctx context.Context, person *db.Person, history []*db.PersonHistory) error
}

type meetingRepository interface {
	InsertMeeting(ctx context.Context, meeting *db.MeetingRecord, sections []*db.MeetingRecordSection) error
	ListMeetingsByPerson(ctx context.Context, personID string) ([]*db.MeetingRecord, error)
	GetMeeting(ctx context.Context, meetingID string) (*db.MeetingRecord, error)
	ResolveMeetingID(ctx context.Context, prefix string) (string, error)
	ListMeetingSections(ctx context.Context, meetingID string) ([]*db.MeetingRecordSection, error)
	UpdateMeetingSection(ctx context.Context, section *db.MeetingRecordSection) error
	UpdateMeetingSummary(ctx context.Context, meetingID string, summary string, updatedAt time.Time) error
	ListCarryOverActions(
		ctx context.Context,
		personID string,
		meetingID string,
		meetingDate string,
	) ([]*db.ActionItem, error)
	LinkNoteToMeeting(ctx context.Context, noteID string, meetingID string) error
	ListLinkedNotes(ctx context.Context, meetingID string) ([]*db.Note, error)
}

type meetingTemplateResolver interface {
	ResolveTemplate(ctx context.Context, personID string, overrideName string) (*db.MeetingTemplate, error)
}

type meetingActionRepository interface {
	InsertAction(ctx context.Context, action *db.ActionItem) error
}

type meetingPrepSnapshotBuilder interface {
	BuildMeetingPrepSnapshot(ctx context.Context, personRef string) (string, error)
}

type meetingNoteRepository interface {
	GetNote(ctx context.Context, noteID string) (*db.Note, error)
	ResolveNoteID(ctx context.Context, prefix string) (string, error)
}

// MeetingService validates and shapes meeting-record workflows.
type MeetingService struct {
	people    meetingPersonRepository
	meetings  meetingRepository
	templates meetingTemplateResolver
	actions   meetingActionRepository
	notes     meetingNoteRepository
	prep      meetingPrepSnapshotBuilder
	now       func() time.Time
}

// NewMeetingService creates a MeetingService backed by repository interfaces.
func NewMeetingService(
	people meetingPersonRepository,
	meetings meetingRepository,
	templates meetingTemplateResolver,
	actions meetingActionRepository,
	notes meetingNoteRepository,
) *MeetingService {
	return newMeetingServiceWithClockAndPrep(
		people,
		meetings,
		templates,
		actions,
		notes,
		nil,
		time.Now,
	)
}

// NewMeetingServiceWithPrep creates a MeetingService with prep snapshot support.
func NewMeetingServiceWithPrep(
	people meetingPersonRepository,
	meetings meetingRepository,
	templates meetingTemplateResolver,
	actions meetingActionRepository,
	notes meetingNoteRepository,
	prep meetingPrepSnapshotBuilder,
) *MeetingService {
	return newMeetingServiceWithClockAndPrep(
		people,
		meetings,
		templates,
		actions,
		notes,
		prep,
		time.Now,
	)
}

func newMeetingServiceWithClockAndPrep(
	people meetingPersonRepository,
	meetings meetingRepository,
	templates meetingTemplateResolver,
	actions meetingActionRepository,
	notes meetingNoteRepository,
	prep meetingPrepSnapshotBuilder,
	now func() time.Time,
) *MeetingService {
	return &MeetingService{
		people:    people,
		meetings:  meetings,
		templates: templates,
		actions:   actions,
		notes:     notes,
		prep:      prep,
		now:       now,
	}
}

func (s *MeetingService) GenerateDraft(
	ctx context.Context,
	input MeetingDraftInput,
) (*MeetingDraft, error) {
	person, meetingDate, template, err := s.resolveDraftComponents(ctx, input)
	if err != nil {
		return nil, err
	}
	content, err := GenerateMeetingMarkdown(person.Name, meetingDate, template)
	if err != nil {
		return nil, fmt.Errorf("generate meeting draft: %w", err)
	}
	if input.FromPrep {
		content, err = s.injectPrepSnapshot(ctx, input.PersonRef, content)
		if err != nil {
			return nil, err
		}
	}
	return &MeetingDraft{
		Person:   person,
		Template: template,
		Date:     meetingDate,
		Content:  content,
	}, nil
}

func (s *MeetingService) CreateMeeting(ctx context.Context, input CreateMeetingInput) (*MeetingCreateResult, error) {
	person, err := resolvePerson(ctx, s.people, input.PersonRef)
	if err != nil {
		return nil, err
	}
	meetingDate, err := normalizeMeetingDate(input.Date, s.now)
	if err != nil {
		return nil, err
	}
	template, err := s.templates.ResolveTemplate(ctx, person.ID, strings.TrimSpace(input.TemplateName))
	if err != nil {
		return nil, fmt.Errorf("create meeting: %w", err)
	}

	now := s.now().UTC()
	meeting := &db.MeetingRecord{
		ID:               uuid.NewString(),
		PersonID:         person.ID,
		PersonName:       person.Name,
		TemplateName:     template.Name,
		TemplateSnapshot: templateSnapshotFromTemplate(template),
		MeetingDate:      meetingDate,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	sections := buildMeetingSections(meeting.ID, meeting.TemplateSnapshot)
	if err := s.meetings.InsertMeeting(ctx, meeting, sections); err != nil {
		return nil, fmt.Errorf("create meeting: %w", err)
	}
	if err := s.updateNextMeeting(ctx, person, meetingDate, now); err != nil {
		return nil, err
	}
	return &MeetingCreateResult{Person: person, Meeting: meeting}, nil
}

func (s *MeetingService) ListMeetings(ctx context.Context, ref string) (*MeetingListView, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	meetings, err := s.ListMeetingsForPersonID(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	return &MeetingListView{Person: personRecordViewFromDB(person), Meetings: meetings}, nil
}

func (s *MeetingService) ListMeetingsForPersonID(ctx context.Context, personID string) ([]*MeetingHistoryEntry, error) {
	if strings.TrimSpace(personID) == "" {
		return nil, fmt.Errorf("person id is required")
	}
	meetings, err := s.meetings.ListMeetingsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("list meetings: %w", err)
	}
	return meetingHistoryEntriesFromDB(meetings), nil
}

func (s *MeetingService) ViewMeeting(ctx context.Context, meetingID string) (*MeetingView, error) {
	meeting, err := s.loadMeeting(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	sections, err := s.meetings.ListMeetingSections(ctx, meeting.ID)
	if err != nil {
		return nil, fmt.Errorf("view meeting: %w", err)
	}
	linkedNotes, err := s.meetings.ListLinkedNotes(ctx, meeting.ID)
	if err != nil {
		return nil, fmt.Errorf("view meeting: %w", err)
	}
	carryOverActions, err := s.meetings.ListCarryOverActions(ctx, meeting.PersonID, meeting.ID, meeting.MeetingDate)
	if err != nil {
		return nil, fmt.Errorf("view meeting: %w", err)
	}
	carryOverEntries, err := annotateActionsWithUrgency(carryOverActions, effectiveNow(s.now()))
	if err != nil {
		return nil, fmt.Errorf("view meeting: %w", err)
	}
	return &MeetingView{
		Meeting:          meetingHistoryEntryFromDB(meeting),
		Sections:         meetingSectionViewsFromDB(sections),
		LinkedNotes:      noteRecordViewsFromDB(linkedNotes),
		CarryOverActions: carryOverEntries,
	}, nil
}

func (s *MeetingService) UpdateMeetingSection(
	ctx context.Context,
	input UpdateMeetingSectionInput,
) (*MeetingSectionView, error) {
	meeting, err := s.loadMeeting(ctx, input.MeetingID)
	if err != nil {
		return nil, err
	}
	sections, err := s.meetings.ListMeetingSections(ctx, meeting.ID)
	if err != nil {
		return nil, fmt.Errorf("update meeting section: %w", err)
	}
	section, err := findMeetingSection(sections, input.Name)
	if err != nil {
		return nil, err
	}
	section.Content = strings.TrimSpace(input.Content)
	if err := s.meetings.UpdateMeetingSection(ctx, section); err != nil {
		return nil, fmt.Errorf("update meeting section: %w", err)
	}
	return meetingSectionViewFromDB(section), nil
}

func (s *MeetingService) UpdateMeetingSummary(
	ctx context.Context,
	meetingID string,
	text string,
) (*MeetingView, error) {
	meeting, err := s.loadMeeting(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	summary := strings.TrimSpace(text)
	if summary == "" {
		return nil, fmt.Errorf("summary text is required")
	}
	if err := s.meetings.UpdateMeetingSummary(ctx, meeting.ID, summary, s.now().UTC()); err != nil {
		return nil, fmt.Errorf("update meeting summary: %w", err)
	}
	return s.ViewMeeting(ctx, meeting.ID)
}

func (s *MeetingService) CreateMeetingAction(
	ctx context.Context,
	input CreateMeetingActionInput,
) (*MeetingActionResult, error) {
	meeting, err := s.loadMeeting(ctx, input.MeetingID)
	if err != nil {
		return nil, err
	}
	description, err := normalizeActionDescription(input.Description)
	if err != nil {
		return nil, err
	}
	ownerKind, ownerPerson, err := s.resolveMeetingActionOwner(ctx, input.OwnerKind, input.OwnerPersonRef)
	if err != nil {
		return nil, err
	}
	dueDate, err := normalizeActionDueDate(input.DueDate)
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	action := &db.ActionItem{
		ID:          uuid.NewString(),
		PersonID:    meeting.PersonID,
		PersonName:  meeting.PersonName,
		Description: description,
		OwnerKind:   ownerKind,
		Status:      "open",
		DueDate:     dueDate,
		SourceType:  "meeting",
		SourceID:    meeting.ID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if ownerPerson != nil {
		action.OwnerPersonID = ownerPerson.ID
		action.OwnerPersonName = ownerPerson.Name
	}
	if err := s.actions.InsertAction(ctx, action); err != nil {
		return nil, fmt.Errorf("create meeting action: %w", err)
	}
	return &MeetingActionResult{
		Person:  &db.Person{ID: meeting.PersonID, Name: meeting.PersonName},
		Meeting: meeting,
		Action:  action,
	}, nil
}

func (s *MeetingService) LinkNote(
	ctx context.Context,
	meetingID string,
	noteID string,
) (*MeetingNoteLinkResult, error) {
	meeting, err := s.loadMeeting(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	resolvedNoteID, err := resolveMeetingNoteID(ctx, s.notes, noteID)
	if err != nil {
		return nil, err
	}
	note, err := s.notes.GetNote(ctx, resolvedNoteID)
	if err != nil {
		return nil, fmt.Errorf("link note: %w", err)
	}
	if note == nil {
		return nil, fmt.Errorf("note %q was not found", strings.TrimSpace(noteID))
	}
	if err := s.meetings.LinkNoteToMeeting(ctx, note.ID, meeting.ID); err != nil {
		return nil, fmt.Errorf("link note: %w", err)
	}
	return &MeetingNoteLinkResult{Meeting: meeting, Note: note}, nil
}

func (s *MeetingService) loadMeeting(ctx context.Context, meetingID string) (*db.MeetingRecord, error) {
	trimmedID := strings.TrimSpace(meetingID)
	if trimmedID == "" {
		return nil, fmt.Errorf("meeting id is required")
	}
	if len(trimmedID) < 36 {
		resolvedID, err := s.meetings.ResolveMeetingID(ctx, trimmedID)
		if err != nil {
			return nil, err
		}
		trimmedID = resolvedID
	}
	meeting, err := s.meetings.GetMeeting(ctx, trimmedID)
	if err != nil {
		return nil, fmt.Errorf("load meeting: %w", err)
	}
	if meeting == nil {
		return nil, fmt.Errorf("meeting %q was not found", strings.TrimSpace(meetingID))
	}
	return meeting, nil
}

func (s *MeetingService) updateNextMeeting(
	ctx context.Context,
	person *db.Person,
	meetingDate string,
	now time.Time,
) error {
	if person.MeetingCadenceDays == nil || *person.MeetingCadenceDays <= 0 {
		return nil
	}
	date, err := time.Parse(goalDateLayout, meetingDate)
	if err != nil {
		return fmt.Errorf("update next meeting: %w", err)
	}
	nextMeeting := date.AddDate(0, 0, *person.MeetingCadenceDays)
	updatedPerson := *person
	updatedPerson.NextMeetingAt = &nextMeeting
	updatedPerson.UpdatedAt = now
	if err := s.people.UpdatePerson(ctx, &updatedPerson, nil); err != nil {
		return fmt.Errorf("update next meeting: %w", err)
	}
	return nil
}

func (s *MeetingService) resolveMeetingActionOwner(
	ctx context.Context,
	ownerKind string,
	ownerPersonRef string,
) (string, *db.Person, error) {
	normalized, err := normalizeActionOwnerKind(ownerKind)
	if err != nil {
		return "", nil, err
	}
	ownerRef := strings.TrimSpace(ownerPersonRef)
	switch normalized {
	case "manager", "self":
		if ownerRef != "" {
			return "", nil, fmt.Errorf("owner person is not allowed for owner kind %q", normalized)
		}
		return normalized, nil, nil
	case "report":
		if ownerRef == "" {
			return "", nil, fmt.Errorf("owner person is required for owner kind %q", normalized)
		}
	case "other":
		if ownerRef == "" {
			return normalized, nil, nil
		}
	}
	person, err := resolvePerson(ctx, s.people, ownerRef)
	if err != nil {
		return "", nil, err
	}
	return normalized, person, nil
}

func normalizeMeetingDate(raw string, now func() time.Time) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return now().UTC().Format(goalDateLayout), nil
	}
	parsed, err := time.Parse(goalDateLayout, trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid meeting date %q: use YYYY-MM-DD format", raw)
	}
	return parsed.Format(goalDateLayout), nil
}

func (s *MeetingService) resolveDraftComponents(
	ctx context.Context,
	input MeetingDraftInput,
) (*db.Person, string, *db.MeetingTemplate, error) {
	person, err := resolvePerson(ctx, s.people, input.PersonRef)
	if err != nil {
		return nil, "", nil, err
	}
	meetingDate, err := normalizeMeetingDate(input.Date, s.now)
	if err != nil {
		return nil, "", nil, err
	}
	template, err := s.templates.ResolveTemplate(ctx, person.ID, strings.TrimSpace(input.TemplateName))
	if err != nil {
		return nil, "", nil, fmt.Errorf("generate meeting draft: %w", err)
	}
	return person, meetingDate, template, nil
}

func (s *MeetingService) injectPrepSnapshot(
	ctx context.Context,
	personRef string,
	content string,
) (string, error) {
	if s.prep == nil {
		return "", fmt.Errorf("generate meeting draft: prep snapshot is not configured")
	}
	snapshot, err := s.prep.BuildMeetingPrepSnapshot(ctx, personRef)
	if err != nil {
		return "", fmt.Errorf("generate meeting draft: %w", err)
	}
	return insertMeetingPrepSnapshot(content, snapshot), nil
}

func insertMeetingPrepSnapshot(content string, snapshot string) string {
	trimmed := strings.TrimSpace(snapshot)
	if trimmed == "" {
		return content
	}
	marker := "\n---\n"
	index := strings.Index(content, marker)
	if index < 0 {
		return trimmed + "\n\n" + strings.TrimLeft(content, "\n")
	}
	start := index + len(marker)
	remainder := strings.TrimLeft(content[start:], "\n")
	return content[:start] + "\n" + trimmed + "\n\n" + remainder
}

func formatMeetingPrepSnapshot(summary *PrepSummary) string {
	lines := []string{
		"Prep Snapshot for " + summary.Person.Name,
		"Draft-only context. Copy anything useful into the meeting sections below.",
		"",
		"Relationship: " + displayPrepRelationship(summary.Relationship),
	}
	for _, section := range summary.Sections {
		lines = append(lines, "")
		lines = append(lines, prepSnapshotSectionLines(section, summary)...)
	}
	return quotePrepSnapshotLines(lines)
}

func prepSnapshotSectionLines(section PrepSection, summary *PrepSummary) []string {
	switch section {
	case PrepSectionPersonalContext:
		return prepSnapshotPersonalContextLines(summary)
	case PrepSectionTopics:
		return prepSnapshotTopicLines(summary)
	case PrepSectionLastMeeting:
		return prepSnapshotLastMeetingLines(summary)
	case PrepSectionCommitments:
		return prepSnapshotActionLines("Commitments", summary.Commitments)
	case PrepSectionGoals:
		return prepSnapshotGoalLines("Goals", summary.Goals)
	case PrepSectionMyGoals:
		return prepSnapshotGoalLines("My Goals", summary.MyGoals)
	case PrepSectionGrowth:
		return prepSnapshotGrowthLines(summary)
	case PrepSectionOnboarding:
		return prepSnapshotOnboardingLines(summary.Onboarding)
	case PrepSectionActions:
		return prepSnapshotActionLines("Open Actions", summary.Actions)
	case PrepSectionInitiatives:
		return prepSnapshotInitiativeLines(summary)
	case PrepSectionMyNotes:
		return prepSnapshotNoteLines("My Recent Notes", summary.MyRecentNotes)
	case PrepSectionRecentNotes:
		return prepSnapshotNoteLines("Recent Notes", summary.RecentNotes)
	case PrepSectionNoteGap:
		return prepSnapshotNoteGapLines(summary)
	default:
		return nil
	}
}

func prepSnapshotPersonalContextLines(summary *PrepSummary) []string {
	if summary.BirthdayReminder == nil {
		return []string{"Personal Context:", "- None."}
	}
	return []string{
		"Personal Context:",
		fmt.Sprintf(
			"- Birthday reminder: %s's birthday is in %d days (%02d-%02d)",
			summary.Person.Name,
			summary.BirthdayReminder.DaysUntil,
			summary.BirthdayReminder.Month,
			summary.BirthdayReminder.Day,
		),
	}
}

func prepSnapshotTopicLines(summary *PrepSummary) []string {
	lines := []string{"Topics to Raise:"}
	if len(summary.Topics) == 0 {
		return append(lines, "- None.")
	}
	for _, topic := range summary.Topics {
		lines = append(lines, "- "+singleLine(topic.Content))
	}
	return lines
}

func prepSnapshotLastMeetingLines(summary *PrepSummary) []string {
	lines := []string{"Last Meeting:"}
	if summary.LastMeeting == nil {
		return append(lines, "- No previous meetings.")
	}
	lines = append(lines, "- Date: "+summary.LastMeeting.Date)
	if strings.TrimSpace(summary.LastMeeting.Summary) == "" {
		return append(lines, "- Summary: No summary recorded.")
	}
	return append(lines, "- Summary: "+singleLine(summary.LastMeeting.Summary))
}

func prepSnapshotGoalLines(label string, goals []GoalEntry) []string {
	lines := []string{label + ":"}
	if len(goals) == 0 {
		return append(lines, "- None.")
	}
	for _, goal := range goals {
		line := "- " + singleLine(goal.Goal.Title)
		if goal.Goal.DueDate != "" {
			line += " (due " + goal.Goal.DueDate + ")"
		}
		lines = append(lines, line)
	}
	return lines
}

func prepSnapshotActionLines(label string, actions []ActionEntry) []string {
	lines := []string{label + ":"}
	if len(actions) == 0 {
		return append(lines, "- None.")
	}
	for _, action := range actions {
		line := "- " + singleLine(action.Action.Description)
		if action.Action.DueDate != "" {
			line += " (due " + action.Action.DueDate + ")"
		}
		lines = append(lines, line)
	}
	return lines
}

func prepSnapshotGrowthLines(summary *PrepSummary) []string {
	lines := []string{"Growth:"}
	if summary.Growth == nil || len(summary.Growth.Latest) == 0 {
		return append(lines, "- None.")
	}
	for _, assessment := range summary.Growth.Latest {
		line := fmt.Sprintf("- %s rated %d", assessment.DimensionID, assessment.Rating)
		if note := singleLine(assessment.Note); note != "" {
			line += ": " + note
		}
		lines = append(lines, line)
	}
	return lines
}

func prepSnapshotOnboardingLines(summary *PrepOnboardingSummary) []string {
	lines := []string{"Onboarding:"}
	if summary == nil {
		return append(lines, "- None.")
	}
	lines = append(lines, "- Template: "+summary.TemplateName)
	lines = append(
		lines,
		fmt.Sprintf(
			"- Progress: %d/%d completed",
			summary.CompletedMilestones,
			summary.CompletedMilestones+summary.PendingMilestones,
		),
	)
	lines = append(lines, prepSnapshotMilestoneLines("Overdue", summary.Overdue)...)
	lines = append(lines, prepSnapshotMilestoneLines("Current", summary.Current)...)
	return append(lines, prepSnapshotMilestoneLines("Upcoming", summary.Upcoming)...)
}

func prepSnapshotMilestoneLines(label string, milestones []*OnboardingMilestoneView) []string {
	lines := make([]string, 0, len(milestones))
	for _, milestone := range milestones {
		lines = append(
			lines,
			fmt.Sprintf("- %s: %s (due %s)", label, singleLine(milestone.Title), milestone.ExpectedDate),
		)
	}
	return lines
}

func prepSnapshotInitiativeLines(summary *PrepSummary) []string {
	lines := []string{"Active Initiatives:"}
	if len(summary.Initiatives) == 0 {
		return append(lines, "- None.")
	}
	for _, initiative := range summary.Initiatives {
		lines = append(lines, "- "+singleLine(initiative.Title))
	}
	return lines
}

func prepSnapshotNoteLines(label string, notes []*NoteRecordView) []string {
	lines := []string{label + ":"}
	if len(notes) == 0 {
		return append(lines, "- None.")
	}
	for _, note := range notes {
		lines = append(lines, "- "+singleLine(note.Content))
	}
	return lines
}

func prepSnapshotNoteGapLines(summary *PrepSummary) []string {
	lines := []string{"Note Gap:"}
	if summary.NoteGap == nil {
		return append(lines, "- None.")
	}
	if !summary.NoteGap.HasNotes {
		return append(lines, "- No notes recorded yet.")
	}
	return append(lines, fmt.Sprintf("- No notes recorded in %d days.", summary.NoteGap.DaysSinceLastNote))
}

func quotePrepSnapshotLines(lines []string) string {
	quoted := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			quoted = append(quoted, ">")
			continue
		}
		quoted = append(quoted, "> "+line)
	}
	return strings.Join(quoted, "\n")
}

func singleLine(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func templateSnapshotFromTemplate(template *db.MeetingTemplate) []db.MeetingTemplateSnapshotSection {
	snapshot := make([]db.MeetingTemplateSnapshotSection, 0, len(template.Sections))
	for _, section := range template.Sections {
		snapshot = append(snapshot, db.MeetingTemplateSnapshotSection{
			Name:        section.Name,
			Description: section.Description,
			SortOrder:   section.SortOrder,
		})
	}
	slices.SortFunc(snapshot, func(left, right db.MeetingTemplateSnapshotSection) int {
		if left.SortOrder != right.SortOrder {
			return left.SortOrder - right.SortOrder
		}
		return strings.Compare(left.Name, right.Name)
	})
	return snapshot
}

func buildMeetingSections(meetingID string, snapshot []db.MeetingTemplateSnapshotSection) []*db.MeetingRecordSection {
	sections := make([]*db.MeetingRecordSection, 0, len(snapshot))
	for _, section := range snapshot {
		sections = append(sections, &db.MeetingRecordSection{
			ID:          uuid.NewString(),
			MeetingID:   meetingID,
			SectionName: section.Name,
			SortOrder:   section.SortOrder,
		})
	}
	return sections
}

func findMeetingSection(
	sections []*db.MeetingRecordSection,
	name string,
) (*db.MeetingRecordSection, error) {
	query := strings.TrimSpace(name)
	for _, section := range sections {
		if strings.EqualFold(section.SectionName, query) {
			return section, nil
		}
	}
	return nil, fmt.Errorf("section %q was not found. Valid sections: %s", query, meetingSectionList(sections))
}

func meetingSectionList(sections []*db.MeetingRecordSection) string {
	names := make([]string, 0, len(sections))
	for _, section := range sections {
		names = append(names, section.SectionName)
	}
	return strings.Join(names, ", ")
}

func resolveMeetingNoteID(ctx context.Context, notes meetingNoteRepository, noteID string) (string, error) {
	trimmedID := strings.TrimSpace(noteID)
	if trimmedID == "" {
		return "", fmt.Errorf("note id is required")
	}
	if len(trimmedID) < 36 {
		resolvedID, err := notes.ResolveNoteID(ctx, trimmedID)
		if err != nil {
			return "", fmt.Errorf("link note: %w", err)
		}
		return resolvedID, nil
	}
	return trimmedID, nil
}
