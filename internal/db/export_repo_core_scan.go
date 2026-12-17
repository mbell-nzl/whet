package db

import (
	"database/sql"
	"fmt"
)

func scanPersonExportRow(s rowScanner) (*PersonExportRow, error) {
	row := &PersonExportRow{}
	var role, level, startDate, nextMeeting sql.NullString
	var createdAt, updatedAt string
	if err := s.Scan(
		&row.ID, &row.Name, &role, &level, &row.Relationship, &startDate, &row.Status, &nextMeeting,
		&row.MeetingCadenceDays, &createdAt, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan persons row: %w", err)
	}
	row.Role, row.Level, row.StartDate = nullStringPtr(role), nullStringPtr(level), nullStringPtr(startDate)
	var err error
	if row.NextMeetingAt, err = parseNullableTimestamp(nextMeeting, "persons.next_meeting_at"); err != nil {
		return nil, err
	}
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "persons.created_at", "persons.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}

func scanPersonHistoryExportRow(s rowScanner) (*PersonHistoryExportRow, error) {
	row := &PersonHistoryExportRow{}
	var oldValue sql.NullString
	var changedAt string
	if err := s.Scan(&row.ID, &row.PersonID, &row.Field, &oldValue, &row.NewValue, &changedAt); err != nil {
		return nil, fmt.Errorf("scan person_history row: %w", err)
	}
	var err error
	row.OldValue = nullStringPtr(oldValue)
	if row.ChangedAt, err = parseRequiredTimestamp(changedAt, "person_history.changed_at"); err != nil {
		return nil, err
	}
	return row, nil
}

func scanContextExportRow(s rowScanner) (*PersonalContextExportRow, error) {
	row := &PersonalContextExportRow{}
	var createdAt string
	if err := s.Scan(&row.ID, &row.PersonID, &row.Key, &row.Value, &createdAt); err != nil {
		return nil, fmt.Errorf("scan personal_context row: %w", err)
	}
	var err error
	if row.CreatedAt, err = parseRequiredTimestamp(createdAt, "personal_context.created_at"); err != nil {
		return nil, err
	}
	return row, nil
}

func scanTypedContextExportRow(s rowScanner) (*PersonalContextTypedRow, error) {
	row := &PersonalContextTypedRow{}
	var month, day, year sql.NullInt64
	if err := s.Scan(&row.PersonID, &month, &day, &year); err != nil {
		return nil, fmt.Errorf("scan personal_context_typed row: %w", err)
	}
	row.BirthdayMonth, row.BirthdayDay, row.BirthdayYear = nullIntPtr(month), nullIntPtr(day), nullIntPtr(year)
	return row, nil
}

func scanNoteExportRow(s rowScanner) (*NoteExportRow, error) {
	row := &NoteExportRow{}
	var category sql.NullString
	var createdAt, updatedAt string
	if err := s.Scan(&row.ID, &row.Content, &category, &row.Visibility, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("scan notes row: %w", err)
	}
	var err error
	row.Category = nullStringPtr(category)
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "notes.created_at", "notes.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}

func scanNotePersonLink(s rowScanner) (*NotePersonLink, error) {
	row := &NotePersonLink{}
	return row, scanInto(s, "scan note_persons row", &row.NoteID, &row.PersonID)
}

func scanNoteLabelRow(s rowScanner) (*NoteLabelRow, error) {
	row := &NoteLabelRow{}
	return row, scanInto(s, "scan note_labels row", &row.NoteID, &row.Label)
}

func scanNoteReferenceRow(s rowScanner) (*NoteReferenceRow, error) {
	row := &NoteReferenceRow{}
	return row, scanInto(s, "scan note_references row", &row.NoteID, &row.URL)
}

func scanNoteInitiativeLink(s rowScanner) (*NoteInitiativeLink, error) {
	row := &NoteInitiativeLink{}
	return row, scanInto(s, "scan note_initiatives row", &row.NoteID, &row.InitiativeID)
}

func scanNoteMeetingLink(s rowScanner) (*NoteMeetingLink, error) {
	row := &NoteMeetingLink{}
	return row, scanInto(s, "scan note_meetings row", &row.NoteID, &row.MeetingID)
}

func scanNoteMilestoneLink(s rowScanner) (*NoteMilestoneLink, error) {
	row := &NoteMilestoneLink{}
	return row, scanInto(s, "scan note_milestones row", &row.NoteID, &row.MilestoneID)
}

func scanGoalExportRow(s rowScanner) (*GoalExportRow, error) {
	row := &GoalExportRow{}
	var description, dueDate, completedAt sql.NullString
	var createdAt, updatedAt string
	if err := s.Scan(
		&row.ID, &row.PersonID, &row.Title, &description, &row.Status, &dueDate, &completedAt, &createdAt, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan goals row: %w", err)
	}
	var err error
	row.Description, row.DueDate = nullStringPtr(description), nullStringPtr(dueDate)
	if row.CompletedAt, err = parseNullableTimestamp(completedAt, "goals.completed_at"); err != nil {
		return nil, err
	}
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "goals.created_at", "goals.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}

func scanActionExportRow(s rowScanner) (*ActionItemExportRow, error) {
	row := &ActionItemExportRow{}
	var ownerID, dueDate, sourceType, sourceID, completedAt sql.NullString
	var createdAt, updatedAt string
	if err := s.Scan(
		&row.ID, &row.PersonID, &row.Description, &row.OwnerKind, &ownerID, &row.Status, &dueDate,
		&sourceType, &sourceID, &completedAt, &createdAt, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan action_items row: %w", err)
	}
	var err error
	row.OwnerPersonID, row.DueDate = nullStringPtr(ownerID), nullStringPtr(dueDate)
	row.SourceType, row.SourceID = nullStringPtr(sourceType), nullStringPtr(sourceID)
	if row.CompletedAt, err = parseNullableTimestamp(completedAt, "action_items.completed_at"); err != nil {
		return nil, err
	}
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "action_items.created_at", "action_items.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}

func scanInitiativeExportRow(s rowScanner) (*InitiativeExportRow, error) {
	row := &InitiativeExportRow{}
	var description, startDate, endDate sql.NullString
	var createdAt, updatedAt string
	if err := s.Scan(
		&row.ID, &row.Title, &description, &row.Status, &startDate, &endDate, &createdAt, &updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan initiatives row: %w", err)
	}
	var err error
	row.Description = nullStringPtr(description)
	row.StartDate = nullStringPtr(startDate)
	row.EndDate = nullStringPtr(endDate)
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "initiatives.created_at", "initiatives.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}

func scanAgendaExportRow(s rowScanner) (*AgendaItemExportRow, error) {
	row := &AgendaItemExportRow{}
	var createdAt, updatedAt string
	if err := s.Scan(&row.ID, &row.PersonID, &row.Content, &row.Status, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("scan agenda_items row: %w", err)
	}
	var err error
	if row.CreatedAt, row.UpdatedAt, err = parseCreatedUpdated(
		createdAt, updatedAt, "agenda_items.created_at", "agenda_items.updated_at",
	); err != nil {
		return nil, err
	}
	return row, nil
}
