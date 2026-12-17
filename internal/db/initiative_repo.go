package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Initiative represents a row in the initiatives table plus linked persons.
type Initiative struct {
	ID          string
	Title       string
	Description string
	Status      string
	StartDate   string
	EndDate     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	PersonIDs   []string
}

// InitiativeRepository defines data access for initiative records.
type InitiativeRepository interface {
	InsertInitiative(ctx context.Context, initiative *Initiative) error
	GetInitiative(ctx context.Context, id string) (*Initiative, error)
	ResolveInitiativeID(ctx context.Context, prefix string) (string, error)
	ListInitiativesByIDPrefix(ctx context.Context, prefix string) ([]*Initiative, error)
	UpdateInitiative(ctx context.Context, initiative *Initiative) error
	LinkInitiativeToPerson(ctx context.Context, initiativeID, personID string) error
	ListPersonsForInitiative(ctx context.Context, initiativeID string) ([]*Person, error)
	ListInitiatives(ctx context.Context, personID string) ([]*Initiative, error)
	ListInitiativesForPerson(ctx context.Context, personID string) ([]*Initiative, error)
}

type initiativeRepository struct {
	conn *sql.DB
}

// NewInitiativeRepository returns a SQLite-backed InitiativeRepository.
func NewInitiativeRepository(conn *sql.DB) InitiativeRepository {
	return &initiativeRepository{conn: conn}
}

