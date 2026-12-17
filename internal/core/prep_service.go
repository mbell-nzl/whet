package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type (
	prepGoalRepository interface {
		ListGoalsByPerson(ctx context.Context, personID string) ([]*db.Goal, error)
	}
	prepActionRepository interface {
		ListOpenActionsByPerson(ctx context.Context, personID string) ([]*db.ActionItem, error)
	}
	prepInitiativeRepository interface {
		ListInitiativesForPerson(ctx context.Context, personID string) ([]*db.Initiative, error)
	}
	prepGrowthRepository interface {
		GetGrowthProfile(ctx context.Context, personID string) (*GrowthProfileView, error)
	}
	prepNoteRepository interface {
		ListNotesByPerson(ctx context.Context, personID string) ([]*db.Note, error)
	}
	prepMeetingRepository interface {
		ListMeetingsByPerson(ctx context.Context, personID string) ([]*db.MeetingRecord, error)
	}
	prepAgendaRepository interface {
		ListOpenAndDeferredAgendaItems(ctx context.Context, personID string) ([]*db.AgendaItem, error)
	}
	prepContextRepository interface {
		ListContextValues(ctx context.Context, personID string) ([]*db.PersonalContextEntry, error)
		GetBirthday(ctx context.Context, personID string) (*db.Birthday, error)
	}
)

// PrepService assembles a relationship-aware meeting-prep summary.
type PrepService struct {
	people      personResolverRepo
	goals       prepGoalRepository
	actions     prepActionRepository
	initiatives prepInitiativeRepository
	growth      prepGrowthRepository
	notes       prepNoteRepository
	meetings    prepMeetingRepository
	agenda      prepAgendaRepository
	context     prepContextRepository
	onboarding  onboardingTemplateRepository
	now         func() time.Time
}

// NewPrepService creates a PrepService backed by repository interfaces.
func NewPrepService(
	people personResolverRepo,
	goals prepGoalRepository,
	actions prepActionRepository,
	initiatives prepInitiativeRepository,
	growth prepGrowthRepository,
	notes prepNoteRepository,
	meetings prepMeetingRepository,
	agenda prepAgendaRepository,
	context prepContextRepository,
) *PrepService {
	return NewPrepServiceWithOnboarding(
		people,
		goals,
		actions,
		initiatives,
		growth,
		notes,
		meetings,
		agenda,
		context,
		nil,
	)
}

// NewPrepServiceWithOnboarding creates a PrepService with onboarding support.
func NewPrepServiceWithOnboarding(
	people personResolverRepo,
	goals prepGoalRepository,
	actions prepActionRepository,
	initiatives prepInitiativeRepository,
	growth prepGrowthRepository,
	notes prepNoteRepository,
	meetings prepMeetingRepository,
	agenda prepAgendaRepository,
	context prepContextRepository,
	onboarding db.OnboardingRepository,
) *PrepService {
	return newPrepServiceWithClockAndOnboarding(
		people,
		goals,
		actions,
		initiatives,
		growth,
		notes,
		meetings,
		agenda,
		context,
		onboarding,
		time.Now,
	)
}

func newPrepServiceWithClock(
	people personResolverRepo,
	goals prepGoalRepository,
	actions prepActionRepository,
	initiatives prepInitiativeRepository,
	growth prepGrowthRepository,
	notes prepNoteRepository,
	meetings prepMeetingRepository,
	agenda prepAgendaRepository,
	context prepContextRepository,
	now func() time.Time,
) *PrepService {
	return newPrepServiceWithClockAndOnboarding(
		people,
		goals,
		actions,
		initiatives,
		growth,
		notes,
		meetings,
		agenda,
		context,
		nil,
		now,
	)
}

func newPrepServiceWithClockAndOnboarding(
	people personResolverRepo,
	goals prepGoalRepository,
	actions prepActionRepository,
	initiatives prepInitiativeRepository,
	growth prepGrowthRepository,
	notes prepNoteRepository,
	meetings prepMeetingRepository,
	agenda prepAgendaRepository,
	context prepContextRepository,
	onboarding onboardingTemplateRepository,
	now func() time.Time,
) *PrepService {
	return &PrepService{
		people:      people,
		goals:       goals,
		actions:     actions,
		initiatives: initiatives,
		growth:      growth,
		notes:       notes,
		meetings:    meetings,
		agenda:      agenda,
		context:     context,
		onboarding:  onboarding,
		now:         now,
	}
}

// PrepPerson resolves a person reference and assembles a report-prep summary.
func (s *PrepService) PrepPerson(ctx context.Context, personRef string) (*PrepSummary, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}

	now := effectiveNow(s.now())
	switch person.Relationship {
	case "report":
		return s.buildReportPrepSummary(ctx, person, now)
	case "manager", "skip_level":
		return s.buildManagerPrepSummary(ctx, person, now)
	case "peer":
		return s.buildPeerPrepSummary(ctx, person, now)
	case "self":
		return s.buildSelfPrepSummary(ctx, person, now)
	default:
		return nil, fmt.Errorf(
			"prep for %s relationships is not available yet",
			displayPrepRelationship(person.Relationship),
		)
	}
}

