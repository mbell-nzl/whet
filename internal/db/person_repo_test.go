package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersonRepo_InsertPerson_Valid(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	now := time.Now().UTC()
	person := &db.Person{
		ID:           "test-uuid-1234",
		Name:         "Sam Rivera",
		Relationship: "self",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err := repo.InsertPerson(context.Background(), person)
	require.NoError(t, err)
}

func TestPersonRepo_InsertPerson_DuplicateSelfTrigger(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	now := time.Now().UTC()
	first := &db.Person{
		ID:           "test-uuid-0001",
		Name:         "First Self",
		Relationship: "self",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, repo.InsertPerson(context.Background(), first))

	second := &db.Person{
		ID:           "test-uuid-0002",
		Name:         "Second Self",
		Relationship: "self",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	err := repo.InsertPerson(context.Background(), second)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "self")
}

func TestPersonRepo_GetPersonByRelationship_Found(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	now := time.Now().UTC()
	person := &db.Person{
		ID:           "test-uuid-5678",
		Name:         "Jane Doe",
		Relationship: "self",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, repo.InsertPerson(context.Background(), person))

	got, err := repo.GetPersonByRelationship(context.Background(), "self")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "test-uuid-5678", got.ID)
	assert.Equal(t, "Jane Doe", got.Name)
	assert.Equal(t, "self", got.Relationship)
	assert.Equal(t, "active", got.Status)
}

