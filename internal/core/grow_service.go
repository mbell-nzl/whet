package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type growTemplateRepository interface {
	GetTemplateByName(ctx context.Context, name string) (*db.MeetingTemplate, error)
}

type growOnboardingProgressLoader interface {
	GetActivePlanProgress(ctx context.Context, personID string, now time.Time) (*OnboardingProgressView, error)
}

// GrowService assembles the read-only GROW coaching document.
type GrowService struct {
	people      personResolverRepo
	templates   growTemplateRepository
	goals       prepGoalRepository
	actions     prepActionRepository
	initiatives prepInitiativeRepository
	growth      prepGrowthRepository
	notes       prepNoteRepository
	onboarding  growOnboardingProgressLoader
	now         func() time.Time
}

// NewGrowService creates a GrowService backed by repository interfaces.
func NewGrowService(
	people personResolverRepo,
	templates growTemplateRepository,
	goals prepGoalRepository,
	actions prepActionRepository,
	initiatives prepInitiativeRepository,
	growth prepGrowthRepository,
	notes prepNoteRepository,
	onboarding growOnboardingProgressLoader,
) *GrowService {
	return newGrowServiceWithClock(
		people,
		templates,
		goals,
		actions,
		initiatives,
		growth,
		notes,
		onboarding,
		time.Now,
	)
}

func newGrowServiceWithClock(
	people personResolverRepo,
	templates growTemplateRepository,
	goals prepGoalRepository,
	actions prepActionRepository,
	initiatives prepInitiativeRepository,
	growth prepGrowthRepository,
	notes prepNoteRepository,
	onboarding growOnboardingProgressLoader,
	now func() time.Time,
) *GrowService {
	return &GrowService{
		people:      people,
		templates:   templates,
		goals:       goals,
		actions:     actions,
		initiatives: initiatives,
		growth:      growth,
		notes:       notes,
		onboarding:  onboarding,
		now:         now,
	}
}

// BuildDocument resolves the person and assembles their read-only GROW view.
func (s *GrowService) BuildDocument(ctx context.Context, personRef string) (*GrowDocument, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}
	template, err := s.templates.GetTemplateByName(ctx, "career")
	if err != nil {
		return nil, fmt.Errorf("build grow document: load career template: %w", err)
	}
	if template == nil {
		return nil, fmt.Errorf("build grow document: career template was not found")
	}
	sections, err := s.buildSections(ctx, person.ID, template, effectiveNow(s.now()))
	if err != nil {
		return nil, err
	}
	return &GrowDocument{Person: personRecordViewFromDB(person), Sections: sections}, nil
}

