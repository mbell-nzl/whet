package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersonService_ViewPerson_IncludesHistory(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	_, err := svc.CreatePerson(ctx, core.CreatePersonInput{
		Name:         "Alex Chen",
		Role:         "Engineer",
		Relationship: "report",
	})
	require.NoError(t, err)

	updated, err := svc.UpdatePerson(ctx, "alex", core.UpdatePersonInput{
		Role:  stringPtr("Senior Engineer"),
		Level: stringPtr("IC4"),
	})
	require.NoError(t, err)
	require.Equal(t, "Senior Engineer", updated.Role)

	detail, err := svc.ViewPerson(ctx, "Alex Chen")
	require.NoError(t, err)
	require.NotNil(t, detail)
	assert.Equal(t, "Alex Chen", detail.Person.Name)
	require.Len(t, detail.History, 2)
	assertHistoryEntry(t, detail.History, "role", "Engineer", "Senior Engineer")
	assertHistoryEntry(t, detail.History, "level", "", "IC4")
}

func TestPersonService_UpdatePerson_UpdatesFieldsAndPersistsHistory(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	_, err := svc.CreatePerson(ctx, core.CreatePersonInput{
		Name:               "Sam Torres",
		Role:               "Engineer",
		Level:              "IC3",
		Relationship:       "report",
		MeetingCadenceDays: intPtr(7),
	})
	require.NoError(t, err)

	nextMeeting := time.Date(2026, 4, 15, 0, 0, 0, 0, time.UTC)
	updated, err := svc.UpdatePerson(ctx, "sam", core.UpdatePersonInput{
		Role:               stringPtr("Senior Engineer"),
		Level:              stringPtr("IC4"),
		Relationship:       stringPtr("peer"),
		NextMeetingAt:      &nextMeeting,
		MeetingCadenceDays: intPtr(14),
	})
	require.NoError(t, err)

	assert.Equal(t, "Senior Engineer", updated.Role)
	assert.Equal(t, "IC4", updated.Level)
	assert.Equal(t, "peer", updated.Relationship)
	require.NotNil(t, updated.NextMeetingAt)
	assert.Equal(t, nextMeeting, updated.NextMeetingAt.UTC())
	require.NotNil(t, updated.MeetingCadenceDays)
	assert.Equal(t, 14, *updated.MeetingCadenceDays)

	detail, err := svc.ViewPerson(ctx, "Sam Torres")
	require.NoError(t, err)
	require.Len(t, detail.History, 2)
	assertHistoryEntry(t, detail.History, "role", "Engineer", "Senior Engineer")
	assertHistoryEntry(t, detail.History, "level", "IC3", "IC4")
	assert.Equal(t, time.UTC, detail.History[0].ChangedAt.Location())
}

func TestPersonService_UpdatePerson_ChangingToManagerRespectsSingletonRule(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	_, err := svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Existing Manager", Relationship: "manager"})
	require.NoError(t, err)
	_, err = svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen", Relationship: "report"})
	require.NoError(t, err)

	_, err = svc.UpdatePerson(ctx, "alex", core.UpdatePersonInput{
		Relationship: stringPtr("manager"),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "manager")
}

func TestPersonService_ArchivePerson_SetsInactiveAndWritesHistory(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	_, err := svc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen", Relationship: "report"})
	require.NoError(t, err)

	person, err := svc.ArchivePerson(ctx, "alex")
	require.NoError(t, err)
	assert.Equal(t, "inactive", person.Status)

	detail, err := svc.ViewPerson(ctx, "Alex Chen")
	require.NoError(t, err)
	require.Len(t, detail.History, 1)
	assert.Equal(t, "status", detail.History[0].Field)
	assert.Equal(t, "active", detail.History[0].OldValue)
	assert.Equal(t, "inactive", detail.History[0].NewValue)
}

func TestPersonService_ArchivePerson_RefusesSelf(t *testing.T) {
	svc := newPersonService(t)
	ctx := context.Background()

	_, err := svc.CreateSelf(ctx, "Taylor Lead")
	require.NoError(t, err)

	_, err = svc.ArchivePerson(ctx, "self")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "self")
}

func stringPtr(v string) *string {
	return &v
}

func intPtr(v int) *int {
	return &v
}

func assertHistoryEntry(t *testing.T, history []*core.PersonHistoryEntry, field, oldValue, newValue string) {
	t.Helper()

	for _, entry := range history {
		if entry.Field == field {
			assert.Equal(t, oldValue, entry.OldValue)
			assert.Equal(t, newValue, entry.NewValue)
			return
		}
	}

	t.Fatalf("missing history entry for field %q", field)
}
