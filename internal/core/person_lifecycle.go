package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

// UpdatePersonInput holds the mutable person fields supported in task 3.
type UpdatePersonInput struct {
	Role               *string
	Level              *string
	Relationship       *string
	NextMeetingAt      *time.Time
	MeetingCadenceDays *int
}

// ViewPerson resolves a person reference and loads the person's history.
func (s *PersonService) ViewPerson(ctx context.Context, ref string) (*PersonView, error) {
	person, err := s.ResolvePerson(ctx, ref)
	if err != nil {
		return nil, err
	}
	history, err := s.repo.ListPersonHistory(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("list person history: %w", err)
	}
	views := make([]*PersonHistoryEntry, 0, len(history))
	for _, entry := range history {
		views = append(views, personHistoryEntryFromDB(entry))
	}
	return &PersonView{Person: personRecordViewFromDB(person), History: views}, nil
}

// UpdatePerson resolves and updates a person with the supplied fields.
func (s *PersonService) UpdatePerson(ctx context.Context, ref string, input UpdatePersonInput) (*db.Person, error) {
	person, err := s.ResolvePerson(ctx, ref)
	if err != nil {
		return nil, err
	}
	if !hasPersonUpdates(input) {
		return nil, fmt.Errorf("at least one update field is required")
	}

	updated := *person
	history, err := s.applyPersonUpdates(ctx, &updated, input)
	if err != nil {
		return nil, err
	}

	updated.UpdatedAt = time.Now().UTC()
	if err := stampHistory(history, updated.UpdatedAt); err != nil {
		return nil, err
	}
	if err := s.repo.UpdatePerson(ctx, &updated, history); err != nil {
		return nil, fmt.Errorf("update person: %w", err)
	}
	return &updated, nil
}

// ArchivePerson marks a person inactive and records a status history row.
func (s *PersonService) ArchivePerson(ctx context.Context, ref string) (*db.Person, error) {
	person, err := s.ResolvePerson(ctx, ref)
	if err != nil {
		return nil, err
	}
	if person.Relationship == "self" {
		return nil, fmt.Errorf("cannot archive self")
	}
	if person.Status == "inactive" {
		return person, nil
	}

	updated := *person
	updated.Status = "inactive"
	updated.UpdatedAt = time.Now().UTC()
	history := []*db.PersonHistory{newHistoryEntry(person.ID, "status", person.Status, updated.Status)}
	if err := stampHistory(history, updated.UpdatedAt); err != nil {
		return nil, err
	}
	if err := s.repo.UpdatePerson(ctx, &updated, history); err != nil {
		return nil, fmt.Errorf("archive person: %w", err)
	}
	return &updated, nil
}

func hasPersonUpdates(input UpdatePersonInput) bool {
	return input.Role != nil ||
		input.Level != nil ||
		input.Relationship != nil ||
		input.NextMeetingAt != nil ||
		input.MeetingCadenceDays != nil
}

func (s *PersonService) applyPersonUpdates(
	ctx context.Context,
	person *db.Person,
	input UpdatePersonInput,
) ([]*db.PersonHistory, error) {
	var history []*db.PersonHistory

	if input.Role != nil {
		role := strings.TrimSpace(*input.Role)
		if role != person.Role {
			history = append(history, newHistoryEntry(person.ID, "role", person.Role, role))
			person.Role = role
		}
	}
	if input.Level != nil {
		level := strings.TrimSpace(*input.Level)
		if level != person.Level {
			history = append(history, newHistoryEntry(person.ID, "level", person.Level, level))
			person.Level = level
		}
	}
	if input.Relationship != nil {
		relationship, err := normalizeRelationshipForUpdate(*input.Relationship)
		if err != nil {
			return nil, err
		}
		if err := s.ensureManagerUpdateAllowed(ctx, person, relationship); err != nil {
			return nil, err
		}
		person.Relationship = relationship
	}
	if input.NextMeetingAt != nil {
		nextMeeting := input.NextMeetingAt.UTC()
		person.NextMeetingAt = &nextMeeting
	}
	if input.MeetingCadenceDays != nil {
		cadence := *input.MeetingCadenceDays
		person.MeetingCadenceDays = &cadence
	}

	return history, nil
}

func normalizeRelationshipForUpdate(relationship string) (string, error) {
	trimmed := strings.TrimSpace(relationship)
	if trimmed == "self" {
		return "", fmt.Errorf("cannot update relationship to self")
	}
	if !isValidRelationship(trimmed) {
		return "", fmt.Errorf("invalid relationship %q: must be one of %s",
			trimmed, strings.Join(validRelationships, ", "))
	}
	return dbRelationship(trimmed), nil
}

func (s *PersonService) ensureManagerUpdateAllowed(ctx context.Context, person *db.Person, relationship string) error {
	if relationship != "manager" || person.Relationship == "manager" {
		return nil
	}
	existing, err := s.repo.GetPersonByRelationship(ctx, "manager")
	if err != nil {
		return fmt.Errorf("check existing manager: %w", err)
	}
	if existing != nil && existing.ID != person.ID {
		return fmt.Errorf("a manager already exists (%s): only one manager is allowed", existing.Name)
	}
	return nil
}

func newHistoryEntry(personID, field, oldValue, newValue string) *db.PersonHistory {
	return &db.PersonHistory{
		ID:       uuid.New().String(),
		PersonID: personID,
		Field:    field,
		OldValue: oldValue,
		NewValue: newValue,
	}
}

func stampHistory(history []*db.PersonHistory, changedAt time.Time) error {
	for i, entry := range history {
		if entry == nil {
			return fmt.Errorf("person history entry %d is nil", i)
		}
		entry.ChangedAt = changedAt.UTC().Add(time.Duration(-i) * time.Nanosecond)
	}
	return nil
}
