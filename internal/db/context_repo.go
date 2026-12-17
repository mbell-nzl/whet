package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// PersonalContextEntry represents a row in personal_context.
type PersonalContextEntry struct {
	ID        string
	PersonID  string
	Key       string
	Value     string
	CreatedAt time.Time
}

// Birthday represents the typed birthday stored in personal_context_typed.
type Birthday struct {
	Month int
	Day   int
	Year  *int
}

// ContextRepository defines data access for personal context records.
type ContextRepository interface {
	AddContextValue(ctx context.Context, entry *PersonalContextEntry) error
	RemoveContextValue(ctx context.Context, personID, key, value string) (bool, error)
	ListContextValues(ctx context.Context, personID string) ([]*PersonalContextEntry, error)
	UpsertBirthday(ctx context.Context, personID string, birthday *Birthday) error
	GetBirthday(ctx context.Context, personID string) (*Birthday, error)
	RemoveBirthday(ctx context.Context, personID string) (bool, error)
}

type contextRepository struct {
	conn *sql.DB
}

const sortableTimestampLayout = "2006-01-02T15:04:05.000000000Z07:00"

// NewContextRepository returns a SQLite-backed ContextRepository.
func NewContextRepository(conn *sql.DB) ContextRepository {
	return &contextRepository{conn: conn}
}

// AddContextValue inserts a personal_context row.
func (r *contextRepository) AddContextValue(ctx context.Context, entry *PersonalContextEntry) error {
	const query = `
		INSERT INTO personal_context (id, person_id, key, value, created_at)
		VALUES (?, ?, ?, ?, ?)`

	_, err := r.conn.ExecContext(ctx, query,
		entry.ID,
		entry.PersonID,
		entry.Key,
		entry.Value,
		entry.CreatedAt.UTC().Format(sortableTimestampLayout),
	)
	if err != nil {
		return fmt.Errorf("insert personal context: %w", err)
	}
	return nil
}

// RemoveContextValue deletes a single matching personal_context row.
func (r *contextRepository) RemoveContextValue(ctx context.Context, personID, key, value string) (bool, error) {
	const query = `
		DELETE FROM personal_context
		WHERE id = (
			SELECT id
			FROM personal_context
			WHERE person_id = ? AND key = ? AND value = ?
			ORDER BY created_at, id
			LIMIT 1
		)`

	result, err := r.conn.ExecContext(ctx, query, personID, key, value)
	if err != nil {
		return false, fmt.Errorf("delete personal context: %w", err)
	}
	return rowsAffected(result)
}

// ListContextValues returns personal_context rows grouped by insertion order.
func (r *contextRepository) ListContextValues(ctx context.Context, personID string) ([]*PersonalContextEntry, error) {
	const query = `
		SELECT id, person_id, key, value, created_at
		FROM personal_context
		WHERE person_id = ?
		ORDER BY key, created_at, id`

	rows, err := r.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("list personal context: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var entries []*PersonalContextEntry
	for rows.Next() {
		entry, err := scanPersonalContextEntry(rows)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list personal context rows: %w", err)
	}
	return entries, nil
}

// UpsertBirthday stores the typed birthday row for a person.
func (r *contextRepository) UpsertBirthday(ctx context.Context, personID string, birthday *Birthday) error {
	const query = `
		INSERT INTO personal_context_typed (person_id, birthday_month, birthday_day, birthday_year)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(person_id) DO UPDATE SET
			birthday_month = excluded.birthday_month,
			birthday_day = excluded.birthday_day,
			birthday_year = excluded.birthday_year`

	var year any
	if birthday.Year != nil {
		year = *birthday.Year
	}
	_, err := r.conn.ExecContext(ctx, query, personID, birthday.Month, birthday.Day, year)
	if err != nil {
		return fmt.Errorf("upsert birthday: %w", err)
	}
	return nil
}

// GetBirthday loads the typed birthday row for a person.
func (r *contextRepository) GetBirthday(ctx context.Context, personID string) (*Birthday, error) {
	const query = `
		SELECT birthday_month, birthday_day, birthday_year
		FROM personal_context_typed
		WHERE person_id = ?
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, personID)

	var birthday Birthday
	var year *int
	err := row.Scan(&birthday.Month, &birthday.Day, &year)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get birthday: %w", err)
	}
	birthday.Year = year
	return &birthday, nil
}

// RemoveBirthday deletes the typed birthday row for a person.
func (r *contextRepository) RemoveBirthday(ctx context.Context, personID string) (bool, error) {
	const query = `DELETE FROM personal_context_typed WHERE person_id = ?`
	result, err := r.conn.ExecContext(ctx, query, personID)
	if err != nil {
		return false, fmt.Errorf("delete birthday: %w", err)
	}
	return rowsAffected(result)
}

func scanPersonalContextEntry(scanner interface {
	Scan(dest ...any) error
}) (*PersonalContextEntry, error) {
	entry := &PersonalContextEntry{}
	var createdAt string
	if err := scanner.Scan(&entry.ID, &entry.PersonID, &entry.Key, &entry.Value, &createdAt); err != nil {
		return nil, fmt.Errorf("scan personal context row: %w", err)
	}
	var err error
	entry.CreatedAt, err = time.Parse(sortableTimestampLayout, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse personal_context.created_at: %w", err)
	}
	return entry, nil
}

func rowsAffected(result sql.Result) (bool, error) {
	count, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("rows affected: %w", err)
	}
	return count > 0, nil
}