func (s *PrepService) buildSelfPrepSummary(
	ctx context.Context,
	person *db.Person,
	now time.Time,
) (*PrepSummary, error) {
	goals, err := s.loadPrepGoals(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	actions, err := s.loadPrepActions(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	recentNotesSince, recentNotes, err := s.loadRecentNotesOnly(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	growth, includeGrowth, err := s.loadRecordedGrowthProfile(ctx, person.ID)
	if err != nil {
		return nil, err
	}

	return &PrepSummary{
		Person:           personRecordViewFromDB(person),
		Relationship:     person.Relationship,
		Sections:         selfPrepSections(includeGrowth),
		Goals:            goals,
		Growth:           growth,
		Actions:          actions,
		RecentNotes:      recentNotes,
		RecentNotesSince: recentNotesSince,
	}, nil
}

func (s *PrepService) loadPrepGoals(ctx context.Context, personID string, now time.Time) ([]GoalEntry, error) {
	goals, err := s.goals.ListGoalsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: list goals: %w", err)
	}
	entries, err := annotateGoalsWithDueState(filterActiveGoals(goals), now)
	if err != nil {
		return nil, fmt.Errorf("prep person: list goals: %w", err)
	}
	return entries, nil
}

func (s *PrepService) loadPrepActions(ctx context.Context, personID string, now time.Time) ([]ActionEntry, error) {
	actions, err := s.actions.ListOpenActionsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: list actions: %w", err)
	}
	entries, err := annotateActionsWithUrgency(actions, now)
	if err != nil {
		return nil, fmt.Errorf("prep person: list actions: %w", err)
	}
	return entries, nil
}

func (s *PrepService) loadActiveInitiatives(ctx context.Context, personID string) ([]*InitiativeRecordView, error) {
	initiatives, err := s.initiatives.ListInitiativesForPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: list initiatives: %w", err)
	}
	return initiativeRecordViewsFromDB(filterActiveInitiatives(initiatives)), nil
}

func (s *PrepService) loadGrowthProfile(ctx context.Context, personID string) (*GrowthProfileView, error) {
	profile, err := s.growth.GetGrowthProfile(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: load growth profile: %w", err)
	}
	if profile == nil {
		return &GrowthProfileView{PersonID: personID}, nil
	}
	return profile, nil
}

func (s *PrepService) loadRecordedGrowthProfile(
	ctx context.Context,
	personID string,
) (*GrowthProfileView, bool, error) {
	profile, err := s.loadGrowthProfile(ctx, personID)
	if err != nil {
		return nil, false, err
	}
	if profile == nil || len(profile.Latest) == 0 {
		return nil, false, nil
	}
	return profile, true, nil
}

func (s *PrepService) loadPrepNotesAndMeetings(
	ctx context.Context,
	personID string,
	now time.Time,
) (time.Time, []*NoteRecordView, *PrepMeetingSummary, *PrepNoteGap, error) {
	meetings, err := s.meetings.ListMeetingsByPerson(ctx, personID)
	if err != nil {
		return time.Time{}, nil, nil, nil, fmt.Errorf("prep person: list meetings: %w", err)
	}
	notes, err := s.notes.ListNotesByPerson(ctx, personID)
	if err != nil {
		return time.Time{}, nil, nil, nil, fmt.Errorf("prep person: list notes: %w", err)
	}
	recentNotesSince, recentNotes, lastMeeting, err := buildRecentNotesAndMeetingSummary(notes, meetings, now)
	if err != nil {
		return time.Time{}, nil, nil, nil, err
	}
	return recentNotesSince, noteRecordViewsFromDB(recentNotes), lastMeeting, buildNoteGap(notes, now), nil
}

func (s *PrepService) loadRecentNotesOnly(
	ctx context.Context,
	personID string,
	now time.Time,
) (time.Time, []*NoteRecordView, error) {
	notes, err := s.notes.ListNotesByPerson(ctx, personID)
	if err != nil {
		return time.Time{}, nil, fmt.Errorf("prep person: list notes: %w", err)
	}
	recentNotesSince, recentNotes, _, err := buildRecentNotesAndMeetingSummary(notes, nil, now)
	if err != nil {
		return time.Time{}, nil, err
	}
	return recentNotesSince, noteRecordViewsFromDB(recentNotes), nil
}

func (s *PrepService) loadPrepTopics(ctx context.Context, personID string) ([]*AgendaItemView, error) {
	topics, err := s.agenda.ListOpenAndDeferredAgendaItems(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: list agenda items: %w", err)
	}
	return agendaItemViewsFromDB(topics), nil
}

func (s *PrepService) loadBirthdayReminder(
	ctx context.Context,
	personID string,
	now time.Time,
) (*BirthdayReminder, error) {
	birthday, err := s.context.GetBirthday(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: load birthday: %w", err)
	}
	return buildBirthdayReminder(birthday, now), nil
}

