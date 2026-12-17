package db

import (
	"context"
	"time"
)

// MeetingTemplateExportRow is the backup representation of one meeting template row.
type MeetingTemplateExportRow struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsBuiltin   bool      `json:"is_builtin"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NotePersonLink is the backup representation of one note-person relationship row.
type NotePersonLink struct {
	NoteID   string `json:"note_id"`
	PersonID string `json:"person_id"`
}

// NoteLabelRow is the backup representation of one note label row.
type NoteLabelRow struct {
	NoteID string `json:"note_id"`
	Label  string `json:"label"`
}

// NoteReferenceRow is the backup representation of one note reference row.
type NoteReferenceRow struct {
	NoteID string `json:"note_id"`
	URL    string `json:"url"`
}

// NoteInitiativeLink is the backup representation of one note-initiative relationship row.
type NoteInitiativeLink struct {
	NoteID       string `json:"note_id"`
	InitiativeID string `json:"initiative_id"`
}

// NoteMeetingLink is the backup representation of one note-meeting relationship row.
type NoteMeetingLink struct {
	NoteID    string `json:"note_id"`
	MeetingID string `json:"meeting_id"`
}

// NoteMilestoneLink is the backup representation of one note-milestone relationship row.
type NoteMilestoneLink struct {
	NoteID      string `json:"note_id"`
	MilestoneID string `json:"milestone_id"`
}

// InitiativePersonLink is the backup representation of one initiative-person relationship row.
type InitiativePersonLink struct {
	InitiativeID string `json:"initiative_id"`
	PersonID     string `json:"person_id"`
}

// MeetingTemplateSectionExportRow is the backup representation of one meeting template section row.
type MeetingTemplateSectionExportRow struct {
	ID          string  `json:"id"`
	TemplateID  string  `json:"template_id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	SortOrder   int     `json:"sort_order"`
}

// PersonTemplateAssignment is the backup representation of one person-template assignment row.
type PersonTemplateAssignment struct {
	PersonID   string `json:"person_id"`
	TemplateID string `json:"template_id"`
}

