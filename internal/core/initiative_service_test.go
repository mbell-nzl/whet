package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newInitiativeService(t *testing.T) (*core.InitiativeService, *core.PersonService) {
	t.Helper()
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	initiativeRepo := db.NewInitiativeRepository(conn)
	return core.NewInitiativeService(personRepo, initiativeRepo),
		core.NewPersonService(personRepo)
}

func TestInitiativeService_CreateInitiative_MultiPerson(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Jordan Kim"})
	require.NoError(t, err)

	result, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Payments migration",
		PersonRefs: []string{"alex", "jordan"},
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Payments migration", result.Initiative.Title)
	assert.Equal(t, "active", result.Initiative.Status)
	require.Len(t, result.Persons, 2)
	names := []string{result.Persons[0].Name, result.Persons[1].Name}
	assert.Contains(t, names, "Alex Chen")
	assert.Contains(t, names, "Jordan Kim")
}

func TestInitiativeService_CreateInitiative_AcceptsSelf(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)

	result, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Self Initiative",
		PersonRefs: []string{"self"},
	})
	require.NoError(t, err)
	require.Len(t, result.Persons, 1)
	assert.Equal(t, "Test User", result.Persons[0].Name)
}

func TestInitiativeService_CreateInitiative_Validation(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)

	tests := []struct {
		name    string
		input   core.CreateInitiativeInput
		wantErr string
	}{
		{
			name:    "missing title",
			input:   core.CreateInitiativeInput{PersonRefs: []string{"self"}},
			wantErr: "title is required",
		},
		{
			name:    "missing persons",
			input:   core.CreateInitiativeInput{Title: "Hello"},
			wantErr: "at least one person is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateInitiative(ctx, tc.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestInitiativeService_ListInitiatives(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Jordan Kim"})
	require.NoError(t, err)

	_, err = svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Initiative A",
		PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)
	_, err = svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Initiative B",
		PersonRefs: []string{"jordan"},
	})
	require.NoError(t, err)

	t.Run("list all", func(t *testing.T) {
		result, err := svc.ListInitiatives(ctx, "")
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by person", func(t *testing.T) {
		result, err := svc.ListInitiatives(ctx, "alex")
		require.NoError(t, err)
		require.Len(t, result, 1)
		assert.Equal(t, "Initiative A", result[0].Title)
	})
}

func TestInitiativeService_UpdateStatus(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	created, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Migration Plan",
		PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)

	updated, err := svc.UpdateStatus(ctx, created.Initiative.ID, "completed", "2026-04-01")
	require.NoError(t, err)
	assert.Equal(t, "completed", updated.Initiative.Status)
	assert.Equal(t, "2026-04-01", updated.Initiative.EndDate)
}

func TestInitiativeService_UpdateStatus_InvalidStatus(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	created, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Migration Plan",
		PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)

	_, err = svc.UpdateStatus(ctx, created.Initiative.ID, "bogus", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid status")
}

func TestInitiativeService_LinkPerson(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Jordan Kim"})
	require.NoError(t, err)

	created, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Plan",
		PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)

	result, err := svc.LinkPerson(ctx, created.Initiative.ID, "jordan")
	require.NoError(t, err)
	require.Len(t, result.Persons, 2)

	// Link again - should not duplicate
	result2, err := svc.LinkPerson(ctx, created.Initiative.ID, "jordan")
	require.NoError(t, err)
	assert.Len(t, result2.Persons, 2)
}

func TestInitiativeService_ShortIDOperations(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Jordan Kim"})
	require.NoError(t, err)

	created, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Plan",
		PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)

	shortID := created.Initiative.ID[:8]

	updated, err := svc.UpdateStatus(ctx, shortID, "completed", "2026-04-01")
	require.NoError(t, err)
	assert.Equal(t, created.Initiative.ID, updated.Initiative.ID)
	assert.Equal(t, "completed", updated.Initiative.Status)

	linked, err := svc.LinkPerson(ctx, shortID, "jordan")
	require.NoError(t, err)
	assert.Equal(t, created.Initiative.ID, linked.Initiative.ID)
	require.Len(t, linked.Persons, 2)
}

func TestInitiativeService_GetInitiativeView(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	created, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Plan",
		PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)

	view, err := svc.GetInitiativeView(ctx, created.Initiative.ID)
	require.NoError(t, err)
	assert.Equal(t, "Plan", view.Initiative.Title)
	require.Len(t, view.Persons, 1)
}

func TestInitiativeService_GetInitiativeView_LookupFailures(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	initiativeRepo := db.NewInitiativeRepository(conn)
	svc := core.NewInitiativeService(personRepo, initiativeRepo)
	personSvc := core.NewPersonService(personRepo)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)

	seeded := []struct {
		id    string
		title string
	}{
		{id: "550e8400-e29b-41d4-a716-446655440000", title: "Payments migration"},
		{id: "550e8400-e29b-41d4-a716-446655440001", title: "Platform migration"},
	}
	for _, item := range seeded {
		createErr := initiativeRepo.InsertInitiative(ctx, &db.Initiative{
			ID:        item.id,
			Title:     item.title,
			Status:    "active",
			CreatedAt: now,
			UpdatedAt: now,
		})
		require.NoError(t, createErr)
	}

	tests := []struct {
		name       string
		query      string
		wantKind   core.InitiativeLookupKind
		wantErr    string
		wantTitles []string
	}{
		{
			name:    "empty input",
			query:   "  ",
			wantErr: "initiative id is required",
		},
		{
			name:     "not found",
			query:    "missing",
			wantKind: core.InitiativeLookupNotFound,
			wantErr:  "was not found",
		},
		{
			name:       "ambiguous prefix",
			query:      "550e8400",
			wantKind:   core.InitiativeLookupAmbiguous,
			wantErr:    "is ambiguous",
			wantTitles: []string{"Payments migration", "Platform migration"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.GetInitiativeView(ctx, tc.query)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)

			var lookupErr *core.InitiativeLookupError
			if tc.wantKind == "" {
				assert.False(t, errors.As(err, &lookupErr))
				return
			}
			require.True(t, errors.As(err, &lookupErr))
			assert.Equal(t, tc.wantKind, lookupErr.Kind)
			for _, title := range tc.wantTitles {
				assert.Contains(t, initiativeLookupTitles(lookupErr.Candidates), title)
			}
		})
	}
}

func initiativeLookupTitles(candidates []core.InitiativeLookupCandidate) []string {
	titles := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		titles = append(titles, candidate.Title)
	}
	return titles
}

func TestInitiativeService_ListInitiativesForPerson(t *testing.T) {
	svc, personSvc := newInitiativeService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	_, err = svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title: "Active Init", PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)

	completedInit, err := svc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title: "Completed Init", PersonRefs: []string{"alex"},
	})
	require.NoError(t, err)
	_, err = svc.UpdateStatus(ctx, completedInit.Initiative.ID, "completed", "")
	require.NoError(t, err)

	alexPerson, err := personSvc.ResolvePerson(ctx, "alex")
	require.NoError(t, err)

	grouped, err := svc.ListInitiativesGroupedByStatus(ctx, alexPerson.ID)
	require.NoError(t, err)
	require.Len(t, grouped, 2)
	statuses := map[string]int{}
	for _, g := range grouped {
		statuses[g.Status] = len(g.Initiatives)
	}
	assert.Equal(t, 1, statuses["active"])
	assert.Equal(t, 1, statuses["completed"])
}
