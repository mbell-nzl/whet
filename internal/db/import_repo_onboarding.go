package db

import "context"

func (r *importRepository) ImportOnboardingTemplate(
	ctx context.Context,
	row *OnboardingTemplateExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported onboarding template "+row.ID,
		`SELECT 1 FROM onboarding_templates WHERE id = ?`, []any{row.ID},
		importMutation{
			op:    "insert imported onboarding template " + row.ID,
			query: `INSERT INTO onboarding_templates (id, name, description, created_at) VALUES (?, ?, ?, ?)`,
			args:  []any{row.ID, row.Name, row.Description, formatImportTime(row.CreatedAt)},
		},
		importMutation{
			op:    "update imported onboarding template " + row.ID,
			query: `UPDATE onboarding_templates SET name = ?, description = ?, created_at = ? WHERE id = ?`,
			args:  []any{row.Name, row.Description, formatImportTime(row.CreatedAt), row.ID},
		},
	)
}

func (r *importRepository) ImportOnboardingTemplateMilestone(
	ctx context.Context,
	row *OnboardingTemplateMilestoneExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported onboarding template milestone "+row.ID,
		`SELECT 1 FROM onboarding_template_milestones WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported onboarding template milestone " + row.ID,
			query: `INSERT INTO onboarding_template_milestones (
				id, template_id, title, description, category, days_from_start, sort_order
			) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			args: []any{row.ID, row.TemplateID, row.Title, row.Description, row.Category, row.DaysFromStart, row.SortOrder},
		},
		importMutation{
			op: "update imported onboarding template milestone " + row.ID,
			query: `UPDATE onboarding_template_milestones SET
				template_id = ?, title = ?, description = ?, category = ?,
				days_from_start = ?, sort_order = ?
			WHERE id = ?`,
			args: []any{
				row.TemplateID, row.Title, row.Description, row.Category,
				row.DaysFromStart, row.SortOrder, row.ID,
			},
		},
	)
}

func (r *importRepository) ImportOnboardingPlan(
	ctx context.Context,
	row *OnboardingPlanExportRow,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported onboarding plan "+row.ID,
		`SELECT 1 FROM onboarding_plans WHERE id = ?`, []any{row.ID},
		importMutation{
			op:    "insert imported onboarding plan " + row.ID,
			query: `INSERT INTO onboarding_plans (id, person_id, template_id, status, created_at) VALUES (?, ?, ?, ?, ?)`,
			args:  []any{row.ID, personID, row.TemplateID, row.Status, formatImportTime(row.CreatedAt)},
		},
		importMutation{
			op:    "update imported onboarding plan " + row.ID,
			query: `UPDATE onboarding_plans SET person_id = ?, template_id = ?, status = ?, created_at = ? WHERE id = ?`,
			args:  []any{personID, row.TemplateID, row.Status, formatImportTime(row.CreatedAt), row.ID},
		},
	)
}

func (r *importRepository) ImportOnboardingPlanMilestone(
	ctx context.Context,
	row *OnboardingMilestoneExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported onboarding milestone "+row.ID,
		`SELECT 1 FROM onboarding_milestones WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported onboarding milestone " + row.ID,
			query: `INSERT INTO onboarding_milestones (
				id, plan_id, title, description, category,
				expected_date, status, completed_at, sort_order
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, row.PlanID, row.Title, row.Description, row.Category,
				row.ExpectedDate, row.Status, formatNullableImportTime(row.CompletedAt), row.SortOrder,
			},
		},
		importMutation{
			op: "update imported onboarding milestone " + row.ID,
			query: `UPDATE onboarding_milestones SET
				plan_id = ?, title = ?, description = ?, category = ?,
				expected_date = ?, status = ?, completed_at = ?, sort_order = ?
			WHERE id = ?`,
			args: []any{
				row.PlanID, row.Title, row.Description, row.Category,
				row.ExpectedDate, row.Status, formatNullableImportTime(row.CompletedAt), row.SortOrder, row.ID,
			},
		},
	)
}

func (r *importRepository) ImportNoteMilestone(
	ctx context.Context,
	row *NoteMilestoneLink,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported note milestone "+row.NoteID+"|"+row.MilestoneID,
		`SELECT 1 FROM note_milestones WHERE note_id = ? AND milestone_id = ?`, []any{row.NoteID, row.MilestoneID},
		importMutation{
			op:    "insert imported note milestone " + row.NoteID + "|" + row.MilestoneID,
			query: `INSERT INTO note_milestones (note_id, milestone_id) VALUES (?, ?)`,
			args:  []any{row.NoteID, row.MilestoneID},
		},
		importMutation{},
	)
}
