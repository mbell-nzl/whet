package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Goal represents a row in the goals table plus optional joined person data.
type Goal struct {
	ID          string
	PersonID    string
	PersonName  string
	Title       string
	Description string
	Status      string
	DueDate     string
	CompletedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// GoalRepository defines data access for goals.
type GoalRepository interface {
	InsertGoal(ctx context.Context, goal *Goal) error
	ListGoalsByPerson(ctx context.Context, personID string) ([]*Goal, error)
	GetGoal(ctx context.Context, goalID string) (*Goal, error)
	ResolveGoalID(ctx context.Context, prefix string) (string, error)
	UpdateGoal(ctx context.Context, goal *Goal) error
}

type goalRepository struct {
	conn *sql.DB
}

// NewGoalRepository returns a SQLite-backed GoalRepository.
func NewGoalRepository(conn *sql.DB) GoalRepository {
	return &goalRepository{conn: conn}
}

// InsertGoal inserts a new goal row into the database.
func (r *goalRepository) InsertGoal(ctx context.Context, goal *Goal) error {
	const query = `
		INSERT INTO goals
		    (id, person_id, title, description, status, due_date, completed_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	var completedAt any
	if goal.CompletedAt != nil {
		completedAt = goal.CompletedAt.UTC().Format(sortableTimestampLayout)
	}

	_, err := r.conn.ExecContext(ctx, query,
		goal.ID,
		goal.PersonID,
		goal.Title,
		nullableStr(goal.Description),
		goal.Status,
		nullableStr(goal.DueDate),
		completedAt,
		goal.CreatedAt.UTC().Format(sortableTimestampLayout),
		goal.UpdatedAt.UTC().Format(sortableTimestampLayout),
	)
	if err != nil {
		return fmt.Errorf("insert goal: %w", err)
	}
	return nil
}

// ListGoalsByPerson returns goals for one person, newest first.
func (r *goalRepository) ListGoalsByPerson(ctx context.Context, personID string) ([]*Goal, error) {
	const query = `
		SELECT g.id, g.person_id, p.name, g.title, COALESCE(g.description, ''),
		       g.status, COALESCE(g.due_date, ''), g.completed_at, g.created_at, g.updated_at
		FROM goals g
		INNER JOIN persons p ON p.id = g.person_id
		WHERE g.person_id = ?
		ORDER BY g.created_at DESC, g.id DESC`

	rows, err := r.conn.QueryContext(ctx, query, personID)
	if err != nil {
		return nil, fmt.Errorf("list goals by person: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var goals []*Goal
	for rows.Next() {
		goal, err := scanGoal(rows)
		if err != nil {
			return nil, err
		}
		goals = append(goals, goal)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list goals by person rows: %w", err)
	}
	return goals, nil
}

// GetGoal returns a goal by id, or nil if it does not exist.
func (r *goalRepository) GetGoal(ctx context.Context, goalID string) (*Goal, error) {
	const query = `
		SELECT g.id, g.person_id, p.name, g.title, COALESCE(g.description, ''),
		       g.status, COALESCE(g.due_date, ''), g.completed_at, g.created_at, g.updated_at
		FROM goals g
		INNER JOIN persons p ON p.id = g.person_id
		WHERE g.id = ?
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, goalID)
	goal, err := scanGoal(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return goal, nil
}

// ResolveGoalID resolves a full goal id from a unique prefix.
func (r *goalRepository) ResolveGoalID(ctx context.Context, prefix string) (string, error) {
	fullID, err := resolveIDByPrefix(ctx, r.conn, "goals", prefix)
	if err != nil {
		return "", fmt.Errorf("resolve goal id: %w", err)
	}
	return fullID, nil
}

// UpdateGoal updates a goal row by id.
func (r *goalRepository) UpdateGoal(ctx context.Context, goal *Goal) error {
	const query = `
		UPDATE goals
		SET title = ?, description = ?, status = ?, due_date = ?, completed_at = ?, updated_at = ?
		WHERE id = ?`

	var completedAt any
	if goal.CompletedAt != nil {
		completedAt = goal.CompletedAt.UTC().Format(sortableTimestampLayout)
	}

	result, err := r.conn.ExecContext(ctx, query,
		goal.Title,
		nullableStr(goal.Description),
		goal.Status,
		nullableStr(goal.DueDate),
		completedAt,
		goal.UpdatedAt.UTC().Format(sortableTimestampLayout),
		goal.ID,
	)
	if err != nil {
		return fmt.Errorf("update goal: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update goal rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("update goal: no rows updated for id %s", goal.ID)
	}
	return nil
}

func scanGoal(scanner interface {
	Scan(dest ...any) error
}) (*Goal, error) {
	goal := &Goal{}
	var description string
	var dueDate string
	var completedAt *string
	var createdAt string
	var updatedAt string

	err := scanner.Scan(
		&goal.ID,
		&goal.PersonID,
		&goal.PersonName,
		&goal.Title,
		&description,
		&goal.Status,
		&dueDate,
		&completedAt,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	goal.Description = description
	goal.DueDate = dueDate
	if err := parseGoalTimes(goal, createdAt, updatedAt, completedAt); err != nil {
		return nil, err
	}
	return goal, nil
}

func parseGoalTimes(goal *Goal, createdAt, updatedAt string, completedAt *string) error {
	var err error
	goal.CreatedAt, err = time.Parse(sortableTimestampLayout, createdAt)
	if err != nil {
		return fmt.Errorf("parse goals.created_at: %w", err)
	}
	goal.UpdatedAt, err = time.Parse(sortableTimestampLayout, updatedAt)
	if err != nil {
		return fmt.Errorf("parse goals.updated_at: %w", err)
	}
	if completedAt != nil {
		parsed, err := time.Parse(sortableTimestampLayout, *completedAt)
		if err != nil {
			return fmt.Errorf("parse goals.completed_at: %w", err)
		}
		goal.CompletedAt = &parsed
	}
	return nil
}
