package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newPersonService(t *testing.T) *core.PersonService {
	t.Helper()
	conn := testutil.NewTestDB(t)
	repo := db.NewPersonRepository(conn)
	return core.NewPersonService(repo)
}

func TestPersonService_CreateSelf_Success(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.CreateSelf(context.Background(), "Sam Rivera")
	require.NoError(t, err)
	require.NotNil(t, p)

	assert.NotEmpty(t, p.ID)
	assert.Equal(t, "Sam Rivera", p.Name)
	assert.Equal(t, "self", p.Relationship)
	assert.Equal(t, "active", p.Status)
	assert.Nil(t, p.NextMeetingAt)
	assert.Nil(t, p.MeetingCadenceDays)
	assert.NotZero(t, p.CreatedAt)
	assert.NotZero(t, p.UpdatedAt)
}

func TestPersonService_CreateSelf_TrimsWhitespace(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.CreateSelf(context.Background(), "  Alice   ")
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "Alice", p.Name)
}

func TestPersonService_CreateSelf_EmptyName_ReturnsError(t *testing.T) {
	svc := newPersonService(t)

	_, err := svc.CreateSelf(context.Background(), "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name")
}

func TestPersonService_CreateSelf_WhitespaceOnlyName_ReturnsError(t *testing.T) {
	svc := newPersonService(t)

	_, err := svc.CreateSelf(context.Background(), "   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name")
}

func TestPersonService_CreateSelf_Duplicate_ReturnsError(t *testing.T) {
	svc := newPersonService(t)

	_, err := svc.CreateSelf(context.Background(), "First Person")
	require.NoError(t, err)

	_, err = svc.CreateSelf(context.Background(), "Second Person")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already initialized")
}

func TestPersonService_GetSelf_ReturnsNilWhenNotSet(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.GetSelf(context.Background())
	require.NoError(t, err)
	assert.Nil(t, p)
}

func TestPersonService_GetSelf_ReturnsSelfAfterCreate(t *testing.T) {
	svc := newPersonService(t)

	created, err := svc.CreateSelf(context.Background(), "Bob Smith")
	require.NoError(t, err)

	got, err := svc.GetSelf(context.Background())
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, "Bob Smith", got.Name)
}

// ---- CreatePerson tests ----

func TestPersonService_CreatePerson_DefaultsToActiveReport(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name: "Alex Chen",
	})
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.NotEmpty(t, p.ID)
	assert.Equal(t, "Alex Chen", p.Name)
	assert.Equal(t, "report", p.Relationship)
	assert.Equal(t, "active", p.Status)
}

func TestPersonService_CreatePerson_TrimsName(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name: "  Priya Sharma  ",
	})
	require.NoError(t, err)
	assert.Equal(t, "Priya Sharma", p.Name)
}

func TestPersonService_CreatePerson_EmptyName_ReturnsError(t *testing.T) {
	svc := newPersonService(t)

	_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: ""})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name")
}

func TestPersonService_CreatePerson_PersistsOptionalFields(t *testing.T) {
	svc := newPersonService(t)

	nextMeeting := time.Date(2026, 4, 15, 10, 0, 0, 0, time.UTC)
	cadence := 14
	p, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:               "Sam Torres",
		Role:               "Senior Engineer",
		Level:              "IC4",
		Relationship:       "report",
		StartDate:          "2024-03-01",
		NextMeetingAt:      &nextMeeting,
		MeetingCadenceDays: &cadence,
	})
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "Senior Engineer", p.Role)
	assert.Equal(t, "IC4", p.Level)
	assert.Equal(t, "2024-03-01", p.StartDate)
	require.NotNil(t, p.NextMeetingAt)
	assert.Equal(t, nextMeeting.UTC(), p.NextMeetingAt.UTC())
	require.NotNil(t, p.MeetingCadenceDays)
	assert.Equal(t, 14, *p.MeetingCadenceDays)
}

func TestPersonService_CreatePerson_InvalidRelationship_ReturnsError(t *testing.T) {
	svc := newPersonService(t)

	_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:         "Bad Person",
		Relationship: "enemy",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "relationship")
}

