package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// AgendaItem represents a row in agenda_items plus joined person metadata.
type AgendaItem struct {
	ID         string
	PersonID   string
	PersonName string
	Content    string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// AgendaRepository defines data access for agenda items.
type AgendaRepository interface {
	InsertAgendaItem(ctx context.Context, item *AgendaItem) error
	ListOpenAndDeferredAgendaItems(ctx context.Context, personID string) ([]*AgendaItem, error)
	GetAgendaItem(ctx context.Context, itemID string) (*AgendaItem, error)
	ResolveAgendaItemID(ctx context.Context, prefix string) (string, error)
	UpdateAgendaItem(ctx context.Context, item *AgendaItem) error
}

type agendaRepository struct {
	conn *sql.DB
}

// NewAgendaRepository returns a SQLite-backed AgendaRepository.
func NewAgendaRepository(conn *sql.DB) AgendaRepository {
	return &agendaRepository{conn: conn}
}

func (r *agendaRepository) InsertAgendaItem(ctx context.Context, item *AgendaItem) error {
	const query = `
		INSERT INTO agenda_items (id, person_id, content, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	_, err := r.conn.ExecContext(
		ctx,
		query,
		item.ID,
		item.PersonID,
		item.Content,
		item.Status,
		item.CreatedAt.UTC().Format(sortableTimestampLayout),
		item.UpdatedAt.UTC().Format(sortableTimestampLayout),
	)
	if err != nil {
		return fmt.Errorf("insert agenda item: %w", err)
	}
	return nil
}

func (r *agendaRepository) ListOpenAndDeferredAgendaItems(ctx context.Context, personID string) ([]*AgendaItem, error) {
	const query = `
		SELECT ai.id, ai.person_id, p.name, ai.content, ai.status, ai.created_at, ai.updated_at
		FROM agenda_items ai
		INNER JOIN persons p ON p.id = ai.person_id
		WHERE ai.person_id = ? AND ai.status IN ('open', 'deferred')
		ORDER BY ai.created_at ASC, ai.id ASC`

	rows, err := r.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("list agenda items: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var items []*AgendaItem
	for rows.Next() {
		item, err := scanAgendaItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list agenda items rows: %w", err)
	}
	return items, nil
}

func (r *agendaRepository) GetAgendaItem(ctx context.Context, itemID string) (*AgendaItem, error) {
	const query = `
		SELECT ai.id, ai.person_id, p.name, ai.content, ai.status, ai.created_at, ai.updated_at
		FROM agenda_items ai
		INNER JOIN persons p ON p.id = ai.person_id
		WHERE ai.id = ?
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, itemID)
	item, err := scanAgendaItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *agendaRepository) ResolveAgendaItemID(ctx context.Context, prefix string) (string, error) {
	fullID, err := resolveIDByPrefix(ctx, r.conn, "agenda_items", prefix)
	if err != nil {
		return "", mapAgendaResolveError(prefix, err)
	}
	return fullID, nil
}

func (r *agendaRepository) UpdateAgendaItem(ctx context.Context, item *AgendaItem) error {
	const query = `
		UPDATE agenda_items
		SET content = ?, status = ?, updated_at = ?
		WHERE id = ?`

	result, err := r.conn.ExecContext(
		ctx,
		query,
		item.Content,
		item.Status,
		item.UpdatedAt.UTC().Format(sortableTimestampLayout),
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("update agenda item: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update agenda item rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("update agenda item: no rows updated for id %s", item.ID)
	}
	return nil
}

func scanAgendaItem(scanner interface {
	Scan(dest ...any) error
}) (*AgendaItem, error) {
	item := &AgendaItem{}
	var createdAt string
	var updatedAt string

	if err := scanner.Scan(
		&item.ID,
		&item.PersonID,
		&item.PersonName,
		&item.Content,
		&item.Status,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, err
	}

	var err error
	item.CreatedAt, err = time.Parse(sortableTimestampLayout, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse agenda_items.created_at: %w", err)
	}
	item.UpdatedAt, err = time.Parse(sortableTimestampLayout, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse agenda_items.updated_at: %w", err)
	}
	return item, nil
}

func mapAgendaResolveError(prefix string, err error) error {
	message := err.Error()
	trimmedPrefix := strings.TrimSpace(prefix)
	switch {
	case strings.Contains(message, "not found"):
		return fmt.Errorf("topic %q was not found", trimmedPrefix)
	case strings.Contains(message, "ambiguous"):
		return fmt.Errorf("topic id prefix %q is ambiguous: %s", trimmedPrefix, extractResolveMatches(message))
	default:
		return fmt.Errorf("resolve topic id: %w", err)
	}
}

func extractResolveMatches(message string) string {
	parts := strings.SplitN(message, ": ", 2)
	if len(parts) == 2 {
		return parts[1]
	}
	return message
}
