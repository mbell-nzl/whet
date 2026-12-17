package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PersonExportRow is the backup representation of one person row.
type PersonExportRow struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	Role               *string    `json:"role"`
	Level              *string    `json:"level"`
	Relationship       string     `json:"relationship"`
	StartDate          *string    `json:"start_date"`
	Status             string     `json:"status"`
	NextMeetingAt      *time.Time `json:"next_meeting_at"`
	MeetingCadenceDays *int       `json:"meeting_cadence_days"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// PersonHistoryExportRow is the backup representation of one person history row.
type PersonHistoryExportRow struct {
	ID        string    `json:"id"`
	PersonID  string    `json:"person_id"`
	Field     string    `json:"field"`
	OldValue  *string   `json:"old_value"`
	NewValue  string    `json:"new_value"`
	ChangedAt time.Time `json:"changed_at"`
}

// PersonalContextExportRow is the backup representation of one personal context entry.
type PersonalContextExportRow struct {
	ID        string    `json:"id"`
	PersonID  string    `json:"person_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
}

// PersonalContextTypedRow is the backup representation of typed personal context values.
type PersonalContextTypedRow struct {
	PersonID      string `json:"person_id"`
	BirthdayMonth *int   `json:"birthday_month"`
	BirthdayDay   *int   `json:"birthday_day"`
	BirthdayYear  *int   `json:"birthday_year"`
}

