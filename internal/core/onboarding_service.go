package core

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

// CreateOnboardingTemplateInput holds onboarding template creation fields.
type CreateOnboardingTemplateInput struct{ Name, Description string }

// UpdateOnboardingTemplateInput holds editable onboarding template metadata fields.
type UpdateOnboardingTemplateInput struct{ Name, Description *string }

// AddOnboardingMilestoneInput holds onboarding milestone insertion fields.
type AddOnboardingMilestoneInput struct {
	TemplateName, Title, Description, Category string
	DaysFromStart                              int
	SortOrder                                  *int
}

// UpdateOnboardingMilestoneInput holds editable onboarding milestone fields.
type UpdateOnboardingMilestoneInput struct {
	MilestoneID                  string
	Title, Description, Category *string
	DaysFromStart, SortOrder     *int
}

// CompleteOnboardingMilestoneInput holds milestone completion fields.
type CompleteOnboardingMilestoneInput struct {
	PersonRef     string
	MilestoneID   string
	LinkedNoteIDs []string
}

// OnboardingMilestoneCompletionResult contains the updated plan view and milestone.
type OnboardingMilestoneCompletionResult struct {
	View      *OnboardingPlanView
	Milestone *OnboardingMilestoneView
}

type onboardingTemplateRepository interface {
	ListTemplates(ctx context.Context) ([]*db.OnboardingTemplate, error)
	ListTemplateMilestones(ctx context.Context, templateID string) ([]*db.OnboardingTemplateMilestone, error)
	InsertTemplate(ctx context.Context, tmpl *db.OnboardingTemplate) error
	UpdateTemplate(ctx context.Context, tmpl *db.OnboardingTemplate) error
	ReplaceTemplateMilestones(ctx context.Context, templateID string, milestones []*db.OnboardingTemplateMilestone) error
	ResolveTemplateMilestoneID(ctx context.Context, prefix string) (string, error)
	GetTemplateMilestone(ctx context.Context, milestoneID string) (*db.OnboardingTemplateMilestone, error)
	CreatePlan(ctx context.Context, plan *db.OnboardingPlan, milestones []*db.OnboardingMilestone) error
	GetActivePlanByPerson(ctx context.Context, personID string) (*db.OnboardingPlan, error)
	GetLatestPlanByPerson(ctx context.Context, personID string) (*db.OnboardingPlan, error)
	ListActivePlansByPeople(ctx context.Context, personIDs []string) (map[string]*db.OnboardingPlan, error)
	ListPlanMilestones(ctx context.Context, planID string) ([]*db.OnboardingMilestone, error)
	ListPlanMilestonesByPlans(ctx context.Context, planIDs []string) (map[string][]*db.OnboardingMilestone, error)
	CompletePlanMilestone(
		ctx context.Context,
		planID string,
		milestoneID string,
		completedAt time.Time,
		noteIDs []string,
		completePlan bool,
	) error
}

type onboardingNoteRepository interface {
	GetNote(ctx context.Context, noteID string) (*db.Note, error)
	ResolveNoteID(ctx context.Context, prefix string) (string, error)
}

// OnboardingService validates and shapes onboarding-template workflows.
type OnboardingService struct {
	people    personResolverRepo
	templates onboardingTemplateRepository
	notes     onboardingNoteRepository
	now       func() time.Time
}

// NewOnboardingService creates an OnboardingService backed by repositories.
func NewOnboardingService(
	people personResolverRepo,
	templates onboardingTemplateRepository,
	notes onboardingNoteRepository,
) *OnboardingService {
	return &OnboardingService{people: people, templates: templates, notes: notes, now: time.Now}
}

// ListTemplates returns onboarding templates in stable name order.
func (s *OnboardingService) ListTemplates(ctx context.Context) ([]*db.OnboardingTemplate, error) {
	templates, err := s.templates.ListTemplates(ctx)
	if err != nil {
		return nil, fmt.Errorf("list onboarding templates: %w", err)
	}
	slices.SortFunc(templates, compareOnboardingTemplatesByName)
	return templates, nil
}

// GetTemplate returns one onboarding template with milestones attached.
func (s *OnboardingService) GetTemplate(ctx context.Context, name string) (*db.OnboardingTemplate, error) {
	return s.loadTemplateByName(ctx, name)
}

