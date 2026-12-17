package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// GrowthDimension represents a row in the growth_dimensions table.
type GrowthDimension struct {
	ID          string
	Name        string
	GroupName   string
	Description string
	ScaleMin    int
	ScaleMax    int
	SortOrder   int
	CreatedAt   time.Time
	Labels      []DimensionLabel
}

// DimensionLabel represents a row in the growth_dimension_labels table.
type DimensionLabel struct {
	DimensionID string
	Level       int
	Label       string
}

// GrowthAssessment represents a row in the growth_assessments table.
type GrowthAssessment struct {
	ID          string
	PersonID    string
	DimensionID string
	Rating      int
	Note        string
	AssessedAt  time.Time
}

// DimensionHistory groups prior assessments (all but the latest) for one dimension.
type DimensionHistory struct {
	DimensionID string
	Assessments []*GrowthAssessment
}

// GrowthProfile assembles a person's latest assessment per dimension and prior history.
type GrowthProfile struct {
	PersonID string
	Latest   []*GrowthAssessment // most recent assessment per dimension
	History  []DimensionHistory  // older assessments, grouped by dimension
}

// GrowthRepository defines data access methods for the growth dimension catalog.
type GrowthRepository interface {
	ListDimensions(ctx context.Context) ([]*GrowthDimension, error)
	GetDimensionByID(ctx context.Context, id string) (*GrowthDimension, error)
	ResolveDimensionID(ctx context.Context, prefix string) (string, error)
	InsertDimension(ctx context.Context, dim *GrowthDimension) error
	UpdateDimension(ctx context.Context, dim *GrowthDimension) error
	DeleteDimension(ctx context.Context, id string) error
	HasAssessments(ctx context.Context, dimensionID string) (bool, error)
	RecordAssessment(ctx context.Context, a *GrowthAssessment) error
	ListAssessmentsForPerson(ctx context.Context, personID string) ([]*GrowthAssessment, error)
	GetGrowthProfile(ctx context.Context, personID string) (*GrowthProfile, error)
	// InsertAssessmentForTest inserts a test-only assessment row to verify delete protection.
	InsertAssessmentForTest(ctx context.Context, id, personID, dimensionID string, rating int) error
}

type growthRepository struct {
	conn *sql.DB
}

// NewGrowthRepository returns a SQLite-backed GrowthRepository.
func NewGrowthRepository(conn *sql.DB) GrowthRepository {
	return &growthRepository{conn: conn}
}

// ListDimensions returns all growth dimensions ordered by sort_order, name.
func (r *growthRepository) ListDimensions(ctx context.Context) ([]*GrowthDimension, error) {
	const query = `
		SELECT id, name, COALESCE(group_name,''), COALESCE(description,''),
		       scale_min, scale_max, sort_order, created_at
		FROM growth_dimensions
		ORDER BY sort_order, name`

	rows, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list growth dimensions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var dims []*GrowthDimension
	for rows.Next() {
		dim, err := scanGrowthDimension(rows)
		if err != nil {
			return nil, err
		}
		dims = append(dims, dim)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list growth dimensions rows: %w", err)
	}

	for _, dim := range dims {
		labels, err := r.loadLabels(ctx, dim.ID)
		if err != nil {
			return nil, err
		}
		dim.Labels = labels
	}
	return dims, nil
}

