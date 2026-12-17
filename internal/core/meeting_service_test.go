package core

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMeetingService_CreateMeeting_ResolvesTemplateAndUpdatesNextMeeting(t *testing.T) {
	svc, deps := newMeetingServiceForTest()

	created, err := svc.CreateMeeting(context.Background(), CreateMeetingInput{
		PersonRef: "alex",
		Date:      "2026-04-10",
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	assert.Equal(t, "Alex Chen", created.Person.Name)
	assert.Equal(t, "default", created.Meeting.TemplateName)
	assert.Equal(t, "person-1", deps.templates.lastPersonID)
	assert.Empty(t, deps.templates.lastOverrideName)
	require.Len(t, deps.meetings.insertedSections, 2)
	assert.Equal(t, "", deps.meetings.insertedSections[0].Content)
	require.NotNil(t, deps.people.updatedPerson)
	require.NotNil(t, deps.people.updatedPerson.NextMeetingAt)
	assert.Equal(t, "2026-04-17", deps.people.updatedPerson.NextMeetingAt.UTC().Format(goalDateLayout))

	deps.people.updatedPerson = nil
	created, err = svc.CreateMeeting(context.Background(), CreateMeetingInput{
		PersonRef:    "alex",
		TemplateName: "career",
		Date:         "2026-04-11",
	})
	require.NoError(t, err)
	assert.Equal(t, "career", created.Meeting.TemplateName)
	assert.Equal(t, "career", deps.templates.lastOverrideName)
	require.NotNil(t, deps.people.updatedPerson)
	require.NotNil(t, deps.people.updatedPerson.NextMeetingAt)
	assert.Equal(t, "2026-04-18", deps.people.updatedPerson.NextMeetingAt.UTC().Format(goalDateLayout))
}

func TestMeetingService_CreateMeeting_UpdatesNextMeetingFromMeetingDate(t *testing.T) {
	parseDate := func(value string) *time.Time {
		t.Helper()
		parsed, err := time.Parse(goalDateLayout, value)
		require.NoError(t, err)
		return &parsed
	}

	testCases := []struct {
		name      string
		cadence   *int
		priorDate *time.Time
		wantDate  string
		updated   bool
	}{
		{
			name:     "no prior next meeting date",
			cadence:  intPtr(7),
			wantDate: "2026-04-17",
			updated:  true,
		},
		{
			name:      "prior future next meeting date",
			cadence:   intPtr(7),
			priorDate: parseDate("2026-04-25"),
			wantDate:  "2026-04-17",
			updated:   true,
		},
		{
			name:      "prior past next meeting date",
			cadence:   intPtr(7),
			priorDate: parseDate("2026-04-02"),
			wantDate:  "2026-04-17",
			updated:   true,
		},
		{
			name:      "no cadence keeps existing behavior",
			priorDate: parseDate("2026-04-25"),
			updated:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc, deps := newMeetingServiceForTest()
			deps.people.persons[0].MeetingCadenceDays = tc.cadence
			deps.people.persons[0].NextMeetingAt = tc.priorDate

			_, err := svc.CreateMeeting(context.Background(), CreateMeetingInput{
				PersonRef: "alex",
				Date:      "2026-04-10",
			})
			require.NoError(t, err)

			if !tc.updated {
				assert.Nil(t, deps.people.updatedPerson)
				return
			}

			require.NotNil(t, deps.people.updatedPerson)
			require.NotNil(t, deps.people.updatedPerson.NextMeetingAt)
			assert.Equal(t, tc.wantDate, deps.people.updatedPerson.NextMeetingAt.UTC().Format(goalDateLayout))
		})
	}
}

func TestMeetingService_GenerateDraft(t *testing.T) {
	t.Run("uses default template without prep snapshot", func(t *testing.T) {
		svc, deps := newMeetingServiceForTest()

		draft, err := svc.GenerateDraft(context.Background(), MeetingDraftInput{
			PersonRef: "alex",
			Date:      "2026-04-10",
		})
		require.NoError(t, err)
		require.NotNil(t, draft)
		assert.Equal(t, "Alex Chen", draft.Person.Name)
		assert.Equal(t, "2026-04-10", draft.Date)
		assert.Equal(t, "default", draft.Template.Name)
		assert.Equal(t, "person-1", deps.templates.lastPersonID)
		assert.Empty(t, deps.templates.lastOverrideName)
		assert.NotContains(t, draft.Content, "Prep Snapshot")
		assert.Equal(t, 0, deps.prep.calls)
	})

	t.Run("injects prep snapshot and honors explicit template", func(t *testing.T) {
		svc, deps := newMeetingServiceForTest()
		deps.prep.snapshot = "> Prep Snapshot\n> Topics to Raise:\n> - Ask about staffing"

		draft, err := svc.GenerateDraft(context.Background(), MeetingDraftInput{
			PersonRef:    "alex",
			TemplateName: "career",
			Date:         "2026-04-11",
			FromPrep:     true,
		})
		require.NoError(t, err)
		require.NotNil(t, draft)
		assert.Equal(t, "career", draft.Template.Name)
		assert.Equal(t, "career", deps.templates.lastOverrideName)
		assert.Equal(t, 1, deps.prep.calls)
		assert.Equal(t, "alex", deps.prep.lastPersonRef)
		assert.Contains(t, draft.Content, "> Prep Snapshot")
		assert.Contains(t, draft.Content, "## Goal")
		assert.Less(t, strings.Index(draft.Content, "> Prep Snapshot"), strings.Index(draft.Content, "## Goal"))
	})
}

func TestMeetingService_GenerateDraft_ReturnsPrepError(t *testing.T) {
	svc, deps := newMeetingServiceForTest()
	deps.prep.err = fmt.Errorf("prep snapshot failed")

	draft, err := svc.GenerateDraft(context.Background(), MeetingDraftInput{
		PersonRef: "alex",
		FromPrep:  true,
	})
	require.Error(t, err)
	assert.Nil(t, draft)
	assert.ErrorContains(t, err, "generate meeting draft")
	assert.ErrorContains(t, err, "prep snapshot failed")
	assert.Equal(t, 1, deps.prep.calls)
}

func TestMeetingService_ViewAndUpdateMeeting_ResolvesShortIDAndValidatesSections(t *testing.T) {
	svc, deps := newMeetingServiceForTest()

	view, err := svc.ViewMeeting(context.Background(), "22222222")
	require.NoError(t, err)
	require.NotNil(t, view)
	assert.Equal(t, "Alex Chen", view.Meeting.PersonName)
	assert.Equal(t, "Carry over from earlier meeting", view.CarryOverActions[0].Action.Description)
	assert.Equal(t, "22222222", deps.meetings.lastResolvedPrefix)

	updated, err := svc.UpdateMeetingSection(context.Background(), UpdateMeetingSectionInput{
		MeetingID: "22222222",
		Name:      "catch-up / personal",
		Content:   "Discussed growth areas",
	})
	require.NoError(t, err)
	assert.Equal(t, "Discussed growth areas", updated.Content)
	assert.Equal(
		t,
		"Discussed growth areas",
		deps.meetings.sectionsByMeeting["55555555-e29b-41d4-a716-446655440000"][0].Content,
	)

	_, err = svc.UpdateMeetingSection(context.Background(), UpdateMeetingSectionInput{
		MeetingID: "22222222",
		Name:      "missing",
		Content:   "nope",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Valid sections")

	updatedMeeting, err := svc.UpdateMeetingSummary(context.Background(), "22222222", "Aligned on roadmap")
	require.NoError(t, err)
	assert.Equal(t, "Aligned on roadmap", updatedMeeting.Meeting.Summary)
}

func TestMeetingService_CreateMeetingActionAndLinkNote(t *testing.T) {
	svc, deps := newMeetingServiceForTest()

	result, err := svc.CreateMeetingAction(context.Background(), CreateMeetingActionInput{
		MeetingID:      "22222222",
		Description:    "Send follow-up summary",
		OwnerKind:      "",
		OwnerPersonRef: "",
		DueDate:        "2026-04-20",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "meeting", result.Action.SourceType)
	assert.Equal(t, "55555555-e29b-41d4-a716-446655440000", result.Action.SourceID)
	assert.Equal(t, "manager", result.Action.OwnerKind)
	assert.Equal(t, "Alex Chen", result.Person.Name)

	link, err := svc.LinkNote(context.Background(), "22222222", "33333333")
	require.NoError(t, err)
	require.NotNil(t, link)
	assert.Equal(t, "33333333-e29b-41d4-a716-446655440000", deps.meetings.lastLinkedNoteID)
	assert.Equal(t, "55555555-e29b-41d4-a716-446655440000", deps.meetings.lastLinkedMeetingID)

	_, err = svc.LinkNote(context.Background(), "22222222", "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "note")
}

func newMeetingServiceForTest() (*MeetingService, *meetingServiceDeps) {
	deps := &meetingServiceDeps{
		people: &stubMeetingPeople{
			self: newMeetingTestPerson("self-1", "Test User", "self", nil),
			persons: []*db.Person{
				newMeetingTestPerson("person-1", "Alex Chen", "report", intPtr(7)),
			},
		},
		templates: &stubMeetingTemplates{
			template: &db.MeetingTemplate{
				ID:   "template-1",
				Name: "default",
				Sections: []*db.MeetingTemplateSection{
					{ID: "section-1", TemplateID: "template-1", Name: "Catch-up / Personal", SortOrder: 1},
					{ID: "section-2", TemplateID: "template-1", Name: "Action Items", SortOrder: 2},
				},
			},
			overrideTemplate: &db.MeetingTemplate{
				ID:   "template-2",
				Name: "career",
				Sections: []*db.MeetingTemplateSection{
					{ID: "section-3", TemplateID: "template-2", Name: "Goal", SortOrder: 1},
				},
			},
		},
		notes: &stubMeetingNotes{
			note: &db.Note{
				ID:         "33333333-e29b-41d4-a716-446655440000",
				Content:    "Follow up on delivery themes",
				Visibility: "private",
				CreatedAt:  fixedMeetingNow(),
				UpdatedAt:  fixedMeetingNow(),
			},
		},
		actions: &stubMeetingActions{},
		prep:    &stubMeetingPrep{},
	}
	deps.meetings = &stubMeetingRepo{
		meetings: map[string]*db.MeetingRecord{
			"55555555-e29b-41d4-a716-446655440000": {
				ID:           "55555555-e29b-41d4-a716-446655440000",
				PersonID:     "person-1",
				PersonName:   "Alex Chen",
				TemplateName: "default",
				TemplateSnapshot: []db.MeetingTemplateSnapshotSection{
					{Name: "Catch-up / Personal", SortOrder: 1},
					{Name: "Action Items", SortOrder: 2},
				},
				MeetingDate: "2026-04-17",
				CreatedAt:   fixedMeetingNow(),
				UpdatedAt:   fixedMeetingNow(),
			},
		},
		sectionsByMeeting: map[string][]*db.MeetingRecordSection{
			"55555555-e29b-41d4-a716-446655440000": {
				{
					ID:          "mrs-1",
					MeetingID:   "55555555-e29b-41d4-a716-446655440000",
					SectionName: "Catch-up / Personal",
					SortOrder:   1,
				},
				{
					ID:          "mrs-2",
					MeetingID:   "55555555-e29b-41d4-a716-446655440000",
					SectionName: "Action Items",
					SortOrder:   2,
				},
			},
		},
		carryOverByMeeting: map[string][]*db.ActionItem{
			"55555555-e29b-41d4-a716-446655440000": {
				{
					ID:          "carry-1",
					PersonID:    "person-1",
					PersonName:  "Alex Chen",
					Description: "Carry over from earlier meeting",
					OwnerKind:   "manager",
					Status:      "open",
					CreatedAt:   fixedMeetingNow(),
					UpdatedAt:   fixedMeetingNow(),
				},
			},
		},
	}

	return newMeetingServiceWithClockAndPrep(
		deps.people,
		deps.meetings,
		deps.templates,
		deps.actions,
		deps.notes,
		deps.prep,
		func() time.Time { return fixedMeetingNow() },
	), deps
}

type meetingServiceDeps struct {
	people    *stubMeetingPeople
	meetings  *stubMeetingRepo
	templates *stubMeetingTemplates
	actions   *stubMeetingActions
	notes     *stubMeetingNotes
	prep      *stubMeetingPrep
}

type stubMeetingPeople struct {
	self          *db.Person
	persons       []*db.Person
	updatedPerson *db.Person
}

func (r *stubMeetingPeople) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	if relationship == "self" && r.self != nil {
		return cloneMeetingPerson(r.self), nil
	}
	for _, person := range r.persons {
		if person.Relationship == relationship {
			return cloneMeetingPerson(person), nil
		}
	}
	return nil, nil
}

func (r *stubMeetingPeople) ListPersons(_ context.Context, includeInactive bool) ([]*db.Person, error) {
	out := make([]*db.Person, 0, len(r.persons))
	for _, person := range r.persons {
		if !includeInactive && person.Status != "active" {
			continue
		}
		out = append(out, cloneMeetingPerson(person))
	}
	return out, nil
}

func (r *stubMeetingPeople) UpdatePerson(_ context.Context, person *db.Person, history []*db.PersonHistory) error {
	_ = history
	r.updatedPerson = cloneMeetingPerson(person)
	for i, existing := range r.persons {
		if existing.ID == person.ID {
			r.persons[i] = cloneMeetingPerson(person)
			return nil
		}
	}
	if r.self != nil && r.self.ID == person.ID {
		r.self = cloneMeetingPerson(person)
	}
	return nil
}

type stubMeetingTemplates struct {
	template         *db.MeetingTemplate
	overrideTemplate *db.MeetingTemplate
	lastPersonID     string
	lastOverrideName string
}

func (r *stubMeetingTemplates) ResolveTemplate(
	_ context.Context,
	personID string,
	overrideName string,
) (*db.MeetingTemplate, error) {
	r.lastPersonID = personID
	r.lastOverrideName = overrideName
	if overrideName == "career" {
		return cloneMeetingTemplate(r.overrideTemplate), nil
	}
	return cloneMeetingTemplate(r.template), nil
}

type stubMeetingRepo struct {
	meetings            map[string]*db.MeetingRecord
	sectionsByMeeting   map[string][]*db.MeetingRecordSection
	carryOverByMeeting  map[string][]*db.ActionItem
	insertedSections    []*db.MeetingRecordSection
	lastResolvedPrefix  string
	lastLinkedMeetingID string
	lastLinkedNoteID    string
}

func (r *stubMeetingRepo) InsertMeeting(
	_ context.Context,
	meeting *db.MeetingRecord,
	sections []*db.MeetingRecordSection,
) error {
	r.meetings[meeting.ID] = cloneMeetingRecord(meeting)
	r.sectionsByMeeting[meeting.ID] = cloneMeetingSections(sections)
	r.insertedSections = cloneMeetingSections(sections)
	return nil
}

func (r *stubMeetingRepo) ListMeetingsByPerson(_ context.Context, personID string) ([]*db.MeetingRecord, error) {
	var out []*db.MeetingRecord
	for _, meeting := range r.meetings {
		if meeting.PersonID == personID {
			out = append(out, cloneMeetingRecord(meeting))
		}
	}
	return out, nil
}

func (r *stubMeetingRepo) GetMeeting(_ context.Context, meetingID string) (*db.MeetingRecord, error) {
	meeting, ok := r.meetings[meetingID]
	if !ok {
		return nil, nil
	}
	return cloneMeetingRecord(meeting), nil
}

func (r *stubMeetingRepo) ResolveMeetingID(_ context.Context, prefix string) (string, error) {
	r.lastResolvedPrefix = prefix
	if prefix == "22222222" {
		return "55555555-e29b-41d4-a716-446655440000", nil
	}
	return "", fmt.Errorf("meeting %q was not found", prefix)
}

func (r *stubMeetingRepo) ListMeetingSections(_ context.Context, meetingID string) ([]*db.MeetingRecordSection, error) {
	return cloneMeetingSections(r.sectionsByMeeting[meetingID]), nil
}

func (r *stubMeetingRepo) UpdateMeetingSection(_ context.Context, section *db.MeetingRecordSection) error {
	sections := r.sectionsByMeeting[section.MeetingID]
	for i, existing := range sections {
		if existing.ID == section.ID {
			copy := *section
			sections[i] = &copy
			r.sectionsByMeeting[section.MeetingID] = sections
			return nil
		}
	}
	return fmt.Errorf("section %s not found", section.ID)
}

func (r *stubMeetingRepo) UpdateMeetingSummary(
	_ context.Context,
	meetingID string,
	summary string,
	updatedAt time.Time,
) error {
	meeting := r.meetings[meetingID]
	meeting.Summary = summary
	meeting.UpdatedAt = updatedAt
	return nil
}

func (r *stubMeetingRepo) ListCarryOverActions(
	_ context.Context,
	personID string,
	meetingID string,
	meetingDate string,
) ([]*db.ActionItem, error) {
	_, _ = personID, meetingDate
	return cloneMeetingActions(r.carryOverByMeeting[meetingID]), nil
}

func (r *stubMeetingRepo) LinkNoteToMeeting(_ context.Context, noteID string, meetingID string) error {
	r.lastLinkedNoteID = noteID
	r.lastLinkedMeetingID = meetingID
	return nil
}

func (r *stubMeetingRepo) ListLinkedNotes(_ context.Context, meetingID string) ([]*db.Note, error) {
	_ = meetingID
	return nil, nil
}

type stubMeetingActions struct {
	inserted *db.ActionItem
}

func (r *stubMeetingActions) InsertAction(_ context.Context, action *db.ActionItem) error {
	copy := *action
	r.inserted = &copy
	return nil
}

type stubMeetingNotes struct {
	note *db.Note
}

func (r *stubMeetingNotes) GetNote(_ context.Context, noteID string) (*db.Note, error) {
	if r.note != nil && r.note.ID == noteID {
		copy := *r.note
		return &copy, nil
	}
	return nil, nil
}

func (r *stubMeetingNotes) ResolveNoteID(_ context.Context, prefix string) (string, error) {
	if prefix == "33333333" {
		return "33333333-e29b-41d4-a716-446655440000", nil
	}
	return "", fmt.Errorf("note id prefix %q not found", prefix)
}

type stubMeetingPrep struct {
	snapshot      string
	err           error
	calls         int
	lastPersonRef string
}

func (r *stubMeetingPrep) BuildMeetingPrepSnapshot(
	_ context.Context,
	personRef string,
) (string, error) {
	r.calls++
	r.lastPersonRef = personRef
	if r.err != nil {
		return "", r.err
	}
	return r.snapshot, nil
}

func fixedMeetingNow() time.Time {
	return time.Date(2026, 4, 3, 11, 0, 0, 0, time.UTC)
}

func newMeetingTestPerson(id string, name string, relationship string, cadence *int) *db.Person {
	return &db.Person{
		ID:                 id,
		Name:               name,
		Relationship:       relationship,
		Status:             "active",
		MeetingCadenceDays: cadence,
		CreatedAt:          fixedMeetingNow(),
		UpdatedAt:          fixedMeetingNow(),
	}
}

func cloneMeetingPerson(person *db.Person) *db.Person {
	if person == nil {
		return nil
	}
	copy := *person
	if person.NextMeetingAt != nil {
		nextMeeting := *person.NextMeetingAt
		copy.NextMeetingAt = &nextMeeting
	}
	if person.MeetingCadenceDays != nil {
		cadence := *person.MeetingCadenceDays
		copy.MeetingCadenceDays = &cadence
	}
	return &copy
}

func cloneMeetingTemplate(tmpl *db.MeetingTemplate) *db.MeetingTemplate {
	if tmpl == nil {
		return nil
	}
	copy := *tmpl
	copy.Sections = make([]*db.MeetingTemplateSection, 0, len(tmpl.Sections))
	for _, section := range tmpl.Sections {
		sectionCopy := *section
		copy.Sections = append(copy.Sections, &sectionCopy)
	}
	return &copy
}

func cloneMeetingRecord(meeting *db.MeetingRecord) *db.MeetingRecord {
	if meeting == nil {
		return nil
	}
	copy := *meeting
	copy.TemplateSnapshot = append([]db.MeetingTemplateSnapshotSection(nil), meeting.TemplateSnapshot...)
	return &copy
}

func cloneMeetingSections(sections []*db.MeetingRecordSection) []*db.MeetingRecordSection {
	out := make([]*db.MeetingRecordSection, 0, len(sections))
	for _, section := range sections {
		copy := *section
		out = append(out, &copy)
	}
	return out
}

func cloneMeetingActions(actions []*db.ActionItem) []*db.ActionItem {
	out := make([]*db.ActionItem, 0, len(actions))
	for _, action := range actions {
		copy := *action
		out = append(out, &copy)
	}
	return out
}

func intPtr(v int) *int {
	return &v
}
