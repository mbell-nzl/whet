package cli

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatActionLine_AddsShortIDColumnBeforePerson(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      false,
		Unicode:    false,
		DateFormat: "2006-01-02",
	})
	now := time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC)
	entry := core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			ID:          "a1b2c3d4-1111-2222-3333-444455556666",
			Description: "Capture mentoring ideas",
			PersonName:  "Alex Chen",
		}),
		Urgency: core.ActionUrgencyNoDueDate,
	}

	line := formatActionLine(entry, true, renderer, now)

	expected := fmt.Sprintf(
		"%s %s  %s  %s",
		renderer.Symbol("info"),
		display.PadRight(entry.Action.Description, actionDescriptionWidth),
		display.PadRight("["+shortID(entry.Action.ID)+"]", actionShortIDWidth),
		display.PadRight(entry.Action.PersonName, actionPersonWidth),
	)

	assert.Equal(t, strings.TrimRight(expected, " "), line)
	assert.False(t, strings.HasSuffix(line, " "))
}

func TestFormatActionLine_OmitsTrailingWhitespaceWithoutSourceTag(t *testing.T) {
	renderer := display.NewRenderer(config.Config{
		Color:      false,
		Unicode:    false,
		DateFormat: "2006-01-02",
	})
	line := formatActionLine(core.ActionEntry{
		Action: testActionRecordView(&db.ActionItem{
			Description: "Capture mentoring ideas",
			PersonName:  "Alex Chen",
		}),
		Urgency: core.ActionUrgencyNoDueDate,
	}, true, renderer, time.Date(2026, 4, 10, 9, 0, 0, 0, time.UTC))

	assert.False(t, strings.HasSuffix(line, " "))
	require.NotEqual(t, -1, strings.Index(line, "Capture mentoring ideas"))
	assert.NotContains(t, line, "[standalone]")
	assert.NotContains(t, line, "[meeting]")
}
