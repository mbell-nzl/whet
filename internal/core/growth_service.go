package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

// RecordAssessmentInput holds the user-supplied fields for recording a growth assessment.
type RecordAssessmentInput struct {
	PersonID    string
	DimensionID string
	Rating      int
	Note        string
	Date        time.Time // zero value means now
}

// AddDimensionInput holds the user-supplied fields for creating a growth dimension.
type AddDimensionInput struct {
	Name        string
	GroupName   string
	Description string
	ScaleMin    int
	ScaleMax    int
	SortOrder   int
	Labels      []LabelInput
}

// UpdateDimensionInput holds optional fields for updating a growth dimension.
// A nil pointer means "leave unchanged".
type UpdateDimensionInput struct {
	Name        *string
	GroupName   *string
	Description *string
	ScaleMin    *int
	ScaleMax    *int
	SortOrder   *int
	Labels      []LabelInput
}

// LabelInput is one level-label pair supplied by the user.
type LabelInput struct {
	Level int
	Label string
}

// GrowthService validates and manages the growth dimension catalog.
type GrowthService struct {
	repo db.GrowthRepository
}

// NewGrowthService returns a GrowthService backed by the given repository.
func NewGrowthService(repo db.GrowthRepository) *GrowthService {
	return &GrowthService{repo: repo}
}

// ListDimensions returns all growth dimensions ordered by sort_order, name.
func (s *GrowthService) ListDimensions(ctx context.Context) ([]*db.GrowthDimension, error) {
	dims, err := s.repo.ListDimensions(ctx)
	if err != nil {
		return nil, fmt.Errorf("list dimensions: %w", err)
	}
	return dims, nil
}

// AddDimension validates input and inserts a new growth dimension.
func (s *GrowthService) AddDimension(ctx context.Context, input AddDimensionInput) (*db.GrowthDimension, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, fmt.Errorf("name is required")
	}
	if err := validateScale(input.ScaleMin, input.ScaleMax); err != nil {
		return nil, err
	}
	labels, err := validateLabels(input.Labels, input.ScaleMin, input.ScaleMax)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	dim := &db.GrowthDimension{
		ID:          uuid.New().String(),
		Name:        name,
		GroupName:   strings.TrimSpace(input.GroupName),
		Description: strings.TrimSpace(input.Description),
		ScaleMin:    input.ScaleMin,
		ScaleMax:    input.ScaleMax,
		SortOrder:   input.SortOrder,
		CreatedAt:   now,
		Labels:      labels,
	}

	if err := s.repo.InsertDimension(ctx, dim); err != nil {
		return nil, fmt.Errorf("add dimension: %w", err)
	}
	return dim, nil
}

// UpdateDimension updates the fields supplied in input for the given dimension id.
func (s *GrowthService) UpdateDimension(
	ctx context.Context, id string, input UpdateDimensionInput,
) (*db.GrowthDimension, error) {
	id, err := s.resolveDimensionID(ctx, id)
	if err != nil {
		return nil, err
	}
	dim, err := s.repo.GetDimensionByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get dimension: %w", err)
	}
	if dim == nil {
		return nil, fmt.Errorf("dimension %q not found", id)
	}

	applyDimensionUpdates(dim, input)

	if err := validateScale(dim.ScaleMin, dim.ScaleMax); err != nil {
		return nil, err
	}
	if input.Labels != nil {
		labels, err := validateLabels(input.Labels, dim.ScaleMin, dim.ScaleMax)
		if err != nil {
			return nil, err
		}
		dim.Labels = labels
	}

	if err := s.repo.UpdateDimension(ctx, dim); err != nil {
		return nil, fmt.Errorf("update dimension: %w", err)
	}
	return dim, nil
}

// DeleteDimension removes a dimension if no assessments reference it.
func (s *GrowthService) DeleteDimension(ctx context.Context, id string) error {
	id, err := s.resolveDimensionID(ctx, id)
	if err != nil {
		return err
	}
	dim, err := s.repo.GetDimensionByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get dimension: %w", err)
	}
	if dim == nil {
		return fmt.Errorf("dimension %q not found", id)
	}
	if err := s.repo.DeleteDimension(ctx, id); err != nil {
		return fmt.Errorf("delete dimension: %w", err)
	}
	return nil
}

