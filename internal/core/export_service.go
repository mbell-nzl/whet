package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type exportContextRepository interface {
	ListContextValues(ctx context.Context, personID string) ([]*db.PersonalContextEntry, error)
	GetBirthday(ctx context.Context, personID string) (*db.Birthday, error)
}

type exportGrowthRepository interface {
	ListDimensions(ctx context.Context) ([]*db.GrowthDimension, error)
	ListAssessmentsForPerson(ctx context.Context, personID string) ([]*db.GrowthAssessment, error)
}

type exportGoalRepository interface {
	ListGoalsByPerson(ctx context.Context, personID string) ([]*db.Goal, error)
}

type exportInitiativeRepository interface {
	ListInitiativesForPerson(ctx context.Context, personID string) ([]*db.Initiative, error)
}

type exportOnboardingRepository interface {
	GetActivePlanByPerson(ctx context.Context, personID string) (*db.OnboardingPlan, error)
	ListPlanMilestones(ctx context.Context, planID string) ([]*db.OnboardingMilestone, error)
}

type exportNoteRepository interface {
	ListNotesByPerson(ctx context.Context, personID string) ([]*db.Note, error)
}

// PersonExportData is the aggregated profile payload for one person export.
type PersonExportData struct {
	Person            *db.Person
	PersonalContext   *PersonalContextProfile
	GrowthAssessments []GrowthAssessmentExport
	Goals             []GoalEntry
	Initiatives       []*db.Initiative
	Onboarding        *OnboardingProgressView
	RecentNotes       []*db.Note
}

// HandoverExportData is the aggregated payload for manager handover exports.
type HandoverExportData struct {
	Person                  *db.Person
	PersonalContext         *PersonalContextProfile
	ActiveGoals             []GoalEntry
	GrowthTrajectory        []GrowthTrajectoryExport
	FeedbackThemes          []string
	WorkingStylePreferences []string
	ShareableNotes          []*db.Note
}

// ReviewExportData is the aggregated payload for performance review exports.
type ReviewExportData struct {
	Person             *db.Person
	GoalHistory        []ExportGoalGroup
	GrowthTrajectory   []GrowthTrajectoryExport
	InitiativeOutcomes []InitiativeGroup
	NoteGroups         []ExportNoteGroup
	EvidenceNotes      []*db.Note
}

// ExportService assembles person export payloads from repository-backed data.
type ExportService struct {
	people      personResolverRepo
	context     exportContextRepository
	growth      exportGrowthRepository
	goals       exportGoalRepository
	initiatives exportInitiativeRepository
	onboarding  exportOnboardingRepository
	notes       exportNoteRepository
}

// NewExportService creates an ExportService backed by repository interfaces.
func NewExportService(
	people personResolverRepo,
	context exportContextRepository,
	growth exportGrowthRepository,
	goals exportGoalRepository,
	initiatives exportInitiativeRepository,
	onboarding exportOnboardingRepository,
	notes exportNoteRepository,
) *ExportService {
	return &ExportService{
		people:      people,
		context:     context,
		growth:      growth,
		goals:       goals,
		initiatives: initiatives,
		onboarding:  onboarding,
		notes:       notes,
	}
}

// GetProfileData resolves a person and assembles the profile export payload.
func (s *ExportService) GetProfileData(
	ctx context.Context,
	personRef string,
	now time.Time,
) (*PersonExportData, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}

	profile := &PersonExportData{Person: person}
	profile.PersonalContext, err = s.loadProfileContext(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	profile.GrowthAssessments, err = s.loadProfileGrowth(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	profile.Goals, err = s.loadProfileGoals(ctx, person.ID, effectiveNow(now))
	if err != nil {
		return nil, err
	}
	profile.Initiatives, err = s.loadProfileInitiatives(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	profile.Onboarding, err = s.loadProfileOnboarding(ctx, person, effectiveNow(now))
	if err != nil {
		return nil, err
	}
	profile.RecentNotes, err = s.loadRecentNotes(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	return profile, nil
}

// GetHandoverData resolves a person and assembles the handover export payload.
func (s *ExportService) GetHandoverData(
	ctx context.Context,
	personRef string,
	now time.Time,
) (*HandoverExportData, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}

	notes, err := s.listPersonNotes(ctx, person.ID, "load handover notes")
	if err != nil {
		return nil, err
	}
	profile, err := s.loadProfileContext(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	goals, err := s.loadProfileGoals(ctx, person.ID, effectiveNow(now))
	if err != nil {
		return nil, err
	}
	trajectory, err := s.loadGrowthTrajectory(ctx, person.ID, "load handover growth")
	if err != nil {
		return nil, err
	}

	shareableNotes := filterNotesByVisibility(notes, "shareable")
	return &HandoverExportData{
		Person:                  person,
		PersonalContext:         profile,
		ActiveGoals:             goals,
		GrowthTrajectory:        trajectory,
		FeedbackThemes:          extractFeedbackThemes(shareableNotes),
		WorkingStylePreferences: contextValuesForKeys(profile, "working_style", "working-style", "working style"),
		ShareableNotes:          shareableNotes,
	}, nil
}

// GetReviewData resolves a person and assembles the review export payload.
func (s *ExportService) GetReviewData(ctx context.Context, personRef string) (*ReviewExportData, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}

	goals, err := s.goals.ListGoalsByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("load review goals: %w", err)
	}
	initiatives, err := s.initiatives.ListInitiativesForPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("load review initiatives: %w", err)
	}
	notes, err := s.listPersonNotes(ctx, person.ID, "load review notes")
	if err != nil {
		return nil, err
	}
	trajectory, err := s.loadGrowthTrajectory(ctx, person.ID, "load review growth")
	if err != nil {
		return nil, err
	}

	return &ReviewExportData{
		Person:             person,
		GoalHistory:        groupGoalsForReview(goals),
		GrowthTrajectory:   trajectory,
		InitiativeOutcomes: groupInitiativesForReview(initiatives),
		NoteGroups:         groupNotesForReview(notes),
		EvidenceNotes:      chronologicalEvidenceNotes(notes),
	}, nil
}

