package core

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type (
	statusGoalRepository interface {
		ListGoalsByPerson(ctx context.Context, personID string) ([]*db.Goal, error)
	}
	statusActionRepository interface {
		ListOpenActions(ctx context.Context) ([]*db.ActionItem, error)
	}
	statusNoteRepository interface {
		ListNotesByPerson(ctx context.Context, personID string) ([]*db.Note, error)
	}
	statusContextRepository interface {
		GetBirthday(ctx context.Context, personID string) (*db.Birthday, error)
	}
)

// StatusService assembles the cross-person dashboard used by `whet status`.
type StatusService struct {
	people     personResolverRepo
	goals      statusGoalRepository
	actions    statusActionRepository
	notes      statusNoteRepository
	context    statusContextRepository
	onboarding onboardingTemplateRepository
	now        func() time.Time
}

// NewStatusService creates a StatusService backed by repository interfaces.
func NewStatusService(
	people personResolverRepo,
	goals statusGoalRepository,
	actions statusActionRepository,
	notes statusNoteRepository,
	context statusContextRepository,
) *StatusService {
	return NewStatusServiceWithOnboarding(people, goals, actions, notes, context, nil)
}

// NewStatusServiceWithOnboarding creates a StatusService with onboarding support.
func NewStatusServiceWithOnboarding(
	people personResolverRepo,
	goals statusGoalRepository,
	actions statusActionRepository,
	notes statusNoteRepository,
	context statusContextRepository,
	onboarding db.OnboardingRepository,
) *StatusService {
	return newStatusServiceWithClockAndOnboarding(people, goals, actions, notes, context, onboarding, time.Now)
}

func newStatusServiceWithClock(
	people personResolverRepo,
	goals statusGoalRepository,
	actions statusActionRepository,
	notes statusNoteRepository,
	context statusContextRepository,
	now func() time.Time,
) *StatusService {
	return newStatusServiceWithClockAndOnboarding(people, goals, actions, notes, context, nil, now)
}

func newStatusServiceWithClockAndOnboarding(
	people personResolverRepo,
	goals statusGoalRepository,
	actions statusActionRepository,
	notes statusNoteRepository,
	context statusContextRepository,
	onboarding onboardingTemplateRepository,
	now func() time.Time,
) *StatusService {
	return &StatusService{
		people:     people,
		goals:      goals,
		actions:    actions,
		notes:      notes,
		context:    context,
		onboarding: onboarding,
		now:        now,
	}
}

func (s *StatusService) loadPeople(ctx context.Context) (*db.Person, []*db.Person, error) {
	self, err := s.people.GetPersonByRelationship(ctx, "self")
	if err != nil {
		return nil, nil, fmt.Errorf("status: load self: %w", err)
	}
	if self == nil {
		return nil, nil, fmt.Errorf("status: self record not found")
	}
	persons, err := s.people.ListPersons(ctx, false)
	if err != nil {
		return nil, nil, fmt.Errorf("status: list persons: %w", err)
	}
	return self, persons, nil
}

func (s *StatusService) loadActionEntriesByPerson(
	ctx context.Context,
	now time.Time,
) (map[string][]ActionEntry, error) {
	actions, err := s.actions.ListOpenActions(ctx)
	if err != nil {
		return nil, fmt.Errorf("status: list open actions: %w", err)
	}
	entries, err := annotateActionsWithUrgency(actions, now)
	if err != nil {
		return nil, fmt.Errorf("status: list open actions: %w", err)
	}
	byPerson := make(map[string][]ActionEntry)
	for _, entry := range entries {
		byPerson[entry.Action.PersonID] = append(byPerson[entry.Action.PersonID], entry)
	}
	return byPerson, nil
}

func (s *StatusService) buildSelfSummary(
	ctx context.Context,
	self *db.Person,
	actions []ActionEntry,
	now time.Time,
) (*StatusSelfSummary, error) {
	goals, err := s.loadGoalEntries(ctx, self.ID, now)
	if err != nil {
		return nil, err
	}
	return &StatusSelfSummary{
		Person:         personRecordViewFromDB(self),
		Goals:          goals,
		OverdueActions: filterActionsByUrgency(actions, ActionUrgencyOverdue),
		Urgency:        classifySelfUrgency(goals, actions),
	}, nil
}

func (s *StatusService) loadGoalEntries(ctx context.Context, personID string, now time.Time) ([]GoalEntry, error) {
	goals, err := s.goals.ListGoalsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("status: list goals: %w", err)
	}
	entries, err := annotateGoalsWithDueState(filterActiveGoals(goals), now)
	if err != nil {
		return nil, fmt.Errorf("status: list goals: %w", err)
	}
	return entries, nil
}

func (s *StatusService) loadNotes(ctx context.Context, personID string) ([]*db.Note, error) {
	notes, err := s.notes.ListNotesByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("status: list notes: %w", err)
	}
	return notes, nil
}

func (s *StatusService) loadStatusBirthdayReminder(
	ctx context.Context,
	personID string,
	now time.Time,
) (*BirthdayReminder, error) {
	birthday, err := s.context.GetBirthday(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("status: load birthday: %w", err)
	}
	return buildStatusBirthdayReminder(birthday, now), nil
}

func buildRelationshipGroups(people []StatusPersonSummary) []StatusRelationshipGroup {
	order := []string{"report", "manager", "skip_level", "peer"}
	groups := make([]StatusRelationshipGroup, 0, len(order))
	for _, relationship := range order {
		group := StatusRelationshipGroup{Relationship: relationship}
		for _, person := range people {
			if person.Relationship == relationship {
				group.People = append(group.People, person)
			}
		}
		if len(group.People) == 0 {
			continue
		}
		slices.SortFunc(group.People, compareStatusPersonSummaries)
		groups = append(groups, group)
	}
	return groups
}

