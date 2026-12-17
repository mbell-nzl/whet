package core

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEffectiveNow(t *testing.T) {
	localNow := time.Date(2026, 4, 27, 0, 5, 0, 0, time.Local)
	auckland := mustLoadClockLocation(t, "Pacific/Auckland")
	aucklandNow := time.Date(2026, 4, 27, 0, 5, 0, 0, auckland)

	tests := []struct {
		name string
		now  time.Time
		want func(t *testing.T, got time.Time)
	}{
		{
			name: "zero uses time local",
			want: func(t *testing.T, got time.Time) {
				t.Helper()
				assert.False(t, got.IsZero())
				assert.Same(t, time.Local, got.Location())
			},
		},
		{
			name: "non-zero local value is returned unchanged",
			now:  localNow,
			want: func(t *testing.T, got time.Time) {
				t.Helper()
				assert.Equal(t, localNow, got)
				assert.Same(t, localNow.Location(), got.Location())
			},
		},
		{
			name: "non-zero named-location value is returned unchanged",
			now:  aucklandNow,
			want: func(t *testing.T, got time.Time) {
				t.Helper()
				assert.Equal(t, aucklandNow, got)
				assert.Same(t, aucklandNow.Location(), got.Location())
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.want(t, effectiveNow(tc.now))
		})
	}
}

func TestStartOfDayUsesValueLocation(t *testing.T) {
	auckland := mustLoadClockLocation(t, "Pacific/Auckland")
	newYork := mustLoadClockLocation(t, "America/New_York")
	kolkata := mustLoadClockLocation(t, "Asia/Kolkata")

	tests := []struct {
		name string
		loc  *time.Location
		now  time.Time
	}{
		{
			name: "UTC",
			loc:  time.UTC,
			now:  time.Date(2026, 4, 27, 13, 45, 0, 0, time.UTC),
		},
		{
			name: "NZST",
			loc:  auckland,
			now:  time.Date(2026, 7, 12, 15, 30, 0, 0, auckland),
		},
		{
			name: "EST",
			loc:  newYork,
			now:  time.Date(2026, 1, 9, 23, 10, 0, 0, newYork),
		},
		{
			name: "IST",
			loc:  kolkata,
			now:  time.Date(2026, 4, 27, 8, 20, 0, 0, kolkata),
		},
		{
			name: "NZST 12:05 AM regression",
			loc:  auckland,
			now:  time.Date(2026, 7, 12, 0, 5, 0, 0, auckland),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := startOfDay(tc.now)

			assert.Equal(t, time.Date(tc.now.Year(), tc.now.Month(), tc.now.Day(), 0, 0, 0, 0, tc.loc), got)
			assert.Same(t, tc.loc, got.Location())
		})
	}
}

func mustLoadClockLocation(t *testing.T, name string) *time.Location {
	t.Helper()

	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}
