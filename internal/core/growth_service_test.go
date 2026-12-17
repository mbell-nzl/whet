package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newGrowthService(t *testing.T) (*core.GrowthService, db.GrowthRepository) {
	t.Helper()
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	return core.NewGrowthService(repo), repo
}

func TestGrowthService_ListDimensions_ReturnsSeeded(t *testing.T) {
	svc, _ := newGrowthService(t)
	dims, err := svc.ListDimensions(context.Background())
	require.NoError(t, err)
	assert.Len(t, dims, 5)
}

func TestGrowthService_AddDimension_Valid(t *testing.T) {
	svc, _ := newGrowthService(t)

	dim, err := svc.AddDimension(context.Background(), core.AddDimensionInput{
		Name:      "Custom Skill",
		GroupName: "Technical Skills",
		ScaleMin:  1,
		ScaleMax:  5,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, dim.ID)
	assert.Equal(t, "Custom Skill", dim.Name)
	assert.Equal(t, "Technical Skills", dim.GroupName)
	assert.Equal(t, 1, dim.ScaleMin)
	assert.Equal(t, 5, dim.ScaleMax)
}

func TestGrowthService_AddDimension_InvalidScale(t *testing.T) {
	svc, _ := newGrowthService(t)

	tests := []struct {
		name     string
		scaleMin int
		scaleMax int
	}{
		{"min equals max", 3, 3},
		{"min greater than max", 5, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.AddDimension(context.Background(), core.AddDimensionInput{
				Name:     "Bad Dimension",
				ScaleMin: tc.scaleMin,
				ScaleMax: tc.scaleMax,
			})
			require.Error(t, err)
			assert.Contains(t, err.Error(), "scale")
		})
	}
}