// InsertInitiative inserts a new initiative row.
func (r *initiativeRepository) InsertInitiative(ctx context.Context, initiative *Initiative) error {
	const query = `
		INSERT INTO initiatives (id, title, description, status, start_date, end_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.conn.ExecContext(ctx, query,
		initiative.ID,
		initiative.Title,
		nullableStr(initiative.Description),
		initiative.Status,
		nullableStr(initiative.StartDate),
		nullableStr(initiative.EndDate),
		initiative.CreatedAt.UTC().Format(sortableTimestampLayout),
		initiative.UpdatedAt.UTC().Format(sortableTimestampLayout),
	)
	if err != nil {
		return fmt.Errorf("insert initiative: %w", err)
	}
	return nil
}

// GetInitiative retrieves an initiative by id, or nil if not found.
func (r *initiativeRepository) GetInitiative(ctx context.Context, id string) (*Initiative, error) {
	const query = `
		SELECT id, title, COALESCE(description,''), status,
		       COALESCE(start_date,''), COALESCE(end_date,''), created_at, updated_at
		FROM initiatives
		WHERE id = ?
		LIMIT 1`
	row := r.conn.QueryRowContext(ctx, query, id)
	initiative, err := scanInitiative(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get initiative: %w", err)
	}
	return initiative, nil
}

// ResolveInitiativeID resolves a full initiative id from a unique prefix.
func (r *initiativeRepository) ResolveInitiativeID(ctx context.Context, prefix string) (string, error) {
	fullID, err := resolveIDByPrefix(ctx, r.conn, "initiatives", prefix)
	if err != nil {
		return "", fmt.Errorf("resolve initiative id: %w", err)
	}
	return fullID, nil
}

// ListInitiativesByIDPrefix returns initiatives whose IDs start with prefix.
func (r *initiativeRepository) ListInitiativesByIDPrefix(ctx context.Context, prefix string) ([]*Initiative, error) {
	const query = `
		SELECT id, title, COALESCE(description,''), status,
		       COALESCE(start_date,''), COALESCE(end_date,''), created_at, updated_at
		FROM initiatives
		WHERE id LIKE ?
		ORDER BY id`
	rows, err := r.conn.QueryContext(ctx, query, strings.TrimSpace(prefix)+"%")
	if err != nil {
		return nil, fmt.Errorf("list initiatives by id prefix: %w", err)
	}
	defer func() { _ = rows.Close() }()
	return scanInitiativeRows(rows)
}

// UpdateInitiative updates status and end_date for an existing initiative.
func (r *initiativeRepository) UpdateInitiative(ctx context.Context, initiative *Initiative) error {
	const query = `
		UPDATE initiatives
		SET title = ?, description = ?, status = ?, start_date = ?, end_date = ?, updated_at = ?
		WHERE id = ?`
	result, err := r.conn.ExecContext(ctx, query,
		initiative.Title,
		nullableStr(initiative.Description),
		initiative.Status,
		nullableStr(initiative.StartDate),
		nullableStr(initiative.EndDate),
		initiative.UpdatedAt.UTC().Format(sortableTimestampLayout),
		initiative.ID,
	)
	if err != nil {
		return fmt.Errorf("update initiative: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update initiative rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("update initiative: no rows updated for id %s", initiative.ID)
	}
	return nil
}

// LinkInitiativeToPerson creates an initiative_persons row, ignoring duplicates.
func (r *initiativeRepository) LinkInitiativeToPerson(ctx context.Context, initiativeID, personID string) error {
	const query = `INSERT OR IGNORE INTO initiative_persons (initiative_id, person_id) VALUES (?, ?)`
	_, err := r.conn.ExecContext(ctx, query, initiativeID, personID)
	if err != nil {
		return fmt.Errorf("link initiative to person: %w", err)
	}
	return nil
}

// ListPersonsForInitiative returns persons linked to the given initiative.
func (r *initiativeRepository) ListPersonsForInitiative(ctx context.Context, initiativeID string) ([]*Person, error) {
	const query = `
		SELECT p.id, p.name, COALESCE(p.role,''), COALESCE(p.level,''), p.relationship,
		       COALESCE(p.start_date,''), p.status,
		       p.next_meeting_at, p.meeting_cadence_days,
		       p.created_at, p.updated_at
		FROM persons p
		INNER JOIN initiative_persons ip ON ip.person_id = p.id
		WHERE ip.initiative_id = ?
		ORDER BY p.name`
	rows, err := r.conn.QueryContext(ctx, query, initiativeID)
	if err != nil {
		return nil, fmt.Errorf("list persons for initiative: %w", err)
	}
	defer func() { _ = rows.Close() }()
	return scanPersonRows(rows)
}

// ListInitiatives returns all initiatives, optionally filtered by linked person.
func (r *initiativeRepository) ListInitiatives(ctx context.Context, personID string) ([]*Initiative, error) {
	query := `
		SELECT id, title, COALESCE(description,''), status,
		       COALESCE(start_date,''), COALESCE(end_date,''), created_at, updated_at
		FROM initiatives`
	var args []any
	if personID != "" {
		query += `
		WHERE id IN (SELECT initiative_id FROM initiative_persons WHERE person_id = ?)`
		args = append(args, personID)
	}
	query += `
		ORDER BY created_at DESC, id DESC`
	rows, err := r.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list initiatives: %w", err)
	}
	defer func() { _ = rows.Close() }()
	return scanInitiativeRows(rows)
}

// ListInitiativesForPerson returns initiatives linked to a person, ordered newest first.
func (r *initiativeRepository) ListInitiativesForPerson(ctx context.Context, personID string) ([]*Initiative, error) {
	return r.ListInitiatives(ctx, personID)
}

func scanInitiative(scanner interface{ Scan(dest ...any) error }) (*Initiative, error) {
	var i Initiative
	var createdAt, updatedAt string
	err := scanner.Scan(
		&i.ID, &i.Title, &i.Description, &i.Status,
		&i.StartDate, &i.EndDate, &createdAt, &updatedAt,
	)
	if err != nil {
		return nil, err
	}
	var parseErr error
	i.CreatedAt, parseErr = time.Parse(sortableTimestampLayout, createdAt)
	if parseErr != nil {
		return nil, fmt.Errorf("parse initiatives.created_at: %w", parseErr)
	}
	i.UpdatedAt, parseErr = time.Parse(sortableTimestampLayout, updatedAt)
	if parseErr != nil {
		return nil, fmt.Errorf("parse initiatives.updated_at: %w", parseErr)
	}
	return &i, nil
}

func scanInitiativeRows(rows *sql.Rows) ([]*Initiative, error) {
	var initiatives []*Initiative
	for rows.Next() {
		i, err := scanInitiative(rows)
		if err != nil {
			return nil, fmt.Errorf("scan initiative row: %w", err)
		}
		initiatives = append(initiatives, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("initiative rows err: %w", err)
	}
	return initiatives, nil
}

func scanPersonRows(rows *sql.Rows) ([]*Person, error) {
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
		return nil, fmt.Errorf("persons rows err: %w", err)
	}
	return persons, nil
}
