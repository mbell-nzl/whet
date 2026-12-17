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

func TestPrepService_PrepPerson_ReportBuildsFullSummary(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	svc := newPrepServiceWithClock(
		&stubPrepPeople{
			self: newPrepTestPerson("self-1", "Test User", "self"),
			persons: []*db.Person{
				newPrepTestPerson("person-1", "Alex Chen", "report"),
			},
		},
		&stubPrepGoals{
			goalsByPerson: map[string][]*db.Goal{
				"person-1": {
					newPrepGoal("goal-1", "person-1", "Ship roadmap", "open", "2026-04-05", now.Add(-96*time.Hour)),
					newPrepGoal("goal-2", "person-1", "Close hiring loop", "in_progress", "2026-04-18", now.Add(-48*time.Hour)),
					newPrepGoal("goal-3", "person-1", "Archived", "completed", "2026-04-02", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepActions{
			actionsByPerson: map[string][]*db.ActionItem{
				"person-1": {
					newPrepAction("action-1", "person-1", "Follow up on rollout", "2026-04-01", now.Add(-72*time.Hour)),
					newPrepAction("action-2", "person-1", "Book feedback session", "", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepInitiatives{
			initiativesByPerson: map[string][]*db.Initiative{
				"person-1": {
					newPrepInitiative("init-1", "Payments migration", "active", now.Add(-24*time.Hour)),
					newPrepInitiative("init-2", "Legacy cleanup", "paused", now.Add(-48*time.Hour)),
				},
			},
		},
		&stubPrepGrowth{
			profilesByPerson: map[string]*GrowthProfileView{
				"person-1": {
					PersonID: "person-1",
					Latest: []*GrowthAssessmentView{
						{
							ID:          "assess-1",
							PersonID:    "person-1",
							DimensionID: "dim-1",
							Rating:      4,
							Note:        "Stronger architecture framing",
							AssessedAt:  now.Add(-48 * time.Hour),
						},
					},
				},
			},
		},
		&stubPrepNotes{
			notesByPerson: map[string][]*db.Note{
				"person-1": {
					newPrepNote("note-1", "person-1", "Captured follow-up from 1:1", now.Add(-12*time.Hour)),
					newPrepNote("note-2", "person-1", "Old retrospective note", now.AddDate(0, 0, -25)),
				},
			},
		},
		&stubPrepMeetings{
			meetingsByPerson: map[string][]*db.MeetingRecord{
				"person-1": {
					newPrepMeeting("meeting-1", "person-1", "Alex Chen", "2026-04-01", "Aligned on roadmap", now.AddDate(0, 0, -9)),
				},
			},
		},
		&stubPrepAgenda{
			itemsByPerson: map[string][]*db.AgendaItem{
				"person-1": {
					newPrepTopic("topic-1", "person-1", "Ask about roadmap priorities", "open", now.AddDate(0, 0, -2)),
					newPrepTopic("topic-2", "person-1", "Follow up on staffing", "deferred", now.AddDate(0, 0, -1)),
				},
			},
		},
		&stubPrepContext{
			birthdaysByPerson: map[string]*db.Birthday{
				"person-1": {Month: 4, Day: 15},
			},
		},
		func() time.Time { return now },
	)

	summary, err := svc.PrepPerson(context.Background(), "alex")
	require.NoError(t, err)
	require.NotNil(t, summary)

	assert.Equal(t, "Alex Chen", summary.Person.Name)
	assert.Equal(t, "report", summary.Relationship)
	assert.Len(t, summary.Goals, 2)
	assert.Equal(t, DueStateOverdue, summary.Goals[0].DueState)
	assert.Equal(t, DueStateApproachingDue, summary.Goals[1].DueState)
	assert.Len(t, summary.Actions, 2)
	assert.Equal(t, ActionUrgencyOverdue, summary.Actions[0].Urgency)
	require.NotNil(t, summary.Growth)
	require.Len(t, summary.Growth.Latest, 1)
	assert.Len(t, summary.Initiatives, 1)
	assert.Equal(t, "Payments migration", summary.Initiatives[0].Title)
	require.NotNil(t, summary.BirthdayReminder)
	assert.Equal(t, 5, summary.BirthdayReminder.DaysUntil)
	assert.Len(t, summary.RecentNotes, 1)
	assert.Equal(t, "Captured follow-up from 1:1", summary.RecentNotes[0].Content)
	require.NotNil(t, summary.LastMeeting)
	assert.Equal(t, "2026-04-01", summary.LastMeeting.Date)
	assert.Equal(t, "Aligned on roadmap", summary.LastMeeting.Summary)
	assert.Len(t, summary.Topics, 2)
	assert.Nil(t, summary.NoteGap)
	assert.Nil(t, summary.Onboarding)
	assert.NotEmpty(t, summary.Sections)
}

func TestPrepService_PrepPerson_ReportPersonalContextProfile(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	testCases := []struct {
		name          string
		birthday      *db.Birthday
		contextValues []*db.PersonalContextEntry
		assertSummary func(t *testing.T, summary *PrepSummary)
	}{
		{
			name:     "sets birthday and grouped entries when context exists",
			birthday: &db.Birthday{Month: 4, Day: 15},
			contextValues: []*db.PersonalContextEntry{
				{
					ID:        "ctx-1",
					PersonID:  "person-1",
					Key:       "hobby",
					Value:     "running",
					CreatedAt: now.Add(-time.Hour),
				},
			},
			assertSummary: func(t *testing.T, summary *PrepSummary) {
				t.Helper()
				require.NotNil(t, summary.PersonalContext)
				require.NotNil(t, summary.PersonalContext.Birthday)
				assert.Equal(t, 4, summary.PersonalContext.Birthday.Month)
				assert.Equal(t, 15, summary.PersonalContext.Birthday.Day)
				require.Len(t, summary.PersonalContext.Entries, 1)
				assert.Equal(t, "hobby", summary.PersonalContext.Entries[0].Key)
				assert.Equal(t, []string{"running"}, summary.PersonalContext.Entries[0].Values)
			},
		},
		{
			name: "leaves personal context nil when no birthday or entries exist",
			assertSummary: func(t *testing.T, summary *PrepSummary) {
				t.Helper()
				assert.Nil(t, summary.PersonalContext)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newPrepServiceWithClock(
				&stubPrepPeople{
					self: newPrepTestPerson("self-1", "Test User", "self"),
					persons: []*db.Person{
						newPrepTestPerson("person-1", "Alex Chen", "report"),
					},
				},
				&stubPrepGoals{},
				&stubPrepActions{},
				&stubPrepInitiatives{},
				&stubPrepGrowth{},
				&stubPrepNotes{},
				&stubPrepMeetings{},
				&stubPrepAgenda{},
				&stubPrepContext{
					birthdaysByPerson: map[string]*db.Birthday{"person-1": tc.birthday},
					entriesByPerson:   map[string][]*db.PersonalContextEntry{"person-1": tc.contextValues},
				},
				func() time.Time { return now },
			)

			summary, err := svc.PrepPerson(context.Background(), "alex")
			require.NoError(t, err)
			require.NotNil(t, summary)
			tc.assertSummary(t, summary)
		})
	}
}

func TestPrepService_SourceFileStaysWithinTask6cBaseline(t *testing.T) {
	content, err := os.ReadFile("prep_service.go")
	require.NoError(t, err)
	lineCount := strings.Count(string(content), "\n")
	assert.LessOrEqual(t, lineCount, 609)
}

func TestPrepService_PrepPerson_BirthdayReminderBoundaries(t *testing.T) {
	testCases := []struct {
		name     string
		now      time.Time
		birthday *db.Birthday
		wantDays int
		wantNil  bool
	}{
		{
			name:     "within seven days shows reminder",
			now:      time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC),
			birthday: &db.Birthday{Month: 4, Day: 17},
			wantDays: 7,
		},
		{
			name:     "beyond seven days omits reminder",
			now:      time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC),
			birthday: &db.Birthday{Month: 4, Day: 18},
			wantNil:  true,
		},
		{
			name:     "year boundary is handled",
			now:      time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC),
			birthday: &db.Birthday{Month: 1, Day: 2},
			wantDays: 5,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc := newPrepServiceWithClock(
				&stubPrepPeople{
					self: newPrepTestPerson("self-1", "Test User", "self"),
					persons: []*db.Person{
						newPrepTestPerson("person-1", "Alex Chen", "report"),
					},
				},
				&stubPrepGoals{},
				&stubPrepActions{},
				&stubPrepInitiatives{},
				&stubPrepGrowth{},
				&stubPrepNotes{},
				&stubPrepMeetings{},
				&stubPrepAgenda{},
				&stubPrepContext{
					birthdaysByPerson: map[string]*db.Birthday{"person-1": tc.birthday},
				},
				func() time.Time { return tc.now },
			)

			summary, err := svc.PrepPerson(context.Background(), "alex")
			require.NoError(t, err)
			if tc.wantNil {
				assert.Nil(t, summary.BirthdayReminder)
				return
			}
			require.NotNil(t, summary.BirthdayReminder)
			assert.Equal(t, tc.wantDays, summary.BirthdayReminder.DaysUntil)
		})
	}
}

func TestPrepService_PrepPerson_NotesWindowAndGapBoundaries(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)

	t.Run("uses last meeting date for recent notes", func(t *testing.T) {
		svc := newPrepServiceWithClock(
			&stubPrepPeople{
				self: newPrepTestPerson("self-1", "Test User", "self"),
				persons: []*db.Person{
					newPrepTestPerson("person-1", "Alex Chen", "report"),
				},
			},
			&stubPrepGoals{},
			&stubPrepActions{},
			&stubPrepInitiatives{},
			&stubPrepGrowth{},
			&stubPrepNotes{
				notesByPerson: map[string][]*db.Note{
					"person-1": {
						newPrepNote("note-1", "person-1", "Recent note", now.AddDate(0, 0, -1)),
						newPrepNote("note-2", "person-1", "Too old for last meeting window", now.AddDate(0, 0, -20)),
					},
				},
			},
			&stubPrepMeetings{
				meetingsByPerson: map[string][]*db.MeetingRecord{
					"person-1": {
						newPrepMeeting("meeting-1", "person-1", "Alex Chen", "2026-04-01", "Summary", now.AddDate(0, 0, -9)),
					},
				},
			},
			&stubPrepAgenda{},
			&stubPrepContext{},
			func() time.Time { return now },
		)

		summary, err := svc.PrepPerson(context.Background(), "alex")
		require.NoError(t, err)
		require.Len(t, summary.RecentNotes, 1)
		assert.Equal(t, "Recent note", summary.RecentNotes[0].Content)
	})

	t.Run("falls back to last fourteen days without meetings", func(t *testing.T) {
		svc := newPrepServiceWithClock(
			&stubPrepPeople{
				self: newPrepTestPerson("self-1", "Test User", "self"),
				persons: []*db.Person{
					newPrepTestPerson("person-1", "Alex Chen", "report"),
				},
			},
			&stubPrepGoals{},
			&stubPrepActions{},
			&stubPrepInitiatives{},
			&stubPrepGrowth{},
			&stubPrepNotes{
				notesByPerson: map[string][]*db.Note{
					"person-1": {
						newPrepNote("note-1", "person-1", "Recent note", now.AddDate(0, 0, -7)),
						newPrepNote("note-2", "person-1", "Too old for fallback window", now.AddDate(0, 0, -20)),
					},
				},
			},
			&stubPrepMeetings{},
			&stubPrepAgenda{},
			&stubPrepContext{},
			func() time.Time { return now },
		)

		summary, err := svc.PrepPerson(context.Background(), "alex")
		require.NoError(t, err)
		require.Len(t, summary.RecentNotes, 1)
		assert.Equal(t, "Recent note", summary.RecentNotes[0].Content)
		assert.Nil(t, summary.LastMeeting)
	})

	t.Run("note gap triggers after thirty days but not at thirty", func(t *testing.T) {
		testCases := []struct {
			name     string
			noteTime time.Time
			wantGap  bool
			wantDays int
		}{
			{
				name:     "thirty days is still okay",
				noteTime: now.AddDate(0, 0, -30),
				wantGap:  false,
			},
			{
				name:     "thirty one days triggers prompt",
				noteTime: now.AddDate(0, 0, -31),
				wantGap:  true,
				wantDays: 31,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				svc := newPrepServiceWithClock(
					&stubPrepPeople{
						self: newPrepTestPerson("self-1", "Test User", "self"),
						persons: []*db.Person{
							newPrepTestPerson("person-1", "Alex Chen", "report"),
						},
					},
					&stubPrepGoals{},
					&stubPrepActions{},
					&stubPrepInitiatives{},
					&stubPrepGrowth{},
					&stubPrepNotes{
						notesByPerson: map[string][]*db.Note{
							"person-1": {
								newPrepNote("note-1", "person-1", "Latest note", tc.noteTime),
							},
						},
					},
					&stubPrepMeetings{},
					&stubPrepAgenda{},
					&stubPrepContext{},
					func() time.Time { return now },
				)

				summary, err := svc.PrepPerson(context.Background(), "alex")
				require.NoError(t, err)
				if !tc.wantGap {
					assert.Nil(t, summary.NoteGap)
					return
				}
				require.NotNil(t, summary.NoteGap)
				assert.True(t, summary.NoteGap.HasNotes)
				assert.Equal(t, tc.wantDays, summary.NoteGap.DaysSinceLastNote)
			})
		}
	})
}

func TestPrepService_PrepPerson_OnboardingReflectsActivePlans(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	report := newPrepTestPerson("person-1", "Alex Chen", "report")
	report.StartDate = "2026-04-01"
	manager := newPrepTestPerson("person-2", "Morgan Lee", "manager")
	manager.StartDate = "2026-04-01"
	peer := newPrepTestPerson("person-3", "Priya Shah", "peer")
	peer.StartDate = "2026-04-01"

	repo := &stubOnboardingRepo{
		plans: map[string]*db.OnboardingPlan{
			"person-1": {
				ID:           "plan-1",
				PersonID:     report.ID,
				PersonName:   report.Name,
				TemplateID:   "template-1",
				TemplateName: "new-grad",
				Status:       "active",
				CreatedAt:    now.Add(-48 * time.Hour),
			},
			"person-2": {
				ID:           "plan-2",
				PersonID:     manager.ID,
				PersonName:   manager.Name,
				TemplateID:   "template-1",
				TemplateName: "new-grad",
				Status:       "active",
				CreatedAt:    now.Add(-48 * time.Hour),
			},
		},
		planMilestones: map[string][]*db.OnboardingMilestone{
			"plan-1": {
				newOnboardingPlanMilestoneFixture(
					"milestone-1", "plan-1", "Meet mentor", "Relationships", "2026-04-05", "pending", 1,
				),
				newOnboardingPlanMilestoneFixture(
					"milestone-2", "plan-1", "Ship first fix", "Technical", "2026-04-13", "pending", 2,
				),
				newOnboardingPlanMilestoneFixture(
					"milestone-3", "plan-1", "Present team intro", "Communication", "2026-04-25", "pending", 3,
				),
			},
			"plan-2": {
				newOnboardingPlanMilestoneFixture(
					"milestone-4", "plan-2", "Meet leadership peers", "Relationships", "2026-04-08", "pending", 1,
				),
			},
		},
	}

	svc := newPrepServiceWithClockAndOnboarding(
		&stubPrepPeople{
			self:    newPrepTestPerson("self-1", "Test User", "self"),
			persons: []*db.Person{report, manager, peer},
		},
		&stubPrepGoals{},
		&stubPrepActions{},
		&stubPrepInitiatives{},
		&stubPrepGrowth{},
		&stubPrepNotes{},
		&stubPrepMeetings{},
		&stubPrepAgenda{},
		&stubPrepContext{},
		repo,
		func() time.Time { return now },
	)

	reportSummary, err := svc.PrepPerson(context.Background(), "alex")
	require.NoError(t, err)
	assert.Contains(t, reportSummary.Sections, PrepSectionOnboarding)
	require.NotNil(t, reportSummary.Onboarding)
	assert.Equal(t, "new-grad", reportSummary.Onboarding.TemplateName)
	assert.Equal(t, 0, reportSummary.Onboarding.CompletedMilestones)
	assert.Equal(t, 3, reportSummary.Onboarding.PendingMilestones)
	assert.Len(t, reportSummary.Onboarding.Overdue, 1)
	assert.Len(t, reportSummary.Onboarding.Current, 1)
	assert.Len(t, reportSummary.Onboarding.Upcoming, 1)
	assert.Equal(t, "Meet mentor", reportSummary.Onboarding.Overdue[0].Title)
	assert.Equal(t, "Ship first fix", reportSummary.Onboarding.Current[0].Title)
	assert.Equal(t, "Present team intro", reportSummary.Onboarding.Upcoming[0].Title)

	managerSummary, err := svc.PrepPerson(context.Background(), "morgan")
	require.NoError(t, err)
	assert.Contains(t, managerSummary.Sections, PrepSectionOnboarding)
	require.NotNil(t, managerSummary.Onboarding)
	assert.Len(t, managerSummary.Onboarding.Overdue, 1)

	peerSummary, err := svc.PrepPerson(context.Background(), "priya")
	require.NoError(t, err)
	assert.NotContains(t, peerSummary.Sections, PrepSectionOnboarding)
	assert.Nil(t, peerSummary.Onboarding)
}

func TestPrepService_BuildMeetingPrepSnapshot_IncludesOnboardingInParseSafeFormat(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	report := newPrepTestPerson("person-1", "Alex Chen", "report")
	report.StartDate = "2026-04-01"

	repo := &stubOnboardingRepo{
		plans: map[string]*db.OnboardingPlan{
			report.ID: {
				ID:           "plan-1",
				PersonID:     report.ID,
				PersonName:   report.Name,
				TemplateID:   "template-1",
				TemplateName: "new-grad",
				Status:       "active",
				CreatedAt:    now.Add(-48 * time.Hour),
			},
		},
		planMilestones: map[string][]*db.OnboardingMilestone{
			"plan-1": {
				newOnboardingPlanMilestoneFixture(
					"milestone-1", "plan-1", "Meet mentor", "Relationships", "2026-04-05", "pending", 1,
				),
				newOnboardingPlanMilestoneFixture(
					"milestone-2", "plan-1", "Ship first fix", "Technical", "2026-04-13", "pending", 2,
				),
			},
		},
	}

	svc := newPrepServiceWithClockAndOnboarding(
		&stubPrepPeople{
			self:    newPrepTestPerson("self-1", "Test User", "self"),
			persons: []*db.Person{report},
		},
		&stubPrepGoals{},
		&stubPrepActions{},
		&stubPrepInitiatives{},
		&stubPrepGrowth{},
		&stubPrepNotes{},
		&stubPrepMeetings{},
		&stubPrepAgenda{
			itemsByPerson: map[string][]*db.AgendaItem{
				report.ID: {
					newPrepTopic("topic-1", report.ID, "Ask about onboarding support", "open", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepContext{},
		repo,
		func() time.Time { return now },
	)

	snapshot, err := svc.BuildMeetingPrepSnapshot(context.Background(), "alex")
	require.NoError(t, err)
	assert.Contains(t, snapshot, "> Prep Snapshot for Alex Chen")
	assert.Contains(t, snapshot, "> Topics to Raise:")
	assert.Contains(t, snapshot, "> - Ask about onboarding support")
	assert.Contains(t, snapshot, "> Onboarding:")
	assert.Contains(t, snapshot, "> - Template: new-grad")
	assert.Contains(t, snapshot, "> - Overdue: Meet mentor (due 2026-04-05)")
	assert.Contains(t, snapshot, "> - Current: Ship first fix (due 2026-04-13)")
	assert.NotContains(t, snapshot, "\n## ")
}

func TestPrepService_PrepPerson_ManagerAndSkipLevelUseCareerPrepSections(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	testCases := []struct {
		name         string
		relationship string
	}{
		{name: "manager", relationship: "manager"},
		{name: "skip-level", relationship: "skip_level"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			self := newPrepTestPerson("self-1", "Test User", "self")
			person := newPrepTestPerson("person-1", "Morgan Lee", tc.relationship)
			svc := newPrepServiceWithClock(
				&stubPrepPeople{
					self:    self,
					persons: []*db.Person{person},
				},
				&stubPrepGoals{
					goalsByPerson: map[string][]*db.Goal{
						self.ID: {
							newPrepGoal("goal-1", self.ID, "Career narrative", "open", "2026-04-14", now.Add(-48*time.Hour)),
						},
					},
				},
				&stubPrepActions{
					actionsByPerson: map[string][]*db.ActionItem{
						person.ID: {
							newPrepActionWithOwner("action-1", person.ID, "Send follow-up", "self", "", "", now.Add(-48*time.Hour)),
							newPrepActionWithOwner(
								"action-2",
								person.ID,
								"Review packet",
								"other",
								self.ID,
								self.Name,
								now.Add(-24*time.Hour),
							),
							newPrepActionWithOwner("action-3", person.ID, "Manager-owned task", "manager", "", "", now.Add(-12*time.Hour)),
						},
					},
				},
				&stubPrepInitiatives{},
				&stubPrepGrowth{},
				&stubPrepNotes{
					notesByPerson: map[string][]*db.Note{
						person.ID: {
							newPrepNote("note-1", person.ID, "Manager note", now.Add(-24*time.Hour)),
						},
						self.ID: {
							newPrepNote("note-2", self.ID, "My career note", now.Add(-36*time.Hour)),
						},
					},
				},
				&stubPrepMeetings{
					meetingsByPerson: map[string][]*db.MeetingRecord{
						person.ID: {
							newPrepMeeting("meeting-1", person.ID, person.Name, "2026-04-02", "Reviewed priorities", now.AddDate(0, 0, -8)),
						},
					},
				},
				&stubPrepAgenda{
					itemsByPerson: map[string][]*db.AgendaItem{
						person.ID: {
							newPrepTopic("topic-1", person.ID, "Ask about priorities", "open", now.AddDate(0, 0, -2)),
						},
					},
				},
				&stubPrepContext{},
				func() time.Time { return now },
			)

			summary, err := svc.PrepPerson(context.Background(), "morgan")
			require.NoError(t, err)
			require.NotNil(t, summary)

			assert.Equal(t, tc.relationship, summary.Relationship)
			assertPrepSections(t, summary.Sections,
				PrepSectionTopics,
				PrepSectionLastMeeting,
				PrepSectionCommitments,
				PrepSectionMyGoals,
				PrepSectionMyNotes,
				PrepSectionRecentNotes,
			)
			assert.Len(t, summary.Commitments, 2)
			assert.Equal(t, "Review packet", summary.Commitments[0].Action.Description)
			assert.Equal(t, "Send follow-up", summary.Commitments[1].Action.Description)
			assert.Len(t, summary.MyGoals, 1)
			assert.Equal(t, "Career narrative", summary.MyGoals[0].Goal.Title)
			assert.Len(t, summary.MyRecentNotes, 1)
			assert.Equal(t, "My career note", summary.MyRecentNotes[0].Content)
			assert.Len(t, summary.RecentNotes, 1)
			assert.Equal(t, "Manager note", summary.RecentNotes[0].Content)
			require.NotNil(t, summary.LastMeeting)
			assert.Equal(t, "Reviewed priorities", summary.LastMeeting.Summary)
			assert.Len(t, summary.Topics, 1)
			assert.Nil(t, summary.Growth)
			assert.Nil(t, summary.Onboarding)
		})
	}
}

func TestPrepService_PrepPerson_ManagerShowsGrowthWhenRecorded(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	svc := newPrepServiceWithClock(
		&stubPrepPeople{
			self: newPrepTestPerson("self-1", "Test User", "self"),
			persons: []*db.Person{
				newPrepTestPerson("person-1", "Morgan Lee", "manager"),
			},
		},
		&stubPrepGoals{},
		&stubPrepActions{},
		&stubPrepInitiatives{},
		&stubPrepGrowth{
			profilesByPerson: map[string]*GrowthProfileView{
				"person-1": {
					PersonID: "person-1",
					Latest: []*GrowthAssessmentView{
						{
							ID:          "assess-1",
							PersonID:    "person-1",
							DimensionID: "dim-1",
							Rating:      5,
							Note:        "Great coaching",
							AssessedAt:  now.Add(-24 * time.Hour),
						},
					},
				},
			},
		},
		&stubPrepNotes{},
		&stubPrepMeetings{},
		&stubPrepAgenda{},
		&stubPrepContext{},
		func() time.Time { return now },
	)

	summary, err := svc.PrepPerson(context.Background(), "morgan")
	require.NoError(t, err)
	assert.Contains(t, summary.Sections, PrepSectionGrowth)
	require.NotNil(t, summary.Growth)
	require.Len(t, summary.Growth.Latest, 1)
}

func TestPrepService_PrepPerson_PeerUsesMinimalSections(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	svc := newPrepServiceWithClock(
		&stubPrepPeople{
			self: newPrepTestPerson("self-1", "Test User", "self"),
			persons: []*db.Person{
				newPrepTestPerson("person-1", "Priya Shah", "peer"),
			},
		},
		&stubPrepGoals{},
		&stubPrepActions{
			actionsByPerson: map[string][]*db.ActionItem{
				"person-1": {
					newPrepAction("action-1", "person-1", "Share design draft", "2026-04-15", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepInitiatives{},
		&stubPrepGrowth{
			profilesByPerson: map[string]*GrowthProfileView{
				"person-1": {
					PersonID: "person-1",
					Latest: []*GrowthAssessmentView{
						{
							ID:          "assess-1",
							PersonID:    "person-1",
							DimensionID: "dim-1",
							Rating:      4,
							AssessedAt:  now.Add(-24 * time.Hour),
						},
					},
				},
			},
		},
		&stubPrepNotes{
			notesByPerson: map[string][]*db.Note{
				"person-1": {
					newPrepNote("note-1", "person-1", "Peer sync note", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepMeetings{
			meetingsByPerson: map[string][]*db.MeetingRecord{
				"person-1": {
					newPrepMeeting("meeting-1", "person-1", "Priya Shah", "2026-04-03", "Aligned on design", now.AddDate(0, 0, -7)),
				},
			},
		},
		&stubPrepAgenda{
			itemsByPerson: map[string][]*db.AgendaItem{
				"person-1": {
					newPrepTopic("topic-1", "person-1", "Discuss launch sequencing", "open", now.AddDate(0, 0, -1)),
				},
			},
		},
		&stubPrepContext{},
		func() time.Time { return now },
	)

	summary, err := svc.PrepPerson(context.Background(), "priya")
	require.NoError(t, err)
	assertPrepSections(t, summary.Sections,
		PrepSectionTopics,
		PrepSectionLastMeeting,
		PrepSectionActions,
		PrepSectionRecentNotes,
	)
	assert.Len(t, summary.Actions, 1)
	assert.Len(t, summary.RecentNotes, 1)
	assert.Nil(t, summary.Growth)
	assert.Empty(t, summary.MyGoals)
	assert.Empty(t, summary.MyRecentNotes)
	assert.Nil(t, summary.Onboarding)
}

func TestPrepService_PrepPerson_SelfUsesOwnDataOnly(t *testing.T) {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	self := newPrepTestPerson("self-1", "Test User", "self")
	svc := newPrepServiceWithClock(
		&stubPrepPeople{
			self: self,
		},
		&stubPrepGoals{
			goalsByPerson: map[string][]*db.Goal{
				self.ID: {
					newPrepGoal("goal-1", self.ID, "Finish self review", "open", "2026-04-14", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepActions{
			actionsByPerson: map[string][]*db.ActionItem{
				self.ID: {
					newPrepAction("action-1", self.ID, "Prepare growth notes", "2026-04-09", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepInitiatives{},
		&stubPrepGrowth{
			profilesByPerson: map[string]*GrowthProfileView{
				self.ID: {
					PersonID: self.ID,
					Latest: []*GrowthAssessmentView{
						{
							ID:          "assess-1",
							PersonID:    self.ID,
							DimensionID: "dim-1",
							Rating:      4,
							Note:        "Improving facilitation",
							AssessedAt:  now.Add(-48 * time.Hour),
						},
					},
				},
			},
		},
		&stubPrepNotes{
			notesByPerson: map[string][]*db.Note{
				self.ID: {
					newPrepNote("note-1", self.ID, "Self reflection", now.Add(-24*time.Hour)),
				},
			},
		},
		&stubPrepMeetings{},
		&stubPrepAgenda{},
		&stubPrepContext{},
		func() time.Time { return now },
	)

	summary, err := svc.PrepPerson(context.Background(), "self")
	require.NoError(t, err)
	assertPrepSections(t, summary.Sections,
		PrepSectionGoals,
		PrepSectionActions,
		PrepSectionGrowth,
		PrepSectionRecentNotes,
	)
	assert.Len(t, summary.Goals, 1)
	assert.Len(t, summary.Actions, 1)
	assert.Len(t, summary.RecentNotes, 1)
	require.NotNil(t, summary.Growth)
	require.Len(t, summary.Growth.Latest, 1)
	assert.Nil(t, summary.LastMeeting)
	assert.Empty(t, summary.Topics)
	assert.Nil(t, summary.BirthdayReminder)
	assert.Nil(t, summary.NoteGap)
}

func assertPrepSections(t *testing.T, got []PrepSection, want ...PrepSection) {
	t.Helper()
	assert.Equal(t, want, got)
}

type stubPrepPeople struct {
	self    *db.Person
	persons []*db.Person
}

func (r *stubPrepPeople) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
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

func (r *stubPrepPeople) ListPersons(_ context.Context, includeInactive bool) ([]*db.Person, error) {
	out := make([]*db.Person, 0, len(r.persons))
	for _, person := range r.persons {
		if !includeInactive && person.Status != "active" {
			continue
		}
		out = append(out, clonePrepPerson(person))
	}
	return out, nil
}

type stubPrepGoals struct {
	goalsByPerson map[string][]*db.Goal
}

func (r *stubPrepGoals) ListGoalsByPerson(_ context.Context, personID string) ([]*db.Goal, error) {
	return clonePrepGoals(r.goalsByPerson[personID]), nil
}

type stubPrepActions struct {
	actionsByPerson map[string][]*db.ActionItem
}

func (r *stubPrepActions) ListOpenActionsByPerson(_ context.Context, personID string) ([]*db.ActionItem, error) {
	return clonePrepActions(r.actionsByPerson[personID]), nil
}

type stubPrepInitiatives struct {
	initiativesByPerson map[string][]*db.Initiative
}

func (r *stubPrepInitiatives) ListInitiativesForPerson(_ context.Context, personID string) ([]*db.Initiative, error) {
	return clonePrepInitiatives(r.initiativesByPerson[personID]), nil
}

type stubPrepGrowth struct {
	profilesByPerson map[string]*GrowthProfileView
}

func (r *stubPrepGrowth) GetGrowthProfile(_ context.Context, personID string) (*GrowthProfileView, error) {
	return clonePrepGrowthProfile(r.profilesByPerson[personID]), nil
}

type stubPrepNotes struct {
	notesByPerson map[string][]*db.Note
}

func (r *stubPrepNotes) ListNotesByPerson(_ context.Context, personID string) ([]*db.Note, error) {
	return clonePrepNotes(r.notesByPerson[personID]), nil
}

type stubPrepMeetings struct {
	meetingsByPerson map[string][]*db.MeetingRecord
}

func (r *stubPrepMeetings) ListMeetingsByPerson(_ context.Context, personID string) ([]*db.MeetingRecord, error) {
	return clonePrepMeetings(r.meetingsByPerson[personID]), nil
}

type stubPrepAgenda struct {
	itemsByPerson map[string][]*db.AgendaItem
}

func (r *stubPrepAgenda) ListOpenAndDeferredAgendaItems(_ context.Context, personID string) ([]*db.AgendaItem, error) {
	return clonePrepAgendaItems(r.itemsByPerson[personID]), nil
}

type stubPrepContext struct {
	birthdaysByPerson map[string]*db.Birthday
	entriesByPerson   map[string][]*db.PersonalContextEntry
}

func (r *stubPrepContext) GetBirthday(_ context.Context, personID string) (*db.Birthday, error) {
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

func (r *stubPrepContext) ListContextValues(
	_ context.Context,
	personID string,
) ([]*db.PersonalContextEntry, error) {
	return clonePersonalContextEntries(r.entriesByPerson[personID]), nil
}

func newPrepTestPerson(id string, name string, relationship string) *db.Person {
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	return &db.Person{
		ID:           id,
		Name:         name,
		Relationship: relationship,
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func newPrepGoal(
	id string,
	personID string,
	title string,
	status string,
	dueDate string,
	createdAt time.Time,
) *db.Goal {
	return &db.Goal{
		ID:         id,
		PersonID:   personID,
		PersonName: "Alex Chen",
		Title:      title,
		Status:     status,
		DueDate:    dueDate,
		CreatedAt:  createdAt.UTC(),
		UpdatedAt:  createdAt.UTC(),
	}
}

func newPrepAction(
	id string,
	personID string,
	description string,
	dueDate string,
	createdAt time.Time,
) *db.ActionItem {
	return &db.ActionItem{
		ID:          id,
		PersonID:    personID,
		PersonName:  "Alex Chen",
		Description: description,
		OwnerKind:   "manager",
		Status:      "open",
		DueDate:     dueDate,
		CreatedAt:   createdAt.UTC(),
		UpdatedAt:   createdAt.UTC(),
	}
}

func newPrepActionWithOwner(
	id string,
	personID string,
	description string,
	ownerKind string,
	ownerPersonID string,
	ownerPersonName string,
	createdAt time.Time,
) *db.ActionItem {
	action := newPrepAction(id, personID, description, "", createdAt)
	action.OwnerKind = ownerKind
	action.OwnerPersonID = ownerPersonID
	action.OwnerPersonName = ownerPersonName
	return action
}

func newPrepInitiative(
	id string,
	title string,
	status string,
	createdAt time.Time,
) *db.Initiative {
	return &db.Initiative{
		ID:        id,
		Title:     title,
		Status:    status,
		CreatedAt: createdAt.UTC(),
		UpdatedAt: createdAt.UTC(),
	}
}

func newPrepNote(
	id string,
	personID string,
	content string,
	createdAt time.Time,
) *db.Note {
	return &db.Note{
		ID:         id,
		PersonID:   personID,
		PersonName: "Alex Chen",
		Content:    content,
		Visibility: "private",
		CreatedAt:  createdAt.UTC(),
		UpdatedAt:  createdAt.UTC(),
	}
}

func newPrepMeeting(
	id string,
	personID string,
	personName string,
	meetingDate string,
	summary string,
	createdAt time.Time,
) *db.MeetingRecord {
	return &db.MeetingRecord{
		ID:           id,
		PersonID:     personID,
		PersonName:   personName,
		TemplateName: "default",
		MeetingDate:  meetingDate,
		Summary:      summary,
		CreatedAt:    createdAt.UTC(),
		UpdatedAt:    createdAt.UTC(),
	}
}

func newPrepTopic(
	id string,
	personID string,
	content string,
	status string,
	createdAt time.Time,
) *db.AgendaItem {
	return &db.AgendaItem{
		ID:         id,
		PersonID:   personID,
		PersonName: "Alex Chen",
		Content:    content,
		Status:     status,
		CreatedAt:  createdAt.UTC(),
		UpdatedAt:  createdAt.UTC(),
	}
}

func clonePrepPerson(person *db.Person) *db.Person {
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

func clonePrepGoals(goals []*db.Goal) []*db.Goal {
	out := make([]*db.Goal, 0, len(goals))
	for _, goal := range goals {
		copy := *goal
		if goal.CompletedAt != nil {
			completedAt := *goal.CompletedAt
			copy.CompletedAt = &completedAt
		}
		out = append(out, &copy)
	}
	return out
}

func clonePrepActions(actions []*db.ActionItem) []*db.ActionItem {
	out := make([]*db.ActionItem, 0, len(actions))
	for _, action := range actions {
		copy := *action
		if action.CompletedAt != nil {
			completedAt := *action.CompletedAt
			copy.CompletedAt = &completedAt
		}
		out = append(out, &copy)
	}
	return out
}

func clonePrepInitiatives(items []*db.Initiative) []*db.Initiative {
	out := make([]*db.Initiative, 0, len(items))
	for _, item := range items {
		copy := *item
		copy.PersonIDs = append([]string(nil), item.PersonIDs...)
		out = append(out, &copy)
	}
	return out
}

func clonePrepGrowthProfile(profile *GrowthProfileView) *GrowthProfileView {
	if profile == nil {
		return &GrowthProfileView{}
	}
	copy := *profile
	copy.Latest = make([]*GrowthAssessmentView, 0, len(profile.Latest))
	for _, assessment := range profile.Latest {
		assessmentCopy := *assessment
		copy.Latest = append(copy.Latest, &assessmentCopy)
	}
	copy.History = append([]GrowthDimensionHistoryView(nil), profile.History...)
	return &copy
}

func clonePrepNotes(notes []*db.Note) []*db.Note {
	out := make([]*db.Note, 0, len(notes))
	for _, note := range notes {
		copy := *note
		copy.Labels = append([]string(nil), note.Labels...)
		copy.References = append([]string(nil), note.References...)
		out = append(out, &copy)
	}
	return out
}

func clonePrepMeetings(meetings []*db.MeetingRecord) []*db.MeetingRecord {
	out := make([]*db.MeetingRecord, 0, len(meetings))
	for _, meeting := range meetings {
		copy := *meeting
		copy.TemplateSnapshot = append([]db.MeetingTemplateSnapshotSection(nil), meeting.TemplateSnapshot...)
		out = append(out, &copy)
	}
	return out
}

func clonePrepAgendaItems(items []*db.AgendaItem) []*db.AgendaItem {
	out := make([]*db.AgendaItem, 0, len(items))
	for _, item := range items {
		copy := *item
		out = append(out, &copy)
	}
	return out
}

func clonePersonalContextEntries(entries []*db.PersonalContextEntry) []*db.PersonalContextEntry {
	out := make([]*db.PersonalContextEntry, 0, len(entries))
	for _, entry := range entries {
		copy := *entry
		out = append(out, &copy)
	}
	return out
}
