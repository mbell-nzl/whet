// Package core implements the business logic layer for whet.
package core

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

// validRelationships is the canonical set of user-facing relationship values
// (hyphenated where needed). "self" is intentionally excluded: use whet init.
var validRelationships = []string{"report", "manager", "skip-level", "peer"}

// dbRelationship converts a user-facing relationship string (hyphen) to the
// DB-stored form (underscore). Returns the input unchanged for values that
// need no conversion.
func dbRelationship(r string) string {
	if r == "skip-level" {
		return "skip_level"
	}
	return r
}

// CreatePersonInput holds the parameters for creating a new person.
type CreatePersonInput struct {
	Name               string
	Role               string
	Level              string
	Relationship       string // user-facing form, e.g. "skip-level"
	StartDate          string
	NextMeetingAt      *time.Time
	MeetingCadenceDays *int
}

// PersonGroup is a named set of persons with the same relationship.
type PersonGroup struct {
	Relationship string // DB form, e.g. "skip_level"
	Persons      []*db.Person
}

// relationshipOrder defines the stable display order for person groups.
var relationshipOrder = []string{"report", "manager", "skip_level", "peer"}

// ParseCadence parses a cadence string ("weekly", "fortnightly", "monthly",
// or a positive integer day count) and returns the equivalent day count.
func ParseCadence(s string) (int, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "weekly":
		return 7, nil
	case "fortnightly":
		return 14, nil
	case "monthly":
		return 30, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("cadence must be weekly, fortnightly, monthly, or a positive integer: %q", s)
	}
	if n <= 0 {
		return 0, fmt.Errorf("cadence must be a positive integer, got %d", n)
	}
	return n, nil
}

// PersonService provides business operations on Person records.
type PersonService struct {
	repo db.PersonRepository
}

// NewPersonService creates a new PersonService backed by the given repository.
func NewPersonService(repo db.PersonRepository) *PersonService {
	return &PersonService{repo: repo}
}

// CreateSelf creates the "self" Person record for the current user.
// Returns an error if name is empty (after trimming) or if a self record
// already exists.
func (s *PersonService) CreateSelf(ctx context.Context, name string) (*db.Person, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}

	existing, err := s.repo.GetPersonByRelationship(ctx, "self")
	if err != nil {
		return nil, fmt.Errorf("check existing self: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("already initialized: self record exists")
	}

	now := time.Now().UTC()
	person := &db.Person{
		ID:           uuid.New().String(),
		Name:         name,
		Relationship: "self",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.InsertPerson(ctx, person); err != nil {
		return nil, fmt.Errorf("create self: %w", err)
	}

	return person, nil
}

// GetSelf returns the self Person record, or nil if none exists.
func (s *PersonService) GetSelf(ctx context.Context) (*db.Person, error) {
	p, err := s.repo.GetPersonByRelationship(ctx, "self")
	if err != nil {
		return nil, fmt.Errorf("get self: %w", err)
	}
	return p, nil
}

// CreatePerson creates a new non-self Person with the given input.
// Defaults: relationship="report", status="active".
// Returns an error if the relationship is "self" (use whet init instead),
// if the relationship is invalid, or if a manager already exists when
// relationship is "manager".
func (s *PersonService) CreatePerson(ctx context.Context, input CreatePersonInput) (*db.Person, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	if input.Relationship == "" {
		input.Relationship = "report"
	}

	if input.Relationship == "self" {
		return nil, fmt.Errorf("cannot create person with relationship 'self': use 'whet init' to set up your self record")
	}

	if !isValidRelationship(input.Relationship) {
		return nil, fmt.Errorf("invalid relationship %q: must be one of %s",
			input.Relationship, strings.Join(validRelationships, ", "))
	}

	dbRel := dbRelationship(input.Relationship)

	if dbRel == "manager" {
		existing, err := s.repo.GetPersonByRelationship(ctx, "manager")
		if err != nil {
			return nil, fmt.Errorf("check existing manager: %w", err)
		}
		if existing != nil {
			return nil, fmt.Errorf("a manager already exists (%s): only one manager is allowed", existing.Name)
		}
	}

	now := time.Now().UTC()
	person := &db.Person{
		ID:                 uuid.New().String(),
		Name:               input.Name,
		Role:               input.Role,
		Level:              input.Level,
		Relationship:       dbRel,
		StartDate:          input.StartDate,
		Status:             "active",
		NextMeetingAt:      input.NextMeetingAt,
		MeetingCadenceDays: input.MeetingCadenceDays,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.repo.InsertPerson(ctx, person); err != nil {
		return nil, fmt.Errorf("create person: %w", err)
	}

	return person, nil
}

// ListPersons returns all non-self persons grouped by relationship type in
// stable order. When includeInactive is false, only active persons appear.
func (s *PersonService) ListPersons(ctx context.Context, includeInactive bool) ([]PersonGroup, error) {
	persons, err := s.repo.ListPersons(ctx, includeInactive)
	if err != nil {
		return nil, fmt.Errorf("list persons: %w", err)
	}

	// Bucket persons by relationship.
	buckets := make(map[string][]*db.Person)
	for _, p := range persons {
		buckets[p.Relationship] = append(buckets[p.Relationship], p)
	}

	// Emit groups in stable order; only include non-empty groups.
	var groups []PersonGroup
	for _, rel := range relationshipOrder {
		if ps, ok := buckets[rel]; ok {
			groups = append(groups, PersonGroup{Relationship: rel, Persons: ps})
		}
	}

	return groups, nil
}

// isValidRelationship returns true if the user-facing relationship value is
// in the set of allowed values (excluding "self").
func isValidRelationship(r string) bool {
	for _, v := range validRelationships {
		if v == r {
			return true
		}
	}
	return false
}
