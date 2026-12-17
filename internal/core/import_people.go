package core

import (
	"context"
	"fmt"

	"github.com/mbell-nzl/whet/internal/db"
)

func (s *ImportService) importPeople(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.Persons {
		actualID, skipByRelationship, err := remapUniquePerson(ctx, repo, row, mode)
		if err != nil {
			return fmt.Errorf("import persons: %w", err)
		}
		if skipByRelationship {
			st.persons[row.ID] = actualID
			summary.bump("persons", "skipped")
			continue
		}
		result, err := repo.ImportPerson(ctx, row, actualID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import persons: %w", err)
		}
		applyImportResult(summary, "persons", result)
		st.persons[row.ID] = actualID
	}
	for _, row := range data.PersonHistory {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import person_history: %w", err)
		}
		if !ok {
			summary.warn("person_history", row.ID, "missing person "+row.PersonID)
			continue
		}
		result, err := repo.ImportPersonHistory(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import person_history: %w", err)
		}
		applyImportResult(summary, "person_history", result)
	}
	return nil
}

func (s *ImportService) importCoreRows(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	if err := s.importContextValues(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importTypedContextRows(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importNotes(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importNotePersons(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	return s.importNoteMetadata(ctx, repo, data, mode, summary, st, dryRun)
}

func (s *ImportService) importContextValues(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.PersonalContext {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import personal_context: %w", err)
		}
		if !ok {
			summary.warn("personal_context", row.ID, "missing person "+row.PersonID)
			continue
		}
		result, err := repo.ImportContextValue(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import personal_context: %w", err)
		}
		applyImportResult(summary, "personal_context", result)
	}
	return nil
}

func (s *ImportService) importTypedContextRows(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.PersonalContextTyped {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import personal_context_typed: %w", err)
		}
		if !ok {
			summary.warn("personal_context_typed", row.PersonID, "missing person "+row.PersonID)
			continue
		}
		result, err := repo.ImportTypedContext(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import personal_context_typed: %w", err)
		}
		applyImportResult(summary, "personal_context_typed", result)
	}
	return nil
}
