package core

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusService_BuildStatus_GroupsPeopleByRelationship(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	nextMeeting := func(value string) *time.Time {
		tm, err := time.Parse(goalDateLayout, value)
		require.NoError(t, err)
		return &tm
	}

	self := newPrepTestPerson("self-1", "Test User", "self")
	self.NextMeetingAt = nil
	report := newPrepTestPerson("person-1", "Alex Chen", "report")
	report.NextMeetingAt = nextMeeting("2026-04-12")
	manager := newPrepTestPerson("person-2", "Morgan Lee", "manager")
	manager.NextMeetingAt = nextMeeting("2026-04-16")
	skipLevel := newPrepTestPerson("person-3", "Dana Wu", "skip_level")
	skipLevel.NextMeetingAt = nextMeeting("2026-04-20")
	peer := newPrepTestPerson("person-4", "Priya Shah", "peer")

	svc := newStatusServiceWithClock(
		&stubStatusPeople{
			self:    self,
			persons: []*db.Person{report, manager, skipLevel, peer},
		},
		&stubStatusGoals{
			goalsByPerson: map[string][]*db.Goal{
				self.ID: {
					newPrepGoal("goal-self", self.ID, "Finish self review", "open", "2026-04-05", now.Add(-48*time.Hour)),
				},
				report.ID: {
					newPrepGoal("goal-report", report.ID, "Ship roadmap", "open", "2026-04-08", now.Add(-72*time.Hour)),
				},
			},
		},
		&stubStatusActions{
			actions: []*db.ActionItem{
				newPrepAction("action-self", self.ID, "Prepare talking points", "2026-04-06", now.Add(-48*time.Hour)),
				newPrepAction("action-report", report.ID, "Send follow-up", "2026-04-07", now.Add(-24*time.Hour)),
				func() *db.ActionItem {
					action := newPrepAction("action-manager", manager.ID, "Share career plan", "2026-04-04", now.Add(-24*time.Hour))
					action.OwnerKind = "self"
					return action
				}(),
			},
		},
		&stubStatusNotes{
			notesByPerson: map[string][]*db.Note{
				self.ID:    {newPrepNote("note-self", self.ID, "Self note", now.Add(-24*time.Hour))},
				report.ID:  {newPrepNote("note-report", report.ID, "Old note", now.AddDate(0, 0, -31))},
				manager.ID: {newPrepNote("note-manager", manager.ID, "Recent note", now.AddDate(0, 0, -2))},
			},
		},
		&stubStatusContext{
			birthdaysByPerson: map[string]*db.Birthday{
				report.ID: {Month: 4, Day: 20},
			},
		},
		func() time.Time { return now },
	)

	view, err := svc.BuildStatus(context.Background())
	require.NoError(t, err)

	require.NotNil(t, view.Self)
	assert.Equal(t, "Test User", view.Self.Person.Name)
	assert.Len(t, view.Self.Goals, 1)
	assert.Len(t, view.Self.OverdueActions, 1)
	assert.Equal(t, StatusUrgencyNeedsAttention, view.Self.Urgency)

	require.Len(t, view.RelationshipGroups, 4)
	assert.Equal(t, "report", view.RelationshipGroups[0].Relationship)
	assert.Equal(t, "manager", view.RelationshipGroups[1].Relationship)
	assert.Equal(t, "skip_level", view.RelationshipGroups[2].Relationship)
	assert.Equal(t, "peer", view.RelationshipGroups[3].Relationship)

	reportSummary := view.RelationshipGroups[0].People[0]
	assert.Equal(t, "Alex Chen", reportSummary.Person.Name)
	assert.Equal(t, 1, reportSummary.OverdueGoals)
	assert.Equal(t, 1, reportSummary.OverdueActions)
	require.NotNil(t, reportSummary.BirthdayReminder)
	assert.Equal(t, 10, reportSummary.BirthdayReminder.DaysUntil)
	require.NotNil(t, reportSummary.NoteGap)
	assert.Equal(t, 31, reportSummary.NoteGap.DaysSinceLastNote)
	assert.Equal(t, StatusUrgencyNeedsAttention, reportSummary.Urgency)

	managerSummary := view.RelationshipGroups[1].People[0]
	assert.Equal(t, "Morgan Lee", managerSummary.Person.Name)
	assert.Equal(t, 1, managerSummary.OverdueCommitments)
	assert.Equal(t, StatusUrgencyNeedsAttention, managerSummary.Urgency)

	skipLevelSummary := view.RelationshipGroups[2].People[0]
	assert.Equal(t, "Dana Wu", skipLevelSummary.Person.Name)
	assert.Equal(t, StatusUrgencyUpcoming, skipLevelSummary.Urgency)

	peerSummary := view.RelationshipGroups[3].People[0]
	assert.Equal(t, "Priya Shah", peerSummary.Person.Name)
	assert.Equal(t, StatusUrgencyNotScheduled, peerSummary.Urgency)
}

