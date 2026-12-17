package cli

import (
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMeetingListParts_ColorizesShortIDWithLabelRole(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	now := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	meeting := &db.MeetingRecord{
		ID:           "12345678-1234-1234-1234-123456789abc",
		MeetingDate:  "2026-05-10",
		TemplateName: "default",
	}

	parts := meetingListParts(meeting, renderer, now)
	require.Len(t, parts, 3)
	assert.Contains(t, parts[0], renderer.Colorize("label", "[12345678]"))
	assert.Equal(t, "- [12345678]", stripANSI(parts[0]))
}
