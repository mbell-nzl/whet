package core

import (
	"context"
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type onboardingPlanProgress struct {
	view     *OnboardingPlanView
	overdue  []*OnboardingMilestoneView
	current  []*OnboardingMilestoneView
	upcoming []*OnboardingMilestoneView
}

type onboardingMilestoneBucket string

const (
	onboardingMilestoneOverdue  onboardingMilestoneBucket = "overdue"
	onboardingMilestoneCurrent  onboardingMilestoneBucket = "current"
	onboardingMilestoneUpcoming onboardingMilestoneBucket = "upcoming"
)

type reportPrepSectionsData struct {
	goals            []GoalEntry
	growth           *GrowthProfileView
	actions          []ActionEntry
	initiatives      []*InitiativeRecordView
	birthdayReminder *BirthdayReminder
	personalContext  *PersonalContextProfile
	recentNotes      []*NoteRecordView
	recentNotesSince time.Time
	lastMeeting      *PrepMeetingSummary
	topics           []*AgendaItemView
	noteGap          *PrepNoteGap
}

func (s *PrepService) buildReportPrepSummary(
	ctx context.Context,
	person *db.Person,
	now time.Time,
) (*PrepSummary, error) {
	sections, err := s.loadReportSections(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	onboarding, err := s.loadPrepOnboardingSummary(ctx, person, now)
	if err != nil {
		return nil, err
	}
	return &PrepSummary{
		Person:           personRecordViewFromDB(person),
		Relationship:     person.Relationship,
		Sections:         reportPrepSections(onboarding != nil),
		Goals:            sections.goals,
		Growth:           sections.growth,
		Actions:          sections.actions,
		Initiatives:      sections.initiatives,
		BirthdayReminder: sections.birthdayReminder,
		PersonalContext:  sections.personalContext,
		RecentNotes:      sections.recentNotes,
		RecentNotesSince: sections.recentNotesSince,
		LastMeeting:      sections.lastMeeting,
		Topics:           sections.topics,
		NoteGap:          sections.noteGap,
		Onboarding:       onboarding,
	}, nil
}

func (s *PrepService) buildManagerPrepSummary(
	ctx context.Context,
	person *db.Person,
	now time.Time,
) (*PrepSummary, error) {
	self, err := s.loadSelfPerson(ctx)
	if err != nil {
		return nil, err
	}
	goals, err := s.loadPrepGoals(ctx, self.ID, now)
	if err != nil {
		return nil, err
	}
	actions, err := s.loadPrepActions(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	_, recentNotes, lastMeeting, _, err := s.loadPrepNotesAndMeetings(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	_, myRecentNotes, err := s.loadRecentNotesOnly(ctx, self.ID, now)
	if err != nil {
		return nil, err
	}
	topics, err := s.loadPrepTopics(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	growth, includeGrowth, err := s.loadRecordedGrowthProfile(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	onboarding, err := s.loadPrepOnboardingSummary(ctx, person, now)
	if err != nil {
		return nil, err
	}

	return &PrepSummary{
		Person:        personRecordViewFromDB(person),
		Relationship:  person.Relationship,
		Sections:      managerPrepSections(includeGrowth, onboarding != nil),
		Commitments:   filterCommitmentActions(actions, self.ID),
		MyGoals:       goals,
		MyRecentNotes: myRecentNotes,
		Growth:        growth,
		RecentNotes:   recentNotes,
		LastMeeting:   lastMeeting,
		Topics:        topics,
		Onboarding:    onboarding,
	}, nil
}

func (s *PrepService) buildPeerPrepSummary(
	ctx context.Context,
	person *db.Person,
	now time.Time,
) (*PrepSummary, error) {
	actions, err := s.loadPrepActions(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	recentNotesSince, recentNotes, lastMeeting, _, err := s.loadPrepNotesAndMeetings(ctx, person.ID, now)
	if err != nil {
		return nil, err
	}
	topics, err := s.loadPrepTopics(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	onboarding, err := s.loadPrepOnboardingSummary(ctx, person, now)
	if err != nil {
		return nil, err
	}

	return &PrepSummary{
		Person:           personRecordViewFromDB(person),
		Relationship:     person.Relationship,
		Sections:         peerPrepSections(onboarding != nil),
		Actions:          actions,
		RecentNotes:      recentNotes,
		RecentNotesSince: recentNotesSince,
		LastMeeting:      lastMeeting,
		Topics:           topics,
		Onboarding:       onboarding,
	}, nil
}

func (s *PrepService) loadReportSections(
	ctx context.Context,
	personID string,
	now time.Time,
) (*reportPrepSectionsData, error) {
	goals, err := s.loadPrepGoals(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	actions, err := s.loadPrepActions(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	initiatives, err := s.loadActiveInitiatives(ctx, personID)
	if err != nil {
		return nil, err
	}
	growth, err := s.loadGrowthProfile(ctx, personID)
	if err != nil {
		return nil, err
	}
	recentNotesSince, recentNotes, lastMeeting, noteGap, err := s.loadPrepNotesAndMeetings(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	topics, err := s.loadPrepTopics(ctx, personID)
	if err != nil {
		return nil, err
	}
	personalContext, err := s.loadPersonalContextProfile(ctx, personID)
	if err != nil {
		return nil, err
	}
	birthdayReminder, err := s.loadBirthdayReminder(ctx, personID, now)
	if err != nil {
		return nil, err
	}

	return &reportPrepSectionsData{
		goals:            goals,
		growth:           growth,
		actions:          actions,
		initiatives:      initiatives,
		birthdayReminder: birthdayReminder,
		personalContext:  personalContext,
		recentNotes:      recentNotes,
		recentNotesSince: recentNotesSince,
		lastMeeting:      lastMeeting,
		topics:           topics,
		noteGap:          noteGap,
	}, nil
}

func reportPrepSections(includeOnboarding bool) []PrepSection {
	sections := []PrepSection{
		PrepSectionPersonalContext,
		PrepSectionTopics,
		PrepSectionLastMeeting,
		PrepSectionGoals,
		PrepSectionGrowth,
		PrepSectionActions,
		PrepSectionInitiatives,
		PrepSectionRecentNotes,
		PrepSectionNoteGap,
	}
	if includeOnboarding {
		sections = append(sections[:5], append([]PrepSection{PrepSectionOnboarding}, sections[5:]...)...)
	}
	return sections
}

func managerPrepSections(includeGrowth bool, includeOnboarding bool) []PrepSection {
	sections := []PrepSection{
		PrepSectionTopics,
		PrepSectionLastMeeting,
		PrepSectionCommitments,
		PrepSectionMyGoals,
	}
	if includeGrowth {
		sections = append(sections, PrepSectionGrowth)
	}
	if includeOnboarding {
		sections = append(sections, PrepSectionOnboarding)
	}
	return append(sections, PrepSectionMyNotes, PrepSectionRecentNotes)
}

func peerPrepSections(includeOnboarding bool) []PrepSection {
	sections := []PrepSection{
		PrepSectionTopics,
		PrepSectionLastMeeting,
		PrepSectionActions,
	}
	if includeOnboarding {
		sections = append(sections, PrepSectionOnboarding)
	}
	return append(sections, PrepSectionRecentNotes)
}

func (s *PrepService) loadPrepOnboardingSummary(
	ctx context.Context,
	person *db.Person,
	now time.Time,
) (*PrepOnboardingSummary, error) {
	progress, err := loadOnboardingPlanProgress(ctx, s.onboarding, person, now)
	if err != nil {
		return nil, fmt.Errorf("prep person: load onboarding plan: %w", err)
	}
	if progress == nil || progress.view.PendingMilestones == 0 {
		return nil, nil
	}
	return &PrepOnboardingSummary{
		TemplateName:        progress.view.Plan.TemplateName,
		CompletedMilestones: progress.view.CompletedMilestones,
		PendingMilestones:   progress.view.PendingMilestones,
		Overdue:             progress.overdue,
		Current:             progress.current,
		Upcoming:            progress.upcoming,
	}, nil
}

func loadOnboardingPlanProgress(
	ctx context.Context,
	repo onboardingTemplateRepository,
	person *db.Person,
	now time.Time,
) (*onboardingPlanProgress, error) {
	view, err := loadActiveOnboardingPlanView(ctx, repo, person)
	if err != nil {
		return nil, err
	}
	return buildOnboardingPlanProgress(view, now)
}

func loadActiveOnboardingPlanView(
	ctx context.Context,
	repo onboardingTemplateRepository,
	person *db.Person,
) (*OnboardingPlanView, error) {
	if repo == nil || person == nil {
		return nil, nil
	}
	loader := &OnboardingService{templates: repo}
	plan, err := loader.loadActivePlanByPersonID(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, nil
	}
	return loader.loadPlanViewByPlan(ctx, person, plan)
}

func classifyOnboardingMilestone(
	milestone *OnboardingMilestoneView,
	now time.Time,
) (onboardingMilestoneBucket, error) {
	return classifyOnboardingMilestoneFromExpectedDate(milestone.ExpectedDate, now)
}

func buildOnboardingPlanProgress(
	view *OnboardingPlanView,
	now time.Time,
) (*onboardingPlanProgress, error) {
	if view == nil {
		return nil, nil
	}
	progress := &onboardingPlanProgress{view: view}
	for _, milestone := range view.Plan.Milestones {
		if milestone.Status == "completed" {
			continue
		}
		bucket, err := classifyOnboardingMilestone(milestone, now)
		if err != nil {
			return nil, err
		}
		switch bucket {
		case onboardingMilestoneOverdue:
			progress.overdue = append(progress.overdue, milestone)
		case onboardingMilestoneCurrent:
			progress.current = append(progress.current, milestone)
		case onboardingMilestoneUpcoming:
			progress.upcoming = append(progress.upcoming, milestone)
		}
	}
	return progress, nil
}
