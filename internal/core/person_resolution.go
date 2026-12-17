package core

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/mbell-nzl/whet/internal/db"
)

type personResolverRepo interface {
	GetPersonByRelationship(ctx context.Context, relationship string) (*db.Person, error)
	ListPersons(ctx context.Context, includeInactive bool) ([]*db.Person, error)
}

// PersonResolutionKind classifies resolver failures.
type PersonResolutionKind string

const (
	// PersonResolutionAmbiguous means multiple candidates matched.
	PersonResolutionAmbiguous PersonResolutionKind = "ambiguous"
	// PersonResolutionNotFound means no person matched the reference.
	PersonResolutionNotFound PersonResolutionKind = "not_found"
)

// PersonResolutionError carries structured resolution failure details.
type PersonResolutionError struct {
	Kind        PersonResolutionKind
	Query       string
	Candidates  []string
	Suggestions []string
}

func (e *PersonResolutionError) Error() string {
	switch e.Kind {
	case PersonResolutionAmbiguous:
		return fmt.Sprintf("ambiguous person reference %q", e.Query)
	case PersonResolutionNotFound:
		return fmt.Sprintf("person reference %q was not found", e.Query)
	default:
		return fmt.Sprintf("person reference %q could not be resolved", e.Query)
	}
}

// ResolvePerson resolves a person reference using the shared matching rules:
// self literal, exact case-insensitive name match, then unique prefix match.
func (s *PersonService) ResolvePerson(ctx context.Context, ref string) (*db.Person, error) {
	return resolvePerson(ctx, s.repo, ref)
}

func resolvePerson(ctx context.Context, repo personResolverRepo, ref string) (*db.Person, error) {
	query := normalizePersonRef(ref)
	if query == "" {
		return nil, fmt.Errorf("person reference is required")
	}

	candidates, err := loadResolvablePersons(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("load persons for resolution: %w", err)
	}
	if query == "self" {
		for _, person := range candidates {
			if person.Relationship == "self" {
				return person, nil
			}
		}
	}

	if person := findExactPersonMatch(candidates, query); person != nil {
		return person, nil
	}

	prefixMatches := findPrefixPersonMatches(candidates, query)
	if len(prefixMatches) == 1 {
		return prefixMatches[0], nil
	}
	if len(prefixMatches) > 1 {
		return nil, &PersonResolutionError{
			Kind:       PersonResolutionAmbiguous,
			Query:      strings.TrimSpace(ref),
			Candidates: personNames(prefixMatches),
		}
	}

	return nil, &PersonResolutionError{
		Kind:        PersonResolutionNotFound,
		Query:       strings.TrimSpace(ref),
		Suggestions: closestPersonNames(candidates, query),
	}
}

func loadResolvablePersons(ctx context.Context, repo personResolverRepo) ([]*db.Person, error) {
	self, err := repo.GetPersonByRelationship(ctx, "self")
	if err != nil {
		return nil, fmt.Errorf("get self for resolution: %w", err)
	}
	persons, err := repo.ListPersons(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("list persons for resolution: %w", err)
	}

	all := make([]*db.Person, 0, len(persons)+1)
	if self != nil {
		all = append(all, self)
	}
	all = append(all, persons...)
	slices.SortFunc(all, comparePersonNames)
	return all, nil
}

func findExactPersonMatch(persons []*db.Person, query string) *db.Person {
	for _, person := range persons {
		if normalizePersonRef(person.Name) == query {
			return person
		}
	}
	return nil
}

func findPrefixPersonMatches(persons []*db.Person, query string) []*db.Person {
	var matches []*db.Person
	for _, person := range persons {
		if matchesPersonPrefix(person.Name, query) {
			matches = append(matches, person)
		}
	}
	return matches
}

func matchesPersonPrefix(name, query string) bool {
	normalized := normalizePersonRef(name)
	if strings.HasPrefix(normalized, query) {
		return true
	}
	for _, token := range strings.Fields(normalized) {
		if strings.HasPrefix(token, query) {
			return true
		}
	}
	return false
}

func closestPersonNames(persons []*db.Person, query string) []string {
	type scoredName struct {
		name  string
		score int
	}

	var scored []scoredName
	for _, person := range persons {
		score := closestNameDistance(normalizePersonRef(person.Name), query)
		if score <= suggestionThreshold(query) {
			scored = append(scored, scoredName{name: person.Name, score: score})
		}
	}
	slices.SortFunc(scored, func(a, b scoredName) int {
		if a.score != b.score {
			return a.score - b.score
		}
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})

	if len(scored) > 3 {
		scored = scored[:3]
	}
	names := make([]string, 0, len(scored))
	for _, item := range scored {
		names = append(names, item.name)
	}
	return names
}

func closestNameDistance(name, query string) int {
	best := levenshteinDistance(name, query)
	for _, token := range strings.Fields(name) {
		dist := levenshteinDistance(token, query)
		if dist < best {
			best = dist
		}
	}
	return best
}

func suggestionThreshold(query string) int {
	if len(query) <= 4 {
		return 2
	}
	return 3
}

func personNames(persons []*db.Person) []string {
	names := make([]string, 0, len(persons))
	for _, person := range persons {
		names = append(names, person.Name)
	}
	return names
}

func comparePersonNames(a, b *db.Person) int {
	return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
}

func normalizePersonRef(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(s))), " ")
}

func levenshteinDistance(a, b string) int {
	if a == b {
		return 0
	}
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	prev := make([]int, len(b)+1)
	curr := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			curr[j] = min3(
				curr[j-1]+1,
				prev[j]+1,
				prev[j-1]+cost,
			)
		}
		prev, curr = curr, prev
	}

	return prev[len(b)]
}

func min3(a, b, c int) int {
	if a < b && a < c {
		return a
	}
	if b < c {
		return b
	}
	return c
}
