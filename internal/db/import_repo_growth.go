package db

import (
	"context"
	"fmt"
)

func (r *importRepository) ImportGrowthDimension(
	ctx context.Context,
	row *GrowthDimensionExportRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported growth dimension "+row.ID,
		`SELECT 1 FROM growth_dimensions WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported growth dimension " + row.ID,
			query: `INSERT INTO growth_dimensions (
				id, name, group_name, description, scale_min, scale_max, sort_order, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			args: []any{
				row.ID, row.Name, row.GroupName, row.Description,
				row.ScaleMin, row.ScaleMax, row.SortOrder, formatImportTime(row.CreatedAt),
			},
		},
		importMutation{
			op: "update imported growth dimension " + row.ID,
			query: `UPDATE growth_dimensions SET
				name = ?, group_name = ?, description = ?, scale_min = ?, scale_max = ?,
				sort_order = ?, created_at = ?
			WHERE id = ?`,
			args: []any{
				row.Name, row.GroupName, row.Description, row.ScaleMin,
				row.ScaleMax, row.SortOrder, formatImportTime(row.CreatedAt), row.ID,
			},
		},
	)
}

func (r *importRepository) ImportGrowthDimensionLabel(
	ctx context.Context,
	row *GrowthDimensionLabelRow,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	key := fmt.Sprintf("%s|%d", row.DimensionID, row.Level)
	return r.importRow(ctx, overwrite, dryRun,
		"check imported growth dimension label "+key,
		`SELECT 1 FROM growth_dimension_labels WHERE dimension_id = ? AND level = ?`, []any{row.DimensionID, row.Level},
		importMutation{
			op:    "insert imported growth dimension label " + key,
			query: `INSERT INTO growth_dimension_labels (dimension_id, level, label) VALUES (?, ?, ?)`,
			args:  []any{row.DimensionID, row.Level, row.Label},
		},
		importMutation{},
	)
}

func (r *importRepository) ImportGrowthAssessment(
	ctx context.Context,
	row *GrowthAssessmentExportRow,
	personID string,
	overwrite bool,
	dryRun bool,
) (ImportWriteResult, error) {
	return r.importRow(ctx, overwrite, dryRun,
		"check imported growth assessment "+row.ID,
		`SELECT 1 FROM growth_assessments WHERE id = ?`, []any{row.ID},
		importMutation{
			op: "insert imported growth assessment " + row.ID,
			query: `INSERT INTO growth_assessments
				(id, person_id, dimension_id, rating, note, assessed_at)
			VALUES (?, ?, ?, ?, ?, ?)`,
			args: []any{row.ID, personID, row.DimensionID, row.Rating, row.Note, formatImportTime(row.AssessedAt)},
		},
		importMutation{
			op: "update imported growth assessment " + row.ID,
			query: `UPDATE growth_assessments
			SET person_id = ?, dimension_id = ?, rating = ?, note = ?, assessed_at = ?
			WHERE id = ?`,
			args: []any{personID, row.DimensionID, row.Rating, row.Note, formatImportTime(row.AssessedAt), row.ID},
		},
	)
}
