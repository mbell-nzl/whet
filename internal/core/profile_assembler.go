package core

import (
	"context"
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type (
	profileGoalRepository interface {
		ListGoalsByPerson(ctx context.Context, personID string) ([]*db.Goal, error)
	}
	profileActionRepository interface {
		ListOpenActionsByPerson(ctx context.Context, personID string) ([]*db.ActionItem, error)
	}
	profileNoteRepository interface {
		ListNotesByPerson(ctx context.Context, personID string) ([]*db.Note, error)
	}
	profileInitiativeRepository interface {
		ListInitiativesForPerson(ctx context.Context, personID string) ([]*db.Initiative, error)
	}
	profileContextRepository interface {
		ListContextValues(ctx context.Context, personID string) ([]*db.PersonalContextEntry, error)
		GetBirthday(ctx context.Context, personID string) (*db.Birthday, error)
	}
)

// ProfileAssembler assembles PersonProfileView for one person by ID.
type ProfileAssembler struct {
	people      personResolverRepo
	goals       profileGoalRepository
	actions     profileActionRepository
	notes       profileNoteRepository
	initiatives profileInitiativeRepository
	context     profileContextRepository
	onboarding  onboardingTemplateRepository
	now         func() time.Time
}

// NewProfileAssembler creates a ProfileAssembler backed by repository interfaces.
func NewProfileAssembler(
	people personResolverRepo,
	goals profileGoalRepository,
	actions profileActionRepository,
	notes profileNoteRepository,
	initiatives profileInitiativeRepository,
	context profileContextRepository,
	onboarding onboardingTemplateRepository,
) *ProfileAssembler {
	return &ProfileAssembler{
		people:      people,
		goals:       goals,
		actions:     actions,
		notes:       notes,
		initiatives: initiatives,
		context:     context,
		onboarding:  onboarding,
		now:         time.Now,
	}
}

// GetProfile assembles a PersonProfileView for the given personID.
// Returns nil if the person does not exist.
func (a *ProfileAssembler) GetProfile(ctx context.Context, personID string) (*PersonProfileView, error) {
	persons, err := a.people.ListPersons(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("get profile: list persons: %w", err)
	}
	var person *db.Person
	for _, p := range persons {
		if p.ID == personID {
			person = p
			break
		}
	}
	if person == nil {
		self, err := a.people.GetPersonByRelationship(ctx, "self")
		if err != nil {
			return nil, fmt.Errorf("get profile: get self: %w", err)
		}
		if self != nil && self.ID == personID {
			person = self
		}
	}
	if person == nil {
		return nil, nil
	}
	return a.assembleProfile(ctx, person)
}

func (a *ProfileAssembler) assembleProfile(ctx context.Context, person *db.Person) (*PersonProfileView, error) {
	now := effectiveNow(a.now())

	goals, err := a.goals.ListGoalsByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("get profile: list goals: %w", err)
	}
	openGoals := filterActiveGoals(goals)

	actions, err := a.actions.ListOpenActionsByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("get profile: list actions: %w", err)
	}

	notes, err := a.notes.ListNotesByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("get profile: list notes: %w", err)
	}
	daysSince, lastMeetingDate := a.computeNoteDays(notes, now)

	initiatives, err := a.initiatives.ListInitiativesForPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("get profile: list initiatives: %w", err)
	}
	active := filterActiveInitiatives(initiatives)

	personalContext, err := a.loadPersonalContextProfile(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("get profile: load context: %w", err)
	}

	onboarding, err := a.loadProfileOnboarding(ctx, person, now)
	if err != nil {
		return nil, fmt.Errorf("get profile: load onboarding: %w", err)
	}

	return &PersonProfileView{
		Person:            personRecordViewFromDB(person),
		PersonalContext:   personalContext,
		OpenGoalsCount:    len(openGoals),
		OpenActionsCount:  len(actions),
		RecentNotesCount:  len(notes),
		DaysSinceLastNote: daysSince,
		LastMeetingDate:   lastMeetingDate,
		ActiveInitiatives: initiativeRecordViewsFromDB(active),
		Onboarding:        onboarding,
	}, nil
}

// computeNoteDays returns days-since-last-note and the last-meeting placeholder.
// Notes are ordered newest-first by the repository.
func (a *ProfileAssembler) computeNoteDays(notes []*db.Note, now time.Time) (int, string) {
	if len(notes) == 0 {
		return 0, ""
	}
	days := int(startOfDay(now).Sub(startOfDay(notes[0].CreatedAt)).Hours() / 24)
	return days, ""
}

func (a *ProfileAssembler) loadPersonalContextProfile(
	ctx context.Context, personID string,
) (*PersonalContextProfile, error) {
	entries, err := a.context.ListContextValues(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load context values: %w", err)
	}
	birthday, err := a.context.GetBirthday(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load birthday: %w", err)
	}
	profile := personalContextProfileFromDB(entries, birthday)
	if profile.IsEmpty() {
		return nil, nil
	}
	return profile, nil
}

func (a *ProfileAssembler) loadProfileOnboarding(
	ctx context.Context, person *db.Person, now time.Time,
) (*OnboardingProgressView, error) {
	progress, err := loadOnboardingPlanProgress(ctx, a.onboarding, person, now)
	if err != nil {
		return nil, err
	}
	if progress == nil || progress.view.PendingMilestones == 0 {
		return nil, nil
	}
	return &OnboardingProgressView{
		TemplateName:        progress.view.Plan.TemplateName,
		CompletedMilestones: progress.view.CompletedMilestones,
		PendingMilestones:   progress.view.PendingMilestones,
		Overdue:             progress.overdue,
		Current:             progress.current,
		Upcoming:            progress.upcoming,
	}, nil
}