// GetDimensionByID returns the dimension with the given id, or nil if not found.
func (r *growthRepository) GetDimensionByID(ctx context.Context, id string) (*GrowthDimension, error) {
	const query = `
		SELECT id, name, COALESCE(group_name,''), COALESCE(description,''),
		       scale_min, scale_max, sort_order, created_at
		FROM growth_dimensions
		WHERE id = ?
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, id)
	dim, err := scanGrowthDimension(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get growth dimension: %w", err)
	}

	labels, err := r.loadLabels(ctx, dim.ID)
	if err != nil {
		return nil, err
	}
	dim.Labels = labels
	return dim, nil
}

// ResolveDimensionID resolves a full growth dimension id from a unique prefix.
func (r *growthRepository) ResolveDimensionID(ctx context.Context, prefix string) (string, error) {
	fullID, err := resolveIDByPrefix(ctx, r.conn, "growth_dimensions", prefix)
	if err != nil {
		return "", fmt.Errorf("resolve dimension id: %w", err)
	}
	return fullID, nil
}

// InsertDimension inserts a new growth dimension and its labels in one transaction.
func (r *growthRepository) InsertDimension(ctx context.Context, dim *GrowthDimension) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin insert dimension tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(time.RFC3339)
	if dim.CreatedAt.IsZero() {
		dim.CreatedAt, _ = time.Parse(time.RFC3339, now)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO growth_dimensions (id, name, group_name, description, scale_min, scale_max, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		dim.ID,
		dim.Name,
		nullableStr(dim.GroupName),
		nullableStr(dim.Description),
		dim.ScaleMin,
		dim.ScaleMax,
		dim.SortOrder,
		dim.CreatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert growth dimension: %w", err)
	}

	if err := insertDimensionLabels(ctx, tx, dim.ID, dim.Labels); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit insert dimension tx: %w", err)
	}
	return nil
}

// UpdateDimension updates a dimension and replaces its labels in one transaction.
func (r *growthRepository) UpdateDimension(ctx context.Context, dim *GrowthDimension) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update dimension tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, `
		UPDATE growth_dimensions
		SET name = ?, group_name = ?, description = ?, scale_min = ?, scale_max = ?, sort_order = ?
		WHERE id = ?`,
		dim.Name,
		nullableStr(dim.GroupName),
		nullableStr(dim.Description),
		dim.ScaleMin,
		dim.ScaleMax,
		dim.SortOrder,
		dim.ID,
	)
	if err != nil {
		return fmt.Errorf("update growth dimension: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update dimension rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("update growth dimension: no rows updated for id %s", dim.ID)
	}

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM growth_dimension_labels WHERE dimension_id = ?", dim.ID); err != nil {
		return fmt.Errorf("delete old dimension labels: %w", err)
	}

	if err := insertDimensionLabels(ctx, tx, dim.ID, dim.Labels); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update dimension tx: %w", err)
	}
	return nil
}

// DeleteDimension removes a dimension and its labels. Returns an error if assessments exist.
func (r *growthRepository) DeleteDimension(ctx context.Context, id string) error {
	hasA, err := r.HasAssessments(ctx, id)
	if err != nil {
		return err
	}
	if hasA {
		return fmt.Errorf("delete growth dimension: assessments exist for dimension %s", id)
	}
	_, err = r.conn.ExecContext(ctx, "DELETE FROM growth_dimensions WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete growth dimension: %w", err)
	}
	return nil
}

// HasAssessments returns true when at least one growth_assessments row references the dimension.
func (r *growthRepository) HasAssessments(ctx context.Context, dimensionID string) (bool, error) {
	var count int
	row := r.conn.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM growth_assessments WHERE dimension_id = ?", dimensionID)
	if err := row.Scan(&count); err != nil {
		return false, fmt.Errorf("count assessments for dimension: %w", err)
	}
	return count > 0, nil
}

// RecordAssessment inserts a new growth assessment row.
func (r *growthRepository) RecordAssessment(ctx context.Context, a *GrowthAssessment) error {
	_, err := r.conn.ExecContext(ctx, `
		INSERT INTO growth_assessments (id, person_id, dimension_id, rating, note, assessed_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		a.ID, a.PersonID, a.DimensionID, a.Rating,
		nullableStr(a.Note),
		a.AssessedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("record assessment: %w", err)
	}
	return nil
}

