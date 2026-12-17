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

func TestContextRepo_AddListAndRemoveContext(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	contextRepo := db.NewContextRepository(conn)
	ctx := context.Background()

	now := time.Date(2026, 3, 29, 10, 0, 0, 0, time.UTC)
	person := &db.Person{
		ID:           "person-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, personRepo.InsertPerson(ctx, person))

	entries := []*db.PersonalContextEntry{
		{
			ID:        "ctx-1",
			PersonID:  person.ID,
			Key:       "hobby",
			Value:     "bouldering",
			CreatedAt: now,
		},
		{
			ID:        "ctx-2",
			PersonID:  person.ID,
			Key:       "hobby",
			Value:     "running",
			CreatedAt: now.Add(time.Minute),
		},
		{
			ID:        "ctx-3",
			PersonID:  person.ID,
			Key:       "pet",
			Value:     "Mochi",
			CreatedAt: now.Add(2 * time.Minute),
		},
	}
	for _, entry := range entries {
		require.NoError(t, contextRepo.AddContextValue(ctx, entry))
	}

	birthdayYear := 1989
	require.NoError(t, contextRepo.UpsertBirthday(ctx, person.ID, &db.Birthday{
		Month: 4,
		Day:   15,
		Year:  &birthdayYear,
	}))

	listed, err := contextRepo.ListContextValues(ctx, person.ID)
	require.NoError(t, err)
	require.Len(t, listed, 3)
	assert.Equal(t, "hobby", listed[0].Key)
	assert.Equal(t, "bouldering", listed[0].Value)
	assert.Equal(t, "running", listed[1].Value)
	assert.Equal(t, "pet", listed[2].Key)

	birthday, err := contextRepo.GetBirthday(ctx, person.ID)
	require.NoError(t, err)
	require.NotNil(t, birthday)
	assert.Equal(t, 4, birthday.Month)
	assert.Equal(t, 15, birthday.Day)
	require.NotNil(t, birthday.Year)
	assert.Equal(t, 1989, *birthday.Year)

	removed, err := contextRepo.RemoveContextValue(ctx, person.ID, "hobby", "bouldering")
	require.NoError(t, err)
	assert.True(t, removed)

	listed, err = contextRepo.ListContextValues(ctx, person.ID)
	require.NoError(t, err)
	require.Len(t, listed, 2)
	assert.Equal(t, "running", listed[0].Value)

	removed, err = contextRepo.RemoveBirthday(ctx, person.ID)
	require.NoError(t, err)
	assert.True(t, removed)

	birthday, err = contextRepo.GetBirthday(ctx, person.ID)
	require.NoError(t, err)
	assert.Nil(t, birthday)
}
