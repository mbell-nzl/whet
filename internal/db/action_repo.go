package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ActionItem represents a row in action_items plus joined person metadata.
type ActionItem struct {
	ID              string
	PersonID        string
	PersonName      string
	Description     string
	OwnerKind       string
	OwnerPersonID   string
	OwnerPersonName string
	Status          string
	DueDate         string
	SourceType      string
	SourceID        string
	CompletedAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ActionRepository defines data access for action items.
type ActionRepository interface {
	InsertAction(ctx context.Context, action *ActionItem) error
	ListOpenActions(ctx context.Context) ([]*ActionItem, error)
	ListOpenActionsByPerson(ctx context.Context, personID string) ([]*ActionItem, error)
	GetAction(ctx context.Context, actionID string) (*ActionItem, error)
	ListActionsByIDPrefix(ctx context.Context, prefix string) ([]*ActionItem, error)
	ResolveActionID(ctx context.Context, prefix string) (string, error)
	UpdateAction(ctx context.Context, action *ActionItem) error
}

type actionRepository struct {
	conn *sql.DB
}

// NewActionRepository returns a SQLite-backed ActionRepository.
func NewActionRepository(conn *sql.DB) ActionRepository {
	return &actionRepository{conn: conn}
}

// InsertAction inserts a new action row into the database.
func (r *actionRepository) InsertAction(ctx context.Context, action *ActionItem) error {
	const query = `
		INSERT INTO action_items
		    (id, person_id, description, owner_kind, owner_person_id, status,
		     due_date, source_type, source_id, completed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	var completedAt any
	if action.CompletedAt != nil {
		completedAt = action.CompletedAt.UTC().Format(sortableTimestampLayout)
	}

	_, err := r.conn.ExecContext(ctx, query,
		action.ID,
		action.PersonID,
		action.Description,
		action.OwnerKind,
		nullableStr(action.OwnerPersonID),
		action.Status,
		nullableStr(action.DueDate),
		nullableStr(action.SourceType),
		nullableStr(action.SourceID),
		completedAt,
		action.CreatedAt.UTC().Format(sortableTimestampLayout),
		action.UpdatedAt.UTC().Format(sortableTimestampLayout),
	)
	if err != nil {
		return fmt.Errorf("insert action: %w", err)
	}
	return nil
}

// ListOpenActions returns all open action items with joined person metadata.
func (r *actionRepository) ListOpenActions(ctx context.Context) ([]*ActionItem, error) {
	return r.listActions(ctx, "WHERE ai.status = 'open'", nil)
}

// ListOpenActionsByPerson returns open action items for one person.
func (r *actionRepository) ListOpenActionsByPerson(ctx context.Context, personID string) ([]*ActionItem, error) {
	return r.listActions(ctx, "WHERE ai.status = 'open' AND ai.person_id = ?", []any{personID})
}

// GetAction returns an action by id, or nil if it does not exist.
func (r *actionRepository) GetAction(ctx context.Context, actionID string) (*ActionItem, error) {
	const query = `
		SELECT ai.id, ai.person_id, p.name, ai.description, ai.owner_kind,
		       COALESCE(ai.owner_person_id, ''), COALESCE(owner.name, ''),
		       ai.status, COALESCE(ai.due_date, ''), COALESCE(ai.source_type, ''),
		       COALESCE(ai.source_id, ''), ai.completed_at, ai.created_at, ai.updated_at
		FROM action_items ai
		INNER JOIN persons p ON p.id = ai.person_id
		LEFT JOIN persons owner ON owner.id = ai.owner_person_id
		WHERE ai.id = ?
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, actionID)
	action, err := scanAction(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return action, nil
}

// ListActionsByIDPrefix returns up to six action items whose ids match the prefix.
func (r *actionRepository) ListActionsByIDPrefix(ctx context.Context, prefix string) ([]*ActionItem, error) {
	trimmed := strings.TrimSpace(prefix)
	if trimmed == "" {
		return nil, fmt.Errorf("action id prefix is required")
	}

	const query = `
		SELECT ai.id, ai.person_id, p.name, ai.description, ai.owner_kind,
		       COALESCE(ai.owner_person_id, ''), COALESCE(owner.name, ''),
		       ai.status, COALESCE(ai.due_date, ''), COALESCE(ai.source_type, ''),
		       COALESCE(ai.source_id, ''), ai.completed_at, ai.created_at, ai.updated_at
		FROM action_items ai
		INNER JOIN persons p ON p.id = ai.person_id
		LEFT JOIN persons owner ON owner.id = ai.owner_person_id
		WHERE ai.id LIKE ?
		ORDER BY ai.id ASC
		LIMIT 6`

	rows, err := r.conn.QueryContext(ctx, query, trimmed+"%")
	if err != nil {
		return nil, fmt.Errorf("list actions by id prefix: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var actions []*ActionItem
	for rows.Next() {
		action, err := scanAction(rows)
		if err != nil {
			return nil, err
		}
		actions = append(actions, action)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list actions by id prefix rows: %w", err)
	}
	return actions, nil
}

// ResolveActionID resolves a full action id from a unique prefix.
func (r *actionRepository) ResolveActionID(ctx context.Context, prefix string) (string, error) {
	trimmed := strings.TrimSpace(prefix)
	if trimmed == "" {
		return "", fmt.Errorf("action id is required")
	}
	fullID, err := resolveIDByPrefix(ctx, r.conn, "action_items", trimmed)
	if err != nil {
		return "", fmt.Errorf("resolve action id: %w", err)
	}
	return fullID, nil
}

// UpdateAction updates an action row by id.
func (r *actionRepository) UpdateAction(ctx context.Context, action *ActionItem) error {
	const query = `
		UPDATE action_items
		SET description = ?, owner_kind = ?, owner_person_id = ?, status = ?, due_date = ?,
		    source_type = ?, source_id = ?, completed_at = ?, updated_at = ?
		WHERE id = ?`

	var completedAt any
	if action.CompletedAt != nil {
		completedAt = action.CompletedAt.UTC().Format(sortableTimestampLayout)
	}

	result, err := r.conn.ExecContext(ctx, query,
		action.Description,
		action.OwnerKind,
		nullableStr(action.OwnerPersonID),
		action.Status,
		nullableStr(action.DueDate),
		nullableStr(action.SourceType),
		nullableStr(action.SourceID),
		completedAt,
		action.UpdatedAt.UTC().Format(sortableTimestampLayout),
		action.ID,
	)
	if err != nil {
		return fmt.Errorf("update action: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update action rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("update action: no rows updated for id %s", action.ID)
	}
	return nil
}

func (r *actionRepository) listActions(ctx context.Context, where string, args []any) ([]*ActionItem, error) {
	query := `
		SELECT ai.id, ai.person_id, p.name, ai.description, ai.owner_kind,
		       COALESCE(ai.owner_person_id, ''), COALESCE(owner.name, ''),
		       ai.status, COALESCE(ai.due_date, ''), COALESCE(ai.source_type, ''),
		       COALESCE(ai.source_id, ''), ai.completed_at, ai.created_at, ai.updated_at
		FROM action_items ai
		INNER JOIN persons p ON p.id = ai.person_id
		LEFT JOIN persons owner ON owner.id = ai.owner_person_id
	` + where + `
		ORDER BY ai.created_at DESC, ai.id DESC`

	rows, err := r.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list actions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var actions []*ActionItem
	for rows.Next() {
		action, err := scanAction(rows)
		if err != nil {
			return nil, err
		}
		actions = append(actions, action)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list actions rows: %w", err)
	}
	return actions, nil
}

func scanAction(scanner interface {
	Scan(dest ...any) error
}) (*ActionItem, error) {
	action := &ActionItem{}
	var ownerPersonID string
	var ownerPersonName string
	var dueDate string
	var sourceType string
	var sourceID string
	var completedAt *string
	var createdAt string
	var updatedAt string

	err := scanner.Scan(
		&action.ID,
		&action.PersonID,
		&action.PersonName,
		&action.Description,
		&action.OwnerKind,
		&ownerPersonID,
		&ownerPersonName,
		&action.Status,
		&dueDate,
		&sourceType,
		&sourceID,
		&completedAt,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	action.OwnerPersonID = ownerPersonID
	action.OwnerPersonName = ownerPersonName
	action.DueDate = dueDate
	action.SourceType = sourceType
	action.SourceID = sourceID
	if err := parseActionTimes(action, createdAt, updatedAt, completedAt); err != nil {
		return nil, err
	}
	return action, nil
}

func parseActionTimes(action *ActionItem, createdAt, updatedAt string, completedAt *string) error {
	var err error
	action.CreatedAt, err = time.Parse(sortableTimestampLayout, createdAt)
	if err != nil {
		return fmt.Errorf("parse action_items.created_at: %w", err)
	}
	action.UpdatedAt, err = time.Parse(sortableTimestampLayout, updatedAt)
	if err != nil {
		return fmt.Errorf("parse action_items.updated_at: %w", err)
	}
	if completedAt != nil {
		parsed, err := time.Parse(sortableTimestampLayout, *completedAt)
		if err != nil {
			return fmt.Errorf("parse action_items.completed_at: %w", err)
		}
		action.CompletedAt = &parsed
	}
	return nil
}
