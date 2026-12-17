package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Person represents a row in the persons table.
type Person struct {
	ID                 string
	Name               string
	Role               string
	Level              string
	Relationship       string
	StartDate          string
	Status             string
	NextMeetingAt      *time.Time
	MeetingCadenceDays *int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// PersonHistory represents a row in the person_history table.
type PersonHistory struct {
	ID        string
	PersonID  string
	Field     string
	OldValue  string
	NewValue  string
	ChangedAt time.Time
}

// PersonRepository defines the data access methods for Person records.
type PersonRepository interface {
	InsertPerson(ctx context.Context, person *Person) error
	GetPersonByRelationship(ctx context.Context, relationship string) (*Person, error)
	ListPersons(ctx context.Context, includeInactive bool) ([]*Person, error)
	UpdatePerson(ctx context.Context, person *Person, history []*PersonHistory) error
	ListPersonHistory(ctx context.Context, personID string) ([]*PersonHistory, error)
}

// personRepository is the SQLite implementation of PersonRepository.
type personRepository struct {
	conn *sql.DB
}

// NewPersonRepository returns a new SQLite-backed PersonRepository.
func NewPersonRepository(conn *sql.DB) PersonRepository {
	return &personRepository{conn: conn}
}

// InsertPerson inserts a new person row into the database.
func (r *personRepository) InsertPerson(ctx context.Context, person *Person) error {
	const query = `
		INSERT INTO persons
		    (id, name, role, level, relationship, start_date, status,
		     next_meeting_at, meeting_cadence_days, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	var nextMeetingAt any
	if person.NextMeetingAt != nil {
		nextMeetingAt = person.NextMeetingAt.UTC().Format(time.RFC3339)
	}

	var meetingCadenceDays any
	if person.MeetingCadenceDays != nil {
		meetingCadenceDays = *person.MeetingCadenceDays
	}

	_, err := r.conn.ExecContext(ctx, query,
		person.ID,
		person.Name,
		nullableStr(person.Role),
		nullableStr(person.Level),
		person.Relationship,
		nullableStr(person.StartDate),
		person.Status,
		nextMeetingAt,
		meetingCadenceDays,
		person.CreatedAt.UTC().Format(time.RFC3339),
		person.UpdatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert person: %w", err)
	}
	return nil
}

// GetPersonByRelationship returns the Person with the given relationship, or
// nil if no such record exists.
func (r *personRepository) GetPersonByRelationship(ctx context.Context, relationship string) (*Person, error) {
	const query = `
		SELECT id, name, COALESCE(role,''), COALESCE(level,''), relationship,
		       COALESCE(start_date,''), status,
		       next_meeting_at, meeting_cadence_days,
		       created_at, updated_at
		FROM persons
		WHERE relationship = ?
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, relationship)

	var p Person
	var createdAt, updatedAt string
	var nextMeetingAt *string
	var meetingCadenceDays *int
	err := row.Scan(
		&p.ID, &p.Name, &p.Role, &p.Level, &p.Relationship,
		&p.StartDate, &p.Status,
		&nextMeetingAt, &meetingCadenceDays,
		&createdAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get person by relationship: %w", err)
	}

	if err := parsePersonTimestamps(&p, createdAt, updatedAt, nextMeetingAt); err != nil {
		return nil, err
	}
	p.MeetingCadenceDays = meetingCadenceDays

	return &p, nil
}

// ListPersons returns all persons except 'self'. When includeInactive is false,
// only active persons are returned.
func (r *personRepository) ListPersons(ctx context.Context, includeInactive bool) ([]*Person, error) {
	query := `
		SELECT id, name, COALESCE(role,''), COALESCE(level,''), relationship,
		       COALESCE(start_date,''), status,
		       next_meeting_at, meeting_cadence_days,
		       created_at, updated_at
		FROM persons
		WHERE relationship != 'self'`
	if !includeInactive {
		query += ` AND status = 'active'`
	}
	query += ` ORDER BY relationship, name`

	rows, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list persons: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var persons []*Person
	for rows.Next() {
		var p Person
		var createdAt, updatedAt string
		var nextMeetingAt *string
		var meetingCadenceDays *int
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Role, &p.Level, &p.Relationship,
			&p.StartDate, &p.Status,
			&nextMeetingAt, &meetingCadenceDays,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan person row: %w", err)
		}
		if err := parsePersonTimestamps(&p, createdAt, updatedAt, nextMeetingAt); err != nil {
			return nil, err
		}
		p.MeetingCadenceDays = meetingCadenceDays
		persons = append(persons, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list persons rows: %w", err)
	}
	return persons, nil
}

