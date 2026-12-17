package core_test

import (
	"context"
	"testing"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newContextService(t *testing.T) (*core.ContextService, *core.PersonService) {
	t.Helper()
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	return core.NewContextService(
			personRepo,
			db.NewContextRepository(conn),
		),
		core.NewPersonService(personRepo)
}

func TestContextService_AddViewAndRemoveContext(t *testing.T) {
	svc, personSvc := newContextService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	for _, tc := range []struct {
		key   string
		value string
	}{
		{key: "hobby", value: "bouldering"},
		{key: "hobby", value: "running"},
		{key: "birthday", value: "1989-04-15"},
	} {
		_, err := svc.AddContext(ctx, "alex", tc.key, tc.value)
		require.NoError(t, err)
	}

	view, err := svc.ViewContext(ctx, "alex")
	require.NoError(t, err)
	require.NotNil(t, view)
	assert.Equal(t, "Alex Chen", view.Person.Name)
	require.NotNil(t, view.PersonalContext)
	require.NotNil(t, view.PersonalContext.Birthday)
	assert.Equal(t, 4, view.PersonalContext.Birthday.Month)
	assert.Equal(t, 15, view.PersonalContext.Birthday.Day)
	require.NotNil(t, view.PersonalContext.Birthday.Year)
	assert.Equal(t, 1989, *view.PersonalContext.Birthday.Year)
	require.Len(t, view.PersonalContext.Entries, 1)
	assert.Equal(t, "hobby", view.PersonalContext.Entries[0].Key)
	assert.ElementsMatch(t, []string{"bouldering", "running"}, view.PersonalContext.Entries[0].Values)

	_, err = svc.RemoveContext(ctx, "alex", "hobby", "bouldering")
	require.NoError(t, err)

	view, err = svc.ViewContext(ctx, "self")
	require.NoError(t, err)
	assert.Equal(t, "Test User", view.Person.Name)

	view, err = svc.ViewContext(ctx, "alex")
	require.NoError(t, err)
	require.Len(t, view.PersonalContext.Entries, 1)
	assert.Equal(t, []string{"running"}, view.PersonalContext.Entries[0].Values)
}

func TestContextService_AddBirthdayValidation(t *testing.T) {
	svc, personSvc := newContextService(t)
	ctx := context.Background()

	_, err := personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	tests := []struct {
		name      string
		value     string
		wantMonth int
		wantDay   int
		wantYear  *int
		wantErr   string
	}{
		{
			name:      "month day without year",
			value:     "04-15",
			wantMonth: 4,
			wantDay:   15,
		},
		{
			name:      "full date with year",
			value:     "1989-04-15",
			wantMonth: 4,
			wantDay:   15,
			wantYear:  intPtr(1989),
		},
		{
			name:    "invalid real date",
			value:   "2025-02-30",
			wantErr: "MM-DD or YYYY-MM-DD",
		},
		{
			name:    "invalid format",
			value:   "4/15/1989",
			wantErr: "MM-DD or YYYY-MM-DD",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.AddContext(ctx, "alex", "birthday", tc.value)
			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				return
			}
			require.NoError(t, err)

			view, err := svc.ViewContext(ctx, "alex")
			require.NoError(t, err)
			require.NotNil(t, view.PersonalContext)
			require.NotNil(t, view.PersonalContext.Birthday)
			assert.Equal(t, tc.wantMonth, view.PersonalContext.Birthday.Month)
			assert.Equal(t, tc.wantDay, view.PersonalContext.Birthday.Day)
			if tc.wantYear == nil {
				assert.Nil(t, view.PersonalContext.Birthday.Year)
			} else {
				require.NotNil(t, view.PersonalContext.Birthday.Year)
				assert.Equal(t, *tc.wantYear, *view.PersonalContext.Birthday.Year)
			}
		})
	}
}

func TestContextService_RemoveBirthdayRequiresExactStoredValue(t *testing.T) {
	svc, personSvc := newContextService(t)
	ctx := context.Background()

	_, err := personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = svc.AddContext(ctx, "alex", "birthday", "04-15")
	require.NoError(t, err)

	_, err = svc.RemoveContext(ctx, "alex", "birthday", "1989-04-15")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no personal context matched")

	_, err = svc.RemoveContext(ctx, "alex", "birthday", "04-15")
	require.NoError(t, err)

	view, err := svc.ViewContext(ctx, "alex")
	require.NoError(t, err)
	require.NotNil(t, view.PersonalContext)
	assert.Nil(t, view.PersonalContext.Birthday)
	assert.True(t, view.PersonalContext.IsEmpty())
}
