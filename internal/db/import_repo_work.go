package db

import "context"

func (r *importRepository) ImportGoal(
	ctx context.Context,
	row *GoalExportRow,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported goal "+row.ID,
		`SELECT 1 FROM goals WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported goal " + row.ID,
			query: `INSERT INTO goals (
				id, person_id, title, description, status, due_date,
				completed_at, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, personID, row.Title, row.Description, row.Status, row.DueDate,
				formatNullableImportTime(row.CompletedAt), formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt),
			},
		},
		importMutation{
			op: "update imported goal " + row.ID,
			query: `UPDATE goals SET
				person_id = ?, title = ?, description = ?, status = ?, due_date = ?,
				completed_at = ?, created_at = ?, updated_at = ?
			WHERE id = ?`,
			args: []any{
				personID, row.Title, row.Description, row.Status, row.DueDate,
				formatNullableImportTime(row.CompletedAt), formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt), row.ID,
			},
		},
	)
}

func (r *importRepository) ImportActionItem(
	ctx context.Context,
	row *ActionItemExportRow,
	personID string,
	ownerPersonID *string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported action item "+row.ID,
		`SELECT 1 FROM action_items WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported action item " + row.ID,
			query: `INSERT INTO action_items (
				id, person_id, description, owner_kind, owner_person_id, status,
				due_date, source_type, source_id, completed_at, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, personID, row.Description, row.OwnerKind, ownerPersonID, row.Status,
				row.DueDate, row.SourceType, row.SourceID, formatNullableImportTime(row.CompletedAt),
				formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt),
			},
		},
		importMutation{
			op: "update imported action item " + row.ID,
			query: `UPDATE action_items SET
				person_id = ?, description = ?, owner_kind = ?, owner_person_id = ?, status = ?,
				due_date = ?, source_type = ?, source_id = ?, completed_at = ?,
				created_at = ?, updated_at = ?
			WHERE id = ?`,
			args: []any{
				personID, row.Description, row.OwnerKind, ownerPersonID, row.Status,
				row.DueDate, row.SourceType, row.SourceID, formatNullableImportTime(row.CompletedAt),
				formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt), row.ID,
			},
		},
	)
}

func (r *importRepository) ImportInitiative(
	ctx context.Context,
	row *InitiativeExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported initiative "+row.ID,
		`SELECT 1 FROM initiatives WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported initiative " + row.ID,
			query: `INSERT INTO initiatives (
				id, title, description, status, start_date, end_date, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, row.Title, row.Description, row.Status, row.StartDate,
				row.EndDate, formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt),
			},
		},
		importMutation{
			op: "update imported initiative " + row.ID,
			query: `UPDATE initiatives SET
				title = ?, description = ?, status = ?, start_date = ?, end_date = ?,
				created_at = ?, updated_at = ?
			WHERE id = ?`,
			args: []any{
				row.Title, row.Description, row.Status, row.StartDate,
				row.EndDate, formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt), row.ID,
			},
		},
	)
}

func (r *importRepository) ImportInitiativePerson(
	ctx context.Context,
	row *InitiativePersonLink,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported initiative person "+row.InitiativeID+"|"+personID,
		`SELECT 1 FROM initiative_persons WHERE initiative_id = ? AND person_id = ?`, []any{row.InitiativeID, personID},
		importMutation{
			op:    "insert imported initiative person " + row.InitiativeID + "|" + personID,
			query: `INSERT INTO initiative_persons (initiative_id, person_id) VALUES (?, ?)`,
			args:  []any{row.InitiativeID, personID},
		},
		importMutation{},
	)
}

func (r *importRepository) ImportNoteInitiative(
	ctx context.Context,
	row *NoteInitiativeLink,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported note initiative "+row.NoteID+"|"+row.InitiativeID,
		`SELECT 1 FROM note_initiatives WHERE note_id = ? AND initiative_id = ?`, []any{row.NoteID, row.InitiativeID},
		importMutation{
			op:    "insert imported note initiative " + row.NoteID + "|" + row.InitiativeID,
			query: `INSERT INTO note_initiatives (note_id, initiative_id) VALUES (?, ?)`,
			args:  []any{row.NoteID, row.InitiativeID},
		},
		importMutation{},
	)
}

func (r *importRepository) ImportAgendaItem(
	ctx context.Context,
	row *AgendaItemExportRow,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported agenda item "+row.ID,
		`SELECT 1 FROM agenda_items WHERE id = ?`, []any{row.ID},
		importMutation{
			op:    "insert imported agenda item " + row.ID,
			query: `INSERT INTO agenda_items (id, person_id, content, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, personID, row.Content, row.Status,
				formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt),
			},
		},
		importMutation{
			op:    "update imported agenda item " + row.ID,
			query: `UPDATE agenda_items SET person_id = ?, content = ?, status = ?, created_at = ?, updated_at = ? WHERE id = ?`,
			args: []any{
				personID, row.Content, row.Status,
				formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt), row.ID,
			},
		},
	)
}
