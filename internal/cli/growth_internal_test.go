package cli

import (
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
)

func TestFormatGrowthHistoryDate_UsesFourteenDayPastWindow(t *testing.T) {
	now := time.Date(2026, 4, 19, 15, 30, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{DateFormat: "2006/01/02"})

	tests := []struct {
		name string
		days int
		want string
	}{
		{name: "today", days: 0, want: "today"},
		{name: "seven days", days: 7, want: "7 days ago"},
		{name: "eight days", days: 8, want: "8 days ago"},
		{name: "fourteen days", days: 14, want: "14 days ago"},
		{name: "fifteen days", days: 15, want: "2026/04/04"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatGrowthHistoryDate(now.AddDate(0, 0, -tc.days), renderer, now)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestFormatGrowthAssessmentDate_UsesFourteenDayPastWindow(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Auckland")
	assert.NoError(t, err)
	now := time.Date(2026, 4, 19, 15, 30, 0, 0, loc)
	renderer := display.NewRenderer(config.Config{DateFormat: "2006/01/02"})

	tests := []struct {
		name string
		days int
		want string
	}{
		{name: "today", days: 0, want: "today"},
		{name: "seven days", days: 7, want: "7 days ago"},
		{name: "fourteen days", days: 14, want: "14 days ago"},
		{name: "fifteen days", days: 15, want: "2026/04/04"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatGrowthAssessmentDate(now.AddDate(0, 0, -tc.days), renderer, now)
			assert.Equal(t, tc.want, got)
		})
	}
}