func TestPersonRepo_GetPersonByRelationship_NotFound(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	got, err := repo.GetPersonByRelationship(context.Background(), "self")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestPersonRepo_InsertPerson_WithOptionalFields(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	nextMeeting := time.Date(2026, 4, 15, 10, 0, 0, 0, time.UTC)
	cadence := 14
	now := time.Now().UTC()
	person := &db.Person{
		ID:                 "test-uuid-opt",
		Name:               "Alex Chen",
		Role:               "Software Engineer",
		Level:              "IC3",
		Relationship:       "report",
		StartDate:          "2024-01-15",
		Status:             "active",
		NextMeetingAt:      &nextMeeting,
		MeetingCadenceDays: &cadence,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	err := repo.InsertPerson(context.Background(), person)
	require.NoError(t, err)
}

func TestPersonRepo_ListPersons_Empty(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	persons, err := repo.ListPersons(context.Background(), false)
	require.NoError(t, err)
	assert.Empty(t, persons)
}

func TestPersonRepo_ListPersons_ActiveOnly(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	now := time.Now().UTC()
	active := &db.Person{
		ID: "p1", Name: "Active Person", Relationship: "report",
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	inactive := &db.Person{
		ID: "p2", Name: "Inactive Person", Relationship: "report",
		Status: "inactive", CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertPerson(context.Background(), active))
	require.NoError(t, repo.InsertPerson(context.Background(), inactive))

	persons, err := repo.ListPersons(context.Background(), false)
	require.NoError(t, err)
	require.Len(t, persons, 1)
	assert.Equal(t, "Active Person", persons[0].Name)
}

func TestPersonRepo_ListPersons_IncludeInactive(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	now := time.Now().UTC()
	active := &db.Person{
		ID: "p1", Name: "Active Person", Relationship: "report",
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	inactive := &db.Person{
		ID: "p2", Name: "Inactive Person", Relationship: "peer",
		Status: "inactive", CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertPerson(context.Background(), active))
	require.NoError(t, repo.InsertPerson(context.Background(), inactive))

	persons, err := repo.ListPersons(context.Background(), true)
	require.NoError(t, err)
	assert.Len(t, persons, 2)
}

func TestPersonRepo_ListPersons_ExcludesSelf(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	now := time.Now().UTC()
	self := &db.Person{
		ID: "self-1", Name: "Me", Relationship: "self",
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	report := &db.Person{
		ID: "p1", Name: "Report", Relationship: "report",
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertPerson(context.Background(), self))
	require.NoError(t, repo.InsertPerson(context.Background(), report))

	persons, err := repo.ListPersons(context.Background(), false)
	require.NoError(t, err)
	require.Len(t, persons, 1)
	assert.Equal(t, "Report", persons[0].Name)
}

func TestPersonRepo_ListPersons_ReturnsOptionalFields(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	nextMeeting := time.Date(2026, 4, 15, 10, 0, 0, 0, time.UTC)
	cadence := 14
	now := time.Now().UTC()
	person := &db.Person{
		ID: "p1", Name: "Alex Chen", Role: "SWE", Level: "IC3",
		Relationship: "report", StartDate: "2024-01-15", Status: "active",
		NextMeetingAt: &nextMeeting, MeetingCadenceDays: &cadence,
		CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertPerson(context.Background(), person))

	persons, err := repo.ListPersons(context.Background(), false)
	require.NoError(t, err)
	require.Len(t, persons, 1)
	got := persons[0]
	assert.Equal(t, "Alex Chen", got.Name)
	assert.Equal(t, "SWE", got.Role)
	assert.Equal(t, "IC3", got.Level)
	assert.Equal(t, "2024-01-15", got.StartDate)
	require.NotNil(t, got.NextMeetingAt)
	assert.Equal(t, nextMeeting.UTC(), got.NextMeetingAt.UTC())
	require.NotNil(t, got.MeetingCadenceDays)
	assert.Equal(t, 14, *got.MeetingCadenceDays)
}

func TestPersonRepo_GetPersonByRelationship_IncludesOptionalFields(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)

	nextMeeting := time.Date(2026, 4, 15, 10, 0, 0, 0, time.UTC)
	cadence := 7
	now := time.Now().UTC()
	person := &db.Person{
		ID: "p1", Name: "Manager Person", Role: "Director", Level: "M5",
		Relationship: "manager", StartDate: "2023-06-01", Status: "active",
		NextMeetingAt: &nextMeeting, MeetingCadenceDays: &cadence,
		CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertPerson(context.Background(), person))

	got, err := repo.GetPersonByRelationship(context.Background(), "manager")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Director", got.Role)
	assert.Equal(t, "M5", got.Level)
	assert.Equal(t, "2023-06-01", got.StartDate)
	require.NotNil(t, got.NextMeetingAt)
	assert.Equal(t, nextMeeting.UTC(), got.NextMeetingAt.UTC())
	require.NotNil(t, got.MeetingCadenceDays)
	assert.Equal(t, 7, *got.MeetingCadenceDays)
}

func TestPersonRepo_UpdatePerson_PersistsFieldChangesAndHistory(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)
	ctx := context.Background()

	now := time.Now().UTC()
	person := &db.Person{
		ID:           "p-update-1",
		Name:         "Alex Chen",
		Role:         "Engineer",
		Level:        "IC3",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, repo.InsertPerson(ctx, person))

	nextMeeting := time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC)
	cadence := 14
	person.Role = "Senior Engineer"
	person.Level = "IC4"
	person.Relationship = "peer"
	person.NextMeetingAt = &nextMeeting
	person.MeetingCadenceDays = &cadence
	person.UpdatedAt = now.Add(time.Hour)

	history := []*db.PersonHistory{
		{
			ID:        "hist-role-1",
			PersonID:  person.ID,
			Field:     "role",
			OldValue:  "Engineer",
			NewValue:  "Senior Engineer",
			ChangedAt: person.UpdatedAt,
		},
		{
			ID:        "hist-level-1",
			PersonID:  person.ID,
			Field:     "level",
			OldValue:  "IC3",
			NewValue:  "IC4",
			ChangedAt: person.UpdatedAt,
		},
	}

	require.NoError(t, repo.UpdatePerson(ctx, person, history))

	persons, err := repo.ListPersons(ctx, true)
	require.NoError(t, err)
	require.Len(t, persons, 1)
	assert.Equal(t, "Senior Engineer", persons[0].Role)
	assert.Equal(t, "IC4", persons[0].Level)
	assert.Equal(t, "peer", persons[0].Relationship)
	require.NotNil(t, persons[0].NextMeetingAt)
	assert.Equal(t, nextMeeting, persons[0].NextMeetingAt.UTC())

	historyRows, err := repo.ListPersonHistory(ctx, person.ID)
	require.NoError(t, err)
	require.Len(t, historyRows, 2)
	assert.Equal(t, "role", historyRows[0].Field)
	assert.Equal(t, "Senior Engineer", historyRows[0].NewValue)
	assert.Equal(t, "level", historyRows[1].Field)
	assert.Equal(t, "IC4", historyRows[1].NewValue)
}

func TestPersonRepo_ListPersonHistory_ReturnsNewestFirst(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)
	ctx := context.Background()

	now := time.Now().UTC()
	person := &db.Person{
		ID:           "p-history-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, repo.InsertPerson(ctx, person))

	require.NoError(t, repo.UpdatePerson(ctx, person, []*db.PersonHistory{
		{
			ID:        "hist-older",
			PersonID:  person.ID,
			Field:     "role",
			OldValue:  "",
			NewValue:  "Engineer",
			ChangedAt: now.Add(time.Hour),
		},
		{
			ID:        "hist-newer",
			PersonID:  person.ID,
			Field:     "level",
			OldValue:  "",
			NewValue:  "IC3",
			ChangedAt: now.Add(2 * time.Hour),
		},
	}))

	historyRows, err := repo.ListPersonHistory(ctx, person.ID)
	require.NoError(t, err)
	require.Len(t, historyRows, 2)
	assert.Equal(t, "level", historyRows[0].Field)
	assert.Equal(t, "role", historyRows[1].Field)
}