// CreateTemplate creates an empty custom onboarding template.
func (s *OnboardingService) CreateTemplate(
	ctx context.Context, input CreateOnboardingTemplateInput,
) (*db.OnboardingTemplate, error) {
	name, err := normalizeOnboardingTemplateName(input.Name)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTemplateNameAvailable(ctx, name, ""); err != nil {
		return nil, err
	}
	tmpl := &db.OnboardingTemplate{
		ID:             uuid.NewString(),
		Name:           name,
		Description:    strings.TrimSpace(input.Description),
		IsBuiltin:      false,
		MilestoneCount: 0,
		CreatedAt:      s.now().UTC(),
	}
	if err := s.templates.InsertTemplate(ctx, tmpl); err != nil {
		return nil, fmt.Errorf("create onboarding template: %w", err)
	}
	return s.loadTemplateByName(ctx, name)
}

// DuplicateTemplate copies one onboarding template into a new custom template.
func (s *OnboardingService) DuplicateTemplate(
	ctx context.Context, sourceName string, newName string,
) (*db.OnboardingTemplate, error) {
	source, err := s.loadTemplateByName(ctx, sourceName)
	if err != nil {
		return nil, err
	}
	created, err := s.CreateTemplate(ctx, CreateOnboardingTemplateInput{
		Name:        newName,
		Description: source.Description,
	})
	if err != nil {
		return nil, err
	}
	milestones := cloneOnboardingMilestones(source.Milestones, created.ID)
	if err := s.templates.ReplaceTemplateMilestones(ctx, created.ID, milestones); err != nil {
		return nil, fmt.Errorf("duplicate onboarding template milestones: %w", err)
	}
	return s.loadTemplateByName(ctx, created.Name)
}