func (s *ExportService) loadProfileContext(ctx context.Context, personID string) (*PersonalContextProfile, error) {
	entries, err := s.context.ListContextValues(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load profile context: %w", err)
	}
	birthday, err := s.context.GetBirthday(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load profile context: %w", err)
	}
	return groupContextValues(entries, birthday), nil
}

func (s *ExportService) loadProfileGrowth(
	ctx context.Context,
	personID string,
) ([]GrowthAssessmentExport, error) {
	assessments, dimNames, err := s.loadGrowthInputs(ctx, personID, "load profile growth")
	if err != nil {
		return nil, err
	}

	items := make([]GrowthAssessmentExport, 0, len(assessments))
	for _, assessment := range assessments {
		items = append(items, GrowthAssessmentExport{
			Assessment:    assessment,
			DimensionName: exportDimensionName(dimNames, assessment.DimensionID),
		})
	}
	return items, nil
}

func (s *ExportService) loadGrowthTrajectory(
	ctx context.Context,
	personID string,
	contextLabel string,
) ([]GrowthTrajectoryExport, error) {
	assessments, dimNames, err := s.loadGrowthInputs(ctx, personID, contextLabel)
	if err != nil {
		return nil, err
	}

	order := make([]string, 0)
	grouped := make(map[string][]*db.GrowthAssessment)
	for _, assessment := range assessments {
		if _, ok := grouped[assessment.DimensionID]; !ok {
			order = append(order, assessment.DimensionID)
		}
		grouped[assessment.DimensionID] = append(grouped[assessment.DimensionID], assessment)
	}

	items := make([]GrowthTrajectoryExport, 0, len(order))
	for _, dimensionID := range order {
		items = append(items, GrowthTrajectoryExport{
			DimensionID:   dimensionID,
			DimensionName: exportDimensionName(dimNames, dimensionID),
			Assessments:   grouped[dimensionID],
		})
	}
	return items, nil
}

func (s *ExportService) loadProfileGoals(
	ctx context.Context,
	personID string,
	now time.Time,
) ([]GoalEntry, error) {
	goals, err := s.goals.ListGoalsByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load profile goals: %w", err)
	}
	entries, err := annotateGoalsWithDueState(filterActiveGoals(goals), now)
	if err != nil {
		return nil, fmt.Errorf("load profile goals: %w", err)
	}
	return entries, nil
}

func (s *ExportService) loadProfileInitiatives(ctx context.Context, personID string) ([]*db.Initiative, error) {
	initiatives, err := s.initiatives.ListInitiativesForPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load profile initiatives: %w", err)
	}
	return filterActiveInitiatives(initiatives), nil
}

func (s *ExportService) loadProfileOnboarding(
	ctx context.Context,
	person *db.Person,
	now time.Time,
) (*OnboardingProgressView, error) {
	plan, err := s.loadActiveOnboardingPlan(ctx, strings.TrimSpace(person.ID))
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, nil
	}

	completed, pending := countOnboardingPlanMilestones(plan.Milestones)
	progress, err := buildOnboardingPlanProgress(&OnboardingPlanView{
		Person:              personRecordViewFromDB(person),
		Plan:                onboardingPlanRecordViewFromDB(plan),
		CompletedMilestones: completed,
		PendingMilestones:   pending,
	}, now)
	if err != nil {
		return nil, fmt.Errorf("load profile onboarding: %w", err)
	}
	return onboardingProgressViewFromBuckets(progress), nil
}

func (s *ExportService) loadActiveOnboardingPlan(
	ctx context.Context,
	personID string,
) (*db.OnboardingPlan, error) {
	if s.onboarding == nil {
		return nil, nil
	}
	plan, err := s.onboarding.GetActivePlanByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load profile onboarding: %w", err)
	}
	if plan == nil {
		return nil, nil
	}
	milestones, err := s.onboarding.ListPlanMilestones(ctx, plan.ID)
	if err != nil {
		return nil, fmt.Errorf("load profile onboarding: %w", err)
	}
	out := *plan
	out.Milestones = milestones
	return &out, nil
}

func (s *ExportService) loadRecentNotes(ctx context.Context, personID string) ([]*db.Note, error) {
	notes, err := s.listPersonNotes(ctx, personID, "load profile notes")
	if err != nil {
		return nil, err
	}
	if len(notes) <= profileRecentNoteLimit {
		return notes, nil
	}
	return notes[:profileRecentNoteLimit], nil
}

func (s *ExportService) loadGrowthInputs(
	ctx context.Context,
	personID string,
	contextLabel string,
) ([]*db.GrowthAssessment, map[string]string, error) {
	assessments, err := s.growth.ListAssessmentsForPerson(ctx, personID)
	if err != nil {
		return nil, nil, fmt.Errorf("%s assessments: %w", contextLabel, err)
	}
	dims, err := s.growth.ListDimensions(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("%s dimensions: %w", contextLabel, err)
	}
	return assessments, dimensionNameMap(dims), nil
}

func (s *ExportService) listPersonNotes(
	ctx context.Context,
	personID string,
	contextLabel string,
) ([]*db.Note, error) {
	notes, err := s.notes.ListNotesByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", contextLabel, err)
	}
	return notes, nil
}