// NoteExportRow is the backup representation of one note row.
type NoteExportRow struct {
	ID         string    `json:"id"`
	Content    string    `json:"content"`
	Category   *string   `json:"category"`
	Visibility string    `json:"visibility"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// GoalExportRow is the backup representation of one goal row.
type GoalExportRow struct {
	ID          string     `json:"id"`
	PersonID    string     `json:"person_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      string     `json:"status"`
	DueDate     *string    `json:"due_date"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ActionItemExportRow is the backup representation of one action item row.
type ActionItemExportRow struct {
	ID            string     `json:"id"`
	PersonID      string     `json:"person_id"`
	Description   string     `json:"description"`
	OwnerKind     string     `json:"owner_kind"`
	OwnerPersonID *string    `json:"owner_person_id"`
	Status        string     `json:"status"`
	DueDate       *string    `json:"due_date"`
	SourceType    *string    `json:"source_type"`
	SourceID      *string    `json:"source_id"`
	CompletedAt   *time.Time `json:"completed_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// InitiativeExportRow is the backup representation of one initiative row.
type InitiativeExportRow struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Status      string    `json:"status"`
	StartDate   *string   `json:"start_date"`
	EndDate     *string   `json:"end_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AgendaItemExportRow is the backup representation of one agenda item row.
type AgendaItemExportRow struct {
	ID        string    `json:"id"`
	PersonID  string    `json:"person_id"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ExportRepository loads every database row needed to build a full backup.
type ExportRepository interface {
	// ListAllPersons returns every exported person row in stable order.
	ListAllPersons(context.Context) ([]*PersonExportRow, error)
	// ListAllPersonHistory returns every exported person history row in stable order.
	ListAllPersonHistory(context.Context) ([]*PersonHistoryExportRow, error)
	// ListAllContextValues returns every exported personal context row in stable order.
	ListAllContextValues(context.Context) ([]*PersonalContextExportRow, error)
	// ListAllTypedContext returns every exported typed personal context row in stable order.
	ListAllTypedContext(context.Context) ([]*PersonalContextTypedRow, error)
	// ListAllNotes returns every exported note row in stable order.
	ListAllNotes(context.Context) ([]*NoteExportRow, error)
	// ListAllNotePersonLinks returns every exported note-person link in stable order.
	ListAllNotePersonLinks(context.Context) ([]*NotePersonLink, error)
	// ListAllNoteLabels returns every exported note label row in stable order.
	ListAllNoteLabels(context.Context) ([]*NoteLabelRow, error)
	// ListAllNoteReferences returns every exported note reference row in stable order.
	ListAllNoteReferences(context.Context) ([]*NoteReferenceRow, error)
	// ListAllNoteInitiativeLinks returns every exported note-initiative link in stable order.
	ListAllNoteInitiativeLinks(context.Context) ([]*NoteInitiativeLink, error)
	// ListAllNoteMeetingLinks returns every exported note-meeting link in stable order.
	ListAllNoteMeetingLinks(context.Context) ([]*NoteMeetingLink, error)
	// ListAllNoteMilestoneLinks returns every exported note-milestone link in stable order.
	ListAllNoteMilestoneLinks(context.Context) ([]*NoteMilestoneLink, error)
	// ListAllGoals returns every exported goal row in stable order.
	ListAllGoals(context.Context) ([]*GoalExportRow, error)
	// ListAllActions returns every exported action item row in stable order.
	ListAllActions(context.Context) ([]*ActionItemExportRow, error)
	// ListAllInitiatives returns every exported initiative row in stable order.
	ListAllInitiatives(context.Context) ([]*InitiativeExportRow, error)
	// ListAllInitiativePersonLinks returns every exported initiative-person link in stable order.
	ListAllInitiativePersonLinks(context.Context) ([]*InitiativePersonLink, error)
	// ListAllAgendaItems returns every exported agenda item row in stable order.
	ListAllAgendaItems(context.Context) ([]*AgendaItemExportRow, error)
	// ListAllMeetingTemplates returns every exported meeting template row in stable order.
	ListAllMeetingTemplates(context.Context) ([]*MeetingTemplateExportRow, error)
	// ListAllMeetingTemplateSections returns every exported meeting template section row in stable order.
	ListAllMeetingTemplateSections(context.Context) ([]*MeetingTemplateSectionExportRow, error)
	// ListAllPersonTemplateAssignments returns every exported person-template assignment row in stable order.
	ListAllPersonTemplateAssignments(context.Context) ([]*PersonTemplateAssignment, error)
	// ListAllMeetingRecords returns every exported meeting record row in stable order.
	ListAllMeetingRecords(context.Context) ([]*MeetingRecordExportRow, error)
	// ListAllMeetingRecordSections returns every exported meeting record section row in stable order.
	ListAllMeetingRecordSections(context.Context) ([]*MeetingRecordSectionExportRow, error)
	// ListAllGrowthDimensions returns every exported growth dimension row in stable order.
	ListAllGrowthDimensions(context.Context) ([]*GrowthDimensionExportRow, error)
	// ListAllGrowthDimensionLabels returns every exported growth dimension label row in stable order.
	ListAllGrowthDimensionLabels(context.Context) ([]*GrowthDimensionLabelRow, error)
	// ListAllGrowthAssessments returns every exported growth assessment row in stable order.
	ListAllGrowthAssessments(context.Context) ([]*GrowthAssessmentExportRow, error)
	// ListAllOnboardingTemplates returns every exported onboarding template row in stable order.
	ListAllOnboardingTemplates(context.Context) ([]*OnboardingTemplateExportRow, error)
	// ListAllOnboardingTemplateMilestones returns every exported onboarding template milestone row in stable order.
	ListAllOnboardingTemplateMilestones(context.Context) ([]*OnboardingTemplateMilestoneExportRow, error)
	// ListAllOnboardingPlans returns every exported onboarding plan row in stable order.
	ListAllOnboardingPlans(context.Context) ([]*OnboardingPlanExportRow, error)
	// ListAllOnboardingPlanMilestones returns every exported onboarding milestone row in stable order.
	ListAllOnboardingPlanMilestones(context.Context) ([]*OnboardingMilestoneExportRow, error)
}

const (
	qPersons = `SELECT id, name, role, level, relationship, start_date,
status, next_meeting_at, meeting_cadence_days, created_at, updated_at
FROM persons ORDER BY id`
	qHistory = `SELECT id, person_id, field, old_value, new_value, changed_at
FROM person_history ORDER BY changed_at, id`
	qContext      = `SELECT id, person_id, key, value, created_at FROM personal_context ORDER BY id`
	qTypedContext = `SELECT person_id, birthday_month, birthday_day, birthday_year
FROM personal_context_typed ORDER BY person_id`
	qNotes          = `SELECT id, content, category, visibility, created_at, updated_at FROM notes ORDER BY id`
	qNotePersons    = `SELECT note_id, person_id FROM note_persons ORDER BY note_id, person_id`
	qNoteLabels     = `SELECT note_id, label FROM note_labels ORDER BY note_id, label`
	qNoteRefs       = `SELECT note_id, url FROM note_references ORDER BY note_id, url`
	qNoteInitiative = `SELECT note_id, initiative_id FROM note_initiatives ORDER BY note_id, initiative_id`
	qNoteMeetings   = `SELECT note_id, meeting_id FROM note_meetings ORDER BY note_id, meeting_id`
	qNoteMilestones = `SELECT note_id, milestone_id FROM note_milestones ORDER BY note_id, milestone_id`
	qGoals          = `SELECT id, person_id, title, description, status, due_date,
completed_at, created_at, updated_at FROM goals ORDER BY id`
	qActions = `SELECT id, person_id, description, owner_kind, owner_person_id, status, due_date,
source_type, source_id, completed_at, created_at, updated_at FROM action_items ORDER BY id`
	qInitiatives = `SELECT id, title, description, status, start_date, end_date,
created_at, updated_at FROM initiatives ORDER BY id`
	qInitiativePeople = `SELECT initiative_id, person_id FROM initiative_persons ORDER BY initiative_id, person_id`
	qAgenda           = `SELECT id, person_id, content, status, created_at, updated_at
FROM agenda_items ORDER BY id`
)

type exportRepository struct{ conn *sql.DB }
type rowScanner interface{ Scan(dest ...any) error }

// NewExportRepository creates an ExportRepository backed by a live database connection.
func NewExportRepository(conn *sql.DB) ExportRepository { return &exportRepository{conn: conn} }

func (r *exportRepository) ListAllPersons(ctx context.Context) ([]*PersonExportRow, error) {
	return queryExportRows(ctx, r.conn, qPersons, "list all persons", scanPersonExportRow)
}

func (r *exportRepository) ListAllPersonHistory(ctx context.Context) ([]*PersonHistoryExportRow, error) {
	return queryExportRows(ctx, r.conn, qHistory, "list all person history", scanPersonHistoryExportRow)
}

func (r *exportRepository) ListAllContextValues(ctx context.Context) ([]*PersonalContextExportRow, error) {
	return queryExportRows(ctx, r.conn, qContext, "list all context values", scanContextExportRow)
}

func (r *exportRepository) ListAllTypedContext(ctx context.Context) ([]*PersonalContextTypedRow, error) {
	return queryExportRows(ctx, r.conn, qTypedContext, "list all typed context", scanTypedContextExportRow)
}

func (r *exportRepository) ListAllNotes(ctx context.Context) ([]*NoteExportRow, error) {
	return queryExportRows(ctx, r.conn, qNotes, "list all notes", scanNoteExportRow)
}

func (r *exportRepository) ListAllNotePersonLinks(ctx context.Context) ([]*NotePersonLink, error) {
	return queryExportRows(ctx, r.conn, qNotePersons, "list all note persons", scanNotePersonLink)
}

func (r *exportRepository) ListAllNoteLabels(ctx context.Context) ([]*NoteLabelRow, error) {
	return queryExportRows(ctx, r.conn, qNoteLabels, "list all note labels", scanNoteLabelRow)
}

func (r *exportRepository) ListAllNoteReferences(ctx context.Context) ([]*NoteReferenceRow, error) {
	return queryExportRows(ctx, r.conn, qNoteRefs, "list all note references", scanNoteReferenceRow)
}

func (r *exportRepository) ListAllNoteInitiativeLinks(ctx context.Context) ([]*NoteInitiativeLink, error) {
	return queryExportRows(ctx, r.conn, qNoteInitiative, "list all note initiatives", scanNoteInitiativeLink)
}

func (r *exportRepository) ListAllNoteMeetingLinks(ctx context.Context) ([]*NoteMeetingLink, error) {
	return queryExportRows(ctx, r.conn, qNoteMeetings, "list all note meetings", scanNoteMeetingLink)
}

func (r *exportRepository) ListAllNoteMilestoneLinks(ctx context.Context) ([]*NoteMilestoneLink, error) {
	return queryExportRows(ctx, r.conn, qNoteMilestones, "list all note milestones", scanNoteMilestoneLink)
}

func (r *exportRepository) ListAllGoals(ctx context.Context) ([]*GoalExportRow, error) {
	return queryExportRows(ctx, r.conn, qGoals, "list all goals", scanGoalExportRow)
}

func (r *exportRepository) ListAllActions(ctx context.Context) ([]*ActionItemExportRow, error) {
	return queryExportRows(ctx, r.conn, qActions, "list all actions", scanActionExportRow)
}

func (r *exportRepository) ListAllInitiatives(ctx context.Context) ([]*InitiativeExportRow, error) {
	return queryExportRows(ctx, r.conn, qInitiatives, "list all initiatives", scanInitiativeExportRow)
}

func (r *exportRepository) ListAllInitiativePersonLinks(ctx context.Context) ([]*InitiativePersonLink, error) {
	return queryExportRows(ctx, r.conn, qInitiativePeople, "list all initiative persons", scanInitiativePersonLink)
}

func (r *exportRepository) ListAllAgendaItems(ctx context.Context) ([]*AgendaItemExportRow, error) {
	return queryExportRows(ctx, r.conn, qAgenda, "list all agenda items", scanAgendaExportRow)
}

func queryExportRows[T any](
	ctx context.Context,
	conn *sql.DB,
	query string,
	op string,
	scan func(rowScanner) (*T, error),
) ([]*T, error) {
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer func() { _ = rows.Close() }()
	items := make([]*T, 0)
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s rows: %w", op, err)
	}
	return items, nil
}
