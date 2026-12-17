package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const importTimestampLayout = "2006-01-02T15:04:05.000000000Z07:00"

// ImportWriteResult reports whether an import row inserted, updated, or skipped.
type ImportWriteResult string

const (
	// ImportWriteInserted means the imported row would create or created a row.
	ImportWriteInserted ImportWriteResult = "inserted"
	// ImportWriteUpdated means the imported row would update or updated a row.
	ImportWriteUpdated ImportWriteResult = "updated"
	// ImportWriteSkipped means the imported row was skipped because the row exists.
	ImportWriteSkipped ImportWriteResult = "skipped"
)

// MeetingRecordImportRow is the import representation of one meeting record row.
type MeetingRecordImportRow struct {
	ID               string
	PersonID         string
	TemplateName     string
	TemplateSnapshot string
	Summary          *string
	MeetingDate      string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ImportRepository persists one full backup import without exposing SQL to callers.
type ImportRepository interface {
	WithTx(context.Context, func(ImportRepository) error) error

	FindPersonIDByRelationship(context.Context, string) (string, bool, error)
	PersonExists(context.Context, string) (bool, error)
	InitiativeExists(context.Context, string) (bool, error)
	MeetingTemplateExists(context.Context, string) (bool, error)
	MeetingRecordExists(context.Context, string) (bool, error)
	GrowthDimensionExists(context.Context, string) (bool, error)
	OnboardingTemplateExists(context.Context, string) (bool, error)
	OnboardingPlanExists(context.Context, string) (bool, error)
	OnboardingMilestoneExists(context.Context, string) (bool, error)

	ImportPerson(context.Context, *PersonExportRow, string, bool, bool) (ImportWriteResult, error)
	ImportPersonHistory(context.Context, *PersonHistoryExportRow, string, bool, bool) (ImportWriteResult, error)
	ImportContextValue(context.Context, *PersonalContextExportRow, string, bool, bool) (ImportWriteResult, error)
	ImportTypedContext(context.Context, *PersonalContextTypedRow, string, bool, bool) (ImportWriteResult, error)
	ImportNote(context.Context, *NoteExportRow, bool, bool) (ImportWriteResult, error)
	ImportNotePerson(context.Context, *NotePersonLink, string, bool, bool) (ImportWriteResult, error)
	ImportNoteLabel(context.Context, *NoteLabelRow, bool, bool) (ImportWriteResult, error)
	ImportNoteReference(context.Context, *NoteReferenceRow, string, bool, bool) (ImportWriteResult, error)
	ImportGoal(context.Context, *GoalExportRow, string, bool, bool) (ImportWriteResult, error)
	ImportActionItem(context.Context, *ActionItemExportRow, string, *string, bool, bool) (ImportWriteResult, error)
	ImportInitiative(context.Context, *InitiativeExportRow, bool, bool) (ImportWriteResult, error)
	ImportInitiativePerson(context.Context, *InitiativePersonLink, string, bool, bool) (ImportWriteResult, error)
	ImportNoteInitiative(context.Context, *NoteInitiativeLink, bool, bool) (ImportWriteResult, error)
	ImportAgendaItem(context.Context, *AgendaItemExportRow, string, bool, bool) (ImportWriteResult, error)
	ImportMeetingTemplate(context.Context, *MeetingTemplateExportRow, bool, bool) (ImportWriteResult, error)
	ImportMeetingTemplateSection(context.Context, *MeetingTemplateSectionExportRow, bool, bool) (ImportWriteResult, error)
	ImportPersonMeetingTemplate(context.Context, *PersonTemplateAssignment, string, bool, bool) (ImportWriteResult, error)
	ImportMeetingRecord(context.Context, *MeetingRecordImportRow, bool, bool) (ImportWriteResult, error)
	ImportMeetingRecordSection(context.Context, *MeetingRecordSectionExportRow, bool, bool) (ImportWriteResult, error)
	ImportNoteMeeting(context.Context, *NoteMeetingLink, bool, bool) (ImportWriteResult, error)
	ImportGrowthDimension(context.Context, *GrowthDimensionExportRow, bool, bool) (ImportWriteResult, error)
	ImportGrowthDimensionLabel(context.Context, *GrowthDimensionLabelRow, bool, bool) (ImportWriteResult, error)
	ImportGrowthAssessment(context.Context, *GrowthAssessmentExportRow, string, bool, bool) (ImportWriteResult, error)
	ImportOnboardingTemplate(context.Context, *OnboardingTemplateExportRow, bool, bool) (ImportWriteResult, error)
	ImportOnboardingTemplateMilestone(
		context.Context,
		*OnboardingTemplateMilestoneExportRow,
		bool,
		bool,
	) (ImportWriteResult, error)
	ImportOnboardingPlan(context.Context, *OnboardingPlanExportRow, string, bool, bool) (ImportWriteResult, error)
	ImportOnboardingPlanMilestone(context.Context, *OnboardingMilestoneExportRow, bool, bool) (ImportWriteResult, error)
	ImportNoteMilestone(context.Context, *NoteMilestoneLink, bool, bool) (ImportWriteResult, error)
}

type importQueryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type importRepository struct {
	conn *sql.DB
	q    importQueryer
}

type importMutation struct {
	query string
	args  []any
	op    string
}

// NewImportRepository returns a SQLite-backed ImportRepository.
func NewImportRepository(conn *sql.DB) ImportRepository {
	return &importRepository{conn: conn, q: conn}
}

func (r *importRepository) WithTx(ctx context.Context, fn func(ImportRepository) error) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin import tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := fn(&importRepository{conn: r.conn, q: tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit import tx: %w", err)
	}
	return nil
}

func (r *importRepository) FindPersonIDByRelationship(ctx context.Context, relationship string) (string, bool, error) {
	var id string
	err := r.q.QueryRowContext(ctx, `SELECT id FROM persons WHERE relationship = ? LIMIT 1`, relationship).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("find person by relationship %q: %w", relationship, err)
	}
	return id, true, nil
}

