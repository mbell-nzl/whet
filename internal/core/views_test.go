package core

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestViewDTOs_DoNotExposeDBTypes(t *testing.T) {
	types := []any{
		(*ActionEntry)(nil),
		(*ActionView)(nil),
		(*BirthdayView)(nil),
		(*GoalEntry)(nil),
		(*GoalView)(nil),
		(*GrowthAssessmentView)(nil),
		(*GrowthDimensionHistoryView)(nil),
		(*GrowthProfileView)(nil),
		(*InitiativeRecordView)(nil),
		(*InitiativeView)(nil),
		(*MeetingHistoryEntry)(nil),
		(*MeetingSectionView)(nil),
		(*MeetingView)(nil),
		(*NoteView)(nil),
		(*OnboardingMilestoneView)(nil),
		(*OnboardingProgressView)(nil),
		(*PersonProfileView)(nil),
		(*PersonView)(nil),
		(*PersonalContextGroup)(nil),
		(*PersonalContextProfile)(nil),
		(*PrepMeetingSummary)(nil),
		(*PrepNoteGap)(nil),
		(*PrepOnboardingSummary)(nil),
		(*PrepView)(nil),
		(*StatusPersonSummary)(nil),
		(*StatusRelationshipGroup)(nil),
		(*StatusSelfSummary)(nil),
		(*StatusUrgencyGroup)(nil),
		(*StatusView)(nil),
	}

	for _, sample := range types {
		t.Run(reflect.TypeOf(sample).Elem().Name(), func(t *testing.T) {
			assertNoDBTypes(t, reflect.TypeOf(sample).Elem(), map[reflect.Type]bool{})
		})
	}
}

func TestViewDTOs_HaveJSONTags(t *testing.T) {
	types := []any{
		(*GrowthProfileView)(nil),
		(*OnboardingProgressView)(nil),
		(*PersonProfileView)(nil),
		(*InitiativeView)(nil),
		(*MeetingView)(nil),
		(*NoteView)(nil),
		(*PrepView)(nil),
		(*StatusView)(nil),
	}

	for _, sample := range types {
		typ := reflect.TypeOf(sample).Elem()
		t.Run(typ.Name(), func(t *testing.T) {
			for i := 0; i < typ.NumField(); i++ {
				field := typ.Field(i)
				if field.PkgPath != "" {
					continue
				}
				tag := field.Tag.Get("json")
				require.NotEmpty(t, tag, "missing json tag for %s.%s", typ.Name(), field.Name)
				name := strings.Split(tag, ",")[0]
				require.Equal(t, strings.ToLower(name), name, "json tag must be lowercase for %s.%s", typ.Name(), field.Name)
			}
		})
	}
}

func assertNoDBTypes(t *testing.T, typ reflect.Type, seen map[reflect.Type]bool) {
	t.Helper()
	if typ == nil {
		return
	}
	if seen[typ] {
		return
	}
	seen[typ] = true

	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
		if typ == nil {
			return
		}
		if seen[typ] {
			return
		}
		seen[typ] = true
	}

	require.NotContains(t, typ.PkgPath(), "/internal/db", "type %s leaks db package", typ)

	switch typ.Kind() {
	case reflect.Struct:
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			if field.PkgPath != "" {
				continue
			}
			assertNoDBTypes(t, field.Type, seen)
		}
	case reflect.Slice, reflect.Array, reflect.Pointer:
		assertNoDBTypes(t, typ.Elem(), seen)
	case reflect.Map:
		assertNoDBTypes(t, typ.Key(), seen)
		assertNoDBTypes(t, typ.Elem(), seen)
	}
}