func (s *PrepService) loadPersonalContextProfile(
	ctx context.Context,
	personID string,
) (*PersonalContextProfile, error) {
	entries, err := s.context.ListContextValues(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: list context values: %w", err)
	}
	birthday, err := s.context.GetBirthday(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("prep person: load birthday: %w", err)
	}
	profile := groupContextValues(entries, birthday)
	if profile.IsEmpty() {
		return nil, nil
	}
	return profile, nil
}

func filterActiveGoals(goals []*db.Goal) []*db.Goal {
	filtered := make([]*db.Goal, 0, len(goals))
	for _, goal := range goals {
		if goal.Status == "open" || goal.Status == "in_progress" {
			filtered = append(filtered, goal)
		}
	}
	return filtered
}

func filterActiveInitiatives(initiatives []*db.Initiative) []*db.Initiative {
	filtered := make([]*db.Initiative, 0, len(initiatives))
	for _, initiative := range initiatives {
		if initiative.Status == "active" {
			filtered = append(filtered, initiative)
		}
	}
	return filtered
}

func buildRecentNotesAndMeetingSummary(
	notes []*db.Note,
	meetings []*db.MeetingRecord,
	now time.Time,
) (time.Time, []*db.Note, *PrepMeetingSummary, error) {
	windowStart := startOfDay(now).AddDate(0, 0, -14)
	var summary *PrepMeetingSummary
	if len(meetings) > 0 {
		lastMeeting := meetings[0]
		meetingDate, err := time.Parse(goalDateLayout, lastMeeting.MeetingDate)
		if err != nil {
			return time.Time{}, nil, nil, fmt.Errorf("prep person: parse meeting date: %w", err)
		}
		windowStart = startOfDay(meetingDate)
		summary = &PrepMeetingSummary{
			Date:    lastMeeting.MeetingDate,
			Summary: strings.TrimSpace(lastMeeting.Summary),
		}
	}

	recentNotes := make([]*db.Note, 0)
	for _, note := range notes {
		if !note.CreatedAt.Before(windowStart) {
			recentNotes = append(recentNotes, note)
		}
	}
	return windowStart, recentNotes, summary, nil
}

func buildBirthdayReminder(birthday *db.Birthday, now time.Time) *BirthdayReminder {
	if birthday == nil {
		return nil
	}
	today := startOfDay(now)
	nextBirthday := time.Date(today.Year(), time.Month(birthday.Month), birthday.Day, 0, 0, 0, 0, time.UTC)
	if nextBirthday.Before(today) {
		nextBirthday = nextBirthday.AddDate(1, 0, 0)
	}
	daysUntil := int(nextBirthday.Sub(today).Hours() / 24)
	if daysUntil > 7 {
		return nil
	}
	return &BirthdayReminder{
		Month:     birthday.Month,
		Day:       birthday.Day,
		DaysUntil: daysUntil,
	}
}

func buildNoteGap(notes []*db.Note, now time.Time) *PrepNoteGap {
	if len(notes) == 0 {
		return &PrepNoteGap{}
	}
	days := int(startOfDay(now).Sub(startOfDay(notes[0].CreatedAt)).Hours() / 24)
	if days > 30 {
		return &PrepNoteGap{
			HasNotes:          true,
			DaysSinceLastNote: days,
		}
	}
	return nil
}

func selfPrepSections(includeGrowth bool) []PrepSection {
	sections := []PrepSection{
		PrepSectionGoals,
		PrepSectionActions,
	}
	if includeGrowth {
		sections = append(sections, PrepSectionGrowth)
	}
	return append(sections, PrepSectionRecentNotes)
}

func filterCommitmentActions(actions []ActionEntry, selfID string) []ActionEntry {
	filtered := make([]ActionEntry, 0, len(actions))
	for _, action := range actions {
		if action.Action.OwnerKind == "self" || action.Action.OwnerPersonID == selfID {
			filtered = append(filtered, action)
		}
	}
	return filtered
}

func (s *PrepService) loadSelfPerson(ctx context.Context) (*db.Person, error) {
	self, err := s.people.GetPersonByRelationship(ctx, "self")
	if err != nil {
		return nil, fmt.Errorf("prep person: load self: %w", err)
	}
	if self == nil {
		return nil, fmt.Errorf("prep person: self record not found")
	}
	return self, nil
}

// BuildMeetingPrepSnapshot renders a parse-safe prep snapshot for meeting drafts.
func (s *PrepService) BuildMeetingPrepSnapshot(ctx context.Context, personRef string) (string, error) {
	summary, err := s.PrepPerson(ctx, personRef)
	if err != nil {
		return "", fmt.Errorf("build meeting prep snapshot: %w", err)
	}
	return formatMeetingPrepSnapshot(summary), nil
}

func displayPrepRelationship(relationship string) string {
	return strings.ReplaceAll(relationship, "_", "-")
}
