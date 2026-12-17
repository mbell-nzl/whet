package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// insertTestPersonForGrowth is a helper that inserts a minimal person row.
func insertTestPersonForGrowth(t *testing.T, repo db.PersonRepository, personID, name string) {
	t.Helper()
	now := time.Now().UTC()
	require.NoError(t, repo.InsertPerson(context.Background(), &db.Person{
		ID:           personID,
		Name:         name,
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
}

func TestGrowthRepo_RecordAssessment(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	insertTestPersonForGrowth(t, db.NewPersonRepository(conn), "person-ra-1", "Test Person")

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)
	dim := dims[0]

	now := time.Now().UTC()
	assessment := &db.GrowthAssessment{
		ID:          "assess-ra-1",
		PersonID:    "person-ra-1",
		DimensionID: dim.ID,
		Rating:      3,
		Note:        "Good progress",
		AssessedAt:  now,
	}
	require.NoError(t, repo.RecordAssessment(ctx, assessment))

	// Verify via ListAssessmentsForPerson
	assessments, err := repo.ListAssessmentsForPerson(ctx, "person-ra-1")
	require.NoError(t, err)
	require.Len(t, assessments, 1)
	assert.Equal(t, "assess-ra-1", assessments[0].ID)
	assert.Equal(t, 3, assessments[0].Rating)
	assert.Equal(t, "Good progress", assessments[0].Note)
	assert.Equal(t, dim.ID, assessments[0].DimensionID)
}

func TestGrowthRepo_ListAssessmentsForPerson_MultipleAssessments(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	insertTestPersonForGrowth(t, db.NewPersonRepository(conn), "person-la-1", "Test Person 3")

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.Len(t, dims, 5)

	dim1 := dims[0]
	dim2 := dims[1]

	now := time.Now().UTC()
	assessments := []*db.GrowthAssessment{
		{ID: "assess-la-1", PersonID: "person-la-1", DimensionID: dim1.ID, Rating: 2, AssessedAt: now.Add(-48 * time.Hour)},
		{ID: "assess-la-2", PersonID: "person-la-1", DimensionID: dim1.ID, Rating: 4, AssessedAt: now.Add(-24 * time.Hour)},
		{ID: "assess-la-3", PersonID: "person-la-1", DimensionID: dim2.ID, Rating: 3, AssessedAt: now},
	}
	for _, a := range assessments {
		require.NoError(t, repo.RecordAssessment(ctx, a))
	}

	got, err := repo.ListAssessmentsForPerson(ctx, "person-la-1")
	require.NoError(t, err)
	assert.Len(t, got, 3)
	// Should be ordered by assessed_at DESC
	assert.Equal(t, "assess-la-3", got[0].ID)
	assert.Equal(t, "assess-la-2", got[1].ID)
	assert.Equal(t, "assess-la-1", got[2].ID)
}

func TestGrowthRepo_GetGrowthProfile(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	insertTestPersonForGrowth(t, db.NewPersonRepository(conn), "person-gp-1", "Test Person 4")

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.Len(t, dims, 5)

	dim1 := dims[0]
	now := time.Now().UTC()

	// Two assessments for dim1 at different times
	require.NoError(t, repo.RecordAssessment(ctx, &db.GrowthAssessment{
		ID: "assess-gp-1", PersonID: "person-gp-1", DimensionID: dim1.ID,
		Rating: 2, AssessedAt: now.Add(-48 * time.Hour),
	}))
	require.NoError(t, repo.RecordAssessment(ctx, &db.GrowthAssessment{
		ID: "assess-gp-2", PersonID: "person-gp-1", DimensionID: dim1.ID,
		Rating: 4, Note: "Much improved", AssessedAt: now,
	}))

	profile, err := repo.GetGrowthProfile(ctx, "person-gp-1")
	require.NoError(t, err)
	require.NotNil(t, profile)

	// Latest for dim1 is assess-gp-2 (rating=4)
	require.Len(t, profile.Latest, 1)
	assert.Equal(t, "assess-gp-2", profile.Latest[0].ID)
	assert.Equal(t, 4, profile.Latest[0].Rating)
	assert.Equal(t, "Much improved", profile.Latest[0].Note)

	// History for dim1 has assess-gp-1 (rating=2, the earlier one)
	require.Len(t, profile.History, 1)
	assert.Equal(t, dim1.ID, profile.History[0].DimensionID)
	assert.Len(t, profile.History[0].Assessments, 1)
	assert.Equal(t, "assess-gp-1", profile.History[0].Assessments[0].ID)
}

func TestGrowthRepo_InsertAndListDimensions(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	assert.Len(t, dims, 5, "expected 5 seeded dimensions")

	// Verify first dim has labels
	assert.NotEmpty(t, dims[0].Labels)
}

func TestGrowthRepo_InsertDimension(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	dim := &db.GrowthDimension{
		ID:        "test-uuid-1",
		Name:      "Custom Dimension Alpha",
		GroupName: "Custom Group",
		ScaleMin:  1,
		ScaleMax:  5,
		SortOrder: 100,
		Labels: []db.DimensionLabel{
			{Level: 1, Label: "Developing"},
			{Level: 5, Label: "Leading"},
		},
	}
	require.NoError(t, repo.InsertDimension(ctx, dim))

	got, err := repo.GetDimensionByID(ctx, "test-uuid-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Custom Dimension Alpha", got.Name)
	assert.Equal(t, "Custom Group", got.GroupName)
	assert.Equal(t, 1, got.ScaleMin)
	assert.Equal(t, 5, got.ScaleMax)
	assert.Len(t, got.Labels, 2)
}

func TestGrowthRepo_GetDimensionByID(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	dim := &db.GrowthDimension{
		ID:        "test-uuid-2",
		Name:      "Custom Dimension Beta",
		ScaleMin:  1,
		ScaleMax:  4,
		SortOrder: 101,
	}
	require.NoError(t, repo.InsertDimension(ctx, dim))

	got, err := repo.GetDimensionByID(ctx, "test-uuid-2")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Custom Dimension Beta", got.Name)

	// Non-existent returns nil
	missing, err := repo.GetDimensionByID(ctx, "no-such-id")
	require.NoError(t, err)
	assert.Nil(t, missing)
}

func TestGrowthRepo_UpdateDimension(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	dim := &db.GrowthDimension{
		ID:        "test-uuid-3",
		Name:      "Custom Dimension Gamma",
		ScaleMin:  1,
		ScaleMax:  5,
		SortOrder: 102,
		Labels: []db.DimensionLabel{
			{Level: 1, Label: "Beginner"},
		},
	}
	require.NoError(t, repo.InsertDimension(ctx, dim))

	dim.Name = "Collaboration Updated"
	dim.GroupName = "Teamwork"
	dim.ScaleMin = 1
	dim.ScaleMax = 3
	dim.Labels = []db.DimensionLabel{
		{Level: 1, Label: "Novice"},
		{Level: 3, Label: "Expert"},
	}
	require.NoError(t, repo.UpdateDimension(ctx, dim))

	got, err := repo.GetDimensionByID(ctx, "test-uuid-3")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Collaboration Updated", got.Name)
	assert.Equal(t, "Teamwork", got.GroupName)
	assert.Equal(t, 3, got.ScaleMax)
	assert.Len(t, got.Labels, 2)
	assert.Equal(t, "Novice", got.Labels[0].Label)
}

func TestGrowthRepo_DeleteDimension(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	dim := &db.GrowthDimension{
		ID:        "test-uuid-4",
		Name:      "Custom Dimension Delta",
		ScaleMin:  1,
		ScaleMax:  5,
		SortOrder: 103,
	}
	require.NoError(t, repo.InsertDimension(ctx, dim))

	require.NoError(t, repo.DeleteDimension(ctx, "test-uuid-4"))

	got, err := repo.GetDimensionByID(ctx, "test-uuid-4")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestGrowthRepo_DeleteDimension_WithAssessments_Fails(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	// Insert a person and an assessment linked to a seeded dimension
	personRepo := db.NewPersonRepository(conn)
	now := time.Now().UTC()
	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-1",
		Name:         "Test Person",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)

	dimID := dims[0].ID
	require.NoError(t, repo.InsertAssessmentForTest(ctx, "assess-1", "person-1", dimID, 3))

	err = repo.DeleteDimension(ctx, dimID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "assessments exist")
}

func TestGrowthRepo_HasAssessments(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	personRepo := db.NewPersonRepository(conn)
	now := time.Now().UTC()
	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-2",
		Name:         "Test Person 2",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)

	dimID := dims[0].ID

	hasA, err := repo.HasAssessments(ctx, dimID)
	require.NoError(t, err)
	assert.False(t, hasA)

	require.NoError(t, repo.InsertAssessmentForTest(ctx, "assess-2", "person-2", dimID, 4))

	hasA, err = repo.HasAssessments(ctx, dimID)
	require.NoError(t, err)
	assert.True(t, hasA)
}

func TestGrowthRepo_ResolveDimensionID(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NoError(t, db.Seed(conn))
	repo := db.NewGrowthRepository(conn)
	ctx := context.Background()

	dims, err := repo.ListDimensions(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, dims)

	resolved, err := repo.ResolveDimensionID(ctx, dims[0].ID[:8])
	require.NoError(t, err)
	assert.Equal(t, dims[0].ID, resolved)
}
