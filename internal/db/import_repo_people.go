package db

import "context"

func (r *importRepository) ImportPerson(
	ctx context.Context,
	row *PersonExportRow,
	actualID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported person "+actualID,
		`SELECT 1 FROM persons WHERE id = ?`, []any{actualID},
		importMutation{
			op: "insert imported person " + actualID,
			query: `INSERT INTO persons (
				id, name, role, level, relationship, start_date, status,
				next_meeting_at, meeting_cadence_days, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				actualID, row.Name, row.Role, row.Level, row.Relationship, row.StartDate,
				row.Status, formatNullableImportTime(row.NextMeetingAt), row.MeetingCadenceDays,
				formatImportTime(row.CreatedAt), formatImportTime(row.UpdatedAt),
			},
		},
		importMutation{
			op: "update imported person " + actualID,
			query: `UPDATE persons SET
				name = ?, role = ?, level = ?, relationship = ?, start_date = ?, status = ?,
				next_meeting_at = ?, meeting_cadence_days = ?, updated_at = ?
			WHERE id = ?`,
			args: []any{
				row.Name, row.Role, row.Level, row.Relationship, row.StartDate, row.Status,
				formatNullableImportTime(row.NextMeetingAt), row.MeetingCadenceDays,
				formatImportTime(row.UpdatedAt), actualID,
			},
		},
	)
}

func (r *importRepository) ImportPersonHistory(
	ctx context.Context,
	row *PersonHistoryExportRow,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported person history "+row.ID,
		`SELECT 1 FROM person_history WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported person history " + row.ID,
			query: `INSERT INTO person_history
				(id, person_id, field, old_value, new_value, changed_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			args: []any{row.ID, personID, row.Field, row.OldValue, row.NewValue, formatImportTime(row.ChangedAt)},
		},
		importMutation{
			op: "update imported person history " + row.ID,
			query: `UPDATE person_history
			SET person_id = ?, field = ?, old_value = ?, new_value = ?, changed_at = ?
			WHERE id = ?`,
			args: []any{personID, row.Field, row.OldValue, row.NewValue, formatImportTime(row.ChangedAt), row.ID},
		},
	)
}

func (r *importRepository) ImportContextValue(
	ctx context.Context,
	row *PersonalContextExportRow,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported context value "+row.ID,
		`SELECT 1 FROM personal_context WHERE id = ?`, []any{row.ID},
		importMutation{
			op:    "insert imported context value " + row.ID,
			query: `INSERT INTO personal_context (id, person_id, key, value, created_at) VALUES (?, ?, ?, ?, ?)`,
			args:  []any{row.ID, personID, row.Key, row.Value, formatImportTime(row.CreatedAt)},
		},
		importMutation{
			op:    "update imported context value " + row.ID,
			query: `UPDATE personal_context SET person_id = ?, key = ?, value = ?, created_at = ? WHERE id = ?`,
			args:  []any{personID, row.Key, row.Value, formatImportTime(row.CreatedAt), row.ID},
		},
	)
}

func (r *importRepository) ImportTypedContext(
	ctx context.Context,
	row *PersonalContextTypedRow,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported typed context "+personID,
		`SELECT 1 FROM personal_context_typed WHERE person_id = ?`, []any{personID},
		importMutation{
			op: "insert imported typed context " + personID,
			query: `INSERT INTO personal_context_typed
				(person_id, birthday_month, birthday_day, birthday_year)
			VALUES (?, ?, ?, ?)`,
			args: []any{personID, row.BirthdayMonth, row.BirthdayDay, row.BirthdayYear},
		},
		importMutation{
			op: "update imported typed context " + personID,
			query: `UPDATE personal_context_typed
			SET birthday_month = ?, birthday_day = ?, birthday_year = ?
			WHERE person_id = ?`,
			args: []any{row.BirthdayMonth, row.BirthdayDay, row.BirthdayYear, personID},
		},
	)
}
