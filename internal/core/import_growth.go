package core

import (
	"context"
	"fmt"

	"github.com/mbell-nzl/whet/internal/db"
)

func (s *ImportService) importGrowthRows(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.GrowthDimensions {
		if row.IsBuiltin {
			summary.warn("growth_dimensions", row.ID, "built-in rows are skipped")
			continue
		}
		result, err := repo.ImportGrowthDimension(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import growth_dimensions: %w", err)
		}
		applyImportResult(summary, "growth_dimensions", result)
		st.dims[row.ID] = struct{}{}
	}
	return s.importGrowthMetadata(ctx, repo, data, mode, summary, st, dryRun)
}

func (s *ImportService) importGrowthMetadata(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.GrowthDimensionLabels {
		dimOK, err := st.hasGrowthDimension(ctx, repo, row.DimensionID)
		if err != nil {
			return fmt.Errorf("import growth_dimension_labels: %w", err)
		}
		if !dimOK {
			summary.warn("growth_dimension_labels", row.DimensionID, "missing dimension "+row.DimensionID)
			continue
		}
		result, err := repo.ImportGrowthDimensionLabel(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import growth_dimension_labels: %w", err)
		}
		applyImportResult(summary, "growth_dimension_labels", result)
	}
	for _, row := range data.GrowthAssessments {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import growth_assessments: %w", err)
		}
		dimOK, err := st.hasGrowthDimension(ctx, repo, row.DimensionID)
		if err != nil {
			return fmt.Errorf("import growth_assessments: %w", err)
		}
		if !ok || !dimOK {
			summary.warn("growth_assessments", row.ID, "missing parent")
			continue
		}
		result, err := repo.ImportGrowthAssessment(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import growth_assessments: %w", err)
		}
		applyImportResult(summary, "growth_assessments", result)
	}
	return nil
}