func TestPersonService_CreatePerson_SelfRelationship_ReturnsError(t *testing.T) {
	svc := newPersonService(t)

	_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:         "Me",
		Relationship: "self",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "whet init")
}

func TestPersonService_CreatePerson_ManagerSingleton_Success(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:         "Jane Smith",
		Relationship: "manager",
	})
	require.NoError(t, err)
	assert.Equal(t, "manager", p.Relationship)
}

func TestPersonService_CreatePerson_ManagerSingleton_DuplicateReturnsError(t *testing.T) {
	svc := newPersonService(t)

	_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:         "Jane Smith",
		Relationship: "manager",
	})
	require.NoError(t, err)

	_, err = svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:         "Another Manager",
		Relationship: "manager",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "manager")
}

func TestPersonService_CreatePerson_SkipLevelRelationship_OK(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:         "David Kim",
		Relationship: "skip-level",
	})
	require.NoError(t, err)
	// DB stores as skip_level (underscore)
	assert.Equal(t, "skip_level", p.Relationship)
}

func TestPersonService_CreatePerson_PeerRelationship_OK(t *testing.T) {
	svc := newPersonService(t)

	p, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{
		Name:         "Peer Person",
		Relationship: "peer",
	})
	require.NoError(t, err)
	assert.Equal(t, "peer", p.Relationship)
}

// ---- ParseCadence tests ----

func TestPersonService_ParseCadence(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{name: "weekly", input: "weekly", want: 7},
		{name: "fortnightly", input: "fortnightly", want: 14},
		{name: "monthly", input: "monthly", want: 30},
		{name: "explicit integer", input: "21", want: 21},
		{name: "invalid string", input: "daily", wantErr: true},
		{name: "zero", input: "0", wantErr: true},
		{name: "negative", input: "-1", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := core.ParseCadence(tc.input)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

// ---- ListPersons tests ----

func TestPersonService_ListPersons_GroupedByRelationship(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	// Create some persons
	_, err := svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen", Relationship: "report"})
	require.NoError(t, err)
	_, err = svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Priya Sharma", Relationship: "report"})
	require.NoError(t, err)
	_, err = svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Jane Smith", Relationship: "manager"})
	require.NoError(t, err)

	groups, err := svc.ListPersons(ctx, false)
	require.NoError(t, err)

	// Verify grouping — manager comes first in stable order
	require.Len(t, groups, 2)
	var managerGroup, reportGroup *core.PersonGroup
	for i := range groups {
		switch groups[i].Relationship {
		case "manager":
			managerGroup = &groups[i]
		case "report":
			reportGroup = &groups[i]
		}
	}
	require.NotNil(t, managerGroup, "expected manager group")
	require.NotNil(t, reportGroup, "expected report group")
	assert.Len(t, managerGroup.Persons, 1)
	assert.Len(t, reportGroup.Persons, 2)
}

func TestPersonService_ListPersons_StableGroupOrder(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	_, err := svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Skip Person", Relationship: "skip-level"})
	require.NoError(t, err)
	_, err = svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Report Person", Relationship: "report"})
	require.NoError(t, err)
	_, err = svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Manager Person", Relationship: "manager"})
	require.NoError(t, err)
	_, err = svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Peer Person", Relationship: "peer"})
	require.NoError(t, err)

	groups, err := svc.ListPersons(ctx, false)
	require.NoError(t, err)

	// Expected stable order: report, manager, skip_level, peer
	wantOrder := []string{"report", "manager", "skip_level", "peer"}
	require.Len(t, groups, len(wantOrder))
	for i, g := range groups {
		assert.Equal(t, wantOrder[i], g.Relationship, "group %d", i)
	}
}

func TestPersonService_ListPersons_IncludeInactive(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	_, err := svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Active Person", Relationship: "report"})
	require.NoError(t, err)

	groups, err := svc.ListPersons(ctx, false)
	require.NoError(t, err)
	assert.Len(t, groups, 1)
	assert.Len(t, groups[0].Persons, 1)

	groups, err = svc.ListPersons(ctx, true)
	require.NoError(t, err)
	assert.Len(t, groups, 1)
	assert.Len(t, groups[0].Persons, 1)
}
