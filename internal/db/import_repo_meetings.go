package db

import "context"

func (r *importRepository) ImportMeetingTemplate(
	ctx context.Context,
	row *MeetingTemplateExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported meeting template "+row.ID,
		`SELECT 1 FROM meeting_templates WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported meeting template " + row.ID,
			query: `INSERT INTO meeting_templates
				(id, name, description, is_builtin, created_at, updated_at)
			VALUES (?, ?, ?, 0, ?, ?)`,
			args: []any{row.ID, row.Name, row.Description, formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt)},
		},
		importMutation{
			op: "update imported meeting template " + row.ID,
			query: `UPDATE meeting_templates
			SET name = ?, description = ?, is_builtin = 0, created_at = ?, updated_at = ?
			WHERE id = ?`,
			args: []any{row.Name, row.Description, formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt), row.ID},
		},
	)
}

func (r *importRepository) ImportMeetingTemplateSection(
	ctx context.Context,
	row *MeetingTemplateSectionExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported meeting template section "+row.ID,
		`SELECT 1 FROM meeting_template_sections WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported meeting template section " + row.ID,
			query: `INSERT INTO meeting_template_sections
				(id, template_id, name, description, sort_order)
			VALUES (?, ?, ?, ?, ?)`,
			args: []any{row.ID, row.TemplateID, row.Name, row.Description, row.SortOrder},
		},
		importMutation{
			op: "update imported meeting template section " + row.ID,
			query: `UPDATE meeting_template_sections
			SET template_id = ?, name = ?, description = ?, sort_order = ?
			WHERE id = ?`,
			args: []any{row.TemplateID, row.Name, row.Description, row.SortOrder, row.ID},
		},
	)
}

func (r *importRepository) ImportPersonMeetingTemplate(
	ctx context.Context,
	row *PersonTemplateAssignment,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported person meeting template "+personID,
		`SELECT 1 FROM person_meeting_template WHERE person_id = ?`, []any{personID},
		importMutation{
			op:    "insert imported person meeting template " + personID,
			query: `INSERT INTO person_meeting_template (person_id, template_id) VALUES (?, ?)`,
			args:  []any{personID, row.TemplateID},
		},
		importMutation{
			op:    "update imported person meeting template " + personID,
			query: `UPDATE person_meeting_template SET template_id = ? WHERE person_id = ?`,
			args:  []any{row.TemplateID, personID},
		},
	)
}

func (r *importRepository) ImportMeetingRecord(
	ctx context.Context,
	row *MeetingRecordImportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported meeting record "+row.ID,
		`SELECT 1 FROM meeting_records WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported meeting record " + row.ID,
			query: `INSERT INTO meeting_records (
				id, person_id, template_name, template_snapshot, summary,
				meeting_date, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, row.PersonID, row.TemplateName, row.TemplateSnapshot,
				row.Summary, row.MeetingDate, formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt),
			},
		},
		importMutation{
			op: "update imported meeting record " + row.ID,
			query: `UPDATE meeting_records SET
				person_id = ?, template_name = ?, template_snapshot = ?, summary = ?,
				meeting_date = ?, created_at = ?, updated_at = ?
			WHERE id = ?`,
			args: []any{
				row.PersonID, row.TemplateName, row.TemplateSnapshot, row.Summary,
				row.MeetingDate, formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt), row.ID,
			},
		},
	)
}

func (r *importRepository) ImportMeetingRecordSection(
	ctx context.Context,
	row *MeetingRecordSectionExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported meeting record section "+row.ID,
		`SELECT 1 FROM meeting_record_sections WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported meeting record section " + row.ID,
			query: `INSERT INTO meeting_record_sections
				(id, meeting_id, section_name, content, sort_order)
			VALUES (?, ?, ?, ?, ?)`,
			args: []any{row.ID, row.MeetingID, row.SectionName, row.Content, row.SortOrder},
		},
		importMutation{
			op: "update imported meeting record section " + row.ID,
			query: `UPDATE meeting_record_sections
			SET meeting_id = ?, section_name = ?, content = ?, sort_order = ?
			WHERE id = ?`,
			args: []any{row.MeetingID, row.SectionName, row.Content, row.SortOrder, row.ID},
		},
	)
}

func (r *importRepository) ImportNoteMeeting(
	ctx context.Context,
	row *NoteMeetingLink,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported note meeting "+row.NoteID+"|"+row.MeetingID,
		`SELECT 1 FROM note_meetings WHERE note_id = ? AND meeting_id = ?`, []any{row.NoteID, row.MeetingID},
		importMutation{
			op:    "insert imported note meeting " + row.NoteID + "|" + row.MeetingID,
			query: `INSERT INTO note_meetings (note_id, meeting_id) VALUES (?, ?)`,
			args:  []any{row.NoteID, row.MeetingID},
		},
		importMutation{},
	)
}
