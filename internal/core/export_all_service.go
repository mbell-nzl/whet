package core

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
)

type fullMeetingRecordExportRow struct {
	ID               string          `json:"id"`
	PersonID         string          `json:"person_id"`
	TemplateName     string          `json:"template_name"`
	TemplateSnapshot json.RawMessage `json:"template_snapshot"`
	Summary          *string         `json:"summary"`
	MeetingDate      string          `json:"meeting_date"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// FullExportData is the top-level JSON backup format.
type FullExportData struct {
	Version                      int                                        `json:"version"`
	ExportedAt                   time.Time                                  `json:"exported_at"`
	Persons                      []*db.PersonExportRow                      `json:"persons"`
	PersonHistory                []*db.PersonHistoryExportRow               `json:"person_history"`
	PersonalContext              []*db.PersonalContextExportRow             `json:"personal_context"`
	PersonalContextTyped         []*db.PersonalContextTypedRow              `json:"personal_context_typed"`
	Notes                        []*db.NoteExportRow                        `json:"notes"`
	NotePersons                  []*db.NotePersonLink                       `json:"note_persons"`
	NoteLabels                   []*db.NoteLabelRow                         `json:"note_labels"`
	NoteReferences               []*db.NoteReferenceRow                     `json:"note_references"`
	NoteInitiatives              []*db.NoteInitiativeLink                   `json:"note_initiatives"`
	NoteMeetings                 []*db.NoteMeetingLink                      `json:"note_meetings"`
	NoteMilestones               []*db.NoteMilestoneLink                    `json:"note_milestones"`
	Goals                        []*db.GoalExportRow                        `json:"goals"`
	ActionItems                  []*db.ActionItemExportRow                  `json:"action_items"`
	Initiatives                  []*db.InitiativeExportRow                  `json:"initiatives"`
	InitiativePersons            []*db.InitiativePersonLink                 `json:"initiative_persons"`
	AgendaItems                  []*db.AgendaItemExportRow                  `json:"agenda_items"`
	MeetingTemplates             []*db.MeetingTemplateExportRow             `json:"meeting_templates"`
	MeetingTemplateSections      []*db.MeetingTemplateSectionExportRow      `json:"meeting_template_sections"`
	PersonMeetingTemplate        []*db.PersonTemplateAssignment             `json:"person_meeting_template"`
	MeetingRecords               []*fullMeetingRecordExportRow              `json:"meeting_records"`
	MeetingRecordSections        []*db.MeetingRecordSectionExportRow        `json:"meeting_record_sections"`
	GrowthDimensions             []*db.GrowthDimensionExportRow             `json:"growth_dimensions"`
	GrowthDimensionLabels        []*db.GrowthDimensionLabelRow              `json:"growth_dimension_labels"`
	GrowthAssessments            []*db.GrowthAssessmentExportRow            `json:"growth_assessments"`
	OnboardingTemplates          []*db.OnboardingTemplateExportRow          `json:"onboarding_templates"`
	OnboardingTemplateMilestones []*db.OnboardingTemplateMilestoneExportRow `json:"onboarding_template_milestones"`
	OnboardingPlans              []*db.OnboardingPlanExportRow              `json:"onboarding_plans"`
	OnboardingPlanMilestones     []*db.OnboardingMilestoneExportRow         `json:"onboarding_plan_milestones"`
}

// ExportAllService assembles the full JSON backup payload.
type ExportAllService struct {
	repo db.ExportRepository
}

// NewExportAllService creates an ExportAllService backed by ExportRepository.
func NewExportAllService(repo db.ExportRepository) *ExportAllService {
	return &ExportAllService{repo: repo}
}

// ExportAll loads every exportable entity, filters built-ins, and returns the backup payload.
func (s *ExportAllService) ExportAll(ctx context.Context) (*FullExportData, error) {
	data := &FullExportData{Version: 1, ExportedAt: time.Now().UTC()}
	if err := s.loadCoreRows(ctx, data); err != nil {
		return nil, err
	}
	if err := s.loadMeetingRows(ctx, data); err != nil {
		return nil, err
	}
	if err := s.loadGrowthRows(ctx, data); err != nil {
		return nil, err
	}
	if err := s.loadOnboardingRows(ctx, data); err != nil {
		return nil, err
	}
	return data, nil
}

func (s *ExportAllService) loadCoreRows(ctx context.Context, data *FullExportData) error {
	if err := s.loadPersonRows(ctx, data); err != nil {
		return err
	}
	if err := s.loadNoteRows(ctx, data); err != nil {
		return err
	}
	return s.loadWorkRows(ctx, data)
}

func (s *ExportAllService) loadPersonRows(ctx context.Context, data *FullExportData) error {
	var err error
	if data.Persons, err = s.repo.ListAllPersons(ctx); err != nil {
		return fmt.Errorf("load persons: %w", err)
	}
	if data.PersonHistory, err = s.repo.ListAllPersonHistory(ctx); err != nil {
		return fmt.Errorf("load person history: %w", err)
	}
	if data.PersonalContext, err = s.repo.ListAllContextValues(ctx); err != nil {
		return fmt.Errorf("load personal context: %w", err)
	}
	if data.PersonalContextTyped, err = s.repo.ListAllTypedContext(ctx); err != nil {
		return fmt.Errorf("load personal context typed: %w", err)
	}
	data.Persons = sliceOrEmpty(data.Persons)
	data.PersonHistory = sliceOrEmpty(data.PersonHistory)
	data.PersonalContext = sliceOrEmpty(data.PersonalContext)
	data.PersonalContextTyped = sliceOrEmpty(data.PersonalContextTyped)
	return nil
}

func (s *ExportAllService) loadNoteRows(ctx context.Context, data *FullExportData) error {
	var err error
	if data.Notes, err = s.repo.ListAllNotes(ctx); err != nil {
		return fmt.Errorf("load notes: %w", err)
	}
	if data.NotePersons, err = s.repo.ListAllNotePersonLinks(ctx); err != nil {
		return fmt.Errorf("load note persons: %w", err)
	}
	if data.NoteLabels, err = s.repo.ListAllNoteLabels(ctx); err != nil {
		return fmt.Errorf("load note labels: %w", err)
	}
	if data.NoteReferences, err = s.repo.ListAllNoteReferences(ctx); err != nil {
		return fmt.Errorf("load note references: %w", err)
	}
	if data.NoteInitiatives, err = s.repo.ListAllNoteInitiativeLinks(ctx); err != nil {
		return fmt.Errorf("load note initiatives: %w", err)
	}
	if data.NoteMeetings, err = s.repo.ListAllNoteMeetingLinks(ctx); err != nil {
		return fmt.Errorf("load note meetings: %w", err)
	}
	if data.NoteMilestones, err = s.repo.ListAllNoteMilestoneLinks(ctx); err != nil {
		return fmt.Errorf("load note milestones: %w", err)
	}
	data.Notes = sliceOrEmpty(data.Notes)
	data.NotePersons = sliceOrEmpty(data.NotePersons)
	data.NoteLabels = sliceOrEmpty(data.NoteLabels)
	data.NoteReferences = sliceOrEmpty(data.NoteReferences)
	data.NoteInitiatives = sliceOrEmpty(data.NoteInitiatives)
	data.NoteMeetings = sliceOrEmpty(data.NoteMeetings)
	data.NoteMilestones = sliceOrEmpty(data.NoteMilestones)
	return nil
}

func (s *ExportAllService) loadWorkRows(ctx context.Context, data *FullExportData) error {
	var err error
	if data.Goals, err = s.repo.ListAllGoals(ctx); err != nil {
		return fmt.Errorf("load goals: %w", err)
	}
	if data.ActionItems, err = s.repo.ListAllActions(ctx); err != nil {
		return fmt.Errorf("load action items: %w", err)
	}
	if data.Initiatives, err = s.repo.ListAllInitiatives(ctx); err != nil {
		return fmt.Errorf("load initiatives: %w", err)
	}
	if data.InitiativePersons, err = s.repo.ListAllInitiativePersonLinks(ctx); err != nil {
		return fmt.Errorf("load initiative persons: %w", err)
	}
	if data.AgendaItems, err = s.repo.ListAllAgendaItems(ctx); err != nil {
		return fmt.Errorf("load agenda items: %w", err)
	}
	data.Goals = sliceOrEmpty(data.Goals)
	data.ActionItems = sliceOrEmpty(data.ActionItems)
	data.Initiatives = sliceOrEmpty(data.Initiatives)
	data.InitiativePersons = sliceOrEmpty(data.InitiativePersons)
	data.AgendaItems = sliceOrEmpty(data.AgendaItems)
	return nil
}

func (s *ExportAllService) loadMeetingRows(ctx context.Context, data *FullExportData) error {
	templates, err := s.repo.ListAllMeetingTemplates(ctx)
	if err != nil {
		return fmt.Errorf("load meeting templates: %w", err)
	}
	sections, err := s.repo.ListAllMeetingTemplateSections(ctx)
	if err != nil {
		return fmt.Errorf("load meeting template sections: %w", err)
	}
	assignments, err := s.repo.ListAllPersonTemplateAssignments(ctx)
	if err != nil {
		return fmt.Errorf("load person meeting template assignments: %w", err)
	}
	records, err := s.repo.ListAllMeetingRecords(ctx)
	if err != nil {
		return fmt.Errorf("load meeting records: %w", err)
	}
	recordSections, err := s.repo.ListAllMeetingRecordSections(ctx)
	if err != nil {
		return fmt.Errorf("load meeting record sections: %w", err)
	}
	data.MeetingTemplates = filterBy(
		templates,
		func(row *db.MeetingTemplateExportRow) bool { return !row.IsBuiltin },
	)
	templateIDs := idSet(
		data.MeetingTemplates,
		func(row *db.MeetingTemplateExportRow) string { return row.ID },
	)
	data.MeetingTemplateSections = filterByParent(
		sections,
		templateIDs,
		func(row *db.MeetingTemplateSectionExportRow) string { return row.TemplateID },
	)
	data.PersonMeetingTemplate = filterByParent(
		assignments,
		templateIDs,
		func(row *db.PersonTemplateAssignment) string { return row.TemplateID },
	)
	data.MeetingRecordSections = sliceOrEmpty(recordSections)
	data.MeetingRecords, err = mapMeetingRecords(records)
	if err != nil {
		return err
	}
	return nil
}

func (s *ExportAllService) loadGrowthRows(ctx context.Context, data *FullExportData) error {
	dimensions, err := s.repo.ListAllGrowthDimensions(ctx)
	if err != nil {
		return fmt.Errorf("load growth dimensions: %w", err)
	}
	labels, err := s.repo.ListAllGrowthDimensionLabels(ctx)
	if err != nil {
		return fmt.Errorf("load growth dimension labels: %w", err)
	}
	assessments, err := s.repo.ListAllGrowthAssessments(ctx)
	if err != nil {
		return fmt.Errorf("load growth assessments: %w", err)
	}
	data.GrowthDimensions = filterBy(
		dimensions,
		func(row *db.GrowthDimensionExportRow) bool { return !row.IsBuiltin },
	)
	dimensionIDs := idSet(
		data.GrowthDimensions,
		func(row *db.GrowthDimensionExportRow) string { return row.ID },
	)
	data.GrowthDimensionLabels = filterByParent(
		labels,
		dimensionIDs,
		func(row *db.GrowthDimensionLabelRow) string { return row.DimensionID },
	)
	data.GrowthAssessments = filterByParent(
		assessments,
		dimensionIDs,
		func(row *db.GrowthAssessmentExportRow) string { return row.DimensionID },
	)
	return nil
}

func (s *ExportAllService) loadOnboardingRows(ctx context.Context, data *FullExportData) error {
	templates, err := s.repo.ListAllOnboardingTemplates(ctx)
	if err != nil {
		return fmt.Errorf("load onboarding templates: %w", err)
	}
	milestones, err := s.repo.ListAllOnboardingTemplateMilestones(ctx)
	if err != nil {
		return fmt.Errorf("load onboarding template milestones: %w", err)
	}
	plans, err := s.repo.ListAllOnboardingPlans(ctx)
	if err != nil {
		return fmt.Errorf("load onboarding plans: %w", err)
	}
	planMilestones, err := s.repo.ListAllOnboardingPlanMilestones(ctx)
	if err != nil {
		return fmt.Errorf("load onboarding plan milestones: %w", err)
	}
	data.OnboardingTemplates = filterBy(
		templates,
		func(row *db.OnboardingTemplateExportRow) bool { return !row.IsBuiltin },
	)
	templateIDs := idSet(
		data.OnboardingTemplates,
		func(row *db.OnboardingTemplateExportRow) string { return row.ID },
	)
	data.OnboardingTemplateMilestones = filterByParent(
		milestones,
		templateIDs,
		func(row *db.OnboardingTemplateMilestoneExportRow) string { return row.TemplateID },
	)
	data.OnboardingPlans = filterOnboardingPlans(plans, templateIDs)
	planIDs := idSet(
		data.OnboardingPlans,
		func(row *db.OnboardingPlanExportRow) string { return row.ID },
	)
	data.OnboardingPlanMilestones = filterByParent(
		planMilestones,
		planIDs,
		func(row *db.OnboardingMilestoneExportRow) string { return row.PlanID },
	)
	return nil
}

func mapMeetingRecords(rows []*db.MeetingRecordExportRow) ([]*fullMeetingRecordExportRow, error) {
	items := make([]*fullMeetingRecordExportRow, 0, len(rows))
	for _, row := range rows {
		snapshot := json.RawMessage([]byte(row.TemplateSnapshot))
		if !json.Valid(snapshot) {
			return nil, fmt.Errorf("load meeting_records.template_snapshot for %s: invalid JSON", row.ID)
		}
		items = append(items, &fullMeetingRecordExportRow{
			ID:               row.ID,
			PersonID:         row.PersonID,
			TemplateName:     row.TemplateName,
			TemplateSnapshot: snapshot,
			Summary:          row.Summary,
			MeetingDate:      row.MeetingDate,
			CreatedAt:        row.CreatedAt,
			UpdatedAt:        row.UpdatedAt,
		})
	}
	return items, nil
}

func sliceOrEmpty[T any](items []*T) []*T {
	if items == nil {
		return make([]*T, 0)
	}
	return items
}

func filterBy[T any](items []*T, keep func(*T) bool) []*T {
	out := make([]*T, 0, len(items))
	for _, item := range items {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}

func filterByParent[T any](items []*T, allowed map[string]struct{}, parentID func(*T) string) []*T {
	return filterBy(items, func(item *T) bool {
		_, ok := allowed[parentID(item)]
		return ok
	})
}

func filterOnboardingPlans(
	items []*db.OnboardingPlanExportRow,
	allowedTemplateIDs map[string]struct{},
) []*db.OnboardingPlanExportRow {
	return filterBy(items, func(item *db.OnboardingPlanExportRow) bool {
		if item.TemplateID == nil {
			return true
		}
		_, ok := allowedTemplateIDs[*item.TemplateID]
		return ok
	})
}

func idSet[T any](items []*T, getID func(*T) string) map[string]struct{} {
	out := make(map[string]struct{}, len(items))
	for _, item := range items {
		out[getID(item)] = struct{}{}
	}
	return out
}
