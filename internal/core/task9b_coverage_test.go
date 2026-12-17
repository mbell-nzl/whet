package core

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os/exec"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTask9b_NewServicesInitialize(t *testing.T) {
	t.Parallel()

	prep := NewPrepService(nil, nil, nil, nil, nil, nil, nil, nil, nil)
	status := NewStatusService(nil, nil, nil, nil, nil)

	require.NotNil(t, prep)
	require.NotNil(t, status)
	require.NotNil(t, prep.now)
	require.NotNil(t, status.now)
}

func TestTask9b_OpenEditorErrors(t *testing.T) {
	t.Parallel()

	err := OpenEditor(context.Background(), "   ", "draft.md", nil, io.Discard, io.Discard)
	require.ErrorContains(t, err, "set editor.command or $EDITOR")

	err = OpenEditor(
		context.Background(),
		"this-editor-should-not-exist-anywhere",
		"draft.md",
		nil,
		io.Discard,
		io.Discard,
	)
	require.ErrorContains(t, err, "was not found")
	assert.True(t, isEditorNotFound(&exec.Error{Err: exec.ErrNotFound}))
	assert.False(t, isEditorNotFound(errors.New("other error")))
}

func TestTask9b_PrepAndTemplateDisplayHelpers(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "skip-level", displayPrepRelationship("skip_level"))
	assert.Equal(t, "peer", displayPrepRelationship("peer"))

	sections := []*db.MeetingTemplateSection{
		{Name: "Wins"},
		{Name: "Risks"},
	}
	assert.Equal(t, "Wins, Risks", sectionList(sections))
	assert.Equal(
		t,
		`section "Missing" was not found. Valid sections: Wins, Risks`,
		missingSectionError(" Missing ", sections).Error(),
	)
}

func TestTask9b_StatusOrderingHelpers(t *testing.T) {
	t.Parallel()

	left := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	right := time.Date(2026, 4, 12, 9, 0, 0, 0, time.UTC)

	assert.Equal(t, 0, statusUrgencyOrder(StatusUrgencyNeedsAttention))
	assert.Equal(t, 1, statusUrgencyOrder(StatusUrgencyUpcoming))
	assert.Equal(t, 2, statusUrgencyOrder(StatusUrgencyOnTrack))
	assert.Equal(t, 3, statusUrgencyOrder(StatusUrgency("other")))

	assert.Equal(t, -1, compareStatusMeetingDates(&left, &right))
	assert.Equal(t, 1, compareStatusMeetingDates(nil, &right))
	assert.Equal(t, -1, compareStatusMeetingDates(&left, nil))
	assert.Equal(t, 0, compareStatusMeetingDates(nil, nil))
}

func TestTask9b_PrepServiceMissingSelfAndUnsupportedRelationship(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)

	t.Run("manager prep requires self record", func(t *testing.T) {
		svc := newPrepServiceWithClock(
			&stubPrepPeople{
				persons: []*db.Person{newPrepTestPerson("person-1", "Morgan Lee", "manager")},
			},
			&stubPrepGoals{},
			&stubPrepActions{},
			&stubPrepInitiatives{},
			&stubPrepGrowth{},
			&stubPrepNotes{},
			&stubPrepMeetings{},
			&stubPrepAgenda{},
			&stubPrepContext{},
			func() time.Time { return now },
		)

		_, err := svc.PrepPerson(context.Background(), "morgan")
		require.ErrorContains(t, err, "self record not found")
	})

	t.Run("unsupported relationship uses display name in error", func(t *testing.T) {
		svc := newPrepServiceWithClock(
			&stubPrepPeople{
				persons: []*db.Person{newPrepTestPerson("person-1", "Taylor Moss", "skip_partner")},
			},
			&stubPrepGoals{},
			&stubPrepActions{},
			&stubPrepInitiatives{},
			&stubPrepGrowth{},
			&stubPrepNotes{},
			&stubPrepMeetings{},
			&stubPrepAgenda{},
			&stubPrepContext{},
			func() time.Time { return now },
		)

		_, err := svc.PrepPerson(context.Background(), "taylor")
		require.ErrorContains(t, err, "prep for skip-partner relationships is not available yet")
	})
}

type task9bNoteRepo struct {
	resolvedID string
	resolveErr error
}

func (r *task9bNoteRepo) GetNote(context.Context, string) (*db.Note, error) {
	return nil, nil
}

func (r *task9bNoteRepo) ResolveNoteID(context.Context, string) (string, error) {
	return r.resolvedID, r.resolveErr
}

func TestTask9b_ResolveMeetingNoteIDBranches(t *testing.T) {
	t.Parallel()

	repo := &task9bNoteRepo{resolvedID: "11111111-e29b-41d4-a716-446655440000"}

	_, err := resolveMeetingNoteID(context.Background(), repo, "   ")
	require.ErrorContains(t, err, "note id is required")

	resolved, err := resolveMeetingNoteID(context.Background(), repo, "11111111")
	require.NoError(t, err)
	assert.Equal(t, repo.resolvedID, resolved)

	fullID := "22222222-e29b-41d4-a716-446655440000"
	resolved, err = resolveMeetingNoteID(context.Background(), repo, fullID)
	require.NoError(t, err)
	assert.Equal(t, fullID, resolved)
}

func TestTask9b_MeetingSectionList(t *testing.T) {
	t.Parallel()

	sections := []*db.MeetingRecordSection{
		{SectionName: "Catch-up"},
		{SectionName: "Actions"},
	}

	assert.Equal(t, "Catch-up, Actions", meetingSectionList(sections))
}

var _ sql.Scanner
