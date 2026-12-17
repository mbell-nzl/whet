package core

import (
	"context"
	"fmt"

	"github.com/mbell-nzl/whet/internal/db"
)

func (s *ImportService) importWorkRows(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	if err := s.importGoals(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importActions(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	return s.importInitiativeRows(ctx, repo, data, mode, summary, st, dryRun)
}

func (s *ImportService) importGoals(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.Goals {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import goals: %w", err)
		}
		if !ok {
			summary.warn("goals", row.ID, "missing person "+row.PersonID)
			continue
		}
		result, err := repo.ImportGoal(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import goals: %w", err)
		}
		applyImportResult(summary, "goals", result)
	}
	return nil
}

func (s *ImportService) importActions(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.ActionItems {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import action_items: %w", err)
		}
		if !ok {
			summary.warn("action_items", row.ID, "missing person "+row.PersonID)
			continue
		}
		ownerID, err := remapOptionalPerson(ctx, repo, st, row.OwnerPersonID)
		if err != nil {
			return fmt.Errorf("import action_items: %w", err)
		}
		result, err := repo.ImportActionItem(ctx, row, personID, ownerID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import action_items: %w", err)
		}
		applyImportResult(summary, "action_items", result)
	}
	return nil
}

func (s *ImportService) importInitiativeRows(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.Initiatives {
		result, err := repo.ImportInitiative(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import initiatives: %w", err)
		}
		applyImportResult(summary, "initiatives", result)
		st.inits[row.ID] = struct{}{}
	}
	for _, row := range data.InitiativePersons {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import initiative_persons: %w", err)
		}
		initOK, err := st.hasInitiative(ctx, repo, row.InitiativeID)
		if err != nil {
			return fmt.Errorf("import initiative_persons: %w", err)
		}
		if !ok || !initOK {
			summary.warn("initiative_persons", row.InitiativeID+"|"+row.PersonID, "missing parent")
			continue
		}
		result, err := repo.ImportInitiativePerson(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import initiative_persons: %w", err)
		}
		applyImportResult(summary, "initiative_persons", result)
	}
	for _, row := range data.NoteInitiatives {
		initOK, err := st.hasInitiative(ctx, repo, row.InitiativeID)
		if err != nil {
			return fmt.Errorf("import note_initiatives: %w", err)
		}
		if !st.hasNote(row.NoteID) || !initOK {
			summary.bump("note_initiatives", "skipped")
			continue
		}
		result, err := repo.ImportNoteInitiative(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import note_initiatives: %w", err)
		}
		applyImportResult(summary, "note_initiatives", result)
	}
	return s.importAgendaItems(ctx, repo, data, mode, summary, st, dryRun)
}

func (s *ImportService) importAgendaItems(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.AgendaItems {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import agenda_items: %w", err)
		}
		if !ok {
			summary.warn("agenda_items", row.ID, "missing person "+row.PersonID)
			continue
		}
		result, err := repo.ImportAgendaItem(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import agenda_items: %w", err)
		}
		applyImportResult(summary, "agenda_items", result)
	}
	return nil
}