func TestStatusService_SourceFileStaysWithinTask6cBaseline(t *testing.T) {
	content, err := os.ReadFile("status_service.go")
	require.NoError(t, err)
	lineCount := strings.Count(string(content), "\n")
	assert.LessOrEqual(t, lineCount, 427)
}

func TestStatusService_BuildStatus_GroupsPeopleByUrgencyAndHandlesBoundaries(t *testing.T) {
	now := time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)
	nextMeeting := func(value string) *time.Time {
		tm, err := time.Parse(goalDateLayout, value)
		require.NoError(t, err)
		return &tm
	}

	self := newPrepTestPerson("self-1", "Test User", "self")
	reportNeedsAttention := newPrepTestPerson("person-1", "Alex Chen", "report")
	reportNeedsAttention.NextMeetingAt = nextMeeting("2027-01-03")
	reportUpcoming := newPrepTestPerson("person-2", "Jordan Kim", "report")
	reportUpcoming.NextMeetingAt = nextMeeting("2027-01-05")
	peerOnTrack := newPrepTestPerson("person-3", "Priya Shah", "peer")
	peerOnTrack.NextMeetingAt = nextMeeting("2027-02-15")
	managerNotScheduled := newPrepTestPerson("person-4", "Morgan Lee", "manager")

	svc := newStatusServiceWithClock(
		&stubStatusPeople{
			self:    self,
			persons: []*db.Person{reportNeedsAttention, reportUpcoming, peerOnTrack, managerNotScheduled},
		},
		&stubStatusGoals{
			goalsByPerson: map[string][]*db.Goal{
				reportUpcoming.ID: {
					newPrepGoal(
						"goal-upcoming",
						reportUpcoming.ID,
						"Review hiring plan",
						"open",
						"2027-01-08",
						now.Add(-24*time.Hour),
					),
				},
			},
		},
		&stubStatusActions{},
		&stubStatusNotes{
			notesByPerson: map[string][]*db.Note{
				reportNeedsAttention.ID: {newPrepNote("note-1", reportNeedsAttention.ID, "Recent note", now.AddDate(0, 0, -2))},
				reportUpcoming.ID:       {newPrepNote("note-2", reportUpcoming.ID, "Recent note", now.AddDate(0, 0, -2))},
				peerOnTrack.ID:          {newPrepNote("note-3", peerOnTrack.ID, "Recent note", now.AddDate(0, 0, -2))},
			},
		},
		&stubStatusContext{
			birthdaysByPerson: map[string]*db.Birthday{
				reportNeedsAttention.ID: {Month: 1, Day: 2},
				reportUpcoming.ID:       {Month: 1, Day: 12},
			},
		},
		func() time.Time { return now },
	)

	view, err := svc.BuildStatus(context.Background())
	require.NoError(t, err)

	require.Len(t, view.UrgencyGroups, 3)
	assert.Equal(t, StatusUrgencyNeedsAttention, view.UrgencyGroups[0].Bucket)
	assert.Equal(t, StatusUrgencyUpcoming, view.UrgencyGroups[1].Bucket)
	assert.Equal(t, StatusUrgencyNotScheduled, view.UrgencyGroups[2].Bucket)

	require.Len(t, view.UrgencyGroups[0].People, 1)
	assert.Equal(t, "Alex Chen", view.UrgencyGroups[0].People[0].Person.Name)
	require.NotNil(t, view.UrgencyGroups[0].People[0].BirthdayReminder)
	assert.Equal(t, 5, view.UrgencyGroups[0].People[0].BirthdayReminder.DaysUntil)

	require.Len(t, view.UrgencyGroups[1].People, 2)
	assert.Equal(t, "Jordan Kim", view.UrgencyGroups[1].People[0].Person.Name)
	assert.Equal(t, "Priya Shah", view.UrgencyGroups[1].People[1].Person.Name)

	require.Len(t, view.UrgencyGroups[2].People, 1)
	assert.Equal(t, "Morgan Lee", view.UrgencyGroups[2].People[0].Person.Name)
}