func (s *GrowService) buildSections(
	ctx context.Context,
	personID string,
	template *db.MeetingTemplate,
	now time.Time,
) ([]GrowSection, error) {
	meta, err := growTemplateSectionMap(template)
	if err != nil {
		return nil, fmt.Errorf("build grow document: %w", err)
	}
	goalData, err := s.buildGoalSection(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	realityData, err := s.buildRealitySection(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	willData, err := s.buildWillSection(ctx, personID, now, realityData.Onboarding)
	if err != nil {
		return nil, err
	}
	return []GrowSection{
		{Key: GrowSectionGoal, Title: meta[GrowSectionGoal].Name, Prompt: meta[GrowSectionGoal].Description, Goal: goalData},
		{
			Key:     GrowSectionReality,
			Title:   meta[GrowSectionReality].Name,
			Prompt:  meta[GrowSectionReality].Description,
			Reality: realityData,
		},
		{Key: GrowSectionOptions, Title: meta[GrowSectionOptions].Name, Prompt: meta[GrowSectionOptions].Description},
		{Key: GrowSectionWill, Title: meta[GrowSectionWill].Name, Prompt: meta[GrowSectionWill].Description, Will: willData},
	}, nil
}

func (s *GrowService) buildGoalSection(
	ctx context.Context,
	personID string,
	now time.Time,
) (*GrowGoalSection, error) {
	goals, err := s.loadGrowGoals(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	assessments, err := s.loadGrowAssessments(ctx, personID)
	if err != nil {
		return nil, err
	}
	return &GrowGoalSection{Goals: goals, GrowthAssessments: assessments}, nil
}

func (s *GrowService) buildRealitySection(
	ctx context.Context,
	personID string,
	now time.Time,
) (*GrowRealitySection, error) {
	notes, err := s.loadGrowRecentNotes(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	initiatives, err := s.loadGrowInitiatives(ctx, personID)
	if err != nil {
		return nil, err
	}
	actions, err := s.loadGrowOverdueActions(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	onboarding, err := s.loadGrowOnboarding(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	return &GrowRealitySection{
		RecentNotes:    notes,
		Initiatives:    initiatives,
		OverdueActions: actions,
		Onboarding:     onboarding,
	}, nil
}

func (s *GrowService) buildWillSection(
	ctx context.Context,
	personID string,
	now time.Time,
	onboarding *OnboardingProgressView,
) (*GrowWillSection, error) {
	actions, err := s.loadGrowOpenActions(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	return &GrowWillSection{OpenActions: actions, Onboarding: onboarding}, nil
}

func (s *GrowService) loadGrowGoals(ctx context.Context, personID string, now time.Time) ([]GoalEntry, error) {
	goals, err := s.goals.ListGoalsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("build grow document: list goals: %w", err)
	}
	entries, err := annotateGoalsWithDueState(filterActiveGoals(goals), now)
	if err != nil {
		return nil, fmt.Errorf("build grow document: list goals: %w", err)
	}
	return entries, nil
}

func (s *GrowService) loadGrowAssessments(ctx context.Context, personID string) ([]*GrowthAssessmentView, error) {
	profile, err := s.growth.GetGrowthProfile(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("build grow document: load growth profile: %w", err)
	}
	if profile == nil {
		return nil, nil
	}
	return profile.Latest, nil
}

func (s *GrowService) loadGrowRecentNotes(
	ctx context.Context,
	personID string,
	now time.Time,
) ([]*NoteRecordView, error) {
	notes, err := s.notes.ListNotesByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("build grow document: list notes: %w", err)
	}
	windowStart := startOfDay(now).AddDate(0, 0, -30)
	filtered := make([]*db.Note, 0, len(notes))
	for _, note := range notes {
		if !note.CreatedAt.Before(windowStart) {
			filtered = append(filtered, note)
		}
	}
	return noteRecordViewsFromDB(filtered), nil
}

func (s *GrowService) loadGrowInitiatives(ctx context.Context, personID string) ([]*InitiativeRecordView, error) {
	initiatives, err := s.initiatives.ListInitiativesForPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("build grow document: list initiatives: %w", err)
	}
	return initiativeRecordViewsFromDB(filterActiveInitiatives(initiatives)), nil
}

func (s *GrowService) loadGrowOverdueActions(
	ctx context.Context,
	personID string,
	now time.Time,
) ([]ActionEntry, error) {
	entries, err := s.loadGrowOpenActions(ctx, personID, now)
	if err != nil {
		return nil, err
	}
	filtered := make([]ActionEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Urgency == ActionUrgencyOverdue {
			filtered = append(filtered, entry)
		}
	}
	return filtered, nil
}

func (s *GrowService) loadGrowOpenActions(
	ctx context.Context,
	personID string,
	now time.Time,
) ([]ActionEntry, error) {
	actions, err := s.actions.ListOpenActionsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("build grow document: list actions: %w", err)
	}
	entries, err := annotateActionsWithUrgency(actions, now)
	if err != nil {
		return nil, fmt.Errorf("build grow document: list actions: %w", err)
	}
	return entries, nil
}

func (s *GrowService) loadGrowOnboarding(
	ctx context.Context,
	personID string,
	now time.Time,
) (*OnboardingProgressView, error) {
	if s.onboarding == nil {
		return nil, nil
	}
	progress, err := s.onboarding.GetActivePlanProgress(ctx, personID, now)
	if err != nil {
		return nil, fmt.Errorf("build grow document: load onboarding progress: %w", err)
	}
	return progress, nil
}

func growTemplateSectionMap(template *db.MeetingTemplate) (map[GrowSectionKey]*db.MeetingTemplateSection, error) {
	sections := make(map[GrowSectionKey]*db.MeetingTemplateSection, 4)
	for _, section := range template.Sections {
		key, ok := growSectionKeyForName(section.Name)
		if ok {
			sections[key] = section
		}
	}
	for _, key := range []GrowSectionKey{GrowSectionGoal, GrowSectionReality, GrowSectionOptions, GrowSectionWill} {
		if sections[key] == nil {
			return nil, fmt.Errorf("career template is missing %s section content", key)
		}
	}
	return sections, nil
}

func growSectionKeyForName(name string) (GrowSectionKey, bool) {
	switch {
	case strings.HasPrefix(name, "Goal"):
		return GrowSectionGoal, true
	case strings.HasPrefix(name, "Reality"):
		return GrowSectionReality, true
	case strings.HasPrefix(name, "Options"):
		return GrowSectionOptions, true
	case strings.HasPrefix(name, "Will"):
		return GrowSectionWill, true
	default:
		return "", false
	}
}
