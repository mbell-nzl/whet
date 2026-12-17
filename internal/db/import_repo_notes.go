package db

import "context"

func (r *importRepository) ImportNote(
	ctx context.Context,
	row *NoteExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported note "+row.ID,
		`SELECT 1 FROM notes WHERE id = ?`, []any{row.ID},
		importMutation{
			op:    "insert imported note " + row.ID,
			query: `INSERT INTO notes (id, content, category, visibility, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, row.Content, row.Category, row.Visibility,
				formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt),
			},
		},
		importMutation{
			op:    "update imported note " + row.ID,
			query: `UPDATE notes SET content = ?, category = ?, visibility = ?, created_at = ?, updated_at = ? WHERE id = ?`,
			args: []any{
				row.Content, row.Category, row.Visibility,
				formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt), row.ID,
			},
		},
	)
}

func (r *importRepository) ImportNotePerson(
	ctx context.Context,
	row *NotePersonLink,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported note person "+row.NoteID+"|"+personID,
		`SELECT 1 FROM note_persons WHERE note_id = ? AND person_id = ?`, []any{row.NoteID, personID},
		importMutation{
			op:    "insert imported note person " + row.NoteID + "|" + personID,
			query: `INSERT INTO note_persons (note_id, person_id) VALUES (?, ?)`,
			args:  []any{row.NoteID, personID},
		},
		importMutation{},
	)
}

func (r *importRepository) ImportNoteLabel(
	ctx context.Context,
	row *NoteLabelRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported note label "+row.NoteID+"|"+row.Label,
		`SELECT 1 FROM note_labels WHERE note_id = ? AND label = ?`, []any{row.NoteID, row.Label},
		importMutation{
			op:    "insert imported note label " + row.NoteID + "|" + row.Label,
			query: `INSERT INTO note_labels (note_id, label) VALUES (?, ?)`,
			args:  []any{row.NoteID, row.Label},
		},
		importMutation{},
	)
}

func (r *importRepository) ImportNoteReference(
	ctx context.Context,
	row *NoteReferenceRow,
	id string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported note reference "+id,
		`SELECT 1 FROM note_references WHERE note_id = ? AND url = ?`, []any{row.NoteID, row.URL},
		importMutation{
			op:    "insert imported note reference " + id,
			query: `INSERT INTO note_references (id, note_id, url, title) VALUES (?, ?, ?, NULL)`,
			args:  []any{id, row.NoteID, row.URL},
		},
		importMutation{},
	)
}