func TestStatusService_BuildStatus_ClassifiesOverdueNextMeetingAsNeedsAttention(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	nextMeeting := func(value string) *time.Time {
		tm, err := time.Parse(goalDateLayout, value)
		require.NoError(t, err)
		return &tm
	}

	self := newPrepTestPerson("self-1", "Test User", "self")
	overdue := newPrepTestPerson("person-1", "Alex Chen", "report")
	overdue.NextMeetingAt = nextMeeting("2026-04-09")
	upcoming := newPrepTestPerson("person-2", "Jordan Kim", "manager")
	upcoming.NextMeetingAt = nextMeeting("2026-04-14")
	notScheduled := newPrepTestPerson("person-3", "Priya Shah", "peer")

	svc := newStatusServiceWithClock(
		&stubStatusPeople{
			self:    self,
			persons: []*db.Person{overdue, upcoming, notScheduled},
		},
		&stubStatusGoals{},
		&stubStatusActions{},
		&stubStatusNotes{},
		&stubStatusContext{},
		func() time.Time { return now },
	)

	view, err := svc.BuildStatus(context.Background())
	require.NoError(t, err)

	require.Len(t, view.RelationshipGroups, 3)
	assert.Equal(t, StatusUrgencyNeedsAttention, view.RelationshipGroups[0].People[0].Urgency)
	assert.Equal(t, "Alex Chen", view.RelationshipGroups[0].People[0].Person.Name)

	require.Len(t, view.UrgencyGroups, 3)
	assert.Equal(t, StatusUrgencyNeedsAttention, view.UrgencyGroups[0].Bucket)
	require.Len(t, view.UrgencyGroups[0].People, 1)
	assert.Equal(t, "Alex Chen", view.UrgencyGroups[0].People[0].Person.Name)
	assert.Equal(t, StatusUrgencyUpcoming, view.UrgencyGroups[1].Bucket)
	assert.Equal(t, StatusUrgencyNotScheduled, view.UrgencyGroups[2].Bucket)
}

