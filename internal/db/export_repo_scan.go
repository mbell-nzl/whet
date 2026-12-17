package db

import (
	"database/sql"
	"fmt"
	"time"
)

func scanMeetingTemplateExportRow(s rowScanner) (*MeetingTemplateExportRow, error) {
	row := &MeetingTemplateExportRow{}
	var description sql.NullString
	var isBuiltin int
	var createdAt, updatedAt string
	if err := s.Scan(&row.ID, &row.Name, &description, &isBuiltin, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("scan meeting_templates row: %w", err)
	}
	var err error
	row.Description, row.IsBuiltin = nullStringPtr(description), isBuiltin == 1
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "meeting_templates.created_at", "meeting_templates.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}

func scanMeetingTemplateSectionExportRow(s rowScanner) (*MeetingTemplateSectionExportRow, error) {
	row := &MeetingTemplateSectionExportRow{}
	var description sql.NullString
	if err := s.Scan(&row.ID, &row.TemplateID, &row.Name, &description, &row.SortOrder); err != nil {
		return nil, fmt.Errorf("scan meeting_template_sections row: %w", err)
	}
	row.Description = nullStringPtr(description)
	return row, nil
}

func scanPersonTemplateAssignment(s rowScanner) (*PersonTemplateAssignment, error) {
	row := &PersonTemplateAssignment{}
	return row, scanInto(s, "scan person_meeting_template row", &row.PersonID, &row.TemplateID)
}

func scanMeetingRecordExportRow(s rowScanner) (*MeetingRecordExportRow, error) {
	row := &MeetingRecordExportRow{}
	var summary sql.NullString
	var createdAt, updatedAt string
	if err := s.Scan(
		&row.ID, &row.PersonID, &row.TemplateName, &row.TemplateSnapshot, &summary, &row.MeetingDate, &createdAt, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan meeting_records row: %w", err)
	}
	var err error
	row.Summary = nullStringPtr(summary)
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "meeting_records.created_at", "meeting_records.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}

func scanMeetingRecordSectionExportRow(s rowScanner) (*MeetingRecordSectionExportRow, error) {
	row := &MeetingRecordSectionExportRow{}
	var content sql.NullString
	if err := s.Scan(&row.ID, &row.MeetingID, &row.SectionName, &content, &row.SortOrder); err != nil {
		return nil, fmt.Errorf("scan meeting_record_sections row: %w", err)
	}
	row.Content = nullStringPtr(content)
	return row, nil
}

func scanGrowthDimensionExportRow(s rowScanner) (*GrowthDimensionExportRow, error) {
	row := &GrowthDimensionExportRow{}
	var groupName, description sql.NullString
	var createdAt string
	if err := s.Scan(
		&row.ID, &row.Name, &groupName, &description, &row.ScaleMin, &row.ScaleMax, &row.SortOrder, &createdAt,
	); err != nil {
		return nil, fmt.Errorf("scan growth_dimensions row: %w", err)
	}
	var err error
	row.GroupName, row.Description = nullStringPtr(groupName), nullStringPtr(description)
	_, row.IsBuiltin = builtinGrowthDimensionNames[row.Name]
	if row.CreatedAt, err = parseRequiredTimestamp(createdAt, "growth_dimensions.created_at"); err != nil {
		return nil, err
	}
	return row, nil
}

func scanGrowthDimensionLabelRow(s rowScanner) (*GrowthDimensionLabelRow, error) {
	row := &GrowthDimensionLabelRow{}
	return row, scanInto(s, "scan growth_dimension_labels row", &row.DimensionID, &row.Level, &row.Label)
}

func scanInitiativePersonLink(s rowScanner) (*InitiativePersonLink, error) {
	row := &InitiativePersonLink{}
	return row, scanInto(s, "scan initiative_persons row", &row.InitiativeID, &row.PersonID)
}

func scanGrowthAssessmentExportRow(s rowScanner) (*GrowthAssessmentExportRow, error) {
	row := &GrowthAssessmentExportRow{}
	var note sql.NullString
	var assessedAt string
	if err := s.Scan(&row.ID, &row.PersonID, &row.DimensionID, &row.Rating, &note, &assessedAt); err != nil {
		return nil, fmt.Errorf("scan growth_assessments row: %w", err)
	}
	var err error
	row.Note = nullStringPtr(note)
	if row.AssessedAt, err = parseRequiredTimestamp(assessedAt, "growth_assessments.assessed_at"); err != nil {
		return nil, err
	}
	return row, nil
}

func scanOnboardingTemplateExportRow(s rowScanner) (*OnboardingTemplateExportRow, error) {
	row := &OnboardingTemplateExportRow{}
	var description sql.NullString
	var createdAt string
	if err := s.Scan(&row.ID, &row.Name, &description, &createdAt); err != nil {
		return nil, fmt.Errorf("scan onboarding_templates row: %w", err)
	}
	var err error
	row.Description, row.IsBuiltin = nullStringPtr(description), isBuiltinOnboardingTemplateName(row.Name)
	if row.CreatedAt, err = parseRequiredTimestamp(createdAt, "onboarding_templates.created_at"); err != nil {
		return nil, err
	}
	return row, nil
}

func scanOnboardingTemplateMilestoneExportRow(s rowScanner) (*OnboardingTemplateMilestoneExportRow, error) {
	row := &OnboardingTemplateMilestoneExportRow{}
	var description, category sql.NullString
	if err := s.Scan(
		&row.ID, &row.TemplateID, &row.Title, &description, &category, &row.DaysFromStart, &row.SortOrder,
	); err != nil {
		return nil, fmt.Errorf("scan onboarding_template_milestones row: %w", err)
	}
	row.Description, row.Category = nullStringPtr(description), nullStringPtr(category)
	return row, nil
}

func scanOnboardingPlanExportRow(s rowScanner) (*OnboardingPlanExportRow, error) {
	row := &OnboardingPlanExportRow{}
	var templateID sql.NullString
	var createdAt string
	if err := s.Scan(&row.ID, &row.PersonID, &templateID, &row.Status, &createdAt); err != nil {
		return nil, fmt.Errorf("scan onboarding_plans row: %w", err)
	}
	var err error
	row.TemplateID = nullStringPtr(templateID)
	if row.CreatedAt, err = parseRequiredTimestamp(createdAt, "onboarding_plans.created_at"); err != nil {
		return nil, err
	}
	return row, nil
}

func scanOnboardingMilestoneExportRow(s rowScanner) (*OnboardingMilestoneExportRow, error) {
	row := &OnboardingMilestoneExportRow{}
	var description, category, completedAt sql.NullString
	if err := s.Scan(
		&row.ID, &row.PlanID, &row.Title, &description, &category,
		&row.ExpectedDate, &row.Status, &completedAt, &row.SortOrder,
	); err != nil {
		return nil, fmt.Errorf("scan onboarding_milestones row: %w", err)
	}
	var err error
	row.Description, row.Category = nullStringPtr(description), nullStringPtr(category)
	if row.CompletedAt, err = parseNullableTimestamp(completedAt, "onboarding_milestones.completed_at"); err != nil {
		return nil, err
	}
	return row, nil
}

func scanInto(s rowScanner, op string, dest ...any) error {
	if err := s.Scan(dest...); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func nullStringPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	value := v.String
	return &value
}

func nullIntPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	value := int(v.Int64)
	return &value
}

func parseNullableTimestamp(v sql.NullString, field string) (*time.Time, error) {
	if !v.Valid {
		return nil, nil
	}
	parsed, err := parseTimestamp(v.String)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", field, err)
	}
	return &parsed, nil
}

func parseCreatedUpdated(createdAt, updatedAt, createdField, updatedField string) (time.Time, time.Time, error) {
	created, err := parseRequiredTimestamp(createdAt, createdField)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	updated, err := parseRequiredTimestamp(updatedAt, updatedField)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return created, updated, nil
}

func parseRequiredTimestamp(raw string, field string) (time.Time, error) {
	parsed, err := parseTimestamp(raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse %s: %w", field, err)
	}
	return parsed, nil
}

func parseTimestamp(raw string) (time.Time, error) {
	if parsed, err := time.Parse(sortableTimestampLayout, raw); err == nil {
		return parsed, nil
	}
	return time.Parse(time.RFC3339, raw)
}
