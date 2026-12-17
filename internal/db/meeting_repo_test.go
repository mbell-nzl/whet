package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMeetingRepo_CreateViewListUpdateAndLinking(t *testing.T) {
	conn := testutil.NewTestDB(t)
	ctx := context.Background()
	now := time.Date(2026, 4, 3, 9, 0, 0, 0, time.UTC)

	personRepo := db.NewPersonRepository(conn)
	meetingRepo := db.NewMeetingRepository(conn)
	actionRepo := db.NewActionRepository(conn)
	noteRepo := db.NewNoteRepository(conn)

	seedMeetingPeople(t, ctx, personRepo, now)

	firstMeeting := &db.MeetingRecord{
		ID:           "11111111-e29b-41d4-a716-446655440000",
		PersonID:     "person-1",
		PersonName:   "Alex Chen",
		TemplateName: "default",
		TemplateSnapshot: []db.MeetingTemplateSnapshotSection{
			{Name: "Catch-up / Personal", SortOrder: 1},
			{Name: "Action Items", SortOrder: 2},
		},
		MeetingDate: "2026-04-10",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	secondMeeting := &db.MeetingRecord{
		ID:           "22222222-e29b-41d4-a716-446655440000",
		PersonID:     "person-1",
		PersonName:   "Alex Chen",
		TemplateName: "default",
		TemplateSnapshot: []db.MeetingTemplateSnapshotSection{
			{Name: "Catch-up / Personal", SortOrder: 1},
			{Name: "Action Items", SortOrder: 2},
		},
		MeetingDate: "2026-04-17",
		CreatedAt:   now.Add(time.Hour),
		UpdatedAt:   now.Add(time.Hour),
	}

	require.NoError(t, meetingRepo.InsertMeeting(ctx, firstMeeting, []*db.MeetingRecordSection{
		{
			ID:          uuid.NewString(),
			MeetingID:   firstMeeting.ID,
			SectionName: "Catch-up / Personal",
			SortOrder:   1,
		},
		{
			ID:          uuid.NewString(),
			MeetingID:   firstMeeting.ID,
			SectionName: "Action Items",
			SortOrder:   2,
		},
	}))
	require.NoError(t, meetingRepo.InsertMeeting(ctx, secondMeeting, []*db.MeetingRecordSection{
		{
			ID:          uuid.NewString(),
			MeetingID:   secondMeeting.ID,
			SectionName: "Catch-up / Personal",
			SortOrder:   1,
		},
		{
			ID:          uuid.NewString(),
			MeetingID:   secondMeeting.ID,
			SectionName: "Action Items",
			SortOrder:   2,
		},
	}))

	meetings, err := meetingRepo.ListMeetingsByPerson(ctx, "person-1")
	require.NoError(t, err)
	require.Len(t, meetings, 2)
	assert.Equal(t, secondMeeting.ID, meetings[0].ID)
	assert.Equal(t, firstMeeting.ID, meetings[1].ID)

	got, err := meetingRepo.GetMeeting(ctx, secondMeeting.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Alex Chen", got.PersonName)
	assert.Equal(t, "default", got.TemplateName)
	require.Len(t, got.TemplateSnapshot, 2)

	sections, err := meetingRepo.ListMeetingSections(ctx, secondMeeting.ID)
	require.NoError(t, err)
	require.Len(t, sections, 2)
	assert.Equal(t, "Catch-up / Personal", sections[0].SectionName)

	resolvedID, err := meetingRepo.ResolveMeetingID(ctx, "22222222")
	require.NoError(t, err)
	assert.Equal(t, secondMeeting.ID, resolvedID)

	sections[0].Content = "Discussed roadmap risks"
	require.NoError(t, meetingRepo.UpdateMeetingSection(ctx, sections[0]))
	require.NoError(
		t,
		meetingRepo.UpdateMeetingSummary(
			ctx,
			secondMeeting.ID,
			"Aligned on next quarter",
			now.Add(2*time.Hour),
		),
	)

	got, err = meetingRepo.GetMeeting(ctx, secondMeeting.ID)
	require.NoError(t, err)
	assert.Equal(t, "Aligned on next quarter", got.Summary)

	sections, err = meetingRepo.ListMeetingSections(ctx, secondMeeting.ID)
	require.NoError(t, err)
	assert.Equal(t, "Discussed roadmap risks", sections[0].Content)

	note := &db.Note{
		ID:         "33333333-e29b-41d4-a716-446655440000",
		Content:    "Strong delivery follow-up",
		Visibility: "private",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	require.NoError(t, noteRepo.InsertPersonNote(ctx, note, "person-1"))
	require.NoError(t, meetingRepo.LinkNoteToMeeting(ctx, note.ID, secondMeeting.ID))
	require.NoError(t, meetingRepo.LinkNoteToMeeting(ctx, note.ID, secondMeeting.ID))

	linkedNotes, err := meetingRepo.ListLinkedNotes(ctx, secondMeeting.ID)
	require.NoError(t, err)
	require.Len(t, linkedNotes, 1)
	assert.Equal(t, note.ID, linkedNotes[0].ID)

	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "44444444-e29b-41d4-a716-446655440000",
		PersonID:    "person-1",
		Description: "Carry over from first meeting",
		OwnerKind:   "manager",
		Status:      "open",
		SourceType:  "meeting",
		SourceID:    firstMeeting.ID,
		CreatedAt:   now.Add(30 * time.Minute),
		UpdatedAt:   now.Add(30 * time.Minute),
	}))
	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "55555555-e29b-41d4-a716-446655440000",
		PersonID:    "person-1",
		Description: "Standalone prep follow-up",
		OwnerKind:   "manager",
		Status:      "open",
		CreatedAt:   now.Add(45 * time.Minute),
		UpdatedAt:   now.Add(45 * time.Minute),
	}))
	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "66666666-e29b-41d4-a716-446655440000",
		PersonID:    "person-1",
		Description: "Created after the second meeting",
		OwnerKind:   "manager",
		Status:      "open",
		CreatedAt:   now.Add(24 * time.Hour * 20),
		UpdatedAt:   now.Add(24 * time.Hour * 20),
	}))
	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "77777777-e29b-41d4-a716-446655440000",
		PersonID:    "person-1",
		Description: "Completed carry-over",
		OwnerKind:   "manager",
		Status:      "completed",
		SourceType:  "meeting",
		SourceID:    firstMeeting.ID,
		CreatedAt:   now.Add(20 * time.Minute),
		UpdatedAt:   now.Add(20 * time.Minute),
	}))

	carryOver, err := meetingRepo.ListCarryOverActions(ctx, "person-1", secondMeeting.ID, secondMeeting.MeetingDate)
	require.NoError(t, err)
	require.Len(t, carryOver, 2)
	assert.Equal(t, "Carry over from first meeting", carryOver[0].Description)
	assert.Equal(t, "Standalone prep follow-up", carryOver[1].Description)
}

func TestMeetingRepo_GetMeeting_NotFound(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewMeetingRepository(conn)

	meeting, err := repo.GetMeeting(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, meeting)
}

func seedMeetingPeople(
	t *testing.T,
	ctx context.Context,
	repo db.PersonRepository,
	now time.Time,
) {
	t.Helper()

	cadence := 7
	for _, person := range []db.Person{
		{
			ID:           "self-1",
			Name:         "Test User",
			Relationship: "self",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:                 "person-1",
			Name:               "Alex Chen",
			Relationship:       "report",
			Status:             "active",
			MeetingCadenceDays: &cadence,
			CreatedAt:          now,
			UpdatedAt:          now,
		},
	} {
		person := person
		require.NoError(t, repo.InsertPerson(ctx, &person))
	}
}
