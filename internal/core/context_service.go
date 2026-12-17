package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

// ContextService provides personal-context operations for people.
type ContextService struct {
	people  personResolverRepo
	context db.ContextRepository
}

// NewContextService creates a ContextService backed by repository interfaces.
func NewContextService(people db.PersonRepository, contextRepo db.ContextRepository) *ContextService {
	return &ContextService{
		people:  people,
		context: contextRepo,
	}
}

// AddContext resolves a person reference and stores one key/value pair.
func (s *ContextService) AddContext(ctx context.Context, ref, key, value string) (*db.Person, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	normalizedKey, normalizedValue, birthday, err := normalizeContextInput(key, value)
	if err != nil {
		return nil, err
	}
	if normalizedKey == "birthday" {
		if err := s.context.UpsertBirthday(ctx, person.ID, birthday); err != nil {
			return nil, fmt.Errorf("store birthday: %w", err)
		}
		return person, nil
	}

	entry := &db.PersonalContextEntry{
		ID:        uuid.New().String(),
		PersonID:  person.ID,
		Key:       normalizedKey,
		Value:     normalizedValue,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.context.AddContextValue(ctx, entry); err != nil {
		return nil, fmt.Errorf("store context: %w", err)
	}
	return person, nil
}

// RemoveContext removes a specific key/value pair from a person's profile.
func (s *ContextService) RemoveContext(ctx context.Context, ref, key, value string) (*db.Person, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	normalizedKey, normalizedValue, birthday, err := normalizeContextInput(key, value)
	if err != nil {
		return nil, err
	}
	if normalizedKey == "birthday" {
		removed, err := s.removeBirthday(ctx, person.ID, birthday)
		if err != nil {
			return nil, err
		}
		if !removed {
			return nil, missingContextPairError(normalizedKey, normalizedValue)
		}
		return person, nil
	}

	removed, err := s.context.RemoveContextValue(ctx, person.ID, normalizedKey, normalizedValue)
	if err != nil {
		return nil, fmt.Errorf("remove context: %w", err)
	}
	if !removed {
		return nil, missingContextPairError(normalizedKey, normalizedValue)
	}
	return person, nil
}

// ViewContext resolves a person reference and loads grouped context values.
func (s *ContextService) ViewContext(ctx context.Context, ref string) (*PersonContextView, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	profile, err := s.LoadContextForPerson(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	return &PersonContextView{
		Person:          personRecordViewFromDB(person),
		PersonalContext: profile,
	}, nil
}

// LoadContextForPerson returns the grouped context values for a concrete person id.
func (s *ContextService) LoadContextForPerson(ctx context.Context, personID string) (*PersonalContextProfile, error) {
	entries, err := s.context.ListContextValues(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("list context values: %w", err)
	}
	birthday, err := s.context.GetBirthday(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load birthday: %w", err)
	}
	return personalContextProfileFromDB(entries, birthday), nil
}

func (s *ContextService) removeBirthday(ctx context.Context, personID string, birthday *db.Birthday) (bool, error) {
	stored, err := s.context.GetBirthday(ctx, personID)
	if err != nil {
		return false, fmt.Errorf("load birthday: %w", err)
	}
	if !sameBirthday(stored, birthday) {
		return false, nil
	}
	removed, err := s.context.RemoveBirthday(ctx, personID)
	if err != nil {
		return false, fmt.Errorf("remove birthday: %w", err)
	}
	return removed, nil
}

func normalizeContextInput(key, value string) (string, string, *db.Birthday, error) {
	normalizedKey := strings.ToLower(strings.TrimSpace(key))
	if normalizedKey == "" {
		return "", "", nil, fmt.Errorf("key is required")
	}
	trimmedValue := strings.TrimSpace(value)
	if trimmedValue == "" {
		return "", "", nil, fmt.Errorf("value is required")
	}
	if normalizedKey != "birthday" {
		return normalizedKey, trimmedValue, nil, nil
	}
	birthday, err := parseBirthday(trimmedValue)
	if err != nil {
		return "", "", nil, err
	}
	return normalizedKey, formatBirthday(birthday), birthday, nil
}

func parseBirthday(value string) (*db.Birthday, error) {
	if parsed, err := time.Parse("2006-01-02", value); err == nil {
		year := parsed.Year()
		return &db.Birthday{
			Month: int(parsed.Month()),
			Day:   parsed.Day(),
			Year:  &year,
		}, nil
	}
	parsed, err := time.Parse("2006-01-02", "2000-"+value)
	if err == nil {
		return &db.Birthday{
			Month: int(parsed.Month()),
			Day:   parsed.Day(),
		}, nil
	}
	return nil, fmt.Errorf("invalid birthday %q: use MM-DD or YYYY-MM-DD with a real calendar date", value)
}

func formatBirthday(birthday *db.Birthday) string {
	if birthday == nil {
		return ""
	}
	if birthday.Year != nil {
		return fmt.Sprintf("%04d-%02d-%02d", *birthday.Year, birthday.Month, birthday.Day)
	}
	return fmt.Sprintf("%02d-%02d", birthday.Month, birthday.Day)
}

func groupContextValues(entries []*db.PersonalContextEntry, birthday *db.Birthday) *PersonalContextProfile {
	return personalContextProfileFromDB(entries, birthday)
}

func sameBirthday(left, right *db.Birthday) bool {
	if left == nil || right == nil {
		return left == right
	}
	if left.Month != right.Month || left.Day != right.Day {
		return false
	}
	if left.Year == nil || right.Year == nil {
		return left.Year == right.Year
	}
	return *left.Year == *right.Year
}

func missingContextPairError(key, value string) error {
	return fmt.Errorf("no personal context matched key %q with value %q", key, value)
}