// UpdatePerson updates a person row and inserts any supplied history rows in a
// single transaction.
func (r *personRepository) UpdatePerson(ctx context.Context, person *Person, history []*PersonHistory) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update person tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := updatePersonRow(ctx, tx, person); err != nil {
		return err
	}
	if err := insertPersonHistoryRows(ctx, tx, history); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update person tx: %w", err)
	}
	return nil
}

// ListPersonHistory returns person_history rows newest first for the given
// person id.
func (r *personRepository) ListPersonHistory(ctx context.Context, personID string) ([]*PersonHistory, error) {
	const query = `
		SELECT id, person_id, field, COALESCE(old_value, ''), new_value, changed_at
		FROM person_history
		WHERE person_id = ?
		ORDER BY changed_at DESC, id DESC`

	rows, err := r.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("list person history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var history []*PersonHistory
	for rows.Next() {
		entry, err := scanPersonHistory(rows)
		if err != nil {
			return nil, err
		}
		history = append(history, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list person history rows: %w", err)
	}
	return history, nil
}

// parsePersonTimestamps parses the string timestamps from DB rows into the Person struct.
func parsePersonTimestamps(p *Person, createdAt, updatedAt string, nextMeetingAt *string) error {
	var err error
	p.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return fmt.Errorf("parse created_at: %w", err)
	}
	p.UpdatedAt, err = time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return fmt.Errorf("parse updated_at: %w", err)
	}
	if nextMeetingAt != nil {
		t, err := time.Parse(time.RFC3339, *nextMeetingAt)
		if err != nil {
			return fmt.Errorf("parse next_meeting_at: %w", err)
		}
		p.NextMeetingAt = &t
	}
	return nil
}

// nullableStr returns nil for empty strings so they are stored as SQL NULL.
func nullableStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func updatePersonRow(ctx context.Context, tx *sql.Tx, person *Person) error {
	const query = `
		UPDATE persons
		SET name = ?, role = ?, level = ?, relationship = ?, start_date = ?,
		    status = ?, next_meeting_at = ?, meeting_cadence_days = ?, updated_at = ?
		WHERE id = ?`

	var nextMeetingAt any
	if person.NextMeetingAt != nil {
		nextMeetingAt = person.NextMeetingAt.UTC().Format(time.RFC3339)
	}

	var meetingCadenceDays any
	if person.MeetingCadenceDays != nil {
		meetingCadenceDays = *person.MeetingCadenceDays
	}

	result, err := tx.ExecContext(ctx, query,
		person.Name,
		nullableStr(person.Role),
		nullableStr(person.Level),
		person.Relationship,
		nullableStr(person.StartDate),
		person.Status,
		nextMeetingAt,
		meetingCadenceDays,
		person.UpdatedAt.UTC().Format(time.RFC3339),
		person.ID,
	)
	if err != nil {
		return fmt.Errorf("update person: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update person rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("update person: no rows updated for id %s", person.ID)
	}
	return nil
}

func insertPersonHistoryRows(ctx context.Context, tx *sql.Tx, history []*PersonHistory) error {
	const query = `
		INSERT INTO person_history
		    (id, person_id, field, old_value, new_value, changed_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	for _, entry := range history {
		_, err := tx.ExecContext(ctx, query,
			entry.ID,
			entry.PersonID,
			entry.Field,
			nullableStr(entry.OldValue),
			entry.NewValue,
			entry.ChangedAt.UTC().Format(time.RFC3339),
		)
		if err != nil {
			return fmt.Errorf("insert person history: %w", err)
		}
	}
	return nil
}

func scanPersonHistory(scanner interface {
	Scan(dest ...any) error
}) (*PersonHistory, error) {
	var entry PersonHistory
	var changedAt string
	if err := scanner.Scan(
		&entry.ID,
		&entry.PersonID,
		&entry.Field,
		&entry.OldValue,
		&entry.NewValue,
		&changedAt,
	); err != nil {
		return nil, fmt.Errorf("scan person history row: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339, changedAt)
	if err != nil {
		return nil, fmt.Errorf("parse person_history.changed_at: %w", err)
	}
	entry.ChangedAt = parsed
	return &entry, nil
}