func buildUrgencyGroups(people []StatusPersonSummary) []StatusUrgencyGroup {
	order := []StatusUrgency{
		StatusUrgencyNeedsAttention,
		StatusUrgencyUpcoming,
		StatusUrgencyOnTrack,
		StatusUrgencyNotScheduled,
	}
	groups := make([]StatusUrgencyGroup, 0, len(order))
	for _, bucket := range order {
		group := StatusUrgencyGroup{Bucket: bucket}
		for _, person := range people {
			if person.Urgency == bucket {
				group.People = append(group.People, person)
			}
		}
		if len(group.People) == 0 {
			continue
		}
		slices.SortFunc(group.People, compareStatusPersonSummaries)
		groups = append(groups, group)
	}
	return groups
}

func classifySelfUrgency(goals []GoalEntry, actions []ActionEntry) StatusUrgency {
	if countGoalsByState(goals, DueStateOverdue) > 0 || countActionsByUrgency(actions, ActionUrgencyOverdue) > 0 {
		return StatusUrgencyNeedsAttention
	}
	if countGoalsByState(goals, DueStateApproachingDue) > 0 || countActionsByUrgency(actions, ActionUrgencyDueSoon) > 0 {
		return StatusUrgencyUpcoming
	}
	return StatusUrgencyOnTrack
}

func classifyStatusUrgency(summary StatusPersonSummary) StatusUrgency {
	if hasStatusAttentionFlag(summary) {
		return StatusUrgencyNeedsAttention
	}
	if hasStatusUpcomingFlag(summary) {
		return StatusUrgencyUpcoming
	}
	if summary.Person.NextMeetingAt == nil {
		return StatusUrgencyNotScheduled
	}
	return StatusUrgencyOnTrack
}

func hasStatusAttentionFlag(summary StatusPersonSummary) bool {
	return summary.OverdueNextMeeting ||
		summary.OverdueOnboardingMilestones > 0 ||
		summary.OverdueGoals > 0 ||
		summary.OverdueActions > 0 ||
		summary.OverdueCommitments > 0 ||
		summary.BirthdayReminder != nil ||
		summary.NoteGap != nil
}

func hasStatusUpcomingFlag(summary StatusPersonSummary) bool {
	return summary.ApproachingGoals > 0 ||
		summary.ApproachingActions > 0 ||
		summary.ApproachingCommitments > 0 ||
		summary.Person.NextMeetingAt != nil
}

func countGoalsByState(goals []GoalEntry, state DueState) int {
	count := 0
	for _, goal := range goals {
		if goal.DueState == state {
			count++
		}
	}
	return count
}

func countActionsByUrgency(actions []ActionEntry, urgency ActionUrgency) int {
	count := 0
	for _, action := range actions {
		if action.Urgency == urgency {
			count++
		}
	}
	return count
}

func filterActionsByUrgency(actions []ActionEntry, urgency ActionUrgency) []ActionEntry {
	filtered := make([]ActionEntry, 0, len(actions))
	for _, action := range actions {
		if action.Urgency == urgency {
			filtered = append(filtered, action)
		}
	}
	return filtered
}

func buildStatusBirthdayReminder(birthday *db.Birthday, now time.Time) *BirthdayReminder {
	if birthday == nil {
		return nil
	}
	today := startOfDay(now)
	nextBirthday := time.Date(today.Year(), time.Month(birthday.Month), birthday.Day, 0, 0, 0, 0, time.UTC)
	if nextBirthday.Before(today) {
		nextBirthday = nextBirthday.AddDate(1, 0, 0)
	}
	daysUntil := int(nextBirthday.Sub(today).Hours() / 24)
	if daysUntil > 14 {
		return nil
	}
	return &BirthdayReminder{Month: birthday.Month, Day: birthday.Day, DaysUntil: daysUntil}
}

func buildStatusNoteGap(notes []*db.Note, now time.Time) *StatusNoteGap {
	if len(notes) == 0 {
		return nil
	}
	days := int(startOfDay(now).Sub(startOfDay(notes[0].CreatedAt)).Hours() / 24)
	if days <= 30 {
		return nil
	}
	return &StatusNoteGap{DaysSinceLastNote: days}
}

func compareStatusPersonSummaries(left, right StatusPersonSummary) int {
	if cmp := statusUrgencyOrder(left.Urgency) - statusUrgencyOrder(right.Urgency); cmp != 0 {
		return cmp
	}
	if cmp := compareStatusMeetingDates(left.Person.NextMeetingAt, right.Person.NextMeetingAt); cmp != 0 {
		return cmp
	}
	return strings.Compare(strings.ToLower(left.Person.Name), strings.ToLower(right.Person.Name))
}

func statusUrgencyOrder(urgency StatusUrgency) int {
	switch urgency {
	case StatusUrgencyNeedsAttention:
		return 0
	case StatusUrgencyUpcoming:
		return 1
	case StatusUrgencyOnTrack:
		return 2
	default:
		return 3
	}
}

func compareStatusMeetingDates(left, right *time.Time) int {
	switch {
	case left == nil && right == nil:
		return 0
	case left == nil:
		return 1
	case right == nil:
		return -1
	}
	leftDate := left.UTC().Format(goalDateLayout)
	rightDate := right.UTC().Format(goalDateLayout)
	return strings.Compare(leftDate, rightDate)
}

func statusMeetingIsOverdue(nextMeetingAt *time.Time, now time.Time) bool {
	if nextMeetingAt == nil {
		return false
	}
	return startOfDay(*nextMeetingAt).Before(startOfDay(now))
}