func (r *importRepository) PersonExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check person "+id, `SELECT 1 FROM persons WHERE id = ?`, id)
}

func (r *importRepository) InitiativeExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check initiative "+id, `SELECT 1 FROM initiatives WHERE id = ?`, id)
}

func (r *importRepository) MeetingTemplateExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check meeting template "+id, `SELECT 1 FROM meeting_templates WHERE id = ?`, id)
}

func (r *importRepository) MeetingRecordExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check meeting record "+id, `SELECT 1 FROM meeting_records WHERE id = ?`, id)
}

func (r *importRepository) GrowthDimensionExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check growth dimension "+id, `SELECT 1 FROM growth_dimensions WHERE id = ?`, id)
}

func (r *importRepository) OnboardingTemplateExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check onboarding template "+id, `SELECT 1 FROM onboarding_templates WHERE id = ?`, id)
}

func (r *importRepository) OnboardingPlanExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check onboarding plan "+id, `SELECT 1 FROM onboarding_plans WHERE id = ?`, id)
}

func (r *importRepository) OnboardingMilestoneExists(ctx context.Context, id string) (bool, error) {
	return r.hasRow(ctx, "check onboarding milestone "+id, `SELECT 1 FROM onboarding_milestones WHERE id = ?`, id)
}

func (r *importRepository) hasRow(ctx context.Context, op, query string, args ...any) (bool, error) {
	var one int
	err := r.q.QueryRowContext(ctx, query, args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", op, err)
	}
	return true, nil
}

func (r *importRepository) importRow(
	ctx context.Context,
	overwrite bool,
	dryRun bool,
	existsOp string,
	existsQuery string,
	existsArgs []any,
	insert importMutation,
	update importMutation,
) (ImportWriteResult, error) {
	exists, err := r.hasRow(ctx, existsOp, existsQuery, existsArgs...)
	if err != nil {
		return "", err
	}
	switch {
	case !exists:
		if !dryRun {
			if _, err := r.q.ExecContext(ctx, insert.query, insert.args...); err != nil {
				return "", fmt.Errorf("%s: %w", insert.op, err)
			}
		}
		return ImportWriteInserted, nil
	case overwrite:
		if !dryRun && update.query != "" {
			if _, err := r.q.ExecContext(ctx, update.query, update.args...); err != nil {
				return "", fmt.Errorf("%s: %w", update.op, err)
			}
		}
		return ImportWriteUpdated, nil
	default:
		return ImportWriteSkipped, nil
	}
}

func formatImportTime(t time.Time) string {
	return t.UTC().Format(importTimestampLayout)
}

func formatNullableImportTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatImportTime(*t)
}