func TestGrowthService_AddDimension_LabelOutOfRange(t *testing.T) {
	svc, _ := newGrowthService(t)

	_, err := svc.AddDimension(context.Background(), core.AddDimensionInput{
		Name:     "Bad Labels Dim",
		ScaleMin: 1,
		ScaleMax: 3,
		Labels:   []core.LabelInput{{Level: 5, Label: "Way too high"}},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "label")
}

func TestGrowthService_AddDimension_NameRequired(t *testing.T) {
	svc, _ := newGrowthService(t)
	_, err := svc.AddDimension(context.Background(), core.AddDimensionInput{
		ScaleMin: 1,
		ScaleMax: 5,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name")
}

func TestGrowthService_UpdateDimension_Valid(t *testing.T) {
	svc, repo := newGrowthService(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)
	dimID := dims[0].ID

	updated, err := svc.UpdateDimension(ctx, dimID, core.UpdateDimensionInput{
		Name:      stringPtr("Updated Name"),
		GroupName: stringPtr("New Group"),
		ScaleMin:  intPtr(1),
		ScaleMax:  intPtr(4),
		Labels: []core.LabelInput{
			{Level: 1, Label: "Level One"},
			{Level: 4, Label: "Level Four"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", updated.Name)
	assert.Equal(t, "New Group", updated.GroupName)
	assert.Equal(t, 4, updated.ScaleMax)
	assert.Len(t, updated.Labels, 2)
}

func TestGrowthService_UpdateDimension_NotFound(t *testing.T) {
	svc, _ := newGrowthService(t)
	_, err := svc.UpdateDimension(context.Background(), "no-such-id", core.UpdateDimensionInput{
		Name: stringPtr("Name"),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestGrowthService_UpdateDimension_InvalidScale(t *testing.T) {
	svc, repo := newGrowthService(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)

	_, err = svc.UpdateDimension(ctx, dims[0].ID, core.UpdateDimensionInput{
		ScaleMin: intPtr(5),
		ScaleMax: intPtr(1),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "scale")
}

func TestGrowthService_UpdateDimension_LabelOutOfRange(t *testing.T) {
	svc, repo := newGrowthService(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)

	_, err = svc.UpdateDimension(ctx, dims[0].ID, core.UpdateDimensionInput{
		ScaleMin: intPtr(1),
		ScaleMax: intPtr(3),
		Labels:   []core.LabelInput{{Level: 10, Label: "Too high"}},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "label")
}

func TestGrowthService_DeleteDimension_Unused(t *testing.T) {
	svc, repo := newGrowthService(t)
	ctx := context.Background()

	// Add a fresh dimension with no assessments
	dim, err := svc.AddDimension(ctx, core.AddDimensionInput{
		Name: "Delete Me", ScaleMin: 1, ScaleMax: 5,
	})
	require.NoError(t, err)

	require.NoError(t, svc.DeleteDimension(ctx, dim.ID))

	got, err := repo.GetDimensionByID(ctx, dim.ID)
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestGrowthService_DeleteDimension_WithAssessments_Rejected(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	personRepo := db.NewPersonRepository(conn)
	svc := core.NewGrowthService(repo)
	ctx := context.Background()

	personTime := nowUTC()
	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-gs-1",
		Name:         "Test",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    personTime,
		UpdatedAt:    personTime,
	}))

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)

	dimID := dims[0].ID
	require.NoError(t, repo.InsertAssessmentForTest(ctx, "assess-gs-1", "person-gs-1", dimID, 3))

	err = svc.DeleteDimension(ctx, dimID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "assessments")
}

func TestGrowthService_UpdateDimension_SeededDimension(t *testing.T) {
	svc, repo := newGrowthService(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)

	// Find the seeded "Technical Depth" dimension
	var techDim *db.GrowthDimension
	for _, d := range dims {
		if d.Name == "Technical Depth" {
			techDim = d
			break
		}
	}
	require.NotNil(t, techDim, "seeded 'Technical Depth' dimension not found")

	updated, err := svc.UpdateDimension(ctx, techDim.ID, core.UpdateDimensionInput{
		Name:        stringPtr("Technical Depth (revised)"),
		Description: stringPtr("Updated description"),
	})
	require.NoError(t, err)
	assert.Equal(t, "Technical Depth (revised)", updated.Name)
	assert.Equal(t, "Updated description", updated.Description)
}

func TestGrowthService_UpdateDimension_ResolvesShortID(t *testing.T) {
	svc, repo := newGrowthService(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)
	dimID := dims[0].ID
	shortID := dimID[:8]

	updated, err := svc.UpdateDimension(ctx, shortID, core.UpdateDimensionInput{
		Name: stringPtr("Updated by short id"),
	})
	require.NoError(t, err)
	assert.Equal(t, dimID, updated.ID)
	assert.Equal(t, "Updated by short id", updated.Name)
}

func TestGrowthService_DeleteDimension_ResolvesShortID(t *testing.T) {
	svc, _ := newGrowthService(t)
	ctx := context.Background()

	dim, err := svc.AddDimension(ctx, core.AddDimensionInput{
		Name: "Delete Me By Prefix", ScaleMin: 1, ScaleMax: 5,
	})
	require.NoError(t, err)

	require.NoError(t, svc.DeleteDimension(ctx, dim.ID[:8]))
}

func TestGrowthService_RecordAssessment_ResolvesShortDimensionID(t *testing.T) {
	svc, repo, person := newGrowthServiceWithPerson(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)
	dim := dims[0]

	result, err := svc.RecordAssessment(ctx, core.RecordAssessmentInput{
		PersonID:    person.ID,
		DimensionID: dim.ID[:8],
		Rating:      3,
	})
	require.NoError(t, err)
	assert.Equal(t, dim.ID, result.DimensionID)
}

func nowUTC() time.Time { return time.Now().UTC() }

func newGrowthServiceWithPerson(t *testing.T) (*core.GrowthService, db.GrowthRepository, *db.Person) {
	t.Helper()
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	personRepo := db.NewPersonRepository(conn)
	svc := core.NewGrowthService(repo)
	ctx := context.Background()

	now := nowUTC()
	person := &db.Person{
		ID:           "person-cs-1",
		Name:         "Growth Tester",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	require.NoError(t, personRepo.InsertPerson(ctx, person))
	return svc, repo, person
}

func TestGrowthService_RecordAssessment_Valid(t *testing.T) {
	svc, repo, person := newGrowthServiceWithPerson(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)
	dim := dims[0]

	result, err := svc.RecordAssessment(ctx, core.RecordAssessmentInput{
		PersonID:    person.ID,
		DimensionID: dim.ID,
		Rating:      3,
		Note:        "Making progress",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.NotEmpty(t, result.ID)
	assert.Equal(t, 3, result.Rating)
	assert.Equal(t, "Making progress", result.Note)
	assert.Equal(t, dim.ID, result.DimensionID)
}

func TestGrowthService_RecordAssessment_RatingOutOfRange(t *testing.T) {
	svc, repo, person := newGrowthServiceWithPerson(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)
	dim := dims[0] // scale 1..5

	tests := []struct {
		name   string
		rating int
	}{
		{"below min", 0},
		{"above max", 6},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.RecordAssessment(ctx, core.RecordAssessmentInput{
				PersonID:    person.ID,
				DimensionID: dim.ID,
				Rating:      tc.rating,
			})
			require.Error(t, err)
			assert.Contains(t, err.Error(), "rating")
		})
	}
}

func TestGrowthService_RecordAssessment_DimensionNotFound(t *testing.T) {
	svc, _, person := newGrowthServiceWithPerson(t)
	ctx := context.Background()

	_, err := svc.RecordAssessment(ctx, core.RecordAssessmentInput{
		PersonID:    person.ID,
		DimensionID: "no-such-dimension",
		Rating:      3,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "dimension")
}

func TestGrowthService_GetGrowthProfile_LatestAndHistory(t *testing.T) {
	svc, repo, person := newGrowthServiceWithPerson(t)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)
	dim := dims[0]

	now := nowUTC()
	// Record two assessments for the same dimension
	_, err = svc.RecordAssessment(ctx, core.RecordAssessmentInput{
		PersonID:    person.ID,
		DimensionID: dim.ID,
		Rating:      2,
		Date:        now.Add(-48 * time.Hour),
	})
	require.NoError(t, err)
	_, err = svc.RecordAssessment(ctx, core.RecordAssessmentInput{
		PersonID:    person.ID,
		DimensionID: dim.ID,
		Rating:      4,
		Note:        "Much better",
		Date:        now,
	})
	require.NoError(t, err)

	profile, err := svc.GetGrowthProfile(ctx, person.ID)
	require.NoError(t, err)
	require.NotNil(t, profile)

	// Latest should have 1 entry (rating=4, most recent)
	require.Len(t, profile.Latest, 1)
	assert.Equal(t, 4, profile.Latest[0].Rating)
	assert.Equal(t, "Much better", profile.Latest[0].Note)

	// History should have 1 entry (rating=2, older)
	require.Len(t, profile.History, 1)
	assert.Equal(t, dim.ID, profile.History[0].DimensionID)
	require.Len(t, profile.History[0].Assessments, 1)
	assert.Equal(t, 2, profile.History[0].Assessments[0].Rating)
}

func TestGrowthService_GetGrowthProfile_Empty(t *testing.T) {
	svc, _, person := newGrowthServiceWithPerson(t)
	ctx := context.Background()

	profile, err := svc.GetGrowthProfile(ctx, person.ID)
	require.NoError(t, err)
	require.NotNil(t, profile)
	assert.Empty(t, profile.Latest)
	assert.Empty(t, profile.History)
}
