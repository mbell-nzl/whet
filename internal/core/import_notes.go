package core

import (
	"context"
	"fmt"

	"github.com/mbell-nzl/whet/internal/db"
)

func (s *ImportService) importNotes(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.Notes {
		people := st.notePeople[row.ID]
		hasPeople, err := hasResolvedPeople(ctx, repo, st, people)
		if err != nil {
			return fmt.Errorf("import notes: %w", err)
		}
		if len(people) == 0 || !hasPeople {
			summary.warn("notes", row.ID, "missing linked person")
			continue
		}
		result, err := repo.ImportNote(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import notes: %w", err)
		}
		applyImportResult(summary, "notes", result)
		st.notes[row.ID] = struct{}{}
	}
	return nil
}

func (s *ImportService) importNotePersons(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.NotePersons {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import note_persons: %w", err)
		}
		if !ok || !st.hasNote(row.NoteID) {
			summary.bump("note_persons", "skipped")
			continue
		}
		result, err := repo.ImportNotePerson(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import note_persons: %w", err)
		}
		applyImportResult(summary, "note_persons", result)
	}
	return nil
}

func (s *ImportService) importNoteMetadata(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.NoteLabels {
		if !st.hasNote(row.NoteID) {
			summary.bump("note_labels", "skipped")
			continue
		}
		result, err := repo.ImportNoteLabel(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import note_labels: %w", err)
		}
		applyImportResult(summary, "note_labels", result)
	}
	for _, row := range data.NoteReferences {
		if !st.hasNote(row.NoteID) {
			summary.bump("note_references", "skipped")
			continue
		}
		result, err := repo.ImportNoteReference(
			ctx,
			row,
			referenceID(row.NoteID, row.URL),
			mode == ImportConflictOverwrite,
			dryRun,
		)
		if err != nil {
			return fmt.Errorf("import note_references: %w", err)
		}
		applyImportResult(summary, "note_references", result)
	}
	return nil
}
