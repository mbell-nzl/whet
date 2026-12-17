package core

import (
	"fmt"
	"strings"

	"github.com/mbell-nzl/whet/internal/db"
)

func validateImportData(data *FullExportData) error {
	if data.Version == 0 {
		return fmt.Errorf("missing import version")
	}
	if data.Version != 1 {
		return fmt.Errorf("unsupported import version %d", data.Version)
	}
	return validateRequiredRows(
		func() error {
			return requireRows("persons", data.Persons, func(i int, row *db.PersonExportRow) error {
				return requireFields("persons", i, row.ID, row.Name, row.Relationship, row.Status)
			})
		},
		func() error {
			return requireRows("notes", data.Notes, func(i int, row *db.NoteExportRow) error {
				return requireFields("notes", i, row.ID, row.Content, row.Visibility)
			})
		},
		func() error {
			return requireRows("goals", data.Goals, func(i int, row *db.GoalExportRow) error {
				return requireFields("goals", i, row.ID, row.PersonID, row.Title, row.Status)
			})
		},
		func() error {
			return requireRows("action_items", data.ActionItems, func(i int, row *db.ActionItemExportRow) error {
				return requireFields("action_items", i, row.ID, row.PersonID, row.Description, row.OwnerKind, row.Status)
			})
		},
		func() error {
			return requireRows("initiatives", data.Initiatives, func(i int, row *db.InitiativeExportRow) error {
				return requireFields("initiatives", i, row.ID, row.Title, row.Status)
			})
		},
		func() error {
			return requireRows("meeting_records", data.MeetingRecords, func(i int, row *fullMeetingRecordExportRow) error {
				return requireFields("meeting_records", i, row.ID, row.PersonID, row.TemplateName, row.MeetingDate)
			})
		},
		func() error {
			return requireRows("growth_assessments", data.GrowthAssessments, func(
				i int,
				row *db.GrowthAssessmentExportRow,
			) error {
				return requireFields("growth_assessments", i, row.ID, row.PersonID, row.DimensionID)
			})
		},
		func() error {
			return requireRows("onboarding_plans", data.OnboardingPlans, func(i int, row *db.OnboardingPlanExportRow) error {
				return requireFields("onboarding_plans", i, row.ID, row.PersonID, row.Status)
			})
		},
	)
}

func validateRequiredRows(checks ...func() error) error {
	for _, check := range checks {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func requireRows[T any](name string, rows []*T, fn func(int, *T) error) error {
	for i, row := range rows {
		if row == nil {
			return fmt.Errorf("%s[%d]: missing row", name, i)
		}
		if err := fn(i, row); err != nil {
			return err
		}
	}
	return nil
}

func requireFields(name string, index int, values ...string) error {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s[%d]: missing required field", name, index)
		}
	}
	return nil
}
