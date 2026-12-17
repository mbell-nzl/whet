package core

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Stubs
// ---------------------------------------------------------------------------

type stubProfilePeople struct {
	self    *db.Person
	persons []*db.Person
}

func (s *stubProfilePeople) GetPersonByRelationship(_ context.Context, rel string) (*db.Person, error) {
	if s.self != nil && rel == "self" {
		return s.self, nil
	}
	return nil, nil
}

func (s *stubProfilePeople) ListPersons(_ context.Context, _ bool) ([]*db.Person, error) {
	return s.persons, nil
}

type stubProfileGoals struct {
	goalsByPerson map[string][]*db.Goal
}

func (s *stubProfileGoals) ListGoalsByPerson(_ context.Context, personID string) ([]*db.Goal, error) {
	return s.goalsByPerson[personID], nil
}

type stubProfileActions struct {
	actionsByPerson map[string][]*db.ActionItem
}

func (s *stubProfileActions) ListOpenActionsByPerson(_ context.Context, personID string) ([]*db.ActionItem, error) {
	return s.actionsByPerson[personID], nil
}

type stubProfileNotes struct {
	notesByPerson map[string][]*db.Note
}

func (s *stubProfileNotes) ListNotesByPerson(_ context.Context, personID string) ([]*db.Note, error) {
	return s.notesByPerson[personID], nil
}

type stubProfileInitiatives struct {
	initiativesByPerson map[string][]*db.Initiative
}

func (s *stubProfileInitiatives) ListInitiativesForPerson(
	_ context.Context, personID string,
) ([]*db.Initiative, error) {
	return s.initiativesByPerson[personID], nil
}

type stubProfileContext struct {
	entriesByPerson  map[string][]*db.PersonalContextEntry
	birthdayByPerson map[string]*db.Birthday
}

func (s *stubProfileContext) ListContextValues(_ context.Context, personID string) ([]*db.PersonalContextEntry, error) {
	return s.entriesByPerson[personID], nil
}

