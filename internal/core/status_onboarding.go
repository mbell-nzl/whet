package core

import (
	"context"
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type statusOnboardingSummary struct {
	overdueMilestones int
}

func (s *StatusService) BuildStatus(ctx context.Context) (*StatusView, error) {
	now := effectiveNow(s.now())
	self, persons, err := s.loadPeople(ctx)
	if err != nil {
		return nil, err
	}
	actionEntriesByPerson, err := s.loadActionEntriesByPerson(ctx, now)
	if err != nil {
		return nil, err
	}
	onboardingByPerson, err := s.loadStatusOnboardingSummaries(ctx, persons, now)
	if err != nil {
		return nil, err
	}
	selfSummary, err := s.buildSelfSummary(ctx, self, actionEntriesByPerson[self.ID], now)
	if err != nil {
		return nil, err
	}
	people, err := s.buildPersonSummaries(ctx, persons, self.ID, actionEntriesByPerson, onboardingByPerson, now)
	if err != nil {
		return nil, err
	}
	return &StatusView{
		GeneratedAt:        now,
		Self:               selfSummary,
		RelationshipGroups: buildRelationshipGroups(people),
		UrgencyGroups:      buildUrgencyGroups(people),
	}, nil
}

func (s *StatusService) loadStatusOnboardingSummaries(
	ctx context.Context,
	persons []*db.Person,
	now time.Time,
) (map[string]statusOnboardingSummary, error) {
	summaries := make(map[string]statusOnboardingSummary)
	if s.onboarding == nil || len(persons) == 0 {
		return summaries, nil
	}
	plansByPerson, err := s.onboarding.ListActivePlansByPeople(ctx, statusPersonIDs(persons))
	if err != nil {
		return nil, fmt.Errorf("status: load onboarding plans: %w", err)
	}
	if len(plansByPerson) == 0 {
		return summaries, nil
	}
	milestonesByPlan, err := s.onboarding.ListPlanMilestonesByPlans(ctx, statusPlanIDs(plansByPerson))
	if err != nil {
		return nil, fmt.Errorf("status: load onboarding plan milestones: %w", err)
	}
	for _, person := range persons {
		plan := plansByPerson[person.ID]
		if plan == nil {
			continue
		}
		planCopy := *plan
		planCopy.Milestones = milestonesByPlan[plan.ID]
		view, err := buildStatusOnboardingView(person, &planCopy)
		if err != nil {
			return nil, err
		}
		progress, err := buildOnboardingPlanProgress(view, now)
		if err != nil {
			return nil, fmt.Errorf("status: classify onboarding milestones: %w", err)
		}
		summaries[person.ID] = statusOnboardingSummary{overdueMilestones: len(progress.overdue)}
	}
	return summaries, nil
}

func (s *StatusService) buildPersonSummaries(
	ctx context.Context,
	persons []*db.Person,
	selfID string,
	actionEntriesByPerson map[string][]ActionEntry,
	onboardingByPerson map[string]statusOnboardingSummary,
	now time.Time,
) ([]StatusPersonSummary, error) {
	summaries := make([]StatusPersonSummary, 0, len(persons))
	for _, person := range persons {
		summary, err := s.buildPersonSummary(
			ctx,
			person,
			selfID,
			actionEntriesByPerson[person.ID],
			onboardingByPerson[person.ID],
			now,
		)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
}

func (s *StatusService) buildPersonSummary(
	ctx context.Context,
	person *db.Person,
	selfID string,
	actions []ActionEntry,
	onboarding statusOnboardingSummary,
	now time.Time,
) (StatusPersonSummary, error) {
	goals, err := s.loadGoalEntries(ctx, person.ID, now)
	if err != nil {
		return StatusPersonSummary{}, err
	}
	notes, err := s.loadNotes(ctx, person.ID)
	if err != nil {
		return StatusPersonSummary{}, err
	}
	birthdayReminder, err := s.loadStatusBirthdayReminder(ctx, person.ID, now)
	if err != nil {
		return StatusPersonSummary{}, err
	}
	summary := StatusPersonSummary{
		Person:                      personRecordViewFromDB(person),
		Relationship:                person.Relationship,
		OverdueNextMeeting:          statusMeetingIsOverdue(person.NextMeetingAt, now),
		OverdueOnboardingMilestones: onboarding.overdueMilestones,
		OverdueGoals:                countGoalsByState(goals, DueStateOverdue),
		ApproachingGoals:            countGoalsByState(goals, DueStateApproachingDue),
		OverdueActions:              countActionsByUrgency(actions, ActionUrgencyOverdue),
		ApproachingActions:          countActionsByUrgency(actions, ActionUrgencyDueSoon),
		OverdueCommitments:          countActionsByUrgency(filterCommitmentActions(actions, selfID), ActionUrgencyOverdue),
		ApproachingCommitments:      countActionsByUrgency(filterCommitmentActions(actions, selfID), ActionUrgencyDueSoon),
		BirthdayReminder:            birthdayReminder,
		NoteGap:                     buildStatusNoteGap(notes, now),
	}
	summary.Urgency = classifyStatusUrgency(summary)
	return summary, nil
}

func buildStatusOnboardingView(person *db.Person, plan *db.OnboardingPlan) (*OnboardingPlanView, error) {
	if person == nil || plan == nil {
		return nil, nil
	}
	completed, pending := countOnboardingPlanMilestones(plan.Milestones)
	return &OnboardingPlanView{
		Person:              personRecordViewFromDB(person),
		Plan:                onboardingPlanRecordViewFromDB(plan),
		CompletedMilestones: completed,
		PendingMilestones:   pending,
	}, nil
}

func statusPersonIDs(persons []*db.Person) []string {
	ids := make([]string, 0, len(persons))
	for _, person := range persons {
		if person != nil {
			ids = append(ids, person.ID)
		}
	}
	return ids
}

func statusPlanIDs(plansByPerson map[string]*db.OnboardingPlan) []string {
	ids := make([]string, 0, len(plansByPerson))
	for _, plan := range plansByPerson {
		if plan != nil {
			ids = append(ids, plan.ID)
		}
	}
	return ids
}
