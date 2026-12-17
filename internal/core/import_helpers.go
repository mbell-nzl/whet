package core

import (
	"context"
	"fmt"

	"github.com/mbell-nzl/whet/internal/db"
)

func applyImportResult(summary *ImportSummary, entity string, result db.ImportWriteResult) {
	switch result {
	case db.ImportWriteInserted:
		summary.bump(entity, "inserted")
	case db.ImportWriteUpdated:
		summary.bump(entity, "updated")
	default:
		summary.bump(entity, "skipped")
	}
}

func remapUniquePerson(
	ctx context.Context,
	repo db.ImportRepository,
	row *db.PersonExportRow,
	mode ImportConflictMode,
) (string, bool, error) {
	if row.Relationship != "self" && row.Relationship != "manager" {
		return row.ID, false, nil
	}
	id, found, err := repo.FindPersonIDByRelationship(ctx, row.Relationship)
	if err != nil {
		return "", false, fmt.Errorf("lookup %s person: %w", row.Relationship, err)
	}
	if !found || id == row.ID {
		return row.ID, false, nil
	}
	return id, mode == ImportConflictSkip, nil
}

func remapOptionalPerson(
	ctx context.Context,
	repo db.ImportRepository,
	st *importState,
	personID *string,
) (*string, error) {
	if personID == nil {
		return nil, nil
	}
	actual, ok, err := st.resolvePerson(ctx, repo, *personID)
	if err != nil {
		return nil, err
	}
	if ok {
		return dbStringPtr(actual), nil
	}
	return dbStringPtr(*personID), nil
}

func hasResolvedPeople(
	ctx context.Context,
	repo db.ImportRepository,
	st *importState,
	ids []string,
) (bool, error) {
	for _, id := range ids {
		if _, ok, err := st.resolvePerson(ctx, repo, id); err != nil {
			return false, err
		} else if ok {
			return true, nil
		}
	}
	return false, nil
}

func indexNotePeople(rows []*db.NotePersonLink) map[string][]string {
	out := make(map[string][]string, len(rows))
	for _, row := range rows {
		out[row.NoteID] = append(out[row.NoteID], row.PersonID)
	}
	return out
}

func referenceID(noteID, url string) string { return noteID + "|" + url }

func (st *importState) resolvePerson(
	ctx context.Context,
	repo db.ImportRepository,
	importID string,
) (string, bool, error) {
	if actual, ok := st.persons[importID]; ok {
		return actual, true, nil
	}
	ok, err := repo.PersonExists(ctx, importID)
	if err != nil {
		return "", false, fmt.Errorf("lookup person %s: %w", importID, err)
	}
	if ok {
		st.persons[importID] = importID
		return importID, true, nil
	}
	return "", false, nil
}

func (st *importState) hasInitiative(ctx context.Context, repo db.ImportRepository, id string) (bool, error) {
	return st.hasCachedOrStored(ctx, st.inits, id, repo.InitiativeExists)
}

func (st *importState) hasMeetingTemplate(ctx context.Context, repo db.ImportRepository, id string) (bool, error) {
	return st.hasCachedOrStored(ctx, st.mtpls, id, repo.MeetingTemplateExists)
}

func (st *importState) hasMeeting(ctx context.Context, repo db.ImportRepository, id string) (bool, error) {
	return st.hasCachedOrStored(ctx, st.meetings, id, repo.MeetingRecordExists)
}

func (st *importState) hasGrowthDimension(ctx context.Context, repo db.ImportRepository, id string) (bool, error) {
	return st.hasCachedOrStored(ctx, st.dims, id, repo.GrowthDimensionExists)
}

func (st *importState) hasOnboardingTemplate(ctx context.Context, repo db.ImportRepository, id string) (bool, error) {
	return st.hasCachedOrStored(ctx, st.otpls, id, repo.OnboardingTemplateExists)
}

func (st *importState) hasOnboardingPlan(ctx context.Context, repo db.ImportRepository, id string) (bool, error) {
	return st.hasCachedOrStored(ctx, st.plans, id, repo.OnboardingPlanExists)
}

func (st *importState) hasCachedOrStored(
	ctx context.Context,
	cache map[string]struct{},
	id string,
	check func(context.Context, string) (bool, error),
) (bool, error) {
	if _, ok := cache[id]; ok {
		return true, nil
	}
	ok, err := check(ctx, id)
	if err != nil {
		return false, err
	}
	if ok {
		cache[id] = struct{}{}
	}
	return ok, nil
}

func (st *importState) hasNote(id string) bool {
	_, ok := st.notes[id]
	return ok
}

func (s *ImportSummary) bump(entity string, kind string) {
	count := s.Counts[entity]
	switch kind {
	case "inserted":
		count.Inserted++
	case "updated":
		count.Updated++
	default:
		count.Skipped++
	}
	s.Counts[entity] = count
}

func (s *ImportSummary) warn(entity string, key string, message string) {
	s.Warnings = append(s.Warnings, fmt.Sprintf("%s %s skipped: %s", entity, key, message))
	s.bump(entity, "skipped")
}

func dbStringPtr(value string) *string {
	out := value
	return &out
}