// UpdateTemplate updates onboarding template metadata.
func (s *OnboardingService) UpdateTemplate(
	ctx context.Context, currentName string, input UpdateOnboardingTemplateInput,
) (*db.OnboardingTemplate, error) {
	tmpl, err := s.loadTemplateByName(ctx, currentName)
	if err != nil {
		return nil, err
	}
	if input.Name == nil && input.Description == nil {
		return nil, fmt.Errorf("at least one update flag is required")
	}
	if input.Name != nil {
		name, err := normalizeOnboardingTemplateName(*input.Name)
		if err != nil {
			return nil, err
		}
		if err := s.ensureTemplateNameAvailable(ctx, name, tmpl.ID); err != nil {
			return nil, err
		}
		tmpl.Name = name
	}
	if input.Description != nil {
		tmpl.Description = strings.TrimSpace(*input.Description)
	}
	if err := s.templates.UpdateTemplate(ctx, tmpl); err != nil {
		return nil, fmt.Errorf("update onboarding template: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

// AddMilestone inserts a milestone into an onboarding template.
func (s *OnboardingService) AddMilestone(
	ctx context.Context, input AddOnboardingMilestoneInput,
) (*db.OnboardingTemplate, error) {
	tmpl, err := s.loadTemplateByName(ctx, input.TemplateName)
	if err != nil {
		return nil, err
	}
	title, err := normalizeOnboardingMilestoneTitle(input.Title)
	if err != nil {
		return nil, err
	}
	category, err := normalizeOnboardingMilestoneCategory(input.Category)
	if err != nil {
		return nil, err
	}
	if input.DaysFromStart < 0 {
		return nil, fmt.Errorf("days from start cannot be negative")
	}
	milestones := cloneOnboardingMilestonesForEdit(tmpl.Milestones)
	insertAt, err := resolveOnboardingInsertPosition(input.SortOrder, len(milestones)+1)
	if err != nil {
		return nil, err
	}
	milestone := &db.OnboardingTemplateMilestone{
		ID:            uuid.NewString(),
		TemplateID:    tmpl.ID,
		Title:         title,
		Description:   strings.TrimSpace(input.Description),
		Category:      category,
		DaysFromStart: input.DaysFromStart,
	}
	milestones = append(milestones, nil)
	copy(milestones[insertAt+1:], milestones[insertAt:])
	milestones[insertAt] = milestone
	renumberOnboardingMilestones(milestones, tmpl.ID)
	if err := s.templates.ReplaceTemplateMilestones(ctx, tmpl.ID, milestones); err != nil {
		return nil, fmt.Errorf("add onboarding milestone: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

// UpdateMilestone updates one onboarding template milestone.
func (s *OnboardingService) UpdateMilestone(
	ctx context.Context, input UpdateOnboardingMilestoneInput,
) (*db.OnboardingTemplate, error) {
	if !input.hasChanges() {
		return nil, fmt.Errorf("at least one milestone update flag is required")
	}
	resolvedID, milestone, tmpl, err := s.loadTemplateForMilestone(ctx, input.MilestoneID)
	if err != nil {
		return nil, err
	}
	milestones := cloneOnboardingMilestonesForEdit(tmpl.Milestones)
	index := findOnboardingMilestoneIndex(milestones, resolvedID)
	if index < 0 {
		return nil, fmt.Errorf("onboarding milestone %q was not found", strings.TrimSpace(input.MilestoneID))
	}
	if err := applyOnboardingMilestoneUpdates(milestone, input); err != nil {
		return nil, err
	}
	milestones[index] = milestone
	if input.SortOrder != nil {
		reordered, err := moveOnboardingMilestone(milestones, index, *input.SortOrder)
		if err != nil {
			return nil, err
		}
		milestones = reordered
	}
	renumberOnboardingMilestones(milestones, tmpl.ID)
	if err := s.templates.ReplaceTemplateMilestones(ctx, tmpl.ID, milestones); err != nil {
		return nil, fmt.Errorf("update onboarding milestone: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

// RemoveMilestone removes one onboarding template milestone.
func (s *OnboardingService) RemoveMilestone(ctx context.Context, milestoneID string) (*db.OnboardingTemplate, error) {
	resolvedID, _, tmpl, err := s.loadTemplateForMilestone(ctx, milestoneID)
	if err != nil {
		return nil, err
	}
	milestones := cloneOnboardingMilestonesForEdit(tmpl.Milestones)
	index := findOnboardingMilestoneIndex(milestones, resolvedID)
	if index < 0 {
		return nil, fmt.Errorf("onboarding milestone %q was not found", strings.TrimSpace(milestoneID))
	}
	milestones = append(milestones[:index], milestones[index+1:]...)
	renumberOnboardingMilestones(milestones, tmpl.ID)
	if err := s.templates.ReplaceTemplateMilestones(ctx, tmpl.ID, milestones); err != nil {
		return nil, fmt.Errorf("remove onboarding milestone: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

// AssignPlan snapshots a template into a person-specific onboarding plan.
func (s *OnboardingService) AssignPlan(
	ctx context.Context, personRef string, templateName string,
) (*OnboardingPlanView, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}
	if person.Relationship == "self" {
		return nil, fmt.Errorf("self cannot have an onboarding plan")
	}
	startDate, err := normalizeOnboardingStartDate(person.StartDate)
	if err != nil {
		return nil, fmt.Errorf(
			"%s has no start date; set one with 'whet person update %s --start-date YYYY-MM-DD'",
			person.Name,
			person.Name,
		)
	}
	existing, err := s.templates.GetActivePlanByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("check active onboarding plan: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("%s already has an active onboarding plan", person.Name)
	}

	tmpl, err := s.loadTemplateByName(ctx, templateName)
	if err != nil {
		return nil, err
	}
	plan := &db.OnboardingPlan{
		ID:           uuid.NewString(),
		PersonID:     person.ID,
		PersonName:   person.Name,
		TemplateID:   tmpl.ID,
		TemplateName: tmpl.Name,
		Status:       "active",
		CreatedAt:    s.now().UTC(),
	}
	milestones := snapshotOnboardingPlanMilestones(plan.ID, tmpl.Milestones, startDate)
	if err := s.templates.CreatePlan(ctx, plan, milestones); err != nil {
		return nil, fmt.Errorf("assign onboarding plan: %w", err)
	}
	return s.loadPlanView(ctx, person)
}

// ViewPlan returns the active onboarding plan for a resolved person.
func (s *OnboardingService) ViewPlan(ctx context.Context, personRef string) (*OnboardingPlanView, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}
	return s.loadPlanView(ctx, person)
}

// GetActivePlanProgress returns the active onboarding plan grouped into progress buckets.
func (s *OnboardingService) GetActivePlanProgress(
	ctx context.Context,
	personID string,
	now time.Time,
) (*OnboardingProgressView, error) {
	plan, err := s.loadActivePlanByPersonID(ctx, strings.TrimSpace(personID))
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, nil
	}
	completed, pending := countOnboardingPlanMilestones(plan.Milestones)
	progress, err := buildOnboardingPlanProgress(&OnboardingPlanView{
		Plan:                onboardingPlanRecordViewFromDB(plan),
		CompletedMilestones: completed,
		PendingMilestones:   pending,
	}, effectiveNow(now))
	if err != nil {
		return nil, fmt.Errorf("load onboarding progress: %w", err)
	}
	return onboardingProgressViewFromBuckets(progress), nil
}

// CompleteMilestone marks one onboarding milestone complete and optionally links notes.
func (s *OnboardingService) CompleteMilestone(
	ctx context.Context,
	input CompleteOnboardingMilestoneInput,
) (*OnboardingMilestoneCompletionResult, error) {
	person, err := resolvePerson(ctx, s.people, input.PersonRef)
	if err != nil {
		return nil, err
	}
	plan, err := s.loadActivePlanByPersonID(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return nil, fmt.Errorf("%s has no active onboarding plan", person.Name)
	}
	milestone, err := resolvePlanMilestone(plan.Milestones, input.MilestoneID)
	if err != nil {
		return nil, err
	}
	if milestone.Status == "completed" {
		return nil, fmt.Errorf("onboarding milestone %q is already completed", shortID(milestone.ID))
	}
	noteIDs, err := s.resolveOnboardingNoteIDs(ctx, input.LinkedNoteIDs)
	if err != nil {
		return nil, err
	}
	completedAt := s.now().UTC()
	milestone.Status = "completed"
	milestone.CompletedAt = &completedAt
	milestone.LinkedNoteIDs = noteIDs
	completePlan := onboardingPlanIsComplete(plan.Milestones)
	if err := s.templates.CompletePlanMilestone(
		ctx,
		plan.ID,
		milestone.ID,
		completedAt,
		noteIDs,
		completePlan,
	); err != nil {
		return nil, fmt.Errorf("complete onboarding milestone: %w", err)
	}
	if completePlan {
		plan.Status = "completed"
	}
	view, err := s.loadPlanViewByPlan(ctx, person, plan)
	if err != nil {
		return nil, err
	}
	completedMilestone, err := resolvePlanMilestoneView(view.Plan.Milestones, milestone.ID)
	if err != nil {
		return nil, err
	}
	return &OnboardingMilestoneCompletionResult{
		View:      view,
		Milestone: completedMilestone,
	}, nil
}

func (s *OnboardingService) loadTemplateByName(ctx context.Context, name string) (*db.OnboardingTemplate, error) {
	query, err := normalizeOnboardingTemplateName(name)
	if err != nil {
		return nil, err
	}
	templates, err := s.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	for _, tmpl := range templates {
		if strings.EqualFold(tmpl.Name, query) {
			return s.attachMilestones(ctx, tmpl)
		}
	}
	return nil, fmt.Errorf(
		"onboarding template %q was not found. Available templates: %s",
		strings.TrimSpace(name),
		onboardingTemplateNameList(templates),
	)
}
func (s *OnboardingService) attachMilestones(
	ctx context.Context, tmpl *db.OnboardingTemplate,
) (*db.OnboardingTemplate, error) {
	milestones, err := s.templates.ListTemplateMilestones(ctx, tmpl.ID)
	if err != nil {
		return nil, fmt.Errorf("load onboarding milestones: %w", err)
	}
	out := *tmpl
	out.Milestones = milestones
	out.MilestoneCount = len(milestones)
	return &out, nil
}
func (s *OnboardingService) loadTemplateByID(ctx context.Context, templateID string) (*db.OnboardingTemplate, error) {
	templates, err := s.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	for _, tmpl := range templates {
		if tmpl.ID == strings.TrimSpace(templateID) {
			return s.attachMilestones(ctx, tmpl)
		}
	}
	return nil, fmt.Errorf("onboarding template %q was not found", strings.TrimSpace(templateID))
}
func (s *OnboardingService) loadTemplateForMilestone(
	ctx context.Context, milestoneID string,
) (string, *db.OnboardingTemplateMilestone, *db.OnboardingTemplate, error) {
	resolvedID, err := s.templates.ResolveTemplateMilestoneID(ctx, strings.TrimSpace(milestoneID))
	if err != nil {
		return "", nil, nil, err
	}
	milestone, err := s.templates.GetTemplateMilestone(ctx, resolvedID)
	if err != nil {
		return "", nil, nil, fmt.Errorf("load onboarding milestone: %w", err)
	}
	tmpl, err := s.loadTemplateByID(ctx, milestone.TemplateID)
	if err != nil {
		return "", nil, nil, err
	}
	return resolvedID, milestone, tmpl, nil
}
func (s *OnboardingService) ensureTemplateNameAvailable(ctx context.Context, name string, currentID string) error {
	templates, err := s.ListTemplates(ctx)
	if err != nil {
		return err
	}
	for _, tmpl := range templates {
		if tmpl.ID == currentID {
			continue
		}
		if strings.EqualFold(tmpl.Name, name) {
			return fmt.Errorf("onboarding template %q already exists", name)
		}
	}
	return nil
}
func normalizeOnboardingTemplateName(name string) (string, error) {
	return requireOnboardingField(name, "template name is required")
}
func normalizeOnboardingMilestoneTitle(title string) (string, error) {
	return requireOnboardingField(title, "milestone title is required")
}
func normalizeOnboardingMilestoneCategory(category string) (string, error) {
	return requireOnboardingField(category, "milestone category is required")
}
func requireOnboardingField(value string, msg string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", errors.New(msg)
	}
	return trimmed, nil
}
func compareOnboardingTemplatesByName(a, b *db.OnboardingTemplate) int {
	if cmp := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); cmp != 0 {
		return cmp
	}
	return strings.Compare(a.ID, b.ID)
}
func cloneOnboardingMilestones(
	in []*db.OnboardingTemplateMilestone, templateID string,
) []*db.OnboardingTemplateMilestone {
	out := make([]*db.OnboardingTemplateMilestone, 0, len(in))
	for i, milestone := range in {
		out = append(out, &db.OnboardingTemplateMilestone{
			ID:            uuid.NewString(),
			TemplateID:    templateID,
			Title:         milestone.Title,
			Description:   milestone.Description,
			Category:      milestone.Category,
			DaysFromStart: milestone.DaysFromStart,
			SortOrder:     i + 1,
		})
	}
	return out
}
func cloneOnboardingMilestonesForEdit(in []*db.OnboardingTemplateMilestone) []*db.OnboardingTemplateMilestone {
	out := make([]*db.OnboardingTemplateMilestone, 0, len(in))
	for _, milestone := range in {
		copy := *milestone
		out = append(out, &copy)
	}
	return out
}
func renumberOnboardingMilestones(milestones []*db.OnboardingTemplateMilestone, templateID string) {
	for i, milestone := range milestones {
		milestone.TemplateID = templateID
		milestone.SortOrder = i + 1
		if strings.TrimSpace(milestone.ID) == "" {
			milestone.ID = uuid.NewString()
		}
	}
}
func findOnboardingMilestoneIndex(milestones []*db.OnboardingTemplateMilestone, milestoneID string) int {
	for i, milestone := range milestones {
		if milestone.ID == milestoneID {
			return i
		}
	}
	return -1
}
func resolveOnboardingInsertPosition(sortOrder *int, max int) (int, error) {
	if sortOrder == nil {
		return max - 1, nil
	}
	position, err := resolveOnboardingPosition(*sortOrder, max)
	return position - 1, err
}
func resolveOnboardingPosition(position int, max int) (int, error) {
	if position < 1 || position > max {
		return 0, fmt.Errorf("sort order must be between 1 and %d", max)
	}
	return position, nil
}
func (i UpdateOnboardingMilestoneInput) hasChanges() bool {
	return i.Title != nil || i.Description != nil || i.Category != nil || i.DaysFromStart != nil || i.SortOrder != nil
}
func applyOnboardingMilestoneUpdates(
	milestone *db.OnboardingTemplateMilestone, input UpdateOnboardingMilestoneInput,
) error {
	if input.Title != nil {
		title, err := normalizeOnboardingMilestoneTitle(*input.Title)
		if err != nil {
			return err
		}
		milestone.Title = title
	}
	if input.Description != nil {
		milestone.Description = strings.TrimSpace(*input.Description)
	}
	if input.Category != nil {
		category, err := normalizeOnboardingMilestoneCategory(*input.Category)
		if err != nil {
			return err
		}
		milestone.Category = category
	}
	if input.DaysFromStart != nil {
		if *input.DaysFromStart < 0 {
			return fmt.Errorf("days from start cannot be negative")
		}
		milestone.DaysFromStart = *input.DaysFromStart
	}
	return nil
}
func moveOnboardingMilestone(
	milestones []*db.OnboardingTemplateMilestone, index int, position int,
) ([]*db.OnboardingTemplateMilestone, error) {
	target, err := resolveOnboardingPosition(position, len(milestones))
	if err != nil {
		return nil, err
	}
	item := milestones[index]
	milestones = append(milestones[:index], milestones[index+1:]...)
	insertAt := target - 1
	milestones = append(milestones, nil)
	copy(milestones[insertAt+1:], milestones[insertAt:])
	milestones[insertAt] = item
	return milestones, nil
}

func (s *OnboardingService) loadPlanView(
	ctx context.Context,
	person *db.Person,
) (*OnboardingPlanView, error) {
	plan, err := s.loadLatestPlanByPersonID(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	return s.loadPlanViewByPlan(ctx, person, plan)
}

func (s *OnboardingService) loadPlanViewByPlan(
	ctx context.Context,
	person *db.Person,
	plan *db.OnboardingPlan,
) (*OnboardingPlanView, error) {
	if plan == nil {
		return nil, fmt.Errorf("%s has no onboarding plan", person.Name)
	}
	completed, pending := countOnboardingPlanMilestones(plan.Milestones)
	return &OnboardingPlanView{
		Person:              personRecordViewFromDB(person),
		Plan:                onboardingPlanRecordViewFromDB(plan),
		CompletedMilestones: completed,
		PendingMilestones:   pending,
	}, nil
}

func (s *OnboardingService) loadActivePlanByPersonID(
	ctx context.Context,
	personID string,
) (*db.OnboardingPlan, error) {
	plan, err := s.templates.GetActivePlanByPerson(ctx, strings.TrimSpace(personID))
	if err != nil {
		return nil, fmt.Errorf("load active onboarding plan: %w", err)
	}
	if plan == nil {
		return nil, nil
	}
	milestones, err := s.templates.ListPlanMilestones(ctx, plan.ID)
	if err != nil {
		return nil, fmt.Errorf("load onboarding plan milestones: %w", err)
	}
	out := *plan
	out.Milestones = milestones
	return &out, nil
}

func (s *OnboardingService) loadLatestPlanByPersonID(
	ctx context.Context,
	personID string,
) (*db.OnboardingPlan, error) {
	plan, err := s.templates.GetLatestPlanByPerson(ctx, strings.TrimSpace(personID))
	if err != nil {
		return nil, fmt.Errorf("load onboarding plan: %w", err)
	}
	if plan == nil {
		return nil, nil
	}
	milestones, err := s.templates.ListPlanMilestones(ctx, plan.ID)
	if err != nil {
		return nil, fmt.Errorf("load onboarding plan milestones: %w", err)
	}
	out := *plan
	out.Milestones = milestones
	return &out, nil
}

func normalizeOnboardingStartDate(value string) (time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return time.Time{}, fmt.Errorf("start date is required")
	}
	parsed, err := time.Parse(goalDateLayout, trimmed)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid start date %q: use YYYY-MM-DD format", value)
	}
	return parsed.UTC(), nil
}

func snapshotOnboardingPlanMilestones(
	planID string,
	templateMilestones []*db.OnboardingTemplateMilestone,
	startDate time.Time,
) []*db.OnboardingMilestone {
	out := make([]*db.OnboardingMilestone, 0, len(templateMilestones))
	for _, milestone := range templateMilestones {
		expectedDate := startDate.AddDate(0, 0, milestone.DaysFromStart).Format(goalDateLayout)
		out = append(out, &db.OnboardingMilestone{
			ID:           uuid.NewString(),
			PlanID:       planID,
			Title:        milestone.Title,
			Description:  milestone.Description,
			Category:     milestone.Category,
			ExpectedDate: expectedDate,
			Status:       "pending",
			SortOrder:    milestone.SortOrder,
		})
	}
	return out
}

func countOnboardingPlanMilestones(milestones []*db.OnboardingMilestone) (completed int, pending int) {
	for _, milestone := range milestones {
		if milestone.Status == "completed" {
			completed++
			continue
		}
		pending++
	}
	return completed, pending
}

func onboardingPlanIsComplete(milestones []*db.OnboardingMilestone) bool {
	for _, milestone := range milestones {
		if milestone.Status != "completed" {
			return false
		}
	}
	return len(milestones) > 0
}

func resolvePlanMilestone(
	milestones []*db.OnboardingMilestone,
	milestoneID string,
) (*db.OnboardingMilestone, error) {
	trimmed := strings.TrimSpace(milestoneID)
	if trimmed == "" {
		return nil, fmt.Errorf("milestone id is required")
	}
	var matches []*db.OnboardingMilestone
	for _, milestone := range milestones {
		if strings.HasPrefix(strings.ToLower(milestone.ID), strings.ToLower(trimmed)) {
			matches = append(matches, milestone)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("onboarding milestone id prefix %q not found", trimmed)
	case 1:
		return matches[0], nil
	default:
		ids := make([]string, 0, len(matches))
		for _, milestone := range matches {
			ids = append(ids, shortID(milestone.ID))
		}
		return nil, fmt.Errorf(
			"onboarding milestone id prefix %q is ambiguous: %s",
			trimmed,
			strings.Join(ids, ", "),
		)
	}
}

func resolvePlanMilestoneView(
	milestones []*OnboardingMilestoneView,
	milestoneID string,
) (*OnboardingMilestoneView, error) {
	trimmed := strings.TrimSpace(milestoneID)
	if trimmed == "" {
		return nil, fmt.Errorf("milestone id is required")
	}
	var matches []*OnboardingMilestoneView
	for _, milestone := range milestones {
		if strings.HasPrefix(strings.ToLower(milestone.ID), strings.ToLower(trimmed)) {
			matches = append(matches, milestone)
		}
	}
	switch len(matches) {
	case 0:
		return nil, fmt.Errorf("onboarding milestone id prefix %q not found", trimmed)
	case 1:
		return matches[0], nil
	default:
		ids := make([]string, 0, len(matches))
		for _, milestone := range matches {
			ids = append(ids, shortID(milestone.ID))
		}
		return nil, fmt.Errorf(
			"onboarding milestone id prefix %q is ambiguous: %s",
			trimmed,
			strings.Join(ids, ", "),
		)
	}
}

func (s *OnboardingService) resolveOnboardingNoteIDs(ctx context.Context, noteIDs []string) ([]string, error) {
	if len(noteIDs) == 0 {
		return nil, nil
	}
	if s.notes == nil {
		return nil, fmt.Errorf("note support not configured")
	}
	resolved := make([]string, 0, len(noteIDs))
	seen := make(map[string]struct{})
	for _, noteID := range noteIDs {
		fullID, err := resolveOnboardingNoteID(ctx, s.notes, noteID)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[fullID]; ok {
			continue
		}
		note, err := s.notes.GetNote(ctx, fullID)
		if err != nil {
			return nil, fmt.Errorf("complete onboarding milestone: %w", err)
		}
		if note == nil {
			return nil, fmt.Errorf("note %q was not found", strings.TrimSpace(noteID))
		}
		seen[fullID] = struct{}{}
		resolved = append(resolved, fullID)
	}
	return resolved, nil
}

func resolveOnboardingNoteID(
	ctx context.Context,
	notes onboardingNoteRepository,
	noteID string,
) (string, error) {
	trimmedID := strings.TrimSpace(noteID)
	if trimmedID == "" {
		return "", fmt.Errorf("note id is required")
	}
	if len(trimmedID) < 36 {
		resolvedID, err := notes.ResolveNoteID(ctx, trimmedID)
		if err != nil {
			return "", fmt.Errorf("complete onboarding milestone: %w", err)
		}
		return resolvedID, nil
	}
	return trimmedID, nil
}

func shortID(value string) string {
	if len(value) <= 8 {
		return value
	}
	return value[:8]
}

func onboardingTemplateNameList(templates []*db.OnboardingTemplate) string {
	names := make([]string, 0, len(templates))
	for _, tmpl := range templates {
		names = append(names, tmpl.Name)
	}
	return strings.Join(names, ", ")
}

func onboardingProgressViewFromBuckets(progress *onboardingPlanProgress) *OnboardingProgressView {
	if progress == nil || progress.view == nil || progress.view.Plan == nil {
		return nil
	}
	return &OnboardingProgressView{
		TemplateName:        progress.view.Plan.TemplateName,
		CompletedMilestones: progress.view.CompletedMilestones,
		PendingMilestones:   progress.view.PendingMilestones,
		Overdue:             progress.overdue,
		Current:             progress.current,
		Upcoming:            progress.upcoming,
	}
}
