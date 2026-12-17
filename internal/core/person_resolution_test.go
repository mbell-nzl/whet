package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersonService_ResolvePerson(t *testing.T) {
	tests := []struct {
		name            string
		seed            func(t *testing.T, svc *core.PersonService)
		ref             string
		wantName        string
		wantErrKind     core.PersonResolutionKind
		wantCandidates  []string
		wantSuggestions []string
	}{
		{
			name: "self literal resolves self record first",
			seed: func(t *testing.T, svc *core.PersonService) {
				t.Helper()
				_, err := svc.CreateSelf(context.Background(), "Taylor Lead")
				require.NoError(t, err)
				_, err = svc.CreatePerson(context.Background(), core.CreatePersonInput{
					Name: "Self Starter",
				})
				require.NoError(t, err)
			},
			ref:      "self",
			wantName: "Taylor Lead",
		},
		{
			name: "exact case-insensitive match wins before prefix matching",
			seed: func(t *testing.T, svc *core.PersonService) {
				t.Helper()
				_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Alex"})
				require.NoError(t, err)
				_, err = svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Alex Carter"})
				require.NoError(t, err)
			},
			ref:      "aLeX",
			wantName: "Alex",
		},
		{
			name: "unique partial match resolves successfully",
			seed: func(t *testing.T, svc *core.PersonService) {
				t.Helper()
				_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Priya Sharma"})
				require.NoError(t, err)
				_, err = svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Alex Chen"})
				require.NoError(t, err)
			},
			ref:      "pri",
			wantName: "Priya Sharma",
		},
		{
			name: "ambiguous partial match returns candidates",
			seed: func(t *testing.T, svc *core.PersonService) {
				t.Helper()
				_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Alex Chen"})
				require.NoError(t, err)
				_, err = svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Alex Carter"})
				require.NoError(t, err)
			},
			ref:            "alex c",
			wantErrKind:    core.PersonResolutionAmbiguous,
			wantCandidates: []string{"Alex Carter", "Alex Chen"},
		},
		{
			name: "missing match returns suggestions when close names exist",
			seed: func(t *testing.T, svc *core.PersonService) {
				t.Helper()
				_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Alice Johnson"})
				require.NoError(t, err)
				_, err = svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Alicia James"})
				require.NoError(t, err)
			},
			ref:             "Alixe",
			wantErrKind:     core.PersonResolutionNotFound,
			wantSuggestions: []string{"Alice Johnson", "Alicia James"},
		},
		{
			name: "missing match without close names advises creation",
			seed: func(t *testing.T, svc *core.PersonService) {
				t.Helper()
				_, err := svc.CreatePerson(context.Background(), core.CreatePersonInput{Name: "Priya Sharma"})
				require.NoError(t, err)
			},
			ref:         "Zelda",
			wantErrKind: core.PersonResolutionNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := newPersonService(t)
			if tc.seed != nil {
				tc.seed(t, svc)
			}

			person, err := svc.ResolvePerson(context.Background(), tc.ref)
			if tc.wantErrKind == "" {
				require.NoError(t, err)
				require.NotNil(t, person)
				assert.Equal(t, tc.wantName, person.Name)
				return
			}

			require.Error(t, err)
			assert.Nil(t, person)

			var resolutionErr *core.PersonResolutionError
			require.True(t, errors.As(err, &resolutionErr))
			assert.Equal(t, tc.wantErrKind, resolutionErr.Kind)
			assert.Equal(t, tc.wantCandidates, resolutionErr.Candidates)
			assert.ElementsMatch(t, tc.wantSuggestions, resolutionErr.Suggestions)
		})
	}
}