// MeetingRecordExportRow is the backup representation of one meeting record row.
type MeetingRecordExportRow struct {
	ID               string    `json:"id"`
	PersonID         string    `json:"person_id"`
	TemplateName     string    `json:"template_name"`
	TemplateSnapshot string    `json:"template_snapshot"`
	Summary          *string   `json:"summary"`
	MeetingDate      string    `json:"meeting_date"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// MeetingRecordSectionExportRow is the backup representation of one meeting record section row.
type MeetingRecordSectionExportRow struct {
	ID          string  `json:"id"`
	MeetingID   string  `json:"meeting_id"`
	SectionName string  `json:"section_name"`
	Content     *string `json:"content"`
	SortOrder   int     `json:"sort_order"`
}

// GrowthDimensionExportRow is the backup representation of one growth dimension row.
type GrowthDimensionExportRow struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	GroupName   *string   `json:"group_name"`
	Description *string   `json:"description"`
	ScaleMin    int       `json:"scale_min"`
	ScaleMax    int       `json:"scale_max"`
	SortOrder   int       `json:"sort_order"`
	IsBuiltin   bool      `json:"is_builtin"`
	CreatedAt   time.Time `json:"created_at"`
}

// GrowthDimensionLabelRow is the backup representation of one growth dimension label row.
type GrowthDimensionLabelRow struct {
	DimensionID string `json:"dimension_id"`
	Level       int    `json:"level"`
	Label       string `json:"label"`
}

// GrowthAssessmentExportRow is the backup representation of one growth assessment row.
type GrowthAssessmentExportRow struct {
	ID          string    `json:"id"`
	PersonID    string    `json:"person_id"`
	DimensionID string    `json:"dimension_id"`
	Rating      int       `json:"rating"`
	Note        *string   `json:"note"`
	AssessedAt  time.Time `json:"assessed_at"`
}

// OnboardingTemplateExportRow is the backup representation of one onboarding template row.
type OnboardingTemplateExportRow struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsBuiltin   bool      `json:"is_builtin"`
	CreatedAt   time.Time `json:"created_at"`
}

// OnboardingTemplateMilestoneExportRow is the backup representation of one onboarding template milestone row.
type OnboardingTemplateMilestoneExportRow struct {
	ID            string  `json:"id"`
	TemplateID    string  `json:"template_id"`
	Title         string  `json:"title"`
	Description   *string `json:"description"`
	Category      *string `json:"category"`
	DaysFromStart int     `json:"days_from_start"`
	SortOrder     int     `json:"sort_order"`
}

// OnboardingPlanExportRow is the backup representation of one onboarding plan row.
type OnboardingPlanExportRow struct {
	ID         string    `json:"id"`
	PersonID   string    `json:"person_id"`
	TemplateID *string   `json:"template_id"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// OnboardingMilestoneExportRow is the backup representation of one onboarding milestone row.
type OnboardingMilestoneExportRow struct {
	ID           string     `json:"id"`
	PlanID       string     `json:"plan_id"`
	Title        string     `json:"title"`
	Description  *string    `json:"description"`
	Category     *string    `json:"category"`
	ExpectedDate string     `json:"expected_date"`
	Status       string     `json:"status"`
	CompletedAt  *time.Time `json:"completed_at"`
	SortOrder    int        `json:"sort_order"`
}

var builtinGrowthDimensionNames = map[string]struct{}{
	"Technical Depth": {}, "Communication": {}, "Ownership & Delivery": {},
	"Collaboration": {}, "Leadership & Influence": {},
}

const (
	qMT = `SELECT id, name, description, is_builtin, created_at, updated_at
FROM meeting_templates ORDER BY id`
	qMS = `SELECT id, template_id, name, description, sort_order
FROM meeting_template_sections ORDER BY template_id, sort_order, id`
	qPT = `SELECT person_id, template_id FROM person_meeting_template ORDER BY person_id`
	qMR = `SELECT id, person_id, template_name, template_snapshot, summary, meeting_date, created_at, updated_at
FROM meeting_records ORDER BY id`
	qMRS = `SELECT id, meeting_id, section_name, content, sort_order
FROM meeting_record_sections ORDER BY meeting_id, sort_order, id`
	qGD = `SELECT id, name, group_name, description, scale_min, scale_max, sort_order, created_at
FROM growth_dimensions ORDER BY id`
	qGL = `SELECT dimension_id, level, label FROM growth_dimension_labels ORDER BY dimension_id, level`
	qGA = `SELECT id, person_id, dimension_id, rating, note, assessed_at FROM growth_assessments ORDER BY id`
	qOT = `SELECT id, name, description, created_at FROM onboarding_templates ORDER BY id`
	qTM = `SELECT id, template_id, title, description, category, days_from_start, sort_order
FROM onboarding_template_milestones ORDER BY template_id, sort_order, id`
	qOP = `SELECT id, person_id, template_id, status, created_at FROM onboarding_plans ORDER BY id`
	qOM = `SELECT id, plan_id, title, description, category, expected_date, status, completed_at, sort_order
FROM onboarding_milestones ORDER BY plan_id, sort_order, id`
)

func (r *exportRepository) ListAllMeetingTemplates(ctx context.Context) ([]*MeetingTemplateExportRow, error) {
	return queryExportRows(ctx, r.conn, qMT, "list all meeting templates", scanMeetingTemplateExportRow)
}
func (r *exportRepository) ListAllMeetingTemplateSections(
	ctx context.Context,
) ([]*MeetingTemplateSectionExportRow, error) {
	return queryExportRows(ctx, r.conn, qMS, "template sections", scanMeetingTemplateSectionExportRow)
}
func (r *exportRepository) ListAllPersonTemplateAssignments(ctx context.Context) ([]*PersonTemplateAssignment, error) {
	return queryExportRows(ctx, r.conn, qPT, "person templates", scanPersonTemplateAssignment)
}
func (r *exportRepository) ListAllMeetingRecords(ctx context.Context) ([]*MeetingRecordExportRow, error) {
	return queryExportRows(ctx, r.conn, qMR, "list all meeting records", scanMeetingRecordExportRow)
}
func (r *exportRepository) ListAllMeetingRecordSections(ctx context.Context) ([]*MeetingRecordSectionExportRow, error) {
	return queryExportRows(ctx, r.conn, qMRS, "record sections", scanMeetingRecordSectionExportRow)
}
func (r *exportRepository) ListAllGrowthDimensions(ctx context.Context) ([]*GrowthDimensionExportRow, error) {
	return queryExportRows(ctx, r.conn, qGD, "list all growth dimensions", scanGrowthDimensionExportRow)
}
func (r *exportRepository) ListAllGrowthDimensionLabels(ctx context.Context) ([]*GrowthDimensionLabelRow, error) {
	return queryExportRows(ctx, r.conn, qGL, "list all growth dimension labels", scanGrowthDimensionLabelRow)
}
func (r *exportRepository) ListAllGrowthAssessments(ctx context.Context) ([]*GrowthAssessmentExportRow, error) {
	return queryExportRows(ctx, r.conn, qGA, "list all growth assessments", scanGrowthAssessmentExportRow)
}
func (r *exportRepository) ListAllOnboardingTemplates(ctx context.Context) ([]*OnboardingTemplateExportRow, error) {
	return queryExportRows(ctx, r.conn, qOT, "onboarding templates", scanOnboardingTemplateExportRow)
}
func (r *exportRepository) ListAllOnboardingTemplateMilestones(
	ctx context.Context,
) ([]*OnboardingTemplateMilestoneExportRow, error) {
	return queryExportRows(ctx, r.conn, qTM, "milestones", scanOnboardingTemplateMilestoneExportRow)
}
func (r *exportRepository) ListAllOnboardingPlans(ctx context.Context) ([]*OnboardingPlanExportRow, error) {
	return queryExportRows(ctx, r.conn, qOP, "list all onboarding plans", scanOnboardingPlanExportRow)
}
func (r *exportRepository) ListAllOnboardingPlanMilestones(
	ctx context.Context,
) ([]*OnboardingMilestoneExportRow, error) {
	return queryExportRows(ctx, r.conn, qOM, "plan milestones", scanOnboardingMilestoneExportRow)
}