func (s *stubProfileContext) GetBirthday(_ context.Context, personID string) (*db.Birthday, error) {
	return s.birthdayByPerson[personID], nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newProfileTestPerson(id, name, rel string) *db.Person {
	return &db.Person{
		ID:           id,
		Name:         name,
		Relationship: rel,
		Status:       "active",
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
}

func newProfileGoal(id, personID, title, status string) *db.Goal {
	return &db.Goal{
		ID:        id,
		PersonID:  personID,
		Title:     title,
		Status:    status,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

func newProfileAction(id, personID, description string) *db.ActionItem {
	return &db.ActionItem{
		ID:          id,
		PersonID:    personID,
		Description: description,
		Status:      "open",
		OwnerKind:   "manager",
		SourceType:  "standalone",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

func newProfileInitiative(id, title, status string) *db.Initiative {
	return &db.Initiative{
		ID:        id,
		Title:     title,
		Status:    status,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

func newProfileNote(id, personID, content string, createdAt time.Time) *db.Note {
	return &db.Note{
		ID:         id,
		PersonID:   personID,
		Content:    content,
		Visibility: "private",
		Labels:     []string{},
		References: []string{},
		CreatedAt:  createdAt,
		UpdatedAt:  createdAt,
	}
}

// newProfileAssemblerWithClock creates a ProfileAssembler with a fixed clock for tests.
func newProfileAssemblerWithClock(
	people personResolverRepo,
	goals profileGoalRepository,
	actions profileActionRepository,
	notes profileNoteRepository,
	initiatives profileInitiativeRepository,
	context profileContextRepository,
	onboarding onboardingTemplateRepository,
	now func() time.Time,
) *ProfileAssembler {
	a := NewProfileAssembler(people, goals, actions, notes, initiatives, context, onboarding)
	a.now = now
	return a
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestProfileAssembler_GetProfile_ReturnsNilForUnknownPerson(t *testing.T) {
	assembler := newProfileAssemblerWithClock(
		&stubProfilePeople{persons: []*db.Person{}},
		&stubProfileGoals{},
		&stubProfileActions{},
		&stubProfileNotes{},
		&stubProfileInitiatives{},
		&stubProfileContext{},
		nil,
		time.Now,
	)
	profile, err := assembler.GetProfile(context.Background(), "nonexistent-id")
	require.NoError(t, err)
	assert.Nil(t, profile)
}

func TestProfileAssembler_GetProfile_CountsOpenGoalsAndActions(t *testing.T) {
	now := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	person := newProfileTestPerson("p-001", "Alex Chen", "report")
	assembler := newProfileAssemblerWithClock(
		&stubProfilePeople{persons: []*db.Person{person}},
		&stubProfileGoals{goalsByPerson: map[string][]*db.Goal{
			"p-001": {
				newProfileGoal("g-1", "p-001", "Ship feature", "open"),
				newProfileGoal("g-2", "p-001", "Write docs", "in_progress"),
				newProfileGoal("g-3", "p-001", "Old goal", "completed"),
			},
		}},
		&stubProfileActions{actionsByPerson: map[string][]*db.ActionItem{
			"p-001": {
				newProfileAction("a-1", "p-001", "Follow up"),
				newProfileAction("a-2", "p-001", "Schedule review"),
			},
		}},
		&stubProfileNotes{},
		&stubProfileInitiatives{},
		&stubProfileContext{},
		nil,
		func() time.Time { return now },
	)

	profile, err := assembler.GetProfile(context.Background(), "p-001")
	require.NoError(t, err)
	require.NotNil(t, profile)

	assert.Equal(t, "Alex Chen", profile.Person.Name)
	// filterActiveGoals counts non-terminal statuses (open, in_progress)
	assert.Equal(t, 2, profile.OpenGoalsCount)
	assert.Equal(t, 2, profile.OpenActionsCount)
}

func TestProfileAssembler_GetProfile_ActiveInitiativesOnly(t *testing.T) {
	now := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	person := newProfileTestPerson("p-001", "Alex Chen", "report")
	assembler := newProfileAssemblerWithClock(
		&stubProfilePeople{persons: []*db.Person{person}},
		&stubProfileGoals{},
		&stubProfileActions{},
		&stubProfileNotes{},
		&stubProfileInitiatives{initiativesByPerson: map[string][]*db.Initiative{
			"p-001": {
				newProfileInitiative("i-1", "Active project", "active"),
				newProfileInitiative("i-2", "Done project", "completed"),
				newProfileInitiative("i-3", "Paused project", "paused"),
			},
		}},
		&stubProfileContext{},
		nil,
		func() time.Time { return now },
	)

	profile, err := assembler.GetProfile(context.Background(), "p-001")
	require.NoError(t, err)
	require.NotNil(t, profile)

	require.Len(t, profile.ActiveInitiatives, 1)
	assert.Equal(t, "Active project", profile.ActiveInitiatives[0].Title)
}

func TestProfileAssembler_GetProfile_DaysSinceLastNote(t *testing.T) {
	now := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	noteTime := now.AddDate(0, 0, -5)
	person := newProfileTestPerson("p-001", "Alex Chen", "report")
	assembler := newProfileAssemblerWithClock(
		&stubProfilePeople{persons: []*db.Person{person}},
		&stubProfileGoals{},
		&stubProfileActions{},
		&stubProfileNotes{notesByPerson: map[string][]*db.Note{
			"p-001": {newProfileNote("n-1", "p-001", "A note", noteTime)},
		}},
		&stubProfileInitiatives{},
		&stubProfileContext{},
		nil,
		func() time.Time { return now },
	)

	profile, err := assembler.GetProfile(context.Background(), "p-001")
	require.NoError(t, err)
	require.NotNil(t, profile)
	assert.Equal(t, 5, profile.DaysSinceLastNote)
	assert.Equal(t, 1, profile.RecentNotesCount)
}

func TestProfileAssembler_GetProfile_PersonalContextIncluded(t *testing.T) {
	now := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	person := newProfileTestPerson("p-001", "Alex Chen", "report")
	assembler := newProfileAssemblerWithClock(
		&stubProfilePeople{persons: []*db.Person{person}},
		&stubProfileGoals{},
		&stubProfileActions{},
		&stubProfileNotes{},
		&stubProfileInitiatives{},
		&stubProfileContext{
			entriesByPerson: map[string][]*db.PersonalContextEntry{
				"p-001": {{ID: "ctx-1", PersonID: "p-001", Key: "hobby", Value: "cycling"}},
			},
		},
		nil,
		func() time.Time { return now },
	)

	profile, err := assembler.GetProfile(context.Background(), "p-001")
	require.NoError(t, err)
	require.NotNil(t, profile)
	require.NotNil(t, profile.PersonalContext)
	require.Len(t, profile.PersonalContext.Entries, 1)
	assert.Equal(t, "hobby", profile.PersonalContext.Entries[0].Key)
}