func TestStatusService_BuildStatus_FlagsOverdueOnboardingAsNeedsAttention(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	self := newPrepTestPerson("self-1", "Test User", "self")
	overdue := newPrepTestPerson("person-1", "Alex Chen", "report")
	current := newPrepTestPerson("person-2", "Jordan Kim", "manager")

	repo := &stubOnboardingRepo{
		plans: map[string]*db.OnboardingPlan{
			"person-1": {
				ID:           "plan-1",
				PersonID:     overdue.ID,
				PersonName:   overdue.Name,
				TemplateID:   "template-1",
				TemplateName: "new-grad",
				Status:       "active",
				CreatedAt:    now.Add(-24 * time.Hour),
			},
			"person-2": {
				ID:           "plan-2",
				PersonID:     current.ID,
				PersonName:   current.Name,
				TemplateID:   "template-1",
				TemplateName: "new-grad",
				Status:       "active",
				CreatedAt:    now.Add(-24 * time.Hour),
			},
		},
		planMilestones: map[string][]*db.OnboardingMilestone{
			"plan-1": {
				newOnboardingPlanMilestoneFixture(
					"milestone-1", "plan-1", "Meet mentor", "Relationships", "2026-04-05", "pending", 1,
				),
			},
			"plan-2": {
				newOnboardingPlanMilestoneFixture(
					"milestone-2", "plan-2", "Ship first fix", "Technical", "2026-04-14", "pending", 1,
				),
			},
		},
	}

	svc := newStatusServiceWithClockAndOnboarding(
		&stubStatusPeople{
			self:    self,
			persons: []*db.Person{overdue, current},
		},
		&stubStatusGoals{},
		&stubStatusActions{},
		&stubStatusNotes{},
		&stubStatusContext{},
		repo,
		func() time.Time { return now },
	)

	view, err := svc.BuildStatus(context.Background())
	require.NoError(t, err)

	require.Len(t, view.RelationshipGroups, 2)
	reportSummary := view.RelationshipGroups[0].People[0]
	assert.Equal(t, "Alex Chen", reportSummary.Person.Name)
	assert.Equal(t, 1, reportSummary.OverdueOnboardingMilestones)
	assert.Equal(t, StatusUrgencyNeedsAttention, reportSummary.Urgency)

	managerSummary := view.RelationshipGroups[1].People[0]
	assert.Equal(t, "Jordan Kim", managerSummary.Person.Name)
	assert.Zero(t, managerSummary.OverdueOnboardingMilestones)
	assert.Equal(t, StatusUrgencyNotScheduled, managerSummary.Urgency)
	assert.Equal(t, 1, repo.batchPlanLoads)
	assert.Equal(t, 1, repo.batchMilestoneLoads)
}

type stubStatusPeople struct {
	self    *db.Person
	persons []*db.Person
}

func (r *stubStatusPeople) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	if relationship == "self" && r.self != nil {
		return clonePrepPerson(r.self), nil
	}
	for _, person := range r.persons {
		if person.Relationship == relationship {
			return clonePrepPerson(person), nil
		}
	}
	return nil, nil
}

func (r *stubStatusPeople) ListPersons(_ context.Context, includeInactive bool) ([]*db.Person, error) {
	out := make([]*db.Person, 0, len(r.persons))
	for _, person := range r.persons {
		if !includeInactive && person.Status != "active" {
			continue
		}
		out = append(out, clonePrepPerson(person))
	}
	return out, nil
}

type stubStatusGoals struct {
	goalsByPerson map[string][]*db.Goal
}

func (r *stubStatusGoals) ListGoalsByPerson(_ context.Context, personID string) ([]*db.Goal, error) {
	return clonePrepGoals(r.goalsByPerson[personID]), nil
}

type stubStatusActions struct {
	actions []*db.ActionItem
}

func (r *stubStatusActions) ListOpenActions(_ context.Context) ([]*db.ActionItem, error) {
	return clonePrepActions(r.actions), nil
}

type stubStatusNotes struct {
	notesByPerson map[string][]*db.Note
}

func (r *stubStatusNotes) ListNotesByPerson(_ context.Context, personID string) ([]*db.Note, error) {
	return clonePrepNotes(r.notesByPerson[personID]), nil
}

type stubStatusContext struct {
	birthdaysByPerson map[string]*db.Birthday
}

func (r *stubStatusContext) GetBirthday(_ context.Context, personID string) (*db.Birthday, error) {
	birthday := r.birthdaysByPerson[personID]
	if birthday == nil {
		return nil, nil
	}
	copy := *birthday
	if birthday.Year != nil {
		year := *birthday.Year
		copy.Year = &year
	}
	return &copy, nil
}