// RecordAssessment validates input and persists a new growth assessment.
func (s *GrowthService) RecordAssessment(
	ctx context.Context, input RecordAssessmentInput,
) (*db.GrowthAssessment, error) {
	resolvedID, err := s.resolveDimensionID(ctx, input.DimensionID)
	if err != nil {
		return nil, err
	}
	input.DimensionID = resolvedID

	dim, err := s.repo.GetDimensionByID(ctx, input.DimensionID)
	if err != nil {
		return nil, fmt.Errorf("get dimension: %w", err)
	}
	if dim == nil {
		return nil, fmt.Errorf("dimension %q not found", input.DimensionID)
	}
	if input.Rating < dim.ScaleMin || input.Rating > dim.ScaleMax {
		return nil, fmt.Errorf("rating %d is out of range [%d, %d] for dimension %q",
			input.Rating, dim.ScaleMin, dim.ScaleMax, dim.Name)
	}

	assessedAt := input.Date.UTC()
	if assessedAt.IsZero() {
		assessedAt = time.Now().UTC()
	}

	a := &db.GrowthAssessment{
		ID:          uuid.New().String(),
		PersonID:    input.PersonID,
		DimensionID: input.DimensionID,
		Rating:      input.Rating,
		Note:        strings.TrimSpace(input.Note),
		AssessedAt:  assessedAt,
	}
	if err := s.repo.RecordAssessment(ctx, a); err != nil {
		return nil, fmt.Errorf("record assessment: %w", err)
	}
	return a, nil
}

// GetGrowthProfile returns the growth profile (latest + history) for a person.
func (s *GrowthService) GetGrowthProfile(ctx context.Context, personID string) (*GrowthProfileView, error) {
	profile, err := s.repo.GetGrowthProfile(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("get growth profile: %w", err)
	}
	return growthProfileViewFromDB(profile), nil
}

// validateScale checks that scaleMin < scaleMax.
func validateScale(scaleMin, scaleMax int) error {
	if scaleMin >= scaleMax {
		return fmt.Errorf("scale_min (%d) must be less than scale_max (%d)", scaleMin, scaleMax)
	}
	return nil
}

// validateLabels converts LabelInput slice to DimensionLabel slice, checking range.
func validateLabels(labels []LabelInput, scaleMin, scaleMax int) ([]db.DimensionLabel, error) {
	result := make([]db.DimensionLabel, 0, len(labels))
	for _, l := range labels {
		if l.Level < scaleMin || l.Level > scaleMax {
			return nil, fmt.Errorf(
				"label level %d is out of range [%d, %d]", l.Level, scaleMin, scaleMax,
			)
		}
		result = append(result, db.DimensionLabel{Level: l.Level, Label: l.Label})
	}
	return result, nil
}

// applyDimensionUpdates applies non-nil update fields to the dimension.
func applyDimensionUpdates(dim *db.GrowthDimension, input UpdateDimensionInput) {
	if input.Name != nil {
		dim.Name = strings.TrimSpace(*input.Name)
	}
	if input.GroupName != nil {
		dim.GroupName = strings.TrimSpace(*input.GroupName)
	}
	if input.Description != nil {
		dim.Description = strings.TrimSpace(*input.Description)
	}
	if input.ScaleMin != nil {
		dim.ScaleMin = *input.ScaleMin
	}
	if input.ScaleMax != nil {
		dim.ScaleMax = *input.ScaleMax
	}
	if input.SortOrder != nil {
		dim.SortOrder = *input.SortOrder
	}
}

func (s *GrowthService) resolveDimensionID(ctx context.Context, id string) (string, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return "", fmt.Errorf("dimension id is required")
	}
	if len(trimmed) >= 36 {
		return trimmed, nil
	}
	resolvedID, err := s.repo.ResolveDimensionID(ctx, trimmed)
	if err != nil {
		return "", fmt.Errorf("get dimension: %w", err)
	}
	return resolvedID, nil
}