// ListAssessmentsForPerson returns all assessments for a person ordered by assessed_at DESC.
func (r *growthRepository) ListAssessmentsForPerson(ctx context.Context, personID string) ([]*GrowthAssessment, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT id, person_id, dimension_id, rating, COALESCE(note,''), assessed_at
		FROM growth_assessments
		WHERE person_id = ?
		ORDER BY assessed_at DESC`,
		personID,
	)
	if err != nil {
		return nil, fmt.Errorf("list assessments for person: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var assessments []*GrowthAssessment
	for rows.Next() {
		a, err := scanGrowthAssessment(rows)
		if err != nil {
			return nil, err
		}
		assessments = append(assessments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list assessments rows: %w", err)
	}
	return assessments, nil
}

// GetGrowthProfile assembles the latest assessment per dimension and prior history for a person.
func (r *growthRepository) GetGrowthProfile(ctx context.Context, personID string) (*GrowthProfile, error) {
	all, err := r.ListAssessmentsForPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("get growth profile: %w", err)
	}

	profile := &GrowthProfile{PersonID: personID}
	seen := make(map[string]bool)
	historyMap := make(map[string][](*GrowthAssessment))

	for _, a := range all {
		if !seen[a.DimensionID] {
			seen[a.DimensionID] = true
			profile.Latest = append(profile.Latest, a)
		} else {
			historyMap[a.DimensionID] = append(historyMap[a.DimensionID], a)
		}
	}

	for dimID, assessments := range historyMap {
		profile.History = append(profile.History, DimensionHistory{
			DimensionID: dimID,
			Assessments: assessments,
		})
	}
	return profile, nil
}

// InsertAssessmentForTest inserts a minimal growth_assessments row for testing.
func (r *growthRepository) InsertAssessmentForTest(
	ctx context.Context, id, personID, dimensionID string, rating int,
) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.conn.ExecContext(ctx, `
		INSERT INTO growth_assessments (id, person_id, dimension_id, rating, assessed_at)
		VALUES (?, ?, ?, ?, ?)`,
		id, personID, dimensionID, rating, now,
	)
	if err != nil {
		return fmt.Errorf("insert test assessment: %w", err)
	}
	return nil
}

// loadLabels returns labels for a dimension ordered by level.
func (r *growthRepository) loadLabels(ctx context.Context, dimensionID string) ([]DimensionLabel, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT dimension_id, level, label
		FROM growth_dimension_labels
		WHERE dimension_id = ?
		ORDER BY level`,
		dimensionID,
	)
	if err != nil {
		return nil, fmt.Errorf("load dimension labels: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var labels []DimensionLabel
	for rows.Next() {
		var l DimensionLabel
		if err := rows.Scan(&l.DimensionID, &l.Level, &l.Label); err != nil {
			return nil, fmt.Errorf("scan dimension label: %w", err)
		}
		labels = append(labels, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load dimension labels rows: %w", err)
	}
	return labels, nil
}

func insertDimensionLabels(ctx context.Context, tx *sql.Tx, dimensionID string, labels []DimensionLabel) error {
	for _, l := range labels {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO growth_dimension_labels (dimension_id, level, label)
			VALUES (?, ?, ?)`,
			dimensionID, l.Level, l.Label,
		)
		if err != nil {
			return fmt.Errorf("insert dimension label level %d: %w", l.Level, err)
		}
	}
	return nil
}

func scanGrowthAssessment(scanner interface {
	Scan(dest ...any) error
}) (*GrowthAssessment, error) {
	var a GrowthAssessment
	var assessedAt string
	if err := scanner.Scan(
		&a.ID, &a.PersonID, &a.DimensionID, &a.Rating, &a.Note, &assessedAt,
	); err != nil {
		return nil, fmt.Errorf("scan growth assessment: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339, assessedAt)
	if err != nil {
		return nil, fmt.Errorf("parse growth_assessments.assessed_at: %w", err)
	}
	a.AssessedAt = parsed
	return &a, nil
}

func scanGrowthDimension(scanner interface {
	Scan(dest ...any) error
}) (*GrowthDimension, error) {
	var dim GrowthDimension
	var createdAt string
	if err := scanner.Scan(
		&dim.ID, &dim.Name, &dim.GroupName, &dim.Description,
		&dim.ScaleMin, &dim.ScaleMax, &dim.SortOrder, &createdAt,
	); err != nil {
		return nil, fmt.Errorf("scan growth dimension: %w", err)
	}
	parsed, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse growth_dimensions.created_at: %w", err)
	}
	dim.CreatedAt = parsed
	return &dim, nil
}
