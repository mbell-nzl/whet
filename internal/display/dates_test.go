package display

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRendererFormatDate(t *testing.T) {
	t.Parallel()

	renderer := Renderer{DateFormat: "02 Jan 2006"}
	value := time.Date(2026, time.March, 26, 15, 4, 5, 0, time.UTC)

	assert.Equal(t, "26 Mar 2026", renderer.FormatDate(value))
}

func TestRendererRelativeDate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 26, 23, 30, 0, 0, time.UTC)
	renderer := Renderer{DateFormat: "Mon 02 Jan 2006"}

	testCases := []struct {
		name  string
		value time.Time
		want  string
	}{
		{
			name:  "today",
			value: time.Date(2026, time.March, 26, 1, 0, 0, 0, time.UTC),
			want:  "today",
		},
		{
			name:  "tomorrow by calendar day",
			value: time.Date(2026, time.March, 27, 0, 15, 0, 0, time.UTC),
			want:  "tomorrow",
		},
		{
			name:  "yesterday by calendar day",
			value: time.Date(2026, time.March, 25, 23, 45, 0, 0, time.UTC),
			want:  "yesterday",
		},
		{
			name:  "future within threshold",
			value: time.Date(2026, time.March, 28, 12, 0, 0, 0, time.UTC),
			want:  "in 2 days",
		},
		{
			name:  "past within threshold",
			value: time.Date(2026, time.March, 23, 12, 0, 0, 0, time.UTC),
			want:  "3 days ago",
		},
		{
			name:  "future at threshold",
			value: time.Date(2026, time.April, 2, 12, 0, 0, 0, time.UTC),
			want:  "in 7 days",
		},
		{
			name:  "future beyond threshold uses format",
			value: time.Date(2026, time.April, 3, 12, 0, 0, 0, time.UTC),
			want:  "Fri 03 Apr 2026",
		},
		{
			name:  "past beyond threshold uses format",
			value: time.Date(2026, time.March, 18, 12, 0, 0, 0, time.UTC),
			want:  "Wed 18 Mar 2026",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, renderer.RelativeDate(tc.value, now))
		})
	}
}
